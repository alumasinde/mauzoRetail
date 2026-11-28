<script lang="ts">
  import { SvelteDate } from 'svelte/reactivity';
  import { Icon, DonutChart, Sparkline } from '@mauzoretail/ui';
  import type { DonutSlice } from '@mauzoretail/ui';
  import { auth } from '#lib/auth.svelte.ts';
  import { hrefFor } from '#lib/shell/routes.svelte.ts';
  import { dashboard, ago, kes, type ActivityRow } from '#lib/dashboard.svelte.ts';

  // ── Sales metrics ─────────────────────────────────────────────────────────
  // Truthful zeros until the sales module (Phase 7) provides real series; the
  // card then renders the same shape from a dashboard endpoint (Phase 12).
  interface SalesKpis {
    sales: number;
    orders: number;
    profit: number;
    delta_sales: number | null;
    delta_orders: number | null;
    delta_profit: number | null;
    sales_series: number[];
    profit_series: number[];
  }
  const kpis: SalesKpis = {
    sales: 0,
    orders: 0,
    profit: 0,
    delta_sales: null,
    delta_orders: null,
    delta_profit: null,
    sales_series: [],
    profit_series: [],
  };

  let range = $state<7 | 30 | 90>(7);

  const greeting = $derived.by(() => {
    const h = new Date().getHours();
    return h < 12 ? 'Good morning' : h < 17 ? 'Good afternoon' : 'Good evening';
  });
  const firstName = $derived(auth.user?.name?.split(' ')[0] ?? '');

  const lowStock = $derived(dashboard.overview?.low_stock ?? 0);

  // Donut: real product share per category (categories carry product_count).
  const catSlices = $derived<DonutSlice[]>(
    dashboard.categories
      .filter((c) => c.product_count > 0)
      .sort((a, b) => b.product_count - a.product_count)
      .slice(0, 5)
      .map((c) => ({ label: c.name, value: c.product_count })),
  );
  const catTotal = $derived(catSlices.reduce((s, x) => s + x.value, 0));

  // Dual-series chart geometry (640×220 viewBox).
  const W = 640;
  const H = 220;
  const PAD = { top: 14, right: 14, bottom: 26, left: 44 };
  const series = $derived.by(() => {
    const days = range;
    const labels: string[] = [];
    const now = new SvelteDate();
    for (let i = days - 1; i >= 0; i--) {
      const d = new SvelteDate(now);
      d.setDate(d.getDate() - i);
      labels.push(
        days <= 7
          ? `${['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'][d.getDay()]} ${d.getDate()}/${d.getMonth() + 1}`
          : `${d.getDate()}/${d.getMonth() + 1}`,
      );
    }
    const sales = kpis.sales_series.slice(-days);
    const profit = kpis.profit_series.slice(-days);
    const max = Math.max(1, ...sales, ...profit);
    const x = (i: number) => PAD.left + (i * (W - PAD.left - PAD.right)) / Math.max(1, days - 1);
    const y = (v: number) => PAD.top + (H - PAD.top - PAD.bottom) * (1 - v / max);
    const path = (vals: number[]) =>
      vals.length ? vals.map((v, i) => `${i ? 'L' : 'M'}${x(i)} ${y(v)}`).join(' ') : '';
    return { labels, sales, profit, salesPath: path(sales), profitPath: path(profit), max, x, y };
  });

  // Quick actions — only working routes navigate; the rest show "Soon".
  const actions = [
    { label: 'New Sale', hint: 'F1', icon: 'cart', to: '/pos', color: '#2456d6' },
    { label: 'Add Product', icon: 'box', to: '/catalog', color: '#16a34a' },
    { label: 'New Purchase', icon: 'truck', to: '', color: '#7c3aed' },
    { label: 'Add Customer', icon: 'users', to: '', color: '#ea580c' },
    { label: 'View Reports', icon: 'chart', to: '', color: '#2563eb' },
    { label: 'Import Stock', icon: 'upload', to: '/catalog', color: '#7c3aed' },
    { label: 'Settings', icon: 'cog', to: '/settings', color: '#475569' },
    { label: 'Get Help', icon: 'help', to: '', color: '#0e7490' },
  ];

  function activityView(a: ActivityRow): { icon: string; text: string } {
    const target = a.entity_id || a.entity_type;
    switch (a.action) {
      case 'catalog.product.create':
        return { icon: 'box', text: `Product added: ${target}` };
      case 'catalog.product.update':
        return { icon: 'pencil', text: `Product updated: ${target}` };
      case 'catalog.product.archive':
        return { icon: 'trash', text: `Product archived: ${target}` };
      case 'settings.module.enable':
        return { icon: 'puzzle', text: `Module enabled: ${target}` };
      case 'settings.module.disable':
        return { icon: 'puzzle', text: `Module disabled: ${target}` };
      case 'users.member.invite':
        return { icon: 'user-check', text: `Team invite sent: ${target}` };
      case 'approvals.policy.manage':
        return { icon: 'shield', text: `Approval policy set: ${target}` };
      default:
        return { icon: 'clock', text: `${a.action.replaceAll('.', ' ')} — ${target}` };
    }
  }
