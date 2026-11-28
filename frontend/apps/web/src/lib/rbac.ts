import { api } from './api';

// Dynamic navigation + RBAC API surface (Phase 3).

export interface NavItem {
  key: string;
  label: string;
  path: string;
  icon: string;
  section: string; // '' = top of the sidebar
}

export interface NavSection {
  key: string;
  label: string;
}

export interface NavResponse {
  items: NavItem[];
  sections: NavSection[];
}

export interface Role {
  id: string;
  code: string;
  name: string;
  description?: string;
  is_system: boolean;
  is_locked: boolean;
  customized: boolean;
  user_count: number;
  permissions: string[];
  max_discount_percent?: string | null;
  max_refund_amount?: string | null;
  max_cash_out_amount?: string | null;
}

export interface PermissionInfo {
  code: string;
  description: string;
  sensitive: boolean;
}

export interface PermissionGroup {
  key: string;
  name: string;
  module?: string;
  enabled: boolean;
  permissions: PermissionInfo[];
}

export interface RoleInput {
  name: string;
  description?: string;
  permissions: string[];
  max_discount_percent?: string | null;
  max_refund_amount?: string | null;
  max_cash_out_amount?: string | null;
}

// ModuleState is the flattened API view of one module for the tenant.
export interface ModuleState {
  code: string;
  name: string;
  description?: string;
  group: string;
  core: boolean;
  depends?: string[];
  recommended_for?: string[];
  enabled: boolean;
  effective: boolean;
  source?: string;
  reason?: string;
  in_plan: boolean;
  platform_active: boolean;
}

export interface ApprovalRequest {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  status: string;
  requested_by: number;
  created_at: string;
  decision_note?: string;
}

export interface ApprovalPolicy {
  action: string;
  threshold_amount?: number | null;
  threshold_percent?: number | null;
  approver_permission: string;
}

export interface BranchGroup {
  id: string;
  name: string;
  branch_ids: string[];
  branches: string[];
}

const T = '/api/v1/t';

export const rbac = {
  navigation: () => api.get<NavResponse>(`${T}/navigation`),
  roles: () => api.get<Role[]>(`${T}/roles`),
  permissions: () => api.get<PermissionGroup[]>(`${T}/permissions`),
  createRole: (r: RoleInput) => api.post<Role>(`${T}/roles`, r),
  updateRole: (id: string, r: RoleInput) => api.patch<Role>(`${T}/roles/${id}`, r),
  deleteRole: (id: string) => api.del(`${T}/roles/${id}`),
  resetRole: (id: string) => api.post<Role>(`${T}/roles/${id}/reset`, {}),
  modules: () => api.get<ModuleState[]>(`${T}/modules`),
  toggleModule: (code: string, enabled: boolean) => api.put(`${T}/modules/${code}`, { enabled }),
  approvals: (status = '') =>
    api.get<{ requests: ApprovalRequest[] }>(`${T}/approvals${status ? `?status=${status}` : ''}`),
  decide: (id: string, decision: 'approved' | 'rejected', note = '') =>
    api.post(`${T}/approvals/${id}/decide`, { decision, note }),
  policies: () => api.get<{ policies: ApprovalPolicy[] }>(`${T}/approvals/policies`),
  setPolicy: (p: ApprovalPolicy) => api.put(`${T}/approvals/policies`, p),
  deletePolicy: (action: string) => api.del(`${T}/approvals/policies/${action}`),
  groups: () => api.get<BranchGroup[]>(`${T}/branch-groups`),
  createGroup: (g: { name: string; branch_ids: string[] }) => api.post<BranchGroup>(`${T}/branch-groups`, g),
  updateGroup: (id: string, g: { name: string; branch_ids: string[] }) =>
    api.patch<BranchGroup>(`${T}/branch-groups/${id}`, g),
  deleteGroup: (id: string) => api.del(`${T}/branch-groups/${id}`),
  setMemberAccess: (
    userId: string,
    access: { all_branches: boolean; branch_ids: string[]; group_ids: string[] },
  ) => api.patch(`${T}/users/${userId}/access`, access),
  setMemberRole: (userId: string, role: string) => api.patch(`${T}/users/${userId}/role`, { role }),
};
