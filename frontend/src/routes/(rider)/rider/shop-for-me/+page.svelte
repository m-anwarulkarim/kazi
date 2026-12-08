<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, formatMinorPrice } from "$lib/i18n/index.svelte.js";
  import CameraOrFilePicker from "$lib/components/shared/CameraOrFilePicker.svelte";
  import { toast } from "svelte-sonner";
  import { ShoppingBag, Camera, CheckCircle2, Loader2 } from "lucide-svelte";

  interface SfmJob {
    id: string;
    request_number: string;
    store_name: string;
    item_description: string;
    estimated_budget: number;
    actual_price: number;
    currency: string;
    delivery_address: string;
    status: string;
  }

  let isBn = $derived(i18n.isBangla);
  let jobs = $state<SfmJob[]>([]);
  let loading = $state(true);
  let pickerOpen = $state(false);
  let activeJobId = $state("");
  let pickerAction = $state<"shelf" | "receipt">("shelf");
  let priceInputs = $state<Record<string, number>>({});

  async function loadJobs() {
    loading = true;
    try {
      const res = await api.get<SfmJob[]>("/rider/shop-for-me");
      if (res.success && Array.isArray(res.data)) jobs = res.data;
    } finally {
      loading = false;
    }
  }

  async function acceptJob(id: string) {
    const res = await api.post(`/rider/shop-for-me/${id}/accept`, {});
    if (res.success) {
      toast.success(isBn ? "শপিং জব অ্যাক্সেপ্ট হয়েছে!" : "Shopper job accepted!");
      await loadJobs();
    }
  }

  function triggerPhoto(jobId: string, action: "shelf" | "receipt") {
    if (action === "shelf" && !(Number(priceInputs[jobId]) > 0)) {
      toast.error(isBn ? "আগে দোকানের আসল দাম লিখুন" : "Enter exact store price first");
      return;
    }
    activeJobId = jobId;
    pickerAction = action;
    pickerOpen = true;
  }

  async function handlePhoto(file: File) {
    if (!activeJobId) return;
    const fd = new FormData();
    fd.append("file", file);
    const up = await api.upload<{ url: string }>("/upload?folder=shopforme", fd);
    if (!up.success || !up.data?.url) {
      toast.error("Photo upload failed");
      return;
    }
    if (pickerAction === "shelf") {
      const res = await api.post(`/rider/shop-for-me/${activeJobId}/shelf-quote`, {
        shelf_photo_url: up.data.url,
        actual_price: Math.round(Number(priceInputs[activeJobId]) * 100),
      });
      if (res.success) {
        toast.success(isBn ? "সেলফের ছবি ও দাম কাস্টমারের কাছে পাঠানো হয়েছে!" : "Shelf photo & price sent for customer approval!");
        await loadJobs();
      }
    } else {
      const res = await api.post(`/rider/shop-for-me/${activeJobId}/complete`, {
        receipt_image_url: up.data.url,
      });
      if (res.success) {
        toast.success(isBn ? "রিসিটসহ ডেলিভারি সম্পন্ন!" : "Delivered with receipt!");
        await loadJobs();
      }
    }
  }

  onMount(loadJobs);
</script>

<svelte:head>
  <title>Rider Shop for Me | KAZI</title>
</svelte:head>

<CameraOrFilePicker bind:open={pickerOpen} onSelectFile={handlePhoto} />

<div class="max-w-4xl mx-auto px-4 py-6 space-y-5 pb-24">
  <h1 class="text-xl font-black text-slate-900 dark:text-white flex items-center gap-2">
    <ShoppingBag class="w-5 h-5 text-emerald-500" />
    {isBn ? "রাইডার পার্সোনাল শপার (Shop for Me)" : "Rider Personal Shopper (Shop for Me)"}
  </h1>

  {#if loading}
    <div class="py-10 flex justify-center text-slate-400"><Loader2 class="w-5 h-5 animate-spin" /></div>
  {:else if jobs.length === 0}
    <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-10 text-center text-xs text-slate-500">
      {isBn ? "কোনো Shop for Me জব নেই।" : "No active Shop for Me jobs."}
    </div>
  {:else}
    <div class="space-y-3">
      {#each jobs as job (job.id)}
        <div class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-4 space-y-3 shadow-xs">
          <div class="flex items-start justify-between gap-3">
            <div>
              <p class="text-sm font-black text-slate-900 dark:text-white">#{job.request_number} · {job.store_name}</p>
              <p class="text-xs text-slate-600 dark:text-slate-300 mt-0.5">{job.item_description}</p>
              <p class="text-[11px] text-slate-400 mt-0.5">Budget: {formatMinorPrice(job.estimated_budget, job.currency)} · {job.delivery_address}</p>
            </div>
            <span class="px-2.5 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-[10px] font-black uppercase">
              {job.status}
            </span>
          </div>

          {#if job.status === "requested"}
            <button type="button" onclick={() => acceptJob(job.id)} class="h-9 px-4 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black cursor-pointer">
              {isBn ? "জব অ্যাক্সেপ্ট করুন" : "Accept Shopper Job"}
            </button>
          {:else if job.status === "shopper_assigned"}
            <div class="flex items-center gap-2">
              <input type="number" step="0.01" placeholder={isBn ? "আসল দাম" : "Exact price"} bind:value={priceInputs[job.id]} class="w-32 h-9 px-3 rounded-xl text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700" />
              <button type="button" onclick={() => triggerPhoto(job.id, "shelf")} class="h-9 px-4 rounded-xl bg-indigo-600 text-white text-xs font-black inline-flex items-center gap-1.5 cursor-pointer">
                <Camera class="w-3.5 h-3.5" />
                {isBn ? "সেলফের ছবি ও দাম পাঠান" : "Send Shelf Photo & Price"}
              </button>
            </div>
          {:else if job.status === "approved"}
            <button type="button" onclick={() => triggerPhoto(job.id, "receipt")} class="h-9 px-4 rounded-xl bg-emerald-600 text-white text-xs font-black inline-flex items-center gap-1.5 cursor-pointer">
              <CheckCircle2 class="w-3.5 h-3.5" />
              {isBn ? "রিসিট ছবি তুলে ডেলিভারি সম্পন্ন করুন" : "Snap Receipt & Complete Delivery"}
            </button>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
