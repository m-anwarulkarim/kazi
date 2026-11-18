<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { api } from "$lib/api";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    CookingPot,
    Clock,
    CheckCircle2,
    Flame,
    RefreshCw,
    Plus,
    Minus,
  } from "lucide-svelte";

  interface KDSOrder {
    order_id: string;
    order_number: string;
    status: string;
    elapsed_sec?: number;
    elapsed_seconds?: number;
    prep_time_min: number;
    created_at: string;
    items: Array<{
      name?: string;
      item_name?: string;
      quantity: number;
      notes?: string;
      special_instructions?: string;
    }>;
  }

  let loading = $state(true);
  let orders = $state<KDSOrder[]>([]);
  let timer: ReturnType<typeof setInterval> | null = null;

  let newOrders = $derived(
    orders.filter((o) =>
      ["placed", "confirmed"].includes((o.status || "").toLowerCase()),
    ),
  );
  let preparingOrders = $derived(
    orders.filter((o) => (o.status || "").toLowerCase() === "preparing"),
  );
  let readyOrders = $derived(
    orders.filter((o) => (o.status || "").toLowerCase() === "ready"),
  );

  function formatElapsed(ord: KDSOrder): string {
    const sec = ord.elapsed_sec ?? ord.elapsed_seconds ?? 0;
    const mins = Math.max(0, Math.floor(sec / 60));
    if (mins < 60) return `${mins} মি. আগে`;
    const hrs = Math.floor(mins / 60);
    return `${hrs} ঘ. ${mins % 60} মি. আগে`;
  }

  async function loadKDS() {
    try {
      const res = await api.get<KDSOrder[]>("/restaurants/my/kds/orders");
      if (res.success) {
        orders = Array.isArray(res.data) ? res.data : [];
      }
    } catch {
      // silent on poll
    } finally {
      loading = false;
    }
  }

  async function advanceStatus(orderId: string, nextStatus: string) {
    try {
      const res = await api.put(`/orders/${orderId}/status`, {
        status: nextStatus,
      });
      if (res.success) {
        toast.success(`স্ট্যাটাস আপডেট হয়েছে: ${nextStatus}`);
        await loadKDS();
      } else {
        toast.error(res.error || "আপডেট ব্যর্থ");
      }
    } catch {
      toast.error("সার্ভার ত্রুটি");
    }
  }

  async function adjustPrepTime(ord: KDSOrder, delta: number) {
    const next = Math.max(5, Math.min(120, (ord.prep_time_min || 20) + delta));
    try {
      const res = await api.put(
        `/restaurants/my/kds/orders/${ord.order_id}/prep-time`,
        { prep_time_min: next },
      );
      if (res.success) {
        ord.prep_time_min = next;
        toast.success(`প্রিপারেশন টাইম ${next} মিনিট সেট হয়েছে`);
      }
    } catch {
      toast.error("সময় আপডেট করা যায়নি");
    }
  }

  onMount(() => {
    loadKDS();
    timer = setInterval(loadKDS, 10000);
  });
  onDestroy(() => {
    if (timer) clearInterval(timer);
  });
</script>

<svelte:head>
  <title>কিচেন ডিসপ্লে বোর্ড (KDS) | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
  <div class="flex items-center justify-between flex-wrap gap-3">
    <div>
      <h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
        <CookingPot class="w-6 h-6 text-[#5B4DFF]" />
        <span>ডেডিকেটেড কিচেন ডিসপ্লে বোর্ড (Kanban KDS)</span>
      </h1>
      <p class="text-xs text-slate-500 mt-0.5">
        প্রতি ১০ সেকেন্ডে অটো-রিফ্রেশ · এক ক্লিকে প্রিপ টাইম ও কিচেন স্ট্যাটাস
        নিয়ন্ত্রণ
      </p>
    </div>
    <Button
      variant="outline"
      size="sm"
      onclick={loadKDS}
      class="rounded-xl text-xs font-bold cursor-pointer"
    >
      <RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ
    </Button>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
    {#each [{ title: "নতুন অর্ডার", color: "border-amber-300 bg-amber-50/40", list: newOrders, next: "preparing", btnLabel: "রান্না শুরু করুন" }, { title: "রান্না চলছে (Preparing)", color: "border-violet-300 bg-violet-50/40", list: preparingOrders, next: "ready", btnLabel: "পিকআপের জন্য প্রস্তুত" }, { title: "পিকআপের জন্য প্রস্তুত (Ready)", color: "border-emerald-300 bg-emerald-50/40", list: readyOrders, next: "picked_up", btnLabel: "রাইডারের কাছে হস্তান্তর" }] as col}
      <div class="rounded-3xl border {col.color} p-4 space-y-3 min-h-[420px]">
        <div
          class="flex items-center justify-between pb-2 border-b border-slate-200/70"
        >
          <h2 class="font-black text-sm text-slate-900">{col.title}</h2>
          <Badge
            class="bg-white text-slate-800 border border-slate-200 font-mono"
            >{col.list.length}</Badge
          >
        </div>

        {#if col.list.length === 0}
          <div class="py-12 text-center text-xs text-slate-400">
            কোনো অর্ডার নেই
          </div>
        {:else}
          {#each col.list as ord}
            <Card class="rounded-2xl border-slate-200 bg-white shadow-xs">
              <CardContent class="p-4 space-y-3">
                <div class="flex items-center justify-between">
                  <span class="font-mono font-black text-sm text-slate-900"
                    >#{ord.order_number}</span
                  >
                  <Badge class="bg-slate-100 text-slate-700 text-[10px]">
                    <Clock class="w-3 h-3 mr-1" />
                    {formatElapsed(ord)}
                  </Badge>
                </div>

                <div class="space-y-1 border-y border-slate-100 py-2">
                  {#each ord.items || [] as item}
                    <div class="text-xs flex items-center justify-between">
                      <span class="font-semibold text-slate-800"
                        >{item.quantity}× {item.name ||
                          item.item_name ||
                          "আইটেম"}</span
                      >
                    </div>
                    {#if item.notes || item.special_instructions}
                      <p class="text-[10px] text-amber-700 italic">
                        নোট: {item.notes || item.special_instructions}
                      </p>
                    {/if}
                  {/each}
                </div>

                <div class="flex items-center justify-between text-xs">
                  <span
                    class="text-slate-500 font-semibold flex items-center gap-1"
                    ><Flame class="w-3.5 h-3.5 text-amber-500" /> প্রিপ: {ord.prep_time_min ||
                      20} মি.</span
                  >
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      onclick={() => adjustPrepTime(ord, -5)}
                      class="w-6 h-6 rounded-lg bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer"
                      ><Minus class="w-3 h-3" /></button
                    >
                    <button
                      type="button"
                      onclick={() => adjustPrepTime(ord, 5)}
                      class="w-6 h-6 rounded-lg bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer"
                      ><Plus class="w-3 h-3" /></button
                    >
                  </div>
                </div>

                <Button
                  size="sm"
                  onclick={() => advanceStatus(ord.order_id, col.next)}
                  class="w-full rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
                >
                  <CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
                  {col.btnLabel}
                </Button>
              </CardContent>
            </Card>
          {/each}
        {/if}
      </div>
    {/each}
  </div>
</div>
