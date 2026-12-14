<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Globe2, ShieldCheck, Store } from "lucide-svelte";
  import type { CategoryGovernanceOverview, MerchantCategoryMode } from "../_lib/types";
  import CategoryGovernancePanel from "../_components/CategoryGovernancePanel.svelte";

  let policyMode = $state<MerchantCategoryMode>("full_access");

  async function loadGovernanceMeta() {
    try {
      const govRes = await api
        .get<CategoryGovernanceOverview>("/admin/catalog/category-governance")
        .catch(() => null);
      if (govRes?.success && govRes.data?.policy?.default_merchant_mode) {
        policyMode = govRes.data.policy.default_merchant_mode;
      }
    } catch {
      // handled inside panel
    }
  }

  onMount(() => {
    void loadGovernanceMeta();
  });
</script>

<svelte:head>
  <title>Category Permissions &amp; Governance | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
    <div>
      <h1
        class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center text-white shadow-sm shadow-emerald-500/30 shrink-0"
        >
          <ShieldCheck class="w-5 h-5" />
        </div>
        <span>Permissions &amp; Governance</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1 font-medium">
        Control whether merchants can create root categories or only sub-categories under Admin roots
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2.5">
      <a href="/admin/catalog/categories">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
        >
          <Globe2 class="w-4 h-4 text-slate-500 dark:text-slate-400" />
          <span>Master Categories</span>
        </Button>
      </a>

      <a href="/admin/catalog/categories/store">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
        >
          <Store class="w-4 h-4 text-slate-500 dark:text-slate-400" />
          <span>Store Categories</span>
        </Button>
      </a>
    </div>
  </div>

  <CategoryGovernancePanel
    bind:policyMode
    onRootsPushed={loadGovernanceMeta}
  />
</div>
