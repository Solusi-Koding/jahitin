<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { Check, Clock, Palette, Tag } from '@lucide/svelte';
  import { formatIDR } from '../lib/format';
  import Load from '../components/Load.svelte';
  import SizeGrid from '../components/SizeGrid.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import Heading from './Heading.svelte';
  import { photoOf, studio } from './studio.svelte';

  let { block }: { block: Block } = $props();
  const uid = $props.id();
  const product = $derived(studio.product);
  const quote = $derived(studio.quote);
  const total = $derived(studio.total);

  onMount(() => studio.start());
  $effect(() => studio.price());

  const fillTeam = () => (studio.grid = { 'S|pendek': 2, 'M|pendek': 4, 'L|pendek': 4, 'XL|pendek': 2 });
  const fillCommunity = () => (studio.grid = { 'M|pendek': 10, 'L|pendek': 10, 'XL|pendek': 4 });
</script>

<div class="mx-auto max-w-7xl scroll-mt-24 px-5 sm:px-8" data-calculator>
  <div class="mb-8 flex flex-wrap items-end justify-between gap-4">
    <div>
      <Heading {block} />
      <Txt class="mt-3 max-w-xl text-sm text-[var(--jh-muted)]" value={block.props.text} path="text" />
    </div>
    {#if product}
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span class="text-[var(--jh-muted)]">Isi cepat:</span>
        <button type="button" class="jh-btn jh-btn-ghost text-xs" onclick={fillTeam}>12 pcs (tim kecil)</button>
        <button type="button" class="jh-btn jh-btn-ghost text-xs" onclick={fillCommunity}>24 pcs (komunitas)</button>
        {#if total > 0}<button type="button" class="min-h-11 px-2 text-xs font-semibold text-[var(--jh-muted)] underline underline-offset-4 hover:text-[var(--jh-ink)]" onclick={() => (studio.grid = {})}>Kosongkan</button>{/if}
      </div>
    {/if}
  </div>

  <Load loading={studio.loading} error={studio.error} empty={!studio.products.length} emptyText="Daftar produk belum tersedia. Hubungi kami lewat WhatsApp." retry={() => studio.load()}>
    {#if product}
      <div class="mb-6 flex gap-2 overflow-x-auto pb-1" role="tablist" aria-label="Pilih model pakaian">
        {#each studio.products as p (p.id)}
          <button
            type="button"
            role="tab"
            aria-selected={p.id === product.id}
            onclick={() => (studio.productId = p.id)}
            class={`flex min-h-11 shrink-0 items-center gap-2.5 rounded-full border py-1.5 pr-4 pl-1.5 text-sm font-semibold transition-all ${p.id === product.id ? 'border-[var(--jh-ink)] bg-[var(--jh-ink)] text-[var(--jh-bg)] shadow-sm' : 'border-[var(--jh-line-strong)] bg-[var(--jh-surface)] hover:border-[var(--jh-ink)]'}`}
          >
            <img src={photoOf(p.category)} alt="" width="32" height="32" class="size-8 rounded-full object-cover" />
            {p.name}
          </button>
        {/each}
      </div>

      <div class={['grid items-start gap-6', block.variant === 'kiri' ? 'lg:grid-cols-[22.5rem_minmax(0,1fr)]' : 'lg:grid-cols-[minmax(0,1fr)_22.5rem]']}>
        <div class="rounded-[var(--s-radius)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-5 shadow-[0_12px_40px_-24px_rgba(21,23,26,0.16)] sm:p-7">
          <div class="mb-5 flex flex-wrap items-center justify-between gap-4 border-b border-[var(--jh-line)] pb-5">
            <div class="flex items-center gap-4">
              <img src={photoOf(product.category)} alt={product.name} width="72" height="72" class="size-16 rounded-xl bg-[var(--jh-tint)] object-cover sm:size-18" />
              <div>
                <h3 class="text-3xl leading-none">{product.name}</h3>
                <p class="mt-1 text-sm text-[var(--jh-muted)]">{product.fabric}</p>
              </div>
            </div>
            <div class="rounded-lg bg-[var(--jh-tint)] px-3.5 py-2 text-right">
              <span class="block text-xs font-semibold tracking-wide text-[var(--jh-muted)] uppercase">Harga satuan awal</span>
              <strong class="text-base font-bold">{formatIDR(product.base_price)}</strong>
            </div>
          </div>

          <div class="jahitin-size-wrap"><SizeGrid bind:grid={studio.grid} hasSleeve={product.has_sleeve} extras={product.size_extras} id={uid} /></div>

          {#if product.has_sleeve && product.long_sleeve_extra}
            <p class="mt-3 text-sm text-[var(--jh-muted)]">Lengan panjang tambah <strong class="text-[var(--jh-ink)]">{formatIDR(product.long_sleeve_extra)}</strong> per potong.</p>
          {/if}

          {#if product.options.length}
            <fieldset class="mt-7 border-t border-[var(--jh-line)] pt-6">
              <legend class="mb-3 flex items-center gap-2 text-sm font-bold tracking-wide uppercase"><Palette class="size-4 text-[var(--jh-accent)]" aria-hidden="true" />Tambahan sablon & bordir</legend>
              <div class="grid gap-2.5 sm:grid-cols-2">
                {#each product.options as o (o.name)}
                  {const active = $derived(studio.picked.includes(o.name))}
                  <button
                    type="button"
                    aria-pressed={active}
                    onclick={() => studio.toggle(o.name)}
                    class={`flex min-h-14 items-center justify-between gap-3 rounded-xl border px-4 py-3 text-left transition-all ${active ? 'border-[var(--jh-accent)] bg-[var(--jh-accent-soft)]' : 'border-[var(--jh-line)] bg-[var(--jh-tint)] hover:border-[var(--jh-line-strong)]'}`}
                  >
                    <span class="flex min-w-0 items-center gap-3">
                      <span class={`grid size-5 shrink-0 place-items-center rounded border ${active ? 'border-[var(--jh-primary)] bg-[var(--jh-primary)] text-[var(--jh-on)]' : 'border-[var(--jh-line-strong)] bg-[var(--jh-surface)]'}`}>{#if active}<Check class="size-3.5" strokeWidth={3} aria-hidden="true" />{/if}</span>
                      <span class="min-w-0"><strong class="block text-sm font-semibold">{o.name}</strong><span class="text-xs text-[var(--jh-muted)] capitalize">{o.kind}</span></span>
                    </span>
                    <span class="shrink-0 text-sm font-semibold">+{formatIDR(o.price)}</span>
                  </button>
                {/each}
              </div>
            </fieldset>
          {/if}
        </div>

        <aside class={['jh-ticket sticky top-20 rounded-[var(--s-radius)] p-6 shadow-[0_24px_60px_-20px_rgba(21,23,26,0.45)]', block.variant === 'kiri' && 'lg:order-first']} aria-live="polite" aria-busy={studio.pricing}>
          <div class="flex items-center justify-between gap-2 border-b border-[var(--jh-dark-line)] pb-4">
            <span class="text-xs font-semibold tracking-wider text-white/75 uppercase">{total ? 'Rata-rata per potong' : 'Estimasi per potong'}</span>
            <span class="rounded-full bg-[var(--jh-dark-surface)] px-2.5 py-0.5 text-xs font-medium text-white/85">{total ? `${total} potong` : 'Belum diisi'}</span>
          </div>

          <div class="mt-4">
            <p class="jh-serif text-[3.3rem] leading-none sm:text-[3.6rem]">{formatIDR(studio.perPiece)}</p>
            {#if studio.savings > 0}
              <p class="mt-2 inline-flex items-center gap-1.5 rounded-full bg-emerald-500/15 px-2.5 py-0.5 text-xs font-semibold text-emerald-300"><Tag class="size-3.5" aria-hidden="true" />Hemat {formatIDR(studio.savings)} / potong dari harga satuan</p>
            {/if}
          </div>

          {#if studio.priceError}<p class="mt-3 rounded-lg bg-red-500/15 px-3 py-2 text-sm font-medium text-red-200" role="alert">{studio.priceError}</p>{/if}

          <div class="mt-5 flex items-baseline justify-between gap-3 border-y border-[var(--jh-dark-line)] py-4">
            <span class="text-sm text-white/75">Total {total} potong</span>
            <strong class="text-xl font-bold tracking-tight">{formatIDR(total ? quote?.total : 0)}</strong>
          </div>

          {#if product.tiers.length}
            <div class="mt-5">
              {#if quote?.need}
                <p class="text-sm text-white/85">Tambah <strong class="text-[var(--jh-glow)]">{quote.need} potong lagi</strong> untuk turun ke harga dasar <strong class="text-white">{formatIDR(quote.next_price)}</strong>.</p>
                <div class="mt-2.5 h-2 overflow-hidden rounded-full bg-[var(--jh-dark-surface)]"><div class="h-full rounded-full bg-[var(--jh-glow)] transition-all duration-300" style={`width: ${studio.progress}%`}></div></div>
              {:else if total}
                <p class="text-sm font-medium text-emerald-300">Sudah dapat tingkat harga grosir terbaik.</p>
                <div class="mt-2.5 h-2 rounded-full bg-emerald-400"></div>
              {/if}
              <ul class="mt-4 space-y-1.5 text-sm">
                {#each [{ min_qty: 1, price: product.base_price }, ...product.tiers] as t (t.min_qty)}
                  <li class={`flex items-center justify-between rounded-lg px-2.5 py-1.5 ${quote?.tier_min === t.min_qty && total > 0 ? 'bg-white/12 font-semibold text-white' : 'text-white/70'}`}><span>Mulai {t.min_qty} potong</span><span>{formatIDR(t.price)}</span></li>
                {/each}
              </ul>
            </div>
          {/if}

          <p class="mt-5 flex items-center gap-2 text-sm text-white/75"><Clock class="size-4 shrink-0 text-[var(--jh-glow)]" aria-hidden="true" />Estimasi pengerjaan sekitar {studio.days} hari kerja.</p>
          <button type="button" class="jh-btn jh-btn-primary mt-5 w-full justify-center" disabled={!total} onclick={() => studio.ask()}>{block.props.button || 'Minta penawaran resmi'}</button>
          {#if !total}<p class="mt-2 text-center text-xs text-white/70">Isi minimal satu ukuran untuk mengirim permintaan.</p>{/if}
        </aside>
      </div>
    {/if}
  </Load>
</div>
