<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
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
  } from "lucide-svelte";

  export interface CatalogFilterItem {
    id: string;
    slug: string;
    label: string;
    label_bn?: string;
    filter_type: string; // dietary | attribute | sort
    tag_value: string;
    icon_name?: string;
  }

  let {
    selectedSlugs = $bindable<string[]>([]),
    onchange,
  }: {
    selectedSlugs: string[];
    onchange?: (slugs: string[], activeItems: CatalogFilterItem[]) => void;
  } = $props();

  let isBn = $derived(i18n.isBangla);
  let open = $state(false);
  let filters = $state<CatalogFilterItem[]>([]);
  let loaded = $state(false);

  onMount(async () => {
    try {
      const res = await api.get<CatalogFilterItem[]>("/catalog/filters");
      if (res.success && Array.isArray(res.data)) {
        filters = res.data;
      }
    } catch {
      // Non-blocking
    } finally {
      loaded = true;
    }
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
    aria-label={t('ui_filter_3')}
  >
    <SlidersHorizontal class="w-3.5 h-3.5 text-emerald-500" />
    <span>{t('ui_filter_3')}</span>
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
      <div class="flex items-center justify-between pb-1.5 border-b border-slate-100 dark:border-slate-800">
        <span class="text-xs font-black text-slate-900 dark:text-white">
          {t('ui_dietary_filters')}
        </span>
        {#if selectedSlugs.length > 0}
          <button
            type="button"
            onclick={clearAll}
            class="text-[11px] font-bold text-rose-500 hover:underline cursor-pointer"
          >
            {t('ui_clear_3')}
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
          {t('ui_loading_filters')}
        </p>
      {:else if filters.length === 0}
        <p class="text-[11px] text-slate-400 py-2 text-center">
          {t('ui_no_filters_configured')}
        </p>
      {:else}
        {@const sections = [
          {
            key: "dietary",
            title: isBn ? "ডায়েটারি ও হালাল অপশন" : "Dietary & Halal Options",
            items: filters.filter((f) => f.filter_type === "dietary"),
          },
          {
            key: "attribute",
            title: isBn ? "অ্যালার্জেন ও প্রেফারেন্স" : "Allergens & Preferences",
            items: filters.filter((f) => f.filter_type === "attribute"),
          },
          {
            key: "sort",
            title: isBn ? "সর্ট ও হাইলাইটস" : "Sort & Highlights",
            items: filters.filter((f) => f.filter_type === "sort"),
          },
        ].filter((s) => s.items.length > 0)}
        <div class="space-y-2.5 max-h-72 overflow-y-auto">
          {#each sections as sec}
            <div class="space-y-1">
              <p class="px-2 text-[10px] font-black uppercase tracking-wider text-slate-400">
                {sec.title}
              </p>
              {#each sec.items as f}
                {@const Icon = iconFor(f.icon_name)}
                {@const active = selectedSlugs.includes(f.slug)}
                <button
                  type="button"
                  onclick={() => toggleSlug(f.slug)}
                  class="w-full px-2.5 py-2 rounded-xl text-left text-xs font-bold flex items-center justify-between gap-2 cursor-pointer transition-colors {active
                    ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : 'text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800'}"
                >
                  <span class="flex items-center gap-2 min-w-0">
                    <Icon class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                    <span class="truncate">{isBn && f.label_bn ? f.label_bn : f.label}</span>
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
