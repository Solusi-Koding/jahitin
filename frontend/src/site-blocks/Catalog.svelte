<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { Check } from '@lucide/svelte';
  import { formatIDR } from '../lib/format';
  import Load from '../components/Load.svelte';
  import Pic from '../site/Pic.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import Heading from './Heading.svelte';
  import { categories, fromPrice, photoKey, photoOf, studio } from './studio.svelte';

  let { block }: { block: Block } = $props();
  const even = $derived(block.variant === 'rata');
  onMount(() => studio.start());
</script>

<div class="mx-auto max-w-7xl px-5 sm:px-8">
  <div class="flex flex-wrap items-end justify-between gap-4">
    <Heading {block} />
    <Txt class="max-w-sm text-sm leading-relaxed text-[var(--jh-muted)]" value={block.props.text} path="text" />
  </div>

  <div class="mt-10">
    <Load loading={studio.loading} error={studio.error} empty={!studio.products.length} emptyText="Katalog belum tersedia." retry={() => studio.load()}>
      <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {#each studio.products as p, i (p.id)}
          {const big = $derived(i === 0 && !even)}
          {const active = $derived(studio.product?.id === p.id)}
          <article class={['jh-look-card group flex flex-col overflow-hidden rounded-[var(--s-radius)] border bg-[var(--jh-surface)] transition-colors', active ? 'border-[var(--jh-ink)] ring-1 ring-[var(--jh-ink)]' : 'border-[var(--jh-line)] hover:border-[var(--jh-line-strong)]', big && 'sm:col-span-2 lg:grid lg:grid-cols-[1.05fr_0.95fr]']}>
            <div class={['relative overflow-hidden bg-[var(--jh-tint)]', big ? 'aspect-[16/10] lg:aspect-auto lg:min-h-[20rem]' : 'aspect-[4/3]']}>
              <Pic bare src={photoOf(p.category, block.props)} path={photoKey(p.category)} alt={p.name} class="jh-card-img size-full" />
              <span class="pointer-events-none absolute right-3 bottom-3 rounded-md bg-[var(--jh-surface)] px-2.5 py-1 text-xs font-semibold">{categories[p.category] ?? 'Custom'}</span>
            </div>

            <div class="flex flex-1 flex-col p-5 sm:p-6">
              <div class="flex items-start justify-between gap-3">
                <div>
                  <h3 class="text-3xl leading-tight">{p.name}</h3>
                  <p class="mt-1 text-xs font-semibold tracking-wide text-[var(--jh-muted)] uppercase">{p.fabric}</p>
                </div>
                {#if active}<span class="grid size-7 shrink-0 place-items-center rounded-full bg-[var(--jh-primary)] text-[var(--jh-on)]" title="Dipilih di kalkulator"><Check class="size-3.5" strokeWidth={2.8} aria-hidden="true" /></span>{/if}
              </div>
              <p class="mt-3 text-sm leading-relaxed text-[var(--jh-muted)]">{p.description}</p>
              <div class="mt-4 flex flex-wrap gap-1.5">
                {#each p.options.slice(0, 3) as o (o.name)}<span class="rounded-full border border-[var(--jh-line)] px-2.5 py-0.5 text-xs font-medium text-[var(--jh-muted)]">{o.name}</span>{/each}
              </div>
              <div class="mt-auto flex flex-wrap items-end justify-between gap-3 pt-5">
                <div>
                  <span class="block text-xs text-[var(--jh-muted)]">Mulai grosir</span>
                  <strong class="text-xl font-bold tracking-tight">{formatIDR(fromPrice(p))}</strong>
                </div>
                <button type="button" class="jh-btn jh-btn-ghost text-sm" onclick={() => studio.show(p.id)}>Hitung model ini</button>
              </div>
            </div>
          </article>
        {/each}
      </div>
    </Load>
  </div>
</div>
