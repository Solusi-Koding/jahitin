type RGB = [number, number, number];

export const isHex = (value: string) => /^#[0-9a-f]{6}$/i.test(value);

const parse = (hex: string): RGB => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)) as RGB;
const format = (rgb: RGB) => `#${rgb.map((c) => Math.round(c).toString(16).padStart(2, '0')).join('')}`;

export function mix(from: string, to: string, amount: number): string {
  const a = parse(from), b = parse(to);
  return format(a.map((c, i) => c + (b[i] - c) * amount) as RGB);
}

function luminance(hex: string): number {
  const [r, g, b] = parse(hex).map((c) => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const lowest = (color: string, grounds: string[]) => Math.min(...grounds.map((g) => contrast(color, g)));

/** Text color for a filled area. Black is only needed for mid tones where near-black falls just short. */
export function readable(ground: string): string {
  return ['#ffffff', '#161616'].find((c) => contrast(c, ground) >= 4.5) ?? '#000000';
}

/** Moves a color toward black or white until it can be read on every given ground. */
export function ensure(color: string, grounds: string[], ratio = 4.5): string {
  if (lowest(color, grounds) >= ratio) return color;
  const target = lowest('#000000', grounds) > lowest('#ffffff', grounds) ? '#000000' : '#ffffff';
  for (let step = 0.05; step < 1; step += 0.05) {
    const next = mix(color, target, step);
    if (lowest(next, grounds) >= ratio) return next;
  }
  return target;
}
