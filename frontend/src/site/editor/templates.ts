import config from '../../site.config';
import { complete } from '../doc';
import type { BlockSeed, SiteDoc, Template } from '../types';
import { freshProps, infoOf } from './catalog';

const none = { label: '', href: '' };
const photos = () => (config.photos ?? []).map((p) => p.src);
const photo = (n: number) => photos()[n % Math.max(photos().length, 1)] ?? '';
const photoItems = (count: number) => Array.from({ length: count }, (_, i) => ({ image: photo(i), caption: '' }));

/** Stands for this app's own order form or catalog, wherever a template wants it. */
const APP = { type: '@app' };

const built: () => Template[] = () => [
  { id: 'cepat', name: 'Langsung Pesan', about: 'Pendek, langsung ke pesanan.', doc: {
    theme: { corner: 'bulat' }, whatsapp: true, footer: { tone: 'soft' },
    blocks: [{ type: 'hero', variant: 'tengah', props: { image: photo(0) } }, APP, { type: 'langkah', variant: 'kartu', tone: 'soft' }, { type: 'lokasi' }],
  } },
  { id: 'cerita', name: 'Cerita Usaha', about: 'Kenalkan orang dan proses di balik produk.', doc: {
    blocks: [
      { type: 'hero', variant: 'sampul', props: { image: photo(0) } }, { type: 'tentang', variant: 'tumpuk', props: { image: photo(1) } }, APP,
      { type: 'keunggulan', variant: 'daftar', tone: 'soft' }, { type: 'galeri', variant: 'kolase', props: { items: photoItems(5) } }, { type: 'tanya', variant: 'samping' }, { type: 'lokasi', variant: 'peta', tone: 'soft' },
    ],
  } },
  { id: 'etalase', name: 'Etalase', about: 'Foto produk paling menonjol.', doc: {
    header: { layout: 'tengah' }, footer: { layout: 'lengkap' },
    blocks: [
      { type: 'hero', variant: 'kolase', props: { image: photo(0), image2: photo(1), image3: photo(2) } }, { type: 'pita', tone: 'brand', space: 'rapat' }, APP,
      { type: 'galeri', variant: 'geser', tone: 'dark', props: { items: photoItems(6) } }, { type: 'langkah' }, { type: 'ajakan', variant: 'baris', tone: 'brand' }, { type: 'lokasi' },
    ],
  } },
  { id: 'promo', name: 'Kejar Promo', about: 'Penawaran tampil paling depan.', doc: {
    theme: { button: 'tebal', emphasis: 'stabilo', scale: 'besar' }, whatsapp: true, header: { notice: 'Tulis info singkat, misalnya batas pesan hari ini' },
    blocks: [
      { type: 'hero', variant: 'bingkai', tone: 'soft', props: { image: photo(0) } }, { type: 'promo', tone: 'brand' }, APP, { type: 'keunggulan', variant: 'bento' }, { type: 'langkah', variant: 'kartu', tone: 'dark' },
      { type: 'tanya', tone: 'soft' }, { type: 'ajakan', tone: 'second' },
    ],
  } },
  { id: 'profil', name: 'Profil Lengkap', about: 'Untuk usaha yang melayani kantor dan instansi.', doc: {
    footer: { layout: 'lengkap' },
    blocks: [
      { type: 'hero', variant: 'belah', props: { image: photo(0) } }, { type: 'keunggulan', variant: 'baris', tone: 'soft', space: 'rapat' }, APP, { type: 'tentang', variant: 'kanan', props: { image: photo(1) } },
      { type: 'langkah', variant: 'garis', tone: 'soft' }, { type: 'jam' }, { type: 'kontak', tone: 'dark' }, { type: 'lokasi', variant: 'peta' },
    ],
  } },
  { id: 'bio', name: 'Kartu Nama', about: 'Ringkas untuk tautan di bio Instagram.', doc: {
    theme: { corner: 'bulat' }, header: { cta: none }, footer: { tone: 'light' },
    blocks: [{ type: 'hero', variant: 'teks', space: 'normal' }, { type: 'tautan', tone: 'soft' }, APP, { type: 'jam', variant: 'tengah' }],
  } },
];

export const templates = (): Template[] => [config.template, ...(config.templates ?? []), ...built()];

/** Turns a template into a page. App blocks keep what the owner already wrote in them. */
export function applyTemplate(template: Template, current: SiteDoc): SiteDoc {
  const own = (config.blocks ?? []).filter((b) => b.required || b.featured);
  const seeds: BlockSeed[] = template.doc.blocks.flatMap((seed): BlockSeed[] => {
    if (seed.type !== '@app') return [seed];
    return own.length ? own.map((b) => ({ type: b.type, nav: b.nav })) : [{ type: 'produk' }];
  });
  const blocks = seeds.map((seed) => {
    const kept = own.find((b) => b.type === seed.type) && current.blocks.find((b) => b.type === seed.type);
    return { ...seed, id: seed.id ?? kept?.id, nav: seed.nav ?? infoOf(seed.type)?.nav ?? '', props: kept ? structuredClone(kept.props) : freshProps(seed.type, seed.props) };
  });
  return complete({
    ...template.doc,
    // A template changes layout, not the brand the owner already picked.
    theme: { ...current.theme, ...template.doc.theme },
    header: { ...current.header, layout: 'kiri', notice: '', ...template.doc.header },
    footer: { ...current.footer, ...template.doc.footer },
    seo: current.seo,
    blocks,
  });
}
