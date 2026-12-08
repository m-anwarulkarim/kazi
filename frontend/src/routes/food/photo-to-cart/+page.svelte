<script lang="ts">
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import { i18n, formatMinorPrice } from "$lib/i18n/index.svelte.js";
  import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";
  import { PLACEHOLDER_IMG } from "$lib/utils/placeholder";
  import { toast } from "svelte-sonner";
  import {
    Camera,
    Sparkles,
    ShoppingBag,
    CheckCircle2,
    AlertCircle,
    Loader2,
    ArrowRight,
  } from "lucide-svelte";

  interface MatchedProduct {
    id: string;
    merchant_id: string;
    merchant_name: string;
    name: string;
    price: number;
    currency: string;
    image_url: string;
  }

  interface MatchRow {
    query: string;
    quantity: number;
    matched?: MatchedProduct;
  }

  let isBn = $derived(i18n.isBangla);
  let pickerOpen = $state(false);
  let uploading = $state(false);
  let matching = $state(false);
  let previewUrl = $state("");
  let itemsText = $state("2x Milk\n1x Biryani\n1x Bread");
  let matches = $state<MatchRow[]>([]);

  async function handleListPhoto(file: File) {
    uploading = true;
    previewUrl = URL.createObjectURL(file);
    try {
      const fd = new FormData();
      fd.append("file", file);
      const up = await api.upload<{ url: string }>("/upload?folder=lists", fd);
      if (up.success && up.data?.url) {
        toast.success(
          isBn
            ? "লিস্টের ছবি আপলোড হয়েছে — নিচে আইটেমগুলো মিলিয়ে 'Match Products' চাপুন"
            : "List photo uploaded — review items below and click 'Match Products'",
        );
      }
    } finally {
      uploading = false;
    }
  }

  async function matchItems() {
    if (!itemsText.trim()) {
      toast.error(isBn ? "অন্তত একটি আইটেম লিখুন" : "Enter at least one item");
      return;
    }
    matching = true;
    try {
      const res = await api.post<{ items: MatchRow[] }>("/catalog/photo-to-cart", {
        items_text: itemsText.trim(),
      });
      if (res.success && res.data) {
        matches = res.data.items || [];
        const foundCount = matches.filter((m) => m.matched).length;
        toast.success(
          isBn
            ? `${matches.length}টির মধ্যে ${foundCount}টি লাইভ প্রোডাক্ট মিলেছে!`
            : `Matched ${foundCount} of ${matches.length} items from live stores!`,
        );
      } else {
        toast.error(res.error || "Could not match items");
      }
    } finally {
      matching = false;
    }
  }

  function addAllMatchedToCart() {
    const matchedOnly = matches.filter((m): m is MatchRow & { matched: MatchedProduct } =>
      Boolean(m.matched),
    );
    if (matchedOnly.length === 0) return;

    // Add items from the primary matched store into cart
    const primaryMerchantId = matchedOnly[0].matched.merchant_id;
    let added = 0;
    for (const row of matchedOnly) {
      if (row.matched.merchant_id !== primaryMerchantId) continue;
      cart.addItem(
        row.matched.merchant_id,
        row.matched.merchant_name,
        {
          id: row.matched.id,
          name: row.matched.name,
          price: Math.round(row.matched.price) / 100,
          image: row.matched.image_url || PLACEHOLDER_IMG,
          currency: row.matched.currency || "BDT",
        },
        row.quantity,
      );
      added++;
    }
    toast.success(
      isBn
        ? `${added}টি আইটেম এক ক্লিকে কার্টে যোগ হয়েছে!`
        : `Added ${added} matched items to your cart!`,
    );
  }
</script>

<svelte:head>
  <title>{isBn ? "ফটো-টু-কার্ট বাজার লিস্ট" : "Photo-to-Cart Grocery"} | KAZI</title>
</svelte:head>

<CameraOrFilePicker bind:open={pickerOpen} onSelectFile={handleListPhoto} />

