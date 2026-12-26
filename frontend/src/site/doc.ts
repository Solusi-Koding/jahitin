import config from '../site.config';
import type { Block, BlockSeed, SiteDoc, TemplateDoc, Theme } from './types';

export const defaultTheme: Theme = {
  palette: 'bata', primary: '', fonts: 'fraunces', corner: 'halus', button: 'penuh', scale: 'sedang', emphasis: 'warna', motion: true,
};

export function newId(type: string, taken: string[]): string {
  const base = type.split('.').pop()!.replace(/[^a-z0-9-]/g, '') || 'bagian';
  let id = base;
  for (let n = 2; taken.includes(id); n++) id = `${base}-${n}`;
  return id;
}

/** Fills whatever an older or hand-written document leaves out, so blocks can rely on every key. */
export function complete(doc: TemplateDoc | SiteDoc): SiteDoc {
  const taken: string[] = [];
  const blocks = (doc.blocks ?? []).map((seed: BlockSeed | Block): Block => {
    const id = seed.id && !taken.includes(seed.id) ? seed.id : newId(seed.type, taken);
    taken.push(id);
    return {
      id, type: seed.type, variant: seed.variant ?? '', tone: seed.tone ?? 'light', space: seed.space ?? 'normal',
      nav: seed.nav ?? '', hidden: seed.hidden ?? false, props: { ...structuredClone(config.blocks?.find((b) => b.type === seed.type)?.blank), ...seed.props },
    };
  });
  return {
    v: 1,
    theme: { ...defaultTheme, ...config.template.doc.theme, ...doc.theme },
    seo: { title: '', description: '', image: '', ...doc.seo },
    header: { tone: 'light', layout: 'kiri', brand: '', logo: '', cta: { label: '', href: '' }, notice: '', noticeHref: '', staff: true, ...doc.header },
    footer: { tone: 'dark', layout: 'ringkas', text: '', links: [], ...doc.footer },
    whatsapp: doc.whatsapp ?? false,
    blocks,
  };
}

export const defaultDoc = () => complete(structuredClone(config.template.doc));

/** Reads "items.2.title" style paths from block props. */
export function getPath(target: any, path: string): any {
  return path.split('.').reduce((value, key) => value?.[key], target);
}

export function setPath(target: any, path: string, value: unknown) {
  const keys = path.split('.');
  const last = keys.pop()!;
  const parent = keys.reduce((node, key) => (node[key] ??= {}), target);
  parent[last] = value;
}
