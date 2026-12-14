<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import FilterDropdown, { type FilterOption } from "$lib/components/admin/FilterDropdown.svelte";
  import {
    Search,
    X,
    Sparkles,
    RotateCcw,
    Store,
    MapPin,
    SlidersHorizontal,
  } from "lucide-svelte";
  import { BUSINESS_TYPES } from "../_lib/constants";
  import type { AdminStoreItem, ZoneFilterOption } from "../_lib/types";

  let {
    searchQuery = $bindable(),
    selectedType = $bindable(),
    selectedZone = $bindable(),
    selectedStatus = $bindable(),
    featuredOnly = $bindable(),
    stores = [],
    zoneFilterOptions,
    hasActiveFilters,
    filteredStores,
    resetAllFilters,
  }: {
    searchQuery: any;
    selectedType: any;
    selectedZone: any;
    selectedStatus: any;
    featuredOnly: any;
    stores?: AdminStoreItem[];
    zoneFilterOptions: ZoneFilterOption[];
    hasActiveFilters: any;
    filteredStores: any;
    resetAllFilters: any;
  } = $props();

  const typeOptions = $derived.by((): FilterOption[] => {
    const counts = new Map<string, number>();
    for (const st of stores) {
      const bt = (st.business_type || "").toLowerCase().trim();
      if (bt) counts.set(bt, (counts.get(bt) ?? 0) + 1);
    }
    return [...BUSINESS_TYPES]
      .map((bt) => {
        const key = bt.value.toLowerCase();
        const cnt =
          (counts.get(key) ?? 0) +
          (key === "grocery" ? (counts.get("grocery_mart") ?? 0) : 0) +
          (key === "retail_shop" ? (counts.get("retail") ?? 0) : 0);
        return {
          value: bt.value,
          label: bt.label,
          count: cnt,
        };
      })
      .sort((a, b) => (b.count ?? 0) - (a.count ?? 0));
  });

  const zoneOptions = $derived.by((): FilterOption[] => {
    const countsById = new Map<string, number>();
    const countsByName = new Map<string, number>();
    for (const st of stores) {
      const zId = st.zone?.id || st.zone_id;
      const zName = (st.zone?.name || st.zone_name || "").trim().toLowerCase();
      if (zId) countsById.set(zId, (countsById.get(zId) ?? 0) + 1);
      if (zName) countsByName.set(zName, (countsByName.get(zName) ?? 0) + 1);
    }
    return [...zoneFilterOptions]
      .map((z) => {
        const cnt = z.id
          ? (countsById.get(z.id) ?? 0)
          : (countsByName.get((z.name || "").toLowerCase()) ?? 0);
        const m = z.label.match(/^(.+?)\s*\((.+)\)$/);
        return {
          value: z.value,
          label: m ? m[1] : z.label,
          sublabel: m ? m[2] : undefined,
          count: cnt,
        };
      })
      .sort((a, b) => (b.count ?? 0) - (a.count ?? 0) || a.label.localeCompare(b.label));
  });

  const statusOptions = $derived.by((): FilterOption[] => {
    let active = 0;
    let pending = 0;
    let suspended = 0;
    let closed = 0;
    for (const st of stores) {
      if (st.status === "active") active++;
      else if (st.status === "pending") pending++;
      else if (st.status === "suspended") suspended++;
      else if (st.status === "closed") closed++;
    }
    return [
      { value: "active", label: "Active", dotColor: "emerald", count: active },
      { value: "pending", label: "Pending", dotColor: "amber", count: pending },
      { value: "suspended", label: "Suspended", dotColor: "rose", count: suspended },
      { value: "closed", label: "Closed", dotColor: "slate", count: closed },
      {
        value: "PENDING_SUSPENDED",
        label: "Suspended & Pending",
        dotColor: "amber",
        count: pending + suspended,
      },
    ];
  });

  const activeTypeLabel = $derived(
    BUSINESS_TYPES.find((b) => b.value === selectedType)?.label || selectedType,
  );
  const activeZoneLabel = $derived(
    zoneFilterOptions.find((z) => z.value === selectedZone)?.label || selectedZone,
  );
  const activeStatusLabel = $derived(
    statusOptions.find((s) => s.value === selectedStatus)?.label || selectedStatus,
  );
</script>

<!-- Search & Filter Toolbar -->
<Card
  class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
>
  <CardContent class="p-3.5 sm:p-4 space-y-3">
    <div class="flex flex-col lg:flex-row lg:items-center gap-2.5">
      <!-- Search Input -->
      <div class="relative flex-1 min-w-0">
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

      <!-- Modern Searchable Filter Dropdowns -->
      <div class="flex flex-wrap sm:flex-nowrap items-center gap-2 shrink-0">
        <FilterDropdown
          bind:value={selectedType}
          options={typeOptions}
          allLabel="All Types"
          allCount={BUSINESS_TYPES.length}
          placeholder="Search business type..."
          icon={Store}
          widthClass="w-full sm:w-44"
          menuWidthClass="w-64"
        />

        <FilterDropdown
          bind:value={selectedZone}
          options={zoneOptions}
          allLabel="All Zones"
          allCount={zoneFilterOptions.length}
          placeholder="Search delivery zone..."
          icon={MapPin}
          widthClass="w-full sm:w-44"
          menuWidthClass="w-64"
        />

        <FilterDropdown
          bind:value={selectedStatus}
          options={statusOptions}
          allLabel="All Statuses"
          allCount={stores.length}
          searchable={false}
          icon={SlidersHorizontal}
          widthClass="w-full sm:w-44"
          menuWidthClass="w-56"
        />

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

        {#if selectedType !== "ALL"}
          <button
            type="button"
            onclick={() => (selectedType = "ALL")}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#5B4DFF]/10 text-[#4338CA] dark:text-indigo-200 border border-[#5B4DFF]/30 font-semibold cursor-pointer"
          >
            <Store class="w-3 h-3" />
            <span>{activeTypeLabel}</span>
            <X class="w-3 h-3 ml-0.5" />
          </button>
        {/if}

        {#if selectedZone !== "ALL"}
          <button
            type="button"
            onclick={() => (selectedZone = "ALL")}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#5B4DFF]/10 text-[#4338CA] dark:text-indigo-200 border border-[#5B4DFF]/30 font-semibold cursor-pointer"
          >
            <MapPin class="w-3 h-3" />
            <span>{activeZoneLabel}</span>
            <X class="w-3 h-3 ml-0.5" />
          </button>
        {/if}

        {#if selectedStatus !== "ALL"}
          <button
            type="button"
            onclick={() => (selectedStatus = "ALL")}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-500/30 font-semibold cursor-pointer"
          >
            <span>{activeStatusLabel}</span>
            <X class="w-3 h-3 ml-0.5" />
          </button>
        {/if}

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
