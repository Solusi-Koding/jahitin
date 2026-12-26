<script lang="ts">
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

<div class={['site-wrap grid gap-9', block.variant === 'samping' && '@3xl:grid-cols-[1fr_1.4fr] @3xl:items-center @3xl:gap-16']}>
  <Txt tag="h2" class={['site-h2 max-w-2xl', block.variant !== 'samping' && 'mx-auto text-center'].filter(Boolean).join(' ')} value={p.title} path="title" />
  <dl class={['grid grid-cols-2 gap-x-6 gap-y-8', block.variant === 'samping' ? '' : 'text-center', block.variant !== 'samping' && (p.items.length === 3 ? '@2xl:grid-cols-3' : '@2xl:grid-cols-4')]}>
    {#each p.items as item, i (i)}
      <div class="flex flex-col-reverse gap-1.5">
        <dt><Txt tag="span" class="text-site-muted" value={item.label} path={`items.${i}.label`} /></dt>
        <dd><Txt tag="span" class="site-h1 block text-site-accent" value={item.value} path={`items.${i}.value`} /></dd>
      </div>
    {/each}
  </dl>
</div>
