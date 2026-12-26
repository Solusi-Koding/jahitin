const rupiah = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export const formatIDR = (amount: number | null | undefined) => rupiah.format(Number(amount ?? 0));

/** Today in WIB as YYYY-MM-DD, whatever the device's time zone. */
export const today = () => new Date().toLocaleDateString('en-CA', { timeZone: 'Asia/Jakarta' });
export const monthStart = () => `${today().slice(0, 8)}01`;
export function prevMonth(): string {
  const [y, m] = today().split('-').map(Number);
  return m === 1 ? `${y - 1}-12` : `${y}-${String(m - 1).padStart(2, '0')}`;
}

export function formatDate(value: string | null | undefined, options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short', year: 'numeric' }): string {
  if (!value) return '-';
  const date = new Date(value.length === 10 ? `${value}T00:00:00+07:00` : value);
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString('id-ID', { timeZone: 'Asia/Jakarta', ...options });
}

/** Normalizes an Indonesian phone number to the 62 form that wa.me needs. */
export function waNumber(phone: string): string {
  const digits = phone.replace(/\D/g, '');
  if (digits.startsWith('62')) return digits;
  return digits.startsWith('0') ? `62${digits.slice(1)}` : `62${digits}`;
}

export const waLink = (phone: string, text: string) => `https://wa.me/${waNumber(phone)}?text=${encodeURIComponent(text)}`;
