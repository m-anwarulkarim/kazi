<script lang="ts">
  import { onMount } from "svelte";
  import { api, ApiError } from "$lib/api";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Table from "$lib/components/ui/table/index.js";
  import { toast } from "svelte-sonner";
  import {
    Store,
    MapPin,
    Star,
    Clock,
    RefreshCw,
    Plus,
    Search,
    X,
    FileText,
    CheckCircle2,
    Sparkles,
    AlertTriangle,
    BadgeCheck,
    Phone,
    Mail,
    Layers,
    Package,
    ShoppingBag,
    Pencil,
    ExternalLink,
    Trash2,
    ChevronLeft,
    ChevronRight,
    Check,
    Tag,
    Power,
    RotateCcw,
    Flame,
  } from "lucide-svelte";

  type StoreStatus = "pending" | "active" | "suspended" | "closed";
  type StatusFilter = "ALL" | StoreStatus | "PENDING_SUSPENDED";

  interface AdminStoreItem {
    id: string;
    business_name: string;
    slug?: string;
    business_type: string;
    description?: string;
    phone?: string;
    email?: string;
    full_address?: string;
    zone_id?: string;
    zone?: { id: string; name: string };
    zone_name?: string;
    city_name?: string;
    commission_rate: number;
    prep_time_avg: number;
    rating_avg: number;
    rating_count: number;
    is_verified: boolean;
    is_featured: boolean;
    is_busy: boolean;
    status: StoreStatus;
    category_count: number;
    product_count: number;
    order_count: number;
    global_category_ids?: string[];
    logo_url?: string;
    cover_image_url?: string;
  }

  interface ZoneOption {
    id: string;
    name: string;
    city_name?: string;
  }

  interface GlobalCategoryOption {
    id: string;
    name: string;
    name_bn?: string;
    slug?: string;
  }

  interface BusinessTypeMeta {
    value: string;
    label: string;
    badgeClass: string;
    avatarClass: string;
  }

  const BUSINESS_TYPES: BusinessTypeMeta[] = [
    {
      value: "restaurant",
      label: "রেস্তোরাঁ",
      badgeClass:
        "bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30",
      avatarClass:
        "bg-orange-50 text-orange-600 dark:bg-orange-500/15 dark:text-orange-300",
    },
    {
      value: "grocery",
      label: "গ্রোসারি",
      badgeClass:
        "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30",
      avatarClass:
        "bg-emerald-50 text-emerald-600 dark:bg-emerald-500/15 dark:text-emerald-300",
    },
    {
      value: "pharmacy",
      label: "ফার্মেসি",
      badgeClass:
        "bg-cyan-50 text-cyan-700 border-cyan-200 dark:bg-cyan-500/15 dark:text-cyan-300 dark:border-cyan-500/30",
      avatarClass:
        "bg-cyan-50 text-cyan-600 dark:bg-cyan-500/15 dark:text-cyan-300",
    },
    {
      value: "fashion",
      label: "ফ্যাশন",
      badgeClass:
        "bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30",
      avatarClass:
        "bg-pink-50 text-pink-600 dark:bg-pink-500/15 dark:text-pink-300",
    },
    {
      value: "electronics",
      label: "ইলেকট্রনিক্স",
      badgeClass:
        "bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30",
      avatarClass:
        "bg-blue-50 text-blue-600 dark:bg-blue-500/15 dark:text-blue-300",
    },
    {
      value: "retail",
      label: "রিটেইল শপ",
      badgeClass:
        "bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/30",
      avatarClass:
        "bg-indigo-50 text-indigo-600 dark:bg-indigo-500/15 dark:text-indigo-300",
    },
    {
      value: "cloud_kitchen",
      label: "ক্লাউড কিচেন",
      badgeClass:
        "bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30",
      avatarClass:
        "bg-amber-50 text-amber-600 dark:bg-amber-500/15 dark:text-amber-300",
    },
    {
      value: "dark_store",
      label: "ডার্ক স্টোর",
      badgeClass:
        "bg-purple-50 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30",
      avatarClass:
        "bg-purple-50 text-purple-600 dark:bg-purple-500/15 dark:text-purple-300",
    },
  ];

  const BUSINESS_TYPE_MAP = new Map<string, BusinessTypeMeta>(
    BUSINESS_TYPES.map((item) => [item.value, item]),
  );

  const STATUS_META: Record<
    StoreStatus,
    { label: string; badgeClass: string; dotClass: string }
  > = {
    active: {
      label: "সক্রিয়",
      badgeClass:
        "bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30",
      dotClass: "bg-emerald-500",
    },
    pending: {
      label: "পেন্ডিং",
      badgeClass:
        "bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30",
      dotClass: "bg-amber-500",
    },
    suspended: {
      label: "স্থগিত",
      badgeClass:
        "bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30",
      dotClass: "bg-rose-500",
    },
    closed: {
      label: "বন্ধ",
      badgeClass:
        "bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
      dotClass: "bg-slate-400",
    },
  };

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
  let formPhone = $state("");
  let formEmail = $state("");
  let formFullAddress = $state("");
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
  function extractArray<T>(raw: unknown, fallbackKeys: string[]): T[] {
    if (Array.isArray(raw)) return raw as T[];
    if (raw && typeof raw === "object") {
      const record = raw as Record<string, unknown>;
      for (const key of fallbackKeys) {
        if (Array.isArray(record[key])) {
          return record[key] as T[];
        }
      }
    }
    return [];
  }

  function getErrorMessage(err: unknown, fallback: string): string {
    if (err instanceof ApiError && err.message) return err.message;
    if (err instanceof Error && err.message) return err.message;
    return fallback;
  }

  function getBusinessTypeMeta(type?: string): BusinessTypeMeta {
    const key = (type || "restaurant").toLowerCase();
    return (
      BUSINESS_TYPE_MAP.get(key) ?? {
        value: key,
        label: type || "অন্যান্য",
        badgeClass:
          "bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
        avatarClass:
          "bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300",
      }
    );
  }

  function getStatusMeta(status?: string) {
    const key = (status || "pending") as StoreStatus;
    return STATUS_META[key] ?? STATUS_META.pending;
  }

  function getStoreZoneLabel(st: AdminStoreItem): string {
    return st.zone?.name || st.zone_name || st.city_name || "নির্ধারিত নয়";
  }

  function formatRating(val?: number): string {
    const num = Number(val ?? 0);
    if (!Number.isFinite(num)) return formatNumber("0.0");
    return formatNumber(num.toFixed(1));
  }

  // Data Loading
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
          toast.error(res.error || "স্টোর তালিকা লোড করতে সমস্যা হয়েছে");
        }
      } else {
        toast.error(
          getErrorMessage(
            storesResult.reason,
            "স্টোর তালিকা লোড করতে সমস্যা হয়েছে",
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
      toast.error(getErrorMessage(err, "তথ্য লোড করতে সমস্যা হয়েছে"));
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
      toast.error(getErrorMessage(err, "স্টোর তালিকা রিফ্রেশ ব্যর্থ হয়েছে"));
    }
  }

  // Dynamic Zone Filter Options (Zones API + distinct store zone names)
  interface ZoneFilterOption {
    value: string;
    label: string;
    id?: string;
    name: string;
  }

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
          `"${st.business_name}" এখন ${nextStatus === "active" ? "সক্রিয়" : "স্থগিত"} করা হয়েছে`,
        );
      } else {
        toast.error(res.error || "স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "স্ট্যাটাস পরিবর্তন করা যায়নি"));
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
    formPhone = "";
    formEmail = "";
    formFullAddress = "";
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
    formPhone = st.phone || "";
    formEmail = st.email || "";
    formFullAddress = st.full_address || "";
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

  async function handleSaveStore(event: SubmitEvent) {
    event.preventDefault();

    const trimmedName = formBusinessName.trim();
    if (!trimmedName) {
      toast.error("স্টোরের নাম আবশ্যক");
      return;
    }

    const commission = Number(formCommissionRate);
    if (!Number.isFinite(commission) || commission < 0 || commission > 100) {
      toast.error("কমিশন হার ০% থেকে ১০০% এর মধ্যে হতে হবে");
      return;
    }

    const prepTime = Math.round(Number(formPrepTimeAvg));
    if (!Number.isFinite(prepTime) || prepTime < 1 || prepTime > 360) {
      toast.error("প্রস্তুতির সময় ১ থেকে ৩৬০ মিনিটের মধ্যে দিন");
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
    };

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
          toast.success(`"${trimmedName}" সফলভাবে নতুন স্টোর হিসেবে যুক্ত হয়েছে`);
          modalOpen = false;
          await loadStoresOnly();
        } else {
          toast.error(res.error || "নতুন স্টোর তৈরি করা যায়নি");
        }
      } else if (editingStoreId) {
        const res = await api.put<AdminStoreItem>(
          `/admin/stores/${editingStoreId}`,
          payload,
        );
        if (res.success) {
          toast.success(`"${trimmedName}" এর তথ্য সফলভাবে আপডেট হয়েছে`);
          modalOpen = false;
          await loadStoresOnly();
        } else {
          toast.error(res.error || "স্টোর আপডেট করা যায়নি");
        }
      }
    } catch (err) {
      toast.error(
        getErrorMessage(
          err,
          modalMode === "create"
            ? "নতুন স্টোর তৈরি করতে ত্রুটি হয়েছে"
            : "স্টোর আপডেট করতে ত্রুটি হয়েছে",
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
        toast.success(`"${target.business_name}" সফলভাবে বন্ধ/ডিলিট করা হয়েছে`);
        deleteTarget = null;
        await loadStoresOnly();
      } else {
        toast.error(res.error || "স্টোর ডিলিট করা যায়নি");
      }
    } catch (err) {
      toast.error(getErrorMessage(err, "স্টোর ডিলিট করার সময় ত্রুটি হয়েছে"));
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
  <!-- Page Header -->
  <div
    class="flex flex-col md:flex-row md:items-center md:justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
  >
    <div class="flex items-start gap-3">
      <div
        class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30 shrink-0"
      >
        <Store class="w-5 h-5" />
      </div>
      <div>
        <h1
          class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-white tracking-tight"
        >
          {t("admin_stores_title")}
        </h1>
        <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-0.5">
          {t("admin_stores_subtitle")}
        </p>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2.5">
      <a href="/admin/merchant-applications">
        <Button
          variant="outline"
          class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 cursor-pointer"
        >
          <FileText class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
          <span>আবেদনপত্র</span>
        </Button>
      </a>

      <Button
        variant="outline"
        class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 cursor-pointer"
        onclick={loadAllData}
        disabled={loading}
      >
        <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
        <span>রিফ্রেশ</span>
      </Button>

      <Button
        onclick={openCreateModal}
        class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-[0.98] transition-all"
      >
        <Plus class="w-4 h-4" />
        <span>+ নতুন স্টোর যোগ করুন</span>
      </Button>
    </div>
  </div>

  <!-- 4 Clickable KPI Summary Cards -->
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4">
    <!-- 1. Total Stores -->
    <button
      type="button"
      onclick={handleKpiAll}
      class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
        'ALL' && !featuredOnly
        ? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/20 dark:border-violet-500'
        : 'border-slate-200/90 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
    >
      <div class="flex items-start justify-between gap-2">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            মোট স্টোর
          </p>
          <p class="text-2xl font-black text-slate-900 dark:text-white mt-1">
            {formatNumber(totalCount)}
          </p>
          <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
            সব স্টোর দেখুন
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-violet-50 dark:bg-violet-500/15 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
        >
          <Store class="w-5 h-5" />
        </div>
      </div>
    </button>

    <!-- 2. Active Stores -->
    <button
      type="button"
      onclick={handleKpiActive}
      class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
        'active' && !featuredOnly
        ? 'border-emerald-500 ring-2 ring-emerald-500/20'
        : 'border-slate-200/90 dark:border-slate-800 hover:border-emerald-300 dark:hover:border-emerald-700'}"
    >
      <div class="flex items-start justify-between gap-2">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            সক্রিয় স্টোর
          </p>
          <p
            class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-1"
          >
            {formatNumber(activeCount)}
          </p>
          <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
            অর্ডার গ্রহণে চালু
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
        >
          <CheckCircle2 class="w-5 h-5" />
        </div>
      </div>
    </button>

    <!-- 3. Featured / Verified Stores -->
    <button
      type="button"
      onclick={handleKpiFeatured}
      class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {featuredOnly
        ? 'border-amber-500 ring-2 ring-amber-500/20'
        : 'border-slate-200/90 dark:border-slate-800 hover:border-amber-300 dark:hover:border-amber-700'}"
    >
      <div class="flex items-start justify-between gap-2">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            ফিচার্ড / ভেরিফায়েড
          </p>
          <p
            class="text-2xl font-black text-amber-600 dark:text-amber-400 mt-1"
          >
            {formatNumber(featuredCount)}
          </p>
          <p
            class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 flex items-center gap-1"
          >
            <BadgeCheck class="w-3.5 h-3.5 text-sky-500 shrink-0" />
            <span>ভেরিফায়েড: {formatNumber(verifiedCount)}</span>
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0"
        >
          <Sparkles class="w-5 h-5" />
        </div>
      </div>
    </button>

    <!-- 4. Suspended / Pending Stores -->
    <button
      type="button"
      onclick={handleKpiAttention}
      class="text-left rounded-2xl border p-4 transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs hover:shadow-sm {selectedStatus ===
        'PENDING_SUSPENDED' ||
      selectedStatus === 'suspended' ||
      selectedStatus === 'pending'
        ? 'border-rose-500 ring-2 ring-rose-500/20'
        : 'border-slate-200/90 dark:border-slate-800 hover:border-rose-300 dark:hover:border-rose-700'}"
    >
      <div class="flex items-start justify-between gap-2">
        <div>
          <p
            class="text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400"
          >
            স্থগিত / পেন্ডিং
          </p>
          <p class="text-2xl font-black text-rose-600 dark:text-rose-400 mt-1">
            {formatNumber(attentionCount)}
          </p>
          <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
            পেন্ডিং {formatNumber(pendingCount)} · স্থগিত {formatNumber(
              suspendedCount,
            )}
          </p>
        </div>
        <div
          class="w-10 h-10 rounded-xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
        >
          <AlertTriangle class="w-5 h-5" />
        </div>
      </div>
    </button>
  </div>

  <!-- Search & Filter Toolbar -->
  <Card
    class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
  >
    <CardContent class="p-3.5 sm:p-4 space-y-3">
      <div class="grid grid-cols-1 md:grid-cols-12 gap-3">
        <!-- Search Input -->
        <div class="relative md:col-span-5">
          <Search
            class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
          />
          <Input
            bind:value={searchQuery}
            placeholder="স্টোরের নাম, ঠিকানা, ফোন, ইমেইল বা জোন খুঁজুন..."
            class="pl-10 pr-9 h-10 bg-slate-50 dark:bg-slate-950 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 placeholder:text-slate-400 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
          />
          {#if searchQuery}
            <button
              type="button"
              onclick={() => (searchQuery = "")}
              aria-label="খোঁজা মুছুন"
              class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-md text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}
        </div>

        <!-- Business Type Filter -->
        <div class="md:col-span-2">
          <select
            bind:value={selectedType}
            aria-label="ব্যবসার ধরন ফিল্টার"
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="ALL">সব ধরন</option>
            {#each BUSINESS_TYPES as bt}
              <option value={bt.value}>{bt.label}</option>
            {/each}
          </select>
        </div>

        <!-- Zone Filter -->
        <div class="md:col-span-2">
          <select
            bind:value={selectedZone}
            aria-label="জোন ফিল্টার"
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="ALL">সব জোন</option>
            {#each zoneFilterOptions as z}
              <option value={z.value}>{z.label}</option>
            {/each}
          </select>
        </div>

        <!-- Status Filter -->
        <div class="md:col-span-3 flex items-center gap-2">
          <select
            bind:value={selectedStatus}
            aria-label="স্ট্যাটাস ফিল্টার"
            class="flex-1 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="ALL">সব স্ট্যাটাস</option>
            <option value="active">সক্রিয় (active)</option>
            <option value="pending">পেন্ডিং (pending)</option>
            <option value="suspended">স্থগিত (suspended)</option>
            <option value="closed">বন্ধ (closed)</option>
            <option value="PENDING_SUSPENDED">স্থগিত ও পেন্ডিং</option>
          </select>

          {#if hasActiveFilters}
            <Button
              variant="outline"
              size="sm"
              onclick={resetAllFilters}
              title="সব ফিল্টার রিসেট করুন"
              class="h-10 px-3 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-bold shrink-0 cursor-pointer"
            >
              <RotateCcw class="w-3.5 h-3.5" />
            </Button>
          {/if}
        </div>
      </div>

      <!-- Active Filter Chips Summary -->
      {#if hasActiveFilters}
        <div
          class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-[11px]"
        >
          <span class="text-slate-500 dark:text-slate-400 font-semibold">
            ফলাফল: {formatNumber(filteredStores.length)}টি স্টোর
          </span>
          {#if featuredOnly}
            <button
              type="button"
              onclick={() => (featuredOnly = false)}
              class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 font-semibold cursor-pointer"
            >
              <Sparkles class="w-3 h-3" />
              <span>শুধুমাত্র ফিচার্ড</span>
              <X class="w-3 h-3 ml-0.5" />
            </button>
          {/if}
          <button
            type="button"
            onclick={resetAllFilters}
            class="ml-auto text-[#5B4DFF] dark:text-violet-400 hover:underline font-bold cursor-pointer"
          >
            সব ফিল্টার মুছুন
          </button>
        </div>
      {/if}
    </CardContent>
  </Card>

  <!-- Stores Table Card -->
  <Card
    class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 overflow-hidden"
  >
    <div class="overflow-x-auto">
      <Table.Root>
        <Table.Header
          class="bg-slate-50/90 dark:bg-slate-950/70 border-b border-slate-200/80 dark:border-slate-800"
        >
          <Table.Row class="hover:bg-transparent">
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[260px]"
            >
              স্টোর ও ঠিকানা
            </Table.Head>
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[140px]"
            >
              ধরন ও জোন
            </Table.Head>
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[175px]"
            >
              ক্যাটালগ ও অর্ডার
            </Table.Head>
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[115px]"
            >
              কমিশন ও প্রস্তুতি
            </Table.Head>
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 min-w-[95px]"
            >
              রেটিং
            </Table.Head>
            <Table.Head
              class="font-bold text-slate-700 dark:text-slate-300 text-xs py-3.5 text-right min-w-[230px]"
            >
              স্ট্যাটাস ও অ্যাকশন
            </Table.Head>
          </Table.Row>
        </Table.Header>

        <Table.Body class="divide-y divide-slate-100 dark:divide-slate-800/80">
          {#if loading}
            <Table.Row>
              <Table.Cell
                colspan={6}
                class="text-center py-16 text-slate-400 dark:text-slate-500 text-xs"
              >
                <RefreshCw
                  class="w-6 h-6 animate-spin mx-auto mb-2.5 text-[#5B4DFF]"
                />
                <span class="font-medium">স্টোর তালিকা লোড হচ্ছে...</span>
              </Table.Cell>
            </Table.Row>
          {:else if paginatedStores.length > 0}
            {#each paginatedStores as st (st.id)}
              {@const typeMeta = getBusinessTypeMeta(st.business_type)}
              {@const statusMeta = getStatusMeta(st.status)}
              <Table.Row
                class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors"
              >
                <!-- 1. Store & Address -->
                <Table.Cell class="py-3.5 align-top">
                  <div class="flex items-start gap-3">
                    <!-- Logo / Avatar -->
                    {#if st.logo_url && !brokenLogos[st.id]}
                      <img
                        src={st.logo_url}
                        alt={st.business_name}
                        onerror={() => {
                          brokenLogos = { ...brokenLogos, [st.id]: true };
                        }}
                        class="w-10 h-10 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0 bg-slate-100 dark:bg-slate-800"
                      />
                    {:else}
                      <div
                        class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 border border-slate-200/70 dark:border-slate-700/70 {typeMeta.avatarClass}"
                      >
                        <Store class="w-4 h-4" />
                      </div>
                    {/if}

                    <div class="min-w-0 flex-1 space-y-1">
                      <div class="flex flex-wrap items-center gap-1.5">
                        <span
                          class="font-bold text-sm text-slate-900 dark:text-white leading-tight truncate max-w-[200px]"
                          title={st.business_name}
                        >
                          {st.business_name}
                        </span>

                        {#if st.is_verified}
                          <span
                            title="ভেরিফায়েড স্টোর"
                            class="inline-flex items-center text-sky-500 dark:text-sky-400"
                          >
                            <BadgeCheck class="w-4 h-4" />
                          </span>
                        {/if}

                        {#if st.is_featured}
                          <span
                            title="হোমপেজ ফিচার্ড"
                            class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30"
                          >
                            <Star
                              class="w-2.5 h-2.5 fill-amber-500 text-amber-500"
                            />
                            <span>ফিচার্ড</span>
                          </span>
                        {/if}

                        {#if st.is_busy}
                          <span
                            title="স্টোর বর্তমানে ব্যস্ত মোডে আছে"
                            class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-100 text-amber-800 border border-amber-300/80 dark:bg-amber-500/20 dark:text-amber-200 dark:border-amber-500/40"
                          >
                            <Flame class="w-2.5 h-2.5" />
                            <span>ব্যস্ত</span>
                          </span>
                        {/if}
                      </div>

                      <div
                        class="flex items-start gap-1 text-[11px] text-slate-500 dark:text-slate-400"
                      >
                        <MapPin class="w-3 h-3 mt-0.5 shrink-0 text-slate-400" />
                        <span class="line-clamp-1">
                          {st.full_address || "ঠিকানা উল্লেখ নেই"}
                        </span>
                      </div>

                      {#if st.phone || st.email}
                        <div
                          class="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-[11px]"
                        >
                          {#if st.phone}
                            <a
                              href="tel:{st.phone}"
                              class="inline-flex items-center gap-1 text-[#5B4DFF] dark:text-violet-400 hover:underline font-semibold"
                            >
                              <Phone class="w-3 h-3" />
                              <span>{st.phone}</span>
                            </a>
                          {/if}
                          {#if st.email}
                            <span
                              class="inline-flex items-center gap-1 text-slate-400 dark:text-slate-500 truncate max-w-[160px]"
                              title={st.email}
                            >
                              <Mail class="w-3 h-3 shrink-0" />
                              <span class="truncate">{st.email}</span>
                            </span>
                          {/if}
                        </div>
                      {/if}
                    </div>
                  </div>
                </Table.Cell>

                <!-- 2. Business Type & Real Zone -->
                <Table.Cell class="py-3.5 align-top">
                  <div class="space-y-1.5">
                    <Badge
                      variant="outline"
                      class="text-[10px] font-bold px-2 py-0.5 rounded-lg border {typeMeta.badgeClass}"
                    >
                      {typeMeta.label}
                    </Badge>
                    <div
                      class="flex items-center gap-1 text-xs font-medium text-slate-700 dark:text-slate-300"
                    >
                      <MapPin
                        class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400 shrink-0"
                      />
                      <span class="truncate max-w-[130px]">
                        {getStoreZoneLabel(st)}
                      </span>
                    </div>
                  </div>
                </Table.Cell>

                <!-- 3. Catalog & Orders -->
                <Table.Cell class="py-3.5 align-top">
                  <div class="flex flex-wrap gap-1.5">
                    <a
                      href="/admin/catalog/categories"
                      title="ক্যাটাগরি ম্যানেজ করুন"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold bg-violet-50/80 dark:bg-violet-500/10 text-[#5B4DFF] dark:text-violet-300 border border-violet-200/70 dark:border-violet-500/25 hover:bg-violet-100 dark:hover:bg-violet-500/20 transition-colors"
                    >
                      <Layers class="w-3 h-3" />
                      <span>ক্যাটাগরি: {formatNumber(st.category_count ?? 0)}</span>
                    </a>

                    <a
                      href="/admin/catalog/products"
                      title="পণ্য দেখুন"
                      class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 border border-slate-200/80 dark:border-slate-700 hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors"
                    >
                      <Package class="w-3 h-3" />
                      <span>পণ্য: {formatNumber(st.product_count ?? 0)}</span>
                    </a>

                    <span
                      class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold bg-emerald-50/80 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-500/25"
                    >
                      <ShoppingBag class="w-3 h-3" />
                      <span>অর্ডার: {formatNumber(st.order_count ?? 0)}</span>
                    </span>
                  </div>
                </Table.Cell>

                <!-- 4. Commission & Prep Time -->
                <Table.Cell class="py-3.5 align-top">
                  <div class="space-y-1">
                    <div
                      class="text-sm font-black text-[#5B4DFF] dark:text-violet-400"
                    >
                      {formatNumber(st.commission_rate ?? 0)}%
                    </div>
                    <div
                      class="inline-flex items-center gap-1 text-[11px] font-medium text-slate-500 dark:text-slate-400"
                    >
                      <Clock class="w-3 h-3" />
                      <span>{formatNumber(st.prep_time_avg ?? 0)} মি.</span>
                    </div>
                  </div>
                </Table.Cell>

                <!-- 5. Rating -->
                <Table.Cell class="py-3.5 align-top">
                  <div
                    class="inline-flex items-center gap-1 text-xs font-bold text-amber-600 dark:text-amber-400"
                  >
                    <Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500" />
                    <span>{formatRating(st.rating_avg)}</span>
                  </div>
                  <div class="text-[11px] text-slate-400 dark:text-slate-500">
                    ({formatNumber(st.rating_count ?? 0)} রিভিউ)
                  </div>
                </Table.Cell>

                <!-- 6. Status & Actions -->
                <Table.Cell class="py-3.5 align-top text-right">
                  <div class="flex flex-col items-end gap-2">
                    <Badge
                      variant="outline"
                      class="text-[10px] font-bold px-2.5 py-0.5 rounded-full inline-flex items-center gap-1.5 border {statusMeta.badgeClass}"
                    >
                      <span class="w-1.5 h-1.5 rounded-full {statusMeta.dotClass}"
                      ></span>
                      <span>{statusMeta.label}</span>
                    </Badge>

                    <div class="inline-flex items-center gap-1.5">
                      <!-- Quick Toggle Status -->
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={togglingId === st.id}
                        onclick={() => toggleStoreStatus(st)}
                        class="h-7 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 {st.status ===
                        'active'
                          ? 'text-rose-600 dark:text-rose-400'
                          : 'text-emerald-600 dark:text-emerald-400'}"
                      >
                        {#if togglingId === st.id}
                          <RefreshCw class="w-3 h-3 animate-spin" />
                        {:else}
                          <Power class="w-3 h-3 mr-1" />
                          <span>{st.status === "active" ? "স্থগিত" : "চালু"}</span>
                        {/if}
                      </Button>

                      <!-- Edit Button -->
                      <Button
                        variant="outline"
                        size="sm"
                        onclick={() => openEditModal(st)}
                        title="স্টোর এডিট করুন"
                        class="h-7 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-violet-50 dark:hover:bg-violet-500/15 hover:text-[#5B4DFF] dark:hover:text-violet-300"
                      >
                        <Pencil class="w-3 h-3 mr-1" />
                        <span>এডিট</span>
                      </Button>

                      <!-- View Store External Link -->
                      <a
                        href="/restaurants/{st.id}"
                        target="_blank"
                        rel="noopener noreferrer"
                        title="স্টোর দেখুন"
                        aria-label="স্টোর দেখুন"
                        class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-[#5B4DFF] dark:hover:text-violet-300 transition-colors"
                      >
                        <ExternalLink class="w-3.5 h-3.5" />
                      </a>

                      <!-- Delete Button -->
                      <button
                        type="button"
                        onclick={() => openDeleteModal(st)}
                        title="স্টোর ডিলিট/বন্ধ করুন"
                        aria-label="স্টোর ডিলিট করুন"
                        class="inline-flex items-center justify-center w-7 h-7 rounded-lg border border-rose-200/80 dark:border-rose-500/30 bg-rose-50/60 dark:bg-rose-500/10 text-rose-600 dark:text-rose-400 hover:bg-rose-100 dark:hover:bg-rose-500/20 transition-colors cursor-pointer"
                      >
                        <Trash2 class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          {:else}
            <Table.Row>
              <Table.Cell colspan={6} class="text-center py-16">
                <div
                  class="flex flex-col items-center justify-center max-w-xs mx-auto space-y-2.5"
                >
                  <div
                    class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center"
                  >
                    <Store class="w-6 h-6" />
                  </div>
                  <p class="text-sm font-bold text-slate-700 dark:text-slate-200">
                    কোনো স্টোর পাওয়া যায়নি
                  </p>
                  <p class="text-xs text-slate-500 dark:text-slate-400">
                    {#if hasActiveFilters}
                      বর্তমান ফিল্টারের সাথে মিলছে এমন কোনো স্টোর নেই। ফিল্টার পরিবর্তন করুন।
                    {:else}
                      নতুন স্টোর যোগ করে আপনার মার্কেটপ্লেস শুরু করুন।
                    {/if}
                  </p>
                  {#if hasActiveFilters}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={resetAllFilters}
                      class="rounded-xl text-xs font-bold mt-1 cursor-pointer"
                    >
                      <RotateCcw class="w-3.5 h-3.5 mr-1.5" />
                      ফিল্টার রিসেট করুন
                    </Button>
                  {:else}
                    <Button
                      size="sm"
                      onclick={openCreateModal}
                      class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold mt-1 cursor-pointer"
                    >
                      <Plus class="w-3.5 h-3.5 mr-1" />
                      নতুন স্টোর যোগ করুন
                    </Button>
                  {/if}
                </div>
              </Table.Cell>
            </Table.Row>
          {/if}
        </Table.Body>
      </Table.Root>
    </div>

    <!-- Pagination Footer -->
    {#if !loading && filteredStores.length > 0}
      <div
        class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 px-4 py-3 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/40"
      >
        <div
          class="flex items-center gap-3 text-xs text-slate-500 dark:text-slate-400"
        >
          <span>
            মোট <strong class="text-slate-800 dark:text-slate-200"
              >{formatNumber(filteredStores.length)}</strong
            >টি স্টোরের মধ্যে
            <strong class="text-slate-800 dark:text-slate-200"
              >{formatNumber(rangeStart)}–{formatNumber(rangeEnd)}</strong
            > দেখানো হচ্ছে
          </span>

          <select
            bind:value={pageSize}
            aria-label="প্রতি পেজে সারি"
            class="h-8 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 text-xs font-semibold"
          >
            <option value={10}>{formatNumber(10)} / পেজ</option>
            <option value={12}>{formatNumber(12)} / পেজ</option>
            <option value={25}>{formatNumber(25)} / পেজ</option>
            <option value={50}>{formatNumber(50)} / পেজ</option>
          </select>
        </div>

        {#if totalPages > 1}
          <div class="flex items-center gap-1.5">
            <Button
              variant="outline"
              size="sm"
              disabled={safePage <= 1}
              onclick={() => (currentPage = Math.max(1, safePage - 1))}
              class="h-8 px-2.5 rounded-lg text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
            >
              <ChevronLeft class="w-4 h-4" />
              <span class="hidden sm:inline ml-0.5">পূর্ববর্তী</span>
            </Button>

            {#each visiblePageNumbers as p}
              <button
                type="button"
                onclick={() => (currentPage = p)}
                class="w-8 h-8 rounded-lg text-xs font-bold transition-colors cursor-pointer {p ===
                safePage
                  ? 'bg-[#5B4DFF] text-white shadow-xs'
                  : 'border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800'}"
              >
                {formatNumber(p)}
              </button>
            {/each}

            <Button
              variant="outline"
              size="sm"
              disabled={safePage >= totalPages}
              onclick={() =>
                (currentPage = Math.min(totalPages, safePage + 1))}
              class="h-8 px-2.5 rounded-lg text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
            >
              <span class="hidden sm:inline mr-0.5">পরবর্তী</span>
              <ChevronRight class="w-4 h-4" />
            </Button>
          </div>
        {/if}
      </div>
    {/if}
  </Card>
</div>

<!-- Create / Edit Store Modal -->
{#if modalOpen}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4"
    role="dialog"
    aria-modal="true"
    aria-labelledby="store-modal-title"
  >
    <!-- Backdrop button -->
    <button
      type="button"
      aria-label="মোডাল বন্ধ করুন"
      onclick={closeFormModal}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>

    <!-- Dialog Panel -->
    <div
      class="relative z-10 w-full max-w-2xl max-h-[90vh] flex flex-col rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <!-- Modal Header -->
      <div
        class="flex items-center justify-between px-6 py-4 border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
      >
        <div class="flex items-center gap-3">
          <div
            class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center"
          >
            <Store class="w-5 h-5" />
          </div>
          <div>
            <h2
              id="store-modal-title"
              class="text-base font-black text-slate-900 dark:text-white"
            >
              {modalMode === "create"
                ? "নতুন স্টোর যোগ করুন"
                : "স্টোর তথ্য সম্পাদনা করুন"}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              {modalMode === "create"
                ? "মার্কেটপ্লেসে নতুন মার্চেন্ট বা স্টোর নিবন্ধন করুন"
                : "স্টোরের প্রোফাইল, কমিশন, জোন ও গ্লোবাল ক্যাটাগরি আপডেট করুন"}
            </p>
          </div>
        </div>

        <button
          type="button"
          onclick={closeFormModal}
          disabled={savingStore}
          aria-label="বন্ধ করুন"
          class="p-2 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/60 dark:hover:bg-slate-800 transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Form Body -->
      <form
        onsubmit={handleSaveStore}
        class="flex flex-col flex-1 overflow-hidden"
      >
        <div class="overflow-y-auto px-6 py-5 space-y-5">
          <!-- Basic Info -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5 sm:col-span-2">
              <label
                for="store-business-name"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                স্টোরের নাম <span class="text-rose-500">*</span>
              </label>
              <input
                id="store-business-name"
                type="text"
                required
                bind:value={formBusinessName}
                placeholder="যেমন: কাজী বিরিয়ানি হাউজ"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-business-type"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                ব্যবসার ধরন <span class="text-rose-500">*</span>
              </label>
              <select
                id="store-business-type"
                bind:value={formBusinessType}
                required
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              >
                {#each BUSINESS_TYPES as bt}
                  <option value={bt.value}>{bt.label} ({bt.value})</option>
                {/each}
              </select>
            </div>

            <div class="space-y-1.5">
              <label
                for="store-zone-id"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                সার্ভিস জোন
              </label>
              <select
                id="store-zone-id"
                bind:value={formZoneId}
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              >
                <option value="">জোন নির্বাচন করুন</option>
                {#each zones as z}
                  <option value={z.id}>
                    {z.name}{z.city_name ? ` (${z.city_name})` : ""}
                  </option>
                {/each}
              </select>
            </div>

            <div class="space-y-1.5">
              <label
                for="store-phone"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                ফোন নম্বর
              </label>
              <input
                id="store-phone"
                type="tel"
                bind:value={formPhone}
                placeholder="+8801XXXXXXXXX"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-email"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                ইমেইল
              </label>
              <input
                id="store-email"
                type="email"
                bind:value={formEmail}
                placeholder="store@example.com"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5 sm:col-span-2">
              <label
                for="store-address"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                পূর্ণ ঠিকানা
              </label>
              <input
                id="store-address"
                type="text"
                bind:value={formFullAddress}
                placeholder="বাড়ি নং, রোড, এলাকা, ঢাকা"
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5 sm:col-span-2">
              <label
                for="store-description"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                বিবরণ
              </label>
              <textarea
                id="store-description"
                rows={2}
                bind:value={formDescription}
                placeholder="স্টোরের সংক্ষিপ্ত পরিচিতি বা বিশেষত্ব লিখুন..."
                class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] resize-none"
              ></textarea>
            </div>
          </div>

          <!-- Operations & Status -->
          <div
            class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-3 border-t border-slate-100 dark:border-slate-800"
          >
            <div class="space-y-1.5">
              <label
                for="store-commission"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                কমিশন হার (%)
              </label>
              <input
                id="store-commission"
                type="number"
                min="0"
                max="100"
                step="0.5"
                bind:value={formCommissionRate}
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-prep-time"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                গড় প্রস্তুতি সময় (মিনিট)
              </label>
              <input
                id="store-prep-time"
                type="number"
                min="1"
                max="360"
                step="1"
                bind:value={formPrepTimeAvg}
                class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              />
            </div>

            <div class="space-y-1.5">
              <label
                for="store-status"
                class="block text-xs font-bold text-slate-700 dark:text-slate-300"
              >
                স্ট্যাটাস
              </label>
              <select
                id="store-status"
                bind:value={formStatus}
                class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
              >
                <option value="active">সক্রিয় (active)</option>
                <option value="pending">পেন্ডিং (pending)</option>
                <option value="suspended">স্থগিত (suspended)</option>
                <option value="closed">বন্ধ (closed)</option>
              </select>
            </div>
          </div>

          <!-- Flags / Switches -->
          <div
            class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-3 border-t border-slate-100 dark:border-slate-800"
          >
            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-verified"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <BadgeCheck class="w-3.5 h-3.5 text-sky-500" />
                  <span>ভেরিফায়েড</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  নীল ব্যাজ প্রদর্শন
                </span>
              </label>
              <Switch id="switch-verified" bind:checked={formIsVerified} />
            </div>

            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-featured"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <Sparkles class="w-3.5 h-3.5 text-amber-500" />
                  <span>হোমপেজ ফিচার্ড</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  শীর্ষ তালিকায় দেখান
                </span>
              </label>
              <Switch id="switch-featured" bind:checked={formIsFeatured} />
            </div>

            <div
              class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
            >
              <label
                for="switch-busy"
                class="cursor-pointer select-none space-y-0.5"
              >
                <span
                  class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100"
                >
                  <Flame class="w-3.5 h-3.5 text-amber-600" />
                  <span>ব্যস্ত মোড</span>
                </span>
                <span
                  class="block text-[10px] text-slate-500 dark:text-slate-400"
                >
                  অর্ডার চাপ বেশি
                </span>
              </label>
              <Switch id="switch-busy" bind:checked={formIsBusy} />
            </div>
          </div>

          <!-- Global Categories Multi-Select Chips -->
          <div class="pt-3 border-t border-slate-100 dark:border-slate-800 space-y-2.5">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5">
                <Tag class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
                <span
                  class="text-xs font-bold text-slate-800 dark:text-slate-200"
                >
                  হোমপেজ গ্লোবাল ক্যাটাগরি ম্যাপিং
                </span>
                {#if formGlobalCategoryIds.length > 0}
                  <Badge
                    class="text-[10px] bg-violet-50 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 border border-violet-200 dark:border-violet-500/30"
                  >
                    {formatNumber(formGlobalCategoryIds.length)} নির্বাচিত
                  </Badge>
                {/if}
              </div>

              {#if formGlobalCategoryIds.length > 0}
                <button
                  type="button"
                  onclick={() => (formGlobalCategoryIds = [])}
                  class="text-[11px] font-semibold text-rose-500 hover:underline cursor-pointer"
                >
                  সব মুছুন
                </button>
              {/if}
            </div>

            {#if globalCategories.length > 0}
              <div class="flex flex-wrap gap-2">
                {#each globalCategories as cat (cat.id)}
                  {@const selected = formGlobalCategoryIds.includes(cat.id)}
                  <button
                    type="button"
                    onclick={() => toggleGlobalCategory(cat.id)}
                    aria-pressed={selected}
                    class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
                      ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
                      : 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50 dark:hover:border-violet-500/50'}"
                  >
                    {#if selected}
                      <Check class="w-3.5 h-3.5" />
                    {/if}
                    <span>{cat.name_bn || cat.name}</span>
                  </button>
                {/each}
              </div>
            {:else}
              <p
                class="text-xs text-slate-400 dark:text-slate-500 italic bg-slate-50 dark:bg-slate-950 rounded-xl px-3 py-2.5 border border-dashed border-slate-200 dark:border-slate-800"
              >
                কোনো গ্লোবাল ক্যাটাগরি পাওয়া যায়নি।
              </p>
            {/if}
          </div>
        </div>

        <!-- Modal Footer -->
        <div
          class="flex items-center justify-end gap-2.5 px-6 py-4 border-t border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
        >
          <Button
            type="button"
            variant="outline"
            onclick={closeFormModal}
            disabled={savingStore}
            class="rounded-xl h-10 px-4 text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
          >
            বাতিল করুন
          </Button>
          <Button
            type="submit"
            disabled={savingStore}
            class="rounded-xl h-10 px-5 text-xs font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer"
          >
            {#if savingStore}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>সংরক্ষণ হচ্ছে...</span>
            {:else}
              <Check class="w-4 h-4" />
              <span>
                {modalMode === "create"
                  ? "স্টোর তৈরি করুন"
                  : "পরিবর্তন সংরক্ষণ করুন"}
              </span>
            {/if}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}

<!-- Delete Confirmation Modal -->
{#if deleteTarget}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4"
    role="alertdialog"
    aria-modal="true"
    aria-labelledby="delete-modal-title"
  >
    <button
      type="button"
      aria-label="মোডাল বন্ধ করুন"
      onclick={closeDeleteModal}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>

    <div
      class="relative z-10 w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl p-6 space-y-4"
    >
      <div class="flex items-start gap-3.5">
        <div
          class="w-11 h-11 rounded-2xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
        >
          <Trash2 class="w-5 h-5" />
        </div>
        <div class="space-y-1">
          <h3
            id="delete-modal-title"
            class="text-base font-black text-slate-900 dark:text-white"
          >
            স্টোর বন্ধ / ডিলিট করবেন?
          </h3>
          <p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
            আপনি কি নিশ্চিতভাবে
            <strong class="text-slate-900 dark:text-white"
              >"{deleteTarget.business_name}"</strong
            > স্টোরটি বন্ধ/ডিলিট করতে চান? এটি সফট-ডিলিট হবে এবং স্টোরটি আর সক্রিয়
            তালিকায় অর্ডার গ্রহণ করবে না।
          </p>
        </div>
      </div>

      <div class="flex items-center justify-end gap-2.5 pt-2">
        <Button
          type="button"
          variant="outline"
          onclick={closeDeleteModal}
          disabled={deletingStore}
          class="rounded-xl h-9 px-4 text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
        >
          বাতিল
        </Button>
        <Button
          type="button"
          onclick={confirmDeleteStore}
          disabled={deletingStore}
          class="rounded-xl h-9 px-4 text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white flex items-center gap-1.5 cursor-pointer"
        >
          {#if deletingStore}
            <RefreshCw class="w-3.5 h-3.5 animate-spin" />
            <span>প্রসেস হচ্ছে...</span>
          {:else}
            <Trash2 class="w-3.5 h-3.5" />
            <span>হ্যাঁ, ডিলিট করুন</span>
          {/if}
        </Button>
      </div>
    </div>
  </div>
{/if}
