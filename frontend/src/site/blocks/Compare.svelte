<script lang="ts">
  import { MoveHorizontal } from '@lucide/svelte';
  import Head from '../Head.svelte';
  import Pic from '../Pic.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  let at = $state(50);
</script>

<div class="site-wrap grid gap-9">
  <Head {p} center={block.variant !== 'berdampingan'} />
  {#if block.variant === 'berdampingan'}
    <div class="grid gap-5 @2xl:grid-cols-2">
      {#each [['before', p.beforeLabel], ['after', p.afterLabel]] as [key, label] (key)}
        <figure class="grid gap-3"><Pic src={p[key]} path={key} alt={label} class="aspect-[4/3]" /><figcaption class="font-bold">{label}</figcaption></figure>
      {/each}
    </div>
  {:else}
    <div class="site-pic relative mx-auto aspect-[4/3] w-full max-w-4xl @3xl:aspect-[16/9]">
      <Pic bare src={p.after} path="after" alt={p.afterLabel} class="absolute! inset-0" />
      <div class="absolute inset-0" style:clip-path={`inset(0 ${100 - at}% 0 0)`}><Pic bare src={p.before} path="before" alt={p.beforeLabel} class="size-full" /></div>
      <span class="pointer-events-none absolute top-4 left-4 rounded-full bg-black/75 px-3 py-1 text-sm font-bold text-white">{p.beforeLabel}</span>
      <span class="pointer-events-none absolute top-4 right-4 rounded-full bg-black/75 px-3 py-1 text-sm font-bold text-white">{p.afterLabel}</span>
      <div class="pointer-events-none absolute inset-y-0 w-1 -translate-x-1/2 bg-white shadow" style:left={`${at}%`}><span class="absolute top-1/2 left-1/2 grid size-12 -translate-1/2 place-items-center rounded-full bg-white text-black shadow-lg"><MoveHorizontal class="size-5" /></span></div>
      <input type="range" min="0" max="100" class="absolute inset-0 size-full cursor-ew-resize opacity-0" aria-label={`Geser untuk membandingkan ${p.beforeLabel} dan ${p.afterLabel}`} bind:value={at} />
    </div>
  {/if}
</div>
