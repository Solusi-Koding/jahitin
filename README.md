# Jahitin

Self-hosted web app for small Indonesian konveksi, screen printers, and tailors that make uniforms, community shirts, and jackets. A public price estimator and order tracking page sit in front of an admin app for orders, size lists, design approval, production, piece-rate wages, fabric stock, payments, and branch-level bookkeeping.

`backend/` (Laravel for Go) and `frontend/` (Svelte 5) stay separate during development and compile into **one self-contained binary** using `//go:embed`.

**[Live demo](https://jahitin.solusikoding.com)**. To see the admin side, sign in at [/admin](https://jahitin.solusikoding.com/admin) with `owner@jahitin.test` and password `umkm2026`. Demo data is reset every night.

| Landing | Production board |
|---|---|
| ![Landing page with wholesale price, lead time, and a link to the price estimator](./docs/media/landing.png) | ![Orders as rows and production steps as columns with progress bars](./docs/media/production-board.png) |

| Order form on a phone | Books |
|---|---|
| ![Size grid with plus and minus buttons on a phone](./docs/media/order-form-phone.png) | ![Profit and loss report](./docs/media/books.png) |

Screenshots show the seeded demo data (`make setup`). Demo photos are credited in [docs/photo-credits.md](./docs/photo-credits.md).

---

## Features

- **Landing page editor**: the owner rearranges sections and changes text, photos, colors, and fonts at `/admin/site`, with a draft, a live preview, and earlier versions.
- **Public pages**
  - Price estimator (`/`): pick a garment, type quantities per size and sleeve, add screen print or embroidery. Prices are calculated on the server and show how many more pieces reach the next tier. The result can be sent as a quotation request.
  - Order page (`/p/{token}`): production progress, design approval or change request, and the amount left to pay.
- **Orders**
  - Customers and product templates with quantity tiers, large-size and long-sleeve surcharges, print options, and production steps with a wage per piece.
  - Several items per order with a size grid (S to XXXL plus custom sizes), a pasted name-and-number list checked against the grid, or body measurements.
  - Statuses with enforced moves. Production cannot start before design approval unless the owner records a reason.
  - A4 work order (SPK) with the design image, A5 invoice with a QR link, and wage slips.
- **Workshop**
  - Record finished pieces per worker per step. A step cannot exceed the previous one; rejects and rework are tracked.
  - Production board, and a start screen with orders at risk, the bottleneck step, today's output, and unpaid orders.
  - Materials per branch with moving-average cost, purchases on cash or credit, usage per order, adjustments, transfers, and low-stock flags.
- **Money**
  - Down payments, instalments, partial deliveries with proportional revenue, and cancellation with refund or forfeit.
  - Piece-rate wages with cash advances deducted on payday. Paid work cannot be edited or paid twice.
  - Cost per order, work-in-process accounting, profit and loss, balance sheet, cash flow, and ledger per branch or combined.

## Architecture & Stack

- **Backend (`backend/`)**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.7.0`), pure-Go SQLite, session authentication, and `go-pdf/fpdf` documents.
- **Frontend (`frontend/`)**: Svelte 5, Vite, Tailwind CSS v4, bundled Instrument Serif and Plus Jakarta Sans.
- **Single binary**: `npm run build` writes into `backend/webdist/dist/`, which the Go build embeds with SPA fallback routing.

```text
jahitin/
├── backend/       # API, migrations, seeders, ledger, PDF documents, embedded SPA server
├── frontend/      # Svelte 5 SPA
├── docs/media/    # README screenshots
└── Makefile       # Setup, dev, test, and build commands
```

## Quick Start (Single Binary)

Requires Go 1.27.5+ and Node.js 22.12+. From the project folder:

```bash
cd frontend && npm ci && cd ..
make setup
make build
cd backend && ../dist/jahitin serve --host 0.0.0.0 --port 8000
```

Open `http://localhost:8000`. Set `APP_URL` in `backend/.env` to the public address: tracking links and QR codes on the PDFs use it. Uploaded designs are stored in `backend/storage/uploads`, so back that up together with the database.

## Local development

```bash
make setup          # .env, migrations, demo data
make dev-backend    # API on http://localhost:8000
make dev-frontend   # Vite on http://localhost:5173, proxies /api
```

### Seeded Demo Accounts

| Role | Email | Password | Access |
|---|---|---|---|
| Owner | `owner@jahitin.test` | `umkm2026` | Everything, all branches |
| Admin | `admin@jahitin.test` | `umkm2026` | Bengkel Surapati: orders, stock, wages, books |
| Staff | `staf@jahitin.test` | `umkm2026` | Bengkel Cimahi: orders, work records, cash |

Change these passwords before using the app with real data. `db:seed base` creates the company, branches, and accounts without demo transactions.

### Checks before a pull request

```bash
make test && make build
```

## Production

`db:seed` adds demo accounts with a public password. For a real business, run this instead, and set `APP_URL`, `APP_ENV=production`, and `APP_DEBUG=false`:

```bash
./jahitin migrate --force
OWNER_EMAIL=you@example.com OWNER_PASSWORD='...' BUSINESS_NAME='...' ./jahitin app:install
./jahitin serve
```

Then add products, prices, and fabric before the first order.

## Security

Please report security issues privately following [SECURITY.md](./SECURITY.md).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a service for others, you must offer them its source code.
