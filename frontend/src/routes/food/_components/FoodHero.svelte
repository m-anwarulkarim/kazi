<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ChevronDown, MapPin, Search, UtensilsCrossed, X, Zap } from "lucide-svelte";
  import { searchModal } from "$lib/stores/search-modal.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import type { RestaurantNearby } from "../_lib/types";

  interface Props {
    currentLocationName: any;
    handleFoodHeroSearch: (...args: any[]) => any;
    isBn: any;
    isMartMode: any;
    restaurants: RestaurantNearby[];
    scrollToFoodDiscovery: (...args: any[]) => any;
    searchQuery: string;
    clearSearch: () => void;
    showLocationModal: boolean;
  }

  let {
    currentLocationName,
    handleFoodHeroSearch,
    isBn,
    isMartMode,
    restaurants,
    scrollToFoodDiscovery,
    searchQuery = $bindable(),
    clearSearch,
    showLocationModal = $bindable(),
  }: Props = $props();

  function handleSearchPaste(e: ClipboardEvent) {
    const dt = e.clipboardData;
    if (!dt) return;
    let imgFile: File | null = null;
    if (dt.items && dt.items.length > 0) {
      for (const item of Array.from(dt.items)) {
        if (item.kind === "file" && item.type.startsWith("image/")) {
          const f = item.getAsFile();
          if (f) {
            imgFile = f;
            break;
          }
        }
      }
    }
    if (!imgFile && dt.files && dt.files.length > 0) {
      for (const f of Array.from(dt.files)) {
        if (f.type.startsWith("image/")) {
          imgFile = f;
          break;
        }
      }
    }
    if (!imgFile) return;
    e.preventDefault();
    searchModal.openWithImageFile(imgFile);
  }
</script>

