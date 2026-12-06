<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { ChevronDown, ChevronLeft, ChevronRight, MapPin } from "lucide-svelte";
  import SearchField from "$lib/components/shared/search-field.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import type { RestaurantNearby } from "../_lib/types";

  interface Props {
    activeSliderItems: any;
    canScrollLeft: boolean;
    canScrollRight: boolean;
    checkScrollPosition: (...args: any[]) => any;
    cuisineSliderRef: HTMLDivElement | null;
    currentLocationName: any;
    handleCuisineItemClick: (...args: any[]) => any;
    handleFoodSearchSubmit: (...args: any[]) => any;
    handleSliderMouseDown: (...args: any[]) => any;
    handleSliderMouseLeave: (...args: any[]) => any;
    handleSliderMouseMove: (...args: any[]) => any;
    handleSliderMouseUp: (...args: any[]) => any;
    isBn: any;
    isDragging: boolean;
    isSliderHovered: boolean;
    loading: boolean;
    restaurants: RestaurantNearby[];
    scrollToFoodDiscovery: (...args: any[]) => any;
    searchQuery: string;
    clearSearch: () => void;
    selectedCuisine: string;
    showLocationModal: boolean;
    slideCuisines: (...args: any[]) => any;
  }

  let {
    activeSliderItems,
    canScrollLeft,
    canScrollRight,
    checkScrollPosition,
    cuisineSliderRef = $bindable(),
    currentLocationName,
    handleCuisineItemClick,
    handleFoodSearchSubmit,
    handleSliderMouseDown,
    handleSliderMouseLeave,
    handleSliderMouseMove,
    handleSliderMouseUp,
    isBn,
    isDragging,
    isSliderHovered = $bindable(),
    loading,
    restaurants,
    scrollToFoodDiscovery,
    searchQuery = $bindable(),
    clearSearch,
    selectedCuisine = $bindable(),
    showLocationModal = $bindable(),
    slideCuisines,
  }: Props = $props();

</script>

<!-- ========================================================= -->
<!-- 2. CATEGORY & MINI-SEARCH DOCK (Screenshot 2)              -->
<!--    Intentionally NOT sticky: scrolls away with the page    -->
<!--    like a normal section (per explicit request).           -->
<!-- ========================================================= -->
<section
  id="food-sticky-categories"
  class="relative w-full bg-white/95 dark:bg-[#071913]/95 backdrop-blur-xl border-b border-slate-200/85 dark:border-white/10 shadow-[0_4px_20px_rgba(0,0,0,0.04)] dark:shadow-[0_6px_24px_rgba(0,0,0,0.35)] transition-colors"
>
  <div class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 py-3">
    <div class="flex flex-col md:flex-row md:items-center gap-3 md:gap-6">
      <!-- Left Compact Location + Restaurant Search Column -->
      <div class="w-full md:w-64 lg:w-72 shrink-0 flex flex-col gap-1.5">
        <div class="flex items-center justify-between gap-2">
          <button
            type="button"
            onclick={() => (showLocationModal = true)}
            class="inline-flex items-center gap-1.5 text-xs font-extrabold text-slate-800 dark:text-white hover:text-[#00EB79] transition-colors cursor-pointer"
          >
            <MapPin class="w-3.5 h-3.5 text-[#00B860] dark:text-[#00EB79] shrink-0" />
            <span class="truncate max-w-[180px]"
              >{userLocation.areaName || currentLocationName}</span
            >
            <ChevronDown class="w-3.5 h-3.5 text-slate-400 shrink-0" />
          </button>

        </div>

        <SearchField
          bind:value={searchQuery}
          placeholder={t('search_for_restaurants')}
          onsubmit={() => handleFoodSearchSubmit()}
          onclear={clearSearch}
        />
      </div>

      <!-- Right Horizontal Scrollable Circular Categories Strip -->
      <div class="flex-1 min-w-0 relative group/slider">
        {#if canScrollLeft}
          <button
            type="button"
            onclick={() => slideCuisines("left")}
            aria-label="Previous categories"
            class="cuisine-nav-btn hidden sm:flex absolute -left-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
          >
            <ChevronLeft class="w-4 h-4" />
          </button>
        {/if}

        {#if canScrollRight}
          <button
            type="button"
            onclick={() => slideCuisines("right")}
            aria-label="Next categories"
            class="cuisine-nav-btn hidden sm:flex absolute -right-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
          >
            <ChevronRight class="w-4 h-4" />
          </button>
        {/if}

        <div
          bind:this={cuisineSliderRef}
          onscroll={checkScrollPosition}
          onmouseenter={() => (isSliderHovered = true)}
          onmouseleave={handleSliderMouseLeave}
          ontouchstart={() => (isSliderHovered = true)}
          ontouchend={() => (isSliderHovered = false)}
          onmousedown={handleSliderMouseDown}
          onmousemove={handleSliderMouseMove}
          onmouseup={handleSliderMouseUp}
          class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-0.5 select-none {isDragging
            ? 'cursor-grabbing scroll-auto'
            : 'cursor-grab scroll-smooth'}"
          style="scroll-behavior: {isDragging
            ? 'auto'
            : 'smooth'}; -webkit-overflow-scrolling: touch;"
        >
          <!-- Dynamic Circular Food Categories -->
          {#each activeSliderItems as cuisine}
            {@const isSel = selectedCuisine === cuisine.id}
            <button
              type="button"
              onclick={() => handleCuisineItemClick(cuisine.id)}
              class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
            >
              <div
                class="w-13 h-13 sm:w-14 sm:h-14 rounded-full overflow-hidden border p-0.5 transition-all duration-200 group-hover:scale-105 {isSel
                  ? 'border-[#00EB79] ring-2 ring-[#00EB79]/45 shadow-sm'
                  : 'border-slate-200 dark:border-white/12 bg-slate-50 dark:bg-white/5 group-hover:border-[#00EB79]/60'}"
              >
                <img
                  src={cuisine.imageUrl}
                  alt={cuisine.title}
                  loading="lazy"
                  class="w-full h-full object-cover rounded-full pointer-events-none"
                />
              </div>
              <span
                class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 transition-colors {isSel
                  ? 'text-emerald-700 dark:text-[#00EB79]'
                  : 'text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]'}"
              >
                {cuisine.title}
              </span>
            </button>
          {/each}

          <!-- Careem "Exclusive Offers" Special Badge -->
          <button
            type="button"
            onclick={() => scrollToFoodDiscovery("food-offers-section")}
            class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
          >
            <div
              class="w-13 h-13 sm:w-14 sm:h-14 rounded-full bg-cyan-50 dark:bg-emerald-500/15 border border-cyan-200/80 dark:border-[#00EB79]/30 flex items-center justify-center group-hover:border-[#00EB79] group-hover:scale-105 transition-all"
            >
              <span
                class="text-[11px] font-black text-emerald-700 dark:text-[#00EB79] tracking-tight"
              >
                KAZI+
              </span>
            </div>
            <span
              class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]"
            >
              {t('exclusive_offers')}
            </span>
          </button>
        </div>
      </div>
    </div>
  </div>
</section>

