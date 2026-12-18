<script lang="ts">
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { DEFAULT_PREP_TIME_MIN } from "$lib/utils/delivery-eta";
  import SmartProductImage from "$lib/components/shared/SmartProductImage.svelte";
  import { ChevronLeft, ChevronRight, Star, Flame, Eye, Heart, Clock } from "lucide-svelte";

  export interface DiscoveryItem {
    id: string;
    section_key?: string;
    item_type: "product" | "merchant";
    item_id: string;
    position?: number;
    title: string;
    title_bn?: string;
    subtitle?: string;
    slug?: string;
    merchant_id: string;
    merchant_slug?: string;
    image_url?: string;
    price?: number;
    compare_at_price?: number | null;
    rating_avg?: number;
    rating_count?: number;
    prep_time_avg?: number;
    sold_recent?: number;
    sold_total?: number;
    views_recent?: number;
    views_total?: number;
    likes_count?: number;
    is_pinned?: boolean;
  }

  interface Props {
    title: string;
    subtitle?: string;
    items: DiscoveryItem[];
    showRank?: boolean;
    showSoldBadge?: boolean;
    showViewsBadge?: boolean;
    useRecentCounts?: boolean;
    showLikesBadge?: boolean;
  }

  let {
    title,
    subtitle = "",
    items,
    showRank = false,
    showSoldBadge = true,
    showViewsBadge = true,
    useRecentCounts = false,
    showLikesBadge = false,
  }: Props = $props();

  const isBn = $derived(i18n.isBangla);
  let sliderRef = $state<HTMLDivElement | null>(null);

  function scrollRow(dir: "left" | "right") {
    if (!sliderRef) return;
    const step = Math.max(sliderRef.clientWidth * 0.75, 320);
    sliderRef.scrollBy({ left: dir === "right" ? step : -step, behavior: "smooth" });
  }

  function trackClick(item: DiscoveryItem) {
    void api
      .post("/restaurants/discovery/view", {
        target_type: item.item_type,
        target_id: item.item_id,
      })
      .catch(() => {});
  }
</script>

{#if items.length > 0}
  <section class="space-y-3.5">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h2 class="text-xl sm:text-2xl font-black tracking-tight text-slate-900 dark:text-white">
          {title}
        </h2>
        {#if subtitle}
          <p class="text-xs text-slate-500 dark:text-slate-400">{subtitle}</p>
        {/if}
      </div>

      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => scrollRow("left")}
          aria-label="Scroll left"
          class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
        >
          <ChevronLeft class="w-4 h-4" />
        </button>
        <button
          type="button"
          onclick={() => scrollRow("right")}
          aria-label="Scroll right"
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
      {#each items as item, idx (item.item_type + ":" + item.item_id)}
        {@const soldCount = useRecentCounts ? (item.sold_recent || 0) : (item.sold_total || 0)}
        {@const viewCount = useRecentCounts ? (item.views_recent || 0) : (item.views_total || 0)}
        <a
          href={item.item_type === "product" ? `/products/${item.item_id}` : `/restaurants/${item.merchant_slug || item.slug || item.merchant_id}`}
          onclick={() => trackClick(item)}
          class="group w-full sm:w-[280px] flex-shrink-0 snap-center rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md hover:border-emerald-500/40 transition-all"
        >
          <div class="relative h-36 sm:h-40 w-full overflow-hidden bg-slate-100 dark:bg-[#04110D]">
            <SmartProductImage
              src={item.image_url || PLACEHOLDER_IMG}
              alt={item.title}
              mode={item.item_type === "product" ? "smart" : "cover"}
              fallbackIcon="utensils"
              class="w-full h-full"
              imgClass="group-hover:scale-105 duration-500"
            />
            <div class="absolute inset-0 bg-gradient-to-t from-black/35 via-transparent to-transparent pointer-events-none z-10"></div>

            {#if showRank}
              <span class="absolute top-1.5 left-3 text-4xl sm:text-5xl font-black text-white leading-none select-none drop-shadow-[0_4px_12px_rgba(0,0,0,0.65)]">
                {idx + 1}
              </span>
            {/if}

            <!-- Sold / Views / Likes Badges -->
            <div class="absolute bottom-2 left-2 right-2 flex flex-wrap items-center gap-1.5">
              {#if showSoldBadge && soldCount > 0}
                <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-orange-500/90 backdrop-blur text-white text-[10px] font-black">
                  <Flame class="w-3 h-3" />
                  {soldCount}+ {t('ui_sold')}
                </span>
              {/if}
              {#if showViewsBadge && viewCount > 0}
                <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-900/80 backdrop-blur text-white text-[10px] font-bold">
                  <Eye class="w-3 h-3 text-cyan-400" />
                  {viewCount} {t('ui_views')}
                </span>
              {/if}
              {#if showLikesBadge && (item.likes_count || 0) > 0}
                <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-pink-600/90 backdrop-blur text-white text-[10px] font-bold">
                  <Heart class="w-3 h-3 fill-white" />
                  {item.likes_count}
                </span>
              {/if}
            </div>
          </div>

          <div class="p-3.5 space-y-1">
            <h3 class="font-bold text-sm text-slate-900 dark:text-white line-clamp-1">
              {isBn && item.title_bn ? item.title_bn : item.title}
            </h3>
            {#if item.subtitle}
              <p class="text-xs text-slate-500 dark:text-slate-400 line-clamp-1">{item.subtitle}</p>
            {/if}
            <div class="flex items-center justify-between pt-1 text-xs">
              <div class="flex items-center gap-2 text-slate-600 dark:text-slate-300">
                <span class="inline-flex items-center gap-1 font-bold text-amber-500">
                  <Star class="w-3.5 h-3.5 fill-amber-500" />
                  {Number(item.rating_avg || 0).toFixed(1)}
                </span>
                <span class="inline-flex items-center gap-1 text-[11px] text-slate-400">
                  <Clock class="w-3 h-3" /> {item.prep_time_avg || DEFAULT_PREP_TIME_MIN}m
                </span>
              </div>
              {#if item.item_type === "product" && item.price}
                <span class="font-black text-emerald-600 dark:text-emerald-400">
                  {i18n.formatPrice(item.price / 100)}
                </span>
              {/if}
            </div>
          </div>
        </a>
      {/each}
    </div>
  </section>
{/if}
