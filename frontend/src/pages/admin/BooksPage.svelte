<script lang="ts">
  import { untrack } from 'svelte';
  import { api, query, type Account, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, monthStart, prevMonth, today } from '../../lib/format';
  import { defaultBranch, hasBranches, isOwner, loadWorkspace, session } from '../../lib/session.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import DateRange from '../../components/DateRange.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Row { code: string; name: string; amount: number }
  interface Reports {
    profit_loss: { revenue: Row[]; expenses: Row[]; total_revenue: number; total_expense: number; net_profit: number };
    balance_sheet: { assets: Row[]; liabilities: Row[]; equity: Row[]; retained_earnings: number; total_assets: number; total_liabilities: number; total_equity: number };
    cash_flow: { opening: number; rows: (Row & { section: string })[]; net: number; closing: number };
  }
  interface Journal { id: number; number: string; date: string; description: string; source_type: string; reversal_of: number | null; branch_name: string; total: number; reversed: boolean }
  interface JournalLine { id: number; account_code: string; account_name: string; debit: number; credit: number }
  interface Ledger { account: Account; opening: number; closing: number; rows: { entry_id: number; date: string; number: string; description: string; debit: number; credit: number; balance: number }[] }

  const tabs = [
    ['profit', 'Untung rugi'], ['balance', 'Neraca'], ['cash', 'Arus kas'], ['ledger', 'Buku besar'], ['journal', 'Jurnal'], ['accounts', 'Daftar akun'], ['closing', 'Tutup buku'],
  ] as const;
  const sections: Record<string, string> = { operating: 'Usaha sehari-hari', investing: 'Peralatan', financing: 'Modal & pinjaman' };
  const types: Record<string, string> = { asset: 'Aset', liability: 'Utang', equity: 'Modal', revenue: 'Pendapatan', expense: 'Biaya' };

  let tab = $state<(typeof tabs)[number][0]>('profit');
  let from = $state(monthStart());
  let to = $state(today());
  let version = $state(0);
  let page = $state(1);
  let loading = $state(false);
  let error = $state('');
  let busy = $state(false);
  let reports = $state<Reports | null>(null);
  let ledger = $state<Ledger | null>(null);
  let accountId = $state(session.accounts[0]?.id ?? 0);
  let journals = $state<Journal[]>([]);
  let meta = $state<PageMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let detail = $state<{ journal: Journal; lines: JournalLine[] } | null>(null);
  let closings = $state<{ month: string; closed_at: string }[]>([]);
  let closeMonth = $state('');
  let journalForm = $state<{ branch_id: number; date: string; description: string; lines: { account_id: number; debit: number; credit: number }[] } | null>(null);
  let accountForm = $state<{ id: number; code: string; name: string; type: string; is_cash: boolean; quick_entry: boolean; is_active: boolean } | null>(null);

  const debit = $derived(journalForm?.lines.reduce((sum, l) => sum + l.debit, 0) ?? 0);
  const credit = $derived(journalForm?.lines.reduce((sum, l) => sum + l.credit, 0) ?? 0);

  $effect(() => {
    const range = { from, to, branch_id: session.branchId, v: version };
    const active = tab;
    let current = true;
    const load = async () => {
      if (active === 'ledger') {
        if (!accountId && session.accounts[0]) accountId = session.accounts[0].id;
        if (!accountId) return;
        const res = await api.get<Ledger>(`/api/admin/ledger${query({ ...range, account_id: accountId })}`);
        if (current) ledger = res;
      } else if (active === 'journal') {
        const res = await api.get<{ journals: Journal[]; meta: PageMeta }>(`/api/admin/journals${query({ ...range, page })}`);
        if (current) ({ journals, meta } = res);
      } else if (active === 'closing') {
        const res = await api.get<{ closings: typeof closings }>('/api/admin/closings');
        if (current) closings = res.closings;
      } else if (active !== 'accounts') {
        const res = await api.get<Reports>(`/api/admin/reports${query(range)}`);
        if (current) reports = res;
      }
    };
    untrack(() => { loading = true; error = ''; });
    load()
      .catch((err) => { if (current) error = err instanceof Error ? err.message : 'Gagal memuat laporan.'; })
      .finally(() => { if (current) loading = false; });
    return () => { current = false; };
  });

  async function run(action: () => Promise<unknown>, done: string) {
    busy = true;
    try {
      await action();
      journalForm = null;
      accountForm = null;
      detail = null;
      version++;
      notify(done);
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  async function show(id: number) {
    try {
      detail = await api.get(`/api/admin/journals/${id}`);
    } catch (err) {
      notifyError(err);
    }
  }

  function saveAccount(e: SubmitEvent) {
    e.preventDefault();
    const form = accountForm!;
    run(async () => {
      await (form.id ? api.put(`/api/admin/accounts/${form.id}`, form) : api.post('/api/admin/accounts', form));
      await loadWorkspace();
    }, 'Akun tersimpan.');
  }
</script>

{#snippet lines(title: string, rows: Row[], total: number)}
  <h2 class="px-4 pt-4 font-sans text-base font-semibold">{title}</h2>
  <dl class="px-4 pb-3">
    {#each rows as row (row.code)}
      <div class="flex justify-between gap-4 py-2"><dt>{row.name}</dt><dd class="money">{formatIDR(row.amount)}</dd></div>
    {:else}
      <p class="py-2 text-sm text-muted">Belum ada.</p>
    {/each}
    <div class="flex justify-between gap-4 border-t border-line py-2 font-semibold"><dt>Total {title.toLowerCase()}</dt><dd class="money">{formatIDR(total)}</dd></div>
  </dl>
{/snippet}

<section class="grid gap-5">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Pembukuan</h1>
    <a class="btn" href={`/api/admin/journals/export${query({ from, to, branch_id: session.branchId })}`} download>Unduh untuk Excel</a>
  </header>
  <div class="-mx-4 flex gap-1 overflow-x-auto px-4" role="tablist" aria-label="Laporan">
    {#each tabs as [key, label] (key)}
      <button role="tab" aria-selected={tab === key} class={`min-h-11 shrink-0 border-b-2 px-3 text-sm font-medium ${tab === key ? 'border-accent' : 'border-transparent text-muted'}`} onclick={() => { tab = key; page = 1; }}>{label}</button>
    {/each}
  </div>
  {#if tab !== 'accounts' && tab !== 'closing'}<DateRange bind:from bind:to showFrom={tab !== 'balance'} />{/if}

  <Load
    loading={loading && (
      (tab === 'profit' || tab === 'balance' || tab === 'cash') ? !reports
      : tab === 'ledger' ? !ledger
      : tab === 'journal' ? !journals.length
      : tab === 'closing' ? !closings.length
      : false
    )}
    error={tab !== 'accounts' ? error : ''}
    retry={() => (version++)}
  >
  <div aria-busy={loading} class="grid gap-4">
    {#if tab === 'profit' && reports}
      {const report = $derived(reports.profit_loss)}
      <div class="card">
        {@render lines('Pendapatan', report.revenue, report.total_revenue)}
        {@render lines('Biaya', report.expenses, report.total_expense)}
        <p class="flex justify-between gap-4 border-t border-line p-4 text-lg font-semibold"><span>{report.net_profit < 0 ? 'Rugi' : 'Untung'}</span><span class={`money ${report.net_profit < 0 ? 'text-bad' : 'text-good'}`}>{formatIDR(Math.abs(report.net_profit))}</span></p>
      </div>
    {:else if tab === 'balance' && reports}
      {const report = $derived(reports.balance_sheet)}
      <p class="text-sm text-muted">Posisi per {formatDate(to)}.</p>
      <div class="grid items-start gap-4 lg:grid-cols-2">
        <div class="card">{@render lines('Aset', report.assets, report.total_assets)}</div>
        <div class="card">
          {@render lines('Utang', report.liabilities, report.total_liabilities)}
          {@render lines('Modal', [...report.equity, { code: 'laba', name: 'Laba ditahan', amount: report.retained_earnings }], report.total_equity)}
        </div>
      </div>
    {:else if tab === 'cash' && reports}
      {const report = $derived(reports.cash_flow)}
      <div class="card p-4">
        <p class="flex justify-between gap-4 py-2 font-semibold"><span>Saldo awal</span><span class="money">{formatIDR(report.opening)}</span></p>
        {#each Object.entries(sections) as [key, label] (key)}
          {const rows = $derived(report.rows.filter((r) => r.section === key))}
          {#if rows.length}
            <h2 class="border-t border-line pt-3 font-sans text-sm font-semibold text-muted">{label}</h2>
            {#each rows as row (row.code)}<p class="flex justify-between gap-4 py-2"><span>{row.name}</span><span class="money">{formatIDR(row.amount)}</span></p>{/each}
          {/if}
        {/each}
        <p class="flex justify-between gap-4 border-t border-line pt-3 text-lg font-semibold"><span>Saldo akhir</span><span class="money">{formatIDR(report.closing)}</span></p>
      </div>
    {:else if tab === 'ledger'}
      <label class="field max-w-sm">Akun<select class="input" bind:value={accountId}>{#each session.accounts as a (a.id)}<option value={a.id}>{a.code} {a.name}</option>{/each}</select></label>
      {#if ledger}
        <div class="card overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="text-muted"><tr><th class="p-3 font-medium">Tanggal</th><th class="p-3 font-medium">Keterangan</th><th class="p-3 text-right font-medium">Debit</th><th class="p-3 text-right font-medium">Kredit</th><th class="p-3 text-right font-medium">Saldo</th></tr></thead>
            <tbody class="divide-y divide-line border-t border-line">
              <tr><td class="p-3" colspan="4">Saldo awal</td><td class="money p-3 text-right">{formatIDR(ledger.opening)}</td></tr>
              {#each ledger.rows as row, i (i)}
                <tr><td class="whitespace-nowrap p-3">{formatDate(row.date)}</td><td class="min-w-48 p-3"><button class="inline-flex min-h-11 items-center text-left underline" onclick={() => show(row.entry_id)}>{row.description || row.number}</button></td><td class="money p-3 text-right">{row.debit ? formatIDR(row.debit) : ''}</td><td class="money p-3 text-right">{row.credit ? formatIDR(row.credit) : ''}</td><td class="money p-3 text-right">{formatIDR(row.balance)}</td></tr>
              {:else}
                <tr><td class="p-6 text-muted" colspan="5">Belum ada transaksi untuk akun ini pada rentang tanggal tersebut.</td></tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    {:else if tab === 'journal'}
      {#if isOwner()}<button class="btn justify-self-start" onclick={() => (journalForm = { branch_id: defaultBranch(), date: today(), description: '', lines: [{ account_id: 0, debit: 0, credit: 0 }, { account_id: 0, debit: 0, credit: 0 }] })}>Tambah jurnal penyesuaian</button>{/if}
      <div class="card">
        <ul class="divide-y divide-line">
          {#each journals as j (j.id)}
            <li><button class="flex w-full items-center justify-between gap-3 p-4 text-left" onclick={() => show(j.id)}>
              <span class="min-w-0"><span class="block font-medium">{j.description || j.number}</span><span class="text-sm text-muted">{formatDate(j.date)}, {j.number}{hasBranches() ? `, ${j.branch_name}` : ''}{j.reversed ? ', dibatalkan' : ''}</span></span>
              <span class="money font-semibold">{formatIDR(j.total)}</span>
            </button></li>
          {:else}
            <li class="p-6 text-muted">{loading ? 'Memuat…' : 'Belum ada jurnal pada tanggal ini.'}</li>
          {/each}
        </ul>
        <Pagination {meta} onChange={(p) => (page = p)} />
      </div>
    {:else if tab === 'accounts'}
      {#if isOwner()}<button class="btn justify-self-start" onclick={() => (accountForm = { id: 0, code: '', name: '', type: 'expense', is_cash: false, quick_entry: true, is_active: true })}>Tambah akun</button>{/if}
      <ul class="card divide-y divide-line">
        {#each session.accounts as a (a.id)}
          <li class={`flex items-center justify-between gap-3 px-4 py-2 ${a.is_active ? '' : 'text-muted'}`}>
            <span>{a.code} {a.name}<span class="block text-sm text-muted">{types[a.type]}{a.is_active ? '' : ', nonaktif'}</span></span>
            {#if isOwner()}<button class="inline-flex min-h-11 min-w-11 items-center justify-center px-2 text-sm underline" onclick={() => (accountForm = { ...a })}>Ubah</button>{/if}
          </li>
        {/each}
      </ul>
    {:else if tab === 'closing'}
      <p class="max-w-prose text-muted">Setelah bulan ditutup, transaksi pada bulan itu dan sebelumnya tidak bisa ditambah atau diubah.</p>
      {#if isOwner()}
        <form class="flex flex-wrap items-end gap-3" onsubmit={(e) => { e.preventDefault(); run(() => api.post('/api/admin/closings', { month: closeMonth }), 'Bulan ditutup.'); }}>
          <label class="field">Bulan<input class="input" type="month" required max={prevMonth()} bind:value={closeMonth} /></label>
          <button class="btn btn-primary" disabled={busy}>Tutup bulan</button>
        </form>
      {/if}
      <ul class="card divide-y divide-line">
        {#each closings as c, i (c.month)}
          <li class="flex min-h-14 items-center justify-between px-4"><span>{formatDate(`${c.month}-01`, { month: 'long', year: 'numeric' })}</span>{#if i === 0 && isOwner()}<button class="inline-flex min-h-11 min-w-11 items-center justify-center px-2 text-sm underline" disabled={busy} onclick={() => run(() => api.del(`/api/admin/closings/${c.month}`), 'Bulan dibuka lagi.')}>Buka lagi</button>{/if}</li>
        {:else}
          <li class="p-4 text-muted">Belum ada bulan yang ditutup.</li>
        {/each}
      </ul>
    {/if}
  </div>
  </Load>
</section>

{#if detail}
  <Modal title={detail.journal.number} onClose={() => (detail = null)}>
    <p class="mb-3">{detail.journal.description}, {formatDate(detail.journal.date)}</p>
    <ul class="divide-y divide-line border-y border-line">
      {#each detail.lines as line (line.id)}
        <li class="flex justify-between gap-4 py-2"><span class={line.credit ? 'pl-6' : ''}>{line.account_name}</span><span class="money">{line.debit ? `D ${formatIDR(line.debit)}` : `K ${formatIDR(line.credit)}`}</span></li>
      {/each}
    </ul>
    {#if detail.journal.reversed}
      <p class="mt-4 text-sm font-semibold text-muted">Jurnal ini sudah dibatalkan.</p>
    {:else if isOwner() && detail.journal.source_type === 'manual' && !detail.journal.reversal_of}
      <button class="btn mt-4 w-full" disabled={busy} onclick={() => run(() => api.post(`/api/admin/journals/${detail!.journal.id}/void`), 'Jurnal dibatalkan.')}>Batalkan jurnal ini</button>
    {/if}
  </Modal>
{/if}

{#if journalForm}
  <Modal title="Jurnal penyesuaian" onClose={() => (journalForm = null)}>
    <form class="grid gap-4" onsubmit={(e) => { e.preventDefault(); run(() => api.post('/api/admin/journals', journalForm), 'Jurnal tersimpan.'); }}>
      <label class="field">Keterangan<input class="input" required maxlength="250" bind:value={journalForm.description} /></label>
      <label class="field">Tanggal<input class="input" type="date" required bind:value={journalForm.date} /></label>
      <BranchSelect bind:value={journalForm.branch_id} />
      {#each journalForm.lines as line, i (i)}
        <fieldset class="grid grid-cols-2 gap-2 border-t border-line pt-3">
          <legend class="sr-only">Baris {i + 1}</legend>
          <select class="input col-span-2" aria-label="Akun" required bind:value={line.account_id}><option value={0} disabled>Pilih akun</option>{#each session.accounts.filter((a) => a.is_active) as a (a.id)}<option value={a.id}>{a.code} {a.name}</option>{/each}</select>
          <label class="field">Debit<MoneyInput bind:value={line.debit} /></label>
          <label class="field">Kredit<MoneyInput bind:value={line.credit} /></label>
        </fieldset>
      {/each}
      <button type="button" class="btn" onclick={() => journalForm!.lines.push({ account_id: 0, debit: 0, credit: 0 })}>Tambah baris</button>
      <p class={`text-sm ${debit === credit ? 'text-muted' : 'text-bad'}`}>Debit {formatIDR(debit)}, kredit {formatIDR(credit)}</p>
      <button class="btn btn-primary" disabled={busy || debit !== credit || debit === 0}>Simpan</button>
    </form>
  </Modal>
{/if}

{#if accountForm}
  <Modal title={accountForm.id ? 'Ubah akun' : 'Tambah akun'} onClose={() => (accountForm = null)}>
    <form class="grid gap-4" onsubmit={saveAccount}>
      <label class="field">Nama<input class="input" required maxlength="100" bind:value={accountForm.name} /></label>
      {#if !accountForm.id}
        <label class="field">Kode<input class="input" required maxlength="12" inputmode="numeric" bind:value={accountForm.code} /></label>
        <label class="field">Jenis<select class="input" bind:value={accountForm.type}>{#each Object.entries(types) as [key, label] (key)}<option value={key}>{label}</option>{/each}</select></label>
        {#if accountForm.type === 'asset'}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={accountForm.is_cash} /> Ini akun kas atau bank</label>{/if}
      {/if}
      <label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={accountForm.quick_entry} /> Tampilkan sebagai kategori kas</label>
      {#if accountForm.id}<label class="flex min-h-11 items-center gap-3"><input type="checkbox" class="size-5" bind:checked={accountForm.is_active} /> Aktif</label>{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
