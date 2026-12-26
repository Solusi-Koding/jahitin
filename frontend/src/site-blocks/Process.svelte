<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { Layers, Ruler, ShieldCheck } from '@lucide/svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import { studio } from './studio.svelte';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const product = $derived(studio.product);
  const steps = $derived(product ? [{ name: 'Desain disetujui', days: product.design_days }, ...product.steps] : []);
  const icons = [ShieldCheck, Ruler, Layers];
  onMount(() => studio.start());
</script>

<div class={['mx-auto grid max-w-7xl gap-10 px-5 sm:px-8 lg:gap-14', block.variant !== 'atas' && 'lg:grid-cols-[22rem_minmax(0,1fr)]']}>
  <div>
    <Txt class="jh-eyebrow mb-2" value={p.eyebrow} path="eyebrow" />
    <h2 class="jh-h2">{studio.days ? `±${studio.days} hari ` : ''}<Txt tag="span" value={p.title} path="title" /></h2>
    <p class="mt-4 max-w-2xl text-sm leading-relaxed text-[var(--jh-muted)]">
      {#if product}Jadwal dihitung untuk <strong class="text-[var(--jh-ink)]">{product.name}</strong>.{' '}{/if}<Txt tag="span" value={p.text} path="text" />
    </p>
    <ul class={['mt-6 gap-3 border-t border-[var(--jh-line)] pt-6 text-sm', block.variant === 'atas' ? 'grid sm:grid-cols-3 sm:gap-6' : 'grid']}>
      {#each p.items ?? [] as item, i (i)}
        {const Icon = $derived(icons[i % 3])}
        <li class="flex items-start gap-2.5"><Icon class="mt-0.5 size-4 shrink-0 text-[var(--jh-accent)]" aria-hidden="true" /><Txt tag="span" value={item.text} path={`items.${i}.text`} /></li>
      {/each}
    </ul>
  </div>

  <ol class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
    {#each steps as s, i (s.name)}
      <li class="flex flex-col justify-between rounded-[min(var(--s-radius),1.25rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-5">
        <div class="flex items-baseline justify-between gap-2">
          <span class="jh-serif text-4xl leading-none text-[var(--jh-accent)]">{String(i + 1).padStart(2, '0')}</span>
          <span class="rounded-full bg-[var(--jh-tint)] px-2.5 py-0.5 text-xs font-semibold">{s.days} hari{i === 0 ? ' · sejak DP' : ''}</span>
        </div>
        <div class="mt-6">
          <h3 class="text-2xl leading-tight">{s.name}</h3>
          <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-[var(--jh-line)]"><div class="h-full rounded-full bg-[var(--jh-second)]" style={`width: ${Math.max(16, Math.round((s.days / Math.max(studio.days, 1)) * 100))}%`}></div></div>
        </div>
      </li>
    {/each}
  </ol>
</div>
