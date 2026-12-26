<script lang="ts">
  import { Store } from '@lucide/svelte';
  import config from '../site.config';

  /** A thin line over the page that is still showing, or with `full` the brand mark on an empty screen. */
  let { full = false }: { full?: boolean } = $props();
  const Brand = $derived(config.brandIcon ?? Store);
</script>

{#if full}<div class="entering-mark grid min-h-dvh place-items-center text-accent"><Brand class="size-10" strokeWidth={1.8} aria-hidden="true" /></div>{/if}
<div class="entering-line" role="status"><span class="sr-only">Memuat…</span></div>

<style>
  .entering-line { position: fixed; inset: 0 0 auto; z-index: 70; height: 3px; background: var(--color-accent); box-shadow: 0 1px 0 rgb(255 255 255 / 0.75); transform: scaleX(0.6); transform-origin: left; animation: line 9s cubic-bezier(0.1, 0.7, 0.2, 1) 120ms both; }
  .entering-mark { animation: mark 300ms ease-out 200ms both; }
  @keyframes line { from { transform: scaleX(0); } to { transform: scaleX(0.94); } }
  @keyframes mark { from { opacity: 0; } }
</style>
