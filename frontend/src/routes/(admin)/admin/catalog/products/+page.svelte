<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { rankPrefixFirst } from "$lib/utils/search-rank";
  import {
    t,
    i18n,
    formatNumber,
    formatPrice,
    formatMinorPrice,
    field,
  } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import ArchiveAction from "$lib/components/admin/ArchiveAction.svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import SearchToolbar from "$lib/components/shared/SearchToolbar.svelte";
  import FilterDropdown, { type FilterOption } from "$lib/components/admin/FilterDropdown.svelte";
  import * as Table from "$lib/components/ui/table/index.js";
  import { toast } from "svelte-sonner";
  import {
    Package,
    Plus,
    Search,
    Edit3,
    RefreshCw,
    CheckCircle2,
    XCircle,
    UtensilsCrossed,
    Layers,
    Store,
    TrendingUp,
    Eye,
    Trash2,
    Filter,
    Tag,
    ChevronLeft,
    ChevronRight,
    SlidersHorizontal,
    Star,
    X,
  } from "lucide-svelte";

  interface ProductItem {
    id: string;
    merchant_id: string;
    master_product_id?: string | null;
    category_id?: string;
    category_ids?: string[];
    category_names?: string[];
    name: string;
    name_bn?: string;
    description?: string;
    sku?: string;
    price: number; // in Paisa
    compare_at_price?: number; // in Paisa
    cost_price?: number; // in Paisa
    currency: string;
    image_urls?: string[];
    unit?: string;
    stock_quantity?: number;
    track_stock: boolean;
    is_available: boolean;
    is_featured: boolean;
    dietary_tags?: string[];
    status: string;
    is_template?: boolean;
    vertical?: string;
    assigned_store_count?: number;
    assigned_merchant_ids?: string[];
    assigned_store_names?: string[];
    merchant?: {
      id: string;
      business_name: string;
      slug?: string;
      logo_url?: string;
      country?: {
        code?: string;
      };
    };
    category?: {
      id: string;
      name: string;
      name_bn?: string;
    };
  }

  interface StoreItem {
    id: string;
    business_name: string;
    slug?: string;
    logo_url?: string;
    business_type?: string;
    country?: {
      code?: string;
    };
  }

  interface CategoryItem {
    id: string;
    name: string;
    name_bn?: string;
    merchant_id?: string;
    icon_url?: string;
    slug?: string;
  }

  let loading = $state(true);
  let products = $state<ProductItem[]>([]);
  let stores = $state<StoreItem[]>([]);
  let categories = $state<CategoryItem[]>([]);

  // Filters
  let catalogTab = $state<"ALL" | "STORE" | "TEMPLATES">("ALL");
  let searchQuery = $state("");
  let selectedStore = $state<string>("ALL");
  let selectedCategory = $state<string>("ALL");
  let selectedStatus = $state<string>("ALL");

  // Assign / Unassign Stores Modal
  let assignTarget = $state<ProductItem | null>(null);
  let assignMerchantIds = $state<string[]>([]);
  let unassignMerchantIds = $state<string[]>([]);
  let assignSearch = $state("");
  let assignSubmitting = $state(false);

  // Pagination
  let currentPage = $state(1);
  let pageSize = $state(15);
  let togglingId = $state<string | null>(null);
  let deletingId = $state<string | null>(null);

  async function loadCatalog() {
    try {
      loading = true;
      const tabParam = page.url.searchParams.get("tab")?.toLowerCase();
      if (tabParam === "unassigned" || tabParam === "templates") {
        catalogTab = "TEMPLATES";
      } else if (tabParam === "store") {
        catalogTab = "STORE";
      }
      const [prodRes, masterRes, storeRes, catRes] = await Promise.all([
        api.get<ProductItem[]>("/admin/catalog/products"),
        api.get<any[]>("/admin/catalog/master-products").catch(() => ({ success: false, data: [] as any[] })),
        api.get<StoreItem[]>("/admin/stores"),
        api.get<CategoryItem[]>("/admin/catalog/categories"),
      ]);

      const storeProds: ProductItem[] = prodRes.success && Array.isArray(prodRes.data) ? prodRes.data : [];
      const masterRows: any[] = masterRes.success && Array.isArray(masterRes.data) ? masterRes.data : [];
      const unassignedTemplates: ProductItem[] = masterRows
        .filter((mp) => Number(mp.assigned_store_count || 0) === 0)
        .map((mp) => ({
          id: mp.id,
          merchant_id: "",
          master_product_id: mp.id,
          category_id: mp.master_category_id || undefined,
          name: mp.name || "",
          name_bn: mp.name_bn || undefined,
          description: mp.description || undefined,
          sku: mp.sku || undefined,
          price: Number(mp.default_price || 0),
          currency: mp.currency || "BDT",
          image_urls: Array.isArray(mp.images) ? mp.images : [],
          unit: mp.unit || undefined,
          stock_quantity: 0,
          track_stock: false,
          is_available: mp.is_active !== false,
          is_featured: false,
          status: mp.is_active !== false ? "active" : "inactive",
          is_template: true,
          vertical: mp.vertical || "",
          assigned_store_count: 0,
          category: mp.category_name ? { id: mp.master_category_id || "", name: mp.category_name } : undefined,
        }));

      products = [...storeProds, ...unassignedTemplates];

      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
        const paramMerchantId = page.url.searchParams.get("merchant_id")?.trim() || "";
        if (paramMerchantId && stores.some((s) => s.id === paramMerchantId)) {
          selectedStore = paramMerchantId;
        }
      }
      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
    } catch (err) {
      toast.error(t('p4_toast_6a51fa7c'));
    } finally {
      loading = false;
    }
  }

  const CURRENCY_SYMBOLS: Record<string, string> = {
    GBP: "£",
    USD: "$",
    EUR: "€",
    BDT: "৳",
    INR: "₹",
    CAD: "CA$",
    AUD: "A$",
    AED: "AED ",
    SAR: "SAR ",
    PKR: "Rs ",
  };

  function formatNativeMinorPrice(minor: number, currency?: string | null): string {
    const major = (minor || 0) / 100;
    const code = (currency || "").trim().toUpperCase();
    if (code) {
      const sym = CURRENCY_SYMBOLS[code] ?? `${code} `;
      return `${sym}${major.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
    }
    return formatMinorPrice(minor, currency || "BDT");
  }

  // Dynamic store name lookup helper
  function getStoreName(merchantId: string): string {
    const s = stores.find((item) => item.id === merchantId);
    return s?.business_name || "Store not found";
  }

  let storeScopedProducts = $derived(
    selectedStore !== "ALL"
      ? products.filter((p) => p.merchant_id === selectedStore)
      : products,
  );

  let selectedStoreCurrency = $derived.by(() => {
    if (selectedStore === "ALL") return "";
    const currencies = new Set(
      storeScopedProducts
        .map((p) => (p.currency || "").trim().toUpperCase())
        .filter(Boolean),
    );
    return currencies.size === 1 ? Array.from(currencies)[0] : "";
  });

  let masterStoreCounts = $derived.by(() => {
    const counts = new Map<string, number>();
    for (const p of products) {
      if (!p.is_template && p.master_product_id) {
        counts.set(p.master_product_id, (counts.get(p.master_product_id) ?? 0) + 1);
      }
    }
    return counts;
  });

  let unassignedCount = $derived(products.filter((p) => p.is_template).length);
  let storeProdCount = $derived(products.filter((p) => !p.is_template).length);

  // Per-store product counts for rich Store filter dropdown
  let storeFilterOptions = $derived.by((): FilterOption[] => {
    const counts = new Map<string, number>();
    for (const p of products) {
      if (!p.is_template && p.merchant_id) {
        counts.set(p.merchant_id, (counts.get(p.merchant_id) ?? 0) + 1);
      }
    }
    return [...stores]
      .sort((a, b) => (counts.get(b.id) ?? 0) - (counts.get(a.id) ?? 0) || a.business_name.localeCompare(b.business_name))
      .map((s) => ({
        value: s.id,
        label: s.business_name,
        sublabel: s.business_type ? s.business_type.replace(/_/g, " ") : undefined,
        badge: s.country?.code ? s.country.code.toUpperCase() : undefined,
        count: counts.get(s.id) ?? 0,
        imageUrl: s.logo_url || null,
      }));
  });

  // Scoped Category options (filtered by selectedStore, with store sublabel + real thumbnails + product counts)
  let scopedCategories = $derived.by(() => {
    if (selectedStore === "ALL") return categories;
    return categories.filter((c) => !c.merchant_id || c.merchant_id === selectedStore);
  });

  let categoryFilterOptions = $derived.by((): FilterOption[] => {
    const counts = new Map<string, number>();
    for (const p of storeScopedProducts) {
      if (p.category_id) {
        counts.set(p.category_id, (counts.get(p.category_id) ?? 0) + 1);
      }
      if (Array.isArray(p.category_ids)) {
        for (const cid of p.category_ids) {
          if (cid && cid !== p.category_id) {
            counts.set(cid, (counts.get(cid) ?? 0) + 1);
          }
        }
      }
    }
    const storeNameMap = new Map<string, string>();
    for (const s of stores) storeNameMap.set(s.id, s.business_name);

    return [...scopedCategories]
      .sort((a, b) => {
        const diff = (counts.get(b.id) ?? 0) - (counts.get(a.id) ?? 0);
        if (diff !== 0) return diff;
        return field(a, "name").localeCompare(field(b, "name"));
      })
      .map((cat) => ({
        value: cat.id,
        label: field(cat, "name"),
        sublabel: selectedStore === "ALL" && cat.merchant_id ? storeNameMap.get(cat.merchant_id) : undefined,
        count: counts.get(cat.id) ?? 0,
        imageUrl: cat.icon_url || null,
      }));
  });

  // Live status counts based on current tab + store + category scope
  let statusFilterOptions = $derived.by((): FilterOption[] => {
    let base = products;
    if (catalogTab === "STORE") base = base.filter((p) => !p.is_template);
    else if (catalogTab === "TEMPLATES") base = base.filter((p) => p.is_template);
    if (selectedStore !== "ALL") base = base.filter((p) => p.merchant_id === selectedStore);
    if (selectedCategory !== "ALL") {
      base = base.filter(
        (p) => p.category_id === selectedCategory || (p.category_ids?.includes(selectedCategory) ?? false),
      );
    }
    let activeCnt = 0;
    let inactiveCnt = 0;
    for (const p of base) {
      if (p.is_available) activeCnt++;
      else inactiveCnt++;
    }
    return [
      {
        value: "AVAILABLE",
        label: t("admin_filter_only_active"),
        dotColor: "emerald",
        count: activeCnt,
      },
      {
        value: "UNAVAILABLE",
        label: t("admin_filter_only_inactive"),
        dotColor: "rose",
        count: inactiveCnt,
      },
    ];
  });

  let hasActiveFilters = $derived(
    selectedStore !== "ALL" ||
      selectedCategory !== "ALL" ||
      selectedStatus !== "ALL" ||
      searchQuery.trim().length > 0,
  );

  function resetAllFilters() {
    selectedStore = "ALL";
    selectedCategory = "ALL";
    selectedStatus = "ALL";
    searchQuery = "";
    currentPage = 1;
  }

  function handleStoreChange(nextStore: string) {
    currentPage = 1;
    if (selectedCategory !== "ALL" && nextStore !== "ALL") {
      const cat = categories.find((c) => c.id === selectedCategory);
      if (cat?.merchant_id && cat.merchant_id !== nextStore) {
        selectedCategory = "ALL";
      }
    }
  }

  // Filtered list
  let filteredProducts = $derived.by(() => {
    let list = products;

    if (catalogTab === "STORE") {
      list = list.filter((p) => !p.is_template);
    } else if (catalogTab === "TEMPLATES") {
      list = list.filter((p) => p.is_template);
    }

    if (selectedStore !== "ALL") {
      list = list.filter((p) => p.merchant_id === selectedStore);
    }

    if (selectedCategory !== "ALL") {
      list = list.filter(
        (p) =>
          p.category_id === selectedCategory ||
          (p.category_ids?.includes(selectedCategory) ?? false),
      );
    }

    if (selectedStatus === "AVAILABLE") {
      list = list.filter((p) => p.is_available);
    } else if (selectedStatus === "UNAVAILABLE") {
      list = list.filter((p) => !p.is_available);
    }

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          (p.name_bn && p.name_bn.toLowerCase().includes(q)) ||
          (p.sku && p.sku.toLowerCase().includes(q)) ||
          (p.merchant?.business_name &&
            p.merchant.business_name.toLowerCase().includes(q)),
      );
      list = rankPrefixFirst(list, searchQuery, (p) => [
        p.name,
        p.name_bn,
        p.sku,
        p.merchant?.business_name,
      ]);
    }

    return list;
  });

  // Pagination derivations
  let totalPages = $derived(
    Math.max(1, Math.ceil(filteredProducts.length / pageSize)),
  );
  let paginatedProducts = $derived.by(() => {
    const start = (currentPage - 1) * pageSize;
    return filteredProducts.slice(start, start + pageSize);
  });

  function openAssignModal(prod: ProductItem) {
    assignTarget = prod;
    assignMerchantIds = [];
    unassignMerchantIds = [];
    assignSearch = "";
  }

  async function submitAssignStores() {
    if (!assignTarget || (assignMerchantIds.length === 0 && unassignMerchantIds.length === 0) || assignSubmitting) return;
    assignSubmitting = true;
    try {
      let assignedCount = 0;
      let skippedCount = 0;
      let unassignedCount = 0;
      let hadError = false;

      if (assignMerchantIds.length > 0) {
        const endpoint = assignTarget.is_template
          ? `/admin/catalog/master-products/${assignTarget.id}/assign`
          : `/admin/catalog/products/${assignTarget.id}/assign`;
        const res = await api.post<{ assigned?: number; assigned_count?: number; skipped?: number; skipped_count?: number }>(
          endpoint,
          { merchant_ids: assignMerchantIds }
        );
        if (res.success) {
          assignedCount = res.data?.assigned ?? res.data?.assigned_count ?? assignMerchantIds.length;
          skippedCount = res.data?.skipped ?? res.data?.skipped_count ?? 0;
        } else {
          hadError = true;
          toast.error(res.message || res.error || "Could not assign stores");
        }
      }

      if (unassignMerchantIds.length > 0) {
        for (const mId of unassignMerchantIds) {
          const endpoint = assignTarget.is_template
            ? `/admin/catalog/master-products/${assignTarget.id}/stores/${mId}`
            : assignTarget.master_product_id
              ? `/admin/catalog/master-products/${assignTarget.master_product_id}/stores/${mId}`
              : `/admin/catalog/products/${assignTarget.id}/stores/${mId}`;
          const res = await api.delete(endpoint);
          if (res.success) {
            unassignedCount += 1;
          } else {
            hadError = true;
            toast.error(res.message || res.error || "Could not unassign from store");
          }
        }
      }

      if (assignedCount > 0 || unassignedCount > 0) {
        const parts: string[] = [];
        if (assignedCount > 0) {
          parts.push(`Assigned to ${assignedCount} store(s)${skippedCount ? ` (${skippedCount} already had it)` : ""}`);
        }
        if (unassignedCount > 0) {
          parts.push(`Unassigned from ${unassignedCount} store(s)`);
        }
        toast.success(parts.join(" · "));
        assignTarget = null;
        await loadCatalog();
      } else if (!hadError) {
        assignTarget = null;
      }
    } catch {
      toast.error("Could not update store assignments");
    } finally {
      assignSubmitting = false;
    }
  }

  // Instant toggle availability
  async function handleToggleAvailability(prod: ProductItem) {
    if (prod.is_template) return;
    togglingId = prod.id;
    const oldState = prod.is_available;
    prod.is_available = !oldState; // Optimistic update

    try {
      const res = await api.put<{ is_available: boolean }>(
        `/admin/catalog/products/${prod.id}/availability`,
        {},
      );
      if (res.success) {
        toast.success(
          `"${prod.name}" is now ${prod.is_available ? "active (in stock)" : "unavailable (out of stock)"}!`,
        );
      } else {
        prod.is_available = oldState; // Rollback
        toast.error(t('p4_toast_2f5c657f'));
      }
    } catch (err) {
      prod.is_available = oldState; // Rollback
      toast.error(t('p4_toast_d910c26b'));
    } finally {
      togglingId = null;
    }
  }

  let featuringId = $state<string | null>(null);
  async function handleToggleFeatured(prod: ProductItem) {
    if (prod.is_template) return;
    featuringId = prod.id;
    const prev = prod.is_featured;
    prod.is_featured = !prev;
    try {
      const res = await api.put<{ is_featured: boolean }>(
        `/admin/catalog/products/${prod.id}/featured`,
        {},
      );
      if (res.success) {
        toast.success(
          `"${prod.name}" ${prod.is_featured ? "marked as Featured" : "removed from Featured"}`,
        );
      } else {
        prod.is_featured = prev;
        toast.error("Failed to update featured status");
      }
    } catch {
      prod.is_featured = prev;
      toast.error("Failed to update featured status");
    } finally {
      featuringId = null;
    }
  }

  // Delete product
  async function handleDeleteProduct(prod: ProductItem) {
    if (!confirm(`Are you sure you want to delete "${prod.name}"?`)) {
      return;
    }

    deletingId = prod.id;
    try {
      const res = await api.delete(`/admin/catalog/products/${prod.id}`);
      if (res.success) {
        products = products.filter((p) => p.id !== prod.id);
        toast.success(`"${prod.name}" deleted successfully`);
      } else {
        toast.error(res.error || "Failed to delete");
      }
    } catch (err) {
      toast.error(t('p4_toast_e8c0b774'));
    } finally {
      deletingId = null;
    }
  }

  onMount(() => {
    loadCatalog();
  });
</script>

<svelte:head>
  <title>{t("admin_title_products")} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-5 max-w-7xl mx-auto pb-12 min-w-0">
  <!-- Page Header -->
  <div
    class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 min-w-0"
  >
    <div class="min-w-0">
      <h1
        class="text-2xl lg:text-3xl font-black text-slate-900 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 shrink-0 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30"
        >
          <Package class="w-5 h-5" />
        </div>
        <span class="truncate">{t("admin_prod_title")}</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 mt-1 font-medium">
        {t("admin_prod_subtitle")}
      </p>
    </div>

    <div class="flex items-center gap-2.5 shrink-0">
      <a href="/admin/catalog/categories">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs"
        >
          <Layers class="w-4 h-4 text-slate-500" />
          <span>{t("admin_prod_categories_btn")}</span>
        </Button>
      </a>

      <!-- Dedicated Add Product Page Button -->
      <a href="/admin/catalog/products/create">
        <Button
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
        >
          <Plus class="w-4 h-4" />
          <span>{t("admin_prod_add_btn")}</span>
        </Button>
      </a>
    </div>
  </div>

  <!-- Unified Catalog Tabs -->
  <div class="flex flex-wrap items-center gap-2">
    {#each [
      { id: "ALL", label: `All (${formatNumber(products.length)})` },
      { id: "STORE", label: `Store Products (${formatNumber(storeProdCount)})` },
      { id: "TEMPLATES", label: `Unassigned Templates (${formatNumber(unassignedCount)})` },
    ] as tab (tab.id)}
      <button
        type="button"
        onclick={() => {
          catalogTab = tab.id as "ALL" | "STORE" | "TEMPLATES";
          currentPage = 1;
        }}
        class="rounded-xl px-3.5 py-2 text-xs font-bold transition cursor-pointer {catalogTab === tab.id
          ? 'bg-[#5B4DFF] text-white shadow-xs'
          : 'bg-white text-slate-600 border border-slate-200 hover:bg-slate-50'}"
      >
        {tab.label}
      </button>
    {/each}
  </div>

  <!-- 2. Filter & Search Toolbar -->
  <SearchToolbar
    bind:value={searchQuery}
    placeholder={t("admin_prod_search_ph")}
    resultCount={filteredProducts.length}
    totalCount={storeScopedProducts.length}
  >
    {#snippet filters()}
      <!-- Store Filter Dropdown (Searchable + Logo + Country + Count) -->
      <FilterDropdown
        bind:value={selectedStore}
        options={storeFilterOptions}
        allLabel={t("admin_filter_all_stores", { count: formatNumber(stores.length) }).replace(/\s*\(\d+\)\s*$/, "")}
        allCount={stores.length}
        placeholder="Search store..."
        icon={Store}
        widthClass="w-full md:w-56"
        menuWidthClass="w-72"
        onchange={handleStoreChange}
      />

      <!-- Category Filter Dropdown (Store-Scoped + Searchable + Thumbnails + Store Tag + Count) -->
      <FilterDropdown
        bind:value={selectedCategory}
        options={categoryFilterOptions}
        allLabel={t("admin_filter_all_cats", { count: formatNumber(scopedCategories.length) }).replace(/\s*\(\d+\)\s*$/, "")}
        allCount={scopedCategories.length}
        placeholder="Search category or store..."
        icon={Layers}
        widthClass="w-full md:w-56"
        menuWidthClass="w-80"
        onchange={() => (currentPage = 1)}
      />

      <!-- Status Filter Dropdown (Status Dots + Live Counts) -->
      <FilterDropdown
        bind:value={selectedStatus}
        options={statusFilterOptions}
        allLabel={t("admin_filter_all_status")}
        searchable={false}
        icon={SlidersHorizontal}
        widthClass="w-full md:w-40"
        menuWidthClass="w-52"
        onchange={() => (currentPage = 1)}
      />
    {/snippet}

    {#snippet actions()}
      <!-- Refresh Button -->
      <Button
        variant="outline"
        size="icon"
        class="h-10 w-10 shrink-0 rounded-xl border-slate-200 hover:bg-slate-50 cursor-pointer"
        onclick={loadCatalog}
        disabled={loading}
        title={t("refresh")}
      >
        <RefreshCw
          class="w-4 h-4 text-slate-600 {loading
            ? 'animate-spin text-[#5B4DFF]'
            : ''}"
        />
      </Button>
    {/snippet}
  </SearchToolbar>

  <!-- Active Filter Chips -->
  {#if hasActiveFilters}
    <div class="flex flex-wrap items-center gap-2 -mt-2">
      <span class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Active filters:</span>
      {#if selectedStore !== "ALL"}
        <button
          type="button"
          onclick={() => handleStoreChange((selectedStore = "ALL"))}
          class="inline-flex items-center gap-1.5 rounded-full border border-[#5B4DFF]/30 bg-[#5B4DFF]/10 px-2.5 py-1 text-xs font-bold text-[#4338CA] hover:bg-[#5B4DFF]/15 cursor-pointer"
        >
          <Store class="size-3" />
          <span>{getStoreName(selectedStore)}</span>
          <X class="size-3" />
        </button>
      {/if}
      {#if selectedCategory !== "ALL"}
        {@const activeCat = categories.find((c) => c.id === selectedCategory)}
        <button
          type="button"
          onclick={() => {
            selectedCategory = "ALL";
            currentPage = 1;
          }}
          class="inline-flex items-center gap-1.5 rounded-full border border-[#5B4DFF]/30 bg-[#5B4DFF]/10 px-2.5 py-1 text-xs font-bold text-[#4338CA] hover:bg-[#5B4DFF]/15 cursor-pointer"
        >
          <Layers class="size-3" />
          <span>{activeCat ? field(activeCat, "name") : "Category"}</span>
          <X class="size-3" />
        </button>
      {/if}
      {#if selectedStatus !== "ALL"}
        <button
          type="button"
          onclick={() => {
            selectedStatus = "ALL";
            currentPage = 1;
          }}
          class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-bold cursor-pointer {selectedStatus === 'AVAILABLE'
            ? 'border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100'
            : 'border-rose-200 bg-rose-50 text-rose-700 hover:bg-rose-100'}"
        >
          <span class="size-1.5 rounded-full {selectedStatus === 'AVAILABLE' ? 'bg-emerald-500' : 'bg-rose-500'}"></span>
          <span>{selectedStatus === "AVAILABLE" ? t("admin_filter_only_active") : t("admin_filter_only_inactive")}</span>
          <X class="size-3" />
        </button>
      {/if}
      {#if searchQuery.trim()}
        <button
          type="button"
          onclick={() => {
            searchQuery = "";
            currentPage = 1;
          }}
          class="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-700 hover:bg-slate-200 cursor-pointer"
        >
          <Search class="size-3" />
          <span>"{searchQuery.trim()}"</span>
          <X class="size-3" />
        </button>
      {/if}
      <button
        type="button"
        onclick={resetAllFilters}
        class="ml-1 text-xs font-bold text-slate-500 hover:text-rose-600 underline underline-offset-2 cursor-pointer"
      >
        Clear all
      </button>
    </div>
  {/if}

  <!-- 3. Products Table Card -->
  <Card
    class="rounded-2xl border-slate-200/90 shadow-2xs bg-white overflow-hidden"
  >
    <div class="overflow-x-auto">
      <Table.Root>
        <Table.Header class="bg-slate-50/80 border-b border-slate-200/80">
          <Table.Row>
            <Table.Head class="font-bold text-slate-700 text-xs py-3.5 pl-4"
              >{t("admin_col_prod_desc")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_store")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_category")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{selectedStoreCurrency ? `Price (${selectedStoreCurrency})` : "Price"}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_cost_price")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_stock")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs text-center"
              >{t("admin_col_live_switch")}</Table.Head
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
                colspan={8}
                class="text-center py-16 text-slate-400 text-xs"
              >
                <RefreshCw
                  class="w-6 h-6 animate-spin mx-auto mb-2 text-[#5B4DFF]"
                />
                <span class="font-medium">{t("loading")}</span>
              </Table.Cell>
            </Table.Row>
          {:else if paginatedProducts.length > 0}
            {#each paginatedProducts as prod}
              <Table.Row class="hover:bg-slate-50/70 transition-colors">
                <!-- 1. Product Thumbnail & Info -->
                <Table.Cell class="text-xs pl-4 py-3">
                  <div class="flex items-center gap-3">
                    <!-- Product Image or Placeholder -->
                    <div
                      class="w-12 h-12 rounded-xl bg-slate-100 border border-slate-200/80 overflow-hidden shrink-0 flex items-center justify-center"
                    >
                      {#if prod.image_urls && prod.image_urls.length > 0 && prod.image_urls[0]}
                        <img
                          src={prod.image_urls[0]}
                          alt={prod.name}
                          class="w-full h-full object-cover"
                          loading="lazy"
                          onerror={(e) => {
                            const target = e.currentTarget as HTMLImageElement;
                            target.style.display = "none";
                          }}
                        />
                      {:else}
                        <Package class="w-5 h-5 text-slate-400" />
                      {/if}
                    </div>

                    <div class="min-w-0">
                      <div class="font-bold text-slate-900 line-clamp-1">
                        {i18n.locale === "bn" && prod.name_bn
                          ? prod.name_bn
                          : prod.name}
                      </div>
                      {#if i18n.locale === "bn" && prod.name_bn}
                        <div
                          class="text-[11px] text-slate-500 font-medium line-clamp-1"
                        >
                          {prod.name}
                        </div>
                      {:else if i18n.locale === "en" && prod.name_bn}
                        <div
                          class="text-[11px] text-slate-500 font-medium line-clamp-1"
                        >
                          {prod.name_bn}
                        </div>
                      {/if}
                      <div class="flex items-center gap-1.5 mt-0.5">
                        {#if prod.sku}
                          <span
                            class="text-[10px] font-mono text-slate-500 bg-slate-100 px-1 py-0.2 rounded"
                          >
                            SKU: {prod.sku}
                          </span>
                        {/if}
                        {#if prod.unit}
                          <span
                            class="text-[10px] font-semibold text-indigo-600 bg-indigo-50 px-1.5 py-0.2 rounded"
                          >
                            {prod.unit}
                          </span>
                        {/if}
                      </div>
                    </div>
                  </div>
                </Table.Cell>

                <!-- 2. Store / Merchant -->
                <Table.Cell class="text-xs">
                  {#if prod.is_template}
                    <Badge variant="outline" class="bg-indigo-50 text-indigo-700 border-indigo-200 text-[10px] font-bold">
                      Unassigned (Template)
                    </Badge>
                    {#if prod.vertical}
                      <div class="mt-1 text-[10px] text-slate-400 capitalize">{prod.vertical.replace('_', ' ')}</div>
                    {/if}
                  {:else}
                    {@const linkedCount = prod.assigned_store_count ?? (prod.master_product_id ? (masterStoreCounts.get(prod.master_product_id) ?? 1) : 1)}
                    {@const countryCode = prod.merchant?.country?.code}
                    {@const allNames = prod.assigned_store_names?.length ? prod.assigned_store_names : [prod.merchant?.business_name || getStoreName(prod.merchant_id)]}
                    <div class="flex items-center gap-1.5 flex-wrap">
                      <span class="font-bold text-slate-800 line-clamp-1">
                        {prod.merchant?.business_name || getStoreName(prod.merchant_id)}
                      </span>
                      {#if countryCode}
                        <span class="text-[10px] font-bold text-slate-500 bg-slate-100 px-1.5 py-0.5 rounded">
                          {countryCode}
                        </span>
                      {/if}
                      {#if linkedCount > 1}
                        <Badge
                          title={allNames.join(', ')}
                          class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold px-1.5 py-0"
                        >
                          +{linkedCount - 1} more
                        </Badge>
                      {/if}
                    </div>
                  {/if}
                </Table.Cell>

                <!-- 3. Categories -->
                <Table.Cell class="text-xs">
                  {@const allCats = prod.category_names?.length
                    ? prod.category_names
                    : prod.category
                      ? [field(prod.category, "name")]
                      : [t('ui_general')]}
                  <div class="flex flex-wrap items-center gap-1 max-w-[220px]">
                    {#each allCats.slice(0, 2) as cname (cname)}
                      <Badge
                        variant="outline"
                        class="text-[11px] font-semibold bg-slate-50 text-slate-700 border-slate-200"
                      >
                        {cname}
                      </Badge>
                    {/each}
                    {#if allCats.length > 2}
                      <Badge
                        variant="outline"
                        title={allCats.join(', ')}
                        class="text-[10px] font-bold bg-indigo-50 text-indigo-700 border-indigo-200"
                      >
                        +{allCats.length - 2}
                      </Badge>
                    {/if}
                  </div>
                </Table.Cell>

                <!-- 4. Selling Price (minor units -> major units, preserving native currency) -->
                <Table.Cell class="text-xs">
                  <div class="font-black text-slate-900 text-sm">
                    {formatNativeMinorPrice(prod.price, prod.currency)}
                  </div>
                  {#if prod.compare_at_price && prod.compare_at_price > prod.price}
                    <div class="flex items-center gap-1 text-[10px]">
                      <span class="text-slate-400 line-through">
                        {formatNativeMinorPrice(prod.compare_at_price, prod.currency)}
                      </span>
                      <span class="text-[#E21A70] font-black">
                        -{formatNumber(
                          Math.round(
                            (1 - prod.price / prod.compare_at_price) * 100,
                          ),
                        )}%
                      </span>
                    </div>
                  {/if}
                </Table.Cell>

                <!-- 5. Cost Price -->
                <Table.Cell class="text-xs text-slate-600 font-medium">
                  {#if prod.cost_price && prod.cost_price > 0}
                    {formatNativeMinorPrice(prod.cost_price, prod.currency)}
                  {:else}
                    <span class="text-slate-300">—</span>
                  {/if}
                </Table.Cell>

                <!-- 6. Inventory Stock -->
                <Table.Cell class="text-xs">
                  {#if prod.track_stock}
                    {#if (prod.stock_quantity ?? 0) <= 0}
                      <Badge
                        class="bg-rose-50 text-rose-700 border-rose-200 font-bold text-[10px]"
                      >
                        {t("admin_stock_out")}
                      </Badge>
                    {:else if (prod.stock_quantity ?? 0) < 10}
                      <Badge
                        class="bg-amber-50 text-amber-700 border-amber-200 font-bold text-[10px]"
                      >
                        {t("admin_stock_low", {
                          count: formatNumber(prod.stock_quantity ?? 0),
                        })}
                      </Badge>
                    {:else}
                      <Badge
                        class="bg-emerald-50 text-emerald-700 border-emerald-200 font-bold text-[10px]"
                      >
                        {t("admin_stock_avail", {
                          count: formatNumber(prod.stock_quantity ?? 0),
                        })}
                      </Badge>
                    {/if}
                  {:else}
                    <span class="text-slate-400 text-[11px] font-medium"
                      >{t("admin_stock_unlimited")}</span
                    >
                  {/if}
                </Table.Cell>

                <!-- 7. Instant 1-Click Availability Toggle Switch -->
                <Table.Cell class="text-center">
                  <button
                    type="button"
                    onclick={() => handleToggleAvailability(prod)}
                    disabled={togglingId === prod.id}
                    class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {prod.is_available
                      ? 'bg-emerald-50 text-emerald-700 border-emerald-200 hover:bg-emerald-100'
                      : 'bg-rose-50 text-rose-700 border-rose-200 hover:bg-rose-100'}"
                  >
                    {#if togglingId === prod.id}
                      <RefreshCw class="w-3 h-3 animate-spin text-slate-600" />
                    {:else}
                      <span
                        class="w-2 h-2 rounded-full {prod.is_available
                          ? 'bg-emerald-500'
                          : 'bg-rose-500'}"
                      ></span>
                    {/if}
                    <span
                      >{prod.is_available
                        ? t("admin_status_active")
                        : t("admin_status_inactive")}</span
                    >
                  </button>
                </Table.Cell>

                <!-- 8. Actions (Featured, Assign, Edit & Delete) -->
                <Table.Cell class="text-right pr-4">
                  <div class="inline-flex items-center gap-1.5">
                    {#if !prod.is_template}
                      <Button
                        type="button"
                        variant={prod.is_featured ? "default" : "outline"}
                        size="xs"
                        disabled={featuringId === prod.id}
                        onclick={() => handleToggleFeatured(prod)}
                        class="h-8 rounded-xl px-2.5 text-xs font-bold gap-1 cursor-pointer {prod.is_featured
                          ? 'bg-amber-500 hover:bg-amber-600 text-white border-amber-500'
                          : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
                        title={prod.is_featured ? "Remove from Recommended Featured" : "Feature in Recommended for You"}
                      >
                        <Star class="w-3.5 h-3.5 {prod.is_featured ? 'fill-current' : ''}" />
                        <span>{prod.is_featured ? "Featured" : "Feature"}</span>
                      </Button>
                    {/if}
                    <button
                      type="button"
                      onclick={() => openAssignModal(prod)}
                      class="inline-flex items-center justify-center rounded-xl border border-indigo-200 hover:border-[#5B4DFF] bg-indigo-50/80 text-indigo-700 hover:bg-indigo-100 h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs cursor-pointer"
                      title="Assign to Stores"
                    >
                      <Store class="w-3.5 h-3.5 mr-1" />
                      <span>Assign</span>
                    </button>

                    <!-- Edit Full Page Link -->
                    <a
                      href={prod.is_template
                        ? `/admin/catalog/master-products/${prod.id}/edit`
                        : `/admin/catalog/products/${prod.id}/edit`}
                      class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                      title={t("admin_edit")}
                    >
                      <Edit3 class="w-3.5 h-3.5 mr-1" />
                      <span>{t("admin_edit")}</span>
                    </a>

                    <!-- Archive / Delete Button -->
                    {#if !prod.is_template}
                      <ArchiveAction
                        entityType="product"
                        id={prod.id}
                        label={prod.name}
                        allowed={true}
                        size="sm"
                        iconOnly
                        onDone={() => loadCatalog()}
                      />
                    {/if}
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          {:else}
            <Table.Row>
              <Table.Cell
                colspan={8}
                class="text-center py-16 text-slate-400 text-xs"
              >
                <UtensilsCrossed class="w-8 h-8 text-slate-300 mx-auto mb-2" />
                <p class="font-bold text-slate-600 text-sm">
                  {t("admin_no_products_found")}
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
    {#if filteredProducts.length > 0}
      <div
        class="p-3.5 sm:p-4 border-t border-slate-100 bg-slate-50/50 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-600"
      >
        <div>
          <span
            >{t("admin_pagination_showing", {
              total: formatNumber(filteredProducts.length),
              from: formatNumber((currentPage - 1) * pageSize + 1),
              to: formatNumber(
                Math.min(currentPage * pageSize, filteredProducts.length),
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

  {#if assignTarget}
    {@const totalPendingChanges = assignMerchantIds.length + unassignMerchantIds.length}
    <div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs">
      <div class="w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-5 shadow-2xl space-y-4">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h3 class="text-sm font-black text-slate-900 dark:text-slate-100">Manage Stores for "{assignTarget.name}"</h3>
            <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
              Check stores to assign this product, or uncheck assigned stores to remove it from their menu.
            </p>
          </div>
          <button
            type="button"
            onclick={() => (assignTarget = null)}
            class="rounded-lg p-1 text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
          >
            ✕
          </button>
        </div>

        <Input
          bind:value={assignSearch}
          placeholder="Search stores..."
          class="h-9 text-xs"
        />

        <div class="max-h-60 space-y-1 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950/60 p-2">
          {#each stores.filter((s) => !assignSearch.trim() || s.business_name.toLowerCase().includes(assignSearch.trim().toLowerCase())) as st (st.id)}
            {@const alreadyAssigned = Boolean(assignTarget?.merchant_id === st.id || assignTarget?.assigned_merchant_ids?.includes(st.id))}
            {@const markedUnassign = alreadyAssigned && unassignMerchantIds.includes(st.id)}
            {@const markedAssign = !alreadyAssigned && assignMerchantIds.includes(st.id)}
            {@const checked = (alreadyAssigned && !markedUnassign) || markedAssign}
            <label class="flex items-center justify-between gap-2.5 rounded-lg px-2.5 py-2 text-xs cursor-pointer transition-colors {markedUnassign ? 'bg-rose-50 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300 font-semibold' : markedAssign ? 'bg-indigo-50 dark:bg-indigo-950/40 font-semibold text-indigo-800 dark:text-indigo-200' : alreadyAssigned ? 'bg-emerald-50/60 dark:bg-emerald-950/25 text-slate-800 dark:text-slate-100 font-medium hover:bg-emerald-50 dark:hover:bg-emerald-950/40' : 'hover:bg-white dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200'}">
              <span class="flex items-center gap-2.5 min-w-0">
                <input
                  type="checkbox"
                  {checked}
                  onchange={() => {
                    if (alreadyAssigned) {
                      unassignMerchantIds = unassignMerchantIds.includes(st.id)
                        ? unassignMerchantIds.filter((id) => id !== st.id)
                        : [...unassignMerchantIds, st.id];
                    } else {
                      assignMerchantIds = assignMerchantIds.includes(st.id)
                        ? assignMerchantIds.filter((id) => id !== st.id)
                        : [...assignMerchantIds, st.id];
                    }
                  }}
                  class="h-4 w-4 rounded accent-[#5B4DFF]"
                />
                <span class="truncate">{st.business_name}</span>
              </span>
              {#if markedUnassign}
                <Badge variant="outline" class="text-[10px] bg-rose-100 text-rose-700 border-rose-200 shrink-0">
                  Will Unassign
                </Badge>
              {:else if markedAssign}
                <Badge variant="outline" class="text-[10px] bg-indigo-100 text-indigo-700 border-indigo-200 shrink-0">
                  Will Assign
                </Badge>
              {:else if alreadyAssigned}
                <Badge variant="outline" class="text-[10px] bg-emerald-50 text-emerald-700 border-emerald-200 shrink-0">
                  Assigned
                </Badge>
              {/if}
            </label>
          {/each}
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
          <Button variant="outline" size="sm" onclick={() => (assignTarget = null)}>Cancel</Button>
          <Button
            size="sm"
            disabled={totalPendingChanges === 0 || assignSubmitting}
            onclick={submitAssignStores}
            class="{unassignMerchantIds.length > 0 && assignMerchantIds.length === 0 ? 'bg-rose-600 hover:bg-rose-700' : 'bg-[#5B4DFF] hover:bg-[#493CE8]'} text-white"
          >
            {#if assignSubmitting}
              Saving...
            {:else if assignMerchantIds.length > 0 && unassignMerchantIds.length > 0}
              Save (+{assignMerchantIds.length} / -{unassignMerchantIds.length})
            {:else if unassignMerchantIds.length > 0}
              Unassign from {unassignMerchantIds.length} Store(s)
            {:else}
              Assign to {assignMerchantIds.length} Store(s)
            {/if}
          </Button>
        </div>
      </div>
    </div>
  {/if}
</div>