<div class="max-w-4xl mx-auto px-4 sm:px-6 py-6 space-y-6 pb-28">
  <header class="space-y-1">
    <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px] font-black">
      <Sparkles class="w-3.5 h-3.5" />
      {isBn ? "AI ফটো-টু-কার্ট" : "AI Photo-to-Cart"}
    </span>
    <h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
      {isBn ? "বাজারের লিস্টের ছবি তুলুন, এক ক্লিকে কার্ট বানান" : "Snap Your Shopping List, Fill Cart in 1 Tap"}
    </h1>
    <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
      {isBn
        ? "হাতে লেখা বাজারের লিস্ট বা রেসিপির ছবি তুলুন অথবা আইটেম লিখুন — লাইভ স্টোর থেকে সেরা ম্যাচ খুঁজে কার্ট তৈরি করে দেবে।"
        : "Take a photo of a handwritten list or recipe, or type items — KAZI matches live store inventory automatically."}
    </p>
  </header>

  <div class="grid grid-cols-1 md:grid-cols-12 gap-5 items-start">
    <section class="md:col-span-5 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xs">
      <button
        type="button"
        disabled={uploading}
        onclick={() => (pickerOpen = true)}
        class="w-full h-11 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black flex items-center justify-center gap-2 cursor-pointer"
      >
        {#if uploading}
          <Loader2 class="w-4 h-4 animate-spin" />
        {:else}
          <Camera class="w-4 h-4" />
        {/if}
        {isBn ? "লিস্টের লাইভ ছবি তুলুন / আপলোড" : "Snap List Photo / Upload"}
      </button>

      {#if previewUrl}
        <img
          src={previewUrl}
          alt="Shopping list preview"
          class="w-full h-36 object-cover rounded-2xl border border-slate-200 dark:border-slate-700"
        />
      {/if}

      <div class="space-y-1.5">
        <label for="ptc-list" class="text-xs font-bold text-slate-700 dark:text-slate-200">
          {isBn ? "আইটেম লিস্ট (প্রতি লাইনে ১টি)" : "Items List (1 per line, e.g. 2x Milk)"}
        </label>
        <textarea
          id="ptc-list"
          rows="5"
          bind:value={itemsText}
          class="w-full p-3 rounded-2xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
        ></textarea>
      </div>

      <button
        type="button"
        disabled={matching}
        onclick={matchItems}
        class="w-full h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
      >
        {#if matching}
          <Loader2 class="w-4 h-4 animate-spin" />
        {:else}
          <ArrowRight class="w-4 h-4" />
        {/if}
        {isBn ? "লাইভ স্টোরে ম্যাচ করুন" : "Match Live Products"}
      </button>
    </section>

    <section class="md:col-span-7 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xs">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
          <ShoppingBag class="w-4 h-4 text-emerald-500" />
          {isBn ? "ম্যাচ হওয়া প্রোডাক্ট" : "Matched Store Items"}
        </h2>
        {#if matches.some((m) => m.matched)}
          <button
            type="button"
            onclick={addAllMatchedToCart}
            class="h-9 px-3.5 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black cursor-pointer"
          >
            {isBn ? "সবগুলো কার্টে যোগ করুন" : "Add All to Cart"}
          </button>
        {/if}
      </div>

      {#if matches.length === 0}
        <p class="py-12 text-center text-xs text-slate-400">
          {isBn
            ? "বামে লিস্ট দিয়ে 'লাইভ স্টোরে ম্যাচ করুন' ক্লিক করুন।"
            : "Enter or snap a shopping list on the left and click 'Match Live Products'."}
        </p>
      {:else}
        <div class="space-y-2.5">
          {#each matches as row}
            <div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3 flex items-center justify-between gap-3">
              <div class="flex items-center gap-3 min-w-0">
                {#if row.matched}
                  <img
                    src={row.matched.image_url || PLACEHOLDER_IMG}
                    alt={row.matched.name}
                    class="w-12 h-12 rounded-xl object-cover shrink-0 bg-slate-100"
                  />
                  <div class="min-w-0">
                    <p class="text-xs font-black text-slate-900 dark:text-white truncate">
                      {row.quantity}× {row.matched.name}
                    </p>
                    <p class="text-[11px] text-slate-500 truncate">{row.matched.merchant_name}</p>
                  </div>
                {:else}
                  <div class="w-12 h-12 rounded-xl bg-amber-50 dark:bg-amber-950/40 text-amber-500 flex items-center justify-center shrink-0">
                    <AlertCircle class="w-5 h-5" />
                  </div>
                  <div class="min-w-0">
                    <p class="text-xs font-bold text-slate-700 dark:text-slate-300 truncate">
                      {row.quantity}× {row.query}
                    </p>
                    <p class="text-[11px] text-amber-600 dark:text-amber-400">
                      {isBn ? "সরাসরি মেলেনি — Shop for Me ব্যবহার করতে পারেন" : "No direct catalog match — try Shop for Me"}
                    </p>
                  </div>
                {/if}
              </div>
              {#if row.matched}
                <span class="text-xs font-black text-emerald-600 dark:text-[#00EB79] shrink-0 flex items-center gap-1">
                  <CheckCircle2 class="w-3.5 h-3.5" />
                  {formatMinorPrice(row.matched.price * row.quantity, row.matched.currency)}
                </span>
              {/if}
            </div>
          {/each}
        </div>
      {/if}
    </section>
  </div>
</div>
