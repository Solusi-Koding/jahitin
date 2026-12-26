<script lang="ts">
  import { onMount, untrack, type Component } from 'svelte';
  import { arrive, navigate, router } from './lib/router.svelte';
  import { isManager, isOwner, loadCompany, restore, session } from './lib/session.svelte';
  import Entering from './components/Entering.svelte';
  import Toast from './components/Toast.svelte';
  import Site from './site/Site.svelte';
  import { siteTitle } from './site/state.svelte';

  type Loader = () => Promise<{ default: Component }>;

  const isAdmin = $derived(router.path === '/admin' || router.path.startsWith('/admin/'));
  const routes: [RegExp, Loader, (() => boolean)?][] = [
    [/^\/admin\/produksi$/, () => import('./pages/admin/BoardPage.svelte')],
    [/^\/admin\/pesanan$/, () => import('./pages/admin/OrdersPage.svelte')],
    [/^\/admin\/pesanan\/baru$/, () => import('./pages/admin/OrderFormPage.svelte')],
    [/^\/admin\/pesanan\/\d+\/ubah$/, () => import('./pages/admin/OrderFormPage.svelte')],
    [/^\/admin\/pesanan\/\d+$/, () => import('./pages/admin/OrderPage.svelte')],
    [/^\/admin\/permintaan$/, () => import('./pages/admin/RequestsPage.svelte')],
    [/^\/admin\/pelanggan$/, () => import('./pages/admin/CustomersPage.svelte')],
    [/^\/admin\/kerja$/, () => import('./pages/admin/WorkPage.svelte')],
    [/^\/admin\/bahan$/, () => import('./pages/admin/MaterialsPage.svelte')],
    [/^\/admin\/produk$/, () => import('./pages/admin/ProductsPage.svelte')],
    [/^\/admin\/upah$/, () => import('./pages/admin/WagesPage.svelte'), isManager],
    [/^\/admin\/kas$/, () => import('./pages/admin/CashPage.svelte')],
    [/^\/admin\/books$/, () => import('./pages/admin/BooksPage.svelte'), isManager],
    [/^\/admin\/settings$/, () => import('./pages/admin/SettingsPage.svelte'), isOwner],
  ];
  const today: Loader = () => import('./pages/admin/TodayPage.svelte');
  const page = $derived(routes.find(([pattern, , allowed]) => pattern.test(router.path) && (allowed?.() ?? true))?.[1] ?? today);
  let restored = false;

  onMount(() => {
    loadCompany().catch(() => {});
  });

  async function enter() {
    if (router.path !== '/admin/login' && !session.ready) await restore();
    // A failed download is reported by the page itself.
    await Promise.all(session.user ? [import('./components/AppShell.svelte'), router.path === '/admin/site' && isOwner() ? import('./site/editor/SiteEditor.svelte') : page()] : [import('./pages/admin/LoginPage.svelte')]).catch(() => {});
    await arrive();
    // Fetched while the password is being typed, so signing in opens the workspace at once.
    if (!session.user) Promise.all([import('./components/AppShell.svelte'), today()]).catch(() => {});
  }

  $effect(() => {
    if (router.entering) untrack(enter);
  });

  $effect(() => {
    if (isAdmin && !router.entering && router.path !== '/admin/login' && !session.ready && !restored) {
      restored = true;
      restore();
    }
  });

  $effect(() => {
    if (!session.ready || !isAdmin) return;
    if (!session.user && router.path !== '/admin/login') navigate('/admin/login', true);
    if (session.user && router.path === '/admin/login') navigate('/admin', true);
  });

  $effect(() => {
    if (session.company) document.title = isAdmin ? session.company.business_name : siteTitle() || `${session.company.business_name}: konveksi seragam, kaos, dan jaket`;
  });
</script>

<Toast />
{#if router.entering && !router.cold}<Entering />{/if}
{#if router.entering && router.cold}
  <Entering full />
{:else if router.path === '/admin/login' && !router.entering}
  {#await import('./pages/admin/LoginPage.svelte')}<Entering full />{:then login}<login.default />{/await}
{:else if isAdmin && !router.entering}
  {#if session.user && session.ready && router.path === '/admin/site' && isOwner()}
    {#await import('./site/editor/SiteEditor.svelte')}<Entering full />{:then editor}<editor.default />{:catch}<div role="alert"><p>Halaman gagal dimuat.</p><button class="btn" onclick={() => location.reload()}>Muat ulang</button></div>{/await}
  {:else if session.user && session.ready}
    {#await import('./components/AppShell.svelte')}<Entering full />{:then shell}
      <shell.default>
        {#key router.path}
          {#await page()}
            <Entering />
          {:then view}
            <view.default />
          {:catch}
            <div role="alert"><p>Halaman gagal dimuat.</p><button class="btn" onclick={() => location.reload()}>Muat ulang</button></div>
          {/await}
        {/key}
      </shell.default>
    {/await}
  {:else}
    <Entering full />
  {/if}
{:else if router.path.startsWith('/p/')}
  {#await import('./pages/public/TrackPage.svelte') then track}{#key router.path}<track.default />{/key}{/await}
{:else}
  <Site />
{/if}
