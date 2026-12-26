<script lang="ts">
  import type { PageMeta } from '../lib/api';
  let { meta, onChange }: { meta: PageMeta; onChange: (page: number) => void } = $props();
</script>

{#if meta.last_page > 1}
  <nav class="flex items-center justify-between gap-3 p-3 text-sm" aria-label="Halaman">
    <button type="button" class="btn" disabled={meta.page <= 1} onclick={() => onChange(meta.page - 1)}>Sebelumnya</button>
    <span class="text-muted">{meta.page} dari {meta.last_page}</span>
    <button type="button" class="btn" disabled={meta.page >= meta.last_page} onclick={() => onChange(meta.page + 1)}>Berikutnya</button>
  </nav>
{/if}
