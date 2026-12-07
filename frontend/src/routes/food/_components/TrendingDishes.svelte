<script lang="ts">
  import { sectionSize } from "$lib/utils/section-size.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import ProductImage from "$lib/components/food/product-image.svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Clock, Flame, MapPin, Plus } from "lucide-svelte";
  import { formatPrice, t } from "$lib/i18n/index.svelte.js";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { userLocation } from "$lib/stores/location.svelte";
  import type { RestaurantNearby } from "../_lib/types";

  interface Props {
    filteredDishes: any;
    handleAddToCart: (...args: any[]) => any;
    loadingDishes: boolean;
    restaurants: RestaurantNearby[];
  }

  let {
    filteredDishes,
    handleAddToCart,
    loadingDishes,
    restaurants,
  }: Props = $props();

  let pages = $state(1);
  const shown = $derived(filteredDishes.slice(0, pages * sectionSize()));
</script>

<!-- ========================================== -->
<!-- 8. RAPPI TRENDING DISHES (1-CLICK CART)    -->
<!-- ========================================== -->
<section class="space-y-4">
  <div class="flex items-center justify-between">
    <div>
      <h2
        class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
      >
        <Flame class="w-5 h-5 text-amber-500 dark:text-amber-400" />
        <span>{t("trending_dishes_title")}</span>
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
        {t("trending_dishes_sub")}
      </p>
    </div>
  </div>

  {#if loadingDishes && filteredDishes.length === 0}
    <div class="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3 sm:gap-4">
      {#each [1, 2, 3, 4, 5, 6] as _}
        <div
          class="h-28 rounded-2xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"
        ></div>
      {/each}
    </div>
  {:else}
    <div class="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-3 sm:gap-4">
      {#each shown as dish}
        {@const finalPrice =
          dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
        {@const dishEta = getDeliveryEstimate({
          distanceKm: dish.distanceKm,
          merchantLat: dish.merchantLat,
          merchantLng: dish.merchantLng,
          userLat: userLocation.lat,
          userLng: userLocation.lng,
          prepTimeMin: dish.prepTime,
        })}
        <div
          class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-2.5 sm:p-3.5 flex min-w-0 flex-col sm:flex-row sm:items-center gap-2.5 sm:gap-3.5 shadow-xs hover:shadow-md dark:shadow-none hover:border-violet-400/30 dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.08)] transition-all group"
        >
          <a
            href="/restaurants/{dish.restaurantId}"
            class="relative w-full aspect-square sm:w-20 sm:h-20 rounded-xl overflow-hidden bg-slate-100 dark:bg-white/[0.04] shrink-0 block cursor-pointer"
            title="{dish.restaurantName} - {dish.name}"
          >
            <ProductImage fill src={dish.imageUrl} alt={dish.name} class="group-hover:scale-105 transition-transform duration-300" />
            {#if dish.discountPrice > 0}
              <span
                class="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-rose-500/90 text-white font-bold text-[8px]"
              >
                {t("offer_tag")}
              </span>
            {/if}
          </a>

          <div class="w-full flex-1 min-w-0">
            <a
              href="/restaurants/{dish.restaurantId}"
              class="hover:underline block"
            >
              <p
                class="text-[10px] font-bold text-slate-500 dark:text-slate-400 truncate"
              >
                {dish.restaurantName}
              </p>
              <h4
                class="font-bold text-xs text-slate-900 dark:text-white truncate leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
              >
                {dish.name}
              </h4>
            </a>
            <p
              class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5"
            >
              {dish.description}
            </p>
            <!-- Distance & Delivery ETA Badges inside Product -->
            <div class="flex flex-wrap items-center gap-1.5 mt-1.5">
              <span
                class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[9px] font-bold"
              >
                <MapPin class="w-2.5 h-2.5 shrink-0" />
                {dishEta.distanceText}
              </span>
              <span
                class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[9px] font-bold"
              >
                <Clock class="w-2.5 h-2.5 shrink-0" />
                {dishEta.etaShortText}
              </span>
            </div>
            <div class="flex flex-wrap items-center justify-between gap-1.5 mt-2">
              <div class="flex items-baseline gap-1.5">
                <span
                  class="text-xs font-black text-slate-900 dark:text-white"
                  >{formatPrice(finalPrice, dish.currency)}</span
                >
                {#if dish.discountPrice > 0}
                  <span
                    class="text-[10px] text-slate-400 dark:text-slate-500 line-through"
                    >{formatPrice(dish.basePrice, dish.currency)}</span
                  >
                {/if}
              </div>
              <Button
                onclick={() => handleAddToCart(dish)}
                size="sm"
                class="h-7 px-2.5 rounded-lg bg-gradient-to-r from-violet-600 to-cyan-500 hover:from-violet-500 hover:to-cyan-400 text-white text-[11px] font-bold shadow-[0_0_10px_rgba(139,92,246,0.3)] cursor-pointer border-0"
              >
                <Plus class="w-3.5 h-3.5 mr-0.5" />
                <span>{t("add")}</span>
              </Button>
            </div>
          </div>
        </div>
      {/each}
    </div>
    {#if shown.length < filteredDishes.length}
      <div class="flex justify-center">
        <Button variant="outline" class="rounded-full px-6 font-bold" onclick={() => pages++}>
          {i18n.isBangla ? "আরও দেখুন" : "See more"} ({filteredDishes.length - shown.length})
        </Button>
      </div>
    {/if}
  {/if}
</section>

