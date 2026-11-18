<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { toast } from "svelte-sonner";
  import {
    Layers,
    Plus,
    Search,
    Edit3,
    RefreshCw,
    CheckCircle2,
    XCircle,
    Store,
    AlertTriangle,
    Trash2,
    ChevronLeft,
    ChevronRight,
    Package,
    Globe,
    X,
    Minus,
    FolderOpen,
    Save,
    ExternalLink,
    Tag,
  } from "lucide-svelte";

  interface CategoryItem {
    id: string;
    merchant_id: string;
    name: string;
    name_bn?: string;
    sort_order: number;
    is_active: boolean;
    products?: Array<{ id: string; name: string }>;
    merchant?: {
      id: string;
      business_name: string;
      slug?: string;
    };
  }

  interface GlobalCategoryItem {
    id: string;
    name: string;
    name_bn?: string;
    slug: string;
    icon_url?: string;
    sort_order: number;
    is_active: boolean;
    store_count: number;
  }

  interface StoreItem {
    id: string;
    business_name: string;
  }

  type ActiveTab = "store" | "global";

  let activeTab = $state<ActiveTab>("store");

  // Data state
  let loading = $state(true);
  let categories = $state<CategoryItem[]>([]);
  let globalCategories = $state<GlobalCategoryItem[]>([]);
  let stores = $state<StoreItem[]>([]);
  let failedIconIds = $state<Record<string, boolean>>({});

  // Store tab filters
  let searchQuery = $state("");
  let selectedStore = $state<string>("ALL");
  let selectedStatus = $state<"ALL" | "ACTIVE" | "INACTIVE">("ALL");
  let emptyFilter = $state(false);

  // Global tab filters
  let globalSearchQuery = $state("");
  let globalStatusFilter = $state<"ALL" | "ACTIVE" | "INACTIVE">("ALL");

  // Pagination (Store tab)
  let currentPage = $state(1);
  let pageSize = $state(15);

  // In-flight action states
  let togglingId = $state<string | null>(null);
  let sortingId = $state<string | null>(null);
  let deletingId = $state<string | null>(null);

  // Delete confirmation modal state
  let deleteTarget = $state<
    | { kind: "store"; item: CategoryItem }
    | { kind: "global"; item: GlobalCategoryItem }
    | null
  >(null);

  // Global category Create/Edit modal state
  let globalModalOpen = $state(false);
  let globalModalMode = $state<"create" | "edit">("create");
  let editingGlobalId = $state<string | null>(null);
  let globalSaving = $state(false);
  let slugManuallyEdited = $state(false);
  let gName = $state("");
  let gNameBn = $state("");
  let gSlug = $state("");
  let gIconUrl = $state("");
  let gSortOrder = $state<number>(0);
  let gIsActive = $state(true);
  let gPreviewError = $state(false);

  function slugify(value: string): string {
    return value
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9\s-]/g, "")
      .replace(/\s+/g, "-")
      .replace(/-+/g, "-")
      .replace(/^-|-$/g, "");
  }

  function sortByOrderAndName<T extends { sort_order: number; name: string }>(
    list: T[],
  ): T[] {
    return [...list].sort(
      (a, b) =>
        (a.sort_order ?? 0) - (b.sort_order ?? 0) ||
        a.name.localeCompare(b.name),
    );
  }

  async function loadAllData() {
    try {
      loading = true;
      const [catRes, storeRes, globalRes] = await Promise.all([
        api.get<CategoryItem[]>("/admin/catalog/categories"),
        api.get<StoreItem[]>("/admin/stores"),
        api.get<GlobalCategoryItem[]>("/admin/catalog/global-categories"),
      ]);

      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
      }
      if (globalRes.success && globalRes.data) {
        globalCategories = globalRes.data;
        failedIconIds = {};
      }
    } catch {
      toast.error("ক্যাটাগরি ডাটা লোড ব্যর্থ হয়েছে");
    } finally {
      loading = false;
    }
  }

  function getStoreName(merchantId: string): string {
    const s = stores.find((item) => item.id === merchantId);
    return s?.business_name || "স্টোর পাওয়া যায়নি";
  }

  // Auto-reset pagination whenever Store tab filters change
  $effect(() => {
    void searchQuery;
    void selectedStore;
    void selectedStatus;
    void emptyFilter;
    currentPage = 1;
  });

  // Store tab filtered list
  let filteredCategories = $derived.by(() => {
    let list = categories;

    if (selectedStore !== "ALL") {
      list = list.filter((c) => c.merchant_id === selectedStore);
    }

    if (selectedStatus === "ACTIVE") {
      list = list.filter((c) => c.is_active);
    } else if (selectedStatus === "INACTIVE") {
      list = list.filter((c) => !c.is_active);
    }

    if (emptyFilter) {
      list = list.filter((c) => !c.products || c.products.length === 0);
    }

    if (searchQuery.trim()) {
      const q = searchQuery.trim().toLowerCase();
      list = list.filter(
        (c) =>
          c.name.toLowerCase().includes(q) ||
          (c.name_bn && c.name_bn.toLowerCase().includes(q)) ||
          (c.merchant?.business_name &&
            c.merchant.business_name.toLowerCase().includes(q)) ||
          getStoreName(c.merchant_id).toLowerCase().includes(q),
      );
    }

    return list;
  });

  // Pagination derived
  let totalPages = $derived(
    Math.max(1, Math.ceil(filteredCategories.length / pageSize)),
  );

  $effect(() => {
    if (currentPage > totalPages) {
      currentPage = totalPages;
    }
  });

  let paginatedCategories = $derived.by(() => {
    const start = (currentPage - 1) * pageSize;
    return filteredCategories.slice(start, start + pageSize);
  });

  // Store tab KPI counts
  let totalCount = $derived(categories.length);
  let activeCount = $derived(categories.filter((c) => c.is_active).length);
  let inactiveCount = $derived(categories.filter((c) => !c.is_active).length);
  let emptyCount = $derived(
    categories.filter((c) => !c.products || c.products.length === 0).length,
  );
  let hasActiveStoreFilters = $derived(
    searchQuery.trim().length > 0 ||
      selectedStore !== "ALL" ||
      selectedStatus !== "ALL" ||
      emptyFilter,
  );

  // Global tab filtered list & KPI counts
  let filteredGlobalCategories = $derived.by(() => {
    let list = globalCategories;

    if (globalStatusFilter === "ACTIVE") {
      list = list.filter((c) => c.is_active);
    } else if (globalStatusFilter === "INACTIVE") {
      list = list.filter((c) => !c.is_active);
    }

    if (globalSearchQuery.trim()) {
      const q = globalSearchQuery.trim().toLowerCase();
      list = list.filter(
        (c) =>
          c.name.toLowerCase().includes(q) ||
          (c.name_bn && c.name_bn.toLowerCase().includes(q)) ||
          c.slug.toLowerCase().includes(q),
      );
    }

    return list;
  });

  let globalTotalCount = $derived(globalCategories.length);
  let globalActiveCount = $derived(
    globalCategories.filter((c) => c.is_active).length,
  );
  let globalInactiveCount = $derived(
    globalCategories.filter((c) => !c.is_active).length,
  );
  let globalLinkedStoresTotal = $derived(
    globalCategories.reduce((sum, c) => sum + (c.store_count || 0), 0),
  );

  function resetStoreFilters() {
    searchQuery = "";
    selectedStore = "ALL";
    selectedStatus = "ALL";
    emptyFilter = false;
  }

  function resetGlobalFilters() {
    globalSearchQuery = "";
    globalStatusFilter = "ALL";
  }

  // Instant 1-Click Status Toggle (Store Category)
  async function handleToggleStatus(cat: CategoryItem) {
    togglingId = cat.id;
    const oldState = cat.is_active;
    cat.is_active = !oldState;

    try {
      const res = await api.put<{ is_active: boolean }>(
        `/admin/catalog/categories/${cat.id}/status`,
        {},
      );
      if (res.success) {
        toast.success(
          `"${cat.name_bn || cat.name}" এখন ${cat.is_active ? "সক্রিয়" : "নিষ্ক্রিয়"} করা হয়েছে!`,
        );
      } else {
        cat.is_active = oldState;
        toast.error(res.error || "স্ট্যাটাস আপডেট ব্যর্থ হয়েছে");
      }
    } catch {
      cat.is_active = oldState;
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      togglingId = null;
    }
  }

  // Inline Quick Sort Order +/- (Store Category)
  async function handleQuickSortStore(cat: CategoryItem, delta: number) {
    const newOrder = Math.max(0, (cat.sort_order ?? 0) + delta);
    if (newOrder === cat.sort_order) return;

    sortingId = cat.id;
    const oldOrder = cat.sort_order;
    cat.sort_order = newOrder;
    categories = sortByOrderAndName(categories);

    try {
      const res = await api.put(`/admin/catalog/categories/${cat.id}`, {
        merchant_id: cat.merchant_id,
        name: cat.name,
        name_bn: cat.name_bn || undefined,
        sort_order: newOrder,
        is_active: cat.is_active,
      });

      if (res.success) {
        toast.success(
          `"${cat.name_bn || cat.name}" এর ক্রম #${formatNumber(newOrder)} করা হয়েছে`,
        );
      } else {
        cat.sort_order = oldOrder;
        categories = sortByOrderAndName(categories);
        toast.error(res.error || "ক্রম আপডেট ব্যর্থ হয়েছে");
      }
    } catch {
      cat.sort_order = oldOrder;
      categories = sortByOrderAndName(categories);
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      sortingId = null;
    }
  }

  // Instant 1-Click Status Toggle (Global Category)
  async function handleToggleGlobalStatus(item: GlobalCategoryItem) {
    togglingId = item.id;
    const oldState = item.is_active;
    item.is_active = !oldState;

    try {
      const res = await api.put<{ is_active: boolean }>(
        `/admin/catalog/global-categories/${item.id}/status`,
        {},
      );
      if (res.success) {
        toast.success(
          `"${item.name_bn || item.name}" এখন ${item.is_active ? "সক্রিয়" : "নিষ্ক্রিয়"} করা হয়েছে!`,
        );
      } else {
        item.is_active = oldState;
        toast.error(res.error || "স্ট্যাটাস আপডেট ব্যর্থ হয়েছে");
      }
    } catch {
      item.is_active = oldState;
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      togglingId = null;
    }
  }

  // Inline Quick Sort Order +/- (Global Category)
  async function handleQuickSortGlobal(item: GlobalCategoryItem, delta: number) {
    const newOrder = Math.max(0, (item.sort_order ?? 0) + delta);
    if (newOrder === item.sort_order) return;

    sortingId = item.id;
    const oldOrder = item.sort_order;
    item.sort_order = newOrder;
    globalCategories = sortByOrderAndName(globalCategories);

    try {
      const res = await api.put(`/admin/catalog/global-categories/${item.id}`, {
        name: item.name,
        name_bn: item.name_bn || undefined,
        slug: item.slug,
        icon_url: item.icon_url || undefined,
        sort_order: newOrder,
        is_active: item.is_active,
      });

      if (res.success) {
        toast.success(
          `"${item.name_bn || item.name}" এর ক্রম #${formatNumber(newOrder)} করা হয়েছে`,
        );
      } else {
        item.sort_order = oldOrder;
        globalCategories = sortByOrderAndName(globalCategories);
        toast.error(res.error || "ক্রম আপডেট ব্যর্থ হয়েছে");
      }
    } catch {
      item.sort_order = oldOrder;
      globalCategories = sortByOrderAndName(globalCategories);
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      sortingId = null;
    }
  }

  // Delete Confirmation Modal handlers
  function openDeleteStoreModal(cat: CategoryItem) {
    deleteTarget = { kind: "store", item: cat };
  }

  function openDeleteGlobalModal(item: GlobalCategoryItem) {
    deleteTarget = { kind: "global", item };
  }

  function closeDeleteModal() {
    if (deletingId) return;
    deleteTarget = null;
  }

  async function confirmDelete() {
    if (!deleteTarget) return;

    const target = deleteTarget;
    deletingId = target.item.id;

    try {
      if (target.kind === "store") {
        const res = await api.delete(
          `/admin/catalog/categories/${target.item.id}`,
        );
        if (res.success) {
          categories = categories.filter((c) => c.id !== target.item.id);
          toast.success(
            `"${target.item.name_bn || target.item.name}" সফলভাবে ডিলিট করা হয়েছে`,
          );
          deleteTarget = null;
        } else {
          toast.error(res.error || "ডিলিট করা সম্ভব হয়নি");
        }
      } else {
        const res = await api.delete(
          `/admin/catalog/global-categories/${target.item.id}`,
        );
        if (res.success) {
          globalCategories = globalCategories.filter(
            (c) => c.id !== target.item.id,
          );
          toast.success(
            `"${target.item.name_bn || target.item.name}" সফলভাবে ডিলিট করা হয়েছে`,
          );
          deleteTarget = null;
        } else {
          toast.error(res.error || "ডিলিট করা সম্ভব হয়নি");
        }
      }
    } catch {
      toast.error("ডিলিট করার সময় ত্রুটি হয়েছে");
    } finally {
      deletingId = null;
    }
  }

  // Global Category Modal handlers
  function openCreateGlobalModal() {
    globalModalMode = "create";
    editingGlobalId = null;
    slugManuallyEdited = false;
    gName = "";
    gNameBn = "";
    gSlug = "";
    gIconUrl = "";
    const maxSort = globalCategories.reduce(
      (max, c) => Math.max(max, c.sort_order ?? 0),
      -1,
    );
    gSortOrder = maxSort + 1;
    gIsActive = true;
    gPreviewError = false;
    globalModalOpen = true;
  }

  function openEditGlobalModal(item: GlobalCategoryItem) {
    globalModalMode = "edit";
    editingGlobalId = item.id;
    slugManuallyEdited = true;
    gName = item.name || "";
    gNameBn = item.name_bn || "";
    gSlug = item.slug || "";
    gIconUrl = item.icon_url || "";
    gSortOrder = item.sort_order ?? 0;
    gIsActive = item.is_active ?? true;
    gPreviewError = false;
    globalModalOpen = true;
  }

  function closeGlobalModal() {
    if (globalSaving) return;
    globalModalOpen = false;
  }

  function handleGlobalNameInput() {
    if (globalModalMode === "create" && !slugManuallyEdited) {
      gSlug = slugify(gName);
    }
  }

  function handleGlobalSlugInput() {
    slugManuallyEdited = true;
  }

  async function handleSaveGlobalCategory(e: Event) {
    e.preventDefault();
    if (!gName.trim()) {
      toast.error("অনুগ্রহ করে গ্লোবাল ক্যাটাগরির ইংরেজি নাম লিখুন");
      return;
    }

    const finalSlug = (gSlug.trim() ? slugify(gSlug) : slugify(gName)) || undefined;

    try {
      globalSaving = true;
      const payload = {
        name: gName.trim(),
        name_bn: gNameBn.trim() || undefined,
        slug: finalSlug,
        icon_url: gIconUrl.trim() || undefined,
        sort_order: Math.max(0, Number(gSortOrder) || 0),
        is_active: Boolean(gIsActive),
      };

      if (globalModalMode === "create") {
        const res = await api.post<GlobalCategoryItem>(
          "/admin/catalog/global-categories",
          payload,
        );
        if (res.success && res.data) {
          globalCategories = sortByOrderAndName([
            ...globalCategories,
            {
              ...res.data,
              store_count: res.data.store_count ?? 0,
            },
          ]);
          toast.success("নতুন গ্লোবাল ক্যাটাগরি সফলভাবে তৈরি হয়েছে!");
          globalModalOpen = false;
        } else {
          toast.error(res.error || "গ্লোবাল ক্যাটাগরি তৈরি ব্যর্থ হয়েছে");
        }
      } else if (editingGlobalId) {
        const res = await api.put<GlobalCategoryItem>(
          `/admin/catalog/global-categories/${editingGlobalId}`,
          payload,
        );
        if (res.success && res.data) {
          const updated = res.data;
          globalCategories = sortByOrderAndName(
            globalCategories.map((c) =>
              c.id === editingGlobalId
                ? {
                    ...c,
                    ...updated,
                    store_count: updated.store_count ?? c.store_count ?? 0,
                  }
                : c,
            ),
          );
          if (failedIconIds[editingGlobalId]) {
            const next = { ...failedIconIds };
            delete next[editingGlobalId];
            failedIconIds = next;
          }
          toast.success("গ্লোবাল ক্যাটাগরি সফলভাবে আপডেট হয়েছে!");
          globalModalOpen = false;
        } else {
          toast.error(res.error || "গ্লোবাল ক্যাটাগরি আপডেট ব্যর্থ হয়েছে");
        }
      }
    } catch {
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      globalSaving = false;
    }
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (e.key === "Escape") {
      if (deleteTarget) {
        closeDeleteModal();
      } else if (globalModalOpen) {
        closeGlobalModal();
      }
    }
  }

  onMount(() => {
    loadAllData();
  });
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
  <title>{t("admin_title_categories")} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
  <!-- Page Header -->
  <div
    class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
  >
    <div>
      <h1
        class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30"
        >
          <Layers class="w-5 h-5" />
        </div>
        <span>{t("admin_cat_title")}</span>
      </h1>
      <p
        class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1 font-medium"
      >
        {t("admin_cat_subtitle")}
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2.5">
      <a href="/admin/catalog/products">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
        >
          <Package class="w-4 h-4 text-slate-500 dark:text-slate-400" />
          <span>{t("admin_cat_products_btn")}</span>
        </Button>
      </a>

      {#if activeTab === "store"}
        <a href="/admin/catalog/categories/create">
          <Button
            class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
          >
            <Plus class="w-4 h-4" />
            <span>{t("admin_cat_add_btn")}</span>
          </Button>
        </a>
      {:else}
        <Button
          type="button"
          onclick={openCreateGlobalModal}
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
        >
          <Plus class="w-4 h-4" />
          <span>নতুন গ্লোবাল ক্যাটাগরি</span>
        </Button>
      {/if}
    </div>
  </div>

  <!-- Clean 2-Tab Switcher -->
  <div
    class="inline-flex flex-wrap items-center gap-1.5 p-1.5 rounded-2xl bg-slate-100/90 dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800"
    role="tablist"
    aria-label="ক্যাটাগরি ধরণ"
  >
    <button
      type="button"
      role="tab"
      aria-selected={activeTab === "store"}
      onclick={() => (activeTab = "store")}
      class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
      'store'
        ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
        : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
    >
      <Layers class="w-4 h-4" />
      <span>স্টোর মেনু ক্যাটাগরি</span>
      <span
        class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
        'store'
          ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
          : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
      >
        {formatNumber(totalCount)}টি
      </span>
    </button>

    <button
      type="button"
      role="tab"
      aria-selected={activeTab === "global"}
      onclick={() => (activeTab = "global")}
      class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
      'global'
        ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
        : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
    >
      <Globe class="w-4 h-4" />
      <span>গ্লোবাল হোমপেজ ক্যাটাগরি</span>
      <span
        class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
        'global'
          ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
          : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
      >
        {formatNumber(globalTotalCount)}টি
      </span>
    </button>
  </div>

  {#if activeTab === "store"}
    <!-- ================= TAB 1: STORE MENU CATEGORIES ================= -->

    <!-- 1. Clickable KPI Summary Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
      <!-- Total Categories -->
      <button
        type="button"
        onclick={() => {
          selectedStatus = "ALL";
          emptyFilter = false;
        }}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-[#5B4DFF]/50 dark:hover:border-indigo-500/50 {selectedStatus ===
          'ALL' && !emptyFilter
          ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15 dark:border-indigo-500 dark:ring-indigo-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              {t("admin_cat_total")}
            </p>
            <p
              class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
            >
              {formatNumber(totalCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
          >
            <Layers class="w-5 h-5" />
          </div>
        </div>
      </button>

      <!-- Active Categories -->
      <button
        type="button"
        onclick={() => {
          selectedStatus = selectedStatus === "ACTIVE" ? "ALL" : "ACTIVE";
          emptyFilter = false;
        }}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-emerald-400/70 dark:hover:border-emerald-500/50 {selectedStatus ===
          'ACTIVE' && !emptyFilter
          ? 'border-emerald-500 ring-2 ring-emerald-500/15 dark:border-emerald-500 dark:ring-emerald-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              {t("admin_cat_active")}
            </p>
            <p
              class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5"
            >
              {formatNumber(activeCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
          >
            <CheckCircle2 class="w-5 h-5" />
          </div>
        </div>
      </button>

      <!-- Inactive Categories -->
      <button
        type="button"
        onclick={() => {
          selectedStatus = selectedStatus === "INACTIVE" ? "ALL" : "INACTIVE";
          emptyFilter = false;
        }}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-rose-400/70 dark:hover:border-rose-500/50 {selectedStatus ===
          'INACTIVE' && !emptyFilter
          ? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-500 dark:ring-rose-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              {t("admin_cat_inactive")}
            </p>
            <p
              class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-0.5"
            >
              {formatNumber(inactiveCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center"
          >
            <XCircle class="w-5 h-5" />
          </div>
        </div>
      </button>

      <!-- Empty Categories (Clickable Filter Card) -->
      <button
        type="button"
        onclick={() => {
          emptyFilter = !emptyFilter;
        }}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-amber-400/70 dark:hover:border-amber-500/50 {emptyFilter
          ? 'border-amber-500 ring-2 ring-amber-500/20 dark:border-amber-500 dark:ring-amber-500/25'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              খালি ক্যাটাগরি
            </p>
            <p
              class="text-2xl font-black text-amber-600 dark:text-amber-400 mt-0.5"
            >
              {formatNumber(emptyCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center"
          >
            <FolderOpen class="w-5 h-5" />
          </div>
        </div>
      </button>
    </div>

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
                aria-label="সার্চ মুছুন"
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
              <span>শুধু খালি ক্যাটাগরি (০ পণ্য)</span>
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
                <span>ফিল্টার রিসেট</span>
              </button>
            {/if}
          </div>

          <div
            class="text-[11px] font-semibold text-slate-500 dark:text-slate-400"
          >
            মোট {formatNumber(filteredCategories.length)}টি ক্যাটাগরি পাওয়া গেছে
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 3. Categories Table Card -->
    <Card
      class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 overflow-hidden"
    >
      <div class="overflow-x-auto">
        <Table.Root>
          <Table.Header
            class="bg-slate-50/80 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800"
          >
            <Table.Row class="hover:bg-transparent">
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 pl-4"
                >{t("admin_col_cat_name")}</Table.Head
              >
              <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
                >{t("admin_col_store")}</Table.Head
              >
              <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
                >{t("admin_col_item_count")}</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
                >{t("admin_col_sort_order")}</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
                >{t("admin_col_live_status")}</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-right pr-4"
                >{t("admin_col_action")}</Table.Head
              >
            </Table.Row>
          </Table.Header>

          <Table.Body>
            {#if loading}
              <Table.Row>
                <Table.Cell
                  colspan={6}
                  class="text-center py-16 text-slate-400 text-xs"
                >
                  <RefreshCw
                    class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]"
                  />
                  <span class="font-medium">{t("loading")}</span>
                </Table.Cell>
              </Table.Row>
            {:else if paginatedCategories.length > 0}
              {#each paginatedCategories as cat (cat.id)}
                <Table.Row
                  class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 border-slate-100 dark:border-slate-800/80 transition-colors"
                >
                  <!-- 1. Category Name & Bengali Name -->
                  <Table.Cell class="text-xs pl-4 py-3.5">
                    <div class="flex items-center gap-3">
                      <div
                        class="w-9 h-9 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 border border-violet-100 dark:border-violet-500/20 flex items-center justify-center shrink-0 font-bold"
                      >
                        <Layers class="w-4 h-4" />
                      </div>
                      <div class="min-w-0">
                        <div
                          class="font-bold text-slate-900 dark:text-slate-100 text-sm line-clamp-1"
                        >
                          {i18n.locale === "bn" && cat.name_bn
                            ? cat.name_bn
                            : cat.name}
                        </div>
                        {#if i18n.locale === "bn" && cat.name_bn}
                          <div
                            class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                          >
                            {cat.name}
                          </div>
                        {:else if i18n.locale === "en" && cat.name_bn}
                          <div
                            class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                          >
                            {cat.name_bn}
                          </div>
                        {/if}
                      </div>
                    </div>
                  </Table.Cell>

                  <!-- 2. Store / Merchant (Clickable Link to /admin/stores) -->
                  <Table.Cell class="text-xs">
                    <a
                      href="/admin/stores"
                      class="group inline-flex items-center gap-1.5 font-bold text-slate-800 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-400 transition-colors max-w-[220px]"
                    >
                      <Store
                        class="w-3.5 h-3.5 text-slate-400 group-hover:text-[#5B4DFF] dark:group-hover:text-indigo-400 shrink-0"
                      />
                      <span class="truncate">
                        {cat.merchant?.business_name ||
                          getStoreName(cat.merchant_id)}
                      </span>
                      <ExternalLink
                        class="w-3 h-3 opacity-0 group-hover:opacity-100 transition-opacity shrink-0"
                      />
                    </a>
                    <div
                      class="text-[10px] text-slate-400 dark:text-slate-500 font-mono mt-0.5"
                    >
                      ID: {cat.merchant_id.substring(0, 8)}...
                    </div>
                  </Table.Cell>

                  <!-- 3. Included Products Count -->
                  <Table.Cell class="text-xs">
                    {#if cat.products && cat.products.length > 0}
                      <Badge
                        variant="outline"
                        class="bg-indigo-50/80 dark:bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 border-indigo-200 dark:border-indigo-500/30 text-[11px] font-bold"
                      >
                        {t("admin_cat_prod_count", {
                          count: formatNumber(cat.products.length),
                        })}
                      </Badge>
                    {:else}
                      <Badge
                        variant="outline"
                        class="bg-amber-50/70 dark:bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-500/30 text-[11px] font-semibold"
                      >
                        {t("admin_cat_no_prods")}
                      </Badge>
                    {/if}
                  </Table.Cell>

                  <!-- 4. Inline Quick Sort Order +/- -->
                  <Table.Cell class="text-xs text-center">
                    <div
                      class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/70 p-0.5"
                    >
                      <button
                        type="button"
                        onclick={() => handleQuickSortStore(cat, -1)}
                        disabled={cat.sort_order <= 0 || sortingId === cat.id}
                        aria-label="ক্রম কমান"
                        title="আগে দেখান (-1)"
                        class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                      >
                        <Minus class="w-3 h-3" />
                      </button>

                      <span
                        class="min-w-[2.25rem] text-center font-mono font-bold text-slate-700 dark:text-slate-200 text-xs"
                      >
                        {#if sortingId === cat.id}
                          <RefreshCw
                            class="w-3 h-3 animate-spin mx-auto text-[#5B4DFF]"
                          />
                        {:else}
                          #{formatNumber(cat.sort_order)}
                        {/if}
                      </span>

                      <button
                        type="button"
                        onclick={() => handleQuickSortStore(cat, 1)}
                        disabled={sortingId === cat.id}
                        aria-label="ক্রম বাড়ান"
                        title="পরে দেখান (+1)"
                        class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                      >
                        <Plus class="w-3 h-3" />
                      </button>
                    </div>
                  </Table.Cell>

                  <!-- 5. Instant 1-Click Status Toggle -->
                  <Table.Cell class="text-center">
                    <button
                      type="button"
                      onclick={() => handleToggleStatus(cat)}
                      disabled={togglingId === cat.id}
                      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {cat.is_active
                        ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 hover:bg-emerald-100 dark:hover:bg-emerald-500/25'
                        : 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-500/30 hover:bg-rose-100 dark:hover:bg-rose-500/25'}"
                    >
                      {#if togglingId === cat.id}
                        <RefreshCw
                          class="w-3 h-3 animate-spin text-slate-600 dark:text-slate-300"
                        />
                      {:else}
                        <span
                          class="w-2 h-2 rounded-full {cat.is_active
                            ? 'bg-emerald-500'
                            : 'bg-rose-500'}"
                        ></span>
                      {/if}
                      <span
                        >{cat.is_active
                          ? t("admin_status_active")
                          : t("admin_status_disabled")}</span
                      >
                    </button>
                  </Table.Cell>

                  <!-- 6. Actions (Edit & Delete) -->
                  <Table.Cell class="text-right pr-4">
                    <div class="inline-flex items-center gap-1.5">
                      <a
                        href="/admin/catalog/categories/{cat.id}/edit"
                        class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-indigo-400 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-300 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                        title={t("admin_edit")}
                      >
                        <Edit3 class="w-3.5 h-3.5 mr-1" />
                        <span>{t("admin_edit")}</span>
                      </a>

                      <button
                        type="button"
                        onclick={() => openDeleteStoreModal(cat)}
                        disabled={deletingId === cat.id}
                        class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-500/50 bg-white dark:bg-slate-800 text-slate-500 dark:text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                        title={t("admin_delete")}
                      >
                        <Trash2
                          class="w-3.5 h-3.5 {deletingId === cat.id
                            ? 'animate-spin text-rose-500'
                            : ''}"
                        />
                      </button>
                    </div>
                  </Table.Cell>
                </Table.Row>
              {/each}
            {:else}
              <Table.Row>
                <Table.Cell
                  colspan={6}
                  class="text-center py-16 text-slate-400 text-xs"
                >
                  <Layers
                    class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto mb-2"
                  />
                  <p class="font-bold text-slate-600 dark:text-slate-300 text-sm">
                    {t("admin_no_cats_found")}
                  </p>
                  <p class="text-slate-400 dark:text-slate-500 mt-1">
                    {t("admin_change_filter_retry")}
                  </p>
                </Table.Cell>
              </Table.Row>
            {/if}
          </Table.Body>
        </Table.Root>
      </div>

      <!-- 4. Table Pagination Footer -->
      {#if filteredCategories.length > 0}
        <div
          class="p-3.5 sm:p-4 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/70 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-600 dark:text-slate-400"
        >
          <div>
            <span
              >{t("admin_pagination_showing", {
                total: formatNumber(filteredCategories.length),
                from: formatNumber((currentPage - 1) * pageSize + 1),
                to: formatNumber(
                  Math.min(currentPage * pageSize, filteredCategories.length),
                ),
              })}</span
            >
          </div>

          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              class="h-8 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 cursor-pointer"
              disabled={currentPage <= 1}
              onclick={() => (currentPage = Math.max(1, currentPage - 1))}
            >
              <ChevronLeft class="w-3.5 h-3.5 mr-1" />
              <span>{t("admin_prev")}</span>
            </Button>

            <span class="px-2 font-bold text-slate-700 dark:text-slate-200">
              {t("admin_page_of", {
                current: formatNumber(currentPage),
                total: formatNumber(totalPages),
              })}
            </span>

            <Button
              variant="outline"
              size="sm"
              class="h-8 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 cursor-pointer"
              disabled={currentPage >= totalPages}
              onclick={() =>
                (currentPage = Math.min(totalPages, currentPage + 1))}
            >
              <span>{t("admin_next")}</span>
              <ChevronRight class="w-3.5 h-3.5 ml-1" />
            </Button>
          </div>
        </div>
      {/if}
    </Card>
  {:else}
    <!-- ================= TAB 2: GLOBAL HOMEPAGE CATEGORIES ================= -->

    <!-- Clickable KPI Cards (Global Tab) -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
      <button
        type="button"
        onclick={() => (globalStatusFilter = "ALL")}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-[#5B4DFF]/50 dark:hover:border-indigo-500/50 {globalStatusFilter ===
        'ALL'
          ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15 dark:border-indigo-500 dark:ring-indigo-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              মোট গ্লোবাল ক্যাটাগরি
            </p>
            <p
              class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
            >
              {formatNumber(globalTotalCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
          >
            <Globe class="w-5 h-5" />
          </div>
        </div>
      </button>

      <button
        type="button"
        onclick={() =>
          (globalStatusFilter =
            globalStatusFilter === "ACTIVE" ? "ALL" : "ACTIVE")}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-emerald-400/70 dark:hover:border-emerald-500/50 {globalStatusFilter ===
        'ACTIVE'
          ? 'border-emerald-500 ring-2 ring-emerald-500/15 dark:border-emerald-500 dark:ring-emerald-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              সক্রিয় হোমপেজ
            </p>
            <p
              class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5"
            >
              {formatNumber(globalActiveCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
          >
            <CheckCircle2 class="w-5 h-5" />
          </div>
        </div>
      </button>

      <button
        type="button"
        onclick={() =>
          (globalStatusFilter =
            globalStatusFilter === "INACTIVE" ? "ALL" : "INACTIVE")}
        class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-rose-400/70 dark:hover:border-rose-500/50 {globalStatusFilter ===
        'INACTIVE'
          ? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-500 dark:ring-rose-500/20'
          : 'border-slate-200/90 dark:border-slate-800'}"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              নিষ্ক্রিয়
            </p>
            <p
              class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-0.5"
            >
              {formatNumber(globalInactiveCount)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_pcs")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center"
          >
            <XCircle class="w-5 h-5" />
          </div>
        </div>
      </button>

      <Card
        class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 p-4"
      >
        <div class="flex items-center justify-between">
          <div>
            <p
              class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
            >
              সংযুক্ত স্টোর ম্যাপিং
            </p>
            <p
              class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
            >
              {formatNumber(globalLinkedStoresTotal)}
              <span
                class="text-xs font-medium text-slate-500 dark:text-slate-400"
                >{t("admin_unit_stores")}</span
              >
            </p>
          </div>
          <div
            class="w-10 h-10 rounded-xl bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-400 flex items-center justify-center"
          >
            <Store class="w-5 h-5" />
          </div>
        </div>
      </Card>
    </div>

    <!-- Global Categories Toolbar -->
    <Card
      class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
    >
      <CardContent
        class="p-3.5 sm:p-4 flex flex-col md:flex-row items-stretch md:items-center gap-3"
      >
        <div class="relative flex-1">
          <Search
            class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
          />
          <Input
            bind:value={globalSearchQuery}
            placeholder="গ্লোবাল ক্যাটাগরি নাম, বাংলা নাম বা স্লাগ দিয়ে খুঁজুন..."
            class="pl-10 pr-9 h-10 bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
          />
          {#if globalSearchQuery}
            <button
              type="button"
              onclick={() => (globalSearchQuery = "")}
              aria-label="সার্চ মুছুন"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 w-6 h-6 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors cursor-pointer"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>

        <div class="w-full md:w-44">
          <select
            bind:value={globalStatusFilter}
            class="w-full h-10 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
          >
            <option value="ALL">{t("admin_filter_all_status")}</option>
            <option value="ACTIVE">{t("admin_filter_only_active")}</option>
            <option value="INACTIVE">{t("admin_filter_only_inactive")}</option>
          </select>
        </div>

        <div class="flex items-center gap-2">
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

          <Button
            type="button"
            onclick={openCreateGlobalModal}
            class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 flex items-center gap-1.5 cursor-pointer"
          >
            <Plus class="w-4 h-4" />
            <span>নতুন গ্লোবাল ক্যাটাগরি</span>
          </Button>
        </div>
      </CardContent>
    </Card>

    <!-- Global Categories Table -->
    <Card
      class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 overflow-hidden"
    >
      <div class="overflow-x-auto">
        <Table.Root>
          <Table.Header
            class="bg-slate-50/80 dark:bg-slate-800/60 border-b border-slate-200/80 dark:border-slate-800"
          >
            <Table.Row class="hover:bg-transparent">
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 pl-4"
                >আইকন ও নাম</Table.Head
              >
              <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
                >স্লাগ (Slug)</Table.Head
              >
              <Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs"
                >সংযুক্ত স্টোর</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
                >{t("admin_col_sort_order")}</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-center"
                >{t("admin_col_live_status")}</Table.Head
              >
              <Table.Head
                class="font-bold text-slate-700 dark:text-slate-300 text-xs text-right pr-4"
                >{t("admin_col_action")}</Table.Head
              >
            </Table.Row>
          </Table.Header>

          <Table.Body>
            {#if loading}
              <Table.Row>
                <Table.Cell
                  colspan={6}
                  class="text-center py-16 text-slate-400 text-xs"
                >
                  <RefreshCw
                    class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]"
                  />
                  <span class="font-medium">{t("loading")}</span>
                </Table.Cell>
              </Table.Row>
            {:else if filteredGlobalCategories.length > 0}
              {#each filteredGlobalCategories as item (item.id)}
                <Table.Row
                  class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 border-slate-100 dark:border-slate-800/80 transition-colors"
                >
                  <!-- Icon + Name -->
                  <Table.Cell class="text-xs pl-4 py-3.5">
                    <div class="flex items-center gap-3">
                      <div
                        class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 border border-violet-100 dark:border-violet-500/20 flex items-center justify-center shrink-0 overflow-hidden text-[#5B4DFF] dark:text-indigo-300"
                      >
                        {#if item.icon_url && !failedIconIds[item.id]}
                          <img
                            src={item.icon_url}
                            alt={item.name}
                            class="w-full h-full object-cover"
                            onerror={() => {
                              failedIconIds = {
                                ...failedIconIds,
                                [item.id]: true,
                              };
                            }}
                          />
                        {:else}
                          <Tag class="w-4 h-4" />
                        {/if}
                      </div>
                      <div class="min-w-0">
                        <div
                          class="font-bold text-slate-900 dark:text-slate-100 text-sm line-clamp-1"
                        >
                          {i18n.locale === "bn" && item.name_bn
                            ? item.name_bn
                            : item.name}
                        </div>
                        {#if i18n.locale === "bn" && item.name_bn}
                          <div
                            class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                          >
                            {item.name}
                          </div>
                        {:else if i18n.locale === "en" && item.name_bn}
                          <div
                            class="text-[11px] text-slate-500 dark:text-slate-400 font-medium line-clamp-1"
                          >
                            {item.name_bn}
                          </div>
                        {/if}
                      </div>
                    </div>
                  </Table.Cell>

                  <!-- Slug Badge -->
                  <Table.Cell class="text-xs">
                    <span
                      class="inline-flex items-center px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200/80 dark:border-slate-700 font-mono text-[11px] font-semibold"
                    >
                      /{item.slug}
                    </span>
                  </Table.Cell>

                  <!-- Linked Store Count -->
                  <Table.Cell class="text-xs">
                    {#if item.store_count > 0}
                      <Badge
                        variant="outline"
                        class="bg-blue-50/80 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-200 dark:border-blue-500/30 text-[11px] font-bold"
                      >
                        {formatNumber(item.store_count)}টি স্টোর
                      </Badge>
                    {:else}
                      <span
                        class="text-slate-400 dark:text-slate-500 text-[11px] font-medium"
                        >০টি স্টোর</span
                      >
                    {/if}
                  </Table.Cell>

                  <!-- Inline Quick Sort Order +/- -->
                  <Table.Cell class="text-xs text-center">
                    <div
                      class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-800/70 p-0.5"
                    >
                      <button
                        type="button"
                        onclick={() => handleQuickSortGlobal(item, -1)}
                        disabled={item.sort_order <= 0 || sortingId === item.id}
                        aria-label="ক্রম কমান"
                        title="আগে দেখান (-1)"
                        class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                      >
                        <Minus class="w-3 h-3" />
                      </button>

                      <span
                        class="min-w-[2.25rem] text-center font-mono font-bold text-slate-700 dark:text-slate-200 text-xs"
                      >
                        {#if sortingId === item.id}
                          <RefreshCw
                            class="w-3 h-3 animate-spin mx-auto text-[#5B4DFF]"
                          />
                        {:else}
                          #{formatNumber(item.sort_order)}
                        {/if}
                      </span>

                      <button
                        type="button"
                        onclick={() => handleQuickSortGlobal(item, 1)}
                        disabled={sortingId === item.id}
                        aria-label="ক্রম বাড়ান"
                        title="পরে দেখান (+1)"
                        class="w-6 h-6 rounded-lg flex items-center justify-center text-slate-600 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-700 hover:text-[#5B4DFF] disabled:opacity-35 disabled:cursor-not-allowed transition-colors cursor-pointer"
                      >
                        <Plus class="w-3 h-3" />
                      </button>
                    </div>
                  </Table.Cell>

                  <!-- 1-Click Status Toggle -->
                  <Table.Cell class="text-center">
                    <button
                      type="button"
                      onclick={() => handleToggleGlobalStatus(item)}
                      disabled={togglingId === item.id}
                      class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {item.is_active
                        ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 hover:bg-emerald-100 dark:hover:bg-emerald-500/25'
                        : 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-500/30 hover:bg-rose-100 dark:hover:bg-rose-500/25'}"
                    >
                      {#if togglingId === item.id}
                        <RefreshCw
                          class="w-3 h-3 animate-spin text-slate-600 dark:text-slate-300"
                        />
                      {:else}
                        <span
                          class="w-2 h-2 rounded-full {item.is_active
                            ? 'bg-emerald-500'
                            : 'bg-rose-500'}"
                        ></span>
                      {/if}
                      <span
                        >{item.is_active
                          ? t("admin_status_active")
                          : t("admin_status_disabled")}</span
                      >
                    </button>
                  </Table.Cell>

                  <!-- Actions -->
                  <Table.Cell class="text-right pr-4">
                    <div class="inline-flex items-center gap-1.5">
                      <button
                        type="button"
                        onclick={() => openEditGlobalModal(item)}
                        class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] dark:hover:border-indigo-400 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:text-[#5B4DFF] dark:hover:text-indigo-300 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs cursor-pointer"
                        title={t("admin_edit")}
                      >
                        <Edit3 class="w-3.5 h-3.5 mr-1" />
                        <span>{t("admin_edit")}</span>
                      </button>

                      <button
                        type="button"
                        onclick={() => openDeleteGlobalModal(item)}
                        disabled={deletingId === item.id}
                        class="inline-flex items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 hover:border-rose-300 dark:hover:border-rose-500/50 bg-white dark:bg-slate-800 text-slate-500 dark:text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                        title={t("admin_delete")}
                      >
                        <Trash2
                          class="w-3.5 h-3.5 {deletingId === item.id
                            ? 'animate-spin text-rose-500'
                            : ''}"
                        />
                      </button>
                    </div>
                  </Table.Cell>
                </Table.Row>
              {/each}
            {:else}
              <Table.Row>
                <Table.Cell
                  colspan={6}
                  class="text-center py-16 text-slate-400 text-xs"
                >
                  <Globe
                    class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto mb-2"
                  />
                  <p class="font-bold text-slate-600 dark:text-slate-300 text-sm">
                    কোনো গ্লোবাল ক্যাটাগরি পাওয়া যায়নি
                  </p>
                  {#if globalSearchQuery || globalStatusFilter !== "ALL"}
                    <button
                      type="button"
                      onclick={resetGlobalFilters}
                      class="mt-3 text-xs font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline cursor-pointer"
                    >
                      ফিল্টার রিসেট করুন
                    </button>
                  {/if}
                </Table.Cell>
              </Table.Row>
            {/if}
          </Table.Body>
        </Table.Root>
      </div>
    </Card>
  {/if}
</div>

<!-- ================= DELETE CONFIRMATION MODAL ================= -->
{#if deleteTarget}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="মডাল বন্ধ করুন"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={closeDeleteModal}
    ></button>

    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-modal-title"
      class="relative z-10 w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <div class="p-6 space-y-4">
        <div class="flex items-start gap-3.5">
          <div
            class="w-11 h-11 rounded-2xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
          >
            <AlertTriangle class="w-5 h-5" />
          </div>
          <div class="min-w-0 flex-1">
            <h2
              id="delete-modal-title"
              class="text-base font-black text-slate-900 dark:text-slate-100"
            >
              {deleteTarget.kind === "store"
                ? "স্টোর ক্যাটাগরি মুছে ফেলবেন?"
                : "গ্লোবাল ক্যাটাগরি মুছে ফেলবেন?"}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400 mt-1 leading-relaxed">
              আপনি কি নিশ্চিতভাবে
              <span class="font-bold text-slate-900 dark:text-slate-100">
                "{deleteTarget.item.name_bn || deleteTarget.item.name}"
              </span>
              মুছে ফেলতে চান? এই কাজটি আর ফিরিয়ে আনা যাবে না।
            </p>
          </div>
        </div>

        {#if deleteTarget.kind === "store" && deleteTarget.item.products && deleteTarget.item.products.length > 0}
          <div
            class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-3 text-xs text-amber-800 dark:text-amber-300 font-medium"
          >
            এই ক্যাটাগরিতে <strong>{formatNumber(deleteTarget.item.products.length)}টি প্রোডাক্ট</strong> যুক্ত আছে। ক্যাটাগরি মুছে ফেললে প্রোডাক্টগুলো নিরাপদে ক্যাটাগরি-মুক্ত (Uncategorized) হয়ে থাকবে, কোনো প্রোডাক্ট মুছে যাবে না।
          </div>
        {:else if deleteTarget.kind === "global" && deleteTarget.item.store_count > 0}
          <div
            class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-3 text-xs text-amber-800 dark:text-amber-300 font-medium"
          >
            বর্তমানে <strong>{formatNumber(deleteTarget.item.store_count)}টি স্টোর</strong> এই গ্লোবাল ক্যাটাগরির সাথে সংযুক্ত রয়েছে। মুছে ফেললে হোমপেজ ফিল্টারে এটি আর দেখাবে না।
          </div>
        {/if}

        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            type="button"
            variant="outline"
            onclick={closeDeleteModal}
            disabled={Boolean(deletingId)}
            class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-4 text-xs font-bold cursor-pointer"
          >
            বাতিল করুন
          </Button>
          <Button
            type="button"
            onclick={confirmDelete}
            disabled={Boolean(deletingId)}
            class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white h-10 px-4 text-xs font-bold flex items-center gap-1.5 cursor-pointer"
          >
            {#if deletingId}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>মুছে ফেলা হচ্ছে...</span>
            {:else}
              <Trash2 class="w-3.5 h-3.5" />
              <span>হ্যাঁ, মুছে ফেলুন</span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}

<!-- ================= CREATE / EDIT GLOBAL CATEGORY MODAL ================= -->
{#if globalModalOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="মডাল বন্ধ করুন"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={closeGlobalModal}
    ></button>

    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="global-modal-title"
      class="relative z-10 w-full max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[92vh] flex flex-col"
    >
      <!-- Modal Header -->
      <div
        class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
      >
        <div class="flex items-center gap-2.5">
          <div
            class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-indigo-500/20 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
          >
            <Globe class="w-4 h-4" />
          </div>
          <div>
            <h2
              id="global-modal-title"
              class="text-sm font-black text-slate-900 dark:text-slate-100"
            >
              {globalModalMode === "create"
                ? "নতুন গ্লোবাল হোমপেজ ক্যাটাগরি"
                : "গ্লোবাল ক্যাটাগরি এডিট করুন"}
            </h2>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              হোমপেজ ও স্টোর ডিসকভারি ফিল্টারে প্রদর্শিত হবে
            </p>
          </div>
        </div>

        <button
          type="button"
          onclick={closeGlobalModal}
          aria-label="বন্ধ করুন"
          class="w-8 h-8 rounded-xl flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body Form -->
      <form
        onsubmit={handleSaveGlobalCategory}
        class="p-6 space-y-4 overflow-y-auto"
      >
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label
              for="g-name"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              ইংরেজি নাম (English) *
            </label>
            <Input
              id="g-name"
              bind:value={gName}
              oninput={handleGlobalNameInput}
              placeholder="e.g. Bengali, Biryani, Pharmacy"
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
              required
            />
          </div>

          <div>
            <label
              for="g-name-bn"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              বাংলা নাম (বাংলা)
            </label>
            <Input
              id="g-name-bn"
              bind:value={gNameBn}
              placeholder="যেমন: বাঙালি খাবার, বিরিয়ানি, ফার্মেসি"
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
            />
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="sm:col-span-2">
            <label
              for="g-slug"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              স্লাগ (URL Slug)
            </label>
            <Input
              id="g-slug"
              bind:value={gSlug}
              oninput={handleGlobalSlugInput}
              placeholder="e.g. bengali-food"
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-semibold focus-visible:ring-[#5B4DFF]"
            />
            <span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
              ইংরেজি নাম থেকে স্বয়ংক্রিয়ভাবে তৈরি হয়, প্রয়োজনে বদলাতে পারেন
            </span>
          </div>

          <div>
            <label
              for="g-sort"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              ক্রম (Sort Order)
            </label>
            <Input
              id="g-sort"
              type="number"
              min="0"
              bind:value={gSortOrder}
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-bold focus-visible:ring-[#5B4DFF]"
            />
            <span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
              ছোট সংখ্যা আগে দেখাবে
            </span>
          </div>
        </div>

        <div>
          <label
            for="g-icon"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
          >
            আইকন URL (Icon URL)
          </label>
          <div class="flex items-center gap-3">
            <Input
              id="g-icon"
              bind:value={gIconUrl}
              oninput={() => (gPreviewError = false)}
              placeholder="https://example.com/icons/biryani.png"
              class="h-10 flex-1 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-medium focus-visible:ring-[#5B4DFF]"
            />
            <div
              class="w-10 h-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 flex items-center justify-center shrink-0 overflow-hidden text-slate-400"
            >
              {#if gIconUrl.trim() && !gPreviewError}
                <img
                  src={gIconUrl.trim()}
                  alt="Icon preview"
                  class="w-full h-full object-cover"
                  onerror={() => (gPreviewError = true)}
                />
              {:else}
                <Tag class="w-4 h-4" />
              {/if}
            </div>
          </div>
        </div>

        <div
          class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between"
        >
          <div>
            <p class="text-xs font-bold text-slate-800 dark:text-slate-200">
              হোমপেজে সক্রিয় রাখুন
            </p>
            <p class="text-[11px] text-slate-400 dark:text-slate-500">
              {gIsActive
                ? "গ্রাহকদের হোমপেজে ক্যাটাগরিটি প্রদর্শিত হবে"
                : "সাময়িকভাবে হোমপেজ থেকে লুকানো থাকবে"}
            </p>
          </div>
          <Switch bind:checked={gIsActive} />
        </div>

        <div
          class="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-slate-800"
        >
          <Button
            type="button"
            variant="outline"
            onclick={closeGlobalModal}
            disabled={globalSaving}
            class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-4 text-xs font-bold cursor-pointer"
          >
            বাতিল করুন
          </Button>
          <Button
            type="submit"
            disabled={globalSaving}
            class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-5 text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 flex items-center gap-1.5 cursor-pointer"
          >
            {#if globalSaving}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>সংরক্ষণ হচ্ছে...</span>
            {:else}
              <Save class="w-3.5 h-3.5" />
              <span>
                {globalModalMode === "create"
                  ? "ক্যাটাগরি তৈরি করুন"
                  : "পরিবর্তন সংরক্ষণ করুন"}
              </span>
            {/if}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}
