<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { t } from "$lib/i18n/index.svelte.js";
  import { Card } from "$lib/components/ui/card/index.js";
  import { toast } from "svelte-sonner";
  import type { AdminStoreItem, GlobalCategoryOption, StatusFilter, StoreStatus, ZoneFilterOption, ZoneOption } from "./_lib/types";
  import { extractArray, getErrorMessage } from "./_lib/helpers";
  import StoresHeader from "./_components/StoresHeader.svelte";
  import StoresKpiCards from "./_components/StoresKpiCards.svelte";
  import StoresToolbar from "./_components/StoresToolbar.svelte";
  import StoresTable from "./_components/StoresTable.svelte";
  import StoresPagination from "./_components/StoresPagination.svelte";
  import StoreFormModal from "./_components/StoreFormModal.svelte";
  import DeleteStoreModal from "./_components/DeleteStoreModal.svelte";
  import { country } from "$lib/stores/country.svelte";

  // Core Data State
  let loading = $state(true);
  let stores = $state<AdminStoreItem[]>([]);
  let zones = $state<ZoneOption[]>([]);
  let globalCategories = $state<GlobalCategoryOption[]>([]);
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

  // Create / Edit Modal State
  let modalOpen = $state(false);
  let modalMode = $state<"create" | "edit">("create");
  let editingStoreId = $state<string | null>(null);
  let savingStore = $state(false);

  let formBusinessName = $state("");
  let formBusinessType = $state("restaurant");
  /** every service this store offers; formBusinessType always stays the first/primary one */
  let formServiceIds = $state<string[]>(["restaurant"]);
  let formDrugLicenseNumber = $state("");
  let formPhone = $state("");
  let formEmail = $state("");
  let formFullAddress = $state("");
  let formLatitude = $state<number | null>(null);
  let formLongitude = $state<number | null>(null);
  let formDescription = $state("");
  let formZoneId = $state("");
  let formCommissionRate = $state<number>(15);
  let formPrepTimeAvg = $state<number>(25);
  let formStatus = $state<StoreStatus>("active");
  let formIsVerified = $state(false);
  let formIsFeatured = $state(false);
  let formIsBusy = $state(false);
  let formGlobalCategoryIds = $state<string[]>([]);

  // Delete Confirmation Modal State
  let deleteTarget = $state<AdminStoreItem | null>(null);
  let deletingStore = $state(false);

  // Helpers
  async function loadAllData() {
    loading = true;
    try {
      const [storesResult, zonesResult, globalCatsResult] =
        await Promise.allSettled([
          api.get<unknown>("/admin/stores"),
          api.get<unknown>("/admin/zones"),
          api.get<unknown>("/admin/catalog/global-categories"),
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

  // Modal Open / Close
  function openCreateModal() {
    modalMode = "create";
    editingStoreId = null;
    formBusinessName = "";
    formBusinessType = "restaurant";
    formServiceIds = ["restaurant"];
    formDrugLicenseNumber = "";
    formPhone = "";
    formEmail = "";
    formFullAddress = "";
    formLatitude = null;
    formLongitude = null;
    formDescription = "";
    formZoneId = zones[0]?.id ?? "";
    formCommissionRate = 15;
    formPrepTimeAvg = 25;
    formStatus = "active";
    formIsVerified = false;
    formIsFeatured = false;
    formIsBusy = false;
    formGlobalCategoryIds = [];
    modalOpen = true;
  }

  function openEditModal(st: AdminStoreItem) {
    modalMode = "edit";
    editingStoreId = st.id;
    formBusinessName = st.business_name || "";
    formBusinessType = st.business_type || "restaurant";
    formServiceIds = Array.isArray(st.service_ids) && st.service_ids.length > 0
      ? [...st.service_ids]
      : [formBusinessType];
    formDrugLicenseNumber = st.drug_license_number || "";
    formPhone = st.phone || "";
    formEmail = st.email || "";
    formFullAddress = st.full_address || "";
    formLatitude = typeof st.latitude === "number" ? st.latitude : null;
    formLongitude = typeof st.longitude === "number" ? st.longitude : null;
    formDescription = st.description || "";

    // Resolve zone_id from store or match by name
    let resolvedZoneId = st.zone_id || st.zone?.id || "";
    if (!resolvedZoneId && (st.zone?.name || st.zone_name)) {
      const target = (st.zone?.name || st.zone_name || "").trim().toLowerCase();
      const matched = zones.find((z) => z.name.trim().toLowerCase() === target);
      if (matched) resolvedZoneId = matched.id;
    }
    formZoneId = resolvedZoneId;

    formCommissionRate = Number(st.commission_rate ?? 15);
    formPrepTimeAvg = Number(st.prep_time_avg ?? 25);
    formStatus = (st.status || "active") as StoreStatus;
    formIsVerified = Boolean(st.is_verified);
    formIsFeatured = Boolean(st.is_featured);
    formIsBusy = Boolean(st.is_busy);
    formGlobalCategoryIds = Array.isArray(st.global_category_ids)
      ? [...st.global_category_ids]
      : [];
    modalOpen = true;
  }

  function closeFormModal() {
    if (savingStore) return;
    modalOpen = false;
  }

  function toggleGlobalCategory(catId: string) {
    if (formGlobalCategoryIds.includes(catId)) {
      formGlobalCategoryIds = formGlobalCategoryIds.filter((id) => id !== catId);
    } else {
      formGlobalCategoryIds = [...formGlobalCategoryIds, catId];
    }
  }

  /** Toggles a service in the multi-select; the first remaining one becomes the primary
   * business_type so there is always exactly one, matching merchants.business_type's NOT NULL. */
  function toggleServiceId(slug: string) {
    if (formServiceIds.includes(slug)) {
      if (formServiceIds.length <= 1) return; // keep at least one service selected
      formServiceIds = formServiceIds.filter((s) => s !== slug);
    } else {
      formServiceIds = [...formServiceIds, slug];
    }
    formBusinessType = formServiceIds[0];
  }

  async function handleSaveStore(event: SubmitEvent) {
    event.preventDefault();

    const trimmedName = formBusinessName.trim();
    if (!trimmedName) {
      toast.error(t('p4_toast_03745256'));
      return;
    }

    const commission = Number(formCommissionRate);
    if (!Number.isFinite(commission) || commission < 0 || commission > 100) {
      toast.error(t('p4_toast_85d03a29'));
      return;
    }

    const prepTime = Math.round(Number(formPrepTimeAvg));
    if (!Number.isFinite(prepTime) || prepTime < 1 || prepTime > 360) {
      toast.error(t('p4_toast_c6f10f5a'));
      return;
    }

    const payload: Record<string, unknown> = {
      business_name: trimmedName,
      business_type: formBusinessType,
      phone: formPhone.trim(),
      email: formEmail.trim(),
      full_address: formFullAddress.trim(),
      description: formDescription.trim(),
      commission_rate: commission,
      prep_time_avg: prepTime,
      status: formStatus,
      is_verified: formIsVerified,
      is_featured: formIsFeatured,
      is_busy: formIsBusy,
      global_category_ids: formGlobalCategoryIds,
      service_ids: formServiceIds,
      drug_license_number: formDrugLicenseNumber.trim(),
    };

    if (formLatitude != null && formLongitude != null) {
      payload.latitude = formLatitude;
      payload.longitude = formLongitude;
    }

    if (formZoneId) {
      payload.zone_id = formZoneId;
    } else if (modalMode === "edit") {
      payload.zone_id = null;
    }

    savingStore = true;
    try {
      if (modalMode === "create") {
        const res = await api.post<AdminStoreItem>("/admin/stores", payload);
        if (res.success) {
          toast.success(`"${trimmedName}" added successfully as a new store`);
          modalOpen = false;
          await loadStoresOnly();
        } else {
          toast.error(res.error || "Could not create new store");
        }
      } else if (editingStoreId) {
        const res = await api.put<AdminStoreItem>(
          `/admin/stores/${editingStoreId}`,
          payload,
        );
        if (res.success) {
          toast.success(`"${trimmedName}" updated successfully`);
          modalOpen = false;
          await loadStoresOnly();
        } else {
          toast.error(res.error || "Could not update store");
        }
      }
    } catch (err) {
      toast.error(
        getErrorMessage(
          err,
          modalMode === "create"
            ? "Error creating new store"
            : "Error updating store",
        ),
      );
    } finally {
      savingStore = false;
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

  // Global Escape handler for modals
  function handleWindowKeydown(event: KeyboardEvent) {
    if (event.key !== "Escape") return;
    if (deleteTarget && !deletingStore) {
      deleteTarget = null;
    } else if (modalOpen && !savingStore) {
      modalOpen = false;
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
  <StoresHeader {loading} {loadAllData} {openCreateModal} />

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
      {openCreateModal}
      {openEditModal}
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

<!-- Create / Edit Store Modal -->
<StoreFormModal
  {zones}
  {globalCategories}
  {modalOpen}
  {modalMode}
  {savingStore}
  bind:formBusinessName
  bind:formBusinessType
  bind:formPhone
  bind:formEmail
  bind:formFullAddress
  bind:formLatitude
  bind:formLongitude
  bind:formDescription
  bind:formZoneId
  bind:formCommissionRate
  bind:formPrepTimeAvg
  bind:formStatus
  bind:formIsVerified
  bind:formIsFeatured
  bind:formIsBusy
  bind:formGlobalCategoryIds
  bind:formServiceIds
  bind:formDrugLicenseNumber
  {closeFormModal}
  {toggleGlobalCategory}
  {toggleServiceId}
  {handleSaveStore}
/>

<!-- Delete Confirmation Modal -->
<DeleteStoreModal
  {deleteTarget}
  {deletingStore}
  {closeDeleteModal}
  {confirmDeleteStore}
/>
