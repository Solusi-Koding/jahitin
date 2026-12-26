<script lang="ts">
  import config from '../site.config';
  import { waLink } from '../lib/format';
  import { link as go } from '../lib/router.svelte';
  import { isExternal, resolveHref } from './links';
  import { site } from './state.svelte';
  import { toneStyle } from './theme';
  import type { SiteDoc } from './types';

  let { doc }: { doc: SiteDoc } = $props();
  const f = $derived(doc.footer);
  const c = $derived(site.company);
  const name = $derived(doc.header.brand || c?.business_name || '');
  const text = $derived(f.text || c?.tagline || '');
  const links = $derived([
    // The compact footer has room for the owner's own links or the sections, not both.
    ...(f.layout === 'lengkap' || !f.links.length ? doc.blocks.filter((b) => b.nav && !b.hidden).map((b) => ({ label: b.nav, href: `#${b.id}` })) : []),
    ...f.links.map((l) => ({ label: l.label, href: resolveHref(l.href) })).filter((l) => l.label && l.href),
    ...(doc.header.staff ? [{ label: config.staffLabel ?? 'Masuk', href: '/admin' }] : []),
  ]);
</script>

{#snippet list(cls: string)}
  {#each links as l, i (i)}
    <a href={l.href} class={cls} target={isExternal(l.href) ? '_blank' : undefined} rel={isExternal(l.href) ? 'noopener' : undefined} onclick={(e) => l.href.startsWith('/') && go(e, l.href)}>{l.label}</a>
  {/each}
{/snippet}

<footer class="site-tone border-t border-site-line" style={toneStyle(doc.theme, f.tone)}>
  {#if f.layout === 'lengkap'}
    <div class="mx-auto grid max-w-[var(--site-wrap,74rem)] gap-10 px-[clamp(1.25rem,4vw,2.25rem)] py-14 md:grid-cols-[1.5fr_1fr_1fr]">
      <div class="grid max-w-sm content-start gap-3"><strong class="text-2xl [font-family:var(--s-display)]">{name}</strong><p class="whitespace-pre-line text-site-muted">{text}</p></div>
      <nav class="grid content-start justify-items-start" aria-label="Tautan">{@render list('inline-flex min-h-11 items-center text-site-muted hover:text-site-ink')}</nav>
      <address class="grid content-start gap-2 not-italic text-site-muted">
        {#if c?.address}<p>{[c.address, c.city].filter(Boolean).join(', ')}</p>{/if}
        {#if c?.whatsapp}<a class="inline-flex min-h-11 items-center font-semibold text-site-ink underline underline-offset-4" href={waLink(c.whatsapp, `Halo ${name}`)} target="_blank" rel="noopener">WhatsApp {c.whatsapp}</a>{/if}
        {#if c?.email}<a class="inline-flex min-h-11 items-center hover:text-site-ink" href={`mailto:${c.email}`}>{c.email}</a>{/if}
      </address>
    </div>
  {:else}
    <div class="mx-auto flex max-w-[var(--site-wrap,74rem)] flex-wrap items-center justify-between gap-x-8 gap-y-3 px-[clamp(1.25rem,4vw,2.25rem)] py-7 text-[0.95rem]">
      <p class="text-site-muted"><strong class="text-site-ink">{name}</strong>{text ? ` · ${text}` : ''}</p>
      <nav class="flex flex-wrap gap-x-5" aria-label="Tautan">{@render list('inline-flex min-h-11 items-center text-site-muted hover:text-site-ink')}</nav>
    </div>
  {/if}
</footer>
