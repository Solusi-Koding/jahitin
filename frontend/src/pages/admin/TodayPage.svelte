<script lang="ts">
  import { Plus } from '@lucide/svelte';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { link } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { query as query_ } from '../../lib/api';
  import { dueText, resource } from '../../lib/shop.svelte';
  import Bar from '../../components/Bar.svelte';
  import Load from '../../components/Load.svelte';
  import Status from '../../components/Status.svelte';

  interface Row { id: number; number: string; customer: string; organization: string; items: string; status: string; deadline: string; total: number; paid: number; days_left: number; current: string; steps: { name: string; done: number; qty: number }[] }
  interface Data { at_risk: Row[]; bottleneck: { name: string; pieces: number; orders: number }; today: { worker: string; step: string; qty: number; amount: number }[]; unpaid: Row[]; unpaid_count: number; due: number; new_requests: number; active: number }

  const data = resource<Data>(() => `/api/admin/dashboard${query_({ branch_id: session.branchId })}`);
  const progress = (r: Row) => r.steps.reduce((s, x) => ({ done: s.done + x.done, qty: s.qty + x.qty }), { done: 0, qty: 0 });
</script>

<div class="grid gap-7">
  <header class="flex flex-wrap items-end justify-between gap-3 border-b border-line pb-5">
    <div>
      <p class="text-xs font-semibold tracking-wide text-muted uppercase">{formatDate(today(), { weekday: 'long', day: 'numeric', month: 'long' })}</p>
      <h1 class="mt-1 page-title">Ringkasan hari ini</h1>
    </div>
    <a class="btn btn-primary" href="/admin/pesanan/baru" onclick={(e) => link(e, '/admin/pesanan/baru')}>
      <Plus class="size-4" aria-hidden="true" />
      Buat pesanan
    </a>
  </header>

  <Load loading={data.loading && !data.data} error={data.error} retry={data.reload}>
    {#if data.data}
      {const d = $derived(data.data)}

      {#if d.new_requests}
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-card border border-accent bg-[#faeae4] px-5 py-3.5">
          <p class="text-sm font-semibold text-ink">{d.new_requests} permintaan harga baru menunggu dibalas.</p>
          <a class="btn btn-primary" href="/admin/permintaan" onclick={(e) => link(e, '/admin/permintaan')}>Buka permintaan</a>
        </div>
      {/if}

      <!-- Real operational summary row (100% live from dashboard endpoint) -->
      <div class="grid gap-4 sm:grid-cols-3">
        <div class="card p-5">
          <p class="text-xs font-semibold tracking-wide text-muted uppercase">Pesanan berjalan</p>
          <p class="mt-2 font-display text-4xl leading-none text-ink">{d.active}</p>
          <a class="mt-2 inline-flex min-h-11 items-center text-xs font-semibold text-accent underline underline-offset-4" href="/admin/pesanan" onclick={(e) => link(e, '/admin/pesanan')}>Lihat daftar</a>
        </div>

        <div class="rounded-card bg-[#141619] p-5 text-white">
          <p class="text-xs font-semibold tracking-wide text-white/60 uppercase">Tahap paling menumpuk</p>
          {#if d.bottleneck.pieces}
            <p class="mt-2 text-lg font-bold leading-tight text-white">{d.bottleneck.name}: <span class="text-[#f39374]">{d.bottleneck.pieces} potong</span></p>
            <p class="mt-1 text-xs text-white/65">Dari {d.bottleneck.orders} pesanan aktif</p>
            <a class="mt-1 inline-flex min-h-11 items-center text-xs font-semibold text-white underline underline-offset-4 focus-visible:outline-white" href="/admin/produksi" onclick={(e) => link(e, '/admin/produksi')}>Papan produksi</a>
          {:else}
            <p class="mt-2 text-sm text-white/80">Tidak ada tumpukan pengerjaan.</p>
          {/if}
        </div>

        <div class="card p-5">
          <p class="text-xs font-semibold tracking-wide text-muted uppercase">Belum lunas</p>
          <p class="money mt-2 font-display text-4xl leading-none text-ink">{formatIDR(d.due)}</p>
          <p class="mt-3 text-xs text-muted">{d.unpaid_count} pesanan menunggu pembayaran</p>
        </div>
      </div>

      <!-- Urgent deadline list -->
      <section class="card overflow-hidden" aria-labelledby="risiko">
        <div class="flex flex-wrap items-center justify-between gap-2 border-b border-line px-5 py-4">
          <h2 id="risiko" class="section-title">Dikejar tanggal selesai</h2>
          <span class="rounded-md bg-kraft px-2.5 py-1 text-xs font-semibold text-ink">{d.at_risk.length} pesanan</span>
        </div>
        {#if d.at_risk.length}
          <ul class="divide-y divide-line">
            {#each d.at_risk as r (r.id)}
              {const p = $derived(progress(r))}
              <li>
                <a class="grid gap-x-6 gap-y-2 px-5 py-4 transition-colors hover:bg-canvas sm:grid-cols-[8.5rem_minmax(0,1fr)_14rem] sm:items-center" href={`/admin/pesanan/${r.id}`} onclick={(e) => link(e, `/admin/pesanan/${r.id}`)}>
                  <strong class={`text-sm font-semibold ${r.days_left < 0 ? 'text-bad' : 'text-warn'}`}>{dueText(r.days_left)}</strong>
                  <span class="min-w-0">
                    <strong class="block truncate text-sm font-semibold text-ink">{r.organization || r.customer}</strong>
                    <span class="block truncate text-xs text-muted">{r.items} · sekarang di {r.current.toLowerCase()}</span>
                  </span>
                  <span class="grid gap-1">
                    <Bar done={p.done} total={p.qty} label={`Progres ${r.number}`} />
                    <span class="text-right text-xs text-muted">{p.done}/{p.qty} potong-tahap</span>
                  </span>
                </a>
              </li>
            {/each}
          </ul>
        {:else}
          <p class="px-5 py-6 text-sm text-muted">Tidak ada pesanan yang jatuh tempo dalam 4 hari ke depan.</p>
        {/if}
      </section>

      <div class="grid gap-6 xl:grid-cols-2">
        <section class="card overflow-hidden" aria-labelledby="hasil">
          <div class="flex items-center justify-between gap-2 border-b border-line px-5 py-4">
            <h2 id="hasil" class="section-title">Hasil kerja hari ini</h2>
            <a class="inline-flex min-h-11 items-center text-xs font-semibold text-accent underline underline-offset-4" href="/admin/kerja" onclick={(e) => link(e, '/admin/kerja')}>Catat baru</a>
          </div>
          {#if d.today.length}
            <div class="overflow-x-auto">
              <table class="sheet">
                <thead><tr><th>Karyawan</th><th>Tahap</th><th class="text-right">Potong</th><th class="text-right">Upah</th></tr></thead>
                <tbody>
                  {#each d.today as t (t.worker + t.step)}
                    <tr>
                      <td class="font-medium">{t.worker}</td>
                      <td class="text-muted">{t.step}</td>
                      <td class="text-right font-semibold">{t.qty}</td>
                      <td class="money text-right">{formatIDR(t.amount)}</td>
                    </tr>
                  {/each}
                </tbody>
              </table>
            </div>
          {:else}
            <div class="grid justify-items-start gap-1 px-5 py-5 text-sm text-muted">
              <p>Belum ada catatan hasil kerja hari ini.</p>
              <a href="/admin/kerja" onclick={(e) => link(e, '/admin/kerja')} class="link">Catat hasil kerja</a>
            </div>
          {/if}
        </section>

        <section class="card overflow-hidden" aria-labelledby="tagihan">
          <div class="flex items-baseline justify-between gap-2 border-b border-line px-5 py-4">
            <h2 id="tagihan" class="section-title">Tagihan menunggu</h2>
            <strong class="money text-sm font-bold text-ink">{formatIDR(d.due)}</strong>
          </div>
          <ul class="divide-y divide-line">
            {#each d.unpaid as r (r.id)}
              <li>
                <a class="flex items-center justify-between gap-4 px-5 py-3.5 transition-colors hover:bg-canvas" href={`/admin/pesanan/${r.id}`} onclick={(e) => link(e, `/admin/pesanan/${r.id}`)}>
                  <span class="min-w-0">
                    <strong class="block truncate text-sm font-semibold text-ink">{r.organization || r.customer}</strong>
                    <span class="mt-1 inline-block"><Status value={r.status} /></span>
                  </span>
                  <strong class="money text-sm font-semibold text-bad">{formatIDR(r.total - r.paid)}</strong>
                </a>
              </li>
            {:else}
              <li class="px-5 py-6 text-sm text-muted">Semua pesanan sudah lunas.</li>
            {/each}
          </ul>
        </section>
      </div>
    {/if}
  </Load>
</div>
