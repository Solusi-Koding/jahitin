<script lang="ts">
  import { toast } from '../lib/toast.svelte';
</script>

<div class="pointer-events-none fixed inset-x-4 top-4 z-[60] flex justify-center" role="status" aria-live="polite">
  {#if toast.message}
    <p class={`max-w-md rounded-control px-4 py-3 text-sm font-medium text-on-accent ${toast.bad ? 'bg-bad' : 'bg-good'}`}>{toast.message}</p>
  {/if}
</div>
