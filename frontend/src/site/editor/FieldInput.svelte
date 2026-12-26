<script lang="ts">
  import { ArrowDown, ArrowUp, ChevronDown, Copy, ImagePlus, Plus, Trash2 } from '@lucide/svelte';
  import { icons } from '../icons';
  import Ikon from '../Ikon.svelte';
  import type { Field } from '../types';
  import { editor } from './editor.svelte';
  import FieldInput from './FieldInput.svelte';
  import HrefInput from './HrefInput.svelte';

  let { field, value, variant = '', onChange }: { field: Field; value: any; variant?: string; onChange: (value: any, path?: string) => void } = $props();

  let open = $state(-1);
  const list = $derived(field.type === 'list' ? ((value ?? []) as any[]) : []);
  const clone = (item: unknown) => $state.snapshot(item) as any;

  function reorder(from: number, to: number) {
    const next = clone(list);
    next.splice(to, 0, ...next.splice(from, 1));
    onChange(next);
    if (open === from) open = to;
  }
</script>

{#snippet label()}{field.label}{#if field.hint}<span class="ed-hint">{field.hint}</span>{/if}{/snippet}

{#if field.only && !field.only.includes(variant)}
  <!-- Not used by this layout. The value is kept for when the owner switches back. -->
{:else if field.type === 'text' || field.type === 'date' || field.type === 'time'}
  <label class="ed-label">{@render label()}<input class="ed-input" type={field.type} maxlength="300" placeholder={field.placeholder} value={value ?? ''} oninput={(e) => onChange(e.currentTarget.value)} /></label>
{:else if field.type === 'textarea'}
  <label class="ed-label">{@render label()}<textarea class="ed-input field-sizing-content max-h-72 min-h-20" maxlength="3000" placeholder={field.placeholder} value={value ?? ''} oninput={(e) => onChange(e.currentTarget.value)}></textarea></label>
{:else if field.type === 'toggle'}
  <div class="flex items-center justify-between gap-4">
    <span class="ed-label">{@render label()}</span>
    <button type="button" class="ed-switch" role="switch" aria-checked={!!value} aria-label={field.label} onclick={() => onChange(!value)}></button>
  </div>
{:else if field.type === 'choice'}
  <div class="ed-label" role="group" aria-label={field.label}>
    {@render label()}
    <div class="flex flex-wrap gap-2">{#each field.options as [id, name] (id)}<button type="button" class="ed-choice" aria-pressed={value === id} onclick={() => onChange(id)}>{name}</button>{/each}</div>
  </div>
{:else if field.type === 'image'}
  <div class="ed-label" role="group" aria-label={field.label}>
    {@render label()}
    <div class="flex items-center gap-3">
      <button type="button" class="grid h-20 w-28 shrink-0 place-items-center overflow-hidden rounded-lg border border-dashed border-[#9aa2b3] bg-[var(--e-soft)]" aria-label={value ? 'Ganti gambar' : 'Pilih gambar'} onclick={() => (editor.picking = { choose: onChange })}>
        {#if value}<img src={value} alt="" class="size-full object-cover" />{:else}<ImagePlus class="size-6 text-[var(--e-muted)]" />{/if}
      </button>
      <div class="flex flex-wrap gap-2">
        <button type="button" class="ed-btn" onclick={() => (editor.picking = { choose: onChange })}>{value ? 'Ganti' : 'Pilih gambar'}</button>
        {#if value}<button type="button" class="ed-btn ed-btn-bad" onclick={() => onChange('')}>Lepas</button>{/if}
      </div>
    </div>
  </div>
{:else if field.type === 'icon'}
  <details class="rounded-lg border border-[var(--e-line)]">
    <summary class="flex min-h-12 list-none items-center gap-3 px-3 font-semibold"><Ikon name={value} class="size-6" /><span class="flex-1">{field.label}</span><ChevronDown class="size-4" /></summary>
    <div class="grid max-h-56 grid-cols-6 gap-1 overflow-y-auto border-t border-[var(--e-line)] p-2">
      {#each Object.keys(icons) as name (name)}
        <button type="button" class="ed-icon w-full! aria-pressed:bg-[#dbe5ff]" aria-label={name} aria-pressed={value === name} onclick={() => onChange(name)}><Ikon {name} /></button>
      {/each}
    </div>
  </details>
{:else if field.type === 'href'}
  <HrefInput label={field.label} hint={field.hint} {value} {onChange} />
{:else if field.type === 'link'}
  <fieldset class="grid gap-3 rounded-xl border border-[var(--e-line)] p-3">
    <legend class="px-1 text-[0.88rem] font-semibold">{field.label}</legend>
    <input class="ed-input" maxlength="60" aria-label={`Teks ${field.label}`} placeholder="Teks tombol, kosongkan bila tidak perlu" value={value?.label ?? ''} oninput={(e) => onChange(e.currentTarget.value, 'label')} />
    {#if value?.label}<HrefInput label="Saat diketuk" value={value?.href} onChange={(href) => onChange(href, 'href')} />{/if}
  </fieldset>
{:else if field.type === 'list'}
  <div class="grid gap-2">
    <span class="ed-label">{@render label()}</span>
    <ul class="grid gap-2">
      {#each list as item, i (i)}
        <li class="overflow-hidden rounded-xl border border-[var(--e-line)] bg-white">
          <button type="button" class="flex min-h-12 w-full items-center gap-3 px-3 text-left font-semibold" aria-expanded={open === i} onclick={() => (open = open === i ? -1 : i)}>
            {#if item.image}<img src={item.image} alt="" class="size-8 rounded object-cover" />{:else if item.icon}<Ikon name={item.icon} class="size-5 shrink-0" />{/if}
            <span class="min-w-0 flex-1 truncate">{String(item[field.title] ?? '').replaceAll('*', '') || `${field.noun[0].toUpperCase()}${field.noun.slice(1)} ${i + 1}`}</span>
            <ChevronDown class={['size-4 shrink-0 transition-transform', open === i && 'rotate-180']} />
          </button>
          {#if open === i}
            <div class="grid gap-4 border-t border-[var(--e-line)] p-3">
              {#each field.item as sub (sub.key)}
                <FieldInput field={sub} value={item[sub.key]} {variant} onChange={(v, path) => onChange(v, [i, sub.key, path].filter((k) => k !== undefined).join('.'))} />
              {/each}
              {#if !field.fixed}
                <div class="flex justify-end">
                  <button type="button" class="ed-icon" aria-label="Naikkan" disabled={i === 0} onclick={() => reorder(i, i - 1)}><ArrowUp /></button>
                  <button type="button" class="ed-icon" aria-label="Turunkan" disabled={i === list.length - 1} onclick={() => reorder(i, i + 1)}><ArrowDown /></button>
                  <button type="button" class="ed-icon" aria-label="Duplikat" disabled={list.length >= (field.max ?? 30)} onclick={() => { const next = clone(list); next.splice(i + 1, 0, clone(item)); onChange(next); open = i + 1; }}><Copy /></button>
                  <button type="button" class="ed-icon ed-btn-bad" aria-label="Hapus" onclick={() => { onChange(clone(list).filter((_: unknown, n: number) => n !== i)); open = -1; }}><Trash2 /></button>
                </div>
              {/if}
            </div>
          {/if}
        </li>
      {/each}
    </ul>
    {#if !field.fixed}
      <button type="button" class="ed-btn border-dashed!" disabled={list.length >= (field.max ?? 30)} onclick={() => { onChange([...clone(list), structuredClone(field.blank)]); open = list.length; }}><Plus class="size-4" />Tambah {field.noun}</button>
    {/if}
  </div>
{/if}
