<script lang="ts">
  import Cta from '../Cta.svelte';
  import Pic from '../Pic.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

{#snippet copy()}
  <div class="grid gap-5">
    <Txt tag="h2" class="site-h2" value={p.title} path="title" />
    <Txt class="site-lead" value={p.text} path="text" />
    <div class="flex flex-wrap gap-3"><Cta link={p.cta} path="cta" /></div>
  </div>
{/snippet}

{#if block.variant === 'tumpuk'}
  <div class="site-wrap">
    <Pic src={p.image} path="image" class="aspect-[4/3] @3xl:aspect-[2.2/1]" />
    <div class="site-card relative mx-4 -mt-14 p-7 @3xl:mr-12 @3xl:ml-auto @3xl:-mt-28 @3xl:max-w-xl @3xl:p-10">{@render copy()}</div>
  </div>
{:else if block.variant === 'surat'}
  <div class="site-wrap">
    <div class="mx-auto grid max-w-2xl justify-items-center gap-6 text-center">
      <Pic src={p.image} path="image" class="size-28 rounded-full!" />
      {@render copy()}
    </div>
  </div>
{:else}
  <div class="site-wrap grid items-center gap-9 @3xl:grid-cols-2 @3xl:gap-16">
    <Pic src={p.image} path="image" class={['aspect-[4/3] @3xl:aspect-[1/1.05]', block.variant === 'kanan' && '@3xl:order-2']} />
    {@render copy()}
  </div>
{/if}
