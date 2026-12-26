<script lang="ts">
  import { provideBlock } from './context';
  import { blockComponent } from './registry';
  import { promoLeft } from './time';
  import { site } from './state.svelte';
  import { toneStyle } from './theme';
  import type { Block, Theme } from './types';

  let { block, theme, first = false, still = false }: { block: Block; theme: Theme; first?: boolean; /** Thumbnail: no anchors. */ still?: boolean } = $props();

  provideBlock(() => block.id);
  const found = $derived(blockComponent(block.type));
  // A promo that has ended disappears by itself; the owner still sees it in the editor.
  const ended = $derived(block.type === 'promo' && !site.edit && !still && !!promoLeft(block.props.until)?.over);
  const full = $derived(block.type === 'hero' && block.variant === 'sampul');
</script>

{#if found && !ended}
  <!-- App blocks use normal media queries and may hold fixed bars, which a query container would trap. -->
  <section
    id={still ? undefined : block.id}
    class={['site-tone site-anchor', !found.app && 'site-core', !full && `site-${block.type === 'pita' && block.space === 'normal' ? 'rapat' : block.space}`]}
    style={toneStyle(theme, block.tone)}
    data-first={first || undefined}
  >
    <found.component {block} />
  </section>
{/if}
