<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { country } from "$lib/stores/country.svelte";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import { userLocation, type PlaceSuggestion } from "$lib/stores/location.svelte";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { WORLD_COUNTRY_DIALS } from "$lib/data/country-dial-codes";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import * as Popover from "$lib/components/ui/popover/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { toast } from "svelte-sonner";
  import SignupVisualPanel from "./_components/SignupVisualPanel.svelte";
  import CountryFlag from "$lib/components/CountryFlag.svelte";
  import { parseForm, firstInvalid, type FormErrors } from "$lib/validation/zod-form";
  import { registerSchema, REGISTER_FIELD_IDS, REGISTER_FIELD_ORDER } from "./_lib/schema";
  import {
    Store,
    User,
    Mail,
    MapPin,
    CheckCircle2,
    XCircle,
    Loader2,
    ArrowRight,
    ChevronDown,
    ChevronUp,
    Search,
    Check,
    Sparkles,
    Plus,
    X,
    LayoutGrid,
    UtensilsCrossed,
    CookingPot,
    ShoppingBag,
    ShoppingCart,
    Pill,
    Cake,
    Shirt,
    Laptop,
    Car,
    Package,
    Wrench,
    Coffee,
    Flower2,
    Gift,
    PoundSterling
  } from "lucide-svelte";

  interface TreeService {
    id: string;
    slug: string;
    name: string;
    name_bn?: string | null;
    icon?: string | null;
    sort_order?: number;
  }

  interface TreeVertical {
    id: string;
    slug: string;
    name: string;
    name_bn?: string | null;
    icon?: string | null;
    sort_order?: number;
    services: TreeService[];
  }

  interface FlatServiceOption {
    id: string;
    slug: string;
    name: string;
    icon: string;
    verticalId: string;
    verticalSlug: string;
    verticalName: string;
  }

  // Sentinel: merchant wants a type that is not listed; admin reviews the typed name.
  const OTHER_TYPE = "other";

  function resolveServiceIcon(iconKey?: string | null, slug?: string) {
    const key = (iconKey || slug || "").toLowerCase();
    switch (key) {
      case "utensils":
      case "restaurant":
      case "food_delivery":
        return UtensilsCrossed;
      case "cooking-pot":
      case "cloud_kitchen":
        return CookingPot;
      case "croissant":
      case "cake":
      case "bakery":
        return Cake;
      case "shopping-cart":
      case "grocery":
        return ShoppingCart;
      case "shopping-bag":
      case "supermarket":
      case "grocery_retail":
        return ShoppingBag;
      case "pound-sterling":
      case "pound_store":
        return PoundSterling;
      case "shirt":
      case "fashion":
        return Shirt;
      case "cpu":
      case "laptop":
      case "electronics":
        return Laptop;
      case "pill":
      case "pharmacy":
      case "pharmacy_health":
        return Pill;
      case "car":
      case "ride":
      case "rides_mobility":
        return Car;
      case "package":
      case "parcel":
      case "parcel_courier":
        return Package;
      case "wrench":
      case "home_service":
      case "home_services":
        return Wrench;
      case "coffee":
      case "cafe":
        return Coffee;
      case "flower":
      case "florist":
        return Flower2;
      case "gift":
        return Gift;
      default:
        return Store;
    }
  }

  // Unified smart focus ring across every Input, Textarea & Select.Trigger
  // Theme-token based so fields follow every public theme (light, dark, glass, aurora).
  const smartFocus =
    "bg-muted hover:bg-accent focus:bg-card border-border text-foreground caret-orange-500 placeholder:text-muted-foreground focus-visible:border-orange-500 focus-visible:ring-2 focus-visible:ring-orange-500/25 transition-all";

  // 100% dynamic country-scoped Vertical -> Service tree loaded strictly from GET /api/v1/services/tree
  let serviceTree = $state<TreeVertical[]>([]);
  let servicesLoading = $state(true);
  let servicesError = $state("");
  let servicesFetchSeq = 0;

  let businessType = $state("");
  /** Extra services beyond the primary businessType, for a Superstore-style multi-service store
   * (e.g. Grocery + Pharmacy). Sent as service_ids alongside business_type; purely additive, so
   * a store that never touches this keeps behaving exactly as a single-service signup always did. */
  let extraServiceIds = $state<string[]>([]);
  let showExtraServices = $state(false);
  let extraServiceQuery = $state("");
  let extraServiceDropdownOpen = $state(false);

  let flatServices = $derived.by<FlatServiceOption[]>(() =>
    serviceTree.flatMap((v) =>
      (v.services || []).map((s) => ({
        id: s.id,
        slug: s.slug,
        name: s.name,
        icon: s.icon || v.icon || s.slug,
        verticalId: v.id,
        verticalSlug: v.slug,
        verticalName: v.name
      }))
    )
  );

  let selectedExtraServices = $derived(
    extraServiceIds
      .map((slug) => flatServices.find((s) => s.slug === slug))
      .filter((s): s is FlatServiceOption => s !== undefined && s.slug !== businessType)
  );

  let filteredExtraTree = $derived.by(() => {
    const q = extraServiceQuery.trim().toLowerCase();
    return serviceTree
      .map((v) => {
        const services = (v.services || []).filter((s) => {
          if (s.slug === businessType) return false;
          if (extraServiceIds.includes(s.slug)) return false;
          if (!q) return true;
          return (
            s.name.toLowerCase().includes(q) ||
            s.slug.toLowerCase().includes(q) ||
            v.name.toLowerCase().includes(q)
          );
        });
        return { ...v, services };
      })
      .filter((v) => v.services.length > 0);
  });

  function addExtraService(slug: string) {
    if (!slug || slug === businessType || extraServiceIds.includes(slug)) return;
    extraServiceIds = [...extraServiceIds, slug];
    extraServiceQuery = "";
    extraServiceDropdownOpen = false;
  }

  function removeExtraService(slug: string) {
    extraServiceIds = extraServiceIds.filter((s) => s !== slug);
  }

  /** "Show All Services" modal — a non-intrusive vertical-grouped browser over the full
   * serviceTree, letting the applicant set a Primary service or toggle an Additional one
   * without scrolling through the single-select dropdown or the small inline search. */
  let showAllServicesModal = $state(false);
  let allServicesQuery = $state("");

  let filteredAllServicesTree = $derived.by(() => {
    const q = allServicesQuery.trim().toLowerCase();
    if (!q) return serviceTree;
    return serviceTree
      .map((v) => ({
        ...v,
        services: (v.services || []).filter(
          (s) =>
            s.name.toLowerCase().includes(q) ||
            s.slug.toLowerCase().includes(q) ||
            v.name.toLowerCase().includes(q)
        )
      }))
      .filter((v) => v.services.length > 0);
  });

  function setPrimaryFromModal(slug: string) {
    businessType = slug;
    if (extraServiceIds.includes(slug)) {
      extraServiceIds = extraServiceIds.filter((s) => s !== slug);
    }
  }

  function toggleAdditionalFromModal(slug: string) {
    if (slug === businessType) return;
    if (extraServiceIds.includes(slug)) {
      removeExtraService(slug);
    } else {
      addExtraService(slug);
    }
  }

  let businessName = $state("");
  let customType = $state("");
  let customDetails = $state("");
  let fullName = $state("");
  let selectedCountry = $state("BD");
  let phone = $state("");
  let channel = $state<"sms" | "whatsapp">("sms");
  let email = $state("");
  let pickupAddress = $state("");
  let pinnedLat = $state<number | null>(null);
  let pinnedLng = $state<number | null>(null);
  let password = $state("");
  let confirmPassword = $state("");
  let showPassword = $state(false);
  let showConfirmPassword = $state(false);

  // Expanded point-by-point address suggestions (no browser native autofill, no map, no GPS button)
  let suggestions = $state<PlaceSuggestion[]>([]);
  let searchingAddress = $state(false);
  let showSuggestions = $state(false);
  let addrTimer: ReturnType<typeof setTimeout> | undefined;
  let addrAbort: AbortController | undefined;

  // Live duplicate-check (phone / email) — validated on this page, before the user
  // ever submits, instead of only surfacing as a 409 after a full round trip.
  type Availability = "idle" | "checking" | "available" | "taken";
  let availabilitySeq = 0;
  let phoneAvailability = $state<Availability>("idle");
  let emailAvailability = $state<Availability>("idle");
  let availabilityTimer: ReturnType<typeof setTimeout> | undefined;
  let availabilityAbort: AbortController | undefined;

  let submitting = $state(false);
  let errorMsg = $state("");
  /** one message per invalid field (from the Zod schema); cleared as the person edits */
  let fieldErrors = $state<FormErrors>({});
  // An error disappears as soon as that field is edited.
  let previousValues: Record<string, string> = {};
  $effect(() => {
    const current: Record<string, string> = { businessName, customType, fullName, phone, email, pickupAddress, password, confirmPassword };
    untrack(() => {
      const cleared = Object.keys(fieldErrors).filter((k) => k in previousValues && previousValues[k] !== current[k]);
      if (cleared.length) fieldErrors = Object.fromEntries(Object.entries(fieldErrors).filter(([k]) => !cleared.includes(k)));
    });
    previousValues = current;
  });

  let countryPickerOpen = $state(false);
  let countrySearch = $state("");

  let activeCountry = $derived(WORLD_COUNTRY_DIALS.find((c) => c.code === selectedCountry) ?? WORLD_COUNTRY_DIALS[0]);
  let filteredCountries = $derived.by(() => {
    const q = countrySearch.trim().toLowerCase();
    if (!q) return WORLD_COUNTRY_DIALS;
    return WORLD_COUNTRY_DIALS.filter(
      (c) => c.code.toLowerCase().includes(q) || c.dial.includes(q) || c.name.toLowerCase().includes(q)
    );
  });
  let isOtherType = $derived(businessType === OTHER_TYPE);
  let activeService = $derived(flatServices.find((s) => s.slug === businessType) ?? null);
  let phoneValid = $derived(Boolean(phone.trim() && normalizePhone(phone, selectedCountry)));
  let emailValid = $derived(/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim()));
  let isBn = $derived(i18n.isBangla);

  async function fetchServicesTreeForCountry(countryCode: string, preferredSlug?: string | null) {
    const seq = ++servicesFetchSeq;
    servicesLoading = true;
    servicesError = "";
    try {
      const code = (countryCode || "BD").toUpperCase();
      const matchedCountry = country.countries.find((c) => c.code.toUpperCase() === code);
      // Pass both X-Country-Code and X-Country-ID (empty string if unknown so stale global
      // X-Country-ID never overrides the explicitly selected country on this form).
      const res = await api.get<TreeVertical[]>("/services/tree", {
        "X-Country-Code": code,
        "X-Country-ID": matchedCountry?.id ?? ""
      });
      if (seq !== servicesFetchSeq) return;

      const tree = res.success && Array.isArray(res.data) ? res.data : [];
      serviceTree = tree;

      const enabledSlugs = new Set(tree.flatMap((v) => (v.services || []).map((s) => s.slug)));

      // Prune any extra services not enabled in the newly selected country
      extraServiceIds = extraServiceIds.filter((slug) => enabledSlugs.has(slug));

      // Keep or default primary businessType
      if (preferredSlug && enabledSlugs.has(preferredSlug)) {
        businessType = preferredSlug;
      } else if (businessType !== OTHER_TYPE && !enabledSlugs.has(businessType)) {
        const firstSlug = tree[0]?.services?.[0]?.slug ?? "";
        businessType = firstSlug || OTHER_TYPE;
      }
    } catch {
      if (seq !== servicesFetchSeq) return;
      serviceTree = [];
      extraServiceIds = [];
      servicesError = "Could not load available services for this country.";
    } finally {
      if (seq === servicesFetchSeq) {
        servicesLoading = false;
      }
    }
  }

  // Keep selectedCountry synced when user switches country in the global navbar CountrySwitcher
  let lastGlobalCountry = "";
  $effect(() => {
    const globalCode = country.code;
    if (!globalCode || globalCode === lastGlobalCountry) return;
    lastGlobalCountry = globalCode;
    if (WORLD_COUNTRY_DIALS.some((c) => c.code === globalCode)) {
      selectedCountry = globalCode;
    }
  });

  // Immediately re-fetch /services/tree whenever selectedCountry changes
  let lastFetchedCountry = "";
  $effect(() => {
    const cc = selectedCountry;
    if (!cc || cc === lastFetchedCountry) return;
    lastFetchedCountry = cc;
    const urlType = untrack(() => page.url.searchParams.get("type"));
    void fetchServicesTreeForCountry(cc, urlType);
  });

  // Never allow primary businessType to remain duplicated in extraServiceIds
  $effect(() => {
    const primary = businessType;
    untrack(() => {
      if (primary && extraServiceIds.includes(primary)) {
        extraServiceIds = extraServiceIds.filter((s) => s !== primary);
      }
    });
  });

  function handlePhoneInput(raw: string) {
    const trimmed = raw.trim();
    if (trimmed.startsWith("+")) {
      const matched = [...WORLD_COUNTRY_DIALS]
        .sort((a, b) => b.dial.length - a.dial.length)
        .find((c) => trimmed.startsWith(c.dial));
      if (matched) {
        selectedCountry = matched.code;
        phone = trimmed.slice(matched.dial.length).replace(/\D/g, "");
        scheduleAvailabilityCheck();
        return;
      }
    }
    phone = raw.replace(/[^\d\s-]/g, "");
    scheduleAvailabilityCheck();
  }

  function handleEmailInput(raw: string) {
    email = raw;
    scheduleAvailabilityCheck();
  }

  function scheduleAvailabilityCheck() {
    clearTimeout(availabilityTimer);
    availabilityTimer = setTimeout(runAvailabilityCheck, 500);
  }

  async function runAvailabilityCheck() {
    const normPhone = normalizePhone(phone, selectedCountry);
    const hasEmail = emailValid;
    if (!normPhone) phoneAvailability = "idle";
    if (!hasEmail) emailAvailability = "idle";
    if (!normPhone && !hasEmail) {
      availabilitySeq++;
      return;
    }
    if (normPhone) phoneAvailability = "checking";
    if (hasEmail) emailAvailability = "checking";

    const myCheck = ++availabilitySeq;
    try {
      const params = new URLSearchParams();
      if (normPhone) params.set("phone", normPhone);
      if (hasEmail) params.set("email", email.trim());
      const res = await api.get<{ phone_taken: boolean; email_taken: boolean }>(
        `/restaurants/signup/check-availability?${params.toString()}`
      );
      if (myCheck !== availabilitySeq) return; // a newer check superseded this one
      if (res.success && res.data) {
        if (normPhone) phoneAvailability = res.data.phone_taken ? "taken" : "available";
        if (hasEmail) emailAvailability = res.data.email_taken ? "taken" : "available";
      }
    } catch {
      // Silent: the final submit still performs an authoritative server-side check.
      if (myCheck !== availabilitySeq) return;
      if (normPhone) phoneAvailability = "idle";
      if (hasEmail) emailAvailability = "idle";
    }
  }

  onMount(() => {
    // Auto-select country from detected market
    if (country.code && WORLD_COUNTRY_DIALS.some((c) => c.code === country.code)) {
      selectedCountry = country.code;
    }
    void country.init().then(() => {
      if (country.code && WORLD_COUNTRY_DIALS.some((c) => c.code === country.code)) {
        selectedCountry = country.code;
      }
    });
    return () => {
      clearTimeout(addrTimer);
      clearTimeout(availabilityTimer);
      addrAbort?.abort();
      availabilityAbort?.abort();
    };
  });

  function normalizePhone(raw: string, cc: string): string | null {
    const digits = raw.replace(/\D/g, "");
    if (cc === "BD") {
      if (/^01[3-9]\d{8}$/.test(digits)) return `+880${digits.slice(1)}`;
      if (/^8801[3-9]\d{8}$/.test(digits)) return `+${digits}`;
      if (/^1[3-9]\d{8}$/.test(digits)) return `+880${digits}`;
      return null;
    }
    if (cc === "GB") {
      if (/^07\d{9}$/.test(digits)) return `+44${digits.slice(1)}`;
      if (/^447\d{9}$/.test(digits)) return `+${digits}`;
      if (/^7\d{9}$/.test(digits)) return `+44${digits}`;
      return null;
    }
    if (cc === "US" || cc === "CA") {
      if (/^\d{10}$/.test(digits)) return `+1${digits}`;
      if (/^1\d{10}$/.test(digits)) return `+${digits}`;
      return null;
    }
    const dialDigits = (WORLD_COUNTRY_DIALS.find((c) => c.code === cc)?.dial || "+880").replace(/\D/g, "");
    const localDigits = digits.startsWith(dialDigits)
      ? digits.slice(dialDigits.length)
      : digits.replace(/^0+/, "");
    return localDigits.length >= 6 && localDigits.length <= 13 ? `+${dialDigits}${localDigits}` : null;
  }

  function handleAddressInput(val: string) {
    pickupAddress = val;
    errorMsg = "";
    clearTimeout(addrTimer);
    addrAbort?.abort();
    const q = val.trim();
    if (q.length < 2) {
      suggestions = [];
      showSuggestions = false;
      searchingAddress = false;
      return;
    }
    searchingAddress = true;
    addrTimer = setTimeout(async () => {
      addrAbort = new AbortController();
      try {
        // Expanded point-by-point search (Photon + Nominatim)
        const res = await userLocation.searchPlaces(q, { signal: addrAbort.signal });
        suggestions = res;
        showSuggestions = res.length > 0;
      } catch {
        suggestions = [];
        showSuggestions = false;
      } finally {
        searchingAddress = false;
      }
    }, 260);
  }

  function selectSuggestion(s: PlaceSuggestion) {
    pickupAddress = s.address || s.title;
    pinnedLat = s.lat;
    pinnedLng = s.lng;
    if (s.countryCode && WORLD_COUNTRY_DIALS.some((c) => c.code === s.countryCode)) {
      selectedCountry = s.countryCode;
    }
    showSuggestions = false;
    suggestions = [];
  }

  async function handleFormSubmit(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";

    const parsed = parseForm(
      registerSchema({
        isOtherType,
        countryCode: selectedCountry,
        phoneExample: activeCountry.placeholder,
        normalizePhone: (raw) => normalizePhone(raw, selectedCountry),
        phoneTaken: phoneAvailability === "taken",
        emailTaken: emailAvailability === "taken"
      }),
      { businessName, customType, fullName, phone, email, pickupAddress, password, confirmPassword }
    );
    fieldErrors = parsed.errors;
    if (!parsed.ok) {
      const first = firstInvalid([...REGISTER_FIELD_ORDER], parsed.errors);
      errorMsg = first ? parsed.errors[first] : "Please check your details.";
      if (first) document.getElementById(REGISTER_FIELD_IDS[first])?.focus();
      return;
    }
    const normPhone = normalizePhone(phone, selectedCountry) as string;

    submitting = true;
    try {
      const res = await api.post<{ session_id: string; phone: string }>("/restaurants/signup/send-phone-code", {
        business_type: businessType,
        ...(isOtherType ? { custom_type: customType.trim(), custom_details: customDetails.trim() } : {}),
        business_name: businessName.trim(),
        full_name: fullName.trim(),
        phone: normPhone,
        country_code: selectedCountry,
        email: email.trim(),
        pickup_address: pickupAddress.trim(),
        latitude: pinnedLat,
        longitude: pinnedLng,
        ...(!isOtherType && extraServiceIds.length
          ? { service_ids: extraServiceIds.filter((id) => id !== businessType) }
          : {}),
        password,
        channel
      });
      if (res.success && res.data?.session_id) {
        toast.success("Verification code sent to your phone");
        await goto(`/merchant/register/verify-phone?session=${res.data.session_id}`);
      } else {
        errorMsg = res.error || res.message || "Could not start signup. Please check your details.";
      }
    } catch (err: any) {
      errorMsg = err?.message || "Network error. Please try again.";
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>Become a Merchant | KAZI</title>
</svelte:head>

<div class="min-h-[calc(100vh-4rem)] bg-background text-foreground flex flex-col font-sans relative overflow-hidden">
  <!-- Ambient glow — mirrors the login page -->
  <div class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-amber-500/15 blur-[130px] pointer-events-none"></div>
  <div class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[140px] pointer-events-none"></div>
  <div class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-rose-500/15 blur-[130px] pointer-events-none"></div>
  <!-- Grid pattern -->
  <div class="absolute inset-0 bg-[linear-gradient(to_right,rgba(128,128,128,0.09)_1px,transparent_1px),linear-gradient(to_bottom,rgba(128,128,128,0.09)_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"></div>

  <!-- Main 2-Column Content -->
  <main class="relative z-10 flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-stretch">
      <!-- Right Column on Desktop: Registration Form -->
      <div class="order-1 lg:order-2 lg:col-span-7">
        <!-- Form Card — glass card matching login -->
        <div class="bg-card/85 backdrop-blur-2xl border border-border rounded-3xl p-6 sm:p-8 shadow-2xl relative overflow-hidden">
          <div class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-amber-500 via-orange-500 to-rose-500"></div>

        <div class="space-y-2 mb-6">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-orange-500/15 border border-orange-500/30 text-orange-600 text-xs font-bold mb-1">
            <Store class="w-3.5 h-3.5 text-orange-500" />
            <span>{t('ui_new_merchant_registration')}</span>
          </div>
          <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-foreground">
            {t('ui_become_a_merchant')}
          </h1>
          <p class="text-sm text-muted-foreground">
            {t('ui_one_shop_or_a_national_brand_sign_up_takes')}
          </p>
        </div>

        <form onsubmit={handleFormSubmit} novalidate autocomplete="off"class="space-y-5">
          <!-- Business Name & Your Name -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <Label for="ms-business-name" class="text-xs font-semibold text-foreground/80">
                {t('ui_business_name')}
              </Label>
              <div class="relative">
                <Store class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-business-name"
                  aria-invalid={fieldErrors.businessName ? "true" : undefined}
                  type="text"
                  required
                  bind:value={businessName}
                  placeholder="e.g. Green Valley Store"
                  class="h-11 pl-9 {smartFocus}"
                />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="ms-your-name" class="text-xs font-semibold text-foreground/80">
                {t('co_name')}
              </Label>
              <div class="relative">
                <User class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-your-name"
                  aria-invalid={fieldErrors.fullName ? "true" : undefined}
                  type="text"
                  required
                  bind:value={fullName}
                  placeholder="Full name"
                  class="h-11 pl-9 {smartFocus}"
                />
              </div>
            </div>
          </div>

          <!-- Mobile Number + Email Address -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-2">
              <div class="flex items-center justify-between gap-2">
                <Label for="ms-phone" class="text-xs font-semibold text-foreground/80">
                  {t('mobile_number_23')}
                </Label>
                {#if phoneAvailability === "checking"}
                  <span class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
                    <Loader2 class="w-3 h-3 animate-spin" /> {t('checking')}
                  </span>
                {:else if phoneAvailability === "taken"}
                  <span class="text-[11px] font-semibold text-destructive inline-flex items-center gap-1">
                    <XCircle class="w-3 h-3" /> {t('ui_already_registered')}
                  </span>
                {:else if phoneAvailability === "available"}
                  <span class="text-[11px] font-semibold text-emerald-600 inline-flex items-center gap-1">
                    <CheckCircle2 class="w-3 h-3" /> {t('available')}
                  </span>
                {:else if phoneValid}
                  <span class="text-[11px] font-semibold text-amber-600 inline-flex items-center gap-1">
                    <CheckCircle2 class="w-3 h-3" /> {activeCountry.name}
                  </span>
                {:else}
                  <span class="text-[11px] text-muted-foreground">{activeCountry.hint}</span>
                {/if}
              </div>
              <div class="flex items-center h-11 rounded-lg border {phoneAvailability === 'taken' ? 'border-destructive' : 'border-border'} bg-muted focus-within:border-orange-500 focus-within:ring-2 focus-within:ring-orange-500/25 transition-all overflow-hidden">
                <Popover.Root bind:open={countryPickerOpen}>
                  <Popover.Trigger
                    type="button"
                    class="h-full inline-flex items-center gap-1.5 px-3 shrink-0 text-xs font-bold bg-muted hover:bg-accent border-r border-border text-foreground cursor-pointer transition-colors"
                    title={activeCountry.name}
                  >
                    <CountryFlag code={activeCountry.code} size="xs" />
                    <span class="whitespace-nowrap">{activeCountry.code} {activeCountry.dial}</span>
                    <ChevronDown class="w-3.5 h-3.5 text-muted-foreground" />
                  </Popover.Trigger>
                  <Popover.Content align="start" sideOffset={6} class="w-44 p-1.5 z-50">
                    <div class="relative mb-1.5">
                      <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                      <Input
                        type="text"
                        bind:value={countrySearch}
                        placeholder={`${country.code || 'BD'}, ${country.phoneCode || '+880'}...`}
                        class="h-8 pl-8 pr-2 text-xs {smartFocus}"
                      />
                    </div>
                    <div class="max-h-52 overflow-y-auto space-y-0.5">
                      {#each filteredCountries as c (c.code)}
                        <button
                          type="button"
                          title={c.name}
                          onclick={() => {
                            selectedCountry = c.code;
                            countryPickerOpen = false;
                            countrySearch = "";
                            scheduleAvailabilityCheck();
                          }}
                          class="w-full flex items-center justify-between px-2.5 py-1.5 rounded-md text-xs font-semibold cursor-pointer transition-colors {selectedCountry === c.code
                            ? 'bg-amber-500/15 text-amber-600'
                            : 'hover:bg-accent hover:text-foreground'}"
                        >
                          <span class="inline-flex items-center gap-1.5">
                            <CountryFlag code={c.code} size="xs" />
                            <span>{c.code} {c.dial}</span>
                          </span>
                          {#if selectedCountry === c.code}
                            <Check class="w-3.5 h-3.5" />
                          {/if}
                        </button>
                      {/each}
                      {#if filteredCountries.length === 0}
                        <p class="text-[11px] text-muted-foreground text-center py-2">No match</p>
                      {/if}
                    </div>
                  </Popover.Content>
                </Popover.Root>
                <input
                  id="ms-phone"
                  aria-invalid={fieldErrors.phone ? "true" : undefined}
                  type="tel"
                  inputmode="tel"
                  maxlength={15}
                  required
                  value={phone}
                  oninput={(e) => handlePhoneInput((e.currentTarget as HTMLInputElement).value)}
                  placeholder={activeCountry.placeholder}
                  class="flex-1 min-w-0 h-full px-3 bg-transparent text-sm text-foreground placeholder:text-muted-foreground focus:outline-none"
                />
              </div>
              {#if phoneAvailability === "taken"}
                <p class="text-[11px] text-destructive font-medium">
                  {t('ui_this_mobile_number_is_already_registered')}
                  <a href="/merchant/login" class="underline font-semibold">{t('ui_sign_in_instead')}</a>
                </p>
              {/if}
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <span>{t('ui_send_the_code_by')}</span>
                <div class="inline-flex rounded-full bg-muted border border-border p-0.5">
                  <button
                    type="button"
                    onclick={() => (channel = "sms")}
                    class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'sms'
                      ? 'bg-amber-500 text-white'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    SMS
                  </button>
                  <button
                    type="button"
                    onclick={() => (channel = "whatsapp")}
                    class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'whatsapp'
                      ? 'bg-amber-500 text-white'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    WhatsApp
                  </button>
                </div>
              </div>
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <Label for="ms-email" class="text-xs font-semibold text-foreground/80">
                  {t('ui_email_address')}
                </Label>
                {#if emailAvailability === "checking"}
                  <span class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
                    <Loader2 class="w-3 h-3 animate-spin" /> {t('checking')}
                  </span>
                {:else if emailAvailability === "taken"}
                  <span class="text-[11px] font-semibold text-destructive inline-flex items-center gap-1">
                    <XCircle class="w-3 h-3" /> {t('ui_already_registered')}
                  </span>
                {:else if emailAvailability === "available"}
                  <span class="text-[11px] font-semibold text-emerald-600 inline-flex items-center gap-1">
                    <CheckCircle2 class="w-3 h-3" /> {t('available')}
                  </span>
                {/if}
              </div>
              <div class="relative">
                <Mail class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-email"
                  aria-invalid={fieldErrors.email ? "true" : undefined}
                  type="email"
                  required
                  value={email}
                  oninput={(e) => handleEmailInput((e.currentTarget as HTMLInputElement).value)}
                  placeholder="you@business.com"
                  autocomplete="off"
                  class="h-11 pl-9 {emailAvailability === 'taken' ? 'border-destructive' : ''} {smartFocus}"
                />
              </div>
              {#if emailAvailability === "taken"}
                <p class="text-[11px] text-destructive font-medium">
                  {t('ui_this_email_address_is_already_registered')}
                  <a href="/merchant/login" class="underline font-semibold">{t('ui_sign_in_instead')}</a>
                </p>
              {:else}
                <p class="text-[11px] text-muted-foreground leading-snug">
                  {t('ui_we_will_email_a_code_to_confirm_it_you_can')}
                </p>
              {/if}
            </div>
          </div>

          <!-- Store / Pickup Address with Expanded Point-by-Point Suggestions -->
          <div class="space-y-1.5 relative">
            <div class="flex items-center justify-between gap-2">
              <Label for="ms-pickup-address" class="text-xs font-semibold text-foreground/80">
                {t('ui_store_pickup_address')}
              </Label>
              {#if pinnedLat !== null && pinnedLng !== null}
                <span class="text-[11px] font-semibold text-amber-600">
                  Exact location pinned ({pinnedLat.toFixed(4)}, {pinnedLng.toFixed(4)})
                </span>
              {/if}
            </div>
            <div class="relative">
              <Textarea
                id="ms-pickup-address"
                aria-invalid={fieldErrors.pickupAddress ? "true" : undefined}
                name="kazi_store_pickup_search"
                rows={3}
                required
                autocomplete="new-password"
                value={pickupAddress}
                oninput={(e) => handleAddressInput((e.currentTarget as HTMLTextAreaElement).value)}
                onblur={() => setTimeout(() => (showSuggestions = false), 180)}
                placeholder="House, road, village, thana, district (e.g. College Road, Debiganj, Panchagarh)..."
                class="resize-none min-h-[84px] {smartFocus}"
              />
              {#if searchingAddress}
                <span class="absolute right-3 top-2.5 text-[11px] text-muted-foreground">Searching places...</span>
              {/if}
            </div>

            {#if showSuggestions && suggestions.length > 0}
              <div class="absolute left-0 right-0 top-full mt-1 z-30 rounded-xl border border-border bg-[#1a1225] text-foreground shadow-2xl max-h-60 overflow-y-auto divide-y divide-border">
                {#each suggestions as sug}
                  <button
                    type="button"
                    onmousedown={() => selectSuggestion(sug)}
                    class="w-full text-left px-3.5 py-2.5 hover:bg-accent flex items-start gap-2.5 cursor-pointer transition-colors"
                  >
                    <MapPin class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
                    <div class="min-w-0">
                      <div class="text-xs font-bold truncate">{sug.title}</div>
                      {#if sug.subtitle}
                        <div class="text-[11px] text-muted-foreground truncate">{sug.subtitle}</div>
                      {/if}
                    </div>
                  </button>
                {/each}
              </div>
            {/if}
          </div>

          <!-- Business Type Shadcn Select (Grouped by Vertical, 100% Dynamic per Country) -->
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <Label for="ms-business-type" class="text-xs font-semibold text-foreground/80">
                {t('ui_business_type')}
              </Label>
              <div class="flex items-center gap-2">
                <span class="text-[11px] text-muted-foreground">
                  {#if servicesLoading}
                    Loading for {activeCountry.code}...
                  {:else}
                    {flatServices.length} enabled in {activeCountry.name}
                  {/if}
                </span>
                <button
                  type="button"
                  onclick={() => (showAllServicesModal = true)}
                  disabled={servicesLoading}
                  class="inline-flex items-center gap-1 text-[11px] font-semibold text-muted-foreground hover:text-orange-600 dark:hover:text-orange-400 transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                >
                  <LayoutGrid class="w-3 h-3" />
                  Show All Services
                </button>
              </div>
            </div>

            <Select.Root type="single" bind:value={businessType} disabled={servicesLoading}>
              {@const ActiveIcon = isOtherType
                ? Sparkles
                : resolveServiceIcon(activeService?.icon, activeService?.slug)}
              <Select.Trigger id="ms-business-type" class="w-full h-11 text-sm font-medium {smartFocus}">
                <span class="inline-flex items-center gap-2 truncate">
                  {#if servicesLoading}
                    <Loader2 class="w-4 h-4 animate-spin text-amber-600 shrink-0" />
                    <span class="text-muted-foreground">Loading services for {activeCountry.name}...</span>
                  {:else}
                    <ActiveIcon class="w-4 h-4 text-amber-600 shrink-0" />
                    <span class="truncate">
                      {#if isOtherType}
                        {t('ui_other_request_new_type')}
                      {:else if activeService}
                        {activeService.name}
                        <span class="text-xs text-muted-foreground font-normal ml-1">({activeService.verticalName})</span>
                      {:else}
                        Select business type
                      {/if}
                    </span>
                  {/if}
                </span>
              </Select.Trigger>
              <Select.Content
                side="top"
                sideOffset={6}
                avoidCollisions={true}
                class="w-[var(--bits-select-anchor-width)] max-h-72 overflow-y-auto z-50 bg-popover text-popover-foreground border border-border"
              >
                {#each serviceTree as vertical, vIdx (vertical.id)}
                  {#if vIdx > 0}
                    <Select.Separator class="my-1" />
                  {/if}
                  <Select.Group>
                    <Select.GroupHeading class="px-2.5 py-1.5 text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                      {vertical.name}
                    </Select.GroupHeading>
                    {#each vertical.services as svc (svc.slug)}
                      {@const SIcon = resolveServiceIcon(svc.icon || vertical.icon, svc.slug)}
                      <Select.Item
                        value={svc.slug}
                        label={svc.name}
                        class="py-2 pl-4 cursor-pointer text-foreground focus:bg-accent focus:text-accent-foreground data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground"
                      >
                        <span class="inline-flex items-center gap-2.5">
                          <SIcon class="w-4 h-4 text-amber-600 shrink-0" />
                          <span class="font-medium">{svc.name}</span>
                        </span>
                      </Select.Item>
                    {/each}
                  </Select.Group>
                {/each}
                {#if serviceTree.length > 0}
                  <Select.Separator class="my-1" />
                {/if}
                <Select.Item value={OTHER_TYPE} label={t('other')} class="py-2.5 cursor-pointer text-foreground focus:bg-accent focus:text-accent-foreground data-[highlighted]:bg-accent data-[highlighted]:text-accent-foreground">
                  <span class="inline-flex items-center gap-2.5">
                    <Sparkles class="w-4 h-4 text-amber-600 shrink-0" />
                    <span class="font-medium">{t('ui_other_request_new_type')}</span>
                  </span>
                </Select.Item>
              </Select.Content>
            </Select.Root>

            {#if servicesError}
              <p class="text-[11px] text-destructive font-medium">{servicesError}</p>
            {/if}

            {#if isOtherType}
              <div class="space-y-2 rounded-xl border border-amber-500/30 bg-amber-500/5 p-3">
                <Input
                  id="ms-custom-type"
                  aria-invalid={fieldErrors.customType ? "true" : undefined}
                  bind:value={customType}
                  maxlength={80}
                  required
                  placeholder={t('ui_your_business_type_e_g_bakery_florist')}
                  class="h-11 text-sm {smartFocus}"
                />
                <Textarea
                  bind:value={customDetails}
                  maxlength={500}
                  rows={2}
                  placeholder={t('ui_short_description_optional')}
                  class="text-sm {smartFocus}"
                />
                <p class="text-[11px] leading-snug text-amber-700">
                  {t('ui_our_team_will_review_and_approve_your_type')}
                </p>
              </div>
            {/if}

            {#if !isOtherType && flatServices.length > 1}
              <div class="pt-0.5 space-y-2">
                <button
                  type="button"
                  onclick={() => (showExtraServices = !showExtraServices)}
                  aria-expanded={showExtraServices}
                  class="inline-flex items-center gap-1.5 text-xs font-semibold text-orange-600 hover:text-orange-500 dark:text-orange-400 transition-colors cursor-pointer"
                >
                  {#if showExtraServices}
                    <ChevronUp class="w-3.5 h-3.5" />
                  {:else}
                    <Plus class="w-3.5 h-3.5" />
                  {/if}
                  <span>Offer additional services? (Optional — e.g. for Superstores)</span>
                  {#if selectedExtraServices.length > 0}
                    <span class="ml-1 inline-flex items-center justify-center rounded-full bg-orange-500/15 px-2 py-0.5 text-[10px] font-bold text-orange-600 dark:text-orange-400">
                      {selectedExtraServices.length} selected
                    </span>
                  {/if}
                </button>

                {#if showExtraServices}
                  <div class="rounded-xl border border-border bg-muted/40 p-3 space-y-2.5">
                    <!-- Compact Searchable Multi-Service Picker -->
                    <div class="relative">
                      <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
                      <input
                        type="text"
                        bind:value={extraServiceQuery}
                        onfocus={() => (extraServiceDropdownOpen = true)}
                        oninput={() => (extraServiceDropdownOpen = true)}
                        onblur={() => setTimeout(() => (extraServiceDropdownOpen = false), 160)}
                        placeholder="Search additional services (e.g. Grocery, Pharmacy)..."
                        class="w-full h-9 pl-8 pr-8 rounded-lg border border-border bg-card text-xs text-foreground placeholder:text-muted-foreground focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 focus:outline-none transition-all"
                      />
                      {#if extraServiceQuery}
                        <button
                          type="button"
                          onclick={() => (extraServiceQuery = "")}
                          class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground cursor-pointer"
                          aria-label="Clear service search"
                        >
                          <X class="w-3.5 h-3.5" />
                        </button>
                      {/if}

                      {#if extraServiceDropdownOpen}
                        <div class="absolute left-0 right-0 top-full mt-1 z-40 max-h-56 overflow-y-auto rounded-xl border border-border bg-popover text-popover-foreground shadow-xl py-1">
                          {#if filteredExtraTree.length === 0}
                            <p class="px-3 py-2.5 text-xs text-muted-foreground text-center">
                              {extraServiceQuery.trim()
                                ? "No matching services found"
                                : "All available services for this country are already selected"}
                            </p>
                          {:else}
                            {#each filteredExtraTree as vertical (vertical.id)}
                              <div class="px-2.5 pt-2 pb-1 text-[10px] font-bold uppercase tracking-wider text-muted-foreground">
                                {vertical.name}
                              </div>
                              {#each vertical.services as svc (svc.slug)}
                                {@const SIcon = resolveServiceIcon(svc.icon || vertical.icon, svc.slug)}
                                <button
                                  type="button"
                                  onmousedown={(e) => {
                                    e.preventDefault();
                                    addExtraService(svc.slug);
                                  }}
                                  class="w-full flex items-center justify-between gap-2 px-3 py-2 text-left text-xs font-medium text-foreground hover:bg-accent transition-colors cursor-pointer"
                                >
                                  <span class="inline-flex items-center gap-2 min-w-0">
                                    <SIcon class="w-3.5 h-3.5 text-amber-600 shrink-0" />
                                    <span class="truncate">{svc.name}</span>
                                  </span>
                                  <Plus class="w-3.5 h-3.5 text-muted-foreground shrink-0" />
                                </button>
                              {/each}
                            {/each}
                          {/if}
                        </div>
                      {/if}
                    </div>

                    <!-- Selected Additional Services as Professional Removable Tags Below -->
                    {#if selectedExtraServices.length > 0}
                      <div class="flex flex-wrap gap-1.5 pt-0.5">
                        {#each selectedExtraServices as svc (svc.slug)}
                          {@const SIcon = resolveServiceIcon(svc.icon, svc.slug)}
                          <span class="inline-flex items-center gap-1.5 pl-2.5 pr-1.5 py-1 rounded-full bg-orange-500/12 border border-orange-500/30 text-foreground text-[11px] font-semibold">
                            <SIcon class="w-3 h-3 text-orange-600 dark:text-orange-400 shrink-0" />
                            <span>{svc.name}</span>
                            <span class="rounded bg-background/80 px-1.5 py-0.2 text-[9.5px] font-medium text-muted-foreground border border-border/60">
                              {svc.verticalName}
                            </span>
                            <button
                              type="button"
                              onclick={() => removeExtraService(svc.slug)}
                              aria-label="Remove {svc.name}"
                              class="ml-0.5 inline-flex h-4 w-4 items-center justify-center rounded-full text-muted-foreground hover:bg-orange-500/20 hover:text-orange-700 dark:hover:text-orange-300 transition-colors cursor-pointer"
                            >
                              <X class="w-3 h-3" />
                            </button>
                          </span>
                        {/each}
                      </div>
                    {/if}
                  </div>
                {/if}
              </div>
            {/if}
          </div>

          <!-- "Show All Services" Popup: a vertical-grouped grid browser over the full
               serviceTree, so the applicant can set a Primary or toggle an Additional
               service without hunting through the dropdown/inline search above. -->
          <Dialog.Root bind:open={showAllServicesModal}>
            <Dialog.Content class="max-w-2xl max-h-[85vh] overflow-y-auto">
              <Dialog.Header>
                <Dialog.Title class="flex items-center gap-2">
                  <LayoutGrid class="w-4 h-4 text-amber-600" />
                  All Available Services
                </Dialog.Title>
              </Dialog.Header>

              <div class="relative mb-2">
                <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
                <input
                  type="text"
                  bind:value={allServicesQuery}
                  placeholder="Search services or categories..."
                  class="w-full h-9 pl-8 pr-3 rounded-lg border border-border bg-card text-xs text-foreground placeholder:text-muted-foreground focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 focus:outline-none transition-all"
                />
              </div>

              <div class="space-y-4 py-1">
                {#if filteredAllServicesTree.length === 0}
                  <p class="text-xs text-muted-foreground text-center py-6">No matching services found</p>
                {:else}
                  {#each filteredAllServicesTree as vertical (vertical.id)}
                    <div>
                      <div class="text-[10px] font-bold uppercase tracking-wider text-muted-foreground mb-1.5">
                        {vertical.name}
                      </div>
                      <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
                        {#each vertical.services as svc (svc.slug)}
                          {@const SIcon = resolveServiceIcon(svc.icon || vertical.icon, svc.slug)}
                          {@const isPrimary = svc.slug === businessType}
                          {@const isAdditional = extraServiceIds.includes(svc.slug)}
                          <div
                            class="rounded-xl border p-2.5 space-y-1.5 {isPrimary
                              ? 'border-orange-500 bg-orange-500/10'
                              : isAdditional
                                ? 'border-orange-500/40 bg-orange-500/5'
                                : 'border-border bg-card'}"
                          >
                            <div class="flex items-center gap-2 min-w-0">
                              <SIcon class="w-4 h-4 text-amber-600 shrink-0" />
                              <span class="text-xs font-semibold text-foreground truncate">{svc.name}</span>
                            </div>
                            {#if isPrimary}
                              <span class="inline-flex items-center rounded-full bg-orange-500 px-2 py-0.5 text-[10px] font-bold text-white">
                                Primary
                              </span>
                            {:else if isAdditional}
                              <span class="inline-flex items-center rounded-full bg-orange-500/15 px-2 py-0.5 text-[10px] font-bold text-orange-600 dark:text-orange-400">
                                Additional
                              </span>
                            {/if}
                            <div class="flex items-center gap-1.5 pt-0.5">
                              <button
                                type="button"
                                onclick={() => setPrimaryFromModal(svc.slug)}
                                disabled={isPrimary}
                                class="flex-1 h-6 rounded-md text-[10px] font-semibold border border-border text-foreground hover:bg-accent transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                              >
                                Set Primary
                              </button>
                              <button
                                type="button"
                                onclick={() => toggleAdditionalFromModal(svc.slug)}
                                disabled={isPrimary}
                                class="flex-1 h-6 rounded-md text-[10px] font-semibold border border-border text-foreground hover:bg-accent transition-colors cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
                              >
                                {isAdditional ? "Remove" : "+ Additional"}
                              </button>
                            </div>
                          </div>
                        {/each}
                      </div>
                    </div>
                  {/each}
                {/if}
              </div>

              <Dialog.Footer>
                <Button size="sm" onclick={() => (showAllServicesModal = false)} class="bg-orange-500 hover:bg-orange-600 text-white">
                  <Check class="w-3.5 h-3.5 mr-1" />
                  Done
                </Button>
              </Dialog.Footer>
            </Dialog.Content>
          </Dialog.Root>

          <!-- Password & Confirm Password -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <Label for="ms-password" class="text-xs font-semibold text-foreground/80">
                {t('password')}
              </Label>
              <div class="relative">
                <Input
                  id="ms-password"
                  aria-invalid={fieldErrors.password ? "true" : undefined}
                  type={showPassword ? "text" : "password"}
                  required
                  minlength={6}
                  bind:value={password}
                  autocomplete="new-password"
                  class="h-11 pr-14 {smartFocus}"
                />
                <button
                  type="button"
                  onclick={() => (showPassword = !showPassword)}
                  class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-muted-foreground hover:text-foreground cursor-pointer"
                >
                  {showPassword ? "Hide" : "Show"}
                </button>
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="ms-confirm-password" class="text-xs font-semibold text-foreground/80">
                {t('ui_confirm_password')}
              </Label>
              <div class="relative">
                <Input
                  id="ms-confirm-password"
                  aria-invalid={fieldErrors.confirmPassword ? "true" : undefined}
                  type={showConfirmPassword ? "text" : "password"}
                  required
                  minlength={6}
                  bind:value={confirmPassword}
                  autocomplete="new-password"
                  class="h-11 pr-14 {smartFocus}"
                />
                <button
                  type="button"
                  onclick={() => (showConfirmPassword = !showConfirmPassword)}
                  class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-muted-foreground hover:text-foreground cursor-pointer"
                >
                  {showConfirmPassword ? "Hide" : "Show"}
                </button>
              </div>
            </div>
          </div>

          <p class="text-[11px] text-muted-foreground">
            At least 6 characters. By creating an account you agree to the KAZI Merchant terms and conditions.
          </p>

          {#if errorMsg}
            <div class="p-3 rounded-lg bg-destructive/10 border border-destructive/30 text-xs font-medium text-destructive">
              {errorMsg}
            </div>
          {/if}

          <Button
            type="submit"
            disabled={submitting || phoneAvailability === "taken" || emailAvailability === "taken"}
            class="w-full h-12 rounded-xl bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 hover:from-amber-600 hover:to-rose-700 text-white font-bold text-sm shadow-lg shadow-orange-500/25 transition-all cursor-pointer flex items-center justify-center gap-2"
          >
            {#if submitting}
              <Loader2 class="w-4 h-4 animate-spin mr-2" />
              <span>Sending code...</span>
            {:else}
              <span>{t('ui_continue')}</span>
            {/if}
          </Button>

          <div class="pt-2 border-t border-border text-xs text-muted-foreground">
            {t('ui_already_a_merchant')}
            <a href="/merchant/login" class="text-amber-600 hover:text-amber-600 font-semibold hover:underline ml-1 inline-flex items-center gap-1">
              {t('ui_sign_in')} <ArrowRight class="w-3 h-3" />
            </a>
          </div>
        </form>
        </div><!-- end glass card -->
      </div>

      <SignupVisualPanel step="form" verticalLabel={isOtherType ? "Custom Store" : (activeService?.name || "Store")} />
    </div>
  </main>
</div>
