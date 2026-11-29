<script lang="ts">
  import '@mauzoretail/ui/tokens.css';
  import { Toaster, Icon } from '@mauzoretail/ui';
  import { onMount, untrack } from 'svelte';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { auth } from '#lib/auth.svelte.ts';
  import { sidebar, hrefFor, iconFor } from '#lib/shell/routes.svelte.ts';
  import { dashboard } from '#lib/dashboard.svelte.ts';
  import { onboarding } from '#lib/onboarding.ts';
  import { branch } from '#lib/branch.svelte.ts';
  import type { ProductRow } from '#lib/dashboard.svelte.ts';
  import { api } from '#lib/api.ts';

  let { children } = $props();
  const path = $derived(page.url.pathname);
  const publicPage = $derived(auth.isPublic(path));
  const wizardPage = $derived(path.startsWith('/onboarding'));
  // Till-only staff (pos.use but no dashboard perm) land on /pos, not the
  // dashboard they can't read.
  const cashierOnly = $derived(
    auth.can('pos.use') && !auth.can('dashboard.branch.view') && !auth.can('dashboard.owner.view'),
  );
  /** Null until the onboarding check resolves; false = wizard finished. */
  let needsWizard = $state<boolean | null>(null);
  let collapsed = $state(false);
  let userMenu = $state(false);

  // Header product search.
  let searchEl = $state<HTMLInputElement | null>(null);
  let query = $state('');
  let results = $state<ProductRow[]>([]);
  let searching = $state(false);
  let debounce: ReturnType<typeof setTimeout> | null = null;

  onMount(() => {
    auth.init();
    const key = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        searchEl?.focus();
      }
      if (e.key === 'Escape') {
        results = [];
        userMenu = false;
      }
    };
    window.addEventListener('keydown', key);
    return () => {
      window.removeEventListener('keydown', key);
      dashboard.stopPolling();
    };
  });

  // Auth guard: unauthenticated users go to /login, signed-in users landing on
  // /login go home. Public pages (invite accept, password reset) are exempt.
  // Tenants who have not finished onboarding always land in the wizard.
  $effect(() => {
    if (!auth.ready) return;
    if (!auth.token && !publicPage) goto(resolve('/login'));
    else if (auth.token && path === '/login') goto(resolve('/'));
    else if (auth.token && needsWizard === null) {
      void untrack(() =>
        onboarding
          .state()
          .then((st) => {
            needsWizard = !st.done;
            if (needsWizard && !wizardPage) goto(resolve('/onboarding'));
          })
          .catch(() => (needsWizard = false)),
      ); // 403/support actor — no wizard
    } else if (auth.token && needsWizard && !wizardPage) goto(resolve('/onboarding'));
    else if (auth.token && needsWizard === false && path === '/' && cashierOnly) goto(resolve('/pos'));
  });

  // Sidebar, dashboard and branch context load once the session is known,
  // reload on tenant switch; cleared on sign-out. untrack: the api client
  // reads branch.current for X-Branch-Id on every request — letting those
  // reads register here would make the loads' state writes re-trigger this
  // effect forever.
  $effect(() => {
    if (auth.ready && auth.token) {
      untrack(() => {
        void sidebar.load();
        void dashboard.load();
        void branch.load();
        dashboard.startPolling();
      });
    }
    if (auth.ready && !auth.token) {
      sidebar.sections = [];
      branch.clear();
      dashboard.stopPolling();
    }
  });

  function onSearch() {
    if (debounce) clearTimeout(debounce);
    const q = query.trim();
    if (q.length < 2) {
      results = [];
      return;
    }
    debounce = setTimeout(async () => {
      searching = true;
      try {
        const res = await api.get<ProductRow[]>('/api/v1/t/catalog/products', {
          query: { q, page_size: 6 },
        });
        results = Array.isArray(res) ? res : [];
      } catch {
        results = [];
      } finally {
        searching = false;
      }
    }, 250);
  }

  function submitSearch() {
    const q = query.trim();
    results = [];
    // eslint-disable-next-line svelte/no-navigation-without-resolve -- hrefFor() resolves it
    if (q) goto(hrefFor(`/catalog?q=${encodeURIComponent(q)}`));
  }

  const lowStock = $derived(dashboard.overview?.low_stock ?? 0);
  const initials = $derived(
    (auth.user?.name ?? '?')
      .split(' ')
      .map((w) => w[0])
      .slice(0, 2)
      .join('')
      .toUpperCase(),
  );
