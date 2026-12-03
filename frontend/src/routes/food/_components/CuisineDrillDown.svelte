<script lang="ts">
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { X, FolderTree, SlidersHorizontal, Sparkles, ArrowRight } from "lucide-svelte";

  export interface DrillDownCategory {
    id: string;
    parent_id?: string | null;
    name: string;
    name_bn?: string;
    slug?: string;
    dish_count: number;
  }

  export interface DrillDownDish {
    id: string;
    merchant_id: string;
    merchant_name: string;
    merchant_slug: string;
    name: string;
    name_bn?: string;
    price: number;
    compare_at_price?: number | null;
    image_url?: string;
  }

  interface Props {
    selectedCuisines: string[];
    selectedCategories: string[];
    categories: DrillDownCategory[];
    dishes: DrillDownDish[];
    loading?: boolean;
    onToggleCuisine: (key: string) => void;
    onToggleCategory: (id: string) => void;
    onClearAll: () => void;
  }

  let {
    selectedCuisines,
    selectedCategories,
    categories,
    dishes,
    loading = false,
    onToggleCuisine,
    onToggleCategory,
    onClearAll,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
  let mobileSheetOpen = $state(false);
</script>

{#if selectedCuisines.length > 0}
  <section class="rounded-2xl border border-emerald-500/25 bg-emerald-500/[0.04] dark:bg-emerald-950/20 p-4 space-y-4">
    <!-- Active Cuisine Chips + Clear + Mobile Sheet Trigger -->
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="text-xs font-bold text-slate-600 dark:text-slate-300 mr-1">
          {isBn ? "সক্রিয় কুইজিন:" : "Active Cuisines:"}
        </span>
        {#each selectedCuisines as cKey}
          <button
            type="button"
            onclick={() => onToggleCuisine(cKey)}
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-600 text-white text-xs font-bold cursor-pointer hover:bg-emerald-700 transition-colors"
          >
            <span class="capitalize">{cKey.replace(/-/g, " ")}</span>
            <X class="w-3 h-3" />
          </button>
        {/each}
        <button
          type="button"
          onclick={onClearAll}
          class="text-xs font-bold text-rose-500 hover:underline px-2 py-1 cursor-pointer"
        >
          {isBn ? "সব মুছুন" : "Clear All"}
        </button>
      </div>

      <button
        type="button"
        onclick={() => (mobileSheetOpen = true)}
        class="sm:hidden inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-white dark:bg-white/10 border border-slate-200 dark:border-white/10 text-xs font-bold text-slate-800 dark:text-white cursor-pointer"
      >
        <SlidersHorizontal class="w-3.5 h-3.5" />
        <span>{isBn ? "ফিল্টার" : "Filters"}</span>
      </button>
    </div>

    <!-- Step 2: Category Drill-Down Pill Bar -->
    {#if categories.length > 0}
      <div class="space-y-2">
        <div class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
          <FolderTree class="w-3.5 h-3.5 text-emerald-500" />
          <span>{isBn ? "ক্যাটাগরি ফিল্টার (একাধিক সিলেক্ট):" : "Category Filter (Multi-select):"}</span>
        </div>
        <div class="flex items-center gap-2 overflow-x-auto no-scrollbar pb-1">
          {#each categories as cat (cat.id)}
            {@const active = selectedCategories.includes(cat.id)}
            <button
              type="button"
              onclick={() => onToggleCategory(cat.id)}
              class="px-3 py-1.5 rounded-full text-xs font-bold whitespace-nowrap border transition-all cursor-pointer shrink-0 {active
                ? 'bg-slate-900 dark:bg-emerald-500 text-white dark:text-slate-950 border-transparent shadow-xs'
                : 'bg-white dark:bg-white/[0.06] text-slate-700 dark:text-slate-200 border-slate-200 dark:border-white/10 hover:border-emerald-400'}"
            >
              <span>{isBn && cat.name_bn ? cat.name_bn : cat.name}</span>
              <span class="ml-1 opacity-70">({cat.dish_count})</span>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- Step 3: Matching Dishes Horizontal Strip -->
    {#if loading}
      <div class="py-4 text-xs text-slate-400">{isBn ? "ম্যাচিং ডিশ খোঁজা হচ্ছে..." : "Finding matching dishes..."}</div>
    {:else if dishes.length > 0}
      <div class="space-y-2">
        <p class="text-xs font-bold text-slate-700 dark:text-slate-300">
          {isBn ? `ম্যাচিং ডিশ (${dishes.length}টি):` : `Matching Dishes (${dishes.length}):`}
        </p>
        <div class="flex gap-3 overflow-x-auto no-scrollbar pb-1">
          {#each dishes.slice(0, 16) as dish (dish.id)}
            <a
              href="/restaurants/{dish.merchant_slug || dish.merchant_id}"
              class="w-36 sm:w-44 shrink-0 rounded-xl bg-white dark:bg-white/[0.05] border border-slate-200 dark:border-white/10 overflow-hidden hover:border-emerald-400/60 transition-all group"
            >
              <div class="h-24 bg-slate-100 dark:bg-slate-800 overflow-hidden">
                {#if dish.image_url}
                  <img
                    src={dish.image_url}
                    alt={dish.name}
                    loading="lazy"
                    class="w-full h-full object-cover group-hover:scale-105 transition-transform"
                  />
                {:else}
                  <div class="w-full h-full flex items-center justify-center text-slate-400">
                    <Sparkles class="w-5 h-5" />
                  </div>
                {/if}
              </div>
              <div class="p-2.5 space-y-0.5">
                <p class="text-xs font-bold text-slate-900 dark:text-white line-clamp-1">
                  {isBn && dish.name_bn ? dish.name_bn : dish.name}
                </p>
                <p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-1">{dish.merchant_name}</p>
                <div class="flex items-center justify-between pt-1">
                  <span class="text-xs font-black text-emerald-600 dark:text-emerald-400">
                    {i18n.formatPrice(dish.price / 100)}
                  </span>
                  <ArrowRight class="w-3 h-3 text-slate-400 group-hover:text-emerald-500" />
                </div>
              </div>
            </a>
          {/each}
        </div>
      </div>
    {:else}
      <div class="rounded-xl bg-white/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/10 p-4 text-center space-y-2">
        <p class="text-xs font-bold text-slate-700 dark:text-slate-200">
          {isBn ? "এই ফিল্টারে কোনো ডিশ পাওয়া যায়নি" : "No dishes found for this filter combination"}
        </p>
        <button
          type="button"
          onclick={onClearAll}
          class="px-3 py-1.5 rounded-xl bg-emerald-600 text-white text-xs font-bold cursor-pointer"
        >
          {isBn ? "সব ফিল্টার মুছুন" : "Clear All Filters"}
        </button>
      </div>
    {/if}
  </section>
{/if}

<!-- Mobile Bottom Sheet Filter -->
{#if mobileSheetOpen}
  <div class="fixed inset-0 z-50 sm:hidden flex items-end">
    <button
      type="button"
      aria-label="Close filters"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs"
      onclick={() => (mobileSheetOpen = false)}
    ></button>
    <div class="relative z-10 w-full rounded-t-3xl bg-white dark:bg-[#081913] border-t border-slate-200 dark:border-white/10 p-5 space-y-4 max-h-[80vh] overflow-y-auto">
      <div class="w-10 h-1 bg-slate-300 dark:bg-slate-700 rounded-full mx-auto"></div>
      <div class="flex items-center justify-between">
        <h3 class="text-sm font-black text-slate-900 dark:text-white">
          {isBn ? "কুইজিন ও ক্যাটাগরি ফিল্টার" : "Cuisine & Category Filters"}
        </h3>
        <button type="button" onclick={() => (mobileSheetOpen = false)} class="p-1 text-slate-400">
          <X class="w-4 h-4" />
        </button>
      </div>

      {#if categories.length > 0}
        <div class="space-y-2">
          <p class="text-xs font-bold text-slate-500">{isBn ? "ক্যাটাগরি" : "Categories"}</p>
          <div class="flex flex-wrap gap-2">
            {#each categories as cat (cat.id)}
              {@const active = selectedCategories.includes(cat.id)}
              <button
                type="button"
                onclick={() => onToggleCategory(cat.id)}
                class="px-3 py-1.5 rounded-full text-xs font-bold border {active
                  ? 'bg-emerald-600 text-white border-transparent'
                  : 'bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200 border-transparent'}"
              >
                {isBn && cat.name_bn ? cat.name_bn : cat.name} ({cat.dish_count})
              </button>
            {/each}
          </div>
        </div>
      {/if}

      <div class="flex gap-2 pt-2">
        <button
          type="button"
          onclick={() => {
            onClearAll();
            mobileSheetOpen = false;
          }}
          class="flex-1 py-2.5 rounded-xl border border-slate-200 dark:border-white/10 text-xs font-bold text-slate-700 dark:text-slate-200"
        >
          {isBn ? "মুছুন" : "Clear"}
        </button>
        <button
          type="button"
          onclick={() => (mobileSheetOpen = false)}
          class="flex-1 py-2.5 rounded-xl bg-emerald-600 text-white text-xs font-bold"
        >
          {isBn ? `দেখুন (${dishes.length})` : `Show (${dishes.length})`}
        </button>
      </div>
    </div>
  </div>
{/if}
