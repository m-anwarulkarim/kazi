<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Clock, Flame, MapPin } from "lucide-svelte";
  import { formatNumber, t } from "$lib/i18n/index.svelte.js";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import type { AITrendingItem, RestaurantNearby } from "../_lib/types";

  interface Props {
    aiTrending: AITrendingItem[];
    restaurants: RestaurantNearby[];
  }

  let {
    aiTrending,
    restaurants,
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- AI TRENDING (ট্রেন্ডিং এখন)                 -->
<!-- ========================================== -->
{#if aiTrending.length > 0}
  <section class="space-y-4">
    <div>
      <h2
        class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
      >
        <Flame class="w-5 h-5 text-rose-500 dark:text-rose-400" />
        <span>{t("trending_now")}</span>
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
        {t("trending_now_sub")}
      </p>
    </div>
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
      {#each aiTrending as item, i}
        {@const trendEta = getDeliveryEstimate({
          distanceKm: item.distance_km,
          prepTimeMin: item.prep_time_avg || 25,
        })}
        <a
          href={item.merchant_id
            ? `/restaurants/${item.merchant_id}`
            : "/search?q=" + encodeURIComponent(item.name)}
          class="flex items-center gap-3 p-3 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] hover:border-rose-400/30 shadow-xs hover:shadow-md dark:shadow-none transition-all group"
        >
          <div
            class="w-9 h-9 rounded-xl bg-rose-500/10 text-rose-500 dark:text-rose-400 flex items-center justify-center shrink-0 font-black text-sm"
          >
            {formatNumber(i + 1)}
          </div>
          <div class="flex-1 min-w-0">
            <p
              class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-rose-600 dark:group-hover:text-rose-400 transition-colors"
            >
              {item.name}
            </p>
            <p
              class="text-[10px] text-slate-500 dark:text-slate-400 truncate"
            >
              {item.restaurant_name}
            </p>
            <div class="flex items-center gap-2 mt-1 text-[9px] font-bold">
              <span
                class="inline-flex items-center gap-0.5 text-cyan-600 dark:text-cyan-400"
              >
                <MapPin class="w-2.5 h-2.5" />
                {trendEta.distanceText}
              </span>
              <span
                class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400"
              >
                <Clock class="w-2.5 h-2.5" />
                {trendEta.etaShortText}
              </span>
            </div>
          </div>
          <Badge
            class="bg-rose-500/10 text-rose-500 dark:text-rose-400 border-rose-500/20 text-[10px] shrink-0"
          >
            {formatNumber(item.order_count)}+ {t("orders_count_badge")}
          </Badge>
        </a>
      {/each}
    </div>
  </section>
{/if}

