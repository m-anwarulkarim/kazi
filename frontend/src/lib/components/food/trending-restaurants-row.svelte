<script lang="ts">
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { userLocation } from "$lib/stores/location.svelte";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { ChevronRight, ChevronLeft } from "lucide-svelte";

  let { restaurants, isBn }: { restaurants: any[]; isBn: boolean } = $props();

  let sliderRef = $state<HTMLDivElement | null>(null);

  function scrollRow(ref: HTMLDivElement | null, dir: "left" | "right") {
    if (!ref) return;
    const step = Math.max(ref.clientWidth * 0.75, 320);
    ref.scrollBy({ left: dir === "right" ? step : -step, behavior: "smooth" });
  }
</script>

{#if restaurants.length > 0}
  <section class="space-y-4">
    <div class="flex items-center justify-between gap-3">
      <h2
        class="text-xl sm:text-2xl font-black tracking-tight text-slate-900 dark:text-white"
      >
        {isBn ? "শীর্ষ ট্রেন্ডিং রেস্তোরাঁ" : "Top trending restaurants"}
      </h2>
      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => scrollRow(sliderRef, "left")}
          aria-label="Previous trending"
          class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
        >
          <ChevronLeft class="w-4 h-4" />
        </button>
        <button
          type="button"
          onclick={() => scrollRow(sliderRef, "right")}
          aria-label="Next trending"
          class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
        >
          <ChevronRight class="w-4 h-4" />
        </button>
      </div>
    </div>

    <div
      bind:this={sliderRef}
      class="flex gap-4 overflow-x-auto no-scrollbar scrollbar-none pb-2 scroll-smooth"
    >
      {#each restaurants as rest, idx}
        {@const eta = getDeliveryEstimate({
          distanceKm: rest.distance_km,
          merchantLat: rest.location?.lat,
          merchantLng: rest.location?.lng,
          userLat: userLocation.lat,
          userLng: userLocation.lng,
          prepTimeMin: rest.prep_time_avg || 20,
        })}
        <a
          href="/restaurants/{rest.slug || rest.id}"
          class="group w-[265px] sm:w-[290px] flex-shrink-0 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md transition-all"
        >
          <div class="relative h-40 sm:h-44 w-full overflow-hidden bg-slate-100 dark:bg-[#04110D]">
            <img
              src={rest.banner_url ||
                rest.cover_image_url ||
                "https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800&auto=format&fit=crop&q=80"}
              alt={rest.business_name}
              loading="lazy"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
            />
            <div
              class="absolute inset-0 bg-gradient-to-br from-black/50 via-transparent to-transparent pointer-events-none"
            ></div>
            <!-- Iconic Careem Bold Rank Number (1, 2, 3, 4...) -->
            <span
              class="absolute top-1.5 left-3 text-5xl sm:text-6xl font-black text-white leading-none select-none drop-shadow-[0_4px_12px_rgba(0,0,0,0.65)]"
            >
              {idx + 1}
            </span>
            <!-- Busy Badge -->
            {#if rest.is_busy}
              <span
                class="absolute top-2 right-2 px-2 py-0.5 rounded-full bg-amber-500/90 backdrop-blur-md text-slate-950 text-[10px] font-black pointer-events-none"
                title={i18n.isBangla
                  ? "দোকান এখন ব্যস্ত — ডেলিভারিতে একটু বেশি সময় লাগতে পারে"
                  : "This store is busy — delivery may take a little longer"}
              >
                {i18n.isBangla
                  ? `ব্যস্ত +${formatNumber(rest.eta_extra_minutes || 15)} মিনিট`
                  : `Busy +${rest.eta_extra_minutes || 15} min`}
              </span>
            {/if}
          </div>
          <div class="p-3.5 space-y-1">
            <h3
              class="text-sm sm:text-[15px] font-extrabold text-slate-900 dark:text-white truncate group-hover:text-emerald-600 dark:group-hover:text-[#00EB79] transition-colors"
            >
              {rest.business_name}
            </h3>
            <div
              class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-[#9dc2b5]"
            >
              <span
                class="inline-flex items-center gap-0.5 text-emerald-700 dark:text-[#00EB79] font-extrabold"
              >
                ★ {(rest.rating_avg || 4.8).toFixed(1)}
              </span>
              <span class="text-slate-400">({rest.rating_count || 250})</span>
              <span>·</span>
              <span class="font-bold text-slate-800 dark:text-white"
                >{eta.minMinutes} min</span
              >
              {#if eta.distanceKm >= 0}
                <span>·</span>
                <span>{eta.distanceText}</span>
              {/if}
            </div>
            <p class="text-[11px] text-slate-500 dark:text-[#7ea89a] truncate">
              {rest.description || rest.full_address || "Trending Local Favorite"}
            </p>
          </div>
        </a>
      {/each}
    </div>
  </section>
{/if}
