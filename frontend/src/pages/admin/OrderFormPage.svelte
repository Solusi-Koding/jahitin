<script lang="ts">
  import { untrack } from 'svelte';
  import { api, query } from '../../lib/api';
  import { formatIDR, today } from '../../lib/format';
  import { link, navigate, router } from '../../lib/router.svelte';
  import { activeBranches, canPickBranch, defaultBranch } from '../../lib/session.svelte';
  import { addDays, gridKey, gridToSizes, gridTotal, requestKey, resource, type JerseyName, type Measurement, type Product, type Quote } from '../../lib/shop.svelte';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import Load from '../../components/Load.svelte';
  import MoneyInput from '../../components/MoneyInput.svelte';
  import NameList from '../../components/NameList.svelte';
  import SizeGrid from '../../components/SizeGrid.svelte';

  interface Customer { id: number; name: string; organization: string; phone: string }
  interface Item { uid: string; product_id: number; mode: 'ukuran' | 'badan'; grid: Record<string, number>; options: string[]; price_override: number; names: JerseyName[]; measurements: Measurement[]; note: string; total: number }

  const editing = Number(router.path.match(/^\/admin\/pesanan\/(\d+)\/ubah$/)?.[1] ?? 0);
  const catalog = resource<{ products: Product[] }>(() => '/api/admin/products');
  const products = $derived((catalog.data?.products ?? []).filter((p) => p.is_active));

  const blankMeasure = (): Measurement => ({ name: '', chest: 0, waist: 0, shoulder: 0, length: 0, arm: 0, sleeve: '', note: '' });
  const blank = (): Item => ({ uid: requestKey(), product_id: 0, mode: 'ukuran', grid: {}, options: [], price_override: 0, names: [], measurements: [blankMeasure()], note: '', total: 0 });

  let branchId = $state(defaultBranch());
  let search = $state('');
  let found = $state<Customer[]>([]);
  let customer = $state<Customer | null>(null);
  let newCustomer = $state<{ name: string; phone: string; organization: string } | null>(null);
  let deadline = $state(addDays(today(), 14));
  let items = $state<Item[]>([blank()]);
  let discount = $state(0);
  let dp = $state(0);
  let asQuote = $state(false);
  let notes = $state('');
  let customerNote = $state('');
  let busy = $state(false);
  let loadError = $state('');
  let ready = $state(!editing);
  const key = requestKey();

  const productOf = (item: Item) => products.find((p) => p.id === item.product_id);
  const subtotal = $derived(items.reduce((sum, i) => sum + i.total, 0));
  const pieces = $derived(items.reduce((sum, i) => sum + (i.mode === 'badan' ? i.measurements.length : gridTotal(i.grid, productOf(i)?.has_sleeve ?? true)), 0));

  async function loadExisting() {
    try {
      const res = await api.get<any>(`/api/admin/orders/${editing}`);
      branchId = res.order.branch_id;
      customer = res.customer;
      deadline = res.order.deadline;
      discount = res.order.discount;
      dp = res.order.dp_required;
      notes = res.order.notes;
      customerNote = res.order.customer_note;
      items = res.items.map((it: any) => ({
        uid: requestKey(), product_id: it.product_id, mode: it.mode, price_override: it.price_override, note: it.note,
        grid: it.mode === 'badan' ? {} : Object.fromEntries(it.sizes.map((s: any) => [gridKey(s.size, s.sleeve), s.qty])),
        options: it.options.map((o: any) => o.name), names: it.names, total: it.subtotal,
        measurements: it.mode === 'badan' ? it.measurements : [blankMeasure()],
      }));
      ready = true;
    } catch (err) {
      loadError = err instanceof Error ? err.message : 'Gagal memuat.';
    }
  }
  if (editing) loadExisting();

  $effect(() => {
    const term = search.trim();
    const branch = branchId;
    if (customer || term.length < 2) { found = []; return; }
    let current = true;
    const timer = setTimeout(() => {
      api.get<{ customers: Customer[] }>(`/api/admin/customers${query({ q: term, per_page: 6, branch_id: branch })}`)
        .then((r) => current && (found = r.customers)).catch(() => {});
    }, 200);
    return () => { current = false; clearTimeout(timer); };
  });

  const request = (item: Item) => ({
    product_id: item.product_id,
    sizes: item.mode === 'badan' ? item.measurements.map((m) => ({ size: 'BADAN', sleeve: m.sleeve || 'pendek', qty: 1 })) : gridToSizes(item.grid, productOf(item)?.has_sleeve ?? true),
    options: item.options,
    price_override: item.price_override,
  });

  $effect(() => {
    const bodies = items.map((item) => JSON.stringify(request(item)));
    let current = true;
    const timer = setTimeout(() => {
      bodies.forEach((body, i) => {
        const parsed = JSON.parse(body);
        if (!parsed.product_id) return;
        api.post<Quote>('/api/admin/price', parsed)
          .then((q) => { if (current && untrack(() => items[i])) items[i].total = q.total; })
          .catch(() => {});
      });
    }, 200);
    return () => { current = false; clearTimeout(timer); };
  });

  function pickProduct(item: Item, id: number) {
    item.product_id = id;
    item.options = [];
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    if (!customer && !newCustomer) return notify('Pilih atau tambah pelanggan dulu.', true);
    if (items.some((i) => !i.product_id)) return notify('Pilih produk untuk setiap barang.', true);
    busy = true;
    try {
      if (!customer && newCustomer) {
        const res = await api.post<{ id: number }>('/api/admin/customers', { ...newCustomer, branch_id: branchId });
        customer = { id: res.id, ...newCustomer };
        newCustomer = null;
      }
      const body = {
        branch_id: branchId, customer_id: customer!.id, deadline, discount, dp_required: dp, as_quote: asQuote, notes, customer_note: customerNote, request_key: key,
        items: items.map((i) => ({ ...request(i), mode: i.mode, names: i.mode === 'badan' ? [] : i.names, measurements: i.mode === 'badan' ? i.measurements : [], note: i.note })),
      };
      let id = editing;
      if (editing) await api.put(`/api/admin/orders/${editing}`, body);
      else id = (await api.post<{ id: number }>('/api/admin/orders', body)).id;
      notify('Pesanan tersimpan.');
      navigate(`/admin/pesanan/${id}`, true);
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid gap-4">
  <header>
    <a class="link" href="/admin/pesanan" onclick={(e) => link(e, '/admin/pesanan')}>Kembali ke daftar pesanan</a>
    <h1 class="page-title">{editing ? 'Ubah pesanan' : 'Pesanan baru'}</h1>
  </header>
  <Load loading={catalog.loading || !ready} error={catalog.error || loadError} retry={() => { catalog.reload(); if (editing) loadExisting(); }}>
    <form class="grid max-w-3xl gap-6" onsubmit={save}>
      {#if canPickBranch() && !editing}
        <label class="field">Dikerjakan di<select class="input" bind:value={branchId} onchange={() => { customer = null; }}>{#each activeBranches() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>
      {/if}

      <fieldset class="grid gap-2">
        <legend class="mb-1 font-sans text-base font-semibold text-ink">Pelanggan</legend>
        {#if customer}
          <p class="card flex items-center justify-between gap-3 px-4 py-1.5"><span><strong>{customer.name}</strong> {customer.organization}</span><button type="button" class="link min-w-11 justify-center px-2" onclick={() => { customer = null; search = ''; }}>Ganti</button></p>
        {:else if newCustomer}
          <div class="grid gap-3 sm:grid-cols-3">
            <label class="field">Nama<input class="input" required maxlength="80" bind:value={newCustomer.name} /></label>
            <label class="field">WhatsApp<input class="input" type="tel" maxlength="20" bind:value={newCustomer.phone} /></label>
            <label class="field">Komunitas atau instansi<input class="input" maxlength="100" bind:value={newCustomer.organization} /></label>
          </div>
          <button type="button" class="link justify-self-start" onclick={() => (newCustomer = null)}>Pakai pelanggan lama</button>
        {:else}
          <label class="field">Cari pelanggan<input class="input" type="search" autocomplete="off" placeholder="Ketik nama atau nomor" bind:value={search} onkeydown={(e) => e.key === 'Enter' && e.preventDefault()} /></label>
          {#if found.length}
            <ul class="card">{#each found as c (c.id)}<li class="border-b border-line last:border-0"><button type="button" class="flex min-h-11 w-full flex-wrap items-center gap-x-3 px-3 text-left" onclick={() => (customer = c)}><strong>{c.name}</strong><span class="text-muted">{c.organization}</span></button></li>{/each}</ul>
          {/if}
          <button type="button" class="btn justify-self-start" onclick={() => (newCustomer = { name: search, phone: '', organization: '' })}>Pelanggan baru</button>
        {/if}
      </fieldset>

      <fieldset class="grid gap-2">
        <legend class="mb-1 font-sans text-base font-semibold text-ink">Harus selesai</legend>
        <div class="flex flex-wrap gap-2">
          {#each [7, 14, 21, 30] as n (n)}<button type="button" class="chip" aria-pressed={deadline === addDays(today(), n)} onclick={() => (deadline = addDays(today(), n))}>{n} hari</button>{/each}
          <input class="input w-auto" type="date" required min={editing ? undefined : today()} aria-label="Tanggal selesai" bind:value={deadline} />
        </div>
      </fieldset>

      {#each items as item, index (item.uid)}
        {const product = $derived(products.find((p) => p.id === item.product_id))}
        <fieldset class="card grid gap-3 p-3 sm:p-4">
          <legend class="sr-only">Barang {index + 1}</legend>
          <div class="notched flex items-center justify-between gap-3 pb-3">
            <h2 class="section-title">Barang {index + 1}</h2>
            {#if items.length > 1}<button type="button" class="link" onclick={() => items.splice(index, 1)}>Hapus barang</button>{/if}
          </div>
          <div class="flex flex-wrap gap-2" role="group" aria-label="Produk">
            {#each products as p (p.id)}<button type="button" class="chip" aria-pressed={item.product_id === p.id} onclick={() => pickProduct(item, p.id)}>{p.name}</button>{/each}
          </div>
          {#if product}
            <div class="flex gap-2" role="group" aria-label="Cara mengisi ukuran">
              <button type="button" class="chip" aria-pressed={item.mode === 'ukuran'} onclick={() => (item.mode = 'ukuran')}>Ukuran standar</button>
              <button type="button" class="chip" aria-pressed={item.mode === 'badan'} onclick={() => (item.mode = 'badan')}>Ukur badan</button>
            </div>
            {#if item.mode === 'ukuran'}
              <SizeGrid bind:grid={item.grid} hasSleeve={product.has_sleeve} extras={product.size_extras} id={item.uid} />
            {:else}
              {#each item.measurements as m, mi (mi)}
                <div class="cut grid grid-cols-3 gap-2 pt-2 sm:grid-cols-6">
                  <label class="field col-span-3 sm:col-span-6">Nama orang {mi + 1}<input class="input" maxlength="60" bind:value={m.name} /></label>
                  {#each [['chest', 'Dada'], ['waist', 'Pinggang'], ['shoulder', 'Bahu'], ['length', 'Panjang'], ['arm', 'Lengan']] as const as [field, label] (field)}
                    <label class="field">{label} cm<input class="input" type="number" inputmode="numeric" min="0" max="300" value={m[field] || ''} oninput={(e) => (m[field] = Number(e.currentTarget.value) || 0)} /></label>
                  {/each}
                  {#if product.has_sleeve}<label class="field">Jenis lengan<select class="input" bind:value={m.sleeve}><option value="">Pendek</option><option value="panjang">Panjang</option></select></label>{/if}
                  <label class="field col-span-2 sm:col-span-4">Catatan<input class="input" maxlength="120" bind:value={m.note} /></label>
                  {#if item.measurements.length > 1}<button type="button" class="link" onclick={() => item.measurements.splice(mi, 1)}>Hapus orang</button>{/if}
                </div>
              {/each}
              <button type="button" class="btn justify-self-start" onclick={() => item.measurements.push(blankMeasure())}>Tambah orang</button>
            {/if}
            {#if product.options.length}
              <fieldset><legend class="font-semibold">Sablon dan bordir</legend>
                <div class="grid sm:grid-cols-2">{#each product.options as o (o.name)}<label class="check"><input type="checkbox" value={o.name} bind:group={item.options} />{o.name} <span class="text-muted">+{formatIDR(o.price)}</span></label>{/each}</div>
              </fieldset>
            {/if}
            {#if item.mode === 'ukuran'}
              <details open={item.names.length > 0}><summary class="link">Daftar nama dan nomor punggung</summary>
                <NameList bind:names={item.names} grid={item.grid} onFill={(g) => (item.grid = g)} />
              </details>
            {/if}
            <details open={Boolean(item.note || item.price_override) || product.base_price === 0}><summary class="link">Catatan dan harga khusus</summary>
              <div class="grid gap-3">
                <label class="field">Catatan barang<input class="input" maxlength="500" placeholder="Warna, kerah, posisi logo" bind:value={item.note} /></label>
                <label class="field">Harga satuan sendiri, kosongkan untuk harga daftar<MoneyInput bind:value={item.price_override} /></label>
              </div>
            </details>
            <p class="cut flex justify-between pt-2 text-lg"><span>Harga barang</span><strong class="money">{formatIDR(item.total)}</strong></p>
          {/if}
        </fieldset>
      {/each}
      <button type="button" class="btn justify-self-start" onclick={() => items.push(blank())}>Tambah barang lain</button>

      <div class="grid gap-3 sm:grid-cols-2">
        <label class="field">DP yang diminta<MoneyInput bind:value={dp} /></label>
        <label class="field">Potongan harga<MoneyInput bind:value={discount} /></label>
        <label class="field">Catatan untuk bengkel<textarea class="input" rows="2" maxlength="1000" bind:value={notes}></textarea></label>
        <label class="field">Catatan untuk pelanggan<textarea class="input" rows="2" maxlength="500" bind:value={customerNote}></textarea></label>
      </div>
      {#if !editing}<label class="check"><input type="checkbox" bind:checked={asQuote} />Simpan sebagai penawaran dulu</label>{/if}

      <div class="card flex flex-wrap items-center justify-between gap-4 p-4">
        <p class="leading-tight"><strong class="money text-2xl">{formatIDR(Math.max(subtotal - discount, 0))}</strong><span class="block text-sm text-muted">{pieces} potong</span></p>
        <button class="btn btn-primary" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan pesanan'}</button>
      </div>
    </form>
  </Load>
</div>
