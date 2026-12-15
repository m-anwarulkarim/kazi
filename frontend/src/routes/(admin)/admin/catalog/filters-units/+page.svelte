<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { mediaUrl } from "$lib/utils/media-url";
  import { toast } from "svelte-sonner";
  import * as Select from "$lib/components/ui/select/index.js";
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
    Globe,
  } from "lucide-svelte";
  import SearchToolbar from "$lib/components/shared/SearchToolbar.svelte";

  interface VerticalOption {
    slug: string;
    name: string;
  }

  interface CatalogFilter {
    id: string;
    slug: string;
    label: string;
    label_bn?: string;
    filter_type: string;
    tag_value: string;
    icon_name: string;
    image_url?: string;
    vertical_slug?: string;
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
    vertical_slug?: string;
    sort_order: number;
    is_active: boolean;
    units: UnitItem[];
  }

  let activeTab = $state<"filters" | "units">("filters");
  let loading = $state(true);

  let filters = $state<CatalogFilter[]>([]);
  let unitGroups = $state<UnitGroup[]>([]);
  let verticals = $state<VerticalOption[]>([]);

  let searchQuery = $state("");
  let verticalFilter = $state<string>("all");

  function resolveVerticalLabel(slug?: string): string {
    const clean = (slug ?? "").trim().toLowerCase();
    if (!clean) return "Global";
    const match = verticals.find((v) => v.slug.toLowerCase() === clean);
    if (match) return match.name;
    return clean
      .split(/[-_]+/)
      .filter(Boolean)
      .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
      .join(" ");
  }

  function matchesVerticalFilter(slug?: string): boolean {
    if (verticalFilter === "all") return true;
    const clean = (slug ?? "").trim().toLowerCase();
    if (verticalFilter === "global") return clean === "";
    return clean === verticalFilter.toLowerCase();
  }

  async function loadAll() {
    loading = true;
    try {
      const [fRes, uRes, vRes] = await Promise.all([
        api.get<CatalogFilter[]>("/admin/catalog-meta/filters"),
        api.get<UnitGroup[]>("/admin/catalog-meta/unit-groups"),
        api.get<{ verticals?: VerticalOption[] } | VerticalOption[]>("/admin/verticals-tree"),
      ]);
      if (fRes.success && Array.isArray(fRes.data)) filters = fRes.data;
      if (uRes.success && Array.isArray(uRes.data)) {
        unitGroups = uRes.data;
      }
      if (vRes.success && vRes.data) {
        const raw = Array.isArray((vRes.data as { verticals?: VerticalOption[] }).verticals)
          ? (vRes.data as { verticals: VerticalOption[] }).verticals
          : Array.isArray(vRes.data)
            ? vRes.data
            : [];
        verticals = raw
          .filter((v) => v && typeof v.slug === "string" && v.slug.trim() !== "")
          .map((v) => ({ slug: v.slug, name: v.name || v.slug }));
      }
    } finally {
      loading = false;
    }
  }

  async function toggleFilter(f: CatalogFilter) {
    const nextState = !f.is_active;
    const res = await api.put(`/admin/catalog-meta/filters/${f.id}`, {
      is_active: nextState,
    });
    if (res.success) {
      f.is_active = nextState;
      filters = [...filters];
      toast.success(nextState ? "Filter activated" : "Filter hidden");
    } else {
      toast.error(res.error || "Failed to update filter");
    }
  }

  async function toggleUnitGroup(g: UnitGroup) {
    const nextState = !g.is_active;
    const res = await api.put(`/admin/catalog-meta/unit-groups/${g.id}`, {
      is_active: nextState,
    });
    if (res.success) {
      g.is_active = nextState;
      unitGroups = [...unitGroups];
      toast.success(nextState ? "Unit group activated" : "Unit group hidden");
    } else {
      toast.error(res.error || "Failed to update unit group");
    }
  }

  async function toggleUnit(g: UnitGroup, u: UnitItem) {
    const nextState = !u.is_active;
    const res = await api.put(`/admin/catalog-meta/units/${u.id}`, {
      is_active: nextState,
    });
    if (res.success) {
      u.is_active = nextState;
      g.units = [...(g.units ?? [])];
      unitGroups = [...unitGroups];
      toast.success(nextState ? "Unit activated" : "Unit hidden");
    } else {
      toast.error(res.error || "Failed to update unit");
    }
  }

  async function deleteFilter(id: string) {
    const res = await api.delete(`/admin/catalog-meta/filters/${id}`);
    if (res.success) {
      filters = filters.filter((f) => f.id !== id);
      toast.success("Filter deleted");
    }
  }

  async function deleteUnit(id: string) {
    const res = await api.delete(`/admin/catalog-meta/units/${id}`);
    if (res.success) {
      await loadAll();
      toast.success("Unit deleted");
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

  let filteredFilters = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return filters.filter((f) => {
      if (!matchesVerticalFilter(f.vertical_slug)) return false;
      if (!q) return true;
      return (
        (f.label ?? "").toLowerCase().includes(q) ||
        (f.slug ?? "").toLowerCase().includes(q) ||
        (f.filter_type ?? "").toLowerCase().includes(q) ||
        (f.tag_value ?? "").toLowerCase().includes(q) ||
        resolveVerticalLabel(f.vertical_slug).toLowerCase().includes(q)
      );
    });
  });

  let filteredUnitGroups = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    return unitGroups.filter((g) => {
      if (!matchesVerticalFilter(g.vertical_slug)) return false;
      if (!q) return true;
      return (
        (g.name ?? "").toLowerCase().includes(q) ||
        (g.slug ?? "").toLowerCase().includes(q) ||
        resolveVerticalLabel(g.vertical_slug).toLowerCase().includes(q) ||
        (g.units ?? []).some(
          (u) =>
            (u.label ?? "").toLowerCase().includes(q) ||
            (u.code ?? "").toLowerCase().includes(q)
        )
      );
    });
  });

  const activeResultCount = $derived(
    activeTab === "filters" ? filteredFilters.length : filteredUnitGroups.length
  );
  const activeTotalCount = $derived(
    activeTab === "filters" ? filters.length : unitGroups.length
  );

  onMount(() => {
    const tabParam = page.url.searchParams.get("tab");
    if (tabParam === "units") activeTab = "units";
    else if (tabParam === "filters") activeTab = "filters";
    void loadAll();
  });
