import { api, ApiError } from './api';

export const SIZES = ['S', 'M', 'L', 'XL', 'XXL', 'XXXL'];
export type Sleeve = 'pendek' | 'panjang';
export interface SizeQty { size: string; sleeve: Sleeve; qty: number }
export interface Option { name: string; kind: 'sablon' | 'bordir'; price: number }
export interface Tier { min_qty: number; price: number }
export interface Step { id?: number; name: string; wage: number; days: number; position?: number }
export interface Product {
  id: number; name: string; category: string; fabric: string; description: string; has_sleeve: boolean;
  base_price: number; long_sleeve_extra: number; design_days: number; size_extras: Record<string, number>;
  tiers: Tier[]; options: Option[]; steps: Step[]; is_public: boolean; is_active: boolean;
}
export interface Quote {
  qty: number; total: number; unit_base: number; option_price: number; average: number; tier_min: number;
  next_min: number; next_price: number; need: number; lines: (SizeQty & { unit_price: number })[];
}
export interface JerseyName { name: string; number: string; size: string; sleeve: Sleeve | '' }
export interface Measurement { name: string; chest: number; waist: number; shoulder: number; length: number; arm: number; sleeve: Sleeve | ''; note: string }

export const STATUS: Record<string, string> = {
  penawaran: 'Penawaran', menunggu_dp: 'Menunggu DP', menunggu_desain: 'Menunggu desain', produksi: 'Produksi',
  siap_kirim: 'Siap kirim', selesai: 'Selesai', dibatalkan: 'Dibatalkan',
};
export const statusClass = (s: string) =>
  s === 'selesai' || s === 'siap_kirim' ? 'border-good text-good' : s === 'dibatalkan' ? 'border-line text-muted' : s.startsWith('menunggu') ? 'border-warn text-warn' : 'border-ink text-ink';

export function daysLeft(deadline: string, todayDate: string): number {
  return Math.round((Date.parse(deadline) - Date.parse(todayDate)) / 86_400_000);
}
export function addDays(date: string, days: number): string {
  return new Date(Date.parse(date) + days * 86_400_000).toISOString().slice(0, 10);
}
export const dueText = (days: number) => (days < 0 ? `Telat ${-days} hari` : days === 0 ? 'Hari ini' : `${days} hari lagi`);

/** Random key that lets the server refuse a double tap. */
export const requestKey = () => Array.from(crypto.getRandomValues(new Uint8Array(12)), (b) => b.toString(16).padStart(2, '0')).join('');

export const metres = (cm: number) => (cm / 100).toLocaleString('id-ID', { maximumFractionDigits: 2 });
export const qtyText = (qty: number, unit: string) => `${unit === 'm' ? metres(qty) : qty.toLocaleString('id-ID')} ${unit}`;
export const parseQty = (text: string, unit: string) => {
  const n = Number(text.trim().replace(/\.(?=\d{3}(\D|$))/g, '').replace(',', '.'));
  return Number.isFinite(n) ? Math.round(unit === 'm' ? n * 100 : n) : 0;
};

export const gridKey = (size: string, sleeve: Sleeve) => `${size}|${sleeve}`;
export function gridToSizes(grid: Record<string, number>, hasSleeve = true): SizeQty[] {
  return Object.entries(grid)
    .filter(([, qty]) => qty > 0)
    .map(([key, qty]) => {
      const [size, sleeve] = key.split('|') as [string, Sleeve];
      return { size, sleeve, qty };
    })
    .filter((s) => hasSleeve || s.sleeve === 'pendek');
}
export const gridTotal = (grid: Record<string, number>, hasSleeve = true) => gridToSizes(grid, hasSleeve).reduce((sum, s) => sum + s.qty, 0);

/** Reads a name list pasted from a chat or spreadsheet: one person per line, in any column order. */
export function parseNames(text: string, extraSizes: string[] = []): JerseyName[] {
  const known = new Set([...SIZES, ...extraSizes.map((s) => s.trim().toUpperCase()).filter(Boolean)]);
  const extendedSize = /^(X{0,3}S|[2-9]XL|X{2,6}L)$/;
  const out: JerseyName[] = [];
  for (const raw of text.split('\n')) {
    const line = raw.trim().replace(/^\d{1,3}[.)]\s+/, '');
    if (!line) continue;
    const row: JerseyName = { name: '', number: '', size: '', sleeve: '' };
    const words: string[] = [];
    for (const token of line.split(/[\s,;|/()]+/).filter(Boolean)) {
      const upper = token.toUpperCase().replace(/^[#-]+|[-:]+$/g, '');
      const sized = upper === '2XL' ? 'XXL' : upper === '3XL' ? 'XXXL' : upper;
      if (!row.size && (known.has(sized) || extendedSize.test(sized))) row.size = sized;
      else if (/^(PANJANG|PJG)$/.test(upper)) row.sleeve = 'panjang';
      else if (/^(PENDEK|PDK|LENGAN)$/.test(upper)) row.sleeve ||= '';
      else if (!row.number && /^\d{1,3}$/.test(upper)) row.number = upper;
      else if (upper && !/^(UKURAN|SIZE|NO|NOMOR)$/.test(upper)) words.push(token.replace(/[-:]+$/, ''));
    }
    row.name = words.join(' ');
    if (row.name || row.number) out.push(row);
  }
  return out;
}

/** Loads data that depends on reactive values, keeping the latest answer only. */
export function resource<T>(path: () => string | null) {
  const state = $state({ data: null as T | null, loading: true, error: '', errorStatus: 0, version: 0, reload: () => { state.version++; } });
  $effect(() => {
    const url = path();
    void state.version;
    if (!url) return;
    let current = true;
    state.loading = true;
    api.get<T>(url)
      .then((data) => { if (current) { state.data = data; state.error = ''; state.errorStatus = 0; } })
      .catch((err) => {
        if (current) {
          state.error = err instanceof Error ? err.message : 'Gagal memuat.';
          state.errorStatus = err instanceof ApiError ? err.status : 0;
        }
      })
      .finally(() => { if (current) state.loading = false; });
    return () => { current = false; };
  });
  return state;
}
