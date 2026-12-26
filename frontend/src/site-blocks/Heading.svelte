<script lang="ts">
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';

  let { block, class: cls = '' }: { block: Block; class?: string } = $props();
</script>

<div class={['max-w-xl', cls]}>
  <Txt class="jh-eyebrow mb-2" value={block.props.eyebrow} path="eyebrow" />
  <Txt tag="h2" class="jh-h2" value={block.props.title} path="title" />
</div>
