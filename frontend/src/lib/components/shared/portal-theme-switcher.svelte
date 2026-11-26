<script lang="ts">
  import { Sun, Sparkles, Gem } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { t } from "$lib/i18n/index.svelte.js";
  import ThemeMenu from "./theme-menu.svelte";
  import {
    portalTheme,
    PORTAL_THEMES,
    type PortalThemeId,
  } from "$lib/stores/portal-theme.svelte";

  interface Props {
    /** "segmented" shows both options; "compact" is a single cycle button for tight headers. */
    variant?: "segmented" | "compact";
    class?: string;
  }

  let { variant = "segmented", class: className = "" }: Props = $props();

  // One icon per registry id. A theme added to PORTAL_THEMES without an entry here still renders
  // (it just falls back to the Sparkles icon), so the registry stays the single source of truth.
  const icons = { light: Sun, glass: Sparkles, aurora: Gem } as Record<string, typeof Sun>;

  const labels = $derived<Record<string, string>>({
    light: t("theme_light"),
    glass: t("theme_glass"),
    aurora: t("theme_aurora"),
  });
  const items = $derived(PORTAL_THEMES.map((p) => ({ id: p.id, label: labels[p.id] ?? p.label, icon: icons[p.id] ?? Sparkles })));

  function choose(id: PortalThemeId) {
    if (portalTheme.current === id) return;
    portalTheme.set(id);
    toast.success(t("theme_switched", { name: labels[id] ?? id }), { duration: 1200 });
  }

  function cycle() {
    const ids = PORTAL_THEMES.map((t) => t.id);
    const next = ids[(ids.indexOf(portalTheme.current) + 1) % ids.length];
    choose(next);
  }

  const CurrentIcon = $derived(icons[portalTheme.current] ?? Sparkles);
</script>

{#if variant === "compact"}
  <button
    type="button"
    onclick={cycle}
    class="w-8 h-8 rounded-full bg-secondary text-muted-foreground hover:text-foreground flex items-center justify-center active:scale-95 transition-all cursor-pointer shrink-0 {className}"
    title="Theme: {portalTheme.def.label}"
    aria-label="Switch theme (current: {portalTheme.def.label})"
  >
    <CurrentIcon class="w-4 h-4" />
  </button>
{:else}
  <!-- one button; every theme in a hover / click popover (shared with the customer navbar) -->
  <ThemeMenu
    {items}
    current={portalTheme.current}
    onSelect={(id) => choose(id as PortalThemeId)}
    class={className}
    triggerClass="border border-border bg-muted text-muted-foreground hover:text-foreground"
  />
{/if}
