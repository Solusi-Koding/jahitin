import { Calculator as CalculatorIcon, Factory, ListOrdered, MapPin, Rows3, Scissors, Shirt } from '@lucide/svelte';
import type { Field, SiteConfig } from './site/types';
import Calculator from './site-blocks/Calculator.svelte';
import Catalog from './site-blocks/Catalog.svelte';
import Fabrics from './site-blocks/Fabrics.svelte';
import Hero from './site-blocks/Hero.svelte';
import Process from './site-blocks/Process.svelte';
import QuoteDialog from './site-blocks/QuoteDialog.svelte';
import { categories, studio } from './site-blocks/studio.svelte';
import Workshop from './site-blocks/Workshop.svelte';

const eyebrow: Field = { type: 'text', key: 'eyebrow', label: 'Teks kecil di atas judul', hint: 'Boleh kosong.' };
const title: Field = { type: 'text', key: 'title', label: 'Judul', hint: 'Apit kata dengan *bintang* untuk menonjolkannya.' };
const text: Field = { type: 'textarea', key: 'text', label: 'Penjelasan' };
const COUNT = '#aksi:hitung';

/**
 * Everything this app adds to the page builder: its own blocks, colors, pictures, and the page
 * visitors see before the owner publishes one. The folder src/site is shared and replaced on sync.
 */
