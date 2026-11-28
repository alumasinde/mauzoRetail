<script lang="ts">
  import { Till } from '@mauzoretail/pos-ui';
  import { createHttpRuntime } from '#lib/pos/httpRuntime.ts';
  import { api } from '#lib/api.ts';

  // The POS nav module: same shared screens as MauzoRetailPOS.exe, running on
  // the HttpRuntime (online-first — offline selling is exe-only, ADR 0002).
  const runtime = createHttpRuntime(api);
</script>

<Till {runtime} />
