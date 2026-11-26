<script lang="ts">
  import { portalTheme } from "$lib/stores/portal-theme.svelte";
</script>

<!--
  Backdrop for the Glass portal theme: backdrop-filter needs something to refract, so the same
  animated scene as the public glass mode is mounted - but only while glass is active, so the
  light theme pays nothing for it. Styles live in routes/layout.css (.glass-scene); Aurora re-colours the same layer in
  routes/portal-aurora.css.
-->
{#if portalTheme.hasScene}
  <div class="glass-scene print:hidden" aria-hidden="true"></div>
{/if}
