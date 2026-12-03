<script lang="ts">
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import DineInAndCurbsideCard from "./DineInAndCurbsideCard.svelte";
  import AITranslateBox from "$lib/components/ai/AITranslateBox.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { cart, type CartAddon } from "$lib/stores/cart.svelte";
  import { groupOrder } from "$lib/stores/group-order.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { pixel } from "$lib/utils/pixel";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    t,
    formatPrice,
    formatNumber,
    field,
    i18n,
  } from "$lib/i18n/index.svelte.js";
  import {
    ArrowLeft,
    Store,
    Star,
    Clock,
    MapPin,
    Plus,
    Minus,
    ShoppingBag,
    CheckCircle2,
    Sparkles,
    Flame,
    ShieldCheck,
    Search,
    UtensilsCrossed,
    SlidersHorizontal,
    Navigation,
    X,
    Heart,
    Globe,
    Snowflake,
    Wheat,
    Thermometer,
    ShieldAlert,
    Plane,
    Users,
    Loader2,
  } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);

  interface AddonOption {
    id: string;
    addon_group_id: string;
    name: string;
    price: number;
    is_available: boolean;
  }

  interface AddonGroup {
    id: string;
    menu_item_id: string;
    name: string;
    min_selection: number;
    max_selection: number;
    is_required: boolean;
    options: AddonOption[];
  }

  interface VariantOption {
    id: string;
    name: string;
    name_bn?: string;
    image_url?: string;
    price_modifier: number;
    is_default?: boolean;
  }

  interface ProductVariantGroup {
    id: string;
    name: string;
    name_bn?: string;
    is_required: boolean;
    max_select: number;
    options?: VariantOption[];
  }

  interface ProductAddonItem {
    id: string;
    name: string;
    name_bn?: string;
    image_url?: string;
    price: number;
  }

  interface MenuItem {
    id: string;
    merchant_id: string;
    category_id: string;
    name: string;
    description: string;
    price: number;
    compare_at_price?: number;
    discount_reason?: string;
    image_urls?: string[];
    is_available: boolean;
    addon_groups?: AddonGroup[];
    variants?: ProductVariantGroup[];
    addons?: ProductAddonItem[];
  }

  interface CategoryWithItems {
    id: string;
    merchant_id: string;
    parent_id?: string | null;
    name: string;
    slug: string;
    products?: MenuItem[];
    children?: CategoryWithItems[];
  }

  interface RestaurantInfo {
    id: string;
    business_name: string;
    business_type: string;
    slug?: string;
    description: string;
    full_address: string;
    rating_avg: number;
    prep_time_avg: number;
    distance_km?: number;
    location?: { lat: number; lng: number };
    banner_url?: string;
    logo_url?: string;
    is_busy?: boolean;
    eta_extra_minutes?: number;
  }

  let loading = $state(true);
  let categories = $state<CategoryWithItems[]>([]);
  let restaurant = $state<RestaurantInfo | null>(null);
  let inShopSearch = $state("");
  let activeCategoryTab = $state<string | null>(null);
  let detailItem = $state<MenuItem | null>(null);

  // Active selected addon states per item
  let selectedAddons = $state<Record<string, CartAddon[]>>({});
  let itemQuantities = $state<Record<string, number>>({});
  let specialNotes = $state<Record<string, string>>({});

  let restId = $derived(page.params.id ?? "");

  let deliveryEstimate = $derived(
    getDeliveryEstimate({
      distanceKm: restaurant?.location ? undefined : restaurant?.distance_km,
      merchantLat: restaurant?.location?.lat,
      merchantLng: restaurant?.location?.lng,
      userLat: userLocation.lat,
      userLng: userLocation.lng,
      prepTimeMin: restaurant?.prep_time_avg || 20,
    }),
  );

  function toBengaliNum(num: number | string): string {
    return formatNumber(num);
  }

  function getItemImage(item: MenuItem): string {
    // Only the merchant's own photo; otherwise a neutral placeholder (no stock food photos).
    return item.image_urls?.[0] || PLACEHOLDER_IMG;
  }

  function priceTaka(paisa: number): number {
    return Math.round(paisa / 100);
  }

  function discountPercent(item: MenuItem): number {
    if (!item.compare_at_price || item.compare_at_price <= item.price || item.compare_at_price <= 0) {
      return 0;
    }
    return Math.round(((item.compare_at_price - item.price) / item.compare_at_price) * 100);
  }

  function getFilteredItems(items?: MenuItem[]): MenuItem[] {
    if (!items) return [];
    if (!inShopSearch.trim()) return items;
    const q = inShopSearch.toLowerCase();
    return items.filter(
      (i) =>
        i.name.toLowerCase().includes(q) ||
        (i.description && i.description.toLowerCase().includes(q)),
    );
  }

  function buildMenuCategoryTree(flat: CategoryWithItems[]): CategoryWithItems[] {
    const map = new Map<string, CategoryWithItems>();
    for (const c of flat) {
      map.set(c.id, { ...c, children: [] });
    }
    const roots: CategoryWithItems[] = [];
    for (const c of map.values()) {
      if (c.parent_id && map.has(c.parent_id)) {
        map.get(c.parent_id)!.children!.push(c);
      } else {
        roots.push(c);
      }
    }
    return roots;
  }

  function flattenCategoryTree(tree: CategoryWithItems[], depth = 0): Array<{ cat: CategoryWithItems; depth: number }> {
    const result: Array<{ cat: CategoryWithItems; depth: number }> = [];
    for (const cat of tree) {
      result.push({ cat, depth });
      if (cat.children?.length) {
        result.push(...flattenCategoryTree(cat.children, depth + 1));
      }
    }
    return result;
  }

  let flatCategoriesForRender = $derived(flattenCategoryTree(categories));

  function scrollToCategory(catId: string) {
    activeCategoryTab = catId;
    const el = document.getElementById(`category-${catId}`);
    if (el) {
      const yOffset = -80;
      const y = el.getBoundingClientRect().top + window.pageYOffset + yOffset;
      window.scrollTo({ top: y, behavior: "smooth" });
    }
  }

  async function loadMenu() {
    try {
      loading = true;
      const lat = userLocation.lat;
      const lng = userLocation.lng;
      const [menuRes, nearbyRes] = await Promise.all([
        api
          .get<CategoryWithItems[]>(`/restaurants/${restId}/menu`)
          .catch(() => null),
        api
          .get<
            (RestaurantInfo & { id: string; slug?: string })[]
          >(`/restaurants/nearby?lat=${lat}&lng=${lng}`)
          .catch(() => null),
      ]);

      if (menuRes?.success && menuRes.data) {
        const flat = menuRes.data;
        categories = buildMenuCategoryTree(flat);
        if (categories.length > 0) {
          activeCategoryTab = categories[0].id;
        }
        flat.forEach((c) => {
          c.products?.forEach((i) => {
            itemQuantities[i.id] = 1;
            selectedAddons[i.id] = [];
          });
        });
      }

      if (nearbyRes?.success && nearbyRes.data) {
        const found = nearbyRes.data.find(
          (r) => r.id === restId || r.slug === restId,
        );
        if (found) restaurant = found;
      }
      // fallback: load restaurant directly if not found in nearby
      if (!restaurant) {
        const restRes = await api
          .get<RestaurantInfo & { id: string }>(`/restaurants/${restId}`)
          .catch(() => null);
        if (restRes?.success && restRes.data) restaurant = restRes.data;
      }
      if (restaurant) {
        if (
          restaurant.id &&
          (cart.restaurantId === restId ||
            cart.restaurantId === restaurant.slug)
        ) {
          cart.restaurantId = restaurant.id;
        }
        pixel.trackViewContent({
          id: restaurant.id || restId,
          name: restaurant.business_name,
          category: restaurant.business_type || "restaurant",
        });
      }
    } catch (err) {
      console.warn("loadMenu failed:", err);
    } finally {
      loading = false;
    }
  }

  function toggleAddon(itemId: string, opt: AddonOption) {
    const current = selectedAddons[itemId] || [];
    const exists = current.some((a) => a.id === opt.id);
    if (exists) {
      selectedAddons[itemId] = current.filter((a) => a.id !== opt.id);
    } else {
      selectedAddons[itemId] = [
        ...current,
        { id: opt.id, name: opt.name, price: opt.price },
      ];
    }
  }

  function changeQty(itemId: string, delta: number) {
    const curr = itemQuantities[itemId] || 1;
    const next = Math.max(1, curr + delta);
    itemQuantities = { ...itemQuantities, [itemId]: next };
  }

  const isPharmacy = $derived(restaurant?.business_type === "pharmacy");

  function toggleVariantOption(itemId: string, group: ProductVariantGroup, opt: VariantOption) {
    const current = selectedAddons[itemId] || [];
    const groupOptionIds = new Set((group.options || []).map((o) => o.id));
    let next = current;
    if ((group.max_select || 1) <= 1) {
      next = current.filter((a) => !groupOptionIds.has(a.id));
      next = [...next, { id: opt.id, name: `${group.name}: ${opt.name}`, price: priceTaka(opt.price_modifier || 0) }];
    } else {
      const exists = current.some((a) => a.id === opt.id);
      if (exists) {
        next = current.filter((a) => a.id !== opt.id);
      } else {
        const groupSelectedCount = current.filter((a) => groupOptionIds.has(a.id)).length;
        if (groupSelectedCount >= group.max_select) {
          toast.info(i18n.isBangla ? `সর্বোচ্চ ${group.max_select}টি সিলেক্ট করা যাবে` : `Select up to ${group.max_select}`);
          return;
        }
        next = [...current, { id: opt.id, name: `${group.name}: ${opt.name}`, price: priceTaka(opt.price_modifier || 0) }];
      }
    }
    selectedAddons = { ...selectedAddons, [itemId]: next };
  }

  function toggleProductAddon(itemId: string, addon: ProductAddonItem) {
    const current = selectedAddons[itemId] || [];
    const exists = current.some((a) => a.id === addon.id);
    const next = exists
      ? current.filter((a) => a.id !== addon.id)
      : [...current, { id: addon.id, name: addon.name, price: priceTaka(addon.price || 0), quantity: 1 }];
    selectedAddons = { ...selectedAddons, [itemId]: next };
  }

  function changeAddonQty(itemId: string, addon: ProductAddonItem, delta: number) {
    const current = selectedAddons[itemId] || [];
    const existing = current.find((a) => a.id === addon.id);
    if (!existing) {
      if (delta > 0) {
        selectedAddons = {
          ...selectedAddons,
          [itemId]: [...current, { id: addon.id, name: addon.name, price: priceTaka(addon.price || 0), quantity: 1 }]
        };
      }
      return;
    }
    const nextQty = (existing.quantity ?? 1) + delta;
    if (nextQty <= 0) {
      selectedAddons = {
        ...selectedAddons,
        [itemId]: current.filter((a) => a.id !== addon.id)
      };
      return;
    }
    const maxAllowed = 10;
    const clamped = Math.min(maxAllowed, nextQty);
    selectedAddons = {
      ...selectedAddons,
      [itemId]: current.map((a) => (a.id === addon.id ? { ...a, quantity: clamped } : a))
    };
  }

  function getAddonQty(itemId: string, addonId: string): number {
    const found = (selectedAddons[itemId] || []).find((a) => a.id === addonId);
    return found ? (found.quantity ?? 1) : 0;
  }

  function addonsExtraPrice(itemId: string): number {
    return (selectedAddons[itemId] || []).reduce(
      (sum, a) => sum + (Number(a.price) || 0) * (a.quantity ?? 1),
      0
    );
  }

  async function handleAddToCart(item: MenuItem) {
    if (item.is_available === false) {
      toast.error(t("this_item_is_currently_out_of_stock"));
      return;
    }
    const pricePaisa = item.price;
    const price = priceTaka(pricePaisa);
    const qty = itemQuantities[item.id] || 1;
    const addons = selectedAddons[item.id] || [];

    const activeMerchantId = restaurant?.id || restId;
    const extraPaisa = Math.round(addonsExtraPrice(item.id) * 100);
    const noteText = (specialNotes[item.id] || '').trim();
    const addonSummary = addons
      .map((a) => ((a.quantity ?? 1) > 1 ? `${a.name} ×${a.quantity}` : a.name))
      .join(', ');
    const combinedInstructions = [addonSummary, noteText].filter(Boolean).join(' | ');

    if (groupOrder.isActiveForMerchant(activeMerchantId) && groupOrder.savedSession?.memberId) {
      try {
        await groupOrder.addItem(groupOrder.savedSession.memberId, {
          productId: item.id,
          productName: item.name,
          productNameBn: item.name_bn,
          productImageUrl: item.image_urls?.[0],
          quantity: qty,
          unitPrice: pricePaisa + extraPaisa,
          ...(combinedInstructions ? { specialInstructions: combinedInstructions } : {}),
        });
        toast.success(
          i18n.isBangla
            ? `গ্রুপ অর্ডারে যোগ হয়েছে: ${item.name}`
            : `Added to Group Order: ${item.name}`,
          {
            action: {
              label: i18n.isBangla ? "গ্রুপ দেখুন" : "View Group",
              onClick: () => goto(`/group-orders/${groupOrder.savedSession?.groupId}`),
            },
          }
        );
        itemQuantities = { ...itemQuantities, [item.id]: 1 };
        selectedAddons = { ...selectedAddons, [item.id]: [] };
        specialNotes = { ...specialNotes, [item.id]: '' };
      } catch (e: unknown) {
        toast.error(e instanceof Error ? e.message : "Failed to add to group order");
      }
      return;
    }

    const ok = cart.addItem(
      activeMerchantId,
      restaurant?.business_name || "Restaurant",
      { id: item.id, name: item.name, price, image: item.image_urls?.[0] },
      qty,
      addons,
    );

    if (ok) {
      toast.success(t("added_to_cart_toast", { name: item.name }));
      itemQuantities = { ...itemQuantities, [item.id]: 1 };
      selectedAddons = { ...selectedAddons, [item.id]: [] };
      specialNotes = { ...specialNotes, [item.id]: '' };
    }
  }

  let isFavorite = $state(false);
  let orderMode = $state<"delivery" | "pickup">("delivery");
  let aiReviewSummary = $state<{
    summary: string;
    total_reviews: number;
    positive_count: number;
  } | null>(null);

  async function checkFavoriteStatus(merchantId?: string) {
    const idToCheck = merchantId || restaurant?.id;
    if (!auth.isLoggedIn || !idToCheck) return;
    try {
      const res = await api
        .get<any[]>("/restaurants/favorites")
        .catch(() => null);
      if (res?.success && Array.isArray(res.data)) {
        isFavorite = res.data.some(
          (m: any) => m.id === idToCheck || (m.slug && m.slug === restId),
        );
      }
    } catch {}
  }

  $effect(() => {
    if (auth.isLoggedIn && restaurant?.id) {
      checkFavoriteStatus(restaurant.id);
    }
  });

  async function toggleFavorite() {
    if (!auth.isLoggedIn) {
      toast.error(
        i18n.isBangla
          ? "ফেভারিট করতে অনুগ্রহ করে লগইন করুন"
          : "Please log in to add to favorites",
      );
      return;
    }

    const targetId = restaurant?.id || restId;
    if (!targetId) return;

    try {
      if (isFavorite) {
        await api.delete(`/restaurants/${targetId}/favorite`);
        isFavorite = false;
        toast.info(
          i18n.isBangla
            ? "ফেভারিট তালিকা থেকে সরানো হয়েছে"
            : "Removed from favorites",
        );
      } else {
        await api.post(`/restaurants/${targetId}/favorite`, {});
        isFavorite = true;
        toast.success(
          i18n.isBangla
            ? "ফেভারিট রেস্তোরাঁয় সংরক্ষিত হয়েছে!"
            : "Added to favorites!",
        );
      }
    } catch (err: any) {
      console.error("toggleFavorite failed:", err);
      toast.error(
        err?.message ||
          (i18n.isBangla
            ? "ফেভারিট আপডেট করতে সমস্যা হয়েছে"
            : "Failed to update favorites"),
      );
    }
  }

  let creatingGroupOrder = $state(false);
  async function startGroupOrder() {
    if (!auth.isLoggedIn) {
      toast.error(i18n.isBangla ? "গ্রুপ অর্ডার করতে লগইন করুন" : "Please sign in to start a group order");
      return;
    }
    const merchantId = restaurant?.id || restId;
    if (!merchantId) return;
    creatingGroupOrder = true;
    try {
      const go = await groupOrder.create(merchantId, { orderType: orderMode });
      if (go) goto(`/group-orders/${go.id}`);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : (i18n.isBangla ? "গ্রুপ অর্ডার শুরু করা যায়নি" : "Failed to start group order"));
    } finally {
      creatingGroupOrder = false;
    }
  }

  async function loadAIReviewSummary() {
    try {
      const res = await api.post<{
        summary: string;
        total_reviews: number;
        positive_count: number;
      }>("/ai/review-summary", { merchant_id: restId });
      if (res.success && res.data) aiReviewSummary = res.data;
    } catch {
      // non-blocking
    }
  }

  // Scanning a printed table QR card lands here as ?table=CODE&mode=dine_in
  // (the link shape MerchantGetDineInTables hands merchants). Resolve the code
  // to a table_id, then start (or rejoin) a QR ordering session for that table.
  async function tryStartQrSession() {
    const tableCode = page.url.searchParams.get("table");
    const mode = page.url.searchParams.get("mode");
    if (!tableCode || mode !== "dine_in") return;
    if (!auth.isLoggedIn) {
      goto(`/auth/login?redirect=${encodeURIComponent(page.url.pathname + page.url.search)}`);
      return;
    }
    try {
      const lookup = await api.get<{ table_id: string; qr_ordering_enabled: boolean }>(
        `/dine-in/merchants/${restId}/table-by-code?code=${encodeURIComponent(tableCode)}`,
      );
      if (!lookup.success || !lookup.data) return;
      if (!lookup.data.qr_ordering_enabled) {
        toast.error(
          isBn
            ? "এই রেস্টুরেন্টে QR অর্ডারিং চালু নেই"
            : "QR ordering is not enabled at this restaurant",
        );
        return;
      }
      const started = await api.post<{ session_token: string }>("/dine-in/qr/start", {
        table_id: lookup.data.table_id,
        merchant_id: restId,
      });
      if (started.success && started.data) {
        goto(`/dine-in/qr/${started.data.session_token}`);
      }
    } catch {
      // non-blocking — guest can still browse/order normally if this fails
    }
  }

  onMount(() => {
    loadMenu();
    loadAIReviewSummary();
    tryStartQrSession();
  });
