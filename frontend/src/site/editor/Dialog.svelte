<script lang="ts">
  import type { Snippet } from 'svelte';
  import { X } from '@lucide/svelte';

  let { title, small = false, onClose, children, footer }: { title: string; small?: boolean; onClose: () => void; children: Snippet; footer?: Snippet } = $props();
  let dialog: HTMLDialogElement;
  $effect(() => dialog.showModal());
</script>

<dialog bind:this={dialog} class={['ed-dialog', small && 'ed-small']} aria-label={title} onclose={onClose} onclick={(e) => e.target === dialog && dialog.close()}>
  <header class="flex shrink-0 items-center justify-between border-b border-[var(--e-line)] py-1.5 pr-2 pl-5">
    <h2 class="text-lg font-bold">{title}</h2>
    <button type="button" class="ed-icon" aria-label="Tutup" onclick={() => dialog.close()}><X /></button>
  </header>
  <div class="min-h-0 flex-1 overflow-y-auto">{@render children()}</div>
  {#if footer}<footer class="flex shrink-0 flex-wrap justify-end gap-2 border-t border-[var(--e-line)] p-3">{@render footer()}</footer>{/if}
</dialog>
