import { api, ApiError } from '../../lib/api';
import { notify, notifyError } from '../../lib/toast.svelte';
import { complete, defaultDoc, newId, setPath } from '../doc';
import type { BlockAction } from '../messages';
import { required, single } from '../registry';
import { setPublished } from '../state.svelte';
import type { Block, Preset, SiteDoc, Tone } from '../types';
import { fillProps, freshProps, infoOf } from './catalog';

export interface Version { id: number; user_name: string; created_at: string }
interface Loaded { draft: SiteDoc | null; published: SiteDoc | null; revision: number; published_at: string | null; versions: Version[] }

export type Panel = 'bagian' | 'tampilan' | 'halaman';
export type Status = 'saved' | 'dirty' | 'saving' | 'error' | 'conflict';

const HISTORY = 80;

class Editor {
  doc = $state<SiteDoc | null>(null);
  /** Block id, "@header", "@footer", or empty. */
  selected = $state('');
  panel = $state<Panel>('bagian');
  /** The panel is a sheet on phones; it stays out of the way until asked for. */
  sheet = $state(false);
  status = $state<Status>('saved');
  error = $state('');
  publishing = $state(false);
  publishedAt = $state<string | null>(null);
  versions = $state<Version[]>([]);
  /** Where a new block goes while the gallery is open; null when closed. */
  insertAt = $state<number | null>(null);
  picking = $state<{ choose: (src: string) => void } | null>(null);
  past = $state.raw<string[]>([]);
  future = $state.raw<string[]>([]);

  private live = $state('');
  private revision = 0;
  private lastKey = '';
  private lastTime = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private saving: Promise<void> | null = null;

  json = $derived(this.doc ? JSON.stringify(this.doc) : '');
  changed = $derived(!!this.doc && this.json !== this.live);

  private ready(doc: SiteDoc | null): SiteDoc {
    const page = doc ? complete(doc) : defaultDoc();
    for (const block of page.blocks) block.props = fillProps(block.type, block.props);
    return page;
  }

  async load() {
    clearTimeout(this.timer);
    this.doc = null;
    this.error = '';
    try {
      const res = await api.get<Loaded>('/api/admin/site');
      this.live = JSON.stringify(this.ready(res.published));
      this.doc = this.ready(res.draft ?? res.published);
      this.revision = res.revision;
      this.publishedAt = res.published_at;
      this.versions = res.versions;
      this.past = [];
      this.future = [];
      this.status = 'saved';
      this.selected = '';
    } catch (err) {
      this.error = err instanceof Error ? err.message : 'Editor gagal dimuat.';
    }
  }

  /** Every edit goes through here. Changes with the same key in quick succession undo as one. */
  change(edit: (doc: SiteDoc) => void, key = '') {
    if (!this.doc) return;
    const now = Date.now();
    if (!key || key !== this.lastKey || now - this.lastTime > 1200) {
      this.past = [...this.past.slice(1 - HISTORY), this.json];
      this.future = [];
    }
    this.lastKey = key;
    this.lastTime = now;
    edit(this.doc);
    this.touch();
  }

  replace(doc: SiteDoc) {
    this.change((current) => Object.assign(current, this.ready($state.snapshot(doc) as SiteDoc)));
    this.selected = '';
  }

  undo = () => this.step('past', 'future');
  redo = () => this.step('future', 'past');

  private step(from: 'past' | 'future', to: 'past' | 'future') {
    const target = this[from].at(-1);
    if (!target) return;
    this[to] = [...this[to], this.json];
    this[from] = this[from].slice(0, -1);
    this.doc = JSON.parse(target);
    this.lastKey = '';
    if (!this.block && !this.selected.startsWith('@')) this.selected = '';
    this.touch();
  }

  private touch() {
    if (this.status === 'conflict') return;
    this.status = 'dirty';
    clearTimeout(this.timer);
    this.timer = setTimeout(() => this.save(), 900);
  }

  async save(): Promise<void> {
    clearTimeout(this.timer);
    if (this.saving) await this.saving;
    if (this.status !== 'dirty' && this.status !== 'error') return;
    this.saving = this.send('PUT').finally(() => (this.saving = null));
    return this.saving;
  }

