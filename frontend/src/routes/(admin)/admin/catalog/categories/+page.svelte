<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t, i18n, formatNumber, field } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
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
    TrendingUp,
    AlertTriangle,
    Trash2,
    ChevronLeft,
    ChevronRight,
    Package,
    Sparkles,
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

  interface StoreItem {
    id: string;
    business_name: string;
  }

  let loading = $state(true);
  let categories = $state<CategoryItem[]>([]);
  let stores = $state<StoreItem[]>([]);

  // Filters
  let searchQuery = $state("");
  let selectedStore = $state<string>("ALL");
  let selectedStatus = $state<"ALL" | "ACTIVE" | "INACTIVE">("ALL");

  // Pagination
  let currentPage = $state(1);
  let pageSize = $state(15);
  let togglingId = $state<string | null>(null);
  let deletingId = $state<string | null>(null);

  async function loadCategories() {
    try {
      loading = true;
      const [catRes, storeRes] = await Promise.all([
        api.get<CategoryItem[]>("/admin/catalog/categories"),
        api.get<StoreItem[]>("/admin/stores"),
      ]);

      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
      }
    } catch (err) {
      toast.error("ক্যাটাগরি ডাটা লোড ব্যর্থ হয়েছে");
    } finally {
      loading = false;
    }
  }

  function getStoreName(merchantId: string): string {
    const s = stores.find((item) => item.id === merchantId);
    return s?.business_name || "স্টোর পাওয়া যায়নি";
  }

  // Filtered list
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

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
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

  // Pagination
  let totalPages = $derived(
    Math.max(1, Math.ceil(filteredCategories.length / pageSize)),
  );
  let paginatedCategories = $derived.by(() => {
    const start = (currentPage - 1) * pageSize;
    return filteredCategories.slice(start, start + pageSize);
  });

  // Top KPI Counts
  let totalCount = $derived(categories.length);
  let activeCount = $derived(categories.filter((c) => c.is_active).length);
  let inactiveCount = $derived(categories.filter((c) => !c.is_active).length);
  let uniqueStoresCount = $derived(
    new Set(categories.map((c) => c.merchant_id).filter(Boolean)).size,
  );

  // Instant 1-Click Status Toggle
  async function handleToggleStatus(cat: CategoryItem) {
    togglingId = cat.id;
    const oldState = cat.is_active;
    cat.is_active = !oldState; // Optimistic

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
        cat.is_active = oldState; // Rollback
        toast.error("স্ট্যাটাস আপডেট ব্যর্থ হয়েছে");
      }
    } catch (err) {
      cat.is_active = oldState; // Rollback
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      togglingId = null;
    }
  }

  // Delete Category
  async function handleDeleteCategory(cat: CategoryItem) {
    const productCount = cat.products ? cat.products.length : 0;
    const confirmMsg =
      productCount > 0
        ? `সতর্কতা: এই ক্যাটাগরিতে ${productCount}টি প্রোডাক্ট রয়েছে!\nআপনি কি নিশ্চিতভাবে "${cat.name_bn || cat.name}" মুছে ফেলতে চান?`
        : `আপনি কি নিশ্চিতভাবে "${cat.name_bn || cat.name}" মুছে ফেলতে চান?`;

    if (!confirm(confirmMsg)) return;

    deletingId = cat.id;
    try {
      const res = await api.delete(`/admin/catalog/categories/${cat.id}`);
      if (res.success) {
        categories = categories.filter((c) => c.id !== cat.id);
        toast.success(`"${cat.name_bn || cat.name}" সফলভাবে ডিলিট করা হয়েছে`);
      } else {
        toast.error(res.error || "ডিলিট করা সম্ভব হয়নি");
      }
    } catch (err) {
      toast.error("ডিলিট করার সময় ত্রুটি হয়েছে");
    } finally {
      deletingId = null;
    }
  }

  onMount(() => {
    loadCategories();
  });
