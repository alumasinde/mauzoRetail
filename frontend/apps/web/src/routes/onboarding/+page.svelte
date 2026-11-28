<script lang="ts">
  // Onboarding wizard — the new-tenant flow (guide.md §7). Eight steps map to
  // /t/onboarding endpoints; each save returns the full refreshed state, so
  // the UI never tracks completion client-side.
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  import { fly, fade } from 'svelte/transition';
  import { Button, TextField, Spinner, toast } from '@mauzoretail/ui';
  import { onboarding, type OnboardingState, type County, type Plan } from '#lib/onboarding.ts';

  const STEPS = [
    { n: 1, label: 'Business' },
    { n: 2, label: 'Profile' },
    { n: 3, label: 'Plan' },
    { n: 4, label: 'Modules' },
    { n: 5, label: 'Branch' },
    { n: 6, label: 'Team' },
    { n: 7, label: 'Preferences' },
    { n: 8, label: 'Terminal' },
  ];

  let st = $state<OnboardingState | null>(null);
  let counties = $state<County[]>([]);
  let step = $state(1);
  let busy = $state(false);
  let done = $state(false);

  // step forms
  let biz = $state({
    name: '',
    kra_pin: '',
    address: '',
    county_id: null as number | null,
    vat_registered: true,
  });
  let typeCode = $state('');
  let planID = $state('');
  let mods = $state<string[]>([]);
  let branch = $state({ code: 'HQ', name: '', county_id: null as number | null, location: '' });
  let team = $state({ email: '', first_name: '', last_name: '', role: 'manager' });
  let prefs = $state({ methods: ['cash', 'mpesa'] as string[], vat: 16, includeVat: true, paper: 80 });
  let terminalName = $state('Till 1');

  const typeProfiles = $derived(st?.profiles.filter((p) => p.business_type === typeCode) ?? []);
  const chosenProfile = $derived(typeProfiles.find((p) => p.is_default) ?? typeProfiles[0]);
  const planByID = $derived((id: string) => st?.plans.find((p) => p.id === id));

  onMount(async () => {
    try {
      [st, counties] = await Promise.all([onboarding.state(), onboarding.counties()]);
      if (st.done) {
        done = true;
        return;
      }
      step = Math.max(1, Math.min(8, st.step + 1));
      typeCode = st.business_type ?? '';
      mods = [...st.modules];
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Could not load setup');
    }
  });

  async function save(fn: () => Promise<OnboardingState>, next: number) {
    busy = true;
    try {
      st = await fn();
      step = next;
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Save failed');
    } finally {
      busy = false;
    }
  }

  function toggleMod(m: string) {
    mods = mods.includes(m) ? mods.filter((x) => x !== m) : [...mods, m];
  }
  function toggleMethod(m: string) {
    prefs.methods = prefs.methods.includes(m) ? prefs.methods.filter((x) => x !== m) : [...prefs.methods, m];
  }

  const METHODS = [
    { code: 'cash', label: 'Cash' },
    { code: 'mpesa', label: 'M-Pesa' },
    { code: 'card', label: 'Card' },
    { code: 'bank', label: 'Bank transfer' },
    { code: 'credit', label: 'Customer credit' },
  ];

  async function finish() {
    busy = true;
    try {
      st = await onboarding.complete();
      done = true;
      toast.success('Setup complete — welcome aboard!');
    } catch (e) {
      toast.error(e instanceof Error ? e.message : 'Could not finish setup');
    } finally {
      busy = false;
    }
  }

  function planFeatureLine(p: Plan): string {
    const bits = [`${p.modules.length} modules`];
    bits.push(p.max_branches ? `up to ${p.max_branches} branches` : 'unlimited branches');
    bits.push(p.max_users ? `${p.max_users} users` : 'unlimited users');
    return bits.join(' · ');
  }
</script>

<svelte:head><title>Set up your business — Mauzo Retail</title></svelte:head>

