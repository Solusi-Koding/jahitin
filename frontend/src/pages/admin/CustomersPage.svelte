<script lang="ts">
  import { api, query, type PageMeta } from '../../lib/api';
  import { waLink } from '../../lib/format';
  import { defaultBranch, session } from '../../lib/session.svelte';
  import { resource } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import BranchSelect from '../../components/BranchSelect.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import Pagination from '../../components/Pagination.svelte';

  interface Customer { id: number; branch_id: number; name: string; organization: string; phone: string; address: string; notes: string }
  let q = $state('');
  let page = $state(1);
  const data = resource<{ customers: Customer[]; meta: PageMeta }>(() => `/api/admin/customers${query({ q, page, branch_id: session.branchId })}`);
  let form = $state<Customer | null>(null);
  let busy = $state(false);

  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await (form!.id ? api.put(`/api/admin/customers/${form!.id}`, form) : api.post('/api/admin/customers', form));
      form = null;
      data.reload();
      notify('Pelanggan tersimpan.');
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-4">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Pelanggan</h1>
    <button class="btn btn-primary" onclick={() => (form = { id: 0, branch_id: defaultBranch(), name: '', organization: '', phone: '', address: '', notes: '' })}>Tambah pelanggan</button>
  </header>
  <label class="field">Cari<input class="input" type="search" placeholder="Nama, instansi, atau nomor" bind:value={q} oninput={() => (page = 1)} /></label>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.customers.length} emptyText="Tidak ada pelanggan." retry={data.reload}>
    <ul class="card divide-y divide-line overflow-hidden">
      {#each data.data?.customers ?? [] as c (c.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 px-4 py-2.5">
          <span class="min-w-0"><strong>{c.name}</strong><span class="block text-sm text-muted">{[c.organization, c.phone && `+${c.phone}`].filter(Boolean).join(', ')}</span></span>
          <span class="flex items-center gap-2">{#if c.phone}<a class="link min-w-11 justify-center px-2" target="_blank" rel="noreferrer" href={waLink(c.phone, `Halo ${c.name},`)}>WhatsApp</a>{/if}<button class="link min-w-11 justify-center px-2" onclick={() => (form = { ...c })}>Ubah</button></span>
        </li>
      {/each}
    </ul>
    {#if data.data}<Pagination meta={data.data.meta} onChange={(p) => (page = p)} />{/if}
  </Load>
</div>
{#if form}
  <Modal title={form.id ? 'Ubah pelanggan' : 'Tambah pelanggan'} onClose={() => (form = null)}>
    <form class="grid gap-4" onsubmit={save}>
      <label class="field">Nama<input class="input" required maxlength="80" bind:value={form.name} /></label>
      <label class="field">Komunitas atau instansi<input class="input" maxlength="100" bind:value={form.organization} /></label>
      <label class="field">Nomor WhatsApp<input class="input" type="tel" maxlength="20" bind:value={form.phone} /></label>
      <label class="field">Alamat<input class="input" maxlength="250" bind:value={form.address} /></label>
      <label class="field">Catatan<textarea class="input" rows="2" maxlength="500" bind:value={form.notes}></textarea></label>
      {#if !form.id}<BranchSelect bind:value={form.branch_id} />{/if}
      <button class="btn btn-primary" disabled={busy}>Simpan</button>
    </form>
  </Modal>
{/if}
