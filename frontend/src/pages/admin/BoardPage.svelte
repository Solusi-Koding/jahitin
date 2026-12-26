<script lang="ts">
  import { query } from '../../lib/api';
  import { formatDate } from '../../lib/format';
  import { link } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { dueText, resource } from '../../lib/shop.svelte';
  import Bar from '../../components/Bar.svelte';
  import Load from '../../components/Load.svelte';
  import Status from '../../components/Status.svelte';

  interface Row { id: number; number: string; customer: string; organization: string; items: string; status: string; qty: number; deadline: string; days_left: number; current: string; steps: { name: string; done: number; qty: number }[] }
  const data = resource<{ orders: Row[]; steps: string[] }>(() => `/api/admin/board${query({ branch_id: session.branchId })}`);
  const tone = (d: number) => (d < 0 ? 'text-bad' : d <= 4 ? 'text-warn' : '');
  const stepOf = (r: Row) => r.steps.find((s) => s.name === r.current);
</script>

<div class="grid gap-4">
  <h1 class="page-title">Papan produksi</h1>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.orders.length} emptyText="Belum ada pesanan yang berjalan." retry={data.reload}>
    {#if data.data}
      <div class="card hidden overflow-x-auto md:block">
        <table class="sheet">
          <thead><tr><th>Pesanan</th><th>Selesai</th>{#each data.data.steps as s (s)}<th>{s}</th>{/each}</tr></thead>
          <tbody>
            {#each data.data.orders as r (r.id)}
              <tr>
                <td class="min-w-44"><a class="flex min-h-11 flex-col justify-center" href={`/admin/pesanan/${r.id}`} onclick={(e) => link(e, `/admin/pesanan/${r.id}`)}><strong class="underline underline-offset-4">{r.organization || r.customer}</strong><span class="block text-sm text-muted">{r.items}, {r.qty} potong</span></a>{#if r.status !== 'produksi'}<Status value={r.status} />{/if}</td>
                <td class="whitespace-nowrap"><strong class={tone(r.days_left)}>{dueText(r.days_left)}</strong><span class="block text-sm text-muted">{formatDate(r.deadline, { day: 'numeric', month: 'short' })}</span></td>
                {#each data.data.steps as name (name)}
                  {const s = $derived(r.steps.find((x) => x.name === name))}
                  <td class="min-w-20">{#if s}<Bar done={s.done} total={s.qty} label={`${name} ${r.number}`} /><span class="text-sm">{s.done}/{s.qty}</span>{:else}<span class="text-muted" aria-label="Tidak ada tahap ini">-</span>{/if}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
      <ul class="card divide-y divide-line overflow-hidden md:hidden">
        {#each data.data.orders as r (r.id)}
          {const s = $derived(stepOf(r))}
          <li>
            <a class="grid gap-1.5 p-4 transition-colors hover:bg-canvas" href={`/admin/pesanan/${r.id}`} onclick={(e) => link(e, `/admin/pesanan/${r.id}`)}>
              <span class="flex items-start justify-between gap-3"><strong>{r.organization || r.customer}</strong><strong class={`whitespace-nowrap ${tone(r.days_left)}`}>{dueText(r.days_left)}</strong></span>
              <span class="text-sm text-muted">{r.items}, {r.qty} potong</span>
              <span class="flex flex-wrap items-center justify-between gap-2">
                {#if r.status !== 'produksi'}<Status value={r.status} />{:else}<span class="text-sm font-medium">{r.current}</span>{/if}
                {#if s}<span class="text-sm">{s.done}/{s.qty}</span>{/if}
              </span>
              {#if s}<Bar done={s.done} total={s.qty} label={`${r.current} ${r.number}`} />{/if}
            </a>
          </li>
        {/each}
      </ul>
    {/if}
  </Load>
</div>
