<script lang="ts">
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Layers, Globe, ShieldCheck } from "lucide-svelte";
  import type { ActiveTab, MerchantCategoryMode } from "../_lib/types.js";

  let {
    activeTab = $bindable(),
    totalCount = 0,
    globalTotalCount = 0,
    policyMode = "full_access",
  }: {
    activeTab: ActiveTab;
    totalCount: number;
    globalTotalCount: number;
    policyMode?: MerchantCategoryMode;
  } = $props();

  const isBn = $derived(i18n.isBangla);

  const policyBadgeText = $derived.by(() => {
    if (policyMode === "subcategories_only") {
      return isBn ? "রুট অ্যাডমিন · সাব মার্চেন্ট" : "Root Admin · Sub Merchant";
    }
    if (policyMode === "read_only") {
      return isBn ? "লকড (শুধু অ্যাডমিন)" : "Locked (Admin Only)";
    }
    return isBn ? "ফুল পারমিশন" : "Full Access";
  });
</script>

<!-- Clean 3-Tab Switcher -->
<div
  class="inline-flex flex-wrap items-center gap-1.5 p-1.5 rounded-2xl bg-slate-100/90 dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800"
  role="tablist"
  aria-label={isBn ? "ক্যাটাগরি ধরণ" : "Category sections"}
>
  <button
    type="button"
    role="tab"
    aria-selected={activeTab === "store"}
    onclick={() => (activeTab = "store")}
    class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
    'store'
      ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
  >
    <Layers class="w-4 h-4" />
    <span>{isBn ? "স্টোর মেনু ক্যাটাগরি (ট্রি)" : "Store Menu Categories (Tree)"}</span>
    <span
      class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
      'store'
        ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
        : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
    >
      {formatNumber(totalCount)}{isBn ? "টি" : ""}
    </span>
  </button>

  <button
    type="button"
    role="tab"
    aria-selected={activeTab === "global"}
    onclick={() => (activeTab = "global")}
    class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
    'global'
      ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
  >
    <Globe class="w-4 h-4" />
    <span>{isBn ? "গ্লোবাল হোমপেজ ক্যাটাগরি" : "Global Homepage Categories"}</span>
    <span
      class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
      'global'
        ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
        : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
    >
      {formatNumber(globalTotalCount)}{isBn ? "টি" : ""}
    </span>
  </button>

  <button
    type="button"
    role="tab"
    aria-selected={activeTab === "governance"}
    onclick={() => (activeTab = "governance")}
    class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
    'governance'
      ? 'bg-white dark:bg-slate-800 text-emerald-700 dark:text-emerald-300 shadow-xs ring-1 ring-emerald-300/70 dark:ring-emerald-700'
      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
  >
    <ShieldCheck class="w-4 h-4" />
    <span>{isBn ? "মার্চেন্ট পারমিশন ও রুট গভর্ন্যান্স" : "Merchant Permissions & Root Governance"}</span>
    <span
      class="px-2 py-0.5 rounded-full text-[10px] font-extrabold {activeTab ===
      'governance'
        ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
        : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
    >
      {policyBadgeText}
    </span>
  </button>
</div>
