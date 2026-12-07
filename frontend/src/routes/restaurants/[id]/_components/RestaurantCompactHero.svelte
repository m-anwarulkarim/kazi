<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { cart, type OrderMode } from "$lib/stores/cart.svelte";
  import { toast } from "svelte-sonner";
  import {
    ArrowLeft,
    Heart,
    MoreHorizontal,
    Info,
    Star,
    Clock,
    Navigation,
    ChevronDown,
    UtensilsCrossed,
    ShoppingBag,
    Users,
    Share2,
    Truck,
    Store,
    Car,
    Loader2,
    Check,
    MapPin,
  } from "lucide-svelte";

  import TableNumberDialog from "./TableNumberDialog.svelte";

  interface RestaurantInfo {
    id: string;
    business_name: string;
    business_type?: string;
    slug?: string;
    description?: string;
    full_address?: string;
    rating_avg?: number;
    prep_time_avg?: number;
    banner_url?: string;
    logo_url?: string;
    is_busy?: boolean;
    eta_extra_minutes?: number;
    /** "active" = taking orders, "closed" = not */
    status?: string;
  }

  let {
    restaurant,
    restId,
    isPharmacy = false,
    isFavorite = false,
    creatingGroupOrder = false,
    orderMode = $bindable<"delivery" | "pickup">("delivery"),
    deliveryEstimate,
    onToggleFavorite,
    onStartGroupOrder,
    onOpenInfo,
    onBookingMeta,
  }: {
    restaurant: RestaurantInfo | null;
    restId: string;
    isPharmacy?: boolean;
    isFavorite?: boolean;
    creatingGroupOrder?: boolean;
    orderMode: "delivery" | "pickup";
    deliveryEstimate: { etaText: string; distanceText: string };
    onToggleFavorite: () => void;
    onStartGroupOrder: () => void;
    onOpenInfo: () => void;
    onBookingMeta?: (meta: { enabled: boolean; hasFloorPlan: boolean }) => void;
  } = $props();

  let isBn = $derived(i18n.isBangla);
  let moreMenuOpen = $state(false);
  let modeMenuOpen = $state(false);
  let tableDialogOpen = $state(false);
  let activeServiceMode = $state<"delivery" | "pickup" | "dine_in" | "curbside">("delivery");

  // Lightweight live booking check (no blocking UI)
  let bookingEnabled = $state(false);
  let hasFloorPlan = $state(false);
  let lastCheckedMerchant = "";

  let merchantId = $derived(restaurant?.id || restId);
  let bookHref = $derived(`/restaurants/${restaurant?.slug || restId}/book`);

  async function checkBookingAvailability() {
    if (!merchantId || isPharmacy || merchantId === lastCheckedMerchant) return;
    lastCheckedMerchant = merchantId;
    try {
      const now = new Date();
      const dateStr = new Date(
        now.getTime() - now.getTimezoneOffset() * 60000,
      )
        .toISOString()
        .slice(0, 10);
      const res = await api.get<{
        enabled?: boolean;
        has_floor_plan?: boolean;
      }>(`/dine-in/merchants/${merchantId}/availability?date=${dateStr}&party=2`);
      if (res.success && res.data) {
        bookingEnabled = Boolean(res.data.enabled);
        hasFloorPlan = Boolean(res.data.has_floor_plan);
        onBookingMeta?.({ enabled: bookingEnabled, hasFloorPlan });
      }
    } catch {
      // Non-blocking: hide Book a Table button if unavailable
    }
  }

  $effect(() => {
    if (merchantId && !isPharmacy && merchantId !== lastCheckedMerchant) {
      checkBookingAvailability();
    }
  });

  onMount(() => {
    const params = new URLSearchParams(window.location.search);
    const tbl = params.get("table");
    const m = params.get("mode");
    if (tbl && !isPharmacy) {
      activeServiceMode = "dine_in";
      cart.setServiceMode("dine_in", tbl, "");
    } else if (m === "curbside" && !isPharmacy) {
      activeServiceMode = "curbside";
      cart.setServiceMode("curbside", "", cart.curbsideVehicle);
    } else if (m === "pickup") {
      activeServiceMode = "pickup";
      orderMode = "pickup";
    } else if (!isPharmacy && (cart.orderMode === "dine_in" || cart.orderMode === "curbside")) {
      // the cart still has an earlier choice: show it rather than claim "Delivery"
      activeServiceMode = cart.orderMode;
    }
  });

  function useTable(table: string) {
    activeServiceMode = "dine_in";
    orderMode = "delivery";
    cart.setServiceMode("dine_in", table, "");
    toast.success(isBn ? `টেবিল ${table}-এ অর্ডার হবে` : `Ordering to table ${table}`);
  }

  function selectMode(mode: "delivery" | "pickup" | "dine_in" | "curbside") {
    modeMenuOpen = false;
    if (mode === "dine_in") {
      tableDialogOpen = true; // dine-in starts only once a table is given
      return;
    }
    activeServiceMode = mode;
    if (mode === "pickup") {
      orderMode = "pickup";
      cart.setServiceMode("delivery", "", "");
    } else if (mode === "curbside") {
      orderMode = "delivery";
      cart.setServiceMode("curbside", "", cart.curbsideVehicle);
    } else {
      orderMode = "delivery";
      cart.setServiceMode("delivery", "", "");
    }
    const labels: Record<string, string> = {
      delivery: isBn ? "ডেলিভারি মোড নির্বাচিত" : "Delivery mode selected",
      pickup: isBn ? "পিকআপ মোড নির্বাচিত" : "Pickup mode selected",
      curbside: isBn ? "কার্বসাইড পিকআপ মোড" : "Curbside pickup selected",
    };
    toast.success(labels[mode]);
  }

  async function shareStore() {
    moreMenuOpen = false;
    const url = window.location.href;
    const title = restaurant?.business_name || "KAZI";
    try {
      if (navigator.share) {
        await navigator.share({ title, url });
      } else {
        await navigator.clipboard.writeText(url);
        toast.success(isBn ? "লিংক কপি হয়েছে" : "Store link copied");
      }
    } catch {
      // User cancelled share sheet
    }
  }

  let modeLabel = $derived(
    activeServiceMode === "pickup"
      ? isBn
        ? "পিকআপ"
        : "Pickup"
      : activeServiceMode === "dine_in"
        ? isBn
          ? "ডাইন-ইন"
          : "Dine-In"
        : activeServiceMode === "curbside"
          ? isBn
            ? "কার্বসাইড"
            : "Curbside"
          : isBn
            ? "ডেলিভারি"
            : "Delivery",
  );
