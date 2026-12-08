<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card } from "$lib/components/ui/card/index.js";
  import { CheckCircle2, XCircle, Store, Globe } from "lucide-svelte";

  let { globalStatusFilter = $bindable(), globalTotalCount, globalActiveCount, globalInactiveCount, globalLinkedStoresTotal }: {
    globalStatusFilter: string;
    globalTotalCount: number;
    globalActiveCount: number;
    globalInactiveCount: number;
    globalLinkedStoresTotal: number;
  } = $props();
</script>

<!-- Clickable KPI Cards (Global Tab) -->
<div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
  <button
    type="button"
    onclick={() => (globalStatusFilter = "ALL")}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-[#5B4DFF]/50 dark:hover:border-indigo-500/50 {globalStatusFilter ===
    'ALL'
      ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15 dark:border-indigo-500 dark:ring-indigo-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          Total Global Categories
        </p>
        <p
          class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
        >
          {formatNumber(globalTotalCount)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_pcs")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
      >
        <Globe class="w-5 h-5" />
      </div>
    </div>
  </button>

  <button
    type="button"
    onclick={() =>
      (globalStatusFilter =
        globalStatusFilter === "ACTIVE" ? "ALL" : "ACTIVE")}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-emerald-400/70 dark:hover:border-emerald-500/50 {globalStatusFilter ===
    'ACTIVE'
      ? 'border-emerald-500 ring-2 ring-emerald-500/15 dark:border-emerald-500 dark:ring-emerald-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          Active on Homepage
        </p>
        <p
          class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5"
        >
          {formatNumber(globalActiveCount)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_pcs")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
      >
        <CheckCircle2 class="w-5 h-5" />
      </div>
    </div>
  </button>

  <button
    type="button"
    onclick={() =>
      (globalStatusFilter =
        globalStatusFilter === "INACTIVE" ? "ALL" : "INACTIVE")}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-rose-400/70 dark:hover:border-rose-500/50 {globalStatusFilter ===
    'INACTIVE'
      ? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-500 dark:ring-rose-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          Inactive
        </p>
        <p
          class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-0.5"
        >
          {formatNumber(globalInactiveCount)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_pcs")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center"
      >
        <XCircle class="w-5 h-5" />
      </div>
    </div>
  </button>

  <Card
    class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 p-4"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          Linked Store Mappings
        </p>
        <p
          class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
        >
          {formatNumber(globalLinkedStoresTotal)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_stores")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-blue-50 dark:bg-blue-500/15 text-blue-600 dark:text-blue-400 flex items-center justify-center"
      >
        <Store class="w-5 h-5" />
      </div>
    </div>
  </Card>
</div>
