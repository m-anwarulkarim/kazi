<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, formatMinorPrice } from "$lib/i18n/index.svelte.js";
  import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";
  import { toast } from "svelte-sonner";
  import {
    Layers,
    Camera,
    CheckCircle2,
    Flame,
    MapPin,
    Truck,
    Loader2,
  } from "lucide-svelte";

  interface RiderCombineStop {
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

  interface RiderCombineOrder {
    id: string;
    order_number: string;
    currency: string;
    estimated_subtotal: number;
    final_subtotal: number;
    estimated_minutes: number;
    total_distance_km: number;
    delivery_address: string;
    status: string;
    stops: RiderCombineStop[];
  }

  let isBn = $derived(i18n.isBangla);
  let orders = $state<RiderCombineOrder[]>([]);
  let loading = $state(true);
  let busyId = $state("");

  // Receipt snap modal state
  let pickerOpen = $state(false);
  let activeOrderId = $state("");
  let activeStopId = $state("");
  let actualTotals = $state<Record<string, number>>({});

  async function loadOrders() {
    loading = true;
    try {
      const res = await api.get<RiderCombineOrder[]>("/rider/combine-orders");
      if (res.success && Array.isArray(res.data)) orders = res.data;
    } finally {
      loading = false;
    }
  }

  async function acceptOrder(id: string) {
    busyId = id;
    try {
      const res = await api.post(`/rider/combine-orders/${id}/accept`, {});
      if (res.success) {
        toast.success(isBn ? "কম্বাইন রান অ্যাক্সেপ্ট হয়েছে!" : "Combine run accepted!");
        await loadOrders();
      } else {
        toast.error(res.error || "Failed to accept");
      }
    } finally {
      busyId = "";
    }
  }

  function openReceiptSnap(orderId: string, stopId: string) {
    activeOrderId = orderId;
    activeStopId = stopId;
    pickerOpen = true;
  }

  async function handleReceiptFile(file: File) {
    if (!activeOrderId || !activeStopId) return;
    busyId = activeStopId;
    try {
      const fd = new FormData();
      fd.append("file", file);
      const up = await api.upload<{ url: string }>("/upload?folder=receipts", fd);
      if (!up.success || !up.data?.url) {
        toast.error(up.error || "Receipt upload failed");
        return;
      }
      const actualMajor = Number(actualTotals[activeStopId] || 0);
      const res = await api.post(
        `/rider/combine-orders/${activeOrderId}/stops/${activeStopId}/complete`,
        {
          receipt_image_url: up.data.url,
          actual_subtotal: actualMajor > 0 ? Math.round(actualMajor * 100) : 0,
        },
      );
      if (res.success) {
        toast.success(isBn ? "রিসিট আপলোড ও স্টপ সম্পন্ন!" : "Receipt uploaded & stop completed!");
        await loadOrders();
      } else {
        toast.error(res.error || "Failed to complete stop");
      }
    } finally {
      busyId = "";
    }
  }

  async function deliverOrder(id: string) {
    busyId = id;
    try {
      const res = await api.post(`/rider/combine-orders/${id}/deliver`, {});
      if (res.success) {
        toast.success(isBn ? "কম্বাইন অর্ডার ডেলিভার্ড!" : "Combine order delivered!");
        await loadOrders();
      }
    } finally {
      busyId = "";
    }
  }

  onMount(loadOrders);
</script>

<svelte:head>
  <title>{isBn ? "রাইডার মাল্টি-স্টপ রান" : "Rider Multi-Stop Runs"} | KAZI</title>
</svelte:head>

<CameraOrFilePicker bind:open={pickerOpen} onSelectFile={handleReceiptFile} />

<div class="max-w-4xl mx-auto px-4 py-6 space-y-5 pb-24">
  <div>
    <h1 class="text-xl font-black text-slate-900 dark:text-white flex items-center gap-2">
      <Layers class="w-5 h-5 text-emerald-500" />
      {isBn ? "মাল্টি-স্টপ কম্বাইন অর্ডার" : "Multi-Stop Combine Orders"}
    </h1>
    <p class="text-xs text-slate-500 mt-0.5">
      {isBn
        ? "প্রতিটি স্টপে রিসিটের ছবি তুলে পিকআপ কনফার্ম করুন (গরম খাবার সবার শেষে)।"
        : "Snap a receipt photo at every stop to verify pickup (hot food is always the final stop)."}
    </p>
  </div>

  {#if loading}
    <div class="py-12 flex justify-center text-slate-400">
      <Loader2 class="w-5 h-5 animate-spin" />
    </div>
  {:else if orders.length === 0}
    <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
      {isBn ? "এই মুহূর্তে কোনো অ্যাক্টিভ কম্বাইন অর্ডার নেই।" : "No active combine orders right now."}
    </div>
  {:else}
    <div class="space-y-4">
      {#each orders as ord (ord.id)}
        <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-5 space-y-4 shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <p class="text-sm font-black text-slate-900 dark:text-white">#{ord.order_number}</p>
              <p class="text-xs text-slate-500 flex items-center gap-1 mt-0.5">
                <MapPin class="w-3.5 h-3.5 text-rose-500" /> {ord.delivery_address} · {ord.total_distance_km} km
              </p>
            </div>

            {#if ord.status === "confirmed"}
              <button
                type="button"
                disabled={busyId === ord.id}
                onclick={() => acceptOrder(ord.id)}
                class="h-9 px-4 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer"
              >
                {isBn ? "রান অ্যাক্সেপ্ট করুন" : "Accept Combine Run"}
              </button>
            {:else if ord.status === "on_the_way"}
              <button
                type="button"
                disabled={busyId === ord.id}
                onclick={() => deliverOrder(ord.id)}
                class="h-9 px-4 rounded-xl bg-emerald-600 text-white text-xs font-black inline-flex items-center gap-1.5 cursor-pointer"
              >
                <Truck class="w-3.5 h-3.5" />
                {isBn ? "ডেলিভার্ড মার্ক করুন" : "Mark Delivered"}
              </button>
            {:else}
              <span class="px-2.5 py-1 rounded-full bg-indigo-500/15 text-indigo-600 dark:text-indigo-300 text-[11px] font-black uppercase">
                {ord.status}
              </span>
            {/if}
          </div>

          <!-- Ordered Stop Checklist -->
          <div class="space-y-2.5">
            {#each ord.stops || [] as stop (stop.id)}
              <div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div class="space-y-1">
                  <div class="flex items-center gap-2">
                    <span class="w-6 h-6 rounded-full bg-slate-900 dark:bg-slate-800 text-white text-[11px] font-black inline-flex items-center justify-center">
                      {stop.stop_sequence}
                    </span>
                    <span class="text-xs font-black text-slate-900 dark:text-white">{stop.merchant_name}</span>
                    {#if stop.is_hot_food}
                      <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-orange-500/15 text-orange-600 text-[10px] font-black">
                        <Flame class="w-3 h-3" /> Hot Food
                      </span>
                    {/if}
                  </div>
                  <p class="text-[11px] text-slate-500">
                    Est: {formatMinorPrice(stop.estimated_subtotal, ord.currency)}
                    {#if stop.actual_subtotal > 0}
                      · Actual: {formatMinorPrice(stop.actual_subtotal, ord.currency)}
                    {/if}
                  </p>
                </div>

                {#if stop.status === "picked_up"}
                  <span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-xs font-black">
                    <CheckCircle2 class="w-3.5 h-3.5" />
                    {isBn ? "রিসিটসহ পিকআপ সম্পন্ন" : "Picked Up + Receipt"}
                  </span>
                {:else if ord.status === "picking"}
                  <div class="flex items-center gap-2">
                    <input
                      type="number"
                      step="0.01"
                      placeholder={isBn ? "আসল বিল (ঐচ্ছিক)" : "Actual total"}
                      bind:value={actualTotals[stop.id]}
                      class="w-28 h-9 px-2.5 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700"
                    />
                    <button
                      type="button"
                      disabled={busyId === stop.id}
                      onclick={() => openReceiptSnap(ord.id, stop.id)}
                      class="h-9 px-3 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black inline-flex items-center gap-1.5 cursor-pointer"
                    >
                      {#if busyId === stop.id}
                        <Loader2 class="w-3.5 h-3.5 animate-spin" />
                      {:else}
                        <Camera class="w-3.5 h-3.5" />
                      {/if}
                      {isBn ? "রিসিট ছবি তুলুন" : "Snap Receipt"}
                    </button>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      {/each}
    </div>
  {/if}
</div>
