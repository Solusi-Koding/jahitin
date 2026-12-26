<script lang="ts">
  import { ChevronLeft, ChevronRight, X } from '@lucide/svelte';
  import Head from '../Head.svelte';
  import Pic from '../Pic.svelte';
  import { site } from '../state.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const strip = $derived(block.variant === 'geser');
  const collage = $derived(block.variant === 'kolase');
  const photos = $derived((p.items as { image: string; caption: string }[]).filter((i) => i.image));

  let dialog = $state<HTMLDialogElement>();
  let at = $state(0);

  function open(image: string) {
    if (site.edit) return;
    at = photos.findIndex((i) => i.image === image);
    if (at >= 0) dialog?.showModal();
  }
  const move = (step: number) => (at = (at + step + photos.length) % photos.length);
</script>

<div class="site-wrap grid gap-9">
  <Head {p} />
  <ul class={strip ? 'site-strip' : collage ? 'grid auto-rows-[11rem] grid-cols-2 gap-3 @3xl:auto-rows-[15rem] @3xl:grid-cols-4 @3xl:gap-4' : 'grid grid-cols-2 gap-3 @3xl:grid-cols-3 @3xl:gap-5'}>
    {#each p.items as item, i (i)}
      <li class={[strip && 'w-[min(19rem,78cqi)]', collage && i % 5 === 0 && 'col-span-2 row-span-2', collage && 'relative']}>
        <svelte:element
          this={item.image && !site.edit ? 'button' : 'div'}
          class={['block w-full text-left', collage && 'h-full']}
          role={item.image && !site.edit ? 'button' : undefined}
          aria-label={item.image && !site.edit ? `Perbesar ${item.caption || `foto ${i + 1}`}` : undefined}
          onclick={() => open(item.image)}
        >
          <Pic src={item.image} path={`items.${i}.image`} alt={item.caption} class={collage ? 'h-full' : strip ? 'aspect-[4/5]' : 'aspect-square'} />
        </svelte:element>
        {#if !collage}<Txt class="mt-2.5 text-[0.95rem] text-site-muted" value={item.caption} path={`items.${i}.caption`} />{/if}
      </li>
    {/each}
  </ul>
</div>

<dialog bind:this={dialog} class="m-auto max-h-none max-w-none bg-transparent p-0 text-white backdrop:bg-black/90" aria-label="Foto" onclick={(e) => e.target === dialog && dialog.close()} onkeydown={(e) => { if (e.key === 'ArrowLeft') move(-1); if (e.key === 'ArrowRight') move(1); }}>
  {#if photos[at]}
    <figure class="grid justify-items-center gap-3">
      <img src={photos[at].image} alt={photos[at].caption} class="max-h-[80dvh] max-w-[94vw] rounded-lg object-contain" />
      <figcaption>{photos[at].caption}</figcaption>
    </figure>
    <div class="mt-3 flex justify-center gap-3">
      {#if photos.length > 1}<button type="button" class="grid size-12 place-items-center rounded-full bg-white/15" aria-label="Sebelumnya" onclick={() => move(-1)}><ChevronLeft /></button>{/if}
      <button type="button" class="grid size-12 place-items-center rounded-full bg-white/15" aria-label="Tutup" onclick={() => dialog?.close()}><X /></button>
      {#if photos.length > 1}<button type="button" class="grid size-12 place-items-center rounded-full bg-white/15" aria-label="Berikutnya" onclick={() => move(1)}><ChevronRight /></button>{/if}
    </div>
  {/if}
</dialog>
