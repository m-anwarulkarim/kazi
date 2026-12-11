<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { Loader2 } from "lucide-svelte";
  import StoreForm from "../_components/StoreForm.svelte";
  import type {
    AdminStoreItem,
    CountryOption,
    GlobalCategoryOption,
    ZoneOption,
  } from "../_lib/types";
  import { extractArray, getErrorMessage } from "../_lib/helpers";

  let loading = $state(true);
  let saving = $state(false);
  let zones = $state<ZoneOption[]>([]);
  let globalCategories = $state<GlobalCategoryOption[]>([]);
  let services = $state<Array<{ value: string; label: string; vertical?: string }>>([]);
  let countries = $state<CountryOption[]>([]);

  async function loadDependencies() {
    loading = true;
    try {
      const [zonesResult, globalCatsResult, treeResult, countriesResult] = await Promise.allSettled([
        api.get<unknown>("/admin/zones"),
        api.get<unknown>("/admin/catalog/global-categories"),
        api.get<unknown>("/admin/verticals-tree"),
        api.get<unknown>("/admin/countries"),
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

      if (treeResult.status === "fulfilled" && treeResult.value.success && treeResult.value.data) {
        const raw = treeResult.value.data as Record<string, unknown>;
        const verticals = Array.isArray(raw)
          ? raw
          : Array.isArray(raw?.verticals)
            ? raw.verticals
            : [];
        const list: Array<{ value: string; label: string; vertical?: string }> = [];
        const seen = new Set<string>();
        for (const v of verticals as Array<Record<string, unknown>>) {
          const svcs = Array.isArray(v?.services) ? v.services : [];
          for (const s of svcs as Array<Record<string, unknown>>) {
            const slug = typeof s?.slug === "string" ? s.slug.trim() : "";
            const isActive = s?.is_active !== false;
            if (slug && isActive && !seen.has(slug)) {
              seen.add(slug);
              list.push({
                value: slug,
                label: (typeof s?.name === "string" && s.name.trim()) || slug,
                vertical: typeof v?.name === "string" ? v.name : undefined,
              });
            }
          }
        }
        services = list;
      }

      if (countriesResult.status === "fulfilled" && countriesResult.value.success) {
        const rawCountries = extractArray<Record<string, unknown>>(
          countriesResult.value.data,
          ["countries", "items", "data"],
        );
        countries = rawCountries
          .filter((c) => c.is_active !== false)
          .map((c) => {
            const cfg =
              c.config && typeof c.config === "object"
                ? (c.config as Record<string, unknown>)
                : {};
            return {
              id: String(c.id ?? ""),
              code: String(c.code ?? ""),
              name: String(c.name ?? c.code ?? ""),
              currency_symbol:
                typeof c.currency_symbol === "string" ? c.currency_symbol : undefined,
              currency_code:
                typeof c.currency_code === "string"
                  ? c.currency_code
                  : typeof c.currency === "string"
                    ? c.currency
                    : undefined,
              distance_unit: typeof c.distance_unit === "string" ? c.distance_unit : undefined,
              minor_units_per_major:
                typeof cfg.minor_units_per_major === "number" ? cfg.minor_units_per_major : 100,
            };
          })
          .filter((c) => c.id);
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
    {services}
    {countries}
    {saving}
    onSave={handleCreate}
  />
{/if}
