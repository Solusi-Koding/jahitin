<script lang="ts">
  import { activeBranches, canPickBranch } from '../lib/session.svelte';
  let { value = $bindable(0), label = 'Cabang' }: { value: number; label?: string } = $props();
</script>

{#if canPickBranch()}
  <label class="field">{label}
    <select class="input" bind:value>
      {#each activeBranches() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
    </select>
  </label>
{/if}
