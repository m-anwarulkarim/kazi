<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import type {
    ActiveTab,
    CategoryGovernanceOverview,
    CategoryItem,
    MerchantCategoryMode,
    StoreItem,
  } from "./_lib/types";
  import CategoriesHeader from "./_components/CategoriesHeader.svelte";
  import CategoriesTabSwitcher from "./_components/CategoriesTabSwitcher.svelte";
  import StoreCategoriesPanel from "./_components/StoreCategoriesPanel.svelte";
  import GlobalCategoriesPanel from "./_components/GlobalCategoriesPanel.svelte";
  import CategoryGovernancePanel from "./_components/CategoryGovernancePanel.svelte";

  let activeTab = $state<ActiveTab>("global");

  let storePanel = $state<ReturnType<typeof StoreCategoriesPanel> | null>(null);
  let globalPanel = $state<ReturnType<typeof GlobalCategoriesPanel> | null>(null);
  let globalTotalCount = $state(0);
  let policyMode = $state<MerchantCategoryMode>("full_access");

  let loading = $state(true);
  let categories = $state<CategoryItem[]>([]);
  let stores = $state<StoreItem[]>([]);

  async function loadAllData() {
    try {
      loading = true;
      const [catRes, storeRes, govRes] = await Promise.all([
        api.get<CategoryItem[]>("/admin/catalog/categories"),
        api.get<StoreItem[]>("/admin/stores"),
        api
          .get<CategoryGovernanceOverview>("/admin/catalog/category-governance")
          .catch(() => null),
      ]);

      if (catRes.success && catRes.data) {
        categories = catRes.data;
      }
      if (storeRes.success && storeRes.data) {
        stores = storeRes.data;
      }
      if (govRes?.success && govRes.data?.policy?.default_merchant_mode) {
        policyMode = govRes.data.policy.default_merchant_mode;
      }
    } catch {
      toast.error(t("p4_toast_f026df53"));
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadAllData();
  });
</script>

<svelte:head>
  <title>{t("admin_title_categories")} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
  <CategoriesHeader
    {activeTab}
    openCreateStoreModal={() => storePanel?.openCreate()}
    openCreateGlobalModal={() => globalPanel?.openCreate()}
    switchToGovernance={() => (activeTab = "governance")}
  />

  <CategoriesTabSwitcher
    bind:activeTab
    totalCount={categories.length}
    {globalTotalCount}
    {policyMode}
  />

  {#if activeTab === "store"}
    <StoreCategoriesPanel
      bind:this={storePanel}
      bind:categories
      {stores}
      {loading}
      onReload={loadAllData}
    />
  {:else if activeTab === "global"}
    <GlobalCategoriesPanel
      bind:this={globalPanel}
      bind:total={globalTotalCount}
    />
  {:else}
    <CategoryGovernancePanel
      bind:policyMode
      onRootsPushed={loadAllData}
    />
  {/if}
</div>
