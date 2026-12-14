<script lang="ts">
  import { sectionSize } from "$lib/utils/section-size.svelte";
  import ProductImage from "$lib/components/food/product-image.svelte";
  import { api } from "$lib/api";
  import { resolveAdHref } from "$lib/components/ads/ad-styles";
  import { observeViewability, trackAdClick } from "$lib/components/ads/ad-attribution";
  import { mediaUrl } from "$lib/utils/media-url";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { merchantBannerUrl, merchantLogoUrl } from "$lib/utils/brand-media";
  import { t, formatNumber, i18n } from "$lib/i18n/index.svelte.js";
  import { getDeliveryEstimate, DEFAULT_PREP_TIME_MIN } from "$lib/utils/delivery-eta";
  import { userLocation } from "$lib/stores/location.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import DynamicCatalogFilterButton, {
    type CatalogFilterItem,
  } from "../../../routes/food/_components/DynamicCatalogFilterButton.svelte";
  import {
    Store,
    MapPin,
    Clock,
    Star,
    ArrowRight,
    Heart,
    Megaphone,
    Truck,
  } from "lucide-svelte";

  interface SponsoredAd {
    id: string;
    merchant_id: string;
    merchant_name: string;
    merchant_slug: string;
    logo_url: string;
    banner_url: string;
    rating_avg: number;
    rating_count: number;
    name: string;
    type: string;
    bid_amount: number;
    headline?: string;
    body?: string;
    media_url?: string;
    cta_text?: string;
    cta_link?: string;
  }

  let {
    restaurants,
    loading,
    isMartMode,
    currentLocationName,
    favoriteStoreIds,
    onToggleFavorite,
    onResetFilters,
    loadError = "",
    sponsoredListings = [],
    linkBase = "/restaurants",
    onRetry,
  }: {
    restaurants: any[];
    loading: boolean;
    isMartMode: boolean;
    currentLocationName: string;
    favoriteStoreIds: Record<string, boolean>;
    onToggleFavorite: (id: string) => void;
    onResetFilters: () => void;
    /** Set when the restaurant list could not be loaded (server/network error). */
    loadError?: string;
    /** Sponsored search ads to inject into the grid */
    sponsoredListings?: SponsoredAd[];
    /** Route prefix for each card's link, e.g. "/turbo-mart" for store cards. */
    linkBase?: string;
    onRetry?: () => void;
  } = $props();

  // Nationwide / featured stores fallback when user's local area has 0 restaurants
  let fallbackStores = $state<any[]>([]);
  let fallbackLoading = $state(false);
  let lastFallbackKey = $state("");

  $effect(() => {
    const empty = !loading && !loadError && restaurants.length === 0;
    const c = country.current;
    const key = `${c.code}|${isMartMode ? "mart" : "food"}|${c.default_lat}|${c.default_lng}`;
    if (!empty) return;
    if (key === lastFallbackKey) return;
    lastFallbackKey = key;
    if (!c.default_lat && !c.default_lng) return;

    fallbackLoading = true;
    const params = new URLSearchParams({
      lat: String(c.default_lat),
      lng: String(c.default_lng),
      limit: "6",
    });
    if (isMartMode) params.set("business_type", "grocery_mart");
    api
      .get<any[]>(`/restaurants/nearby?${params.toString()}`)
      .then((res) => {
        if (res.success && Array.isArray(res.data)) {
          fallbackStores = res.data.slice(0, 6);
        } else {
          fallbackStores = [];
        }
      })
      .catch(() => {
        fallbackStores = [];
      })
      .finally(() => {
        fallbackLoading = false;
      });
  });

  let pages = $state(1);
  let activeFilterSlugs = $state<string[]>([]);
  let activeFilterItems = $state<CatalogFilterItem[]>([]);
  let filterOpenNow = $state(false);
  let filterFreeDelivery = $state(false);
  let filterTopRated = $state(false);
  let hasActiveGridFilters = $derived(
    activeFilterSlugs.length > 0 || filterOpenNow || filterFreeDelivery || filterTopRated
  );

  function resetLocalFilters() {
    activeFilterSlugs = [];
    activeFilterItems = [];
    filterOpenNow = false;
    filterFreeDelivery = false;
    filterTopRated = false;
  }

  let filteredGridRestaurants = $derived.by(() => {
    let list = [...restaurants];
    if (filterOpenNow) {
      list = list.filter((r) => r.is_open !== false && !r.is_paused);
    }
    if (filterFreeDelivery) {
      list = list.filter(
        (r) =>
          r.delivery_fee === 0 ||
          (r.free_delivery_radius != null && Number(r.free_delivery_radius) > 0)
      );
    }
    if (filterTopRated) {
      list = list.filter((r) => (Number(r.rating_avg) || 0) >= 4);
    }
    if (activeFilterItems.length > 0) {
      const dietaryTags = activeFilterItems
        .filter((f) => f.filter_type === "dietary" || f.filter_type === "attribute")
        .map((f) => f.tag_value.toLowerCase());
      if (dietaryTags.length > 0) {
        list = list.filter((r) => {
          const hay = [
            ...(r.dietary_tags || []),
            ...(r.tags || []),
            r.cuisine_type || "",
            r.description || "",
            r.business_name || "",
          ]
            .join(" ")
            .toLowerCase();
          return dietaryTags.some((tag) => hay.includes(tag.replace(/_/g, " ")) || hay.includes(tag));
        });
      }
      const sortSlugs = activeFilterItems
        .filter((f) => f.filter_type === "sort")
        .map((f) => f.tag_value);
      if (sortSlugs.includes("rating")) {
        list.sort((a, b) => (Number(b.rating_avg) || 0) - (Number(a.rating_avg) || 0));
      } else if (sortSlugs.includes("popular")) {
        list.sort((a, b) => (Number(b.rating_count) || 0) - (Number(a.rating_count) || 0));
      }
    }
    return list;
  });

  // Boost sponsored stores cleanly to top slots (0-indexed), working even when <3 organic results exist
  const SPONSORED_POSITIONS = [0, 3];

  // Track which sponsored ads have been impression-tracked (via IntersectionObserver ≥50% visibility)
  let trackedImpressions = new Set<string>();

  function trackSponsoredImpression(ad: SponsoredAd) {
    if (trackedImpressions.has(ad.id)) return;
    trackedImpressions.add(ad.id);
    api.post(`/ads/${ad.id}/event`, {
      event_type: 'impression',
      placement: 'sponsored_search',
      ad_set_id: (ad as { ad_set_id?: string }).ad_set_id,
      ad_id: (ad as { ad_id?: string }).ad_id
    }).catch(() => {});
  }

  function trackSponsoredClick(ad: SponsoredAd) {
    trackAdClick(ad as { id: string; ad_set_id?: string; ad_id?: string; merchant_id?: string }, 'sponsored_search');
  }

  // Build merged grid items: boost sponsored cards to top positions and deduplicate organic duplicates
  let mergedItems = $derived.by(() => {
    const source = filteredGridRestaurants;
    if (!sponsoredListings || sponsoredListings.length === 0) {
      return source.map(r => ({ type: 'restaurant' as const, data: r }));
    }
    const boostedMerchantIds = new Set(
      sponsoredListings.slice(0, SPONSORED_POSITIONS.length).map((a) => a.merchant_id).filter(Boolean)
    );
    const dedupedOrganic = source.filter((r) => !boostedMerchantIds.has(r.id));
    const items: Array<{ type: 'restaurant'; data: any } | { type: 'sponsored'; data: SponsoredAd }> = [];
    let sponsoredIdx = 0;
    let restaurantIdx = 0;
    let pos = 0;
    while (restaurantIdx < dedupedOrganic.length || sponsoredIdx < Math.min(sponsoredListings.length, SPONSORED_POSITIONS.length)) {
      if (SPONSORED_POSITIONS.includes(pos) && sponsoredIdx < sponsoredListings.length) {
        items.push({ type: 'sponsored', data: sponsoredListings[sponsoredIdx] });
        sponsoredIdx++;
      } else if (restaurantIdx < dedupedOrganic.length) {
        items.push({ type: 'restaurant', data: dedupedOrganic[restaurantIdx] });
        restaurantIdx++;
      } else if (sponsoredIdx < sponsoredListings.length) {
        items.push({ type: 'sponsored', data: sponsoredListings[sponsoredIdx] });
        sponsoredIdx++;
      }
      pos++;
    }
    return items;
  });
