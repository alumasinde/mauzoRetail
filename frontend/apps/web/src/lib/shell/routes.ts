// Navigation map: sidebar sections → entries. Entries exist before their pages
// do — unbuilt ones render "Soon", disabled modules are hidden entirely
// (guide.md §4). `perm`/`module` are wired to /me in Phase 3.
import { resolve } from '$app/paths';

// resolve() is overloaded per-route; nav paths come from config so the call
// needs a loose signature.
export function hrefFor(path: string): string {
  return (resolve as (r: string) => string)(path);
}

export interface NavEntry {
  label: string;
  path: string;
  perm?: string; // e.g. "catalog.product.view"
  module?: string; // registry module code
  soon?: boolean;
}

export interface NavSection {
  title: string;
  entries: NavEntry[];
}

export const NAV: NavSection[] = [
  {
    title: 'Main',
    entries: [
      { label: 'Dashboard', path: '/' },
      { label: 'POS', path: '/pos', perm: 'pos.use', module: 'pos' },
      { label: 'Sales', path: '/sales', perm: 'sales.sale.view', module: 'sales', soon: true },
      {
        label: 'Customers',
        path: '/customers',
        perm: 'customers.customer.view',
        module: 'customers',
        soon: true,
      },
    ],
  },
  {
    title: 'Stock',
    entries: [
      { label: 'Catalogue', path: '/catalog', perm: 'catalog.product.view', module: 'catalog', soon: true },
      {
        label: 'Inventory',
        path: '/inventory',
        perm: 'inventory.stock.view',
        module: 'inventory',
        soon: true,
      },
      {
        label: 'Purchasing',
        path: '/purchasing',
        perm: 'purchasing.po.create',
        module: 'purchasing',
        soon: true,
      },
      {
        label: 'Suppliers',
        path: '/suppliers',
        perm: 'suppliers.supplier.view',
        module: 'suppliers',
        soon: true,
      },
    ],
  },
  {
    title: 'Money',
    entries: [
      { label: 'Finance', path: '/finance', perm: 'finance.account.view', module: 'finance', soon: true },
      { label: 'M-Pesa', path: '/mpesa', module: 'mpesa', soon: true },
      { label: 'Reports', path: '/reports', module: 'reports', soon: true },
    ],
  },
  {
    title: 'Manage',
    entries: [
      { label: 'Branches', path: '/branches', module: 'branches', soon: true },
      {
        label: 'Terminals',
        path: '/terminals',
        perm: 'terminals.terminal.view',
        module: 'terminals',
        soon: true,
      },
      { label: 'Staff', path: '/employees', perm: 'users.user.view', module: 'users' },
      { label: 'Audit log', path: '/audit', perm: 'audit.log.view', module: 'audit' },
      {
        label: 'Settings',
        path: '/settings',
        perm: 'settings.tenant.manage',
        module: 'settings',
        soon: true,
      },
    ],
  },
];
