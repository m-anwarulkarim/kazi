<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import {
    t,
    i18n,
    formatNumber,
    formatPrice,
    field,
  } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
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
    AlertTriangle,
    Eye,
    Trash2,
    Filter,
    Tag,
    ChevronLeft,
    ChevronRight,
    SlidersHorizontal,
  } from "lucide-svelte";

  interface ProductItem {
    id: string;
    merchant_id: string;
    category_id?: string;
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
    merchant?: {
      id: string;
      business_name: string;
      slug?: string;
      logo_url?: string;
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
  }

  interface CategoryItem {
    id: string;
    name: string;
    name_bn?: string;
    merchant_id?: string;
  }

  let loading = $state(true);
  let products = $state<ProductItem[]>([]);
  let stores = $state<StoreItem[]>([]);
  let categories = $state<CategoryItem[]>([]);

  // Filters
  let searchQuery = $state("");
  let selectedStore = $state<string>("ALL");
  let selectedCategory = $state<string>("ALL");
  let selectedStatus = $state<"ALL" | "AVAILABLE" | "UNAVAILABLE">("ALL");

  // Pagination
  let currentPage = $state(1);
  let pageSize = $state(15);
  let togglingId = $state<string | null>(null);
  let deletingId = $state<string | null>(null);

  async function loadCatalog() {
    try {
      loading = true;
      const [prodRes, storeRes, catRes] = await Promise.all([
        api.get<ProductItem[]>("/admin/catalog/products"),
        api.get<StoreItem[]>("/admin/stores"),
        api.get<CategoryItem[]>("/admin/catalog/categories"),
      ]);

      if (prodRes.success && prodRes.data) {
        products = prodRes.data;
      }
      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
      }
      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
    } catch (err) {
      toast.error("ক্যাটালগ ডাটা লোড করতে সমস্যা হয়েছে");
    } finally {
      loading = false;
    }
  }

  // Dynamic store name lookup helper
  function getStoreName(merchantId: string): string {
    const s = stores.find((item) => item.id === merchantId);
    return s?.business_name || "স্টোর পাওয়া যায়নি";
  }

  // Filtered list
  let filteredProducts = $derived.by(() => {
    let list = products;

    if (selectedStore !== "ALL") {
      list = list.filter((p) => p.merchant_id === selectedStore);
    }

    if (selectedCategory !== "ALL") {
      list = list.filter((p) => p.category_id === selectedCategory);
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

  // KPI Stats derivations
  let totalCount = $derived(products.length);
  let availableCount = $derived(products.filter((p) => p.is_available).length);
  let outOfStockCount = $derived(
    products.filter(
      (p) => !p.is_available || (p.track_stock && (p.stock_quantity ?? 0) <= 0),
    ).length,
  );
  let uniqueStoresCount = $derived(stores.length);

  // Instant toggle availability
  async function handleToggleAvailability(prod: ProductItem) {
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
          `"${prod.name}" এখন ${prod.is_available ? "সক্রিয় (ইন-স্টক)" : "বন্ধ (আউট-অব-স্টক)"}!`,
        );
      } else {
        prod.is_available = oldState; // Rollback
        toast.error("স্ট্যাটাস আপডেট ব্যর্থ হয়েছে");
      }
    } catch (err) {
      prod.is_available = oldState; // Rollback
      toast.error("সার্ভারে যোগাযোগ করা যায়নি");
    } finally {
      togglingId = null;
    }
  }

  // Delete product
  async function handleDeleteProduct(prod: ProductItem) {
    if (!confirm(`আপনি কি নিশ্চিতভাবে "${prod.name}" মুছে ফেলতে চান?`)) {
      return;
    }

    deletingId = prod.id;
    try {
      const res = await api.delete(`/admin/catalog/products/${prod.id}`);
      if (res.success) {
        products = products.filter((p) => p.id !== prod.id);
        toast.success(`"${prod.name}" সফলভাবে ডিলিট করা হয়েছে`);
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
    loadCatalog();
  });
</script>

<svelte:head>
  <title>{t("admin_title_products")} | KAZI SuperApp Admin</title>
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
          <Package class="w-5 h-5" />
        </div>
        <span>{t("admin_prod_title")}</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 mt-1 font-medium">
        {t("admin_prod_subtitle")}
      </p>
    </div>

    <div class="flex items-center gap-2.5">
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

  <!-- 1. Top KPI Summary Cards -->
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
    <!-- Total Products -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_prod_total")}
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
          <Package class="w-5 h-5" />
        </div>
      </div>
    </Card>

    <!-- Active Products -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_prod_in_stock")}
          </p>
          <p class="text-2xl font-black text-emerald-600 mt-0.5">
            {formatNumber(availableCount)}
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

    <!-- Out of Stock / Inactive -->
    <Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
      <div class="flex items-center justify-between">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
          >
            {t("admin_prod_out_stock")}
          </p>
          <p class="text-2xl font-black text-rose-600 mt-0.5">
            {formatNumber(outOfStockCount)}
            <span class="text-xs font-medium text-slate-500"
              >{t("admin_unit_pcs")}</span
            >
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-rose-50 text-rose-600 flex items-center justify-center"
        >
          <AlertTriangle class="w-5 h-5" />
        </div>
      </div>
    </Card>

		<!-- Active Stores -->
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs bg-white p-4">
			<div class="flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">{t('admin_prod_active_stores')}</p>
					<p class="text-2xl font-black text-slate-900 mt-0.5">{formatNumber(uniqueStoresCount)} <span class="text-xs font-medium text-slate-500">{t('admin_unit_stores')}</span></p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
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
          placeholder={t("admin_prod_search_ph")}
          class="pl-10 h-10 bg-slate-50 border-slate-200 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
        />
      </div>

      <!-- Store Filter Dropdown -->
      <div class="w-full md:w-56">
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

      <!-- Category Filter Dropdown -->
      <div class="w-full md:w-48">
        <select
          bind:value={selectedCategory}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
        >
          <option value="ALL"
            >{t("admin_filter_all_cats", {
              count: formatNumber(categories.length),
            })}</option
          >
          {#each categories as cat}
            <option value={cat.id}>{field(cat, "name")}</option>
          {/each}
        </select>
      </div>

      <!-- Status Filter Dropdown -->
      <div class="w-full md:w-36">
        <select
          bind:value={selectedStatus}
          class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-700 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
        >
          <option value="ALL">{t("admin_filter_all_status")}</option>
          <option value="AVAILABLE">{t("admin_filter_only_active")}</option>
          <option value="UNAVAILABLE">{t("admin_filter_only_inactive")}</option>
        </select>
      </div>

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
    </CardContent>
  </Card>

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
              >{t("admin_col_price")}</Table.Head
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
                  <div class="font-bold text-slate-800 line-clamp-1">
                    {prod.merchant?.business_name ||
                      getStoreName(prod.merchant_id)}
                  </div>
                  <div class="text-[10px] text-slate-400 font-mono">
                    ID: {prod.merchant_id.substring(0, 8)}...
                  </div>
                </Table.Cell>

                <!-- 3. Category -->
                <Table.Cell class="text-xs">
                  <Badge
                    variant="outline"
                    class="text-[11px] font-semibold bg-slate-50 text-slate-700 border-slate-200"
                  >
                    {prod.category
                      ? field(prod.category, "name")
                      : i18n.locale === "bn"
                        ? "জেনারেল"
                        : "General"}
                  </Badge>
                </Table.Cell>

                <!-- 4. Selling Price (Paisa converted to Taka: price / 100) -->
                <Table.Cell class="text-xs">
                  <div class="font-black text-slate-900 text-sm">
                    {formatPrice(Math.round(prod.price / 100))}
                  </div>
                  {#if prod.compare_at_price && prod.compare_at_price > prod.price}
                    <div class="flex items-center gap-1 text-[10px]">
                      <span class="text-slate-400 line-through">
                        {formatPrice(Math.round(prod.compare_at_price / 100))}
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
                    {formatPrice(Math.round(prod.cost_price / 100))}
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

                <!-- 8. Actions (Edit & Delete) -->
                <Table.Cell class="text-right pr-4">
                  <div class="inline-flex items-center gap-1.5">
                    <!-- Edit Full Page Link -->
                    <a
                      href="/admin/catalog/products/{prod.id}/edit"
                      class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-semibold transition-colors shadow-2xs"
                      title={t("admin_edit")}
                    >
                      <Edit3 class="w-3.5 h-3.5 mr-1" />
                      <span>{t("admin_edit")}</span>
                    </a>

                    <!-- Delete Button -->
                    <button
                      type="button"
                      onclick={() => handleDeleteProduct(prod)}
                      disabled={deletingId === prod.id}
                      class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-rose-300 bg-white text-slate-500 hover:text-rose-600 h-8 w-8 transition-colors shadow-2xs cursor-pointer"
                      title={t("admin_delete")}
                    >
                      <Trash2
                        class="w-3.5 h-3.5 {deletingId === prod.id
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
</div>
