import type { SiteDoc } from './types';

/** Between the editor and its preview frame. Both are this app, so other origins are ignored. */
export type ToFrame =
  | { site: 'doc'; doc: SiteDoc; selected: string }
  | { site: 'scroll'; id: string };
export type BlockAction = 'up' | 'down' | 'copy' | 'hide' | 'remove';
export type ToEditor =
  | { site: 'ready' }
  | { site: 'select'; id: string }
  | { site: 'edit'; id: string; path: string; value: string }
  | { site: 'image'; id: string; path: string }
  | { site: 'action'; id: string; action: BlockAction }
  | { site: 'insert'; index: number }
  | { site: 'key'; key: 'undo' | 'redo' | 'save' };

export const inFrame = () => window.parent !== window && new URLSearchParams(location.search).has('preview');
export const tellEditor = (message: ToEditor) => window.parent.postMessage(message, location.origin);

export function shortcut(e: KeyboardEvent): 'undo' | 'redo' | 'save' | null {
  if (!(e.ctrlKey || e.metaKey)) return null;
  const key = e.key.toLowerCase();
  if (key === 's') return 'save';
  if (key === 'y' || (key === 'z' && e.shiftKey)) return 'redo';
  return key === 'z' ? 'undo' : null;
}
