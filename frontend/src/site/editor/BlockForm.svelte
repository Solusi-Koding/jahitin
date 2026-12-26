<script lang="ts">
  import { ArrowLeft, Copy, Eye, EyeOff, Trash2 } from '@lucide/svelte';
  import { required, single } from '../registry';
  import { paletteOf, toneVars } from '../theme';
  import type { Block, Space, Tone } from '../types';
  import { infoOf } from './catalog';
  import { editor } from './editor.svelte';
  import FieldInput from './FieldInput.svelte';

  let { block }: { block: Block } = $props();
  const info = $derived(infoOf(block.type));
  const variant = $derived(block.variant || info?.variants[0]?.[0] || '');
  const palette = $derived(paletteOf(editor.doc!.theme));

  const tones: [Tone, string][] = [['light', 'Terang'], ['soft', 'Lembut'], ['brand', 'Utama'], ['second', 'Kedua'], ['dark', 'Gelap']];
  const spaces: [Space, string][] = [['rapat', 'Rapat'], ['normal', 'Sedang'], ['lega', 'Lega']];
  const set = (edit: (b: Block) => void, key = '') => editor.change((doc) => { const b = doc.blocks.find((x) => x.id === block.id); if (b) edit(b); }, key && `${block.id}.${key}`);
</script>

<div class="grid gap-6 p-4">
  <div class="-mx-2 -my-1 flex items-center">
    <button type="button" class="ed-icon" aria-label="Kembali ke daftar bagian" onclick={() => (editor.selected = '')}><ArrowLeft /></button>
    <h2 class="min-w-0 flex-1 truncate text-base font-bold">{info?.name ?? 'Bagian'}</h2>
    {#if !single(block.type)}<button type="button" class="ed-icon" aria-label="Duplikat" onclick={() => editor.act(block.id, 'copy')}><Copy /></button>{/if}
    {#if !required(block.type)}
      <button type="button" class="ed-icon" aria-label={block.hidden ? 'Tampilkan' : 'Sembunyikan'} onclick={() => editor.act(block.id, 'hide')}>{#if block.hidden}<EyeOff />{:else}<Eye />{/if}</button>
      <button type="button" class="ed-icon ed-btn-bad" aria-label="Hapus" onclick={() => editor.act(block.id, 'remove')}><Trash2 /></button>
    {/if}
  </div>

  {#if !info}
    <p class="ed-hint">Bagian ini tidak dikenal versi aplikasi sekarang, jadi tidak tampil di halaman.</p>
  {:else}
    {#if required(block.type)}<p class="ed-hint rounded-lg bg-[var(--e-soft)] p-3">Bagian ini tempat pelanggan memesan. Teks dan urutannya bebas diubah, tetapi tidak bisa dihapus.</p>{/if}

    {#if info.variants.length > 1}
      <div class="ed-label" role="group" aria-label="Tata letak">Tata letak
        <div class="grid grid-cols-2 gap-2">{#each info.variants as [id, name] (id)}<button type="button" class="ed-choice" aria-pressed={variant === id} onclick={() => set((b) => (b.variant = id))}>{name}</button>{/each}</div>
      </div>
    {/if}

    <div class="ed-label" role="group" aria-label="Warna bagian">Warna bagian
      <div class="grid grid-cols-5 gap-2">
        {#each tones as [tone, name] (tone)}
          {const c = $derived(toneVars(palette, tone))}
          <button type="button" class="grid justify-items-center gap-1 rounded-lg p-1 text-xs font-medium aria-pressed:bg-[#dbe5ff]" aria-pressed={block.tone === tone} onclick={() => set((b) => (b.tone = tone))}>
            <span class="grid h-10 w-full place-items-center rounded-md border border-black/15 text-base font-bold" style:background={c.bg} style:color={c.ink}>Aa</span>{name}
          </button>
        {/each}
      </div>
    </div>

    {#each info.fields as field (field.key)}
      <FieldInput {field} value={block.props[field.key]} {variant} onChange={(value, path) => editor.setProp(block.id, path ? `${field.key}.${path}` : field.key, value)} />
    {/each}

    <div class="grid gap-5 border-t border-[var(--e-line)] pt-5">
      <div class="ed-label" role="group" aria-label="Jarak atas bawah">Jarak atas bawah
        <div class="ed-seg">{#each spaces as [id, name] (id)}<button type="button" aria-pressed={block.space === id} onclick={() => set((b) => (b.space = id))}>{name}</button>{/each}</div>
      </div>
      <label class="ed-label">Nama di menu atas<span class="ed-hint">Kosongkan bila tidak perlu muncul di menu.</span>
        <input class="ed-input" maxlength="24" value={block.nav} oninput={(e) => { const nav = e.currentTarget.value; set((b) => (b.nav = nav), 'nav'); }} />
      </label>
    </div>
  {/if}
</div>
