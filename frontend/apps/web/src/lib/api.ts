import { createClient } from '@mauzoretail/api-client';
import { auth } from './auth.svelte';
import { branch } from './branch.svelte';

// The tenant API context is /api/v1/t; platform calls go to /api/v1/platform.
// baseUrl "" = same origin (Vite dev proxy → :8080, nginx in production).
export const api = createClient({
  baseUrl: import.meta.env.VITE_API_URL ?? '',
  getToken: () => auth.token,
  onUnauthorized: () => auth.unauthorized(),
  // The branch picked in the top bar scopes every request (BranchScope).
  getHeaders: (): Record<string, string> =>
    branch.current ? { 'X-Branch-Id': String(branch.current.id) } : {},
});
