<script lang="ts">
  import config from '../../site.config';
  import { infoOf } from './catalog';
  import { editor } from './editor.svelte';

  let { label, hint = '', value = '', onChange }: { label: string; hint?: string; value?: string; onChange: (href: string) => void } = $props();

  type Kind = '' | 'wa' | 'bagian' | 'halaman' | 'aksi' | 'url' | 'tel';
  const kindOf = (href: string): Kind => (!href ? '' : href.startsWith('wa:') ? 'wa' : href === 'tel:' ? 'tel' : href.startsWith('#aksi:') ? 'aksi' : href.startsWith('#') ? 'bagian' : config.pages?.some((p) => p.href === href) ? 'halaman' : 'url');

  // An address being typed starts out empty, which alone would look like "no link".
  let typing = $state(false);
  const kind = $derived(typing && !value ? 'url' : kindOf(value ?? ''));
  const sections = $derived(editor.doc?.blocks.filter((b) => !b.hidden) ?? []);
  const uid = $props.id();

  function pick(next: Kind) {
    typing = next === 'url';
    onChange({ '': '', wa: 'wa:Halo, saya mau tanya.', tel: 'tel:', bagian: `#${sections[0]?.id ?? ''}`, halaman: config.pages?.[0]?.href ?? '', aksi: config.actions?.[0]?.href ?? '', url: '' }[next]);
  }
</script>

<div class="grid gap-2">
  <label class="ed-label" for={uid}>{label}{#if hint}<span class="ed-hint">{hint}</span>{/if}</label>
  <select id={uid} class="ed-input" value={kind} onchange={(e) => pick(e.currentTarget.value as Kind)}>
    <option value="">Pilih tujuan</option>
    <option value="wa">Buka chat WhatsApp</option>
    {#if config.actions?.length}<option value="aksi">Jalankan fitur aplikasi</option>{/if}
    <option value="bagian">Gulir ke bagian halaman</option>
    {#if config.pages?.length}<option value="halaman">Buka halaman lain</option>{/if}
    <option value="url">Buka alamat web</option>
    <option value="tel">Telepon</option>
  </select>
  {#if kind === 'wa'}
    <textarea class="ed-input" rows="2" maxlength="500" aria-label="Isi pesan WhatsApp" value={value.slice(3)} oninput={(e) => onChange(`wa:${e.currentTarget.value}`)}></textarea>
  {:else if kind === 'bagian'}
    <select class="ed-input" aria-label="Bagian tujuan" value={value.slice(1)} onchange={(e) => onChange(`#${e.currentTarget.value}`)}>
      {#if !sections.some((b) => `#${b.id}` === value)}<option value={value.slice(1)}>Bagian tidak ditemukan</option>{/if}
      {#each sections as b (b.id)}<option value={b.id}>{b.nav || infoOf(b.type)?.name || b.id}</option>{/each}
    </select>
  {:else if kind === 'aksi'}
    <select class="ed-input" aria-label="Fitur" {value} onchange={(e) => onChange(e.currentTarget.value)}>{#each config.actions ?? [] as a (a.href)}<option value={a.href}>{a.name}</option>{/each}</select>
  {:else if kind === 'halaman'}
    <select class="ed-input" aria-label="Halaman tujuan" {value} onchange={(e) => onChange(e.currentTarget.value)}>{#each config.pages ?? [] as p (p.href)}<option value={p.href}>{p.name}</option>{/each}</select>
  {:else if kind === 'url'}
    <input class="ed-input" type="url" inputmode="url" maxlength="500" aria-label="Alamat web" placeholder="https://instagram.com/usahaanda" {value} oninput={(e) => onChange(e.currentTarget.value)} />
  {/if}
</div>
