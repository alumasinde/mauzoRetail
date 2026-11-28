import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import type { LoginResponse, MyTenant, Profile } from '@mauzoretail/types';
import { api } from './api';

const TOKEN_KEY = 'mauzoretail_web_token';
const SLUG_KEY = 'mauzoretail_tenant_slug';
export const AUTH_BASE = '/api/v1/t/auth';

/** Public routes that never need a session. */
const PUBLIC_PATHS = new Set(['/login', '/forgot-password', '/reset-password', '/accept-invite']);

class Auth {
  token = $state<string | null>(null);
  user = $state<Profile | null>(null);
  /** Last-used company slug, prefilled on the login form. */
  tenantSlug = $state('');
  /** Memberships the user can switch into (multi-tenant users). */
  myTenants = $state<MyTenant[]>([]);
  /** True once the first me() check has resolved. */
  ready = $state(false);

  async init(): Promise<void> {
    this.token = localStorage.getItem(TOKEN_KEY);
    this.tenantSlug = localStorage.getItem(SLUG_KEY) ?? '';
    if (this.token) {
      try {
        this.user = await api.get<Profile>(`${AUTH_BASE}/me`);
        if (this.user.tenant) {
          this.tenantSlug = this.user.tenant.slug;
          localStorage.setItem(SLUG_KEY, this.tenantSlug);
        }
        void this.loadTenants();
      } catch {
        this.clear();
      }
    }
    this.ready = true;
  }

  async login(slug: string, identity: string, password: string): Promise<LoginResponse> {
    const res = await api.post<LoginResponse>(`${AUTH_BASE}/login`, {
      tenant: slug.trim(),
      identity: identity.trim(),
      password,
    });
    if (res?.token) this.setSession(res, slug);
    return res ?? {};
  }

  async verifyMFA(ticket: string, code: string): Promise<void> {
    const res = await api.post<LoginResponse>(`${AUTH_BASE}/mfa/verify`, { ticket, code });
    if (res?.token) this.setSession(res, this.tenantSlug);
  }

  /** Moves the session into another tenant the user belongs to. */
  async switchTenant(slug: string): Promise<void> {
    this.user = await api.post<Profile>(`${AUTH_BASE}/switch`, { tenant: slug });
    if (this.user.tenant) {
      this.tenantSlug = this.user.tenant.slug;
      localStorage.setItem(SLUG_KEY, this.tenantSlug);
    }
    await this.loadTenants();
    goto(resolve('/'));
  }

  async loadTenants(): Promise<void> {
    try {
      this.myTenants = await api.get<MyTenant[]>(`${AUTH_BASE}/tenants`);
    } catch {
      this.myTenants = [];
    }
  }

  /** Re-fetches /me into auth.user (e.g. after MFA enable/disable). */
  async refresh(): Promise<void> {
    this.user = await api.get<Profile>(`${AUTH_BASE}/me`);
    if (this.user.tenant) this.tenantSlug = this.user.tenant.slug;
  }

  private setSession(res: LoginResponse, slug: string) {
    this.token = res.token!;
    this.user = res.user ?? null;
    localStorage.setItem(TOKEN_KEY, this.token!);
    const s = this.user?.tenant?.slug ?? slug.trim().toLowerCase();
    if (s) {
      this.tenantSlug = s;
      localStorage.setItem(SLUG_KEY, s);
    }
    void this.loadTenants();
  }

  async logout(): Promise<void> {
    try {
      await api.post(`${AUTH_BASE}/logout`);
    } catch {
      // already invalid server-side
    }
    this.clear();
    goto(resolve('/login'));
  }

  /** 401 from any API call lands here via the client. */
  unauthorized(): void {
    this.clear();
    goto(resolve('/login'));
  }

  clear(): void {
    this.token = null;
    this.user = null;
    this.myTenants = [];
    localStorage.removeItem(TOKEN_KEY);
  }

  /** UI hint: whether the signed-in user holds perm (the API enforces it). */
  can(perm: string): boolean {
    return this.user?.permissions?.includes(perm) ?? false;
  }

  isPublic(path: string): boolean {
    return PUBLIC_PATHS.has(path);
  }
}

export const auth = new Auth();
