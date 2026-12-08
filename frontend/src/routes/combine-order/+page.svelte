<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import { i18n, formatMinorPrice, formatNumber } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    Layers,
    Store,
    Plus,
    Trash2,
    Flame,
    ShoppingBag,
    Clock,
    ShieldCheck,
    MapPin,
    CheckCircle2,
    Loader2,
    ArrowRight,
  } from "lucide-svelte";

  interface NearbyStore {
    id: string;
    business_name: string;
    business_type?: string;
    full_address?: string;
  }

  interface DraftStop {
    merchant_id: string;
    merchant_name: string;
    business_type: string;
    items: Array<{ product_id: string; name: string; quantity: number; unit_price: number }>;
  }

  interface CombineOrderStopRes {
    id: string;
    merchant_name: string;
    business_type: string;
    is_hot_food: boolean;
    stop_sequence: number;
    estimated_subtotal: number;
    actual_subtotal: number;
    receipt_image_url?: string;
    status: string;
  }

  interface CombineOrderRes {
    id: string;
    order_number: string;
    currency: string;
    estimated_subtotal: number;
    pre_auth_buffer_pct: number;
    pre_auth_hold_total: number;
    final_subtotal: number;
    base_delivery_fee: number;
    mileage_fee: number;
    total_distance_km: number;
    estimated_minutes: number;
    delivery_address: string;
    send_digital_receipt: boolean;
    status: string;
    stops: CombineOrderStopRes[];
  }

  let isBn = $derived(i18n.isBangla);
  let stores = $state<NearbyStore[]>([]);
  let loadingStores = $state(true);

  let selectedStoreId = $state("");
  let itemName = $state("");
  let itemPriceMajor = $state<number>(250);
  let itemQty = $state<number>(1);

  let draftStops = $state<DraftStop[]>([]);
  let deliveryAddress = $state(userLocation.areaName || "");
  let notes = $state("");

  let quote = $state<CombineOrderRes | null>(null);
  let quoting = $state(false);
  let placing = $state(false);
  let myOrders = $state<CombineOrderRes[]>([]);

  async function loadStores() {
    loadingStores = true;
    try {
      const res = await api.get<NearbyStore[]>(
        `/restaurants/nearby?lat=${userLocation.lat}&lng=${userLocation.lng}&radius_km=50`,
      );
      if (res.success && Array.isArray(res.data)) {
        stores = res.data;
        if (stores.length > 0) selectedStoreId = stores[0].id;
      }
    } finally {
      loadingStores = false;
    }
  }

  async function loadMyOrders() {
    if (!auth.isLoggedIn) return;
    const res = await api.get<CombineOrderRes[]>("/combine-orders/my");
    if (res.success && Array.isArray(res.data)) myOrders = res.data;
  }

  function addItemToDraft() {
    const store = stores.find((s) => s.id === selectedStoreId);
    if (!store) {
      toast.error(isBn ? "আগে একটি দোকান সিলেক্ট করুন" : "Select a store first");
      return;
    }
    if (!itemName.trim() || !(Number(itemPriceMajor) > 0)) {
      toast.error(isBn ? "আইটেমের নাম ও দাম লিখুন" : "Enter item name and price");
      return;
    }
    const existing = draftStops.find((s) => s.merchant_id === store.id);
    const unitMinor = Math.round(Number(itemPriceMajor) * 100);
    if (existing) {
      existing.items = [
        ...existing.items,
        {
          product_id: `custom-${Date.now()}`,
          name: itemName.trim(),
          quantity: Math.max(1, Number(itemQty) || 1),
          unit_price: unitMinor,
        },
      ];
      draftStops = [...draftStops];
    } else {
      if (draftStops.length >= 5) {
        toast.error(isBn ? "সর্বোচ্চ ৫টি দোকান কম্বাইন করা যাবে" : "Maximum 5 stores per combine order");
        return;
      }
      draftStops = [
        ...draftStops,
        {
          merchant_id: store.id,
          merchant_name: store.business_name,
          business_type: store.business_type || "restaurant",
          items: [
            {
              product_id: `custom-${Date.now()}`,
              name: itemName.trim(),
              quantity: Math.max(1, Number(itemQty) || 1),
              unit_price: unitMinor,
            },
          ],
        },
      ];
    }
    itemName = "";
    itemQty = 1;
    quote = null;
  }

  function removeStop(merchantId: string) {
    draftStops = draftStops.filter((s) => s.merchant_id !== merchantId);
    quote = null;
  }

  async function fetchQuote() {
    if (draftStops.length < 2) {
      toast.error(
        isBn
          ? "কম্বাইন অর্ডারের জন্য কমপক্ষে ২টি ভিন্ন দোকান যোগ করুন"
          : "Add at least 2 different stores to get a combine quote",
      );
      return;
    }
    quoting = true;
    try {
      const res = await api.post<CombineOrderRes>("/combine-orders/quote", {
        stops: draftStops.map((s) => ({ merchant_id: s.merchant_id, items: s.items })),
        delivery_address: deliveryAddress.trim() || "Current Location",
        delivery_lat: userLocation.lat,
        delivery_lng: userLocation.lng,
        country_code: country.current.code || "BD",
        notes: notes.trim(),
      });
      if (res.success && res.data) {
        quote = res.data;
      } else {
        toast.error(res.error || "Could not calculate quote");
      }
    } finally {
      quoting = false;
    }
  }

  async function placeCombineOrder() {
    if (!auth.isLoggedIn) {
      toast.error(isBn ? "অর্ডার করতে লগইন করুন" : "Please sign in to place a combine order");
      return;
    }
    if (!deliveryAddress.trim()) {
      toast.error(isBn ? "ডেলিভারি ঠিকানা দিন" : "Enter delivery address");
      return;
    }
    placing = true;
    try {
      const res = await api.post<CombineOrderRes>("/combine-orders", {
        stops: draftStops.map((s) => ({ merchant_id: s.merchant_id, items: s.items })),
        delivery_address: deliveryAddress.trim(),
        delivery_lat: userLocation.lat,
        delivery_lng: userLocation.lng,
        country_code: country.current.code || "BD",
        notes: notes.trim(),
      });
      if (res.success && res.data) {
        toast.success(
          isBn
            ? `কম্বাইন অর্ডার #${res.data.order_number} কনফার্ম হয়েছে!`
            : `Combine Order #${res.data.order_number} confirmed!`,
        );
        draftStops = [];
        quote = null;
        notes = "";
        await loadMyOrders();
      } else {
        toast.error(res.error || "Failed to place combine order");
      }
    } finally {
      placing = false;
    }
  }

  onMount(() => {
    loadStores();
    loadMyOrders();
  });
