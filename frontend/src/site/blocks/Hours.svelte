<script lang="ts">
  import Cta from '../Cta.svelte';
  import Head from '../Head.svelte';
  import { openNow } from '../time';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const now = $derived(openNow(p.days));
</script>

<div class={['site-wrap grid gap-9', block.variant === 'tengah' ? 'max-w-2xl!' : '@3xl:grid-cols-[1fr_1.1fr] @3xl:gap-16']}>
  <div class="grid content-start justify-items-start gap-6">
    <Head {p} />
    <p class="flex items-center gap-2.5 font-bold"><span class={['size-3 rounded-full', now.open ? 'bg-green-500' : 'bg-site-muted']}></span>{now.open ? 'Buka sekarang' : 'Sedang tutup'}</p>
    <Cta link={p.cta} path="cta" />
  </div>
  <dl class="site-card px-6 py-2">
    {#each p.days as d, i (i)}
      <div class={['flex justify-between gap-4 border-b border-site-line py-3.5 last:border-0', i === now.index && 'font-bold text-site-accent']}>
        <dt>{d.day}</dt><dd class="tabular-nums">{d.closed ? 'Tutup' : `${d.open} - ${d.close}`}</dd>
      </div>
    {/each}
  </dl>
</div>
