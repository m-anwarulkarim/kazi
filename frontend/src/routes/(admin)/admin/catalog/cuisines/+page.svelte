<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import * as Tabs from "$lib/components/ui/tabs/index.js";
  import {
    UtensilsCrossed,
    Plus,
    Search,
    Star,
    Pencil,
    Trash2,
    ArrowUp,
    ArrowDown,
    X,
    Save,
    Store,
    Sparkles,
    CheckCircle2,
    RefreshCw,
    Package,
    Upload,
    Loader2,
    CornerDownRight,
    Layers,
    ChevronRight,
    ChevronsUpDown,
  } from "lucide-svelte";
  import { collectParentIds, filterTree, flattenVisible } from "$lib/utils/category-tree";

  interface SuggestionItem {
    category_name: string;
    category_name_bn: string;
    sort_order: number;
  }

  interface CuisineItem {
    id: string;
    parent_id?: string | null;
    name: string;
    name_bn: string;
    slug: string;
    icon_url: string;
    cover_url: string;
    description: string;
    description_bn: string;
    color_hex: string;
    sort_order: number;
    is_active: boolean;
    is_featured: boolean;
    store_count: number;
    suggested_categories?: SuggestionItem[];
    vertical?: string;
    children?: CuisineItem[];
  }

  const VERTICALS = [
    { key: "food", en: "Food & Cuisines", bn: "খাবার ও কুইজিন" },
    { key: "grocery_mart", en: "Turbo Mart", bn: "টার্বো মার্ট" },
    { key: "pharmacy", en: "Pharmacy", bn: "ফার্মেসি" },
  ];
  let vertical = $state("food");
  let fParentId = $state<string>("");
  let uploading = $state<"" | "icon" | "cover">("");

  let cuisines = $state<CuisineItem[]>([]);
  let loading = $state(true);
  let nestedCuisinesEnabled = $state(false);
  let subCuisinesCount = $state(0);
  let togglingNested = $state(false);
  let searchQuery = $state("");
  let filterMode = $state<"all" | "active" | "featured">("all");
  let reordering = $state(false);

  // Modal state
  let modalOpen = $state(false);
  let modalMode = $state<"create" | "edit">("create");
  let editingId = $state<string | null>(null);
  let saving = $state(false);

  let fName = $state("");
  let fNameBn = $state("");
  let fSlug = $state("");
  let fIconUrl = $state("");
  let fCoverUrl = $state("");
  let fDescription = $state("");
  let fDescriptionBn = $state("");
  let fColorHex = $state("#2E7D32");
  let fSortOrder = $state(0);
  let fIsActive = $state(true);
  let fIsFeatured = $state(false);
  let fSuggestions = $state<SuggestionItem[]>([]);
  let newSugEn = $state("");
  let newSugBn = $state("");

  // Manage Cuisine Products modal state
  let prodModalOpen = $state(false);
  let prodCuisine = $state<CuisineItem | null>(null);
  let prodLoading = $state(false);
  let prodSaving = $state(false);
  let allProducts = $state<{ id: string; name: string; store_name?: string; image_url?: string }[]>([]);
  let selectedProdIds = $state<string[]>([]);
  let prodSearch = $state("");

  const filteredModalProducts = $derived.by(() => {
    const q = prodSearch.trim().toLowerCase();
    if (!q) return allProducts;
    return allProducts.filter(
      (p) => p.name.toLowerCase().includes(q) || (p.store_name || "").toLowerCase().includes(q)
    );
  });

  async function openProductsModal(c: CuisineItem) {
    prodCuisine = c;
    prodSearch = "";
    prodModalOpen = true;
    prodLoading = true;
    try {
      const res = await api.get<{
        product_ids: string[];
        products: { id: string; name: string; store_name?: string; image_url?: string }[];
      }>(`/admin/cuisines/${c.id}/products`);
      if (res.data) {
        selectedProdIds = res.data.product_ids || [];
        allProducts = res.data.products || [];
      }
    } catch (err: any) {
      toast.error(err?.message || "Failed to load cuisine products");
    } finally {
      prodLoading = false;
    }
  }

  async function saveCuisineProducts() {
    if (!prodCuisine) return;
    prodSaving = true;
    try {
      await api.put(`/admin/cuisines/${prodCuisine.id}/products`, {
        product_ids: selectedProdIds,
      });
      toast.success(t('ui_cuisine_products_updated'));
      prodModalOpen = false;
    } catch (err: any) {
      toast.error(err?.message || "Failed to save cuisine products");
    } finally {
      prodSaving = false;
    }
  }

  const isBn = $derived(i18n.isBangla);

  function flattenCuisines(list: CuisineItem[]): CuisineItem[] {
    const out: CuisineItem[] = [];
    for (const item of list) {
      out.push(item);
      if (item.children?.length) {
        out.push(...flattenCuisines(item.children));
      }
    }
    return out;
  }

  const flatCuisines = $derived(flattenCuisines(cuisines));
  /** depth of every node in the tree (0 = top level) for indentation */
  const depthById = $derived.by(() => {
    const m = new Map<string, number>();
    const walk = (list: CuisineItem[], d: number) => {
      for (const n of list) {
        m.set(n.id, d);
        if (n.children?.length) walk(n.children, d + 1);
      }
    };
    walk(cuisines, 0);
    return m;
  });
  /** ids of a node and all its descendants (a node cannot be moved under itself) */
  function subtreeIds(node: CuisineItem | undefined): Set<string> {
    const out = new Set<string>();
    const walk = (n: CuisineItem) => {
      out.add(n.id);
      n.children?.forEach(walk);
    };
    if (node) walk(node);
    return out;
  }
  const parentOptions = $derived.by(() => {
    const blocked = subtreeIds(flatCuisines.find((c) => c.id === editingId));
    return flatCuisines
      .filter((c) => (c.vertical || "food") === vertical && !blocked.has(c.id))
      .map((c) => ({ id: c.id, label: `${"— ".repeat(depthById.get(c.id) ?? 0)}${c.name}` }));
  });
  const inVertical = $derived(flatCuisines.filter((c) => (c.vertical || "food") === vertical));
  const totalCount = $derived(inVertical.length);
  const activeCount = $derived(inVertical.filter((c) => c.is_active).length);
  const featuredCount = $derived(inVertical.filter((c) => c.is_featured).length);

  // Accordion expand/collapse state (starts collapsed so root cuisines #1, #2, #3 stay clean).
  let expanded = $state<Set<string>>(new Set());
  function toggleExpand(id: string) {
    const next = new Set(expanded);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    expanded = next;
  }

  const verticalRoots = $derived(cuisines.filter((c) => (c.vertical || "food") === vertical));
  const hasAnySubCuisines = $derived(verticalRoots.some((c) => (c.children?.length ?? 0) > 0));
  const forceOpenCuisines = $derived(Boolean(searchQuery.trim() || filterMode !== "all"));

  const visibleCuisineTree = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase();
    if (!q && filterMode === "all") return verticalRoots;
    return filterTree(verticalRoots, (c) => {
      if (filterMode === "active" && !c.is_active) return false;
      if (filterMode === "featured" && !c.is_featured) return false;
      if (!q) return true;
      return (
        c.name.toLowerCase().includes(q) ||
        (c.name_bn || "").toLowerCase().includes(q) ||
        c.slug.toLowerCase().includes(q)
      );
    });
  });

  const cuisineRows = $derived(flattenVisible(visibleCuisineTree, expanded, forceOpenCuisines));

  async function fetchCuisines() {
    loading = true;
    try {
      const [res, settingsRes] = await Promise.all([
        api.get<CuisineItem[]>("/admin/cuisines"),
        api.get<{ nested_cuisines_enabled: boolean; sub_cuisines_count: number }>("/admin/cuisines/settings").catch(() => null),
      ]);
      cuisines = Array.isArray(res.data) ? res.data : [];
      if (settingsRes?.data) {
        nestedCuisinesEnabled = Boolean(settingsRes.data.nested_cuisines_enabled);
        subCuisinesCount = Number(settingsRes.data.sub_cuisines_count || 0);
      }
    } catch (e: any) {
      toast.error(e?.message || "Failed to load cuisines");
    } finally {
      loading = false;
    }
  }

  async function toggleNestedCuisines(next: boolean) {
    if (togglingNested) return;
    togglingNested = true;
    try {
      const res = await api.put<{ nested_cuisines_enabled: boolean; sub_cuisines_count: number }>(
        "/admin/cuisines/settings",
        { nested_cuisines_enabled: next },
      );
      nestedCuisinesEnabled = res.data ? Boolean(res.data.nested_cuisines_enabled) : next;
      if (res.data) {
        subCuisinesCount = Number(res.data.sub_cuisines_count || 0);
      }
      toast.success(
        nestedCuisinesEnabled
          ? t('ui_nested_sub_cuisines_enabled_across_admin_p')
          : t('ui_nested_sub_cuisines_disabled_showing_root_'),
      );
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to update setting");
    } finally {
      togglingNested = false;
    }
  }

  onMount(fetchCuisines);

  function openCreate(parent?: CuisineItem) {
    modalMode = "create";
    editingId = null;
    fParentId = nestedCuisinesEnabled ? (parent?.id ?? "") : "";
    fName = "";
    fNameBn = "";
    fSlug = "";
    fIconUrl = "";
    fCoverUrl = "";
    fDescription = "";
    fDescriptionBn = "";
    fColorHex = "#2E7D32";
    fSortOrder = (parent?.children?.length ?? inVertical.filter((c) => !c.parent_id).length) + 1;
    fIsActive = true;
    fIsFeatured = false;
    fSuggestions = [];
    newSugEn = "";
    newSugBn = "";
    modalOpen = true;
  }

  function openEdit(c: CuisineItem) {
    modalMode = "edit";
    editingId = c.id;
    fParentId = c.parent_id ?? "";
    fName = c.name;
    fNameBn = c.name_bn || "";
    fSlug = c.slug || "";
    fIconUrl = c.icon_url || "";
    fCoverUrl = c.cover_url || "";
    fDescription = c.description || "";
    fDescriptionBn = c.description_bn || "";
    fColorHex = c.color_hex || "#2E7D32";
    fSortOrder = c.sort_order ?? 0;
    fIsActive = c.is_active;
    fIsFeatured = c.is_featured;
    fSuggestions = c.suggested_categories ? c.suggested_categories.map((s) => ({ ...s })) : [];
    newSugEn = "";
    newSugBn = "";
    modalOpen = true;
  }

  function addSuggestion() {
    const en = newSugEn.trim();
    if (!en) return;
    if (fSuggestions.some((s) => s.category_name.toLowerCase() === en.toLowerCase())) {
      toast.error(t('ui_already_added'));
      return;
    }
    fSuggestions = [
      ...fSuggestions,
      {
        category_name: en,
        category_name_bn: newSugBn.trim(),
        sort_order: fSuggestions.length + 1,
      },
    ];
    newSugEn = "";
    newSugBn = "";
  }

  function removeSuggestion(idx: number) {
    fSuggestions = fSuggestions.filter((_, i) => i !== idx);
  }

  async function saveCuisine(e: Event) {
    e.preventDefault();
    if (fName.trim().length < 2) {
      toast.error(t('ui_cuisine_name_must_be_at_least_2_characters'));
      return;
    }
    saving = true;
    const payload = {
      name: fName.trim(),
      name_bn: fNameBn.trim(),
      slug: fSlug.trim(),
      icon_url: fIconUrl.trim(),
      cover_url: fCoverUrl.trim(),
      description: fDescription.trim(),
      description_bn: fDescriptionBn.trim(),
      color_hex: fColorHex.trim(),
      sort_order: Number(fSortOrder) || 0,
      is_active: fIsActive,
      is_featured: fIsFeatured,
      parent_id: nestedCuisinesEnabled ? (fParentId || null) : null,
      vertical,
      suggested_categories: fSuggestions,
    };
    try {
      if (modalMode === "create") {
        await api.post("/admin/cuisines", payload);
        toast.success(t('ui_cuisine_created'));
      } else if (editingId) {
        await api.put(`/admin/cuisines/${editingId}`, payload);
        toast.success(t('ui_cuisine_updated'));
      }
      modalOpen = false;
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to save cuisine");
    } finally {
      saving = false;
    }
  }

  async function toggleStatus(c: CuisineItem) {
    try {
      await api.put(`/admin/catalog/global-categories/${c.id}/status`, {});
      c.is_active = !c.is_active;
      cuisines = [...cuisines];
    } catch (err: any) {
      toast.error(err?.message || "Failed to update status");
    }
  }

  async function toggleFeatured(c: CuisineItem) {
    try {
      await api.patch(`/admin/cuisines/${c.id}/featured`, {});
      c.is_featured = !c.is_featured;
      cuisines = [...cuisines];
    } catch (err: any) {
      toast.error(err?.message || "Failed to toggle featured");
    }
  }

  async function deleteCuisine(c: CuisineItem) {
    if (!confirm(t('ui_delete_cuisine', { p0: c.name }))) return;
    try {
      await api.delete(`/admin/cuisines/${c.id}`);
      toast.success(t('ui_cuisine_deleted'));
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to delete cuisine");
    }
  }

  /** Swap a node with its previous/next sibling (same parent) and persist both sort orders. */
  async function moveOrder(c: CuisineItem, delta: -1 | 1) {
    const siblings = inVertical
      .filter((x) => (x.parent_id ?? null) === (c.parent_id ?? null))
      .sort((a, b) => a.sort_order - b.sort_order || a.name.localeCompare(b.name));
    const idx = siblings.findIndex((x) => x.id === c.id);
    const target = idx + delta;
    if (idx < 0 || target < 0 || target >= siblings.length) return;
    [siblings[idx], siblings[target]] = [siblings[target], siblings[idx]];
    const items = siblings.map((n, k) => ({ id: n.id, sort_order: k + 1 }));
    reordering = true;
    try {
      await api.put("/admin/cuisines/reorder", { items });
      await fetchCuisines();
    } catch (err: any) {
      toast.error(err?.message || "Failed to reorder");
    } finally {
      reordering = false;
    }
  }

  /** Upload an image to the media store and put its URL in the icon/cover field. */
  async function uploadImage(kind: "icon" | "cover", e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    uploading = kind;
    try {
      const fd = new FormData();
      fd.append("file", file);
      const res = await api.upload<{ url: string }>("/upload?folder=categories", fd);
      if (res.success && res.data?.url) {
        if (kind === "icon") fIconUrl = res.data.url;
        else fCoverUrl = res.data.url;
        toast.success(t('ui_image_uploaded_2'));
      } else {
        toast.error(res.error || res.message || "Upload failed");
      }
    } catch (err: any) {
      toast.error(err?.message || "Upload failed");
    } finally {
      uploading = "";
      input.value = "";
    }
  }
