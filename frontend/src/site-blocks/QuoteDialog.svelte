<script lang="ts">
  import '../pages/public/public.css';
  import { MessageCircle } from '@lucide/svelte';
  import { api } from '../lib/api';
  import { formatIDR, today, waLink } from '../lib/format';
  import { notifyError } from '../lib/toast.svelte';
  import Modal from '../components/Modal.svelte';
  import { site } from '../site/state.svelte';
  import { studio } from './studio.svelte';

  let busy = $state(false);
  let form = $state({ name: '', phone: '', organization: '', deadline: '', note: '', branch_id: 0 });
  const close = () => (studio.asking = false);

  $effect(() => { form.branch_id ||= site.branches[0]?.id ?? 0; });

  async function send(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await api.post('/api/public/quotes', { ...form, product_id: studio.product!.id, sizes: studio.sizes, options: studio.options, request_key: studio.key });
      studio.asked();
    } catch (err) {
      notifyError(err);
    } finally {
      busy = false;
    }
  }

  const summary = $derived(
    studio.product ? `Halo ${site.company?.business_name ?? ''}, saya ${form.name}. Saya baru minta penawaran ${studio.product.name} ${studio.total} potong lewat situs, perkiraan ${formatIDR(studio.quote?.total ?? 0)}.` : '',
  );
</script>

{#if studio.total > 0}
  <!-- Keeps the end of the footer reachable above the fixed bar. -->
  <div class="h-20 lg:hidden" aria-hidden="true"></div>
  <div class="jh-ticket fixed inset-x-0 bottom-0 z-30 flex items-center justify-between gap-3 border-t px-4 py-3 shadow-2xl lg:hidden">
    <div class="min-w-0">
      <strong class="block text-lg leading-tight font-bold">{formatIDR(studio.perPiece)}<span class="text-xs font-normal text-white/75">/pcs</span></strong>
      <span class="text-xs text-white/75">{studio.total} potong · Total {formatIDR(studio.quote?.total ?? 0)}</span>
    </div>
    <button type="button" class="jh-btn jh-btn-primary text-sm" onclick={() => studio.ask()}>Minta penawaran</button>
  </div>
{/if}

{#if studio.asking && studio.product}
  <div class="jh-modal-wrap">
    <Modal title={studio.sent ? 'Permintaan terkirim' : 'Minta penawaran resmi'} onClose={close}>
      {#if studio.sent}
        <div class="space-y-4">
          <p class="leading-relaxed">Permintaan Anda sudah masuk ke sistem. Tim kami periksa stok bahan dan jadwal produksi dulu, lalu membalas lewat WhatsApp.</p>
          {#if site.company?.whatsapp}
            <a class="jh-btn jh-btn-primary w-full" href={waLink(site.company.whatsapp, summary)} target="_blank" rel="noreferrer"><MessageCircle class="size-4" aria-hidden="true" />Kirim ringkasan juga ke WhatsApp</a>
          {/if}
          <button type="button" class="jh-btn jh-btn-ghost w-full" onclick={close}>Selesai</button>
        </div>
      {:else}
        <form class="grid gap-4" onsubmit={send}>
          <div class="rounded-xl bg-[var(--jh-tint)] px-4 py-3 text-sm">
            <strong class="block">{studio.product.name} · {studio.total} potong</strong>
            <span class="text-[var(--jh-muted)]">Perkiraan {formatIDR(studio.quote?.total)} ({formatIDR(studio.perPiece)}/potong)</span>
          </div>
          <label class="field">Nama<input class="input rounded-xl" required maxlength="80" autocomplete="name" bind:value={form.name} /></label>
          <label class="field">Nomor WhatsApp<input class="input rounded-xl" type="tel" required maxlength="20" autocomplete="tel" placeholder="08..." bind:value={form.phone} /></label>
          <label class="field">Komunitas, sekolah, atau kantor<input class="input rounded-xl" maxlength="100" bind:value={form.organization} /></label>
          <label class="field">Dibutuhkan tanggal<input class="input rounded-xl" type="date" min={today()} bind:value={form.deadline} /></label>
          {#if site.branches.length > 1}
            <label class="field">Bengkel terdekat<select class="input rounded-xl" bind:value={form.branch_id}>{#each site.branches as b (b.id)}<option value={b.id}>{b.name}</option>{/each}</select></label>
          {/if}
          <label class="field">Catatan<textarea class="input rounded-xl" rows="3" maxlength="500" placeholder="Warna kain, posisi logo, atau contoh yang diinginkan" bind:value={form.note}></textarea></label>
          <button class="jh-btn jh-btn-primary w-full" disabled={busy}>{busy ? 'Mengirim…' : 'Kirim permintaan penawaran'}</button>
        </form>
      {/if}
    </Modal>
  </div>
{/if}
