<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Clock, MapPin, Sparkles, Store } from "lucide-svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { t } from "$lib/i18n/index.svelte.js";
  import type { AIRecommendation, RestaurantNearby } from "../_lib/types";

  interface Props {
    aiRecommendations: AIRecommendation[];
    restaurants: RestaurantNearby[];
  }

  let {
    aiRecommendations,
    restaurants,
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- AI RECOMMENDATIONS (আপনার জন্য)            -->
<!-- ========================================== -->
{#if aiRecommendations.length > 0}
  <section class="space-y-4">
    <div>
      <h2
        class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
      >
        <Sparkles class="w-5 h-5 text-violet-600 dark:text-violet-400" />
        <span>{t("recommended_for_you")}</span>
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
        {t("recommended_for_you_sub")}
      </p>
    </div>
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
      {#each aiRecommendations as rec}
        {@const recEta = getDeliveryEstimate({
          distanceKm: rec.distance_km,
          prepTimeMin: rec.prep_time_avg || 25,
        })}
        <a
          href="/restaurants/{rec.restaurant_id}"
          class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-3.5 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.1)] transition-all group text-center"
        >
          <div
            class="w-12 h-12 mx-auto rounded-xl bg-violet-500/10 text-violet-600 dark:text-violet-400 flex items-center justify-center mb-2 group-hover:scale-110 transition-transform"
          >
            <Store class="w-5 h-5" />
          </div>
          <h4
            class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
          >
            {rec.restaurant_name}
          </h4>
          <div
            class="flex items-center justify-center gap-2 mt-1.5 text-[9px] font-bold"
          >
            <span
              class="inline-flex items-center gap-0.5 text-cyan-600 dark:text-cyan-400"
            >
              <MapPin class="w-2.5 h-2.5" />
              {recEta.distanceText}
            </span>
            <span
              class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400"
            >
              <Clock class="w-2.5 h-2.5" />
              {recEta.etaShortText}
            </span>
          </div>
          <Badge
            class="mt-1.5 bg-violet-500/10 text-violet-600 dark:text-violet-400 border-violet-500/20 text-[10px]"
          >
            {rec.reason}
          </Badge>
        </a>
      {/each}
    </div>
  </section>
{/if}

