<script lang="ts">
  import PageSearchBar from "$lib/components/shared/PageSearchBar.svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { isFoodVertical } from "$lib/utils/food-vertical";
  import { userLocation } from "$lib/stores/location.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { mediaUrl } from "$lib/utils/media-url";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { i18n, formatMinorPrice, formatNumber } from "$lib/i18n/index.svelte.js";
  import SpiceLevelBadge from "$lib/components/shared/SpiceLevelBadge.svelte";
  import SearchField from "$lib/components/shared/search-field.svelte";
  import DynamicCatalogFilterButton, {
    type CatalogFilterItem,
  } from "$lib/components/shared/DynamicCatalogFilterButton.svelte";
  import SeoHead from "$lib/components/shared/SeoHead.svelte";
  import { toast } from "svelte-sonner";
  import {
    ArrowLeft,
    ChevronRight,
    Clock,
    MapPin,
    Plus,
    ShoppingBag,
    Star,
    Layers,
    PackageOpen,
    Sparkles,
  } from "lucide-svelte";

  interface CategoryNode {
    id: string;
    parent_id?: string | null;
    name: string;
    name_bn?: string;
    slug: string;
    icon_url?: string;
    cover_url?: string;
    description?: string;
    meta_title?: string;
    meta_description?: string;
    meta_keywords?: string[];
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
  let categoryVerticalSlug = $derived(
    vertical === "mart" || vertical === "grocery_mart" || vertical === "turbo_mart"
      ? "grocery"
      : vertical || "food",
  );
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
      ? "Turbo Mart"
      : vertical === "pharmacy"
        ? "Pharmacy"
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

  interface TreeCategoryNode extends CategoryNode {
    children?: TreeCategoryNode[];
  }

  function findPathInTree(
    nodes: TreeCategoryNode[],
    targetSlug: string,
  ): TreeCategoryNode[] | null {
    const low = targetSlug.toLowerCase();
    for (const n of nodes) {
      if ((n.slug || "").toLowerCase() === low || n.id === targetSlug) {
        return [n];
      }
      if (n.children && n.children.length > 0) {
        const sub = findPathInTree(n.children, targetSlug);
        if (sub) return [n, ...sub];
      }
    }
    return null;
  }

  async function loadCategory(targetSlug: string) {
    if (!targetSlug) return;
    loading = true;
    category = null;
    breadcrumb = [];
    subcategories = [];
    products = [];
    otherProducts = [];
    try {
      let primaryOk = false;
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
          primaryOk = true;
          category = res.data.category || null;
          breadcrumb = res.data.breadcrumb || [];
          subcategories = res.data.subcategories || [];
          products = res.data.products || [];
          otherProducts = res.data.other_products || [];
        }
      } catch {
        // Primary endpoint unavailable (e.g. backend not restarted); recover dynamically below
      }

      // Dynamic Category Tree Recovery: fetch the real product-categories tree (and cuisines as secondary)
      // so the real name (e.g. "Burgers & Fast Food"), full breadcrumb, and circular subcategories ALWAYS appear.
      if (!primaryOk || breadcrumb.length === 0) {
        try {
          const bType = vertical === "mart" ? "GROCERY_MART" : vertical === "pharmacy" ? "pharmacy" : "food";
          const vParam = vertical === "mart" ? "mart" : "food";
          const [prodTreeRes, cuisineTreeRes] = await Promise.all([
            api.get<TreeCategoryNode[]>(`/restaurants/product-categories?business_type=${bType}&tree=1`).catch(() => null),
            api.get<TreeCategoryNode[]>(`/restaurants/cuisines?vertical=${vParam}`).catch(() => null),
          ]);
          const path =
            (prodTreeRes?.success && Array.isArray(prodTreeRes.data) ? findPathInTree(prodTreeRes.data, targetSlug) : null) ||
            (cuisineTreeRes?.success && Array.isArray(cuisineTreeRes.data) ? findPathInTree(cuisineTreeRes.data, targetSlug) : null);
          if (path && path.length > 0) {
            const curr = path[path.length - 1];
            category = {
              id: curr.id,
              parent_id: curr.parent_id,
              name: curr.name,
              name_bn: curr.name_bn,
              slug: curr.slug,
              icon_url: curr.icon_url,
              children_count: curr.children?.length ?? curr.children_count ?? 0,
            };
            breadcrumb = path.map((n) => ({
              id: n.id,
              parent_id: n.parent_id,
              name: n.name,
              name_bn: n.name_bn,
              slug: n.slug,
              icon_url: n.icon_url,
              children_count: n.children?.length ?? n.children_count ?? 0,
            }));
            if (subcategories.length === 0 && curr.children && curr.children.length > 0) {
              subcategories = curr.children.map((ch) => ({
                id: ch.id,
                parent_id: ch.parent_id,
                name: ch.name,
                name_bn: ch.name_bn,
                slug: ch.slug,
                icon_url: ch.icon_url,
                children_count: ch.children?.length ?? ch.children_count ?? 0,
              }));
            }
          }
        } catch {
          // ignore tree fallback error
        }
      }

      // Ensure breadcrumb always shows the current category pill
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

      // Dynamic Other Products Feed: ALWAYS populate otherProducts via /home/products?scope=collection
      // when empty so the page is NEVER blank even if this category has 0 products.
      if (otherProducts.length === 0) {
        try {
          const homeRes = await api.get<
            Array<{
              id: string;
              merchant_id: string;
              merchant_name?: string;
              merchant_slug?: string;
              name: string;
              name_bn?: string;
              price: number;
              currency?: string;
              image_urls?: string[];
              rating_avg?: number;
              distance_km?: number | null;
            }>
          >(
            `/home/products?scope=collection&mode=popular&lat=${userLocation.lat}&lng=${userLocation.lng}&limit=24`,
          );
          const existingIds = new Set(products.map((p) => p.id));
          if (homeRes.success && Array.isArray(homeRes.data) && homeRes.data.length > 0) {
            otherProducts = homeRes.data
              .filter((p) => !existingIds.has(p.id))
              .map((p) => ({
                id: p.id,
                merchant_id: p.merchant_id,
                merchant_name: p.merchant_name || "KAZI Store",
                merchant_slug: p.merchant_slug || p.merchant_id,
                name: p.name,
                name_bn: p.name_bn,
                price: p.price,
                currency: p.currency || "BDT",
                image_url: p.image_urls?.[0] || "",
                rating_avg: p.rating_avg || 4.5,
                prep_time_avg: 25,
                distance_km: typeof p.distance_km === "number" ? p.distance_km : 1.5,
                offers_delivery: true,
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
      const sortTags = activeFilterItems
        .filter((f) => f.filter_type === "sort")
        .map((f) => f.tag_value.toLowerCase());
      if (sortTags.some((s) => s.includes("rating") || s.includes("top"))) {
        out.sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0));
      } else if (sortTags.some((s) => s.includes("price_asc") || s.includes("low"))) {
        out.sort((a, b) => a.price - b.price);
      } else if (sortTags.some((s) => s.includes("price_desc") || s.includes("high"))) {
        out.sort((a, b) => b.price - a.price);
      } else if (sortTags.some((s) => s.includes("fast") || s.includes("delivery"))) {
        out.sort((a, b) => (a.prep_time_avg || 99) - (b.prep_time_avg || 99));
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
    const ok = cart.addItem(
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
      [],
      [],
      undefined,
      undefined,
      undefined,
      isFoodVertical((p as any).business_type || (p as any).vertical),
    );
    if (ok) {
      toast.success(
        `${labelOf(p)} added to cart`,
      );
    }
  }
</script>

<SeoHead
  seoEntity="category"
  seoSlug={slug}
  title={category?.meta_title || ""}
  fallbackTitle={`${labelOf(category) || slug} | KAZI`}
  description={category?.meta_description || category?.description || ""}
  fallbackDescription={`Shop ${labelOf(category) || slug} from top verified stores near you with fast delivery on KAZI.`}
  keywords={category?.meta_keywords}
  fallbackKeywords={[labelOf(category) || slug, categoryVerticalSlug, "KAZI delivery"]}
  image={category?.cover_url || category?.icon_url || products[0]?.image_url || ""}
/>

<PageSearchBar />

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
          {formatNumber(visibleProducts.length)} {"products available"}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="w-full sm:w-72 md:w-80">
          <SearchField
            bind:value={searchQuery}
            placeholder={"Search products or restaurants..."}
            onclear={() => (searchQuery = "")}
          />
        </div>

        <select
          bind:value={sortBy}
          class="h-10 px-3 rounded-xl text-xs font-bold bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200"
        >
          <option value="recommended">{"Recommended"}</option>
          <option value="price_asc">{"Price: Low to High"}</option>
          <option value="price_desc">{"Price: High to Low"}</option>
          <option value="rating">{"Highest Rated"}</option>
        </select>

        <DynamicCatalogFilterButton
          vertical={categoryVerticalSlug}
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
      <!-- Slim 1-line empty notice strip (never leaves a big empty gap) -->
      <div class="rounded-xl bg-white/80 dark:bg-[#091d16] border border-slate-200/80 dark:border-emerald-500/20 px-4 py-2.5 flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2.5 min-w-0">
          <PackageOpen class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
          <p class="text-xs sm:text-sm font-semibold text-slate-700 dark:text-slate-200">
            {#if hasActiveSearchOrFilter}
              {"No products match your current filter in this category."}
            {:else}
              {`No products in "${labelOf(category) || slug}" yet — explore our other popular products below.`}
            {/if}
          </p>
        </div>

        {#if hasActiveSearchOrFilter}
          <button
            type="button"
            onclick={() => {
              searchQuery = "";
              activeFilterSlugs = [];
              activeFilterItems = [];
            }}
            class="h-7 px-3 rounded-lg bg-[#00EB79] text-[#04110D] text-[11px] font-black cursor-pointer shrink-0"
          >
            {"Reset"}
          </button>
        {/if}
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
                  {"Collection Only"}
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
                    <strong class="font-extrabold">{"Allergen Note:"}</strong>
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
                  <span>{"Add"}</span>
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
              {"More Products to Explore"}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {"Discover more popular items across other categories"}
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
                    <span>{"Add"}</span>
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
