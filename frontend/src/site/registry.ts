import type { Component } from 'svelte';
import config from '../site.config';
import { coreBlocks } from './blocks';
import type { Block } from './types';

export function blockComponent(type: string): { component: Component<{ block: Block }>; app: boolean } | null {
  const own = config.blocks?.find((b) => b.type === type);
  if (own) return { component: own.component, app: true };
  return coreBlocks[type] ? { component: coreBlocks[type], app: false } : null;
}

const own = (type: string) => config.blocks?.find((b) => b.type === type);
/** The editor offers no way to remove or hide these. */
export const required = (type: string) => !!own(type)?.required;
export const single = (type: string) => !!own(type)?.single;
