<script lang="ts">
  import './public.css';
  import { Check, Copy, MessageCircle, Scissors } from '@lucide/svelte';
  import { api } from '../../lib/api';
  import { formatDate, formatIDR, today, waLink } from '../../lib/format';
  import { link, router } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { daysLeft, dueText, resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import { loadSite, site, siteStyle } from '../../site/state.svelte';
  import Bar from '../../components/Bar.svelte';
  import Load from '../../components/Load.svelte';
  import Status from '../../components/Status.svelte';

  interface Data {
    number: string; status: string; order_date: string; deadline: string; customer_note: string; design_status: string; total: number; paid: number;
    items: { name: string; qty: number; delivered: number; sizes: { size: string; sleeve: string; qty: number }[]; steps: { name: string; done: number }[]; names: { name: string; number: string; size: string }[] }[];
    files: { id: number; version: number; note: string; status: string; comment: string }[];
    branch: { name: string; address: string; city: string; phone: string };
    bank: { name: string; number: string; holder: string };
  }

  loadSite();
  const token = $derived(router.path.split('/')[2] ?? '');
  const order = resource<Data>(() => `/api/public/orders/${encodeURIComponent(token)}`);
  const latest = $derived(order.data?.files[0]);
  const canDecide = $derived(latest?.status === 'menunggu' && ['penawaran', 'menunggu_dp', 'menunggu_desain'].includes(order.data?.status ?? ''));
  let comment = $state('');
  let busy = $state(false);
  let copied = $state(false);

  async function decide(approve: boolean) {
    if (!approve && !comment.trim()) {
      notify('Tulis dulu bagian yang perlu diubah.', true);
      return;
    }
    busy = true;
    try {
      await api.post(`/api/public/orders/${token}/design`, { file_id: latest!.id, approve, comment });
      notify(approve ? 'Desain disetujui. Terima kasih.' : 'Permintaan revisi terkirim.');
      comment = '';
      order.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  async function copyAccount(num: string) {
    try {
      await navigator.clipboard.writeText(num);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      notify('Salin manual nomor rekening di layar.', true);
    }
  }
</script>

<svelte:head><meta name="robots" content="noindex" /></svelte:head>

<div class="site pub-jahitin" style={siteStyle()} data-button={site.doc?.theme.button}>
  <header class="jh-header">
    <div class="mx-auto flex max-w-3xl items-center justify-between gap-4 px-5 py-2.5">
      <a href="/" onclick={(e) => link(e, '/')} class="flex min-h-11 items-center gap-2.5">
        <span class="grid size-8 place-items-center rounded-full bg-[var(--jh-ink)] text-[var(--jh-bg)]"><Scissors class="size-3.5" aria-hidden="true" /></span>
        <span class="jh-sans-title text-base">{site.doc?.header.brand || session.company?.business_name || 'Jahitin'}</span>
      </a>
      <a href="/" onclick={(e) => link(e, '/')} class="inline-flex min-h-11 items-center px-2 text-sm font-medium text-[var(--jh-muted)] hover:text-[var(--jh-ink)]">Halaman depan</a>
    </div>
  </header>

  <main class="mx-auto grid max-w-3xl gap-6 px-5 py-8 sm:py-10">
    {#if order.errorStatus === 404}
      <section class="grid justify-items-start gap-4 rounded-[var(--s-radius,1.5rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-6 sm:p-8" role="alert">
        <p class="jh-eyebrow">Tautan tidak berlaku</p>
        <h1 class="text-4xl leading-none text-[var(--jh-ink)] sm:text-5xl">Tautan pesanan tidak ditemukan</h1>
        <p class="max-w-prose leading-relaxed text-[var(--jh-muted)]">Periksa kembali alamat tautan yang dikirim dari bengkel. Jika pesanan Anda sudah tercatat, minta admin mengirim ulang tautan lewat WhatsApp.</p>
        <a href="/" onclick={(e) => link(e, '/')} class="jh-btn jh-btn-primary">Kembali ke halaman depan</a>
      </section>
    {:else}
    <Load loading={order.loading && !order.data} error={order.error} retry={order.reload}>
      {#if order.data}
        {const o = $derived(order.data)}
        <section class="rounded-[var(--s-radius,1.5rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-6">
          <p class="jh-eyebrow">Lembar Pantau Pesanan</p>
          <h1 class="mt-2 text-4xl leading-none text-[var(--jh-ink)] sm:text-5xl">{o.number}</h1>
          <div class="mt-4 flex flex-wrap items-center gap-3 text-sm">
            <Status value={o.status} />
            <span class="text-[var(--jh-muted)]">
              Target selesai <strong class="text-[var(--jh-ink)]">{formatDate(o.deadline)}</strong>{#if !['selesai', 'dibatalkan', 'siap_kirim'].includes(o.status)}, {dueText(daysLeft(o.deadline, today())).toLowerCase()}{/if}
            </span>
          </div>
          {#if o.customer_note}
            <p class="mt-4 border-t border-[var(--jh-line)] pt-3 text-sm leading-relaxed text-[var(--jh-muted)]">{o.customer_note}</p>
          {/if}
        </section>

        {#if latest}
          <section class="rounded-[var(--s-radius,1.5rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-6" aria-labelledby="desain">
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <h2 id="desain" class="text-3xl leading-none text-[var(--jh-ink)]">Persetujuan desain v{latest.version}</h2>
              {#if latest.status === 'disetujui'}
                <span class="rounded-full bg-emerald-50 px-3 py-1 text-xs font-semibold text-emerald-800">Disetujui</span>
              {:else if latest.status === 'revisi'}
                <span class="rounded-full bg-amber-50 px-3 py-1 text-xs font-semibold text-amber-800">Menunggu revisi</span>
              {/if}
            </div>
            {#if latest.note}<p class="mt-1 text-sm text-[var(--jh-muted)]">{latest.note}</p>{/if}
            <div class="mt-4 overflow-hidden rounded-2xl bg-[var(--jh-tint)] p-4">
              <img class="mx-auto h-auto max-h-[65vh] w-full rounded-xl object-contain" style="aspect-ratio: 4 / 3" width="800" height="600" alt={`Desain versi ${latest.version}`} src={`/api/public/orders/${token}/files/${latest.id}`} />
            </div>
            {#if canDecide}
              <p class="mt-4 text-sm text-[var(--jh-muted)]">Periksa warna, posisi logo, dan ejaan. Produksi baru dimulai setelah desain ini Anda setujui.</p>
              <label class="field mt-3">Catatan revisi<textarea class="input rounded-xl" rows="3" maxlength="500" placeholder="Isi bila ada bagian yang perlu diperbaiki" bind:value={comment}></textarea></label>
              <div class="mt-4 grid gap-2.5 sm:grid-cols-2">
                <button class="jh-btn jh-btn-primary" disabled={busy} onclick={() => decide(true)}>Setuju, lanjut produksi</button>
                <button class="jh-btn jh-btn-ghost" disabled={busy} onclick={() => decide(false)}>Minta revisi</button>
              </div>
            {:else if latest.status === 'disetujui'}
              <p class="mt-4 text-sm font-semibold text-good">Sudah Anda setujui.</p>
            {:else if latest.status === 'revisi'}
              <p class="mt-4 text-sm text-warn">Menunggu versi baru. Catatan Anda: {latest.comment}</p>
            {/if}
          </section>
        {/if}

        {#each o.items as item, i (i)}
          <section class="rounded-[var(--s-radius,1.5rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-6" aria-label={item.name}>
            <div class="flex flex-wrap items-baseline justify-between gap-2 border-b border-[var(--jh-line)] pb-3">
              <h2 class="text-3xl leading-none text-[var(--jh-ink)]">{item.name}</h2>
              <span class="rounded-full bg-[var(--jh-tint)] px-3 py-1 text-xs font-semibold text-[var(--jh-ink)]">{item.qty} potong</span>
            </div>
            <p class="mt-3 text-sm text-[var(--jh-muted)]">{item.sizes.map((s) => `${s.size === 'BADAN' ? 'ukur badan' : s.size}${s.sleeve === 'panjang' ? ' panjang' : ''}: ${s.qty}`).join(', ')}</p>
            <ul class="mt-4 grid gap-3">
              {#each item.steps as s (s.name)}
                <li class="grid grid-cols-[6.5rem_minmax(0,1fr)_3.75rem] items-center gap-3 text-sm">
                  <span class="font-medium">{s.name}</span>
                  <Bar done={s.done} total={item.qty} label={`${s.name} ${item.name}`} />
                  <span class="text-right font-semibold">{s.done}/{item.qty}</span>
                </li>
              {/each}
            </ul>
            {#if item.delivered}
              <p class="mt-4 text-sm font-semibold text-[var(--jh-ink)]">Sudah diterima {item.delivered} dari {item.qty} potong.</p>
            {/if}
            {#if item.names.length}
              <details class="mt-4 border-t border-[var(--jh-line)] pt-2">
                <summary class="inline-flex min-h-11 cursor-pointer items-center text-sm font-semibold text-[var(--jh-accent)] underline underline-offset-4">Lihat daftar nama ({item.names.length})</summary>
                <ol class="mt-2 grid gap-x-6 text-sm sm:grid-cols-2">
                  {#each item.names as n, j (j)}
                    <li class="flex justify-between border-b border-[var(--jh-line)] py-1.5"><span>{n.name} {n.number}</span><span class="font-semibold text-[var(--jh-muted)]">{n.size}</span></li>
                  {/each}
                </ol>
              </details>
            {/if}
          </section>
        {/each}

        <section class="jh-ticket rounded-[var(--s-radius,1.5rem)] p-6" aria-labelledby="bayar">
          <h2 id="bayar" class="text-3xl leading-none text-white">Ringkasan pembayaran</h2>
          <dl class="mt-4 space-y-2 text-sm">
            <div class="flex justify-between gap-4"><dt class="text-white/70">Total pesanan</dt><dd class="font-semibold">{formatIDR(o.total)}</dd></div>
            <div class="flex justify-between gap-4"><dt class="text-white/70">Sudah dibayar</dt><dd class="font-semibold">{formatIDR(o.paid)}</dd></div>
            <div class="flex items-baseline justify-between gap-4 border-t border-[var(--jh-dark-line)] pt-3">
              <dt class="text-white/80">Sisa bayar</dt>
              <dd class="jh-serif text-4xl leading-none text-white">{formatIDR(o.status === 'dibatalkan' ? 0 : o.total - o.paid)}</dd>
            </div>
          </dl>
          {#if o.total > o.paid && o.bank.number && o.status !== 'dibatalkan'}
            <div class="mt-5 flex flex-wrap items-center justify-between gap-3 rounded-xl bg-[var(--jh-dark-surface)] p-4 text-sm">
              <div>
                <p class="text-white/65">Transfer ke {o.bank.name}</p>
                <strong class="block text-base tracking-wide text-white">{o.bank.number}</strong>
                <span class="text-xs text-white/65">a.n. {o.bank.holder}</span>
              </div>
              <button type="button" class="jh-btn jh-btn-light px-3.5 text-xs" onclick={() => copyAccount(o.bank.number)}>
                {#if copied}<Check class="size-3.5" aria-hidden="true" />Tersalin{:else}<Copy class="size-3.5" aria-hidden="true" />Salin{/if}
              </button>
            </div>
          {/if}
        </section>

        {#if o.branch.phone}
          <div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-[var(--jh-line)] bg-[var(--jh-surface)] p-5 text-sm">
            <p class="text-[var(--jh-muted)]"><strong class="block text-[var(--jh-ink)]">{o.branch.name}</strong>{[o.branch.address, o.branch.city].filter(Boolean).join(', ')}</p>
            <a class="jh-btn jh-btn-primary px-4 text-sm" href={waLink(o.branch.phone, `Halo, saya mau tanya pesanan ${o.number}.`)} target="_blank" rel="noreferrer">
              <MessageCircle class="size-4" aria-hidden="true" />
              Tanya lewat WhatsApp
            </a>
          </div>
        {/if}
      {/if}
    </Load>
    {/if}
  </main>
</div>
