<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { i18n, formatMinorPrice } from "$lib/i18n/index.svelte.js";
  import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";
  import { toast } from "svelte-sonner";
  import {
    ShoppingBag,
    Camera,
    CheckCircle2,
    Store,
    Loader2,
    Sparkles,
  } from "lucide-svelte";

  interface SfmItem {
    id: string;
    request_number: string;
    store_name: string;
    store_address?: string;
    item_description: string;
    reference_image_url?: string;
    estimated_budget: number;
    currency: string;
    shelf_photo_url?: string;
    actual_price: number;
    receipt_image_url?: string;
    customer_approved: boolean;
    delivery_address: string;
    status: string;
  }

  let isBn = $derived(i18n.isBangla);
  let storeName = $state("");
  let storeAddress = $state("");
  let itemDescription = $state("");
  let budgetMajor = $state<number>(500);
  let deliveryAddress = $state(userLocation.areaName || "");
  let refImageUrl = $state("");

  let pickerOpen = $state(false);
  let uploading = $state(false);
  let submitting = $state(false);
  let myRequests = $state<SfmItem[]>([]);

  async function loadMyRequests() {
    if (!auth.isLoggedIn) return;
    const res = await api.get<SfmItem[]>("/shop-for-me/my");
    if (res.success && Array.isArray(res.data)) myRequests = res.data;
  }

  async function handleRefPhoto(file: File) {
    uploading = true;
    try {
      const fd = new FormData();
      fd.append("file", file);
      const up = await api.upload<{ url: string }>("/upload?folder=shopforme", fd);
      if (up.success && up.data?.url) {
        refImageUrl = up.data.url;
        toast.success(isBn ? "রেফারেন্স ছবি আপলোড হয়েছে" : "Reference photo uploaded");
      }
    } finally {
      uploading = false;
    }
  }

  async function submitRequest(e: SubmitEvent) {
    e.preventDefault();
    if (!auth.isLoggedIn) {
      toast.error(isBn ? "অনুরোধ করতে লগইন করুন" : "Please sign in first");
      return;
    }
    submitting = true;
    try {
      const res = await api.post<SfmItem>("/shop-for-me", {
        store_name: storeName.trim(),
        store_address: storeAddress.trim(),
        item_description: itemDescription.trim(),
        reference_image_url: refImageUrl,
        estimated_budget: Math.round(Number(budgetMajor || 0) * 100),
        currency: country.current.currency || "BDT",
        delivery_address: deliveryAddress.trim(),
        delivery_lat: userLocation.lat,
        delivery_lng: userLocation.lng,
      });
      if (res.success) {
        toast.success(isBn ? "Shop for Me অনুরোধ তৈরি হয়েছে!" : "Shop for Me request submitted!");
        storeName = "";
        storeAddress = "";
        itemDescription = "";
        refImageUrl = "";
        await loadMyRequests();
      } else {
        toast.error(res.error || "Failed to create request");
      }
    } finally {
      submitting = false;
    }
  }

  async function approveShelfQuote(id: string) {
    const res = await api.post(`/shop-for-me/${id}/approve`, {});
    if (res.success) {
      toast.success(isBn ? "দাম অ্যাপ্রুভ হয়েছে — শপার এখন কিনে ডেলিভারি দেবে!" : "Price approved — shopper is purchasing now!");
      await loadMyRequests();
    }
  }

  onMount(loadMyRequests);
</script>

<svelte:head>
  <title>{isBn ? "Shop for Me — পার্সোনাল শপার" : "Shop for Me — Personal Shopper"} | KAZI</title>
</svelte:head>

<CameraOrFilePicker bind:open={pickerOpen} onSelectFile={handleRefPhoto} />

