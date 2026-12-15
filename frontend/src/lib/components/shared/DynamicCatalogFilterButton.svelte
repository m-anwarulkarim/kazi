<script module lang="ts">
  export interface CatalogFilterItem {
    id: string;
    slug: string;
    label: string;
    label_bn?: string;
    translations?: Record<string, Record<string, string>>;
    filter_type: string; // dietary | attribute | sort
    tag_value: string;
    icon_name?: string;
    image_url?: string;
    vertical_slug?: string;
  }
</script>

<script lang="ts">
  import { api } from "$lib/api";
  import { mediaUrl } from "$lib/utils/media-url";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { resolveLocalized } from "$lib/utils/localized-field";
  import {
    SlidersHorizontal,
    Check,
    X,
    ShieldCheck,
    Leaf,
    Star,
    TrendingUp,
    Flame,
    Sparkles,
    Utensils,
    Tag,
    Clock,
    Heart,
    Pill,
    ShoppingBag,
    Award,
    Percent,
    Zap,
  } from "lucide-svelte";

  let {
    vertical = "",
    selectedSlugs = $bindable<string[]>([]),
    onchange,
  }: {
    vertical?: string;
    selectedSlugs?: string[];
    onchange?: (slugs: string[], activeItems: CatalogFilterItem[]) => void;
  } = $props();

  let open = $state(false);
  let filters = $state<CatalogFilterItem[]>([]);
  let loaded = $state(false);
  let failedImages = $state<Record<string, boolean>>({});

  $effect(() => {
    const v = (vertical || "").trim();
    let cancelled = false;
    loaded = false;

    const url = v
      ? `/catalog/filters?vertical=${encodeURIComponent(v)}`
      : "/catalog/filters";

    api
      .get<CatalogFilterItem[]>(url)
      .then((res) => {
        if (cancelled) return;
        if (res.success && Array.isArray(res.data)) {
          filters = res.data;
        } else {
          filters = [];
        }
      })
      .catch(() => {
        if (!cancelled) filters = [];
      })
      .finally(() => {
        if (!cancelled) loaded = true;
      });

    return () => {
      cancelled = true;
    };
  });

  function toggleSlug(slug: string) {
    const next = selectedSlugs.includes(slug)
      ? selectedSlugs.filter((s) => s !== slug)
      : [...selectedSlugs, slug];
    selectedSlugs = next;
    onchange?.(
      next,
      filters.filter((f) => next.includes(f.slug)),
    );
  }

  function clearAll() {
    selectedSlugs = [];
    onchange?.([], []);
  }

  function iconFor(name?: string) {
    switch (name) {
      case "shield-check":
        return ShieldCheck;
      case "leaf":
        return Leaf;
      case "star":
        return Star;
      case "trending-up":
        return TrendingUp;
      case "flame":
        return Flame;
      case "utensils":
        return Utensils;
      case "tag":
        return Tag;
      case "clock":
        return Clock;
      case "heart":
        return Heart;
      case "pill":
        return Pill;
      case "shopping-bag":
        return ShoppingBag;
      case "award":
        return Award;
      case "percent":
        return Percent;
      case "zap":
        return Zap;
      default:
        return Sparkles;
    }
  }
</script>

<svelte:window onclick={() => (open = false)} />

<div
  class="relative"
  onclick={(e) => e.stopPropagation()}
  role="presentation"
>
  <button
    type="button"
    onclick={() => (open = !open)}
    class="inline-flex items-center gap-1.5 h-9 px-3 rounded-xl border text-xs font-bold cursor-pointer transition-colors {selectedSlugs.length >
    0
      ? 'bg-emerald-500/15 border-emerald-500/40 text-emerald-700 dark:text-emerald-300'
      : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:border-emerald-500/40'}"
    aria-label="Filters"
  >
    <SlidersHorizontal class="w-3.5 h-3.5 text-emerald-500" />
    <span>Filters</span>
    {#if selectedSlugs.length > 0}
      <span
        class="inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 rounded-full bg-emerald-500 text-slate-950 text-[10px] font-black"
      >
        {selectedSlugs.length}
      </span>
    {/if}
  </button>

  {#if open}
    <div
      class="absolute right-0 mt-2 w-64 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-3 z-40 space-y-2.5"
    >
      <div
        class="flex items-center justify-between pb-1.5 border-b border-slate-100 dark:border-slate-800"
      >
        <span class="text-xs font-black text-slate-900 dark:text-white">
          Catalog Filters
        </span>
        {#if selectedSlugs.length > 0}
          <button
            type="button"
            onclick={clearAll}
            class="text-[11px] font-bold text-rose-500 hover:underline cursor-pointer"
          >
            Clear
          </button>
        {:else}
          <button
            type="button"
            onclick={() => (open = false)}
            class="text-slate-400 hover:text-slate-600 cursor-pointer"
            aria-label="Close"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        {/if}
      </div>

      {#if !loaded}
        <p class="text-[11px] text-slate-400 py-2 text-center">
          Loading filters...
        </p>
      {:else if filters.length === 0}
        <p class="text-[11px] text-slate-400 py-2 text-center">
          No filters configured
        </p>
      {:else}
        {@const sections = [
          {
            key: "dietary",
            title: "Dietary & Halal Options",
            items: filters.filter((f) => f.filter_type === "dietary"),
          },
          {
            key: "attribute",
            title: "Attributes & Preferences",
            items: filters.filter((f) => f.filter_type === "attribute"),
          },
          {
            key: "sort",
            title: "Sort & Highlights",
            items: filters.filter((f) => f.filter_type === "sort"),
          },
        ].filter((s) => s.items.length > 0)}
        <div class="space-y-2.5 max-h-72 overflow-y-auto">
          {#each sections as sec}
            <div class="space-y-1">
              <p
                class="px-2 text-[10px] font-black uppercase tracking-wider text-slate-400"
              >
                {sec.title}
              </p>
              {#each sec.items as f}
                {@const Icon = iconFor(f.icon_name)}
                {@const active = selectedSlugs.includes(f.slug)}
                {@const displayLabel =
                  resolveLocalized(f, "label", i18n.currentLocale) || f.label}
                <button
                  type="button"
                  onclick={() => toggleSlug(f.slug)}
                  class="w-full px-2.5 py-2 rounded-xl text-left text-xs font-bold flex items-center justify-between gap-2 cursor-pointer transition-colors {active
                    ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : 'text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800'}"
                >
                  <span class="flex items-center gap-2 min-w-0">
                    {#if f.image_url && !failedImages[f.id]}
                      <img
                        src={mediaUrl(f.image_url)}
                        alt={displayLabel}
                        onerror={() => (failedImages = { ...failedImages, [f.id]: true })}
                        class="w-4 h-4 rounded-sm object-contain shrink-0"
                      />
                    {:else}
                      <Icon class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                    {/if}
                    <span class="truncate">{displayLabel}</span>
                  </span>
                  {#if active}
                    <Check class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                  {/if}
                </button>
              {/each}
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>
