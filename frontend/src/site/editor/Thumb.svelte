<script lang="ts">
  import { setContext } from 'svelte';
  import config from '../../site.config';
  import Blok from '../Blok.svelte';
  import { themeStyle } from '../theme';
  import type { Block, Theme } from '../types';

  let { blocks, theme, class: cls = '' }: { blocks: Block[]; theme: Theme; class?: string } = $props();

  setContext('site-still', true);
  const PAGE = 1180;
  let width = $state(0);
  let near = $state(false);

  // A gallery holds dozens of real sections; only those about to be seen are rendered.
  function watch(el: HTMLElement) {
    const observer = new IntersectionObserver(([entry]) => { if (entry.isIntersecting) { near = true; observer.disconnect(); } }, { rootMargin: '300px' });
    observer.observe(el);
    return () => observer.disconnect();
  }
</script>

<div class={['relative overflow-hidden bg-[#eceef3]', cls]} bind:clientWidth={width} {@attach watch} inert aria-hidden="true">
  {#if near && width}
    <div class={['site absolute top-0 left-0 min-h-0! origin-top-left', config.rootClass]} style={`${themeStyle(theme)};width:${PAGE}px;transform:scale(${width / PAGE})`} data-button={theme.button} data-emphasis={theme.emphasis} data-motion="false">
      {#each blocks as block (block.id)}<Blok {block} {theme} still />{/each}
    </div>
  {/if}
</div>