<div class="max-w-5xl mx-auto px-4 sm:px-6 py-6 space-y-6 pb-28">
  <header class="space-y-1">
    <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 text-[11px] font-black">
      <Sparkles class="w-3.5 h-3.5" />
      {isBn ? "যেকোনো লোকাল দোকান থেকে" : "From Any Local Store"}
    </span>
    <h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
      Shop for Me
    </h1>
    <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
      {isBn
        ? "যেকোনো আন-লিস্টেড দোকান থেকেও জিনিস আনান — শপার দোকানে গিয়ে সেলফের লাইভ ছবি ও আসল দাম পাঠাবে, আপনি ১ ক্লিকে অ্যাপ্রুভ করলেই কিনে নিয়ে আসবে।"
        : "Request items from any local store — your personal shopper sends a live shelf photo & exact price for your 1-tap approval before purchase."}
    </p>
  </header>

  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <form
      onsubmit={submitRequest}
      class="lg:col-span-5 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-3.5 shadow-xs"
    >
      <h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
        <Store class="w-4 h-4 text-emerald-500" />
        {isBn ? "নতুন শপিং রিকোয়েস্ট" : "New Personal Shopping Request"}
      </h2>

      <div class="space-y-1">
        <label for="sfm-store" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
          {isBn ? "দোকানের নাম" : "Store Name"}
        </label>
        <input id="sfm-store" required bind:value={storeName} placeholder="e.g. Unimart / Local Pharmacy" class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700" />
      </div>

      <div class="space-y-1">
        <label for="sfm-items" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
          {isBn ? "কী কী কিনতে হবে (সাইজ, ব্র্যান্ড, পরিমাণ)" : "What do you need? (Brand, size, quantity)"}
        </label>
        <textarea id="sfm-items" required rows="3" bind:value={itemDescription} placeholder="e.g. 1x Blue USB-C Charger 20W, 2x AA Batteries" class="w-full p-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"></textarea>
      </div>

      <div class="grid grid-cols-2 gap-2">
        <div class="space-y-1">
          <label for="sfm-budget" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
            {isBn ? "আনুমানিক বাজেট" : "Est. Budget"} ({country.current.currency})
          </label>
          <input id="sfm-budget" type="number" min="1" bind:value={budgetMajor} class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700" />
        </div>
        <div class="space-y-1">
          <span class="text-[11px] font-bold text-slate-600 dark:text-slate-300 block">
            {isBn ? "রেফারেন্স ছবি" : "Ref. Photo"}
          </span>
          <button type="button" disabled={uploading} onclick={() => (pickerOpen = true)} class="w-full h-10 px-3 rounded-xl bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs font-bold inline-flex items-center justify-center gap-1.5 cursor-pointer">
            <Camera class="w-3.5 h-3.5 text-emerald-500" />
            {refImageUrl ? (isBn ? "ছবি যুক্ত" : "Attached") : (isBn ? "ছবি তুলুন" : "Add Photo")}
          </button>
        </div>
      </div>

      <div class="space-y-1">
        <label for="sfm-addr" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
          {isBn ? "ডেলিভারি ঠিকানা" : "Delivery Address"}
        </label>
        <input id="sfm-addr" required bind:value={deliveryAddress} class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700" />
      </div>

      <button type="submit" disabled={submitting} class="w-full h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50">
        {#if submitting}
          <Loader2 class="w-4 h-4 animate-spin" />
        {:else}
          <ShoppingBag class="w-4 h-4" />
        {/if}
        {isBn ? "শপার পাঠান" : "Dispatch Personal Shopper"}
      </button>
    </form>

    <section class="lg:col-span-7 space-y-3">
      <h2 class="text-sm font-black text-slate-900 dark:text-white">
        {isBn ? "আমার Shop for Me অনুরোধসমূহ" : "My Shop for Me Requests"}
      </h2>
      {#if myRequests.length === 0}
        <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-400">
          {isBn ? "এখনো কোনো অনুরোধ নেই।" : "No requests yet."}
        </div>
      {:else}
        {#each myRequests as r (r.id)}
          <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3 shadow-xs">
            <div class="flex items-center justify-between gap-2">
              <div>
                <p class="text-xs font-black text-slate-900 dark:text-white">#{r.request_number} · {r.store_name}</p>
                <p class="text-[11px] text-slate-500 mt-0.5">{r.item_description}</p>
              </div>
              <span class="px-2.5 py-0.5 rounded-full bg-indigo-500/15 text-indigo-700 dark:text-indigo-300 text-[10px] font-black uppercase">
                {r.status}
              </span>
            </div>

            {#if r.status === "awaiting_approval" && r.shelf_photo_url}
              <div class="rounded-2xl bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800 p-3 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                  <img src={r.shelf_photo_url} alt="Shelf item" class="w-16 h-16 rounded-xl object-cover border border-emerald-300" />
                  <div>
                    <p class="text-xs font-black text-slate-900 dark:text-white">
                      {isBn ? "দোকানের আসল দাম:" : "Exact Store Price:"} {formatMinorPrice(r.actual_price, r.currency)}
                    </p>
                    <p class="text-[11px] text-slate-600 dark:text-slate-300">
                      {isBn ? "ছবি দেখে নিশ্চিত হলে অ্যাপ্রুভ করুন" : "Verify shelf photo and tap approve"}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  onclick={() => approveShelfQuote(r.id)}
                  class="h-9 px-4 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black inline-flex items-center gap-1.5 cursor-pointer shrink-0"
                >
                  <CheckCircle2 class="w-3.5 h-3.5" />
                  {isBn ? "দাম অ্যাপ্রুভ করুন" : "Approve & Buy"}
                </button>
              </div>
            {/if}
          </div>
        {/each}
      {/if}
    </section>
  </div>
</div>
