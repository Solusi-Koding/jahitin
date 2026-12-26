<script lang="ts">
  import { getContext } from 'svelte';
  import type { ClassValue } from 'svelte/elements';
  import { ImagePlus } from '@lucide/svelte';
  import config from '../site.config';
  import { blockId } from './context';
  import { site } from './state.svelte';

  let { src = '', path = '', alt = '', class: cls = '', eager = false, fit = 'cover', bare = false }: {
    src?: string; path?: string; alt?: string; class?: ClassValue; eager?: boolean; fit?: 'cover' | 'contain'; /** No rounded frame. */ bare?: boolean;
  } = $props();

  const block = blockId();
  const still = getContext<boolean>('site-still') ?? false;
  const editable = $derived(!!site.edit && !!path && !!block && !still);
</script>

<div class={[!bare && 'site-pic', bare && 'relative overflow-hidden', 'bg-[color-mix(in_srgb,var(--t-pic)_10%,var(--t-card))]', cls]}>
  {#if src}
    <img {src} alt={alt || config.photos?.find((p) => p.src === src)?.name || ''} class="size-full" style:object-fit={fit} loading={eager ? 'eager' : 'lazy'} fetchpriority={eager ? 'high' : undefined} decoding="async" />
  {:else}
    <!-- Drawn from the theme, so a page without photos still looks finished. -->
    <svg class="absolute inset-0 size-full" viewBox="0 0 400 300" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <rect width="400" height="300" fill="color-mix(in srgb, var(--t-pic) 14%, var(--t-card))" />
      <circle cx="310" cy="70" r="120" fill="color-mix(in srgb, var(--t-pic) 22%, var(--t-card))" />
      <path d="M0 210 Q100 150 200 205 T400 190 V300 H0Z" fill="color-mix(in srgb, var(--t-pic) 34%, var(--t-card))" />
      <path d="M0 252 Q110 205 220 250 T400 240 V300 H0Z" fill="color-mix(in srgb, var(--t-pic) 52%, var(--t-card))" />
    </svg>
  {/if}
  {#if editable}
    <button type="button" class={['site-pick', !src && 'site-pick-empty']} onclick={(e) => { e.preventDefault(); e.stopPropagation(); site.edit?.pickImage(block, path); }}>
      <ImagePlus class="size-4" aria-hidden="true" />{src ? 'Ganti foto' : 'Pilih foto'}
    </button>
  {/if}
</div>
