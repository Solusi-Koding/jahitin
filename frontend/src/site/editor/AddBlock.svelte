<script lang="ts">
  import { Search } from '@lucide/svelte';
  import type { Block, BlockInfo, Preset } from '../types';
  import { catalog, freshProps, isApp } from './catalog';
  import Dialog from './Dialog.svelte';
  import { editor } from './editor.svelte';
  import Thumb from './Thumb.svelte';

  let search = $state('');
  let group = $state('');
  const groups = [...new Set(catalog.map((b) => b.group))];
  const shown = $derived(catalog.filter((b) => (!group || b.group === group) && `${b.name} ${b.about}`.toLowerCase().includes(search.trim().toLowerCase())));

  const sample = (info: BlockInfo, preset?: Preset): Block => ({
    id: 'contoh', type: info.type, variant: preset?.variant ?? info.variants[0]?.[0] ?? '', tone: preset?.tone ?? 'light', space: preset?.space ?? 'normal', nav: '', hidden: false, props: freshProps(info.type, preset?.props),
  });
</script>

<Dialog title="Tambah bagian" onClose={() => (editor.insertAt = null)}>
  <div class="sticky top-0 z-10 grid gap-3 border-b border-[var(--e-line)] bg-white p-4">
    <label class="relative"><Search class="absolute top-1/2 left-3 size-4.5 -translate-y-1/2 text-[var(--e-muted)]" /><input class="ed-input pl-10!" type="search" placeholder="Cari: galeri, harga, promo" aria-label="Cari bagian" bind:value={search} /></label>
    <div class="flex gap-2 overflow-x-auto">{#each ['', ...groups] as g (g)}<button type="button" class="ed-choice shrink-0" aria-pressed={group === g} onclick={() => (group = g)}>{g || 'Semua'}</button>{/each}</div>
  </div>
  <div class="grid gap-8 p-4">
    {#each shown as info (info.type)}
      {const Icon = $derived(info.icon)}
      <section class="grid gap-3">
        <div class="flex items-center gap-3"><Icon class="size-5 text-[var(--e-blue)]" /><div><h3 class="font-bold">{info.name}</h3><p class="ed-hint">{info.about}</p></div></div>
        {#if !editor.canAdd(info.type)}
          <p class="ed-hint">Sudah ada di halaman ini.</p>
        {:else}
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {#each info.presets ?? [{ name: isApp(info.type) ? 'Tambahkan' : info.name }] as preset (preset.name)}
              <button type="button" class="group overflow-hidden rounded-xl border border-[var(--e-line)] text-left hover:border-[var(--e-blue)]" onclick={() => editor.add(info.type, preset)}>
                <Thumb blocks={[sample(info, preset)]} theme={editor.doc!.theme} class="aspect-[16/10]" />
                <span class="block border-t border-[var(--e-line)] px-3 py-2.5 font-semibold group-hover:text-[var(--e-blue)]">{preset.name}</span>
              </button>
            {/each}
          </div>
        {/if}
      </section>
    {:else}
      <p class="py-10 text-center text-[var(--e-muted)]">Tidak ada bagian yang cocok.</p>
    {/each}
  </div>
</Dialog>
