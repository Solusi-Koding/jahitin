<script lang="ts">
  import { api, query, type PageMeta } from '../../lib/api';
  import { formatDate, formatIDR, waLink } from '../../lib/format';
  import { link, navigate } from '../../lib/router.svelte';
  import { session } from '../../lib/session.svelte';
  import { resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Req { id: number; name: string; phone: string; organization: string; note: string; deadline: string; product_name: string; qty: number; estimate: number; status: string; order_id: number | null; created_at: string; sizes: { size: string; sleeve: string; qty: number }[]; options: string[] }
  let page = $state(1);
  const data = resource<{ requests: Req[]; meta: PageMeta }>(() => `/api/admin/requests${query({ page, branch_id: session.branchId })}`);
  let rejecting = $state<Req | null>(null);
  let busy = $state(false);

  async function convert(r: Req) {
    busy = true;
    try {
      const res = await api.post<{ id: number }>(`/api/admin/requests/${r.id}/convert`);
      notify('Penawaran dibuat.');
      navigate(`/admin/pesanan/${res.id}`);
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
  async function reject() {
    busy = true;
    try {
      await api.post(`/api/admin/requests/${rejecting!.id}/reject`);
      rejecting = null;
      data.reload();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-4">
  <h1 class="page-title">Permintaan harga</h1>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.requests.length} emptyText="Belum ada permintaan dari halaman depan." retry={data.reload}>
    <ul class="grid gap-3">
      {#each data.data?.requests ?? [] as r (r.id)}
        <li class={['card grid gap-2 p-4', { 'opacity-70': r.status !== 'baru' }]}>
          <p class="flex flex-wrap justify-between gap-2"><strong>{r.organization || r.name}</strong><strong class="money">{formatIDR(r.estimate)}</strong></p>
          <p>{r.product_name}, {r.qty} potong. {r.sizes.map((s) => `${s.size}${s.sleeve === 'panjang' ? ' panjang' : ''}: ${s.qty}`).join(', ')}</p>
          {#if r.options.length}<p class="text-muted">{r.options.join(', ')}</p>{/if}
          {#if r.note}<p class="bg-kraft px-3 py-1">{r.note}</p>{/if}
          <p class="text-sm text-muted">{r.name}, masuk {formatDate(r.created_at)}{r.deadline ? `, dibutuhkan ${formatDate(r.deadline)}` : ''}</p>
          <div class="flex flex-wrap gap-2">
            {#if r.status === 'baru'}
              <button class="btn btn-primary" disabled={busy} onclick={() => convert(r)}>Jadikan penawaran</button>
              <a class="btn" target="_blank" rel="noreferrer" href={waLink(r.phone, `Halo ${r.name}, terima kasih sudah minta penawaran ${r.product_name} ${r.qty} potong.`)}>Balas WhatsApp</a>
              <button class="link min-w-11 justify-center px-2" onclick={() => (rejecting = r)}>Tolak</button>
            {:else if r.order_id}
              <a class="link" href={`/admin/pesanan/${r.order_id}`} onclick={(e) => link(e, `/admin/pesanan/${r.order_id}`)}>Lihat pesanannya</a>
            {:else}<span class="tag border-line text-muted">Ditolak</span>{/if}
          </div>
        </li>
      {/each}
    </ul>
    {#if data.data}<Pagination meta={data.data.meta} onChange={(p) => (page = p)} />{/if}
  </Load>
</div>
{#if rejecting}
  <Modal title="Tolak permintaan?" onClose={() => (rejecting = null)}>
    <p class="mb-4">Permintaan dari {rejecting.name} ditandai ditolak.</p>
    <button class="btn btn-primary w-full" disabled={busy} onclick={reject}>Ya, tolak</button>
  </Modal>
{/if}