const config: SiteConfig = {
  rootClass: 'pub-jahitin',
  brandIcon: Scissors,
  staffLabel: 'Masuk staf',
  overlay: QuoteDialog,
  palettes: [{ id: 'jahitin', name: 'Jahitin', bg: '#faf8f4', surface: '#ffffff', soft: '#f1ece2', ink: '#15171a', muted: '#595e66', line: '#ded7ca', primary: '#b84222', secondary: '#1f3a5c', dark: '#141619' }],
  fonts: [{ id: 'jahitin', name: 'Jahitin', display: '"Instrument Serif"', body: '"Plus Jakarta Sans"', weight: 400 }],
  actions: [{ href: COUNT, name: 'Buka kalkulator harga', run: () => studio.show() }],
  photos: [
    { src: '/photos/hero-atelier.webp', name: 'Meja potong dan tumpukan kain seragam' }, { src: '/photos/bengkel.webp', name: 'Ruang produksi dan meja jahit' }, { src: '/photos/kaos.webp', name: 'Kaos' },
    { src: '/photos/kemeja.webp', name: 'Kemeja' }, { src: '/photos/jaket.webp', name: 'Jaket' }, { src: '/photos/celana.webp', name: 'Celana' }, { src: '/photos/custom.webp', name: 'Pesanan custom' },
  ],
  blocks: [
    {
      type: 'jahitin.hero', name: 'Pembuka konveksi', about: 'Judul besar, harga termurah, dan lama pengerjaan.', group: 'Utama', icon: Shirt, component: Hero, single: true,
      variants: [['kanan', 'Foto kanan'], ['kiri', 'Foto kiri'], ['tengah', 'Foto di bawah'], ['foto', 'Latar foto']],
      fields: [
        { ...eyebrow, hint: 'Nama kota ditambahkan otomatis.' }, title, { type: 'toggle', key: 'tagline', label: 'Awali penjelasan dengan slogan usaha' }, text,
        { type: 'link', key: 'cta', label: 'Tombol' }, { type: 'link', key: 'cta2', label: 'Tombol kedua' }, { type: 'image', key: 'image', label: 'Foto' },
        { type: 'toggle', key: 'favorite', label: 'Tampilkan produk andalan di atas foto', only: ['', 'kanan', 'kiri', 'tengah'] }, { type: 'text', key: 'favoriteLabel', label: 'Label produk andalan', only: ['', 'kanan', 'kiri', 'tengah'] },
        { type: 'toggle', key: 'stats', label: 'Tampilkan harga dan lama pengerjaan' }, { type: 'text', key: 'pointLabel', label: 'Label poin ketiga' }, { type: 'text', key: 'pointValue', label: 'Isi poin ketiga' },
      ],
      blank: {
        eyebrow: 'Seragam, Kaos & Jaket', title: 'Seragam & kaos *rapi dari pola* sampai siap pakai.', tagline: true, text: 'Cek harga grosir transparan langsung per ukuran sebelum Anda menghubungi admin.',
        cta: { label: 'Hitung estimasi sekarang', href: COUNT }, cta2: { label: 'Lihat katalog', href: '#katalog' }, image: '/photos/hero-atelier.webp',
        favorite: true, favoriteLabel: 'Paling sering dipesan', stats: true, pointLabel: 'Pantau online', pointValue: 'ACC desain',
      },
      presets: [{ name: 'Foto kanan' }, { name: 'Latar foto', variant: 'foto', tone: 'dark', space: 'lega' }, { name: 'Foto di bawah', variant: 'tengah', tone: 'soft' }],
    },
    {
      type: 'jahitin.katalog', name: 'Katalog produk', about: 'Semua model dari menu Produk, dengan harga grosir.', group: 'Jualan', icon: Rows3, component: Catalog, single: true, featured: true, nav: 'Katalog',
      variants: [['majalah', 'Satu besar'], ['rata', 'Sama besar']],
      fields: [eyebrow, title, text, ...Object.entries(categories).map(([key, name]): Field => ({ type: 'image', key: `photo_${key}`, label: `Foto ${name.toLowerCase()}` }))],
      blank: {
        eyebrow: 'Katalog Produksi', title: 'Model siap jahit, *bebas sesuaikan* bahan & logo.', text: 'Pilih salah satu model untuk langsung mengisi kalkulator harga. Harga turun otomatis seiring jumlah potong.',
        photo_kaos: '/photos/kaos.webp', photo_kemeja: '/photos/kemeja.webp', photo_jaket: '/photos/jaket.webp', photo_celana: '/photos/celana.webp', photo_custom: '/photos/custom.webp',
      },
    },
    {
      type: 'jahitin.kalkulator', name: 'Kalkulator harga', about: 'Pelanggan mengisi ukuran, melihat harga, dan minta penawaran.', group: 'Jualan', icon: CalculatorIcon, component: Calculator, single: true, required: true, nav: 'Kalkulator',
      variants: [['kanan', 'Harga di kanan'], ['kiri', 'Harga di kiri']], fields: [eyebrow, title, text, { type: 'text', key: 'button', label: 'Teks tombol' }],
      blank: { eyebrow: 'Kalkulator Harga Langsung', title: 'Isi jumlah per ukuran, *langsung lihat harganya.*', text: '', button: 'Minta penawaran resmi' },
    },
    {
      type: 'jahitin.proses', name: 'Alur produksi', about: 'Tahap dan lama pengerjaan dari data produk.', group: 'Cerita', icon: ListOrdered, component: Process, single: true, nav: 'Alur Produksi',
      variants: [['samping', 'Berdampingan'], ['atas', 'Judul di atas']],
      fields: [eyebrow, { ...title, hint: 'Jumlah hari ditambahkan otomatis di depannya.' }, text, { type: 'list', key: 'items', label: 'Jaminan', noun: 'jaminan', title: 'text', max: 6, blank: { text: 'Jaminan baru' }, item: [{ type: 'textarea', key: 'text', label: 'Teks' }] }],
      blank: {
        eyebrow: 'Alur Pengerjaan', title: 'dari desain sampai paket tiba.', text: 'Setiap pesanan mendapat tautan unik untuk menyetujui desain dan melihat progres per tahap.',
        items: [{ text: 'Produksi tidak dimulai sebelum desain Anda setujui.' }, { text: 'Daftar nama & nomor punggung dicocokkan ke jumlah ukuran.' }, { text: 'Selesai potong, jahit, hingga kemas diperbarui per potong.' }],
      },
    },
    {
      type: 'jahitin.bahan', name: 'Daftar bahan', about: 'Tabel bahan, pilihan cetak, dan harga mulai.', group: 'Jualan', icon: Factory, component: Fabrics, single: true,
      variants: [['daftar', 'Daftar']], fields: [eyebrow, title, text],
      blank: { eyebrow: 'Ringkasan Spesifikasi', title: 'Bahan & pilihan cetak', text: 'Klik nama produk untuk menghitung ukuran di kalkulator.' },
    },
    {
      type: 'jahitin.bengkel', name: 'Lokasi bengkel', about: 'Foto bengkel dengan alamat dan WhatsApp tiap cabang.', group: 'Kontak', icon: MapPin, component: Workshop, nav: 'Bengkel',
      variants: [['kiri', 'Foto kiri'], ['kanan', 'Foto kanan']], fields: [eyebrow, title, text, { type: 'image', key: 'image', label: 'Foto' }, { type: 'link', key: 'cta', label: 'Tombol' }],
      blank: {
        eyebrow: 'Lokasi Bengkel', title: 'Lihat contoh bahan *langsung di bengkel.*', text: 'Ingin pegang ketebalan kain, cek warna sablon, atau ukur sampel badan? Kunjungi bengkel kami atau jadwalkan konsultasi lewat WhatsApp.',
        image: '/photos/bengkel.webp', cta: { label: 'Chat admin sekarang', href: 'wa:Halo, saya mau tanya soal pesanan seragam dan sampel bahan.' },
      },
      presets: [{ name: 'Foto kiri', tone: 'dark' }, { name: 'Foto kanan', variant: 'kanan', tone: 'soft' }],
    },
  ],
  template: {
    id: 'bawaan',
    name: 'Bawaan Jahitin',
    about: 'Susunan awal aplikasi ini.',
    doc: {
      theme: { palette: 'jahitin', fonts: 'jahitin', corner: 'halus', emphasis: 'miring' },
      header: { cta: { label: 'Hitung harga', href: COUNT } },
      blocks: [
        { type: 'jahitin.hero', id: 'awal' },
        { type: 'jahitin.katalog', id: 'katalog', nav: 'Katalog' },
        { type: 'jahitin.kalkulator', id: 'kalkulator', nav: 'Kalkulator', tone: 'soft' },
        { type: 'jahitin.proses', id: 'proses', nav: 'Alur Produksi' },
        { type: 'jahitin.bahan', id: 'bahan' },
        { type: 'jahitin.bengkel', id: 'bengkel', nav: 'Bengkel', tone: 'dark' },
      ],
    },
  },
};

export default config;
