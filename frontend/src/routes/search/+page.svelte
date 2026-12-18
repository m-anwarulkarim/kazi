<script lang="ts">
  import { untrack } from "svelte";
	import { t } from '$lib/i18n/index.svelte.js';
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { isFoodVertical } from "$lib/utils/food-vertical";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import { pixel } from "$lib/utils/pixel";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import VoiceGuidePopover from "$lib/components/shared/voice-guide-popover.svelte";
  import VerticalAdsSlot from "$lib/components/ads/VerticalAdsSlot.svelte";
  import CustomerSourcingCards from "$lib/components/sourcing/CustomerSourcingCards.svelte";
  import CustomerBackgroundSeekBar from "$lib/components/sourcing/CustomerBackgroundSeekBar.svelte";
  import { toast } from "svelte-sonner";
  import {
    Search,
    Star,
    Clock,
    MapPin,
    ArrowLeft,
    Store,
    Plus,
    ShoppingBag,
    X,
    Sparkles,
    Loader2,
    Mic,
    MicOff, Camera, Leaf, UtensilsCrossed, Wallet } from "lucide-svelte";
  import type { Merchant, Product } from "$lib/types";
  import { startSpeech, speechErrorMessage, isSpeechSupported, type SpeechSession } from "$lib/utils/speech";
  import { resizeImageFile } from "$lib/utils/image-resize";
  import { voiceAI } from "$lib/stores/voice-ai.svelte";
  import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";

  interface NLPIntent {
    cuisine?: string;
    dietary?: string;
    price_range?: string;
    mood?: string;
    clean_query?: string;
    explanation?: string;
  }

  interface NLPSearchResult {
    intent: NLPIntent;
    merchants: any[];
    products: any[];
    explanation: string;
    cached: boolean;
  }

  let query = $state("");
  let submittedQuery = $state("");
  let sourcingRefreshKey = $state(0);
  let bgSeekResults = $state<any[]>([]);
  let activeTab = $state<"merchants" | "products">("merchants");
  let merchants = $state<Merchant[]>([]);
  let products = $state<Product[]>([]);
  let loading = $state(false);
  let searched = $state(false);
  let searchError = $state("");

  const CLIENT_STOP_WORDS = new Set([
    "i", "want", "a", "an", "the", "some", "me", "show", "find", "search", "for",
    "order", "please", "get", "give", "need", "to", "eat", "buy", "near", "in", "of",
  ]);

  function classifyClientMatchQuality(q: string, p: any): "exact" | "strong" | "partial" {
    const mq = typeof p?.match_quality === "string" ? p.match_quality.toLowerCase() : "";
    if (mq === "exact" || mq === "strong" || mq === "partial") return mq;

    const cleanQ = (q || "").trim().toLowerCase();
    if (!cleanQ) return "strong";
    const nameText = `${p?.name || ""} ${p?.name_bn || ""}`.trim().toLowerCase();
    const tokens = cleanQ
      .replace(/[/,()]+/g, " ")
      .split(/\s+/)
      .map((w) => w.replace(/^[.,!?;:"'`]+|[.,!?;:"'`]+$/g, ""))
      .filter((w) => w.length >= 2 && !CLIENT_STOP_WORDS.has(w));

    const nameWords = nameText
      .replace(/[/,():-]+/g, " ")
      .split(/\s+/)
      .filter(Boolean);

    const tokenHit = (tok: string) => {
      if (tok.includes("-") && nameText.includes(tok)) return true;
      return nameWords.some((nw) => nw === tok || (tok.length >= 4 && nw.startsWith(tok)));
    };

    if (nameText.includes(cleanQ)) {
      if (tokens.length === 1 && !tokenHit(tokens[0])) return "partial";
      return "exact";
    }
    if (tokens.length === 0) return "partial";

    let matched = 0;
    for (const tok of tokens) {
      if (tokenHit(tok)) matched += 1;
    }
    const ratio = matched / tokens.length;
    if (matched === tokens.length) return "exact";
    if (ratio >= 0.65) return "strong";
    return "partial";
  }

  const strongProducts = $derived.by(() => {
    const q = submittedQuery || query;
    return products.filter((p) => classifyClientMatchQuality(q, p) !== "partial");
  });

  const relatedProducts = $derived.by(() => {
    const q = submittedQuery || query;
    return products.filter((p) => classifyClientMatchQuality(q, p) === "partial");
  });

  const searchScope = $derived<'auto' | 'local' | 'global'>(
    page.url.searchParams.get("scope") === "local"
      ? "local"
      : page.url.searchParams.get("scope") === "global"
        ? "global"
        : "auto"
  );

  const shouldShowSourcing = $derived(
    searchScope === "local"
      ? false
      : searchScope === "global"
        ? searched && submittedQuery.length >= 2
        : searched && submittedQuery.length >= 2 && strongProducts.length < 2
  );
  let sourcingLoading = $state(false);
  let sourcingCount = $state(0);
  let showVoiceGuide = $state(false);
  let hideGuideTimer: ReturnType<typeof setTimeout> | null = null;
  let isDraggingImage = $state(false);

  function openVoiceGuide() {
    if (hideGuideTimer) {
      clearTimeout(hideGuideTimer);
      hideGuideTimer = null;
    }
    showVoiceGuide = true;
  }

  function scheduleHideVoiceGuide() {
    if (hideGuideTimer) clearTimeout(hideGuideTimer);
    hideGuideTimer = setTimeout(() => {
      showVoiceGuide = false;
      hideGuideTimer = null;
    }, 260);
  }

  function closeVoiceGuideNow() {
    if (hideGuideTimer) {
      clearTimeout(hideGuideTimer);
      hideGuideTimer = null;
    }
    showVoiceGuide = false;
  }
  let isAIMode = $state(true);
  let aiIntent = $state<NLPIntent | null>(null);
  let aiExplanation = $state<string>("");

  // Search-suggestion chips are intentionally country-aware: a Bangladesh customer's "Kacchi"
  // and "Biryani" cravings don't mean anything to a customer in the UK or US. Falls back to a
  // cuisine-neutral set for any country without its own curated list, rather than defaulting
  // to Bangladeshi dishes everywhere.
  const QUICK_SUGGESTIONS_BY_COUNTRY: Record<string, { bn: string; en: string }[]> = {
    BD: [
      { bn: '', en: "Low-oil Kacchi" },
      { bn: '', en: "Budget Biryani" },
      { bn: '', en: "Healthy Salad" },
      { bn: '', en: "Cold Drinks & Juice" },
      { bn: '', en: "Spicy Chicken Burger" },
    ],
  };
  const QUICK_SUGGESTIONS_FALLBACK = [
    { bn: '', en: "Pizza" },
    { bn: '', en: "Healthy Salad" },
    { bn: '', en: "Cold Drinks & Juice" },
    { bn: '', en: "Spicy Chicken Burger" },
    { bn: '', en: "Sushi" },
  ];
  const INITIAL_SUGGESTIONS_BY_COUNTRY: Record<string, { bn: string; en: string }[]> = {
    BD: [
      { bn: '', en: "Biryani" },
      { bn: '', en: "Burger" },
      { bn: '', en: "Pizza" },
      { bn: '', en: "Chicken" },
      { bn: '', en: "Kacchi" },
      { bn: '', en: "Fried Rice" },
      { bn: '', en: "Shawarma" },
      { bn: '', en: "Coffee" },
    ],
  };
  const INITIAL_SUGGESTIONS_FALLBACK = [
    { bn: '', en: "Pizza" },
    { bn: '', en: "Burger" },
    { bn: '', en: "Sushi" },
    { bn: '', en: "Chicken" },
    { bn: '', en: "Pasta" },
    { bn: '', en: "Fried Rice" },
    { bn: '', en: "Sandwich" },
    { bn: '', en: "Coffee" },
  ];
  const quickSuggestions = $derived(QUICK_SUGGESTIONS_BY_COUNTRY[country.code] ?? QUICK_SUGGESTIONS_FALLBACK);
  const initialSuggestions = $derived(INITIAL_SUGGESTIONS_BY_COUNTRY[country.code] ?? INITIAL_SUGGESTIONS_FALLBACK);

  let displayExplanation = $derived.by(() => {
    if (!aiExplanation) return "";
    if (!i18n.isBangla) {
      if (aiIntent?.clean_query) {
        return `Showing best restaurant & food results for "${aiIntent.clean_query}"`;
      }
      return `Showing best restaurant & food results for "${query}"`;
    }
    return aiExplanation;
  });

  function selectQuickSearch(text: string) {
    query = text;
    lastUrlQuery = text;
    performSearch();
    const url = new URL(window.location.href);
    url.searchParams.set("q", query);
    window.history.replaceState({}, "", url.toString());
  }

  async function performSearch() {
    if (!query.trim()) return;
    submittedQuery = query.trim();
    sourcingRefreshKey += 1;
    pixel.trackSearch(submittedQuery);
    loading = true;
    searched = true;
    aiIntent = null;
    aiExplanation = "";
    searchError = "";
    merchants = [];
    products = [];

    try {
      const lat = userLocation.lat;
      const lng = userLocation.lng;

      if (isAIMode) {
        const nlpRes = await api
          .post<NLPSearchResult>("/ai/search/nlp", {
            query,
            lat,
            lng,
          })
          .catch(() => null);

        if (nlpRes?.success && nlpRes.data) {
          aiIntent = nlpRes.data.intent;
          aiExplanation = nlpRes.data.explanation;
          if (nlpRes.data.merchants && nlpRes.data.merchants.length > 0) {
            merchants = nlpRes.data.merchants as any;
          } else {
            merchants = [];
          }
          if (nlpRes.data.products && nlpRes.data.products.length > 0) {
            products = nlpRes.data.products as any;
          } else {
            products = [];
          }
        }
      }

      // Traditional fallback if AI mode didn't find items or is disabled
      if (!isAIMode || (merchants.length === 0 && products.length === 0)) {
        const [mRes, pRes] = await Promise.all([
          api
            .get<{
              hits: Merchant[];
              total_hits: number;
            }>(`/restaurants/search?q=${encodeURIComponent(query)}&limit=20&lat=${lat}&lng=${lng}`)
            .catch(() => null),
          api
            .get<{
              hits: Product[];
              total_hits: number;
            }>(`/restaurants/search/products?q=${encodeURIComponent(query)}&limit=20&lat=${lat}&lng=${lng}`)
            .catch(() => null),
        ]);

        if (merchants.length === 0 && mRes?.success && mRes.data) {
          const raw = (mRes.data as any).hits ?? mRes.data;
          merchants = Array.isArray(raw) ? raw : [];
        }
        if (products.length === 0 && pRes?.success && pRes.data) {
          const raw = (pRes.data as any).hits ?? pRes.data;
          products = Array.isArray(raw) ? raw : [];
        }
        if (!mRes?.success && !pRes?.success) {
          searchError = t('could_not_reach_the_search_server_check_your_conne');
        }
      }
      if (merchants.length === 0 && products.length > 0) {
        activeTab = "products";
      } else if (merchants.length > 0 && products.length === 0) {
        activeTab = "merchants";
      } else if (merchants.length === 0 && products.length === 0) {
        activeTab = "products";
      }
    } catch {
      searchError = t('search_failed_please_try_again');
      toast.error(searchError);
    } finally {
      loading = false;
    }
  }

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    lastUrlQuery = query;
    performSearch();
    const url = new URL(window.location.href);
    if (query.trim()) {
      url.searchParams.set("q", query);
    } else {
      url.searchParams.delete("q");
    }
    window.history.replaceState({}, "", url.toString());
  }

  function handleAddToCart(product: Product, merchantName: string) {
    // `price` is the selling price; compare_at_price is only the old (crossed-out) price.
    const price = product.price / 100;
    const added = cart.addItem(
      product.merchant_id,
      merchantName || (product as any).merchant_name || (t('restaurant')),
      { id: product.id, name: product.name, price, currency: (product as any).currency },
      1,
      [],
      [],
      undefined,
      undefined,
      undefined,
      isFoodVertical((product as any).business_type || (product as any).vertical, (product as any).service_slug),
    );
    if (added) {
      toast.success(
        t('ui_added_to_cart', { p0: product.name })
      );
    }
  }

  let isListening = $state(false);
  let speechSession: SpeechSession | null = null;
  let isImageSearching = $state(false);
  let detectedFoods = $state<string[]>([]);
  let imageFileInput: HTMLInputElement | null = $state(null);
  let cameraPickerOpen = $state(false);

  async function processImageFile(file: File) {
    if (!file.type.startsWith("image/")) {
      toast.error(t('please_upload_an_image_file_jpg_png_webp'));
      return;
    }
    if (isImageSearching) return;

    isImageSearching = true;
    detectedFoods = [];
    searchError = "";
    try {
      const resized = await resizeImageFile(file);
      const formData = new FormData();
      formData.append("image", resized);

      const res = await fetch(
        `/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
        { method: "POST", body: formData }
      );
      const data = await res.json().catch(() => null);
      if (!res.ok || !data) {
        toast.error(t('ai_image_analysis_is_temporarily_busy_please_try_a'));
        return;
      }

      const result = data?.data;
      const foods: string[] = result?.is_fallback
        ? []
        : (Array.isArray(result?.detected_items) && result.detected_items.length > 0
            ? result.detected_items
            : (result?.detected_foods ?? []));
      detectedFoods = foods;
      if (foods.length === 0) {
        toast.error(
          i18n.isBangla
            ? "পণ্যটি স্পষ্টভাবে চেনা যায়নি — আরও পরিষ্কার ছবি তুলে চেষ্টা করুন"
            : "Could not identify the product or item — try a clearer photo"
        );
        return;
      }

      const q = (result?.query_used || foods[0] || "").trim();
      query = q;
      submittedQuery = q;
      sourcingRefreshKey += 1;
      searched = true;
      aiIntent = null;
      aiExplanation = `AI identified from photo: ${foods.slice(0, 4).join(", ")}`;

      const prodHits = Array.isArray(result?.products?.hits) ? result.products.hits : [];
      const merchHits = Array.isArray(result?.merchants?.hits) ? result.merchants.hits : [];
      products = prodHits as any;
      merchants = merchHits as any;
      if (prodHits.length > 0) {
        activeTab = "products";
      } else if (merchHits.length > 0) {
        activeTab = "merchants";
      } else {
        activeTab = "products";
        await performSearch();
      }

      toast.success(
        `AI identified: ${foods.slice(0, 3).join(", ")}`
      );
    } catch {
      toast.error(t('ai_analysis_failed'));
    } finally {
      isImageSearching = false;
      if (imageFileInput) imageFileInput.value = "";
    }
  }

  async function handleImageUpload(e: Event) {
    const file = (e.currentTarget as HTMLInputElement).files?.[0];
    if (!file) return;
    await processImageFile(file);
  }

  function handleSearchPaste(e: ClipboardEvent) {
    const dt = e.clipboardData;
    if (!dt) return;
    let imgFile: File | null = null;
    if (dt.items && dt.items.length > 0) {
      for (const item of Array.from(dt.items)) {
        if (item.kind === "file" && item.type.startsWith("image/")) {
          const f = item.getAsFile();
          if (f) {
            imgFile = f;
            break;
          }
        }
      }
    }
    if (!imgFile && dt.files && dt.files.length > 0) {
      for (const f of Array.from(dt.files)) {
        if (f.type.startsWith("image/")) {
          imgFile = f;
          break;
        }
      }
    }
    if (!imgFile) return;
    e.preventDefault();
    void processImageFile(imgFile);
  }

  async function toggleVoice() {
    if (isListening) {
      speechSession?.stop();
      isListening = false;
      return;
    }
    try {
      voiceAI.stopWakeWordListening();
      voiceAI.stopListening();
    } catch {}

    isListening = true;
    toast.info(t('ui_speak_food_or_restaurant_name'));
    speechSession = await startSpeech({
      lang: i18n.isBangla ? 'bn-BD' : 'en-US',
      onStatus: (status) => {
        if (status === 'transcribing') {
          toast.info(t('ui_processing_voice'));
        }
      },
      onPartial: (text) => {
        query = text;
      },
      onFinal: (text) => {
        isListening = false;
        query = text;
        lastUrlQuery = text;
        const url = new URL(window.location.href);
        url.searchParams.set("q", text);
        window.history.replaceState({}, "", url.toString());
        toast.success(t('ui_searching', { p0: text }));
        performSearch();
      },
      onError: (code, detail) => {
        isListening = false;
        toast.error(speechErrorMessage(code, i18n.isBangla, detail));
      },
      onEnd: () => {
        isListening = false;
        speechSession = null;
      }
    });
  }

  let lastUrlQuery: string | null = null;

  $effect(() => {
    const q = page.url.searchParams.get("q") ?? "";
    if (q === lastUrlQuery) return;
    lastUrlQuery = q;
    untrack(() => {
      if (q) {
        query = q;
        void performSearch();
      }
    });
  });
</script>

<svelte:head>
  <title
    >{query
      ? (t('ui_search_results', { p0: query }))
      : (t('ui_find_food_restaurants'))} | KAZI SuperApp</title
  >
</svelte:head>

<div
  class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8"
>
  <div class="max-w-5xl mx-auto space-y-6">
    <!-- Header -->
    <div class="flex items-center gap-3">
      <a href="/">
        <Button
          variant="outline"
          size="icon"
          class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10"
        >
          <ArrowLeft class="w-4 h-4" />
        </Button>
      </a>
      <div>
        <h1
          class="text-xl font-black text-slate-900 dark:text-white tracking-tight"
        >
          {t('ui_search_food_restaurants')}
        </h1>
        <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
          {t('ui_instant_fuzzy_search_powered_by_meilisearc')}
        </p>
      </div>
    </div>

    <!-- Live Camera vs Browse Files Picker -->
    <CameraOrFilePicker
      bind:open={cameraPickerOpen}
      onSelectFile={(file) => processImageFile(file)}
    />

    <!-- Search Bar -->
    <input
      bind:this={imageFileInput}
      type="file"
      accept="image/*"
      class="hidden"
      onchange={handleImageUpload}
    />
    <form onsubmit={handleSubmit} class="group relative w-full">
      <div
        class="pointer-events-none absolute -inset-1 rounded-full bg-gradient-to-r from-[#00EB79]/35 via-emerald-300/15 to-teal-400/30 blur-xl opacity-35 transition-opacity duration-300 group-hover:opacity-65 group-focus-within:opacity-100"
        aria-hidden="true"
      ></div>
      <div
        class="relative rounded-full p-[1.5px] bg-gradient-to-r from-emerald-500/50 via-slate-300/70 to-teal-400/50 dark:from-[#00EB79]/70 dark:via-white/25 dark:to-emerald-300/55 transition-all {isDraggingImage ? 'from-[#00EB79] via-[#7CFFB9] to-[#00EB79]' : 'group-focus-within:from-[#00EB79] group-focus-within:via-emerald-400 group-focus-within:to-[#00EB79]'}"
        ondragover={(e) => {
          if (e.dataTransfer?.types?.includes("Files")) {
            e.preventDefault();
            isDraggingImage = true;
          }
        }}
        ondragleave={() => (isDraggingImage = false)}
        ondrop={(e) => {
          isDraggingImage = false;
          const file = Array.from(e.dataTransfer?.files ?? []).find((f) => f.type.startsWith("image/"));
          if (!file) return;
          e.preventDefault();
          void processImageFile(file);
        }}
      >
        <div class="relative flex items-center gap-1.5 sm:gap-2 h-13 sm:h-[58px] rounded-full bg-white/95 dark:bg-[#061A13]/92 backdrop-blur-2xl px-2 sm:px-2.5 shadow-[0_14px_40px_-10px_rgba(0,0,0,0.2)] dark:shadow-[0_20px_55px_-12px_rgba(0,0,0,0.7)]">
          <div class="w-9 h-9 sm:w-10 sm:h-10 rounded-full bg-emerald-500/10 dark:bg-[#00EB79]/15 border border-emerald-500/20 dark:border-[#00EB79]/25 flex items-center justify-center text-emerald-600 dark:text-[#00EB79] shrink-0">
            <Search class="w-4 h-4 sm:w-[18px] sm:h-[18px]" strokeWidth={2.25} />
          </div>
          <input
            type="text"
            bind:value={query}
            onpaste={handleSearchPaste}
            placeholder={t('ui_biryani_burger_pizza_or_paste_drop_a_photo')}
            class="flex-1 min-w-0 bg-transparent border-0 outline-none text-sm sm:text-[15px] font-medium text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-white/50 px-1"
          />
          <div class="flex items-center gap-1.5 shrink-0">
            {#if query}
              <button
                type="button"
                onclick={() => {
                  query = "";
                  submittedQuery = "";
                  merchants = [];
                  products = [];
                  detectedFoods = [];
                  searched = false;
                  aiExplanation = "";
                  aiIntent = null;
                  const url = new URL(window.location.href);
                  url.searchParams.delete("q");
                  window.history.replaceState({}, "", url.toString());
                }}
                aria-label="Clear search"
                class="w-7 h-7 rounded-full bg-slate-100 dark:bg-white/10 hover:bg-slate-200 dark:hover:bg-white/20 flex items-center justify-center cursor-pointer"
              >
                <X class="w-3.5 h-3.5 text-slate-500 dark:text-white/70" />
              </button>
            {/if}
            {#if isSpeechSupported()}
              <div
                class="relative inline-flex"
                onmouseenter={openVoiceGuide}
                onmouseleave={scheduleHideVoiceGuide}
                onfocusin={openVoiceGuide}
                onfocusout={scheduleHideVoiceGuide}
              >
                <button
                  type="button"
                  onclick={toggleVoice}
                  aria-label="Voice search"
                  class="w-9 h-9 sm:w-10 sm:h-10 rounded-full flex items-center justify-center transition-all cursor-pointer {isListening ? 'bg-red-500 text-white animate-pulse shadow-md shadow-red-500/30' : 'bg-slate-100 hover:bg-emerald-50 dark:bg-white/[0.07] dark:hover:bg-[#00EB79]/20 border border-slate-200/70 dark:border-white/12 text-slate-600 dark:text-white/80 hover:text-emerald-700 dark:hover:text-[#00EB79]'}"
                >
                  {#if isListening}
                    <MicOff class="w-4 h-4" />
                  {:else}
                    <Mic class="w-4 h-4" />
                  {/if}
                </button>
                {#if showVoiceGuide || isListening}
                  <VoiceGuidePopover
                    align="right"
                    onstart={toggleVoice}
                    onclose={closeVoiceGuideNow}
                  />
                {/if}
              </div>
            {/if}
            <button
              type="button"
              onclick={() => (cameraPickerOpen = true)}
              disabled={isImageSearching}
              title={t('search_food_by_photo')}
              aria-label="Image search"
              class="w-9 h-9 sm:w-10 sm:h-10 rounded-full flex items-center justify-center transition-all cursor-pointer {isImageSearching ? 'bg-emerald-500/15 text-[#00EB79]' : 'bg-slate-100 hover:bg-emerald-50 dark:bg-white/[0.07] dark:hover:bg-[#00EB79]/20 border border-slate-200/70 dark:border-white/12 text-slate-600 dark:text-white/80 hover:text-emerald-700 dark:hover:text-[#00EB79]'}"
            >
              {#if isImageSearching}
                <Loader2 class="w-4 h-4 animate-spin text-[#00EB79]" />
              {:else}
                <Camera class="w-4 h-4" />
              {/if}
            </button>
            <Button
              type="submit"
              class="h-9 sm:h-11 px-4 sm:px-6 rounded-full bg-gradient-to-r from-[#00EB79] via-[#1AF58D] to-[#00D676] hover:from-[#12F586] hover:to-[#00E07C] text-[#041811] text-xs sm:text-sm font-black shadow-[0_6px_22px_rgba(0,235,121,0.38)] hover:shadow-[0_8px_28px_rgba(0,235,121,0.6)] active:scale-[0.97] transition-all cursor-pointer"
            >
              {t('ui_search_3')}
            </Button>
          </div>
        </div>
      </div>
    </form>

    <!-- Quick Suggestions & AI Search Toggle -->
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div class="flex items-center gap-1.5 flex-wrap">
        <span class="text-xs font-bold text-slate-500 dark:text-slate-400 mr-1"
          >{t('ui_popular_suggestions')}</span
        >
        {#each quickSuggestions as qs}
          <button
            type="button"
            onclick={() => selectQuickSearch(i18n.isBangla ? qs.bn : qs.en)}
            class="text-xs px-3 py-1.5 rounded-full bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 hover:border-violet-400 hover:text-violet-600 dark:hover:text-violet-400 transition-all cursor-pointer shadow-2xs"
          >
            {i18n.isBangla ? qs.bn : qs.en}
          </button>
        {/each}
      </div>

      <button
        type="button"
        onclick={() => {
          isAIMode = !isAIMode;
          if (query) performSearch();
        }}
        class="flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer border {isAIMode
          ? 'bg-violet-500/10 text-violet-700 dark:text-violet-300 border-violet-400/30'
          : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-transparent'}"
      >
        <Sparkles
          class="w-3.5 h-3.5 {isAIMode ? 'text-violet-600 animate-pulse' : ''}"
        />
        <span>{`AI Smart Search: ${isAIMode ? "ON" : "OFF"}`}</span>
      </button>
    </div>

    {#if loading || isImageSearching}
      <div class="py-20 text-center">
        <Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
        <p class="text-sm text-slate-500 dark:text-slate-400 mt-3">
          {isImageSearching
            ? t('ai_is_analyzing_the_image_detecting_dishes')
            : (t('ui_kazi_ai_is_analyzing_your_search'))}
        </p>
      </div>
    {:else if searched && searchError}
      <div class="py-12 text-center rounded-2xl border border-rose-200 dark:border-rose-900 bg-rose-50 dark:bg-rose-950/30 text-sm font-semibold text-rose-700 dark:text-rose-300 px-4">
        {searchError}
      </div>
    {:else if searched}
      {#if detectedFoods.length > 0}
        <div class="px-4 py-2.5 rounded-2xl bg-emerald-50/90 dark:bg-emerald-950/40 border border-emerald-200/70 dark:border-emerald-800/50 flex items-center flex-wrap gap-2">
          <Sparkles class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
          <span class="text-xs text-emerald-700 dark:text-[#00EB79] font-bold">{t('ai_detected')}</span>
          <div class="flex flex-wrap gap-1.5">
            {#each detectedFoods as food}
              <button
                type="button"
                onclick={() => selectQuickSearch(food)}
                class="text-xs px-3 py-1 rounded-full bg-white dark:bg-emerald-900/50 hover:bg-[#00EB79] text-emerald-700 dark:text-[#00EB79] hover:text-[#04110D] border border-emerald-200 dark:border-emerald-700/60 font-bold transition-colors cursor-pointer"
              >
                {food}
              </button>
            {/each}
          </div>
        </div>
      {/if}
      <!-- AI Intent Explanation Card -->
      {#if displayExplanation}
        <div
          class="p-4 rounded-2xl bg-gradient-to-r from-violet-500/10 via-indigo-500/10 to-cyan-500/10 border border-violet-500/20 flex items-start gap-3"
        >
          <div
            class="w-8 h-8 rounded-xl bg-violet-600 text-white flex items-center justify-center shrink-0 shadow-sm mt-0.5"
          >
            <Sparkles class="w-4 h-4" />
          </div>
          <div class="space-y-1.5 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span
                class="text-xs font-black text-violet-700 dark:text-violet-300"
                >{t('ui_kazi_ai_smart_search_analysis')}</span
              >
              {#if aiIntent?.cuisine}
                <Badge
                  variant="outline"
                  class="text-[10px] bg-violet-50 text-violet-700 border-violet-200"
                  ><UtensilsCrossed class="h-3 w-3 mr-1 inline" strokeWidth={2} aria-hidden="true" />{aiIntent.cuisine}</Badge
                >
              {/if}
              {#if aiIntent?.dietary}
                <Badge
                  variant="outline"
                  class="text-[10px] bg-emerald-50 text-emerald-700 border-emerald-200"
                  ><Leaf class="h-3 w-3 mr-1 inline" strokeWidth={2} aria-hidden="true" />{aiIntent.dietary}</Badge
                >
              {/if}
              {#if aiIntent?.price_range}
                <Badge
                  variant="outline"
                  class="text-[10px] bg-amber-50 text-amber-700 border-amber-200"
                  ><Wallet class="h-3 w-3 mr-1 inline" strokeWidth={2} aria-hidden="true" />{aiIntent.price_range}</Badge
                >
              {/if}
              {#if aiIntent?.mood}
                <Badge
                  variant="outline"
                  class="text-[10px] bg-fuchsia-50 text-fuchsia-700 border-fuchsia-200"
                  ><Sparkles class="h-3 w-3 mr-1 inline" strokeWidth={2} aria-hidden="true" />{aiIntent.mood}</Badge
                >
              {/if}
            </div>
            <p
              class="text-xs text-slate-700 dark:text-slate-300 leading-relaxed"
            >
              {displayExplanation}
            </p>
          </div>
        </div>
      {/if}
      <!-- Sponsored Search Boost -->
      <div class="-mx-4">
        <VerticalAdsSlot vertical="food" showBanners={false} showSponsoredStrip={true} />
      </div>

      <!-- Tab Switcher (shown when at least one local store or product matched) -->
      {#if merchants.length > 0 || products.length > 0}
        <div class="flex items-center gap-2 text-sm font-semibold">
          <button
            onclick={() => (activeTab = "merchants")}
            class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab ===
            'merchants'
              ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
              : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
          >
            {t('restaurants')} ({merchants.length})
          </button>
          <button
            onclick={() => (activeTab = "products")}
            class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab ===
            'products'
              ? 'bg-[#00EB79] text-[#04110D] shadow-xs'
              : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
          >
            {t('p4_food')} ({products.length})
          </button>
        </div>
      {/if}

      <!-- Merchants Results -->
      {#if activeTab === "merchants" && (merchants.length > 0 || products.length > 0)}
        {#if merchants.length === 0}
          <div
            class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-12 text-center space-y-3"
          >
            <Store class="w-12 h-12 text-slate-300 mx-auto" />
            <h3 class="font-bold text-slate-700 dark:text-slate-300">
              {t('ui_no_restaurants_found_for', { p0: query })}
            </h3>
            <p class="text-xs text-slate-400 dark:text-slate-500">
              {t('ui_try_searching_with_different_keywords')}
            </p>
          </div>
        {:else}
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {#each merchants as m}
              {@const mEta = getDeliveryEstimate({
                distanceKm: (m as any).distance_km,
                merchantLat: (m as any).location?.lat ?? (m as any).latitude,
                merchantLng: (m as any).location?.lng ?? (m as any).longitude,
                userLat: userLocation.lat,
                userLng: userLocation.lng,
                prepTimeMin: (m as any).prep_time_avg || 25,
              })}
              <a
                href="/restaurants/{m.id}"
                class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-700 overflow-hidden hover:shadow-md hover:border-[#00EB79]/40 transition-all group"
              >
                <div
                  class="relative h-36 bg-slate-100 dark:bg-slate-800 overflow-hidden"
                >
                  <img
                    src={m.cover_image_url ||
                      PLACEHOLDER_IMG}
                    alt={m.business_name}
                    class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                  />
                  <div class="absolute bottom-2 left-2 flex items-center gap-1.5">
                    <span class="px-2 py-0.5 rounded-full bg-slate-950/75 text-cyan-300 text-[10px] font-bold backdrop-blur-sm flex items-center gap-1">
                      <MapPin class="w-3 h-3" />
                      {mEta.distanceText}
                    </span>
                    <span class="px-2 py-0.5 rounded-full bg-slate-950/75 text-emerald-300 text-[10px] font-bold backdrop-blur-sm flex items-center gap-1">
                      <Clock class="w-3 h-3" />
                      {mEta.etaShortText}
                    </span>
                  </div>
                </div>
                <div class="p-4 space-y-2">
                  <div class="flex items-start justify-between gap-2">
                    <h3
                      class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79] transition-colors"
                    >
                      {m.business_name}
                    </h3>
                    <div
                      class="flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 text-amber-700 border border-amber-200 text-xs font-bold shrink-0"
                    >
                      <Star class="w-3 h-3 fill-amber-400 text-amber-400" />
                      <span>{m.rating_avg?.toFixed(1) || "4.8"}</span>
                    </div>
                  </div>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[10px] font-bold">
                      <MapPin class="w-3 h-3 shrink-0" />
                      {mEta.distanceText} {t('away')}
                    </span>
                    <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold">
                      <Clock class="w-3 h-3 shrink-0" />
                      {mEta.etaText}
                    </span>
                  </div>
                  {#if m.full_address}
                    <p
                      class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center gap-1"
                    >
                      <MapPin class="w-3 h-3 shrink-0" />
                      <span class="truncate">{m.full_address}</span>
                    </p>
                  {/if}
                </div>
              </a>
            {/each}
          </div>
        {/if}
      {/if}

      {#snippet productCard(p: Product)}
        {@const price = p.price / 100}
        {@const prodAny = p as any}
        {@const pEta = getDeliveryEstimate({
          distanceKm: prodAny.distance_km,
          prepTimeMin: prodAny.prep_time_avg || 25,
        })}
        <div
          class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-700 p-4 flex items-center gap-3.5 hover:shadow-md hover:border-[#00EB79]/40 transition-all group"
        >
          <a
            href="/products/{p.id}"
            class="w-20 h-20 rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800 shrink-0 block"
          >
            <img
              src={p.image_url || PLACEHOLDER_IMG}
              alt={p.name}
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
            />
          </a>
          <div class="flex-1 min-w-0">
            {#if prodAny.merchant_name}
              <a
                href="/restaurants/{p.merchant_id}"
                class="text-[10px] font-bold text-[#00EB79] hover:underline truncate block"
              >
                {prodAny.merchant_name}
              </a>
            {/if}
            <a href="/products/{p.id}" class="block">
              <h4
                class="font-bold text-xs text-slate-900 dark:text-white truncate group-hover:text-[#00EB79] transition-colors"
              >
                {p.name}
              </h4>
            </a>
            {#if p.description}
              <p
                class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5"
              >
                {p.description}
              </p>
            {/if}
            <!-- Distance & Delivery Time inside Product Card -->
            <div class="flex flex-wrap items-center gap-1.5 mt-1.5">
              <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[9px] font-bold">
                <MapPin class="w-2.5 h-2.5 shrink-0" />
                {pEta.distanceText} {t('away')}
              </span>
              <span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[9px] font-bold">
                <Clock class="w-2.5 h-2.5 shrink-0" />
                {pEta.etaShortText}
              </span>
            </div>
            <div class="flex items-center justify-between mt-2">
              <span
                class="text-xs font-black text-slate-900 dark:text-white"
                >{i18n.formatPrice(price, prodAny.currency)}</span
              >
              <Button
                onclick={() => handleAddToCart(p, prodAny.merchant_name || "")}
                size="sm"
                class="h-7 px-2.5 rounded-lg bg-[#00EB79] hover:bg-indigo-700 text-[#04110D] text-[11px] font-bold shadow-xs cursor-pointer"
              >
                <Plus class="w-3.5 h-3.5 mr-0.5" />
                {t('co_step_cart')}
              </Button>
            </div>
          </div>
        </div>
      {/snippet}

      <!-- Products Results (Honors ?scope=local | ?scope=global | auto) -->
      {#if activeTab === "products"}
        {#if searchScope !== "auto"}
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-2xl border px-3.5 py-2 text-xs font-semibold {searchScope === 'global'
            ? 'border-indigo-200 bg-indigo-50/70 text-indigo-800 dark:border-indigo-500/30 dark:bg-indigo-950/40 dark:text-indigo-200'
            : 'border-emerald-200 bg-emerald-50/70 text-emerald-800 dark:border-emerald-500/30 dark:bg-emerald-950/40 dark:text-emerald-200'}">
            <span>
              {searchScope === "global"
                ? "Global Photo Sourcing Mode — Showing verified global supplier matches first"
                : "Local Express Mode — Showing only local instant-delivery stores & products"}
            </span>
            <a href={`/search?q=${encodeURIComponent(submittedQuery || query)}`} class="underline font-bold hover:opacity-80">
              Switch to Auto Concierge
            </a>
          </div>
        {/if}

        {#if searchScope === "global" && shouldShowSourcing}
          <CustomerBackgroundSeekBar
            query={submittedQuery || query}
            scope={searchScope}
            onResultsReady={(res) => {
              bgSeekResults = res;
              sourcingRefreshKey += 1;
            }}
          />
          <CustomerSourcingCards
            query={submittedQuery}
            countryCode={country.code}
            refreshKey={sourcingRefreshKey}
            extraItems={bgSeekResults}
            onStateChange={(st) => {
              sourcingLoading = st.loading;
              sourcingCount = st.count;
            }}
          />
        {/if}

        {#if strongProducts.length > 0}
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
            {#each strongProducts as p (p.id)}
              {@render productCard(p)}
            {/each}
          </div>
        {/if}

        {#if searchScope !== "global" && shouldShowSourcing}
          <CustomerSourcingCards
            query={submittedQuery}
            countryCode={country.code}
            refreshKey={sourcingRefreshKey}
            onStateChange={(st) => {
              sourcingLoading = st.loading;
              sourcingCount = st.count;
            }}
          />
        {/if}

        {#if products.length === 0 && (!shouldShowSourcing || (!sourcingLoading && sourcingCount === 0))}
          <div
            class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-12 text-center space-y-3"
          >
            <ShoppingBag class="w-12 h-12 text-slate-300 mx-auto" />
            <h3 class="font-bold text-slate-700 dark:text-slate-300">
              {t('ui_no_food_items_found_for', { p0: query })}
            </h3>
            <p class="text-xs text-slate-400 dark:text-slate-500">
              {t('ui_try_searching_with_different_keywords')}
            </p>
          </div>
        {/if}

        {#if relatedProducts.length > 0}
          <div class="space-y-3 pt-2">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <h3 class="text-xs font-extrabold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                  Related items in local stores
                </h3>
                <Badge variant="outline" class="text-[10px] font-bold text-slate-500 dark:text-slate-400">
                  {relatedProducts.length}
                </Badge>
              </div>
              <span class="text-[11px] text-slate-400 dark:text-slate-500">
                Partial keyword matches nearby
              </span>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {#each relatedProducts as p (p.id)}
                {@render productCard(p)}
              {/each}
            </div>
          </div>
        {/if}
      {:else if shouldShowSourcing}
        <CustomerSourcingCards
          query={submittedQuery}
          countryCode={country.code}
          refreshKey={sourcingRefreshKey}
          onStateChange={(st) => {
            sourcingLoading = st.loading;
            sourcingCount = st.count;
          }}
        />
      {/if}
    {:else}
      <!-- Initial State - Popular Suggestions -->
      <div
        class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-8 text-center space-y-5"
      >
        <Sparkles class="w-10 h-10 text-[#00EB79] mx-auto" />
        <h3 class="text-lg font-bold text-slate-900 dark:text-white">
          {t('ui_what_would_you_like_to_eat_today')}
        </h3>
        <div class="flex flex-wrap justify-center gap-2">
          {#each initialSuggestions as suggestion}
            <button
              onclick={() => {
                query = i18n.isBangla ? suggestion.bn : suggestion.en;
                performSearch();
              }}
              class="px-4 py-2 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-violet-50 hover:border-[#00EB79]/40 hover:text-[#00EB79] transition-all cursor-pointer"
            >
              {i18n.isBangla ? suggestion.bn : suggestion.en}
            </button>
          {/each}
        </div>
      </div>
    {/if}
  </div>
</div>
