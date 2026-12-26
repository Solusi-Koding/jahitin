<script lang="ts">
  import { activeBranches, canPickBranch, session, setBranch } from '../lib/session.svelte';
</script>

{#if canPickBranch()}
  <select class="input w-auto max-w-48 text-sm" aria-label="Cabang yang ditampilkan" value={session.branchId} onchange={(e) => setBranch(Number(e.currentTarget.value))}>
    <option value={0}>Semua cabang</option>
    {#each activeBranches() as b (b.id)}<option value={b.id}>{b.name}</option>{/each}
  </select>
{/if}
