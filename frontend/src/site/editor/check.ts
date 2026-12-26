import config from '../../site.config';
import { resolveHref } from '../links';
import { site } from '../state.svelte';
import type { Field, SiteDoc } from '../types';
import { infoOf } from './catalog';

export interface Issue { id: string; where: string; text: string }

/** Things a visitor would notice. They warn the owner but never block publishing. */
export function review(doc: SiteDoc): Issue[] {
  const issues: Issue[] = [];
  const ids = new Set(doc.blocks.filter((b) => !b.hidden).map((b) => b.id));

  const linkProblem = (href: string) => {
    if (!href) return '';
    if (href.startsWith('#aksi:')) return config.actions?.some((a) => a.href === href) ? '' : 'Tombol memakai fitur yang tidak ada di aplikasi ini.';
    if (href.startsWith('#') && !ids.has(href.slice(1))) return 'Tombol menuju bagian yang tidak ada atau disembunyikan.';
    if (!resolveHref(href)) return href.startsWith('wa:') || href === 'tel:' ? 'Tombol belum tampil karena nomor WhatsApp usaha belum diisi di Pengaturan.' : 'Alamat tautan belum benar.';
    return '';
  };

  if (doc.header.cta.label) {
    const problem = doc.header.cta.href ? linkProblem(doc.header.cta.href) : 'Tombol belum punya tujuan.';
    if (problem) issues.push({ id: '@header', where: 'Kepala halaman', text: problem });
  }

  for (const block of doc.blocks) {
    const info = infoOf(block.type);
    if (block.hidden || !info) continue;
    const found = new Set<string>();
    let photos = 0;
    const scan = (fields: Field[], props: any) => {
      for (const field of fields) {
        if (field.only && !field.only.includes(block.variant)) continue;
        const value = props?.[field.key];
        if (field.type === 'list') (value ?? []).forEach((item: any) => scan(field.item, item));
        else if (field.type === 'image' && !value && !['testimoni', 'video'].includes(block.type)) photos++;
        else if (field.type === 'link' && value?.label) found.add(value.href ? linkProblem(value.href) : 'Tombol belum punya tujuan.');
        else if (field.type === 'href') found.add(value ? linkProblem(value) : 'Ada tautan yang belum diisi, jadi belum tampil.');
        else if (typeof value === 'string' && /^contoh:/i.test(value.trim())) found.add('Masih ada teks contoh. Ganti dengan yang asli atau hapus bagiannya.');
        else if (typeof value === 'string' && /^rp\s?0$/i.test(value.trim())) found.add('Masih ada harga Rp 0.');
        else if (typeof value === 'string' && /^(tulis |jelaskan |ceritakan |satu atau dua kalimat)/i.test(value.trim())) found.add('Masih ada teks petunjuk yang belum diganti.');
      }
    };
    scan(info.fields, block.props);
    if (block.type === 'video' && !block.props.url) found.add('Tautan video belum diisi.');
    if (block.type === 'kontak' && !site.company?.whatsapp) found.add('Formulir butuh nomor WhatsApp usaha di Pengaturan.');
    if (photos) found.add(`${photos} foto belum dipilih, sementara diganti gambar hiasan.`);
    found.delete('');
    for (const text of found) issues.push({ id: block.id, where: info.name, text });
  }
  return issues;
}
