<script lang="ts">
  import './editor.css';
  import { onMount } from 'svelte';
  import { ArrowLeft, Check, ExternalLink, Layers, Monitor, Palette, PanelsTopLeft, PencilLine, Redo2, Smartphone, Tablet, TriangleAlert, Undo2, X } from '@lucide/svelte';
  import { navigate } from '../../lib/router.svelte';
  import { shortcut, type ToEditor, type ToFrame } from '../messages';
  import { loadBusiness } from '../state.svelte';
  import type { SiteDoc } from '../types';
  import AddBlock from './AddBlock.svelte';
  import BlockForm from './BlockForm.svelte';
  import BlockList from './BlockList.svelte';
  import { infoOf } from './catalog';
  import { review, type Issue } from './check';
  import Dialog from './Dialog.svelte';
  import { editor, type Panel } from './editor.svelte';
  import MediaPicker from './MediaPicker.svelte';
  import PagePanel from './PagePanel.svelte';
  import Templates from './Templates.svelte';
  import ThemePanel from './ThemePanel.svelte';

  type Device = 'hp' | 'tablet' | 'layar';
  let device = $state<Device>(window.innerWidth < 1024 ? 'hp' : 'layar');
  let frame = $state<HTMLIFrameElement>();
  let frameReady = $state(false);
  let width = $state(0);
  let height = $state(0);
  let templatesOpen = $state(false);
  let issues = $state<Issue[] | null>(null);
  let done = $state(false);

  const panels: [Panel, string, typeof Layers][] = [['bagian', 'Bagian', Layers], ['tampilan', 'Tampilan', Palette], ['halaman', 'Halaman', PanelsTopLeft]];
  const devices: [Device, string, typeof Layers][] = [['hp', 'HP', Smartphone], ['tablet', 'Tablet', Tablet], ['layar', 'Layar lebar', Monitor]];

  // The frame keeps a real device width and is only scaled, so breakpoints behave as on that device.
  const view = $derived.by(() => {
    const small = width < 600;
    const want = device === 'hp' ? (small ? width : 390) : device === 'tablet' ? 820 : Math.max(1280, width);
    const scale = Math.min(1, width / Math.max(want, 1));
    const tall = device === 'hp' && !small ? Math.min(height - 32, 844) : height;
    return { width: want, height: tall / scale, scale, top: device === 'hp' && !small ? Math.max((height - tall) / 2, 0) : 0, left: Math.max((width - want * scale) / 2, 0) };
  });

  const statusText = $derived({ saved: 'Draf tersimpan', dirty: 'Belum tersimpan', saving: 'Menyimpan…', error: 'Gagal menyimpan', conflict: 'Diubah di tempat lain' }[editor.status]);
  const selectedName = $derived(editor.block ? (infoOf(editor.block.type)?.name ?? 'Bagian') : editor.selected === '@header' ? 'Kepala halaman' : editor.selected === '@footer' ? 'Kaki halaman' : '');

  const send = (message: ToFrame) => frame?.contentWindow?.postMessage(message, location.origin);

  $effect(() => {
    if (!frameReady || !editor.doc) return;
    send({ site: 'doc', doc: $state.snapshot(editor.doc) as SiteDoc, selected: editor.selected });
  });

  function show(id: string) {
    editor.select(id);
    editor.sheet = true;
    // One frame later, so a block that was just added exists in the preview.
    setTimeout(() => send({ site: 'scroll', id }), 60);
  }

  let known = '';
  $effect(() => {
    const id = editor.selected;
    if (id && id !== known && editor.past.length && frameReady) setTimeout(() => send({ site: 'scroll', id }), 80);
    known = id;
  });

  function run(key: 'undo' | 'redo' | 'save') {
    if (key === 'undo') editor.undo();
    else if (key === 'redo') editor.redo();
    else editor.save();
  }

  function receive(e: MessageEvent<ToEditor>) {
    if (e.origin !== location.origin || e.source !== frame?.contentWindow) return;
    const m = e.data;
    switch (m?.site) {
      case 'ready': frameReady = true; if (editor.doc) send({ site: 'doc', doc: $state.snapshot(editor.doc) as SiteDoc, selected: editor.selected }); break;
      case 'select': known = m.id; editor.select(m.id); break;
      case 'edit': editor.setProp(m.id, m.path, m.value); break;
      case 'image': editor.picking = { choose: (src) => editor.setProp(m.id, m.path, src) }; break;
      case 'action': editor.act(m.id, m.action); break;
      case 'insert': editor.insertAt = m.index; break;
      case 'key': run(m.key); break;
    }
  }

  function keydown(e: KeyboardEvent) {
    const key = shortcut(e);
    if (!key) return;
    e.preventDefault();
    run(key);
  }

  onMount(() => {
    loadBusiness().catch(() => {});
    editor.load();
    const leave = (e: BeforeUnloadEvent) => { if (editor.status === 'dirty' || editor.status === 'saving') e.preventDefault(); };
    window.addEventListener('beforeunload', leave);
    return () => {
      window.removeEventListener('beforeunload', leave);
      editor.save();
    };
  });

  async function publish() {
    if (await editor.publish()) {
      issues = null;
      done = true;
    }
  }
