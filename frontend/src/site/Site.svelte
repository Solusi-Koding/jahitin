<script lang="ts">
  import { onMount } from 'svelte';
  import { notify } from '../lib/toast.svelte';
  import { inFrame, shortcut, tellEditor, type ToFrame } from './messages';
  import SiteView from './SiteView.svelte';
  import { loadBusiness, loadSite, site } from './state.svelte';

  const framed = inFrame();
  // The preview waits for the editor's document instead of flashing the published page.
  if (!framed) loadSite();

  onMount(() => {
    loadBusiness().catch(() => {});
    // The page is rendered after load, so the browser has already given up on #section links.
    if (!framed && location.hash) requestAnimationFrame(() => document.getElementById(location.hash.slice(1))?.scrollIntoView());
    if (!framed) return;

    const receive = (e: MessageEvent<ToFrame>) => {
      if (e.origin !== location.origin || e.source !== window.parent) return;
      if (e.data?.site === 'doc') {
        site.doc = e.data.doc;
        site.edit ??= {
          selected: '',
          edit: (id, path, value) => tellEditor({ site: 'edit', id, path, value }),
          pickImage: (id, path) => tellEditor({ site: 'image', id, path }),
        };
        site.edit.selected = e.data.selected;
      } else if (e.data?.site === 'scroll') {
        document.querySelector(`[data-frame="${CSS.escape(e.data.id)}"]`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      }
    };
    const select = (target: Element) => {
      const id = target.closest('[data-frame]')?.getAttribute('data-frame');
      if (id && !target.closest('.site-tools, .site-add') && id !== site.edit?.selected) tellEditor({ site: 'select', id });
    };
    // Nothing in the preview may leave the page or send a real order.
    const click = (e: MouseEvent) => {
      const target = e.target as Element;
      const link = target.closest('a');
      if (link) {
        e.preventDefault();
        if (!link.getAttribute('href')?.startsWith('#')) e.stopPropagation();
      }
      select(target);
    };
    // A highlighted word is replaced while it gets focus, so its click never fires.
    const focus = (e: FocusEvent) => select(e.target as Element);
    const submit = (e: SubmitEvent) => {
      e.preventDefault();
      e.stopImmediatePropagation();
      notify('Ini hanya pratinjau, tidak ada yang dikirim.');
    };
    const key = (e: KeyboardEvent) => {
      const name = shortcut(e);
      if (!name) return;
      e.preventDefault();
      tellEditor({ site: 'key', key: name });
    };
    window.addEventListener('message', receive);
    window.addEventListener('click', click, true);
    window.addEventListener('focusin', focus);
    window.addEventListener('submit', submit, true);
    window.addEventListener('keydown', key, true);
    tellEditor({ site: 'ready' });
    return () => {
      window.removeEventListener('message', receive);
      window.removeEventListener('click', click, true);
      window.removeEventListener('focusin', focus);
      window.removeEventListener('submit', submit, true);
      window.removeEventListener('keydown', key, true);
    };
  });
</script>

{#if site.doc}<SiteView doc={site.doc} />{/if}
