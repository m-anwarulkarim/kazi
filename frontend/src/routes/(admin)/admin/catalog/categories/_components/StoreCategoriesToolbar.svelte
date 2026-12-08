<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Search, RefreshCw, X, FolderOpen } from "lucide-svelte";

  import type { CategoryItem, StoreItem } from '../_lib/types.js';

  let { loading, stores, searchQuery = $bindable(), selectedStore = $bindable(), selectedStatus = $bindable(), emptyFilter = $bindable(), loadAllData, filteredCategories, emptyCount, hasActiveStoreFilters, resetStoreFilters }: {
    loading: boolean;
    stores: StoreItem[];
    searchQuery: string;
    selectedStore: string;
    selectedStatus: string;
    emptyFilter: boolean;
    loadAllData: () => void;
    filteredCategories: CategoryItem[];
    emptyCount: number;
    hasActiveStoreFilters: boolean;
    resetStoreFilters: () => void;
  } = $props();
</script>

<!-- 2. Filter & Search Toolbar -->
<Card
  class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
>
  <CardContent class="p-3.5 sm:p-4 space-y-3">
    <div class="flex flex-col md:flex-row items-stretch md:items-center gap-3">
      <!-- Search Field with Clear (X) Button -->
      <div class="relative flex-1">
        <Search
          class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
        />
        <Input
          bind:value={searchQuery}
          placeholder={t("admin_cat_search_ph")}
          class="pl-10 pr-9 h-10 bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
        />
        {#if searchQuery}
          <button
            type="button"
            onclick={() => (searchQuery = "")}
            aria-label="Clear search"
            class="absolute right-2.5 top-1/2 -translate-y-1/2 w-6 h-6 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors cursor-pointer"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        {/if}
      </div>

      <!-- Store Filter Dropdown -->
      <div class="w-full md:w-64">
        <select
          bind:value={selectedStore}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
        >
          <option value="ALL"
            >{t("admin_filter_all_stores", {
              count: formatNumber(stores.length),
            })}</option
          >
          {#each stores as store (store.id)}
            <option value={store.id}>{store.business_name}</option>
          {/each}
        </select>
      </div>

      <!-- Status Filter Dropdown -->
      <div class="w-full md:w-40">
        <select
          bind:value={selectedStatus}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
        >
          <option value="ALL">{t("admin_filter_all_status")}</option>
          <option value="ACTIVE">{t("admin_filter_only_active")}</option>
          <option value="INACTIVE">{t("admin_filter_only_inactive")}</option>
        </select>
      </div>

      <!-- Refresh Button -->
      <Button
        variant="outline"
        size="icon"
        class="h-10 w-10 shrink-0 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/70 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
        onclick={loadAllData}
        disabled={loading}
        title={t("refresh")}
      >
        <RefreshCw
          class="w-4 h-4 text-slate-600 dark:text-slate-300 {loading
            ? 'animate-spin text-[#5B4DFF]'
            : ''}"
        />
      </Button>
    </div>

    <!-- Quick Filter Chips Row -->
    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          onclick={() => (emptyFilter = !emptyFilter)}
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold border transition-all cursor-pointer {emptyFilter
            ? 'bg-amber-50 dark:bg-amber-500/20 text-amber-700 dark:text-amber-300 border-amber-300 dark:border-amber-500/50 shadow-2xs'
            : 'bg-slate-50 dark:bg-slate-800/70 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-amber-300 dark:hover:border-amber-500/40'}"
        >
          <FolderOpen class="w-3.5 h-3.5" />
          <span>Empty categories only (0 products)</span>
          <span
            class="px-1.5 py-0.2 rounded-full text-[10px] font-extrabold {emptyFilter
              ? 'bg-amber-200/70 dark:bg-amber-500/30 text-amber-800 dark:text-amber-200'
              : 'bg-slate-200/80 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}"
          >
            {formatNumber(emptyCount)}
          </span>
        </button>

        {#if hasActiveStoreFilters}
          <button
            type="button"
            onclick={resetStoreFilters}
            class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-full text-xs font-semibold text-slate-500 dark:text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/10 transition-colors cursor-pointer"
          >
            <X class="w-3.5 h-3.5" />
            <span>Reset Filters</span>
          </button>
        {/if}
      </div>

      <div
        class="text-[11px] font-semibold text-slate-500 dark:text-slate-400"
      >
        Total {formatNumber(filteredCategories.length)} categories found
      </div>
    </div>
  </CardContent>
</Card>
