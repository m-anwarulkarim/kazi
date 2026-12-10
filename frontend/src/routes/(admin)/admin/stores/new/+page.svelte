<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { Loader2 } from "lucide-svelte";
  import StoreForm from "../_components/StoreForm.svelte";
  import type {
    AdminStoreItem,
    GlobalCategoryOption,
    ZoneOption,
  } from "../_lib/types";
  import { extractArray, getErrorMessage } from "../_lib/helpers";

  let loading = $state(true);
  let saving = $state(false);
  let zones = $state<ZoneOption[]>([]);
  let globalCategories = $state<GlobalCategoryOption[]>([]);

  async function loadDependencies() {
    loading = true;
    try {
      const [zonesResult, globalCatsResult] = await Promise.allSettled([
        api.get<unknown>("/admin/zones"),
        api.get<unknown>("/admin/catalog/global-categories"),
      ]);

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
      toast.error(getErrorMessage(err, "Failed to load form options"));
    } finally {
      loading = false;
    }
  }

  async function handleCreate(
    payload: Record<string, unknown>,
    businessName: string,
  ) {
    saving = true;
    try {
      const res = await api.post<AdminStoreItem>("/admin/stores", payload);
      if (res.success) {
        toast.success(`"${businessName}" added successfully as a new store`);
        await goto("/admin/stores");
      } else {
        toast.error(res.error || "Could not create new store");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Error creating new store"));
    } finally {
      saving = false;
    }
  }

  onMount(() => {
    void loadDependencies();
  });
</script>

<svelte:head>
  <title>Add New Store | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
  <div class="flex items-center justify-center py-24 text-slate-400">
    <Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
  </div>
{:else}
  <StoreForm
    mode="create"
    {zones}
    {globalCategories}
    {saving}
    onSave={handleCreate}
  />
{/if}
