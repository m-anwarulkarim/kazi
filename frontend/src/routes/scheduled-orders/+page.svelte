<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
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
    Plus,
    Pause,
    Play,
    MapPin,
  } from "lucide-svelte";

  interface ScheduledOrder {
    id: string;
    restaurant_id: string;
    restaurant_name?: string;
    delivery_address?: string;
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
  let toggling = $state("");

  // Create form state
  let showCreate = $state(false);
  let creating = $state(false);
  let merchants = $state<{ id: string; business_name: string }[]>([]);
  let loadingMerchants = $state(false);
  let formMerchantId = $state("");
  let formItemName = $state("");
  let formItemQty = $state(1);
  let formAddress = $state("");
  let formTime = $state("09:00");
  let formRecurrence = $state("daily");

  async function openCreateForm() {
    showCreate = !showCreate;
    if (showCreate && merchants.length === 0) {
      loadingMerchants = true;
      try {
        const res = await api.get<any>("/merchants?limit=50");
        if (res.success && res.data) {
          const list = Array.isArray(res.data) ? res.data : (res.data.merchants ?? res.data.items ?? []);
          merchants = list.map((m: any) => ({ id: m.id, business_name: m.business_name || m.name || "Store" }));
          if (merchants.length > 0 && !formMerchantId) {
            formMerchantId = merchants[0].id;
          }
        }
      } catch {}
      loadingMerchants = false;
    }
  }

  async function createScheduledOrder() {
    if (!formMerchantId) {
      toast.error(isBn ? "একটি রেস্টুরেন্ট বা স্টোর সিলেক্ট করুন" : "Please select a restaurant or store");
      return;
    }
    if (!formAddress.trim()) {
      toast.error(isBn ? "ডেলিভারি ঠিকানা দিন" : "Please enter a delivery address");
      return;
    }
    creating = true;
    try {
      const items = formItemName.trim()
        ? [{ name: formItemName.trim(), quantity: Math.max(1, Number(formItemQty) || 1) }]
        : [];
      const res = await api.post("/scheduled-orders", {
        merchant_id: formMerchantId,
        delivery_address: formAddress.trim(),
        schedule_time: formTime,
        recurrence: formRecurrence,
        items,
      });
      if (res.success) {
        toast.success(isBn ? "শিডিউল্ড অর্ডার তৈরি হয়েছে!" : "Scheduled order created!");
        showCreate = false;
        formItemName = "";
        formItemQty = 1;
        await loadOrders();
      } else {
        toast.error(res.error || (isBn ? "তৈরি করা যায়নি" : "Failed to create scheduled order"));
      }
    } catch {
      toast.error(t('server_connection_error'));
    } finally {
      creating = false;
    }
  }

  async function toggleOrder(id: string) {
    toggling = id;
    try {
      const res = await api.put<any>(`/scheduled-orders/${id}/toggle`, {});
      if (res.success) {
        await loadOrders();
        toast.success(isBn ? "স্ট্যাটাস আপডেট হয়েছে" : "Schedule status updated");
      } else {
        toast.error(res.error || (isBn ? "আপডেট করা যায়নি" : "Failed to update"));
      }
    } catch {
      toast.error(t('server_connection_error'));
    } finally {
      toggling = "";
    }
  }

  const recurrenceLabels = $derived<Record<string, string>>({
    once: t('once'),
    daily: t('mads_daily_label'),
    weekly: t('weekly'),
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
        t('failed_to_load_scheduled_orders'),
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
          t('scheduled_order_deleted'),
        );
      } else {
        toast.error(res.error || (t('failed_to_delete')));
      }
    } catch {
      toast.error(
        t('server_connection_error'),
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

  function formatTime(raw: string): string {
    if (!raw) return "—";
    if (/^\d{1,2}:\d{2}$/.test(raw.trim())) {
      const [hStr, mStr] = raw.trim().split(":");
      const h = Number(hStr);
      const ampm = h >= 12 ? "PM" : "AM";
      const h12 = h % 12 || 12;
      return `${h12}:${mStr} ${ampm}`;
    }
    const d = new Date(raw);
    if (isNaN(d.getTime())) return raw;
    return d.toLocaleTimeString(isBn ? "bn-BD" : "en-US", {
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
    >{t('scheduled_orders_kazi_superapp')}</title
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
          {t('scheduled_orders')}
        </h1>
      </div>
      {#if auth.isLoggedIn}
        <Button
          size="sm"
          onclick={openCreateForm}
          class="rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-slate-950 font-bold text-xs gap-1.5 cursor-pointer"
        >
          <Plus class="w-4 h-4" />
          <span>{isBn ? "নতুন শিডিউল" : "New Schedule"}</span>
        </Button>
      {/if}
    </div>

    {#if showCreate && auth.isLoggedIn}
      <Card class="rounded-2xl border border-emerald-200 dark:border-emerald-500/20 shadow-lg dark:bg-slate-900">
        <CardContent class="p-5 space-y-3 text-xs">
          <h2 class="text-sm font-black text-slate-900 dark:text-white">
            {isBn ? "নতুন শিডিউল্ড অর্ডার তৈরি করুন" : "Create Scheduled Order"}
          </h2>

          <div>
            <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
              {isBn ? "রেস্টুরেন্ট / স্টোর" : "Restaurant / Store"}
            </label>
            <select
              bind:value={formMerchantId}
              disabled={loadingMerchants}
              class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
            >
              {#if loadingMerchants}
                <option value="">{isBn ? "লোড হচ্ছে..." : "Loading stores..."}</option>
              {:else if merchants.length === 0}
                <option value="">{isBn ? "কোনো স্টোর পাওয়া যায়নি" : "No stores available"}</option>
              {:else}
                {#each merchants as m}
                  <option value={m.id}>{m.business_name}</option>
                {/each}
              {/if}
            </select>
          </div>

          <div class="grid grid-cols-3 gap-2">
            <div class="col-span-2">
              <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
                {isBn ? "আইটেম / অর্ডার নোট" : "Item / Order Note"}
              </label>
              <input
                type="text"
                bind:value={formItemName}
                placeholder={isBn ? "যেমন: চিকেন বিরিয়ানি, দুধ ১ লিটার" : "e.g. Chicken Biryani, 1L Milk"}
                class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
            <div>
              <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
                {isBn ? "পরিমাণ" : "Qty"}
              </label>
              <input
                type="number"
                min="1"
                bind:value={formItemQty}
                class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
          </div>

          <div>
            <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
              {isBn ? "ডেলিভারি ঠিকানা" : "Delivery Address"}
            </label>
            <input
              type="text"
              bind:value={formAddress}
              placeholder={isBn ? "বাড়ি, রোড, এলাকা লিখুন" : "House, Road, Area"}
              class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
                {isBn ? "ডেলিভারি সময়" : "Delivery Time"}
              </label>
              <input
                type="time"
                bind:value={formTime}
                class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              />
            </div>
            <div>
              <label class="block font-bold text-slate-600 dark:text-slate-300 mb-1">
                {isBn ? "পুনরাবৃত্তি" : "Recurrence"}
              </label>
              <select
                bind:value={formRecurrence}
                class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
              >
                <option value="once">{t('once')}</option>
                <option value="daily">{t('mads_daily_label')}</option>
                <option value="weekly">{t('weekly')}</option>
              </select>
            </div>
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <Button variant="outline" size="sm" onclick={() => (showCreate = false)} class="rounded-xl text-xs cursor-pointer">
              {isBn ? "বাতিল" : "Cancel"}
            </Button>
            <Button
              size="sm"
              onclick={createScheduledOrder}
              disabled={creating}
              class="rounded-xl bg-[#00EB79] hover:bg-[#00d46d] text-slate-950 font-bold text-xs cursor-pointer"
            >
              {creating ? (isBn ? "সংরক্ষণ হচ্ছে..." : "Saving...") : (isBn ? "শিডিউল সেভ করুন" : "Save Schedule")}
            </Button>
          </div>
        </CardContent>
      </Card>
    {/if}

    {#if loading}
      <div class="py-20 text-center">
        <Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
      </div>
    {:else if !auth.isLoggedIn}
      <Card class="rounded-2xl border-0 shadow-lg">
        <CardContent class="py-12 text-center">
          <CalendarClock class="w-12 h-12 mx-auto text-slate-300 mb-4" />
          <p class="text-slate-500">
            {t('sign_in_to_view_scheduled_orders')}
          </p>
        </CardContent>
      </Card>
    {:else if orders.length === 0}
      <Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
        <CardContent class="py-12 text-center">
          <CalendarClock class="w-12 h-12 mx-auto text-slate-300 mb-4" />
          <p class="text-slate-600 dark:text-slate-400 font-medium">
            {t('no_scheduled_orders_yet')}
          </p>
          <p class="text-sm text-slate-400 mt-1">
            {t('schedule_recurring_deliveries_directly_from_any_re')}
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
                      (t('restaurant'))}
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
                        >{t('active')}</Badge
                      >
                    {:else}
                      <Badge class="bg-slate-100 text-slate-600 text-xs"
                        >{t('inactive')}</Badge
                      >
                    {/if}
                  </div>
                </div>
                <div class="flex items-center gap-1">
                  <button
                    onclick={() => toggleOrder(order.id)}
                    disabled={toggling === order.id}
                    title={order.is_active ? (isBn ? "পজ করুন" : "Pause") : (isBn ? "চালু করুন" : "Resume")}
                    class="p-2 rounded-lg text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800 transition cursor-pointer"
                  >
                    {#if toggling === order.id}
                      <Loader2 class="w-4 h-4 animate-spin" />
                    {:else if order.is_active}
                      <Pause class="w-4 h-4" />
                    {:else}
                      <Play class="w-4 h-4 text-emerald-500" />
                    {/if}
                  </button>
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
              </div>

              <div class="text-xs text-slate-500 space-y-1">
                {#if order.delivery_address}
                  <div class="flex items-center gap-1.5">
                    <MapPin class="w-3 h-3 shrink-0" />
                    <span class="truncate">{order.delivery_address}</span>
                  </div>
                {/if}
                <div class="flex items-center gap-1.5">
                  <Clock class="w-3 h-3" />
                  <span
                    >{t('time_171')}
                    {formatTime(order.schedule_time)}</span
                  >
                </div>
                {#if order.next_run_at}
                  <div class="flex items-center gap-1.5">
                    <CalendarClock class="w-3 h-3" />
                    <span
                      >{t('next_run')}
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
                          (t('item'))} ×{item.quantity || 1}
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
