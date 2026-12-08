<script lang="ts">
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { mediaUrl } from "$lib/utils/media-url";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { i18n, formatMinorPrice, formatNumber } from "$lib/i18n/index.svelte.js";
  import SpiceLevelBadge from "$lib/components/shared/SpiceLevelBadge.svelte";
  import DynamicCatalogFilterButton, {
    type CatalogFilterItem,
  } from "../../food/_components/DynamicCatalogFilterButton.svelte";
  import { toast } from "svelte-sonner";
  import {
    ArrowLeft,
    ChevronRight,
    Clock,
    MapPin,
    Plus,
    Search,
    ShoppingBag,
    Star,
    Layers,
    PackageOpen,
    Sparkles,
    X,
  } from "lucide-svelte";

  interface CategoryNode {
    id: string;
    parent_id?: string | null;
    name: string;
    name_bn?: string;
    slug: string;
    icon_url?: string;
    children_count?: number;
  }

  interface CategoryProduct {
    id: string;
    merchant_id: string;
    merchant_name: string;
    merchant_slug: string;
    name: string;
    name_bn?: string;
    description?: string;
    spice_level?: string;
    allergens?: string[];
    unit?: string;
    price: number; // minor units
    compare_at_price?: number | null;
    currency: string;
    image_url?: string;
    rating_avg: number;
    prep_time_avg: number;
    distance_km: number;
    offers_delivery: boolean;
  }

  let slug = $derived(page.params.slug || "");
  let vertical = $derived(page.url.searchParams.get("vertical") || "food");
  let isBn = $derived(i18n.isBangla);

  let backHref = $derived(
    vertical === "mart"
      ? "/turbo-mart"
      : vertical === "pharmacy"
        ? "/pharmacy"
        : "/food",
  );
  let backLabel = $derived(
    vertical === "mart"
      ? isBn
        ? "টার্বো মার্ট"
        : "Turbo Mart"
      : vertical === "pharmacy"
        ? isBn
          ? "ফার্মেসি"
          : "Pharmacy"
        : isBn
          ? "ফুড"
          : "Food",
  );

  let loading = $state(true);
  let category = $state<CategoryNode | null>(null);
  let breadcrumb = $state<CategoryNode[]>([]);
  let subcategories = $state<CategoryNode[]>([]);
  let products = $state<CategoryProduct[]>([]);
  let otherProducts = $state<CategoryProduct[]>([]);

  let searchQuery = $state("");
  let sortBy = $state<"recommended" | "price_asc" | "price_desc" | "rating">("recommended");
  let activeFilterSlugs = $state<string[]>([]);
  let activeFilterItems = $state<CatalogFilterItem[]>([]);

  function labelOf(node?: { name?: string; name_bn?: string } | null): string {
    if (!node) return "";
    return isBn && node.name_bn ? node.name_bn : node.name || "";
  }

  let lastLoadedKey = "";

  async function loadCategory(targetSlug: string) {
    if (!targetSlug) return;
    loading = true;
    category = null;
    breadcrumb = [];
    subcategories = [];
    products = [];
    otherProducts = [];
    try {
      try {
        const res = await api.get<{
          category: CategoryNode;
          breadcrumb: CategoryNode[];
          subcategories: CategoryNode[];
          products: CategoryProduct[];
          other_products: CategoryProduct[];
        }>(
          `/catalog/category/${encodeURIComponent(targetSlug)}?lat=${userLocation.lat}&lng=${userLocation.lng}`,
        );
        if (res.success && res.data) {
          category = res.data.category || null;
          breadcrumb = res.data.breadcrumb || [];
          subcategories = res.data.subcategories || [];
          products = res.data.products || [];
          otherProducts = res.data.other_products || [];
        }
      } catch {
        // Primary endpoint failed (e.g. backend restarting); fall through to dynamic fallback
      }

      // Ensure breadcrumb always shows the current category pill even on fallback
      if (breadcrumb.length === 0) {
        const pretty = targetSlug
          .split(/[-_]+/)
          .filter(Boolean)
          .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
          .join(" ");
        const fallbackNode: CategoryNode = category || {
          id: targetSlug,
          name: pretty || targetSlug,
          slug: targetSlug,
        };
        category = fallbackNode;
        breadcrumb = [fallbackNode];
      }

      // Safety net: if backend returned 0 other_products (e.g. legacy backend or transient error),
      // dynamically fetch popular platform products so the page NEVER renders blank.
      if (otherProducts.length === 0) {
        try {
          const fb = await api.get<{
            products?: Array<{
              id: string;
              merchant_id: string;
              merchant_name?: string;
              merchant_slug?: string;
              name: string;
              name_bn?: string;
              description?: string;
              spice_level?: string;
              allergens?: string[];
              unit?: string;
              price: number;
              compare_at_price?: number | null;
              currency?: string;
              image_url?: string;
              image_urls?: string[];
              rating_avg?: number;
              prep_time_avg?: number;
              distance_km?: number;
              offers_delivery?: boolean;
            }>;
          }>(`/search?q=&type=products&limit=20&lat=${userLocation.lat}&lng=${userLocation.lng}`);
          const existingIds = new Set(products.map((p) => p.id));
          if (fb.success && fb.data?.products && fb.data.products.length > 0) {
            otherProducts = fb.data.products
              .filter((p) => !existingIds.has(p.id))
              .map((p) => ({
                id: p.id,
                merchant_id: p.merchant_id,
                merchant_name: p.merchant_name || "KAZI Store",
                merchant_slug: p.merchant_slug || p.merchant_id,
                name: p.name,
                name_bn: p.name_bn,
                description: p.description,
                spice_level: p.spice_level,
                allergens: p.allergens,
                unit: p.unit,
                price: p.price,
                compare_at_price: p.compare_at_price,
                currency: p.currency || "BDT",
                image_url: p.image_url || p.image_urls?.[0] || "",
                rating_avg: p.rating_avg || 4.5,
                prep_time_avg: p.prep_time_avg || 25,
                distance_km: p.distance_km || 1.5,
                offers_delivery: p.offers_delivery ?? true,
              }));
          }
        } catch {
          // ignore fallback error
        }
      }
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    const key = `${slug}_${userLocation.lat.toFixed(2)}_${userLocation.lng.toFixed(2)}`;
    if (slug && key !== lastLoadedKey) {
      lastLoadedKey = key;
      loadCategory(slug);
    }
  });

  function goToCategory(targetSlug: string) {
    goto(`/category/${encodeURIComponent(targetSlug)}?vertical=${encodeURIComponent(vertical)}`);
  }

  function applyFiltersAndSort(list: CategoryProduct[]): CategoryProduct[] {
    let out = [...list];
    const q = searchQuery.trim().toLowerCase();
    if (q) {
      out = out.filter(
        (p) =>
          p.name.toLowerCase().includes(q) ||
          (p.name_bn && p.name_bn.toLowerCase().includes(q)) ||
          p.merchant_name.toLowerCase().includes(q) ||
          (p.description && p.description.toLowerCase().includes(q)),
      );
    }
    if (activeFilterItems.length > 0) {
      const tags = activeFilterItems
        .filter((f) => f.filter_type === "dietary" || f.filter_type === "attribute")
        .map((f) => f.tag_value.toLowerCase());
      if (tags.length > 0) {
        out = out.filter((p) => {
          const hay = `${p.name} ${p.description || ""} ${p.merchant_name}`.toLowerCase();
          return tags.some((tg) => hay.includes(tg.replace(/_/g, " ")) || hay.includes(tg));
        });
      }
      const sortTags = activeFilterItems.filter((f) => f.filter_type === "sort").map((f) => f.tag_value);
      if (sortTags.includes("rating")) {
        out.sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0));
      }
    }
    if (sortBy === "price_asc") {
      out.sort((a, b) => a.price - b.price);
    } else if (sortBy === "price_desc") {
      out.sort((a, b) => b.price - a.price);
    } else if (sortBy === "rating") {
      out.sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0));
    }
    return out;
  }

  let hasActiveSearchOrFilter = $derived(
    searchQuery.trim().length > 0 || activeFilterItems.length > 0,
  );
  let visibleProducts = $derived(applyFiltersAndSort(products));
  // Keep "More Products to Explore" always visible dynamically; if search/filter narrows it to 0, still show otherProducts sorted
  let visibleOtherProducts = $derived.by(() => {
    const filtered = applyFiltersAndSort(otherProducts);
    if (filtered.length > 0) return filtered;
    return [...otherProducts];
  });

  function addToCart(p: CategoryProduct) {
    cart.addItem(
      p.merchant_id,
      p.merchant_name,
      {
        id: p.id,
        name: labelOf(p),
        price: Math.round(p.price) / 100,
        image: p.image_url ? mediaUrl(p.image_url) : PLACEHOLDER_IMG,
        currency: p.currency || "BDT",
      },
      1,
    );
    toast.success(
      isBn
        ? `${labelOf(p)} কার্টে যোগ হয়েছে`
        : `${labelOf(p)} added to cart`,
    );
  }
