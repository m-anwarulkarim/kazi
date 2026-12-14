<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Package, Plus, Store } from "lucide-svelte";
  import type { CategoryItem, StoreItem } from "../_lib/types";
  import StoreCategoriesPanel from "../_components/StoreCategoriesPanel.svelte";

  let loading = $state(true);
  let categories = $state<CategoryItem[]>([]);
  let stores = $state<StoreItem[]>([]);

  async function loadStoreData() {
    try {
      loading = true;
      const [catRes, storeRes] = await Promise.all([
        api.get<CategoryItem[]>("/admin/catalog/categories"),
        api.get<StoreItem[]>("/admin/stores"),
      ]);
      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
      }
    } catch {
      toast.error(t("p4_toast_f026df53"));
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void loadStoreData();
  });
</script>

<svelte:head>
  <title>Store Categories &amp; Overrides | KAZI SuperApp Admin</title>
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
          <Store class="w-5 h-5" />
        </div>
        <span>Store Overrides &amp; Custom</span>
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1 font-medium">
        Per-store menu category trees, custom store sections, sort order, and admin locks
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

      <a href="/admin/catalog/categories/create">
        <Button
          type="button"
          class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-95 transition-all"
        >
          <Plus class="w-4 h-4" />
          <span>{t("ui_new_store_category")}</span>
        </Button>
      </a>
    </div>
  </div>

  <StoreCategoriesPanel
    bind:categories
    {stores}
    {loading}
    onReload={loadStoreData}
  />
</div>
