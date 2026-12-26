<script lang="ts">
  import { notify } from '../../lib/toast.svelte';
  import type { SiteDoc } from '../types';
  import Dialog from './Dialog.svelte';
  import { editor } from './editor.svelte';
  import { applyTemplate, templates } from './templates';
  import Thumb from './Thumb.svelte';

  let { onClose }: { onClose: () => void } = $props();
  const current = $state.snapshot(editor.doc!) as SiteDoc;
  const options = templates().map((t) => ({ ...t, page: applyTemplate(t, current) }));

  function use(page: SiteDoc) {
    editor.replace(page);
    notify('Susunan diganti. Tekan Urungkan bila ingin kembali.');
    onClose();
  }
</script>

<Dialog title="Pilih susunan halaman" {onClose}>
  <p class="px-5 pt-4 text-[var(--e-muted)]">Warna dan huruf Anda tetap dipakai. Isi bagian pemesanan tidak hilang, bagian lain diganti contoh baru.</p>
  <div class="grid gap-5 p-5 sm:grid-cols-2 lg:grid-cols-3">
    {#each options as t (t.id)}
      <button type="button" class="group overflow-hidden rounded-xl border border-[var(--e-line)] text-left hover:border-[var(--e-blue)]" onclick={() => use(t.page)}>
        <Thumb blocks={t.page.blocks} theme={t.page.theme} class="aspect-[3/4]" />
        <span class="grid border-t border-[var(--e-line)] p-3"><strong class="group-hover:text-[var(--e-blue)]">{t.name}</strong><span class="ed-hint">{t.about}</span></span>
      </button>
    {/each}
  </div>
</Dialog>
