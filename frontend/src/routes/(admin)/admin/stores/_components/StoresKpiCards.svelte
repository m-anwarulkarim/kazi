<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";
  import { Store, CheckCircle2, Sparkles, AlertTriangle, BadgeCheck } from "lucide-svelte";

  let { selectedStatus, featuredOnly, totalCount, activeCount, featuredCount, verifiedCount, pendingCount, suspendedCount, attentionCount, handleKpiAll, handleKpiActive, handleKpiFeatured, handleKpiAttention }: { selectedStatus: any; featuredOnly: any; totalCount: any; activeCount: any; featuredCount: any; verifiedCount: any; pendingCount: any; suspendedCount: any; attentionCount: any; handleKpiAll: any; handleKpiActive: any; handleKpiFeatured: any; handleKpiAttention: any } = $props();
</script>

<!-- 4 Clickable KPI Summary Cards -->
<div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
  <!-- 1. Total Stores -->
  <button
    type="button"
    onclick={handleKpiAll}
    class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
      'ALL' && !featuredOnly
      ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 dark:border-violet-500'
      : 'border-slate-200/90 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
  >
    <div class="flex items-start justify-between gap-2">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          Total Stores
        </p>
        <p class="text-2xl font-black text-slate-900 dark:text-white mt-1">
          {formatNumber(totalCount)}
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
          View all stores
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
      >
        <Store class="w-5 h-5" />
      </div>
    </div>
  </button>

  <!-- 2. Active Stores -->
  <button
    type="button"
    onclick={handleKpiActive}
    class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
      'active' && !featuredOnly
      ? 'border-emerald-500 ring-2 ring-emerald-500/20'
      : 'border-slate-200/90 dark:border-slate-800 hover:border-emerald-300 dark:hover:border-emerald-700'}"
  >
    <div class="flex items-start justify-between gap-2">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          Active Stores
        </p>
        <p
          class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-1"
        >
          {formatNumber(activeCount)}
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
          Accepting orders
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
      >
        <CheckCircle2 class="w-5 h-5" />
      </div>
    </div>
  </button>

  <!-- 3. Featured / Verified Stores -->
  <button
    type="button"
    onclick={handleKpiFeatured}
    class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {featuredOnly
      ? 'border-amber-500 ring-2 ring-amber-500/20'
      : 'border-slate-200/90 dark:border-slate-800 hover:border-amber-300 dark:hover:border-amber-700'}"
  >
    <div class="flex items-start justify-between gap-2">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          Featured / Verified
        </p>
        <p
          class="text-2xl font-black text-amber-600 dark:text-amber-400 mt-1"
        >
          {formatNumber(featuredCount)}
        </p>
        <p
          class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 flex items-center gap-1"
        >
          <BadgeCheck class="w-3.5 h-3.5 text-sky-500 shrink-0" />
          <span>Verified: {formatNumber(verifiedCount)}</span>
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0"
      >
        <Sparkles class="w-5 h-5" />
      </div>
    </div>
  </button>

  <!-- 4. Suspended / Pending Stores -->
  <button
    type="button"
    onclick={handleKpiAttention}
    class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
      'PENDING_SUSPENDED' ||
    selectedStatus === 'suspended' ||
    selectedStatus === 'pending'
      ? 'border-rose-500 ring-2 ring-rose-500/20'
      : 'border-slate-200/90 dark:border-slate-800 hover:border-rose-300 dark:hover:border-rose-700'}"
  >
    <div class="flex items-start justify-between gap-2">
      <div>
        <p
          class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
        >
          Suspended / Pending
        </p>
        <p class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-1">
          {formatNumber(attentionCount)}
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
          Pending {formatNumber(pendingCount)} · Suspended {formatNumber(
            suspendedCount,
          )}
        </p>
      </div>
      <div
        class="w-10 h-10 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
      >
        <AlertTriangle class="w-5 h-5" />
      </div>
    </div>
  </button>
</div>
