<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    ArrowLeft,
    CalendarClock,
    Trash2,
    Loader2,
    Repeat,
    Clock,
  } from "lucide-svelte";

  interface ScheduledOrder {
    id: string;
    restaurant_id: string;
    restaurant_name?: string;
    items: any[];
    schedule_time: string;
    recurrence: string;
    next_run_at: string;
    is_active: boolean;
    created_at: string;
  }

  let isBn = $derived(i18n.isBangla);
  let orders = $state<ScheduledOrder[]>([]);
  let loading = $state(true);
  let deleting = $state("");

  const recurrenceLabels = $derived<Record<string, string>>({
    once: isBn ? "একবার" : "Once",
    daily: isBn ? "প্রতিদিন" : "Daily",
    weekly: isBn ? "প্রতি সপ্তাহে" : "Weekly",
  });

  async function loadOrders() {
    loading = true;
    try {
      const res = await api.get<any>("/scheduled-orders");
      if (res.success && res.data) {
        const data = res.data as any;
        orders = data.scheduled_orders ?? data.items ?? data ?? [];
      }
    } catch {
      toast.error(
        isBn
          ? "সিডিউলড অর্ডার লোড করতে সমস্যা"
          : "Failed to load scheduled orders",
      );
    } finally {
      loading = false;
    }
  }

  async function deleteOrder(id: string) {
    deleting = id;
    try {
      const res = await api.delete(`/scheduled-orders/${id}`);
      if (res.success) {
        orders = orders.filter((o) => o.id !== id);
        toast.success(
          isBn ? "সিডিউলড অর্ডার মুছে ফেলা হয়েছে" : "Scheduled order deleted",
        );
      } else {
        toast.error(res.error || (isBn ? "মুছতে ব্যর্থ" : "Failed to delete"));
      }
    } catch {
      toast.error(
        isBn ? "সার্ভারে যোগাযোগে ত্রুটি" : "Server connection error",
      );
    } finally {
      deleting = "";
    }
  }

  function formatDate(iso: string): string {
    return new Date(iso).toLocaleDateString(isBn ? "bn-BD" : "en-US", {
      weekday: "short",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function formatTime(iso: string): string {
    return new Date(iso).toLocaleTimeString(isBn ? "bn-BD" : "en-US", {
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  onMount(() => {
    if (auth.isLoggedIn) loadOrders();
    else loading = false;
  });
</script>

<svelte:head>
  <title
    >{isBn
      ? "সিডিউলড অর্ডার | KAZI SuperApp"
      : "Scheduled Orders | KAZI SuperApp"}</title
  >
</svelte:head>

<div
  class="min-h-screen bg-slate-50 dark:bg-[#04110D] py-6 px-4 sm:px-6 lg:px-8"
>
  <div class="max-w-lg mx-auto space-y-6">
    <div class="flex items-center justify-between">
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
        <h1
          class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
        >
          <CalendarClock class="w-5 h-5 text-[#00EB79]" />
          {isBn ? "সিডিউলড অর্ডার" : "Scheduled Orders"}
        </h1>
      </div>
    </div>

    {#if loading}
      <div class="py-20 text-center">
        <Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
      </div>
    {:else if !auth.isLoggedIn}
      <Card class="rounded-2xl border-0 shadow-lg">
        <CardContent class="py-12 text-center">
          <CalendarClock class="w-12 h-12 mx-auto text-slate-300 mb-4" />
          <p class="text-slate-500">
            {isBn
              ? "সিডিউলড অর্ডার দেখতে লগইন করুন"
              : "Sign in to view scheduled orders"}
          </p>
        </CardContent>
      </Card>
    {:else if orders.length === 0}
      <Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
        <CardContent class="py-12 text-center">
          <CalendarClock class="w-12 h-12 mx-auto text-slate-300 mb-4" />
          <p class="text-slate-600 dark:text-slate-400 font-medium">
            {isBn ? "কোনো সিডিউলড অর্ডার নেই" : "No scheduled orders yet"}
          </p>
          <p class="text-sm text-slate-400 mt-1">
            {isBn
              ? "রেস্তোরাঁ পেজ থেকে সিডিউলড অর্ডার তৈরি করুন"
              : "Schedule recurring deliveries directly from any restaurant page"}
          </p>
        </CardContent>
      </Card>
    {:else}
      <div class="space-y-3">
        {#each orders as order}
          <Card
            class="rounded-2xl border-0 shadow-lg dark:bg-slate-900 overflow-hidden"
          >
            <CardContent class="p-4">
              <div class="flex items-start justify-between mb-3">
                <div>
                  <p class="font-bold text-slate-800 dark:text-white">
                    {order.restaurant_name ||
                      (isBn ? "রেস্তোরাঁ" : "Restaurant")}
                  </p>
                  <div class="flex items-center gap-2 mt-1">
                    <Badge
                      class="bg-blue-100 text-blue-700 text-xs flex items-center gap-1"
                    >
                      <Repeat class="w-3 h-3" />
                      {recurrenceLabels[order.recurrence] || order.recurrence}
                    </Badge>
                    {#if order.is_active}
                      <Badge class="bg-emerald-100 text-emerald-700 text-xs"
                        >{isBn ? "সক্রিয়" : "Active"}</Badge
                      >
                    {:else}
                      <Badge class="bg-slate-100 text-slate-600 text-xs"
                        >{isBn ? "নিষ্ক্রিয়" : "Inactive"}</Badge
                      >
                    {/if}
                  </div>
                </div>
                <button
                  onclick={() => deleteOrder(order.id)}
                  disabled={deleting === order.id}
                  class="p-2 rounded-lg text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition cursor-pointer"
                >
                  {#if deleting === order.id}
                    <Loader2 class="w-4 h-4 animate-spin" />
                  {:else}
                    <Trash2 class="w-4 h-4" />
                  {/if}
                </button>
              </div>

              <div class="text-xs text-slate-500 space-y-1">
                <div class="flex items-center gap-1.5">
                  <Clock class="w-3 h-3" />
                  <span
                    >{isBn ? "সময়:" : "Time:"}
                    {formatTime(order.schedule_time)}</span
                  >
                </div>
                {#if order.next_run_at}
                  <div class="flex items-center gap-1.5">
                    <CalendarClock class="w-3 h-3" />
                    <span
                      >{isBn ? "পরবর্তী:" : "Next Run:"}
                      {formatDate(order.next_run_at)}</span
                    >
                  </div>
                {/if}
              </div>

              {#if order.items && order.items.length > 0}
                <div
                  class="mt-3 pt-3 border-t border-slate-100 dark:border-slate-800"
                >
                  <p class="text-xs text-slate-400 mb-1">
                    {isBn
                      ? `${order.items.length}টি আইটেম`
                      : `${order.items.length} items`}
                  </p>
                  <div class="flex flex-wrap gap-1">
                    {#each order.items.slice(0, 3) as item}
                      <Badge
                        class="bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 text-xs"
                      >
                        {item.name ||
                          item.menu_item_name ||
                          (isBn ? "আইটেম" : "Item")} ×{item.quantity || 1}
                      </Badge>
                    {/each}
                    {#if order.items.length > 3}
                      <Badge class="bg-slate-100 text-slate-500 text-xs"
                        >+{order.items.length - 3}</Badge
                      >
                    {/if}
                  </div>
                </div>
              {/if}
            </CardContent>
          </Card>
        {/each}
      </div>
    {/if}
  </div>
</div>
