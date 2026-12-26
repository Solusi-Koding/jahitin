<script lang="ts">
  import { Eye, EyeOff, GripVertical, LayoutTemplate, Plus } from '@lucide/svelte';
  import { required } from '../registry';
  import type { Block } from '../types';
  import { infoOf } from './catalog';
  import { editor } from './editor.svelte';

  let { onTemplates, onSelect }: { onTemplates: () => void; onSelect: (id: string) => void } = $props();

  let list = $state<HTMLElement>();
  let dragging = $state('');
  const blocks = $derived(editor.doc!.blocks);

  const caption = (b: Block) => String(b.props.title ?? '').replaceAll('*', '') || infoOf(b.type)?.about || '';

  // Pointer events, because HTML drag and drop does not work on touch screens. They are followed
  // on window: moving a row in the DOM releases any pointer capture its handle holds.
  function drag(e: PointerEvent, id: string) {
    if (e.button !== 0) return;
    e.preventDefault();
    dragging = id;
    const move = (ev: PointerEvent) => {
      const rows = [...list!.children] as HTMLElement[];
      const from = blocks.findIndex((b) => b.id === id);
      const to = rows.findIndex((row, i) => {
        const box = row.getBoundingClientRect();
        const middle = box.top + box.height / 2;
        return i < from ? ev.clientY < middle : i > from && ev.clientY > middle && (i === rows.length - 1 || ev.clientY < rows[i + 1].getBoundingClientRect().top + box.height / 2);
      });
      if (to >= 0) editor.move(id, to);
    };
    const stop = () => {
      dragging = '';
      window.removeEventListener('pointermove', move);
      window.removeEventListener('pointerup', stop);
      window.removeEventListener('pointercancel', stop);
    };
    window.addEventListener('pointermove', move);
    window.addEventListener('pointerup', stop);
    window.addEventListener('pointercancel', stop);
  }
</script>

<div class="grid gap-3 p-4">
  <button type="button" class="ed-btn justify-start!" onclick={onTemplates}><LayoutTemplate class="size-4.5" />Ganti susunan halaman</button>
  <ol class="grid gap-1.5" bind:this={list}>
    {#each blocks as b, i (b.id)}
      {const info = $derived(infoOf(b.type))}
      {const Icon = $derived(info?.icon)}
      <li class={['flex items-center rounded-xl border bg-white', dragging === b.id ? 'border-[var(--e-blue)] shadow-lg' : 'border-[var(--e-line)]', b.hidden && 'opacity-60']}>
        <button
          type="button" class="ed-icon cursor-grab! touch-none text-[var(--e-muted)]!" aria-label={`Geser ${info?.name}, posisi ${i + 1}. Tekan panah atas atau bawah.`}
          onpointerdown={(e) => drag(e, b.id)}
          onkeydown={(e) => { if (e.key === 'ArrowUp') { e.preventDefault(); editor.move(b.id, i - 1); } if (e.key === 'ArrowDown') { e.preventDefault(); editor.move(b.id, i + 1); } }}
        ><GripVertical /></button>
        <button type="button" class="flex min-h-14 min-w-0 flex-1 items-center gap-3 py-2 text-left" onclick={() => onSelect(b.id)}>
          {#if Icon}<Icon class="size-5 shrink-0 text-[var(--e-blue)]" />{/if}
          <span class="grid min-w-0"><strong class="truncate font-semibold">{info?.name ?? b.type}</strong><span class="truncate text-[0.82rem] text-[var(--e-muted)]">{caption(b)}</span></span>
        </button>
        {#if !required(b.type)}<button type="button" class="ed-icon" aria-label={b.hidden ? `Tampilkan ${info?.name}` : `Sembunyikan ${info?.name}`} onclick={() => editor.act(b.id, 'hide')}>{#if b.hidden}<EyeOff />{:else}<Eye />{/if}</button>{/if}
      </li>
    {/each}
  </ol>
  <button type="button" class="ed-btn ed-btn-main" onclick={() => (editor.insertAt = blocks.length)}><Plus class="size-4.5" />Tambah bagian</button>
</div>
