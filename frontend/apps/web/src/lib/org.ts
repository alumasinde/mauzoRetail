// Organisation + settings API for the back-office pages.
import { api } from './api';
import type { Branch, Location, Terminal } from './onboarding';

export const org = {
  branches: () => api.get<Branch[]>('/api/v1/t/branches'),
  createBranch: (v: {
    code: string;
    name: string;
    phone?: string;
    location?: string;
    county_id?: number | null;
  }) => api.post<Branch>('/api/v1/t/branches', v),
  updateBranch: (id: string, v: Partial<{ name: string; phone: string; location: string; status: string }>) =>
    api.patch<Branch>(`/api/v1/t/branches/${id}`, v),
  locations: () => api.get<Location[]>('/api/v1/t/locations'),
  createLocation: (v: { branch_id: string; name: string; type: string }) =>
    api.post<Location>('/api/v1/t/locations', v),
  terminals: () => api.get<Terminal[]>('/api/v1/t/terminals'),
  createTerminal: (branch_id: string, name: string) =>
    api.post<Terminal>('/api/v1/t/terminals', { branch_id, name }),
};

export interface SettingEntry {
  key: string;
  value: unknown;
  updated_at: string;
}
export const settings = {
  list: () => api.get<SettingEntry[]>('/api/v1/t/settings'),
  set: (key: string, value: unknown) => api.put<SettingEntry>(`/api/v1/t/settings/${key}`, { value }),
};
