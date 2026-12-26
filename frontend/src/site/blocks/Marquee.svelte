<script lang="ts">
  import Ikon from '../Ikon.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  // Repeated until one half is wider than any screen; the second half makes the loop seamless.
  const run = $derived(p.items.length ? Array.from({ length: Math.ceil(12 / p.items.length) }, () => p.items).flat() : []);
</script>

{#snippet entry(item: any)}
  <span class="site-h3 flex items-center gap-3 whitespace-nowrap"><Ikon name={item.icon} class="size-5 shrink-0 text-site-accent" />{item.text}</span>
{/snippet}

{#if block.variant === 'diam'}
  <ul class="site-wrap flex flex-wrap justify-center gap-x-10 gap-y-4">{#each p.items as item, i (i)}<li>{@render entry(item)}</li>{/each}</ul>
{:else}
  <ul class="sr-only">{#each p.items as item, i (i)}<li>{item.text}</li>{/each}</ul>
  <div class="overflow-hidden" aria-hidden="true">
    <div class="site-marquee flex w-max">{#each [0, 1] as half (half)}<div class="flex shrink-0 gap-12 pr-12">{#each run as item, i (i)}{@render entry(item)}{/each}</div>{/each}</div>
  </div>
{/if}
