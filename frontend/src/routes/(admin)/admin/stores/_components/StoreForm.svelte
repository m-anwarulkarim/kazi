<script lang="ts">
  import EntityFormLayout from "$lib/components/shared/EntityFormLayout.svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import { toast } from "svelte-sonner";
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
  } from "lucide-svelte";
  import { BUSINESS_TYPES } from "../_lib/constants";
  import type {
    AdminStoreItem,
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

  let {
    mode,
    initialStore = null,
    zones = [],
    globalCategories = [],
    saving = false,
    onSave,
  }: {
    mode: "create" | "edit";
    initialStore?: AdminStoreItem | null;
    zones: ZoneOption[];
    globalCategories: GlobalCategoryOption[];
    saving?: boolean;
    onSave: (payload: Record<string, unknown>, businessName: string) => void | Promise<void>;
  } = $props();

  function resolveInitialZoneId(st: AdminStoreItem | null, zoneList: ZoneOption[]): string {
    if (!st) return zoneList[0]?.id ?? "";
    let resolved = st.zone_id || st.zone?.id || "";
    if (!resolved && (st.zone?.name || st.zone_name)) {
      const target = (st.zone?.name || st.zone_name || "").trim().toLowerCase();
      const matched = zoneList.find((z) => z.name.trim().toLowerCase() === target);
      if (matched) resolved = matched.id;
    }
    return resolved;
  }

  let businessName = $state(initialStore?.business_name ?? "");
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
  let globalCategoryIds = $state<string[]>(
    Array.isArray(initialStore?.global_category_ids)
      ? [...initialStore.global_category_ids]
      : [],
  );
  let logoUrl = $state(initialStore?.logo_url ?? "");
  let coverImageUrl = $state(initialStore?.cover_image_url ?? "");

  // When zones finish loading in create mode, default to the first zone if none selected yet
  $effect(() => {
    if (mode === "create" && !zoneId && zones.length > 0) {
      zoneId = zones[0].id;
    }
    if (mode === "edit" && initialStore && !zoneId && zones.length > 0) {
      const resolved = resolveInitialZoneId(initialStore, zones);
      if (resolved) zoneId = resolved;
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
      ["grocery", "grocery_mart", "supermarket", "super_store", "convenience_store", "corner_shop", "pound_store", "retail"].includes(cv)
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
        const results = await userLocation.searchPlaces(q, { signal: addrAbort.signal });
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

  function pickAddressSuggestion(s: PlaceSuggestion) {
    fullAddress = s.address || s.title;
    latitude = s.lat;
    longitude = s.lng;
    showAddrDropdown = false;
    addrSuggestions = [];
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

    if (pharmacyField?.required && !drugLicenseNumber.trim()) {
      toast.error(`${pharmacyField.labelEn} is required for pharmacy stores`);
      return;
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
      is_verified: isVerified,
      is_featured: isFeatured,
      is_busy: isBusy,
      global_category_ids: globalCategoryIds,
      service_ids: serviceIds,
      drug_license_number: drugLicenseNumber.trim(),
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
        <div class="space-y-1.5 sm:col-span-2">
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
            placeholder="e.g. Fresh Market or Bistro"
            class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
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
            {#each BUSINESS_TYPES as bt (bt.value)}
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
              required={pharmacyField.required}
              bind:value={drugLicenseNumber}
              placeholder="e.g. DL-2024-000123"
              class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
            />
          </div>
        {/if}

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
        <div class="space-y-1.5 sm:col-span-2">
          <label
            for="store-zone-id"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Service Zone
          </label>
          <select
            id="store-zone-id"
            bind:value={zoneId}
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="">Select Zone</option>
            {#each zones as z (z.id)}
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
            Phone Number
          </label>
          <input
            id="store-phone"
            type="tel"
            bind:value={phone}
            placeholder="+880... / +44... / +1..."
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
            countryCode={country.code}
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
          <select
            id="store-status"
            bind:value={status}
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="active">Active</option>
            <option value="pending">Pending</option>
            <option value="suspended">Suspended</option>
            <option value="closed">Closed</option>
          </select>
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
          <select
            id="store-cod-status"
            bind:value={codStatus}
            class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-sm font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          >
            <option value="disabled">Disabled</option>
            <option value="pending_approval">Pending Approval</option>
            <option value="approved">Approved (Enabled)</option>
            <option value="rejected">Rejected</option>
          </select>
          <p class="text-[11px] text-slate-400 dark:text-slate-500">
            Super Admin can directly approve/enable or disable COD for this store.
          </p>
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

      <div class="space-y-3">
        <div class="space-y-1.5">
          <label
            for="store-logo-url"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Logo URL
          </label>
          <input
            id="store-logo-url"
            type="url"
            bind:value={logoUrl}
            placeholder="https://..."
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
          <p class="text-[11px] text-slate-400 dark:text-slate-500">
            Recommended: 512×512px square (PNG/JPG/WebP, max 2MB)
          </p>
          {#if logoUrl.trim()}
            <div class="pt-1">
              <img
                src={logoUrl.trim()}
                alt="Store logo preview"
                class="w-14 h-14 rounded-xl object-cover border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800"
              />
            </div>
          {/if}
        </div>

        <div class="space-y-1.5">
          <label
            for="store-cover-url"
            class="block text-xs font-bold text-slate-700 dark:text-slate-300"
          >
            Cover Image URL
          </label>
          <input
            id="store-cover-url"
            type="url"
            bind:value={coverImageUrl}
            placeholder="https://..."
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
          />
          {#if coverImageUrl.trim()}
            <div class="pt-1">
              <img
                src={coverImageUrl.trim()}
                alt="Store cover preview"
                class="w-full h-24 rounded-xl object-cover border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800"
              />
            </div>
          {/if}
        </div>
      </div>
    </section>
  {/snippet}
</EntityFormLayout>
