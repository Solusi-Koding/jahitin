<script lang="ts">
  import { Trash2, Upload } from '@lucide/svelte';
  import { api, ApiError } from '../../lib/api';
  import { notify, notifyError } from '../../lib/toast.svelte';
  import config from '../../site.config';
  import Dialog from './Dialog.svelte';
  import { editor } from './editor.svelte';

  interface Media { id: number; url: string; width: number; height: number; size: number }
  let items = $state<Media[]>([]);
  let loading = $state(true);
  let busy = $state(0);
  let over = $state(false);

  $effect(() => {
    api.get<{ media: Media[] }>('/api/admin/site/media').then((res) => (items = res.media)).catch(notifyError).finally(() => (loading = false));
  });

  function choose(src: string) {
    editor.picking?.choose(src);
    editor.picking = null;
  }

  /** Phone photos are often 5 MB or more; shrinking them first saves the owner's data and time. */
  async function shrink(file: File): Promise<Blob> {
    if (file.size < 600_000) return file;
    try {
      const picture = await createImageBitmap(file, { imageOrientation: 'from-image' });
      const scale = Math.min(1, 1800 / Math.max(picture.width, picture.height));
      const canvas = document.createElement('canvas');
      canvas.width = Math.round(picture.width * scale);
      canvas.height = Math.round(picture.height * scale);
      canvas.getContext('2d')!.drawImage(picture, 0, 0, canvas.width, canvas.height);
      const type = file.type === 'image/jpeg' ? 'image/jpeg' : 'image/png';
      return (await new Promise<Blob | null>((done) => canvas.toBlob(done, type, 0.9))) ?? file;
    } catch {
      return file;
    }
  }

  async function upload(files: FileList | null | undefined) {
    const list = [...(files ?? [])];
    let last = '';
    for (const file of list) {
      busy++;
      try {
        const body = new FormData();
        body.append('file', await shrink(file), file.name);
        const res = await fetch('/api/admin/site/media', { method: 'POST', body, credentials: 'same-origin', headers: { Accept: 'application/json' } });
        const data = await res.json().catch(() => ({}));
        if (!res.ok) throw new ApiError(res.status, (Object.values(data.errors ?? {}).flat()[0] as string) ?? data.message ?? 'Gambar gagal diunggah.');
        items = [data, ...items];
        last = data.url;
      } catch (err) {
        notifyError(err instanceof ApiError ? err : new Error('Gambar gagal diunggah. Periksa internet lalu coba lagi.'));
      } finally {
        busy--;
      }
    }
    if (list.length === 1 && last) choose(last);
  }

  async function remove(item: Media) {
    try {
      // The saved draft decides whether a picture is in use, so it must be current first.
      await editor.save();
      await api.del(`/api/admin/site/media/${item.id}`);
      items = items.filter((i) => i.id !== item.id);
      notify('Gambar dihapus.');
    } catch (err) {
      notifyError(err);
    }
  }
</script>

<Dialog title="Pilih gambar" onClose={() => (editor.picking = null)}>
  <div class="grid gap-7 p-4 sm:p-5">
    <label
      class={['grid cursor-pointer justify-items-center gap-2 rounded-2xl border-2 border-dashed p-7 text-center focus-within:outline-2', over ? 'border-[var(--e-blue)] bg-[#eef3ff]' : 'border-[#9aa2b3] bg-[var(--e-soft)]']}
      ondragover={(e) => { e.preventDefault(); over = true; }} ondragleave={() => (over = false)} ondrop={(e) => { e.preventDefault(); over = false; upload(e.dataTransfer?.files); }}
    >
      <Upload class="size-7 text-[var(--e-blue)]" />
      <strong>{busy ? `Mengunggah ${busy} gambar…` : 'Unggah foto dari perangkat'}</strong>
      <span class="ed-hint">JPG, PNG, atau WebP. Ukurannya dikecilkan otomatis.</span>
      <input type="file" class="sr-only" accept="image/jpeg,image/png,image/webp" multiple onchange={(e) => { upload(e.currentTarget.files); e.currentTarget.value = ''; }} />
    </label>
    <section class="grid gap-3">
      <h3 class="font-bold">Foto Anda</h3>
      {#if loading}<p class="ed-hint" role="status">Memuat…</p>{:else if !items.length}<p class="ed-hint">Belum ada. Foto yang diunggah tersimpan di sini dan bisa dipakai lagi.</p>{/if}
      <ul class="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-5">
        {#each items as item (item.id)}
          <li class="relative overflow-hidden rounded-xl border border-[var(--e-line)] bg-[var(--e-soft)]">
            <button type="button" class="block aspect-square w-full" aria-label="Pakai gambar ini" onclick={() => choose(item.url)}><img src={item.url} alt="" loading="lazy" class="size-full object-cover" /></button>
            <button type="button" class="absolute top-1.5 right-1.5 grid size-10 place-items-center rounded-lg bg-white/95 text-[#b42318] shadow" aria-label="Hapus gambar" onclick={() => remove(item)}><Trash2 class="size-4" /></button>
          </li>
        {/each}
      </ul>
    </section>
    {#if config.photos?.length}
      <section class="grid gap-3">
        <h3 class="font-bold">Foto bawaan</h3>
        <ul class="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-5">
          {#each config.photos as photo (photo.src)}
            <li><button type="button" class="block w-full overflow-hidden rounded-xl border border-[var(--e-line)] text-left" onclick={() => choose(photo.src)}><img src={photo.src} alt="" loading="lazy" class="aspect-square w-full object-cover" /><span class="block truncate px-2.5 py-1.5 text-[0.82rem]">{photo.name}</span></button></li>
          {/each}
        </ul>
      </section>
    {/if}
  </div>
</Dialog>
