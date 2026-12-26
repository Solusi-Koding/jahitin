<script lang="ts">
  import { Menu, Store, X } from '@lucide/svelte';
  import config from '../site.config';
  import { link as go } from '../lib/router.svelte';
  import Cta from './Cta.svelte';
  import { resolveHref } from './links';
  import { site } from './state.svelte';
  import { toneStyle } from './theme';
  import type { SiteDoc } from './types';

  let { doc }: { doc: SiteDoc } = $props();
  const h = $derived(doc.header);
  const items = $derived(doc.blocks.filter((b) => b.nav && !b.hidden));
  const name = $derived(h.brand || site.company?.business_name || '');
  const notice = $derived(resolveHref(h.noticeHref));
  const Brand = $derived(config.brandIcon ?? Store);
  const Action = $derived(config.headerAction);
  let open = $state(false);
</script>

{#snippet nav(cls: string)}
  {#each items as b (b.id)}<a href={`#${b.id}`} class={cls} onclick={() => (open = false)}>{b.nav}</a>{/each}
{/snippet}

{#if h.notice}
  <div class="site-tone px-5 py-2.5 text-center text-sm font-semibold" style={toneStyle(doc.theme, h.tone === 'brand' ? 'dark' : 'brand')}>
    {#if notice}<a class="underline underline-offset-4" href={notice}>{h.notice}</a>{:else}{h.notice}{/if}
  </div>
{/if}
<header class="site-tone sticky top-0 z-40 border-b border-site-line" style={toneStyle(doc.theme, h.tone)}>
  <div class={['mx-auto flex max-w-[var(--site-wrap,74rem)] items-center gap-3 px-[clamp(1.25rem,4vw,2.25rem)] py-2.5', h.layout === 'tengah' && 'lg:grid lg:grid-cols-[1fr_auto_1fr]']}>
    <a href="/" onclick={(e) => { if (site.edit) return; go(e, '/'); }} class={['flex min-h-11 min-w-0 items-center gap-2.5', h.layout === 'tengah' ? 'lg:order-2' : '']}>
      {#if h.logo}
        <img src={h.logo} alt={name} class="h-10 max-w-44 object-contain" />
      {:else}
        <span class="grid size-9 shrink-0 place-items-center rounded-[min(var(--s-radius-btn),0.7rem)] bg-site-btn text-site-on"><Brand class="size-4.5" strokeWidth={2.2} aria-hidden="true" /></span>
        <span class="truncate text-lg font-bold [font-family:var(--s-display)]">{name}</span>
      {/if}
    </a>
    <nav class={['hidden items-center gap-5 text-[0.95rem] font-medium text-site-muted lg:flex', h.layout === 'tengah' ? 'lg:order-1' : 'ml-auto']} aria-label="Navigasi utama">
      {@render nav('inline-flex min-h-11 min-w-11 items-center justify-center hover:text-site-ink')}
    </nav>
    <div class={['ml-auto flex shrink-0 items-center gap-1.5', h.layout === 'tengah' ? 'lg:order-3' : 'lg:ml-3']}>
      {#if h.staff}<a href="/admin" onclick={(e) => go(e, '/admin')} class="hidden min-h-11 items-center px-2 text-[0.95rem] font-medium text-site-muted hover:text-site-ink sm:inline-flex">{config.staffLabel ?? 'Masuk'}</a>{/if}
      {#if Action}<Action cta={h.cta} />{:else}<Cta link={h.cta} class="min-h-11! px-4! py-2! text-[0.92rem]!" />{/if}
      {#if items.length || h.staff}
        <button type="button" class={['grid size-11 cursor-pointer place-items-center lg:hidden', !items.length && 'sm:hidden']} aria-label={open ? 'Tutup menu' : 'Buka menu'} aria-expanded={open} onclick={() => (open = !open)}>{#if open}<X class="size-5.5" />{:else}<Menu class="size-5.5" />{/if}</button>
      {/if}
    </div>
  </div>
  {#if open}
    <nav class="grid border-t border-site-line px-5 py-2 lg:hidden" aria-label="Menu">
      {@render nav('flex min-h-12 items-center border-b border-site-line text-lg font-semibold last:border-0')}
      {#if h.staff}<a href="/admin" onclick={(e) => go(e, '/admin')} class="flex min-h-12 items-center text-site-muted sm:hidden">{config.staffLabel ?? 'Masuk'}</a>{/if}
    </nav>
  {/if}
</header>
