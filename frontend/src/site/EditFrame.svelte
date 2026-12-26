<script lang="ts">
  import type { Snippet } from 'svelte';
  import { ArrowDown, ArrowUp, Copy, Eye, EyeOff, Plus, Trash2 } from '@lucide/svelte';
  import { required, single } from './registry';
  import { tellEditor } from './messages';
  import { site } from './state.svelte';

  let { id, label = '', hidden = false, index = -1, count = 0, type = '', children }: {
    id: string; label?: string; hidden?: boolean; index?: number; count?: number; type?: string; children: Snippet;
  } = $props();

  const selected = $derived(site.edit?.selected === id);
  const act = (action: 'up' | 'down' | 'copy' | 'hide' | 'remove') => tellEditor({ site: 'action', id, action });
</script>

<div class={['site-frame', selected && 'site-frame-on', index < 0 && id === '@header' && 'sticky! top-0 z-50']} data-frame={id}>
  <div class={[hidden && 'pointer-events-none opacity-35 grayscale']}>{@render children()}</div>
  {#if hidden}<span class="absolute top-3 left-3 z-20 rounded-md bg-black px-2.5 py-1 text-xs font-bold text-white">Disembunyikan</span>{/if}
  {#if selected && index >= 0}
    <div class="site-tools" role="toolbar" aria-label="Atur bagian">
      <button type="button" aria-label="Naikkan" disabled={index === 0} onclick={() => act('up')}><ArrowUp /></button>
      <button type="button" aria-label="Turunkan" disabled={index === count - 1} onclick={() => act('down')}><ArrowDown /></button>
      {#if !single(type)}<button type="button" aria-label="Duplikat" onclick={() => act('copy')}><Copy /></button>{/if}
      {#if !required(type)}
        <button type="button" aria-label={hidden ? 'Tampilkan' : 'Sembunyikan'} onclick={() => act('hide')}>{#if hidden}<Eye />{:else}<EyeOff />{/if}</button>
        <button type="button" aria-label="Hapus" onclick={() => act('remove')}><Trash2 /></button>
      {/if}
    </div>
    <button type="button" class="site-add" onclick={() => tellEditor({ site: 'insert', index: index + 1 })}><Plus class="size-4" aria-hidden="true" />Tambah bagian</button>
  {/if}
  {#if label && selected}<span class="absolute right-3 bottom-0 z-20 translate-y-1/2 rounded-full bg-[#1d4ed8] px-3 py-1 text-xs font-bold text-white">{label}</span>{/if}
</div>