{#if !st}
  <div class="loading">
    <Spinner />
    <p>Preparing your setup…</p>
  </div>
{:else if done}
  <div class="done" in:fade>
    <div class="confetti">🎉</div>
    <h1>{st ? 'You are all set!' : 'Done'}</h1>
    <p>Your business profile, branch, payment methods and first till are ready.</p>
    <Button onclick={() => goto(resolve('/'))}>Open the back office</Button>
  </div>
{:else}
  <div class="wizard">
    <header>
      <span class="brand">Mauzo Retail</span>
      <h1>Let's set up your business</h1>
    </header>

    <ol class="stepper">
      {#each STEPS as s (s.n)}
        <li class:active={step === s.n} class:done={step > s.n}>
          <button
            class="step-btn"
            onclick={() => {
              if (s.n < step) step = s.n;
            }}
            disabled={s.n >= step}
          >
            <span class="dot">{step > s.n ? '✓' : s.n}</span>
            <span class="lbl">{s.label}</span>
          </button>
        </li>
      {/each}
    </ol>

    {#key step}
      <section class="card" in:fly={{ x: 30, duration: 220 }}>
        {#if step === 1}
          <h2>About your business</h2>
          <p class="sub">A few basics — used on receipts, invoices and KRA eTIMS.</p>
          <div class="grid">
            <TextField label="Business name" bind:value={biz.name} required hint="Shown on receipts" />
            <div class="field">
              <label for="county">County</label>
              <select id="county" bind:value={biz.county_id}>
                <option value={null}>Select county…</option>
                {#each counties as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
              </select>
            </div>
            <TextField label="KRA PIN" bind:value={biz.kra_pin} hint="e.g. A001234567Z — optional" />
            <TextField label="Address" bind:value={biz.address} hint="Street, town — optional" />
            <label class="check">
              <input type="checkbox" bind:checked={biz.vat_registered} />
              <span>VAT registered (16%)</span>
            </label>
          </div>
          <footer>
            <Button
              loading={busy}
              disabled={!biz.name.trim()}
              onclick={() =>
                save(
                  () =>
                    onboarding.business({
                      name: biz.name,
                      kra_pin: biz.kra_pin,
                      address: biz.address,
                      county_id: biz.county_id,
                      vat_registered: biz.vat_registered,
                    }),
                  2,
                )}
            >
              Continue
            </Button>
          </footer>
        {:else if step === 2}
          <h2>What do you sell?</h2>
          <p class="sub">
            Your profile seeds modules, categories and receipt defaults — you can change everything later.
          </p>
          <div class="types">
            {#each st.business_types as t (t.code)}
              {@const prof = st.profiles.find((p) => p.business_type === t.code && p.is_default)}
              <button class="type-card" class:sel={typeCode === t.code} onclick={() => (typeCode = t.code)}>
                <strong>{t.name}</strong>
                {#if prof}
                  <span class="muted">
                    {prof.definition.modules.length} modules · {prof.definition.categories.length} categories
                  </span>
                  <span class="cats">{prof.definition.categories.slice(0, 4).join(' · ')}</span>
                {/if}
              </button>
            {/each}
          </div>
          {#if chosenProfile}
            <p class="hint" in:fade>Profile: <b>{chosenProfile.name}</b></p>
          {/if}
          <footer>
            <Button variant="ghost" onclick={() => (step = 1)}>Back</Button>
            <Button
              loading={busy}
              disabled={!typeCode}
              onclick={() => save(() => onboarding.profile(chosenProfile!.id), 3)}
            >
              Continue
            </Button>
          </footer>
        {:else if step === 3}
          <h2>Choose a plan</h2>
          <p class="sub">Starts with a free trial — plans gate modules and limits, never features.</p>
          <div class="plans">
            {#each st.plans as p (p.id)}
              <button class="plan-card" class:sel={planID === p.id} onclick={() => (planID = p.id)}>
                <header>
                  <strong>{p.name}</strong>{#if p.name === 'Business'}<em>Popular</em>{/if}
                </header>
                <span class="price">
                  KES {Number(p.price_kes).toLocaleString()}<small>
                    /{p.billing_interval === 'monthly' ? 'mo' : 'yr'}
                  </small>
                </span>
                <span class="muted">{p.description}</span>
                <span class="feats">{planFeatureLine(p)}</span>
              </button>
            {/each}
          </div>
          <footer>
            <Button variant="ghost" onclick={() => (step = 2)}>Back</Button>
            <Button loading={busy} disabled={!planID} onclick={() => save(() => onboarding.plan(planID), 4)}>
              Continue
            </Button>
          </footer>
        {:else if step === 4}
          <h2>Modules</h2>
          <p class="sub">
            Your profile switched these on{#if planByID(planID)}
              &nbsp;— {planByID(planID)!.name} allows {planByID(planID)!.modules.length}{/if}. Toggle what you
            need.
          </p>
          <div class="chips">
            {#each mods.concat().sort() as m (m)}
              <button class="chip on" onclick={() => toggleMod(m)}>{m} ✓</button>
            {/each}
            {#each (chosenProfile?.definition.modules ?? []).filter((m) => !mods.includes(m)) as m (m)}
              <button class="chip" onclick={() => toggleMod(m)}>{m}</button>
            {/each}
          </div>
          <footer>
            <Button variant="ghost" onclick={() => (step = 3)}>Back</Button>
            <Button loading={busy} onclick={() => save(() => onboarding.modules(mods), 5)}>Continue</Button>
          </footer>
        {:else if step === 5}
          <h2>Your first branch</h2>
          <p class="sub">The main branch — a default “Main Store” stock location is created with it.</p>
          <div class="grid">
            <TextField
              label="Branch name"
              bind:value={branch.name}
              required
              hint="e.g. Head Office, Moi Avenue"
            />
            <TextField label="Code" bind:value={branch.code} required hint="Short code, e.g. HQ" />
            <div class="field">
              <label for="bcounty">County</label>
              <select id="bcounty" bind:value={branch.county_id}>
                <option value={null}>Select county…</option>
                {#each counties as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
              </select>
            </div>
            <TextField label="Location / address" bind:value={branch.location} hint="Optional" />
          </div>
          {#if st.branches.length}
            <p class="hint" in:fade>✓ {st.branches.map((b) => b.name).join(', ')} already added</p>
          {/if}
          <footer>
            <Button variant="ghost" onclick={() => (step = 4)}>Back</Button>
            <Button
              loading={busy}
              disabled={!branch.name.trim() || !branch.code.trim()}
              onclick={() =>
                save(
                  () =>
                    onboarding.branch({
                      code: branch.code,
                      name: branch.name,
                      county_id: branch.county_id,
                      location: branch.location,
                    }),
                  6,
                )}
            >
              {st.branches.length ? 'Add another & continue' : 'Continue'}
            </Button>
          </footer>
        {:else if step === 6}
          <h2>Invite your team</h2>
          <p class="sub">Optional — email an invite link to a manager or cashier. You can add staff later.</p>
          <div class="grid">
            <TextField label="Email" type="email" bind:value={team.email} hint="Leave empty to skip" />
            <TextField label="First name" bind:value={team.first_name} />
            <TextField label="Last name" bind:value={team.last_name} />
            <div class="field">
              <label for="role">Role</label>
              <select id="role" bind:value={team.role}>
                <option value="manager">Manager</option>
                <option value="cashier">Cashier</option>
                <option value="storekeeper">Storekeeper</option>
                <option value="accountant">Accountant</option>
              </select>
            </div>
          </div>
          <footer>
            <Button variant="ghost" onclick={() => (step = 5)}>Back</Button>
            <Button loading={busy} onclick={() => save(() => onboarding.team(team.email ? team : {}), 7)}>
              {team.email ? 'Send invite & continue' : 'Skip'}
            </Button>
          </footer>
        {:else if step === 7}
          <h2>Payments & tax</h2>
          <p class="sub">How you get paid and how prices carry VAT. All editable later in Settings.</p>
          <div class="field">
            <span class="flabel">Payment methods</span>
            <div class="chips">
              {#each METHODS as m (m.code)}
                <button
                  class="chip"
                  class:on={prefs.methods.includes(m.code)}
                  onclick={() => toggleMethod(m.code)}
                >
                  {m.label}{prefs.methods.includes(m.code) ? ' ✓' : ''}
                </button>
              {/each}
            </div>
          </div>
          <div class="grid">
            <div class="field">
              <label for="vat">Default VAT rate</label>
              <select id="vat" bind:value={prefs.vat}>
                <option value={16}>16%</option>
                <option value={0}>0% (exempt)</option>
              </select>
            </div>
            <div class="field">
              <label for="paper">Receipt paper</label>
              <select id="paper" bind:value={prefs.paper}>
                <option value={80}>80 mm</option>
                <option value={58}>58 mm</option>
              </select>
            </div>
            <label class="check">
              <input type="checkbox" bind:checked={prefs.includeVat} />
              <span>Prices include VAT</span>
            </label>
          </div>
          <footer>
            <Button variant="ghost" onclick={() => (step = 6)}>Back</Button>
            <Button
              loading={busy}
              onclick={() =>
                save(
                  () =>
                    onboarding.preferences({
                      'payments.methods': prefs.methods,
                      'tax.default_rate': prefs.vat,
                      'tax.prices_include_vat': prefs.includeVat,
                      'receipt.paper_width': prefs.paper,
                    }),
                  8,
                )}
            >
              Continue
            </Button>
          </footer>
        {:else if step === 8}
          <h2>Your first till</h2>
          <p class="sub">Register a POS terminal — the web till at /pos or the MauzoRetailPOS app.</p>
          <div class="grid">
            <TextField
              label="Terminal name"
              bind:value={terminalName}
              required
              hint="e.g. Till 1, Front Counter"
            />
          </div>
          {#if st.terminals.length}
            <p class="hint" in:fade>✓ {st.terminals.map((t) => t.name).join(', ')} registered</p>
          {/if}
          <footer>
            <Button variant="ghost" onclick={() => (step = 7)}>Back</Button>
            <Button
              variant="secondary"
              loading={busy}
              disabled={!terminalName.trim() || !st.branches.length}
              onclick={() => save(() => onboarding.terminal(st!.branches[0]!.id, terminalName), 8)}
            >
              Add terminal
            </Button>
            <Button disabled={!st.terminals.length} onclick={finish}>Finish setup</Button>
          </footer>
        {/if}
      </section>
    {/key}
  </div>
{/if}

<style>
  .loading {
    display: grid;
    place-items: center;
    gap: 1rem;
    min-height: 60vh;
    color: var(--text-muted, #64748b);
  }
  .wizard {
    max-width: 860px;
    margin: 0 auto;
    padding: 2.5rem 1.25rem 4rem;
  }
  header {
    text-align: center;
    margin-bottom: 2rem;
  }
  .brand {
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    font-size: 0.75rem;
    color: var(--primary, #2563eb);
  }
  h1 {
    margin: 0.25rem 0 0;
    font-size: 1.6rem;
  }
  .stepper {
    display: flex;
    gap: 0.25rem;
    list-style: none;
    padding: 0;
    margin: 0 0 1.75rem;
    justify-content: center;
    flex-wrap: wrap;
  }
  .stepper li {
    font-size: 0.7rem;
    color: var(--text-muted, #64748b);
  }
  .step-btn {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.3rem;
    padding: 0.4rem 0.6rem;
    border-radius: 0.5rem;
    border: 0;
    background: none;
    font: inherit;
    color: inherit;
    min-width: 64px;
  }
  .step-btn:disabled {
    cursor: default;
  }
  .step-btn:not(:disabled) {
    cursor: pointer;
  }
  .step-btn:not(:disabled):hover {
    background: var(--surface-2, #f1f5f9);
  }
  .stepper li.done {
    color: var(--text, #0f172a);
  }
  .stepper li.active {
    color: var(--text, #0f172a);
    font-weight: 600;
  }
  .dot {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    display: grid;
    place-items: center;
    font-size: 0.75rem;
    background: var(--surface-2, #e2e8f0);
  }
  .active .dot {
    background: var(--primary, #2563eb);
    color: #fff;
  }
  .done .dot {
    background: var(--success, #16a34a);
    color: #fff;
  }
  .card {
    background: var(--surface, #fff);
    border: 1px solid var(--border, #e2e8f0);
    border-radius: 1rem;
    padding: 1.75rem 2rem 1.5rem;
    box-shadow: 0 8px 30px rgb(15 23 42 / 0.06);
  }
  h2 {
    margin: 0 0 0.25rem;
    font-size: 1.2rem;
  }
  .sub {
    color: var(--text-muted, #64748b);
    margin: 0 0 1.4rem;
    font-size: 0.9rem;
  }
  .grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 0.9rem 1.25rem;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
  }
  .field > label,
  .flabel {
    font-size: 0.8rem;
    font-weight: 600;
    color: var(--text-muted, #475569);
  }
  select {
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border, #cbd5e1);
    border-radius: 0.5rem;
    background: #fff;
    font-size: 0.9rem;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.9rem;
    margin-top: 0.4rem;
  }
  .types,
  .plans {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 0.9rem;
  }
  .type-card,
  .plan-card {
    text-align: left;
    border: 1.5px solid var(--border, #e2e8f0);
    border-radius: 0.75rem;
    padding: 1rem 1.1rem;
    background: #fff;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    transition:
      border-color 0.15s,
      box-shadow 0.15s,
      transform 0.12s;
  }
  .type-card:hover,
  .plan-card:hover {
    transform: translateY(-1px);
    box-shadow: 0 6px 18px rgb(15 23 42 / 0.08);
  }
  .type-card.sel,
  .plan-card.sel {
    border-color: var(--primary, #2563eb);
    box-shadow: 0 0 0 3px rgb(37 99 235 / 0.15);
  }
  .muted {
    color: var(--text-muted, #64748b);
    font-size: 0.78rem;
  }
  .cats {
    font-size: 0.72rem;
    color: var(--text-muted, #94a3b8);
  }
  .plan-card header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .plan-card em {
    font-style: normal;
    font-size: 0.65rem;
    background: var(--primary, #2563eb);
    color: #fff;
    padding: 0.1rem 0.45rem;
    border-radius: 999px;
  }
  .price {
    font-size: 1.25rem;
    font-weight: 700;
  }
  .price small {
    font-size: 0.75rem;
    font-weight: 400;
    color: var(--text-muted, #64748b);
  }
  .feats {
    font-size: 0.75rem;
    color: var(--text-muted, #64748b);
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 0.45rem;
  }
  .chip {
    border: 1.5px solid var(--border, #cbd5e1);
    background: #fff;
    border-radius: 999px;
    padding: 0.35rem 0.8rem;
    font-size: 0.8rem;
    cursor: pointer;
    transition: all 0.12s;
  }
  .chip.on {
    border-color: var(--primary, #2563eb);
    background: rgb(37 99 235 / 0.08);
    color: var(--primary, #1d4ed8);
    font-weight: 600;
  }
  .hint {
    font-size: 0.82rem;
    color: var(--success, #15803d);
    margin: 0.9rem 0 0;
  }
  footer {
    display: flex;
    justify-content: flex-end;
    gap: 0.6rem;
    margin-top: 1.6rem;
    padding-top: 1.1rem;
    border-top: 1px solid var(--border, #eef2f7);
  }
  .done {
    display: grid;
    place-items: center;
    gap: 0.75rem;
    min-height: 70vh;
    text-align: center;
  }
  .confetti {
    font-size: 3rem;
  }
  @media (max-width: 640px) {
    .grid {
      grid-template-columns: 1fr;
    }
    .card {
      padding: 1.25rem;
    }
    .stepper .lbl {
      display: none;
    }
  }
</style>
