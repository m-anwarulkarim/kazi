<script lang="ts">
  import { ArrowLeft, ArrowRight, Sparkles } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { topBrands } from "../_lib/brand-data";

  interface Props {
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
      {#each topBrands as brand}
        <button
          type="button"
          onclick={() => handleBrandClick(brand)}
          class="flex flex-col items-center flex-shrink-0 w-20 sm:w-24 group text-center cursor-pointer transition-transform duration-150 active:scale-95"
        >
          <div
            class="w-14 h-14 sm:w-16 sm:h-16 rounded-full overflow-hidden border transition-all duration-200 relative flex items-center justify-center shadow-2xs group-hover:scale-108 {selectedBrand ===
            brand.id
              ? 'border-violet-500 ring-2 ring-violet-400/40 shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]'
              : 'border-slate-200 dark:border-white/[0.1] bg-white dark:bg-slate-900 group-hover:border-violet-400/30 group-hover:shadow-[0_0_12px_rgba(139,92,246,0.15)]'}"
          >
            {#if brand.logoType === "mcdonalds"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#DA291C] p-2.5"
              >
                <path
                  d="M22 80V50c0-12 7-22 18-22 10 0 16 8 18 18 2-10 8-18 18-18 11 0 18 10 18 22v30h-7V50c0-9-5-16-13-16s-13 7-13 16v30h-6V50c0-9-5-16-13-16s-13 7-13 16v30h-7z"
                  fill="#FFC72C"
                />
              </svg>
            {:else if brand.logoType === "kfc"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#1a1a2e] border border-white/10 p-0.5"
              >
                <circle cx="50" cy="50" r="48" fill="#A3080C" />
                <rect x="26" y="2" width="15" height="96" fill="white" />
                <rect x="59" y="2" width="15" height="96" fill="white" />
                <circle cx="50" cy="50" r="26" fill="white" />
                <text
                  x="50"
                  y="57"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="18"
                  fill="#A3080C"
                  text-anchor="middle">KFC</text
                >
              </svg>
            {:else if brand.logoType === "kacchi"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#181510] p-1"
              >
                <circle
                  cx="50"
                  cy="50"
                  r="44"
                  fill="#241B10"
                  stroke="#D4AF37"
                  stroke-width="2"
                />
                <text
                  x="50"
                  y="44"
                  font-family="'Hind Siliguri', sans-serif"
                  font-weight="900"
                  font-size="12"
                  fill="#D4AF37"
                  text-anchor="middle">কাচ্চি ভাই</text
                >
                <text
                  x="50"
                  y="62"
                  font-family="Arial, sans-serif"
                  font-weight="800"
                  font-size="7.5"
                  fill="#F5DEB3"
                  text-anchor="middle">KACCHI BHAI</text
                >
              </svg>
            {:else if brand.logoType === "sultans"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#3D0A13] p-1"
              >
                <circle
                  cx="50"
                  cy="50"
                  r="44"
                  fill="#58081A"
                  stroke="#E6C280"
                  stroke-width="2"
                />
                <text
                  x="50"
                  y="44"
                  font-family="'Hind Siliguri', sans-serif"
                  font-weight="900"
                  font-size="10.5"
                  fill="#E6C280"
                  text-anchor="middle">সুলতান্স ডাইন</text
                >
                <text
                  x="50"
                  y="62"
                  font-family="Arial, sans-serif"
                  font-weight="800"
                  font-size="7"
                  fill="#FFF8E7"
                  text-anchor="middle">SULTAN'S DINE</text
                >
              </svg>
            {:else if brand.logoType === "chillox"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-black p-1"
              >
                <circle
                  cx="50"
                  cy="50"
                  r="44"
                  fill="#141414"
                  stroke="#FFD200"
                  stroke-width="2"
                />
                <text
                  x="50"
                  y="56"
                  font-family="Impact, Arial, sans-serif"
                  font-weight="900"
                  font-size="14"
                  fill="#FFD200"
                  text-anchor="middle">CHILLOX</text
                >
              </svg>
            {:else if brand.logoType === "pizzahut"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#EE3124] p-1"
              >
                <circle cx="50" cy="50" r="44" fill="#EE3124" />
                <path
                  d="M20 50 Q50 34 80 50 L75 60 Q50 48 25 60 Z"
                  fill="#FFC836"
                />
                <text
                  x="50"
                  y="75"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="11"
                  fill="white"
                  text-anchor="middle">PIZZA HUT</text
                >
              </svg>
            {:else if brand.logoType === "burgerking"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#005A9C] p-1"
              >
                <circle cx="50" cy="50" r="44" fill="#D62300" />
                <ellipse cx="50" cy="36" rx="30" ry="11" fill="#FBB034" />
                <ellipse cx="50" cy="64" rx="30" ry="11" fill="#FBB034" />
                <text
                  x="50"
                  y="53"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="10"
                  fill="white"
                  text-anchor="middle">BURGER KING</text
                >
              </svg>
            {:else if brand.logoType === "dominos"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#006491] p-1"
              >
                <g transform="translate(30, 24) rotate(45)">
                  <rect
                    x="0"
                    y="0"
                    width="22"
                    height="22"
                    rx="4"
                    fill="#E31837"
                  />
                  <circle cx="11" cy="11" r="3.5" fill="white" />
                  <rect
                    x="25"
                    y="0"
                    width="22"
                    height="22"
                    rx="4"
                    fill="#006491"
                  />
                  <circle cx="31" cy="6" r="3.5" fill="white" />
                  <circle cx="41" cy="16" r="3.5" fill="white" />
                </g>
              </svg>
            {:else if brand.logoType === "takeout"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#2B1B17] p-1"
              >
                <circle
                  cx="50"
                  cy="50"
                  r="44"
                  fill="#3D2B1F"
                  stroke="#E5A65E"
                  stroke-width="2"
                />
                <text
                  x="50"
                  y="55"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="13"
                  fill="#E5A65E"
                  text-anchor="middle">TAKEOUT</text
                >
              </svg>
            {:else if brand.logoType === "secretrecipe"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#C8102E] p-1"
              >
                <text
                  x="50"
                  y="44"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="10.5"
                  fill="white"
                  text-anchor="middle">Secret</text
                >
                <text
                  x="50"
                  y="60"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="10.5"
                  fill="white"
                  text-anchor="middle">Recipe</text
                >
              </svg>
            {:else if brand.logoType === "cp"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#E51B24] p-1"
              >
                <circle cx="50" cy="50" r="40" fill="#FEE300" />
                <text
                  x="50"
                  y="58"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="22"
                  fill="#E51B24"
                  text-anchor="middle">CP</text
                >
              </svg>
            {:else if brand.logoType === "bfc"}
              <svg
                viewBox="0 0 100 100"
                class="w-full h-full rounded-full bg-[#ED1C24] p-1"
              >
                <circle cx="50" cy="50" r="44" fill="#ED1C24" />
                <text
                  x="50"
                  y="57"
                  font-family="Arial, sans-serif"
                  font-weight="900"
                  font-size="22"
                  fill="white"
                  text-anchor="middle">BFC</text
                >
              </svg>
            {/if}
          </div>

          <div
            class="mt-1.5 w-full px-1.5 py-0.5 rounded-lg bg-slate-100 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] group-hover:bg-violet-50 dark:group-hover:bg-violet-500/10 group-hover:border-violet-400/20 transition-all text-center"
          >
            <span
              class="text-[11px] sm:text-xs font-bold text-violet-700 dark:text-violet-400 block truncate"
            >
              {brand.name}
            </span>
          </div>
        </button>
      {/each}
    </div>
  </div>
</section>

