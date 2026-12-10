<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { ArrowLeft, Loader2, Store } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import StoreForm from "../../_components/StoreForm.svelte";
  import type {
    AdminStoreItem,
    GlobalCategoryOption,
    ZoneOption,
  } from "../../_lib/types";
  import { extractArray, getErrorMessage } from "../../_lib/helpers";

  const storeId = $derived(page.params.id ?? "");

  let loading = $state(true);
  let saving = $state(false);
  let store = $state<AdminStoreItem | null>(null);
  let zones = $state<ZoneOption[]>([]);
  let globalCategories = $state<GlobalCategoryOption[]>([]);

  async function loadStoreData() {
    loading = true;
    try {
      const [storesResult, zonesResult, globalCatsResult] =
        await Promise.allSettled([
          api.get<unknown>("/admin/stores"),
          api.get<unknown>("/admin/zones"),
          api.get<unknown>("/admin/catalog/global-categories"),
        ]);

      if (storesResult.status === "fulfilled" && storesResult.value.success) {
        const list = extractArray<AdminStoreItem>(storesResult.value.data, [
          "stores",
          "items",
          "results",
          "data",
        ]);
        store = list.find((s) => s.id === storeId) ?? null;
      } else {
        toast.error("Failed to load store details");
      }

      if (zonesResult.status === "fulfilled" && zonesResult.value.success) {
        zones = extractArray<ZoneOption>(zonesResult.value.data, [
          "zones",
          "items",
          "data",
        ]);
      }

      if (
        globalCatsResult.status === "fulfilled" &&
        globalCatsResult.value.success
      ) {
        globalCategories = extractArray<GlobalCategoryOption>(
          globalCatsResult.value.data,
          ["categories", "global_categories", "items", "data"],
        );
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Failed to load store"));
    } finally {
      loading = false;
    }
  }

  async function handleUpdate(
    payload: Record<string, unknown>,
    businessName: string,
  ) {
    if (!storeId) return;
    saving = true;
    try {
      const res = await api.put<AdminStoreItem>(
        `/admin/stores/${storeId}`,
        payload,
      );
      if (res.success) {
        toast.success(`"${businessName}" updated successfully`);
        await goto("/admin/stores");
      } else {
        toast.error(res.error || "Could not update store");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Error updating store"));
    } finally {
      saving = false;
    }
  }

  onMount(() => {
    void loadStoreData();
  });
</script>

<svelte:head>
  <title>Edit Store | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
  <div class="flex items-center justify-center py-24 text-slate-400">
    <Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
  </div>
{:else if !store}
  <div
    class="mx-auto max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center space-y-4 mt-8"
  >
    <div
      class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
    >
      <Store class="w-6 h-6" />
    </div>
    <div class="space-y-1">
      <h1 class="text-base font-black text-slate-900 dark:text-white">
        Store Not Found
      </h1>
      <p class="text-xs text-slate-500 dark:text-slate-400">
        The store you are trying to edit could not be found or may have been deleted.
      </p>
    </div>
    <a href="/admin/stores">
      <Button variant="outline" class="rounded-xl text-xs font-bold">
        <ArrowLeft class="w-3.5 h-3.5 mr-1.5" />
        Back to Stores
      </Button>
    </a>
  </div>
{:else}
  <StoreForm
    mode="edit"
    initialStore={store}
    {zones}
    {globalCategories}
    {saving}
    onSave={handleUpdate}
  />
{/if}
