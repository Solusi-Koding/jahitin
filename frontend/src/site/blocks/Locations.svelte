<script lang="ts">
  import { MapPin, MessageCircle, Navigation } from '@lucide/svelte';
  import { waLink } from '../../lib/format';
  import Head from '../Head.svelte';
  import { mapsEmbed, mapsLink } from '../links';
  import { site } from '../state.svelte';
  import type { Block } from '../types';

  let { block }: { block: Block } = $props();
  const p = $derived(block.props);

  interface Place { name: string; address: string; phone: string }
  // Addresses come from the settings, so they only have to be corrected in one place.
  const places = $derived.by((): Place[] => {
    const c = site.company;
    const list = site.branches.map((b) => ({ name: b.name, address: [b.address, b.city].filter(Boolean).join(', '), phone: b.phone || c?.whatsapp || '' })).filter((b) => b.address);
    const own = [c?.address, c?.city].filter(Boolean).join(', ');
    return list.length || !own ? list : [{ name: c!.business_name, address: own, phone: c!.whatsapp }];
  });
  let chosen = $state(0);
  const query = (place: Place) => `${place.name}, ${place.address}`;
</script>

{#snippet actions(place: Place)}
  <div class="flex flex-wrap gap-2.5">
    <a class="site-btn site-btn-ghost" href={mapsLink(query(place))} target="_blank" rel="noopener"><Navigation class="size-4" aria-hidden="true" />Petunjuk arah</a>
    {#if place.phone}<a class="site-btn site-btn-ghost" href={waLink(place.phone, `Halo ${place.name}, saya mau tanya.`)} target="_blank" rel="noopener"><MessageCircle class="size-4" aria-hidden="true" />WhatsApp</a>{/if}
  </div>
{/snippet}

<div class="site-wrap grid gap-9">
  <Head {p} />
  {#if !places.length}
    <p class="site-card p-6 text-site-muted">Alamat belum diisi. Lengkapi lewat Pengaturan.</p>
  {:else if block.variant === 'peta'}
    <div class="grid gap-5 @3xl:grid-cols-[1fr_1.4fr]">
      <ul class="grid content-start gap-3">
        {#each places as place, i (i)}
          <li class={['site-card grid gap-4 p-5', chosen === i && 'border-site-accent!']}>
            <button type="button" class="grid cursor-pointer gap-1 text-left" aria-pressed={chosen === i} onclick={() => (chosen = i)}><strong class="site-h3">{place.name}</strong><span class="text-site-muted">{place.address}</span></button>
            {#if chosen === i}{@render actions(place)}{/if}
          </li>
        {/each}
      </ul>
      <iframe class="min-h-80 w-full rounded-[var(--s-radius)] border border-site-line @3xl:min-h-[28rem]" title={`Peta ${places[chosen]?.name}`} src={mapsEmbed(query(places[chosen] ?? places[0]))} loading="lazy" referrerpolicy="no-referrer-when-downgrade"></iframe>
    </div>
  {:else}
    <ul class="grid gap-4 @2xl:grid-cols-2">
      {#each places as place, i (i)}
        <li class="site-card grid content-between gap-6 p-7">
          <div class="flex gap-3.5"><MapPin class="mt-1 size-5 shrink-0 text-site-accent" aria-hidden="true" /><div class="grid gap-1"><strong class="site-h3">{place.name}</strong><span class="text-site-muted">{place.address}</span></div></div>
          {@render actions(place)}
        </li>
      {/each}
    </ul>
  {/if}
</div>
