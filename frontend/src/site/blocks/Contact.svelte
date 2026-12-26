<script lang="ts">
  import { MessageCircle } from '@lucide/svelte';
  import { waLink } from '../../lib/format';
  import Head from '../Head.svelte';
  import { site } from '../state.svelte';
  import Txt from '../Txt.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
  const questions = $derived(p.items as { label: string; kind: string; required: boolean }[]);
  let answers = $state<Record<number, string>>({});

  function send(e: SubmitEvent) {
    e.preventDefault();
    if (!site.company?.whatsapp) return;
    const lines = questions.map((q, i) => { const a = String(answers[i] ?? "").trim(); return a ? `${q.label}: ${a}` : ""; }).filter(Boolean);
    window.open(waLink(site.company.whatsapp, [p.opening, ...lines].filter(Boolean).join('\n')), '_blank', 'noopener');
  }
</script>

<div class={['site-wrap grid gap-9', block.variant === 'tengah' ? 'max-w-2xl!' : '@3xl:grid-cols-2 @3xl:gap-16']}>
  <Head {p} center={block.variant === 'tengah'} />
  <form class="site-card grid gap-4 p-6 @3xl:p-8" onsubmit={send}>
    {#each questions as q, i (i)}
      <label class="grid gap-1.5 font-semibold">
        <span>{q.label}{#if !q.required}<span class="ml-1.5 font-normal text-site-muted">(boleh kosong)</span>{/if}</span>
        {#if q.kind === 'panjang'}
          <textarea class="site-field font-normal" rows="3" maxlength="600" required={q.required} bind:value={answers[i]}></textarea>
        {:else}
          <input class="site-field font-normal" type={q.kind === 'tanggal' ? 'date' : q.kind === 'angka' ? 'number' : 'text'} maxlength="120" required={q.required} bind:value={answers[i]} />
        {/if}
      </label>
    {/each}
    <button class="site-btn mt-1"><MessageCircle class="size-5" aria-hidden="true" /><Txt tag="span" value={p.button} path="button" /></button>
    {#if !site.company?.whatsapp}<p class="text-sm text-site-muted">Nomor WhatsApp usaha belum diisi di Pengaturan.</p>{/if}
  </form>
</div>