<!-- ========================================================= -->
<!-- 1. CAREEM-STYLE FULL-VIEWPORT FOOD HERO (Screenshot 1)    -->
<!-- ========================================================= -->
{#if !isMartMode}
  <section
    class="kazi-hero-always-dark relative w-full h-[calc(100vh-4rem)] min-h-[540px] max-h-[820px] bg-[#04110D] text-white overflow-hidden flex flex-col items-center justify-center"
  >
    <!-- Overhead Moody Editorial Food Table Photo -->
    <img
      src="/images/food/food-hero.jpg"
      alt="KAZI Food Delivery"
      class="absolute inset-0 w-full h-full object-cover object-center scale-[1.01] select-none pointer-events-none"
    />

    <!-- Cinematic Dark Vignette Overlay -->
    <div
      class="absolute inset-0 bg-gradient-to-b from-[#04110D]/72 via-[#04110D]/42 to-[#04110D]/86 pointer-events-none"
    ></div>
    <div
      class="absolute inset-0 pointer-events-none"
      style="background: radial-gradient(circle at 50% 48%, rgba(4, 17, 13, 0.56) 0%, rgba(4, 17, 13, 0.22) 55%, rgba(4, 17, 13, 0.78) 100%);"
    ></div>

    <!-- Centered Headline + Pill Search + Feature Badges -->
    <div
      class="relative z-10 w-full max-w-3xl mx-auto px-5 text-center flex flex-col items-center"
    >
      <!-- Eyebrow Badge -->
      <div
        class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-[#00EB79] tracking-wide mb-3 drop-shadow"
      >
        <UtensilsCrossed class="w-4 h-4" />
        <span>{t('kazi_food')}</span>
      </div>

      <!-- Big Centered Headline -->
      <h1
        class="text-4xl sm:text-6xl md:text-[64px] font-black tracking-tight leading-[1.08] mb-3.5 drop-shadow-[0_6px_24px_rgba(0,0,0,0.55)]"
      >
        {#if isBn}
          <span class="text-white">সময়মতো পাবেন</span>
          <span class="text-[#00EB79]"> পছন্দের খাবার</span><span class="text-white">,</span>
          <br />
          <span class="text-white">যেকোনো সময়</span>
        {:else}
          <span class="text-white">Get your </span>
          <span class="text-[#00EB79]">food</span>
          <span class="text-white"> on time,</span>
          <br />
          <span class="text-white">anytime</span>
        {/if}
      </h1>

      <p
        class="text-sm sm:text-base text-white/85 font-medium mb-7 max-w-xl drop-shadow"
      >
        {t('your_favourite_restaurants_delivered_in_minutes')}
      </p>

      <!-- Careem Signature White Pill Location + Search Bar -->
      <form
        onsubmit={handleFoodHeroSearch}
        data-keep-light
        class="w-full max-w-[600px] h-14 sm:h-[58px] rounded-full bg-white shadow-[0_18px_45px_rgba(0,0,0,0.48)] flex items-center pl-2 pr-2.5 border border-white/85 focus-within:ring-4 focus-within:ring-[#00EB79]/35 transition-all"
      >
        <!-- Location Selector Inside Pill -->
        <button
          type="button"
          onclick={() => (showLocationModal = true)}
          data-keep-light
          class="flex items-center gap-1.5 pl-3.5 pr-3 h-10 rounded-full hover:bg-slate-100 text-slate-900 text-xs sm:text-sm font-bold transition-colors shrink-0 cursor-pointer"
        >
          <MapPin class="w-4 h-4 text-[#00B860] shrink-0" />
          <span class="truncate max-w-[85px] sm:max-w-[125px]"
            >{userLocation.areaName || currentLocationName}</span
          >
          <ChevronDown class="w-3.5 h-3.5 text-slate-500 shrink-0" />
        </button>

        <span class="w-px h-6 bg-slate-200 shrink-0 mx-1"></span>

        <!-- Search Input -->
        <input
          type="text"
          bind:value={searchQuery}
          onpaste={handleSearchPaste}
          placeholder={t('search_for_restaurants_or_dish')}
          data-keep-light
          class="flex-1 min-w-0 bg-transparent border-0 outline-none px-2.5 text-xs sm:text-sm font-medium text-slate-800 placeholder:text-slate-400"
        />

        {#if searchQuery}
          <button
            type="button"
            onclick={clearSearch}
            aria-label="Clear search"
            data-keep-light
            class="w-7 h-7 rounded-full hover:bg-slate-100 text-slate-500 flex items-center justify-center shrink-0 cursor-pointer mr-1"
          >
            <X class="w-3.5 h-3.5" />
          </button>
        {/if}

        <button
          type="submit"
          aria-label="Search food"
          data-keep-light
          class="w-10 h-10 rounded-full hover:bg-emerald-50 text-slate-800 hover:text-emerald-700 flex items-center justify-center transition-colors shrink-0 cursor-pointer"
        >
          <Search class="w-5 h-5" />
        </button>
      </form>

      <!-- Two Translucent Dark Highlight Pills -->
      <div class="mt-4 flex items-center justify-center flex-wrap gap-2.5">
        <span
          class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-black/55 backdrop-blur-md border border-white/15 text-xs font-bold text-white"
        >
          <Zap class="w-3.5 h-3.5 text-[#00EB79]" />
          <span>{t('fast_delivery')}</span>
        </span>
        <span
          class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-black/55 backdrop-blur-md border border-white/15 text-xs font-bold text-white"
        >
          <span class="text-[#00EB79] font-black">৳0</span>
          <span>{t('delivery_with_kazi')}</span>
        </span>
      </div>
    </div>

    <!-- Bottom Browse Restaurants Scroll Indicator -->
    <button
      type="button"
      onclick={() => scrollToFoodDiscovery("food-sticky-categories")}
      class="absolute bottom-5 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-2 text-white/85 hover:text-[#00EB79] transition-colors cursor-pointer"
    >
      <span class="text-xs font-semibold tracking-wide"
        >{t('browse_restaurants_146')}</span
      >
      <span class="w-[1.5px] h-7 bg-gradient-to-b from-[#00EB79] to-transparent"
      ></span>
    </button>
  </section>
{/if}

