#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Load local deploy config if present (gitignored via .env.* / *.local)
for env_file in "$ROOT_DIR/.env.deploy" "$ROOT_DIR/.env.deploy.local"; do
  if [[ -f "$env_file" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "$env_file"
    set +a
  fi
done

DEPLOY_HOST="${DEPLOY_HOST:-}"
DEPLOY_DIR="${DEPLOY_DIR:-}"
DEPLOY_BIN_NAME="${DEPLOY_BIN_NAME:-jahitin}"
DEPLOY_PORT="${DEPLOY_PORT:-}"
DEPLOY_OS="${DEPLOY_OS:-linux}"
DEPLOY_ARCH="${DEPLOY_ARCH:-amd64}"
DEPLOY_HEALTH_URL="${DEPLOY_HEALTH_URL:-}"
SKIP_TEST=0
RUN_SEED=0

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

Build frontend + cross-compile Go binary, upload via scp, backup database, migrasi, swap binary, lalu restart container.
Container dibuat sekali di Dokploy (service compose "web", opsional "scheduler") dengan DEPLOY_DIR di-mount ke /app.
Environment aplikasi (.env, termasuk DEMO_RESET) diatur di Dokploy, bukan oleh script ini.
Konfigurasi otomatis dibaca dari .env.deploy / .env.deploy.local atau environment variable.

Options:
  --host <ssh-host>      SSH host target (env: DEPLOY_HOST)
  --dir <remote-dir>     Direktori di server yang di-mount ke /app (env: DEPLOY_DIR)
  --bin <binary-name>    Nama file binary (default: jahitin, env: DEPLOY_BIN_NAME)
  --port <port>          Port HTTP di dalam container (wajib, env: DEPLOY_PORT)
  --os <goos>            Target GOOS (default: linux, env: DEPLOY_OS)
  --arch <goarch>        Target GOARCH (default: amd64, env: DEPLOY_ARCH)
  --url <health-url>     URL publik untuk verifikasi setelah restart (env: DEPLOY_HEALTH_URL)
  --seed                 Jalankan db:seed --force setelah migrasi (data & akun demo)
  --skip-test            Lewati 'make test' sebelum build
  -h, --help             Tampilkan bantuan ini
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --host)       DEPLOY_HOST="$2"; shift 2 ;;
    --dir)        DEPLOY_DIR="$2"; shift 2 ;;
    --bin)        DEPLOY_BIN_NAME="$2"; shift 2 ;;
    --port)       DEPLOY_PORT="$2"; shift 2 ;;
    --os)         DEPLOY_OS="$2"; shift 2 ;;
    --arch)       DEPLOY_ARCH="$2"; shift 2 ;;
    --url)        DEPLOY_HEALTH_URL="$2"; shift 2 ;;
    --seed)       RUN_SEED=1; shift ;;
    --skip-test)  SKIP_TEST=1; shift ;;
    -h|--help)    usage; exit 0 ;;
    *)            echo "Opsi tidak dikenal: $1" >&2; usage; exit 1 ;;
  esac
done

if [[ -z "$DEPLOY_HOST" || -z "$DEPLOY_DIR" || -z "$DEPLOY_PORT" ]]; then
  echo "Error: DEPLOY_HOST, DEPLOY_DIR, dan DEPLOY_PORT wajib diisi (lihat scripts/deploy.env.example)." >&2
  exit 1
fi

DEPLOY_DIR="${DEPLOY_DIR%/}"
OUT_BIN="dist/${DEPLOY_BIN_NAME}-${DEPLOY_OS}-${DEPLOY_ARCH}"

remote() {
  ssh -T -o BatchMode=yes "$DEPLOY_HOST" "bash -s -- $(printf '%q ' "$@")"
}

echo "==> [1/6] Cek container di ${DEPLOY_HOST}:${DEPLOY_DIR}..."
remote "$DEPLOY_DIR" "$DEPLOY_BIN_NAME" <<'REMOTE'
set -euo pipefail
dir="$1"
bin="$2"
docker() { if [[ -w /var/run/docker.sock ]]; then command docker "$@"; else sudo -n docker "$@"; fi; }

web="$(docker ps -q --filter "volume=$dir" --filter label=com.docker.compose.service=web)"
if [[ "$(grep -c . <<<"$web")" -ne 1 ]]; then
  echo "Error: harus ada tepat satu container 'web' yang berjalan dengan mount $dir. Buat atau nyalakan dulu di Dokploy." >&2
  exit 1
fi
if [[ "$(docker inspect -f '{{index .Config.Cmd 0}}' "$web")" != "/app/$bin" ]]; then
  echo "Error: container tidak menjalankan /app/$bin, cek DEPLOY_BIN_NAME." >&2
  exit 1
