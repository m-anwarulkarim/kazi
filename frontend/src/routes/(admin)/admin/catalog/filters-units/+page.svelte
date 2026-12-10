<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    SlidersHorizontal,
    Layers,
    Plus,
    Pencil,
    Trash2,
    CheckCircle2,
    Circle,
    Loader2,
    FolderPlus,
  } from "lucide-svelte";
  import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

  interface CatalogFilter {
    id: string;
    slug: string;
    label: string;
    label_bn?: string;
    filter_type: string;
    tag_value: string;
    icon_name: string;
    sort_order: number;
    is_active: boolean;
  }

  interface UnitItem {
    id: string;
    group_id: string;
    code: string;
    label: string;
    label_bn?: string;
    sort_order: number;
    is_active: boolean;
  }

  interface UnitGroup {
    id: string;
    slug: string;
    name: string;
    name_bn?: string;
    sort_order: number;
    is_active: boolean;
    units: UnitItem[];
  }

  let activeTab = $state<"filters" | "units">("filters");
  let loading = $state(true);

  let filters = $state<CatalogFilter[]>([]);
  let unitGroups = $state<UnitGroup[]>([]);

  async function loadAll() {
    loading = true;
    try {
      const [fRes, uRes] = await Promise.all([
        api.get<CatalogFilter[]>("/admin/catalog-meta/filters"),
        api.get<UnitGroup[]>("/admin/catalog-meta/unit-groups"),
      ]);
      if (fRes.success && Array.isArray(fRes.data)) filters = fRes.data;
      if (uRes.success && Array.isArray(uRes.data)) {
        unitGroups = uRes.data;
      }
    } finally {
      loading = false;
    }
  }

  async function toggleFilter(f: CatalogFilter) {
    const res = await api.put(`/admin/catalog-meta/filters/${f.id}`, {
      is_active: !f.is_active,
    });
    if (res.success) {
      f.is_active = !f.is_active;
      filters = [...filters];
    }
  }

  async function deleteFilter(id: string) {
    const res = await api.delete(`/admin/catalog-meta/filters/${id}`);
    if (res.success) {
      filters = filters.filter((f) => f.id !== id);
      toast.success(t('ui_filter_deleted'));
    }
  }

  async function deleteUnit(id: string) {
    const res = await api.delete(`/admin/catalog-meta/units/${id}`);
    if (res.success) {
      await loadAll();
      toast.success(t('ui_unit_deleted'));
    }
  }

  async function deleteUnitGroup(id: string) {
    if (!confirm("Delete this unit group and its units?")) return;
    const res = await api.delete(`/admin/catalog-meta/unit-groups/${id}`);
    if (res.success) {
      await loadAll();
      toast.success("Unit group deleted");
    }
  }

  let searchQuery = $state('');
  let filteredFilters = $derived.by(() => {
    if (!searchQuery.trim()) return filters;
    const q = searchQuery.toLowerCase();
    return filters.filter((f) =>
      (f.label ?? '').toLowerCase().includes(q) ||
      (f.slug ?? '').toLowerCase().includes(q) ||
      (f.filter_type ?? '').toLowerCase().includes(q) ||
      (f.tag_value ?? '').toLowerCase().includes(q)
    );
  });
  let filteredUnitGroups = $derived.by(() => {
    if (!searchQuery.trim()) return unitGroups;
    const q = searchQuery.toLowerCase();
    return unitGroups.filter((g) =>
      (g.name ?? '').toLowerCase().includes(q) ||
      (g.slug ?? '').toLowerCase().includes(q) ||
      (g.units ?? []).some((u) => (u.label ?? '').toLowerCase().includes(q) || (u.code ?? '').toLowerCase().includes(q))
    );
  });

  onMount(() => {
    const tabParam = page.url.searchParams.get("tab");
    if (tabParam === "units") activeTab = "units";
    else if (tabParam === "filters") activeTab = "filters";
    void loadAll();
  });
</script>

