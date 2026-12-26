<script lang="ts">
  import { api, query, type Branch, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, monthStart, today } from '../../lib/format';
  import { cashAccounts, defaultBranch, hasBranches, isManager, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import DateRange from '../../components/DateRange.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Entry { id: number; branch_id: number; direction: 'in' | 'out'; date: string; amount: number; description: string; voided_at: string | null; account_name: string; cash_name: string; branch_name: string }

  let from = $state(monthStart());
  let to = $state(today());
  let page = $state(1);
  let version = $state(0);
  let loading = $state(true);
  let error = $state('');
  let entries = $state<Entry[]>([]);
  let totals = $state({ in: 0, out: 0 });
  let meta = $state<PageMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let open = $state<'in' | 'out' | 'transfer' | null>(null);
  let voiding = $state<Entry | null>(null);
  let busy = $state(false);
  let form = $state({ branch_id: 0, date: '', account_id: 0, cash_account_id: 0, amount: 0, description: '' });
  let move = $state({ from_branch_id: 0, to_branch_id: 0, from_account_id: 0, to_account_id: 0, date: '', amount: 0, note: '' });

  const categories = $derived(
    session.accounts.filter((a) => a.quick_entry && a.is_active && (open === 'in' ? a.type !== 'expense' && a.type !== 'asset' && a.system_key !== 'drawing' : a.type !== 'revenue' && a.system_key !== 'capital')),
  );
  const destinations = $derived<Branch[]>(session.branches.filter((b) => b.is_active));

  $effect(() => {
    const url = `/api/admin/cash${query({ from, to, page, branch_id: session.branchId, v: version })}`;
    let current = true;
    loading = true;
    error = '';
    api.get<{ entries: Entry[]; money_in: number; money_out: number; meta: PageMeta }>(url)
      .then((res) => {
        if (!current) return;
        entries = res.entries;
        totals = { in: res.money_in, out: res.money_out };
        meta = res.meta;
        error = '';
      })
      .catch((err) => { if (current) error = err instanceof Error ? err.message : 'Gagal memuat catatan kas.'; })
      .finally(() => current && (loading = false));
    return () => { current = false; };
  });

  function start(kind: 'in' | 'out' | 'transfer') {
    open = kind;
    const branch = defaultBranch();
    const [first, second] = cashAccounts();
    form = { branch_id: branch, date: today(), account_id: 0, cash_account_id: first?.id ?? 0, amount: 0, description: '' };
    move = { from_branch_id: branch, to_branch_id: branch, from_account_id: first?.id ?? 0, to_account_id: second?.id ?? first?.id ?? 0, date: today(), amount: 0, note: '' };
  }

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      open = null;
      voiding = null;
      version++;
      notify(done);
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  function save(e: SubmitEvent) {
    e.preventDefault();
    if (open === 'transfer') run(() => api.post('/api/admin/transfers', move), 'Pindah kas tercatat.');
    else run(() => api.post('/api/admin/cash', { ...form, direction: open }), 'Catatan kas tersimpan.');
  }
</script>

<section class="grid gap-5">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Uang masuk & keluar</h1>
    <div class="flex flex-wrap gap-2">
      <button class="btn btn-primary" onclick={() => start('out')}>Catat keluar</button>
      <button class="btn" onclick={() => start('in')}>Catat masuk</button>
      {#if isManager()}<button class="btn" onclick={() => start('transfer')}>Pindah kas</button>{/if}
    </div>
  </header>
  <DateRange bind:from bind:to />
  <p class="text-sm text-muted">Hanya catatan manual. Pembayaran pesanan masuk ke pembukuan secara otomatis.</p>
  <dl class="card grid grid-cols-2 divide-x divide-line">
    <div class="p-4"><dt class="text-sm text-muted">Masuk</dt><dd class="money text-xl font-semibold text-good">{formatIDR(totals.in)}</dd></div>
    <div class="p-4"><dt class="text-sm text-muted">Keluar</dt><dd class="money text-xl font-semibold text-bad">{formatIDR(totals.out)}</dd></div>
  </dl>

  <Load loading={loading && entries.length === 0} {error} empty={entries.length === 0} emptyText="Belum ada catatan pada tanggal ini." retry={() => (version++)}>
  <div class="card overflow-hidden" aria-busy={loading}>
    <ul class="divide-y divide-line">
      {#each entries as entry (entry.id)}
        <li class={`flex items-center justify-between gap-3 p-4 ${entry.voided_at ? 'text-muted line-through' : ''}`}>
          <div class="min-w-0">
            <p class="font-medium">{entry.description || entry.account_name}</p>
            <p class="text-sm text-muted">{formatDate(entry.date)}, {entry.account_name}, {entry.cash_name}{hasBranches() ? `, ${entry.branch_name}` : ''}</p>
          </div>
          <div class="flex shrink-0 flex-col items-end">
            <span class={`money font-semibold ${entry.voided_at ? '' : entry.direction === 'in' ? 'text-good' : 'text-bad'}`}>{entry.direction === 'in' ? '+' : '−'}{formatIDR(entry.amount)}</span>
            {#if isManager() && !entry.voided_at}<button class="inline-flex min-h-11 min-w-11 items-center justify-center px-2 text-sm underline" onclick={() => (voiding = entry)}>Batalkan</button>{/if}
          </div>
        </li>
      {/each}
    </ul>
    <Pagination {meta} onChange={(p) => (page = p)} />
  </div>
  </Load>
</section>

{#if open}
  <Modal title={open === 'in' ? 'Catat uang masuk' : open === 'out' ? 'Catat uang keluar' : 'Pindah kas'} onClose={() => (open = null)}>
    <form class="grid gap-4" onsubmit={save}>
      {#if open === 'transfer'}
        <label class="field">Nominal<MoneyInput bind:value={move.amount} required /></label>
        <BranchSelect bind:value={move.from_branch_id} label="Dari cabang" />
        <label class="field">Dari kas<select class="input" bind:value={move.from_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
        {#if hasBranches()}
          <label class="field">Ke cabang<select class="input" bind:value={move.to_branch_id}>{#each destinations as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>
        {/if}
        <label class="field">Ke kas<select class="input" bind:value={move.to_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
        <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={move.date} /></label>
        <label class="field">Catatan<input class="input" maxlength="250" bind:value={move.note} /></label>
      {:else}
        <label class="field">Nominal<MoneyInput bind:value={form.amount} required /></label>
        <label class="field">Untuk apa
          <select class="input" required bind:value={form.account_id}>
            <option value={0} disabled>Pilih kategori</option>
            {#each categories as a (a.id)}<option value={a.id}>{a.name}</option>{/each}
          </select>
        </label>
        <label class="field">{open === 'in' ? 'Masuk ke' : 'Dibayar dari'}<select class="input" bind:value={form.cash_account_id}>{#each cashAccounts() as a (a.id)}<option value={a.id}>{a.name}</option>{/each}</select></label>
        <label class="field">Keterangan<input class="input" maxlength="250" bind:value={form.description} /></label>
        <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={form.date} /></label>
        <BranchSelect bind:value={form.branch_id} />
      {/if}
      <button class="btn btn-primary" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan'}</button>
    </form>
  </Modal>
{/if}

{#if voiding}
  <Modal title="Batalkan catatan?" onClose={() => (voiding = null)}>
    <p class="mb-4">{voiding.description || voiding.account_name}, {formatIDR(voiding.amount)}. Riwayatnya tetap tersimpan, dan saldo kas dikembalikan.</p>
    <button class="btn btn-primary w-full" disabled={busy} onclick={() => run(() => api.post(`/api/admin/cash/${voiding!.id}/void`), 'Catatan dibatalkan.')}>Ya, batalkan</button>
  </Modal>
{/if}