</script>

{#if !auth.ready}
  <div class="boot">Loading…</div>
{:else if publicPage || wizardPage}
  {@render children()}
{:else}
  <div class="shell" class:collapsed>
    <aside>
      <div class="brand">
        <span class="mark" aria-hidden="true">
          <svg viewBox="0 0 32 32" width="30" height="30">
            <rect width="32" height="32" rx="8" fill="#22c55e" />
            <path d="M9 11h14l-1.4 12a3 3 0 0 1-3 2.7h-5.2a3 3 0 0 1-3-2.7L9 11Z" fill="#fff" opacity=".92" />
            <path
              d="M12 11a4 4 0 0 1 8 0"
              fill="none"
              stroke="#22c55e"
              stroke-width="2.4"
              stroke-linecap="round"
            />
          </svg>
        </span>
        <div class="brand-txt">
          <b>MauzoRetail</b>
          <small>Sell • Manage • Grow</small>
        </div>
      </div>

      <nav>
        {#each sidebar.flat as e (e.path)}
          <!-- eslint-disable svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
          <a
            href={hrefFor(e.path)}
            class:active={e.path === '/' ? path === '/' : path.startsWith(e.path)}
            class:soon={e.soon}
            title={collapsed ? e.label : ''}
          >
            <Icon name={iconFor(e.icon)} size={18} strokeWidth={1.9} />
            <span class="lbl">{e.label}</span>
            {#if e.soon}<em>Soon</em>{/if}
          </a>
        {/each}
        <a href={hrefFor('/account')} class:soon={true} class="help">
          <Icon name="help" size={18} strokeWidth={1.9} />
          <span class="lbl">Help &amp; Support</span>
          <em>Soon</em>
        </a>
      </nav>

      <div class="side-bottom">
        {#if dashboard.mainBranch}
          <div class="tenant-card">
            <span class="tile"><Icon name="store" size={18} strokeWidth={1.8} /></span>
            <div>
              <b>{dashboard.mainBranch.name}</b>
              <small>{dashboard.locationLine || 'Kenya'}</small>
            </div>
          </div>
        {/if}
        <button class="user-card" onclick={() => (userMenu = !userMenu)}>
          <span class="avatar">{initials}<i class="dot"></i></span>
          <div class="u">
            <b>{auth.user?.name}</b>
            <small>{auth.user?.role_name ?? auth.user?.role}</small>
          </div>
          <Icon name="chevron-right" size={16} />
        </button>
        {#if userMenu}
          <div class="user-menu">
            <a href={hrefFor('/account')} onclick={() => (userMenu = false)}>Account</a>
            <button onclick={() => auth.logout()}>Sign out</button>
          </div>
        {/if}
      </div>
    </aside>

    <div class="main">
      <header>
        <button class="hamburger" onclick={() => (collapsed = !collapsed)} aria-label="Menu">
          <Icon name="menu" size={20} />
        </button>
        <div class="biz">
          <span class="mark small" aria-hidden="true">
            <svg viewBox="0 0 32 32" width="26" height="26">
              <rect width="32" height="32" rx="8" fill="#22c55e" />
              <path
                d="M9 11h14l-1.4 12a3 3 0 0 1-3 2.7h-5.2a3 3 0 0 1-3-2.7L9 11Z"
                fill="#fff"
                opacity=".92"
              />
              <path
                d="M12 11a4 4 0 0 1 8 0"
                fill="none"
                stroke="#22c55e"
                stroke-width="2.4"
                stroke-linecap="round"
              />
            </svg>
          </span>
          <div class="biz-txt">
            <b>
              {auth.user?.tenant?.name ?? 'Business'}
              <Icon name="check-circle" size={14} />
            </b>
            <small>{dashboard.locationLine || auth.user?.tenant?.slug || ''}</small>
          </div>
        </div>
        {#if auth.myTenants.length > 1}
          <select
            class="tenant-switch"
            value={auth.user?.tenant?.slug}
            onchange={(e) => auth.switchTenant(e.currentTarget.value)}
            aria-label="Switch business"
          >
            {#each auth.myTenants as t (t.slug)}
              <option value={t.slug}>{t.name}</option>
            {/each}
          </select>
        {/if}
        {#if branch.all.length > 1}
          <select
            class="tenant-switch"
            value={branch.current?.id ?? ''}
            onchange={(e) => branch.select(e.currentTarget.value)}
            aria-label="Working branch"
          >
            {#each branch.all as b (b.id)}
              <option value={b.id}>{b.name}</option>
            {/each}
          </select>
        {/if}

        <div class="search">
          <Icon name="search" size={16} />
          <input
            bind:this={searchEl}
            bind:value={query}
            oninput={onSearch}
            onkeydown={(e) => e.key === 'Enter' && submitSearch()}
            onblur={() => setTimeout(() => (results = []), 150)}
            placeholder="Search products, customers, or transactions…"
            aria-label="Search"
          />
          <kbd>Ctrl K</kbd>
          {#if results.length || searching}
            <div class="hits">
              {#each results as p (p.id)}
                <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
                <button
                  class="hit"
                  onmousedown={() => goto(hrefFor(`/catalog?q=${encodeURIComponent(p.sku)}`))}
                >
                  <Icon name="box" size={14} />
                  <span>{p.name}</span>
                  <small>{p.sku}</small>
                </button>
              {:else}
                {#if searching}<div class="hit muted">Searching…</div>{/if}
              {/each}
            </div>
          {/if}
        </div>

        <a class="bell" href={hrefFor('/catalog')} title="Low-stock alerts">
          <Icon name="bell" size={19} />
          {#if lowStock > 0}<i class="badge">{lowStock}</i>{/if}
        </a>
        <span class="kes" title="Currency">
          <svg viewBox="0 0 20 14" width="20" height="14" aria-hidden="true">
            <rect width="20" height="14" rx="2" fill="#000" />
            <rect y="4.6" width="20" height="4.6" fill="#bb1e10" />
            <rect y="9.4" width="20" height="4.6" fill="#006600" />
            <rect y="4" width="20" height=".7" fill="#fff" />
            <rect y="9.3" width="20" height=".7" fill="#fff" />
            <ellipse cx="10" cy="7" rx="2.1" ry="4.4" fill="#bb1e10" stroke="#fff" stroke-width=".7" />
          </svg>
          KES <Icon name="chevron-down" size={13} />
        </span>
        <span class="online" class:off={!dashboard.online}>
          <i></i>{dashboard.online ? 'Online' : 'Offline'}
        </span>
      </header>
      <main>{@render children()}</main>
    </div>
  </div>
{/if}
<Toaster />

<style>
  .boot {
    display: grid;
    place-items: center;
    min-height: 100vh;
    color: var(--color-text-muted, #64748b);
  }
  .shell {
    display: grid;
    grid-template-columns: 232px 1fr;
    min-height: 100vh;
  }
  .shell.collapsed {
    grid-template-columns: 68px 1fr;
  }
  .shell.collapsed .brand-txt,
  .shell.collapsed nav .lbl,
  .shell.collapsed nav em,
  .shell.collapsed .side-bottom {
    display: none;
  }
  aside {
    background: #0c1633;
    color: #b7c3dd;
    display: flex;
    flex-direction: column;
    position: sticky;
    top: 0;
    height: 100vh;
  }
  .brand {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    padding: 1rem 1.1rem 1.2rem;
  }
  .brand .mark {
    flex-shrink: 0;
    display: grid;
    place-items: center;
  }
  .brand-txt b {
    color: #fff;
    font-size: 1.05rem;
    display: block;
    line-height: 1.1;
  }
  .brand-txt small {
    color: #6b7aa0;
    font-size: 0.68rem;
    letter-spacing: 0.02em;
  }
  nav {
    flex: 1;
    overflow-y: auto;
    padding: 0 0.65rem;
  }
  nav a {
    display: flex;
    align-items: center;
    gap: 0.7rem;
    padding: 0.6rem 0.75rem;
    margin-bottom: 2px;
    border-radius: 9px;
    color: inherit;
    text-decoration: none;
    font-size: 0.88rem;
  }
  nav a:hover {
    background: rgb(255 255 255 / 6%);
    color: #fff;
  }
  nav a.active {
    background: #2456d6;
    color: #fff;
  }
  nav a.soon {
    opacity: 0.55;
  }
  nav a em {
    font-style: normal;
    font-size: 0.6rem;
    border: 1px solid currentColor;
    border-radius: 4px;
    padding: 0 4px;
    margin-left: auto;
  }
  nav a .lbl {
    flex: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .side-bottom {
    padding: 0.75rem 0.9rem 1rem;
    position: relative;
  }
  .tenant-card {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    background: rgb(255 255 255 / 6%);
    border-radius: 10px;
    padding: 0.6rem 0.7rem;
    margin-bottom: 0.6rem;
  }
  .tenant-card .tile {
    background: #2456d6;
    color: #fff;
    border-radius: 8px;
    width: 32px;
    height: 32px;
    display: grid;
    place-items: center;
    flex-shrink: 0;
  }
  .tenant-card b {
    color: #fff;
    font-size: 0.8rem;
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 130px;
  }
  .tenant-card small {
    color: #7f8cb1;
    font-size: 0.68rem;
  }
  .user-card {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    width: 100%;
    background: none;
    border: none;
    color: inherit;
    padding: 0.35rem 0.2rem;
    cursor: pointer;
    font: inherit;
    text-align: left;
  }
  .avatar {
    position: relative;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: #16a34a;
    color: #fff;
    display: grid;
    place-items: center;
    font-size: 0.75rem;
    font-weight: 700;
    flex-shrink: 0;
  }
  .avatar .dot {
    position: absolute;
    right: -1px;
    bottom: -1px;
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: #22c55e;
    border: 2px solid #0c1633;
  }
  .user-card .u {
    flex: 1;
    min-width: 0;
  }
  .user-card .u b {
    color: #fff;
    font-size: 0.8rem;
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .user-card .u small {
    color: #7f8cb1;
    font-size: 0.68rem;
  }
  .user-menu {
    position: absolute;
    bottom: calc(100% - 1rem);
    left: 0.9rem;
    right: 0.9rem;
    background: #16224a;
    border-radius: 10px;
    padding: 0.35rem;
    box-shadow: 0 8px 24px rgb(0 0 0 / 40%);
    z-index: 30;
  }
  .user-menu a,
  .user-menu button {
    display: block;
    width: 100%;
    padding: 0.55rem 0.7rem;
    border-radius: 7px;
    color: #dbe4f5;
    text-decoration: none;
    background: none;
    border: none;
    font: inherit;
    text-align: left;
    cursor: pointer;
    font-size: 0.85rem;
  }
  .user-menu a:hover,
  .user-menu button:hover {
    background: rgb(255 255 255 / 8%);
  }
  .main {
    background: #eef2f8;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  header {
    display: flex;
    align-items: center;
    gap: 0.9rem;
    padding: 0.6rem 1.4rem;
    background: #fff;
    border-bottom: 1px solid var(--color-border, #e2e8f0);
    position: sticky;
    top: 0;
    z-index: 20;
  }
  .hamburger {
    border: none;
    background: none;
    cursor: pointer;
    color: var(--color-text-muted, #64748b);
    padding: 0.3rem;
    display: grid;
    place-items: center;
  }
  .biz {
    display: flex;
    align-items: center;
    gap: 0.55rem;
    min-width: 0;
  }
  .biz-txt b {
    font-size: 0.9rem;
    display: flex;
    align-items: center;
    gap: 0.3rem;
    color: var(--color-text, #0f172a);
    white-space: nowrap;
  }
  .biz-txt b :global(svg) {
    color: #14b8a6;
  }
  .biz-txt small {
    color: var(--color-text-muted, #64748b);
    font-size: 0.72rem;
  }
  .tenant-switch {
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: var(--radius-md, 8px);
    padding: 0.25rem 0.5rem;
    background: #fff;
    font: inherit;
    font-size: 0.8rem;
    font-weight: 600;
  }
  .search {
    flex: 1;
    max-width: 460px;
    margin: 0 auto;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    background: #f1f5f9;
    border: 1px solid transparent;
    border-radius: 10px;
    padding: 0.45rem 0.7rem;
    color: var(--color-text-muted, #64748b);
    position: relative;
  }
  .search:focus-within {
    border-color: #2456d6;
    background: #fff;
  }
  .search input {
    flex: 1;
    border: none;
    background: none;
    outline: none;
    font: inherit;
    font-size: 0.85rem;
    min-width: 0;
  }
  .search kbd {
    font-size: 0.65rem;
    color: var(--color-text-muted, #64748b);
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 5px;
    padding: 0.1rem 0.35rem;
    background: #fff;
  }
  .hits {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    right: 0;
    background: #fff;
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: 10px;
    box-shadow: 0 10px 30px rgb(15 23 42 / 12%);
    padding: 0.3rem;
    z-index: 40;
  }
  .hit {
    display: flex;
    align-items: center;
    gap: 0.55rem;
    width: 100%;
    padding: 0.5rem 0.6rem;
    border: none;
    background: none;
    border-radius: 7px;
    font: inherit;
    font-size: 0.85rem;
    cursor: pointer;
    text-align: left;
    color: var(--color-text, #0f172a);
  }
  .hit:hover {
    background: #f1f5f9;
  }
  .hit small {
    margin-left: auto;
    color: var(--color-text-muted, #64748b);
  }
  .hit.muted {
    cursor: default;
    color: var(--color-text-muted, #64748b);
  }
  .bell {
    position: relative;
    color: var(--color-text-muted, #64748b);
    padding: 0.3rem;
    display: grid;
    place-items: center;
  }
  .bell .badge {
    position: absolute;
    top: -2px;
    right: -3px;
    background: #ef4444;
    color: #fff;
    font-size: 0.6rem;
    font-style: normal;
    font-weight: 700;
    min-width: 15px;
    height: 15px;
    border-radius: 8px;
    display: grid;
    place-items: center;
    padding: 0 3px;
  }
  .kes {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.82rem;
    font-weight: 600;
    color: var(--color-text, #0f172a);
  }
  .online {
    display: flex;
    align-items: center;
    gap: 0.45rem;
    background: #e9f9ef;
    color: #15803d;
    border-radius: 999px;
    padding: 0.35rem 0.8rem;
    font-size: 0.78rem;
    font-weight: 600;
  }
  .online i {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #22c55e;
  }
  .online.off {
    background: #fdecec;
    color: #b91c1c;
  }
  .online.off i {
    background: #ef4444;
  }
  main {
    padding: 1.4rem 1.6rem;
    flex: 1;
  }
</style>
