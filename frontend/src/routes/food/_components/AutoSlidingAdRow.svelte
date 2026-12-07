<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { mediaUrl } from "$lib/utils/media-url";
  import {
    Sparkles,
    ArrowRight,
    ChevronLeft,
    ChevronRight,
    Megaphone,
  } from "lucide-svelte";

  interface AdSlide {
    id: string;
    badge: string;
    title: string;
    subtitle: string;
    ctaText: string;
    href: string;
    imageUrl?: string;
    gradient: string;
  }

  let isBn = $derived(i18n.isBangla);
  let activeIndex = $state(0);
  let paused = $state(false);
  let timer: ReturnType<typeof setInterval> | null = null;
  let liveAds = $state<AdSlide[]>([]);

  let fallbackSlides = $derived<AdSlide[]>([
    {
      id: "promo-kazi-plus",
      badge: isBn ? "স্পেশাল অফার" : "Featured Offer",
      title: isBn
        ? "KAZI+ মেম্বারশিপে ০ ডেলিভারি ফি"
        : "Zero Delivery Fee with KAZI+",
      subtitle: isBn
        ? "প্রতিদিনের ফুড ও মার্ট অর্ডারে আনলিমিটেড ফ্রি ডেলিভারি ও এক্সক্লুসিভ ডিল"
        : "Unlock unlimited free delivery and priority deals on food & mart",
      ctaText: isBn ? "অফার দেখুন" : "Explore Offers",
      href: "/kazi-plus",
      gradient: "from-emerald-600 via-teal-600 to-cyan-700",
    },
    {
      id: "promo-group-order",
      badge: isBn ? "গ্রুপ অর্ডার" : "Group Order",
      title: isBn
        ? "বন্ধু বা অফিসের সাথে একসাথে অর্ডার ও বিল ভাগ করুন"
        : "Order Together & Split the Bill Effortlessly",
      subtitle: isBn
        ? "একটি লিংক শেয়ার করুন — সবাই নিজের পছন্দের খাবার যোগ করবে"
        : "Share one link so everyone adds their own dishes in real time",
      ctaText: isBn ? "শুরু করুন" : "Try Group Order",
      href: "/food/nearby",
      gradient: "from-orange-500 via-amber-600 to-rose-600",
    },
    {
      id: "promo-global",
      badge: isBn ? "গ্লোবাল সোর্সিং" : "Worldwide",
      title: isBn
        ? "বিশ্বের যেকোনো দেশ থেকে আসল প্রোডাক্ট আপনার দরজায়"
        : "Authentic Global Products Delivered to Your Door",
      subtitle: isBn
        ? "লোকাল কারেন্সিতে লাইভ প্রাইস ও নিরাপদ ইন্টারন্যাশনাল শিপিং"
        : "Live local currency pricing with verified international shipping",
      ctaText: isBn ? "গ্লোবাল দেখুন" : "Shop Worldwide",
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
      const res = await api.get<any[]>("/ads/serve?placement=home_banner&limit=6");
      if (res.success && Array.isArray(res.data) && res.data.length > 0) {
        liveAds = res.data.map((ad, idx) => ({
          id: ad.id || `ad-${idx}`,
          badge: isBn ? "স্পন্সরড" : "Sponsored",
          title: ad.headline || ad.name || "Special Offer",
          subtitle: ad.body || "",
          ctaText: ad.cta_text || (isBn ? "বিস্তারিত" : "View Offer"),
          href: ad.cta_link || (ad.merchant_slug ? `/restaurants/${ad.merchant_slug}` : "/food"),
          imageUrl: ad.media_url ? mediaUrl(ad.media_url) : undefined,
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

  onDestroy(() => {
    if (timer) clearInterval(timer);
  });
</script>

<section
  class="relative"
  aria-label={isBn ? "অ্যাডভারটাইজমেন্ট ও অফার" : "Featured Advertisements"}
  onmouseenter={() => (paused = true)}
  onmouseleave={() => (paused = false)}
  ontouchstart={() => (paused = true)}
  ontouchend={() => (paused = false)}
>
  <div class="flex items-center justify-between mb-2.5">
    <div class="flex items-center gap-2">
      <Megaphone class="w-4 h-4 text-emerald-500" />
      <h2 class="text-sm sm:text-base font-black text-slate-900 dark:text-white tracking-tight">
        {isBn ? "স্পেশাল অফার ও অ্যাডস" : "Featured Offers & Highlights"}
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
          class="w-full shrink-0 relative min-h-[132px] sm:min-h-[152px] p-5 sm:p-6 bg-gradient-to-r {slide.gradient} text-white flex flex-col sm:flex-row sm:items-center justify-between gap-4 overflow-hidden group"
        >
          {#if slide.imageUrl}
            <img
              src={slide.imageUrl}
              alt={slide.title}
              class="absolute inset-0 w-full h-full object-cover opacity-25 group-hover:scale-105 transition-transform duration-500"
            />
          {/if}
          <div class="relative z-10 space-y-1.5 max-w-xl">
            <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-white/20 backdrop-blur-xs text-[10px] font-black uppercase tracking-wider">
              <Sparkles class="w-3 h-3" />
              {slide.badge}
            </span>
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
