<script lang="ts">
  import { Check } from '@lucide/svelte';
  import Cta from '../Cta.svelte';
  import Pic from '../Pic.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#snippet copy(center = false)}
  <div class={['grid gap-5', center && 'mx-auto max-w-3xl justify-items-center text-center']}>
    <Txt class="font-semibold text-site-accent" value={p.eyebrow} path="eyebrow" />
    <Txt tag="h1" class="site-h1" value={p.title} path="title" />
    <Txt class="site-lead max-w-xl" value={p.text} path="text" />
    <div class={['mt-2 flex flex-wrap gap-3', center && 'justify-center']}>
      <Cta link={p.cta} path="cta" />
      <Cta link={p.cta2} path="cta2" ghost />
    </div>
    {#if p.points?.length}
      <ul class={['mt-3 flex flex-wrap gap-x-6 gap-y-2 text-[0.95rem] font-medium', center && 'justify-center']}>
        {#each p.points as point, i (i)}
          <li class="flex items-center gap-2"><Check class="size-4 shrink-0 text-site-accent" strokeWidth={3} aria-hidden="true" /><Txt tag="span" value={point.text} path={`points.${i}.text`} /></li>
        {/each}
      </ul>
    {/if}
  </div>
{/snippet}

{#if block.variant === 'sampul'}
  <div class="relative isolate grid min-h-[min(44rem,82cqi)] items-end @max-2xl:min-h-[34rem]">
    <Pic bare src={p.image} path="image" class="absolute! inset-0 -z-10" eager />
    <!-- White text needs this much shade even over a bright photo. -->
    <div class="pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(to_top,rgb(0_0_0/0.86),rgb(0_0_0/0.62)_55%,rgb(0_0_0/0.4))]"></div>
    <div class="site-wrap py-16 [--t-accent:#fff] [--t-ink:#fff] [--t-muted:#f1f1f1] text-white @3xl:py-24"><div class="max-w-3xl">{@render copy()}</div></div>
  </div>
{:else if block.variant === 'tengah'}
  <div class="site-wrap grid gap-10 @3xl:gap-14">
    {@render copy(true)}
    <Pic src={p.image} path="image" class="aspect-[4/3] w-full @3xl:aspect-[21/9]" eager />
  </div>
{:else if block.variant === 'teks'}
  <div class="site-wrap">{@render copy(true)}</div>
{:else if block.variant === 'kolase'}
  <div class="site-wrap grid items-center gap-10 @4xl:grid-cols-[1.05fr_1fr] @4xl:gap-14">
    {@render copy()}
    <div class="grid grid-cols-[1.25fr_1fr] gap-3 @3xl:gap-4">
      <Pic src={p.image} path="image" class="row-span-2 aspect-[3/4.4]" eager />
      <Pic src={p.image2} path="image2" class="mt-8" eager />
      <Pic src={p.image3} path="image3" class="mb-8" eager />
    </div>
  </div>
{:else if block.variant === 'bingkai'}
  <div class="site-wrap">
    <div class="site-card grid overflow-hidden @4xl:grid-cols-[1.1fr_1fr]">
      <div class="self-center p-7 @3xl:p-12 @5xl:p-16">{@render copy()}</div>
      <Pic bare src={p.image} path="image" class="min-h-72 @4xl:min-h-[32rem]" eager />
    </div>
  </div>
{:else}
  <div class="site-wrap grid items-center gap-10 @4xl:grid-cols-[1.08fr_1fr] @4xl:gap-16">
    {@render copy()}
    <Pic src={p.image} path="image" class="aspect-[4/3] @4xl:aspect-[1/1.02]" eager />
  </div>
{/if}
