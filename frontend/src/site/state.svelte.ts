import { api, type Branch, type Company } from '../lib/api';
import { complete, defaultDoc } from './doc';
import { themeStyle } from './theme';
import type { SiteDoc } from './types';

/** What the preview frame inside the editor adds to a normal page view. */
export interface EditActions {
  selected: string;
  edit: (block: string, path: string, value: string) => void;
  pickImage: (block: string, path: string) => void;
}

export const site = $state({
  doc: null as SiteDoc | null,
  company: null as Company | null,
  branches: [] as Branch[],
  /** Set only inside the editor's preview frame. */
  edit: null as EditActions | null,
});

let embedded = document.getElementById('site-data')?.textContent ?? '';

export async function loadSite() {
  if (site.doc) return;
  try {
    const doc = embedded ? JSON.parse(embedded) : (await api.get<{ doc: SiteDoc | null }>('/api/public/site')).doc;
    site.doc = doc ? complete(doc) : defaultDoc();
  } catch {
    site.doc = defaultDoc();
  }
}

export interface ProfilePayload {
  company: Company;
  branches?: Branch[];
  demo?: boolean;
}

let profileRequest: Promise<ProfilePayload> | null = null;

/** Deduplicates /api/public/profile across AppShell and Site on initial load. */
export function loadProfile(): Promise<ProfilePayload> {
  return (profileRequest ??= api.get<ProfilePayload>('/api/public/profile').then((res) => {
    site.company = res.company;
    site.branches = res.branches ?? [];
    return res;
  }).catch((err) => {
    profileRequest = null;
    throw err;
  }));
}

export function refreshProfile(): Promise<ProfilePayload> {
  profileRequest = null;
  return loadProfile();
}

export async function loadBusiness(): Promise<void> {
  await loadProfile();
}

/** After publishing, the copy embedded in index.html is out of date. */
export function setPublished(doc: SiteDoc) {
  embedded = '';
  site.doc = doc;
}

/** Theme variables for public pages outside the builder, such as order tracking. Call loadSite() first. */
export const siteStyle = () => (site.doc ? themeStyle(site.doc.theme) : '');

export const siteTitle = () => site.doc?.seo.title ?? '';
