<script lang="ts">
  import '../pages/public/public.css';
  import { MapPin, MessageCircle } from '@lucide/svelte';
  import { waLink } from '../lib/format';
  import Cta from '../site/Cta.svelte';
  import Pic from '../site/Pic.svelte';
  import { site } from '../site/state.svelte';
  import Txt from '../site/Txt.svelte';
  import type { Block } from '../site/types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);
</script>

<div class="mx-auto grid max-w-7xl items-center gap-10 px-5 sm:px-8 lg:grid-cols-[minmax(0,1.15fr)_minmax(0,0.85fr)]">
  <Pic src={p.image} path="image" class={['aspect-[16/10]', block.variant === 'kanan' && 'lg:order-last']} />
  <div>
    <p class="inline-flex items-center gap-2 text-xs font-semibold tracking-widest text-[var(--jh-accent)] uppercase"><MapPin class="size-3.5" aria-hidden="true" /><Txt tag="span" value={p.eyebrow} path="eyebrow" /></p>
    <Txt tag="h2" class="jh-h2 mt-3" value={p.title} path="title" />
    <Txt class="mt-4 text-sm leading-relaxed text-[var(--jh-muted)]" value={p.text} path="text" />
    <div class="mt-7 space-y-3">
      {#each site.branches as b (b.id)}
        <div class="flex flex-wrap items-center justify-between gap-4 rounded-[min(var(--s-radius),1.25rem)] border border-[var(--jh-line)] bg-[var(--jh-surface)] p-4 sm:p-5">
          <div class="min-w-0">
            <h3 class="text-2xl leading-tight">{b.name}</h3>
            <p class="mt-1 text-sm text-[var(--jh-muted)]">{[b.address, b.city].filter(Boolean).join(', ')}</p>
          </div>
          {#if b.phone}
            <a class="jh-btn jh-btn-dark text-sm" href={waLink(b.phone, `Halo ${b.name}, saya mau tanya soal pesanan seragam.`)} target="_blank" rel="noreferrer"><MessageCircle class="size-4" aria-hidden="true" />WhatsApp</a>
          {/if}
        </div>
      {/each}
    </div>
    <Cta link={p.cta} path="cta" class="mt-6" />
  </div>
</div>
