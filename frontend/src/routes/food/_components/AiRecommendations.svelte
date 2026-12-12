<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Clock, MapPin, Sparkles, Star, Store } from "lucide-svelte";
  import { getDeliveryEstimate, DEFAULT_PREP_TIME_MIN } from "$lib/utils/delivery-eta";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import type { AIRecommendation, RestaurantNearby } from "../_lib/types";

  interface Props {
    aiRecommendations: AIRecommendation[];
    restaurants: RestaurantNearby[];
  }

  let {
    aiRecommendations,
    restaurants,
  }: Props = $props();

  let isBn = $derived(i18n.locale === "bn");
  let brokenLogos = $state<Record<string, boolean>>({});

  function fallbackStoreFor(rec: AIRecommendation): RestaurantNearby | undefined {
    return restaurants.find((r) => r.id === rec.restaurant_id);
  }
</script>

<!-- ========================================== -->
<!-- AI RECOMMENDATIONS (For You)              -->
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
        {@const store = fallbackStoreFor(rec)}
        {@const logo = rec.logo_url || store?.logo_url || rec.cover_image_url || store?.cover_image_url || ""}
        {@const cover = rec.cover_image_url || store?.cover_image_url || ""}
        {@const recEta = getDeliveryEstimate({
          distanceKm: rec.distance_km ?? store?.distance_km,
          prepTimeMin: rec.prep_time_avg || store?.prep_time_avg || DEFAULT_PREP_TIME_MIN,
        })}
        {@const reasonText = isBn
          ? rec.reason_bn || rec.reason
          : rec.reason_en || rec.reason}
        <a
          href="/restaurants/{rec.slug || store?.slug || rec.restaurant_id}"
          class="relative overflow-hidden rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] hover:border-violet-400/40 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.12)] transition-all group text-center flex flex-col"
        >
          {#if cover}
            <div class="relative h-16 w-full overflow-hidden bg-slate-900">
              <img
                src={cover}
                alt={rec.restaurant_name}
                loading="lazy"
                decoding="async"
                class="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
              />
              <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/20 to-transparent"></div>
              {#if (rec.rating_avg || store?.rating_avg || 0) > 0}
                <span class="absolute top-1.5 right-1.5 inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full bg-black/65 backdrop-blur-md text-amber-300 text-[9px] font-bold">
                  <Star class="w-2.5 h-2.5 fill-amber-300" />
                  {(rec.rating_avg || store?.rating_avg || 0).toFixed(1)}
                </span>
              {/if}
            </div>
          {/if}
          <div class="p-3.5 {cover ? '-mt-7' : ''} relative z-10 flex-1 flex flex-col items-center">
            <div
              class="w-12 h-12 rounded-xl bg-white dark:bg-[#071a13] border border-slate-200 dark:border-white/15 shadow-sm overflow-hidden flex items-center justify-center mb-2 group-hover:scale-105 transition-transform"
            >
              {#if logo && !brokenLogos[rec.restaurant_id]}
                <img
                  src={logo}
                  alt={rec.restaurant_name}
                  loading="lazy"
                  decoding="async"
                  class="w-full h-full object-cover"
                  onerror={() => (brokenLogos = { ...brokenLogos, [rec.restaurant_id]: true })}
                />
              {:else}
                <Store class="w-5 h-5 text-violet-600 dark:text-violet-400" />
              {/if}
            </div>
            <h4
              class="text-xs font-bold text-slate-900 dark:text-white truncate max-w-full group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
            >
              {rec.restaurant_name}
            </h4>
            <div
              class="flex items-center justify-center gap-2 mt-1.5 text-[9px] font-bold"
            >
              {#if recEta.distanceKm >= 0}
                <span
                  class="inline-flex items-center gap-0.5 text-cyan-600 dark:text-cyan-400"
                >
                  <MapPin class="w-2.5 h-2.5" />
                  {recEta.distanceText}
                </span>
              {/if}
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
              {reasonText}
            </Badge>
          </div>
        </a>
      {/each}
    </div>
  </section>
{/if}

