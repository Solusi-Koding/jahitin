<script lang="ts">
  import type { Snippet } from 'svelte';
  let { loading, error, empty = false, emptyText = 'Belum ada data.', retry, children }: {
    loading: boolean; error: string; empty?: boolean; emptyText?: string; retry: () => void; children: Snippet;
  } = $props();
</script>

{#if error}
  <div class="card grid justify-items-start gap-3 p-5" role="alert">
    <p class="font-semibold text-bad">{error}</p>
    <button type="button" class="btn" onclick={retry}>Coba lagi</button>
  </div>
{:else if loading}
  <p class="p-5 text-muted" role="status">Memuat…</p>
{:else if empty}
  <p class="cut p-5 text-muted">{emptyText}</p>
{:else}
  {@render children()}
{/if}
