import { createClient } from '@mauzoretail/api-client';
import { auth } from './auth.svelte';

// Platform admin API context: /api/v1/platform.
// baseUrl "" = same origin (Vite dev proxy → :8080, nginx in production).
export const api = createClient({
  baseUrl: import.meta.env.VITE_API_URL ?? '',
  getToken: () => auth.token,
  onUnauthorized: () => auth.unauthorized(),
});
