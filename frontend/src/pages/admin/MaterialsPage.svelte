<script lang="ts">
  import { api } from '../../lib/api';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { activeBranches, cashAccounts, defaultBranch, hasBranches, isManager, session } from '../../lib/session.svelte';
  import { parseQty, qtyText, requestKey, resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';

  interface Stock { branch_id: number; branch_name: string; id: number; name: string; unit: string; min_qty: number; qty: number; value: number }
  interface Move { id: number; branch_id: number; branch_name?: string; order_number?: string; date: string; kind: string; qty: number; value: number; paid: number; material_name: string; unit: string; note: string }
  const data = resource<{ stocks: Stock[]; moves: Move[]; debts: Move[] }>(() => `/api/admin/materials${session.branchId ? `?branch_id=${session.branchId}` : ''}`);

  const kinds: Record<string, string> = { beli: 'Beli', pakai: 'Dipakai', koreksi: 'Koreksi', kirim: 'Pindah keluar', terima: 'Pindah masuk' };
  const titles = { beli: 'Beli bahan', koreksi: 'Koreksi stok', pindah: 'Pindah ke cabang lain', baru: 'Bahan baru', ubah: 'Ubah bahan' };
  let mode = $state<keyof typeof titles | null>(null);
  let paying = $state<Move | null>(null);
  let busy = $state(false);
  let onlyLow = $state(false);
  let form = $state({ branch_id: 0, to_branch_id: 0, material_id: 0, date: '', text: '', total: 0, cash_account_id: 0, on_credit: false, note: '', direction: -1, request_key: '' });
  let material = $state({ id: 0, name: '', unit: 'm', min: '' });
  let settle = $state({ amount: 0, cash_account_id: 0, date: '' });

  const names = $derived([...new Map((data.data?.stocks ?? []).map((s) => [s.id, s])).values()]);
  const chosen = $derived(names.find((m) => m.id === form.material_id));
  const rows = $derived((data.data?.stocks ?? []).filter((s) => !onlyLow || s.qty < s.min_qty));
  const low = $derived((data.data?.stocks ?? []).filter((s) => s.qty < s.min_qty).length);

  function start(kind: keyof typeof titles, stock?: Stock) {
    const branch = defaultBranch();
    form = { branch_id: branch, to_branch_id: activeBranches().find((b) => b.id !== branch)?.id ?? 0, material_id: 0, date: today(), text: '', total: 0, cash_account_id: cashAccounts()[0]?.id ?? 0, on_credit: false, note: '', direction: -1, request_key: requestKey() };
    if (kind === 'ubah' && stock) {
      material = { id: stock.id, name: stock.name, unit: stock.unit, min: stock.min_qty ? String(stock.unit === 'm' ? stock.min_qty / 100 : stock.min_qty) : '' };
    } else {
      material = { id: 0, name: '', unit: 'm', min: '' };
    }
    mode = kind;
  }

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      mode = null;
      paying = null;
      data.reload();
      notify(done);
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  function save(e: SubmitEvent) {
    e.preventDefault();
    if (mode === 'baru') return run(() => api.post('/api/admin/materials', { name: material.name, unit: material.unit, min_qty: parseQty(material.min, material.unit) }), 'Bahan ditambahkan.');
    if (mode === 'ubah') return run(() => api.put(`/api/admin/materials/${material.id}`, { name: material.name, min_qty: parseQty(material.min, material.unit) }), 'Bahan diperbarui.');
    const qty = parseQty(form.text, chosen?.unit ?? '');
    const path = mode === 'beli' ? 'purchase' : mode === 'koreksi' ? 'adjust' : 'transfer';
    run(() => api.post(`/api/admin/materials/${path}`, { ...form, qty: mode === 'koreksi' ? qty * form.direction : qty }), 'Stok diperbarui.');
  }
</script>

<div class="grid gap-6">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Stok bahan</h1>
    {#if isManager()}
      <div class="flex flex-wrap gap-2">
        <button class="btn btn-primary" onclick={() => start('beli')}>Beli bahan</button>
        <button class="btn" onclick={() => start('koreksi')}>Koreksi</button>
        {#if hasBranches()}<button class="btn" onclick={() => start('pindah')}>Pindah cabang</button>{/if}
        <button class="btn" onclick={() => start('baru')}>Bahan baru</button>
      </div>
    {/if}
  </header>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.stocks.length} emptyText="Belum ada bahan." retry={data.reload}>
    <label class="check"><input type="checkbox" bind:checked={onlyLow} />Hanya yang menipis ({low})</label>
    <ul class="card divide-y divide-line overflow-hidden">
      {#each rows as s (`${s.id}-${s.branch_id}`)}
        <li class="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5">
          <span><strong>{s.name}</strong>{#if hasBranches()}<span class="block text-sm text-muted">{s.branch_name}</span>{/if}</span>
          <span class="flex items-center gap-3">
            <span class="text-right"><strong class="money">{qtyText(s.qty, s.unit)}</strong>
              {#if s.qty < s.min_qty}<span class="tag ml-2 border-warn text-warn">Menipis</span>{/if}
              {#if isManager()}<span class="money block text-sm text-muted">{formatIDR(s.value)}</span>{/if}</span>
            {#if isManager()}<button type="button" class="link min-w-11 justify-center px-2" onclick={() => start('ubah', s)}>Ubah</button>{/if}
          </span>
        </li>
      {:else}<li class="p-4 text-muted">Tidak ada bahan yang menipis.</li>{/each}
    </ul>

    {#if data.data?.debts.length}
      <section class="card overflow-hidden" aria-labelledby="utang">
        <h2 id="utang" class="section-title border-b border-line px-4 py-3">Utang ke pemasok</h2>
        <ul class="divide-y divide-line">
          {#each data.data.debts as d (d.id)}
            <li class="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5"><span><strong>{d.material_name}</strong>, {formatDate(d.date)}{hasBranches() && d.branch_name ? `, ${d.branch_name}` : ''}<span class="money block text-sm text-muted">sisa {formatIDR(d.value - d.paid)}</span></span>
              <button class="btn" onclick={() => { settle = { amount: d.value - d.paid, cash_account_id: cashAccounts()[0]?.id ?? 0, date: today() }; paying = d; }}>Bayar</button></li>
          {/each}
        </ul>
      </section>
    {/if}

    <section class="card overflow-hidden" aria-labelledby="gerak">
      <h2 id="gerak" class="section-title border-b border-line px-4 py-3">Pergerakan terakhir</h2>
      <ul class="divide-y divide-line">
        {#each data.data?.moves ?? [] as m (m.id)}
          <li class="flex justify-between gap-3 px-4 py-2.5">
            <span class="min-w-0"><strong>{kinds[m.kind] ?? m.kind}</strong> {m.material_name}
              <span class="block text-sm text-muted">{[formatDate(m.date), hasBranches() ? m.branch_name : '', m.order_number, m.note].filter(Boolean).join(' · ')}</span>
            </span>
            <span class="money shrink-0 font-semibold">{m.qty > 0 ? '+' : ''}{qtyText(m.qty, m.unit)}</span>
          </li>
        {:else}<li class="p-4 text-muted">Belum ada pergerakan stok.</li>{/each}
      </ul>
    </section>
  </Load>
</div>

{#if mode}
  <Modal title={titles[mode]} onClose={() => (mode = null)}>
    <form class="grid gap-4" onsubmit={save}>
      {#if mode === 'baru' || mode === 'ubah'}
        <label class="field">Nama bahan<input class="input" required maxlength="60" bind:value={material.name} /></label>
        {#if mode === 'baru'}
          <label class="field">Satuan<select class="input" bind:value={material.unit}><option value="m">meter</option><option value="pcs">pcs</option><option value="cone">cone</option><option value="kg">kg</option><option value="roll">roll</option></select></label>
        {:else}
          <p class="text-sm text-muted">Satuan: <strong class="text-ink">{material.unit}</strong> (tidak bisa diubah).</p>
        {/if}
        <label class="field">Ingatkan kalau di bawah ({material.unit})<input class="input" inputmode="decimal" bind:value={material.min} /></label>
      {:else}
        <label class="field">Bahan<select class="input" required bind:value={form.material_id}><option value={0} disabled>Pilih bahan</option>{#each names as m (m.id)}<option value={m.id}>{m.name}</option>{/each}</select></label>
        <BranchSelect bind:value={form.branch_id} label={mode === 'pindah' ? 'Dari cabang' : 'Cabang'} />
        {#if mode === 'pindah'}<label class="field">Ke cabang<select class="input" bind:value={form.to_branch_id}>{#each activeBranches() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>{/if}
        {#if mode === 'koreksi'}<label class="field">Hasil hitung fisik<select class="input" bind:value={form.direction}><option value={-1}>Stok berkurang</option><option value={1}>Stok bertambah</option></select></label>{/if}
        <label class="field">Jumlah {chosen ? `(${chosen.unit})` : ''}<input class="input" required inputmode="decimal" bind:value={form.text} /></label>
        {#if mode === 'beli'}
          <label class="field">Total harga beli<MoneyInput bind:value={form.total} required /></label>
          <label class="check"><input type="checkbox" bind:checked={form.on_credit} />Belum dibayar ke pemasok</label>
          {#if !form.on_credit}<label class="field">Dibayar dari<select class="input" bind:value={form.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>{/if}
        {/if}
        <label class="field">{mode === 'koreksi' ? 'Alasan' : 'Catatan'}<input class="input" maxlength="250" required={mode === 'koreksi'} bind:value={form.note} /></label>
        <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={form.date} /></label>
      {/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
{#if paying}
  <Modal title="Bayar utang bahan" onClose={() => (paying = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => api.post(`/api/admin/materials/purchase/${paying!.id}/pay`, settle), 'Utang dibayar.'); }}>
      <label class="field">Nominal<MoneyInput bind:value={settle.amount} required /></label>
      <label class="field">Dibayar dari<select class="input" bind:value={settle.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={settle.date} /></label>
      <button class="btn btn-primary" disabled={busy}>Bayar</button>
    </form>
  </Modal>
{/if}
