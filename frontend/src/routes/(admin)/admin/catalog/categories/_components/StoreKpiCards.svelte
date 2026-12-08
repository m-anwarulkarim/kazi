<script lang="ts">
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Layers, CheckCircle2, XCircle, FolderOpen } from "lucide-svelte";

  let { selectedStatus = $bindable(), emptyFilter = $bindable(), totalCount, activeCount, inactiveCount, emptyCount }: {
    selectedStatus: string;
    emptyFilter: boolean;
    totalCount: number;
    activeCount: number;
    inactiveCount: number;
    emptyCount: number;
  } = $props();
</script>

<!-- 1. Clickable KPI Summary Cards -->
<div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
  <!-- Total Categories -->
  <button
    type="button"
    onclick={() => {
      selectedStatus = "ALL";
      emptyFilter = false;
    }}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-[#5B4DFF]/50 dark:hover:border-indigo-500/50 {selectedStatus ===
      'ALL' && !emptyFilter
      ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15 dark:border-indigo-500 dark:ring-indigo-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          {t("admin_cat_total")}
        </p>
        <p
          class="text-2xl font-black text-slate-900 dark:text-slate-100 mt-0.5"
        >
          {formatNumber(totalCount)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_pcs")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
      >
        <Layers class="w-5 h-5" />
      </div>
    </div>
  </button>

  <!-- Active Categories -->
  <button
    type="button"
    onclick={() => {
      selectedStatus = selectedStatus === "ACTIVE" ? "ALL" : "ACTIVE";
      emptyFilter = false;
    }}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-emerald-400/70 dark:hover:border-emerald-500/50 {selectedStatus ===
      'ACTIVE' && !emptyFilter
      ? 'border-emerald-500 ring-2 ring-emerald-500/15 dark:border-emerald-500 dark:ring-emerald-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          {t("admin_cat_active")}
        </p>
        <p
          class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5"
        >
          {formatNumber(activeCount)}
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

  <!-- Inactive Categories -->
  <button
    type="button"
    onclick={() => {
      selectedStatus = selectedStatus === "INACTIVE" ? "ALL" : "INACTIVE";
      emptyFilter = false;
    }}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-rose-400/70 dark:hover:border-rose-500/50 {selectedStatus ===
      'INACTIVE' && !emptyFilter
      ? 'border-rose-500 ring-2 ring-rose-500/15 dark:border-rose-500 dark:ring-rose-500/20'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          {t("admin_cat_inactive")}
        </p>
        <p
          class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-0.5"
        >
          {formatNumber(inactiveCount)}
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

  <!-- Empty Categories (Clickable Filter Card) -->
  <button
    type="button"
    onclick={() => {
      emptyFilter = !emptyFilter;
    }}
    class="text-left w-full rounded-2xl border shadow-2xs bg-white dark:bg-slate-900 p-4 transition-all cursor-pointer hover:border-amber-400/70 dark:hover:border-amber-500/50 {emptyFilter
      ? 'border-amber-500 ring-2 ring-amber-500/20 dark:border-amber-500 dark:ring-amber-500/25'
      : 'border-slate-200/90 dark:border-slate-800'}"
  >
    <div class="flex items-center justify-between">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500"
        >
          Empty Categories
        </p>
        <p
          class="text-2xl font-black text-amber-600 dark:text-amber-400 mt-0.5"
        >
          {formatNumber(emptyCount)}
          <span
            class="text-xs font-medium text-slate-500 dark:text-slate-400"
            >{t("admin_unit_pcs")}</span
          >
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center"
      >
        <FolderOpen class="w-5 h-5" />
      </div>
    </div>
  </button>
</div>
