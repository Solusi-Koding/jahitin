<script lang="ts">
  import { Check } from '@lucide/svelte';
  import Cta from '../Cta.svelte';
  import Head from '../Head.svelte';
  import Pic from '../Pic.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#snippet badge(item: any, i: number)}
  {#if item.badge}<Txt tag="span" class="rounded-full bg-site-btn px-3 py-1 text-xs font-bold text-site-on" value={item.badge} path={`items.${i}.badge`} />{/if}
{/snippet}

<div class="site-wrap grid gap-10">
  <Head {p} center={block.variant === 'paket'} />
  {#if block.variant === 'daftar'}
    <ul class="grid gap-x-14 @3xl:grid-cols-2">
      {#each p.items as item, i (i)}
        <li class="border-b border-site-line py-5">
          <div class="flex items-baseline gap-3">
            <Txt tag="h3" class="site-h3" value={item.name} path={`items.${i}.name`} />{@render badge(item, i)}
            <span class="min-w-6 flex-1 translate-y-[-0.25em] border-b-2 border-dotted border-site-line"></span>
            <Txt tag="span" class="shrink-0 font-bold tabular-nums text-site-accent" value={item.price} path={`items.${i}.price`} />
          </div>
          <Txt class="mt-1 text-site-muted" value={item.text} path={`items.${i}.text`} />
        </li>
      {/each}
    </ul>
  {:else if block.variant === 'paket'}
    <ul class="flex flex-wrap items-stretch justify-center gap-5">
      {#each p.items as item, i (i)}
        <li class={['site-card flex w-full flex-col gap-5 p-7 @2xl:w-[calc(50%-0.7rem)] @4xl:w-[calc(33.333%-0.9rem)]', item.badge && 'border-site-accent! outline outline-1 outline-site-accent']}>
          <div class="flex min-h-7 items-start justify-between gap-2"><Txt tag="h3" class="site-h3" value={item.name} path={`items.${i}.name`} />{@render badge(item, i)}</div>
          <Txt class="site-h2 leading-none!" value={item.price} path={`items.${i}.price`} />
          <ul class="grid flex-1 content-start gap-2.5 border-t border-site-line pt-5">
            {#each (item.text ?? '').split('\n').filter(Boolean) as line, n (n)}
              <li class="flex gap-2.5"><Check class="mt-1 size-4 shrink-0 text-site-accent" strokeWidth={3} aria-hidden="true" />{line}</li>
            {/each}
          </ul>
          <Cta link={item.cta} path={`items.${i}.cta`} ghost={!item.badge} class="w-full" />
        </li>
      {/each}
    </ul>
  {:else if block.variant === 'sorot'}
    <ul class="grid gap-12 @3xl:gap-20">
      {#each p.items as item, i (i)}
        <li class="grid items-center gap-7 @3xl:grid-cols-2 @3xl:gap-14">
          <Pic src={item.image} path={`items.${i}.image`} alt={item.name} class={['aspect-[4/3]', i % 2 && '@3xl:order-2']} />
          <div class="grid justify-items-start gap-4">
            {@render badge(item, i)}
            <Txt tag="h3" class="site-h2" value={item.name} path={`items.${i}.name`} />
            <Txt class="site-lead" value={item.text} path={`items.${i}.text`} />
            <Txt class="text-xl font-bold text-site-accent" value={item.price} path={`items.${i}.price`} />
            <Cta link={item.cta} path={`items.${i}.cta`} />
          </div>
        </li>
      {/each}
    </ul>
  {:else}
    <ul class="grid grid-cols-1 gap-5 @lg:grid-cols-2 @4xl:grid-cols-3">
      {#each p.items as item, i (i)}
        <li class="site-card flex flex-col overflow-hidden">
          <div class="relative">
            <Pic bare src={item.image} path={`items.${i}.image`} alt={item.name} class="aspect-[4/3]" />
            <div class="absolute top-3 left-3">{@render badge(item, i)}</div>
          </div>
          <div class="flex flex-1 flex-col gap-2 p-5">
            <div class="flex items-start justify-between gap-3"><Txt tag="h3" class="site-h3" value={item.name} path={`items.${i}.name`} /><Txt tag="span" class="shrink-0 font-bold text-site-accent" value={item.price} path={`items.${i}.price`} /></div>
            <Txt class="flex-1 text-site-muted" value={item.text} path={`items.${i}.text`} />
            <Cta link={item.cta} path={`items.${i}.cta`} ghost class="mt-3 w-full" />
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>
