<script lang="ts">
  import { Moon, Sun, Sparkles, Gem } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { t } from "$lib/i18n/index.svelte.js";
  import { publicTheme, PUBLIC_THEMES, isPublicThemeId } from "$lib/stores/public-theme.svelte";
  import ThemeMenu from "./theme-menu.svelte";

  interface Props {
    /** "menu" = one button + hover popover (navbar). "row" = all options inline (mobile drawer). */
    variant?: "menu" | "row";
    triggerClass?: string;
    class?: string;
  }
  let { variant = "menu", triggerClass = "", class: className = "" }: Props = $props();

  // Icons live here, labels come from i18n; the registry stays the single source of truth for ids.
  const icons: Record<string, typeof Sun> = { dark: Moon, light: Sun, glass: Sparkles, aurora: Gem };
  const labels = $derived<Record<string, string>>({
    dark: t("theme_dark"),
    light: t("theme_light"),
    glass: t("theme_glass"),
    aurora: t("theme_aurora"),
  });
  const items = $derived(PUBLIC_THEMES.map((p) => ({ id: p.id, label: labels[p.id] ?? p.label, icon: icons[p.id] ?? Sparkles })));

  function select(id: string) {
    if (!isPublicThemeId(id)) return;
    publicTheme.set(id);
    toast.success(t("theme_switched", { name: labels[id] ?? id }), { duration: 1500 });
  }
</script>

{#if variant === "row"}
  <div class="flex items-center gap-0.5 rounded-xl bg-slate-100 p-0.5 dark:bg-white/10 {className}" role="radiogroup" aria-label={t("theme_switch")}>
    {#each items as it (it.id)}
      {@const I = it.icon}
      {@const on = publicTheme.mode === it.id}
      <button
        type="button"
        role="radio"
        aria-checked={on}
        aria-label={it.label}
        title={it.label}
        onclick={() => select(it.id)}
        class="flex h-7.5 w-8 cursor-pointer items-center justify-center rounded-lg transition-all {on ? 'bg-white text-[#5B4DFF] shadow-sm dark:bg-white/15 dark:text-[#00EB79]' : 'text-slate-400 dark:text-white/40'}"
      >
        <I class="h-3.5 w-3.5" />
      </button>
    {/each}
  </div>
{:else}
  <ThemeMenu
    {items}
    current={publicTheme.mode}
    onSelect={select}
    class={className}
    triggerClass="border border-slate-200/80 bg-slate-50 text-slate-600 hover:bg-slate-100 dark:border-white/10 dark:bg-white/5 dark:text-white/80 dark:hover:bg-white/10 {triggerClass}"
  />
{/if}