</script>

<svelte:window onmessage={receive} onkeydown={keydown} />
<svelte:head><title>Atur halaman depan</title></svelte:head>

<div class="ed fixed inset-0 flex flex-col bg-[#e4e7ee]">
  <header class="z-20 flex shrink-0 items-center gap-1 border-b border-[var(--e-line)] bg-white px-2 py-1.5">
    <button type="button" class="ed-icon" aria-label="Kembali ke admin" onclick={() => navigate('/admin')}><ArrowLeft /></button>
    <div class="mr-auto min-w-0 leading-tight">
      <h1 class="sr-only font-bold sm:not-sr-only">Halaman depan</h1>
      <p class={['flex items-center gap-1 truncate text-[0.8rem]', editor.status === 'error' || editor.status === 'conflict' ? 'font-semibold text-[#b42318]' : 'text-[var(--e-muted)]']} role="status">{#if editor.status === 'saved'}<Check class="size-3.5" />{/if}{statusText}</p>
    </div>
    <button type="button" class="ed-icon" aria-label="Urungkan" title="Urungkan (Ctrl+Z)" disabled={!editor.past.length} onclick={editor.undo}><Undo2 /></button>
    <button type="button" class="ed-icon" aria-label="Ulangi" title="Ulangi (Ctrl+Shift+Z)" disabled={!editor.future.length} onclick={editor.redo}><Redo2 /></button>
    <div class="ed-seg mx-2 max-md:hidden!" role="group" aria-label="Ukuran pratinjau">{#each devices as [id, name, Icon] (id)}<button type="button" class="grid w-11 place-items-center" aria-label={name} title={name} aria-pressed={device === id} onclick={() => (device = id)}><Icon class="size-4.5" /></button>{/each}</div>
    <a class="ed-icon max-sm:hidden!" href="/" target="_blank" rel="noopener" aria-label="Buka situs yang sedang tayang" title="Buka situs yang sedang tayang"><ExternalLink aria-hidden="true" /></a>
    <button type="button" class="ed-btn ed-btn-main ml-1" disabled={!editor.doc || editor.publishing || editor.status === 'conflict' || (!editor.changed && !!editor.publishedAt)} onclick={() => (issues = review(editor.doc!))}>Terbitkan</button>
  </header>

  {#if editor.status === 'conflict'}
    <div class="z-20 flex flex-wrap items-center justify-between gap-3 bg-[#fdecea] px-4 py-2 font-medium text-[#8a1c12]" role="alert">Halaman ini baru diubah dari tab atau perangkat lain. Muat versi terbaru supaya tidak saling menimpa.<button type="button" class="ed-btn" onclick={() => editor.load()}>Muat versi terbaru</button></div>
  {/if}

  {#if editor.error}
    <div class="m-auto grid justify-items-center gap-4 p-6 text-center" role="alert"><p>{editor.error}</p><button type="button" class="ed-btn" onclick={() => editor.load()}>Coba lagi</button></div>
  {:else}
    <div class="flex min-h-0 flex-1 max-lg:flex-col-reverse">
      <aside class={['z-10 flex shrink-0 flex-col bg-white lg:w-88 lg:border-r lg:border-[var(--e-line)]', 'max-lg:rounded-t-2xl max-lg:shadow-[0_-8px_30px_rgb(0_0_0/0.16)]', editor.sheet ? 'max-lg:h-[62dvh]' : '']} aria-label="Pengaturan halaman">
        <div class="flex items-center gap-2 p-2.5 lg:border-b lg:border-[var(--e-line)]">
          <div class="ed-seg flex-1" role="tablist">
            {#each panels as [id, name, Icon] (id)}
              <button type="button" role="tab" class="flex items-center justify-center gap-1.5" aria-selected={editor.panel === id} onclick={() => { if (editor.panel === id) editor.selected = ''; editor.panel = id; editor.sheet = true; }}><Icon class="size-4" />{name}</button>
            {/each}
          </div>
          {#if editor.sheet}<button type="button" class="ed-icon lg:hidden!" aria-label="Tutup panel" onclick={() => (editor.sheet = false)}><X /></button>{/if}
        </div>
        {#if !editor.sheet && selectedName}
          <button type="button" class="ed-btn ed-btn-main mx-2.5 mb-2.5 lg:hidden!" onclick={() => (editor.sheet = true)}><PencilLine class="size-4" />Ubah {selectedName}</button>
        {/if}
        <div class={['min-h-0 flex-1 overflow-y-auto overscroll-contain', !editor.sheet && 'max-lg:hidden']}>
          {#if editor.doc}
            {#if editor.panel === 'tampilan'}<ThemePanel />
            {:else if editor.panel === 'halaman'}<PagePanel />
            {:else if editor.block}{#key editor.selected}<BlockForm block={editor.block} />{/key}
            {:else}<BlockList onTemplates={() => (templatesOpen = true)} onSelect={show} />{/if}
          {:else}<p class="p-5 text-[var(--e-muted)]" role="status">Memuat…</p>{/if}
        </div>
      </aside>

      <div class="relative min-h-0 min-w-0 flex-1 overflow-hidden" bind:clientWidth={width} bind:clientHeight={height}>
        <iframe
          bind:this={frame} src="/?preview=1" title="Pratinjau halaman"
          class={['absolute origin-top-left border-0 bg-white', device === 'hp' && width >= 600 && 'rounded-[28px] shadow-2xl']}
          style={`width:${view.width}px;height:${view.height}px;top:${view.top}px;left:${view.left}px;transform:scale(${view.scale})`}
        ></iframe>
      </div>
    </div>
  {/if}

  {#if templatesOpen}<Templates onClose={() => (templatesOpen = false)} />{/if}
  {#if editor.insertAt !== null}<AddBlock />{/if}
  {#if editor.picking}<MediaPicker />{/if}

  {#if issues}
    <Dialog title="Terbitkan halaman" small onClose={() => (issues = null)}>
      <div class="grid gap-4 p-5">
        {#if issues.length}
          <p>Bisa langsung terbit, tetapi ini sebaiknya dibereskan dulu:</p>
          <ul class="grid gap-2">
            {#each issues as issue, i (i)}
              <li><button type="button" class="flex w-full items-start gap-3 rounded-xl border border-[var(--e-line)] p-3 text-left hover:bg-[var(--e-soft)]" onclick={() => { issues = null; show(issue.id); }}><TriangleAlert class="mt-0.5 size-4.5 shrink-0 text-[#b54708]" /><span><strong class="block">{issue.where}</strong><span class="ed-hint">{issue.text}</span></span></button></li>
            {/each}
          </ul>
        {:else}
          <p class="flex items-center gap-2.5"><Check class="size-5 text-[#067647]" />Semua sudah terisi. Pengunjung langsung melihat perubahan setelah diterbitkan.</p>
        {/if}
      </div>
      {#snippet footer()}<button type="button" class="ed-btn" onclick={() => (issues = null)}>Belum dulu</button><button type="button" class="ed-btn ed-btn-main" disabled={editor.publishing} onclick={publish}>{editor.publishing ? 'Menerbitkan…' : 'Terbitkan sekarang'}</button>{/snippet}
    </Dialog>
  {/if}

  {#if done}
    <Dialog title="Halaman sudah tayang" small onClose={() => (done = false)}>
      <p class="p-5">Perubahan sudah bisa dilihat pengunjung. Versi sebelumnya tersimpan di Riwayat terbit bila ingin kembali.</p>
      {#snippet footer()}<button type="button" class="ed-btn" onclick={() => (done = false)}>Lanjut mengedit</button><a class="ed-btn ed-btn-main" href="/" target="_blank" rel="noopener">Lihat situs</a>{/snippet}
    </Dialog>
  {/if}
</div>
