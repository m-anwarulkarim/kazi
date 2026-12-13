<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
  import { mediaUrl } from "$lib/utils/media-url";
  import { resolveAdHref } from "$lib/components/ads/ad-styles";
  import {
    Sparkles,
    ArrowRight,
    ChevronLeft,
    ChevronRight,
    Megaphone,
    Clock,
  } from "lucide-svelte";

  interface AdSlide {
    id: string;
    isLiveAd?: boolean;
    adSetId?: string;
    adId?: string;
    badge: string;
    title: string;
    subtitle: string;
    ctaText: string;
    href: string;
    imageUrl?: string;
    endsAt?: string | null;
    gradient: string;
  }

  function formatTimeLeft(endsAt?: string | null): string | null {
    if (!endsAt) return null;
    const diffMs = new Date(endsAt).getTime() - Date.now();
    if (!Number.isFinite(diffMs) || diffMs <= 0) return null;
    const totalMins = Math.floor(diffMs / 60000);
    const days = Math.floor(totalMins / (60 * 24));
    const hrs = Math.floor((totalMins % (60 * 24)) / 60);
    const mins = totalMins % 60;
    if (days >= 1) return `${days}d ${hrs}h left`;
    if (hrs >= 1) return `${hrs}h ${mins}m left`;
    return `${Math.max(1, mins)}m left`;
  }

  let isBn = $derived(i18n.isBangla);
  let activeIndex = $state(0);
  let paused = $state(false);
  let timer: ReturnType<typeof setInterval> | null = null;
  let liveAds = $state<AdSlide[]>([]);
  let trackedImpressions = new Set<string>();

  function trackImpression(slide: AdSlide) {
    if (!slide.isLiveAd || trackedImpressions.has(slide.id)) return;
    trackedImpressions.add(slide.id);
    api.post(`/ads/${slide.id}/event`, {
      event_type: "impression",
      placement: "home_banner",
      ad_set_id: slide.adSetId,
      ad_id: slide.adId,
    }).catch(() => {});
  }

  function handleSlideClick(slide: AdSlide) {
    if (!slide.isLiveAd) return;
    api.post(`/ads/${slide.id}/event`, {
      event_type: "click",
      placement: "home_banner",
      ad_set_id: slide.adSetId,
      ad_id: slide.adId,
    }).catch(() => {});
  }

  let fallbackSlides = $derived<AdSlide[]>([
    {
      id: "promo-kazi-plus",
      badge: t('ui_featured_offer_2'),
      title: t('ui_zero_delivery_fee_with_kazi'),
      subtitle: t('ui_unlock_unlimited_free_delivery_and_priorit'),
      ctaText: t('ui_explore_offers'),
      href: "/prime",
      gradient: "from-emerald-600 via-teal-600 to-cyan-700",
    },
    {
      id: "promo-group-order",
      badge: t('group_order'),
      title: t('ui_order_together_split_the_bill_effortlessly'),
      subtitle: t('ui_share_one_link_so_everyone_adds_their_own_'),
      ctaText: t('ui_try_group_order'),
      href: "/food/nearby",
      gradient: "from-orange-500 via-amber-600 to-rose-600",
    },
    {
      id: "promo-global",
      badge: t('ui_worldwide_2'),
      title: t('ui_authentic_global_products_delivered_to_you'),
      subtitle: t('ui_live_local_currency_pricing_with_verified_'),
      ctaText: t('ui_shop_worldwide'),
      href: "/food/global",
      gradient: "from-indigo-600 via-violet-600 to-purple-700",
    },
  ]);

  let slides = $derived(liveAds.length > 0 ? liveAds : fallbackSlides);

  function nextSlide() {
    if (slides.length <= 1) return;
    activeIndex = (activeIndex + 1) % slides.length;
  }

  function prevSlide() {
    if (slides.length <= 1) return;
    activeIndex = (activeIndex - 1 + slides.length) % slides.length;
  }

  onMount(async () => {
    try {
      const cc = encodeURIComponent((country.code || "BD").toUpperCase());
      const res = await api.get<any[]>(`/ads/active?placement=banner&limit=6&country=${cc}&device=web`);
      if (res.success && Array.isArray(res.data) && res.data.length > 0) {
        liveAds = res.data.map((ad, idx) => ({
          id: ad.id || `ad-${idx}`,
          isLiveAd: Boolean(ad.id),
          adSetId: ad.ad_set_id,
          adId: ad.ad_id,
          badge: t('sponsored'),
          title: ad.headline || ad.name || "Special Offer",
          subtitle: ad.body || "",
          ctaText: ad.cta_text || (t('ui_view_offer')),
          href: resolveAdHref(ad),
          imageUrl: ad.media_url ? mediaUrl(ad.media_url) : ad.banner_url ? mediaUrl(ad.banner_url) : undefined,
          endsAt: ad.ends_at ?? null,
          gradient:
            idx % 3 === 0
              ? "from-emerald-600 via-teal-600 to-cyan-700"
              : idx % 3 === 1
                ? "from-orange-500 via-amber-600 to-rose-600"
                : "from-indigo-600 via-violet-600 to-purple-700",
        }));
      }
    } catch {
      // Fallback slides render seamlessly
    }

    timer = setInterval(() => {
      if (!paused) nextSlide();
    }, 4500);
  });

  $effect(() => {
    const cur = slides[activeIndex];
    if (cur) trackImpression(cur);
  });

  onDestroy(() => {
    if (timer) clearInterval(timer);
  });
