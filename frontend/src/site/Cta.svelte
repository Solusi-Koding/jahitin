<script lang="ts">
  import { getContext } from 'svelte';
  import { MessageCircle } from '@lucide/svelte';
  import { link as go } from '../lib/router.svelte';
  import { isExternal, resolveHref } from './links';
  import { site } from './state.svelte';
  import Txt from './Txt.svelte';
  import type { Link } from './types';

  let { link, path = '', ghost = false, class: cls = '' }: { link?: Link; path?: string; ghost?: boolean; class?: string } = $props();

  const still = getContext<boolean>('site-still') ?? false;
  const href = $derived(resolveHref(link?.href));
  // Without a target the button would do nothing, so visitors never see it; the owner does.
  const shown = $derived(!!link?.label && (!!href || !!site.edit || still));
</script>

{#if shown}
  <a
    href={href || '#'}
    class={['site-btn', ghost && 'site-btn-ghost', cls]}
    target={isExternal(href) ? '_blank' : undefined}
    rel={isExternal(href) ? 'noopener' : undefined}
    onclick={(e) => href.startsWith('/') && go(e, href)}
  >
    {#if link!.href.startsWith('wa:')}<MessageCircle class="size-[1.15em] shrink-0" aria-hidden="true" />{/if}
    <Txt tag="span" value={link!.label} path={path && `${path}.label`} />
  </a>
{/if}
