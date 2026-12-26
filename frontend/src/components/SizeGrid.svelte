<script lang="ts">
  import { tick } from 'svelte';
  import { SIZES, gridKey, gridTotal, type Sleeve } from '../lib/shop.svelte';

  let { grid = $bindable({}), hasSleeve = true, id = 'grid', extras = {} }: {
    grid: Record<string, number>; hasSleeve?: boolean; id?: string; extras?: Record<string, number>;
  } = $props();

  let added = $state<string[]>([]);
  let newSize = $state('');
  let root: HTMLDivElement;

  const sizes = $derived([...new Set([...SIZES, ...Object.keys(grid).map((k) => k.split('|')[0]), ...added])]);
  const sleeves = $derived<Sleeve[]>(hasSleeve ? ['pendek', 'panjang'] : ['pendek']);
  const label = (s: Sleeve) => (hasSleeve ? (s === 'pendek' ? 'Pendek' : 'Panjang') : 'Jumlah');

  function set(key: string, value: number) {
    grid = { ...grid, [key]: Math.max(0, Math.min(5000, value || 0)) };
  }
  function typed(key: string, e: Event & { currentTarget: HTMLInputElement }) {
    set(key, Number(e.currentTarget.value.replace(/\D/g, '').slice(0, 4)));
    e.currentTarget.value = grid[key] ? String(grid[key]) : '';
  }

  // Arrows follow what is on screen: sizes run across on wide sheets and down on phones.
  function move(e: KeyboardEvent, col: number, row: number) {
    const wide = root.clientWidth >= 560;
    let nextCol = col;
    let nextRow = row;
    if (e.key === 'Enter') {
      e.preventDefault();
      if (col + 1 < sizes.length) nextCol = col + 1;
      else if (row + 1 < sleeves.length) { nextCol = 0; nextRow = row + 1; }
    } else if (e.key === (wide ? 'ArrowRight' : 'ArrowDown')) nextCol = col + 1;
    else if (e.key === (wide ? 'ArrowLeft' : 'ArrowUp')) nextCol = col - 1;
    else if (e.key === (wide ? 'ArrowDown' : 'ArrowRight')) nextRow = row + 1;
    else if (e.key === (wide ? 'ArrowUp' : 'ArrowLeft')) nextRow = row - 1;
    else return;
    e.preventDefault();
    root.querySelector<HTMLInputElement>(`[data-cell="${nextCol}-${nextRow}"]`)?.focus();
  }

  async function addSize(e: Event) {
    e.preventDefault();
    const name = newSize.trim().toUpperCase().slice(0, 12).replace('|', '');
    if (!name) return;
    if (!sizes.includes(name)) added.push(name);
    newSize = '';
    await tick();
    root.querySelector<HTMLInputElement>(`[data-cell="${sizes.indexOf(name)}-0"]`)?.focus();
  }
</script>

