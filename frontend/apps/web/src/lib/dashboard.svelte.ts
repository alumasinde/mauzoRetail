// Dashboard data: aggregates the endpoints that exist today. Sales metrics
// (sales/orders/profit) are real zeros until Phase 7 lands the sales module;
// the widgets then read the same shape from a dashboard endpoint (Phase 12).
import { SvelteDate } from 'svelte/reactivity';
import { api } from '#lib/api.ts';
import type { CatalogOverview } from '@mauzoretail/types';

export interface BranchRow {
  id: string;
  code: string;
  name: string;
  location?: string;
  county_id?: number;
  is_main?: boolean;
  status: string;
}
export interface CountyRow {
  id: number;
  name: string;
}
export interface MemberRow {
  id: string;
  status: string;
}
export interface CategoryRow {
  id: string;
  name: string;
  product_count: number;
}
export interface ActivityRow {
  id: number;
  actor_type: string;
  action: string;
  entity_type: string;
  entity_id: string;
  created_at: string;
}
export interface ProductRow {
  id: string;
  sku: string;
  name: string;
  price: string;
  status: string;
}

function items<T>(body: unknown): T[] {
  const data = (body as { data?: unknown })?.data ?? body;
  if (Array.isArray(data)) return data as T[];
  const items = (data as { items?: unknown })?.items;
  return Array.isArray(items) ? (items as T[]) : [];
}

class Dashboard {
  overview = $state<CatalogOverview | null>(null);
  branches = $state<BranchRow[]>([]);
  counties = $state<CountyRow[]>([]);
  members = $state<MemberRow[]>([]);
  categories = $state<CategoryRow[]>([]);
  activities = $state<ActivityRow[]>([]);
  products = $state<ProductRow[]>([]);
  online = $state(true);
  loaded = $state(false);
  private poll: ReturnType<typeof setInterval> | null = null;

  mainBranch = $derived(this.branches.find((b) => b.is_main) ?? this.branches[0]);
  countyName = $derived(this.counties.find((c) => c.id === this.mainBranch?.county_id)?.name ?? '');
  /** e.g. "Moi Avenue, Nairobi" — falls back to what exists. */
  locationLine = $derived([this.mainBranch?.location, this.countyName].filter(Boolean).join(', '));
  activeMembers = $derived(this.members.filter((m) => m.status === 'active').length);

  async load(): Promise<void> {
    const [ov, br, co, mem, cat, act, prod] = await Promise.allSettled([
      api.get<CatalogOverview>('/api/v1/t/catalog/overview'),
      api.get<BranchRow[]>('/api/v1/t/branches'),
      api.get<CountyRow[]>('/api/v1/t/branches/counties'),
      api.get<MemberRow[]>('/api/v1/t/users'),
      api.get<CategoryRow[]>('/api/v1/t/catalog/categories'),
      api.get<ActivityRow[]>('/api/v1/t/audit-logs', { query: { page_size: 8 } }),
      api.get<ProductRow[]>('/api/v1/t/catalog/products', { query: { page_size: 4 } }),
    ]);
    if (ov.status === 'fulfilled') this.overview = ov.value;
    if (br.status === 'fulfilled') this.branches = items<BranchRow>(br.value);
    if (co.status === 'fulfilled') this.counties = items<CountyRow>(co.value);
    if (mem.status === 'fulfilled') this.members = items<MemberRow>(mem.value);
    if (cat.status === 'fulfilled') this.categories = items<CategoryRow>(cat.value);
    if (act.status === 'fulfilled') this.activities = items<ActivityRow>(act.value);
    if (prod.status === 'fulfilled') this.products = items<ProductRow>(prod.value);
    this.loaded = true;
  }

  /** Real connectivity indicator for the header pill. */
  async checkOnline(): Promise<void> {
    try {
      const res = await fetch('/readyz', { signal: AbortSignal.timeout(5000) });
      this.online = res.ok;
    } catch {
      this.online = false;
    }
  }

  startPolling(): void {
    if (this.poll) return;
    void this.checkOnline();
    this.poll = setInterval(() => void this.checkOnline(), 30_000);
  }

  stopPolling(): void {
    if (this.poll) clearInterval(this.poll);
    this.poll = null;
  }
}

export const dashboard = new Dashboard();

/** "3 mins ago"-style relative timestamps. */
export function ago(iso: string): string {
  const s = Math.max(0, (Date.now() - new SvelteDate(iso).getTime()) / 1000);
  if (s < 60) return 'just now';
  const m = Math.floor(s / 60);
  if (m < 60) return `${m} min${m === 1 ? '' : 's'} ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} hour${h === 1 ? '' : 's'} ago`;
  const d = Math.floor(h / 24);
  return `${d} day${d === 1 ? '' : 's'} ago`;
}

/** KES formatting: 245780 → "KSh 245,780". */
export function kes(v: number | string): string {
  const n = typeof v === 'string' ? Number(v) : v;
  return `KSh ${(Number.isFinite(n) ? n : 0).toLocaleString('en-KE')}`;
}
