<script lang="ts">
  import type { Snippet } from 'svelte';
  import {
    Banknote, BookOpen, ClipboardList, Columns3, ExternalLink, Hammer, LayoutDashboard,
    LogOut, Menu, MessageSquareQuote, Package, PanelsTopLeft, Scissors, Settings, Shirt, Users, Wallet, X,
  } from '@lucide/svelte';
  import { link, navigate, router } from '../lib/router.svelte';
  import { isManager, isOwner, logout, session } from '../lib/session.svelte';
  import { notifyError } from '../lib/toast.svelte';
  import BranchSwitcher from './BranchSwitcher.svelte';

  let { children }: { children: Snippet } = $props();
  let menu: HTMLDialogElement;

  const groups = $derived([
    {
      title: 'Pesanan',
      items: [
        { href: '/admin', label: 'Hari ini', icon: LayoutDashboard },
        { href: '/admin/pesanan', label: 'Daftar pesanan', icon: ClipboardList },
        { href: '/admin/permintaan', label: 'Permintaan harga', icon: MessageSquareQuote },
        { href: '/admin/pelanggan', label: 'Pelanggan', icon: Users },
      ],
    },
    {
      title: 'Bengkel',
      items: [
        { href: '/admin/produksi', label: 'Papan produksi', icon: Columns3 },
        { href: '/admin/kerja', label: 'Catat hasil kerja', icon: Hammer },
        { href: '/admin/bahan', label: 'Stok bahan', icon: Package },
        { href: '/admin/produk', label: 'Produk & harga', icon: Shirt },
      ],
    },
    {
      title: 'Keuangan',
      items: [
        ...(isManager() ? [{ href: '/admin/upah', label: 'Upah & kasbon', icon: Banknote }] : []),
        { href: '/admin/kas', label: 'Kas masuk keluar', icon: Wallet },
        ...(isManager() ? [{ href: '/admin/books', label: 'Pembukuan', icon: BookOpen }] : []),
      ],
    },
    ...(isOwner() ? [{
      title: 'Kelola',
      items: [
        { href: '/admin/site', label: 'Halaman depan', icon: PanelsTopLeft },
        { href: '/admin/settings', label: 'Pengaturan', icon: Settings },
      ],
    }] : []),
  ]);

  const active = (href: string) => router.path === href || (href !== '/admin' && router.path.startsWith(`${href}/`));
  const roleLabel: Record<string, string> = { owner: 'Pemilik', branch_admin: 'Admin cabang', staff: 'Staf' };

  function go(e: MouseEvent, href: string) {
    menu?.close();
    link(e, href);
  }

  async function leave() {
    try {
      menu?.close();
      await logout();
      navigate('/admin/login', true);
    } catch (err) {
      notifyError(err);
    }
  }
</script>

