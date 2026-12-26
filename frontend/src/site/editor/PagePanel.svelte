<script lang="ts">
  import { ChevronDown } from '@lucide/svelte';
  import { formatDate } from '../../lib/format';
  import { setPath } from '../doc';
  import { site } from '../state.svelte';
  import type { Field, SiteDoc } from '../types';
  import { editor } from './editor.svelte';
  import FieldInput from './FieldInput.svelte';

  const doc = $derived(editor.doc!);
  const tones: [string, string][] = [['light', 'Terang'], ['soft', 'Lembut'], ['brand', 'Utama'], ['second', 'Kedua'], ['dark', 'Gelap']];
  const header: Field[] = [
    { type: 'choice', key: 'tone', label: 'Warna', options: tones },
    { type: 'choice', key: 'layout', label: 'Tata letak', options: [['kiri', 'Logo di kiri'], ['tengah', 'Logo di tengah']] },
    { type: 'image', key: 'logo', label: 'Logo', hint: 'PNG dengan latar transparan paling pas.' },
    { type: 'text', key: 'brand', label: 'Nama yang tampil', hint: 'Kosongkan untuk memakai nama usaha dari Pengaturan.' },
    { type: 'link', key: 'cta', label: 'Tombol' },
    { type: 'text', key: 'notice', label: 'Pengumuman di paling atas', placeholder: 'Libur 1 Januari, pesanan jalan lagi tanggal 2' },
    { type: 'toggle', key: 'staff', label: 'Tampilkan tautan masuk staf' },
  ];
  const footer: Field[] = [
    { type: 'choice', key: 'tone', label: 'Warna', options: tones },
    { type: 'choice', key: 'layout', label: 'Tata letak', options: [['ringkas', 'Ringkas'], ['lengkap', 'Lengkap']] },
    { type: 'textarea', key: 'text', label: 'Kalimat penutup', hint: 'Kosongkan untuk memakai slogan usaha.' },
    { type: 'list', key: 'links', label: 'Tautan tambahan', noun: 'tautan', title: 'label', max: 10, blank: { label: 'Tautan baru', href: '' }, item: [{ type: 'text', key: 'label', label: 'Teks' }, { type: 'href', key: 'href', label: 'Tujuan' }] },
  ];
  const seo: Field[] = [
    { type: 'text', key: 'title', label: 'Judul', hint: 'Muncul di tab browser dan hasil Google. Kosong berarti memakai nama usaha.' },
    { type: 'textarea', key: 'description', label: 'Keterangan', hint: 'Satu atau dua kalimat. Kosong berarti memakai slogan.' },
    { type: 'image', key: 'image', label: 'Gambar saat dibagikan' },
  ];
  type Part = 'header' | 'footer' | 'seo';
  const set = (part: Part, key: string, value: unknown) => editor.change((d: SiteDoc) => setPath(d[part], key, value), `${part}.${key}`);

  let own = $state('');
  const open = $derived(own || { '@header': 'header', '@footer': 'footer' }[editor.selected] || '');
  const toggle = (id: string) => { own = open === id ? '-' : id; };
  $effect(() => { if (editor.selected.startsWith('@')) own = ''; });
</script>

{#snippet section(id: string, title: string)}
  <button type="button" class="flex min-h-14 w-full items-center justify-between px-4 text-left font-bold" aria-expanded={open === id} onclick={() => toggle(id)}>{title}<ChevronDown class={['size-4.5 transition-transform', open === id && 'rotate-180']} /></button>
{/snippet}
{#snippet form(part: Part, fields: Field[])}
  <div class="grid gap-5 px-4 pt-1 pb-6">
    {#each fields as field (field.key)}<FieldInput {field} value={(doc[part] as any)[field.key]} onChange={(value, path) => set(part, path ? `${field.key}.${path}` : field.key, value)} />{/each}
  </div>
{/snippet}

<div class="divide-y divide-[var(--e-line)]">
  <div>{@render section('header', 'Kepala halaman')}{#if open === 'header'}{@render form('header', header)}{/if}</div>
  <div>{@render section('footer', 'Kaki halaman')}{#if open === 'footer'}{@render form('footer', footer)}{/if}</div>
  <div>
    {@render section('seo', 'Google & saat dibagikan')}
    {#if open === 'seo'}
      <div class="mx-4 mb-5 overflow-hidden rounded-xl border border-[var(--e-line)] bg-[var(--e-soft)]" aria-label="Contoh tampilan saat dibagikan">
        {#if doc.seo.image}<img src={doc.seo.image} alt="" class="aspect-[1.91/1] w-full object-cover" />{/if}
        <div class="grid gap-0.5 p-3"><strong class="truncate">{doc.seo.title || site.company?.business_name}</strong><span class="ed-hint line-clamp-2">{doc.seo.description || site.company?.tagline}</span><span class="ed-hint">{location.host}</span></div>
      </div>
      {@render form('seo', seo)}
    {/if}
  </div>
  <div class="flex items-center justify-between gap-4 p-4"><span class="ed-label">Tombol WhatsApp melayang<span class="ed-hint">Selalu terlihat di pojok kanan bawah.</span></span><button type="button" class="ed-switch" role="switch" aria-checked={doc.whatsapp} aria-label="Tombol WhatsApp melayang" onclick={() => editor.change((d) => (d.whatsapp = !d.whatsapp))}></button></div>
  <div>
    {@render section('riwayat', 'Riwayat terbit')}
    {#if open === 'riwayat'}
      <div class="grid gap-3 px-4 pb-6">
        {#if editor.changed}<button type="button" class="ed-btn" onclick={() => editor.discard()}>Buang draf, kembali ke yang tayang</button>{/if}
        {#if !editor.versions.length}<p class="ed-hint">Belum pernah diterbitkan. Pengunjung melihat tampilan bawaan aplikasi.</p>{/if}
        <ul class="grid gap-2">
          {#each editor.versions as v, i (v.id)}
            <li class="flex items-center justify-between gap-3 rounded-xl border border-[var(--e-line)] py-1.5 pr-1.5 pl-3">
              <span class="grid"><strong class="text-[0.9rem]">{formatDate(v.created_at, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })}</strong><span class="ed-hint">{v.user_name}{i === 0 ? ' · sedang tayang' : ''}</span></span>
              <button type="button" class="ed-btn" onclick={() => editor.restore(v)}>Muat</button>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  </div>
</div>
