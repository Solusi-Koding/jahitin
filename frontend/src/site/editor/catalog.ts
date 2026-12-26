import {
  BadgeCheck, CalendarClock, ChartNoAxesColumn, CircleQuestionMark, Clapperboard, Columns2, Contact, GalleryHorizontalEnd, Image, Link, ListOrdered,
  MapPin, Megaphone, MessageSquareQuote, PanelTop, Percent, ShoppingBasket, TextInitial, Type, Users,
} from '@lucide/svelte';
import config from '../../site.config';
import type { BlockInfo, Field, Props } from '../types';

const title: Field = { type: 'text', key: 'title', label: 'Judul', hint: 'Apit kata dengan *bintang* untuk menonjolkannya.' };
const text: Field = { type: 'textarea', key: 'text', label: 'Penjelasan' };
const cta: Field = { type: 'link', key: 'cta', label: 'Tombol' };
const image: Field = { type: 'image', key: 'image', label: 'Foto' };
const wa = (label = 'Tanya lewat WhatsApp', message = 'Halo, saya mau tanya.') => ({ label, href: `wa:${message}` });
const none = { label: '', href: '' };

const product: Field = {
  type: 'list', key: 'items', label: 'Daftar', noun: 'produk', title: 'name', max: 24,
  blank: { image: '', name: 'Nama produk', price: 'Rp 0', text: '', badge: '', cta: wa('Pesan', 'Halo, saya mau pesan produk ini.') },
  item: [
    { type: 'image', key: 'image', label: 'Foto', only: ['kartu', 'sorot'] }, { type: 'text', key: 'name', label: 'Nama' }, { type: 'text', key: 'price', label: 'Harga' },
    { type: 'textarea', key: 'text', label: 'Keterangan', hint: 'Untuk tampilan Paket, tulis satu isi paket per baris.' },
    { type: 'text', key: 'badge', label: 'Label', placeholder: 'Terlaris', hint: 'Boleh kosong.' }, { type: 'link', key: 'cta', label: 'Tombol', only: ['kartu', 'sorot', 'paket'] },
  ],
};

const days = ['Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu', 'Minggu'].map((day) => ({ day, open: '08:00', close: '17:00', closed: day === 'Minggu' }));

/**
 * Example facts start with "Contoh:". The publish check looks for that word, so invented
 * reviews or numbers never go live by accident.
 */
