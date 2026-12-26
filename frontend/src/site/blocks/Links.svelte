<script lang="ts">
  import { ArrowUpRight } from '@lucide/svelte';
  import { link as go } from '../../lib/router.svelte';
  import Head from '../Head.svelte';
  import Ikon from '../Ikon.svelte';
  import { isExternal, resolveHref } from '../links';
  import { site } from '../state.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const grid = $derived(block.variant === 'kotak');
</script>

<div class={['site-wrap grid gap-8', !grid && 'max-w-xl!']}>
  <Head {p} center />
  <ul class={grid ? 'grid grid-cols-2 gap-3 @3xl:grid-cols-4 @3xl:gap-4' : 'grid gap-3'}>
    {#each p.items as item, i (i)}
      {const href = $derived(resolveHref(item.href))}
      {#if href || site.edit}
        <li>
          <a href={href || '#'} target={isExternal(href) ? '_blank' : undefined} rel={isExternal(href) ? 'noopener' : undefined} onclick={(e) => href.startsWith('/') && go(e, href)} class={['site-card flex h-full min-h-16 gap-4 p-5 font-bold transition-colors hover:border-site-accent', grid ? 'flex-col justify-between gap-8' : 'items-center']}>
            <span class="text-site-accent"><Ikon name={item.icon} /></span>
            <span class="flex flex-1 items-end justify-between gap-2"><Txt tag="span" value={item.label} path={`items.${i}.label`} /><ArrowUpRight class="size-5 shrink-0 text-site-muted" aria-hidden="true" /></span>
          </a>
        </li>
      {/if}
    {/each}
  </ul>
</div>
