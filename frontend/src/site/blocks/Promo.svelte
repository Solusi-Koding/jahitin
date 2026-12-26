<script lang="ts">
  import Cta from '../Cta.svelte';
  import Pic from '../Pic.svelte';
  import { promoLeft } from '../time';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);

  let now = $state(Date.now());
  $effect(() => {
    if (!p.until) return;
    const timer = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(timer);
  });
  const left = $derived(promoLeft(p.until, now));
</script>

{#snippet countdown()}
  {#if left && !left.over}
    <div class="flex gap-2.5" role="timer" aria-label={`Berakhir dalam ${left.days} hari ${left.hours} jam`}>
      {#each [[left.days, 'hari'], [left.hours, 'jam'], [left.minutes, 'menit']] as [n, unit] (unit)}
        <div class="site-card grid min-w-18 justify-items-center px-3 py-2.5"><strong class="site-h3 tabular-nums">{n}</strong><span class="text-sm text-site-muted">{unit}</span></div>
      {/each}
    </div>
  {/if}
{/snippet}

{#if block.variant === 'pita'}
  <div class="site-wrap flex flex-wrap items-center justify-between gap-5">
    <div class="grid gap-1"><Txt tag="h2" class="site-h3" value={p.title} path="title" /><Txt class="text-site-muted" value={p.text} path="text" /></div>
    <div class="flex flex-wrap items-center gap-4">{@render countdown()}<Cta link={p.cta} path="cta" /></div>
  </div>
{:else if block.variant === 'foto'}
  <div class="site-wrap">
    <div class="site-card grid overflow-hidden @3xl:grid-cols-[1fr_1.1fr]">
      <Pic bare src={p.image} path="image" class="min-h-64" />
      <div class="grid content-center justify-items-start gap-5 p-7 @3xl:p-12">
        <Txt tag="h2" class="site-h2" value={p.title} path="title" /><Txt class="site-lead" value={p.text} path="text" />{@render countdown()}<Cta link={p.cta} path="cta" />
      </div>
    </div>
  </div>
{:else}
  <div class="site-wrap grid justify-items-center gap-6 text-center">
    <Txt tag="h2" class="site-h1 max-w-3xl" value={p.title} path="title" /><Txt class="site-lead max-w-xl" value={p.text} path="text" />{@render countdown()}<Cta link={p.cta} path="cta" />
  </div>
{/if}
