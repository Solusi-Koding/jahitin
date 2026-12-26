import type { Component } from 'svelte';

export type Tone = 'light' | 'soft' | 'brand' | 'second' | 'dark';
export type Space = 'rapat' | 'normal' | 'lega';
export type Props = Record<string, any>;

export interface Link { label: string; href: string }

export interface Block {
  id: string;
  type: string;
  variant: string;
  tone: Tone;
  space: Space;
  /** Label in the header menu; empty keeps the block out of it. */
  nav: string;
  hidden: boolean;
  props: Props;
}

export interface Theme {
  palette: string;
  /** Overrides the palette's main color; empty follows the palette. */
  primary: string;
  fonts: string;
  corner: 'tegas' | 'halus' | 'bulat';
  button: 'penuh' | 'tebal' | 'garis';
  scale: 'kecil' | 'sedang' | 'besar';
  emphasis: 'warna' | 'miring' | 'stabilo' | 'garis';
  motion: boolean;
}

export interface SiteDoc {
  v: 1;
  theme: Theme;
  seo: { title: string; description: string; image: string };
  header: { tone: Tone; layout: 'kiri' | 'tengah'; brand: string; logo: string; cta: Link; notice: string; noticeHref: string; staff: boolean };
  footer: { tone: Tone; layout: 'ringkas' | 'lengkap'; text: string; links: Link[] };
  whatsapp: boolean;
  blocks: Block[];
}

export interface Palette {
  id: string; name: string;
  bg: string; surface: string; soft: string; ink: string; muted: string; line: string;
  primary: string; secondary: string; dark: string;
}

export interface FontPair { id: string; name: string; display: string; body: string; weight?: number }

interface FieldBase { key: string; label: string; hint?: string; placeholder?: string; /** Variants that use this field; all when omitted. */ only?: string[] }
export type Field = FieldBase & (
  | { type: 'text' | 'textarea' | 'image' | 'href' | 'link' | 'icon' | 'toggle' | 'date' | 'time' }
  | { type: 'choice'; options: [string, string][] }
  | { type: 'list'; item: Field[]; noun: string; title: string; blank: Props; max?: number; fixed?: boolean }
);

export interface Preset { name: string; variant?: string; tone?: Tone; space?: Space; nav?: string; props?: Props }

/** What the editor needs to know about a block. */
export interface BlockInfo {
  type: string;
  name: string;
  about: string;
  group: string;
  icon: Component<any>;
  variants: [string, string][];
  fields: Field[];
  blank: Props;
  presets?: Preset[];
  nav?: string;
}

/** A block that belongs to one app. It draws its own section and may use the app's data. */
export interface AppBlock extends BlockInfo {
  component: Component<{ block: Block }>;
  /** Must stay visible; list the same type in backend/routes/site.go. */
  required?: boolean;
  /** Placed in ready-made templates next to the required blocks. */
  featured?: boolean;
  /** Only one per page, for blocks that share state such as a cart. */
  single?: boolean;
}

export type BlockSeed = Partial<Omit<Block, 'props'>> & { type: string; props?: Props };
export type TemplateDoc = Partial<Omit<SiteDoc, 'blocks' | 'theme' | 'header' | 'footer' | 'seo'>> & {
  theme?: Partial<Theme>; header?: Partial<SiteDoc['header']>; footer?: Partial<SiteDoc['footer']>; seo?: Partial<SiteDoc['seo']>;
  blocks: BlockSeed[];
};
export interface Template { id: string; name: string; about: string; doc: TemplateDoc }

export interface SiteConfig {
  /** Class on the page wrapper, for app CSS that maps its own variables to the theme. */
  rootClass?: string;
  palettes?: Palette[];
  fonts?: FontPair[];
  /** The page visitors see until the owner publishes one. */
  template: Template;
  templates?: Template[];
  blocks?: AppBlock[];
  /** Other public pages a button can open. */
  pages?: { href: string; name: string }[];
  /** Things a button can do in this app, such as opening its order form. Start each href with "#aksi:". */
  actions?: { href: string; name: string; run: () => void }[];
  /** Pictures shipped with the app, offered in the picture library. */
  photos?: { src: string; name: string }[];
  /** Always present on the public page: dialogs, sticky bars. */
  overlay?: Component;
  /** Replaces the header button, for example with a cart. */
  headerAction?: Component<{ cta: Link }>;
  brandIcon?: Component<any>;
  staffLabel?: string;
}