  private async send(method: 'PUT' | 'POST') {
    const sent = this.json;
    this.status = 'saving';
    try {
      const body = { doc: JSON.parse(sent), revision: this.revision };
      const res = method === 'PUT' ? await api.put<{ revision: number }>('/api/admin/site/draft', body) : await api.post<{ revision: number }>('/api/admin/site/publish', body);
      this.revision = res.revision;
      if (method === 'POST') {
        this.live = sent;
        setPublished(JSON.parse(sent));
      }
      this.status = 'saved';
      if (this.json !== sent) this.touch();
    } catch (err) {
      this.status = err instanceof ApiError && err.status === 409 ? 'conflict' : 'error';
      if (method === 'POST' || this.status === 'error') notifyError(err);
      if (method === 'POST') throw err;
    }
  }

  async publish(): Promise<boolean> {
    clearTimeout(this.timer);
    this.publishing = true;
    try {
      if (this.saving) await this.saving;
      if (this.status === 'conflict') return false;
      await this.send('POST');
      const res = await api.get<Loaded>('/api/admin/site');
      this.publishedAt = res.published_at;
      this.versions = res.versions;
      return true;
    } catch {
      return false;
    } finally {
      this.publishing = false;
    }
  }

  async restore(version: Version) {
    try {
      this.replace((await api.get<{ doc: SiteDoc }>(`/api/admin/site/versions/${version.id}`)).doc);
      notify('Versi lama dimuat sebagai draf. Terbitkan bila sudah cocok.');
    } catch (err) {
      notifyError(err);
    }
  }

  discard() {
    this.replace(JSON.parse(this.live));
    notify('Draf dikembalikan ke halaman yang sedang tayang.');
  }

  get block(): Block | undefined {
    return this.doc?.blocks.find((b) => b.id === this.selected);
  }

  select(id: string) {
    this.selected = id;
    this.panel = id.startsWith('@') ? 'halaman' : 'bagian';
  }

  setProp(id: string, path: string, value: unknown) {
    this.change((doc) => {
      const block = doc.blocks.find((b) => b.id === id);
      if (block) setPath(block.props, path, value);
    }, `${id}.${path}`);
  }

  canAdd = (type: string) => !single(type) || !this.doc?.blocks.some((b) => b.type === type);

  add(type: string, preset?: Preset) {
    const info = infoOf(type);
    if (!this.doc || !info || !this.canAdd(type)) return;
    const at = this.insertAt ?? this.doc.blocks.length;
    const id = newId(type, this.doc.blocks.map((b) => b.id));
    const block: Block = {
      id, type, variant: preset?.variant ?? info.variants[0]?.[0] ?? '', tone: preset?.tone ?? ('light' as Tone), space: preset?.space ?? 'normal',
      nav: preset?.nav ?? '', hidden: false, props: freshProps(type, preset?.props),
    };
    this.change((doc) => doc.blocks.splice(at, 0, block));
    this.insertAt = null;
    this.select(id);
  }

  move(id: string, to: number) {
    const from = this.doc?.blocks.findIndex((b) => b.id === id) ?? -1;
    if (!this.doc || from < 0 || to < 0 || to >= this.doc.blocks.length || to === from) return;
    this.change((doc) => doc.blocks.splice(to, 0, ...doc.blocks.splice(from, 1)));
  }

  act(id: string, action: BlockAction) {
    const at = this.doc?.blocks.findIndex((b) => b.id === id) ?? -1;
    if (!this.doc || at < 0) return;
    const type = this.doc.blocks[at].type;
    if (action === 'up') this.move(id, at - 1);
    if (action === 'down') this.move(id, at + 1);
    if (action === 'copy' && this.canAdd(type)) {
      const copy = $state.snapshot(this.doc.blocks[at]) as Block;
      copy.id = newId(type, this.doc.blocks.map((b) => b.id));
      copy.nav = '';
      this.change((doc) => doc.blocks.splice(at + 1, 0, copy));
      this.selected = copy.id;
    }
    if (required(type)) return;
    if (action === 'hide') this.change((doc) => (doc.blocks[at].hidden = !doc.blocks[at].hidden));
    if (action === 'remove') {
      if (this.doc.blocks.length === 1) return notify('Halaman butuh minimal satu bagian.', true);
      this.change((doc) => doc.blocks.splice(at, 1));
      this.selected = '';
      notify('Bagian dihapus. Tekan Urungkan untuk mengembalikan.');
    }
  }
}

export const editor = new Editor();