<div class="size-grid" bind:this={root}>
  <div class="sheet-grid">
    <div class="line head" aria-hidden="true">
      <span class="name">Ukuran</span>
      {#each sleeves as s (s)}<span class="cell">{label(s)}</span>{/each}
    </div>
    {#each sizes as size, col (size)}
      <div class={['line', { single: !hasSleeve }]}>
        <span class="name">{size}{#if extras[size]}<small>+{extras[size] / 1000}rb</small>{/if}</span>
        {#each sleeves as s, row (s)}
          {const key = $derived(gridKey(size, s))}
          <span class="cell">
            {#if hasSleeve}<span class="sleeve-label" aria-hidden="true">{label(s)}</span>{/if}
            <span class="stepper">
              <button type="button" class="step" tabindex="-1" aria-label={`Kurangi ${size} ${label(s)}`} disabled={!grid[key]} onclick={() => set(key, (grid[key] ?? 0) - 1)}>−</button>
              <input
                id={`${id}-${col}-${row}`} data-cell={`${col}-${row}`} class="qty" type="text" inputmode="numeric" autocomplete="off" placeholder="0"
                aria-label={hasSleeve ? `Ukuran ${size} lengan ${s}` : `Ukuran ${size}`}
                value={grid[key] ? String(grid[key]) : ''}
                oninput={(e) => typed(key, e)} onfocus={(e) => e.currentTarget.select()} onkeydown={(e) => move(e, col, row)}
              />
              <button type="button" class="step" tabindex="-1" aria-label={`Tambah ${size} ${label(s)}`} onclick={() => set(key, (grid[key] ?? 0) + 1)}>+</button>
            </span>
          </span>
        {/each}
      </div>
    {/each}
  </div>
  <div class="foot">
    <span class="flex items-center gap-2">
      <input class="input w-32" aria-label="Nama ukuran tambahan" placeholder="Mis. 4XL" maxlength="12" bind:value={newSize} onkeydown={(e) => e.key === 'Enter' && addSize(e)} />
      <button type="button" class="btn" onclick={addSize}>Tambah ukuran</button>
    </span>
    <strong aria-live="polite">{gridTotal(grid, hasSleeve)} potong</strong>
  </div>
</div>

<style>
  .size-grid { container-type: inline-size; min-width: 0; }
  .sheet-grid { display: flex; flex-direction: column; border-top: 1.5px solid var(--color-ink); }
  .line { display: grid; grid-template-columns: 3.75rem minmax(0, 1fr); align-items: center; gap: 0.45rem 0.65rem; padding: 0.55rem 0; border-bottom: 1px solid var(--color-line); }
  .head { display: none; font-weight: 600; font-size: 0.9rem; border-bottom: 1.5px solid var(--color-ink); }
  .name { grid-row: 1 / span 2; align-self: center; font-weight: 700; font-family: var(--font-sans); line-height: 1.2; padding: 0.25rem 0; }
  .line.single .name { grid-row: 1; }
  .name small { display: block; font-family: var(--font-sans); font-weight: 500; font-size: 0.72rem; color: var(--color-muted); margin-top: 0.1rem; }
  .cell { grid-column: 2; min-width: 0; display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
  .sleeve-label { font-size: 0.8125rem; font-weight: 600; color: var(--color-muted); min-width: 3.6rem; }
  .stepper { display: flex; flex: 1 1 auto; min-width: 0; max-width: 12rem; justify-content: flex-end; }
  .qty { flex: 1 1 auto; width: 100%; min-width: 3.25rem; max-width: 5.5rem; height: 2.75rem; text-align: center; font-size: 1.15rem; font-weight: 700; border: 1px solid var(--color-line); border-width: 1px 0; background: var(--color-surface); color: var(--color-ink); }
  .qty::placeholder { color: var(--color-muted); font-weight: 400; }
  .step { flex: 0 0 2.75rem; min-width: 2.75rem; height: 2.75rem; font-size: 1.35rem; border: 1px solid var(--color-ink); border-radius: var(--radius-control); background: var(--color-surface); }
  .step:disabled { opacity: 0.35; }
  .step:active:not(:disabled) { background: var(--color-kraft); }
  .foot { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 0.5rem; padding-top: 0.75rem; }

  @container (min-width: 560px) {
    .sheet-grid { flex-direction: row; border-top: 0; }
    .line { display: flex; flex-direction: column; flex: 1 1 0; min-width: 0; gap: 0; padding: 0; border: 0; border-right: 1px dashed var(--color-line); }
    .line:last-child { border-right: 0; }
    .head { display: flex; flex: 0 0 5rem; align-items: stretch; border: 0; border-right: 1.5px solid var(--color-ink); }
    .name, .head .name { grid-row: auto; align-self: stretch; flex: 0 0 auto; min-height: 3.5rem; width: 100%; display: grid; place-content: center; text-align: center; padding: 0.4rem 0.25rem; border-bottom: 1.5px solid var(--color-ink); }
    .head .name, .head .cell { justify-content: start; place-content: center start; }
    .cell { grid-column: auto; flex: 0 0 3.4rem; width: 100%; justify-content: center; align-items: center; padding: 0 0.25rem; }
    .sleeve-label { display: none; }
    .stepper { max-width: none; width: 100%; }
    .step { display: none; }
    .qty { min-width: 0; max-width: none; border-width: 1px; border-radius: var(--radius-control); }
  }
</style>
