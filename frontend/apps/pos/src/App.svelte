<script lang="ts">
  import { Till } from '@mauzoretail/pos-ui';
  import { createWailsRuntime } from '#lib/wailsRuntime.ts';

  // MauzoRetailPOS.exe surface: shared pos-ui screens on the WailsRuntime
  // (local SQLite, ESC/POS, full offline — ADR 0002).
  const runtime = createWailsRuntime();
</script>

<Till {runtime} />
