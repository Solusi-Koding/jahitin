<script lang="ts">
  import { query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR } from '../../lib/format';
  import { link } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { resource, STATUS } from '../../lib/shop.svelte';
  import Load from '../../components/Load.svelte';
  import Pagination from '../../components/Pagination.svelte';
  import Status from '../../components/Status.svelte';

  interface Row { id: number; number: string; customer: string; organization: string; items: string; status: string; qty: number; deadline: string; total: number; paid: number }
  let status = $state('aktif');
  let q = $state('');
  let page = $state(1);
  const data = resource<{ orders: Row[]; meta: PageMeta }>(() => `/api/admin/orders${query({ status, q, page, branch_id: session.branchId })}`);
</script>

<div class="grid gap-4">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Daftar pesanan</h1>
    <a class="btn btn-primary" href="/admin/pesanan/baru" onclick={(e) => link(e, '/admin/pesanan/baru')}>Buat pesanan</a>
  </header>
  <div class="grid gap-3 sm:grid-cols-[minmax(0,1fr)_14rem]">
    <label class="field">Cari<input class="input" type="search" placeholder="Nama, komunitas, atau nomor" bind:value={q} oninput={() => (page = 1)} /></label>
    <label class="field">Tampilkan<select class="input" bind:value={status} onchange={() => (page = 1)}>
      <option value="aktif">Masih berjalan</option><option value="belum_lunas">Belum lunas</option><option value="">Semua</option>
      {#each Object.entries(STATUS) as [key, label] (key)}<option value={key}>{label}</option>{/each}
    </select></label>
  </div>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.orders.length} emptyText="Tidak ada pesanan yang cocok." retry={data.reload}>
    <ul class="card divide-y divide-line overflow-hidden">
      {#each data.data?.orders ?? [] as r (r.id)}
        <li>
          <a class="grid gap-x-4 gap-y-1 p-4 transition-colors hover:bg-canvas md:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_8rem_9rem]" href={`/admin/pesanan/${r.id}`} onclick={(e) => link(e, `/admin/pesanan/${r.id}`)}>
            <span><strong>{r.organization || r.customer}</strong><span class="block text-muted">{r.number}</span></span>
            <span class="text-muted">{r.items}, {r.qty} potong</span>
            <span><Status value={r.status} /><span class="block text-sm text-muted">selesai {formatDate(r.deadline, { day: 'numeric', month: 'short' })}</span></span>
            <span class="md:text-right"><strong class="money">{formatIDR(r.total)}</strong><span class={`block text-sm ${r.total > r.paid ? 'text-warn' : 'text-good'}`}>{r.total > r.paid ? `sisa ${formatIDR(r.total - r.paid)}` : 'lunas'}</span></span>
          </a>
        </li>
      {/each}
    </ul>
    {#if data.data}<Pagination meta={data.data.meta} onChange={(p) => (page = p)} />{/if}
  </Load>
</div>
