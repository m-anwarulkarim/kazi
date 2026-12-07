<script lang="ts">
  import { onMount, onDestroy, untrack } from "svelte";
  import { goto, replaceState } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { searchModal } from "$lib/stores/search-modal.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import LocationModal from "$lib/components/layout/location-modal.svelte";
  import OfferCampaignSlider from "$lib/components/home/offer-campaign-slider.svelte";
  import PersonalizedForYou from "$lib/components/food/personalized-for-you.svelte";
  import PremiumPicksRow from "$lib/components/food/premium-picks-row.svelte";
  import DiscoverySectionRow, { type DiscoveryItem } from "$lib/components/food/discovery-section-row.svelte";
  import TrendingRestaurantsRow from "$lib/components/food/trending-restaurants-row.svelte";
  import RestaurantCardsGrid from "$lib/components/food/restaurant-cards-grid.svelte";
  import { trackBehavior } from "$lib/utils/personalization";
  import { userLocation } from "$lib/stores/location.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { UtensilsCrossed } from "lucide-svelte";
  import type { RestaurantNearby, TrendingDish, AIRecommendation, AITrendingItem, ApiCuisineTag, ApiCampaign } from "./_lib/types";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import FoodHero from "./_components/FoodHero.svelte";
  import StickyCategoryDock from "./_components/StickyCategoryDock.svelte";
  import TurboMartHero from "./_components/TurboMartHero.svelte";
  import TopBrandsSlider from "./_components/TopBrandsSlider.svelte";
  import CuisineRail from "./_components/CuisineRail.svelte";
  import CuisineDrillDown, { type DrillDownCategory, type DrillDownDish } from "./_components/CuisineDrillDown.svelte";
  import TrendingDishes from "./_components/TrendingDishes.svelte";
  import AiRecommendations from "./_components/AiRecommendations.svelte";
  import AiTrending from "./_components/AiTrending.svelte";
  import DineInSection from "./_components/DineInSection.svelte";
  import HowItWorks from "./_components/HowItWorks.svelte";
  import AppQrWidget from "./_components/AppQrWidget.svelte";
  import SponsoredBannerAds from "$lib/components/ads/sponsored-banner-ads.svelte";
  import SponsoredFeaturedRow from "$lib/components/ads/sponsored-featured-row.svelte";
  import GlobalDeliveryToggle from "./_components/GlobalDeliveryToggle.svelte";
  import GlobalProductsGrid from "./_components/GlobalProductsGrid.svelte";
  import CollectionView from "./_components/CollectionView.svelte";
  import LazyMount from "$lib/components/shared/lazy-mount.svelte";
  import type { GlobalProductItem } from "./_lib/types";

  // State
  let loading = $state(true);
  let loadError = $state("");
  let loadingDishes = $state(true);
  let restaurants = $state<RestaurantNearby[]>([]);
  let trendingDishes = $state<TrendingDish[]>([]);
  let apiCuisines = $state<ApiCuisineTag[]>([]);
  /** Turbo Mart categories: real admin-managed tree roots (vertical = grocery_mart) */
  let martApiCategories = $state<ApiCuisineTag[]>([]);
  let apiCampaigns = $state<ApiCampaign[]>([]);
  let searchQuery = $state("");
  let selectedCuisine = $state("ALL");
  let discoverySettings = $state({
    show_sold_badge: true,
    show_views_badge: true,
    enable_recommended: true,
    enable_premium_picks: true,
    enable_top_trending: true,
    enable_popular: true,
    enable_favourite_brands: true,
    trending_window_hours: 48,
  });
  let discoveryPremiumPicks = $state<DiscoveryItem[]>([]);
  let discoveryTopTrending = $state<DiscoveryItem[]>([]);
  let discoveryPopular = $state<DiscoveryItem[]>([]);
  let discoveryFavouriteBrands = $state<DiscoveryItem[]>([]);
  let discoveryLoaded = $state(false);
  let selectedCuisines = $state<string[]>([]);
  let selectedDrillCategories = $state<string[]>([]);
  let drillCategories = $state<DrillDownCategory[]>([]);
  let drillDishes = $state<DrillDownDish[]>([]);
  let drillLoading = $state(false);
  let favoriteStoreIds = $state<Record<string, boolean>>({});
  let showLocationModal = $state(false);
  let showAppQrModal = $state(false);
  let aiRecommendations = $state<AIRecommendation[]>([]);
  let aiTrending = $state<AITrendingItem[]>([]);

  // Global Delivery Mode
  let deliveryMode = $state<'local' | 'global' | 'collection'>('local');
  /** Local first, then Global, then Collection. The part the visitor asked for (via the toggle) moves to the front. */
  const partOrder = $derived<Array<'local' | 'global' | 'collection'>>(
    deliveryMode === 'global' ? ['global', 'local', 'collection'] : deliveryMode === 'collection' ? ['collection', 'local', 'global'] : ['local', 'global', 'collection']
  );
  /** the Global part sits below the fold: load its products once it is near the viewport */
  let globalWanted = $state(false);
  let globalProducts = $state<GlobalProductItem[]>([]);
  let loadingGlobal = $state(false);
  let globalShippingCategory = $state('all');
  let lastGlobalFetchKey = "";

  // Sponsored ads from ad platform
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
    placements?: string[];
    style_preset?: string;
  }
  let sponsoredAds = $state<SponsoredAd[]>([]);
  let sponsoredSearchAds = $derived(
    sponsoredAds.filter((a) => a.type === 'sponsored_search' || (Array.isArray(a.placements) && a.placements.includes('sponsored_search')))
  );

  // Sync global searchModal store with home page data and search query
  $effect(() => {
    searchModal.setData(
      restaurants.map((r) => ({
        id: r.id,
        business_name: r.business_name,
        slug: r.slug,
        rating_avg: r.rating_avg,
        distance_km: r.distance_km,
        prep_time_avg: r.prep_time_avg,
        banner_url: r.banner_url,
        logo_url: r.logo_url,
      })),
      trendingDishes,
    );
  });

  $effect(() => {
    searchModal.onSelectKeywordCallback = (kw) => {
      searchQuery = kw;
    };
  });

  // Two-way sync between the page's searchQuery and the global search modal.
  // Each effect tracks only ONE side (the other is read via untrack), otherwise
  // typing in the page input would be instantly overwritten by the modal's value.
  $effect(() => {
    const fromModal = searchModal.searchQuery;
    untrack(() => {
      if (fromModal !== searchQuery) searchQuery = fromModal;
    });
  });

  $effect(() => {
    const fromPage = searchQuery;
    untrack(() => {
      if (searchModal.searchQuery !== fromPage) searchModal.searchQuery = fromPage;
    });
  });

  // Keep searchModal in sync when local searchQuery changes (e.g. clear button)
  function syncSearchToModal(val: string) {
    searchQuery = val;
    searchModal.searchQuery = val;
  }

  function clearSearch() {
    syncSearchToModal("");
  }

  function handleFoodSearchSubmit() {
    const q = searchQuery.trim();
    if (!q) return;
    // Sync to searchModal so both inputs stay aligned
    searchModal.searchQuery = q;
    // Scroll to food discovery section to show filtered results on this page
    scrollToFoodDiscovery("food-discovery");
  }

  // GPS Location State linked to userLocation store
  let currentLat = $derived(userLocation.lat);
  let currentLng = $derived(userLocation.lng);
  let currentLocationName = $derived(userLocation.areaName);

  // Turbo Mart mode — activated by /?type=GROCERY_MART
  let isMartMode = $derived(
    page.url.searchParams.get("type") === "GROCERY_MART",
  );


  // Multi-level Category Tree drill-down state (unlimited nesting: Root -> Sub -> Sub-Sub -> ...)
  let categoryPath = $state<ApiCuisineTag[]>([]);
  let activeLeafCategory = $state<ApiCuisineTag | null>(null);

  let activeCategoryTree = $derived(
    isMartMode ? martApiCategories : apiCuisines,
  );

  let currentLevelNodes = $derived(
    categoryPath.length === 0
      ? activeCategoryTree
      : (categoryPath[categoryPath.length - 1]?.children ?? []),
  );

  let activeSliderItems = $derived(
    currentLevelNodes.map((c) => ({
      id: c.slug,
      title: i18n.locale === "en" ? c.name || c.name_bn : c.name_bn || c.name,
      subtitle: c.name_bn || c.name,
      imageUrl: c.icon_url || "",
      colorHex: c.color_hex,
      childCount: c.children?.length ?? c.children_count ?? 0,
      node: c,
    })),
  );

  let activeCategoryNode = $derived(
    activeLeafCategory ??
      (categoryPath.length > 0 ? categoryPath[categoryPath.length - 1] : null),
  );

  function collectDescendantSlugs(node: ApiCuisineTag): string[] {
    const out: string[] = [];
    const walk = (n: ApiCuisineTag) => {
      if (n.slug) out.push(n.slug);
      for (const ch of n.children ?? []) walk(ch);
    };
    walk(node);
    return out;
  }

  function collectDescendantKeywords(node: ApiCuisineTag): string[] {
    const out: string[] = [];
    const walk = (n: ApiCuisineTag) => {
      if (n.name) out.push(n.name.toLowerCase());
      if (n.name_bn) out.push(n.name_bn.toLowerCase());
      if (n.slug) out.push(n.slug.replace(/-/g, " ").toLowerCase());
      for (const ch of n.children ?? []) walk(ch);
    };
    walk(node);
    return Array.from(new Set(out));
  }

  function findCategoryPathBySlug(
    nodes: ApiCuisineTag[],
    targetSlug: string,
  ): ApiCuisineTag[] | null {
    for (const n of nodes) {
      if (n.slug === targetSlug) return [n];
      if (n.children?.length) {
        const sub = findCategoryPathBySlug(n.children, targetSlug);
        if (sub) return [n, ...sub];
      }
    }
    return null;
  }

  function syncCategoryUrl(slug: string | null) {
    try {
      const url = new URL(window.location.href);
      if (slug) url.searchParams.set("category", slug);
      else url.searchParams.delete("category");
      replaceState(url.pathname + url.search, {});
    } catch {
      /* ignore navigation race */
    }
  }

  function applyCategoryFilterNode(node: ApiCuisineTag | null) {
    if (!node) {
      selectedCuisines = [];
      selectedCuisine = "ALL";
      selectedDrillCategories = [];
      drillCategories = [];
      drillDishes = [];
      syncCategoryUrl(null);
      return;
    }
    const slugs = collectDescendantSlugs(node);
    selectedCuisines = slugs;
    selectedCuisine = node.slug;
    selectedDrillCategories = [];
    syncCategoryUrl(node.slug);
    void fetchCuisineDrillDown();
  }

  function resetSliderScroll() {
    if (cuisineSliderRef) {
      cuisineSliderRef.scrollTo({ left: 0, behavior: "smooth" });
      setTimeout(checkScrollPosition, 250);
    }
  }

  function handleCategoryNodeClick(node: ApiCuisineTag) {
    if (hasDragged) {
      hasDragged = false;
      return;
    }
    trackBehavior({
      event_type: "cuisine_click",
      cuisine_tag: node.slug,
      lat: userLocation.lat,
      lng: userLocation.lng,
      area_name: userLocation.areaName,
    });

    if (isMartMode && node.slug === "mart-pharmacy") {
      goto("/pharmacy");
      return;
    }

    const hasChildren = (node.children?.length ?? 0) > 0;
    if (hasChildren) {
      categoryPath = [...categoryPath, node];
      activeLeafCategory = null;
      applyCategoryFilterNode(node);
      resetSliderScroll();
    } else {
      if (activeLeafCategory?.id === node.id) {
        activeLeafCategory = null;
        const parentNode =
          categoryPath.length > 0 ? categoryPath[categoryPath.length - 1] : null;
        applyCategoryFilterNode(parentNode);
      } else {
        activeLeafCategory = node;
        applyCategoryFilterNode(node);
      }
    }
  }

  function handleCategoryBack() {
    if (activeLeafCategory) {
      activeLeafCategory = null;
      const parentNode =
        categoryPath.length > 0 ? categoryPath[categoryPath.length - 1] : null;
      applyCategoryFilterNode(parentNode);
      return;
    }
    if (categoryPath.length === 0) return;
    const next = categoryPath.slice(0, -1);
    categoryPath = next;
    applyCategoryFilterNode(next.length > 0 ? next[next.length - 1] : null);
    resetSliderScroll();
  }

  function handleCategoryBreadcrumbClick(index: number) {
    activeLeafCategory = null;
    if (index < 0) {
      categoryPath = [];
      applyCategoryFilterNode(null);
    } else {
      const next = categoryPath.slice(0, index + 1);
      categoryPath = next;
      applyCategoryFilterNode(next[next.length - 1] ?? null);
    }
    resetSliderScroll();
  }

  function handleCategoryReset() {
    categoryPath = [];
    activeLeafCategory = null;
    applyCategoryFilterNode(null);
    resetSliderScroll();
  }

  function handleOpenCategoryPage(slug: string) {
    goto(`/category/${slug}`);
  }

  // Cuisine Auto & Manual Drag Slider State
  let cuisineSliderRef = $state<HTMLDivElement | null>(null);
  let canScrollLeft = $state(false);
  let canScrollRight = $state(true);
  let isSliderHovered = $state(false);
  let isDragging = $state(false);
  let startX = 0;
  let scrollLeftPos = 0;
  let hasDragged = false;
  let cuisineAutoScrollInterval: any = null;

  function checkScrollPosition() {
    if (!cuisineSliderRef) return;
    canScrollLeft = cuisineSliderRef.scrollLeft > 10;
    canScrollRight =
      cuisineSliderRef.scrollLeft + cuisineSliderRef.clientWidth <
      cuisineSliderRef.scrollWidth - 10;
  }

  function slideCuisines(direction: "left" | "right") {
    if (!cuisineSliderRef) return;
    const amount = Math.max(cuisineSliderRef.clientWidth * 0.7, 260);
    cuisineSliderRef.scrollBy({
      left: direction === "right" ? amount : -amount,
      behavior: "smooth",
    });
    setTimeout(checkScrollPosition, 350);
  }

  function handleSliderMouseDown(e: MouseEvent) {
    if (!cuisineSliderRef) return;
    isDragging = true;
    hasDragged = false;
    startX = e.pageX - cuisineSliderRef.offsetLeft;
    scrollLeftPos = cuisineSliderRef.scrollLeft;
  }

  function handleSliderMouseMove(e: MouseEvent) {
    if (!isDragging || !cuisineSliderRef) return;
    e.preventDefault();
    const x = e.pageX - cuisineSliderRef.offsetLeft;
    const walk = (x - startX) * 1.5;
    if (Math.abs(walk) > 6) {
      hasDragged = true;
    }
    cuisineSliderRef.scrollLeft = scrollLeftPos - walk;
    checkScrollPosition();
  }

  function handleSliderMouseUp() {
    isDragging = false;
  }

  function handleSliderMouseLeave() {
    isDragging = false;
    isSliderHovered = false;
  }

  function handleCuisineItemClick(cuisineId: string) {
    if (hasDragged) {
      hasDragged = false;
      return;
    }
    trackBehavior({
      event_type: "cuisine_click",
      cuisine_tag: cuisineId,
      lat: userLocation.lat,
      lng: userLocation.lng,
      area_name: userLocation.areaName,
    });
    if (isMartMode) {
      if (cuisineId === "mart-pharmacy") {
        goto("/pharmacy");
      } else {
        goto(`/category/${cuisineId}`);
      }
      return;
    }
    goto(`/category/${cuisineId}`);
  }


  // Top Brands Slider State
  let brandSliderRef = $state<HTMLDivElement | null>(null);
  let canBrandScrollLeft = $state(false);
  let canBrandScrollRight = $state(true);
  let isBrandSliderHovered = $state(false);
  let isBrandDragging = $state(false);
  let brandStartX = 0;
  let brandScrollLeftPos = 0;
  let hasBrandDragged = false;
  let brandAutoScrollInterval: any = null;
  let selectedBrand = $state<string | null>(null);

  function checkBrandScrollPosition() {
    if (!brandSliderRef) return;
    canBrandScrollLeft = brandSliderRef.scrollLeft > 10;
    canBrandScrollRight =
      brandSliderRef.scrollLeft + brandSliderRef.clientWidth <
      brandSliderRef.scrollWidth - 10;
  }

  function slideBrands(direction: "left" | "right") {
    if (!brandSliderRef) return;
    const amount = Math.max(brandSliderRef.clientWidth * 0.7, 260);
    brandSliderRef.scrollBy({
      left: direction === "right" ? amount : -amount,
      behavior: "smooth",
    });
    setTimeout(checkBrandScrollPosition, 350);
  }

  function handleBrandSliderMouseDown(e: MouseEvent) {
    if (!brandSliderRef) return;
    isBrandDragging = true;
    hasBrandDragged = false;
    brandStartX = e.pageX - brandSliderRef.offsetLeft;
    brandScrollLeftPos = brandSliderRef.scrollLeft;
  }

  function handleBrandSliderMouseMove(e: MouseEvent) {
    if (!isBrandDragging || !brandSliderRef) return;
    e.preventDefault();
    const x = e.pageX - brandSliderRef.offsetLeft;
    const walk = (x - brandStartX) * 1.5;
    if (Math.abs(walk) > 6) {
      hasBrandDragged = true;
    }
    brandSliderRef.scrollLeft = brandScrollLeftPos - walk;
    checkBrandScrollPosition();
  }

  function handleBrandSliderMouseUp() {
    isBrandDragging = false;
  }

  function handleBrandSliderMouseLeave() {
    isBrandDragging = false;
    isBrandSliderHovered = false;
  }

  function handleBrandClick(brand: RestaurantNearby) {
    if (hasBrandDragged) {
      hasBrandDragged = false;
      return;
    }
    goto(`/restaurants/${brand.slug || brand.id}`);
  }

  // Real top merchants near the customer: most reviewed first, then best rated.
  let topBrandMerchants = $derived(
    [...restaurants]
      .filter((r) => r.status !== "closed")
      .sort((a, b) => (b.rating_count || 0) - (a.rating_count || 0) || (b.rating_avg || 0) - (a.rating_avg || 0))
      .slice(0, 16),
  );


  // Restaurants shown under an active campaign. Only real values; the discount text comes from
  // the campaign itself, and the slider is hidden when there is no active campaign.
  let activeCampaign = $derived(apiCampaigns.length > 0 ? apiCampaigns[0] : null);
  let campaignBadge = $derived.by(() => {
    const c = activeCampaign;
    if (!c) return "";
    if (c.type === "percentage") return i18n.isBangla ? `${c.value / 100}% ছাড়` : `${c.value / 100}% OFF`;
    if (c.type === "free_delivery") return t("free_delivery");
    return i18n.isBangla ? `${i18n.formatPrice(c.value / 100)} ছাড়` : `${i18n.formatPrice(c.value / 100)} OFF`;
  });
  let campaignDealRestaurants = $derived(
    activeCampaign && (!activeCampaign.applicable_to || activeCampaign.applicable_to === "all")
      ? restaurants.slice(0, 8).map((r) => {
          const est = getDeliveryEstimate({
            distanceKm: r.distance_km,
            merchantLat: r.location?.lat,
            merchantLng: r.location?.lng,
            userLat: userLocation.lat,
            userLng: userLocation.lng,
            prepTimeMin: r.prep_time_avg || 20,
          });
          return {
            id: r.slug || r.id,
            name: r.business_name,
            rating: r.rating_avg || 0,
            totalReviews: String(r.rating_count || 0),
            deliveryTime: est.etaShortText,
            distanceText: est.distanceText,
            priceLevel: "",
            cuisine:
              r.business_type === "restaurant"
                ? t("restaurants")
                : t("turbo_mart"),
            imageUrl: r.cover_image_url || r.logo_url || PLACEHOLDER_IMG,
            discountText: campaignBadge,
          };
        })
      : [],
  );


  let cuisines = $derived.by(() => {
    const isEn = i18n.locale === "en";
    if (apiCuisines.length > 0) {
      const items = [
        {
          id: "ALL",
          name: isEn ? "All Foods" : "সকল খাবার",
          filter: "",
          icon: UtensilsCrossed,
        },
      ];
      apiCuisines.forEach((c) => {
        items.push({
          id: c.slug,
          name: isEn ? c.name || c.name_bn : c.name_bn || c.name,
          filter: c.name_bn || c.name,
          icon: UtensilsCrossed,
        });
      });
      return items;
    }
    return [];
  });

  async function loadPlatformData() {
    try {
      loading = true;
      loadingDishes = true;
      const lat = userLocation.lat;
      const lng = userLocation.lng;
      const martParam = isMartMode ? "&business_type=GROCERY_MART" : "&business_type=food";

      const [restRes, cuisineRes, campaignRes, sponsoredRes, martCatRes] = await Promise.all([
        api
          .get<
            RestaurantNearby[]
          >(`/restaurants/nearby?lat=${lat}&lng=${lng}${martParam}`)
          .catch((e) => {
            console.warn("nearby restaurants failed", e);
            return null;
          }),
        api.get<ApiCuisineTag[]>("/restaurants/cuisines?vertical=food&tree=1").catch(() => null),
        api.get<ApiCampaign[]>("/orders/campaigns").catch(() => null),
        api.get<SponsoredAd[]>(`/restaurants/ads/active?limit=15&country=${encodeURIComponent(country.code || 'BD')}&city=${encodeURIComponent(userLocation.areaName || '')}&lat=${lat}&lng=${lng}`).catch(() => null),
        isMartMode
          ? api.get<ApiCuisineTag[]>("/restaurants/cuisines?vertical=grocery_mart&tree=1").catch(() => null)
          : Promise.resolve(null),
      ]);
      if (martCatRes?.success && Array.isArray(martCatRes.data)) {
        martApiCategories = martCatRes.data;
      }

      if (
        cuisineRes?.success &&
        Array.isArray(cuisineRes.data) &&
        cuisineRes.data.length > 0
      ) {
        apiCuisines = cuisineRes.data;
      }

      // Restore ?category=<slug> drill-down path from URL on initial load
      const urlCatSlug = page.url.searchParams.get("category")?.trim();
      if (urlCatSlug && categoryPath.length === 0 && !activeLeafCategory) {
        const treeSource = isMartMode ? martApiCategories : apiCuisines;
        const foundPath = findCategoryPathBySlug(treeSource, urlCatSlug);
        if (foundPath && foundPath.length > 0) {
          const targetNode = foundPath[foundPath.length - 1];
          if ((targetNode.children?.length ?? 0) > 0) {
            categoryPath = foundPath;
            activeLeafCategory = null;
          } else {
            categoryPath = foundPath.slice(0, -1);
            activeLeafCategory = targetNode;
          }
          applyCategoryFilterNode(targetNode);
        }
      }
      if (
        campaignRes?.success &&
        Array.isArray(campaignRes.data) &&
        campaignRes.data.length > 0
      ) {
        apiCampaigns = campaignRes.data;
      }
      if (
        sponsoredRes?.success &&
        Array.isArray(sponsoredRes.data) &&
        sponsoredRes.data.length > 0
      ) {
        sponsoredAds = sponsoredRes.data;
      }

      if (restRes?.success && Array.isArray(restRes.data)) {
        restaurants = restRes.data;
        loadError = "";
      } else {
        restaurants = [];
        loadError = t('could_not_load_restaurants_check_the_server_or_you');
      }
      // Restaurants ready immediately without waiting for dish menus
      loading = false;

      // Fetch featured dishes in ONE single cached batch query instead of 8 N+1 menu requests!
      api
        .get<TrendingDish[]>(
          `/personalization/featured-dishes?lat=${lat}&lng=${lng}&limit=24`,
        )
        .then((dRes) => {
          if (dRes?.success && Array.isArray(dRes.data) && dRes.data.length > 0) {
            trendingDishes = dRes.data.map((d) => ({
              ...d,
              imageUrl:
                d.imageUrl ||
                PLACEHOLDER_IMG,
            }));
          }
        })
        .catch(() => {})
        .finally(() => {
          loadingDishes = false;
        });

      // AI features (non-blocking)
      Promise.all([
        api
          .get<
            AIRecommendation[]
          >(`/ai/recommendations?lat=${lat}&lng=${lng}&limit=6`)
          .catch(() => null),
        api
          .get<AITrendingItem[]>(`/ai/trending?lat=${lat}&lng=${lng}&limit=8`)
          .catch(() => null),
      ]).then(([recRes, trendRes]) => {
        if (recRes?.success && recRes.data)
          aiRecommendations = Array.isArray(recRes.data) ? recRes.data : [];
        if (trendRes?.success && trendRes.data)
          aiTrending = Array.isArray(trendRes.data) ? trendRes.data : [];
      });
    } catch (err) {
      console.warn("loadPlatformData error:", err);
      if (restaurants.length === 0) {
        toast.error(t('p4_toast_47bd2d90'));
      }
    } finally {
      loading = false;
    }
  }

  async function loadGlobalProducts() {
    const catParam = globalShippingCategory !== 'all' ? `&shipping_type=${globalShippingCategory}` : '';
    const searchParam = searchQuery.trim() ? `&q=${encodeURIComponent(searchQuery.trim())}` : '';
    const countryParam = country.code ? `&country=${country.code}` : '';
    const fetchKey = `global_${globalShippingCategory}_${searchQuery.trim()}_${countryParam}`;
    if (fetchKey === lastGlobalFetchKey && globalProducts.length > 0) return;
    lastGlobalFetchKey = fetchKey;

    try {
      loadingGlobal = true;
      const res = await api.get<GlobalProductItem[]>(
        `/restaurants/global-products?limit=40${catParam}${searchParam}${countryParam}`
      );
      if (res?.success && Array.isArray(res.data)) {
        globalProducts = res.data;
      } else {
        globalProducts = [];
      }
    } catch (err) {
      console.warn("loadGlobalProducts error:", err);
      globalProducts = [];
    } finally {
      loadingGlobal = false;
    }
  }

  function handleDeliveryModeToggle(mode: 'local' | 'global' | 'collection') {
    deliveryMode = mode;
    if (mode === 'global') {
      loadGlobalProducts();
    }
  }

  function handleGlobalCategoryChange(cat: string) {
    globalShippingCategory = cat;
    lastGlobalFetchKey = ""; // force refetch
    loadGlobalProducts();
  }

  function handleLocationChanged(_address: string, _lat: number, _lng: number) {
    // The location modal already saved the chosen place; the $effect below reloads the data.
  }

  function toggleFavorite(id: string) {
    favoriteStoreIds[id] = !favoriteStoreIds[id];
    if (favoriteStoreIds[id]) {
      toast.success(t('p4_toast_feecb6d9'));
    }
  }

  function handleAddToCart(dish: TrendingDish) {
    const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
    const added = cart.addItem(
      dish.restaurantId,
      dish.restaurantName,
      {
        id: dish.id,
        name: dish.name,
        price: price,
        image: dish.imageUrl,
        currency: dish.currency,
      },
      1,
      [],
    );

    if (added) {
      trackBehavior({
        event_type: "add_to_cart",
        query_text: dish.name,
        merchant_id: dish.restaurantId,
        product_id: dish.id,
        lat: userLocation.lat,
        lng: userLocation.lng,
        area_name: userLocation.areaName,
      });
      personalizationRefreshKey += 1;
      toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`, {
        action: {
          label: "কার্ট দেখুন",
          onClick: () => {
            window.location.href = "/cart";
          },
        },
      });
    }
  }

  async function fetchCuisineDrillDown() {
    if (selectedCuisines.length === 0) {
      drillCategories = [];
      drillDishes = [];
      selectedDrillCategories = [];
      return;
    }
    drillLoading = true;
    try {
      const params = new URLSearchParams();
      params.set("cuisines", selectedCuisines.join(","));
      if (selectedDrillCategories.length > 0) {
        params.set("categories", selectedDrillCategories.join(","));
      }
      const res = await api.get<{
        categories: DrillDownCategory[];
        dishes: DrillDownDish[];
      }>(`/restaurants/cuisines/filter?${params.toString()}`);
      if (res.data) {
        drillCategories = res.data.categories || [];
        drillDishes = res.data.dishes || [];
      }
    } catch {
      /* ignore */
    } finally {
      drillLoading = false;
    }
  }

  function filterByCuisine(cuisineId: string) {
    if (selectedCuisines.includes(cuisineId)) {
      selectedCuisines = selectedCuisines.filter((x) => x !== cuisineId);
    } else {
      selectedCuisines = [...selectedCuisines, cuisineId];
    }
    selectedCuisine = selectedCuisines.length === 1 ? selectedCuisines[0] : "ALL";
    selectedDrillCategories = [];
    void fetchCuisineDrillDown();
  }

  function toggleDrillCategory(catId: string) {
    if (selectedDrillCategories.includes(catId)) {
      selectedDrillCategories = selectedDrillCategories.filter((x) => x !== catId);
    } else {
      selectedDrillCategories = [...selectedDrillCategories, catId];
    }
    void fetchCuisineDrillDown();
  }

  function clearCuisineFilters() {
    categoryPath = [];
    activeLeafCategory = null;
    selectedCuisines = [];
    selectedDrillCategories = [];
    selectedCuisine = "ALL";
    drillCategories = [];
    drillDishes = [];
    syncCategoryUrl(null);
  }

  // Filtered Restaurants based on search, cuisine, and mart mode
  let filteredRestaurants = $derived.by(() => {
    let list = restaurants;

    const martTypes = [
      "grocery_mart",
      "grocery",
      "mart",
      "supermart",
      "pharmacy",
      "convenience",
      "retail",
      "super_store",
      "pound_store",
      "corner_shop",
    ];
    if (isMartMode) {
      // Turbo Mart: show only grocery/mart type merchants.
      list = list.filter((r) =>
        martTypes.some((t) =>
          r.business_type?.toLowerCase().includes(t.toLowerCase()),
        ),
      );
    } else {
      // Food: hide grocery/mart/pharmacy merchants — they belong on Turbo Mart, not
      // mixed in as "restaurant" cards here. Merchants without a business_type (legacy
      // rows) are kept, since they're assumed to be restaurants by default.
      list = list.filter(
        (r) =>
          !r.business_type ||
          !martTypes.some((t) =>
            r.business_type!.toLowerCase().includes(t.toLowerCase()),
          ),
      );
    }

    if (activeCategoryNode) {
      const keywords = collectDescendantKeywords(activeCategoryNode);
      if (keywords.length > 0) {
        list = list.filter((r) => {
          const hay = `${r.business_name} ${r.description || ""}`.toLowerCase();
          return keywords.some((kw) => kw.length >= 2 && hay.includes(kw));
        });
      }
    } else if (selectedCuisine !== "ALL") {
      const target = cuisines.find((c) => c.id === selectedCuisine);
      if (target && target.filter) {
        const f = target.filter.toLowerCase();
        list = list.filter(
          (r) =>
            r.business_name.toLowerCase().includes(f) ||
            (r.description && r.description.toLowerCase().includes(f)),
        );
      }
    }

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (r) =>
          r.business_name.toLowerCase().includes(q) ||
          (r.description && r.description.toLowerCase().includes(q)),
      );
    }

    return list;
  });

  // Filtered Dishes based on search and cuisine
  let filteredDishes = $derived.by(() => {
    let list = trendingDishes;

    if (activeCategoryNode) {
      const keywords = collectDescendantKeywords(activeCategoryNode);
      if (keywords.length > 0) {
        list = list.filter((d) => {
          const hay = `${d.name} ${d.description || ""}`.toLowerCase();
          return keywords.some((kw) => kw.length >= 2 && hay.includes(kw));
        });
      }
    } else if (selectedCuisine !== "ALL") {
      const target = cuisines.find((c) => c.id === selectedCuisine);
      if (target && target.filter) {
        const f = target.filter.toLowerCase();
        list = list.filter(
          (d) =>
            d.name.toLowerCase().includes(f) ||
            (d.description && d.description.toLowerCase().includes(f)),
        );
      }
    }

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (d) =>
          d.name.toLowerCase().includes(q) ||
          (d.description && d.description.toLowerCase().includes(q)),
      );
    }

    return list;
  });

  let lastFetchedCoords = "";

  // Reactively re-load whenever GPS location or mart mode changes
  $effect(() => {
    const lat = userLocation.lat;
    const lng = userLocation.lng;
    const martFlag = isMartMode ? "_mart" : "";
    const coordKey = `${lat.toFixed(4)},${lng.toFixed(4)}${martFlag}`;
    if (coordKey !== lastFetchedCoords) {
      lastFetchedCoords = coordKey;
      loadPlatformData();
      const btParam = isMartMode ? "GROCERY_MART" : "food";
      void api
        .get<{
          settings?: typeof discoverySettings;
          premium_picks?: DiscoveryItem[];
          top_trending?: DiscoveryItem[];
          popular_restaurants?: DiscoveryItem[];
          favourite_brands?: DiscoveryItem[];
        }>(`/restaurants/discovery/feed?lat=${lat}&lng=${lng}&business_type=${btParam}`)
        .then((res) => {
          if (res.data) {
            if (res.data.settings) discoverySettings = { ...discoverySettings, ...res.data.settings };
            discoveryPremiumPicks = res.data.premium_picks || [];
            discoveryTopTrending = res.data.top_trending || [];
            discoveryPopular = res.data.popular_restaurants || [];
            discoveryFavouriteBrands = res.data.favourite_brands || [];
            discoveryLoaded = true;
          }
        })
        .catch(() => {});
    }
  });

  // Reactively refetch global products when search query changes in global mode
  $effect(() => {
    if ((deliveryMode === 'global' || globalWanted) && searchQuery !== undefined) {
      // debounce — trigger after stabilization
      const timer = setTimeout(() => {
        lastGlobalFetchKey = ""; // force refetch
        loadGlobalProducts();
      }, 500);
      return () => clearTimeout(timer);
    }
  });

  // Careem-style Food Hero + Sticky Category + Premium/Trending helpers
  let isBn = $derived(i18n.locale === "bn");
  let personalizationRefreshKey = $state(0);
  let foodSearchTrackTimer: ReturnType<typeof setTimeout> | null = null;

  // Automatically track search-intent from /food hero & sticky search inputs (debounced)
  $effect(() => {
    const q = searchQuery.trim();
    if (foodSearchTrackTimer) clearTimeout(foodSearchTrackTimer);
    if (q.length >= 2) {
      foodSearchTrackTimer = setTimeout(async () => {
        await trackBehavior({
          event_type: "search",
          query_text: q,
          lat: userLocation.lat,
          lng: userLocation.lng,
          area_name: userLocation.areaName,
        });
        personalizationRefreshKey += 1;
      }, 900);
    }
  });

  let premiumPicks = $derived.by(() => {
    const base = filteredRestaurants.length > 0 ? filteredRestaurants : restaurants;
    return [...base]
      .sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0))
      .slice(0, 8);
  });

  let topTrendingRestaurants = $derived.by(() => {
    const base = filteredRestaurants.length > 0 ? filteredRestaurants : restaurants;
    return [...base]
      .sort((a, b) => (b.rating_count || 0) - (a.rating_count || 0))
      .slice(0, 8);
  });

  function scrollToFoodDiscovery(id = "food-sticky-categories") {
    const el = document.getElementById(id);
    if (el) el.scrollIntoView({ behavior: "smooth", block: "start" });
  }

  function handleFoodHeroSearch(e?: Event) {
    e?.preventDefault();
    // A typed query searches every dish and store on the server; empty just scrolls down.
    if (searchQuery.trim()) {
      handleFoodSearchSubmit();
      return;
    }
    scrollToFoodDiscovery("food-discovery");
  }

  onMount(() => {
    const initialQ = page.url.searchParams.get("q");
    if (initialQ && initialQ.trim()) {
      searchQuery = initialQ.trim();
      setTimeout(() => scrollToFoodDiscovery("food-discovery"), 250);
    }
    // Read ?mode=global URL param to initialize delivery mode on load
    const initialMode = page.url.searchParams.get("mode");
    if (initialMode === 'global') {
      deliveryMode = 'global';
      loadGlobalProducts();
    } else if (initialMode === 'collection') {
      deliveryMode = 'collection';
    }

    loadPlatformData();
    const initLat = userLocation.lat;
    const initLng = userLocation.lng;
    const initBt = isMartMode ? "GROCERY_MART" : "food";
    void api
      .get<{
        settings?: typeof discoverySettings;
        premium_picks?: DiscoveryItem[];
        top_trending?: DiscoveryItem[];
        popular_restaurants?: DiscoveryItem[];
        favourite_brands?: DiscoveryItem[];
      }>(`/restaurants/discovery/feed?lat=${initLat}&lng=${initLng}&business_type=${initBt}`)
      .then((res) => {
        if (res.data) {
          if (res.data.settings) discoverySettings = { ...discoverySettings, ...res.data.settings };
          discoveryPremiumPicks = res.data.premium_picks || [];
          discoveryTopTrending = res.data.top_trending || [];
          discoveryPopular = res.data.popular_restaurants || [];
          discoveryFavouriteBrands = res.data.favourite_brands || [];
          discoveryLoaded = true;
        }
      })
      .catch(() => {});
    // Automatically detect user's live GPS/WiFi location on page mount
    userLocation.detectLiveLocation();

    brandAutoScrollInterval = setInterval(() => {
      if (typeof document !== "undefined" && document.hidden) return;
      if (isBrandSliderHovered || isBrandDragging || !brandSliderRef) return;
      if (
        brandSliderRef.scrollLeft + brandSliderRef.clientWidth >=
        brandSliderRef.scrollWidth - 15
      ) {
        brandSliderRef.scrollTo({ left: 0, behavior: "smooth" });
      } else {
        brandSliderRef.scrollBy({ left: 240, behavior: "smooth" });
      }
      setTimeout(checkBrandScrollPosition, 400);
    }, 4200);
  });

  onDestroy(() => {
    if (cuisineAutoScrollInterval) clearInterval(cuisineAutoScrollInterval);
    if (brandAutoScrollInterval) clearInterval(brandAutoScrollInterval);
  });
</script>

<svelte:head>
  <title>KAZI SuperApp | {t("tagline_food_mart_parcel")}</title>
</svelte:head>

<div
  class="min-h-screen pb-20 bg-[#F8F9FD] dark:bg-[#04110D] text-slate-900 dark:text-[#F0FDF7] transition-colors duration-200 relative overflow-x-clip"
>
  <FoodHero {currentLocationName} {handleFoodHeroSearch} {isBn} {isMartMode} {restaurants} {scrollToFoodDiscovery} bind:searchQuery {clearSearch} bind:showLocationModal />
  <StickyCategoryDock
    {activeSliderItems}
    {categoryPath}
    {activeLeafCategory}
    {canScrollLeft}
    {canScrollRight}
    {checkScrollPosition}
    bind:cuisineSliderRef
    {currentLocationName}
    {handleCategoryNodeClick}
    onCategoryBack={handleCategoryBack}
    onCategoryBreadcrumbClick={handleCategoryBreadcrumbClick}
    onCategoryReset={handleCategoryReset}
    onOpenCategoryPage={handleOpenCategoryPage}
    {handleFoodSearchSubmit}
    {handleSliderMouseDown}
    {handleSliderMouseLeave}
    {handleSliderMouseMove}
    {handleSliderMouseUp}
    {isBn}
    {isDragging}
    bind:isSliderHovered
    {loading}
    {restaurants}
    {scrollToFoodDiscovery}
    bind:searchQuery
    {clearSearch}
    bind:selectedCuisine
    bind:showLocationModal
    {slideCuisines}
  />
  <!-- ========================================================= -->
  <!-- 3. MAIN FOOD DISCOVERY CONTENT BELOW STICKY BAR           -->
  <!-- ========================================================= -->
  <div
    id="food-discovery"
    class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-7 space-y-8 sm:space-y-10 scroll-mt-36"
  >
    <TurboMartHero {isMartMode} />

    <!-- ========================================== -->
    <!-- LOCAL / GLOBAL DELIVERY TOGGLE             -->
    <!-- ========================================== -->
    {#if !isMartMode}
      <GlobalDeliveryToggle {deliveryMode} onToggle={handleDeliveryModeToggle} />
    {/if}

    <!-- ========================================== -->
    <!-- GLOBAL MODE: Product Grid                  -->
    <!-- ========================================== -->
    {#if isMartMode}
      {@render localPart()}
    {:else}
      {#each partOrder as part, i (part)}
        <div id="food-part-{part}" class="space-y-8 sm:space-y-10 scroll-mt-36">
          {#if part === 'local'}
            {@render localPart()}
          {:else if part === 'global'}
            {@render globalPart(i > 0)}
          {:else}
            {@render collectionPart(i > 0)}
          {/if}
        </div>
      {/each}
    {/if}
    <HowItWorks />
    <!-- END: local/global conditional -->
  </div>

  <AppQrWidget bind:showAppQrModal />
  <!-- Location Selector Popup Modal (What's your exact location + Map + Realtime Geocoding) -->
  <LocationModal
    bind:isOpen={showLocationModal}
    onLocationChange={handleLocationChanged}
  />
</div>

{#snippet localPart()}

    <!-- ========================================== -->
    <!-- SPONSORED BANNER ADS (home_banner type)   -->
    <!-- ========================================== -->
    {#if !isMartMode && sponsoredAds.length > 0}
      <SponsoredBannerAds ads={sponsoredAds} />
    {/if}

    <!-- ========================================== -->
    <!-- 3.0 PERSONALIZED "FOR YOU" FEED (Phase 1) -->
    <!-- ========================================== -->
    {#if !isMartMode && discoverySettings.enable_recommended}
      <PersonalizedForYou
        lat={userLocation.lat}
        lng={userLocation.lng}
        areaName={userLocation.areaName || currentLocationName}
        refreshKey={personalizationRefreshKey}
      />
    {/if}

    <!-- ========================================== -->
    <!-- 3.1 PREMIUM PICKS ROW (Admin-Only)        -->
    <!-- ========================================== -->
    {#if !isMartMode && discoverySettings.enable_premium_picks}
      {#if discoveryLoaded}
        <DiscoverySectionRow
          title={t('premium_picks')}
          subtitle={isBn ? "অ্যাডমিন নির্বাচিত বিশেষ আয়োজন" : "Admin curated premium selection"}
          items={discoveryPremiumPicks}
          showSoldBadge={discoverySettings.show_sold_badge}
          showViewsBadge={discoverySettings.show_views_badge}
        />
      {:else}
        <PremiumPicksRow restaurants={premiumPicks} {isBn} />
      {/if}
    {/if}

    <!-- ========================================== -->
    <!-- 3.2 TOP TRENDING (Last 24-48h)            -->
    <!-- ========================================== -->
    {#if !isMartMode && discoverySettings.enable_top_trending}
      {#if discoveryLoaded && discoveryTopTrending.length > 0}
        <DiscoverySectionRow
          title={t('top_trending_restaurants')}
          subtitle={isBn ? `গত ${discoverySettings.trending_window_hours} ঘণ্টায় সবচেয়ে বেশি বিক্রি ও ভিজিট` : `Most ordered & visited in the last ${discoverySettings.trending_window_hours}h`}
          items={discoveryTopTrending}
          showRank={true}
          useRecentCounts={true}
          showSoldBadge={discoverySettings.show_sold_badge}
          showViewsBadge={discoverySettings.show_views_badge}
        />
      {:else}
        <TrendingRestaurantsRow restaurants={topTrendingRestaurants} {isBn} />
      {/if}
    {/if}

    <!-- ========================================== -->
    <!-- 3.3 POPULAR RESTAURANTS (All-Time)        -->
    <!-- ========================================== -->
    {#if !isMartMode && discoverySettings.enable_popular && discoveryPopular.length > 0}
      <DiscoverySectionRow
        title={isBn ? "সবসময়ের জনপ্রিয় রেস্টুরেন্ট" : "All-Time Popular Restaurants"}
        subtitle={isBn ? "মাসিক ও সর্বকালের সর্বোচ্চ বিক্রি এবং ভিজিট অনুযায়ী" : "Top rated by lifetime orders & visits"}
        items={discoveryPopular}
        showSoldBadge={discoverySettings.show_sold_badge}
        showViewsBadge={discoverySettings.show_views_badge}
      />
    {/if}

    <!-- ========================================== -->
    <!-- SPONSORED FEATURED ROW (featured type)    -->
    <!-- ========================================== -->
    {#if !isMartMode && sponsoredAds.length > 0}
      <SponsoredFeaturedRow ads={sponsoredAds} />
    {/if}

    <div id="food-offers-section" class="scroll-mt-40"></div>

    <!-- ========================================== -->
    <!-- 2.3 PROMOTIONAL OFFER CAMPAIGN SLIDER     -->
    <!-- ========================================== -->
    {#if activeCampaign && campaignDealRestaurants.length > 0}
      {@const camp = activeCampaign}
      <OfferCampaignSlider
        title={i18n.isBangla && camp.title_bn ? camp.title_bn : camp.title || campaignBadge}
        subtitle="{t('use_code')} {camp.code}{camp.max_discount
          ? `, ${t('max')} ${i18n.formatPrice(camp.max_discount / 100)}`
          : ''}{camp.min_order_amount
          ? `, ${t('min_order_30')} ${i18n.formatPrice(camp.min_order_amount / 100)}`
          : ''}"
        discountPercent={camp.type === "percentage" ? camp.value / 100 : 0}
        expiresAt={camp.expires_at}
        restaurants={campaignDealRestaurants}
      />
    {/if}

    {#if !isMartMode && discoverySettings.enable_favourite_brands && discoveryFavouriteBrands.length > 0}
      <DiscoverySectionRow
        title={isBn ? "সেরা ১০ ফেভারিট ব্র্যান্ড" : "Top 10 Favourite Brands"}
        subtitle={isBn ? "কাস্টমারদের সবচেয়ে বেশি পছন্দ ও অর্ডারের ভিত্তিতে" : "Most liked & ordered globally by customers"}
        items={discoveryFavouriteBrands}
        showLikesBadge={true}
        showSoldBadge={discoverySettings.show_sold_badge}
        showViewsBadge={discoverySettings.show_views_badge}
      />
    {:else if topBrandMerchants.length > 0}
      <TopBrandsSlider brands={topBrandMerchants} bind:brandSliderRef {canBrandScrollLeft} {canBrandScrollRight} {checkBrandScrollPosition} {handleBrandClick} {handleBrandSliderMouseDown} {handleBrandSliderMouseLeave} {handleBrandSliderMouseMove} {handleBrandSliderMouseUp} {isBrandDragging} bind:isBrandSliderHovered {selectedBrand} {slideBrands} />
    {/if}
    {#if cuisines.length > 1}
      <CuisineRail {cuisines} {filterByCuisine} {selectedCuisine} {selectedCuisines} />
      <CuisineDrillDown
        {selectedCuisines}
        selectedCategories={selectedDrillCategories}
        categories={drillCategories}
        dishes={drillDishes}
        loading={drillLoading}
        onToggleCuisine={filterByCuisine}
        onToggleCategory={toggleDrillCategory}
        onClearAll={clearCuisineFilters}
      />
    {/if}
    <!-- ========================================== -->
    <!-- 7. RAPPI RESTAURANT CARDS GRID             -->
    <!-- ========================================== -->
    <RestaurantCardsGrid
      restaurants={filteredRestaurants}
      {loading}
      {loadError}
      {isMartMode}
      {currentLocationName}
      {favoriteStoreIds}
      onToggleFavorite={toggleFavorite}
      onResetFilters={() => {
        clearCuisineFilters();
        searchQuery = "";
        searchModal.searchQuery = "";
      }}
      sponsoredListings={sponsoredSearchAds}
    />

    {#if searchQuery.trim() && filteredRestaurants.length === 0 && filteredDishes.length === 0 && !loading && trendingDishes.length > 0}
      {@const suggestedDishes = [
        ...trendingDishes.filter((d) => d.discountPrice > 0),
        ...trendingDishes.filter((d) => !(d.discountPrice > 0)),
      ].slice(0, 6)}
      <section class="rounded-3xl bg-gradient-to-br from-emerald-50 to-teal-50/70 dark:from-emerald-950/30 dark:to-teal-950/20 border border-emerald-200/70 dark:border-emerald-800/40 p-5 space-y-4">
        <p class="text-sm font-bold text-emerald-900 dark:text-emerald-200">
          {i18n.isBangla
            ? "দুঃখিত, এটি পাওয়া যায়নি — তবে আপনার পছন্দ ও চলমান অফার অনুযায়ী এগুলো দেখতে পারেন"
            : "Not found — here are some popular & offer picks for you"}
        </p>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          {#each suggestedDishes as dish}
            {@const finalPrice = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
            <div class="rounded-2xl bg-white dark:bg-white/[0.04] border border-emerald-100 dark:border-white/[0.08] p-3 flex items-center gap-3 shadow-xs">
              <a href="/restaurants/{dish.merchantId}" class="w-16 h-16 rounded-xl overflow-hidden bg-slate-100 dark:bg-white/[0.04] shrink-0 block">
                <img src={dish.imageUrl || PLACEHOLDER_IMG} alt={dish.name} class="w-full h-full object-cover" />
              </a>
              <div class="flex-1 min-w-0">
                <p class="text-[10px] font-bold text-slate-500 dark:text-slate-400 truncate">{dish.restaurantName}</p>
                <a href="/restaurants/{dish.merchantId}" class="font-bold text-xs text-slate-900 dark:text-white truncate block hover:text-[#00EB79]">{dish.name}</a>
                <div class="flex items-center gap-1.5 mt-1">
                  <span class="text-xs font-black text-emerald-700 dark:text-emerald-400">{i18n.formatPrice(finalPrice, dish.currency)}</span>
                  {#if dish.discountPrice > 0}
                    <span class="text-[10px] text-slate-400 line-through">{i18n.formatPrice(dish.basePrice, dish.currency)}</span>
                  {/if}
                </div>
              </div>
              <button
                type="button"
                onclick={() => handleAddToCart(dish)}
                class="w-8 h-8 rounded-full bg-[#00EB79]/15 hover:bg-[#00EB79] text-[#00B860] hover:text-[#04110D] flex items-center justify-center font-black text-base transition-colors shrink-0 cursor-pointer"
                aria-label="Add to cart"
              >+</button>
            </div>
          {/each}
        </div>
      </section>
    {/if}

    <!-- Dine-In Booking Section -->
    {#if !isMartMode}
      <DineInSection />
    {/if}

    {#if filteredDishes.length > 0 || loadingDishes}
      <TrendingDishes {filteredDishes} {handleAddToCart} {loadingDishes} {restaurants} />
    {/if}
    <AiRecommendations {aiRecommendations} {restaurants} />
    <AiTrending {aiTrending} {restaurants} />

{/snippet}

{#snippet globalPart(below: boolean)}
  {#snippet grid()}
    <GlobalProductsGrid
      products={globalProducts}
      loading={loadingGlobal}
      {searchQuery}
      selectedCategory={globalShippingCategory}
      onCategoryChange={handleGlobalCategoryChange}
    />
  {/snippet}
  {#if below}
    <LazyMount onvisible={() => { globalWanted = true; loadGlobalProducts(); }}>{@render grid()}</LazyMount>
  {:else}
    {@render grid()}
  {/if}
{/snippet}

{#snippet collectionPart(below: boolean)}
  {#snippet view()}
    <CollectionView
      lat={userLocation.lat}
      lng={userLocation.lng}
      {searchQuery}
      areaName={userLocation.areaName || currentLocationName}
    />
  {/snippet}
  {#if below}
    <LazyMount>{@render view()}</LazyMount>
  {:else}
    {@render view()}
  {/if}
{/snippet}
