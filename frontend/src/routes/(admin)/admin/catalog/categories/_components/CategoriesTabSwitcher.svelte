<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";
  import { Layers, Globe } from "lucide-svelte";

  let { activeTab = $bindable(), totalCount, globalTotalCount }: { activeTab: any; totalCount: any; globalTotalCount: any } = $props();
</script>

<!-- Clean 2-Tab Switcher -->
<div
  class="inline-flex flex-wrap items-center gap-1.5 p-1.5 rounded-2xl bg-slate-100/90 dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800"
  role="tablist"
  aria-label="ক্যাটাগরি ধরণ"
>
  <button
    type="button"
    role="tab"
    aria-selected={activeTab === "store"}
    onclick={() => (activeTab = "store")}
    class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
    'store'
      ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
  >
    <Layers class="w-4 h-4" />
    <span>স্টোর মেনু ক্যাটাগরি</span>
    <span
      class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
      'store'
        ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
        : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
    >
      {formatNumber(totalCount)}টি
    </span>
  </button>

  <button
    type="button"
    role="tab"
    aria-selected={activeTab === "global"}
    onclick={() => (activeTab = "global")}
    class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
    'global'
      ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-indigo-300 shadow-xs ring-1 ring-slate-200/80 dark:ring-slate-700'
      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
  >
    <Globe class="w-4 h-4" />
    <span>গ্লোবাল হোমপেজ ক্যাটাগরি</span>
    <span
      class="px-2 py-0.5 rounded-full text-[11px] font-extrabold {activeTab ===
      'global'
        ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-indigo-500/20 dark:text-indigo-300'
        : 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
    >
      {formatNumber(globalTotalCount)}টি
    </span>
  </button>
</div>
