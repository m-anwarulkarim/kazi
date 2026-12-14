<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
  import { ChevronDown, MapPin, Search, UtensilsCrossed, X, Zap } from "lucide-svelte";
  import { searchModal } from "$lib/stores/search-modal.svelte";
  import { imageFromClipboard } from "$lib/utils/clipboard-image";
  import SearchAssistButtons from "$lib/components/shared/search-assist-buttons.svelte";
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
    const imgFile = imageFromClipboard(e);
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
        <span class="text-white">Get your </span>
        <span class="text-[#00EB79]">food</span>
        <span class="text-white"> on time,</span>
        <br />
        <span class="text-white">anytime</span>
      </h1>

      <p
        class="text-sm sm:text-base text-white/85 font-medium mb-7 max-w-xl drop-shadow"
      >
        {t('your_favourite_restaurants_delivered_in_minutes')}
      </p>

      <!-- Flagship Luminous Double-Bezel Location + Search Pill -->
      <form
        onsubmit={handleFoodHeroSearch}
        class="group relative w-full max-w-[680px]"
        role="search"
        aria-label="Search restaurants and dishes"
      >
        <div
          class="pointer-events-none absolute -inset-1.5 rounded-full bg-gradient-to-r from-[#00EB79]/40 via-emerald-300/20 to-teal-400/35 blur-xl opacity-50 transition-all duration-500 group-hover:opacity-80 group-focus-within:opacity-100 group-focus-within:blur-2xl"
          aria-hidden="true"
        ></div>
        <div
          class="relative rounded-full p-[1.5px] bg-gradient-to-r from-[#00EB79]/75 via-white/30 to-emerald-300/55 transition-all duration-300 group-focus-within:from-[#00EB79] group-focus-within:via-[#7CFFB9]/80 group-focus-within:to-[#00EB79]"
        >
          <div
            class="relative w-full h-14 sm:h-[60px] rounded-full bg-[#061A13]/88 backdrop-blur-2xl shadow-[0_24px_60px_-12px_rgba(0,0,0,0.75),inset_0_1px_0_rgba(255,255,255,0.16)] flex items-center pl-2 pr-2 sm:pr-2.5 gap-1"
          >
            <!-- Location Selector Inside Pill -->
            <button
              type="button"
              onclick={() => (showLocationModal = true)}
              class="flex items-center gap-1.5 pl-3 pr-2.5 h-10 rounded-full bg-white/[0.07] hover:bg-[#00EB79]/18 border border-white/12 hover:border-[#00EB79]/45 text-white text-xs sm:text-sm font-bold transition-all shrink-0 cursor-pointer"
            >
              <MapPin class="w-4 h-4 text-[#00EB79] shrink-0" />
              <span class="truncate max-w-[85px] sm:max-w-[125px]"
                >{userLocation.areaName || currentLocationName}</span
              >
              <ChevronDown class="w-3.5 h-3.5 text-white/65 shrink-0" />
            </button>

            <span class="w-px h-6 bg-white/15 shrink-0 mx-1" aria-hidden="true"></span>

            <!-- Search Input -->
            <input
              type="text"
              bind:value={searchQuery}
              onpaste={handleSearchPaste}
              placeholder={t('search_for_restaurants_or_dish')}
              class="flex-1 min-w-0 bg-transparent border-0 outline-none px-2 text-xs sm:text-[15px] font-medium text-white placeholder:text-white/55"
            />

            {#if searchQuery}
              <button
                type="button"
                onclick={clearSearch}
                aria-label="Clear search"
                class="w-7 h-7 rounded-full hover:bg-white/12 text-white/60 hover:text-white flex items-center justify-center shrink-0 cursor-pointer"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            {/if}

            <SearchAssistButtons buttonClass="h-9 w-9 sm:h-10 sm:w-10 rounded-full bg-white/[0.07] hover:bg-[#00EB79]/18 border border-white/12 hover:border-[#00EB79]/45 text-white/85 hover:text-[#00EB79] transition-all" />

            <button
              type="submit"
              aria-label="Search food"
              class="h-10 sm:h-11 px-3.5 sm:px-5 rounded-full bg-gradient-to-r from-[#00EB79] via-[#1AF58D] to-[#00D676] hover:from-[#12F586] hover:to-[#00E07C] text-[#041811] font-black text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 shadow-[0_6px_22px_rgba(0,235,121,0.42)] hover:shadow-[0_8px_28px_rgba(0,235,121,0.65)] active:scale-[0.97] transition-all shrink-0 cursor-pointer"
            >
              <Search class="w-4 h-4" strokeWidth={2.5} />
              <span class="hidden sm:inline">{i18n.isBangla ? 'খুঁজুন' : 'Search'}</span>
            </button>
          </div>
        </div>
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
          <span class="text-[#00EB79] font-black">{i18n.formatPrice(0)}</span>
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