</script>

<section
  class="relative"
  aria-label={t('ui_featured_advertisements')}
  onmouseenter={() => (paused = true)}
  onmouseleave={() => (paused = false)}
  ontouchstart={() => (paused = true)}
  ontouchend={() => (paused = false)}
>
  <div class="flex items-center justify-between mb-2.5">
    <div class="flex items-center gap-2">
      <Megaphone class="w-4 h-4 text-emerald-500" />
      <h2 class="text-sm sm:text-base font-black text-slate-900 dark:text-white tracking-tight">
        {t('ui_featured_offers_highlights')}
      </h2>
    </div>
    <div class="flex items-center gap-1.5">
      <button
        type="button"
        onclick={prevSlide}
        class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 cursor-pointer"
        aria-label="Previous offer"
      >
        <ChevronLeft class="w-4 h-4" />
      </button>
      <button
        type="button"
        onclick={nextSlide}
        class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 cursor-pointer"
        aria-label="Next offer"
      >
        <ChevronRight class="w-4 h-4" />
      </button>
    </div>
  </div>

  <!-- Auto-Sliding Carousel Viewport -->
  <div class="overflow-hidden rounded-2xl sm:rounded-3xl border border-slate-200/70 dark:border-white/10 shadow-sm">
    <div
      class="flex transition-transform duration-500 ease-out"
      style="transform: translateX(-{activeIndex * 100}%);"
    >
      {#each slides as slide (slide.id)}
        <a
          href={slide.href}
          onclick={() => handleSlideClick(slide)}
          class="w-full shrink-0 relative min-h-[132px] sm:min-h-[152px] p-5 sm:p-6 bg-gradient-to-r {slide.gradient} text-white flex flex-col sm:flex-row sm:items-center justify-between gap-4 overflow-hidden group"
        >
          {#if slide.imageUrl}
            <img
              src={slide.imageUrl}
              alt={slide.title}
              onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
              class="absolute inset-0 w-full h-full object-cover opacity-25 group-hover:scale-105 transition-transform duration-500"
            />
          {/if}
          <div class="relative z-10 space-y-1.5 max-w-xl">
            <div class="flex flex-wrap items-center gap-1.5">
              <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-white/20 backdrop-blur-xs text-[10px] font-black uppercase tracking-wider">
                <Sparkles class="w-3 h-3" />
                {slide.badge}
              </span>
              {#if formatTimeLeft(slide.endsAt)}
                <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-rose-600/90 text-white text-[10px] font-extrabold font-mono">
                  <Clock class="w-3 h-3" />
                  {formatTimeLeft(slide.endsAt)}
                </span>
              {/if}
            </div>
            <h3 class="text-base sm:text-xl font-black leading-snug">
              {slide.title}
            </h3>
            {#if slide.subtitle}
              <p class="text-xs text-white/90 line-clamp-2">
                {slide.subtitle}
              </p>
            {/if}
          </div>
          <span class="relative z-10 inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-white text-slate-950 text-xs font-black shrink-0 self-start sm:self-center shadow-sm group-hover:translate-x-0.5 transition-transform">
            {slide.ctaText}
            <ArrowRight class="w-3.5 h-3.5" />
          </span>
        </a>
      {/each}
    </div>
  </div>

  <!-- Slide Indicators -->
  {#if slides.length > 1}
    <div class="flex items-center justify-center gap-1.5 mt-2.5">
      {#each slides as _, i}
        <button
          type="button"
          onclick={() => (activeIndex = i)}
          class="h-1.5 rounded-full transition-all cursor-pointer {activeIndex === i
            ? 'w-6 bg-emerald-500'
            : 'w-1.5 bg-slate-300 dark:bg-slate-700'}"
          aria-label="Go to slide {i + 1}"
        ></button>
      {/each}
    </div>
  {/if}
</section>
