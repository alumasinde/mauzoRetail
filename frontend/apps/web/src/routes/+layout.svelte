<script lang="ts">
  import '@mauzoretail/ui/tokens.css';
  import { Toaster } from '@mauzoretail/ui';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { page } from '$app/state';
  import { auth } from '#lib/auth.svelte.ts';
  import { NAV, hrefFor } from '#lib/shell/routes.ts';

  let { children } = $props();
  const path = $derived(page.url.pathname);
  const publicPage = $derived(auth.isPublic(path));

  onMount(() => auth.init());

  // Auth guard: unauthenticated users go to /login, signed-in users landing on
  // /login go home. Public pages (invite accept, password reset) are exempt.
  $effect(() => {
    if (!auth.ready) return;
    if (!auth.token && !publicPage) goto(resolve('/login'));
    else if (auth.token && path === '/login') goto(resolve('/'));
  });
</script>

{#if !auth.ready}
  <div class="boot">Loading…</div>
{:else if publicPage}
  {@render children()}
{:else}
  <div class="shell">
    <aside>
      <div class="brand">Mauzo<span>Retail</span></div>
      <nav>
        {#each NAV as section (section.title)}
          <div class="section">{section.title}</div>
          {#each section.entries as e (e.path)}
            <!-- eslint-disable svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
            <a href={hrefFor(e.path)} class:active={path === e.path} class:soon={e.soon}>
              {e.label}{#if e.soon}<em>Soon</em>{/if}
            </a>
          {/each}
        {/each}
      </nav>
    </aside>
    <div class="main">
      <header>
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
        {:else}
          <span class="tenant">{auth.user?.tenant?.name ?? ''}</span>
        {/if}
        <div class="spacer"></div>
        <!-- eslint-disable svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
        <a class="acct" href={hrefFor('/account')}>{auth.user?.name}</a>
        <button class="logout" onclick={() => auth.logout()}>Sign out</button>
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
    grid-template-columns: 220px 1fr;
    min-height: 100vh;
  }
  aside {
    background: var(--navy, #0f1e33);
    color: #cbd5e1;
    padding: var(--space-4, 1rem) 0;
  }
  .brand {
    font-weight: 800;
    font-size: 1.15rem;
    color: #fff;
    padding: 0 var(--space-4, 1rem) var(--space-4, 1rem);
  }
  .brand span {
    color: var(--accent, #38bdf8);
  }
  .section {
    font-size: 0.7rem;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    opacity: 0.55;
    padding: var(--space-3, 0.75rem) var(--space-4, 1rem) var(--space-1, 0.25rem);
  }
  nav a {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: var(--space-2, 0.5rem) var(--space-4, 1rem);
    color: inherit;
    text-decoration: none;
    font-size: 0.9rem;
  }
  nav a.active,
  nav a:hover {
    background: rgb(255 255 255 / 8%);
    color: #fff;
  }
  nav a.soon {
    opacity: 0.5;
  }
  nav a em {
    font-style: normal;
    font-size: 0.65rem;
    opacity: 0.7;
    border: 1px solid currentColor;
    border-radius: 4px;
    padding: 0 4px;
  }
  .main {
    background: var(--bg, #f6f8fb);
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  header {
    display: flex;
    align-items: center;
    gap: var(--space-3, 0.75rem);
    padding: var(--space-3, 0.75rem) var(--space-5, 1.25rem);
    background: var(--color-surface, #fff);
    border-bottom: 1px solid var(--color-border, #e2e8f0);
  }
  .tenant {
    font-weight: 600;
  }
  .tenant-switch {
    border: 1px solid var(--color-border, #e2e8f0);
    border-radius: var(--radius-md, 8px);
    padding: var(--space-1, 0.25rem) var(--space-2, 0.5rem);
    background: var(--color-surface, #fff);
    font: inherit;
    font-weight: 600;
  }
  .spacer {
    flex: 1;
  }
  .acct {
    color: inherit;
    text-decoration: none;
    font-weight: 600;
  }
  .acct:hover {
    text-decoration: underline;
  }
  .logout {
    border: 1px solid var(--color-border, #e2e8f0);
    background: none;
    border-radius: var(--radius-md, 8px);
    padding: var(--space-1, 0.25rem) var(--space-3, 0.75rem);
    cursor: pointer;
    font: inherit;
    color: var(--color-text-muted, #64748b);
  }
  .logout:hover {
    color: var(--color-danger, #dc2626);
    border-color: var(--color-danger, #dc2626);
  }
  main {
    padding: var(--space-5, 1.25rem);
    flex: 1;
  }
</style>