</script>

<svelte:head>
  <title>{labelOf(category) || slug} | KAZI</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] pb-28">
  <!-- 1. Hero-Free Compact Sticky Breadcrumb Trail Bar (Level 1 -> Level 2 -> Level 3) -->
  <div class="sticky top-14 sm:top-16 z-30 bg-white/95 dark:bg-[#071913]/95 backdrop-blur-md border-b border-slate-200/80 dark:border-white/10">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-2.5 space-y-2.5">
      <!-- Top Row: Back + Stacked Category Trail Pills + Cart -->
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar min-w-0">
          <a
            href={backHref}
            class="inline-flex items-center gap-1.5 h-8 px-2.5 rounded-full bg-slate-100 dark:bg-white/10 hover:bg-slate-200 dark:hover:bg-white/15 text-slate-700 dark:text-white text-xs font-bold shrink-0 transition-colors"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{backLabel}</span>
          </a>

          {#each breadcrumb as crumb, idx (crumb.id)}
            {@const isLast = idx === breadcrumb.length - 1}
            <ChevronRight class="w-3.5 h-3.5 text-slate-400 shrink-0" />
            {#if isLast}
              <span
                class="inline-flex items-center gap-1.5 h-8 px-3 rounded-full bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black shrink-0"
              >
                {#if crumb.icon_url}
                  <img
                    src={mediaUrl(crumb.icon_url)}
                    alt={labelOf(crumb)}
                    class="w-4 h-4 rounded-full object-cover"
                  />
                {/if}
                <span>{labelOf(crumb)}</span>
              </span>
            {:else}
              <button
                type="button"
                onclick={() => goToCategory(crumb.slug)}
                class="inline-flex items-center gap-1.5 h-8 px-3 rounded-full bg-emerald-500/10 hover:bg-emerald-500/20 border border-emerald-500/25 text-emerald-800 dark:text-emerald-300 text-xs font-bold shrink-0 cursor-pointer transition-colors"
              >
                {#if crumb.icon_url}
                  <img
                    src={mediaUrl(crumb.icon_url)}
                    alt={labelOf(crumb)}
                    class="w-4 h-4 rounded-full object-cover"
                  />
                {/if}
                <span>{labelOf(crumb)}</span>
              </button>
            {/if}
          {/each}
        </div>

        {#if cart.totalCount > 0}
          <a
            href="/cart"
            class="inline-flex items-center gap-1.5 h-8 px-3 rounded-full bg-[#00EB79] text-[#04110D] text-xs font-black shrink-0 shadow-xs"
          >
            <ShoppingBag class="w-3.5 h-3.5" />
            <span>{formatNumber(cart.totalCount)}</span>
          </a>
        {/if}
      </div>

      <!-- 2. Sub-Categories Circular Image Row (Shown ONLY if current category has child categories) -->
      {#if !loading && subcategories.length > 0}
        <div class="flex items-start gap-3 sm:gap-4 overflow-x-auto no-scrollbar pt-1 pb-1">
          {#each subcategories as sub (sub.id)}
            <button
              type="button"
              onclick={() => goToCategory(sub.slug)}
              class="group flex flex-col items-center gap-1.5 w-20 shrink-0 cursor-pointer text-center"
            >
              <div class="relative w-14 h-14 sm:w-16 sm:h-16 rounded-full p-0.5 bg-gradient-to-tr from-emerald-500/50 to-teal-400/50 group-hover:from-[#00EB79] group-hover:to-emerald-400 transition-all shadow-xs">
                <div class="w-full h-full rounded-full overflow-hidden bg-slate-100 dark:bg-[#0B2A20] flex items-center justify-center">
                  {#if sub.icon_url}
                    <img
                      src={mediaUrl(sub.icon_url)}
                      alt={labelOf(sub)}
                      class="w-full h-full object-cover group-hover:scale-105 transition-transform"
                    />
                  {:else}
                    <Layers class="w-5 h-5 text-emerald-500" />
                  {/if}
                </div>
                {#if (sub.children_count || 0) > 0}
                  <span class="absolute -bottom-0.5 -right-0.5 px-1.5 py-0.5 rounded-full bg-emerald-500 text-[#04110D] text-[9px] font-black shadow-xs">
                    +{sub.children_count}
                  </span>
                {/if}
              </div>
              <span class="text-[11px] font-bold text-slate-700 dark:text-slate-200 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79] line-clamp-2 leading-tight">
                {labelOf(sub)}
              </span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>

  <!-- Main Content -->
  <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-5 space-y-8">
    <!-- Toolbar: Count + Search + Sort + Dynamic Filter -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div>
        <h1 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight">
          {labelOf(category) || slug}
        </h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          {formatNumber(visibleProducts.length)} {isBn ? "টি প্রোডাক্ট পাওয়া গেছে" : "products available"}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="relative flex-1 sm:w-56">
          <Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            type="text"
            bind:value={searchQuery}
            placeholder={isBn ? "এই ক্যাটাগরিতে খুঁজুন..." : "Search in category..."}
            class="w-full h-9 pl-8 pr-7 rounded-xl text-xs bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
          />
          {#if searchQuery}
            <button
              type="button"
              onclick={() => (searchQuery = "")}
              class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
              aria-label="Clear search"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>

        <select
          bind:value={sortBy}
          class="h-9 px-3 rounded-xl text-xs font-bold bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200"
        >
          <option value="recommended">{isBn ? "প্রস্তাবিত" : "Recommended"}</option>
          <option value="price_asc">{isBn ? "দাম: কম থেকে বেশি" : "Price: Low to High"}</option>
          <option value="price_desc">{isBn ? "দাম: বেশি থেকে কম" : "Price: High to Low"}</option>
          <option value="rating">{isBn ? "সর্বোচ্চ রেটিং" : "Highest Rated"}</option>
        </select>

        <DynamicCatalogFilterButton
          bind:selectedSlugs={activeFilterSlugs}
          onchange={(_slugs, items) => {
            activeFilterItems = items;
          }}
        />
      </div>
    </div>

    <!-- 3. Primary Category Products Grid -->
    {#if loading}
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        {#each [1, 2, 3, 4, 5, 6, 7, 8] as _}
          <div class="h-64 rounded-2xl bg-slate-200/70 dark:bg-white/5 animate-pulse"></div>
        {/each}
      </div>
    {:else if visibleProducts.length === 0}
      <div class="rounded-2xl bg-white dark:bg-[#091d16] border border-dashed border-slate-300 dark:border-emerald-500/30 px-6 py-7 flex flex-col sm:flex-row items-center justify-between gap-4">
        <div class="flex items-center gap-4 text-center sm:text-left">
          <div class="w-12 h-12 rounded-2xl bg-emerald-500/10 border border-emerald-500/20 flex items-center justify-center shrink-0">
            <PackageOpen class="w-6 h-6 text-emerald-600 dark:text-[#00EB79]" />
          </div>
          <div class="space-y-1">
            <p class="text-sm sm:text-base font-black text-slate-900 dark:text-white">
              {#if hasActiveSearchOrFilter}
                {isBn
                  ? "আপনার ফিল্টার অনুযায়ী এই ক্যাটাগরিতে কোনো প্রোডাক্ট পাওয়া যায়নি"
                  : "No matching products found with current filters"}
              {:else}
                {isBn
                  ? `"${labelOf(category) || slug}" ক্যাটাগরিতে এখনো কোনো প্রোডাক্ট যুক্ত হয়নি`
                  : `No products added to "${labelOf(category) || slug}" yet`}
              {/if}
            </p>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {isBn
                ? "কোনো সমস্যা নেই — নিচে আমাদের অন্যান্য জনপ্রিয় প্রোডাক্টগুলো দেখতে ও অর্ডার করতে পারেন।"
                : "No worries — explore and order from our other popular products right below."}
            </p>
          </div>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          {#if hasActiveSearchOrFilter}
            <button
              type="button"
              onclick={() => {
                searchQuery = "";
                activeFilterSlugs = [];
                activeFilterItems = [];
              }}
              class="h-9 px-4 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer"
            >
              {isBn ? "ফিল্টার রিসেট করুন" : "Reset Filters"}
            </button>
          {/if}
          <a
            href={backHref}
            class="h-9 px-4 rounded-xl bg-slate-100 dark:bg-white/10 hover:bg-slate-200 dark:hover:bg-white/15 text-slate-800 dark:text-white text-xs font-bold inline-flex items-center gap-1.5 transition-colors"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{isBn ? `${backLabel}-এ ফিরুন` : `Back to ${backLabel}`}</span>
          </a>
        </div>
      </div>
    {:else}
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        {#each visibleProducts as p (p.id)}
          {@const eta = getDeliveryEstimate({ distanceKm: p.distance_km, prepTimeMin: p.prep_time_avg || 25 })}
          <div class="rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md hover:border-emerald-500/40 transition-all flex flex-col">
            <a href="/restaurants/{p.merchant_slug || p.merchant_id}" class="relative h-40 bg-slate-100 dark:bg-slate-800 block overflow-hidden">
              <img
                src={p.image_url ? mediaUrl(p.image_url) : PLACEHOLDER_IMG}
                alt={labelOf(p)}
                class="w-full h-full object-cover hover:scale-105 transition-transform duration-300"
              />
              {#if p.spice_level}
                <div class="absolute top-2 right-2">
                  <SpiceLevelBadge level={p.spice_level} compact />
                </div>
              {/if}
              {#if p.offers_delivery === false}
                <span class="absolute bottom-2 left-2 px-2 py-0.5 rounded-md bg-amber-500 text-slate-950 text-[10px] font-black">
                  {isBn ? "শুধু কালেকশন" : "Collection Only"}
                </span>
              {/if}
            </a>

            <div class="p-3.5 flex-1 flex flex-col justify-between gap-2.5">
              <div class="space-y-1.5">
                <a href="/restaurants/{p.merchant_slug || p.merchant_id}" class="text-[11px] font-bold text-emerald-600 dark:text-[#00EB79] hover:underline truncate block">
                  {p.merchant_name}
                </a>
                <h3 class="text-sm font-black text-slate-900 dark:text-white leading-snug line-clamp-1">
                  {labelOf(p)}
                </h3>
                {#if p.description}
                  <p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2 leading-relaxed">
                    {p.description}
                  </p>
                {/if}
                {#if p.allergens && p.allergens.length > 0}
                  <p class="text-[10px] text-amber-700 dark:text-amber-300">
                    <strong class="font-extrabold">{isBn ? "অ্যালার্জেন নোট:" : "Allergen Note:"}</strong>
                    {p.allergens.join(", ")}
                  </p>
                {/if}

                <!-- ETA FIRST, Distance SECOND -->
                <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
                  <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold">
                    <Clock class="w-2.5 h-2.5" /> {eta.etaShortText}
                  </span>
                  <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/50 text-cyan-700 dark:text-cyan-300 text-[10px] font-bold">
                    <MapPin class="w-2.5 h-2.5" /> {eta.distanceText}
                  </span>
                  <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-300 text-[10px] font-bold">
                    <Star class="w-2.5 h-2.5 fill-amber-400" /> {Number(p.rating_avg || 4.5).toFixed(1)}
                  </span>
                </div>
              </div>

              <div class="pt-2 border-t border-slate-100 dark:border-white/10 flex items-center justify-between gap-2">
                <div>
                  <span class="text-sm font-black text-slate-900 dark:text-white">
                    {formatMinorPrice(p.price, p.currency)}
                  </span>
                  {#if p.compare_at_price && p.compare_at_price > p.price}
                    <span class="ml-1 text-[11px] text-slate-400 line-through">
                      {formatMinorPrice(p.compare_at_price, p.currency)}
                    </span>
                  {/if}
                </div>
                <button
                  type="button"
                  onclick={() => addToCart(p)}
                  class="h-8 px-3 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black inline-flex items-center gap-1 cursor-pointer transition-colors"
                >
                  <Plus class="w-3.5 h-3.5" />
                  <span>{isBn ? "কার্ট" : "Add"}</span>
                </button>
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}

    <!-- 4. Other Products Continuation Section (After Selected Category Products Finish) -->
    {#if !loading && visibleOtherProducts.length > 0}
      <section class="pt-6 border-t border-slate-200 dark:border-white/10 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
              <Sparkles class="w-4 h-4 text-emerald-500" />
              {isBn ? "অন্যান্য জনপ্রিয় প্রোডাক্ট দেখুন" : "More Products to Explore"}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {isBn ? "অন্যান্য ক্যাটাগরি থেকে আরও পছন্দের আইটেম" : "Discover more popular items across other categories"}
            </p>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
          {#each visibleOtherProducts as p (p.id)}
            {@const eta = getDeliveryEstimate({ distanceKm: p.distance_km, prepTimeMin: p.prep_time_avg || 25 })}
            <div class="rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md hover:border-emerald-500/40 transition-all flex flex-col">
              <a href="/restaurants/{p.merchant_slug || p.merchant_id}" class="relative h-36 bg-slate-100 dark:bg-slate-800 block overflow-hidden">
                <img
                  src={p.image_url ? mediaUrl(p.image_url) : PLACEHOLDER_IMG}
                  alt={labelOf(p)}
                  class="w-full h-full object-cover hover:scale-105 transition-transform duration-300"
                />
                {#if p.spice_level}
                  <div class="absolute top-2 right-2">
                    <SpiceLevelBadge level={p.spice_level} compact />
                  </div>
                {/if}
              </a>
              <div class="p-3.5 flex-1 flex flex-col justify-between gap-2">
                <div class="space-y-1">
                  <a href="/restaurants/{p.merchant_slug || p.merchant_id}" class="text-[11px] font-bold text-emerald-600 dark:text-[#00EB79] hover:underline truncate block">
                    {p.merchant_name}
                  </a>
                  <h3 class="text-sm font-black text-slate-900 dark:text-white line-clamp-1">
                    {labelOf(p)}
                  </h3>
                  <div class="flex items-center gap-1.5">
                    <span class="inline-flex items-center gap-0.5 text-[10px] font-bold text-emerald-600 dark:text-emerald-300">
                      <Clock class="w-2.5 h-2.5" /> {eta.etaShortText}
                    </span>
                    <span class="text-slate-300">·</span>
                    <span class="inline-flex items-center gap-0.5 text-[10px] font-bold text-cyan-600 dark:text-cyan-300">
                      <MapPin class="w-2.5 h-2.5" /> {eta.distanceText}
                    </span>
                  </div>
                </div>
                <div class="pt-2 border-t border-slate-100 dark:border-white/10 flex items-center justify-between">
                  <span class="text-sm font-black text-slate-900 dark:text-white">
                    {formatMinorPrice(p.price, p.currency)}
                  </span>
                  <button
                    type="button"
                    onclick={() => addToCart(p)}
                    class="h-8 px-3 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black inline-flex items-center gap-1 cursor-pointer"
                  >
                    <Plus class="w-3.5 h-3.5" />
                    <span>{isBn ? "কার্ট" : "Add"}</span>
                  </button>
                </div>
              </div>
            </div>
          {/each}
        </div>
      </section>
    {/if}
  </main>
</div>
