<script lang="ts">
  import { isHex } from '../color';
  import { fontPairs, paletteOf, palettes, styles } from '../theme';
  import type { Theme } from '../types';
  import { editor } from './editor.svelte';

  const theme = $derived(editor.doc!.theme);
  const set = (patch: Partial<Theme>, key = '') => editor.change((doc) => Object.assign(doc.theme, patch), key);
  const look = (patch: Partial<Theme>) => ({ ...theme, primary: '', ...patch }) as Theme;
  const fontOf = (id: string) => fontPairs().find((f) => f.id === id) ?? fontPairs()[0];

  const corners: [Theme['corner'], string][] = [['tegas', 'Siku'], ['halus', 'Halus'], ['bulat', 'Bulat']];
  const buttons: [Theme['button'], string][] = [['penuh', 'Penuh'], ['garis', 'Garis'], ['tebal', 'Timbul']];
  const scales: [Theme['scale'], string][] = [['kecil', 'Kecil'], ['sedang', 'Sedang'], ['besar', 'Besar']];
  const emphases: [Theme['emphasis'], string][] = [['warna', 'Warna'], ['miring', 'Miring'], ['stabilo', 'Stabilo'], ['garis', 'Garis']];
</script>

{#snippet segment(label: string, options: [string, string][], current: string, pick: (id: any) => void)}
  <div class="ed-label" role="group" aria-label={label}>{label}<div class="ed-seg">{#each options as [id, name] (id)}<button type="button" aria-pressed={current === id} onclick={() => pick(id)}>{name}</button>{/each}</div></div>
{/snippet}

<div class="grid gap-7 p-4">
  <section class="grid gap-2.5">
    <h2 class="font-bold">Gaya siap pakai</h2>
    <p class="ed-hint">Sekali ketuk mengganti warna, huruf, dan bentuk sekaligus.</p>
    <div class="grid grid-cols-2 gap-2.5">
      {#each styles as s (s.id)}
        {const t = $derived(look(s.theme))}
        {const p = $derived(paletteOf(t))}
        {const f = $derived(fontOf(t.fonts))}
        <button type="button" class="overflow-hidden rounded-xl border border-[var(--e-line)] text-left aria-pressed:outline-2 aria-pressed:outline-[var(--e-blue)]" aria-pressed={theme.palette === s.theme.palette && theme.fonts === s.theme.fonts && !theme.primary} onclick={() => set({ ...s.theme, primary: '' })}>
          <span class="grid h-24 content-between p-3" style:background={p.bg} style:color={p.ink}>
            <span class="text-[1.35rem] leading-none" style:font-family={f.display} style:font-weight={f.weight}>{s.name}</span>
            <span class="flex items-center gap-1.5"><span class="h-5 w-12" style:background={p.primary} style:border-radius={t.corner === 'bulat' ? '99px' : t.corner === 'halus' ? '5px' : '0'}></span><span class="size-5 rounded-full" style:background={p.secondary}></span><span class="size-5 rounded-full" style:background={p.dark}></span></span>
          </span>
        </button>
      {/each}
    </div>
  </section>

  <section class="grid gap-2.5">
    <h2 class="font-bold">Warna</h2>
    <div class="grid grid-cols-2 gap-2">
      {#each palettes() as p (p.id)}
        <button type="button" class="ed-choice flex items-center gap-2 px-2! text-left" aria-pressed={theme.palette === p.id && !theme.primary} onclick={() => set({ palette: p.id, primary: '' })}>
          <span class="flex shrink-0 overflow-hidden rounded-md border border-black/15">{#each [p.bg, p.primary, p.secondary] as c, i (i)}<span class="h-7 w-3.5" style:background={c}></span>{/each}</span><span class="truncate">{p.name}</span>
        </button>
      {/each}
    </div>
    <div class="flex items-center gap-3 rounded-xl border border-[var(--e-line)] p-3">
      <input type="color" class="h-11 w-14 cursor-pointer rounded" aria-label="Warna utama" value={isHex(theme.primary) ? theme.primary : paletteOf(theme).primary} oninput={(e) => set({ primary: e.currentTarget.value }, 'theme.primary')} />
      <div class="min-w-0 flex-1"><strong class="block text-[0.9rem]">Warna usaha sendiri</strong><span class="ed-hint">Teks otomatis disesuaikan supaya tetap terbaca.</span></div>
      {#if theme.primary}<button type="button" class="ed-btn" onclick={() => set({ primary: '' })}>Lepas</button>{/if}
    </div>
  </section>

  <section class="grid gap-2.5">
    <h2 class="font-bold">Huruf</h2>
    <div class="grid grid-cols-2 gap-2">
      {#each fontPairs() as f (f.id)}
        <button type="button" class="ed-choice grid gap-0.5 py-2.5! text-left" aria-pressed={theme.fonts === f.id} onclick={() => set({ fonts: f.id })}><span class="text-xl leading-tight" style:font-family={f.display} style:font-weight={f.weight}>{f.name}</span><span class="text-[0.8rem] font-normal text-[var(--e-muted)]" style:font-family={f.body}>Enak dibaca</span></button>
      {/each}
    </div>
    {@render segment('Ukuran judul', scales, theme.scale, (scale) => set({ scale }))}
    {@render segment('Kata yang diapit *bintang*', emphases, theme.emphasis, (emphasis) => set({ emphasis }))}
  </section>

  <section class="grid gap-4">
    <h2 class="font-bold">Bentuk</h2>
    {@render segment('Sudut', corners, theme.corner, (corner) => set({ corner }))}
    {@render segment('Tombol', buttons, theme.button, (button) => set({ button }))}
    <div class="flex items-center justify-between gap-4"><span class="ed-label">Gerakan halus saat digulir</span><button type="button" class="ed-switch" role="switch" aria-checked={theme.motion} aria-label="Gerakan halus saat digulir" onclick={() => set({ motion: !theme.motion })}></button></div>
  </section>
</div>
