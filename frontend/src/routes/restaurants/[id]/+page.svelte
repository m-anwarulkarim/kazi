<script lang="ts">
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import RestaurantCompactHero from "./_components/RestaurantCompactHero.svelte";
  import RestaurantInfoDrawer from "./_components/RestaurantInfoDrawer.svelte";
  import StoreVoucherNudge from "$lib/components/shared/StoreVoucherNudge.svelte";
  import SpiceLevelBadge from "$lib/components/shared/SpiceLevelBadge.svelte";
  import AITranslateBox from "$lib/components/ai/AITranslateBox.svelte";
  import SearchField from "$lib/components/shared/search-field.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { callStore } from "$lib/stores/call.svelte";
  import { cart, type CartAddon, type CartItemModifier } from "$lib/stores/cart.svelte";
  import { isFoodVertical } from "$lib/utils/food-vertical";
  import ItemModifierModal, { type ModifierGroup } from "$lib/components/checkout/ItemModifierModal.svelte";
  import ProductImageGallery from "$lib/components/shared/ProductImageGallery.svelte";
  import StoreReelsStrip from "$lib/components/shared/StoreReelsStrip.svelte";
  import SeoHead from "$lib/components/shared/SeoHead.svelte";
  import {
    formatTierCompactBadge,
    formatTierRewardLabel,
    isTierScheduleActive,
    normalizeDiscountTiers,
    type ProductDiscountMode,
    type ProductDiscountTier
  } from "$lib/utils/product-tiers";
  import { groupOrder } from "$lib/stores/group-order.svelte";
  import { country } from "$lib/stores/country.svelte";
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
    AlertTriangle,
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
    Phone,
  } from "lucide-svelte";

  let isBn = $derived(i18n.isBangla);
  let canPreorderCall = $state(false);
  let infoDrawerOpen = $state(false);
  let bookingEnabled = $state(false);
  let hasFloorPlan = $state(false);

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
    name_bn?: string;
    is_global_shippable?: boolean;
    shipping_category?: string;
    global_price?: number;
    id: string;
    merchant_id: string;
    category_id: string;
    name: string;
    short_name?: string;
    description: string;
    ai_description?: string;
    spice_level?: string;
    allergens?: string[];
    dietary_tags?: string[];
    unit?: string;
    unit_value?: number;
    global_currency?: string;
    price: number;
    currency?: string;
    compare_at_price?: number;
    discount_mode?: ProductDiscountMode;
    discount_tiers?: ProductDiscountTier[] | string | null;
    discount_starts_at?: string | null;
    discount_ends_at?: string | null;
    discount_reason?: string;
    image_urls?: string[];
    is_available: boolean;
    addon_groups?: AddonGroup[];
    variants?: ProductVariantGroup[];
    addons?: ProductAddonItem[];
    /** Unified modifier shape (replaces the three legacy ones above where a store has migrated). */
    modifier_groups?: ModifierGroup[];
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
    status?: string;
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
    cover_image_url?: string;
    cover_image?: string;
    banner_url?: string;
    logo_url?: string;
    logo?: string;
    is_busy?: boolean;
    eta_extra_minutes?: number;
    currency?: string;
    country_id?: string;
    country?: { currency?: string; currency_code?: string; code?: string };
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

  // Unified modifier-modal state -- scoped to whichever item's modal is currently open
  // (only one can be open at a time), reset whenever `detailItem` changes.
  let modalModifierSelections = $state<Record<string, string[]>>({});
  let modalModifierValid = $state(true);
  let modalModifierExtraPrice = $state(0);
  let modifierSeededForItem = $state<string | null>(null);
  $effect(() => {
    if (detailItem?.id !== modifierSeededForItem) {
      modifierSeededForItem = detailItem?.id ?? null;
      modalModifierSelections = {};
      modalModifierValid = true;
      modalModifierExtraPrice = 0;
    }
  });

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
    return Math.round(paisa) / 100;
  }

  function itemCurrency(item?: MenuItem | null): string {
    return (
      item?.currency ||
      restaurant?.currency ||
      restaurant?.country?.currency ||
      restaurant?.country?.currency_code ||
      country.current.currency
    );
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
      const [menuRes, restRes] = await Promise.all([
        api
          .get<CategoryWithItems[]>(`/restaurants/${restId}/menu`)
          .catch(() => null),
        api
          .get<RestaurantInfo & { id: string }>(`/restaurants/${restId}`)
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

      if (restRes?.success && restRes.data) {
        restaurant = restRes.data;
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
          toast.info(t('ui_select_up_to', { p0: group.max_select }));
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
    const addonSum = (selectedAddons[itemId] || []).reduce(
      (sum, a) => sum + (Number(a.price) || 0) * (a.quantity ?? 1),
      0
    );
    // The unified modifier modal's own running total only applies to whichever item's modal
    // is currently open (there's only ever one at a time).
    const modSum = detailItem?.id === itemId ? modalModifierExtraPrice : 0;
    return addonSum + modSum;
  }

  /** Builds the structured CartItemModifier[] from the modifier modal's current selections. */
  function buildCartModifiers(item: MenuItem): CartItemModifier[] {
    if (!item.modifier_groups?.length) return [];
    const out: CartItemModifier[] = [];
    for (const g of item.modifier_groups) {
      const optionIds = modalModifierSelections[g.id] ?? [];
      if (optionIds.length === 0) continue;
      const options = optionIds
        .map((id) => g.options.find((o) => o.id === id))
        .filter((o): o is NonNullable<typeof o> => Boolean(o))
        .map((o) => ({ id: o.id, name: o.name, price: priceTaka(o.price_delta ?? o.price ?? 0) }));
      out.push({ group_id: g.id, group_name: g.name, option_ids: optionIds, options });
    }
    return out;
  }

  async function handleAddToCart(item: MenuItem) {
    if (item.is_available === false) {
      toast.error(t("this_item_is_currently_out_of_stock"));
      return;
    }
    if (
      item.modifier_groups?.some((g) => g.is_mandatory || (g.min_select ?? 0) > 0) ||
      item.variants?.some((v) => v.is_required)
    ) {
      void goto(`/products/${item.id}`);
      return;
    }
    if (item.modifier_groups?.length && detailItem?.id === item.id && !modalModifierValid) {
      toast.error(t("ui_please_select_the_required_options"));
      return;
    }
    const pricePaisa = item.price;
    const price = priceTaka(pricePaisa);
    const qty = itemQuantities[item.id] || 1;
    const addons = selectedAddons[item.id] || [];
    const modifiers = detailItem?.id === item.id ? buildCartModifiers(item) : [];

    const activeMerchantId = restaurant?.id || restId;
    const extraPaisa = Math.round(addonsExtraPrice(item.id) * 100);
    const noteText = (specialNotes[item.id] || '').trim();
    const addonSummary = addons
      .map((a) => ((a.quantity ?? 1) > 1 ? `${a.name} ×${a.quantity}` : a.name))
      .join(', ');
    const modifierSummary = modifiers
      .flatMap((m) => m.options.map((o) => o.name))
      .join(', ');
    const combinedInstructions = [addonSummary, modifierSummary, noteText].filter(Boolean).join(' | ');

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
          t('ui_added_to_group_order', { p0: item.name }),
          {
            action: {
              label: t('ui_view_group'),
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

    const itemCountryId = restaurant?.country_id ?? country.countryId;
    if (cart.isCrossCountryAddition(itemCountryId)) {
      toast.error(t('ui_your_cart_has_items_from_another_country'), {
        action: {
          label: t('ui_clear_cart'),
          onClick: () => {
            cart.clearForNewCountry(itemCountryId!, country.code, userLocation.zoneId);
            void handleAddToCart(item);
          },
        },
      });
      return;
    }

    const normTiers = normalizeDiscountTiers(item.discount_mode, item.discount_tiers).tiers;
    const ok = cart.addItem(
      activeMerchantId,
      restaurant?.business_name || "Restaurant",
      {
        id: item.id,
        name: item.name,
        price,
        image: item.image_urls?.[0],
        currency: itemCurrency(item),
        unit: item.unit || undefined,
        discount_mode: item.discount_mode,
        discount_tiers: normTiers,
        discount_starts_at: item.discount_starts_at ?? null,
        discount_ends_at: item.discount_ends_at ?? null
      },
      qty,
      addons,
      modifiers,
      itemCountryId,
      country.code,
      userLocation.zoneId,
      isFoodVertical(restaurant?.business_type),
    );

    if (ok) {
      toast.success(t("added_to_cart_toast", { name: item.name }));
      itemQuantities = { ...itemQuantities, [item.id]: 1 };
      selectedAddons = { ...selectedAddons, [item.id]: [] };
      specialNotes = { ...specialNotes, [item.id]: '' };
      modalModifierSelections = {};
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

  $effect(() => {
    const mid = restaurant?.id;
    if (mid) {
      callStore.refreshPolicy(mid).then((pol) => {
        canPreorderCall = Boolean(pol?.merchant_policy?.can_preorder_call);
      });
    }
  });

  async function toggleFavorite() {
    if (!auth.isLoggedIn) {
      toast.error(
        t('ui_please_log_in_to_add_to_favorites'),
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
          t('ui_removed_from_favorites'),
        );
      } else {
        await api.post(`/restaurants/${targetId}/favorite`, {});
        isFavorite = true;
        toast.success(
          t('ui_added_to_favorites'),
        );
      }
    } catch (err: any) {
      console.error("toggleFavorite failed:", err);
      toast.error(
        err?.message ||
          (t('ui_failed_to_update_favorites')),
      );
    }
  }

  let creatingGroupOrder = $state(false);
  async function startGroupOrder() {
    const merchantId = restaurant?.id || restId;
    if (!merchantId) return;
    creatingGroupOrder = true;
    try {
      const go = await groupOrder.create(merchantId, { orderType: orderMode });
      if (go) goto(`/group-orders/${go.id}`);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : (t('ui_failed_to_start_group_order')));
    } finally {
      creatingGroupOrder = false;
    }
  }

  async function loadAIReviewSummary() {
    const targetId = restaurant?.id || restId;
    if (!targetId) return;
    try {
      const res = await api.post<{
        summary: string;
        total_reviews: number;
        positive_count: number;
      }>("/ai/review-summary", { merchant_id: targetId });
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
          t('ui_qr_ordering_is_not_enabled_at_this_restaur'),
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

  let seoMeta = $derived.by(() => {
    const appName = t("app_name");
    const itemAny = detailItem as any;
    const activeCat: any = activeCategoryTab
      ? categories.find((c) => c.id === activeCategoryTab)
      : null;
    const restAny = restaurant as any;
    const storeTitle = restaurant?.business_name || t("restaurant_menu");

    const title =
      (itemAny?.meta_title && String(itemAny.meta_title).trim()) ||
      (detailItem ? `${detailItem.name} — ${storeTitle} | ${appName}` : "") ||
      (activeCat?.meta_title && String(activeCat.meta_title).trim()) ||
      (activeCat ? `${activeCat.name} — ${storeTitle} | ${appName}` : "") ||
      (restAny?.meta_title && String(restAny.meta_title).trim()) ||
      `${storeTitle} | ${appName}`;

    const description =
      (itemAny?.meta_description && String(itemAny.meta_description).trim()) ||
      (detailItem?.description && String(detailItem.description).trim()) ||
      (activeCat?.meta_description && String(activeCat.meta_description).trim()) ||
      (restAny?.meta_description && String(restAny.meta_description).trim()) ||
      (restaurant?.full_address
        ? `Order online from ${storeTitle} (${restaurant.full_address}) on ${appName}.`
        : `Browse menu and order online from ${storeTitle} on ${appName}.`);

    const rawKw =
      (Array.isArray(itemAny?.meta_keywords) && itemAny.meta_keywords.length > 0
        ? itemAny.meta_keywords
        : null) ||
      (Array.isArray(activeCat?.meta_keywords) && activeCat.meta_keywords.length > 0
        ? activeCat.meta_keywords
        : null) ||
      (Array.isArray(restAny?.meta_keywords) && restAny.meta_keywords.length > 0
        ? restAny.meta_keywords
        : null) ||
      [storeTitle, activeCat?.name, detailItem?.name].filter(Boolean);

    const keywords = rawKw.map((k: any) => String(k).trim()).filter(Boolean).join(", ");
    const image =
      (Array.isArray(itemAny?.image_urls) && itemAny.image_urls[0]) ||
      itemAny?.image_url ||
      activeCat?.icon_url ||
      restaurant?.cover_image_url ||
      restaurant?.logo_url ||
      "";

    return { title, description, keywords, image };
  });

  onMount(() => {
    void loadMenu().finally(() => {
      void loadAIReviewSummary();
    });
    tryStartQrSession();
  });
</script>

<SeoHead
  title={seoMeta.title}
  description={seoMeta.description}
  keywords={seoMeta.keywords}
  image={seoMeta.image}
  type={detailItem ? "product" : "website"}
/>

<div class="space-y-4 pb-36 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-4">
  <!-- Food-First Compact Hero (Cover + Identity + Mode & Book a Table) -->
  <RestaurantCompactHero
    {restaurant}
    {restId}
    {isPharmacy}
    {isFavorite}
    {creatingGroupOrder}
    bind:orderMode
    {deliveryEstimate}
    onToggleFavorite={toggleFavorite}
    onStartGroupOrder={startGroupOrder}
    onOpenInfo={() => (infoDrawerOpen = true)}
    onBookingMeta={(meta) => {
      bookingEnabled = meta.enabled;
      hasFloorPlan = meta.hasFloorPlan;
    }}
  />

  {#if groupOrder.isActiveForMerchant(restaurant?.id || restId) && groupOrder.savedSession}
    <div class="rounded-2xl bg-gradient-to-r from-emerald-500/15 via-teal-500/10 to-emerald-500/15 border border-emerald-500/35 px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5 min-w-0">
        <div class="w-8 h-8 rounded-xl bg-emerald-500 text-slate-950 flex items-center justify-center font-black shrink-0">
          <Users class="w-4 h-4" />
        </div>
        <div class="min-w-0">
          <p class="text-xs font-black text-slate-900 dark:text-white truncate">
            {t('ui_group_order', { p0: groupOrder.savedSession.shareCode, p1: groupOrder.savedSession.memberName })}
          </p>
        </div>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <Button
          size="sm"
          onclick={() => goto(`/group-orders/${groupOrder.savedSession?.groupId}`)}
          class="bg-emerald-500 hover:bg-emerald-600 text-slate-950 font-black text-xs rounded-xl h-8 px-3 cursor-pointer"
        >
          {t('ui_back_to_group')}
        </Button>
        <button
          type="button"
          onclick={() => groupOrder.clearSession()}
          class="px-2 py-1 rounded-lg text-[11px] font-bold text-slate-500 hover:text-rose-500 cursor-pointer"
        >
          {t('ui_exit')}
        </button>
      </div>
    </div>
  {/if}

  <!-- Store Info, Call & AI Review Drawer -->
  <RestaurantInfoDrawer
    bind:open={infoDrawerOpen}
    {restaurant}
    {restId}
    {isPharmacy}
    {canPreorderCall}
    {bookingEnabled}
    {hasFloorPlan}
    {deliveryEstimate}
    {aiReviewSummary}
  />

  <!-- Storefront Voucher Nudge -->
  <div class="my-3">
    <StoreVoucherNudge merchantId={restId} verticalSlug={isPharmacy ? "pharmacy" : ""} />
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

        <!-- In-Shop Live Search (Full AI: Text, Voice, Photo, Paste & Drag-Drop) -->
        <div class="w-full sm:w-80 shrink-0">
          <SearchField
            bind:value={inShopSearch}
            placeholder={t("search_restaurant_menu")}
            inputClass="h-9 text-xs bg-slate-50/80 dark:bg-slate-900 border-slate-200 dark:border-slate-700"
          />
        </div>
      </div>
    </div>
  {/if}

  <!-- Storefront Per-Store Reels Strip -->
  {#if restaurant?.id}
    <StoreReelsStrip
      merchantId={restaurant.id}
      storeName={restaurant.business_name || "Store"}
      fromPath={page.url.pathname}
    />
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

            <!-- Grid of Items in Serial Order (#1, #2, #3...) -->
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
                        onclick={() => goto(`/products/${item.id}`)}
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
                        {#if (item as any).reel_id || (item as any).video_url}
                          <a
                            href="/reels?merchant_id={encodeURIComponent(restaurant?.id || '')}&{(item as any).reel_id ? `id=${encodeURIComponent((item as any).reel_id)}` : `product_id=${encodeURIComponent(item.id)}`}&from={encodeURIComponent(page.url.pathname)}"
                            onclick={(e) => e.stopPropagation()}
                            title="Watch Product Reel"
                            class="absolute top-1 right-1 z-10 inline-flex items-center gap-0.5 rounded-full bg-rose-600/95 hover:bg-rose-500 px-1.5 py-0.5 text-[9px] font-black text-white shadow-sm"
                          >
                            ▶ Reel
                          </a>
                        {/if}
                        {#if (item.image_urls?.length ?? 0) > 1}
                          <span class="absolute bottom-1 right-1 z-10 px-1.5 py-0.5 rounded-md bg-slate-950/80 text-white text-[9px] font-black backdrop-blur-xs">
                            +{item.image_urls!.length - 1}
                          </span>
                        {/if}
                      </button>

                      <!-- Dish Info & Pricing -->
                      <div class="flex-1 min-w-0 space-y-1.5">
                        <button
                          type="button"
                          onclick={() => goto(`/products/${item.id}`)}
                          class="text-left cursor-pointer block w-full"
                        >
                          <h4
                            class="font-bold text-slate-900 dark:text-white text-sm group-hover:text-[#00EB79] transition-colors leading-snug line-clamp-1"
                          >
                            {item.name}
                          </h4>
                        </button>

                        <!-- 2-3 line Refined Description (Ingredients, Heritage, Dietary; NO calories) -->
                        {#if item.ai_description || item.description}
                          <p class="text-[11px] text-slate-600 dark:text-slate-300 line-clamp-3 leading-relaxed">
                            {item.ai_description || item.description}
                          </p>
                        {/if}

                        <!-- Separate Bold Allergen Note -->
                        {#if item.allergens && item.allergens.length > 0}
                          <p class="text-[11px] text-amber-800 dark:text-amber-300 leading-snug">
                            <strong class="font-extrabold">{t('ui_allergen_note')}</strong>
                            <span class="ml-1">{item.allergens.join(", ")}</span>
                          </p>
                        {/if}

                        <!-- Single-line compact badges: ETA FIRST, Distance SECOND, Spice Level -->
                        <div class="flex items-center gap-1.5 flex-wrap pt-0.5">
                          {#if item.is_global_shippable}
                            <span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 text-[9px] font-bold shrink-0 whitespace-nowrap">
                              <Globe class="w-2.5 h-2.5" />
                              {t('global_delivery')}
                            </span>
                            {#if item.shipping_category === 'frozen'}
                              <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-sky-500/15 text-sky-700 dark:text-sky-300 text-[9px] font-bold shrink-0 whitespace-nowrap">
                                <Snowflake class="w-2.5 h-2.5" />
                                {t('filter_frozen')}
                              </span>
                            {:else if item.shipping_category === 'dry'}
                              <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-amber-500/15 text-amber-700 dark:text-amber-300 text-[9px] font-bold shrink-0 whitespace-nowrap">
                                <Wheat class="w-2.5 h-2.5" />
                                {t('ui_dry')}
                              </span>
                            {/if}
                          {:else}
                            <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[9px] font-bold shrink-0 whitespace-nowrap">
                              <Clock class="w-2.5 h-2.5" />
                              {deliveryEstimate.etaText}
                            </span>
                            <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[9px] font-bold shrink-0 whitespace-nowrap">
                              <MapPin class="w-2.5 h-2.5" />
                              {deliveryEstimate.distanceText}
                            </span>
                          {/if}
                          {#if item.spice_level}
                            <SpiceLevelBadge level={item.spice_level} />
                          {/if}
                          {#if item.unit}
                            <span class="px-1.5 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-[9px] font-bold shrink-0">
                              {item.unit_value ? `${item.unit_value} ` : ""}{item.unit}
                            </span>
                          {/if}
                          {#if item.dietary_tags && item.dietary_tags.length > 0}
                            {#each item.dietary_tags.slice(0, 3) as tag}
                              <span class="px-1.5 py-0.5 rounded-md bg-teal-50 dark:bg-teal-950/40 text-teal-700 dark:text-teal-300 border border-teal-200/70 dark:border-teal-800/60 text-[9px] font-bold shrink-0 capitalize">
                                {tag}
                              </span>
                            {/each}
                            {#if item.dietary_tags.length > 3}
                              <span class="px-1.5 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-500 text-[9px] font-bold shrink-0">
                                +{item.dietary_tags.length - 3}
                              </span>
                            {/if}
                          {/if}
                        </div>

                        <!-- Price Display (below badges so it never clips on narrow screens) -->
                        <div class="flex items-center gap-2 flex-wrap pt-0.5">
                          <span class="text-base font-black text-slate-900 dark:text-white">
                            {formatPrice(finalPrice, itemCurrency(item))}
                          </span>
                          {#if item.compare_at_price && item.compare_at_price > item.price}
                            {@const offPct = discountPercent(item)}
                            <span class="text-xs text-slate-400 dark:text-slate-500 line-through">
                              {formatPrice(priceTaka(item.compare_at_price), itemCurrency(item))}
                            </span>
                            {#if offPct > 0}
                              <span class="px-1.5 py-0.5 rounded-md bg-rose-500/15 text-rose-600 dark:text-rose-400 text-[10px] font-black">
                                {offPct}% OFF
                              </span>
                            {/if}
                          {/if}
                          {#if (item.discount_mode === "tiered_quantity" || item.discount_mode === "tiered_amount") && isTierScheduleActive(item.discount_starts_at, item.discount_ends_at)}
                            {@const cardTiers = normalizeDiscountTiers(item.discount_mode, item.discount_tiers).tiers}
                            {#if cardTiers.length > 0}
                              <span class="inline-flex items-center gap-1 rounded-md bg-indigo-50 dark:bg-indigo-950/40 border border-indigo-200/80 dark:border-indigo-800/60 px-1.5 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
                                <Sparkles class="w-2.5 h-2.5 shrink-0" />
                                {formatTierCompactBadge(
                                  item.discount_mode,
                                  cardTiers,
                                  (m) => formatPrice(m, itemCurrency(item)),
                                  item.unit || "ea"
                                )}
                              </span>
                            {/if}
                          {/if}
                          {#if item.is_global_shippable && item.global_price}
                            <span class="text-[11px] font-bold text-indigo-600 dark:text-indigo-400">
                              ({formatPrice(priceTaka(item.global_price), item.global_currency || "USD")})
                            </span>
                          {/if}
                          {#if item.discount_reason}
                            <span class="px-1.5 py-0.5 rounded-md bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-500/25 text-[10px] font-bold">
                              {item.discount_reason}
                            </span>
                          {/if}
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
                                    >+{formatPrice(opt.price, itemCurrency(item))}</span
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
                            : `${t("add_to_cart")} • ${formatPrice((finalPrice + addonsExtraPrice(item.id)) * qty, itemCurrency(item))}`}</span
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
        <div class="relative shrink-0 bg-slate-100 dark:bg-slate-800">
          <div class="p-0">
            <ProductImageGallery
              images={modalItem.image_urls && modalItem.image_urls.length > 0 ? modalItem.image_urls : [getItemImage(modalItem)]}
              alt={modalItem.name}
              heightClass="h-48 sm:h-56"
              roundedClass="rounded-none"
              showThumbnails={(modalItem.image_urls?.length ?? 0) > 1}
              reelId={(modalItem as any).reel_id ?? null}
              videoUrl={(modalItem as any).video_url ?? ""}
              merchantId={restaurant?.id ?? ""}
              fromPath={page.url.pathname}
            />
          </div>
          <button
            type="button"
            onclick={() => (detailItem = null)}
            class="absolute top-3 right-3 z-10 w-8 h-8 rounded-full bg-slate-950/70 text-white flex items-center justify-center hover:bg-slate-950 cursor-pointer"
            aria-label="Close"
          >
            <X class="w-4 h-4" />
          </button>
          <div class="absolute top-3 left-3 z-10 flex items-center gap-1.5">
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
                {formatPrice(modalPrice, itemCurrency(modalItem))}
              </div>
              {#if modalItem.compare_at_price && modalItem.compare_at_price > modalItem.price}
                {@const modalOffPct = discountPercent(modalItem)}
                <div class="flex items-center justify-end gap-1.5 mt-0.5">
                  <span class="text-xs text-slate-400 line-through">
                    {formatPrice(priceTaka(modalItem.compare_at_price), itemCurrency(modalItem))}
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

          <!-- Modal Item Attributes: Spice Level, Unit/Portion, Dietary Tags & Allergen Notice -->
          {#if (modalItem.spice_level && modalItem.spice_level !== 'none') || modalItem.unit || (modalItem.dietary_tags && modalItem.dietary_tags.length > 0)}
            <div class="flex items-center gap-1.5 flex-wrap">
              {#if modalItem.spice_level && modalItem.spice_level !== 'none'}
                <SpiceLevelBadge level={modalItem.spice_level} />
              {/if}
              {#if modalItem.unit}
                <span class="px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 text-[10px] font-bold border border-slate-200/80 dark:border-slate-700">
                  {modalItem.unit_value ? `${modalItem.unit_value} ` : ""}{modalItem.unit}
                </span>
              {/if}
              {#if modalItem.dietary_tags && modalItem.dietary_tags.length > 0}
                {#each modalItem.dietary_tags as tag}
                  <span class="px-2 py-0.5 rounded-full bg-teal-50 dark:bg-teal-950/40 text-teal-700 dark:text-teal-300 border border-teal-200/80 dark:border-teal-800/70 text-[10px] font-bold capitalize">
                    {tag}
                  </span>
                {/each}
              {/if}
            </div>
          {/if}

          {#if modalItem.allergens && modalItem.allergens.length > 0}
            <div class="rounded-xl border border-amber-200/90 dark:border-amber-800/70 bg-amber-50/80 dark:bg-amber-950/30 px-3 py-2 flex items-start gap-2 text-xs text-amber-900 dark:text-amber-200">
              <AlertTriangle class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
              <div>
                <strong class="font-extrabold">{t('ui_allergen_note')}</strong>
                <span class="ml-1">{modalItem.allergens.join(", ")}</span>
              </div>
            </div>
          {/if}

          {#if (modalItem.discount_mode === "tiered_quantity" || modalItem.discount_mode === "tiered_amount") && isTierScheduleActive(modalItem.discount_starts_at, modalItem.discount_ends_at)}
            {@const modalTiers = normalizeDiscountTiers(modalItem.discount_mode, modalItem.discount_tiers).tiers}
            {#if modalTiers.length > 0}
              {@const modalCurr = itemCurrency(modalItem)}
              {@const modalUnit = modalItem.unit || "pcs"}
              {@const modalCurrQty = itemQuantities[modalItem.id] || 1}
              <div class="rounded-2xl border border-indigo-200/80 dark:border-indigo-800/70 bg-indigo-50/70 dark:bg-indigo-950/30 p-3.5 space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <span class="text-xs font-extrabold text-indigo-900 dark:text-indigo-200 flex items-center gap-1.5">
                    <Sparkles class="w-3.5 h-3.5 text-indigo-600 dark:text-indigo-400" />
                    {modalItem.discount_mode === "tiered_quantity" ? "Buy More, Save More" : "Spend More, Save More"}
                  </span>
                  <span class="text-[10px] font-semibold text-indigo-600 dark:text-indigo-300">Tap a tier to select</span>
                </div>
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
                  {#each modalTiers as tier}
                    {@const targetQty =
                      modalItem.discount_mode === "tiered_quantity"
                        ? Math.max(1, tier.min_value)
                        : modalItem.price > 0
                          ? Math.max(1, Math.ceil(tier.min_value / modalItem.price))
                          : 1}
                    {@const isMet =
                      modalItem.discount_mode === "tiered_quantity"
                        ? modalCurrQty >= tier.min_value
                        : modalCurrQty * modalItem.price >= tier.min_value}
                    <button
                      type="button"
                      onclick={() => (itemQuantities = { ...itemQuantities, [modalItem.id]: targetQty })}
                      class="flex items-center justify-between gap-2 rounded-xl border px-2.5 py-2 text-left text-xs transition-all cursor-pointer {isMet
                        ? 'bg-emerald-500/15 border-emerald-500 text-emerald-900 dark:text-emerald-200 font-bold'
                        : 'bg-white dark:bg-slate-900 border-indigo-200/70 dark:border-indigo-800/60 text-slate-700 dark:text-slate-200 hover:border-indigo-400'}"
                    >
                      <span class="font-bold">
                        {modalItem.discount_mode === "tiered_quantity"
                          ? `${tier.min_value}+ ${modalUnit}`
                          : `${formatPrice(tier.min_value / 100, modalCurr)}+`}
                      </span>
                      <span class="text-[11px] font-extrabold text-indigo-700 dark:text-indigo-300">
                        {formatTierRewardLabel(tier, (m) => formatPrice(m, modalCurr), modalUnit)}
                      </span>
                    </button>
                  {/each}
                </div>
              </div>
            {/if}
          {/if}

          {#if (modalItem.modifier_groups?.length ?? 0) > 0}
            <ItemModifierModal
              groups={modalItem.modifier_groups ?? []}
              isMinorUnits={true}
              bind:selections={modalModifierSelections}
              bind:isValid={modalModifierValid}
              bind:extraPrice={modalModifierExtraPrice}
            />
          {:else if (modalItem.variants?.length ?? 0) > 0}
            <div class="space-y-4 rounded-2xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-3.5">
              {#each modalItem.variants ?? [] as vg (vg.id)}
                <div class="space-y-2">
                  <div class="flex items-center justify-between text-xs font-bold text-slate-800 dark:text-slate-200">
                    <span>{i18n.isBangla ? (vg.name_bn || vg.name) : vg.name}</span>
                    {#if vg.is_required}
                      <span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">{t('ui_required')}</span>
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
                            {(opt.price_modifier || 0) > 0 ? `+${formatPrice(priceTaka(opt.price_modifier), itemCurrency(modalItem))}` : (t('ui_included'))}
                          </div>
                        </div>
                      </button>
                    {/each}
                  </div>
                </div>
              {/each}
            </div>
          {/if}

          {#if (modalItem.addons?.length ?? 0) > 0}
            <div class="space-y-2 rounded-2xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-3.5">
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold text-slate-800 dark:text-slate-200">
                  {t('ui_extra_add_ons')}
                </span>
                <span class="text-[10px] text-slate-400">
                  {t('ui_tap_to_add_adjust_qty')}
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
                          +{formatPrice(priceTaka(ad.price), itemCurrency(modalItem))}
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

          {#if (modalItem.modifier_groups?.length ?? 0) > 0 || (modalItem.variants?.length ?? 0) > 0 || (modalItem.addons?.length ?? 0) > 0}
            <!-- Optional Special Instructions -->
            <div class="rounded-2xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-3.5">
              <label for="modal-special-note" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
                {t('ui_special_instructions_optional')}
              </label>
              <input
                id="modal-special-note"
                type="text"
                maxlength="160"
                value={specialNotes[modalItem.id] || ''}
                oninput={(e) => {
                  specialNotes = { ...specialNotes, [modalItem.id]: (e.target as HTMLInputElement).value };
                }}
                placeholder={t('ui_e_g_less_spicy_extra_sauce_on_side')}
                class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]/40"
              />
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
              {`Prep ~${deliveryEstimate.prepTimeMin} min + Transit ~${deliveryEstimate.travelTimeMin} min`}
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
              disabled={modalItem.is_available === false || ((modalItem.modifier_groups?.length ?? 0) > 0 && !modalModifierValid)}
            >
              <Plus class="w-4 h-4 mr-1" />
              {t("add_to_cart")} • {formatPrice((modalPrice + addonsExtraPrice(modalItem.id)) * modalQty, itemCurrency(modalItem))}
            </Button>
          </div>
          {#if (modalItem.modifier_groups?.length ?? 0) > 0 && !modalModifierValid}
            <p class="pt-2 text-center text-[11px] font-semibold text-rose-600 dark:text-rose-400">
              {t('ui_please_select_the_required_options')}
            </p>
          {/if}
        </div>
      </div>
    </div>
  {/if}

</div>
