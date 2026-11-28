<script lang="ts">
  // Terminals are managed from the Organisation page — this route redirects so
  // the nav entry and the org tabs stay in sync.
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { resolve } from '$app/paths';
  onMount(() => goto(resolve('/branches')));
</script>

<p>Opening organisation…</p>
