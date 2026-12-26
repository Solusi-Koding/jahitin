import { tick } from 'svelte';

function normalizePath(p: string): string {
  if (!p) return '/';
  const cleaned = p.replace(/\/+$/, '');
  return cleaned === '' ? '/' : cleaned;
}

const inAdmin = (path: string) => path === '/admin' || path.startsWith('/admin/');
const first = normalizePath(window.location.pathname);

export const router = $state({
  path: first,
  search: window.location.search,
  /** On the way into the admin side: what was on screen stays there until `arrive`. */
  entering: inAdmin(first),
  /** Entering without the landing page on screen, so there is nothing to keep showing. */
  cold: inAdmin(first),
});

function go(path: string, search: string) {
  if (!inAdmin(path)) router.entering = router.cold = false;
  else if (!inAdmin(router.path)) {
    router.cold = router.path !== '/';
    router.entering = true;
  }
  router.path = path;
  router.search = search;
}

/** Call once the page behind the current admin address can be drawn at once. */
export async function arrive() {
  if (!router.entering) return;
  const show = async () => {
    router.entering = router.cold = false;
    await tick();
    window.scrollTo({ top: 0, behavior: 'instant' });
  };
  if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) return show();
  await document.startViewTransition(show).updateCallbackDone;
}

window.addEventListener('popstate', () => {
  go(normalizePath(window.location.pathname), window.location.search);
});

export function navigate(to: string, replace = false) {
  const url = new URL(to, window.location.origin);
  const nextPath = normalizePath(url.pathname);
  if (replace) {
    window.history.replaceState({}, '', url.pathname + url.search);
  } else {
    window.history.pushState({}, '', url.pathname + url.search);
  }
  go(nextPath, url.search);
  if (!router.entering) window.scrollTo({ top: 0, behavior: 'instant' });
}

export function link(e: MouseEvent, to: string) {
  if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
  e.preventDefault();
  navigate(to);
}