const core: BlockInfo[] = [
  {
    type: 'hero', name: 'Pembuka', about: 'Kesan pertama: judul besar, foto, dan tombol.', group: 'Utama', icon: PanelTop,
    variants: [['belah', 'Foto di samping'], ['sampul', 'Foto penuh'], ['tengah', 'Foto di bawah'], ['kolase', 'Tiga foto'], ['bingkai', 'Dalam bingkai'], ['teks', 'Tanpa foto']],
    fields: [
      { type: 'text', key: 'eyebrow', label: 'Teks kecil di atas judul', hint: 'Boleh kosong.' }, title, text, cta, { type: 'link', key: 'cta2', label: 'Tombol kedua' },
      { ...image, only: ['belah', 'sampul', 'tengah', 'kolase', 'bingkai', ''] }, { type: 'image', key: 'image2', label: 'Foto kedua', only: ['kolase'] }, { type: 'image', key: 'image3', label: 'Foto ketiga', only: ['kolase'] },
      { type: 'list', key: 'points', label: 'Poin singkat', noun: 'poin', title: 'text', max: 5, blank: { text: 'Poin baru' }, item: [{ type: 'text', key: 'text', label: 'Teks' }] },
    ],
    blank: { eyebrow: '', title: 'Tulis *kelebihan utama* usaha Anda di sini', text: 'Satu atau dua kalimat: apa yang Anda jual, untuk siapa, dan kenapa mereka perlu mencobanya.', cta: wa(), cta2: none, image: '', image2: '', image3: '', points: [] },
    presets: [
      { name: 'Foto di samping' }, { name: 'Foto penuh', variant: 'sampul' }, { name: 'Tiga foto', variant: 'kolase', tone: 'soft' },
      { name: 'Bingkai warna', variant: 'bingkai', tone: 'brand' }, { name: 'Foto di bawah', variant: 'tengah' }, { name: 'Tulisan besar', variant: 'teks', tone: 'dark', space: 'lega' },
    ],
  },
  {
    type: 'tentang', name: 'Cerita usaha', about: 'Foto dan cerita di balik usaha.', group: 'Cerita', icon: Image, nav: 'Tentang',
    variants: [['kiri', 'Foto kiri'], ['kanan', 'Foto kanan'], ['tumpuk', 'Kartu di atas foto'], ['surat', 'Surat pemilik']],
    fields: [title, text, cta, image],
    blank: { title: 'Cerita di balik usaha kami', text: 'Ceritakan bagaimana usaha ini dimulai, siapa yang mengerjakannya, dan apa yang Anda jaga dalam setiap pesanan.', cta: none, image: '' },
    presets: [{ name: 'Foto kiri' }, { name: 'Kartu di atas foto', variant: 'tumpuk', tone: 'soft' }, { name: 'Surat pemilik', variant: 'surat', props: { title: 'Halo, saya pemiliknya' } }, { name: 'Foto kanan, gelap', variant: 'kanan', tone: 'dark' }],
  },
  {
    type: 'keunggulan', name: 'Keunggulan', about: 'Alasan memilih usaha Anda.', group: 'Cerita', icon: BadgeCheck,
    variants: [['kartu', 'Kartu'], ['bento', 'Kotak besar kecil'], ['daftar', 'Daftar'], ['baris', 'Satu baris']],
    fields: [
      { ...title, only: ['kartu', 'bento', 'daftar', ''] }, { ...text, only: ['kartu', 'bento', 'daftar', ''] },
      { type: 'list', key: 'items', label: 'Daftar keunggulan', noun: 'keunggulan', title: 'title', max: 12, blank: { icon: 'star', title: 'Keunggulan baru', text: '' }, item: [{ type: 'icon', key: 'icon', label: 'Ikon' }, { type: 'text', key: 'title', label: 'Judul' }, { type: 'textarea', key: 'text', label: 'Keterangan' }] },
    ],
    blank: {
      title: 'Yang Anda dapat dari kami', text: '',
      items: [
        { icon: 'badge-check', title: 'Bahan pilihan', text: 'Jelaskan bahan atau cara kerja yang membuat hasilnya bagus.' },
        { icon: 'clock', title: 'Tepat waktu', text: 'Jelaskan berapa lama pesanan biasanya selesai.' },
        { icon: 'message-circle', title: 'Mudah dihubungi', text: 'Jelaskan cara pelanggan bertanya atau mengubah pesanan.' },
        { icon: 'wallet', title: 'Harga jelas', text: 'Jelaskan cara Anda memberi harga sebelum pesanan dikerjakan.' },
      ],
    },
    presets: [{ name: 'Kotak besar kecil', variant: 'bento' }, { name: 'Kartu', tone: 'soft' }, { name: 'Daftar', variant: 'daftar' }, { name: 'Satu baris warna', variant: 'baris', tone: 'brand', space: 'rapat' }],
  },
  {
    type: 'langkah', name: 'Cara pesan', about: 'Langkah dari pesan sampai terima.', group: 'Jualan', icon: ListOrdered, nav: 'Cara Pesan',
    variants: [['baris', 'Berjajar'], ['kartu', 'Kartu'], ['garis', 'Garis waktu']],
    fields: [title, text, { type: 'list', key: 'items', label: 'Langkah', noun: 'langkah', title: 'title', max: 8, blank: { title: 'Langkah baru', text: '' }, item: [{ type: 'text', key: 'title', label: 'Judul' }, { type: 'textarea', key: 'text', label: 'Keterangan' }] }],
    blank: {
      title: 'Cara pesan', text: '',
      items: [{ title: 'Pilih', text: 'Lihat pilihan dan tentukan yang Anda butuhkan.' }, { title: 'Hubungi kami', text: 'Kirim pesan lewat WhatsApp untuk memastikan jadwal dan harga.' }, { title: 'Terima pesanan', text: 'Ambil di tempat atau kami antar ke alamat Anda.' }],
    },
    presets: [{ name: 'Berjajar' }, { name: 'Garis waktu', variant: 'garis', tone: 'soft' }, { name: 'Kartu gelap', variant: 'kartu', tone: 'dark' }],
  },
  {
    type: 'produk', name: 'Produk & harga', about: 'Etalase, daftar harga, atau paket.', group: 'Jualan', icon: ShoppingBasket, nav: 'Produk',
    variants: [['kartu', 'Kartu foto'], ['daftar', 'Daftar harga'], ['paket', 'Paket'], ['sorot', 'Foto besar']],
    fields: [title, text, product],
    blank: {
      title: 'Pilihan kami', text: '',
      items: ['Produk pertama', 'Produk kedua', 'Produk ketiga'].map((name) => ({ image: '', name, price: 'Rp 0', text: 'Tulis keterangan singkat.', badge: '', cta: wa('Pesan', `Halo, saya mau pesan ${name}.`) })),
    },
    presets: [
      { name: 'Kartu foto' }, { name: 'Daftar harga', variant: 'daftar', tone: 'soft', props: { title: 'Daftar harga' } },
      { name: 'Paket', variant: 'paket', props: { title: 'Pilih paket', items: ['Hemat', 'Lengkap', 'Acara'].map((name, i) => ({ image: '', name, price: 'Rp 0', text: 'Isi paket pertama\nIsi paket kedua\nIsi paket ketiga', badge: i === 1 ? 'Disarankan' : '', cta: wa('Pilih paket', `Halo, saya mau paket ${name}.`) })) } },
      { name: 'Foto besar', variant: 'sorot' },
    ],
  },
  {
    type: 'promo', name: 'Promo', about: 'Penawaran, bisa dengan hitung mundur. Hilang sendiri setelah berakhir.', group: 'Jualan', icon: Percent,
    variants: [['besar', 'Besar'], ['pita', 'Pita tipis'], ['foto', 'Dengan foto']],
    fields: [title, text, cta, { type: 'date', key: 'until', label: 'Berlaku sampai', hint: 'Kosongkan bila tidak ada batas. Lewat tanggal ini, bagian promo tidak tampil lagi.' }, { ...image, only: ['foto'] }],
    blank: { title: 'Tulis promo Anda di sini', text: 'Jelaskan syaratnya dengan singkat.', cta: wa('Ambil promo', 'Halo, saya mau ambil promonya.'), until: '', image: '' },
    presets: [{ name: 'Besar berwarna', tone: 'brand' }, { name: 'Pita tipis', variant: 'pita', tone: 'second', space: 'rapat' }, { name: 'Dengan foto', variant: 'foto', tone: 'soft' }],
  },
  {
    type: 'ajakan', name: 'Ajakan', about: 'Dorongan terakhir dengan tombol jelas.', group: 'Jualan', icon: Megaphone,
    variants: [['tengah', 'Di tengah'], ['baris', 'Satu baris'], ['foto', 'Di atas foto']],
    fields: [title, text, cta, { type: 'link', key: 'cta2', label: 'Tombol kedua' }, { ...image, only: ['foto'] }],
    blank: { title: 'Siap pesan?', text: 'Kirim pesan, kami bantu pilihkan yang paling pas.', cta: wa('Chat sekarang'), cta2: none, image: '' },
    presets: [{ name: 'Di tengah', tone: 'brand', space: 'lega' }, { name: 'Satu baris', variant: 'baris', tone: 'dark' }, { name: 'Di atas foto', variant: 'foto' }],
  },
  {
    type: 'testimoni', name: 'Ulasan pelanggan', about: 'Kata pelanggan yang sudah mencoba.', group: 'Cerita', icon: MessageSquareQuote,
    variants: [['kartu', 'Kartu'], ['geser', 'Bisa digeser'], ['besar', 'Satu ulasan besar']],
    fields: [
      { ...title, only: ['kartu', 'geser', ''] }, { ...text, only: ['kartu', 'geser', ''] },
      { type: 'list', key: 'items', label: 'Ulasan', noun: 'ulasan', title: 'name', max: 20, blank: { text: 'Contoh: salin ulasan asli pelanggan di sini.', name: 'Contoh: nama pelanggan', role: '', stars: '5', image: '' }, item: [{ type: 'textarea', key: 'text', label: 'Isi ulasan' }, { type: 'text', key: 'name', label: 'Nama' }, { type: 'text', key: 'role', label: 'Keterangan', placeholder: 'Pelanggan sejak 2023' }, { type: 'choice', key: 'stars', label: 'Bintang', options: [['0', 'Tanpa'], ['3', '3'], ['4', '4'], ['5', '5']] }, { type: 'image', key: 'image', label: 'Foto' }] },
    ],
    blank: { title: 'Kata pelanggan', text: '', items: [1, 2, 3].map(() => ({ text: 'Contoh: salin ulasan asli pelanggan di sini.', name: 'Contoh: nama pelanggan', role: '', stars: '5', image: '' })) },
    presets: [{ name: 'Kartu', tone: 'soft' }, { name: 'Satu ulasan besar', variant: 'besar' }, { name: 'Bisa digeser', variant: 'geser' }],
  },
  {
    type: 'angka', name: 'Angka penting', about: 'Pencapaian yang bisa dihitung.', group: 'Cerita', icon: ChartNoAxesColumn,
    variants: [['baris', 'Berjajar'], ['samping', 'Judul di samping']],
    fields: [title, { type: 'list', key: 'items', label: 'Angka', noun: 'angka', title: 'label', max: 8, blank: { value: '0', label: 'Contoh: keterangan' }, item: [{ type: 'text', key: 'value', label: 'Angka' }, { type: 'text', key: 'label', label: 'Keterangan' }] }],
    blank: { title: '', items: [{ value: '0', label: 'Contoh: tahun berjalan' }, { value: '0', label: 'Contoh: pesanan selesai' }, { value: '0', label: 'Contoh: pelanggan tetap' }] },
    presets: [{ name: 'Berjajar warna', tone: 'brand' }, { name: 'Judul di samping', variant: 'samping', props: { title: 'Dikerjakan dengan teliti sejak hari pertama' } }],
  },
  {
    type: 'galeri', name: 'Galeri foto', about: 'Kumpulan foto yang bisa diperbesar.', group: 'Media', icon: GalleryHorizontalEnd, nav: 'Galeri',
    variants: [['kotak', 'Kotak rapi'], ['kolase', 'Kolase'], ['geser', 'Bisa digeser']],
    fields: [title, text, { type: 'list', key: 'items', label: 'Foto', noun: 'foto', title: 'caption', max: 30, blank: { image: '', caption: '' }, item: [{ type: 'image', key: 'image', label: 'Foto' }, { type: 'text', key: 'caption', label: 'Keterangan' }] }],
    blank: { title: 'Hasil kerja kami', text: '', items: Array.from({ length: 5 }, () => ({ image: '', caption: '' })) },
    presets: [{ name: 'Kolase', variant: 'kolase' }, { name: 'Kotak rapi', tone: 'soft' }, { name: 'Bisa digeser', variant: 'geser', tone: 'dark' }],
  },
  {
    type: 'banding', name: 'Sebelum & sesudah', about: 'Geser untuk membandingkan dua foto.', group: 'Media', icon: Columns2,
    variants: [['geser', 'Bisa digeser'], ['berdampingan', 'Berdampingan']],
    fields: [title, text, { type: 'image', key: 'before', label: 'Foto sebelum' }, { type: 'text', key: 'beforeLabel', label: 'Label sebelum' }, { type: 'image', key: 'after', label: 'Foto sesudah' }, { type: 'text', key: 'afterLabel', label: 'Label sesudah' }],
    blank: { title: 'Lihat perbedaannya', text: '', before: '', beforeLabel: 'Sebelum', after: '', afterLabel: 'Sesudah' },
    presets: [{ name: 'Bisa digeser' }, { name: 'Berdampingan', variant: 'berdampingan', tone: 'soft' }],
  },
  {
    type: 'video', name: 'Video', about: 'Video YouTube, termasuk Shorts.', group: 'Media', icon: Clapperboard,
    variants: [['lebar', 'Melebar'], ['tegak', 'Tegak (Shorts)']],
    fields: [title, text, { type: 'text', key: 'url', label: 'Tautan YouTube', placeholder: 'https://youtu.be/...' }, { ...image, label: 'Foto sampul', hint: 'Kosongkan untuk memakai sampul dari YouTube.' }],
    blank: { title: 'Lihat cara kami bekerja', text: '', url: '', image: '' },
    presets: [{ name: 'Melebar', tone: 'dark' }, { name: 'Tegak', variant: 'tegak' }],
  },
  {
    type: 'pita', name: 'Teks berjalan', about: 'Kata kunci singkat dalam satu garis.', group: 'Media', icon: TextInitial,
    variants: [['jalan', 'Berjalan'], ['diam', 'Diam']],
    fields: [{ type: 'list', key: 'items', label: 'Teks', noun: 'teks', title: 'text', max: 12, blank: { icon: 'star', text: 'Teks baru' }, item: [{ type: 'icon', key: 'icon', label: 'Ikon' }, { type: 'text', key: 'text', label: 'Teks' }] }],
    blank: { items: [{ icon: 'badge-check', text: 'Bahan pilihan' }, { icon: 'truck', text: 'Bisa diantar' }, { icon: 'heart', text: 'Dibuat teliti' }, { icon: 'message-circle', text: 'Respons cepat' }] },
    presets: [{ name: 'Berjalan', tone: 'brand', space: 'rapat' }, { name: 'Diam', variant: 'diam', tone: 'soft', space: 'rapat' }],
  },
  {
    type: 'lokasi', name: 'Lokasi & cabang', about: 'Alamat diambil dari Pengaturan.', group: 'Kontak', icon: MapPin, nav: 'Lokasi',
    variants: [['kartu', 'Kartu'], ['peta', 'Dengan peta']], fields: [title, text],
    blank: { title: 'Datang ke tempat kami', text: '' },
    presets: [{ name: 'Dengan peta', variant: 'peta' }, { name: 'Kartu', tone: 'soft' }],
  },
  {
    type: 'jam', name: 'Jam buka', about: 'Jadwal mingguan dengan status buka atau tutup.', group: 'Kontak', icon: CalendarClock,
    variants: [['samping', 'Berdampingan'], ['tengah', 'Di tengah']],
    fields: [title, text, cta, { type: 'list', key: 'days', label: 'Jadwal', noun: 'hari', title: 'day', fixed: true, blank: {}, item: [{ type: 'toggle', key: 'closed', label: 'Tutup' }, { type: 'time', key: 'open', label: 'Buka' }, { type: 'time', key: 'close', label: 'Sampai' }] }],
    blank: { title: 'Jam buka', text: '', cta: none, days },
    presets: [{ name: 'Berdampingan' }, { name: 'Di tengah', variant: 'tengah', tone: 'soft' }],
  },
  {
    type: 'kontak', name: 'Formulir WhatsApp', about: 'Isian yang langsung menjadi pesan WhatsApp.', group: 'Kontak', icon: Contact, nav: 'Kontak',
    variants: [['samping', 'Berdampingan'], ['tengah', 'Di tengah']],
    fields: [title, text, { type: 'text', key: 'opening', label: 'Kalimat pembuka pesan' }, { type: 'text', key: 'button', label: 'Teks tombol' }, { type: 'list', key: 'items', label: 'Pertanyaan', noun: 'pertanyaan', title: 'label', max: 10, blank: { label: 'Pertanyaan baru', kind: 'pendek', required: false }, item: [{ type: 'text', key: 'label', label: 'Pertanyaan' }, { type: 'choice', key: 'kind', label: 'Jenis jawaban', options: [['pendek', 'Pendek'], ['panjang', 'Panjang'], ['tanggal', 'Tanggal'], ['angka', 'Angka']] }, { type: 'toggle', key: 'required', label: 'Wajib diisi' }] }],
    blank: { title: 'Tanya atau pesan', text: 'Isi singkat, lalu lanjutkan obrolan di WhatsApp.', opening: 'Halo, saya mau tanya.', button: 'Lanjut ke WhatsApp', items: [{ label: 'Nama', kind: 'pendek', required: true }, { label: 'Kebutuhan', kind: 'panjang', required: true }, { label: 'Untuk tanggal', kind: 'tanggal', required: false }] },
    presets: [{ name: 'Berdampingan', tone: 'soft' }, { name: 'Di tengah', variant: 'tengah', tone: 'dark' }],
  },
  {
    type: 'tautan', name: 'Tautan toko', about: 'Instagram, marketplace, dan tautan lain.', group: 'Kontak', icon: Link,
    variants: [['tombol', 'Tombol bersusun'], ['kotak', 'Kotak']],
    fields: [title, text, { type: 'list', key: 'items', label: 'Tautan', noun: 'tautan', title: 'label', max: 16, blank: { icon: 'link', label: 'Tautan baru', href: '' }, item: [{ type: 'icon', key: 'icon', label: 'Ikon' }, { type: 'text', key: 'label', label: 'Teks' }, { type: 'href', key: 'href', label: 'Tujuan' }] }],
    blank: { title: 'Temukan kami di sini', text: '', items: [{ icon: 'message-circle', label: 'WhatsApp', href: 'wa:Halo, saya mau tanya.' }, { icon: 'camera', label: 'Instagram', href: '' }, { icon: 'shopping-bag', label: 'Shopee', href: '' }, { icon: 'music', label: 'TikTok', href: '' }] },
    presets: [{ name: 'Tombol bersusun' }, { name: 'Kotak', variant: 'kotak', tone: 'soft' }],
  },
  {
    type: 'tanya', name: 'Tanya jawab', about: 'Jawaban untuk pertanyaan yang sering masuk.', group: 'Kontak', icon: CircleQuestionMark, nav: 'Tanya Jawab',
    variants: [['lipat', 'Buka tutup'], ['samping', 'Judul di samping'], ['terbuka', 'Selalu terbuka']],
    fields: [title, text, cta, { type: 'list', key: 'items', label: 'Pertanyaan', noun: 'pertanyaan', title: 'q', max: 20, blank: { q: 'Pertanyaan baru?', a: 'Tulis jawabannya.' }, item: [{ type: 'text', key: 'q', label: 'Pertanyaan' }, { type: 'textarea', key: 'a', label: 'Jawaban' }] }],
    blank: { title: 'Yang sering ditanyakan', text: '', cta: none, items: [{ q: 'Bagaimana cara pesan?', a: 'Tulis jawabannya di sini.' }, { q: 'Bisa diantar?', a: 'Tulis jawabannya di sini.' }, { q: 'Bagaimana cara bayar?', a: 'Tulis jawabannya di sini.' }] },
    presets: [{ name: 'Judul di samping', variant: 'samping' }, { name: 'Buka tutup', tone: 'soft' }, { name: 'Selalu terbuka', variant: 'terbuka' }],
  },
  {
    type: 'tim', name: 'Tim', about: 'Orang-orang di balik usaha.', group: 'Cerita', icon: Users,
    variants: [['kotak', 'Foto kotak'], ['bulat', 'Foto bulat']],
    fields: [title, text, { type: 'list', key: 'items', label: 'Anggota', noun: 'orang', title: 'name', max: 16, blank: { image: '', name: 'Contoh: nama', role: 'Bagian' }, item: [{ type: 'image', key: 'image', label: 'Foto' }, { type: 'text', key: 'name', label: 'Nama' }, { type: 'text', key: 'role', label: 'Bagian' }] }],
    blank: { title: 'Kenalan dengan tim kami', text: '', items: ['Pemilik', 'Produksi', 'Pelayanan', 'Pengiriman'].map((role) => ({ image: '', name: 'Contoh: nama', role })) },
    presets: [{ name: 'Foto kotak' }, { name: 'Foto bulat', variant: 'bulat', tone: 'soft' }],
  },
  {
    type: 'teks', name: 'Teks bebas', about: 'Pengumuman, syarat, atau catatan.', group: 'Cerita', icon: Type,
    variants: [['kiri', 'Rata kiri'], ['tengah', 'Di tengah'], ['lebar', 'Dua kolom']], fields: [title, text],
    blank: { title: 'Judul bagian', text: 'Tulis isinya di sini.' },
    presets: [{ name: 'Dua kolom', variant: 'lebar' }, { name: 'Di tengah', variant: 'tengah' }],
  },
];

export const catalog: BlockInfo[] = [...(config.blocks ?? []), ...core];
export const infoOf = (type: string) => catalog.find((b) => b.type === type);
export const isApp = (type: string) => !!config.blocks?.some((b) => b.type === type);

export function freshProps(type: string, extra: Props = {}): Props {
  return structuredClone({ ...infoOf(type)?.blank, ...extra });
}

/** Adds keys that a block gained after the page was saved. */
export function fillProps(type: string, props: Props): Props {
  const info = infoOf(type);
  return info ? { ...structuredClone(info.blank), ...props } : props;
}