</script>

<!-- ========================================== -->
<!-- 7. RAPPI RESTAURANT CARDS GRID             -->
<!-- ========================================== -->
<section id="restaurants" class="space-y-4">
  <div
    class="flex flex-col sm:flex-row sm:items-center justify-between gap-1"
  >
    <div>
      <h2
        class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
      >
        <Store
          class="w-4 h-4 sm:w-5 sm:h-5 text-violet-600 dark:text-violet-400"
        />
        <span
          >{isMartMode
            ? t("top_marts_title")
            : t("featured_restaurants_title")}</span
        >
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
        {#if loading && restaurants.length === 0}
          {t("loading")}
        {:else}
          {currentLocationName} — {formatNumber(filteredGridRestaurants.length)}
          {isMartMode
            ? t("mart_and_grocery")
            : t("restaurants_and_outlets")}
        {/if}
      </p>
    </div>

    {#if !isMartMode}
      <DynamicCatalogFilterButton
        bind:selectedSlugs={activeFilterSlugs}
        onchange={(_slugs, items) => {
          activeFilterItems = items;
        }}
      />
    {/if}
  </div>

  <!-- Quick-Filter Chips -->
  <div class="flex flex-wrap items-center gap-2">
    <button
      type="button"
      onclick={() => (filterOpenNow = !filterOpenNow)}
      aria-pressed={filterOpenNow}
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterOpenNow
        ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
        : 'bg-white dark:bg-white/[0.04] border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
    >
      <Clock class="w-3.5 h-3.5" />
      <span>Open Now</span>
    </button>
    <button
      type="button"
      onclick={() => (filterFreeDelivery = !filterFreeDelivery)}
      aria-pressed={filterFreeDelivery}
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterFreeDelivery
        ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
        : 'bg-white dark:bg-white/[0.04] border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
    >
      <Truck class="w-3.5 h-3.5" />
      <span>Free Delivery</span>
    </button>
    <button
      type="button"
      onclick={() => (filterTopRated = !filterTopRated)}
      aria-pressed={filterTopRated}
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {filterTopRated
        ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
        : 'bg-white dark:bg-white/[0.04] border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300 hover:border-[#00EB79]/60'}"
    >
      <Star class="w-3.5 h-3.5 {filterTopRated ? 'fill-[#04110D]' : 'text-amber-500'}" />
      <span>4.0+ Rated</span>
    </button>
  </div>

  {#if loading && restaurants.length === 0}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      {#each [1, 2, 3] as _}
        <div
          class="h-72 rounded-3xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"
        ></div>
      {/each}
    </div>
  {:else if loadError}
    <div class="bg-rose-50 dark:bg-rose-950/40 rounded-3xl border border-rose-200 dark:border-rose-900 p-8 text-center space-y-3">
      <h3 class="font-bold text-rose-700 dark:text-rose-300">{loadError}</h3>
      {#if onRetry}
        <Button
          onclick={onRetry}
          class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold rounded-xl text-xs h-9 px-4 cursor-pointer"
        >
          {t('ui_retry')}
        </Button>
      {/if}
    </div>
  {:else if restaurants.length === 0}
    <div class="space-y-6">
      <div
        class="bg-white dark:bg-white/[0.04] backdrop-blur-xl rounded-3xl border border-slate-200 dark:border-white/[0.08] p-8 sm:p-10 text-center space-y-4 shadow-xs dark:shadow-none max-w-xl mx-auto"
      >
        <Store class="w-12 h-12 text-slate-400 dark:text-slate-600 mx-auto" />
        <h3 class="font-bold text-slate-700 dark:text-slate-300 text-base">
          {isMartMode ? t("no_marts_found") : t("no_restaurants_found")}
        </h3>
        <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
          {`No ${isMartMode ? "stores" : "restaurants"} found in ${currentLocationName || "this area"} yet, or none match your search/filter.`}
        </p>
        <div class="flex flex-wrap items-center justify-center gap-2 pt-1">
          <Button
            onclick={() => {
              resetLocalFilters();
              onResetFilters();
            }}
            variant="outline"
            class="rounded-xl text-xs font-bold border-slate-300 dark:border-white/20 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10"
          >
            {t("reset_all_filters")}
          </Button>
          <Button
            onclick={() => {
              const c = country.current;
              userLocation.setLocation(c.name, c.default_lat, c.default_lng, c.name);
            }}
            class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold shadow-md shadow-[#00EB79]/20"
          >
            <MapPin class="w-3.5 h-3.5 mr-1.5" />
            Use {country.current.name} default
          </Button>
        </div>
      </div>

      {#if fallbackLoading || fallbackStores.length > 0}
        <div class="space-y-3">
          <div class="flex items-center justify-between gap-2 px-1">
            <h4 class="text-sm sm:text-base font-black text-slate-900 dark:text-white">
              Popular across {country.current.name}
            </h4>
            <button
              type="button"
              onclick={() => {
                const c = country.current;
                userLocation.setLocation(c.name, c.default_lat, c.default_lng, c.name);
              }}
              class="text-xs font-bold text-[#00EB79] hover:underline cursor-pointer"
            >
              Browse hub →
            </button>
          </div>
          {#if fallbackLoading}
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {#each [1, 2, 3] as _}
                <div class="h-48 rounded-2xl bg-slate-200/70 dark:bg-white/[0.04] animate-pulse"></div>
              {/each}
            </div>
          {:else}
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {#each fallbackStores as store (store.id)}
                <a
                  href="{linkBase}/{store.id}"
                  class="group rounded-2xl border border-slate-200 dark:border-white/10 bg-white dark:bg-white/[0.04] overflow-hidden hover:border-[#00EB79]/50 transition-all shadow-2xs flex flex-col"
                >
                  <div class="relative h-32 bg-slate-100 dark:bg-slate-900 overflow-hidden">
                    <ProductImage
                      src={merchantBannerUrl(store) || PLACEHOLDER_IMG}
                      alt={store.business_name}
                      class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                    />
                  </div>
                  <div class="p-3.5 flex items-center justify-between gap-2">
                    <div class="min-w-0">
                      <p class="text-sm font-black text-slate-900 dark:text-white truncate">{store.business_name}</p>
                      <p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                        {store.address || country.current.name}
                      </p>
                    </div>
                    {#if store.rating_avg}
                      <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-950/40 text-amber-700 dark:text-amber-300 text-[11px] font-bold shrink-0">
                        <Star class="w-3 h-3 fill-amber-500 text-amber-500" />
                        {Number(store.rating_avg).toFixed(1)}
                      </span>
                    {/if}
                  </div>
                </a>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    </div>
  {:else if filteredGridRestaurants.length === 0 && hasActiveGridFilters}
    <div
      class="bg-white dark:bg-white/[0.04] backdrop-blur-xl rounded-3xl border border-dashed border-slate-200 dark:border-white/[0.08] p-8 text-center space-y-3 max-w-xl mx-auto"
    >
      <Store class="w-10 h-10 text-slate-400 dark:text-slate-600 mx-auto" />
      <h3 class="font-bold text-slate-700 dark:text-slate-300 text-sm">
        No {isMartMode ? "stores" : "restaurants"} match your selected filters.
      </h3>
      <Button
        onclick={resetLocalFilters}
        class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold cursor-pointer"
      >
        {t("reset_all_filters")}
      </Button>
    </div>
  {:else}
    {#if (restaurants[0]?.distance_km ?? 0) > 30}
      <div
        class="p-3.5 sm:p-4 rounded-2xl bg-amber-500/10 backdrop-blur-sm border border-amber-500/20 flex items-start gap-3"
      >
        <MapPin
          class="w-5 h-5 text-rose-500 dark:text-rose-400 shrink-0 mt-0.5"
        />
        <div class="text-xs leading-relaxed space-y-0.5">
          <p class="font-bold text-slate-900 dark:text-white">
            Current live location: <span
              class="text-rose-600 dark:text-rose-400"
              >{userLocation.address || currentLocationName}</span
            >
          </p>
          <p class="text-slate-600 dark:text-slate-400">
            Local merchant onboarding is still underway in {currentLocationName}.
            You can still explore and preview all restaurants and menus across the platform.
          </p>
        </div>
      </div>
    {/if}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      {#each mergedItems.slice(0, pages * sectionSize()) as item}
        {#if item.type === 'sponsored'}
          {@const ad = item.data}
          <!-- Sponsored Search Ad Card -->
          <div use:observeViewability={() => trackSponsoredImpression(ad)} class="h-full">
          <Card
            class="h-full rounded-3xl border border-amber-300/40 dark:border-amber-500/20 shadow-xs hover:shadow-lg dark:shadow-none dark:hover:shadow-[0_0_30px_rgba(245,158,11,0.1)] transition-all overflow-hidden flex flex-col justify-between group bg-amber-50/30 dark:bg-amber-950/10 dark:backdrop-blur-xl hover:border-amber-400/60"
          >
            <div>
              <a
                href={resolveAdHref(ad)}
                class="block relative h-44 w-full bg-white/[0.02] overflow-hidden cursor-pointer group/img"
                onclick={() => trackSponsoredClick(ad)}
              >
                <img
                  src={mediaUrl(ad.media_url || (ad as { cover_image_url?: string }).cover_image_url || ad.banner_url) || PLACEHOLDER_IMG}
                  alt={ad.merchant_name}
                  class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105 pointer-events-none"
                  onerror={(e) => ((e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG)}
                />
                <div class="absolute inset-0 bg-gradient-to-t from-[#0a0a1a]/80 via-transparent to-transparent pointer-events-none"></div>

                <!-- Sponsored Badge -->
                <div class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none">
                  <Badge class="bg-amber-500/90 backdrop-blur-md text-white border-0 text-[10px] font-bold">
                    <Megaphone class="w-3 h-3 mr-1" />
                    {t('sponsored')}
                  </Badge>
                </div>
              </a>

              <CardContent class="p-5 space-y-3">
                <div class="flex items-start justify-between gap-2">
                  <div class="flex items-center gap-2.5">
                    {#if ad.logo_url}
                      <img
                        src={mediaUrl(ad.logo_url)}
                        alt={ad.merchant_name}
                        class="w-9 h-9 rounded-xl object-cover border border-slate-200 dark:border-white/10 shrink-0"
                        onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
                      />
                    {/if}
                    <div>
                      <a
                        href={resolveAdHref(ad)}
                        class="hover:underline block"
                        onclick={() => trackSponsoredClick(ad)}
                      >
                        <h3 class="font-black text-slate-900 dark:text-white text-base leading-snug group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                          {ad.merchant_name}
                        </h3>
                      </a>
                      {#if ad.headline}
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1">{ad.headline}</p>
                      {/if}
                    </div>
                  </div>
                  <div class="flex items-center gap-1 px-2 py-1 rounded-xl bg-amber-500/10 text-amber-500 dark:text-amber-400 border border-amber-500/20 text-xs font-bold shrink-0">
                    <Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400" />
                    <span>{ad.rating_avg ? formatNumber(Number(ad.rating_avg).toFixed(1)) : (t('new_3'))}</span>
                  </div>
                </div>

                {#if ad.body}
                  <p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2">{ad.body}</p>
                {/if}
              </CardContent>
            </div>

            <div class="px-5 pb-5 pt-0 flex items-center justify-between border-t border-amber-200/40 dark:border-amber-500/10 pt-3">
              <Badge variant="outline" class="border-amber-500/20 text-amber-600 dark:text-amber-400 bg-amber-500/10 text-[10px] font-bold">
                <Megaphone class="w-3 h-3 mr-1" />
                {t('ad')}
              </Badge>
              <a
                href={resolveAdHref(ad)}
                onclick={() => trackSponsoredClick(ad)}
                class="inline-flex items-center gap-1.5 text-xs font-black text-amber-600 dark:text-amber-400 hover:text-amber-700 dark:hover:text-amber-300 transition-colors cursor-pointer"
              >
                <span>{ad.cta_text || (t('view_menu'))}</span>
                <ArrowRight class="w-3.5 h-3.5 transition-transform group-hover:translate-x-1" />
              </a>
            </div>
          </Card>
          </div>
        {:else}
        {@const r = item.data}
        {@const restEta = getDeliveryEstimate({
          distanceKm: r.distance_km,
          merchantLat: r.location?.lat,
          merchantLng: r.location?.lng,
          userLat: userLocation.lat,
          userLng: userLocation.lng,
          prepTimeMin: r.prep_time_avg || DEFAULT_PREP_TIME_MIN,
        })}
        <Card
          class="rounded-3xl border border-slate-200 dark:border-white/[0.08] shadow-xs hover:shadow-lg dark:shadow-none dark:hover:shadow-[0_0_30px_rgba(139,92,246,0.1)] transition-all overflow-hidden flex flex-col justify-between group bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl hover:border-violet-400/40"
        >
          <div>
            <!-- Rappi Cover Image with tags & Logo Avatar (Clickable to Restaurant Menu) -->
            <a
              href="{linkBase}/{r.slug || r.id}"
              class="block relative h-44 w-full bg-white/[0.02] overflow-hidden cursor-pointer group/img"
              title="{r.business_name} - {isMartMode
                ? 'Products & Order'
                : 'Menu & Order'}"
            >
              <ProductImage fill src={merchantBannerUrl(r.cover_image_url || r.banner_url, r.business_type, r.slug || r.business_name)} alt={r.business_name} class="transition-transform duration-500 group-hover/img:scale-105 pointer-events-none" />
              <div
                class="absolute inset-0 bg-gradient-to-t from-[#0a0a1a]/45 via-transparent to-transparent pointer-events-none"
              ></div>

              <!-- Store Logo Avatar -->
              <div class="absolute bottom-3 left-3 z-10 pointer-events-none">
                <div class="w-11 h-11 rounded-2xl overflow-hidden bg-white dark:bg-slate-900 border-2 border-white/90 dark:border-slate-800 shadow-md flex items-center justify-center">
                  {#if true}
                    <img
                      src={merchantLogoUrl(r.logo_url, r.business_type, r.slug || r.business_name)}
                      alt={r.business_name}
                      class="w-full h-full object-cover"
                    />
                  {:else}
                    <Store class="w-5 h-5 text-violet-600 dark:text-[#00EB79]" />
                  {/if}
                </div>
              </div>

              <!-- Floating Promo Badges -->
              <div
                class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none"
              >
                <Badge
                  class="bg-black/65 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                >
                  <Clock class="w-3 h-3 text-emerald-400 mr-1" />
                  {restEta.etaText}
                </Badge>
                {#if r.is_busy}
                  <Badge
                    class="bg-amber-500/90 backdrop-blur-md text-slate-950 border-0 text-[10px] font-black"
                    title={t('this_store_is_busy_delivery_may_take_a_little_long')}
                  >
                    {t('ui_busy_about_min', { p0: r.eta_extra_minutes || 15 })}
                  </Badge>
                {/if}
                {#if restEta.distanceKm > 0 && restEta.distanceKm < 1.0}
                  <Badge
                    class="bg-emerald-500/80 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                  >
                    {t("free_delivery")}
                  </Badge>
                {/if}
              </div>

              <!-- Wishlist Heart Button -->
              <button
                type="button"
                onclick={(e) => {
                  e.preventDefault();
                  e.stopPropagation();
                  onToggleFavorite(r.id);
                }}
                class="absolute top-3 right-3 z-10 w-8 h-8 rounded-full bg-black/40 hover:bg-black/60 backdrop-blur-md flex items-center justify-center transition-colors cursor-pointer"
                title={t('add_to_favorites')}
              >
                <Heart
                  class="w-4 h-4 {favoriteStoreIds[r.id]
                    ? 'fill-rose-500 text-rose-500'
                    : 'text-white/70'}"
                />
              </button>

              <!-- Distance Chip -->
{#if restEta.distanceKm >= 0}
              <div class="absolute bottom-3 right-3 pointer-events-none">
                <span
                  class="px-2.5 py-0.5 rounded-full bg-black/65 text-white text-[10px] font-bold backdrop-blur-md flex items-center gap-1"
                >
                  <MapPin class="w-3 h-3 text-cyan-400" />
                  {restEta.distanceText}
                  {t('away')}
                </span>
              </div>
              {/if}
            </a>

            <!-- Content & Metadata -->
            <CardContent class="p-5 space-y-3">
              <div class="flex items-start justify-between gap-2">
                <div>
                  <a
                    href="{linkBase}/{r.slug || r.id}"
                    class="hover:underline block"
                  >
                    <h3
                      class="font-black text-slate-900 dark:text-white text-base leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
                    >
                      {r.business_name}
                    </h3>
                  </a>
                  <p
                    class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1"
                  >
                    {r.description}
                  </p>
                </div>
                <div
                  class="flex items-center gap-1 px-2 py-1 rounded-xl bg-amber-500/10 text-amber-500 dark:text-amber-400 border border-amber-500/20 text-xs font-bold shrink-0"
                >
                  <Star
                    class="w-3.5 h-3.5 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400"
                  />
                  <span>{r.rating_avg ? formatNumber(Number(r.rating_avg).toFixed(1)) : (t('new_3'))}</span>
                </div>
              </div>

              <!-- ETA FIRST, Distance SECOND, Collection Only if delivery disabled -->
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-800/40 text-[10px] font-bold"
                >
                  <Clock class="w-3 h-3 shrink-0" />
                  {restEta.etaText}
                </span>
                {#if restEta.distanceKm >= 0}
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 border border-cyan-200/70 dark:border-cyan-800/40 text-[10px] font-bold"
                >
                  <MapPin class="w-3 h-3 shrink-0" />
                  {restEta.distanceText}
                  {t('away')}
                </span>
                {/if}
                {#if r.offers_delivery === false}
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 dark:bg-amber-950/50 text-amber-800 dark:text-amber-300 border border-amber-200/80 dark:border-amber-800/60 text-[10px] font-black"
                >
                  {t('ui_collection_only')}
                </span>
                {/if}
              </div>

              <p
                class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1"
              >
                <MapPin
                  class="w-3 h-3 text-slate-400 dark:text-slate-600 shrink-0"
                />
                <span class="truncate">{r.full_address}</span>
              </p>
            </CardContent>
          </div>

          <!-- Footer Action -->
          <div
            class="px-5 pb-5 pt-0 flex items-center justify-between border-t border-slate-100 dark:border-white/[0.06] pt-3"
          >
            <Badge
              variant="outline"
              class="border-emerald-500/20 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 text-[10px] font-bold"
            >
              {t("halal_food")}
            </Badge>
            <a
              href="{linkBase}/{r.slug || r.id}"
              class="inline-flex items-center gap-1.5 text-xs font-black text-violet-600 dark:text-violet-400 hover:text-cyan-600 dark:hover:text-cyan-400 transition-colors cursor-pointer"
            >
              <span>{t("view_menu_and_order")}</span>
              <ArrowRight
                class="w-3.5 h-3.5 transition-transform group-hover:translate-x-1"
              />
            </a>
          </div>
        </Card>
        {/if}
      {/each}
    </div>
    {#if mergedItems.length > pages * sectionSize()}
      <div class="mt-6 flex justify-center">
        <Button variant="outline" class="rounded-full px-6 font-bold" onclick={() => pages++}>
          {t('ui_see_more')} ({mergedItems.length - pages * sectionSize()})
        </Button>
      </div>
    {/if}
  {/if}
</section>
