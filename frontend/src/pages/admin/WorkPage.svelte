<script lang="ts">
  import { api, query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, today } from '../../lib/format';
  import { router } from '../../lib/router.svelte';
  import { isManager, session } from '../../lib/session.svelte';
  import { dueText, daysLeft, requestKey, resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Step { id: number; name: string; done: number; wage: number }
  interface Line { id: number; name: string; qty: number; steps: Step[] }
  interface Order { id: number; number: string; customer: string; organization: string; deadline: string; branch_id: number; lines: Line[] }
  interface Log { id: number; worker: string; step: string; number: string; date: string; qty: number; reject_qty: number; rework: boolean; amount: number; payroll_id: number | null; voided_at: string | null }

  const queue = resource<{ orders: Order[]; workers: { id: number; name: string; branch_id: number }[] }>(() => `/api/admin/work/queue${query({ branch_id: session.branchId })}`);
  let page = $state(1);
  const logs = resource<{ logs: Log[]; meta: PageMeta }>(() => `/api/admin/work-logs${query({ page, branch_id: session.branchId })}`);

  let orderId = $state(Number(new URLSearchParams(router.search).get('pesanan')) || 0);
  let stepId = $state(0);
  let workerId = $state(Number(localStorage.getItem('worker')) || 0);
  let qty = $state(0);
  let reject = $state(0);
  let rework = $state(false);
  let unpaid = $state(false);
  let date = $state(today());
  let note = $state('');
  let busy = $state(false);
  let voiding = $state<Log | null>(null);
  let key = requestKey();

  const order = $derived(queue.data?.orders.find((o) => o.id === orderId));
  const workers = $derived(queue.data?.workers.filter((w) => w.branch_id === order?.branch_id) ?? []);
  const choices = $derived(
    order?.lines.flatMap((line) =>
      line.steps.map((s, i) => ({ ...s, item: line.name, left: Math.max((i ? line.steps[i - 1].done : line.qty) - s.done, 0), qty: line.qty })),
    ) ?? [],
  );
  const step = $derived(choices.find((c) => c.id === stepId));

  function pickOrder(id: number) {
    orderId = id;
    stepId = 0;
    qty = 0;
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    if (!step) return notify('Pilih tahapnya dulu.', true);
    if (!workers.some((w) => w.id === workerId)) return notify('Pilih karyawan yang mengerjakan.', true);
    busy = true;
    try {
      await api.post('/api/admin/work-logs', { step_id: stepId, worker_id: workerId, date, qty, reject_qty: reject, rework, unpaid, note, request_key: key });
      notify(`${step.name} ${qty} potong tercatat.`);
      localStorage.setItem('worker', String(workerId));
      key = requestKey();
      qty = 0;
      reject = 0;
      rework = false;
      unpaid = false;
      note = '';
      queue.reload();
      logs.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  async function voidLog() {
    busy = true;
    try {
      await api.post(`/api/admin/work-logs/${voiding!.id}/void`);
      notify('Catatan dibatalkan.');
      voiding = null;
      queue.reload();
      logs.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-6">
  <h1 class="page-title">Catat hasil kerja</h1>
  <Load loading={queue.loading && !queue.data} error={queue.error} empty={!queue.data?.orders.length} emptyText="Tidak ada pesanan yang sedang diproduksi. Mulai produksi dari halaman pesanan." retry={queue.reload}>
    <form class="card grid max-w-2xl gap-5 p-4 sm:p-5" onsubmit={save}>
      <fieldset>
        <legend class="mb-2 font-sans text-base font-semibold text-ink">Pesanan</legend>
        <div class="max-h-72 overflow-y-auto rounded-lg border border-line bg-surface">
          {#each queue.data?.orders ?? [] as o (o.id)}
            <label class={['flex min-h-14 items-center gap-3 border-b border-line px-3 last:border-b-0', { 'bg-kraft': o.id === orderId }]}>
              <input type="radio" name="order" class="size-5" checked={o.id === orderId} onchange={() => pickOrder(o.id)} />
              <span class="min-w-0 flex-1"><strong>{o.organization || o.customer}</strong><span class="block text-sm text-muted">{o.lines.map((l) => l.name).join(', ')}</span></span>
              <span class="text-sm">{dueText(daysLeft(o.deadline, today()))}</span>
            </label>
          {/each}
        </div>
      </fieldset>

      {#if order}
        <fieldset>
          <legend class="mb-2 font-sans text-base font-semibold text-ink">Tahap</legend>
          <div class="flex flex-wrap gap-2">
            {#each choices as c (c.id)}
              <button type="button" class="chip flex-col items-start py-1 leading-tight" aria-pressed={c.id === stepId} disabled={!c.left} onclick={() => { stepId = c.id; qty = c.left; }}>
                <span>{c.name}{order.lines.length > 1 ? ` ${c.item}` : ''}</span><span class="text-sm font-normal">{c.left ? `sisa ${c.left}` : c.done >= c.qty ? 'selesai' : 'menunggu'}</span>
              </button>
            {/each}
          </div>
        </fieldset>
        <fieldset>
          <legend class="mb-2 font-sans text-base font-semibold text-ink">Dikerjakan oleh</legend>
          <div class="flex flex-wrap gap-2">
            {#each workers as w (w.id)}<button type="button" class="chip" aria-pressed={w.id === workerId} onclick={() => (workerId = w.id)}>{w.name}</button>{:else}<p class="text-muted">Belum ada pekerja borongan di cabang ini. Tambahkan di Upah &amp; kasbon.</p>{/each}
          </div>
        </fieldset>
        <div class="grid grid-cols-2 gap-3">
          <label class="field col-span-2">Jumlah selesai (potong)
            <span class="flex gap-2">
              <button type="button" class="btn w-14 text-2xl" aria-label="Kurangi" onclick={() => (qty = Math.max(qty - 1, 0))}>−</button>
              <input class="input text-center text-2xl font-bold" type="number" inputmode="numeric" min="0" max={step?.left} bind:value={qty} />
              <button type="button" class="btn w-14 text-2xl" aria-label="Tambah" onclick={() => qty++}>+</button>
            </span>
          </label>
          <label class="field">Rusak<input class="input" type="number" inputmode="numeric" min="0" value={reject || ''} oninput={(e) => (reject = Number(e.currentTarget.value) || 0)} /></label>
          <label class="field">Tanggal<input class="input" type="date" required max={today()} bind:value={date} /></label>
        </div>
        <div>
          <label class="check"><input type="checkbox" bind:checked={rework} />Ini perbaikan barang yang rusak</label>
          {#if rework}<label class="check"><input type="checkbox" bind:checked={unpaid} />Perbaikan tidak dibayar</label>{/if}
        </div>
        <label class="field">Catatan<input class="input" maxlength="250" bind:value={note} /></label>
        {#if step}<p>Upah {formatIDR(step.wage)} per potong, jadi <strong class="money">{formatIDR(rework && unpaid ? 0 : step.wage * (qty || 0))}</strong>.</p>{/if}
        <button class="btn btn-primary min-h-14 text-lg" disabled={busy || !step || (!qty && !reject)}>{busy ? 'Menyimpan…' : 'Simpan hasil kerja'}</button>
      {/if}
    </form>
  </Load>

  <section class="card overflow-hidden" aria-labelledby="riwayat">
    <h2 id="riwayat" class="section-title border-b border-line px-4 py-3">Catatan terakhir</h2>
    <Load loading={logs.loading && !logs.data} error={logs.error} empty={!logs.data?.logs.length} emptyText="Belum ada catatan kerja." retry={logs.reload}>
      <ul class="divide-y divide-line">
        {#each logs.data?.logs ?? [] as l (l.id)}
          <li class={['flex flex-wrap items-center justify-between gap-x-3 px-4 py-2.5', { 'text-muted line-through': l.voided_at }]}>
            <span><strong>{l.worker}</strong> {l.step.toLowerCase()} {l.qty}{l.reject_qty ? `, rusak ${l.reject_qty}` : ''}{l.rework ? ' (perbaikan)' : ''}<span class="block text-sm text-muted">{l.number}, {formatDate(l.date)}</span></span>
            <span class="flex items-center gap-3"><span class="money">{formatIDR(l.amount)}</span>
              {#if l.payroll_id}<span class="tag border-good text-good">Dibayar</span>{:else if !l.voided_at && isManager()}<button class="link min-w-11 justify-center px-2" onclick={() => (voiding = l)}>Batalkan</button>{/if}</span>
          </li>
        {/each}
      </ul>
      {#if logs.data}<Pagination meta={logs.data.meta} onChange={(p) => (page = p)} />{/if}
    </Load>
  </section>
</div>

{#if voiding}
  <Modal title="Batalkan catatan kerja?" onClose={() => (voiding = null)}>
    <p class="mb-4">{voiding.worker}, {voiding.step.toLowerCase()} {voiding.qty} potong. Upahnya ikut dibatalkan.</p>
    <button class="btn btn-primary w-full" disabled={busy} onclick={voidLog}>Ya, batalkan</button>
  </Modal>
{/if}
