<script lang="ts">
  import { api } from '../../lib/api';
  import { formatDate, formatIDR, today, waLink } from '../../lib/format';
  import { link, router } from '../../lib/router.svelte';
  import { cashAccounts, isManager, isOwner } from '../../lib/session.svelte';
  import { daysLeft, dueText, metres, parseQty, qtyText, requestKey, resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Bar from '../../components/Bar.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Status from '../../components/Status.svelte';

  const id = Number(router.path.split('/')[3]);
  const data = resource<any>(() => `/api/admin/orders/${id}`);
  const stock = resource<{ stocks: { branch_id: number; id: number; name: string; unit: string; qty: number }[] }>(() => '/api/admin/materials');

  let modal = $state<'pay' | 'deliver' | 'material' | 'override' | 'cancel' | null>(null);
  let voiding = $state<any>(null);
  let busy = $state(false);
  let pay = $state({ amount: 0, cash_account_id: 0, date: '', request_key: '' });
  let deliver = $state({ date: '', note: '', qty: {} as Record<number, number>, request_key: '' });
  let use = $state({ material_id: 0, text: '', date: '', request_key: '' });
  let cancel = $state({ reason: '', money: 'kembali', cash_account_id: 0 });
  let reason = $state('');
  let note = $state('');
  let file = $state<FileList>();

  const o = $derived(data.data?.order);
  const due = $derived(o ? o.total - data.data.paid : 0);
  const open = $derived(o && !['selesai', 'dibatalkan'].includes(o.status));
  const designable = $derived(o && ['penawaran', 'menunggu_dp', 'menunggu_desain'].includes(o.status));
  const trackUrl = $derived(o ? `${location.origin}/p/${o.token}` : '');
  const materials = $derived(stock.data?.stocks.filter((s) => s.branch_id === o?.branch_id) ?? []);
  const material = $derived(materials.find((m) => m.id === use.material_id));
  const finished = (item: any) => (item.steps.length ? item.steps[item.steps.length - 1].done : item.qty);

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      modal = null;
      voiding = null;
      notify(done);
      data.reload();
      stock.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
  const post = (path: string, body: unknown) => api.post(`/api/admin/orders/${id}${path}`, body);
  const move = (status: string, override_reason = '') => run(() => post('/status', { status, override_reason }), 'Status diperbarui.');

  function start(kind: typeof modal) {
    const cash = cashAccounts()[0]?.id ?? 0;
    if (kind === 'pay') pay = { amount: data.data.paid ? due : o.dp_required || due, cash_account_id: cash, date: today(), request_key: requestKey() };
    if (kind === 'deliver') deliver = { date: today(), note: '', qty: Object.fromEntries(data.data.items.map((i: any) => [i.id, finished(i) - i.delivered_qty])), request_key: requestKey() };
    if (kind === 'material') use = { material_id: 0, text: '', date: today(), request_key: requestKey() };
    if (kind === 'cancel') cancel = { reason: '', money: 'kembali', cash_account_id: cash };
    modal = kind;
  }

  function startProduction() {
    if (o.design_status === 'disetujui' || !isOwner()) move('produksi');
    else modal = 'override';
  }

  async function upload(e: SubmitEvent) {
    e.preventDefault();
    if (!file?.[0]) return notify('Pilih gambar desain.', true);
    if (file[0].size > 5 << 20) return notify('Ukuran gambar paling besar 5 MB.', true);
    const form = e.currentTarget as HTMLFormElement;
    const body = new FormData();
    body.set('file', file[0]);
    body.set('note', note);
    await run(async () => {
      const res = await fetch(`/api/admin/orders/${id}/files`, { method: 'POST', body, headers: { Accept: 'application/json' } });
      if (!res.ok) throw new Error((await res.json().catch(() => ({}))).message || 'Unggah gagal.');
      form.reset();
      note = '';
    }, 'Desain terunggah. Kirim tautannya ke pelanggan.');
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(trackUrl);
      notify('Tautan disalin.');
    } catch {
      notify('Tidak bisa menyalin. Tekan lama pada tautan.', true);
    }
  }
