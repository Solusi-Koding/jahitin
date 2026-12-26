<script lang="ts">
  let { from = $bindable(''), to = $bindable(''), showFrom = true }: { from: string; to: string; showFrom?: boolean } = $props();
</script>

<div class="flex flex-wrap items-end gap-3">
  {#if showFrom}<label class="field">Dari<input class="input" type="date" required max={to} bind:value={from} /></label>{/if}
  <label class="field">{showFrom ? 'Sampai' : 'Per tanggal'}<input class="input" type="date" required min={showFrom ? from : undefined} bind:value={to} /></label>
</div>
