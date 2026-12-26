<script lang="ts">
  import { api } from '../../lib/api';
  import { formatIDR } from '../../lib/format';
  import { isManager } from '../../lib/session.svelte';
  import { resource, type Product } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Load from '../../components/Load.svelte';
  import Modal from '../../components/Modal.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';

  const data = resource<{ products: Product[] }>(() => '/api/admin/products');
  type Form = Omit<Product, 'size_extras'> & { extras: { size: string; price: number }[] };
  let form = $state<Form | null>(null);
  let busy = $state(false);

  function edit(p?: Product) {
    const source: Product = p ?? { id: 0, name: '', category: 'kaos', fabric: '', description: '', has_sleeve: true, base_price: 0, long_sleeve_extra: 0, design_days: 2, size_extras: { XXL: 0 }, tiers: [], options: [], steps: [{ name: 'Potong', wage: 0, days: 1 }, { name: 'Jahit', wage: 0, days: 3 }, { name: 'Finishing', wage: 0, days: 1 }, { name: 'Kemas', wage: 0, days: 1 }], is_public: true, is_active: true };
    const copy = JSON.parse(JSON.stringify(source)) as Product;
    form = { ...copy, extras: Object.entries(copy.size_extras).map(([size, price]) => ({ size, price })) };
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    const body = { ...form!, size_extras: Object.fromEntries(form!.extras.filter((x) => x.size.trim()).map((x) => [x.size.trim().toUpperCase(), x.price])) };
    try {
      await (body.id ? api.put(`/api/admin/products/${body.id}`, body) : api.post('/api/admin/products', body));
      form = null;
      data.reload();
      notify('Produk tersimpan.');
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-4">
  <header class="flex flex-wrap items-end justify-between gap-3">
    <h1 class="page-title">Produk dan harga</h1>
    {#if isManager()}<button class="btn btn-primary" onclick={() => edit()}>Tambah produk</button>{/if}
  </header>
  <p class="text-muted">Perubahan harga dan upah hanya berlaku untuk pesanan baru.</p>
  <Load loading={data.loading && !data.data} error={data.error} empty={!data.data?.products.length} emptyText="Belum ada produk." retry={data.reload}>
    <ul class="card divide-y divide-line overflow-hidden">
      {#each data.data?.products ?? [] as p (p.id)}
        <li class={['grid gap-2 px-4 py-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1.5fr)_auto] md:items-center', { 'opacity-60': !p.is_active }]}>
          <span><strong>{p.name}</strong><span class="money block">{formatIDR(p.base_price)}{p.tiers.length ? `, grosir mulai ${formatIDR(Math.min(...p.tiers.map((t) => t.price)))}` : ''}</span></span>
          <span class="text-sm text-muted">{p.steps.map((s) => `${s.name} ${formatIDR(s.wage)}`).join(', ')}</span>
          {#if isManager()}<button class="btn justify-self-start" onclick={() => edit(p)}>Ubah</button>{/if}
        </li>
      {/each}
    </ul>
  </Load>
</div>

{#if form}
  <Modal title={form.id ? 'Ubah produk' : 'Tambah produk'} onClose={() => (form = null)}>
    <form class="grid gap-4" onsubmit={save}>
      <label class="field">Nama<input class="input" required maxlength="80" bind:value={form.name} /></label>
      <label class="field">Jenis<select class="input" bind:value={form.category}><option value="kaos">Kaos</option><option value="kemeja">Kemeja</option><option value="jaket">Jaket</option><option value="celana">Celana</option><option value="custom">Custom</option></select></label>
      <label class="field">Bahan<input class="input" maxlength="200" bind:value={form.fabric} /></label>
      <label class="field">Keterangan<input class="input" maxlength="500" bind:value={form.description} /></label>
      <div class="grid grid-cols-2 gap-3">
        <label class="field">Harga satuan<MoneyInput bind:value={form.base_price} /></label>
        <label class="field">Tambah lengan panjang<MoneyInput bind:value={form.long_sleeve_extra} /></label>
        <label class="field">Hari untuk desain<input class="input" type="number" min="0" max="60" bind:value={form.design_days} /></label>
        <label class="check self-end"><input type="checkbox" bind:checked={form.has_sleeve} />Ada pilihan lengan</label>
      </div>

      <fieldset class="cut grid gap-2 pt-2"><legend class="font-bold">Harga grosir</legend>
        {#each form.tiers as t, i (i)}
          <div class="grid grid-cols-[5rem_minmax(0,1fr)_auto] items-end gap-2"><label class="field">Mulai<input class="input" type="number" min="2" required bind:value={t.min_qty} /></label><label class="field">Harga<MoneyInput bind:value={t.price} /></label><button type="button" class="link" onclick={() => form!.tiers.splice(i, 1)}>Hapus</button></div>
        {/each}
        <button type="button" class="btn" onclick={() => form!.tiers.push({ min_qty: 12, price: 0 })}>Tambah tingkat harga</button>
      </fieldset>
      <fieldset class="cut grid gap-2 pt-2"><legend class="font-bold">Tambahan ukuran besar</legend>
        {#each form.extras as x, i (i)}
          <div class="grid grid-cols-[5rem_minmax(0,1fr)_auto] items-end gap-2"><label class="field">Ukuran<input class="input uppercase" maxlength="12" bind:value={x.size} /></label><label class="field">Tambah<MoneyInput bind:value={x.price} /></label><button type="button" class="link" onclick={() => form!.extras.splice(i, 1)}>Hapus</button></div>
        {/each}
        <button type="button" class="btn" onclick={() => form!.extras.push({ size: '', price: 0 })}>Tambah ukuran</button>
      </fieldset>
      <fieldset class="cut grid gap-2 pt-2"><legend class="font-bold">Sablon dan bordir</legend>
        {#each form.options as o, i (i)}
          <div class="grid grid-cols-2 gap-2"><label class="field col-span-2">Nama<input class="input" required bind:value={o.name} /></label><label class="field">Jenis<select class="input" bind:value={o.kind}><option value="sablon">Sablon</option><option value="bordir">Bordir</option></select></label><label class="field">Harga<MoneyInput bind:value={o.price} /></label><button type="button" class="link" onclick={() => form!.options.splice(i, 1)}>Hapus pilihan</button></div>
        {/each}
        <button type="button" class="btn" onclick={() => form!.options.push({ name: '', kind: 'sablon', price: 0 })}>Tambah pilihan</button>
      </fieldset>
      <fieldset class="cut grid gap-2 pt-2"><legend class="font-bold">Tahap produksi, berurutan</legend>
        {#each form.steps as s, i (i)}
          <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_4.5rem] items-end gap-2"><label class="field">Tahap {i + 1}<input class="input" required maxlength="30" bind:value={s.name} /></label><label class="field">Upah per potong<MoneyInput bind:value={s.wage} /></label><label class="field">Hari<input class="input" type="number" min="0" max="60" bind:value={s.days} /></label>
            {#if form.steps.length > 1}<button type="button" class="link col-span-3 justify-self-start" onclick={() => form!.steps.splice(i, 1)}>Hapus tahap {s.name}</button>{/if}</div>
        {/each}
        <button type="button" class="btn" onclick={() => form!.steps.push({ name: '', wage: 0, days: 1 })}>Tambah tahap</button>
      </fieldset>
      <label class="check"><input type="checkbox" bind:checked={form.is_public} />Tampil di halaman depan</label>
      <label class="check"><input type="checkbox" bind:checked={form.is_active} />Masih dipakai</label>
      <button class="btn btn-primary" disabled={busy}>Simpan produk</button>
    </form>
  </Modal>
{/if}