</script>

<!-- Hero banner: greeting over the Nairobi skyline -->
<section class="hero">
  <svg class="sky" viewBox="0 0 1200 220" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
    <defs>
      <linearGradient id="sky" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stop-color="#1e2a5e" />
        <stop offset="55%" stop-color="#4a3d8f" />
        <stop offset="100%" stop-color="#d76d77" />
      </linearGradient>
    </defs>
    <rect width="1200" height="220" fill="url(#sky)" />
    <circle cx="980" cy="52" r="26" fill="#ffe9b0" opacity=".9" />
    <g fill="#141b3d">
      <rect x="40" y="110" width="46" height="110" />
      <rect x="110" y="80" width="34" height="140" />
      <rect x="160" y="130" width="56" height="90" />
      <rect x="236" y="95" width="40" height="125" />
      <rect x="300" y="140" width="30" height="80" />
      <rect x="350" y="70" width="52" height="150" />
      <rect x="360" y="50" width="32" height="24" />
      <rect x="424" y="120" width="44" height="100" />
      <rect x="492" y="90" width="30" height="130" />
      <rect x="546" y="135" width="60" height="85" />
      <rect x="626" y="105" width="38" height="115" />
      <rect x="690" y="60" width="44" height="160" />
      <rect x="700" y="40" width="24" height="24" />
      <rect x="760" y="125" width="52" height="95" />
      <rect x="836" y="100" width="36" height="120" />
      <rect x="896" y="140" width="48" height="80" />
      <rect x="968" y="115" width="34" height="105" />
      <rect x="1026" y="85" width="50" height="135" />
      <rect x="1100" y="130" width="42" height="90" />
    </g>
    <g fill="#ffd98a" opacity=".55">
      <rect x="118" y="95" width="4" height="4" /><rect x="130" y="95" width="4" height="4" />
      <rect x="118" y="110" width="4" height="4" /><rect x="360" y="85" width="4" height="4" />
      <rect x="374" y="85" width="4" height="4" /><rect x="388" y="85" width="4" height="4" />
      <rect x="360" y="105" width="4" height="4" /><rect x="700" y="75" width="4" height="4" />
      <rect x="714" y="75" width="4" height="4" /><rect x="700" y="95" width="4" height="4" />
      <rect x="1036" y="100" width="4" height="4" /><rect x="1050" y="100" width="4" height="4" />
    </g>
  </svg>
  <div class="hero-txt">
    <h1>{greeting}{firstName ? `, ${firstName}` : ''}! 👋</h1>
    <p>Here's what's happening in your store today.</p>
  </div>
  <span class="date-chip">
    <Icon name="calendar" size={14} /> Today <Icon name="chevron-down" size={12} />
  </span>
</section>

