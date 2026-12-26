<script lang="ts">
  import { Star } from '@lucide/svelte';
  import Head from '../Head.svelte';
  import Pic from '../Pic.svelte';
  import { site } from '../state.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#snippet who(item: any, i: number)}
  <div class="flex items-center gap-3">
    {#if item.image || site.edit}<Pic src={item.image} path={`items.${i}.image`} class="size-12 shrink-0 rounded-full!" />{/if}
    <div><Txt class="font-bold" value={item.name} path={`items.${i}.name`} /><Txt class="text-sm text-site-muted" value={item.role} path={`items.${i}.role`} /></div>
  </div>
{/snippet}

{#snippet stars(n: number)}
  {#if n > 0}<div class="flex gap-0.5 text-site-accent" role="img" aria-label={`${n} dari 5 bintang`}>{#each { length: n } as _, s (s)}<Star class="size-4 fill-current" aria-hidden="true" />{/each}</div>{/if}
{/snippet}

<div class="site-wrap grid gap-10">
  {#if block.variant === 'besar'}
    {#each p.items.slice(0, 1) as item, i (i)}
      <figure class="mx-auto grid max-w-3xl justify-items-center gap-7 text-center">
        {@render stars(Number(item.stars))}
        <blockquote><Txt class="site-h2" value={item.text} path={`items.${i}.text`} /></blockquote>
        <figcaption>{@render who(item, i)}</figcaption>
      </figure>
    {/each}
  {:else}
    <Head {p} />
    <ul class={block.variant === 'geser' ? 'site-strip' : 'gap-4 @2xl:columns-2 @4xl:columns-3'}>
      {#each p.items as item, i (i)}
        <li class={['site-card grid content-between gap-5 p-6', block.variant === 'geser' ? 'w-[min(22rem,84cqi)]' : 'mb-4 break-inside-avoid']}>
          <div class="grid gap-3">{@render stars(Number(item.stars))}<Txt class="text-[1.05rem] leading-relaxed" value={item.text} path={`items.${i}.text`} /></div>
          {@render who(item, i)}
        </li>
      {/each}
    </ul>
  {/if}
</div>
