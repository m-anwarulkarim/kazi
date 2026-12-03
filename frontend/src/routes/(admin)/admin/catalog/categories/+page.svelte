<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import type { ActiveTab, CategoryItem, GlobalCategoryItem, StoreItem } from "./_lib/types";
  import { slugify, sortByOrderAndName } from "./_lib/helpers";
  import CategoriesHeader from "./_components/CategoriesHeader.svelte";
  import CategoriesTabSwitcher from "./_components/CategoriesTabSwitcher.svelte";
  import StoreKpiCards from "./_components/StoreKpiCards.svelte";
  import StoreCategoriesToolbar from "./_components/StoreCategoriesToolbar.svelte";
  import StoreCategoriesTable from "./_components/StoreCategoriesTable.svelte";
  import GlobalKpiCards from "./_components/GlobalKpiCards.svelte";
  import GlobalCategoriesToolbar from "./_components/GlobalCategoriesToolbar.svelte";
  import GlobalCategoriesTable from "./_components/GlobalCategoriesTable.svelte";
  import DeleteConfirmModal from "./_components/DeleteConfirmModal.svelte";
  import GlobalCategoryModal from "./_components/GlobalCategoryModal.svelte";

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
  let gParentId = $state("");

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
      toast.error(t('p4_toast_f026df53'));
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
  function filterGlobalTree(
    items: GlobalCategoryItem[],
    statusFilter: string,
    query: string,
  ): GlobalCategoryItem[] {
    const q = query.trim().toLowerCase();
    const result: GlobalCategoryItem[] = [];

    for (const item of items) {
      const filteredChildren = filterGlobalTree(
        item.children ?? [],
        statusFilter,
        query,
      );

      const matchesStatus =
        statusFilter === "ALL" ||
        (statusFilter === "ACTIVE" && item.is_active) ||
        (statusFilter === "INACTIVE" && !item.is_active);

      const matchesQuery =
        !q ||
        item.name.toLowerCase().includes(q) ||
        (item.name_bn && item.name_bn.toLowerCase().includes(q)) ||
        item.slug.toLowerCase().includes(q);

      if (filteredChildren.length > 0) {
        result.push({ ...item, children: filteredChildren });
      } else if (matchesStatus && matchesQuery) {
        result.push({ ...item, children: [] });
      }
    }

    return result;
  }

  let filteredGlobalCategories = $derived.by(() =>
    filterGlobalTree(globalCategories, globalStatusFilter, globalSearchQuery),
  );

  function countGlobalTree(
    items: GlobalCategoryItem[],
    predicate?: (c: GlobalCategoryItem) => boolean,
  ): number {
    let count = 0;
    for (const item of items) {
      if (!predicate || predicate(item)) count++;
      count += countGlobalTree(item.children ?? [], predicate);
    }
    return count;
  }

  let globalTotalCount = $derived(countGlobalTree(globalCategories));
  let globalActiveCount = $derived(
    countGlobalTree(globalCategories, (c) => c.is_active),
  );
  let globalInactiveCount = $derived(
    countGlobalTree(globalCategories, (c) => !c.is_active),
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
      toast.error(t('p4_toast_d910c26b'));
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
      toast.error(t('p4_toast_d910c26b'));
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
      toast.error(t('p4_toast_d910c26b'));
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
      toast.error(t('p4_toast_d910c26b'));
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
          await loadAllData();
          toast.success(
            `"${target.item.name_bn || target.item.name}" সফলভাবে ডিলিট করা হয়েছে`,
          );
          deleteTarget = null;
        } else {
          toast.error(res.error || "ডিলিট করা সম্ভব হয়নি");
        }
      }
    } catch {
      toast.error(t('p4_toast_e8c0b774'));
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
    gParentId = "";
    globalModalOpen = true;
  }

  function openCreateSubGlobalModal(parent: GlobalCategoryItem) {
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
    gParentId = parent.id;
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
    gParentId = item.parent_id || "";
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
      toast.error(t('p4_toast_2040d896'));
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
        parent_id: gParentId || undefined,
      };

      if (globalModalMode === "create") {
        const res = await api.post<GlobalCategoryItem>(
          "/admin/catalog/global-categories",
          payload,
        );
        if (res.success && res.data) {
          await loadAllData();
          toast.success(t('p4_toast_791bb4b8'));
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
          if (failedIconIds[editingGlobalId]) {
            const next = { ...failedIconIds };
            delete next[editingGlobalId];
            failedIconIds = next;
          }
          await loadAllData();
          toast.success(t('p4_toast_0e02c446'));
          globalModalOpen = false;
        } else {
          toast.error(res.error || "গ্লোবাল ক্যাটাগরি আপডেট ব্যর্থ হয়েছে");
        }
      }
    } catch {
      toast.error(t('p4_toast_d910c26b'));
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
  <CategoriesHeader {activeTab} {openCreateGlobalModal} />

  <CategoriesTabSwitcher bind:activeTab {totalCount} {globalTotalCount} />

  {#if activeTab === "store"}
    <!-- ================= TAB 1: STORE MENU CATEGORIES ================= -->

    <StoreKpiCards
      bind:selectedStatus
      bind:emptyFilter
      {totalCount}
      {activeCount}
      {inactiveCount}
      {emptyCount}
    />

    <StoreCategoriesToolbar
      {loading}
      {stores}
      bind:searchQuery
      bind:selectedStore
      bind:selectedStatus
      bind:emptyFilter
      {loadAllData}
      {filteredCategories}
      {emptyCount}
      {hasActiveStoreFilters}
      {resetStoreFilters}
    />

    <StoreCategoriesTable
      {loading}
      {categories}
      {stores}
      bind:currentPage
      {pageSize}
      {togglingId}
      {sortingId}
      {deletingId}
      {getStoreName}
      {filteredCategories}
      {totalPages}
      {paginatedCategories}
      {handleToggleStatus}
      {handleQuickSortStore}
      {openDeleteStoreModal}
    />
  {:else}
    <!-- ================= TAB 2: GLOBAL HOMEPAGE CATEGORIES ================= -->

    <GlobalKpiCards
      bind:globalStatusFilter
      {globalTotalCount}
      {globalActiveCount}
      {globalInactiveCount}
      {globalLinkedStoresTotal}
    />

    <GlobalCategoriesToolbar
      {loading}
      bind:globalSearchQuery
      bind:globalStatusFilter
      {loadAllData}
      {openCreateGlobalModal}
    />

    <GlobalCategoriesTable
      {loading}
      bind:failedIconIds
      {globalSearchQuery}
      {globalStatusFilter}
      {togglingId}
      {sortingId}
      {deletingId}
      {filteredGlobalCategories}
      {resetGlobalFilters}
      {handleToggleGlobalStatus}
      {handleQuickSortGlobal}
      {openDeleteGlobalModal}
      {openEditGlobalModal}
      {openCreateSubGlobalModal}
    />
  {/if}
</div>

<!-- ================= DELETE CONFIRMATION MODAL ================= -->
<DeleteConfirmModal
  {deletingId}
  {deleteTarget}
  {closeDeleteModal}
  {confirmDelete}
/>

<!-- ================= CREATE / EDIT GLOBAL CATEGORY MODAL ================= -->
<GlobalCategoryModal
  {globalModalOpen}
  {globalModalMode}
  {globalSaving}
  bind:gName
  bind:gNameBn
  bind:gSlug
  bind:gIconUrl
  bind:gSortOrder
  bind:gIsActive
  bind:gPreviewError
  bind:gParentId
  parentOptions={globalCategories}
  {editingGlobalId}
  {closeGlobalModal}
  {handleGlobalNameInput}
  {handleGlobalSlugInput}
  {handleSaveGlobalCategory}
/>
