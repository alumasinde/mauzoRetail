// Dynamic sidebar: entries come from GET /t/navigation (module × permission
// resolution server-side). Pages not built yet render "Soon" — the sidebar
// keeps its final shape as modules ship (guide.md §4).
import { resolve } from '$app/paths';
import { api } from '#lib/api.ts';
import { auth } from '#lib/auth.svelte.ts';

// resolve() is overloaded per-route; nav paths come from config so the call
// needs a loose signature.
export function hrefFor(path: string): string {
  return (resolve as (r: string) => string)(path);
}

export interface NavEntry {
  key: string;
  label: string;
  path: string;
  icon: string;
  section: string;
  soon: boolean;
}

export interface NavSectionView {
  key: string;
  title: string;
  entries: NavEntry[];
}

interface NavItem {
  key: string;
  label: string;
  path: string;
  icon: string;
  section: string;
}

interface NavResponse {
  items: NavItem[];
  sections: { key: string; label: string }[];
}

// Routes the web app has actually shipped; everything else shows "Soon".
const SHIPPED = new Set([
  '/',
  '/pos',
  '/branches',
  '/employees',
  '/roles',
  '/audit',
  '/settings',
  '/account',
  '/catalog',
  '/catalog/taxonomy',
  '/catalog/labels',
  '/inventory',
  '/modules',
  '/approvals',
  '/onboarding',
  '/terminals',
  '/sales',
  '/payments',
  '/customers',
  '/suppliers',
  '/purchasing',
]);

// Backend nav icons → ui icon names (Icon.svelte).
const ICON_MAP: Record<string, string> = {
  home: 'home',
  box: 'box',
  stack: 'layers',
  'cart-in': 'basket',
  truck: 'truck',
  receipt: 'receipt',
  chart: 'chart',
  till: 'display',
  monitor: 'monitor',
  card: 'credit-card',
  users: 'users',
  people: 'users',
  gear: 'cog',
  key: 'key',
  lock: 'lock',
  check: 'check',
  plug: 'plug',
  phone: 'phone',
  bank: 'landmark',
  building: 'building',
  shield: 'shield',
  return: 'undo',
};

export function iconFor(key: string): string {
  return ICON_MAP[key] ?? 'grid';
}

class Sidebar {
  sections = $state<NavSectionView[]>([]);
  loaded = $state(false);

  /** Flat list across sections, in server order — the shell renders one column. */
  get flat(): NavEntry[] {
    return this.sections.flatMap((s) => s.entries);
  }

  /** Fetch the actor's navigation. Called after sign-in / tenant switch. */
  async load(): Promise<void> {
    if (!auth.token) {
      this.sections = [];
      this.loaded = false;
      return;
    }
    try {
      const res = await api.get<NavResponse>('/api/v1/t/navigation');
      const order: Record<string, number> = {};
      res.sections.forEach((s, i) => (order[s.key] = i));
      const grouped: Record<string, NavSectionView> = {};
      for (const item of res.items) {
        const sec = item.section;
        grouped[sec] ??= {
          key: sec,
          title: res.sections.find((s) => s.key === sec)?.label ?? '',
          entries: [],
        };
        const path = item.path.split('?')[0] ?? item.path;
        grouped[sec].entries.push({
          key: item.key,
          label: item.label,
          path,
          icon: item.icon,
          section: sec,
          soon: !SHIPPED.has(path),
        });
      }
      this.sections = Object.values(grouped).sort((a, b) => (order[a.key] ?? 0) - (order[b.key] ?? 0));
      this.loaded = true;
    } catch {
      // Keep the last known sections on transient failures — blanking them
      // flashes an empty sidebar on every failed refresh.
      this.loaded = true;
    }
  }
}

export const sidebar = new Sidebar();
