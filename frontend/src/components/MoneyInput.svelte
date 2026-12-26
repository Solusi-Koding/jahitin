<script lang="ts">
  let { value = $bindable(0), id, required = false, placeholder = '0' }: { value: number; id?: string; required?: boolean; placeholder?: string } = $props();

  const shown = $derived(value ? value.toLocaleString('id-ID') : '');

  function update(e: Event & { currentTarget: HTMLInputElement }) {
    value = Number(e.currentTarget.value.replace(/\D/g, '').slice(0, 13));
    e.currentTarget.value = value ? value.toLocaleString('id-ID') : '';
  }
</script>

<span class="relative block">
  <span class="pointer-events-none absolute inset-y-0 left-3 flex items-center text-muted">Rp</span>
  <input {id} {required} {placeholder} class="input money pl-10" inputmode="numeric" autocomplete="off" value={shown} oninput={update} />
</span>
