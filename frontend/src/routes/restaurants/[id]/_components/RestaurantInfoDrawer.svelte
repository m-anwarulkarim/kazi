<script lang="ts">
  import { fade, fly } from "svelte/transition";
  import { i18n, t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { callStore } from "$lib/stores/call.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import {
    X,
    MapPin,
    Clock,
    Navigation,
    Star,
    ShieldCheck,
    Phone,
    Sparkles,
    UtensilsCrossed,
    Store,
    ChevronRight,
  } from "lucide-svelte";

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
  }

  let {
    open = $bindable(false),
    restaurant,
    restId,
    isPharmacy = false,
    canPreorderCall = false,
    bookingEnabled = false,
    hasFloorPlan = false,
    deliveryEstimate,
    aiReviewSummary = null,
  }: {
    open: boolean;
    restaurant: RestaurantInfo | null;
    restId: string;
    isPharmacy?: boolean;
    canPreorderCall?: boolean;
    bookingEnabled?: boolean;
    hasFloorPlan?: boolean;
    deliveryEstimate: { etaText: string; distanceText: string };
    aiReviewSummary?: {
      summary: string;
      total_reviews: number;
      average_rating?: number;
    } | null;
  } = $props();

  let isBn = $derived(i18n.isBangla);
  let bookHref = $derived(`/restaurants/${restaurant?.slug || restId}/book`);

  function handleKeydown(e: KeyboardEvent) {
    if (open && e.key === "Escape") open = false;
  }

  function startStoreCall() {
    callStore.startCall({
      caller_name:
        auth.user?.full_name || (isBn ? "কাস্টমার" : "KAZI Customer"),
      caller_phone: auth.user?.phone || "",
      caller_role: "customer",
      target_type: "merchant",
      target_merchant_id: restaurant?.id || restId,
      target_name: restaurant?.business_name || "Store",
      topic: `Store Inquiry — ${restaurant?.business_name || "Store"}`,
    });
  }
</script>

<svelte:window onkeydown={handleKeydown} />

