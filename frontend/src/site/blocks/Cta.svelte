<script lang="ts">
  import Button from '../Cta.svelte';
  import Pic from '../Pic.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#snippet buttons()}<div class="flex flex-wrap gap-3"><Button link={p.cta} path="cta" /><Button link={p.cta2} path="cta2" ghost /></div>{/snippet}

{#if block.variant === 'baris'}
  <div class="site-wrap flex flex-wrap items-center justify-between gap-7">
    <div class="grid max-w-2xl gap-2"><Txt tag="h2" class="site-h2" value={p.title} path="title" /><Txt class="site-lead" value={p.text} path="text" /></div>
    {@render buttons()}
  </div>
{:else if block.variant === 'foto'}
  <div class="site-wrap">
    <div class="relative isolate grid min-h-96 content-end overflow-hidden rounded-[var(--s-radius)] p-7 text-white [--t-ink:#fff] [--t-muted:#f1f1f1] [--t-accent:#fff] @3xl:p-14">
      <Pic bare src={p.image} path="image" class="absolute! inset-0 -z-10" />
      <div class="pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(to_top,rgb(0_0_0/0.86),rgb(0_0_0/0.55))]"></div>
      <div class="grid max-w-2xl gap-5"><Txt tag="h2" class="site-h2" value={p.title} path="title" /><Txt class="site-lead" value={p.text} path="text" />{@render buttons()}</div>
    </div>
  </div>
{:else}
  <div class="site-wrap grid justify-items-center gap-6 text-center">
    <Txt tag="h2" class="site-h1 max-w-3xl" value={p.title} path="title" /><Txt class="site-lead max-w-xl" value={p.text} path="text" />{@render buttons()}
  </div>
{/if}
