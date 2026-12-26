<script lang="ts">
  import { gridKey, gridToSizes, parseNames, type JerseyName } from '../lib/shop.svelte';

  let { names = $bindable([]), grid, onFill }: { names: JerseyName[]; grid: Record<string, number>; onFill: (grid: Record<string, number>) => void } = $props();
  const toText = (list: JerseyName[]) => list.map((n) => [n.name, n.number, n.size, n.sleeve === 'panjang' ? 'panjang' : ''].filter(Boolean).join(', ')).join('\n');
  let text = $state(toText(names));

  const customSizes = $derived(Object.keys(grid).map((k) => k.split('|')[0]));
  const problems = $derived.by(() => {
    if (!names.length) return [] as string[];
    const total = gridToSizes(grid).reduce((sum, s) => sum + s.qty, 0);
    const out: string[] = [];
    if (names.length !== total) out.push(`Daftar berisi ${names.length} orang, ukuran diisi ${total} potong.`);
    const missing = names.filter((n) => !n.size).length;
    if (missing > 0 && missing < names.length) out.push(`${missing} baris di daftar nama belum punya ukuran.`);
    if (missing === 0) {
      const count: Record<string, number> = {};
      for (const n of names) {
        const key = gridKey(n.size.toUpperCase(), n.sleeve || 'pendek');
        count[key] = (count[key] ?? 0) + 1;
      }
      for (const key of new Set([...Object.keys(count), ...Object.keys(grid)])) {
        if ((count[key] ?? 0) !== (grid[key] ?? 0)) out.push(`${key.replace('|', ' lengan ')}: ukuran ${grid[key] ?? 0}, daftar ${count[key] ?? 0}.`);
      }
    }
    return out;
  });

  function fillGrid() {
    const count: Record<string, number> = {};
    for (const n of names) {
      if (n.size) count[gridKey(n.size.toUpperCase(), n.sleeve || 'pendek')] = (count[gridKey(n.size.toUpperCase(), n.sleeve || 'pendek')] ?? 0) + 1;
    }
    onFill(count);
  }
</script>

<div class="grid gap-2">
  <label class="field">Tempel daftar nama, satu orang per baris
    <textarea class="input min-h-32" placeholder={'Rizky 10 M\nDimas 7 XL panjang'} bind:value={text} oninput={() => (names = parseNames(text, customSizes))}></textarea>
  </label>
  {#if names.length}
    <p class="font-semibold">{names.length} orang terbaca</p>
    {#if names.some((n) => n.size)}<button type="button" class="btn justify-self-start" onclick={fillGrid}>Isi ukuran dari daftar ini</button>{/if}
    {#if problems.length}
      <ul class="text-warn" role="status">{#each problems.slice(0, 5) as p (p)}<li>{p}</li>{/each}</ul>
    {:else}
      <p class="text-good" role="status">Jumlah daftar cocok dengan ukuran.</p>
    {/if}
    <details>
      <summary class="link">Periksa hasil bacaan</summary>
      <table class="sheet text-base"><thead><tr><th>Nama</th><th>No.</th><th>Ukuran</th></tr></thead>
        <tbody>{#each names as n, i (i)}<tr><td>{n.name}</td><td>{n.number}</td><td>{n.size || '-'} {n.sleeve === 'panjang' ? 'panjang' : ''}</td></tr>{/each}</tbody>
      </table>
    </details>
  {/if}
</div>
