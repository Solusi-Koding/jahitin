<script lang="ts">
  import { Scissors } from '@lucide/svelte';
  import { login, session } from '../../lib/session.svelte';
  import { link, navigate } from '../../lib/router.svelte';

  let email = $state('');
  let password = $state('');
  let busy = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await login(email, password);
      navigate('/admin', true);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Gagal masuk.';
    } finally {
      busy = false;
    }
  }
</script>

<main class="grid min-h-dvh bg-canvas md:grid-cols-[minmax(0,1fr)_minmax(0,1.08fr)]">
  <div class="relative overflow-hidden bg-[#141619]">
    <img
      src="/photos/hero-atelier.webp"
      alt="Meja potong dan tumpukan kain seragam di bengkel konveksi"
      width="896"
      height="1152"
      fetchpriority="high"
      class="h-44 w-full object-cover opacity-90 md:h-dvh"
    />
    <div class="absolute inset-0 bg-gradient-to-t from-[#141619]/80 via-[#141619]/20 to-transparent"></div>
    <div class="absolute inset-x-0 bottom-0 p-5 text-white md:p-10">
      <div class="flex items-center gap-2.5">
        <span class="grid size-9 place-items-center rounded-lg bg-accent text-white">
          <Scissors class="size-4" aria-hidden="true" />
        </span>
        <strong class="text-base font-bold">{session.company?.business_name ?? 'Jahitin'}</strong>
      </div>
      <p class="mt-2 hidden max-w-sm text-sm text-white/80 md:block">
        Kelola pesanan, ukuran, persetujuan desain, produksi, upah borongan, stok bahan, dan pembukuan bengkel dalam satu ruang kerja.
      </p>
    </div>
  </div>

  <div class="grid content-start justify-items-center p-6 md:content-center md:p-12">
    <form class="card grid w-full max-w-sm gap-4 p-6 sm:p-8" onsubmit={submit}>
      <div>
        <p class="text-xs font-semibold tracking-wide text-muted uppercase">Ruang staf</p>
        <h1 class="mt-1 text-4xl leading-none text-ink">Masuk ke bengkel</h1>
      </div>
      <label class="field">Email<input class="input" type="email" autocomplete="username" required bind:value={email} /></label>
      <label class="field">Kata sandi<input class="input" type="password" autocomplete="current-password" required bind:value={password} /></label>
      {#if error}<p class="rounded-lg bg-[#fbeae7] px-3 py-2 text-sm font-semibold text-bad" role="alert">{error}</p>{/if}
      <button class="btn btn-primary w-full" disabled={busy}>{busy ? 'Memeriksa…' : 'Masuk'}</button>
      {#if session.demo}
        <button type="button" class="btn w-full" onclick={() => { email = 'owner@jahitin.test'; password = 'umkm2026'; }}>Isi akun demo</button>
      {/if}
      <a class="link justify-self-center" href="/" onclick={(e) => link(e, '/')}>Kembali ke halaman depan</a>
    </form>
  </div>
</main>
