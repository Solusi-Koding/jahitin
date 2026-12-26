import { waLink } from '../lib/format';
import { site } from './state.svelte';

/**
 * Links are stored as short strings: "#menu", "/cek", "https://...", "tel:", or "wa:Halo...",
 * so a changed WhatsApp number in the settings reaches every button.
 */
export function resolveHref(value: string | undefined): string {
  const href = (value ?? '').trim();
  if (!href) return '';
  if (href.startsWith('wa:')) return site.company?.whatsapp ? waLink(site.company.whatsapp, href.slice(3)) : '';
  if (href === 'tel:') return site.company?.phone || site.company?.whatsapp ? `tel:${(site.company.phone || site.company.whatsapp).replace(/[^\d+]/g, '')}` : '';
  if (/^(#|\/(?!\/)|https?:\/\/|mailto:|tel:)/i.test(href)) return href;
  return /^[a-z0-9-]+(\.[a-z0-9-]+)+(\/|$|\?)/i.test(href) ? `https://${href}` : '';
}

export const isExternal = (href: string) => /^https?:/i.test(href);

export const mapsLink = (query: string) => `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(query)}`;
export const mapsEmbed = (query: string) => `https://maps.google.com/maps?q=${encodeURIComponent(query)}&z=15&output=embed`;

export function youtubeId(url: string): string {
  return url.match(/(?:youtu\.be\/|v=|shorts\/|embed\/|live\/)([\w-]{11})/)?.[1] ?? '';
}
