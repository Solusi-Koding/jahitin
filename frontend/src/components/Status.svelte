<script lang="ts">
  import { STATUS, statusClass } from '../lib/shop.svelte';
  let { value }: { value: string } = $props();
</script>

<span class={`tag ${statusClass(value)}`}>{STATUS[value] ?? value}</span>
