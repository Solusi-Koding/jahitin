<script lang="ts">
  import Txt from './Txt.svelte';
  import type { Props } from './types';

  let { p, center = false, class: cls = '' }: { p: Props; center?: boolean; class?: string } = $props();
</script>

<div class={['grid max-w-2xl gap-3', center && 'mx-auto justify-items-center text-center', cls]}>
  <Txt tag="h2" class="site-h2" value={p.title} path="title" />
  <Txt class="site-lead" value={p.text} path="text" />
</div>
