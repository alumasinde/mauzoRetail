// Branch context: the working branch for the POS till and the X-Branch-Id
// scoping header (guide.md §12). Populated from /branches/accessible once the
// session is known; the header picker persists the choice in localStorage.
import { untrack } from 'svelte';
import type { Branch } from '@mauzoretail/types';
import { api } from './api.ts';

const KEY = 'mauzo.branch_id';

// Plain (non-reactive) copy of the working branch id for the api client's
// X-Branch-Id header. Reading branch.current inside getHeaders would make
// every $effect that fires a request depend on branch state — any write to
// it then re-triggers those effects forever (the reload loop we hit).
let currentId = '';

/** Non-reactive id for request headers — safe inside effects. */
export function currentBranchId(): string {
  return currentId;
}

interface BranchState {
  current: Branch | null;
  all: Branch[];
  loading: boolean;
}

class BranchStore {
  state = $state<BranchState>({ current: null, all: [], loading: false });
  get current() {
    return this.state.current;
  }
  get all() {
    return this.state.all;
  }

  async load() {
    this.state.loading = true;
    try {
      // untrack: api.get reads branch.current (X-Branch-Id header) — without
      // this, any $effect that triggers load() depends on current, and the
      // state write below would re-trigger it in a loop.
      const list = await untrack(() => api.get<Branch[]>('/api/v1/t/branches/accessible'));
      const saved = localStorage.getItem(KEY);
      const picked =
        list.find((b) => b.id === saved) ?? list.find((b) => b.is_main) ?? list[0] ?? null;
      // Keep the existing object when unchanged — a new reference on every
      // load would invalidate each dependent effect.
      const current = this.state.current?.id === picked?.id ? this.state.current : picked;
      currentId = current?.id ?? '';
      this.state = { current, all: list, loading: false };
    } catch {
      // Transient failures (rate-limit, offline) must not blank the working
      // branch — an unmount/remount of the till would re-register the
      // terminal and feed a 429 loop. Keep whatever we had.
      this.state = { ...this.state, loading: false };
    }
  }

  select(id: string) {
    this.state.current = this.state.all.find((b) => b.id === id) ?? null;
    currentId = this.state.current?.id ?? '';
    if (this.state.current) localStorage.setItem(KEY, this.state.current.id);
    else localStorage.removeItem(KEY);
  }

  clear() {
    currentId = '';
    this.state = { current: null, all: [], loading: false };
  }
}

export const branch = new BranchStore();
