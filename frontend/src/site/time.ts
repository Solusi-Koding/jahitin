const day = 86_400_000;

/** Time left until the end of a WIB date, or null without one. */
export function promoLeft(until: string | undefined, now = Date.now()) {
  if (!until) return null;
  const left = Date.parse(`${until}T23:59:59+07:00`) - now;
  if (Number.isNaN(left)) return null;
  return { over: left <= 0, days: Math.floor(left / day), hours: Math.floor((left % day) / 3_600_000), minutes: Math.floor((left % 3_600_000) / 60_000) };
}

export interface OpenDay { day: string; open: string; close: string; closed: boolean }

/** Days run Monday to Sunday. Closing before opening means past midnight. */
export function openNow(days: OpenDay[], now = new Date()): { index: number; open: boolean } {
  const wib = new Date(now.getTime() + 7 * 3_600_000);
  const index = (wib.getUTCDay() + 6) % 7;
  const time = wib.toISOString().slice(11, 16);
  const within = (d: OpenDay | undefined, late: boolean) => {
    if (!d || d.closed || !d.open || !d.close) return false;
    if (d.close > d.open) return !late && time >= d.open && time < d.close;
    return late ? time < d.close : time >= d.open;
  };
  return { index, open: within(days[index], false) || within(days[(index + 6) % 7], true) };
}
