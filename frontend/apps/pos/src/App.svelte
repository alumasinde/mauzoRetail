<script lang="ts">
  import { Till } from '@mauzoretail/pos-ui';
  import { createWailsRuntime } from '#lib/wailsRuntime.ts';

  // MauzoRetailPOS.exe surface: shared pos-ui screens on the WailsRuntime
  // (local SQLite, ESC/POS, full offline — ADR 0002). Bindings land in
  // Phase 13; until then every call rejects "not wired".
  const runtime = createWailsRuntime();
</script>

<Till
  {runtime}
  branch={{ id: '', name: 'Bound branch' }}
  deviceKey="exe"
  terminalName="POS.exe"
  can={() => true}
/>
