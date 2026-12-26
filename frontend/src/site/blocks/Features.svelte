<script lang="ts">
  import Head from '../Head.svelte';
  import Ikon from '../Ikon.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

<div class="site-wrap grid gap-10">
  {#if block.variant === 'daftar'}
    <div class="grid gap-10 @3xl:grid-cols-[1fr_1.4fr] @3xl:gap-16">
      <Head {p} />
      <ul class="border-t border-site-line">
        {#each p.items as item, i (i)}
          <li class="grid grid-cols-[auto_1fr] gap-5 border-b border-site-line py-6">
            <span class="text-site-accent"><Ikon name={item.icon} class="size-7" /></span>
            <div class="grid gap-1.5"><Txt tag="h3" class="site-h3" value={item.title} path={`items.${i}.title`} /><Txt class="text-site-muted" value={item.text} path={`items.${i}.text`} /></div>
          </li>
        {/each}
      </ul>
    </div>
  {:else if block.variant === 'bento'}
    <Head {p} />
    <ul class="grid gap-4 @2xl:grid-cols-6">
      {#each p.items as item, i (i)}
        {const wide = $derived(i % 4 === 0 || i % 4 === 3)}
        <li class={['site-card flex min-h-52 flex-col justify-between gap-8 p-6 @3xl:p-8', wide ? '@2xl:col-span-4' : '@2xl:col-span-2', p.items.length % 2 && i === p.items.length - 1 && '@2xl:col-span-6']}>
          <span class="text-site-accent"><Ikon name={item.icon} class="size-9" /></span>
          <div class="grid max-w-md gap-2"><Txt tag="h3" class="site-h3" value={item.title} path={`items.${i}.title`} /><Txt class="text-site-muted" value={item.text} path={`items.${i}.text`} /></div>
        </li>
      {/each}
    </ul>
  {:else if block.variant === 'baris'}
    <ul class="grid gap-x-8 gap-y-7 @xl:grid-cols-2 @4xl:grid-cols-4">
      {#each p.items as item, i (i)}
        <li class="flex items-start gap-3.5">
          <span class="mt-0.5 shrink-0 text-site-accent"><Ikon name={item.icon} /></span>
          <div><Txt tag="h3" class="font-bold" value={item.title} path={`items.${i}.title`} /><Txt class="text-[0.95rem] text-site-muted" value={item.text} path={`items.${i}.text`} /></div>
        </li>
      {/each}
    </ul>
  {:else}
    <Head {p} center />
    <ul class="flex flex-wrap justify-center gap-4">
      {#each p.items as item, i (i)}
        <li class="site-card grid w-full content-start gap-3 p-7 @xl:w-[calc(50%-0.5rem)] @4xl:w-[calc(33.333%-0.7rem)]">
          <span class="text-site-accent"><Ikon name={item.icon} class="size-8" /></span>
          <Txt tag="h3" class="site-h3 mt-2" value={item.title} path={`items.${i}.title`} />
          <Txt class="text-site-muted" value={item.text} path={`items.${i}.text`} />
        </li>
      {/each}
    </ul>
  {/if}
</div>