</script>

<svelte:head>
  <title>{isBn ? "মাল্টি-স্টোর কম্বাইন অর্ডার" : "Multi-Store Combine Order"} | KAZI</title>
</svelte:head>

<div class="max-w-6xl mx-auto px-4 sm:px-6 py-6 space-y-6 pb-28">
  <header class="space-y-1">
    <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[11px] font-black">
      <Layers class="w-3.5 h-3.5" />
      {isBn ? "২–৫টি দোকান · ১টি ডেলিভারি" : "2–5 Stores · 1 Combined Delivery"}
    </span>
    <h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
      {isBn ? "মাল্টি-স্টোর কম্বাইন অর্ডার" : "Multi-Store Combine Order"}
    </h1>
    <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
      {isBn
        ? "গ্রোসারি, ফার্মেসি ও রেস্টুরেন্ট একসাথে অর্ডার করুন — গরম খাবার সবসময় শেষে পিকআপ হবে এবং ১টি বেস ডেলিভারি ফি লাগবে।"
        : "Combine grocery, pharmacy, and restaurant stops in one order — hot food is always picked up last with a single base delivery fee."}
    </p>
  </header>

  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <!-- Left: Build Multi-Store Basket -->
    <div class="lg:col-span-7 space-y-4">
      <section class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xs">
        <h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
          <Store class="w-4 h-4 text-emerald-500" />
          {isBn ? "দোকান ও আইটেম যোগ করুন (২–৫টি দোকান)" : "Add Stops & Items (2–5 Stores)"}
        </h2>

        {#if loadingStores}
          <p class="text-xs text-slate-400">{isBn ? "দোকান লোড হচ্ছে..." : "Loading nearby stores..."}</p>
        {:else}
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div class="sm:col-span-2 space-y-1">
              <label for="cmb-store" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
                {isBn ? "দোকান নির্বাচন করুন" : "Select Store"}
              </label>
              <select
                id="cmb-store"
                bind:value={selectedStoreId}
                class="w-full h-10 px-3 rounded-xl text-xs font-bold bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
              >
                {#each stores as st}
                  <option value={st.id}>{st.business_name} ({st.business_type || "store"})</option>
                {/each}
              </select>
            </div>
            <div class="space-y-1">
              <label for="cmb-item" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
                {isBn ? "আইটেমের নাম" : "Item Name"}
              </label>
              <input
                id="cmb-item"
                type="text"
                bind:value={itemName}
                placeholder={isBn ? "যেমন: চিকেন বিরিয়ানি / দুধ ১ লিটার" : "e.g. Chicken Biryani / Milk 1L"}
                class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
              />
            </div>
            <div class="grid grid-cols-2 gap-2">
              <div class="space-y-1">
                <label for="cmb-price" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
                  {isBn ? "আনুমানিক দাম" : "Est. Price"}
                </label>
                <input
                  id="cmb-price"
                  type="number"
                  min="1"
                  bind:value={itemPriceMajor}
                  class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
                />
              </div>
              <div class="space-y-1">
                <label for="cmb-qty" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
                  {isBn ? "পরিমাণ" : "Qty"}
                </label>
                <input
                  id="cmb-qty"
                  type="number"
                  min="1"
                  bind:value={itemQty}
                  class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
                />
              </div>
            </div>
          </div>

          <button
            type="button"
            onclick={addItemToDraft}
            class="h-10 px-4 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black inline-flex items-center gap-1.5 cursor-pointer"
          >
            <Plus class="w-4 h-4" />
            {isBn ? "স্টপ তালিকায় যোগ করুন" : "Add to Combine Basket"}
          </button>
        {/if}
      </section>

      <!-- Current Draft Stops -->
      {#if draftStops.length > 0}
        <section class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-3 shadow-xs">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-black text-slate-900 dark:text-white">
              {isBn ? `নির্বাচিত দোকান (${formatNumber(draftStops.length)}/৫)` : `Selected Stores (${draftStops.length}/5)`}
            </h3>
            <button
              type="button"
              disabled={quoting || draftStops.length < 2}
              onclick={fetchQuote}
              class="h-9 px-4 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
            >
              {#if quoting}
                <Loader2 class="w-3.5 h-3.5 animate-spin" />
              {:else}
                <ArrowRight class="w-3.5 h-3.5" />
              {/if}
              {isBn ? "রুট ও কোট হিসাব করুন" : "Optimize Route & Quote"}
            </button>
          </div>

          <div class="space-y-2.5">
            {#each draftStops as st (st.merchant_id)}
              <div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3.5 space-y-1.5">
                <div class="flex items-center justify-between">
                  <p class="text-xs font-black text-slate-900 dark:text-white">{st.merchant_name}</p>
                  <button
                    type="button"
                    onclick={() => removeStop(st.merchant_id)}
                    class="text-slate-400 hover:text-rose-500 cursor-pointer"
                    aria-label="Remove store"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
                {#each st.items as it}
                  <p class="text-[11px] text-slate-600 dark:text-slate-300 flex justify-between">
                    <span>{it.quantity}× {it.name}</span>
                    <span class="font-bold">{formatMinorPrice(it.unit_price * it.quantity, country.current.currency)}</span>
                  </p>
                {/each}
              </div>
            {/each}
          </div>
        </section>
      {/if}
    </div>

    <!-- Right: Optimized Route Quote & Pre-Auth Checkout -->
    <div class="lg:col-span-5 space-y-4">
      <section class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xs">
        <h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
          <ShoppingBag class="w-4 h-4 text-emerald-500" />
          {isBn ? "অপ্টিমাইজড রুট ও প্রি-অথ হোল্ড" : "Optimized Route & Pre-Auth Summary"}
        </h2>

        <div class="space-y-1">
          <label for="cmb-addr" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
            {isBn ? "ডেলিভারি ঠিকানা" : "Delivery Address"}
          </label>
          <input
            id="cmb-addr"
            type="text"
            bind:value={deliveryAddress}
            placeholder={isBn ? "বাড়ি, রোড, এলাকা লিখুন" : "House, Road, Area"}
            class="w-full h-10 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
          />
        </div>

        {#if quote}
          <!-- Optimized Stop Sequence (Hot Food LAST) -->
          <div class="space-y-2 rounded-2xl bg-slate-50 dark:bg-slate-800/60 p-3.5 border border-slate-200/80 dark:border-slate-700">
            <p class="text-[11px] font-black uppercase tracking-wider text-slate-500">
              {isBn ? "পিকআপ ক্রম (গরম খাবার সবার শেষে)" : "Pickup Sequence (Hot Food Last)"}
            </p>
            {#each quote.stops as stop}
              <div class="flex items-center justify-between text-xs">
                <span class="font-bold text-slate-800 dark:text-slate-100 flex items-center gap-1.5">
                  <span class="w-5 h-5 rounded-full bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-[10px] font-black inline-flex items-center justify-center">
                    {stop.stop_sequence}
                  </span>
                  {stop.merchant_name}
                </span>
                {#if stop.is_hot_food}
                  <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-orange-500/15 text-orange-600 dark:text-orange-300 text-[10px] font-black">
                    <Flame class="w-3 h-3" />
                    {isBn ? "হট ফুড (শেষ স্টপ)" : "Hot Food (Last)"}
                  </span>
                {/if}
              </div>
            {/each}
          </div>

          <div class="space-y-1.5 text-xs">
            <div class="flex justify-between text-slate-600 dark:text-slate-300">
              <span class="inline-flex items-center gap-1"><Clock class="w-3.5 h-3.5 text-emerald-500" /> {isBn ? "আনুমানিক সময়" : "Est. ETA"}</span>
              <span class="font-black text-slate-900 dark:text-white">{formatNumber(quote.estimated_minutes)} min ({quote.total_distance_km} km)</span>
            </div>
            <div class="flex justify-between text-slate-600 dark:text-slate-300">
              <span>{isBn ? "আনুমানিক আইটেম বিল" : "Est. Items Subtotal"}</span>
              <span class="font-bold">{formatMinorPrice(quote.estimated_subtotal, quote.currency)}</span>
            </div>
            <div class="flex justify-between text-slate-600 dark:text-slate-300">
              <span>{isBn ? "১× বেস ডেলিভারি + মাইলেজ" : "1x Base Delivery + Mileage"}</span>
              <span class="font-bold">{formatMinorPrice(quote.base_delivery_fee + quote.mileage_fee, quote.currency)}</span>
            </div>
            <div class="pt-2 border-t border-slate-200 dark:border-slate-700 flex justify-between text-sm font-black text-slate-900 dark:text-white">
              <span>{isBn ? `প্রি-অথ হোল্ড (+${quote.pre_auth_buffer_pct}%)` : `Pre-Auth Hold (+${quote.pre_auth_buffer_pct}%)`}</span>
              <span class="text-emerald-600 dark:text-[#00EB79]">{formatMinorPrice(quote.pre_auth_hold_total, quote.currency)}</span>
            </div>
            <p class="text-[10px] text-slate-500 leading-relaxed flex items-start gap-1.5 pt-1">
              <ShieldCheck class="w-3.5 h-3.5 text-emerald-500 shrink-0 mt-0.5" />
              {isBn
                ? "এটি সাময়িক হোল্ড — রাইডার রিসিট স্ক্যান করার পর শুধু আসল দামটাই কাটা হবে।"
                : "Temporary hold only — only the exact reconciled store total is captured after receipt verification."}
            </p>
          </div>

          <button
            type="button"
            disabled={placing}
            onclick={placeCombineOrder}
            class="w-full h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] text-xs font-black flex items-center justify-center gap-2 cursor-pointer disabled:opacity-50"
          >
            {#if placing}
              <Loader2 class="w-4 h-4 animate-spin" />
            {:else}
              <CheckCircle2 class="w-4 h-4" />
            {/if}
            {isBn ? "কম্বাইন অর্ডার কনফার্ম করুন" : "Confirm Combine Order"}
          </button>
        {:else}
          <p class="text-xs text-slate-400 py-4 text-center">
            {isBn
              ? "কমপক্ষে ২টি দোকান যোগ করে 'রুট ও কোট হিসাব করুন' বাটনে ক্লিক করুন।"
              : "Add at least 2 stores and click 'Optimize Route & Quote' to preview."}
          </p>
        {/if}
      </section>

      <!-- Recent Combine Orders -->
      {#if myOrders.length > 0}
        <section class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-3 shadow-xs">
          <h3 class="text-sm font-black text-slate-900 dark:text-white">
            {isBn ? "আমার কম্বাইন অর্ডারসমূহ" : "My Combine Orders"}
          </h3>
          <div class="space-y-2.5">
            {#each myOrders as ord}
              <div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3 space-y-1.5">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-black text-slate-900 dark:text-white">#{ord.order_number}</span>
                  <span class="px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-[10px] font-black uppercase">
                    {ord.status}
                  </span>
                </div>
                <p class="text-[11px] text-slate-500 flex items-center gap-1">
                  <MapPin class="w-3 h-3" /> {ord.delivery_address}
                </p>
                <div class="flex flex-wrap gap-1">
                  {#each ord.stops || [] as st}
                    <span class="px-2 py-0.5 rounded-md text-[10px] font-bold {st.status === 'picked_up'
                      ? 'bg-emerald-100 text-emerald-700'
                      : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'}">
                      {st.stop_sequence}. {st.merchant_name} ({st.status})
                    </span>
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/if}
    </div>
  </div>
</div>
