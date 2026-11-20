<script lang="ts">
  import { t, formatNumber, i18n } from "$lib/i18n/index.svelte.js";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { userLocation } from "$lib/stores/location.svelte";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import {
    Store,
    MapPin,
    Clock,
    Star,
    ArrowRight,
    Heart,
  } from "lucide-svelte";

  let {
    restaurants,
    loading,
    isMartMode,
    currentLocationName,
    favoriteStoreIds,
    onToggleFavorite,
    onResetFilters,
  }: {
    restaurants: any[];
    loading: boolean;
    isMartMode: boolean;
    currentLocationName: string;
    favoriteStoreIds: Record<string, boolean>;
    onToggleFavorite: (id: string) => void;
    onResetFilters: () => void;
  } = $props();
</script>

<!-- ========================================== -->
<!-- 7. RAPPI RESTAURANT CARDS GRID             -->
<!-- ========================================== -->
<section id="restaurants" class="space-y-4">
  <div
    class="flex flex-col sm:flex-row sm:items-center justify-between gap-1"
  >
    <div>
      <h2
        class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
      >
        <Store
          class="w-4 h-4 sm:w-5 sm:h-5 text-violet-600 dark:text-violet-400"
        />
        <span
          >{isMartMode
            ? t("top_marts_title")
            : t("featured_restaurants_title")}</span
        >
      </h2>
      <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
        {#if loading && restaurants.length === 0}
          {t("loading")}
        {:else}
          {currentLocationName} — {formatNumber(restaurants.length)}
          {isMartMode
            ? t("mart_and_grocery")
            : t("restaurants_and_outlets")}
        {/if}
      </p>
    </div>
  </div>

  {#if loading && restaurants.length === 0}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      {#each [1, 2, 3] as _}
        <div
          class="h-72 rounded-3xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"
        ></div>
      {/each}
    </div>
  {:else if restaurants.length === 0}
    <div
      class="bg-white dark:bg-white/[0.04] backdrop-blur-xl rounded-3xl border border-slate-200 dark:border-white/[0.08] p-12 text-center space-y-3 shadow-xs dark:shadow-none"
    >
      <Store class="w-12 h-12 text-slate-400 dark:text-slate-600 mx-auto" />
      <h3 class="font-bold text-slate-700 dark:text-slate-300">
        {isMartMode ? t("no_marts_found") : t("no_restaurants_found")}
      </h3>
      <Button
        onclick={onResetFilters}
        variant="outline"
        class="rounded-full text-xs font-bold border-slate-300 dark:border-white/20 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10"
      >
        {t("reset_all_filters")}
      </Button>
    </div>
  {:else}
    {#if (restaurants[0]?.distance_km ?? 0) > 30}
      <div
        class="p-3.5 sm:p-4 rounded-2xl bg-amber-500/10 backdrop-blur-sm border border-amber-500/20 flex items-start gap-3"
      >
        <MapPin
          class="w-5 h-5 text-rose-500 dark:text-rose-400 shrink-0 mt-0.5"
        />
        <div class="text-xs leading-relaxed space-y-0.5">
          <p class="font-bold text-slate-900 dark:text-white">
            বর্তমান লাইভ অবস্থান: <span
              class="text-rose-600 dark:text-rose-400"
              >{userLocation.address || currentLocationName}</span
            >
          </p>
          <p class="text-slate-600 dark:text-slate-400">
            {currentLocationName} এলাকায় এখনো সরাসরি স্থানীয় মার্চেন্ট অনবোর্ডিং
            চলছে। তবে আপনি প্ল্যাটফর্মের সকল রেস্তোরাঁ ও মেনু সরাসরি এক্সপ্লোর
            ও প্রিভিউ করতে পারছেন।
          </p>
        </div>
      </div>
    {/if}
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      {#each restaurants as r}
        {@const restEta = getDeliveryEstimate({
          distanceKm: r.distance_km,
          merchantLat: r.location?.lat,
          merchantLng: r.location?.lng,
          userLat: userLocation.lat,
          userLng: userLocation.lng,
          prepTimeMin: r.prep_time_avg || 25,
        })}
        <Card
          class="rounded-3xl border border-slate-200 dark:border-white/[0.08] shadow-xs hover:shadow-lg dark:shadow-none dark:hover:shadow-[0_0_30px_rgba(139,92,246,0.1)] transition-all overflow-hidden flex flex-col justify-between group bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl hover:border-violet-400/40"
        >
          <div>
            <!-- Rappi Cover Image with tags & Logo Avatar (Clickable to Restaurant Menu) -->
            <a
              href="/restaurants/{r.slug || r.id}"
              class="block relative h-44 w-full bg-white/[0.02] overflow-hidden cursor-pointer group/img"
              title="{r.business_name} - {isMartMode
                ? 'পণ্য ও অর্ডার'
                : 'মেনু ও অর্ডার'}"
            >
              <img
                src={r.cover_image_url ||
                  r.banner_url ||
                  (isMartMode
                    ? "https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800"
                    : "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800")}
                alt={r.business_name}
                class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105 pointer-events-none"
              />
              <div
                class="absolute inset-0 bg-gradient-to-t from-[#0a0a1a]/80 via-transparent to-transparent pointer-events-none"
              ></div>

              <!-- Floating Promo Badges -->
              <div
                class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none"
              >
                <Badge
                  class="bg-black/65 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                >
                  <Clock class="w-3 h-3 text-emerald-400 mr-1" />
                  {restEta.etaText}
                </Badge>
                {#if r.is_busy}
                  <Badge
                    class="bg-amber-500/90 backdrop-blur-md text-slate-950 border-0 text-[10px] font-black"
                    title={i18n.isBangla
                      ? "দোকান এখন ব্যস্ত — ডেলিভারিতে একটু বেশি সময় লাগতে পারে"
                      : "This store is busy — delivery may take a little longer"}
                  >
                    {i18n.isBangla
                      ? `ব্যস্ত — প্রায় +${formatNumber(r.eta_extra_minutes || 15)} মিনিট`
                      : `Busy — about +${r.eta_extra_minutes || 15} min`}
                  </Badge>
                {/if}
                {#if restEta.distanceKm > 0 && restEta.distanceKm < 1.0}
                  <Badge
                    class="bg-emerald-500/80 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                  >
                    {t("free_delivery")}
                  </Badge>
                {/if}
              </div>

              <!-- Wishlist Heart Button -->
              <button
                type="button"
                onclick={(e) => {
                  e.preventDefault();
                  e.stopPropagation();
                  onToggleFavorite(r.id);
                }}
                class="absolute top-3 right-3 z-10 w-8 h-8 rounded-full bg-black/40 hover:bg-black/60 backdrop-blur-md flex items-center justify-center transition-colors cursor-pointer"
                title={i18n.isBangla
                  ? "পছন্দের তালিকায় রাখুন"
                  : "Add to favorites"}
              >
                <Heart
                  class="w-4 h-4 {favoriteStoreIds[r.id]
                    ? 'fill-rose-500 text-rose-500'
                    : 'text-white/70'}"
                />
              </button>

              <!-- Distance Chip -->
{#if restEta.distanceKm >= 0}
              <div class="absolute bottom-3 right-3 pointer-events-none">
                <span
                  class="px-2.5 py-0.5 rounded-full bg-black/65 text-white text-[10px] font-bold backdrop-blur-md flex items-center gap-1"
                >
                  <MapPin class="w-3 h-3 text-cyan-400" />
                  {restEta.distanceText}
                  {i18n.isBangla ? "দূরে" : "away"}
                </span>
              </div>
              {/if}
            </a>

            <!-- Content & Metadata -->
            <CardContent class="p-5 space-y-3">
              <div class="flex items-start justify-between gap-2">
                <div>
                  <a
                    href="/restaurants/{r.slug || r.id}"
                    class="hover:underline block"
                  >
                    <h3
                      class="font-black text-slate-900 dark:text-white text-base leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
                    >
                      {r.business_name}
                    </h3>
                  </a>
                  <p
                    class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1"
                  >
                    {r.description}
                  </p>
                </div>
                <div
                  class="flex items-center gap-1 px-2 py-1 rounded-xl bg-amber-500/10 text-amber-500 dark:text-amber-400 border border-amber-500/20 text-xs font-bold shrink-0"
                >
                  <Star
                    class="w-3.5 h-3.5 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400"
                  />
                  <span>{formatNumber(r.rating_avg || "4.8")}</span>
                </div>
              </div>

              <!-- Distance & ETA Info Row -->
              <div class="flex flex-wrap items-center gap-2">
                {#if restEta.distanceKm >= 0}
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 border border-cyan-200/70 dark:border-cyan-800/40 text-[10px] font-bold"
                >
                  <MapPin class="w-3 h-3 shrink-0" />
                  {restEta.distanceText}
                  {i18n.isBangla ? "দূরে" : "away"}
                </span>
                {/if}
                <span
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-800/40 text-[10px] font-bold"
                >
                  <Clock class="w-3 h-3 shrink-0" />
                  {restEta.etaText}
                </span>
              </div>

              <p
                class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1"
              >
                <MapPin
                  class="w-3 h-3 text-slate-400 dark:text-slate-600 shrink-0"
                />
                <span class="truncate">{r.full_address}</span>
              </p>
            </CardContent>
          </div>

          <!-- Footer Action -->
          <div
            class="px-5 pb-5 pt-0 flex items-center justify-between border-t border-slate-100 dark:border-white/[0.06] pt-3"
          >
            <Badge
              variant="outline"
              class="border-emerald-500/20 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 text-[10px] font-bold"
            >
              {t("halal_food")}
            </Badge>
            <a
              href="/restaurants/{r.slug || r.id}"
              class="inline-flex items-center gap-1.5 text-xs font-black text-violet-600 dark:text-violet-400 hover:text-cyan-600 dark:hover:text-cyan-400 transition-colors cursor-pointer"
            >
              <span>{t("view_menu_and_order")}</span>
              <ArrowRight
                class="w-3.5 h-3.5 transition-transform group-hover:translate-x-1"
              />
            </a>
          </div>
        </Card>
      {/each}
    </div>
  {/if}
</section>