</script>

<svelte:head>
  <title>Filters &amp; Units Manager | KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-6xl mx-auto space-y-5">
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
    <div>
      <h1 class="text-xl font-black text-slate-900 dark:text-white">
        Dynamic Filters &amp; Unit Groups
      </h1>
      <p class="text-xs text-slate-500 mt-0.5">
        Manage storefront dietary, attribute, and sort filters alongside vertical-scoped product measurement units.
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
          Store Filters ({filters.length})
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
          Unit Groups ({unitGroups.length})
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
    placeholder="Search filters, units, or verticals..."
    compact
    resultCount={activeResultCount}
    totalCount={activeTotalCount}
  >
    {#snippet filters()}
      <div class="w-48">
        <Select.Root
          type="single"
          value={verticalFilter}
          onValueChange={(v) => (verticalFilter = v || "all")}
        >
          <Select.Trigger
            aria-label="Filter by vertical scope"
            class="h-10 w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/80 text-xs font-semibold text-slate-700 dark:text-slate-200"
          >
            <span class="flex items-center gap-1.5 truncate">
              <Globe class="w-3.5 h-3.5 text-slate-400 shrink-0" />
              <span class="truncate">
                {verticalFilter === "all"
                  ? "All Verticals"
                  : verticalFilter === "global"
                    ? "Global Only"
                    : resolveVerticalLabel(verticalFilter)}
              </span>
            </span>
          </Select.Trigger>
          <Select.Content class="max-h-72 overflow-y-auto">
            <Select.Item value="all" label="All Verticals">All Verticals</Select.Item>
            <Select.Item value="global" label="Global Only">Global Only</Select.Item>
            {#each verticals as v (v.slug)}
              <Select.Item value={v.slug} label={v.name}>{v.name}</Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>
    {/snippet}
  </SearchToolbar>

  {#if loading}
    <div class="py-16 flex items-center justify-center text-slate-400 gap-2 text-xs font-bold">
      <Loader2 class="w-4 h-4 animate-spin" />
      Loading...
    </div>
  {:else if activeTab === "filters"}
    <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800">
      {#if filteredFilters.length === 0}
        <div class="py-14 text-center text-xs text-slate-400">
          No filters found.
        </div>
      {:else}
        {#each filteredFilters as f (f.id)}
          {@const scopeLabel = resolveVerticalLabel(f.vertical_slug)}
          {@const isGlobal = !(f.vertical_slug ?? "").trim()}
          <div class="p-3.5 flex items-center justify-between gap-3">
            <div class="flex items-center gap-3 min-w-0">
              {#if f.image_url}
                <div class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800">
                  <img
                    src={mediaUrl(f.image_url)}
                    alt={f.label}
                    class="h-full w-full object-contain p-1"
                  />
                </div>
              {/if}
              <div class="min-w-0">
              <p class="text-xs font-black text-slate-900 dark:text-white flex flex-wrap items-center gap-1.5">
                <span>{f.label}</span>
                <span class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-[10px] font-bold uppercase text-slate-500">
                  {f.filter_type}
                </span>
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[10px] font-bold {isGlobal
                    ? 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'
                    : 'bg-indigo-50 dark:bg-indigo-950/50 text-indigo-700 dark:text-indigo-300'}"
                >
                  <Globe class="w-2.5 h-2.5" />
                  {scopeLabel}
                </span>
              </p>
              <p class="text-[11px] text-slate-400 mt-0.5">
                slug: <code>{f.slug}</code> · tag: <code>{f.tag_value}</code>
              </p>
              </div>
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
          {@const scopeLabel = resolveVerticalLabel(g.vertical_slug)}
          {@const isGlobal = !(g.vertical_slug ?? "").trim()}
          <div class="rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3 {!g.is_active ? 'opacity-75' : ''}">
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0 space-y-1">
                <h3 class="text-sm font-black text-slate-900 dark:text-white truncate">{g.name}</h3>
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="text-[10px] font-mono text-slate-400">{g.slug}</span>
                  <span
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[10px] font-bold {isGlobal
                      ? 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'
                      : 'bg-indigo-50 dark:bg-indigo-950/50 text-indigo-700 dark:text-indigo-300'}"
                  >
                    <Globe class="w-2.5 h-2.5" />
                    {scopeLabel}
                  </span>
                </div>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  onclick={() => toggleUnitGroup(g)}
                  class="px-2 py-1 rounded-lg text-[10px] font-bold inline-flex items-center gap-1 cursor-pointer {g.is_active
                    ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                    : 'bg-slate-100 dark:bg-slate-800 text-slate-500'}"
                  title={g.is_active ? "Hide unit group" : "Activate unit group"}
                >
                  {#if g.is_active}
                    <CheckCircle2 class="w-3 h-3" /> Active
                  {:else}
                    <Circle class="w-3 h-3" /> Hidden
                  {/if}
                </button>
                <a
                  href={`/admin/catalog/filters-units/${encodeURIComponent(g.id)}/edit?type=unit-group`}
                  class="p-1 rounded-lg text-slate-400 hover:text-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                  title="Edit unit group"
                  aria-label="Edit unit group"
                >
                  <Pencil class="w-3.5 h-3.5" />
                </a>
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
                  title="Delete unit group"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <div class="flex items-center justify-between text-[10px] font-bold text-slate-400">
              <span>{g.units?.length || 0} units</span>
            </div>

            <div class="flex flex-wrap gap-1.5">
              {#each g.units || [] as u (u.id)}
                <span
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl border text-xs font-bold transition-colors {u.is_active
                    ? 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200'
                    : 'bg-slate-100/70 dark:bg-slate-900 border-dashed border-slate-300 dark:border-slate-700 text-slate-400 line-through'}"
                >
                  <button
                    type="button"
                    onclick={() => toggleUnit(g, u)}
                    class="inline-flex items-center cursor-pointer {u.is_active
                      ? 'text-emerald-600 hover:text-emerald-700'
                      : 'text-slate-400 hover:text-slate-600'}"
                    title={u.is_active ? "Active — click to hide unit" : "Hidden — click to activate unit"}
                    aria-label={u.is_active ? "Hide unit" : "Activate unit"}
                  >
                    {#if u.is_active}
                      <CheckCircle2 class="w-3 h-3" />
                    {:else}
                      <Circle class="w-3 h-3" />
                    {/if}
                  </button>
                  <span>{u.label}</span>
                  <code class="text-[10px] text-slate-400 no-underline">({u.code})</code>
                  <a
                    href={`/admin/catalog/filters-units/${encodeURIComponent(u.id)}/edit?type=unit`}
                    class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"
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
                    title="Delete unit"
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
