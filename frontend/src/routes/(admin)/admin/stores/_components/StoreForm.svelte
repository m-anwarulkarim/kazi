<script lang="ts">
  import { fieldErrorClass, scrollToFirstError, type FieldErrors } from "$lib/utils/form-errors";
  import EntityFormLayout from "$lib/components/shared/EntityFormLayout.svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import FilterDropdown from "$lib/components/admin/FilterDropdown.svelte";
  import DynamicKycForm, { type KycDocRecord } from "$lib/components/shared/DynamicKycForm.svelte";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { managedMerchant } from "$lib/stores/managed-merchant.svelte";
  import { onMount } from "svelte";
  import { toast } from "svelte-sonner";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import {
    Store,
    Sparkles,
    BadgeCheck,
    Check,
    Tag,
    Flame,
    MapPin,
    Pill,
    Image as ImageIcon,
    Settings2,
    Contact,
    Banknote,
    Briefcase,
    KeyRound,
    Eye,
    EyeOff,
    Globe,
    Truck,
    UtensilsCrossed,
    ArrowUpRight,
  } from "lucide-svelte";
  import { BUSINESS_TYPES } from "../_lib/constants";
  import type {
    AdminStoreItem,
    CountryOption,
    GlobalCategoryOption,
    StoreStatus,
    ZoneOption,
  } from "../_lib/types";
  import { userLocation, type PlaceSuggestion } from "$lib/stores/location.svelte";
  import { country } from "$lib/stores/country.svelte";
  import {
    FOOD_SERVICE_SLUGS,
    PHARMACY_SERVICE_SLUGS,
    getStoreFormSchema,
    getVerticalTerminology,
  } from "$lib/config/vertical-form-schemas";
  import AddressMapPicker from "$lib/components/map/AddressMapPicker.svelte";
  import ImageUploadField from "$lib/components/shared/ImageUploadField.svelte";
  import SeoMetadataSection from "$lib/components/shared/SeoMetadataSection.svelte";
  import BrandPicker from "$lib/components/shared/BrandPicker.svelte";

  type ServiceOption = { value: string; label: string; vertical?: string };

  let {
    mode,
    initialStore = null,
    zones = [],
    globalCategories = [],
    services = [],
    countries = [],
    saving = false,
    onSave,
  }: {
    mode: "create" | "edit";
    initialStore?: AdminStoreItem | null;
    zones: ZoneOption[];
    globalCategories: GlobalCategoryOption[];
    services?: ServiceOption[];
    countries?: CountryOption[];
    saving?: boolean;
    onSave: (payload: Record<string, unknown>, businessName: string) => void | Promise<void>;
  } = $props();

  const serviceOptions = $derived.by<ServiceOption[]>(() => {
    if (Array.isArray(services) && services.length > 0) {
      const seen = new Set(services.map((s) => s.value));
      const merged = [...services];
      // Preserve any already-selected legacy slugs so they never disappear
      for (const slug of serviceIds) {
        if (!seen.has(slug)) {
          const fallback = BUSINESS_TYPES.find((b) => b.value === slug);
          merged.push({ value: slug, label: fallback?.label || slug });
          seen.add(slug);
        }
      }
      return merged;
    }
    return BUSINESS_TYPES.map((b) => ({ value: b.value, label: b.label }));
  });

  function resolveInitialZoneId(st: AdminStoreItem | null, zoneList: ZoneOption[]): string {
    if (!st) return "";
    let resolved = st.zone_id || st.zone?.id || "";
    if (!resolved && (st.zone?.name || st.zone_name)) {
      const target = (st.zone?.name || st.zone_name || "").trim().toLowerCase();
      const matched = zoneList.find((z) => z.name.trim().toLowerCase() === target);
      if (matched) resolved = matched.id;
    }
    return resolved;
  }

  let businessName = $state(initialStore?.business_name ?? "");
  let brandId = $state<string | null>(initialStore?.brand_id ?? null);
  let brandName = $state(initialStore?.brand_name ?? "");
  let storeSlug = $state(initialStore?.slug ?? "");
  let metaTitle = $state(initialStore?.meta_title ?? "");
  let metaDescription = $state(initialStore?.meta_description ?? "");
  let metaKeywords = $state<string[]>(
    Array.isArray(initialStore?.meta_keywords) ? [...initialStore.meta_keywords] : [],
  );
  let businessType = $state(initialStore?.business_type || "restaurant");
  let serviceIds = $state<string[]>(
    Array.isArray(initialStore?.service_ids) && initialStore.service_ids.length > 0
      ? [...initialStore.service_ids]
      : [initialStore?.business_type || "restaurant"],
  );
  const BUSINESS_MODEL_OPTIONS = [
    { value: "B2C", label: "B2C", hint: "Direct to Consumer" },
    { value: "B2B", label: "B2B", hint: "Business / Wholesale" },
    { value: "C2C", label: "C2C", hint: "Peer / Consumer-to-Consumer" },
    { value: "D2C", label: "D2C", hint: "Direct-to-Consumer Brand" },
  ] as const;
  let businessModels = $state<string[]>(
    Array.isArray(initialStore?.business_models) && initialStore.business_models.length > 0
      ? [...initialStore.business_models]
      : ["B2C"],
  );
  let drugLicenseNumber = $state(initialStore?.drug_license_number ?? "");
  let phone = $state(initialStore?.phone ?? "");
  let email = $state(initialStore?.email ?? "");
  let ownerName = $state(initialStore?.owner_name ?? "");
  let taxId = $state(initialStore?.tax_id ?? "");
  let vatRateOverride = $state<string>(
    initialStore?.vat_rate_override != null ? String(initialStore.vat_rate_override) : "",
  );
  let fullAddress = $state(initialStore?.full_address ?? "");
  let landmark = $state(initialStore?.landmark ?? "");
  let postcode = $state(initialStore?.postcode ?? "");
  let cityName = $state(initialStore?.city_name ?? "");
  let latitude = $state<number | null>(
    typeof initialStore?.latitude === "number" ? initialStore.latitude : null,
  );
  let longitude = $state<number | null>(
    typeof initialStore?.longitude === "number" ? initialStore.longitude : null,
  );
  let description = $state(initialStore?.description ?? "");
  let zoneId = $state(resolveInitialZoneId(initialStore, zones));
  let serviceZoneIds = $state<string[]>(
    Array.isArray(initialStore?.service_zone_ids) && initialStore.service_zone_ids.length > 0
      ? [...initialStore.service_zone_ids]
      : resolveInitialZoneId(initialStore, zones)
        ? [resolveInitialZoneId(initialStore, zones)]
        : [],
  );
  let commissionRate = $state<number>(Number(initialStore?.commission_rate ?? 15));
  let prepTimeAvg = $state<number>(Number(initialStore?.prep_time_avg ?? 25));
  let status = $state<StoreStatus>((initialStore?.status || "active") as StoreStatus);
  let codStatus = $state<"disabled" | "pending_approval" | "approved" | "rejected">(
    (initialStore?.cod_status as "disabled" | "pending_approval" | "approved" | "rejected") ||
      (initialStore?.cod_enabled ? "approved" : "disabled"),
  );
  let isVerified = $state(Boolean(initialStore?.is_verified));
  let isFeatured = $state(Boolean(initialStore?.is_featured));
  let isBusy = $state(Boolean(initialStore?.is_busy));
  const defaultDineInForType = (bt: string) => bt.trim().toLowerCase() === "restaurant";
  let deliveryEnabled = $state<boolean>(initialStore?.delivery_enabled ?? true);
  let pickupEnabled = $state<boolean>(initialStore?.pickup_enabled ?? true);
  let dineInEnabled = $state<boolean>(
    initialStore?.dine_in_enabled !== undefined
      ? Boolean(initialStore.dine_in_enabled)
      : defaultDineInForType(initialStore?.business_type || "restaurant"),
  );
  let dineInTouched = $state(false);
  let lastBusinessTypeForDineIn = initialStore?.business_type || "restaurant";
  $effect(() => {
    if (mode === "create" && businessType !== lastBusinessTypeForDineIn) {
      lastBusinessTypeForDineIn = businessType;
      if (!dineInTouched) {
        dineInEnabled = defaultDineInForType(businessType);
      }
    }
  });
  const dineInVerticalHint = $derived.by(() => {
    const bt = (businessType || "").trim().toLowerCase();
    if (bt === "restaurant") {
      return "Restaurants default to Dine-In ON. Toggle Takeaway / Delivery or turn Dine-In OFF for delivery-only.";
    }
    if (["fast_food", "takeaway", "cafe", "bakery", "coffee_shop", "superstore", "super_store"].includes(bt)) {
      return "Defaults to OFF for this type — enable if this store has a Dine-In seating facility.";
    }
    return "Non-dining vertical (defaults OFF). Super Admin can still override ON (e.g. hypermarket food court).";
  });
  let globalCategoryIds = $state<string[]>(
    Array.isArray(initialStore?.global_category_ids)
      ? [...initialStore.global_category_ids]
      : [],
  );
  let logoUrl = $state(initialStore?.logo_url ?? "");
  let coverImageUrl = $state(initialStore?.cover_image_url ?? "");
  let kycDocs = $state<Record<string, KycDocRecord>>({});
  let savingKycDocs = $state(false);
  let pendingDocsFollowup = $state<boolean>(Boolean((initialStore as any)?.pending_docs_followup));

  onMount(async () => {
    if (mode === "edit" && initialStore?.id) {
      try {
        const res = await api.get<Array<any>>(`/admin/stores/${initialStore.id}/kyc-documents`);
        if (res.success && Array.isArray(res.data)) {
          const map: Record<string, KycDocRecord> = {};
          for (const d of res.data) {
            map[d.doc_code] = {
              template_id: d.template_id ?? null,
              doc_code: d.doc_code,
              file_url: d.file_url || "",
              document_number: d.document_number || "",
              issued_at: d.issued_at ? String(d.issued_at).slice(0, 10) : "",
              expires_at: d.expires_at ? String(d.expires_at).slice(0, 10) : "",
              status: d.status || "pending",
              rejection_reason: d.rejection_reason || "",
            };
          }
          kycDocs = map;
        }
      } catch {
        // non-blocking
      }
    }
  });

  async function saveAdminStoreKycDocs(docs: KycDocRecord[]) {
    if (!initialStore?.id) return;
    savingKycDocs = true;
    try {
      const res = await api.put(`/admin/stores/${initialStore.id}/kyc-documents`, { documents: docs });
      if (res.success) {
        toast.success("Store compliance documents saved");
      } else {
        toast.error(res.error || "Failed to save compliance documents");
      }
    } catch (err: any) {
      toast.error(err?.message || "Failed to save compliance documents");
    } finally {
      savingKycDocs = false;
    }
  }

  // Optional Merchant Portal Login fields (create mode only)
  let ownerEmail = $state("");
  let ownerPhone = $state("");
  let ownerPassword = $state("");
  let showOwnerPassword = $state(false);
  let countryId = $state(initialStore?.country_id || country.current.id || "");

  const selectedCountryObj = $derived.by(() => {
    if (countryId && countries.length > 0) {
      const found = countries.find((c) => c.id === countryId);
      if (found) return found;
    }
    return {
      id: country.current.id,
      code: country.current.code,
      name: country.current.name,
      currency_symbol: country.current.currency_symbol,
      currency_code: country.current.currency_code,
      distance_unit: country.current.distance_unit,
      minor_units_per_major: country.current.config?.minor_units_per_major ?? 100,
    };
  });
  const activeCurrencySymbol = $derived(
    selectedCountryObj.currency_symbol || country.current.currency_symbol || "৳",
  );
  const activeMinorFactor = $derived(selectedCountryObj.minor_units_per_major || 100);
  const activeDistanceUnit = $derived(
    selectedCountryObj.distance_unit === "miles" || selectedCountryObj.distance_unit === "mi"
      ? "mi"
      : "km",
  );

  let freeDeliveryRadius = $state<string>(
    initialStore?.free_delivery_radius != null ? String(initialStore.free_delivery_radius) : "",
  );
  let freeDeliveryMinOrderMajor = $state<string>(
    initialStore?.free_delivery_min_order != null && initialStore.free_delivery_min_order > 0
      ? String(
          initialStore.free_delivery_min_order /
            (country.current.config?.minor_units_per_major ?? 100),
        )
      : "",
  );
  let extraPerMileChargeMajor = $state<string>(
    initialStore?.extra_per_mile_charge != null && initialStore.extra_per_mile_charge > 0
      ? String(
          initialStore.extra_per_mile_charge /
            (country.current.config?.minor_units_per_major ?? 100),
        )
      : "",
  );
  let maxDeliveryRadius = $state<string>(
    initialStore?.max_delivery_radius != null ? String(initialStore.max_delivery_radius) : "",
  );

  // In edit mode, resolve initial zone once zones finish loading
  $effect(() => {
    if (mode === "edit" && initialStore && !zoneId && zones.length > 0) {
      const resolved = resolveInitialZoneId(initialStore, zones);
      if (resolved) zoneId = resolved;
    }
    if (!countryId && countries.length > 0) {
      const matched = countries.find(
        (c) => c.id === country.current.id || c.code === country.code,
      );
      if (matched) countryId = matched.id;
    }
  });

  const storeSchema = $derived(getStoreFormSchema(serviceIds, country.current));
  const terminology = $derived(getVerticalTerminology(serviceIds));
  const pharmacyField = $derived(
    storeSchema.find((f) => f.key === "drug_license_number" && f.visible),
  );

  // Map selected service slugs to canonical vertical buckets for Homepage Global Category filtering
  const VERTICAL_LABELS: Record<string, string> = {
    food: "Food & Dining",
    grocery: "Grocery & Convenience",
    pharmacy: "Pharmacy & Health",
    fashion: "Fashion",
    electronics: "Electronics",
    retail: "Retail",
  };

  function serviceSlugToVertical(slug: string): string {
    const s = slug.toLowerCase().trim();
    if (FOOD_SERVICE_SLUGS.has(s)) return "food";
    if (PHARMACY_SERVICE_SLUGS.has(s)) return "pharmacy";
    if (s === "fashion") return "fashion";
    if (s === "electronics") return "electronics";
    if (s === "retail") return "retail";
    return "grocery";
  }

  function categoryMatchesVertical(cat: GlobalCategoryOption, verticalKey: string): boolean {
    const cv = (cat.vertical || "").toLowerCase().trim();
    if (!cv) return true;
    if (cv === verticalKey) return true;
    if (verticalKey === "food" && FOOD_SERVICE_SLUGS.has(cv)) return true;
    if (
      verticalKey === "grocery" &&
      ["grocery", "grocery_mart", "supermarket", "super_store", "convenience_store", "corner_shop", "pound_store"].includes(cv)
    ) {
      return true;
    }
    if ((verticalKey === "fashion" || verticalKey === "electronics") && cv === "retail") {
      return true;
    }
    return false;
  }

  const selectedVerticals = $derived.by(() => {
    const seen = new Set<string>();
    const list: string[] = [];
    for (const s of serviceIds) {
      const v = serviceSlugToVertical(s);
      if (!seen.has(v)) {
        seen.add(v);
        list.push(v);
      }
    }
    return list.length > 0 ? list : ["food"];
  });

  let activeCategoryVertical = $state<string>("food");
  let fieldErrors = $state<FieldErrors>({});

  $effect(() => {
    if (!selectedVerticals.includes(activeCategoryVertical)) {
      activeCategoryVertical = selectedVerticals[0] || "food";
    }
  });

  const visibleGlobalCategories = $derived.by(() => {
    const targetVertical =
      selectedVerticals.length > 1 ? activeCategoryVertical : selectedVerticals[0];
    return globalCategories.filter((cat) => categoryMatchesVertical(cat, targetVertical));
  });

  function selectedCountForVertical(v: string): number {
    return globalCategories.filter(
      (cat) => categoryMatchesVertical(cat, v) && globalCategoryIds.includes(cat.id),
    ).length;
  }

  function toggleBusinessModel(model: string) {
    if (businessModels.includes(model)) {
      if (businessModels.length <= 1) return;
      businessModels = businessModels.filter((m) => m !== model);
    } else {
      businessModels = [...businessModels, model];
    }
  }

  // Address autocomplete state
  let addrSuggestions = $state<PlaceSuggestion[]>([]);
  let searchingAddr = $state(false);
  let showAddrDropdown = $state(false);
  let addrTimer: ReturnType<typeof setTimeout> | undefined;
  let addrAbort: AbortController | undefined;

  function handleAddressInput(val: string) {
    fullAddress = val;
    clearTimeout(addrTimer);
    addrAbort?.abort();
    const q = val.trim();
    if (q.length < 3) {
      addrSuggestions = [];
      showAddrDropdown = false;
      searchingAddr = false;
      return;
    }
    searchingAddr = true;
    addrTimer = setTimeout(async () => {
      addrAbort = new AbortController();
      try {
        const results = await userLocation.searchPlaces(q, {
          signal: addrAbort.signal,
          countryCode: selectedCountryObj.code || undefined,
        });
        addrSuggestions = results;
        showAddrDropdown = results.length > 0;
      } catch {
        addrSuggestions = [];
        showAddrDropdown = false;
      } finally {
        searchingAddr = false;
      }
    }, 320);
  }

  function syncCountryFromCode(code: string) {
    const upper = code.trim().toUpperCase();
    if (!upper) return;
    const match = countries.find((c) => c.code.toUpperCase() === upper);
    if (match && match.id !== countryId) {
      countryId = match.id;
    }
  }

  function pickAddressSuggestion(s: PlaceSuggestion) {
    fullAddress = s.address || s.title;
    if (s.postcode) postcode = s.postcode.toUpperCase();
    if (s.city) cityName = s.city;
    if (s.countryCode) syncCountryFromCode(s.countryCode);
    latitude = s.lat;
    longitude = s.lng;
    showAddrDropdown = false;
    addrSuggestions = [];
  }

  function toggleServiceZone(id: string) {
    if (serviceZoneIds.includes(id)) {
      serviceZoneIds = serviceZoneIds.filter((z) => z !== id);
    } else {
      serviceZoneIds = [...serviceZoneIds, id];
    }
  }

  function toggleGlobalCategory(catId: string) {
    if (globalCategoryIds.includes(catId)) {
      globalCategoryIds = globalCategoryIds.filter((id) => id !== catId);
    } else {
      globalCategoryIds = [...globalCategoryIds, catId];
    }
  }

  function toggleServiceId(slug: string) {
    if (serviceIds.includes(slug)) {
      if (serviceIds.length <= 1) return;
      serviceIds = serviceIds.filter((s) => s !== slug);
    } else {
      serviceIds = [...serviceIds, slug];
    }
    businessType = serviceIds[0];
  }

  async function handleSubmit() {
    const trimmedName = businessName.trim();
    if (!trimmedName) {
      toast.error("Store name is required");
      return;
    }

    if (pharmacyField?.required && !drugLicenseNumber.trim() && !pendingDocsFollowup) {
      pendingDocsFollowup = true;
      toast.info(`${pharmacyField.labelEn} is still pending — flagged store for Pending Docs Follow-Up.`);
    }

    const commission = Number(commissionRate);
    if (!Number.isFinite(commission) || commission < 0 || commission > 100) {
      toast.error("Commission rate must be between 0 and 100");
      return;
    }

    const prepTime = Math.round(Number(prepTimeAvg));
    if (!Number.isFinite(prepTime) || prepTime < 1 || prepTime > 360) {
      toast.error(`${terminology.prepTimeLabel} must be between 1 and 360 minutes`);
      return;
    }

    const payload: Record<string, unknown> = {
      business_name: trimmedName,
      brand_id: brandId || "",
      business_type: businessType,
      business_models: businessModels,
      phone: phone.trim(),
      email: email.trim(),
      owner_name: ownerName.trim(),
      tax_id: taxId.trim(),
      full_address: fullAddress.trim(),
      landmark: landmark.trim(),
      postcode: postcode.trim().toUpperCase(),
      city_name: cityName.trim(),
      description: description.trim(),
      commission_rate: commission,
      prep_time_avg: prepTime,
      status,
      cod_status: codStatus,
      cod_enabled: codStatus === "approved",
      delivery_enabled: deliveryEnabled,
      pickup_enabled: pickupEnabled,
      dine_in_enabled: dineInEnabled,
      is_verified: isVerified,
      pending_docs_followup: pendingDocsFollowup,
      is_featured: isFeatured,
      is_busy: isBusy,
      global_category_ids: globalCategoryIds,
      service_ids: serviceIds,
      drug_license_number: drugLicenseNumber.trim(),
      slug: storeSlug.trim(),
      meta_title: metaTitle.trim(),
      meta_description: metaDescription.trim(),
      meta_keywords: metaKeywords,
    };

    if (logoUrl.trim()) {
      payload.logo_url = logoUrl.trim();
    } else if (mode === "edit") {
      payload.logo_url = "";
    }

    if (coverImageUrl.trim()) {
      payload.cover_image_url = coverImageUrl.trim();
    } else if (mode === "edit") {
      payload.cover_image_url = "";
    }

    if (vatRateOverride.trim() !== "") {
      const parsedVat = Number(vatRateOverride);
      if (Number.isFinite(parsedVat) && parsedVat >= 0 && parsedVat <= 100) {
        payload.vat_rate_override = parsedVat;
      }
    }

    if (latitude != null && longitude != null) {
      payload.latitude = Number(latitude);
      payload.longitude = Number(longitude);
    }

    if (zoneId) {
      payload.zone_id = zoneId;
    } else if (mode === "edit") {
      payload.zone_id = null;
    }

    const effectiveServiceZones = Array.from(
      new Set([...serviceZoneIds, ...(zoneId ? [zoneId] : [])]),
    );
    payload.service_zone_ids = effectiveServiceZones;

    if (countryId) {
      payload.country_id = countryId;
    } else if (mode === "create" && country.current?.id) {
      payload.country_id = country.current.id;
    }
    if (selectedCountryObj.currency_code) {
      payload.currency = selectedCountryObj.currency_code.toUpperCase();
    }

    if (freeDeliveryRadius.trim() !== "") {
      const n = Number(freeDeliveryRadius);
      if (Number.isFinite(n) && n >= 0) payload.free_delivery_radius = n;
    }
    if (freeDeliveryMinOrderMajor.trim() !== "") {
      const n = Number(freeDeliveryMinOrderMajor);
      if (Number.isFinite(n) && n >= 0) {
        payload.free_delivery_min_order = Math.round(n * activeMinorFactor);
      }
    }
    if (extraPerMileChargeMajor.trim() !== "") {
      const n = Number(extraPerMileChargeMajor);
      if (Number.isFinite(n) && n >= 0) {
        payload.extra_per_mile_charge = Math.round(n * activeMinorFactor);
      }
    }
    if (maxDeliveryRadius.trim() !== "") {
      const n = Number(maxDeliveryRadius);
      if (Number.isFinite(n) && n > 0) payload.max_delivery_radius = n;
    }

    if (mode === "create") {
      const effectiveOwnerEmail = ownerEmail.trim() || email.trim();
      const effectiveOwnerPhone = ownerPhone.trim() || phone.trim();
      if (!effectiveOwnerEmail && !effectiveOwnerPhone) {
        fieldErrors = {
          owner_phone: "Merchant portal login phone or email is required (cannot assign store to an admin account).",
        };
        toast.error(fieldErrors.owner_phone);
        void scrollToFirstError(fieldErrors);
        return;
      }
      if (effectiveOwnerEmail) {
        payload.owner_email = effectiveOwnerEmail;
      }
      if (effectiveOwnerPhone) {
        payload.owner_phone = effectiveOwnerPhone;
      }
      if (ownerPassword.trim()) {
        if (ownerPassword.trim().length < 6) {
          fieldErrors = { owner_password: "Merchant portal password must be at least 6 characters." };
          toast.error(fieldErrors.owner_password);
          void scrollToFirstError(fieldErrors);
          return;
        }
        payload.owner_password = ownerPassword.trim();
      }
    }

    fieldErrors = {};
    await onSave(payload, trimmedName);
  }
