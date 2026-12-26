import config from '../site.config';
import { contrast, ensure, isHex, mix, readable } from './color';
import type { FontPair, Palette, Theme, Tone } from './types';

export const corePalettes: Palette[] = [
  { id: 'bata', name: 'Bata & Pandan', bg: '#fdfaf4', surface: '#ffffff', soft: '#f5eee2', ink: '#2b1c12', muted: '#6c594b', line: '#e5dccd', primary: '#c2411c', secondary: '#2c5d3d', dark: '#2b1c12' },
  { id: 'samudra', name: 'Biru Samudra', bg: '#f5f8fc', surface: '#ffffff', soft: '#e8eff8', ink: '#0f1c2e', muted: '#50607a', line: '#d6e0ed', primary: '#1d5fd1', secondary: '#0f6b66', dark: '#0d1b2e' },
  { id: 'hutan', name: 'Hijau Hutan', bg: '#f8faf5', surface: '#ffffff', soft: '#e9f0e2', ink: '#17231a', muted: '#53624f', line: '#d8e2cf', primary: '#2f6b3a', secondary: '#9a5b13', dark: '#14261a' },
  { id: 'mawar', name: 'Mawar', bg: '#fff8f8', surface: '#ffffff', soft: '#fdeaec', ink: '#331820', muted: '#7a5660', line: '#f2d5da', primary: '#c22f52', secondary: '#7b3f61', dark: '#35141f' },
  { id: 'kunyit', name: 'Kunyit', bg: '#fffdf5', surface: '#ffffff', soft: '#fdf3d3', ink: '#2a2210', muted: '#6b5f42', line: '#eee0b8', primary: '#f2b51d', secondary: '#b3401f', dark: '#2a2210' },
  { id: 'arang', name: 'Hitam Putih', bg: '#ffffff', surface: '#ffffff', soft: '#f2f2f0', ink: '#141414', muted: '#5b5b58', line: '#dededa', primary: '#141414', secondary: '#5b5b58', dark: '#141414' },
  { id: 'tomat', name: 'Merah Cabai', bg: '#fffaf7', surface: '#ffffff', soft: '#ffeee5', ink: '#2c120c', muted: '#75544a', line: '#f3d9cd', primary: '#d4261c', secondary: '#1f5b48', dark: '#2c0f0a' },
  { id: 'terong', name: 'Ungu Terong', bg: '#fbf9fd', surface: '#ffffff', soft: '#f0eaf7', ink: '#22172f', muted: '#625570', line: '#e0d6ea', primary: '#6b3fa0', secondary: '#b4405f', dark: '#22142f' },
  { id: 'tosca', name: 'Tosca Segar', bg: '#f5fbfa', surface: '#ffffff', soft: '#dff2ef', ink: '#10282a', muted: '#4b6466', line: '#c9e3e0', primary: '#0c7c78', secondary: '#d1562c', dark: '#0d2b2d' },
  { id: 'kopi', name: 'Kopi Susu', bg: '#faf6f1', surface: '#fffdfa', soft: '#eee3d6', ink: '#2d2019', muted: '#6b594c', line: '#ddcdbc', primary: '#7a4a2b', secondary: '#4d5f3a', dark: '#2a1c14' },
  { id: 'langit', name: 'Langit Cerah', bg: '#f6fbff', surface: '#ffffff', soft: '#dff0fd', ink: '#10273a', muted: '#4d6578', line: '#cbe2f3', primary: '#0b74b8', secondary: '#c9471b', dark: '#0c2436' },
  { id: 'neon', name: 'Malam Limau', bg: '#121511', surface: '#1b201a', soft: '#20271e', ink: '#f3f7ee', muted: '#a9b5a1', line: '#333d30', primary: '#b7e34b', secondary: '#4bc6a0', dark: '#080a07' },
  { id: 'emas', name: 'Malam Emas', bg: '#15120e', surface: '#1f1a14', soft: '#262018', ink: '#f8f2e6', muted: '#b9ad98', line: '#3b3327', primary: '#dcae5a', secondary: '#c4703f', dark: '#0b0906' },
  { id: 'laut-malam', name: 'Malam Biru', bg: '#0e1524', surface: '#162036', soft: '#1a2640', ink: '#eff4fd', muted: '#a3b1cb', line: '#2b3a59', primary: '#6ea2ff', secondary: '#48c3b4', dark: '#070c17' },
];