</script>

<svelte:head>
  <title
    >{restaurant?.business_name || t("restaurant_menu")} | {t(
      "app_name",
    )}</title
  >
</svelte:head>

<div class="space-y-6 pb-36 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-5">
  <!-- Top Navigation Header -->
  <div class="flex items-center justify-between gap-4">
    <div class="flex items-center gap-3">
      <a href="/">
        <Button
          variant="outline"
          size="icon"
          class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white h-10 w-10 cursor-pointer shadow-2xs"
        >
          <ArrowLeft class="w-4 h-4" />
        </Button>
      </a>
      <div>
        <h1
          class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
        >
          <span>{restaurant?.business_name || t("restaurant_menu")}</span>
        </h1>
        <p
          class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1"
        >
          <span class="inline-flex items-center gap-1">
            <MapPin class="w-3.5 h-3.5 text-rose-500" />
            <span
              >{restaurant?.full_address ||
                (i18n.locale === "bn"
                  ? "ঢাকা, বাংলাদেশ"
                  : "Dhaka, Bangladesh")}</span
            >
          </span>
          <span
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 font-bold text-[10px]"
          >
            <Navigation class="w-3 h-3" />
            {deliveryEstimate.distanceText}
            {t("away")}
          </span>
          <span
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 font-bold text-[10px]"
          >
            <Clock class="w-3 h-3" />
            {deliveryEstimate.etaText}
          </span>
        </p>
      </div>
    </div>

    {#if cart.totalCount > 0}
      <a href="/cart">
        <Button
          class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2 cursor-pointer"
        >
          <ShoppingBag class="w-4 h-4" />
          <span>{t("cart")} ({toBengaliNum(cart.totalCount)})</span>
        </Button>
      </a>
    {/if}
  </div>

  {#if groupOrder.isActiveForMerchant(restaurant?.id || restId) && groupOrder.savedSession}
    <div class="rounded-2xl bg-gradient-to-r from-emerald-500/15 via-teal-500/10 to-emerald-500/15 border border-emerald-500/35 p-3.5 sm:p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-emerald-500 text-slate-950 flex items-center justify-center font-black shrink-0">
          <Users class="w-4 h-4" />
        </div>
        <div class="min-w-0">
          <p class="text-xs sm:text-sm font-black text-slate-900 dark:text-white">
            {i18n.isBangla
              ? `গ্রুপ অর্ডার অ্যাক্টিভ (#${groupOrder.savedSession.shareCode})`
              : `Group Order Active (#${groupOrder.savedSession.shareCode})`}
          </p>
          <p class="text-[11px] text-slate-600 dark:text-slate-300">
            {i18n.isBangla
              ? `আপনি "${groupOrder.savedSession.memberName}" হিসেবে যেকোনো খাবার যোগ করলে সরাসরি গ্রুপে যুক্ত হবে`
              : `Items you add as "${groupOrder.savedSession.memberName}" go straight into the group cart`}
          </p>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <Button
          size="sm"
          onclick={() => goto(`/group-orders/${groupOrder.savedSession?.groupId}`)}
          class="bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-black text-xs rounded-xl h-9 px-3.5 cursor-pointer"
        >
          {i18n.isBangla ? "গ্রুপ অর্ডারে ফিরুন →" : "Back to Group →"}
        </Button>
        <button
          type="button"
          onclick={() => groupOrder.clearSession()}
          class="px-2.5 py-1.5 rounded-xl text-[11px] font-bold text-slate-500 hover:text-rose-500 cursor-pointer"
        >
          {i18n.isBangla ? "বন্ধ করুন" : "Exit"}
        </button>
      </div>
    </div>
  {/if}

  {#if (restaurant?.id || restId) && !isPharmacy}
    <DineInAndCurbsideCard
      merchantId={restaurant?.id || restId}
      merchantName={restaurant?.business_name || t("restaurant_menu")}
    />
  {/if}

  <!-- Store Banner Card -->
  <div
    class="bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden"
  >
    <!-- Background Glow -->
    <div
      class="absolute -right-20 -bottom-20 w-80 h-80 rounded-full bg-white dark:bg-slate-900/5 blur-3xl pointer-events-none"
    ></div>

    <div
      class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6"
    >
      <div class="space-y-3 max-w-2xl">
        <div
          class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white dark:bg-slate-900/10 backdrop-blur-md text-emerald-400 text-xs font-bold border border-white/10"
        >
          <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"
          ></span>
          <span>{t("open_for_orders")}</span>
        </div>

        <h2 class="text-2xl sm:text-3xl font-black text-white">
          {restaurant?.business_name}
        </h2>
        <p class="text-xs sm:text-sm text-slate-300 leading-relaxed">
          {restaurant?.description}
        </p>

        <div
          class="flex flex-wrap items-center gap-3 text-xs font-semibold pt-1"
        >
          <div
            class="flex items-center gap-1.5 text-amber-400 bg-white dark:bg-slate-900/10 px-3 py-1.5 rounded-xl border border-white/10"
          >
            <Star class="w-3.5 h-3.5 fill-amber-400" />
            <span
              >{restaurant?.rating_avg
                ? `${toBengaliNum(Number(restaurant.rating_avg).toFixed(1))} ${t("rating_label")}`
                : t("no_ratings_yet")}</span
            >
          </div>
          <div
            class="flex items-center gap-1.5 text-slate-200 bg-white dark:bg-slate-900/10 px-3 py-1.5 rounded-xl border border-white/10"
          >
            <Clock class="w-3.5 h-3.5 text-emerald-400" />
            <span>{deliveryEstimate.etaText}</span>
          </div>
          {#if restaurant?.is_busy}
            <div
              class="flex items-center gap-1.5 text-amber-950 bg-amber-400 px-3 py-1.5 rounded-xl font-black"
              role="status"
              title={t("this_store_is_busy_delivery_may_take_a_little_long")}
            >
              <Clock class="w-3.5 h-3.5" />
              <span
                >{i18n.isBangla
                  ? `ব্যস্ত — প্রায় +${toBengaliNum(restaurant.eta_extra_minutes || 15)} মিনিট`
                  : `Busy — about +${restaurant.eta_extra_minutes || 15} min`}</span
              >
            </div>
          {/if}
          <div
            class="flex items-center gap-1.5 text-cyan-200 bg-white dark:bg-slate-900/10 px-3 py-1.5 rounded-xl border border-white/10"
          >
            <Navigation class="w-3.5 h-3.5 text-cyan-400" />
            <span>{deliveryEstimate.distanceText} {t("away")}</span>
          </div>
          <div
            class="flex items-center gap-1.5 text-[#04110D] bg-[#00EB79]/80 px-3 py-1.5 rounded-xl border border-indigo-400/30"
          >
            <ShieldCheck class="w-3.5 h-3.5" />
            <span>{isPharmacy ? (i18n.isBangla ? "১০০% আসল ওষুধ" : "100% Genuine Medicine") : t("halal_highlight")}</span>
          </div>
        </div>
      </div>

      <!-- Order Mode & Favorite Controls -->
      <div class="flex flex-col items-start md:items-end gap-3 shrink-0">
        <div
          class="inline-flex rounded-xl bg-white/10 p-1 border border-white/15"
        >
          <button
            type="button"
            onclick={() => (orderMode = "delivery")}
            class="px-3 py-1.5 rounded-lg text-xs font-bold cursor-pointer {orderMode ===
            'delivery'
              ? 'bg-white text-slate-900'
              : 'text-white/80'}"
            >{i18n.isBangla ? "ডেলিভারি" : "Delivery"}</button
          >
          <button
            type="button"
            onclick={() => (orderMode = "pickup")}
            class="px-3 py-1.5 rounded-lg text-xs font-bold cursor-pointer {orderMode ===
            'pickup'
              ? 'bg-white text-slate-900'
              : 'text-white/80'}"
            >{isPharmacy ? (i18n.isBangla ? "পিকআপ" : "Pickup") : (i18n.isBangla ? "পিকআপ / ডাইন-আউট" : "Pickup / Dine-in")}</button
          >
        </div>
        <button
          type="button"
          onclick={toggleFavorite}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-white/15 hover:bg-white/25 text-white text-xs font-bold border border-white/20 cursor-pointer"
        >
          <Heart
            class="w-4 h-4 {isFavorite
              ? 'fill-rose-500 text-rose-500'
              : 'text-white'}"
          />
          <span
            >{isFavorite
              ? i18n.isBangla
                ? "ফেভারিটে যুক্ত"
                : "Favorited"
              : i18n.isBangla
                ? "ফেভারিট করুন"
                : "Add to Favorites"}</span
          >
        </button>
        <button
          type="button"
          onclick={startGroupOrder}
          disabled={creatingGroupOrder}
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-gradient-to-r from-orange-500/80 to-amber-500/80 hover:from-orange-500 hover:to-amber-500 text-white text-xs font-bold border border-white/20 cursor-pointer disabled:opacity-50"
        >
          {#if creatingGroupOrder}
            <Loader2 class="w-4 h-4 animate-spin" />
          {:else}
            <Users class="w-4 h-4" />
          {/if}
          <span>{i18n.isBangla ? "গ্রুপ অর্ডার" : "Group Order"}</span>
        </button>
      </div>
    </div>

    {#if aiReviewSummary}
      <div
        class="relative z-10 mt-5 p-4 rounded-2xl bg-white/10 backdrop-blur-md border border-white/15 text-xs text-slate-100 flex items-start gap-2.5"
      >
        <Sparkles class="w-4 h-4 text-amber-300 shrink-0 mt-0.5" />
        <div>
          <span class="font-bold text-amber-300"
            >{i18n.isBangla
              ? `AI রিভিউ সামারি (${toBengaliNum(aiReviewSummary.total_reviews)}টি রিভিউ):`
              : `AI Review Summary (${aiReviewSummary.total_reviews} reviews):`}</span
          >
          <span class="ml-1 text-slate-200">{aiReviewSummary.summary}</span>
        </div>
      </div>
    {/if}
  </div>

  <!-- Sticky Sub-Categories & In-Shop Search Navigation Bar -->
  {#if categories.length > 0}
    <div
      class="sticky top-14 sm:top-16 z-20 bg-white dark:bg-slate-900/95 backdrop-blur-md border-y border-slate-200/80 -mx-4 sm:-mx-6 lg:-mx-8 px-4 sm:px-6 lg:px-8 py-3 shadow-2xs"
    >
      <div
        class="max-w-7xl mx-auto flex flex-col sm:flex-row sm:items-center justify-between gap-3"
      >
        <!-- Category Tabs (1-Click Smooth Jump) -->
        <div
          class="flex items-center gap-2 overflow-x-auto no-scrollbar py-0.5"
        >
          {#each flatCategoriesForRender as { cat, depth }}
            {@const itemCount = cat.products?.length || 0}
            {#if itemCount > 0}
              <button
                onclick={() => scrollToCategory(cat.id)}
                class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border flex items-center gap-1.5 {activeCategoryTab ===
                cat.id
                  ? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
                  : 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:bg-slate-800'}"
              >
                {#if depth > 0}
                  <span class="text-[9px] opacity-60">↳</span>
                {/if}
                <span>{cat.name}</span>
                <span
                  class="text-[10px] px-1.5 py-0.2 rounded-full {activeCategoryTab ===
                  cat.id
                    ? 'bg-white dark:bg-slate-900/20 text-white'
                    : 'bg-slate-200 text-slate-600 dark:text-slate-400'}"
                >
                  {toBengaliNum(itemCount)}
                </span>
              </button>
            {/if}
          {/each}
        </div>

        <!-- In-Shop Live Search -->
        <div class="relative w-full sm:w-64 shrink-0">
          <Search
            class="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400 dark:text-slate-500"
          />
          <input
            type="text"
            bind:value={inShopSearch}
            placeholder={t("search_restaurant_menu")}
            class="w-full pl-8 pr-3 py-1.5 text-xs rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:border-[#00EB79] focus:ring-2 focus:ring-[#00EB79]/20 bg-slate-50/80 text-slate-900 dark:text-white transition-all"
          />
        </div>
      </div>
    </div>
  {/if}

  <!-- Menu Categories & Food Items Section with Serial Order -->
  {#if loading}
    <div class="py-24 text-center space-y-3">
      <div
        class="w-8 h-8 border-3 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"
      ></div>
      <p class="text-xs text-slate-500 dark:text-slate-400 font-medium">
        {t("menu_loading")}
      </p>
    </div>
  {:else if flatCategoriesForRender.length > 0}
    <div class="space-y-10">
      {#each flatCategoriesForRender as { cat: category, depth }}
        {@const filteredItems = getFilteredItems(category.products)}
        {#if filteredItems.length > 0}
          <div id="category-{category.id}" class="scroll-mt-24 {depth > 0 ? 'ml-4 pl-4 border-l-2 border-slate-200/60 dark:border-slate-700/40 space-y-3' : 'space-y-4'}">
            <!-- Category Title Header with Counter -->
            <div
              class="flex items-center justify-between {depth === 0 ? 'border-b border-slate-200/80 pb-3' : 'pb-2'}"
            >
              <div class="flex items-center gap-2.5">
                <UtensilsCrossed class="w-4 h-4 text-[#00EB79] {depth > 0 ? 'w-3.5 h-3.5' : ''}" />
                <h3 class="{depth === 0 ? 'text-lg' : 'text-base'} font-black text-slate-900 dark:text-white">
                  {category.name}
                </h3>
              </div>
              <Badge
                variant="outline"
                class="border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 text-xs font-bold"
              >
                {t("products_count", {
                  count: toBengaliNum(filteredItems.length),
                })}
              </Badge>
            </div>

            <!-- Grid of Items in Serial Order (#১, #২, #৩...) -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
              {#each filteredItems as item, idx}
                {@const finalPrice = priceTaka(item.price)}
                {@const qty = itemQuantities[item.id] || 1}
                {@const dishImg = getItemImage(item)}

                <Card
                  class="rounded-2xl border-slate-200/80 shadow-2xs bg-white dark:bg-slate-900 hover:border-[#00EB79]/40 hover:shadow-md transition-all overflow-hidden flex flex-col justify-between group {item.is_available ===
                  false
                    ? 'opacity-60 grayscale'
                    : ''}"
                >
                  <CardContent class="p-4 sm:p-5 space-y-3.5">
                    <!-- Top Row: Thumbnail + Serial + Info + Price -->
                    <div class="flex items-start gap-3.5">
                      <!-- Dish Image with Serial Badge -->
                      <button
                        type="button"
                        onclick={() => (detailItem = item)}
                        class="relative w-20 h-20 sm:w-24 sm:h-24 rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800 shrink-0 border border-slate-200/80 cursor-pointer text-left"
                        title={t("view_details_165")}
                      >
                        <img
                          src={dishImg}
                          alt={item.name}
                          class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                        />
                        <!-- Serial Number Badge -->
                        <div class="absolute top-1 left-1 z-10">
                          <div
                            class="px-1.5 py-0.5 rounded-md bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-[10px] font-black tracking-wide shadow-xs"
                          >
                            #{toBengaliNum(idx + 1)}
                          </div>
                        </div>
                      </button>

                      <!-- Dish Info & Pricing -->
                      <div class="flex-1 min-w-0">
                        <div class="flex items-start justify-between gap-2">
                          <div>
                            <div class="flex items-center gap-1.5 flex-wrap">
                              <button
                                type="button"
                                onclick={() => (detailItem = item)}
                                class="text-left cursor-pointer"
                              >
                                <h4
                                  class="font-bold text-slate-900 dark:text-white text-sm group-hover:text-[#00EB79] transition-colors leading-snug"
                                >
                                  {item.name}
                                </h4>
                              </button>
                              {#if (item as any).food_type === "VEG"}
                                <Badge
                                  class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[9px] px-1.5 py-0"
                                  >VEG</Badge
                                >
                              {:else}
                                <Badge
                                  class="bg-violet-50 text-[#00EB79] border-violet-200 text-[9px] px-1.5 py-0"
                                  >HALAL</Badge
                                >
                              {/if}
                              {#if item.is_global_shippable}
                                <Badge
                                  class="bg-indigo-500/15 text-indigo-700 dark:text-indigo-400 border-indigo-500/30 text-[9px] px-2 py-0.5 font-black inline-flex items-center gap-1 shadow-2xs"
                                >
                                  <Globe class="w-2.5 h-2.5" />
                                  <span>{isBn ? 'গ্লোবাল শিপিং' : 'Worldwide Shipping'}</span>
                                </Badge>
                                {#if item.shipping_category === 'frozen'}
                                  <Badge class="bg-sky-500/15 text-sky-700 dark:text-sky-300 border-sky-500/30 text-[9px] px-1.5 py-0 inline-flex items-center gap-1">
                                    <Snowflake class="w-2.5 h-2.5" />
                                    <span>{isBn ? 'ফ্রোজেন' : 'Frozen'}</span>
                                  </Badge>
                                {:else if item.shipping_category === 'dry'}
                                  <Badge class="bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-500/30 text-[9px] px-1.5 py-0 inline-flex items-center gap-1">
                                    <Wheat class="w-2.5 h-2.5" />
                                    <span>{isBn ? 'ড্রাই / শুকনো' : 'Dry'}</span>
                                  </Badge>
                                {/if}
                              {/if}
                            </div>
                            <p
                              class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 line-clamp-2 leading-relaxed"
                            >
                              {item.description}
                            </p>
                            {#if item.description || item.name}
                              <div class="mt-1.5">
                                <AITranslateBox text={item.description ? `${item.name}: ${item.description}` : item.name} compact />
                              </div>
                            {/if}
                            <!-- Product Location Distance & Estimated Delivery Time -->
                            <div
                              class="flex flex-wrap items-center gap-1.5 mt-2"
                            >
                              {#if item.is_global_shippable}
                                <span
                                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-indigo-50 dark:bg-indigo-950/40 text-indigo-700 dark:text-indigo-300 border border-indigo-200/70 dark:border-indigo-800/50 text-[10px] font-bold"
                                >
                                  <Plane class="w-3 h-3 shrink-0" />
                                  <span>{isBn ? 'আন্তর্জাতিক ডেলিভারি' : 'International Shipping'}</span>
                                </span>
                                {#if item.shelf_life_days}
                                  <span
                                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-300 text-[10px] font-semibold"
                                  >
                                    <Clock class="w-3 h-3 shrink-0" />
                                    <span>{item.shelf_life_days} {isBn ? 'দিন স্থায়িত্ব' : 'days shelf life'}</span>
                                  </span>
                                {/if}
                              {:else}
                                <span
                                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 border border-cyan-200/70 dark:border-cyan-800/50 text-[10px] font-bold"
                                >
                                  <MapPin class="w-3 h-3 shrink-0" />
                                  <span
                                    >{deliveryEstimate.distanceText}
                                    {t("away")}</span
                                  >
                                </span>
                                <span
                                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-800/50 text-[10px] font-bold"
                                >
                                  <Clock class="w-3 h-3 shrink-0" />
                                  <span>{deliveryEstimate.etaText}</span>
                                </span>
                              {/if}
                            </div>
                          </div>

                          <!-- Price Display -->
                          <div class="text-right shrink-0">
                            <div
                              class="text-base font-black text-slate-900 dark:text-white"
                            >
                              {formatPrice(finalPrice)}
                            </div>
                            {#if item.is_global_shippable && item.global_price}
                              <div
                                class="text-[11px] font-bold text-indigo-600 dark:text-indigo-400"
                              >
                                (${(item.global_price / 100).toFixed(2)} USD)
                              </div>
                            {/if}
                            {#if item.compare_at_price && item.compare_at_price > item.price}
                              {@const offPct = discountPercent(item)}
                              <div class="flex items-center justify-end gap-1.5 mt-0.5 flex-wrap">
                                <span
                                  class="text-[11px] text-slate-400 dark:text-slate-500 line-through"
                                >
                                  {formatPrice(priceTaka(item.compare_at_price))}
                                </span>
                                {#if offPct > 0}
                                  <span class="px-1.5 py-0.5 rounded-md bg-rose-500/15 text-rose-600 dark:text-rose-400 text-[10px] font-black">
                                    {offPct}% OFF
                                  </span>
                                {/if}
                              </div>
                            {/if}
                            {#if item.discount_reason}
                              <div class="mt-1 flex justify-end">
                                <span class="px-1.5 py-0.5 rounded-md bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/25 text-[10px] font-bold">
                                  {item.discount_reason}
                                </span>
                              </div>
                            {/if}
                          </div>
                        </div>
                      </div>
                    </div>

                    <!-- Addon Groups if available -->
                    {#if item.addon_groups && item.addon_groups.length > 0}
                      <div
                        class="pt-2.5 border-t border-slate-100 dark:border-slate-800 space-y-2"
                      >
                        {#each item.addon_groups as group}
                          <div>
                            <div
                              class="text-[11px] font-bold text-slate-700 dark:text-slate-300 flex items-center justify-between"
                            >
                              <span>{group.name}:</span>
                              <span
                                class="text-slate-400 dark:text-slate-500 font-normal text-[10px]"
                                >{t("customizable_addon")}</span
                              >
                            </div>
                            <div
                              class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 mt-1.5"
                            >
                              {#each group.options as opt}
                                {@const isSelected = (
                                  selectedAddons[item.id] || []
                                ).some((a) => a.id === opt.id)}
                                <button
                                  type="button"
                                  onclick={() => toggleAddon(item.id, opt)}
                                  class="p-1.5 rounded-lg text-[11px] font-semibold transition-all border text-left flex items-center justify-between cursor-pointer {isSelected
                                    ? 'bg-violet-50 border-[#00EB79] text-[#00EB79]'
                                    : 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:bg-slate-800'}"
                                >
                                  <span class="truncate">{opt.name}</span>
                                  <span
                                    class="font-bold shrink-0 ml-1 text-[10px]"
                                    >+{formatPrice(opt.price)}</span
                                  >
                                </button>
                              {/each}
                            </div>
                          </div>
                        {/each}
                      </div>
                    {/if}

                    <!-- Quantity Stepper & Add to Cart Controls -->
                    <div
                      class="pt-2.5 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3"
                    >
                      <!-- Quantity Stepper -->
                      <div
                        class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl"
                      >
                        <button
                          type="button"
                          onclick={() => changeQty(item.id, -1)}
                          class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 transition-colors shadow-2xs font-bold cursor-pointer"
                        >
                          <Minus class="w-3 h-3" />
                        </button>
                        <span
                          class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white"
                          >{toBengaliNum(qty)}</span
                        >
                        <button
                          type="button"
                          onclick={() => changeQty(item.id, 1)}
                          class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 transition-colors shadow-2xs font-bold cursor-pointer"
                        >
                          <Plus class="w-3 h-3" />
                        </button>
                      </div>

                      <!-- Add to Cart Button -->
                      <Button
                        class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold h-9 px-4 shadow-sm flex items-center gap-1.5 cursor-pointer active:scale-95 transition-all"
                        onclick={() => handleAddToCart(item)}
                        disabled={item.is_available === false}
                      >
                        <Plus class="w-3.5 h-3.5" />
                        <span
                          >{item.is_available === false
                            ? t("out_of_stock")
                            : `${t("add_to_cart")} • ${formatPrice((finalPrice + addonsExtraPrice(item.id)) * qty)}`}</span
                        >
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              {/each}
            </div>
          </div>
        {/if}
      {/each}
    </div>
  {:else}
    <div
      class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 text-slate-500 dark:text-slate-400"
    >
      {t("menu_preparing")}
    </div>
  {/if}

  <!-- Product Quick Detail Modal with Distance & ETA Breakdown -->
  {#if detailItem}
    {@const modalItem = detailItem}
    {@const modalPrice = priceTaka(modalItem.price)}
    {@const modalQty = itemQuantities[modalItem.id] || 1}
    <div
      class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-sm flex items-end sm:items-center justify-center p-0 sm:p-4"
      role="dialog"
      aria-modal="true"
      onclick={() => (detailItem = null)}
      onkeydown={(e) => {
        if (e.key === "Escape") detailItem = null;
      }}
    >
      <div
        class="bg-white dark:bg-slate-900 rounded-t-3xl sm:rounded-3xl max-w-md w-full max-h-[92vh] sm:max-h-[90vh] overflow-hidden shadow-2xl border border-slate-200 dark:border-slate-800 flex flex-col"
        onclick={(e) => e.stopPropagation()}
        role="document"
      >
        <div class="relative h-44 sm:h-52 bg-slate-100 dark:bg-slate-800 shrink-0">
          <img
            src={getItemImage(modalItem)}
            alt={modalItem.name}
            class="w-full h-full object-cover"
          />
          <button
            type="button"
            onclick={() => (detailItem = null)}
            class="absolute top-3 right-3 w-8 h-8 rounded-full bg-slate-950/70 text-white flex items-center justify-center hover:bg-slate-950 cursor-pointer"
            aria-label="Close"
          >
            <X class="w-4 h-4" />
          </button>
          <div class="absolute bottom-3 left-3 flex items-center gap-2">
            <span
              class="px-2.5 py-1 rounded-full bg-slate-950/80 backdrop-blur-md text-cyan-300 text-xs font-bold flex items-center gap-1"
            >
              <Navigation class="w-3.5 h-3.5" />
              {deliveryEstimate.distanceText}
              {t("away")}
            </span>
            <span
              class="px-2.5 py-1 rounded-full bg-slate-950/80 backdrop-blur-md text-emerald-300 text-xs font-bold flex items-center gap-1"
            >
              <Clock class="w-3.5 h-3.5" />
              {deliveryEstimate.etaText}
            </span>
          </div>
        </div>

        <div class="p-4 sm:p-5 space-y-4 overflow-y-auto overscroll-contain">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3
                class="text-lg font-black text-slate-900 dark:text-white leading-snug"
              >
                {modalItem.name}
              </h3>
              <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                {modalItem.description}
              </p>
            </div>
            <div class="text-right shrink-0">
              <div class="text-lg font-black text-[#00EB79]">
                {formatPrice(modalPrice)}
              </div>
              {#if modalItem.compare_at_price && modalItem.compare_at_price > modalItem.price}
                {@const modalOffPct = discountPercent(modalItem)}
                <div class="flex items-center justify-end gap-1.5 mt-0.5">
                  <span class="text-xs text-slate-400 line-through">
                    {formatPrice(priceTaka(modalItem.compare_at_price))}
                  </span>
                  {#if modalOffPct > 0}
                    <span class="px-1.5 py-0.5 rounded-md bg-rose-500/15 text-rose-600 dark:text-rose-400 text-[10px] font-black">
                      {modalOffPct}% OFF
                    </span>
                  {/if}
                </div>
              {/if}
              {#if modalItem.discount_reason}
                <div class="mt-1 flex justify-end">
                  <span class="px-1.5 py-0.5 rounded-md bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/25 text-[10px] font-bold">
                    {modalItem.discount_reason}
                  </span>
                </div>
              {/if}
            </div>
          </div>

          {#if (modalItem.variants?.length ?? 0) > 0 || (modalItem.addons?.length ?? 0) > 0}
            <div class="space-y-4 rounded-2xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-3.5">
              {#each modalItem.variants ?? [] as vg (vg.id)}
                <div class="space-y-2">
                  <div class="flex items-center justify-between text-xs font-bold text-slate-800 dark:text-slate-200">
                    <span>{i18n.isBangla ? (vg.name_bn || vg.name) : vg.name}</span>
                    {#if vg.is_required}
                      <span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">{i18n.isBangla ? 'বাধ্যতামূলক' : 'Required'}</span>
                    {/if}
                  </div>
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                    {#each vg.options ?? [] as opt (opt.id)}
                      {@const active = (selectedAddons[modalItem.id] || []).some((a) => a.id === opt.id)}
                      <button
                        type="button"
                        onclick={() => toggleVariantOption(modalItem.id, vg, opt)}
                        class="flex items-center gap-2.5 p-2 rounded-xl border text-left cursor-pointer transition-all {active
                          ? 'bg-[#00EB79]/15 border-[#00EB79] ring-1 ring-[#00EB79] text-slate-900 dark:text-white'
                          : 'bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-400'}"
                      >
                        {#if opt.image_url}
                          <img src={opt.image_url} alt={opt.name} class="w-10 h-10 rounded-lg object-cover shrink-0 border border-black/10" />
                        {:else}
                          <div class="w-10 h-10 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0 text-xs font-black text-slate-400">
                            {opt.name.slice(0, 2).toUpperCase()}
                          </div>
                        {/if}
                        <div class="flex-1 min-w-0">
                          <div class="text-xs font-bold truncate">{i18n.isBangla ? (opt.name_bn || opt.name) : opt.name}</div>
                          <div class="text-[11px] font-mono {active ? 'text-emerald-600 dark:text-[#00EB79] font-bold' : 'text-slate-400'}">
                            {(opt.price_modifier || 0) > 0 ? `+${formatPrice(priceTaka(opt.price_modifier))}` : (i18n.isBangla ? 'ফ্রি' : 'Included')}
                          </div>
                        </div>
                      </button>
                    {/each}
                  </div>
                </div>
              {/each}

              {#if (modalItem.addons?.length ?? 0) > 0}
                <div class="space-y-2 pt-2 border-t border-slate-200/80 dark:border-slate-700">
                  <div class="flex items-center justify-between">
                    <span class="text-xs font-bold text-slate-800 dark:text-slate-200">
                      {i18n.isBangla ? 'এক্সট্রা অ্যাড-অন' : 'Extra Add-ons'}
                    </span>
                    <span class="text-[10px] text-slate-400">
                      {i18n.isBangla ? 'সংখ্যা বাড়াতে পারবেন' : 'Tap to add & adjust qty'}
                    </span>
                  </div>
                  <div class="grid grid-cols-1 gap-2">
                    {#each modalItem.addons ?? [] as ad (ad.id)}
                      {@const adQty = getAddonQty(modalItem.id, ad.id)}
                      {@const active = adQty > 0}
                      <div
                        class="flex items-center justify-between gap-2.5 p-2 rounded-xl border transition-all {active
                          ? 'bg-[#5B4DFF]/15 border-[#5B4DFF] ring-1 ring-[#5B4DFF] text-slate-900 dark:text-white'
                          : 'bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
                      >
                        <button
                          type="button"
                          onclick={() => toggleProductAddon(modalItem.id, ad)}
                          class="flex items-center gap-2.5 flex-1 min-w-0 text-left cursor-pointer"
                        >
                          {#if ad.image_url}
                            <img src={ad.image_url} alt={ad.name} class="w-10 h-10 rounded-lg object-cover shrink-0 border border-black/10" />
                          {:else}
                            <div class="w-10 h-10 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0 text-xs font-black text-slate-400">
                              +
                            </div>
                          {/if}
                          <div class="flex-1 min-w-0">
                            <div class="text-xs font-bold truncate">{i18n.isBangla ? (ad.name_bn || ad.name) : ad.name}</div>
                            <div class="text-[11px] font-mono {active ? 'text-[#5B4DFF] dark:text-indigo-300 font-bold' : 'text-slate-400'}">
                              +{formatPrice(priceTaka(ad.price))}
                            </div>
                          </div>
                        </button>

                        <div class="flex items-center gap-1 shrink-0 bg-slate-100 dark:bg-slate-800 p-1 rounded-lg">
                          {#if active}
                            <button
                              type="button"
                              onclick={() => changeAddonQty(modalItem.id, ad, -1)}
                              class="w-6 h-6 rounded-md bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
                              aria-label="Decrease addon"
                            >
                              <Minus class="w-3 h-3" />
                            </button>
                            <span class="w-5 text-center text-xs font-black">{toBengaliNum(adQty)}</span>
                          {/if}
                          <button
                            type="button"
                            onclick={() => changeAddonQty(modalItem.id, ad, 1)}
                            class="w-6 h-6 rounded-md bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-200 cursor-pointer"
                            aria-label="Increase addon"
                          >
                            <Plus class="w-3 h-3" />
                          </button>
                        </div>
                      </div>
                    {/each}
                  </div>
                </div>
              {/if}

              <!-- Optional Special Instructions -->
              <div class="pt-2 border-t border-slate-200/80 dark:border-slate-700">
                <label for="modal-special-note" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
                  {i18n.isBangla ? 'বিশেষ নির্দেশনা (ঐচ্ছিক)' : 'Special Instructions (Optional)'}
                </label>
                <input
                  id="modal-special-note"
                  type="text"
                  maxlength="160"
                  value={specialNotes[modalItem.id] || ''}
                  oninput={(e) => {
                    specialNotes = { ...specialNotes, [modalItem.id]: (e.target as HTMLInputElement).value };
                  }}
                  placeholder={i18n.isBangla ? 'যেমন: কম ঝাল, আলাদা সস...' : 'e.g. Less spicy, extra sauce on side...'}
                  class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/40"
                />
              </div>
            </div>
          {/if}

          <!-- Distance & Delivery Time Breakdown Card -->
          <div
            class="rounded-2xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200/80 dark:border-slate-700 p-3.5 space-y-2.5"
          >
            <div class="flex items-center justify-between text-xs">
              <span
                class="text-slate-500 dark:text-slate-400 flex items-center gap-1.5"
              >
                <MapPin class="w-3.5 h-3.5 text-rose-500" />
                {t("distance")}
              </span>
              <span class="font-bold text-slate-900 dark:text-white">
                {deliveryEstimate.distanceText} ({userLocation.areaName})
              </span>
            </div>
            <div class="flex items-center justify-between text-xs">
              <span
                class="text-slate-500 dark:text-slate-400 flex items-center gap-1.5"
              >
                <Store class="w-3.5 h-3.5 text-[#00EB79]" />
                {t("store_location")}
              </span>
              <span
                class="font-semibold text-slate-700 dark:text-slate-300 truncate max-w-[200px]"
              >
                {restaurant?.full_address || restaurant?.business_name}
              </span>
            </div>
            <div
              class="flex items-center justify-between text-xs pt-2 border-t border-slate-200 dark:border-slate-700"
            >
              <span
                class="text-slate-500 dark:text-slate-400 flex items-center gap-1.5"
              >
                <Clock class="w-3.5 h-3.5 text-emerald-500" />
                {t("estimated_delivery")}
              </span>
              <span class="font-black text-emerald-600 dark:text-emerald-400">
                {deliveryEstimate.etaText}
              </span>
            </div>
            <p class="text-[10px] text-slate-400 dark:text-slate-500">
              {i18n.isBangla
                ? `প্রস্তুতি ~${toBengaliNum(deliveryEstimate.prepTimeMin)} মি. + ডেলিভারি যাতায়াত ~${toBengaliNum(deliveryEstimate.travelTimeMin)} মি.`
                : `Prep ~${deliveryEstimate.prepTimeMin} min + Transit ~${deliveryEstimate.travelTimeMin} min`}
            </p>
          </div>

        </div>

        <div class="shrink-0 p-4 sm:p-5 pt-2 border-t border-slate-200/80 dark:border-slate-700/80 bg-white dark:bg-slate-900">
          <div class="flex items-center justify-between gap-3">
            <div
              class="flex items-center gap-2 bg-slate-100 dark:bg-slate-800 p-1.5 rounded-xl"
            >
              <button
                type="button"
                onclick={() => changeQty(modalItem.id, -1)}
                class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 font-bold cursor-pointer"
              >
                <Minus class="w-3.5 h-3.5" />
              </button>
              <span
                class="w-6 text-center text-sm font-black text-slate-900 dark:text-white"
                >{toBengaliNum(modalQty)}</span
              >
              <button
                type="button"
                onclick={() => changeQty(modalItem.id, 1)}
                class="w-7 h-7 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 font-bold cursor-pointer"
              >
                <Plus class="w-3.5 h-3.5" />
              </button>
            </div>
            <Button
              class="flex-1 bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold h-10 shadow-sm cursor-pointer"
              onclick={() => {
                handleAddToCart(modalItem);
                detailItem = null;
              }}
              disabled={modalItem.is_available === false}
            >
              <Plus class="w-4 h-4 mr-1" />
              {t("add_to_cart")} • {formatPrice((modalPrice + addonsExtraPrice(modalItem.id)) * modalQty)}
            </Button>
          </div>
        </div>
      </div>
    </div>
  {/if}

</div>
