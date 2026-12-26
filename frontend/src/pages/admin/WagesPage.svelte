<script lang="ts">
  import { api, query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { cashAccounts, defaultBranch, hasBranches, session } from '../../lib/session.svelte';
  import { addDays, requestKey, resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Worker { id: number; branch_id: number; name: string; phone: string; is_active: boolean; unpaid: number; advance: number; since: string }
  interface Payroll { id: number; number: string; worker_name: string; date: string; gross: number; deduction: number; net: number }
  const workers = resource<{ workers: Worker[] }>(() => `/api/admin/workers${query({ branch_id: session.branchId })}`);
  let page = $state(1);
  const history = resource<{ payrolls: Payroll[]; meta: PageMeta }>(() => `/api/admin/payrolls${query({ page, branch_id: session.branchId })}`);

  let paying = $state<Worker | null>(null);
  let lending = $state<Worker | null>(null);
  let editing = $state<{ id: number; branch_id: number; name: string; phone: string; is_active: boolean } | null>(null);
  let pay = $state({ from: '', to: '', date: '', deduction: 0, cash_account_id: 0 });
  let loan = $state({ amount: 0, cash_account_id: 0, date: '', note: '', request_key: '' });
  let slip = $state(0);
  let busy = $state(false);

  const preview = resource<{ logs: { id: number; date: string; number: string; step: string; qty: number; amount: number }[]; gross: number; advance: number }>(
    () => (paying && pay.from && pay.to ? `/api/admin/workers/${paying.id}/unpaid${query({ from: pay.from, to: pay.to })}` : null),
  );
  const total = $derived(workers.data?.workers.reduce((s, w) => s + w.unpaid, 0) ?? 0);

  function startPay(w: Worker) {
    pay = { from: w.since || addDays(today(), -6), to: today(), date: today(), deduction: 0, cash_account_id: cashAccounts()[0]?.id ?? 0 };
    preview.data = null;
    paying = w;
  }

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      paying = lending = editing = null;
      notify(done);
      workers.reload();
      history.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-6">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <div><h1 class="page-title">Upah dan kasbon</h1><p class="text-muted">Pekerja borongan belum dibayar <strong class="money">{formatIDR(total)}</strong></p></div>
    <button class="btn" onclick={() => (editing = { id: 0, branch_id: defaultBranch(), name: '', phone: '', is_active: true })}>Tambah pekerja</button>
  </header>
  {#if slip}<p class="card border-good p-3"><a class="link" target="_blank" href={`/api/admin/payrolls/${slip}/slip.pdf`}>Cetak slip upah yang baru dibayar</a></p>{/if}

  <Load loading={workers.loading && !workers.data} error={workers.error} empty={!workers.data?.workers.length} emptyText="Belum ada pekerja borongan." retry={workers.reload}>
    <ul class="card divide-y divide-line overflow-hidden">
      {#each workers.data?.workers ?? [] as w (w.id)}
        <li class={['grid gap-2 px-4 py-3 md:grid-cols-[minmax(0,1fr)_10rem_10rem_auto] md:items-center', { 'opacity-60': !w.is_active }]}>
          <span><strong>{w.name}</strong>{#if hasBranches()}<span class="block text-sm text-muted">{session.branches.find((b) => b.id === w.branch_id)?.name}</span>{/if}</span>
          <span><span class="text-sm text-muted">Upah belum dibayar</span><strong class="money block">{formatIDR(w.unpaid)}</strong></span>
          <span><span class="text-sm text-muted">Sisa kasbon</span><strong class={['money block', { 'text-warn': w.advance > 0 }]}>{formatIDR(w.advance)}</strong></span>
          <span class="flex flex-wrap items-center gap-2">
            <button class="btn btn-primary" disabled={!w.unpaid} onclick={() => startPay(w)}>Bayar upah</button>
            <button class="btn" onclick={() => { loan = { amount: 0, cash_account_id: cashAccounts()[0]?.id ?? 0, date: today(), note: '', request_key: requestKey() }; lending = w; }}>Kasbon</button>
            <button class="link min-w-11 justify-center px-2" onclick={() => (editing = { ...w })}>Ubah</button>
          </span>
        </li>
      {/each}
    </ul>
  </Load>

  <section class="card overflow-hidden" aria-labelledby="slip">
    <h2 id="slip" class="section-title border-b border-line px-4 py-3">Upah yang sudah dibayar</h2>
    <Load loading={history.loading && !history.data} error={history.error} empty={!history.data?.payrolls.length} emptyText="Belum ada pembayaran upah." retry={history.reload}>
      <ul class="divide-y divide-line">
        {#each history.data?.payrolls ?? [] as p (p.id)}
          <li class="flex flex-wrap items-center justify-between gap-x-3 px-4 py-2">
            <span><strong>{p.worker_name}</strong>, {formatDate(p.date)}<span class="block text-sm text-muted">{p.number}{p.deduction ? `, potong kasbon ${formatIDR(p.deduction)}` : ''}</span></span>
            <span class="flex items-center gap-3"><span class="money">{formatIDR(p.net)}</span><a class="link min-w-11 justify-center px-2" target="_blank" href={`/api/admin/payrolls/${p.id}/slip.pdf`}>Slip</a></span>
          </li>
        {/each}
      </ul>
      {#if history.data}<Pagination meta={history.data.meta} onChange={(x) => (page = x)} />{/if}
    </Load>
  </section>
</div>

{#if paying}
  <Modal title={`Bayar upah ${paying.name}`} onClose={() => (paying = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); const w = paying!; run(async () => { slip = (await api.post<{ id: number }>(`/api/admin/workers/${w.id}/payrolls`, pay)).id; }, 'Upah dibayar.'); }}>
      <div class="grid grid-cols-2 gap-3">
        <label class="field">Kerja dari<input class="input" type="date" required bind:value={pay.from} /></label>
        <label class="field">Sampai<input class="input" type="date" required max={today()} bind:value={pay.to} /></label>
      </div>
      <Load loading={preview.loading} error={preview.error} empty={!preview.data?.logs.length} emptyText="Tidak ada upah yang belum dibayar pada periode ini." retry={preview.reload}>
        <ul class="max-h-48 overflow-y-auto border-y border-line text-base">
          {#each preview.data?.logs ?? [] as l (l.id)}<li class="flex justify-between gap-3 border-b border-line py-1"><span>{formatDate(l.date, { day: 'numeric', month: 'short' })} {l.step} {l.qty}</span><span class="money">{formatIDR(l.amount)}</span></li>{/each}
        </ul>
        <p class="flex justify-between"><span>Upah</span><strong class="money">{formatIDR(preview.data?.gross)}</strong></p>
        {#if preview.data?.advance}<label class="field">Potong kasbon (sisa {formatIDR(preview.data.advance)})<MoneyInput bind:value={pay.deduction} /></label>{/if}
        <p class="cut flex justify-between pt-2 text-xl"><span>Dibayarkan</span><strong class="money">{formatIDR((preview.data?.gross ?? 0) - pay.deduction)}</strong></p>
      </Load>
      <label class="field">Dibayar dari<select class="input" bind:value={pay.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <button class="btn btn-primary" disabled={busy || !preview.data?.gross}>Bayar upah</button>
    </form>
  </Modal>
{/if}
{#if lending}
  <Modal title={`Kasbon ${lending.name}`} onClose={() => (lending = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); const w = lending!; run(() => api.post(`/api/admin/workers/${w.id}/advances`, loan), 'Kasbon tercatat.'); }}>
      <label class="field">Nominal<MoneyInput bind:value={loan.amount} required /></label>
      <label class="field">Diambil dari<select class="input" bind:value={loan.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
      <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={loan.date} /></label>
      <label class="field">Keperluan<input class="input" maxlength="250" bind:value={loan.note} /></label>
      <button class="btn btn-primary" disabled={busy}>Simpan kasbon</button>
    </form>
  </Modal>
{/if}
{#if editing}
  <Modal title={editing.id ? 'Ubah pekerja borongan' : 'Tambah pekerja borongan'} onClose={() => (editing = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); const w = editing!; run(() => (w.id ? api.put(`/api/admin/workers/${w.id}`, w) : api.post('/api/admin/workers', w)), 'Pekerja tersimpan.'); }}>
      <label class="field">Nama<input class="input" required maxlength="80" bind:value={editing.name} /></label>
      <label class="field">Telepon<input class="input" type="tel" maxlength="20" bind:value={editing.phone} /></label>
      {#if editing.id}<label class="check"><input type="checkbox" bind:checked={editing.is_active} />Masih bekerja</label>{:else}<BranchSelect bind:value={editing.branch_id} />{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
