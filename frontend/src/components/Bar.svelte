<script lang="ts">
  let { done, total, label }: { done: number; total: number; label: string } = $props();
  const ratio = $derived(total ? Math.min(done / total, 1) : 0);
</script>

<span class="block h-2 w-full overflow-hidden rounded-full bg-kraft" role="progressbar" aria-label={label} aria-valuemin="0" aria-valuemax={total} aria-valuenow={done}>
  <span class={`block h-full origin-left rounded-full ${ratio >= 1 ? 'bg-good' : 'bg-[var(--jh-second,#1f3a5c)]'}`} style={`transform: scaleX(${ratio})`}></span>
</span>
