<script lang="ts">
  import { Play } from '@lucide/svelte';
  import Head from '../Head.svelte';
  import { youtubeId } from '../links';
  import Pic from '../Pic.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const id = $derived(youtubeId(p.url ?? ''));
  const tall = $derived(block.variant === 'tegak');
  let playing = $state(false);
</script>

<div class={['site-wrap grid gap-9', tall && '@3xl:grid-cols-[1fr_21rem] @3xl:items-center @3xl:justify-between']}>
  <Head {p} center={!tall} />
  <div class={['relative w-full', tall ? 'mx-auto aspect-[9/16] max-w-84' : 'aspect-video']}>
    {#if playing && id}
      <iframe class="size-full rounded-[var(--s-radius)]" src={`https://www.youtube-nocookie.com/embed/${id}?autoplay=1&rel=0`} title={p.title || 'Video'} allow="autoplay; encrypted-media; picture-in-picture; fullscreen"></iframe>
    {:else}
      <!-- YouTube only loads after a tap, which keeps the page light. -->
      <Pic src={p.image || (id ? `https://i.ytimg.com/vi/${id}/hqdefault.jpg` : '')} path="image" class="size-full" />
      <button type="button" class="absolute inset-0 m-auto grid size-20 cursor-pointer place-items-center rounded-full bg-site-btn text-site-on shadow-xl transition-transform hover:scale-105" aria-label="Putar video" disabled={!id} onclick={() => (playing = true)}><Play class="ml-1 size-8 fill-current" /></button>
    {/if}
  </div>
</div>
