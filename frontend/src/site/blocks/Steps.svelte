<script lang="ts">
  import Head from '../Head.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#if block.variant === 'garis'}
  <div class="site-wrap grid gap-10 @3xl:grid-cols-[1fr_1.35fr] @3xl:gap-16">
    <Head {p} />
    <ol class="grid">
      {#each p.items as item, i (i)}
        <li class="grid grid-cols-[2.75rem_1fr] gap-5">
          <div class="flex flex-col items-center">
            <span class="grid size-11 shrink-0 place-items-center rounded-full bg-site-btn font-bold text-site-on">{i + 1}</span>
            {#if i < p.items.length - 1}<span class="w-0.5 flex-1 bg-site-line"></span>{/if}
          </div>
          <div class="grid content-start gap-1.5 pt-2 pb-9"><Txt tag="h3" class="site-h3" value={item.title} path={`items.${i}.title`} /><Txt class="text-site-muted" value={item.text} path={`items.${i}.text`} /></div>
        </li>
      {/each}
    </ol>
  </div>
{:else}
  <div class="site-wrap grid gap-10">
    <Head {p} center={block.variant === 'kartu'} />
    <ol class={['grid gap-5 @2xl:grid-cols-2', p.items.length === 3 ? '@4xl:grid-cols-3' : p.items.length > 3 && '@4xl:grid-cols-4', block.variant !== 'kartu' && 'gap-x-10 gap-y-8 border-t border-site-line pt-8']}>
      {#each p.items as item, i (i)}
        <li class={['grid content-start gap-2.5', block.variant === 'kartu' && 'site-card p-7']}>
          <span class="site-h2 leading-none! text-site-accent" aria-hidden="true">{i + 1}</span>
          <Txt tag="h3" class="site-h3 mt-1" value={item.title} path={`items.${i}.title`} />
          <Txt class="text-site-muted" value={item.text} path={`items.${i}.text`} />
        </li>
      {/each}
    </ol>
  </div>
{/if}
