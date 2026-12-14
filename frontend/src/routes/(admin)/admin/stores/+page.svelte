<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { rankPrefixFirst } from "$lib/utils/search-rank";
  import { t } from "$lib/i18n/index.svelte.js";
  import { Card } from "$lib/components/ui/card/index.js";
  import { toast } from "svelte-sonner";
  import type { AdminStoreItem, StatusFilter, StoreStatus, ZoneFilterOption, ZoneOption } from "./_lib/types";
  import { extractArray, getErrorMessage } from "./_lib/helpers";
  import StoresHeader from "./_components/StoresHeader.svelte";
  import StoresKpiCards from "./_components/StoresKpiCards.svelte";
  import StoresToolbar from "./_components/StoresToolbar.svelte";
  import StoresTable from "./_components/StoresTable.svelte";
  import StoresPagination from "./_components/StoresPagination.svelte";
  import DeleteStoreModal from "./_components/DeleteStoreModal.svelte";

  // Core Data State
  let loading = $state(true);
  let stores = $state<AdminStoreItem[]>([]);
  let zones = $state<ZoneOption[]>([]);
  let brokenLogos = $state<Record<string, boolean>>({});

  // Action State
  let togglingId = $state<string | null>(null);

  // Filters & Pagination
  let searchQuery = $state("");
  let selectedType = $state<string>("ALL");
  let selectedZone = $state<string>("ALL");
  let selectedStatus = $state<StatusFilter>("ALL");
  let featuredOnly = $state(false);
  let currentPage = $state(1);
  let pageSize = $state(12);

  // Delete Confirmation Modal State
  let deleteTarget = $state<AdminStoreItem | null>(null);
  let deletingStore = $state(false);

  // Helpers
  async function loadAllData() {
    loading = true;
    try {
      const [storesResult, zonesResult] = await Promise.allSettled([
        api.get<unknown>("/admin/stores"),
        api.get<unknown>("/admin/zones"),
      ]);

      if (storesResult.status === "fulfilled") {
        const res = storesResult.value;
        if (res.success) {
          stores = extractArray<AdminStoreItem>(res.data, [
            "stores",
            "items",
            "results",
            "data",
          ]);
        } else {
          toast.error(res.error || "Failed to load store list");
        }
      } else {
        toast.error(
          getErrorMessage(
            storesResult.reason,
            "Failed to load store list",
          ),
        );
      }

      if (zonesResult.status === "fulfilled" && zonesResult.value.success) {
        zones = extractArray<ZoneOption>(zonesResult.value.data, [
          "zones",
          "items",
          "data",
        ]);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Failed to load data"));
    } finally {
      loading = false;
    }
  }

  async function loadStoresOnly() {
    try {
      const res = await api.get<unknown>("/admin/stores");
      if (res.success) {
        stores = extractArray<AdminStoreItem>(res.data, [
          "stores",
          "items",
          "results",
          "data",
        ]);
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Failed to refresh store list"));
    }
  }

  // Dynamic Zone Filter Options (Zones API + distinct store zone names)
  let zoneFilterOptions = $derived.by((): ZoneFilterOption[] => {
    const map = new Map<string, ZoneFilterOption>();
    const seenNames = new Set<string>();

    for (const z of zones) {
      if (!z.name) continue;
      const normName = z.name.trim().toLowerCase();
      seenNames.add(normName);
      map.set(`id:${z.id}`, {
        value: `id:${z.id}`,
        label: z.city_name ? `${z.name} (${z.city_name})` : z.name,
        id: z.id,
        name: z.name.trim(),
      });
    }

    for (const st of stores) {
      const zName = (st.zone?.name || st.zone_name || "").trim();
      if (!zName) continue;
      const normName = zName.toLowerCase();
      if (seenNames.has(normName)) continue;
      seenNames.add(normName);
      const zId = st.zone?.id || st.zone_id;
      const key = zId ? `id:${zId}` : `name:${normName}`;
      map.set(key, {
        value: key,
        label: zName,
        id: zId,
        name: zName,
      });
    }

    return Array.from(map.values()).sort((a, b) =>
      a.label.localeCompare(b.label, "bn"),
    );
  });

  // KPI Metrics
  let totalCount = $derived(stores.length);
  let activeCount = $derived(
    stores.filter((s) => s.status === "active").length,
  );
  let featuredCount = $derived(stores.filter((s) => s.is_featured).length);
  let verifiedCount = $derived(stores.filter((s) => s.is_verified).length);
  let pendingCount = $derived(
    stores.filter((s) => s.status === "pending").length,
  );
  let suspendedCount = $derived(
    stores.filter((s) => s.status === "suspended").length,
  );
  let attentionCount = $derived(pendingCount + suspendedCount);

  let hasActiveFilters = $derived(
    searchQuery.trim().length > 0 ||
      selectedType !== "ALL" ||
      selectedZone !== "ALL" ||
      selectedStatus !== "ALL" ||
      featuredOnly,
  );

  // Filtered Stores
  let filteredStores = $derived.by(() => {
    let list = stores;

    if (featuredOnly) {
      list = list.filter((s) => s.is_featured);
    }

    if (selectedStatus === "PENDING_SUSPENDED") {
      list = list.filter(
        (s) => s.status === "pending" || s.status === "suspended",
      );
    } else if (selectedStatus !== "ALL") {
      list = list.filter((s) => s.status === selectedStatus);
    }

    if (selectedType !== "ALL") {
      list = list.filter(
        (s) => (s.business_type || "").toLowerCase() === selectedType,
      );
    }

    if (selectedZone !== "ALL") {
      const opt = zoneFilterOptions.find((z) => z.value === selectedZone);
      if (opt) {
        const targetName = opt.name.toLowerCase();
        list = list.filter((s) => {
          if (opt.id && (s.zone_id === opt.id || s.zone?.id === opt.id)) {
            return true;
          }
          const storeZoneName = (s.zone?.name || s.zone_name || "")
            .trim()
            .toLowerCase();
          return storeZoneName === targetName;
        });
      }
    }

    const q = searchQuery.trim().toLowerCase();
    if (q) {
      list = list.filter((s) => {
        const haystack = [
          s.business_name,
          s.slug,
          s.full_address,
          s.phone,
          s.email,
          s.zone?.name,
          s.zone_name,
          s.city_name,
          s.business_type,
        ]
          .filter(Boolean)
          .join(" ")
          .toLowerCase();
        return haystack.includes(q);
      });
      list = rankPrefixFirst(list, q, (s) => [
        s.business_name,
        s.slug,
        s.city_name,
        s.zone?.name,
        s.zone_name,
        s.phone,
      ]);
    }

    return list;
  });

  // Reset to page 1 automatically whenever ANY filter changes
  $effect(() => {
    void searchQuery;
    void selectedType;
    void selectedZone;
    void selectedStatus;
    void featuredOnly;
    void pageSize;
    currentPage = 1;
  });

  // Pagination
  let totalPages = $derived(
    Math.max(1, Math.ceil(filteredStores.length / pageSize)),
  );
  let safePage = $derived(Math.min(currentPage, totalPages));
  let paginatedStores = $derived.by(() => {
    const start = (safePage - 1) * pageSize;
    return filteredStores.slice(start, start + pageSize);
  });
  let rangeStart = $derived(
    filteredStores.length === 0 ? 0 : (safePage - 1) * pageSize + 1,
  );
  let rangeEnd = $derived(
    Math.min(safePage * pageSize, filteredStores.length),
  );

  let visiblePageNumbers = $derived.by(() => {
    const pages: number[] = [];
    const maxButtons = 5;
    let start = Math.max(1, safePage - Math.floor(maxButtons / 2));
    const end = Math.min(totalPages, start + maxButtons - 1);
    start = Math.max(1, end - maxButtons + 1);
    for (let p = start; p <= end; p++) {
      pages.push(p);
    }
    return pages;
  });

  function resetAllFilters() {
    searchQuery = "";
    selectedType = "ALL";
    selectedZone = "ALL";
    selectedStatus = "ALL";
    featuredOnly = false;
  }

  // KPI Card Click Handlers
  function handleKpiAll() {
    selectedStatus = "ALL";
    featuredOnly = false;
  }

  function handleKpiActive() {
    featuredOnly = false;
    selectedStatus = selectedStatus === "active" ? "ALL" : "active";
  }

  function handleKpiFeatured() {
    featuredOnly = !featuredOnly;
  }

  function handleKpiAttention() {
    featuredOnly = false;
    selectedStatus =
      selectedStatus === "PENDING_SUSPENDED" ? "ALL" : "PENDING_SUSPENDED";
  }

  // Quick Status Toggle (PUT /admin/stores/{id}/status)
  async function toggleStoreStatus(st: AdminStoreItem) {
    const nextStatus: StoreStatus =
      st.status === "active" ? "suspended" : "active";
    togglingId = st.id;
    try {
      const res = await api.put(`/admin/stores/${st.id}/status`, {
        status: nextStatus,
      });
      if (res.success) {
        st.status = nextStatus;
        toast.success(
          `"${st.business_name}" is now ${nextStatus === "active" ? "active" : "suspended"}`,
        );
      } else {
        toast.error(res.error || "Failed to update status");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Could not update status"));
    } finally {
      togglingId = null;
    }
  }

  // Delete Confirmation Modal
  function openDeleteModal(st: AdminStoreItem) {
    deleteTarget = st;
  }

  function closeDeleteModal() {
    if (deletingStore) return;
    deleteTarget = null;
  }

  async function confirmDeleteStore() {
    if (!deleteTarget) return;
    const target = deleteTarget;
    deletingStore = true;
    try {
      const res = await api.delete(`/admin/stores/${target.id}`);
      if (res.success) {
        toast.success(`"${target.business_name}" closed/deleted successfully`);
        deleteTarget = null;
        await loadStoresOnly();
      } else {
        toast.error(res.error || "Could not delete store");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "Error deleting store"));
    } finally {
      deletingStore = false;
    }
  }

  // Global Escape handler for delete modal
  function handleWindowKeydown(event: KeyboardEvent) {
    if (event.key !== "Escape") return;
    if (deleteTarget && !deletingStore) {
      deleteTarget = null;
    }
  }

  onMount(() => {
    loadAllData();
  });
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
  <title>{t("admin_stores_title")} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-12">
  <StoresHeader {loading} {loadAllData} />

  <StoresKpiCards
    {selectedStatus}
    {featuredOnly}
    {totalCount}
    {activeCount}
    {featuredCount}
    {verifiedCount}
    {pendingCount}
    {suspendedCount}
    {attentionCount}
    {handleKpiAll}
    {handleKpiActive}
    {handleKpiFeatured}
    {handleKpiAttention}
  />

  <StoresToolbar
    bind:searchQuery
    bind:selectedType
    bind:selectedZone
    bind:selectedStatus
    bind:featuredOnly
    {stores}
    {zoneFilterOptions}
    {hasActiveFilters}
    {filteredStores}
    {resetAllFilters}
  />

  <!-- Stores Table Card -->
  <Card
    class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 overflow-hidden"
  >
    <StoresTable
      {loading}
      bind:brokenLogos
      {togglingId}
      {hasActiveFilters}
      {paginatedStores}
      {resetAllFilters}
      {toggleStoreStatus}
      {openDeleteModal}
    />

    <StoresPagination
      {loading}
      bind:currentPage
      bind:pageSize
      {filteredStores}
      {totalPages}
      {safePage}
      {rangeStart}
      {rangeEnd}
      {visiblePageNumbers}
    />
  </Card>
</div>

<!-- Delete Confirmation Modal -->
<DeleteStoreModal
  {deleteTarget}
  {deletingStore}
  {closeDeleteModal}
  {confirmDeleteStore}
/>