</script>

<svelte:head>
  <title>{t('ui_cuisine_management_kazi_admin')}</title>
</svelte:head>

<div class="p-4 sm:p-6 max-w-7xl mx-auto space-y-6">
  <!-- Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
    <div class="flex items-center gap-3">
      <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white flex items-center justify-center shadow-lg shadow-emerald-500/20">
        <UtensilsCrossed class="w-5 h-5" />
      </div>
      <div>
        <h1 class="text-xl font-black text-slate-900 dark:text-white">
          {t('ui_cuisine_management')}
        </h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          {t('ui_manage_master_cuisines_used_by_merchants_a')}
        </p>
      </div>
    </div>

    <div class="flex items-center gap-2">
      <Button variant="outline" size="sm" onclick={fetchCuisines} disabled={loading}>
        <RefreshCw class="w-4 h-4 mr-1.5 {loading ? 'animate-spin' : ''}" />
        {t('refresh')}
      </Button>
      <Button size="sm" onclick={() => openCreate()} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
        <Plus class="w-4 h-4 mr-1.5" />
        {t('ui_new_cuisine')}
      </Button>
    </div>
  </div>

  <!-- Nested / Sub-Cuisines Global Control -->
  <div
    class="rounded-2xl border p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 transition-colors {nestedCuisinesEnabled
      ? 'border-emerald-200 dark:border-emerald-900/50 bg-emerald-50/50 dark:bg-emerald-950/20'
      : 'border-amber-200/90 dark:border-amber-900/50 bg-amber-50/50 dark:bg-amber-950/20'}"
  >
    <div class="flex items-start gap-3">
      <div
        class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 {nestedCuisinesEnabled
          ? 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400'
          : 'bg-amber-500/15 text-amber-600 dark:text-amber-400'}"
      >
        <Layers class="w-4 h-4" />
      </div>
      <div>
        <div class="flex items-center gap-2 flex-wrap">
          <p class="text-sm font-black text-slate-900 dark:text-white">
            {t('ui_nested_sub_cuisines')}
          </p>
          <span
            class="px-2 py-0.5 rounded-full text-[10px] font-bold {nestedCuisinesEnabled
              ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
              : 'bg-amber-500/15 text-amber-700 dark:text-amber-300'}"
          >
            {nestedCuisinesEnabled
              ? t('ui_on_multi_level')
              : t('ui_off_root_only')}
          </span>
        </div>
        <p class="text-xs text-slate-600 dark:text-slate-400 mt-0.5">
          {#if nestedCuisinesEnabled}
            {t('ui_multi_level_sub_cuisines_are_visible_in_bo')}
          {:else}
            {isBn
              ? `শুধুমাত্র রুট কুইজিন দেখানো হচ্ছে। ${subCuisinesCount}টি সাব-কুইজিন অ্যাডমিন ও কাস্টমার পেজে হাইড আছে (ডেটা নিরাপদ আছে)।`
              : `Only root cuisines are shown. ${subCuisinesCount} sub-cuisine${subCuisinesCount === 1 ? '' : 's'} hidden in Admin & Public storefront (data is preserved).`}
          {/if}
        </p>
      </div>
    </div>

    <div class="flex items-center gap-2.5 shrink-0 self-end sm:self-center">
      {#if togglingNested}
        <Loader2 class="w-4 h-4 animate-spin text-slate-400" />
      {/if}
      <Switch
        checked={nestedCuisinesEnabled}
        disabled={togglingNested}
        onCheckedChange={toggleNestedCuisines}
      />
    </div>
  </div>

  <!-- Vertical tabs: each storefront reads its own category tree -->
  <Tabs.Root value={vertical} onValueChange={(v) => (vertical = v)}>
    <Tabs.List>
      {#each VERTICALS as v (v.key)}
        <Tabs.Trigger value={v.key}>{isBn ? v.bn : v.en}</Tabs.Trigger>
      {/each}
    </Tabs.List>
  </Tabs.Root>

  <!-- KPI Cards -->
  <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 flex items-center justify-center">
        <UtensilsCrossed class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{t('ui_total_cuisines')}</p>
        <p class="text-2xl font-black text-slate-900 dark:text-white">{totalCount}</p>
      </div>
    </div>

    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
        <CheckCircle2 class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{t('ui_active_2')}</p>
        <p class="text-2xl font-black text-emerald-600 dark:text-emerald-400">{activeCount}</p>
      </div>
    </div>

    <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex items-center gap-3">
      <div class="w-10 h-10 rounded-xl bg-amber-500/10 text-amber-500 flex items-center justify-center">
        <Sparkles class="w-5 h-5" />
      </div>
      <div>
        <p class="text-xs text-slate-500 dark:text-slate-400">{t('ui_featured_2')}</p>
        <p class="text-2xl font-black text-amber-500">{featuredCount}</p>
      </div>
    </div>
  </div>

  <!-- Search & Filter Toolbar -->
  <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
    <div class="relative flex-1 max-w-md">
      <Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
      <Input
        bind:value={searchQuery}
        placeholder={t('ui_search_cuisines_by_name_or_slug')}
        class="pl-9 rounded-xl"
      />
    </div>
    <div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800/70 p-1 rounded-xl">
      {#each [
        { key: "all", label: t('filter_all') },
        { key: "active", label: t('active') },
        { key: "featured", label: t('featured') },
      ] as tab}
        <button
          type="button"
          onclick={() => (filterMode = tab.key as "all" | "active" | "featured")}
          class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {filterMode === tab.key
            ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-xs'
            : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
        >
          {tab.label}
        </button>
      {/each}
    </div>
    {#if hasAnySubCuisines}
      <Button
        type="button"
        variant="outline"
        size="sm"
        onclick={() => {
          const allParents = collectParentIds(verticalRoots);
          expanded = expanded.size >= allParents.size ? new Set() : allParents;
        }}
        class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
      >
        <ChevronsUpDown class="w-3.5 h-3.5" />
        <span>
          {expanded.size > 0
            ? (isBn ? "সব বন্ধ করুন" : "Collapse All")
            : (isBn ? "সব খুলুন" : "Expand All")}
        </span>
      </Button>
    {/if}
  </div>

  <!-- Table -->
  <div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs">
    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead>
          <tr class="border-b border-slate-100 dark:border-slate-800 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400 bg-slate-50/70 dark:bg-slate-800/40">
            <th class="py-3 px-4">{isBn ? "অবস্থান" : "Position"}</th>
            <th class="py-3 px-4">{t('ui_cuisine')}</th>
            <th class="py-3 px-4">{t('ui_color')}</th>
            <th class="py-3 px-4">{t('ui_suggested_categories')}</th>
            <th class="py-3 px-4">{t('merchants')}</th>
            <th class="py-3 px-4">{t('comm_col_status')}</th>
            <th class="py-3 px-4 text-right">{t('actions')}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-sm">
          {#if loading}
            <tr>
              <td colspan="7" class="py-12 text-center text-slate-400 text-xs">
                {t('ui_loading_cuisines')}
              </td>
            </tr>
          {:else if cuisineRows.length === 0}
            <tr>
              <td colspan="7" class="py-12 text-center text-slate-400 text-xs">
                {t('ui_no_cuisines_found')}
              </td>
            </tr>
          {:else}
            {#each cuisineRows as row (row.node.id)}
              {@const c = row.node}
              <tr class="transition-colors {row.depth > 0 ? 'bg-indigo-50/30 dark:bg-indigo-950/15' : 'hover:bg-slate-50/70 dark:hover:bg-slate-800/30'}">
                <td class="py-3 px-4 {row.depth > 0 ? 'border-l-2 border-[#5B4DFF]/40' : ''}">
                  <div class="flex items-center gap-1">
                    <span
                      class="inline-flex min-w-[2.25rem] items-center justify-center rounded-md px-1.5 py-0.5 font-mono text-[11px] font-bold {row.depth === 0
                        ? 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-200'
                        : 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'}"
                      title={isBn ? `ডিসপ্লে সিরিয়াল #${row.positionPath}` : `Display position #${row.positionPath}`}
                    >
                      #{row.positionPath}
                    </span>
                    {#if filterMode === "all" && !searchQuery.trim()}
                      <button
                        type="button"
                        disabled={reordering}
                        onclick={() => moveOrder(c, -1)}
                        class="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-700 disabled:opacity-30 cursor-pointer"
                        title="Move up"
                      >
                        <ArrowUp class="w-3.5 h-3.5" />
                      </button>
                      <button
                        type="button"
                        disabled={reordering}
                        onclick={() => moveOrder(c, 1)}
                        class="p-1 rounded hover:bg-slate-200 dark:hover:bg-slate-700 disabled:opacity-30 cursor-pointer"
                        title="Move down"
                      >
                        <ArrowDown class="w-3.5 h-3.5" />
                      </button>
                    {/if}
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-2.5" style="padding-left: {row.depth * 22}px">
                    {#if row.hasChildren}
                      <button
                        type="button"
                        onclick={() => toggleExpand(c.id)}
                        aria-expanded={row.isOpen}
                        class="w-6 h-6 rounded-lg flex items-center justify-center shrink-0 transition-colors cursor-pointer {row.isOpen
                          ? 'bg-[#5B4DFF]/10 text-[#5B4DFF]'
                          : 'text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800'}"
                      >
                        <ChevronRight class="w-4 h-4 transition-transform duration-200 {row.isOpen ? 'rotate-90' : ''}" />
                      </button>
                    {:else if row.depth > 0}
                      <CornerDownRight class="w-4 h-4 text-[#5B4DFF]/50 shrink-0" />
                    {:else}
                      <span class="w-6 shrink-0"></span>
                    {/if}
                    <div
                      class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 overflow-hidden border border-slate-200 dark:border-slate-700"
                      style="background-color: {c.color_hex ? c.color_hex + '1A' : '#10b9811A'}"
                    >
                      {#if c.icon_url}
                        <img src={c.icon_url} alt={c.name} class="w-full h-full object-cover" />
                      {:else}
                        <UtensilsCrossed class="w-4 h-4" style="color: {c.color_hex || '#10b981'}" />
                      {/if}
                    </div>
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-2">
                        {#if row.hasChildren}
                          <button
                            type="button"
                            onclick={() => toggleExpand(c.id)}
                            class="font-bold text-slate-900 dark:text-white hover:text-[#5B4DFF] truncate text-left transition-colors cursor-pointer"
                          >
                            {c.name}
                          </button>
                          <button
                            type="button"
                            onclick={() => toggleExpand(c.id)}
                            aria-expanded={row.isOpen}
                            class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[10px] font-bold transition-all cursor-pointer {row.isOpen
                              ? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
                              : 'border-slate-200 bg-slate-50 text-slate-600 hover:border-[#5B4DFF]/40 hover:text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300'}"
                          >
                            <span>
                              {row.childCount}
                              {isBn ? "টি সাব-কুইজিন" : row.childCount === 1 ? "sub-cuisine" : "sub-cuisines"}
                            </span>
                            <ChevronRight class="w-3 h-3 transition-transform duration-200 {row.isOpen ? 'rotate-90' : ''}" />
                          </button>
                        {:else}
                          <p class="font-bold text-slate-900 dark:text-white truncate">{c.name}</p>
                        {/if}
                      </div>
                      <p class="text-xs text-slate-500 dark:text-slate-400 truncate">
                        {c.name_bn || "—"} · <span class="font-mono text-[11px]">{c.slug}</span>
                      </p>
                    </div>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg border border-slate-200 dark:border-slate-700 text-xs font-mono">
                    <span class="w-3 h-3 rounded-full" style="background-color: {c.color_hex || '#10b981'}"></span>
                    <span>{c.color_hex || "—"}</span>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="flex flex-wrap gap-1 max-w-xs">
                    {#if c.suggested_categories?.length}
                      {#each c.suggested_categories.slice(0, 3) as s}
                        <span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[11px] font-medium text-slate-700 dark:text-slate-300">
                          {isBn && s.category_name_bn ? s.category_name_bn : s.category_name}
                        </span>
                      {/each}
                      {#if c.suggested_categories.length > 3}
                        <span class="text-[11px] text-slate-400">+{c.suggested_categories.length - 3}</span>
                      {/if}
                    {:else}
                      <span class="text-xs text-slate-400">—</span>
                    {/if}
                  </div>
                </td>
                <td class="py-3 px-4">
                  <span class="inline-flex items-center gap-1 text-xs font-bold text-slate-700 dark:text-slate-300">
                    <Store class="w-3.5 h-3.5 text-slate-400" />
                    {c.store_count}
                  </span>
                </td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-2">
                    <Switch checked={c.is_active} onCheckedChange={() => toggleStatus(c)} />
                    <button
                      type="button"
                      onclick={() => toggleFeatured(c)}
                      title={t('ui_toggle_featured')}
                      class="p-1.5 rounded-lg transition-colors cursor-pointer {c.is_featured
                        ? 'text-amber-500 bg-amber-500/10'
                        : 'text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
                    >
                      <Star class="w-4 h-4 {c.is_featured ? 'fill-amber-500' : ''}" />
                    </button>
                  </div>
                </td>
                <td class="py-3 px-4 text-right">
                  <div class="inline-flex items-center gap-1">
                    {#if nestedCuisinesEnabled}
                      <button
                        type="button"
                        onclick={() => openCreate(c)}
                        class="px-2.5 py-1.5 rounded-xl text-xs font-bold text-sky-700 dark:text-sky-400 bg-sky-500/10 hover:bg-sky-500/20 transition-colors inline-flex items-center gap-1 cursor-pointer"
                        title={t('ui_add_sub_category')}
                      >
                        <Plus class="w-3.5 h-3.5" />
                        <span>{t('ui_sub_2')}</span>
                      </button>
                    {/if}
                    <button
                      type="button"
                      onclick={() => openProductsModal(c)}
                      class="px-2.5 py-1.5 rounded-xl text-xs font-bold text-emerald-700 dark:text-emerald-400 bg-emerald-500/10 hover:bg-emerald-500/20 transition-colors cursor-pointer inline-flex items-center gap-1"
                      title={t('ui_manage_products')}
                    >
                      <Package class="w-3.5 h-3.5" />
                      <span>{t('ui_products')}</span>
                    </button>
                    <button
                      type="button"
                      onclick={() => openEdit(c)}
                      class="p-2 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
                      title={t('co_edit')}
                    >
                      <Pencil class="w-4 h-4" />
                    </button>
                    <button
                      type="button"
                      onclick={() => deleteCuisine(c)}
                      class="p-2 rounded-xl text-rose-500 hover:bg-rose-500/10 transition-colors cursor-pointer"
                      title={t('ui_delete')}
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
</div>

<!-- Create / Edit Cuisine Modal -->
{#if modalOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={() => (modalOpen = false)}
    ></button>

    <div class="relative z-10 w-full max-w-2xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[92vh] flex flex-col">
      <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <h2 class="text-base font-black text-slate-900 dark:text-white">
          {modalMode === "create"
            ? t('ui_create_cuisine')
            : t('ui_edit_cuisine')}
        </h2>
        <button
          type="button"
          onclick={() => (modalOpen = false)}
          class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <form onsubmit={saveCuisine} class="p-6 space-y-4 overflow-y-auto">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="c-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Name (English) *
            </label>
            <Input id="c-name" bind:value={fName} placeholder="e.g. Bangladeshi" required />
          </div>
          <div>
            <label for="c-name-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Name (বাংলা)
            </label>
            <Input id="c-name-bn" bind:value={fNameBn} placeholder="যেমন: বাংলাদেশী" />
          </div>
        </div>

        {#if nestedCuisinesEnabled}
          <div class="space-y-1.5">
            <label for="c-parent" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
              {t('ui_parent_category_empty_top_level')}
            </label>
            <Select.Root type="single" value={fParentId || "__root"} onValueChange={(v) => (fParentId = v === "__root" ? "" : v)}>
              <Select.Trigger id="c-parent" class="w-full">
                {fParentId ? (parentOptions.find((o) => o.id === fParentId)?.label ?? "—") : t('ui_top_level')}
              </Select.Trigger>
              <Select.Content class="max-h-64 overflow-y-auto">
                <Select.Item value="__root" label="Top level">{t('ui_top_level')}</Select.Item>
                {#each parentOptions as o (o.id)}
                  <Select.Item value={o.id} label={o.label}>{o.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        {/if}

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          {#each [{ k: "icon" as const, label: "Icon image", id: "c-icon" }, { k: "cover" as const, label: "Cover banner", id: "c-cover" }] as f (f.k)}
            <div class="space-y-1.5">
              <label for={f.id} class="text-xs font-bold text-slate-700 dark:text-slate-300 block">{f.label}</label>
              <div class="flex items-center gap-2">
                {#if (f.k === "icon" ? fIconUrl : fCoverUrl)}
                  <img src={f.k === "icon" ? fIconUrl : fCoverUrl} alt="" class="w-10 h-10 rounded-lg object-cover border border-slate-200" />
                {/if}
                <Input
                  id={f.id}
                  value={f.k === "icon" ? fIconUrl : fCoverUrl}
                  oninput={(e) => {
                    const v = (e.currentTarget as HTMLInputElement).value;
                    if (f.k === "icon") fIconUrl = v;
                    else fCoverUrl = v;
                  }}
                  placeholder="https://… or upload →"
                  class="flex-1"
                />
                <label class="inline-flex h-9 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 px-2.5 text-xs font-bold hover:bg-slate-50 dark:border-slate-700 dark:hover:bg-slate-800">
                  {#if uploading === f.k}<Loader2 class="h-3.5 w-3.5 animate-spin" />{:else}<Upload class="h-3.5 w-3.5" />{/if}
                  <span>{t('ui_upload')}</span>
                  <input type="file" accept="image/*" class="hidden" onchange={(e) => uploadImage(f.k, e)} />
                </label>
              </div>
            </div>
          {/each}
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="c-desc" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Description (English)
            </label>
            <Input id="c-desc" bind:value={fDescription} placeholder="Authentic traditional flavors..." />
          </div>
          <div>
            <label for="c-desc-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Description (বাংলা)
            </label>
            <Input id="c-desc-bn" bind:value={fDescriptionBn} placeholder="ঐতিহ্যবাহী স্বাদ ও রান্না..." />
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 items-end">
          <div>
            <label for="c-color" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Color Hex
            </label>
            <div class="flex items-center gap-2">
              <input id="c-color" type="color" bind:value={fColorHex} class="w-10 h-9 rounded-lg border border-slate-200 cursor-pointer" />
              <Input bind:value={fColorHex} class="font-mono text-xs" />
            </div>
          </div>
          <div>
            <label for="c-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">
              Sort Order
            </label>
            <Input id="c-sort" type="number" bind:value={fSortOrder} />
          </div>
          <div class="flex items-center gap-2 pb-2">
            <Switch checked={fIsActive} onCheckedChange={(v) => (fIsActive = v)} />
            <span class="text-xs font-bold text-slate-700 dark:text-slate-300">Active</span>
          </div>
          <div class="flex items-center gap-2 pb-2">
            <Switch checked={fIsFeatured} onCheckedChange={(v) => (fIsFeatured = v)} />
            <span class="text-xs font-bold text-slate-700 dark:text-slate-300">Featured</span>
          </div>
        </div>

        <!-- Suggested Categories -->
        <div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-2">
          <p class="text-xs font-bold text-slate-700 dark:text-slate-300">
            {t('ui_suggested_categories_auto_suggested_to_mer')}
          </p>
          <div class="flex flex-wrap gap-1.5">
            {#each fSuggestions as sug, i}
              <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-xs font-bold">
                <span>{sug.category_name}{sug.category_name_bn ? ` (${sug.category_name_bn})` : ""}</span>
                <button type="button" onclick={() => removeSuggestion(i)} class="hover:text-rose-500 cursor-pointer">
                  <X class="w-3 h-3" />
                </button>
              </span>
            {/each}
          </div>
          <div class="flex flex-col sm:flex-row gap-2">
            <Input bind:value={newSugEn} placeholder="Category EN (e.g. Biryani)" class="flex-1" />
            <Input bind:value={newSugBn} placeholder="বাংলা (যেমন: বিরিয়ানি)" class="flex-1" />
            <Button type="button" variant="outline" size="sm" onclick={addSuggestion}>
              <Plus class="w-4 h-4 mr-1" /> {t('ui_add_2')}
            </Button>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-100 dark:border-slate-800 flex justify-end gap-2">
          <Button type="button" variant="outline" onclick={() => (modalOpen = false)}>
            {t('p4_cancel')}
          </Button>
          <Button type="submit" disabled={saving} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
            <Save class="w-4 h-4 mr-1.5" />
            {saving ? (t('ui_saving')) : (t('ui_save_cuisine'))}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Manage Cuisine Products Modal -->
{#if prodModalOpen && prodCuisine}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close products modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={() => (prodModalOpen = false)}
    ></button>

    <div class="relative z-10 w-full max-w-xl rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[88vh] flex flex-col">
      <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <div>
          <h2 class="text-base font-black text-slate-900 dark:text-white">
            {t('ui_assign_products_to', { p0: prodCuisine.name })}
          </h2>
          <p class="text-xs text-slate-500">{selectedProdIds.length} {t('ui_selected_2')}</p>
        </div>
        <button type="button" onclick={() => (prodModalOpen = false)} class="p-1.5 rounded-xl text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="p-4 border-b border-slate-100 dark:border-slate-800">
        <Input bind:value={prodSearch} placeholder={t('ui_search_products_or_stores')} />
      </div>

      <div class="p-4 overflow-y-auto flex-1 space-y-2">
        {#if prodLoading}
          <p class="py-8 text-center text-xs text-slate-400">{t('ui_loading_products')}</p>
        {:else if filteredModalProducts.length === 0}
          <p class="py-8 text-center text-xs text-slate-400">{t('ui_no_products_found')}</p>
        {:else}
          {#each filteredModalProducts as p (p.id)}
            {@const checked = selectedProdIds.includes(p.id)}
            <label class="flex items-center gap-3 p-2.5 rounded-xl border cursor-pointer transition-colors {checked ? 'border-emerald-500 bg-emerald-500/5' : 'border-slate-200 dark:border-slate-800'}">
              <input
                type="checkbox"
                {checked}
                onchange={() => {
                  selectedProdIds = checked
                    ? selectedProdIds.filter((x) => x !== p.id)
                    : [...selectedProdIds, p.id];
                }}
                class="w-4 h-4 accent-emerald-600"
              />
              <div class="w-9 h-9 rounded-lg bg-slate-100 dark:bg-slate-800 overflow-hidden shrink-0">
                {#if p.image_url}
                  <img src={p.image_url} alt={p.name} class="w-full h-full object-cover" />
                {/if}
              </div>
              <div class="min-w-0 flex-1">
                <p class="text-xs font-bold text-slate-900 dark:text-white truncate">{p.name}</p>
                {#if p.store_name}
                  <p class="text-[11px] text-slate-500 truncate">{p.store_name}</p>
                {/if}
              </div>
            </label>
          {/each}
        {/if}
      </div>

      <div class="px-6 py-4 border-t border-slate-100 dark:border-slate-800 flex justify-end gap-2">
        <Button type="button" variant="outline" onclick={() => (prodModalOpen = false)}>
          {t('p4_cancel')}
        </Button>
        <Button type="button" onclick={saveCuisineProducts} disabled={prodSaving} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
          <Save class="w-4 h-4 mr-1.5" />
          {prodSaving ? (t('ui_saving')) : (t('ui_save_products'))}
        </Button>
      </div>
    </div>
  </div>
{/if}
