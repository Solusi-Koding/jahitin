<script lang="ts">
  import { getContext, untrack } from 'svelte';
  import { blockId } from './context';
  import { site } from './state.svelte';

  /** Text with *highlighted* words. Inside the editor preview it can be typed over in place. */
  let { tag = 'p', value = '', path = '', class: cls = '', id }: { tag?: string; value?: string; path?: string; class?: string; id?: string } = $props();

  const block = blockId();
  const still = getContext<boolean>('site-still') ?? false;
  const editable = $derived(!!site.edit && !!path && !!block && !still);
  const parts = $derived((value ?? '').split(/\*([^*\n]+)\*/));

  let focused = $state(false);

  function paint(el: HTMLElement) {
    $effect(() => {
      const next = parts;
      if (focused) return;
      el.replaceChildren(...next.map((text, i) => {
        if (i % 2 === 0) return document.createTextNode(text);
        const em = document.createElement('em');
        em.className = 'site-em';
        em.textContent = text;
        return em;
      }));
    });
  }

  function focus(e: FocusEvent) {
    focused = true;
    const el = e.currentTarget as HTMLElement;
    // Only text with a highlight needs its raw form; replacing other text would move the caret.
    if (untrack(() => parts.length) > 1) {
      el.textContent = value;
      getSelection()?.selectAllChildren(el);
      getSelection()?.collapseToEnd();
    }
  }
</script>

{#if editable}
  <svelte:element
    this={tag}
    {id}
    class={['site-editable', cls]}
    role="textbox"
    tabindex="0"
    aria-label="Ubah teks"
    contenteditable="plaintext-only"
    data-empty={value ? undefined : 'Tulis di sini'}
    {@attach paint}
    onfocus={focus}
    onblur={() => (focused = false)}
    oninput={(e: Event) => site.edit?.edit(block, path, (e.currentTarget as HTMLElement).innerText.replace(/\n$/, ''))}
    onkeydown={(e: KeyboardEvent) => {
      if (e.key === 'Escape' || (e.key === 'Enter' && tag !== 'p' && tag !== 'div')) {
        e.preventDefault();
        (e.currentTarget as HTMLElement).blur();
      }
      e.stopPropagation();
    }}
  ></svelte:element>
{:else if value}
  <svelte:element this={tag} {id} class={cls}>{#each parts as text, i (i)}{#if i % 2}<em class="site-em">{text}</em>{:else}{text}{/if}{/each}</svelte:element>
{/if}