{#snippet navList(dark = false)}
  <div class="space-y-3">
    {#each groups as group (group.title)}
      <div>
        <p class={`mb-1 px-3 text-xs font-semibold tracking-wide uppercase ${dark ? 'text-white/50' : 'text-muted'}`}>{group.title}</p>
        <div class="space-y-0.5">
          {#each group.items as item (item.href)}
            {const Icon = $derived(item.icon)}
            {const on = $derived(active(item.href))}
            <a
              href={item.href}
              onclick={(e) => go(e, item.href)}
              aria-current={on ? 'page' : undefined}
              class={`flex ${dark ? 'min-h-9' : 'min-h-11'} items-center gap-3 rounded-lg border-l-[3px] px-3 text-sm transition-colors ${
                dark
                  ? on
                    ? 'border-[#e87958] bg-white/10 font-semibold text-white'
                    : 'border-transparent text-white/72 hover:bg-white/6 hover:text-white'
                  : on
                    ? 'border-accent bg-kraft font-semibold text-ink'
                    : 'border-transparent text-muted hover:bg-canvas hover:text-ink'
              }`}
            >
              <Icon class="size-4 shrink-0" aria-hidden="true" />
              <span class="truncate">{item.label}</span>
            </a>
          {/each}
        </div>
      </div>
    {/each}
  </div>
{/snippet}

<div class="min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
  <!-- Desktop Charcoal Atelier Sidebar -->
  <aside class="sticky top-0 hidden h-dvh flex-col bg-[#141619] p-3.5 text-white lg:flex">
    <a href="/admin" onclick={(e) => link(e, '/admin')} class="flex items-center gap-2.5 px-1 pb-3">
      <span class="grid size-9 shrink-0 place-items-center rounded-lg bg-accent text-white">
        <Scissors class="size-4" aria-hidden="true" />
      </span>
      <span class="min-w-0">
        <strong class="block truncate text-sm font-bold text-white">{session.company?.business_name ?? 'Jahitin'}</strong>
        <span class="block text-xs text-white/55">Ruang bengkel</span>
      </span>
    </a>

    <div class="mb-3 text-ink [&_.input]:border-white/15 [&_.input]:bg-[#1e2126] [&_.input]:text-white [&_.input]:w-full [&_.input]:max-w-none [&_.input]:text-sm">
      <BranchSwitcher />
    </div>

    <nav aria-label="Menu utama" class="-mx-1 min-h-0 flex-1 overflow-y-auto p-1">{@render navList(true)}</nav>

    <div class="mt-3 space-y-1.5 border-t border-white/10 pt-3">
      <a href="/" class="flex min-h-11 items-center gap-2.5 rounded-lg px-3 text-sm text-white/70 transition-colors hover:bg-white/6 hover:text-white">
        <ExternalLink class="size-4 shrink-0" aria-hidden="true" />
        Halaman depan
      </a>
      <div class="flex items-center justify-between gap-2 rounded-lg bg-[#1e2126] px-3 py-2">
        <div class="min-w-0">
          <p class="truncate text-sm font-semibold text-white">{session.user?.name}</p>
          <p class="text-xs text-white/55">{roleLabel[session.user?.role ?? ''] ?? session.user?.role}</p>
        </div>
        <button type="button" aria-label="Keluar" title="Keluar" class="grid size-11 shrink-0 place-items-center rounded-lg text-white/70 hover:bg-white/10 hover:text-white focus-visible:outline-white" onclick={leave}>
          <LogOut class="size-4" aria-hidden="true" />
        </button>
      </div>
    </div>
  </aside>

  <div class="min-w-0">
    <!-- Mobile Top Bar -->
    <header class="sticky top-0 z-20 flex min-h-14 items-center justify-between gap-3 border-b border-line bg-surface px-4 py-1.5 lg:hidden">
      <div class="flex min-w-0 items-center gap-2">
        <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-ink text-white">
          <Scissors class="size-3.5" aria-hidden="true" />
        </span>
        <p class="truncate text-sm font-bold text-ink">{session.company?.business_name}</p>
      </div>
      <BranchSwitcher />
    </header>

    <main class="mx-auto max-w-6xl px-4 pt-6 pb-28 lg:px-8 lg:pt-8 lg:pb-12">{@render children()}</main>
  </div>
</div>

<!-- Mobile Bottom Action Bar -->
<div class="fixed inset-x-0 bottom-0 z-30 flex gap-2 border-t border-line bg-surface p-2.5 lg:hidden">
  <button type="button" class="btn" onclick={() => menu.showModal()}><Menu class="size-4" aria-hidden="true" />Menu</button>
  <a class="btn btn-primary flex-1" href="/admin/kerja" onclick={(e) => link(e, '/admin/kerja')}>Catat hasil kerja</a>
</div>

<dialog bind:this={menu} aria-label="Menu bengkel" class="m-0 h-dvh max-h-none w-full max-w-none overflow-hidden bg-surface p-0 text-ink">
  <div class="flex h-dvh flex-col bg-surface">
    <div class="flex shrink-0 items-center justify-between gap-3 border-b border-line px-5 py-4">
      <p class="font-display text-2xl">{session.company?.business_name}</p>
      <button type="button" class="btn" onclick={() => menu.close()}><X class="size-4" aria-hidden="true" />Tutup</button>
    </div>
    <nav aria-label="Menu utama" class="flex-1 overflow-y-auto px-5 py-4">{@render navList(false)}</nav>
    <div class="grid shrink-0 gap-2 border-t border-line bg-surface px-5 py-3">
      <a href="/" class="btn justify-start"><ExternalLink class="size-4" aria-hidden="true" />Lihat halaman depan</a>
      <button type="button" class="btn justify-start text-bad" onclick={leave}><LogOut class="size-4" aria-hidden="true" />Keluar ({session.user?.name})</button>
    </div>
  </div>
</dialog>