<svelte:head>
  <title>{t('ui_filters_units_manager')} | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-6xl mx-auto space-y-5">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div>
      <h1 class="text-xl font-black text-slate-900 dark:text-white">
        {t('ui_dynamic_filters_unit_groups')}
      </h1>
      <p class="text-xs text-slate-500 mt-0.5">
        {t('ui_manage_storefront_dietary_sort_filters_and')}
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <div class="inline-flex p-1 rounded-xl bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700">
        <button
          type="button"
          onclick={() => (activeTab = "filters")}
          class="px-3.5 py-1.5 rounded-lg text-xs font-bold flex items-center gap-1.5 cursor-pointer {activeTab ===
          'filters'
            ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
            : 'text-slate-600 dark:text-slate-300'}"
        >
          <SlidersHorizontal class="w-3.5 h-3.5" />
          {t('ui_store_filters')} ({filters.length})
        </button>
        <button
          type="button"
          onclick={() => (activeTab = "units")}
          class="px-3.5 py-1.5 rounded-lg text-xs font-bold flex items-center gap-1.5 cursor-pointer {activeTab ===
          'units'
            ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
            : 'text-slate-600 dark:text-slate-300'}"
        >
          <Layers class="w-3.5 h-3.5" />
          {t('ui_unit_groups')} ({unitGroups.length})
        </button>
      </div>

      {#if activeTab === "filters"}
        <a
          href="/admin/catalog/filters-units/new?type=filter"
          class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-3.5 text-xs font-bold text-white shadow-sm shadow-[#5B4DFF]/25 hover:bg-[#4838F5] transition-colors"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>Add Filter</span>
        </a>
      {:else}
        <a
          href="/admin/catalog/filters-units/new?type=unit-group"
          class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
        >
          <FolderPlus class="w-3.5 h-3.5" />
          <span>Add Group</span>
        </a>
        <a
          href="/admin/catalog/filters-units/new?type=unit"
          class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-3.5 text-xs font-bold text-white shadow-sm shadow-[#5B4DFF]/25 hover:bg-[#4838F5] transition-colors"
        >
          <Plus class="w-3.5 h-3.5" />
          <span>Add Unit</span>
        </a>
      {/if}
    </div>
  </div>

  <SearchToolbar
    bind:value={searchQuery}
    placeholder="Search filters and units..."
    compact
    resultCount={activeTab === 'filters' ? filteredFilters.length : filteredUnitGroups.length}
    totalCount={activeTab === 'filters' ? filters.length : unitGroups.length}
  />

  {#if loading}
    <div class="py-16 flex items-center justify-center text-slate-400 gap-2 text-xs font-bold">
      <Loader2 class="w-4 h-4 animate-spin" />
      {t('loading')}
    </div>
  {:else if activeTab === "filters"}
    <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800">
      {#if filteredFilters.length === 0}
        <div class="py-14 text-center text-xs text-slate-400">
          No filters found.
        </div>
      {:else}
        {#each filteredFilters as f (f.id)}
          <div class="p-3.5 flex items-center justify-between gap-3">
            <div class="min-w-0">
              <p class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-2">
                <span>{f.label}</span>
                <span class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-[10px] font-bold uppercase text-slate-500">
                  {f.filter_type}
                </span>
              </p>
              <p class="text-[11px] text-slate-400 mt-0.5">
                slug: <code>{f.slug}</code> · tag: <code>{f.tag_value}</code>
              </p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                type="button"
                onclick={() => toggleFilter(f)}
                class="px-2.5 py-1 rounded-lg text-[11px] font-bold flex items-center gap-1 cursor-pointer {f.is_active
                  ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                  : 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
              >
                {#if f.is_active}
                  <CheckCircle2 class="w-3.5 h-3.5" /> Active
                {:else}
                  <Circle class="w-3.5 h-3.5" /> Hidden
                {/if}
              </button>
              <a
                href={`/admin/catalog/filters-units/${encodeURIComponent(f.id)}/edit?type=filter`}
                class="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                aria-label="Edit filter"
                title="Edit filter"
              >
                <Pencil class="w-3.5 h-3.5" />
              </a>
              <button
                type="button"
                onclick={() => deleteFilter(f.id)}
                class="p-1.5 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
                aria-label="Delete filter"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        {/each}
      {/if}
    </div>
  {:else}
    {#if filteredUnitGroups.length === 0}
      <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 py-14 text-center text-xs text-slate-400">
        No unit groups found.
      </div>
    {:else}
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
        {#each filteredUnitGroups as g (g.id)}
          <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3">
            <div class="flex items-center justify-between gap-2">
              <div class="min-w-0">
                <h3 class="text-sm font-black text-slate-900 dark:text-white truncate">{g.name}</h3>
                <p class="text-[10px] font-mono text-slate-400">{g.slug}</p>
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <span class="text-[10px] font-bold px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-500">
                  {g.units?.length || 0} units
                </span>
                <a
                  href={`/admin/catalog/filters-units/new?type=unit&group_id=${encodeURIComponent(g.id)}`}
                  class="p-1 rounded-lg text-slate-400 hover:text-[#5B4DFF] hover:bg-indigo-50 dark:hover:bg-indigo-950/40"
                  title="Add unit to this group"
                  aria-label="Add unit to this group"
                >
                  <Plus class="w-3.5 h-3.5" />
                </a>
                <button
                  type="button"
                  onclick={() => deleteUnitGroup(g.id)}
                  class="p-1 rounded-lg text-slate-400 hover:text-rose-500 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
                  aria-label="Delete unit group"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each g.units || [] as u (u.id)}
                <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200">
                  <span>{u.label}</span>
                  <code class="text-[10px] text-slate-400">({u.code})</code>
                  <a
                    href={`/admin/catalog/filters-units/${encodeURIComponent(u.id)}/edit?type=unit`}
                    class="text-slate-400 hover:text-slate-700"
                    aria-label="Edit unit"
                    title="Edit unit"
                  >
                    <Pencil class="w-3 h-3" />
                  </a>
                  <button
                    type="button"
                    onclick={() => deleteUnit(u.id)}
                    class="text-slate-400 hover:text-rose-500 cursor-pointer"
                    aria-label="Delete unit"
                  >
                    <Trash2 class="w-3 h-3" />
                  </button>
                </span>
              {/each}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</div>
