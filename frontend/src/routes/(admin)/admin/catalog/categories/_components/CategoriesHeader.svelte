<script lang="ts">
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Layers, Plus, Package, ShieldCheck } from "lucide-svelte";
  import type { ActiveTab } from "../_lib/types.js";

  let {
    activeTab,
    openCreateStoreModal,
    openCreateGlobalModal,
    switchToGovernance,
  }: {
    activeTab: ActiveTab;
    openCreateStoreModal: () => void;
    openCreateGlobalModal: () => void;
    switchToGovernance: () => void;
  } = $props();

  const isBn = $derived(i18n.isBangla);
</script>

<!-- Page Header -->
<div
  class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
>
  <div>
    <h1
      class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
    >
      <div
        class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30 shrink-0"
      >
        <Layers class="w-5 h-5" />
      </div>
      <span>{t("admin_cat_title")}</span>
    </h1>
    <p
      class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1 font-medium"
    >
      {isBn
        ? "স্টোর মেনু ক্যাটাগরি ট্রি, গ্লোবাল হোমপেজ ক্যাটাগরি এবং মার্চেন্ট পারমিশন গভর্ন্যান্স"
        : "Store menu category trees, global storefront taxonomy, and merchant permission governance"}
    </p>
  </div>

  <div class="flex flex-wrap items-center gap-2.5">
    {#if activeTab !== "governance"}
      <Button
        type="button"
        variant="outline"
        onclick={switchToGovernance}
        class="rounded-xl border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 hover:bg-emerald-100/70 dark:hover:bg-emerald-500/20 text-emerald-700 dark:text-emerald-300 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
      >
        <ShieldCheck class="w-4 h-4" />
        <span>{isBn ? "পারমিশন ও রুট কন্ট্রোল" : "Permission Rules"}</span>
      </Button>
    {/if}

    <a href="/admin/catalog/products">
      <Button
        variant="outline"
        class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
      >
        <Package class="w-4 h-4 text-slate-500 dark:text-slate-400" />
        <span>{t("admin_cat_products_btn")}</span>
      </Button>
    </a>

    {#if activeTab === "store"}
      <Button
        type="button"
        onclick={openCreateStoreModal}
        class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
      >
        <Plus class="w-4 h-4" />
        <span>{isBn ? "নতুন স্টোর ক্যাটাগরি" : "New Store Category"}</span>
      </Button>
    {:else if activeTab === "global"}
      <Button
        type="button"
        onclick={openCreateGlobalModal}
        class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
      >
        <Plus class="w-4 h-4" />
        <span>{isBn ? "নতুন গ্লোবাল ক্যাটাগরি" : "New Global Category"}</span>
      </Button>
    {/if}
  </div>
</div>