export const coreFonts: FontPair[] = [
  { id: 'jakarta', name: 'Rapi', display: '"Plus Jakarta Sans Variable"', body: '"Plus Jakarta Sans Variable"', weight: 750 },
  { id: 'fraunces', name: 'Hangat', display: '"Fraunces Variable"', body: '"Figtree Variable"', weight: 600 },
  { id: 'instrument', name: 'Butik', display: '"Instrument Serif"', body: '"Plus Jakarta Sans Variable"', weight: 400 },
  { id: 'grotesk', name: 'Teknis', display: '"Space Grotesk Variable"', body: '"DM Sans Variable"', weight: 700 },
  { id: 'bricolage', name: 'Berkarakter', display: '"Bricolage Grotesque Variable"', body: '"Figtree Variable"', weight: 750 },
  { id: 'playfair', name: 'Elegan', display: '"Playfair Display Variable"', body: '"DM Sans Variable"', weight: 600 },
  { id: 'baloo', name: 'Ceria', display: '"Baloo 2 Variable"', body: '"Nunito Variable"', weight: 700 },
  { id: 'oswald', name: 'Tegas', display: '"Oswald Variable"', body: '"DM Sans Variable"', weight: 600 },
  { id: 'lora', name: 'Klasik', display: '"Lora Variable"', body: '"Lora Variable"', weight: 600 },
  { id: 'nunito', name: 'Ramah', display: '"Nunito Variable"', body: '"Nunito Variable"', weight: 800 },
];

export interface Style { id: string; name: string; theme: Partial<Theme> }
export const styles: Style[] = [
  { id: 'rumahan', name: 'Rumahan', theme: { palette: 'bata', fonts: 'fraunces', corner: 'bulat', button: 'penuh', emphasis: 'miring' } },
  { id: 'modern', name: 'Modern', theme: { palette: 'samudra', fonts: 'jakarta', corner: 'halus', button: 'penuh', emphasis: 'warna' } },
  { id: 'butik', name: 'Butik', theme: { palette: 'arang', fonts: 'instrument', corner: 'tegas', button: 'garis', emphasis: 'miring' } },
  { id: 'warung', name: 'Warung Seru', theme: { palette: 'kunyit', fonts: 'baloo', corner: 'bulat', button: 'tebal', emphasis: 'stabilo' } },
  { id: 'kafe', name: 'Kafe', theme: { palette: 'kopi', fonts: 'playfair', corner: 'halus', button: 'penuh', emphasis: 'miring' } },
  { id: 'segar', name: 'Segar', theme: { palette: 'tosca', fonts: 'bricolage', corner: 'bulat', button: 'penuh', emphasis: 'garis' } },
  { id: 'cantik', name: 'Cantik', theme: { palette: 'mawar', fonts: 'lora', corner: 'bulat', button: 'penuh', emphasis: 'miring' } },
  { id: 'bengkel', name: 'Bengkel', theme: { palette: 'laut-malam', fonts: 'grotesk', corner: 'halus', button: 'penuh', emphasis: 'warna' } },
  { id: 'pedas', name: 'Pedas', theme: { palette: 'tomat', fonts: 'oswald', corner: 'tegas', button: 'tebal', emphasis: 'stabilo' } },
  { id: 'alami', name: 'Alami', theme: { palette: 'hutan', fonts: 'fraunces', corner: 'halus', button: 'garis', emphasis: 'garis' } },
  { id: 'malam', name: 'Malam Mewah', theme: { palette: 'emas', fonts: 'playfair', corner: 'tegas', button: 'garis', emphasis: 'miring' } },
  { id: 'anak', name: 'Dunia Anak', theme: { palette: 'langit', fonts: 'nunito', corner: 'bulat', button: 'tebal', emphasis: 'stabilo' } },
];

export const palettes = () => [...(config.palettes ?? []), ...corePalettes];
export const fontPairs = () => [...(config.fonts ?? []), ...coreFonts];

export function paletteOf(theme: Theme): Palette {
  const all = palettes();
  const base = all.find((p) => p.id === theme.palette) ?? all[0];
  return isHex(theme.primary) ? { ...base, primary: theme.primary } : base;
}

