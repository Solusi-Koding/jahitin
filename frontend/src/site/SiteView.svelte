<script lang="ts">
  import { MessageCircle } from '@lucide/svelte';
  import config from '../site.config';
  import Blok from './Blok.svelte';
  import EditFrame from './EditFrame.svelte';
  import { resolveHref } from './links';
  import SiteFooter from './SiteFooter.svelte';
  import SiteHeader from './SiteHeader.svelte';
  import { moving } from './motion';
  import { site } from './state.svelte';
  import { themeStyle } from './theme';
  import type { SiteDoc } from './types';

  let { doc }: { doc: SiteDoc } = $props();
  const chat = $derived(doc.whatsapp ? resolveHref(`wa:Halo ${site.company?.business_name ?? ''}, saya mau tanya.`) : '');
  const Overlay = $derived(config.overlay);
  const motion = $derived(doc.theme.motion && !site.edit);

  function act(e: MouseEvent) {
    const href = (e.target as Element).closest('a')?.getAttribute('href');
    const action = href?.startsWith('#aksi:') && config.actions?.find((a) => a.href === href);
    if (!action) return;
    e.preventDefault();
    if (!site.edit) action.run();
  }
</script>

<div class={['site', config.rootClass]} style={themeStyle(doc.theme)} data-button={doc.theme.button} data-emphasis={doc.theme.emphasis} data-motion={motion} {@attach motion && moving} {@attach (el) => { el.addEventListener('click', act); return () => el.removeEventListener('click', act); }}>
  {#if site.edit}
    <EditFrame id="@header" label="Kepala halaman"><SiteHeader {doc} /></EditFrame>
    <main>
      {#each doc.blocks as block, i (block.id)}
        <EditFrame id={block.id} hidden={block.hidden} index={i} count={doc.blocks.length} type={block.type}><Blok {block} theme={doc.theme} first={i === 0} /></EditFrame>
      {/each}
    </main>
    <EditFrame id="@footer" label="Kaki halaman"><SiteFooter {doc} /></EditFrame>
  {:else}
    <SiteHeader {doc} />
    <main>{#each doc.blocks.filter((b) => !b.hidden) as block, i (block.id)}<Blok {block} theme={doc.theme} first={i === 0} />{/each}</main>
    <SiteFooter {doc} />
  {/if}
  {#if Overlay}<Overlay />{/if}
  {#if chat}
    <a href={chat} target="_blank" rel="noopener" aria-label="Chat WhatsApp" class="fixed right-4 bottom-24 z-30 grid size-14 place-items-center rounded-full bg-[#0b7a41] text-white shadow-lg transition-transform hover:scale-105 lg:right-6 lg:bottom-6"><MessageCircle class="size-7" /></a>
  {/if}
</div>
