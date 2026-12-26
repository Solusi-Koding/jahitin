<script lang="ts">
  import '../pages/public/public.css';
  import { onMount } from 'svelte';
  import { ArrowRight } from '@lucide/svelte';
  import { formatIDR } from '../lib/format';
  import Load from '../components/Load.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';
  import Heading from './Heading.svelte';
  import { fromPrice, studio } from './studio.svelte';

  let { block }: { block: Block } = $props();
  onMount(() => studio.start());
</script>

<div class="mx-auto max-w-7xl px-5 sm:px-8">
  <div class="flex flex-wrap items-end justify-between gap-4">
    <Heading {block} />
    <Txt class="text-sm text-[var(--jh-muted)]" value={block.props.text} path="text" />
  </div>
  <Load loading={studio.loading} error={studio.error} empty={!studio.products.length} retry={() => studio.load()}>
    <div class="mt-8 border-t border-[var(--jh-ink)]">
      {#each studio.products as p (p.id)}
        <button type="button" onclick={() => studio.show(p.id)} class="group grid w-full gap-x-8 gap-y-2 border-b border-[var(--jh-line)] py-5 text-left transition-colors hover:bg-[var(--jh-tint)] md:grid-cols-[15rem_minmax(0,1.2fr)_minmax(0,1fr)_10rem] md:items-center md:px-3">
          <span class="jh-serif text-3xl leading-none group-hover:text-[var(--jh-accent)]">{p.name}</span>
          <span><strong class="block text-sm font-semibold">{p.fabric}</strong><span class="text-sm text-[var(--jh-muted)]">{p.description}</span></span>
          <span class="text-sm text-[var(--jh-muted)]">{p.options.length ? p.options.map((o) => o.name).join(', ') : 'Menyesuaikan contoh & permintaan'}</span>
          <span class="flex items-center gap-2 md:justify-end">
            <span class="md:text-right"><span class="block text-xs text-[var(--jh-muted)] uppercase">Mulai</span><strong class="text-base font-bold">{formatIDR(fromPrice(p))}</strong></span>
            <ArrowRight class="size-4 text-[var(--jh-muted)] transition-transform group-hover:translate-x-1 group-hover:text-[var(--jh-accent)]" aria-hidden="true" />
          </span>
        </button>
      {/each}
    </div>
  </Load>
</div>
