<script lang="ts">
  import { ArrowLeft, ArrowRight, Sparkles, Store } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { mediaUrl } from "$lib/utils/media-url";
  import type { RestaurantNearby } from "../_lib/types";

  interface Props {
    /** Real merchants near the customer, already ranked. */
    brands: RestaurantNearby[];
    brandSliderRef: HTMLDivElement | null;
    canBrandScrollLeft: boolean;
    canBrandScrollRight: boolean;
    checkBrandScrollPosition: (...args: any[]) => any;
    handleBrandClick: (...args: any[]) => any;
    handleBrandSliderMouseDown: (...args: any[]) => any;
    handleBrandSliderMouseLeave: (...args: any[]) => any;
    handleBrandSliderMouseMove: (...args: any[]) => any;
    handleBrandSliderMouseUp: (...args: any[]) => any;
    isBrandDragging: boolean;
    isBrandSliderHovered: boolean;
    selectedBrand: string | null;
    slideBrands: (...args: any[]) => any;
  }

  let {
    brands,
    brandSliderRef = $bindable(),
    canBrandScrollLeft,
    canBrandScrollRight,
    checkBrandScrollPosition,
    handleBrandClick,
    handleBrandSliderMouseDown,
    handleBrandSliderMouseLeave,
    handleBrandSliderMouseMove,
    handleBrandSliderMouseUp,
    isBrandDragging,
    isBrandSliderHovered = $bindable(),
    selectedBrand,
    slideBrands,
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- 2.5 COMPACT CLEAN TOP BRANDS SLIDER        -->
<!-- ========================================== -->
{#if brands.length > 0}
<section class="space-y-2 pt-0.5">
  <div class="flex items-center justify-between">
    <h2
      class="text-base sm:text-lg font-black tracking-tight text-slate-900 dark:text-white flex items-center gap-2"
    >
      <Sparkles class="w-4 h-4 text-amber-500 dark:text-amber-400" />
      {t("popular_brands_title")}
    </h2>
  </div>

  <!-- Slider Track Wrapper with Floating Navigation Buttons -->
  <div class="relative group/brand-slider">
    {#if canBrandScrollLeft}
      <button
        type="button"
        onclick={() => slideBrands("left")}
        aria-label="Previous brands"
        class="absolute -left-2 sm:-left-3 top-7 sm:top-8 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
      >
        <ArrowLeft class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
      </button>
    {/if}

    {#if canBrandScrollRight}
      <button
        type="button"
        onclick={() => slideBrands("right")}
        aria-label="Next brands"
        class="absolute -right-2 sm:-right-3 top-7 sm:top-8 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
      >
        <ArrowRight class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
      </button>
    {/if}

    <!-- Scrollable Track -->
    <div
      bind:this={brandSliderRef}
      onscroll={checkBrandScrollPosition}
      onmouseenter={() => (isBrandSliderHovered = true)}
      onmouseleave={handleBrandSliderMouseLeave}
      ontouchstart={() => (isBrandSliderHovered = true)}
      ontouchend={() => (isBrandSliderHovered = false)}
      onmousedown={handleBrandSliderMouseDown}
      onmousemove={handleBrandSliderMouseMove}
      onmouseup={handleBrandSliderMouseUp}
      class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none {isBrandDragging
        ? 'cursor-grabbing scroll-auto'
        : 'cursor-grab scroll-smooth'}"
      style="scroll-behavior: {isBrandDragging
        ? 'auto'
        : 'smooth'}; -webkit-overflow-scrolling: touch;"
    >
      {#each brands as brand (brand.id)}
        <button
          type="button"
          onclick={() => handleBrandClick(brand)}
          class="flex flex-col items-center flex-shrink-0 w-20 sm:w-24 group text-center cursor-pointer transition-transform duration-150 active:scale-95"
        >
          <div
            class="w-14 h-14 sm:w-16 sm:h-16 rounded-full overflow-hidden border transition-all duration-200 relative flex items-center justify-center shadow-2xs group-hover:scale-108 {selectedBrand ===
            brand.id
              ? 'border-violet-500 ring-2 ring-violet-400/40'
              : 'border-slate-200 dark:border-white/[0.1] bg-white dark:bg-slate-900 group-hover:border-violet-400/30'}"
          >
            {#if brand.logo_url || brand.cover_image_url}
              <img src={mediaUrl(brand.logo_url || brand.cover_image_url)} alt={brand.business_name} class="w-full h-full object-cover" loading="lazy" />
            {:else}
              <Store class="w-6 h-6 text-slate-400" />
            {/if}
          </div>
          <span class="mt-1.5 text-[11px] sm:text-xs font-bold text-slate-700 dark:text-slate-300 group-hover:text-violet-600 dark:group-hover:text-violet-300 transition-colors line-clamp-2 leading-tight">
            {brand.business_name}
          </span>
        </button>
      {/each}
    </div>
  </div>
</section>
{/if}
