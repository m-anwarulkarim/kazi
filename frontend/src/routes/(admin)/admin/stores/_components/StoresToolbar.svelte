<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Search, X, Sparkles, RotateCcw } from "lucide-svelte";
  import { BUSINESS_TYPES } from "../_lib/constants";

  let { searchQuery = $bindable(), selectedType = $bindable(), selectedZone = $bindable(), selectedStatus = $bindable(), featuredOnly = $bindable(), zoneFilterOptions, hasActiveFilters, filteredStores, resetAllFilters }: { searchQuery: any; selectedType: any; selectedZone: any; selectedStatus: any; featuredOnly: any; zoneFilterOptions: any; hasActiveFilters: any; filteredStores: any; resetAllFilters: any } = $props();
</script>

<!-- Search & Filter Toolbar -->
<Card
  class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
>
  <CardContent class="p-3.5 sm:p-4 space-y-3">
    <div class="grid grid-cols-1 md:grid-cols-12 gap-3">
      <!-- Search Input -->
      <div class="relative md:col-span-5">
        <Search
          class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
        />
        <Input
          bind:value={searchQuery}
          placeholder="Search by store name, address, phone, email, or zone..."
          class="pl-10 pr-9 h-10 bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 placeholder:text-slate-400 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
        />
        {#if searchQuery}
          <button
            type="button"
            onclick={() => (searchQuery = "")}
            aria-label="Clear search"
            class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-md text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        {/if}
      </div>

      <!-- Business Type Filter -->
      <div class="md:col-span-2">
        <select
          bind:value={selectedType}
          aria-label="Filter by business type"
          class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
        >
          <option value="ALL">All Types</option>
          {#each BUSINESS_TYPES as bt}
            <option value={bt.value}>{bt.label}</option>
          {/each}
        </select>
      </div>

      <!-- Zone Filter -->
      <div class="md:col-span-2">
        <select
          bind:value={selectedZone}
          aria-label="Filter by zone"
          class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
        >
          <option value="ALL">All Zones</option>
          {#each zoneFilterOptions as z}
            <option value={z.value}>{z.label}</option>
          {/each}
        </select>
      </div>

      <!-- Status Filter -->
      <div class="md:col-span-3 flex items-center gap-2">
        <select
          bind:value={selectedStatus}
          aria-label="Filter by status"
          class="flex-1 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
        >
          <option value="ALL">All Statuses</option>
          <option value="active">Active</option>
          <option value="pending">Pending</option>
          <option value="suspended">Suspended</option>
          <option value="closed">Closed</option>
          <option value="PENDING_SUSPENDED">Suspended & Pending</option>
        </select>

        {#if hasActiveFilters}
          <Button
            variant="outline"
            size="sm"
            onclick={resetAllFilters}
            title="Reset all filters"
            class="h-10 px-3 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-bold shrink-0 cursor-pointer"
          >
            <RotateCcw class="w-3.5 h-3.5" />
          </Button>
        {/if}
      </div>
    </div>

    <!-- Active Filter Chips Summary -->
    {#if hasActiveFilters}
      <div
        class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-[11px]"
      >
        <span class="text-slate-500 dark:text-slate-400 font-semibold">
          Results: {formatNumber(filteredStores.length)} stores
        </span>
        {#if featuredOnly}
          <button
            type="button"
            onclick={() => (featuredOnly = false)}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 font-semibold cursor-pointer"
          >
            <Sparkles class="w-3 h-3" />
            <span>Featured Only</span>
            <X class="w-3 h-3 ml-0.5" />
          </button>
        {/if}
        <button
          type="button"
          onclick={resetAllFilters}
          class="ml-auto text-[#5B4DFF] dark:text-violet-400 hover:underline font-bold cursor-pointer"
        >
          Clear All Filters
        </button>
      </div>
    {/if}
  </CardContent>
</Card>
