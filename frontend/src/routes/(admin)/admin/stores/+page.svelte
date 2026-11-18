<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t, i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import {
    Card,
    CardHeader,
    CardTitle,
    CardContent,
  } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { toast } from "svelte-sonner";
  import {
    Store,
    MapPin,
    Star,
    Clock,
    Percent,
    RefreshCw,
  } from "lucide-svelte";

  interface StoreItem {
    id: string;
    business_name?: string;
    name?: string;
    business_type?: string;
    store_type?: string;
    description?: string;
    full_address?: string;
    address_line?: string;
    commission_rate?: number;
    prep_time_avg?: number;
    avg_prep_time?: number;
    rating_avg?: number;
    rating?: number;
    rating_count?: number;
    total_reviews?: number;
    is_active?: boolean;
    status: string;
    zone?: {
      name: string;
    };
  }

  let loading = $state(true);
  let stores = $state<StoreItem[]>([]);
  let togglingId = $state<string | null>(null);

  async function loadStores() {
    try {
      loading = true;
      const res = await api.get<StoreItem[]>("/admin/stores");
      if (res.success && Array.isArray(res.data)) {
        stores = res.data;
      }
    } catch (err) {
      toast.error("স্টোর তালিকা লোড করতে সমস্যা হয়েছে");
    } finally {
      loading = false;
    }
  }

  async function toggleStoreStatus(st: StoreItem) {
    const nextStatus = st.status === "active" ? "suspended" : "active";
    togglingId = st.id;
    try {
      const res = await api.put(`/restaurants/${st.id}/status`, {
        status: nextStatus,
      });
      if (res.success) {
        st.status = nextStatus;
        toast.success(
          `${st.business_name || st.name} এখন ${nextStatus === "active" ? "সক্রিয়" : "স্থগিত"}`,
        );
      } else {
        toast.error(res.error || "স্ট্যাটাস পরিবর্তন ব্যর্থ");
      }
    } catch {
      toast.error("সার্ভার ত্রুটি");
    } finally {
      togglingId = null;
    }
  }

  onMount(() => {
    loadStores();
  });
</script>

<svelte:head>
  <title>{t("admin_stores_title")} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
  <!-- Page Header -->
  <div
    class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80"
  >
    <div>
      <h1
        class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5"
      >
        <Store class="w-7 h-7 text-[#5B4DFF]" />
        <span>{t("admin_stores_title")}</span>
      </h1>
      <p class="text-sm text-slate-500 mt-1">
        {t("admin_stores_subtitle")}
      </p>
    </div>

    <Button
      variant="outline"
      class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2"
      onclick={loadStores}
      disabled={loading}
    >
      <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
      <span>{t("admin_stores_refresh")}</span>
    </Button>
  </div>

  <!-- Stores Table Card -->
  <Card
    class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden"
  >
    <div class="overflow-x-auto">
      <Table.Root>
        <Table.Header class="bg-slate-50/70 border-b border-slate-100">
          <Table.Row>
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_store_name")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_type")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_zone")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_commission")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_prep_time")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs"
              >{t("admin_col_rating")}</Table.Head
            >
            <Table.Head class="font-bold text-slate-700 text-xs text-right"
              >{t("admin_col_status")}</Table.Head
            >
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#if loading}
            <Table.Row>
              <Table.Cell
                colspan={7}
                class="text-center py-12 text-slate-400 text-xs"
              >
                <RefreshCw
                  class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]"
                />
                <span>{t("loading")}</span>
              </Table.Cell>
            </Table.Row>
          {:else if stores.length > 0}
            {#each stores as st}
              <Table.Row class="hover:bg-slate-50/50">
                <Table.Cell class="text-xs">
                  <div class="font-bold text-slate-900">
                    {st.business_name || st.name || "রেস্তোরাঁ"}
                  </div>
                  <div class="text-[10px] text-slate-400">
                    {st.full_address || st.address_line || "ঢাকা"}
                  </div>
                </Table.Cell>

                <Table.Cell class="text-xs">
                  <Badge
                    variant="outline"
                    class="text-[10px] font-semibold border-slate-200 text-slate-600 capitalize"
                  >
                    {st.business_type || st.store_type || "restaurant"}
                  </Badge>
                </Table.Cell>

                <Table.Cell class="text-xs text-slate-700 font-medium">
                  {st.zone?.name ||
                    (i18n.locale === "bn" ? "ঢাকা জোন" : "Dhaka Zone")}
                </Table.Cell>

                <Table.Cell class="text-xs font-extrabold text-[#5B4DFF]">
                  {formatNumber(st.commission_rate ?? 20)}%
                </Table.Cell>

                <Table.Cell class="text-xs text-slate-600">
                  {t("mins", {
                    count: formatNumber(
                      st.prep_time_avg ?? st.avg_prep_time ?? 25,
                    ),
                  })}
                </Table.Cell>

                <Table.Cell class="text-xs font-bold text-amber-600">
                  <span class="inline-flex items-center gap-1">
                    <Star class="w-3 h-3 fill-amber-500 text-amber-500" />
                    <span
                      >{formatNumber(st.rating_avg ?? st.rating ?? 0)} ({formatNumber(
                        st.rating_count ?? st.total_reviews ?? 0,
                      )})</span
                    >
                  </span>
                </Table.Cell>

                <Table.Cell class="text-right">
                  <div class="inline-flex items-center gap-2">
                    <Badge
                      class="{st.status === 'active'
                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                        : 'bg-rose-50 text-rose-700 border-rose-200'} text-[10px] font-semibold"
                    >
                      {st.status}
                    </Badge>
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={togglingId === st.id}
                      onclick={() => toggleStoreStatus(st)}
                      class="h-7 px-2.5 rounded-lg text-[10px] font-bold cursor-pointer"
                    >
                      {st.status === "active" ? "স্থগিত করুন" : "চালু করুন"}
                    </Button>
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          {:else}
            <Table.Row>
              <Table.Cell
                colspan={7}
                class="text-center py-12 text-slate-400 text-xs"
              >
                {t("no_restaurants_found")}
              </Table.Cell>
            </Table.Row>
          {/if}
        </Table.Body>
      </Table.Root>
    </div>
  </Card>
</div>