{#if open}
  <!-- Backdrop -->
  <div
    class="fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs flex items-end sm:items-center sm:justify-end"
    transition:fade={{ duration: 150 }}
    onclick={() => (open = false)}
    role="presentation"
  >
    <!-- Drawer / Bottom Sheet Panel -->
    <div
      class="w-full sm:w-[420px] sm:h-full max-h-[88vh] sm:max-h-full bg-white dark:bg-slate-950 rounded-t-3xl sm:rounded-none sm:rounded-l-3xl shadow-2xl border-t sm:border-t-0 sm:border-l border-slate-200 dark:border-slate-800 flex flex-col overflow-hidden"
      transition:fly={{ y: 24, duration: 200 }}
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      aria-label={isBn ? "দোকানের তথ্য" : "Store details"}
    >
      <!-- Mobile drag handle -->
      <div class="sm:hidden flex justify-center pt-2.5 pb-1">
        <span class="w-10 h-1 rounded-full bg-slate-300 dark:bg-slate-700"
        ></span>
      </div>

      <!-- Header -->
      <div
        class="flex items-center justify-between gap-3 px-5 py-4 border-b border-slate-100 dark:border-slate-800/80"
      >
        <div class="flex items-center gap-3 min-w-0">
          {#if restaurant?.logo_url}
            <img
              src={restaurant.logo_url}
              alt={restaurant.business_name}
              class="w-10 h-10 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0"
            />
          {:else}
            <div
              class="w-10 h-10 rounded-xl bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
            >
              <Store class="w-5 h-5" />
            </div>
          {/if}
          <div class="min-w-0">
            <h2
              class="text-base font-black text-slate-900 dark:text-white truncate"
            >
              {restaurant?.business_name || t("restaurant_menu")}
            </h2>
            <p class="text-[11px] font-semibold text-emerald-600 dark:text-emerald-400 flex items-center gap-1.5">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
              {t("open_for_orders")}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={() => (open = false)}
          class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 cursor-pointer shrink-0"
          aria-label={isBn ? "বন্ধ করুন" : "Close"}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Body -->
      <div class="flex-1 overflow-y-auto px-5 py-4 space-y-4">
        <!-- Trust & Rating Badges -->
        <div class="flex flex-wrap items-center gap-2">
          <span
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 text-xs font-bold border border-emerald-500/20"
          >
            <ShieldCheck class="w-3.5 h-3.5" />
            {isPharmacy
              ? isBn
                ? "১০০% আসল ওষুধ"
                : "100% Genuine"
              : t("halal_highlight")}
          </span>
          <span
            class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-amber-500/10 text-amber-700 dark:text-amber-300 text-xs font-bold border border-amber-500/20"
          >
            <Star class="w-3.5 h-3.5 fill-amber-400 text-amber-400" />
            {restaurant?.rating_avg
              ? formatNumber(Number(restaurant.rating_avg).toFixed(1))
              : isBn
                ? "নতুন"
                : "New"}
          </span>
          {#if restaurant?.is_busy}
            <span
              class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-amber-400 text-amber-950 text-xs font-black"
            >
              +{restaurant.eta_extra_minutes || 15}m
              {isBn ? "ব্যস্ত সময়" : "Busy"}
            </span>
          {/if}
        </div>

        <!-- Description -->
        {#if restaurant?.description}
          <div
            class="rounded-2xl bg-slate-50 dark:bg-slate-900/70 border border-slate-100 dark:border-slate-800 p-3.5"
          >
            <p
              class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed"
            >
              {restaurant.description}
            </p>
          </div>
        {/if}

        <!-- Location & Delivery Time -->
        <div
          class="rounded-2xl bg-slate-50 dark:bg-slate-900/70 border border-slate-100 dark:border-slate-800 divide-y divide-slate-200/70 dark:divide-slate-800"
        >
          <div class="p-3.5 flex items-start gap-3">
            <MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
            <div class="min-w-0">
              <p
                class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
              >
                {isBn ? "ঠিকানা" : "Address"}
              </p>
              <p
                class="text-xs font-semibold text-slate-800 dark:text-slate-200 mt-0.5 leading-snug"
              >
                {restaurant?.full_address ||
                  (isBn ? "ঢাকা, বাংলাদেশ" : "Dhaka, Bangladesh")}
              </p>
            </div>
          </div>

          <div class="p-3.5 grid grid-cols-2 gap-3">
            <div class="flex items-start gap-2.5">
              <Clock class="w-4 h-4 text-emerald-500 shrink-0 mt-0.5" />
              <div>
                <p
                  class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
                >
                  {isBn ? "আনুমানিক সময়" : "Est. Time"}
                </p>
                <p
                  class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-0.5"
                >
                  {deliveryEstimate.etaText}
                </p>
              </div>
            </div>
            <div class="flex items-start gap-2.5">
              <Navigation class="w-4 h-4 text-cyan-500 shrink-0 mt-0.5" />
              <div>
                <p
                  class="text-[11px] font-bold uppercase tracking-wider text-slate-400"
                >
                  {isBn ? "দূরত্ব" : "Distance"}
                </p>
                <p
                  class="text-xs font-bold text-slate-800 dark:text-slate-200 mt-0.5"
                >
                  {deliveryEstimate.distanceText} {t("away")}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Call Store (Free) -->
        {#if canPreorderCall && (restaurant?.id || restId)}
          <button
            type="button"
            onclick={startStoreCall}
            disabled={callStore.callState !== "idle"}
            class="w-full flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black text-xs shadow-sm cursor-pointer transition-colors disabled:opacity-60"
          >
            <span class="flex items-center gap-2.5">
              <Phone class="w-4 h-4" />
              <span>
                {isBn
                  ? "স্টোরে ফ্রি ইন-অ্যাপ কল দিন"
                  : "Call Store (Free In-App Call)"}
              </span>
            </span>
            <ChevronRight class="w-4 h-4" />
          </button>
        {/if}

        <!-- AI Review Summary -->
        {#if aiReviewSummary && aiReviewSummary.total_reviews > 0}
          <div
            class="rounded-2xl bg-gradient-to-br from-amber-500/10 via-orange-500/5 to-transparent border border-amber-500/25 p-4 space-y-2"
          >
            <div class="flex items-center justify-between gap-2">
              <span
                class="inline-flex items-center gap-1.5 text-xs font-black text-amber-700 dark:text-amber-300"
              >
                <Sparkles class="w-4 h-4" />
                {isBn ? "AI রিভিউ সারসংক্ষেপ" : "AI Review Summary"}
              </span>
              <span
                class="text-[11px] font-bold text-slate-500 dark:text-slate-400"
              >
                {formatNumber(aiReviewSummary.total_reviews)}
                {isBn ? "রিভিউ" : "reviews"}
              </span>
            </div>
            <p
              class="text-xs text-slate-700 dark:text-slate-200 leading-relaxed"
            >
              {aiReviewSummary.summary}
            </p>
          </div>
        {/if}

        <!-- Visual Table Booking Shortcut -->
        {#if !isPharmacy && bookingEnabled}
          <a
            href={bookHref}
            onclick={() => (open = false)}
            class="flex items-center justify-between gap-3 p-3.5 rounded-2xl bg-slate-900 dark:bg-slate-800 hover:bg-slate-800 dark:hover:bg-slate-700 text-white transition-colors"
          >
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="w-9 h-9 rounded-xl bg-emerald-500/20 text-emerald-400 flex items-center justify-center shrink-0"
              >
                <UtensilsCrossed class="w-4 h-4" />
              </div>
              <div class="min-w-0">
                <p class="text-xs font-black">
                  {isBn ? "টেবিল বুক করুন" : "Book a Table"}
                </p>
                <p class="text-[11px] text-slate-300 truncate">
                  {hasFloorPlan
                    ? isBn
                      ? "ফ্লোর ম্যাপ থেকে পছন্দের টেবিল বাছুন"
                      : "Pick your seat on the interactive floor map"
                    : isBn
                      ? "রিজার্ভেশন ও ইনস্ট্যান্ট QR পাস নিন"
                      : "Reserve your table with instant QR pass"}
                </p>
              </div>
            </div>
            <ChevronRight class="w-4 h-4 text-slate-400 shrink-0" />
          </a>
        {/if}
      </div>
    </div>
  </div>
{/if}
