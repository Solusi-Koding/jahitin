<script lang="ts">
  import { icons } from './icons';
  let { name = '', class: cls = 'size-6' }: { name?: string; class?: string } = $props();
  const Icon = $derived(icons[name]);
</script>

{#if Icon}<Icon class={cls} strokeWidth={1.8} aria-hidden="true" />{/if}
