<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { ArrowRight } from '@lucide/svelte';
  import { formatIDR } from '../lib/format';
  import Cta from '../site/Cta.svelte';
  import Pic from '../site/Pic.svelte';
  import { site } from '../site/state.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import { categories, fromPrice, studio } from './studio.svelte';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const cover = $derived(block.variant === 'foto');
  const centered = $derived(block.variant === 'tengah');
  const favorite = $derived(studio.products.find((x) => x.category === 'kaos') ?? studio.products[0]);
  onMount(() => studio.start());
</script>

{#if cover}
  <div class="site-backdrop">
    <Pic bare src={p.image} path="image" class="size-full" eager />
    <div class="pointer-events-none absolute inset-0 bg-[color-mix(in_srgb,var(--t-bg)_84%,transparent)]"></div>
  </div>
{/if}

<div class={['mx-auto grid max-w-7xl items-center gap-10 px-5 sm:px-8', centered && 'justify-items-center', !cover && !centered && 'lg:grid-cols-[minmax(0,1.08fr)_minmax(0,0.92fr)] lg:gap-14']}>
  <div class={['relative max-w-2xl', centered && 'text-center']}>
    {#if p.eyebrow || site.edit}
      <p class="jh-eyebrow mb-5">{site.company?.city && p.eyebrow ? `${site.company.city} & Sekitarnya · ` : ''}<Txt tag="span" value={p.eyebrow} path="eyebrow" /></p>
    {/if}
    <Txt tag="h1" class="jh-h1" value={p.title} path="title" />
    <p class={['mt-6 max-w-xl text-lg leading-relaxed text-[var(--jh-muted)]', centered && 'mx-auto']}>
      {#if p.tagline && site.company?.tagline}{site.company.tagline.replace(/\.?$/, '.')}{' '}{/if}<Txt tag="span" value={p.text} path="text" />
    </p>
    <div class={['mt-8 flex flex-wrap items-center gap-3', centered && 'justify-center']}>
      <Cta link={p.cta} path="cta" />
      <Cta link={p.cta2} path="cta2" ghost />
    </div>

    {#if p.stats}
      <dl class="mt-10 grid grid-cols-3 gap-3 border-t border-[var(--jh-line)] pt-6 sm:gap-8">
        <div>
          <dt class="text-xs font-semibold tracking-wide text-[var(--jh-muted)] uppercase">Harga grosir</dt>
          <dd class="mt-1 text-base font-bold tracking-tight sm:text-2xl">
            {#if studio.lowest !== null}{formatIDR(studio.lowest)}<span class="block text-xs font-normal text-[var(--jh-muted)] sm:inline">/pcs</span>{:else}<span class="text-sm font-semibold text-[var(--jh-muted)]">Per model</span>{/if}
          </dd>
        </div>
        <div>
          <dt class="text-xs font-semibold tracking-wide text-[var(--jh-muted)] uppercase">Estimasi{studio.product ? ` ${categories[studio.product.category] ?? studio.product.name}` : ''}</dt>
          <dd class="mt-1 text-base font-bold tracking-tight sm:text-2xl">
            {#if studio.days}±{studio.days} hari{:else}<span class="text-sm font-semibold text-[var(--jh-muted)]">Per model</span>{/if}
          </dd>
        </div>
        <div>
          <dt><Txt tag="span" class="block text-xs font-semibold tracking-wide text-[var(--jh-muted)] uppercase" value={p.pointLabel} path="pointLabel" /></dt>
          <dd><Txt tag="span" class="mt-1 block text-base font-bold tracking-tight sm:text-2xl" value={p.pointValue} path="pointValue" /></dd>
        </div>
      </dl>
    {/if}
  </div>

  {#if !cover}
    <div class={['relative w-full', block.variant === 'kiri' && 'lg:order-first']}>
      <Pic src={p.image} path="image" class={['shadow-[0_20px_50px_-24px_rgba(21,23,26,0.2)]', centered ? 'aspect-[4/3] sm:aspect-[21/9]' : 'aspect-[4/4.6]']} eager />
      {#if p.favorite && favorite}
        <button
          type="button"
          onclick={() => studio.show(favorite.id)}
          class="jh-paper group absolute inset-x-4 bottom-4 flex min-h-11 items-center justify-between gap-4 rounded-xl border border-[var(--jh-line)] p-4 text-left shadow-lg transition-transform hover:-translate-y-0.5 sm:right-auto sm:bottom-6 sm:left-6 sm:min-w-[17rem]"
        >
          <span>
            <span class="block text-xs font-semibold tracking-wide text-[var(--jh-accent)] uppercase">{p.favoriteLabel}</span>
            <strong class="mt-0.5 block text-base font-bold">{favorite.name}</strong>
            <span class="text-sm text-[var(--jh-muted)]">Mulai {formatIDR(fromPrice(favorite))} / potong</span>
          </span>
          <span class="grid size-10 shrink-0 place-items-center rounded-lg bg-[var(--jh-ink)] text-[var(--jh-surface)] transition-transform group-hover:translate-x-0.5" aria-hidden="true"><ArrowRight class="size-4" /></span>
        </button>
      {/if}
    </div>
  {/if}
</div>