</script>

<EntityFormLayout
  title={mode === "create" ? "Add New Store" : `Edit Store: ${initialStore?.business_name || ""}`}
  subtitle={mode === "create"
    ? "Register a new merchant or store on the marketplace"
    : "Update store profile, services, zone, commission, and global categories"}
  backHref="/admin/stores"
  backLabel="Back to Stores"
  submitLabel={mode === "create" ? "Create Store" : "Save Changes"}
  {saving}
  formId="admin-store-form"
  onsubmit={handleSubmit}
>
  {#snippet headerActions()}
    {#if mode === "edit" && initialStore?.id && auth.canManageMerchantPanel}
      <button
        type="button"
        onclick={() =>
          void managedMerchant.openInMerchantPanel({
            id: initialStore.id,
            name: businessName || initialStore.business_name,
            businessType: businessType || initialStore.business_type,
            logoUrl: initialStore.logo_url || undefined,
          })}
        class="inline-flex items-center gap-1.5 h-10 px-4 rounded-xl border border-emerald-200 dark:border-emerald-500/35 bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-500/25 text-xs font-bold transition-colors cursor-pointer"
      >
        <Store class="w-3.5 h-3.5" />
        <span>Open Merchant Panel</span>
        <ArrowUpRight class="w-3.5 h-3.5" />
      </button>
    {/if}
  {/snippet}
  {#snippet main()}
    <!-- Store Identity & Services -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
    >
      <div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
        <div
          class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
        >
          <Store class="w-4 h-4" />
        </div>
        <div>
          <h2 class="text-sm font-black text-slate-900 dark:text-white">Store Profile</h2>
          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            Core identity, business verticals, and public description
          </p>
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div class="space-y-1.5 sm:col-span-2" data-field="business_name">
          <label
            for="store-business-name"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Store Name <span class="text-rose-500">*</span>
          </label>
          <input
            id="store-business-name"
            type="text"
            required
            bind:value={businessName}
            oninput={() => (fieldErrors = { ...fieldErrors, business_name: "" })}
            placeholder="e.g. Fresh Market or Bistro"
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.business_name))}"
          />
          {#if fieldErrors.business_name}
            <p class="text-xs font-medium text-red-600">{fieldErrors.business_name}</p>
          {/if}
        </div>

        <div class="space-y-1.5 sm:col-span-2">
          <span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
            Brand (optional)
          </span>
          <BrandPicker
            endpoint="/admin/catalog/brands"
            {countryId}
            bind:brandId
            bind:brandName
            placeholder="Link store to a brand (optional)..."
          />
          <p class="text-[11px] text-slate-400">
            Optional — link flagship or chain stores to a catalog brand.
          </p>
        </div>

        <div class="space-y-2 sm:col-span-2">
          <div class="flex items-center justify-between gap-2">
            <span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
              Services Offered <span class="text-rose-500">*</span>
            </span>
            <span class="text-[11px] text-slate-500 dark:text-slate-400">
              Primary: <span class="font-bold text-slate-800 dark:text-slate-200">{businessType}</span>
            </span>
          </div>
          <div class="flex flex-wrap gap-2">
            {#each serviceOptions as bt (bt.value)}
              {@const selected = serviceIds.includes(bt.value)}
              <button
                type="button"
                onclick={() => toggleServiceId(bt.value)}
                aria-pressed={selected}
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
                  ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
                  : 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
              >
                {#if selected}<Check class="w-3.5 h-3.5" />{/if}
                <span>{bt.label}</span>
              </button>
            {/each}
          </div>
          <p class="text-[11px] text-slate-400 dark:text-slate-500">
            A store can offer multiple services (e.g. Grocery + Pharmacy). The first selected becomes the primary business type.
          </p>
        </div>

        <div class="space-y-2 sm:col-span-2">
          <div class="flex items-center justify-between gap-2">
            <span class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300">
              <Briefcase class="w-3.5 h-3.5 text-[#5B4DFF]" />
              <span>Business Models</span>
            </span>
            <span class="text-[11px] text-slate-500 dark:text-slate-400">
              Multi-select (default: B2C)
            </span>
          </div>
          <div class="flex flex-wrap gap-2">
            {#each BUSINESS_MODEL_OPTIONS as bm (bm.value)}
              {@const selected = businessModels.includes(bm.value)}
              <button
                type="button"
                onclick={() => toggleBusinessModel(bm.value)}
                aria-pressed={selected}
                class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {selected
                  ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
                  : 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
              >
                {#if selected}<Check class="w-3.5 h-3.5" />{/if}
                <span>{bm.label}</span>
                <span class="text-[10px] opacity-75">({bm.hint})</span>
              </button>
            {/each}
          </div>
        </div>

        {#if pharmacyField}
          <div class="space-y-1.5 sm:col-span-2">
            <label
              for="store-drug-license"
              class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              <Pill class="w-3.5 h-3.5 text-emerald-600" />
              <span>{pharmacyField.labelEn}</span>
              {#if pharmacyField.required}<span class="text-rose-500">*</span>{/if}
            </label>
            <input
              id="store-drug-license"
              type="text"
              required={false}
              bind:value={drugLicenseNumber}
              placeholder="e.g. DL-2024-000123"
              class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
          </div>
        {/if}

        <div class="sm:col-span-2 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-200/80 dark:border-emerald-500/30 bg-emerald-50/60 dark:bg-emerald-950/25 px-3.5 py-2.5">
          <div class="flex items-center gap-2">
            <Banknote class="w-4 h-4 text-emerald-600 dark:text-emerald-400 shrink-0" />
            <div>
              <div class="text-xs font-bold text-slate-900 dark:text-white">
                Native Primary Settlement Currency
              </div>
              <div class="text-[11px] text-slate-500 dark:text-slate-400">
                Auto-synced from store Country; used for catalog pricing, payouts, and FX rate-drop protection.
              </div>
            </div>
          </div>
          <Badge class="bg-emerald-600 text-white font-mono text-xs px-2.5 py-1">
            {selectedCountryObj.currency_code || initialStore?.currency || "BDT"} ({selectedCountryObj.currency_symbol || "৳"})
          </Badge>
        </div>

        <div class="space-y-1.5 sm:col-span-2">
          <label
            for="store-description"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Description
          </label>
          <textarea
            id="store-description"
            rows={3}
            bind:value={description}
            placeholder="Enter a short description or specialty of the store..."
            class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] resize-none"
          ></textarea>
        </div>
      </div>
    </section>

    <!-- Dynamic Country + Vertical KYC & Compliance Documents -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
    >
      <div class="flex items-center justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
            <BadgeCheck class="w-4 h-4" />
          </div>
          <div>
            <h2 class="text-sm font-black text-slate-900 dark:text-white">
              Compliance &amp; KYC Documents
            </h2>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              Dynamic country &amp; vertical licenses required for {selectedCountryObj.name || "this store"}
            </p>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <label class="inline-flex items-center gap-2 rounded-xl border px-3 py-1.5 text-xs font-bold cursor-pointer transition-colors {pendingDocsFollowup
            ? 'border-amber-300 bg-amber-50 text-amber-900 dark:border-amber-700/70 dark:bg-amber-950/40 dark:text-amber-200'
            : 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-600 dark:text-slate-300'}">
            <input
              type="checkbox"
              bind:checked={pendingDocsFollowup}
              class="h-3.5 w-3.5 rounded accent-amber-600"
            />
            <span>Publish with Pending Docs Follow-Up</span>
          </label>
          <a href="/admin/kyc/templates" class="text-xs font-semibold text-[#5B4DFF] hover:underline">
            Manage Templates →
          </a>
        </div>
      </div>

      <DynamicKycForm
        countryId={countryId || null}
        countryCode={selectedCountryObj.code || ""}
        verticals={serviceIds.length > 0 ? serviceIds : [businessType]}
        bind:documents={kycDocs}
        showSaveButton={mode === "edit" && Boolean(initialStore?.id)}
        saving={savingKycDocs}
        onSaveAll={saveAdminStoreKycDocs}
      />
    </section>

    <!-- Contact & Location -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
    >
      <div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
        <div
          class="w-8 h-8 rounded-xl bg-sky-500/10 text-sky-600 dark:text-sky-400 flex items-center justify-center"
        >
          <Contact class="w-4 h-4" />
        </div>
        <div>
          <h2 class="text-sm font-black text-slate-900 dark:text-white">Contact & Location</h2>
          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            Service zone assignment, merchant contact details, and map coordinates
          </p>
        </div>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        {#if countries.length > 0}
          <div class="space-y-1.5">
            <label
              for="store-country-id"
              class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              <Globe class="w-3.5 h-3.5 text-[#5B4DFF]" />
              <span>Country</span>
            </label>
            <FilterDropdown
              value={countryId || "ALL"}
              allLabel={`Default (${country.current.name})`}
              placeholder="Search country..."
              widthClass="w-full"
              icon={Globe}
              options={countries.map((c) => ({
                value: c.id,
                label: c.name,
                badge: c.code,
              }))}
              onchange={(v) => (countryId = v === "ALL" ? "" : v)}
            />
          </div>
        {/if}

        <div class="space-y-1.5 {countries.length > 0 ? '' : 'sm:col-span-2'}">
          <label
            for="store-zone-id"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Service Zone
          </label>
          <FilterDropdown
            value={zoneId || "ALL"}
            allLabel="Auto-detect from Map Pin"
            placeholder="Search service zone..."
            widthClass="w-full"
            icon={MapPin}
            options={zones.map((z) => ({
              value: z.id,
              label: z.name,
              sublabel: z.city_name || undefined,
            }))}
            onchange={(v) => (zoneId = v === "ALL" ? "" : v)}
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-phone"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Phone Number
          </label>
          <input
            id="store-phone"
            type="tel"
            bind:value={phone}
            placeholder={getCountryPlaceholders(country.code, country.current).phone}
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-email"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Email
          </label>
          <input
            id="store-email"
            type="email"
            bind:value={email}
            placeholder="store@example.com"
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-owner-name"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Owner / Contact Name
          </label>
          <input
            id="store-owner-name"
            type="text"
            bind:value={ownerName}
            placeholder="Owner or store manager name"
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-tax-id"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Tax / VAT ID &amp; Custom VAT % (Optional)
          </label>
          <div class="grid grid-cols-2 gap-2">
            <input
              id="store-tax-id"
              type="text"
              bind:value={taxId}
              placeholder="Tax / VAT ID"
              class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
            <input
              id="store-vat-override"
              type="number"
              min="0"
              max="100"
              step="0.5"
              bind:value={vatRateOverride}
              placeholder="VAT % (blank=default)"
              class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
          </div>
        </div>

        <div class="space-y-3 sm:col-span-2 p-3.5 rounded-2xl bg-slate-50/70 dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800">
          <AddressMapPicker
            bind:address={fullAddress}
            bind:postcode
            bind:city={cityName}
            bind:lat={latitude}
            bind:lng={longitude}
            countryCode={selectedCountryObj.code || country.code}
            oncountrychange={syncCountryFromCode}
            compact
            addressPlaceholder="Enter full street address..."
          />
          <div class="space-y-1.5 pt-1">
            <label
              for="store-landmark"
              class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              <MapPin class="w-3.5 h-3.5 text-[#5B4DFF]" />
              <span>Landmark</span>
            </label>
            <input
              id="store-landmark"
              type="text"
              maxlength={255}
              bind:value={landmark}
              placeholder="e.g. Opposite City Bank / Next to Tube Station"
              class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
          </div>
        </div>

        <div class="hidden">
          <div class="relative">
            <input
              id="store-address"
              type="text"
              value={fullAddress}
              oninput={(e) => handleAddressInput((e.currentTarget as HTMLInputElement).value)}
              onblur={() => setTimeout(() => (showAddrDropdown = false), 180)}
              placeholder="Enter full street address..."
              autocomplete="off"
              class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
            {#if searchingAddr}
              <span class="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] text-slate-400">
                Searching...
              </span>
            {/if}
            {#if showAddrDropdown && addrSuggestions.length > 0}
              <div
                class="absolute left-0 right-0 top-full mt-1 z-30 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-xl max-h-56 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800"
              >
                {#each addrSuggestions as sug}
                  <button
                    type="button"
                    onmousedown={() => pickAddressSuggestion(sug)}
                    class="w-full text-left px-3.5 py-2.5 hover:bg-slate-50 dark:hover:bg-slate-800 flex items-start gap-2.5 cursor-pointer"
                  >
                    <MapPin class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
                    <div class="min-w-0">
                      <div class="text-xs font-bold text-slate-900 dark:text-white truncate">
                        {sug.title}
                      </div>
                      {#if sug.subtitle}
                        <div class="text-[11px] text-slate-500 dark:text-slate-400 truncate">
                          {sug.subtitle}
                        </div>
                      {/if}
                    </div>
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        </div>

        <div class="space-y-1.5">
          <label
            for="store-lat"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Latitude
          </label>
          <input
            id="store-lat"
            type="number"
            step="0.000001"
            bind:value={latitude}
            placeholder={String(country.current.default_lat)}
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-lng"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Longitude
          </label>
          <input
            id="store-lng"
            type="number"
            step="0.000001"
            bind:value={longitude}
            placeholder={String(country.current.default_lng)}
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        {#if zones.length > 0}
          <div class="sm:col-span-2 space-y-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
            <div class="flex items-center justify-between gap-2">
              <div>
                <div class="flex items-center gap-2">
                  <span class="text-xs font-bold text-slate-800 dark:text-slate-200">
                    Virtual Customer Service Zones
                  </span>
                  {#if serviceZoneIds.length > 0}
                    <Badge
                      class="text-[10px] bg-emerald-50 dark:bg-emerald-500/20 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-500/30"
                    >
                      {serviceZoneIds.length} active
                    </Badge>
                  {/if}
                </div>
                <p class="text-[11px] text-slate-500 dark:text-slate-400">
                  Customers inside any selected zone can discover &amp; order from this store without changing its physical address.
                </p>
              </div>
              {#if serviceZoneIds.length > (zoneId ? 1 : 0)}
                <button
                  type="button"
                  onclick={() => (serviceZoneIds = zoneId ? [zoneId] : [])}
                  class="text-[11px] font-semibold text-rose-500 hover:underline cursor-pointer shrink-0"
                >
                  Reset to Primary
                </button>
              {/if}
            </div>
            <div class="flex flex-wrap gap-1.5 max-h-40 overflow-y-auto p-2 rounded-xl bg-slate-50/80 dark:bg-slate-950/60 border border-slate-200/80 dark:border-slate-800">
              {#each zones as z (z.id)}
                {@const isPrimary = zoneId === z.id}
                {@const isChecked = isPrimary || serviceZoneIds.includes(z.id)}
                <button
                  type="button"
                  disabled={isPrimary}
                  onclick={() => toggleServiceZone(z.id)}
                  class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-semibold border transition-all {isChecked
                    ? isPrimary
                      ? 'bg-[#5B4DFF] text-white border-[#5B4DFF] cursor-default'
                      : 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-300 dark:border-emerald-500/40 cursor-pointer'
                    : 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50 cursor-pointer'}"
                >
                  <MapPin class="w-3 h-3 shrink-0" />
                  <span>{z.name}</span>
                  {#if z.city_name}
                    <span class="opacity-65 text-[10px]">({z.city_name})</span>
                  {/if}
                  {#if isPrimary}
                    <span class="ml-0.5 px-1 py-0.2 rounded bg-white/20 text-[9px] font-black uppercase">
                      Primary
                    </span>
                  {/if}
                </button>
              {/each}
            </div>
          </div>
        {/if}
      </div>
    </section>

    <!-- Homepage Global Category Mapping -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
    >
      <div class="flex items-center justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
        <div class="flex items-center gap-2.5">
          <div
            class="w-8 h-8 rounded-xl bg-violet-500/10 text-[#5B4DFF] flex items-center justify-center"
          >
            <Tag class="w-4 h-4" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h2 class="text-sm font-black text-slate-900 dark:text-white">
                Homepage Global Category Mapping
              </h2>
              {#if globalCategoryIds.length > 0}
                <Badge
                  class="text-[10px] bg-violet-50 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 border border-violet-200 dark:border-violet-500/30"
                >
                  {globalCategoryIds.length} selected
                </Badge>
              {/if}
            </div>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              Choose which marketplace homepage categories feature this store
            </p>
          </div>
        </div>

        {#if globalCategoryIds.length > 0}
          <button
            type="button"
            onclick={() => (globalCategoryIds = [])}
            class="text-xs font-semibold text-rose-500 hover:underline cursor-pointer"
          >
            Clear All
          </button>
        {/if}
      </div>

      {#if selectedVerticals.length > 1}
        <div
          class="flex flex-wrap items-center gap-1.5 p-1 rounded-xl bg-slate-100/80 dark:bg-slate-950 border border-slate-200/80 dark:border-slate-800"
          role="tablist"
          aria-label="Category verticals"
        >
          {#each selectedVerticals as v (v)}
            {@const isTabActive = activeCategoryVertical === v}
            {@const vCount = selectedCountForVertical(v)}
            <button
              type="button"
              role="tab"
              aria-selected={isTabActive}
              onclick={() => (activeCategoryVertical = v)}
              class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold transition-all cursor-pointer {isTabActive
                ? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-violet-300 shadow-2xs border border-slate-200/80 dark:border-slate-700'
                : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
            >
              <span>{VERTICAL_LABELS[v] || v}</span>
              {#if vCount > 0}
                <span
                  class="px-1.5 py-0.2 rounded-full text-[10px] font-black {isTabActive
                    ? 'bg-[#5B4DFF]/15 text-[#5B4DFF] dark:text-violet-300'
                    : 'bg-slate-200 dark:bg-slate-800 text-slate-600 dark:text-slate-300'}"
                >
                  {vCount}
                </span>
              {/if}
            </button>
          {/each}
        </div>
      {/if}

      {#if visibleGlobalCategories.length > 0}
        <div class="flex flex-wrap gap-2">
          {#each visibleGlobalCategories as cat (cat.id)}
            {@const selected = globalCategoryIds.includes(cat.id)}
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
              <span>{cat.name || cat.name_bn}</span>
            </button>
          {/each}
        </div>
      {:else}
        <p
          class="text-xs text-slate-400 dark:text-slate-500 italic bg-slate-50 dark:bg-slate-950 rounded-xl px-3.5 py-3 border border-dashed border-slate-200 dark:border-slate-800"
        >
          No global categories found for {VERTICAL_LABELS[activeCategoryVertical] || "selected vertical"}.
        </p>
      {/if}
    </section>

    <!-- Store SEO & Search Metadata -->
    <SeoMetadataSection
      bind:slug={storeSlug}
      bind:metaTitle
      bind:metaDescription
      bind:metaKeywords
      sourceName={businessName}
      sourceDescription={description}
      urlPrefix="/restaurants/"
    />
  {/snippet}

  {#snippet sidebar()}
    <!-- Operations & Status -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
    >
      <div class="flex items-center gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
        <Settings2 class="w-4 h-4 text-[#5B4DFF]" />
        <h2 class="text-sm font-black text-slate-900 dark:text-white">Operations & Status</h2>
      </div>

      <div class="space-y-3.5">
        <div class="space-y-1.5">
          <label
            for="store-status"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Status
          </label>
          <Select.Root
            type="single"
            value={status}
            onValueChange={(v) => {
              if (v) status = v as StoreStatus;
            }}
          >
            <Select.Trigger
              id="store-status"
              class="w-full data-[size=default]:h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 px-3 text-xs font-bold text-slate-900 dark:text-white shadow-2xs"
            >
              <span class="flex items-center gap-2">
                <span
                  class="h-2 w-2 rounded-full {status === 'active'
                    ? 'bg-emerald-500'
                    : status === 'pending'
                      ? 'bg-amber-500'
                      : status === 'suspended'
                        ? 'bg-rose-500'
                        : 'bg-slate-400'}"
                ></span>
                <span>
                  {status === "active"
                    ? "Active"
                    : status === "pending"
                      ? "Pending"
                      : status === "suspended"
                        ? "Suspended"
                        : "Closed"}
                </span>
              </span>
            </Select.Trigger>
            <Select.Content class="rounded-xl border-slate-200 dark:border-slate-700 p-1">
              <Select.Item value="active" label="Active" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-emerald-500"></span>
                  <span>Active</span>
                </span>
              </Select.Item>
              <Select.Item value="pending" label="Pending" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-amber-500"></span>
                  <span>Pending</span>
                </span>
              </Select.Item>
              <Select.Item value="suspended" label="Suspended" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-rose-500"></span>
                  <span>Suspended</span>
                </span>
              </Select.Item>
              <Select.Item value="closed" label="Closed" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-slate-400"></span>
                  <span>Closed</span>
                </span>
              </Select.Item>
            </Select.Content>
          </Select.Root>
        </div>

        <div class="space-y-1.5">
          <label
            for="store-commission"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Commission Rate (%)
          </label>
          <input
            id="store-commission"
            type="number"
            min="0"
            max="100"
            step="0.5"
            bind:value={commissionRate}
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5">
          <label
            for="store-prep-time"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            {terminology.prepTimeLabel} (min)
          </label>
          <input
            id="store-prep-time"
            type="number"
            min="1"
            max="360"
            step="1"
            bind:value={prepTimeAvg}
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>

        <div class="space-y-1.5 pt-2 border-t border-slate-100 dark:border-slate-800">
          <label
            for="store-cod-status"
            class="flex items-center gap-1.5 text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            <Banknote class="w-3.5 h-3.5 text-emerald-600" />
            <span>Cash on Delivery (COD)</span>
          </label>
          <Select.Root
            type="single"
            value={codStatus}
            onValueChange={(v) => {
              if (v) codStatus = v as typeof codStatus;
            }}
          >
            <Select.Trigger
              id="store-cod-status"
              class="w-full data-[size=default]:h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 px-3 text-xs font-bold text-slate-900 dark:text-white shadow-2xs"
            >
              <span class="flex items-center gap-2">
                <span
                  class="h-2 w-2 rounded-full {codStatus === 'approved'
                    ? 'bg-emerald-500'
                    : codStatus === 'pending_approval'
                      ? 'bg-amber-500'
                      : codStatus === 'rejected'
                        ? 'bg-rose-500'
                        : 'bg-slate-400'}"
                ></span>
                <span>
                  {codStatus === "approved"
                    ? "Approved (Enabled)"
                    : codStatus === "pending_approval"
                      ? "Pending Approval"
                      : codStatus === "rejected"
                        ? "Rejected"
                        : "Disabled"}
                </span>
              </span>
            </Select.Trigger>
            <Select.Content class="rounded-xl border-slate-200 dark:border-slate-700 p-1">
              <Select.Item value="disabled" label="Disabled" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-slate-400"></span>
                  <span>Disabled</span>
                </span>
              </Select.Item>
              <Select.Item
                value="pending_approval"
                label="Pending Approval"
                class="rounded-lg text-xs font-semibold"
              >
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-amber-500"></span>
                  <span>Pending Approval</span>
                </span>
              </Select.Item>
              <Select.Item
                value="approved"
                label="Approved (Enabled)"
                class="rounded-lg text-xs font-semibold"
              >
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-emerald-500"></span>
                  <span>Approved (Enabled)</span>
                </span>
              </Select.Item>
              <Select.Item value="rejected" label="Rejected" class="rounded-lg text-xs font-semibold">
                <span class="flex items-center gap-2">
                  <span class="h-2 w-2 rounded-full bg-rose-500"></span>
                  <span>Rejected</span>
                </span>
              </Select.Item>
            </Select.Content>
          </Select.Root>
          <p class="text-[11px] text-slate-400 dark:text-slate-500">
            Super Admin can directly approve/enable or disable COD for this store.
          </p>
        </div>
      </div>
    </section>

    <!-- Fulfillment & Dine-In Capabilities -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3.5"
    >
      <div class="flex items-center gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
        <UtensilsCrossed class="w-4 h-4 text-[#5B4DFF]" />
        <h2 class="text-sm font-black text-slate-900 dark:text-white">Fulfillment & Dine-In Capabilities</h2>
      </div>

      <div class="space-y-2.5">
        <div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 px-3.5 py-2.5">
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">Delivery</p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">Allow rider delivery orders to customer addresses</p>
          </div>
          <Switch bind:checked={deliveryEnabled} aria-label="Enable Delivery" />
        </div>

        <div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 px-3.5 py-2.5">
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">Takeaway / Pickup</p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">Allow customers to collect orders at the counter</p>
          </div>
          <Switch bind:checked={pickupEnabled} aria-label="Enable Takeaway / Pickup" />
        </div>

        <div class="flex items-center justify-between gap-3 rounded-xl border border-indigo-200/80 dark:border-indigo-900/60 bg-indigo-50/50 dark:bg-indigo-950/25 px-3.5 py-2.5">
          <div>
            <p class="text-xs font-bold text-slate-900 dark:text-white">Dine-In & Table Booking</p>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">{dineInVerticalHint}</p>
          </div>
          <Switch
            checked={dineInEnabled}
            onCheckedChange={(v) => {
              dineInTouched = true;
              dineInEnabled = Boolean(v);
            }}
            aria-label="Enable Dine-In & Table Booking"
          />
        </div>
      </div>
    </section>

    <!-- Delivery & Radius Pricing -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3.5"
    >
      <div class="flex items-center gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
        <Truck class="w-4 h-4 text-[#5B4DFF]" />
        <h2 class="text-sm font-black text-slate-900 dark:text-white">Delivery & Radius Pricing</h2>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <div class="space-y-1">
          <label
            for="store-free-radius"
            class="block text-[11px] font-bold text-slate-700 dark:text-slate-300"
          >
            Free Radius ({activeDistanceUnit})
          </label>
          <input
            id="store-free-radius"
            type="number"
            min="0"
            step="0.5"
            bind:value={freeDeliveryRadius}
            placeholder="0"
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>
        <div class="space-y-1">
          <label
            for="store-max-radius"
            class="block text-[11px] font-bold text-slate-700 dark:text-slate-300"
          >
            Max Radius ({activeDistanceUnit})
          </label>
          <input
            id="store-max-radius"
            type="number"
            min="0"
            step="0.5"
            bind:value={maxDeliveryRadius}
            placeholder="No limit"
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>
        <div class="space-y-1">
          <label
            for="store-free-min-order"
            class="block text-[11px] font-bold text-slate-700 dark:text-slate-300"
          >
            Free Min Order ({activeCurrencySymbol})
          </label>
          <input
            id="store-free-min-order"
            type="number"
            min="0"
            step="0.5"
            bind:value={freeDeliveryMinOrderMajor}
            placeholder="0"
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>
        <div class="space-y-1">
          <label
            for="store-extra-charge"
            class="block text-[11px] font-bold text-slate-700 dark:text-slate-300"
          >
            Extra / {activeDistanceUnit} ({activeCurrencySymbol})
          </label>
          <input
            id="store-extra-charge"
            type="number"
            min="0"
            step="0.5"
            bind:value={extraPerMileChargeMajor}
            placeholder="0"
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
        </div>
      </div>
    </section>

    <!-- Visibility & Badges -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3"
    >
      <h2 class="text-sm font-black text-slate-900 dark:text-white pb-2 border-b border-slate-100 dark:border-slate-800">
        Visibility & Badges
      </h2>

      <div
        class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
      >
        <label for="switch-verified" class="cursor-pointer select-none space-y-0.5">
          <span class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100">
            <BadgeCheck class="w-3.5 h-3.5 text-sky-500" />
            <span>Verified</span>
          </span>
          <span class="block text-[10px] text-slate-500 dark:text-slate-400">
            Show blue badge
          </span>
        </label>
        <Switch id="switch-verified" bind:checked={isVerified} />
      </div>

      <div
        class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
      >
        <label for="switch-featured" class="cursor-pointer select-none space-y-0.5">
          <span class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100">
            <Sparkles class="w-3.5 h-3.5 text-amber-500" />
            <span>Homepage Featured</span>
          </span>
          <span class="block text-[10px] text-slate-500 dark:text-slate-400">
            Show in top listings
          </span>
        </label>
        <Switch id="switch-featured" bind:checked={isFeatured} />
      </div>

      <div
        class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
      >
        <label for="switch-busy" class="cursor-pointer select-none space-y-0.5">
          <span class="flex items-center gap-1.5 text-xs font-bold text-slate-800 dark:text-slate-100">
            <Flame class="w-3.5 h-3.5 text-amber-600" />
            <span>Busy Mode</span>
          </span>
          <span class="block text-[10px] text-slate-500 dark:text-slate-400">
            High order volume
          </span>
        </label>
        <Switch id="switch-busy" bind:checked={isBusy} />
      </div>
    </section>

    <!-- Store Media -->
    <section
      class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
    >
      <div class="flex items-center gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
        <ImageIcon class="w-4 h-4 text-[#5B4DFF]" />
        <h2 class="text-sm font-black text-slate-900 dark:text-white">Store Media</h2>
      </div>

      <div class="space-y-4">
        <ImageUploadField
          label="Store Logo"
          bind:value={logoUrl}
          folder="stores"
          aspect="square"
          hint="Recommended: 512×512px square (PNG/JPG/WebP, max 2MB)"
        />

        <ImageUploadField
          label="Cover / Banner Image"
          bind:value={coverImageUrl}
          folder="stores"
          aspect="banner"
          hint="Recommended: 1200×400px landscape (PNG/JPG/WebP)"
        />
      </div>
    </section>

    {#if mode === "create"}
      <!-- Merchant Portal Login (Required on Create) -->
      <section
        class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3.5"
      >
        <div class="flex items-center justify-between gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
          <div class="flex items-center gap-2 min-w-0">
            <KeyRound class="w-4 h-4 text-[#5B4DFF] shrink-0" />
            <div class="min-w-0">
              <h2 class="text-sm font-black text-slate-900 dark:text-white">
                Merchant Portal Login <span class="text-rose-500">*</span>
              </h2>
              <p class="text-[11px] text-slate-500 dark:text-slate-400">
                Link an existing merchant user or create dedicated login credentials
              </p>
            </div>
          </div>
          {#if phone.trim() || email.trim()}
            <button
              type="button"
              onclick={() => {
                if (phone.trim()) ownerPhone = phone.trim();
                if (email.trim()) ownerEmail = email.trim();
                if (fieldErrors.owner_phone) fieldErrors = {};
              }}
              class="shrink-0 text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
            >
              Use Store Contact
            </button>
          {/if}
        </div>

        <div class="space-y-3">
          <div class="space-y-1">
            <label
              for="owner-login-email"
              class="block text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              Owner Login Email
            </label>
            <input
              id="owner-login-email"
              type="email"
              bind:value={ownerEmail}
              placeholder="owner@store.com"
              class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
          </div>

          <div class="space-y-1" data-field="owner_phone">
            <label
              for="owner-login-phone"
              class="block text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              Owner Login Phone <span class="text-rose-500">*</span>
            </label>
            <input
              id="owner-login-phone"
              type="tel"
              bind:value={ownerPhone}
              oninput={() => { if (fieldErrors.owner_phone) fieldErrors = {}; }}
              placeholder={getCountryPlaceholders(country.code, country.current).phone}
              class="w-full h-9 px-3 rounded-xl border bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.owner_phone))}"
            />
            {#if fieldErrors.owner_phone}
              <p class="text-[11px] font-semibold text-rose-600">{fieldErrors.owner_phone}</p>
            {/if}
          </div>

          <div class="space-y-1" data-field="owner_password">
            <label
              for="owner-login-password"
              class="block text-xs font-bold text-slate-700 dark:text-slate-300"
            >
              Initial Password
            </label>
            <div class="relative">
              <input
                id="owner-login-password"
                type={showOwnerPassword ? "text" : "password"}
                bind:value={ownerPassword}
                oninput={() => { if (fieldErrors.owner_password) fieldErrors = {}; }}
                placeholder="Min 6 chars (leave blank to link existing merchant)"
                class="w-full h-9 pl-3 pr-9 rounded-xl border bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.owner_password))}"
              />
              <button
                type="button"
                onclick={() => (showOwnerPassword = !showOwnerPassword)}
                class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 cursor-pointer"
                aria-label={showOwnerPassword ? "Hide password" : "Show password"}
              >
                {#if showOwnerPassword}
                  <EyeOff class="w-3.5 h-3.5" />
                {:else}
                  <Eye class="w-3.5 h-3.5" />
                {/if}
              </button>
            </div>
            {#if fieldErrors.owner_password}
              <p class="text-[11px] font-semibold text-rose-600">{fieldErrors.owner_password}</p>
            {/if}
            <p class="text-[10px] text-slate-400 dark:text-slate-500">
              Provide a dedicated Merchant phone/email + password (min 6 chars) for a new owner, or leave password blank to link an existing non-admin user.
            </p>
          </div>
        </div>
      </section>
    {/if}
  {/snippet}
</EntityFormLayout>