</script>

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
        class="text-2xl lg:text-3xl font-black text-slate-900 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30"
        >
          <Layers class="w-5 h-5" />
        </div>
        <span>{t("admin_cat_title")}</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 mt-1 font-medium">
        {t("admin_cat_subtitle")}
      </p>
    </div>

    <div class="flex items-center gap-2.5">
      <a href="/admin/catalog/products">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs"
        >
          <Package class="w-4 h-4 text-slate-500" />
          <span>{t("admin_cat_products_btn")}</span>
        </Button>
      </a>

      <!-- Dedicated Add Category Page Button -->
      <a href="/admin/catalog/categories/create">
        <Button
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
        >
          <Plus class="w-4 h-4" />
          <span>{t("admin_cat_add_btn")}</span>
        </Button>
      </a>
    </div>
  </div>

  <!-- 1. Top KPI Summary Cards -->
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
    <!-- Total Categories -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_cat_total")}
          </p>
          <p class="text-2xl font-black text-slate-900 mt-0.5">
            {formatNumber(totalCount)}
            <span class="text-xs font-medium text-slate-500"
              >{t("admin_unit_pcs")}</span
            >
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center"
        >
          <Layers class="w-5 h-5" />
        </div>
      </div>
    </Card>

    <!-- Active Categories -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_cat_active")}
          </p>
          <p class="text-2xl font-black text-emerald-600 mt-0.5">
            {formatNumber(activeCount)}
            <span class="text-xs font-medium text-slate-500"
              >{t("admin_unit_pcs")}</span
            >
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"
        >
          <CheckCircle2 class="w-5 h-5" />
        </div>
      </div>
    </Card>

    <!-- Inactive Categories -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_cat_inactive")}
          </p>
          <p class="text-2xl font-black text-rose-600 mt-0.5">
            {formatNumber(inactiveCount)}
            <span class="text-xs font-medium text-slate-500"
              >{t("admin_unit_pcs")}</span
            >
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center"
        >
          <XCircle class="w-5 h-5" />
        </div>
      </div>
    </Card>

    <!-- Connected Stores -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_cat_connected_stores")}
          </p>
          <p class="text-2xl font-black text-slate-900 mt-0.5">
            {formatNumber(uniqueStoresCount)}
            <span class="text-xs font-medium text-slate-500"
              >{t("admin_unit_stores")}</span
            >
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center"
        >
          <Store class="w-5 h-5" />
        </div>
      </div>
    </Card>
  </div>

  <!-- 2. Filter & Search Toolbar -->
  <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white">
    <CardContent
      class="p-3.5 sm:p-4 flex flex-col md:flex-row items-stretch md:items-center gap-3"
    >
      <!-- Search Field -->
      <div class="relative flex-1">
        <Search
          class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2"
        />
        <Input
          bind:value={searchQuery}
          placeholder={t("admin_cat_search_ph")}
          class="pl-10 h-10 bg-slate-50 border-slate-200 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
        />
      </div>

      <!-- Store Filter Dropdown -->
      <div class="w-full md:w-64">
        <select
          bind:value={selectedStore}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
        >
          <option value="ALL"
            >{t("admin_filter_all_stores", {
              count: formatNumber(stores.length),
            })}</option
          >
          {#each stores as store}
            <option value={store.id}>{store.business_name}</option>
          {/each}
        </select>
      </div>

      <!-- Status Filter Dropdown -->
      <div class="w-full md:w-40">
        <select
          bind:value={selectedStatus}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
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
        class="h-10 w-10 shrink-0 rounded-xl border-slate-200 hover:bg-slate-50 cursor-pointer"
        onclick={loadCategories}
        disabled={loading}
        title={t("refresh")}
      >
        <RefreshCw
          class="w-4 h-4 text-slate-600 {loading
            ? 'animate-spin text-[#5B4DFF]'
            : ''}"
        />
      </Button>
    </CardContent>
  </Card>

  <!-- 3. Categories Table Card -->
  <Card
    class="rounded-2xl border-slate-200/90 shadow-2xs bg-white overflow-hidden"
  >
    <div class="overflow-x-auto">
      <Table.Root>
        <Table.Header class="bg-slate-50/80 border-b border-slate-200/80">
          <Table.Row>
            <Table.Head class="font-bold text-slate-700 text-xs py-3.5 pl-4"
              >{t("admin_col_cat_name")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_store")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_item_count")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs text-center"
              >{t("admin_col_sort_order")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs text-center"
              >{t("admin_col_live_status")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs text-right pr-4"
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
            {#each paginatedCategories as cat}
              <Table.Row class="hover:bg-slate-50/70 transition-colors">
                <!-- 1. Category Name & Bengali Name -->
                <Table.Cell class="text-xs pl-4 py-3.5">
                  <div class="flex items-center gap-3">
                    <div
                      class="w-9 h-9 rounded-xl bg-violet-50 text-[#5B4DFF] border border-violet-100 flex items-center justify-center shrink-0 font-bold"
                    >
                      <Layers class="w-4 h-4" />
                    </div>
                    <div class="min-w-0">
                      <div
                        class="font-bold text-slate-900 text-sm line-clamp-1"
                      >
                        {i18n.locale === "bn" && cat.name_bn
                          ? cat.name_bn
                          : cat.name}
                      </div>
                      {#if i18n.locale === "bn" && cat.name_bn}
                        <div
                          class="text-[11px] text-slate-500 font-medium line-clamp-1"
                        >
                          {cat.name}
                        </div>
                      {:else if i18n.locale === "en" && cat.name_bn}
                        <div
                          class="text-[11px] text-slate-500 font-medium line-clamp-1"
                        >
                          {cat.name_bn}
                        </div>
                      {/if}
                    </div>
                  </div>
                </Table.Cell>

                <!-- 2. Store / Merchant -->
                <Table.Cell class="text-xs">
                  <div class="font-bold text-slate-800 line-clamp-1">
                    {cat.merchant?.business_name ||
                      getStoreName(cat.merchant_id)}
                  </div>
                  <div class="text-[10px] text-slate-400 font-mono">
                    ID: {cat.merchant_id.substring(0, 8)}...
                  </div>
                </Table.Cell>

                <!-- 3. Included Products Count -->
                <Table.Cell class="text-xs">
                  {#if cat.products && cat.products.length > 0}
                    <Badge
                      variant="outline"
                      class="bg-indigo-50/80 text-indigo-700 border-indigo-200 text-[11px] font-bold"
                    >
                      {t("admin_cat_prod_count", {
                        count: formatNumber(cat.products.length),
                      })}
                    </Badge>
                  {:else}
                    <span class="text-slate-400 text-[11px] font-medium"
                      >{t("admin_cat_no_prods")}</span
                    >
                  {/if}
                </Table.Cell>

                <!-- 4. Sort Order -->
                <Table.Cell
                  class="text-xs text-center font-mono font-bold text-slate-600"
                >
                  #{formatNumber(cat.sort_order)}
                </Table.Cell>

                <!-- 5. Instant 1-Click Status Toggle -->
                <Table.Cell class="text-center">
                  <button
                    type="button"
                    onclick={() => handleToggleStatus(cat)}
                    disabled={togglingId === cat.id}
                    class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {cat.is_active
                      ? 'bg-emerald-50 text-emerald-700 border-emerald-200 hover:bg-emerald-100'
                      : 'bg-rose-50 text-rose-700 border-rose-200 hover:bg-rose-100'}"
                  >
                    {#if togglingId === cat.id}
                      <RefreshCw class="w-3 h-3 animate-spin text-slate-600" />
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
                    <!-- Edit Dedicated Page Link -->
                    <a
                      href="/admin/catalog/categories/{cat.id}/edit"
                      class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                      title={t("admin_edit")}
                    >
                      <Edit3 class="w-3.5 h-3.5 mr-1" />
                      <span>{t("admin_edit")}</span>
                    </a>

                    <!-- Delete Button -->
                    <button
                      type="button"
                      onclick={() => handleDeleteCategory(cat)}
                      disabled={deletingId === cat.id}
                      class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-rose-300 bg-white text-slate-500 hover:text-rose-600 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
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
                <Layers class="w-8 h-8 text-slate-300 mx-auto mb-2" />
                <p class="font-bold text-slate-600 text-sm">
                  {t("admin_no_cats_found")}
                </p>
                <p class="text-slate-400 mt-1">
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
        class="p-3.5 sm:p-4 border-t border-slate-100 bg-slate-50/50 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-600"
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
            class="h-8 rounded-xl border-slate-200 bg-white"
            disabled={currentPage <= 1}
            onclick={() => (currentPage = Math.max(1, currentPage - 1))}
          >
            <ChevronLeft class="w-3.5 h-3.5 mr-1" />
            <span>{t("admin_prev")}</span>
          </Button>

          <span class="px-2 font-bold text-slate-700">
            {t("admin_page_of", {
              current: formatNumber(currentPage),
              total: formatNumber(totalPages),
            })}
          </span>

          <Button
            variant="outline"
            size="sm"
            class="h-8 rounded-xl border-slate-200 bg-white"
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
</div>
