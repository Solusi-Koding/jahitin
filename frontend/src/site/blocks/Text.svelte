<script lang="ts">
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

<div class={['site-wrap grid gap-5', block.variant === 'lebar' ? '@3xl:grid-cols-[1fr_1.5fr] @3xl:gap-16' : 'max-w-3xl!', block.variant === 'tengah' && 'justify-items-center text-center']}>
  <Txt tag="h2" class="site-h2" value={p.title} path="title" />
  <Txt class="site-lead" value={p.text} path="text" />
</div>
