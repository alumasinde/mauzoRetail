// Branch context: the X-Branch-Id scoping header (guide.md §12). Real branch
// loading arrives in Phase 3 (staff branch assignment).
import type { Branch } from '@mauzoretail/types';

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
  clear() {
    this.state = { current: null, all: [], loading: false };
  }
}

export const branch = new BranchStore();
