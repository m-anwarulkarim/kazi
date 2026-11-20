<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { searchModal } from "$lib/stores/search-modal.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import LocationModal from "$lib/components/layout/location-modal.svelte";
  import OfferCampaignSlider from "$lib/components/home/offer-campaign-slider.svelte";
  import PersonalizedForYou from "$lib/components/food/personalized-for-you.svelte";
  import PremiumPicksRow from "$lib/components/food/premium-picks-row.svelte";
  import TrendingRestaurantsRow from "$lib/components/food/trending-restaurants-row.svelte";
  import RestaurantCardsGrid from "$lib/components/food/restaurant-cards-grid.svelte";
  import { trackBehavior } from "$lib/utils/personalization";
  import { userLocation } from "$lib/stores/location.svelte";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { UtensilsCrossed } from "lucide-svelte";
  import type { RestaurantNearby, TrendingDish, AIRecommendation, AITrendingItem, ApiBanner, ApiCuisineTag, ApiCampaign } from "./_lib/types";
  import { locationHubs, foodpandaCuisines, martCategories } from "./_lib/cuisine-data";
  import type { TopBrandItem } from "./_lib/brand-data";
  import { fallbackCuisines } from "./_lib/fallback-cuisines";
  import FoodHero from "./_components/FoodHero.svelte";
  import StickyCategoryDock from "./_components/StickyCategoryDock.svelte";
  import TurboMartHero from "./_components/TurboMartHero.svelte";
  import TopBrandsSlider from "./_components/TopBrandsSlider.svelte";
  import CuisineRail from "./_components/CuisineRail.svelte";
  import TrendingDishes from "./_components/TrendingDishes.svelte";
  import AiRecommendations from "./_components/AiRecommendations.svelte";
  import AiTrending from "./_components/AiTrending.svelte";
  import HowItWorks from "./_components/HowItWorks.svelte";
  import AppQrWidget from "./_components/AppQrWidget.svelte";

  // State
  let loading = $state(true);
  let loadingDishes = $state(true);
  let restaurants = $state<RestaurantNearby[]>([]);
  let trendingDishes = $state<TrendingDish[]>([]);
  let apiBanners = $state<ApiBanner[]>([]);
  let apiCuisines = $state<ApiCuisineTag[]>([]);
  let apiCampaigns = $state<ApiCampaign[]>([]);
  let searchQuery = $state("");
  let selectedCuisine = $state("ALL");
  let favoriteStoreIds = $state<Record<string, boolean>>({});
  let showLocationModal = $state(false);
  let showAppQrModal = $state(false);
  let aiRecommendations = $state<AIRecommendation[]>([]);
  let aiTrending = $state<AITrendingItem[]>([]);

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

  $effect(() => {
    if (searchModal.searchQuery !== searchQuery) {
      searchQuery = searchModal.searchQuery;
    }
  });

  function handleFoodSearchSubmit() {
    const q = searchQuery.trim();
    if (!q) return;
    const qLower = q.toLowerCase();
    if (qLower.includes('sultan') || qLower.includes('সুলতান')) {
      goto('/brand/sultans-dine');
      return;
    }
    if (qLower.includes('kacchi bhai') || qLower.includes('কাচ্চি ভাই')) {
      goto('/brand/kacchi-bhai');
      return;
    }
    if (qLower.includes('chillox') || qLower.includes('চিলক্স')) {
      goto('/brand/chillox');
      return;
    }
    if (qLower.includes('pizza hut') || qLower.includes('পিজ্জা হাট')) {
      goto('/brand/pizza-hut');
      return;
    }
    if (qLower.includes('turbo mart') || qLower.includes('টার্বো মার্ট') || qLower.includes('grocery') || qLower.includes('গ্রোসারি')) {
      goto('/turbo-mart');
      return;
    }
    if (qLower.includes('star kabab') || qLower.includes('স্টার কাবাব')) {
      goto('/brand/star-kabab');
      return;
    }
    if (qLower.includes('madchef') || qLower.includes('ম্যাডশেফ')) {
      goto('/brand/madchef');
      return;
    }
    goto(`/search?q=${encodeURIComponent(q)}`);
  }

  // GPS Location State linked to userLocation store
  let currentLat = $derived(userLocation.lat);
  let currentLng = $derived(userLocation.lng);
  let currentLocationName = $derived(userLocation.areaName || "ধানমন্ডি");

  // Turbo Mart mode — activated by /?type=GROCERY_MART
  let isMartMode = $derived(
    page.url.searchParams.get("type") === "GROCERY_MART",
  );


  let activeSliderItems = $derived(
    isMartMode ? martCategories : foodpandaCuisines,
  );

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
      if (cuisineId === "pharmacy") {
        goto("/pharmacy");
      } else {
        goto(`/turbo-mart?cat=${cuisineId}`);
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

  function handleBrandClick(brand: TopBrandItem) {
    if (hasBrandDragged) {
      hasBrandDragged = false;
      return;
    }
    goto(`/brand/${brand.id}`);
  }


  let campaignDealRestaurants = $derived(
    restaurants.length > 0
      ? restaurants.slice(0, 6).map((r, idx) => {
          const est = getDeliveryEstimate({
            distanceKm: r.distance_km,
            merchantLat: r.location?.lat,
            merchantLng: r.location?.lng,
            userLat: userLocation.lat,
            userLng: userLocation.lng,
            prepTimeMin: r.prep_time_avg || 20,
          });
          return {
            id: r.id,
            name: r.business_name,
            rating: r.rating_avg || 4.8,
            totalReviews: `${r.rating_count || 500}+`,
            deliveryTime: est.etaShortText,
            distanceText: est.distanceText,
            priceLevel: "৳৳",
            cuisine:
              r.business_type === "restaurant"
                ? t("restaurants")
                : t("turbo_mart"),
            imageUrl:
              r.cover_image_url ||
              r.banner_url ||
              "https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80",
            discountText:
              idx === 0 && est.distanceKm >= 0 && est.distanceKm < 1
                ? t("free_delivery")
                : i18n.isBangla
                  ? "২৫% ছাড়"
                  : "25% OFF",
          };
        })
      : undefined,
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
    return fallbackCuisines.map((c) => ({
      id: c.id,
      name: isEn ? c.name_en : c.name_bn,
      filter: c.filter,
      icon: c.icon,
    }));
  });

  async function loadPlatformData() {
    try {
      loading = true;
      loadingDishes = true;
      const lat = userLocation.lat;
      const lng = userLocation.lng;
      const martParam = isMartMode ? "&business_type=GROCERY_MART" : "";

      const [restRes, bannerRes, cuisineRes, campaignRes] = await Promise.all([
        api
          .get<
            RestaurantNearby[]
          >(`/restaurants/nearby?lat=${lat}&lng=${lng}&radius_km=15${martParam}`)
          .catch(() => ({
            success: true,
            message: "",
            data: [] as RestaurantNearby[],
          })),
        api.get<ApiBanner[]>("/orders/banners").catch(() => null),
        api.get<ApiCuisineTag[]>("/restaurants/cuisines").catch(() => null),
        api.get<ApiCampaign[]>("/orders/campaigns").catch(() => null),
      ]);

      if (
        bannerRes?.success &&
        Array.isArray(bannerRes.data) &&
        bannerRes.data.length > 0
      ) {
        apiBanners = bannerRes.data;
      }
      if (
        cuisineRes?.success &&
        Array.isArray(cuisineRes.data) &&
        cuisineRes.data.length > 0
      ) {
        apiCuisines = cuisineRes.data;
      }
      if (
        campaignRes?.success &&
        Array.isArray(campaignRes.data) &&
        campaignRes.data.length > 0
      ) {
        apiCampaigns = campaignRes.data;
      }

      if (restRes?.success && Array.isArray(restRes.data)) {
        restaurants = restRes.data;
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
                "https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600&auto=format&fit=crop&q=80",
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
        toast.error("রেস্তোরাঁ ও মেনু লোড করতে সমস্যা হয়েছে");
      }
    } finally {
      loading = false;
    }
  }

  function trackBannerClick(bannerId: string) {
    api.post(`/orders/banners/${bannerId}/click`, {}).catch(() => {});
  }

  function setLocation(hub: (typeof locationHubs)[0]) {
    const fullAddress =
      hub.name.includes("ঢাকা") ||
      hub.name.includes("নীলফামারী") ||
      hub.name.includes("রংপুর")
        ? hub.name
        : `${hub.name}, বাংলাদেশ`;
    userLocation.setLocation(fullAddress, hub.lat, hub.lng, hub.name);
    showLocationModal = false;
    toast.success(`ডেলিভারি লোকেশন নির্ধারিত হয়েছে: ${hub.name}`);
  }

  function handleLocationChanged(address: string, lat: number, lng: number) {
    const area = userLocation.extractAreaFromAddress(address);
    userLocation.setLocation(address, lat, lng, area);
  }

  function toggleFavorite(id: string) {
    favoriteStoreIds[id] = !favoriteStoreIds[id];
    if (favoriteStoreIds[id]) {
      toast.success("পছন্দের রেস্তোরাঁ তালিকায় যুক্ত হয়েছে!");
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

  function filterByCuisine(cuisineId: string) {
    if (selectedCuisine === cuisineId) {
      selectedCuisine = "ALL";
      toast.info("সব খাবার প্রদর্শিত হচ্ছে");
    } else {
      selectedCuisine = cuisineId;
      const target = cuisines.find((c) => c.id === cuisineId);
      if (target) {
        toast.info(`ফিল্টার করা হচ্ছে: ${target.name}`);
      }
      const el = document.getElementById("restaurants");
      if (el) el.scrollIntoView({ behavior: "smooth" });
    }
  }

  // Filtered Restaurants based on search, cuisine, and mart mode
  let filteredRestaurants = $derived.by(() => {
    let list = restaurants;

    // In Turbo Mart mode: show only grocery/mart type merchants
    if (isMartMode) {
      const martTypes = [
        "grocery_mart",
        "GROCERY_MART",
        "grocery",
        "mart",
        "supermart",
        "pharmacy",
        "convenience",
      ];
      list = list.filter((r) =>
        martTypes.some((t) =>
          r.business_type?.toLowerCase().includes(t.toLowerCase()),
        ),
      );
    }

    if (selectedCuisine !== "ALL") {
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

    if (selectedCuisine !== "ALL") {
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
    scrollToFoodDiscovery("food-discovery");
  }

  onMount(() => {
    const initialQ = page.url.searchParams.get("q");
    if (initialQ && initialQ.trim()) {
      searchQuery = initialQ.trim();
      setTimeout(() => scrollToFoodDiscovery("food-discovery"), 250);
    }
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
  <FoodHero {currentLocationName} {handleFoodHeroSearch} {isBn} {isMartMode} {restaurants} {scrollToFoodDiscovery} bind:searchQuery bind:showLocationModal />
  <StickyCategoryDock {activeSliderItems} {canScrollLeft} {canScrollRight} {checkScrollPosition} bind:cuisineSliderRef {currentLocationName} {handleCuisineItemClick} {handleFoodSearchSubmit} {handleSliderMouseDown} {handleSliderMouseLeave} {handleSliderMouseMove} {handleSliderMouseUp} {isBn} {isDragging} bind:isSliderHovered {loading} {restaurants} {scrollToFoodDiscovery} bind:searchQuery bind:selectedCuisine bind:showLocationModal {slideCuisines} />
  <!-- ========================================================= -->
  <!-- 3. MAIN FOOD DISCOVERY CONTENT BELOW STICKY BAR           -->
  <!-- ========================================================= -->
  <div
    id="food-discovery"
    class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-7 space-y-8 sm:space-y-10 scroll-mt-36"
  >
    <TurboMartHero {isMartMode} />
    <!-- ========================================== -->
    <!-- 3.0 PERSONALIZED "FOR YOU" FEED (Phase 1) -->
    <!-- ========================================== -->
    {#if !isMartMode}
      <PersonalizedForYou
        lat={userLocation.lat}
        lng={userLocation.lng}
        areaName={userLocation.areaName || currentLocationName}
        refreshKey={personalizationRefreshKey}
      />
    {/if}

    <!-- ========================================== -->
    <!-- 3.1 PREMIUM PICKS ROW (Screenshot 2 Top)  -->
    <!-- ========================================== -->
    {#if !isMartMode}
      <PremiumPicksRow restaurants={premiumPicks} {isBn} />
    {/if}

    <!-- ========================================== -->
    <!-- 3.2 TOP TRENDING RESTAURANTS (1, 2, 3, 4)  -->
    <!-- ========================================== -->
    {#if !isMartMode}
      <TrendingRestaurantsRow restaurants={topTrendingRestaurants} {isBn} />
    {/if}

    <div id="food-offers-section" class="scroll-mt-40"></div>

    <!-- ========================================== -->
    <!-- 2.3 PROMOTIONAL OFFER CAMPAIGN SLIDER     -->
    <!-- ========================================== -->
    {#if apiCampaigns.length > 0}
      {@const camp = apiCampaigns[0]}
      <OfferCampaignSlider
        title={camp.type === "percentage"
          ? `Get ${camp.value / 100}% off`
          : camp.type === "free_delivery"
            ? "Free Delivery!"
            : `৳${camp.value / 100} off`}
        subtitle="Use code {camp.code}{camp.max_discount
          ? `, Max Tk ${camp.max_discount / 100}`
          : ''}{camp.min_order_amount
          ? `, Min order Tk ${camp.min_order_amount / 100}`
          : ''}"
        discountPercent={camp.type === "percentage" ? camp.value / 100 : 0}
        restaurants={campaignDealRestaurants}
      />
    {:else}
      <OfferCampaignSlider restaurants={campaignDealRestaurants} />
    {/if}

    <TopBrandsSlider bind:brandSliderRef {canBrandScrollLeft} {canBrandScrollRight} {checkBrandScrollPosition} {handleBrandClick} {handleBrandSliderMouseDown} {handleBrandSliderMouseLeave} {handleBrandSliderMouseMove} {handleBrandSliderMouseUp} {isBrandDragging} bind:isBrandSliderHovered {selectedBrand} {slideBrands} />
    <CuisineRail {cuisines} {filterByCuisine} {selectedCuisine} />
    <!-- ========================================== -->
    <!-- 7. RAPPI RESTAURANT CARDS GRID             -->
    <!-- ========================================== -->
    <RestaurantCardsGrid
      restaurants={filteredRestaurants}
      {loading}
      {isMartMode}
      {currentLocationName}
      {favoriteStoreIds}
      onToggleFavorite={toggleFavorite}
      onResetFilters={() => {
        selectedCuisine = "ALL";
        searchQuery = "";
        searchModal.searchQuery = "";
      }}
    />

    <TrendingDishes {filteredDishes} {handleAddToCart} {loadingDishes} {restaurants} />
    <AiRecommendations {aiRecommendations} {restaurants} />
    <AiTrending {aiTrending} {restaurants} />
    <HowItWorks />
  </div>

  <AppQrWidget bind:showAppQrModal />
  <!-- Location Selector Popup Modal (What's your exact location + Map + Realtime Geocoding) -->
  <LocationModal
    bind:isOpen={showLocationModal}
    onLocationChange={handleLocationChanged}
  />
</div>
