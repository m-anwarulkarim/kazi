<script lang="ts">
  import { t } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Globe2, Package, Plus } from "lucide-svelte";
  import GlobalCategoriesPanel from "./_components/GlobalCategoriesPanel.svelte";

  let globalTotalCount = $state(0);
</script>

<svelte:head>
  <title>Master Categories (Global) | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
    <div>
      <h1
        class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
      >
        <div
          class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30 shrink-0"
        >
          <Globe2 class="w-5 h-5" />
        </div>
        <span>Master Categories (Global)</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1 font-medium">
        Platform-wide taxonomy and vertical categories auto-synced across matching stores
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2.5">
      <a href="/admin/catalog/products">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 shadow-2xs cursor-pointer"
        >
          <Package class="w-4 h-4 text-slate-500 dark:text-slate-400" />
          <span>{t("admin_cat_products_btn")}</span>
        </Button>
      </a>

      <a href="/admin/catalog/categories/global/new">
        <Button
          type="button"
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
        >
          <Plus class="w-4 h-4" />
          <span>Create Master Category</span>
        </Button>
      </a>
    </div>
  </div>

  <GlobalCategoriesPanel bind:total={globalTotalCount} />
</div>
