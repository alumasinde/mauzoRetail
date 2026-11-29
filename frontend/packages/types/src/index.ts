// Shared API types. Mirrors backend/internal/core/httpx envelopes.
// Module DTO types are added per phase, grouped per module file
// (catalog.ts, inventory.ts, sales.ts…) and re-exported here.

/** Monetary amounts travel as decimal strings ("750.34"), never JS numbers. */
export type MoneyString = string;

export interface ApiErrorBody {
  code: string;
  message: string;
  details?: Record<string, unknown>;
}

export interface PageMeta {
  page: number;
  per_page: number;
  total: number;
}

export interface Envelope<T> {
  data: T;
  meta?: PageMeta;
}

export interface Paginated<T> {
  data: T[];
  meta: PageMeta;
}

export interface PageQuery {
  page?: number;
  per_page?: number;
  sort?: string;
  q?: string;
}

export interface HealthStatus {
  status: 'ok' | 'degraded';
  version: string;
  checks?: Record<string, 'ok' | 'unavailable'>;
}

// ─── People (guide.md §5): names are always normalised ─────────────────────

/** Every person record: never a single `name` blob. */
export interface PersonName {
  first_name: string;
  middle_name?: string;
  last_name: string;
}

// ─── Organisation (Phase 3 expands: groups, locations) ─────────────────────

export interface Branch {
  id: string; // public id
  code: string;
  name: string;
  phone?: string;
  location?: string;
  county_id?: number;
  is_main: boolean;
  status: string;
}

// ─── Auth & tenancy (Phase 1) ───────────────────────────────────────────────

export interface TenantRef {
  id: string;
  name: string;
  slug: string;
}

/** The signed-in account (GET auth/me and inside LoginResponse). */
export interface Profile {
  id: string;
  name: string;
  identity: string;
  role: string;
  role_name?: string;
  mfa_enabled: boolean;
  tenant?: TenantRef;
  permissions: string[];
  modules?: string[];
  all_branches: boolean;
}

export interface LoginResponse {
  mfa_required?: boolean;
  ticket?: string;
  token?: string;
  user?: Profile;
}

/** One of the user's memberships — GET /t/auth/tenants (switch list). */
export interface MyTenant {
  id: string;
  name: string;
  slug: string;
  role: string;
  role_name: string;
  is_owner: boolean;
  status: string;
  current: boolean;
}

export interface AuthSession {
  id: string;
  ip_address?: string;
  user_agent?: string;
  current: boolean;
  created_at: string;
  last_used_at?: string;
}

export interface HistoryEntry {
  identity: string;
  success: boolean;
  failure_reason?: string;
  ip_address?: string;
  user_agent?: string;
  created_at: string;
}

export interface MFASetupResponse {
  secret: string;
  otpauth_url: string;
}

export interface MFAEnableResponse {
  recovery_codes: string[];
}

// ─── Members & invitations (Phase 1) ────────────────────────────────────────

export interface Member {
  id: string; // user public id
  user_id: string;
  name: string;
  first_name: string;
  last_name: string;
  email: string;
  role: string;
  is_owner: boolean;
  all_branches: boolean;
  branch_ids?: string[];
  group_ids?: string[];
  status: string;
  joined_at?: string;
  last_login_at?: string;
}

export interface Invitation {
  id: string;
  email: string;
  name: string;
  role: string;
  status: string; // pending | accepted | revoked | expired
  expires_at: string;
  accepted_at?: string;
  created_at: string;
}

export interface InvitePreview {
  email: string;
  first_name: string;
  last_name: string;
  tenant_name: string;
  role_name: string;
  expired: boolean;
}

// ─── Platform (Phase 1) ─────────────────────────────────────────────────────

export interface Tenant {
  id: string;
  name: string;
  slug: string;
  status: string;
  created_at: string;
}

export interface PlatformUser {
  id: string;
  name: string;
  email: string;
  role: string;
  status: string;
  last_login_at?: string;
  created_at: string;
}

export interface SupportGrant {
  id: string;
  tenant: string;
  tenant_name: string;
  reason: string;
  granted_at: string;
  expires_at: string;
  revoked_at?: string;
  live: boolean;
}

export interface SupportOpenResponse {
  token: string;
  grant: SupportGrant;
}

export interface AuditEntry {
  id: string;
  tenant_id?: number;
  actor_type?: string;
  actor_id?: number;
  supervisor_id?: number;
  action: string;
  entity_type?: string;
  entity_id?: string;
  data?: Record<string, unknown>;
  ip_address?: string;
  created_at: string;
}

export * from './catalog';
export * from './inventory';
export * from './purchasing';
export * from './sales';