<!-- KPI cards -->
<section class="kpis">
  <div class="kpi blue">
    <div>
      <span class="tile"><Icon name="cart" size={20} strokeWidth={1.8} /></span>
      <p class="k-label">Total Sales</p>
      <p class="k-value">{kes(kpis.sales)}</p>
      {#if kpis.delta_sales !== null}
        <p class="k-delta">↑ {kpis.delta_sales}%</p>
      {:else}
        <p class="k-note">No sales yet</p>
      {/if}
    </div>
    <Sparkline values={series.sales.length ? series.sales : [0, 0, 0, 0]} width={110} height={40} />
  </div>
  <div class="kpi green">
    <div>
      <span class="tile"><Icon name="box" size={20} strokeWidth={1.8} /></span>
      <p class="k-label">Total Orders</p>
      <p class="k-value">{kpis.orders}</p>
      {#if kpis.delta_orders !== null}
        <p class="k-delta">↑ {kpis.delta_orders}%</p>
      {:else}
        <p class="k-note">No orders yet</p>
      {/if}
    </div>
    <Sparkline values={series.sales.length ? series.sales : [0, 0, 0, 0]} width={110} height={40} />
  </div>
  <div class="kpi orange">
    <div>
      <span class="tile"><Icon name="banknote" size={20} strokeWidth={1.8} /></span>
      <p class="k-label">Profit Today</p>
      <p class="k-value">{kes(kpis.profit)}</p>
      {#if kpis.delta_profit !== null}
        <p class="k-delta">↑ {kpis.delta_profit}%</p>
      {:else}
        <p class="k-note">No profit yet</p>
      {/if}
    </div>
    <Sparkline values={series.profit.length ? series.profit : [0, 0, 0, 0]} width={110} height={40} />
  </div>
  <div class="kpi purple" class:warn={lowStock > 0}>
    <div>
      <span class="tile"><Icon name="alert" size={20} strokeWidth={1.8} /></span>
      <p class="k-label">Low Stock Items</p>
      <p class="k-value">{lowStock}</p>
      {#if lowStock > 0}
        <p class="k-warn"><Icon name="alert" size={11} /> Needs Attention</p>
      {:else}
        <p class="k-ok">All stocked</p>
      {/if}
    </div>
    <Sparkline
      values={dashboard.overview?.trend_low_stock?.slice(-10) ?? [0, 0, 0, 0]}
      width={110}
      height={40}
    />
  </div>
</section>

<!-- Charts row -->
<section class="row">
  <div class="card grow">
    <div class="card-head">
      <h2><Icon name="chart" size={17} /> Sales Overview</h2>
      <div class="legend">
        <i class="dot blue"></i> Sales
        <i class="dot green"></i> Profit
      </div>
      <div class="tabs">
        {#each [7, 30, 90] as d (d)}
          <button class:active={range === d} onclick={() => (range = d as 7 | 30 | 90)}>{d} Days</button>
        {/each}
      </div>
      <button class="icon-btn" aria-label="Expand"><Icon name="arrows" size={15} /></button>
    </div>
    {#if series.sales.length === 0}
      <div class="empty-chart">
        <Icon name="chart" size={34} strokeWidth={1.4} />
        <p>No sales yet — the first sale draws this curve.</p>
      </div>
    {:else}
      <svg viewBox="0 0 {W} {H}" class="chart">
        {#each [0, 0.25, 0.5, 0.75, 1] as f (f)}
          <line
            x1={PAD.left}
            x2={W - PAD.right}
            y1={series.y(f * series.max)}
            y2={series.y(f * series.max)}
            class="grid"
          />
        {/each}
        {#each series.labels as l, i (i)}
          {#if i % Math.ceil(series.labels.length / 7) === 0}
            <text x={series.x(i)} y={H - 8} text-anchor="middle" class="axis">{l}</text>
          {/if}
        {/each}
        <path d={series.salesPath} fill="none" stroke="#2456d6" stroke-width="2.5" />
        <path d={series.profitPath} fill="none" stroke="#16a34a" stroke-width="2.5" />
      </svg>
    {/if}
  </div>
  <div class="card donut">
    <div class="card-head">
      <h2><Icon name="dashboard" size={17} /> Products by Category</h2>
    </div>
    {#if catTotal > 0}
      <DonutChart
        slices={catSlices}
        centerValue={String(catTotal)}
        centerLabel="products"
        label="Products by category"
      />
    {:else}
      <div class="empty-chart small">
        <Icon name="tags" size={30} strokeWidth={1.4} />
        <p>Add categories and products to see the split.</p>
      </div>
    {/if}
  </div>
</section>

<!-- Bottom row -->
<section class="row three">
  <div class="card">
    <div class="card-head">
      <h2><Icon name="sparkle" size={17} /> Quick Actions</h2>
    </div>
    <div class="qa-grid">
      {#each actions as a (a.label)}
        {#if a.to}
          <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
          <a class="qa" href={hrefFor(a.to)} style="--qa:{a.color}">
            <span class="qa-tile"><Icon name={a.icon} size={18} /></span>
            <span class="qa-label">
              {a.label}{#if a.hint}<small>({a.hint})</small>{/if}
            </span>
          </a>
        {:else}
          <span class="qa soon" style="--qa:{a.color}">
            <span class="qa-tile"><Icon name={a.icon} size={18} /></span>
            <span class="qa-label">{a.label}<small>Soon</small></span>
          </span>
        {/if}
      {/each}
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <h2><Icon name="clock" size={17} /> Recent Activities</h2>
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
      <a class="view-all" href={hrefFor('/audit')}>View All →</a>
    </div>
    <ul class="feed">
      {#each dashboard.activities.slice(0, 6) as a (a.id)}
        {@const v = activityView(a)}
        <li>
          <span class="feed-ico"><Icon name={v.icon} size={15} /></span>
          <div>
            <p>{v.text}</p>
            <small>{ago(a.created_at)}</small>
          </div>
        </li>
      {:else}
        <li class="muted">Activity appears here as the team works.</li>
      {/each}
    </ul>
  </div>

  <div class="card">
    <div class="card-head">
      <h2><Icon name="star" size={17} /> Top Selling Products</h2>
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- hrefFor() resolves it -->
      <a class="view-all" href={hrefFor('/catalog')}>View All →</a>
    </div>
    <ul class="tops">
      {#each dashboard.products.slice(0, 4) as p (p.id)}
        <li>
          <span class="prod-ico"><Icon name="box" size={16} /></span>
          <div class="prod-txt">
            <b>{p.name}</b>
            <small>0 sold</small>
          </div>
          <Sparkline values={[0, 0, 0, 0]} width={52} height={22} />
        </li>
      {:else}
        <li class="muted">Best sellers appear once sales begin.</li>
      {/each}
    </ul>
  </div>
</section>

<style>
  /* ── hero ─────────────────────────────────────────── */
  .hero {
    position: relative;
    border-radius: 16px;
    overflow: hidden;
    padding: 2rem 2.2rem 3rem;
    margin-bottom: -3.4rem;
    color: #fff;
    min-height: 150px;
  }
  .sky {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }
  .hero-txt {
    position: relative;
  }
  .hero-txt h1 {
    margin: 0;
    font-size: 1.6rem;
    text-shadow: 0 1px 8px rgb(0 0 0 / 35%);
  }
  .hero-txt p {
    margin: 0.3rem 0 0;
    opacity: 0.9;
    font-size: 0.95rem;
  }
  .date-chip {
    position: absolute;
    top: 1.4rem;
    right: 1.4rem;
    display: flex;
    align-items: center;
    gap: 0.4rem;
    background: rgb(255 255 255 / 92%);
    color: #1e293b;
    border-radius: 9px;
    padding: 0.45rem 0.8rem;
    font-size: 0.8rem;
    font-weight: 600;
  }

  /* ── KPI cards ────────────────────────────────────── */
  .kpis {
    position: relative;
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1rem;
    margin-bottom: 1rem;
  }
  .kpi {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-radius: 14px;
    padding: 1.1rem 1.2rem;
    box-shadow: 0 1px 3px rgb(15 23 42 / 8%);
  }
  .kpi.blue {
    background: #dce8ff;
  }
  .kpi.green {
    background: #dcf5e3;
  }
  .kpi.orange {
    background: #ffe9cf;
  }
  .kpi.purple {
    background: #eadffe;
  }
  .kpi.blue .tile {
    color: #2456d6;
  }
  .kpi.green .tile {
    color: #16a34a;
  }
  .kpi.orange .tile {
    color: #ea580c;
  }
  .kpi.purple .tile {
    color: #7c3aed;
  }
  .kpi .tile {
    background: #fff;
    border-radius: 10px;
    width: 38px;
    height: 38px;
    display: grid;
    place-items: center;
    margin-bottom: 0.5rem;
  }
  .k-label {
    margin: 0;
    font-size: 0.78rem;
    color: #475569;
    font-weight: 600;
  }
  .k-value {
    margin: 0.1rem 0;
    font-size: 1.35rem;
    font-weight: 800;
    color: #0f172a;
  }
  .k-delta {
    margin: 0;
    font-size: 0.75rem;
    color: #16a34a;
    font-weight: 700;
  }
  .k-note {
    margin: 0;
    font-size: 0.72rem;
    color: #64748b;
  }
  .k-warn {
    margin: 0;
    font-size: 0.72rem;
    color: #dc2626;
    font-weight: 700;
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }
  .k-ok {
    margin: 0;
    font-size: 0.72rem;
    color: #16a34a;
    font-weight: 700;
  }
  .kpi :global(.spark) {
    color: rgb(15 23 42 / 30%);
    align-self: flex-end;
  }

  /* ── cards ────────────────────────────────────────── */
  .row {
    display: grid;
    grid-template-columns: 2fr 1fr;
    gap: 1rem;
    margin-bottom: 1rem;
  }
  .row.three {
    grid-template-columns: 1fr 1.2fr 1fr;
  }
  @media (max-width: 1100px) {
    .row,
    .row.three,
    .kpis {
      grid-template-columns: 1fr 1fr;
    }
  }
  @media (max-width: 760px) {
    .row,
    .row.three,
    .kpis {
      grid-template-columns: 1fr;
    }
  }
  .card {
    background: #fff;
    border: 1px solid var(--color-border, #e6ebf3);
    border-radius: 14px;
    padding: 1.1rem 1.2rem;
    min-width: 0;
  }
  .card-head {
    display: flex;
    align-items: center;
    gap: 0.8rem;
    margin-bottom: 0.8rem;
  }
  .card-head h2 {
    margin: 0;
    font-size: 0.95rem;
    display: flex;
    align-items: center;
    gap: 0.45rem;
    color: #1e293b;
  }
  .view-all {
    margin-left: auto;
    font-size: 0.78rem;
    color: #2456d6;
    text-decoration: none;
    font-weight: 600;
  }
  .legend {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.75rem;
    color: #64748b;
  }
  .legend .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    display: inline-block;
    margin-left: 0.7rem;
  }
  .legend .dot.blue {
    background: #2456d6;
  }
  .legend .dot.green {
    background: #16a34a;
  }
  .tabs {
    margin-left: auto;
    display: flex;
    background: #f1f5f9;
    border-radius: 8px;
    padding: 2px;
  }
  .tabs button {
    border: none;
    background: none;
    font: inherit;
    font-size: 0.72rem;
    font-weight: 600;
    color: #64748b;
    padding: 0.3rem 0.6rem;
    border-radius: 6px;
    cursor: pointer;
  }
  .tabs button.active {
    background: #2456d6;
    color: #fff;
  }
  .icon-btn {
    border: none;
    background: none;
    color: #64748b;
    cursor: pointer;
    padding: 0.2rem;
  }
  .chart {
    width: 100%;
    height: auto;
  }
  .grid {
    stroke: #e6ebf3;
    stroke-dasharray: 3 4;
  }
  .axis {
    fill: #94a3b8;
    font-size: 10px;
  }
  .empty-chart {
    height: 210px;
    display: grid;
    place-content: center;
    text-align: center;
    gap: 0.6rem;
    color: #94a3b8;
  }
  .empty-chart.small {
    height: 170px;
  }
  .empty-chart p {
    margin: 0;
    font-size: 0.85rem;
    max-width: 240px;
  }

  /* ── quick actions ────────────────────────────────── */
  .qa-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 0.6rem;
  }
  .qa {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.45rem;
    background: #f8fafc;
    border: 1px solid #eef2f7;
    border-radius: 10px;
    padding: 0.8rem 0.4rem;
    text-decoration: none;
    color: #1e293b;
    font-size: 0.72rem;
    font-weight: 600;
    text-align: center;
  }
  .qa:hover {
    border-color: var(--qa, #2456d6);
  }
  .qa-tile {
    width: 34px;
    height: 34px;
    border-radius: 9px;
    display: grid;
    place-items: center;
    color: #fff;
    background: var(--qa, #2456d6);
  }
  .qa-label small {
    display: block;
    color: #94a3b8;
    font-weight: 500;
    font-size: 0.62rem;
  }
  .qa.soon {
    opacity: 0.55;
    cursor: default;
  }

  /* ── activity feed & top products ─────────────────── */
  .feed,
  .tops {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 0.65rem;
  }
  .feed li,
  .tops li {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }
  .feed-ico,
  .prod-ico {
    width: 30px;
    height: 30px;
    border-radius: 8px;
    background: #eef2f9;
    color: #2456d6;
    display: grid;
    place-items: center;
    flex-shrink: 0;
  }
  .feed p {
    margin: 0;
    font-size: 0.8rem;
    color: #1e293b;
    font-weight: 500;
  }
  .feed small,
  .prod-txt small {
    color: #94a3b8;
    font-size: 0.68rem;
  }
  .prod-txt {
    flex: 1;
    min-width: 0;
  }
  .prod-txt b {
    font-size: 0.82rem;
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .tops :global(.spark) {
    color: #16a34a;
  }
  .muted {
    color: #94a3b8;
    font-size: 0.82rem;
  }
</style>
