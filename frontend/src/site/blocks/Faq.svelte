<script lang="ts">
  import { Plus } from '@lucide/svelte';
  import Cta from '../Cta.svelte';
  import Head from '../Head.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#if block.variant === 'terbuka'}
  <div class="site-wrap grid gap-10">
    <Head {p} />
    <dl class="grid gap-x-12 gap-y-8 @3xl:grid-cols-2">
      {#each p.items as item, i (i)}
        <div class="grid content-start gap-2 border-t border-site-line pt-5">
          <dt><Txt tag="span" class="site-h3 block" value={item.q} path={`items.${i}.q`} /></dt>
          <dd><Txt class="whitespace-pre-line text-site-muted" value={item.a} path={`items.${i}.a`} /></dd>
        </div>
      {/each}
    </dl>
    <div><Cta link={p.cta} path="cta" ghost /></div>
  </div>
{:else}
  <div class={['site-wrap grid gap-9', block.variant === 'samping' ? '@3xl:grid-cols-[1fr_1.5fr] @3xl:gap-16' : 'max-w-3xl!']}>
    <div class="grid content-start gap-6"><Head {p} />{#if block.variant === 'samping'}<div><Cta link={p.cta} path="cta" ghost /></div>{/if}</div>
    <div class="border-t border-site-line">
      {#each p.items as item, i (i)}
        <details class="group border-b border-site-line" open={i === 0} name={`faq-${block.id}`}>
          <summary class="flex min-h-14 cursor-pointer list-none items-center justify-between gap-4 py-4 [&::-webkit-details-marker]:hidden">
            <Txt tag="span" class="site-h3" value={item.q} path={`items.${i}.q`} />
            <Plus class="size-5 shrink-0 transition-transform group-open:rotate-45" aria-hidden="true" />
          </summary>
          <Txt class="max-w-prose pb-6 whitespace-pre-line text-site-muted" value={item.a} path={`items.${i}.a`} />
        </details>
      {/each}
    </div>
    {#if block.variant !== 'samping'}<div><Cta link={p.cta} path="cta" ghost /></div>{/if}
  </div>
{/if}
