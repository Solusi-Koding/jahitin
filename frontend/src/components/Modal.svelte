<script lang="ts">
  import type { Snippet } from 'svelte';
  import { X } from '@lucide/svelte';

  let { title, onClose, children }: { title: string; onClose: () => void; children: Snippet } = $props();
  let dialog: HTMLDialogElement;

  $effect(() => {
    dialog.showModal();
  });
</script>

<dialog
  bind:this={dialog}
  onclose={onClose}
  aria-label={title}
  class="m-0 mt-auto max-h-[92dvh] w-full max-w-none overflow-y-auto rounded-t-card bg-surface text-ink backdrop:bg-scrim sm:m-auto sm:max-w-lg sm:rounded-card"
>
  <header class="sticky top-0 z-10 flex items-center justify-between border-b border-line bg-surface py-2 pl-5 pr-2">
    <h2 class="font-sans text-lg font-semibold">{title}</h2>
    <button type="button" class="grid size-11 place-items-center" aria-label="Tutup" onclick={() => dialog.close()}><X class="size-5" /></button>
  </header>
  <div class="p-5">{@render children()}</div>
</dialog>