</script>

<svelte:window
  onclick={() => {
    moreMenuOpen = false;
    modeMenuOpen = false;
  }}
/>

<section class="space-y-3">
  <!-- Compact Cover Image Banner -->
  <div
    class="relative h-36 sm:h-48 w-full rounded-2xl sm:rounded-3xl overflow-hidden bg-gradient-to-br from-slate-900 via-emerald-950 to-slate-900 border border-slate-200/60 dark:border-slate-800 shadow-sm"
  >
    {#if restaurant?.banner_url}
      <img
        src={restaurant.banner_url}
        alt={restaurant.business_name}
        class="w-full h-full object-cover"
      />
      <div
        class="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-slate-950/20 to-slate-950/45"
      ></div>
    {:else}
      <div
        class="absolute inset-0 bg-[radial-gradient(circle_at_top_right,rgba(0,235,121,0.22),transparent_55%)]"
      ></div>
    {/if}

    <!-- Floating Top Controls -->
    <div
      class="absolute top-3 left-3 right-3 flex items-center justify-between gap-2 z-10"
    >
      <a
        href={isPharmacy ? "/pharmacy" : "/food"}
        class="w-9 h-9 rounded-full bg-slate-950/60 hover:bg-slate-950/80 backdrop-blur-md text-white flex items-center justify-center border border-white/15 transition-colors"
        aria-label={isBn ? "পেছনে যান" : "Back"}
      >
        <ArrowLeft class="w-4 h-4" />
      </a>

      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={onToggleFavorite}
          class="w-9 h-9 rounded-full bg-slate-950/60 hover:bg-slate-950/80 backdrop-blur-md text-white flex items-center justify-center border border-white/15 cursor-pointer transition-colors"
          aria-label={isBn ? "ফেভারিট" : "Favorite"}
        >
          <Heart
            class="w-4 h-4 {isFavorite
              ? 'fill-rose-500 text-rose-500'
              : 'text-white'}"
          />
        </button>

        <!-- Overflow Menu (Group Order, Share, Info) -->
        <div class="relative" onclick={(e) => e.stopPropagation()} role="presentation">
          <button
            type="button"
            onclick={() => {
              moreMenuOpen = !moreMenuOpen;
              modeMenuOpen = false;
            }}
            class="w-9 h-9 rounded-full bg-slate-950/60 hover:bg-slate-950/80 backdrop-blur-md text-white flex items-center justify-center border border-white/15 cursor-pointer transition-colors"
            aria-label={isBn ? "আরও অপশন" : "More options"}
          >
            <MoreHorizontal class="w-4 h-4" />
          </button>

          {#if moreMenuOpen}
            <div
              class="absolute right-0 mt-2 w-52 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-xl py-1.5 z-30"
            >
              <button
                type="button"
                onclick={() => {
                  moreMenuOpen = false;
                  onStartGroupOrder();
                }}
                disabled={creatingGroupOrder}
                class="w-full px-3.5 py-2.5 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center gap-2.5 cursor-pointer disabled:opacity-50"
              >
                {#if creatingGroupOrder}
                  <Loader2 class="w-4 h-4 animate-spin text-orange-500" />
                {:else}
                  <Users class="w-4 h-4 text-orange-500" />
                {/if}
                <span>{isBn ? "গ্রুপ অর্ডার শুরু করুন" : "Start Group Order"}</span>
              </button>

              <button
                type="button"
                onclick={shareStore}
                class="w-full px-3.5 py-2.5 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center gap-2.5 cursor-pointer"
              >
                <Share2 class="w-4 h-4 text-sky-500" />
                <span>{isBn ? "শেয়ার করুন" : "Share Store"}</span>
              </button>

              <button
                type="button"
                onclick={() => {
                  moreMenuOpen = false;
                  onOpenInfo();
                }}
                class="w-full px-3.5 py-2.5 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center gap-2.5 cursor-pointer"
              >
                <Info class="w-4 h-4 text-emerald-500" />
                <span>{isBn ? "দোকানের তথ্য ও রিভিউ" : "Store Info & Reviews"}</span>
              </button>
            </div>
          {/if}
        </div>
      </div>
    </div>

    <!-- Bottom Overlay: Logo + Open Status -->
    <div
      class="absolute bottom-3 left-3 right-3 flex items-end justify-between gap-2 z-10"
    >
      <div class="flex items-center gap-2.5">
        {#if restaurant?.logo_url}
          <img
            src={restaurant.logo_url}
            alt={restaurant.business_name}
            class="w-11 h-11 sm:w-12 sm:h-12 rounded-xl object-cover border-2 border-white/90 dark:border-slate-900 shadow-md bg-white"
          />
        {:else}
          <div
            class="w-11 h-11 sm:w-12 sm:h-12 rounded-xl bg-emerald-500 text-slate-950 flex items-center justify-center border-2 border-white/90 shadow-md"
          >
            <Store class="w-5 h-5" />
          </div>
        {/if}

        {#if restaurant?.status === "closed"}
          <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-950/70 backdrop-blur-md text-rose-400 text-[11px] font-bold border border-white/15">
            <span class="w-1.5 h-1.5 rounded-full bg-rose-400"></span>
            <span>{isBn ? "বন্ধ" : "Closed"}</span>
          </div>
        {:else if restaurant?.status === "active"}
          <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-950/70 backdrop-blur-md text-emerald-400 text-[11px] font-bold border border-white/15">
            <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
            <span>{isBn ? "খোলা" : "Open"}</span>
            {#if restaurant.is_busy}
              <span class="text-amber-300 font-black ml-0.5">· +{restaurant.eta_extra_minutes || 15}m</span>
            {/if}
          </div>
        {/if}
      </div>

      {#if cart.totalCount > 0}
        <a
          href="/cart"
          class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black shadow-md transition-colors"
        >
          <ShoppingBag class="w-3.5 h-3.5" />
          <span>{t("cart")} ({formatNumber(cart.totalCount)})</span>
        </a>
      {/if}
    </div>
  </div>

  <!-- Store Name + Single Compact Meta Line + Action Pills -->
  <div
    class="flex flex-col md:flex-row md:items-center md:justify-between gap-3 px-0.5"
  >
    <div class="min-w-0 space-y-1">
      <div class="flex items-center gap-2">
        <h1
          class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight truncate"
        >
          {restaurant?.business_name || t("restaurant_menu")}
        </h1>
        <button
          type="button"
          onclick={onOpenInfo}
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-600 dark:text-slate-300 text-[11px] font-bold cursor-pointer shrink-0 transition-colors"
          aria-label={isBn ? "দোকানের তথ্য" : "Store Info"}
        >
          <Info class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
          <span>{isBn ? "তথ্য" : "Info"}</span>
        </button>
      </div>

      <!-- 1-Line Meta: Rating · ETA · Distance -->
      <div
        class="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs font-semibold text-slate-600 dark:text-slate-400"
      >
        <span
          class="inline-flex items-center gap-1 text-slate-900 dark:text-white font-bold"
        >
          <Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
          {restaurant?.rating_avg
            ? formatNumber(Number(restaurant.rating_avg).toFixed(1))
            : isBn
              ? "নতুন"
              : "New"}
        </span>
        <span class="text-slate-300 dark:text-slate-700">·</span>
        <span class="inline-flex items-center gap-1">
          <Clock class="w-3.5 h-3.5 text-emerald-500" />
          {deliveryEstimate.etaText}
        </span>
        <span class="text-slate-300 dark:text-slate-700">·</span>
        <span class="inline-flex items-center gap-1">
          <Navigation class="w-3.5 h-3.5 text-cyan-500" />
          {deliveryEstimate.distanceText}
        </span>
      </div>
    </div>

    <!-- Single Action Row: Mode Dropdown + Book a Table CTA -->
    <div class="flex items-center gap-2 shrink-0">
      <!-- Unified Order Mode Selector -->
      <div
        class="relative"
        onclick={(e) => e.stopPropagation()}
        role="presentation"
      >
        <button
          type="button"
          onclick={() => {
            modeMenuOpen = !modeMenuOpen;
            moreMenuOpen = false;
          }}
          class="inline-flex items-center gap-1.5 h-10 px-3.5 rounded-xl bg-slate-100 dark:bg-slate-800/90 hover:bg-slate-200/80 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-900 dark:text-white text-xs font-bold cursor-pointer transition-colors"
        >
          {#if activeServiceMode === "pickup"}
            <Store class="w-3.5 h-3.5 text-emerald-500" />
          {:else if activeServiceMode === "dine_in"}
            <UtensilsCrossed class="w-3.5 h-3.5 text-emerald-500" />
          {:else if activeServiceMode === "curbside"}
            <Car class="w-3.5 h-3.5 text-emerald-500" />
          {:else}
            <Truck class="w-3.5 h-3.5 text-emerald-500" />
          {/if}
          <span>{modeLabel}</span>
          <ChevronDown class="w-3.5 h-3.5 text-slate-400" />
        </button>

        {#if modeMenuOpen}
          <div
            class="absolute left-0 md:left-auto md:right-0 mt-2 w-48 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-xl py-1.5 z-30"
          >
            <button
              type="button"
              onclick={() => selectMode("delivery")}
              class="w-full px-3.5 py-2 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-between cursor-pointer"
            >
              <span class="flex items-center gap-2">
                <Truck class="w-3.5 h-3.5 text-emerald-500" />
                {isBn ? "ডেলিভারি" : "Delivery"}
              </span>
              {#if activeServiceMode === "delivery"}
                <Check class="w-3.5 h-3.5 text-emerald-500" />
              {/if}
            </button>
            <button
              type="button"
              onclick={() => selectMode("pickup")}
              class="w-full px-3.5 py-2 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-between cursor-pointer"
            >
              <span class="flex items-center gap-2">
                <Store class="w-3.5 h-3.5 text-sky-500" />
                {isBn ? "পিকআপ" : "Pickup"}
              </span>
              {#if activeServiceMode === "pickup"}
                <Check class="w-3.5 h-3.5 text-emerald-500" />
              {/if}
            </button>
            {#if !isPharmacy}
              <button
                type="button"
                onclick={() => selectMode("dine_in")}
                class="w-full px-3.5 py-2 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-between cursor-pointer"
              >
                <span class="flex items-center gap-2">
                  <UtensilsCrossed class="w-3.5 h-3.5 text-amber-500" />
                  {isBn ? "ডাইন-ইন" : "Dine-In"}
                </span>
                {#if activeServiceMode === "dine_in"}
                  <Check class="w-3.5 h-3.5 text-emerald-500" />
                {/if}
              </button>
              <button
                type="button"
                onclick={() => selectMode("curbside")}
                class="w-full px-3.5 py-2 text-left text-xs font-bold text-slate-800 dark:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-between cursor-pointer"
              >
                <span class="flex items-center gap-2">
                  <Car class="w-3.5 h-3.5 text-violet-500" />
                  {isBn ? "কার্বসাইড" : "Curbside"}
                </span>
                {#if activeServiceMode === "curbside"}
                  <Check class="w-3.5 h-3.5 text-emerald-500" />
                {/if}
              </button>
            {/if}
          </div>
        {/if}
      </div>

      <!-- Book a Table CTA (Visual Floor Map Booking) -->
      {#if !isPharmacy && bookingEnabled}
        <a
          href={bookHref}
          class="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 h-10 px-4 rounded-xl bg-slate-900 dark:bg-[#00EB79] hover:bg-slate-800 dark:hover:bg-[#00d66c] text-white dark:text-[#04110D] text-xs font-black shadow-sm transition-colors"
        >
          <UtensilsCrossed class="w-3.5 h-3.5 shrink-0" />
          <span>{isBn ? "টেবিল বুক করুন" : "Book a Table"}</span>
          {#if hasFloorPlan}
            <span
              class="hidden sm:inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-white/15 dark:bg-black/15 text-[10px] font-bold"
            >
              <MapPin class="w-2.5 h-2.5" />
              {isBn ? "ম্যাপ" : "Map"}
            </span>
          {/if}
        </a>
      {/if}
    </div>
  </div>

  {#if activeServiceMode === "dine_in" && cart.tableNumber}
    <p class="flex items-center gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs font-bold">
      <UtensilsCrossed class="w-3.5 h-3.5 text-amber-500" />
      <span>{isBn ? `টেবিল ${cart.tableNumber} থেকে অর্ডার করছেন` : `Ordering from table ${cart.tableNumber}`}</span>
      <button type="button" class="ml-auto underline cursor-pointer" onclick={() => (tableDialogOpen = true)}>{isBn ? "বদলান" : "Change"}</button>
    </p>
  {/if}
</section>

<TableNumberDialog bind:open={tableDialogOpen} current={activeServiceMode === "dine_in" ? cart.tableNumber : ""} onconfirm={useTable} />