export function toneVars(p: Palette, tone: Tone): Record<string, string> {
  const dress = (bg: string, card: string, ink: string, muted: string, line: string) => {
    const filled = contrast(p.primary, bg) >= 1.7 && contrast(p.primary, card) >= 1.35;
    const button = filled ? p.primary : ink;
    const tint = mix(card, line, 0.3);
    const accentSoft = mix(card, p.primary, 0.11);
    const secondSoft = mix(card, p.secondary, 0.11);
    return {
      bg, card, ink, line, tint,
      muted: ensure(muted, [bg, card, tint]),
      accent: ensure(p.primary, [bg, card, tint, accentSoft]),
      'accent-soft': accentSoft,
      second: ensure(p.secondary, [bg, card, tint, secondSoft]),
      'second-soft': secondSoft,
      btn: button,
      on: readable(button),
      pic: p.primary,
    };
  };
  const solid = (ground: string) => {
    const ink = readable(ground);
    // The card moves away from the text color, so text on it is never harder to read than on the ground.
    const card = mix(ground, ink === '#ffffff' ? '#000000' : '#ffffff', 0.16);
    const muted = ensure(mix(ink, ground, 0.18), [ground, card]);
    return { bg: ground, card, tint: card, ink, muted, line: mix(ground, ink, 0.28), accent: ink, 'accent-soft': card, second: ink, 'second-soft': card, btn: ink, on: ensure(ground, [ink]), pic: ink };
  };
  switch (tone) {
    case 'soft': return dress(p.soft, p.surface, p.ink, p.muted, mix(p.line, p.ink, 0.06));
    case 'brand': return solid(p.primary);
    case 'second': return solid(p.secondary);
    case 'dark': return dress(p.dark, mix(p.dark, '#ffffff', 0.08), '#ffffff', mix('#ffffff', p.dark, 0.28), mix(p.dark, '#ffffff', 0.2));
    default: return dress(p.bg, p.surface, p.ink, p.muted, p.line);
  }
}

const css = (vars: Record<string, string | number>) => Object.entries(vars).map(([k, v]) => `${k}:${v}`).join(';');

export function toneStyle(theme: Theme, tone: Tone): string {
  const vars = toneVars(paletteOf(theme), tone);
  const scheme = readable(vars.bg) === '#ffffff' ? 'dark' : 'light';
  return css({ 'color-scheme': scheme, ...Object.fromEntries(Object.entries(vars).map(([k, v]) => [`--t-${k}`, v])) });
}

const corners = { tegas: ['0px', '0px'], halus: ['14px', '10px'], bulat: ['26px', '999px'] };
const scales = { kecil: 0.86, sedang: 1, besar: 1.16 };

/** Variables for the page wrapper. The --color-* names retheme shared components such as Modal. */
export function themeStyle(theme: Theme): string {
  const p = paletteOf(theme);
  const fonts = fontPairs();
  const font = fonts.find((f) => f.id === theme.fonts) ?? fonts[0];
  const [card, button] = corners[theme.corner] ?? corners.halus;
  const grounds = [p.bg, p.surface, p.soft];
  const primarySoft = mix(p.surface, p.primary, 0.11);
  const secondarySoft = mix(p.surface, p.secondary, 0.11);
  const accent = ensure(p.primary, [...grounds, primarySoft]);
  const muted = ensure(p.muted, grounds);
  return css({
    'color-scheme': 'var(--s-scheme)', '--s-scheme': readable(p.bg) === '#ffffff' ? 'dark' : 'light',
    '--s-bg': p.bg, '--s-surface': p.surface, '--s-soft': p.soft, '--s-ink': p.ink, '--s-muted': muted, '--s-line': p.line,
    '--s-line-strong': mix(p.line, p.ink, 0.16), '--s-primary': p.primary, '--s-on-primary': readable(p.primary),
    '--s-primary-hover': mix(p.primary, readable(p.primary) === '#ffffff' ? '#000000' : '#ffffff', 0.16),
    '--s-primary-soft': primarySoft, '--s-accent': accent,
    '--s-secondary': p.secondary, '--s-on-secondary': readable(p.secondary), '--s-secondary-soft': secondarySoft,
    '--s-secondary-text': ensure(p.secondary, [...grounds, secondarySoft]),
    '--s-dark': p.dark, '--s-dark-2': mix(p.dark, '#ffffff', 0.07), '--s-dark-line': mix(p.dark, '#ffffff', 0.18),
    '--s-display': `${font.display}, ui-sans-serif, system-ui, sans-serif`, '--s-body': `${font.body}, ui-sans-serif, system-ui, sans-serif`,
    '--s-weight': font.weight ?? 700, '--s-scale': scales[theme.scale] ?? 1, '--s-radius': card, '--s-radius-btn': button,
    '--color-canvas': p.bg, '--color-surface': p.surface, '--color-line': p.line, '--color-ink': p.ink, '--color-muted': muted,
    '--color-accent': p.primary, '--color-on-accent': readable(p.primary),
    '--font-sans': 'var(--s-body)', '--font-display': 'var(--s-display)',
  });
}
