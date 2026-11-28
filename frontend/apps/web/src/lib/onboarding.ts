// Onboarding wizard API — mirrors /api/v1/t/onboarding (modules/onboarding).
import { api } from './api';

const BASE = '/api/v1/t/onboarding';

export interface County {
  id: number;
  code: string;
  name: string;
}
export interface BusinessType {
  code: string;
  name: string;
}
export interface ProfileDef {
  modules: string[];
  categories: string[];
  settings: Record<string, unknown>;
  receipt_template: string;
  pos_layout: Record<string, unknown>;
}
export interface ProfileTemplate {
  id: string;
  business_type: string;
  name: string;
  is_default: boolean;
  definition: ProfileDef;
  updated_at: string;
}
export interface Plan {
  id: string;
  name: string;
  description: string;
  price_kes: string;
  billing_interval: string;
  modules: string[];
  max_branches: number | null;
  max_users: number | null;
  is_active: boolean;
  sort: number;
}
export interface Branch {
  id: string;
  code: string;
  name: string;
  phone?: string;
  location?: string;
  county_id?: number;
  is_main: boolean;
  status: string;
}
export interface Location {
  id: string;
  branch_id: string;
  branch_name: string;
  code: string;
  name: string;
  type: string;
  is_default: boolean;
  status: string;
  created_at: string;
}
export interface Terminal {
  id: string;
  branch_id?: string;
  branch_name?: string;
  name: string;
  status: string;
  online?: boolean;
}
export interface Subscription {
  plan_id: string;
  plan_name: string;
  status: string;
  trial_ends_at?: string;
}

export interface OnboardingState {
  step: number;
  done: boolean;
  business_type: string | null;
  business_types: BusinessType[];
  profiles: ProfileTemplate[];
  plans: Plan[];
  modules: string[];
  branches: Branch[];
  locations: Location[];
  terminals: Terminal[];
  subscription?: Subscription;
}

export const onboarding = {
  state: () => api.get<OnboardingState>(BASE + '/'),
  business: (v: {
    name: string;
    kra_pin?: string;
    address?: string;
    county_id?: number | null;
    vat_registered: boolean;
  }) => api.put<OnboardingState>(BASE + '/business', v),
  profile: (profile_id: string) => api.put<OnboardingState>(BASE + '/profile', { profile_id }),
  plan: (plan_id: string) => api.put<OnboardingState>(BASE + '/plan', { plan_id }),
  modules: (modules: string[]) => api.put<OnboardingState>(BASE + '/modules', { modules }),
  branch: (v: {
    code: string;
    name: string;
    phone?: string;
    location?: string;
    county_id?: number | null;
    is_main?: boolean;
  }) => api.post<OnboardingState>(BASE + '/branch', v),
  team: (v: {
    email?: string;
    first_name?: string;
    middle_name?: string;
    last_name?: string;
    role?: string;
  }) => api.put<OnboardingState>(BASE + '/admin', v),
  preferences: (values: Record<string, unknown>) =>
    api.put<OnboardingState>(BASE + '/preferences', { values }),
  terminal: (branch_id: string, name: string) =>
    api.post<OnboardingState>(BASE + '/terminal', { branch_id, name }),
  complete: () => api.post<OnboardingState>(BASE + '/complete', {}),
  counties: () => api.get<County[]>('/api/v1/t/counties'),
};
