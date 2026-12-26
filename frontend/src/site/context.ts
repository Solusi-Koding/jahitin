import { getContext, setContext } from 'svelte';

const key = Symbol('site block');

/** Lets text and pictures inside a block report which block they belong to. */
export const provideBlock = (id: () => string) => setContext(key, id);
export const blockId = (): string => getContext<(() => string) | undefined>(key)?.() ?? '';