</script>

<div class="grid gap-7">
  <Load loading={data.loading && !data.data} error={data.error} retry={data.reload}>
    {#if data.data}
      {const c = $derived(data.data.customer)}
      <header class="grid gap-2">
        <a class="link justify-self-start" href="/admin/pesanan" onclick={(e) => link(e, '/admin/pesanan')}>Kembali ke daftar pesanan</a>
        <h1 class="page-title">{c.organization || c.name}</h1>
        <p class="flex flex-wrap items-center gap-x-4 gap-y-1"><Status value={o.status} /><span class="text-muted">{o.number}, {c.name}</span>
          <span>Selesai {formatDate(o.deadline)}{#if open}, <strong class={daysLeft(o.deadline, today()) < 0 ? 'text-bad' : ''}>{dueText(daysLeft(o.deadline, today())).toLowerCase()}</strong>{/if}</span></p>
        {#if o.notes}<p class="bg-kraft px-3 py-2">{o.notes}</p>{/if}
        {#if o.override_reason}<p class="text-warn">Produksi dimulai tanpa persetujuan desain: {o.override_reason}</p>{/if}
        {#if o.cancel_reason}<p class="text-bad">Dibatalkan: {o.cancel_reason}</p>{/if}
        {#each data.data.mismatches as m (m)}<p class="font-semibold text-warn" role="status">{m}</p>{/each}
        <div class="flex flex-wrap gap-2">
          {#if o.status === 'penawaran'}
            <button class="btn btn-primary" disabled={busy} onclick={() => move(o.dp_required ? 'menunggu_dp' : 'menunggu_desain')}>Pelanggan setuju harga</button>
          {:else if o.status === 'menunggu_dp'}
            <button class="btn btn-primary" onclick={() => start('pay')}>Terima DP</button>
            {#if isOwner()}<button class="btn" disabled={busy} onclick={() => move('menunggu_desain')}>Lanjut tanpa DP</button>{/if}
          {:else if o.status === 'menunggu_desain'}
            <button class="btn btn-primary" disabled={busy} onclick={startProduction}>Mulai produksi</button>
          {:else if o.status === 'produksi' || o.status === 'siap_kirim'}
            {#if o.status === 'produksi'}<a class="btn btn-primary" href={`/admin/kerja?pesanan=${id}`} onclick={(e) => link(e, `/admin/kerja?pesanan=${id}`)}>Catat hasil kerja</a>{/if}
            <button class={['btn', { 'btn-primary': o.status === 'siap_kirim' }]} onclick={() => start('deliver')}>Serahkan barang</button>
          {/if}
          {#if c.phone}<a class="btn" target="_blank" rel="noreferrer" href={waLink(c.phone, `Halo ${c.name}, ini progres pesanan ${o.number}: ${trackUrl}`)}>Kirim tautan lewat WhatsApp</a>{/if}
          <a class="btn" target="_blank" href={`/api/admin/orders/${id}/spk.pdf`}>Cetak SPK</a>
          <a class="btn" target="_blank" href={`/api/admin/orders/${id}/invoice.pdf`}>Cetak nota</a>
        </div>
      </header>

      <section class="card grid gap-3 p-4 sm:p-5" aria-labelledby="barang">
        <h2 id="barang" class="section-title notched pb-3">Barang dan progres</h2>
        {#each data.data.items as item (item.id)}
          <div class="border-b border-line py-3 last:border-b-0">
            <p class="flex flex-wrap justify-between gap-2"><strong>{item.name}, {item.qty} potong</strong><span class="money">{formatIDR(item.subtotal)}</span></p>
            <p class="text-muted">{item.sizes.map((s: any) => `${s.size === 'BADAN' ? 'ukur badan' : s.size}${s.sleeve === 'panjang' ? ' panjang' : ''}: ${s.qty}`).join(', ')}</p>
            {#if item.options.length}<p class="text-muted">{item.options.map((x: any) => x.name).join(', ')}</p>{/if}
            {#if item.note}<p>{item.note}</p>{/if}
            <ul class="mt-2 grid max-w-2xl gap-1.5">
              {#each item.steps as s (s.id)}
                <li class="grid grid-cols-[6rem_minmax(0,1fr)_7rem] items-center gap-3"><span>{s.name}</span><Bar done={s.done} total={item.qty} label={s.name} /><span class="text-right text-sm">{s.done}/{item.qty}{s.rejects ? `, rusak ${s.rejects}` : ''}</span></li>
              {/each}
            </ul>
            {#if item.delivered_qty}<p class="mt-2 font-semibold text-good">Diserahkan {item.delivered_qty} dari {item.qty}</p>{/if}
            {#if item.names.length}
              <details><summary class="link">Daftar nama ({item.names.length})</summary><ol class="grid gap-x-6 sm:grid-cols-2">{#each item.names as n, i (i)}<li class="border-b border-line py-1">{n.name} {n.number} <span class="text-muted">{n.size} {n.sleeve === 'panjang' ? 'panjang' : ''}</span></li>{/each}</ol></details>
            {/if}
            {#if item.measurements.length}
              <details><summary class="link">Ukuran badan ({item.measurements.length})</summary><ul>{#each item.measurements as m, i (i)}<li class="border-b border-line py-1">{m.name || `Orang ${i + 1}`}: dada {m.chest || '-'}, pinggang {m.waist || '-'}, bahu {m.shoulder || '-'}, panjang {m.length || '-'}, lengan {m.arm || '-'} {m.note}</li>{/each}</ul></details>
            {/if}
          </div>
        {/each}
        {#if designable}<a class="btn mt-3" href={`/admin/pesanan/${id}/ubah`} onclick={(e) => link(e, `/admin/pesanan/${id}/ubah`)}>Ubah pesanan</a>{/if}
      </section>

      <section class="card grid gap-3 p-4 sm:p-5" aria-labelledby="desain">
        <h2 id="desain" class="section-title">Desain</h2>
        {#if data.data.files.length}
          {#each data.data.files as f, i (f.id)}
            <div class={['cut flex items-start gap-3 pt-3', { 'opacity-60': i > 0 }]}>
              <a href={`/api/admin/orders/${id}/files/${f.id}`} target="_blank" class="shrink-0 bg-kraft p-1"><img src={`/api/admin/orders/${id}/files/${f.id}`} alt={`Desain versi ${f.version}`} width="112" height="84" loading="lazy" class="h-21 w-28 object-contain" /></a>
              <p><strong>Versi {f.version}</strong> <span class="tag">{f.status === 'menunggu' ? 'Menunggu pelanggan' : f.status === 'disetujui' ? 'Disetujui' : f.status === 'revisi' ? 'Minta revisi' : 'Diganti'}</span>
                {#if f.note}<span class="block text-muted">{f.note}</span>{/if}{#if f.comment}<span class="block text-warn">Pelanggan: {f.comment}</span>{/if}</p>
            </div>
          {/each}
        {:else}
          <p class="text-muted">Belum ada desain. Unggah gambarnya, lalu kirim tautan pesanan supaya pelanggan bisa menyetujui.</p>
        {/if}
        {#if designable}
          <form class="cut grid gap-3 pt-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] sm:items-end" onsubmit={upload}>
            <label class="field">Gambar desain<input class="input py-2" type="file" accept="image/png,image/jpeg,image/webp" required bind:files={file} /></label>
            <label class="field">Keterangan<input class="input" maxlength="300" bind:value={note} /></label>
            <button class="btn" disabled={busy}>Unggah</button>
          </form>
        {/if}
        <p class="flex flex-wrap items-center gap-3 text-sm"><a class="link break-all" href={trackUrl} target="_blank">{trackUrl}</a><button type="button" class="btn" onclick={copy}>Salin</button></p>
      </section>

      <section class="card grid gap-3 p-4 sm:p-5" aria-labelledby="uang">
        <h2 id="uang" class="section-title notched pb-3">Pembayaran</h2>
        <dl class="grid max-w-md gap-1">
          {#if o.discount}<div class="flex justify-between"><dt>Potongan</dt><dd class="money">{formatIDR(o.discount)}</dd></div>{/if}
          <div class="flex justify-between"><dt>Total</dt><dd class="money">{formatIDR(o.total)}</dd></div>
          <div class="flex justify-between"><dt>Dibayar</dt><dd class="money">{formatIDR(data.data.paid)}</dd></div>
          <div class="cut flex justify-between pt-1 text-xl font-bold"><dt>Sisa</dt><dd class="money">{formatIDR(o.status === 'dibatalkan' ? 0 : due)}</dd></div>
        </dl>
        <ul class="border-t border-line">
          {#each data.data.payments as p (p.id)}
            <li class={['flex flex-wrap items-center justify-between gap-x-3 border-b border-line py-1', { 'text-muted line-through': p.voided_at }]}>
              <span>{formatDate(p.date)}, {p.kind === 'dp' ? 'DP' : p.kind}, {p.cash_name}</span>
              <span class="flex items-center gap-3"><span class="money">{formatIDR(p.amount)}</span>{#if !p.voided_at && isManager() && o.status !== 'dibatalkan'}<button class="link min-w-11 justify-center px-2" onclick={() => (voiding = p)}>Batalkan</button>{/if}</span>
            </li>
          {:else}
            <li class="py-3 text-sm text-muted">Belum ada pembayaran tercatat.</li>
          {/each}
        </ul>
        {#if due > 0 && o.status !== 'dibatalkan'}<button class="btn justify-self-start" onclick={() => start('pay')}>Catat pembayaran</button>{/if}
        {#if data.data.deliveries.length}
          <h3 class="mt-2 font-sans text-base font-semibold">Serah terima</h3>
          <ul class="border-t border-line">{#each data.data.deliveries as d (d.id)}<li class="border-b border-line py-2 text-sm">{formatDate(d.date)}: {d.qty} potong senilai <span class="money">{formatIDR(d.gross - d.discount)}</span> {d.note}</li>{/each}</ul>
        {/if}
      </section>

      <section class="card grid gap-3 p-4 sm:p-5" aria-labelledby="bahan">
        <h2 id="bahan" class="section-title notched pb-3">Bahan terpakai{data.data.cost ? ' dan biaya' : ''}</h2>
        <ul>
          {#each data.data.materials as m (m.id)}<li class="flex justify-between gap-3 border-b border-line py-2"><span>{formatDate(m.date)}, {m.material_name} {qtyText(-m.qty, m.unit)}</span>{#if data.data.cost}<span class="money">{formatIDR(-m.value)}</span>{/if}</li>
          {:else}<li class="py-2 text-sm text-muted">Belum ada bahan yang dicatat.</li>{/each}
        </ul>
        {#if open && o.status !== 'penawaran'}<button class="btn justify-self-start" onclick={() => start('material')}>Pakai bahan</button>{/if}
        {#if data.data.cost}
          {const spent = $derived(data.data.cost.wages + data.data.cost.materials)}
          <dl class="max-w-md rounded-lg bg-kraft p-3">
            <div class="flex justify-between"><dt>Bahan</dt><dd class="money">{formatIDR(data.data.cost.materials)}</dd></div>
            <div class="flex justify-between"><dt>Upah borongan</dt><dd class="money">{formatIDR(data.data.cost.wages)}</dd></div>
            <div class="flex justify-between border-t border-ink pt-1 font-bold"><dt>Harga jual dikurangi biaya</dt><dd class="money">{formatIDR(o.total - spent)}</dd></div>
          </dl>
        {/if}
      </section>

      {#if isManager() && open && !data.data.deliveries.length}
        <button class="link justify-self-start text-bad" onclick={() => start('cancel')}>Batalkan pesanan</button>
      {/if}
    {/if}
  </Load>
</div>

{#if modal === 'pay'}
  <Modal title="Catat pembayaran" onClose={() => (modal = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => post('/payments', pay), 'Pembayaran tercatat.'); }}>
      <p>Sisa tagihan <strong class="money">{formatIDR(due)}</strong></p>
      <label class="field">Nominal<MoneyInput bind:value={pay.amount} required /></label>
      <label class="field">Diterima di<select class="input" bind:value={pay.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={pay.date} /></label>
      <button class="btn btn-primary" disabled={busy}>Simpan pembayaran</button>
    </form>
  </Modal>
{:else if modal === 'deliver'}
  <Modal title="Serahkan barang" onClose={() => (modal = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => post('/deliveries', { date: deliver.date, note: deliver.note, request_key: deliver.request_key, lines: Object.entries(deliver.qty).map(([item_id, qty]) => ({ item_id: Number(item_id), qty })) }), 'Serah terima tercatat.'); }}>
      {#each data.data.items as item (item.id)}
        <label class="field">{item.name}, siap {finished(item) - item.delivered_qty} potong<input class="input" type="number" inputmode="numeric" min="0" max={finished(item) - item.delivered_qty} bind:value={deliver.qty[item.id]} /></label>
      {/each}
      <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={deliver.date} /></label>
      <label class="field">Catatan<input class="input" maxlength="250" placeholder="Diambil siapa atau dikirim lewat apa" bind:value={deliver.note} /></label>
      <button class="btn btn-primary" disabled={busy}>Simpan serah terima</button>
    </form>
  </Modal>
{:else if modal === 'material'}
  <Modal title="Pakai bahan" onClose={() => (modal = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => post('/materials', { material_id: use.material_id, date: use.date, request_key: use.request_key, qty: parseQty(use.text, material?.unit ?? '') }), 'Bahan tercatat.'); }}>
      <label class="field">Bahan<select class="input" required bind:value={use.material_id}><option value={0} disabled>Pilih bahan</option>{#each materials as m (m.id)}<option value={m.id}>{m.name}, stok {m.unit === 'm' ? metres(m.qty) : m.qty} {m.unit}</option>{/each}</select></label>
      <label class="field">Jumlah {material ? `(${material.unit})` : ''}<input class="input" required inputmode="decimal" bind:value={use.text} /></label>
      <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={use.date} /></label>
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{:else if modal === 'override'}
  <Modal title="Desain belum disetujui" onClose={() => (modal = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); move('produksi', reason); }}>
      <p>Pelanggan belum menyetujui desain. Kalau tetap mulai, alasannya tersimpan di pesanan.</p>
      <label class="field">Alasan<textarea class="input" rows="3" required minlength="5" maxlength="300" bind:value={reason}></textarea></label>
      <button class="btn btn-primary" disabled={busy}>Tetap mulai produksi</button>
    </form>
  </Modal>
{:else if modal === 'cancel'}
  <Modal title="Batalkan pesanan?" onClose={() => (modal = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => post('/cancel', cancel), 'Pesanan dibatalkan.'); }}>
      <p>Upah yang sudah dikerjakan tetap harus dibayar. Biaya bahan dan upah dicatat sebagai kerugian.</p>
      <label class="field">Alasan<input class="input" required maxlength="300" bind:value={cancel.reason} /></label>
      {#if data.data.paid}
        <label class="field">Uang muka {formatIDR(data.data.paid)}<select class="input" bind:value={cancel.money}><option value="kembali">Dikembalikan ke pelanggan</option><option value="hangus">Hangus, jadi pendapatan lain</option></select></label>
        {#if cancel.money === 'kembali'}<label class="field">Dikembalikan dari<select class="input" bind:value={cancel.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>{/if}
      {/if}
      <button class="btn btn-primary" disabled={busy}>Ya, batalkan pesanan</button>
    </form>
  </Modal>
{/if}
{#if voiding}
  <Modal title="Batalkan pembayaran?" onClose={() => (voiding = null)}>
    <p class="mb-4">{formatIDR(voiding.amount)} tanggal {formatDate(voiding.date)}. Riwayatnya tetap tersimpan.</p>
    <button class="btn btn-primary w-full" disabled={busy} onclick={() => run(() => api.post(`/api/admin/payments/${voiding.id}/void`), 'Pembayaran dibatalkan.')}>Ya, batalkan</button>
  </Modal>
{/if}
