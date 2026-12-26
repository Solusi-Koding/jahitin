<script lang="ts">
  import Head from '../Head.svelte';
  import Pic from '../Pic.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const round = $derived(block.variant === 'bulat');
</script>

<div class="site-wrap grid gap-10">
  <Head {p} center={round} />
  <ul class="flex flex-wrap justify-center gap-x-5 gap-y-9">
    {#each p.items as item, i (i)}
      <li class={['grid w-[calc(50%-0.7rem)] content-start gap-3 @3xl:w-[calc(25%-1rem)]', round && 'justify-items-center text-center']}>
        <Pic src={item.image} path={`items.${i}.image`} alt={item.name} class={round ? 'size-32 rounded-full! @3xl:size-40' : 'aspect-[4/5] w-full'} />
        <div><Txt tag="h3" class="site-h3" value={item.name} path={`items.${i}.name`} /><Txt class="text-site-muted" value={item.role} path={`items.${i}.role`} /></div>
      </li>
    {/each}
  </ul>
</div>