fi
[[ -w "$dir" ]] || { echo "Error: $dir tidak bisa ditulis oleh $(id -un)." >&2; exit 1; }
if docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$web" | grep -qx 'APP_DEBUG=true'; then
  echo "Peringatan: APP_DEBUG=true di server. Ubah ke false di Environment Dokploy." >&2
fi
REMOTE

if [[ "$SKIP_TEST" -eq 0 ]]; then
  echo "==> [2/6] Menjalankan test (make test)..."
  make test
else
  echo "==> [2/6] Test dilewati (--skip-test)."
fi

echo "==> [3/6] Build frontend & cross-compile ${DEPLOY_OS}/${DEPLOY_ARCH}..."
make build-frontend
mkdir -p dist
(cd backend && GOOS="$DEPLOY_OS" GOARCH="$DEPLOY_ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "../${OUT_BIN}" .)

echo "==> [4/6] Upload binary ke ${DEPLOY_HOST}:${DEPLOY_DIR}..."
scp -q -o BatchMode=yes "$OUT_BIN" "${DEPLOY_HOST}:${DEPLOY_DIR}/${DEPLOY_BIN_NAME}.new"

echo "==> [5/6] Backup database, migrasi, swap binary & restart container..."
remote "$DEPLOY_DIR" "$DEPLOY_BIN_NAME" "$DEPLOY_PORT" "$RUN_SEED" <<'REMOTE'
set -euo pipefail
dir="$1"
bin="$2"
port="$3"
seed="$4"
docker() { if [[ -w /var/run/docker.sock ]]; then command docker "$@"; else sudo -n docker "$@"; fi; }

cd "$dir"
web="$(docker ps -q --filter "volume=$dir" --filter label=com.docker.compose.service=web)"
containers=("$web")
scheduler="$(docker ps -aq --filter "volume=$dir" --filter label=com.docker.compose.service=scheduler)"
[[ -z "$scheduler" ]] || containers+=("$scheduler")

healthy() {
  for _ in $(seq 1 20); do
    sleep 1
    if docker exec "$web" wget -q -T 3 -O /dev/null "http://127.0.0.1:$port/up" 2>/dev/null; then return 0; fi
  done
  return 1
}

db_url="$(docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$web" | sed -n 's/^DATABASE_URL=//p')"
backup="(tidak ada)"
if [[ "$db_url" == sqlite:* ]]; then
  db="${db_url#sqlite:}"
  db="${db%%\?*}"
  db="${db#/app/}"
  if [[ -f "$db" ]]; then
    mkdir -p backups
    chmod 700 backups
    backup="backups/$(basename "$db" .sqlite)-$(date +%Y%m%d-%H%M%S).sqlite"
    # A plain cp would miss rows that are still in the WAL.
    python3 - "$db" "$backup" <<'PY'
import sqlite3, sys
src, dst = (sqlite3.connect(p) for p in sys.argv[1:3])
src.backup(dst)
ok = dst.execute("pragma integrity_check").fetchone()[0]
if ok != "ok":
    sys.exit("integrity_check: " + ok)
PY
    ls -1t backups/*.sqlite | tail -n +6 | while IFS= read -r old; do rm -f -- "$old"; done
  fi
fi
echo "Backup database: $backup"

chmod 755 "$bin.new"
if ! docker exec "$web" "/app/$bin.new" migrate --force; then
  echo "Error: migrasi gagal. Binary lama tetap berjalan, backup database: $dir/$backup" >&2
  exit 1
fi
if [[ "$seed" -eq 1 ]]; then
  docker exec "$web" "/app/$bin.new" db:seed --force
fi

cp -p "$bin" "$bin.prev"
mv -f "$bin.new" "$bin"
docker restart "${containers[@]}" >/dev/null || true

if ! healthy; then
  echo "Error: aplikasi tidak merespons setelah restart. Log terakhir:" >&2
  docker logs --tail 30 "$web" >&2 || true
  mv -f "$bin.prev" "$bin"
  docker restart "${containers[@]}" >/dev/null || true
  if healthy; then
    echo "Binary lama sudah dikembalikan dan berjalan. Database tidak di-rollback, backup: $dir/$backup" >&2
  else
    echo "Binary lama dikembalikan tapi belum merespons, cek server. Backup database: $dir/$backup" >&2
  fi
  exit 1
fi
docker ps --filter "volume=$dir" --format '{{.Names}}: {{.Status}}'
REMOTE

echo "==> [6/6] Verifikasi deploy..."
if [[ -n "$DEPLOY_HEALTH_URL" ]]; then
  curl -fsSL --retry 5 --retry-all-errors --retry-delay 2 --max-time 20 "${DEPLOY_HEALTH_URL%/}/up" >/dev/null
  echo "Health check OK: ${DEPLOY_HEALTH_URL%/}/up"
fi
echo "Deploy selesai ke ${DEPLOY_HOST}:${DEPLOY_DIR}"
