<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { goto } from "$app/navigation";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { getPendingReferral, clearPendingReferral } from "$lib/utils/referral";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import AuthAlert from "$lib/components/auth/AuthAlert.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import CountrySwitcher from "$lib/components/shared/country-switcher.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { normalizePhone, normalizePhoneForCountry, looksLikeEmail, passwordStrength } from "$lib/auth/phone";
  import { userLocation } from "$lib/stores/location.svelte";
  import { describeAuthFailure, type AuthFeedback } from "$lib/auth/login-feedback";
  import { getAllBusinessTypes, getBusinessTypeConfig } from '$lib/config/business-types';
  import {
    UtensilsCrossed,
    Store,
    CookingPot,
    ShoppingBag,
    Pill,
    Lock,
    Eye,
    EyeOff,
    Loader2,
    Shield,
    DollarSign,
    CheckCircle2,
    ArrowRight,
    MapPin,
    Phone,
    Mail,
    User,
    Bike,
    Building2,
    Clock,
    Crosshair,
    UserPlus,
    Sparkles
  } from "lucide-svelte";

  let businessName = $state("");
  let businessType = $state("restaurant");
  let drugLicenseNumber = $state("");
  let dynamicFieldValues = $state<Record<string, any>>({});
  let ownerName = $state("");
  let phone = $state("");
  let email = $state("");
  let city = $state("");
  let address = $state("");
  let detectedCoords = $state<{ lat: number; lng: number } | null>(null);
  let detectingLocation = $state(false);
  let password = $state("");
  let confirmPassword = $state("");
  let showPassword = $state(false);
  let agreeTerms = $state(true);
  let accountMode = $state<"current" | "separate">("current");
  let accountLabel = $state("");

  let submitting = $state(false);
  let feedback = $state<AuthFeedback | null>(null);
  let errors = $state<{
    businessName?: string;
    businessType?: string;
    ownerName?: string;
    phone?: string;
    email?: string;
    city?: string;
    address?: string;
    password?: string;
    confirmPassword?: string;
    terms?: string;
  }>({});

  const isBn = $derived(i18n.isBangla);
  const ownPhoneNormalized = $derived(
    auth.user?.phone ? (normalizePhoneForCountry(auth.user.phone, country.code) ?? auth.user.phone) : ""
  );
  const enteredPhoneNormalized = $derived(normalizePhoneForCountry(phone, country.code));
  const isDifferentPhone = $derived(
    auth.isLoggedIn &&
      Boolean(enteredPhoneNormalized && ownPhoneNormalized && enteredPhoneNormalized !== ownPhoneNormalized)
  );
  const useSeparateAccount = $derived(
    auth.isLoggedIn && (accountMode === "separate" || isDifferentPhone)
  );
  const requiresPasswordFields = $derived(!auth.isLoggedIn || useSeparateAccount);
  const strength = $derived(passwordStrength(password));
  const strengthLabel = $derived(
    [
      t('at_least_6_characters'),
      t('weak'),
      t('fair'),
      t('good'),
      t('strong')
    ][strength]
  );
  const strengthColor = ["bg-slate-300", "bg-rose-500", "bg-amber-500", "bg-orange-400", "bg-emerald-400"];

  const CATEGORIES = getAllBusinessTypes().map(bt => ({
    id: bt.id,
    labelBn: bt.labelBn,
    labelEn: bt.labelEn,
    icon: bt.icon,
    descBn: bt.descBn,
    descEn: bt.descEn
  }));

  const dynamicFields = $derived(getBusinessTypeConfig(businessType).registrationFields);

  const DEFAULT_CITIES = [
    { id: "Nilphamari", nameBn: "নীলফামারী", nameEn: "Nilphamari" },
    { id: "Domar", nameBn: "ডোমার", nameEn: "Domar" },
    { id: "Saidpur", nameBn: "সৈয়দপুর", nameEn: "Saidpur" },
    { id: "Rangpur", nameBn: "রংপুর", nameEn: "Rangpur" },
    { id: "Dinajpur", nameBn: "দিনাজপুর", nameEn: "Dinajpur" },
    { id: "Dhaka", nameBn: "ঢাকা", nameEn: "Dhaka" },
    { id: "Chattogram", nameBn: "চট্টগ্রাম", nameEn: "Chattogram" },
    { id: "Sylhet", nameBn: "সিলেট", nameEn: "Sylhet" },
    { id: "Rajshahi", nameBn: "রাজশাহী", nameEn: "Rajshahi" },
    { id: "Khulna", nameBn: "খুলনা", nameEn: "Khulna" },
    { id: "Barishal", nameBn: "বরিশাল", nameEn: "Barishal" },
    { id: "Mymensingh", nameBn: "ময়মনসিংহ", nameEn: "Mymensingh" },
    { id: "Bogura", nameBn: "বগুড়া", nameEn: "Bogura" },
    { id: "Cumilla", nameBn: "কুমিল্লা", nameEn: "Cumilla" },
    { id: "Cox's Bazar", nameBn: "কক্সবাজার", nameEn: "Cox's Bazar" },
    { id: "Gazipur", nameBn: "গাজীপুর", nameEn: "Gazipur" },
    { id: "Narayanganj", nameBn: "নারায়ণগঞ্জ", nameEn: "Narayanganj" },
    { id: "Jessore", nameBn: "যশোর", nameEn: "Jessore" },
    { id: "Kushtia", nameBn: "কুষ্টিয়া", nameEn: "Kushtia" },
    { id: "Panchagarh", nameBn: "পঞ্চগড়", nameEn: "Panchagarh" },
    { id: "Thakurgaon", nameBn: "ঠাকুরগাঁও", nameEn: "Thakurgaon" },
    { id: "London", nameBn: "লন্ডন", nameEn: "London" },
    { id: "Manchester", nameBn: "ম্যানচেস্টার", nameEn: "Manchester" },
    { id: "Birmingham", nameBn: "বার্মিংহাম", nameEn: "Birmingham" },
    { id: "Leeds", nameBn: "লিডস", nameEn: "Leeds" },
    { id: "Edinburgh", nameBn: "এডিনবরা", nameEn: "Edinburgh" },
    { id: "Dubai", nameBn: "দুবাই", nameEn: "Dubai" },
    { id: "New York", nameBn: "নিউ ইয়র্ক", nameEn: "New York" },
    { id: "Toronto", nameBn: "টরন্টো", nameEn: "Toronto" },
    { id: "Kuala Lumpur", nameBn: "কুয়ালালামপুর", nameEn: "Kuala Lumpur" },
    { id: "Riyadh", nameBn: "রিয়াদ", nameEn: "Riyadh" }
  ];

  let availableCities = $state<Array<{ id: string; nameBn: string; nameEn: string }>>(DEFAULT_CITIES);

  const CITY_COORDS: Record<string, { lat: number; lng: number }> = {
    Nilphamari: { lat: 25.9318, lng: 88.8475 },
    Domar: { lat: 26.1044, lng: 88.8354 },
    Saidpur: { lat: 25.7787, lng: 88.8974 },
    Rangpur: { lat: 25.7439, lng: 89.2752 },
    Dinajpur: { lat: 25.6279, lng: 88.6332 },
    Dhaka: { lat: 23.8103, lng: 90.4125 },
    Chattogram: { lat: 22.3569, lng: 91.7832 },
    Sylhet: { lat: 24.8949, lng: 91.8687 },
    Rajshahi: { lat: 24.3745, lng: 88.6042 },
    Khulna: { lat: 22.8456, lng: 89.5403 },
    Barishal: { lat: 22.7010, lng: 90.3535 },
    Mymensingh: { lat: 24.7471, lng: 90.4203 },
    Bogura: { lat: 24.8465, lng: 89.3777 },
    Cumilla: { lat: 23.4607, lng: 91.1809 },
    "Cox's Bazar": { lat: 21.4272, lng: 92.0058 },
    Gazipur: { lat: 23.9999, lng: 90.4203 },
    Narayanganj: { lat: 23.6238, lng: 90.5000 },
    Jessore: { lat: 23.1664, lng: 89.2081 },
    Kushtia: { lat: 23.9013, lng: 89.1204 },
    Panchagarh: { lat: 26.3354, lng: 88.5517 },
    Thakurgaon: { lat: 26.0337, lng: 88.4617 },
    London: { lat: 51.5074, lng: -0.1278 },
    Manchester: { lat: 53.4808, lng: -2.2426 },
    Birmingham: { lat: 52.4862, lng: -1.8904 },
    Leeds: { lat: 53.8008, lng: -1.5491 },
    Edinburgh: { lat: 55.9533, lng: -3.1883 },
    Dubai: { lat: 25.2048, lng: 55.2708 },
    "New York": { lat: 40.7128, lng: -74.0060 },
    Toronto: { lat: 43.6532, lng: -79.3832 },
    "Kuala Lumpur": { lat: 3.1390, lng: 101.6869 },
    Riyadh: { lat: 24.7136, lng: 46.6753 }
  };

  function resolveCoordinates(cityName: string, addrText: string): { lat: number; lng: number } {
    const text = (addrText + " " + cityName).toLowerCase();
    
    // Sub-district / Upazila granular coordinates
    if (text.includes("domar") || text.includes("ডোমার")) {
      return { lat: 26.1044, lng: 88.8354 }; // Domar, Nilphamari
    }
    if (text.includes("saidpur") || text.includes("সৈয়দপুর") || text.includes("সৈয়দপুর")) {
      return { lat: 25.7787, lng: 88.8974 }; // Saidpur, Nilphamari
    }
    if (text.includes("jaldhaka") || text.includes("জলঢাকা")) {
      return { lat: 26.0094, lng: 89.0232 }; // Jaldhaka, Nilphamari
    }
    if (text.includes("dimla") || text.includes("ডিমলা")) {
      return { lat: 26.1287, lng: 88.9287 }; // Dimla, Nilphamari
    }
    if (text.includes("debiganj") || text.includes("দেবীগঞ্জ")) {
      return { lat: 26.1214, lng: 88.7591 }; // Debiganj
    }
    if (text.includes("kishoreganj") || text.includes("কিশোরগঞ্জ")) {
      return { lat: 25.9100, lng: 89.0294 }; // Kishoreganj, Nilphamari
    }
    if (text.includes("nilphamari") || text.includes("নীলফামারী") || text.includes("nilfamari")) {
      return { lat: 25.9318, lng: 88.8475 }; // Nilphamari Sadar
    }
    if (text.includes("rangpur") || text.includes("রংপুর")) {
      return { lat: 25.7439, lng: 89.2752 };
    }
    if (text.includes("dinajpur") || text.includes("দিনাজপুর")) {
      return { lat: 25.6279, lng: 88.6332 };
    }
    if (text.includes("panchagarh") || text.includes("পঞ্চগড়")) {
      return { lat: 26.3354, lng: 88.5517 };
    }
    if (text.includes("thakurgaon") || text.includes("ঠাকুরগাঁও")) {
      return { lat: 26.0337, lng: 88.4617 };
    }
    if (text.includes("bogura") || text.includes("বগুড়া") || text.includes("bogra")) {
      return { lat: 24.8465, lng: 89.3777 };
    }
    if (text.includes("barishal") || text.includes("বরিশাল")) {
      return { lat: 22.7010, lng: 90.3535 };
    }
    if (text.includes("mymensingh") || text.includes("ময়মনসিংহ")) {
      return { lat: 24.7471, lng: 90.4203 };
    }
    if (text.includes("cumilla") || text.includes("comilla") || text.includes("কুমিল্লা")) {
      return { lat: 23.4607, lng: 91.1809 };
    }
    if (text.includes("chattogram") || text.includes("চট্টগ্রাম") || text.includes("chittagong")) {
      return { lat: 22.3569, lng: 91.7832 };
    }
    if (text.includes("sylhet") || text.includes("সিলেট")) {
      return { lat: 24.8949, lng: 91.8687 };
    }
    if (text.includes("rajshahi") || text.includes("রাজশাহী")) {
      return { lat: 24.3745, lng: 88.6042 };
    }
    if (text.includes("khulna") || text.includes("খুলনা")) {
      return { lat: 22.8456, lng: 89.5403 };
    }
    if (text.includes("london") || text.includes("লন্ডন")) {
      return { lat: 51.5074, lng: -0.1278 };
    }
    if (text.includes("dubai") || text.includes("দুবাই")) {
      return { lat: 25.2048, lng: 55.2708 };
    }
    if (text.includes("new york") || text.includes("নিউ ইয়র্ক")) {
      return { lat: 40.7128, lng: -74.0060 };
    }
    if (text.includes("toronto") || text.includes("টরন্টো")) {
      return { lat: 43.6532, lng: -79.3832 };
    }
    for (const [k, v] of Object.entries(CITY_COORDS)) {
      if (text.includes(k.toLowerCase())) return v;
    }
    return { lat: 23.8103, lng: 90.4125 };
  }

  function handleAddressInput() {
    clearErrors();
    const lower = address.toLowerCase();
    if (!city) {
      if (
        lower.includes("domar") ||
        lower.includes("ডোমার") ||
        lower.includes("nilfamari") ||
        lower.includes("nilphamari") ||
        lower.includes("নীলফামারী") ||
        lower.includes("saidpur") ||
        lower.includes("সৈয়দপুর") ||
        lower.includes("সৈয়দপুর") ||
        lower.includes("jaldhaka") ||
        lower.includes("জলঢাকা")
      ) {
        city = "Nilphamari";
      } else if (lower.includes("rangpur") || lower.includes("রংপুর")) {
        city = "Rangpur";
      } else if (lower.includes("london") || lower.includes("লন্ডন")) {
        city = "London";
      } else if (lower.includes("dubai") || lower.includes("দুবাই")) {
        city = "Dubai";
      }
    }
  }

  async function detectCurrentLocation() {
    if (typeof navigator === "undefined" || !navigator.geolocation) {
      toast.error(t('geolocation_not_supported_by_your_browser'));
      return;
    }
    detectingLocation = true;
    navigator.geolocation.getCurrentPosition(
      async (pos) => {
        const lat = pos.coords.latitude;
        const lng = pos.coords.longitude;
        detectedCoords = { lat, lng };
        try {
          const rev = await userLocation.reverseGeocode(lat, lng);
          if (rev.area && !rev.area.includes(`${lat.toFixed(2)}`)) {
            city = rev.area.split(",")[0].trim();
          }
          if (rev.address && !rev.address.includes(`${lat.toFixed(2)}`)) {
            address = rev.address;
          }
        } catch (e) {
          console.warn("Reverse geocode notice:", e);
        }
        detectingLocation = false;
        toast.success(
          t('p4_gps_coordinates_locked_p0_p1', { p0: lat.toFixed(4), p1: lng.toFixed(4) })
        );
      },
      (err) => {
        detectingLocation = false;
        toast.error(t('please_allow_location_permission_or_type_manually'));
      },
      { enableHighAccuracy: true, timeout: 10000 }
    );
  }

  onMount(async () => {
    const urlType = new URL(window.location.href).searchParams.get('type');
    if (urlType && CATEGORIES.some(c => c.id === urlType)) {
      businessType = urlType;
    }
    if (auth.isLoggedIn && auth.user) {
      if (!ownerName && auth.user.full_name) ownerName = auth.user.full_name;
      if (!phone && auth.user.phone) phone = auth.user.phone;
      if (!email && auth.user.email) email = auth.user.email;
    }
    try {
      const res = await api.get<any>("/logistics/cities");
      const list = res?.data || (Array.isArray(res) ? res : []);
      if (Array.isArray(list) && list.length > 0) {
        const mapped = list.map((c: any) => {
          const name = c.name || "";
          const found = DEFAULT_CITIES.find(
            (dc) => dc.id.toLowerCase() === name.toLowerCase() || dc.nameEn.toLowerCase() === name.toLowerCase()
          );
          return {
            id: name,
            nameBn: found ? found.nameBn : name,
            nameEn: found ? found.nameEn : name
          };
        });
        if (mapped.length > 0) {
          availableCities = mapped;
        }
      }
    } catch (e) {
      // Fallback already in availableCities
    }
  });

  function clearErrors() {
    errors = {};
    feedback = null;
  }

  async function handleRegister(e: SubmitEvent) {
    e.preventDefault();
    clearErrors();

    const normalizedPhone = normalizePhoneForCountry(phone, country.code);
    if (!businessName.trim() || businessName.trim().length < 2) {
      errors.businessName = t('enter_store_or_business_name');
    }
    if (!ownerName.trim() || ownerName.trim().length < 2) {
      errors.ownerName = t('enter_owner_or_managers_full_name');
    }
    if (!normalizedPhone) {
      errors.phone = t('enter_a_valid_mobile_number_for_your_country');
    }
    if (email.trim() && !looksLikeEmail(email)) {
      errors.email = t('enter_a_valid_email_address');
    }
    if (!city.trim()) {
      errors.city = t('enter_your_city_or_region');
    }
    if (!address.trim() || address.trim().length < 5) {
      errors.address = t('enter_complete_store_address');
    }
    if (useSeparateAccount && normalizedPhone && ownPhoneNormalized && normalizedPhone === ownPhoneNormalized) {
      errors.phone = isBn
        ? 'আলাদা অ্যাকাউন্ট খুলতে ভিন্ন মোবাইল নাম্বার দিন'
        : 'Enter a different phone number to open a separate linked account';
    }
    if (requiresPasswordFields) {
      if (!password || password.length < 6) {
        errors.password = t('password_must_be_at_least_6_characters');
      }
      if (password !== confirmPassword) {
        errors.confirmPassword = t('passwords_do_not_match');
      }
    }
    if (!agreeTerms) {
      errors.terms = t('you_must_agree_to_the_merchant_terms');
    }

    if (Object.keys(errors).length > 0) return;

    submitting = true;
    try {
      const coords = detectedCoords || resolveCoordinates(city, address);

      const createOnboardingDraft = async () => {
        try {
          const storePhone = normalizedPhone ?? phone.trim();
          const extraFields: Record<string, any> = {};
          for (const f of dynamicFields) {
            const v = dynamicFieldValues[f.key];
            if (v !== undefined && v !== '' && !(Array.isArray(v) && v.length === 0)) {
              extraFields[f.key] = v;
            }
          }
          if (drugLicenseNumber.trim()) {
            extraFields.drug_license_number = drugLicenseNumber.trim();
          }
          await api.post("/restaurants/onboarding", {
            business_name: businessName.trim(),
            business_type: businessType,
            country_code: country.code,
            store_phone: storePhone,
            full_address: `${address.trim()}, ${city}`,
            latitude: coords.lat,
            longitude: coords.lng,
            extra_fields: extraFields,
            ...extraFields
          });
        } catch (err) {
          console.warn("Initial merchant onboarding apply notice:", err);
        }
      };

      // Case 1A: Logged in + creating a separate linked account with another phone number
      if (auth.isLoggedIn && useSeparateAccount) {
        const subResult = await auth.registerAndLinkSub({
          full_name: ownerName.trim(),
          phone: normalizedPhone!,
          country_code: country.code,
          password,
          email: email.trim() || undefined,
          label: accountLabel.trim() || undefined,
          link_type: accountLabel.trim().toLowerCase() === "family" ? "family" : accountLabel.trim().toLowerCase() === "business" ? "business" : "self"
        });
        if (!subResult.success) {
          feedback = describeAuthFailure(
            { status: subResult.status, code: subResult.code, message: subResult.error },
            isBn
          );
          submitting = false;
          return;
        }
        await createOnboardingDraft();
        toast.success(
          isBn
            ? 'নতুন মার্চেন্ট অ্যাকাউন্ট তৈরি ও লিংক করা হয়েছে! এখন KYB সম্পন্ন করুন।'
            : 'New linked merchant account created! Please complete store onboarding.'
        );
        goto("/merchant/onboarding");
        return;
      }

      // Case 1B: Already logged in -> submit on current account (multi-role)
      if (auth.isLoggedIn) {
        await createOnboardingDraft();
        toast.success(
          t('merchant_application_started_please_complete_your')
        );
        goto("/merchant/onboarding");
        return;
      }

      // Case 2: Visitor not logged in -> Register new user
      const regPayload: { full_name: string; phone: string; password: string; country_code?: string; email?: string; referral_code?: string } = {
        full_name: ownerName.trim(),
        phone: normalizedPhone!,
        country_code: country.code,
        password
      };
      if (email.trim()) regPayload.email = email.trim();
      const pendingRef = getPendingReferral();
      if (pendingRef) regPayload.referral_code = pendingRef.code;

      const regResult = await auth.register(regPayload);
      if (regResult.success && pendingRef) clearPendingReferral();
      if (!regResult.success) {
        // If phone already registered, try signing in with the provided password
        if (regResult.code === "phone_taken" || (regResult.error && regResult.error.includes("নিবন্ধিত"))) {
          const loginRes = await auth.login(normalizedPhone!, password);
          if (loginRes.success) {
            await createOnboardingDraft();
            toast.success(
              t('signed_in_successfully_please_complete_your_mercha_123')
            );
            goto("/merchant/onboarding");
            return;
          }
        }

        feedback = describeAuthFailure(
          { status: regResult.status, code: regResult.code, message: regResult.error },
          isBn
        );
        submitting = false;
        return;
      }

      // Case 3: Registration succeeded!
      await createOnboardingDraft();

      toast.success(
        t('registration_successful_please_complete_your_merch')
      );
      goto("/merchant/onboarding");
    } catch (err: any) {
      feedback = describeAuthFailure({ status: 500, message: err?.message }, isBn);
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>{t('kazi_merchant_registration_restaurant_kitchen_sign')}</title>
</svelte:head>

<div
  class="min-h-screen bg-[#0d0914] text-white flex flex-col justify-between relative overflow-hidden select-none"
>
  <!-- Background Warm Glows -->
  <div
    class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-amber-500/15 blur-[130px] pointer-events-none"
  ></div>
  <div
    class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-violet-600/20 blur-[140px] pointer-events-none"
  ></div>
  <div
    class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-rose-500/15 blur-[130px] pointer-events-none"
  ></div>

  <!-- Background Grid Pattern -->
  <div
    class="absolute inset-0 bg-[linear-gradient(to_right,#ffffff06_1px,transparent_1px),linear-gradient(to_bottom,#ffffff06_1px,transparent_1px)] bg-[size:32px_32px] pointer-events-none"
  ></div>

  <!-- Top Header Nav -->
  <header
    class="relative z-10 w-full max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex items-center justify-between"
  >
    <a href="/" class="flex items-center gap-3 group">
      <div
        class="w-10 h-10 rounded-2xl bg-gradient-to-br from-amber-500 via-orange-600 to-rose-600 flex items-center justify-center text-white shadow-lg shadow-orange-500/25 group-hover:scale-105 transition-transform"
      >
        <UtensilsCrossed class="w-5 h-5" />
      </div>
      <div>
        <div class="font-black text-base text-white tracking-tight flex items-center gap-1.5">
          <span>KAZI SUPERAPP</span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-orange-500/20 text-orange-300 border border-orange-500/30 font-black"
            >MERCHANT</span
          >
        </div>
        <div class="text-[11px] text-slate-400">
          {t('restaurant_live_kitchen_partner')}
        </div>
      </div>
    </a>

    <div class="flex items-center gap-2.5">
      <LanguageSwitcher
        variant="compact"
        class="!h-8.5 !px-2.5 !rounded-full !bg-white/[0.08] !border-white/15 !text-white hover:!bg-white/[0.15] hover:!text-amber-300 shadow-sm"
      />
      <a
        href="/merchant/login"
        class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
      >
        <span>{t('already_a_partner_sign_in')}</span>
        <ArrowRight class="w-3.5 h-3.5 text-amber-400" />
      </a>
    </div>
  </header>

  <!-- Main Card Container -->
  <main class="relative z-10 w-full max-w-xl mx-auto px-4 py-8">
    <div
      class="rounded-3xl bg-white/[0.04] backdrop-blur-2xl border border-white/10 shadow-2xl shadow-black/60 p-6 sm:p-8 relative overflow-hidden"
    >
      <!-- Top Colored Accent -->
      <div
        class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600"
      ></div>

      <!-- Header -->
      <div class="text-center mb-6">
        <div
          class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-amber-500/15 border border-amber-500/30 text-amber-300 text-xs font-bold mb-3"
        >
          <Store class="w-4 h-4 text-amber-400" />
          <span>{t('new_merchant_sign_up')}</span>
        </div>
        <h1 class="text-2xl font-black text-white tracking-tight">
          {t('register_your_business_on_kazi')}
        </h1>
        <p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
          {t('reach_thousands_of_hungry_customers_and_grow_your')}
        </p>
      </div>

      <!-- Form Inputs -->
      <form onsubmit={handleRegister} class="space-y-4" novalidate>
        <AuthAlert {feedback} variant="dark" onDismiss={() => (feedback = null)} />

        {#if auth.isLoggedIn}
          <div class="p-4 rounded-2xl bg-amber-500/10 border border-amber-500/25 space-y-3 text-xs">
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1">
                <div class="font-bold text-amber-300 flex items-center gap-1.5">
                  <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0" />
                  <span>{t('p4_logged_in_as_p2', { p0: auth.user?.full_name || 'ইউজার', p1: auth.user?.phone || '', p2: auth.user?.full_name || 'User' })}</span>
                </div>
                <p class="text-slate-300 text-[11px] leading-relaxed">
                  {isBn
                    ? 'একই অ্যাকাউন্টে মার্চেন্ট রোল যোগ করুন অথবা নতুন নাম্বার দিয়ে আলাদা লিংকড স্টোর অ্যাকাউন্ট খুলুন।'
                    : 'Apply on your current account (multi-role) or register a separate linked account with another phone number.'}
                </p>
              </div>
              <a
                href={auth.isMerchant ? "/merchant" : "/merchant/onboarding"}
                class="px-3 py-1.5 rounded-xl bg-amber-500 hover:bg-amber-600 text-white font-bold text-xs shrink-0 transition shadow-sm"
              >
                {auth.isMerchant ? (isBn ? 'মার্চেন্ট পোর্টাল' : 'Merchant Portal') : t('go_to_onboarding')}
              </a>
            </div>

            <!-- Smart dual-mode toggle -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 pt-1">
              <button
                type="button"
                onclick={() => {
                  accountMode = "current";
                  phone = auth.user?.phone || "";
                  ownerName = auth.user?.full_name || ownerName;
                  email = auth.user?.email || email;
                  clearErrors();
                }}
                class="flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl border text-[11px] font-bold transition-all cursor-pointer {!useSeparateAccount
                  ? 'bg-amber-500/25 border-amber-400 text-white shadow-xs'
                  : 'bg-white/[0.04] border-white/10 text-slate-300 hover:bg-white/[0.08]'}"
              >
                <CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
                <span>{isBn ? 'বর্তমান অ্যাকাউন্টে আবেদন' : 'Use current account'}</span>
              </button>
              <button
                type="button"
                onclick={() => {
                  accountMode = "separate";
                  if (phone === auth.user?.phone) phone = "";
                  clearErrors();
                }}
                class="flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl border text-[11px] font-bold transition-all cursor-pointer {useSeparateAccount
                  ? 'bg-orange-500/25 border-orange-400 text-white shadow-xs'
                  : 'bg-white/[0.04] border-white/10 text-slate-300 hover:bg-white/[0.08]'}"
              >
                <UserPlus class="w-3.5 h-3.5 shrink-0" />
                <span>{isBn ? 'নতুন নাম্বারে আলাদা অ্যাকাউন্ট খুলুন' : 'Apply with another number'}</span>
              </button>
            </div>

            {#if isDifferentPhone}
              <div class="px-3 py-2 rounded-xl bg-orange-500/15 border border-orange-400/30 text-orange-200 text-[11px] font-semibold flex items-center gap-2">
                <Sparkles class="w-3.5 h-3.5 text-orange-300 shrink-0" />
                <span>
                  {isBn
                    ? 'নতুন নাম্বার শনাক্ত হয়েছে — আপনার বর্তমান অ্যাকাউন্টের সাথে লিংকড আলাদা মার্চেন্ট অ্যাকাউন্ট তৈরি হবে।'
                    : 'Different phone number detected — a separate linked merchant account will be created & linked.'}
                </span>
              </div>
            {/if}
          </div>
        {/if}

        <!-- Store / Business Name -->
        <div class="space-y-1.5">
          <label for="reg-bizname" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('store_or_restaurant_name')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <Store class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="reg-bizname"
              bind:value={businessName}
              oninput={clearErrors}
              type="text"
              placeholder={t('eg_sultans_dine_or_green_grocery')}
              class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.businessName ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
            />
          </div>
          {#if errors.businessName}
            <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.businessName}</p>
          {/if}
        </div>

        <!-- Business Category Selector -->
        <div class="space-y-1.5">
          <label class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('business_category')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="grid grid-cols-2 gap-2">
            {#each CATEGORIES as cat}
              {@const Icon = cat.icon}
              {@const selected = businessType === cat.id}
              <button
                type="button"
                onclick={() => (businessType = cat.id)}
                class="p-2.5 rounded-2xl border text-left transition-all flex flex-col justify-between {selected ? 'bg-orange-500/20 border-orange-400 text-white shadow-md shadow-orange-500/10' : 'bg-white/[0.03] border-white/10 text-slate-300 hover:bg-white/[0.06]'}"
              >
                <div class="flex items-center justify-between">
                  <Icon class="w-4 h-4 {selected ? 'text-amber-400' : 'text-slate-400'}" />
                  {#if selected}
                    <CheckCircle2 class="w-3.5 h-3.5 text-amber-400" />
                  {/if}
                </div>
                <div class="mt-2">
                  <div class="text-xs font-bold leading-tight">{isBn ? cat.labelBn : cat.labelEn}</div>
                  <div class="text-[10px] text-slate-400 mt-0.5 leading-tight">{isBn ? cat.descBn : cat.descEn}</div>
                </div>
              </button>
            {/each}
          </div>
        </div>

        {#if dynamicFields.length > 0}
          <div class="rounded-2xl bg-violet-500/10 border border-violet-400/30 p-4 space-y-3">
            <h3 class="text-xs font-bold text-violet-200">
              {isBn ? 'অতিরিক্ত তথ্য' : 'Additional Details'}
            </h3>
            {#each dynamicFields as field}
              {#if field.type === 'text'}
                <div class="space-y-1.5">
                  <label class="text-xs font-bold text-slate-300 flex items-center justify-between">
                    <span>{isBn ? field.labelBn : field.labelEn}</span>
                    {#if field.required}<span class="text-rose-400 text-xs">*</span>{/if}
                  </label>
                  <input
                    type="text"
                    bind:value={dynamicFieldValues[field.key]}
                    placeholder={isBn ? (field.placeholderBn ?? '') : (field.placeholderEn ?? '')}
                    class="w-full px-3.5 py-2.5 rounded-xl bg-white/[0.04] border border-white/10 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
                  />
                </div>
              {:else if field.type === 'number'}
                <div class="space-y-1.5">
                  <label class="text-xs font-bold text-slate-300 flex items-center justify-between">
                    <span>{isBn ? field.labelBn : field.labelEn}</span>
                    {#if field.required}<span class="text-rose-400 text-xs">*</span>{/if}
                  </label>
                  <input
                    type="number"
                    bind:value={dynamicFieldValues[field.key]}
                    placeholder={isBn ? (field.placeholderBn ?? '') : (field.placeholderEn ?? '')}
                    class="w-full px-3.5 py-2.5 rounded-xl bg-white/[0.04] border border-white/10 text-sm text-white placeholder:text-slate-500 focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
                  />
                </div>
              {:else if field.type === 'toggle'}
                <label class="flex items-center gap-3 cursor-pointer py-1">
                  <input type="checkbox" bind:checked={dynamicFieldValues[field.key]} class="sr-only peer" />
                  <div class="w-11 h-6 bg-white/10 rounded-full peer-checked:bg-violet-500 relative after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:bg-white after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:after:translate-x-5"></div>
                  <span class="text-xs font-bold text-slate-300">{isBn ? field.labelBn : field.labelEn}</span>
                </label>
              {:else if field.type === 'select' && field.options}
                <div class="space-y-1.5">
                  <label class="text-xs font-bold text-slate-300">
                    {isBn ? field.labelBn : field.labelEn}
                  </label>
                  <select
                    bind:value={dynamicFieldValues[field.key]}
                    class="w-full px-3.5 py-2.5 rounded-xl bg-white/[0.04] border border-white/10 text-sm text-white focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
                  >
                    <option value="">{isBn ? 'নির্বাচন করুন' : 'Select...'}</option>
                    {#each field.options as opt}
                      <option value={opt.id}>{isBn ? opt.labelBn : opt.labelEn}</option>
                    {/each}
                  </select>
                </div>
              {:else if field.type === 'multi-select' && field.options}
                <div class="space-y-1.5">
                  <label class="text-xs font-bold text-slate-300">
                    {isBn ? field.labelBn : field.labelEn}
                  </label>
                  <div class="flex flex-wrap gap-2">
                    {#each field.options as opt}
                      {@const selected = Array.isArray(dynamicFieldValues[field.key]) && dynamicFieldValues[field.key].includes(opt.id)}
                      <button
                        type="button"
                        onclick={() => {
                          const arr = Array.isArray(dynamicFieldValues[field.key]) ? [...dynamicFieldValues[field.key]] : [];
                          if (arr.includes(opt.id)) {
                            dynamicFieldValues[field.key] = arr.filter((x: string) => x !== opt.id);
                          } else {
                            dynamicFieldValues[field.key] = [...arr, opt.id];
                          }
                        }}
                        class="px-3 py-1.5 rounded-full text-xs font-medium border transition-all {selected ? 'bg-violet-500 text-white border-violet-500' : 'bg-white/[0.04] text-slate-300 border-white/15 hover:border-violet-400/50'}"
                      >
                        {isBn ? opt.labelBn : opt.labelEn}
                      </button>
                    {/each}
                  </div>
                </div>
              {/if}
            {/each}
          </div>
        {/if}

        <!-- Owner Name -->
        <div class="space-y-1.5">
          <label for="reg-owner" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('owner_manager_full_name')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <User class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="reg-owner"
              bind:value={ownerName}
              oninput={clearErrors}
              type="text"
              placeholder={t('eg_md_anwarul_karim')}
              class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.ownerName ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
            />
          </div>
          {#if errors.ownerName}
            <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.ownerName}</p>
          {/if}
        </div>

        <!-- Phone & Email Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <!-- Mobile Phone -->
          <div class="space-y-1.5">
            <div class="flex items-center justify-between gap-2">
              <label for="reg-merchant-phone" class="text-xs font-bold text-slate-300 flex items-center gap-1">
                <span>{t('contact_phone')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <CountrySwitcher class="scale-90" />
            </div>
            <div class="relative flex items-center">
              <span class="absolute left-3 text-xs font-bold text-orange-400 select-none pointer-events-none">
                {country.current.config.phone_prefix ?? '+880'}
              </span>
              <input
                id="reg-merchant-phone"
                bind:value={phone}
                oninput={clearErrors}
                type="tel"
                placeholder={country.current.config.phone_example ?? '01XXXXXXXXX'}
                class="w-full pl-14 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.phone ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
            {#if errors.phone}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.phone}</p>
            {/if}
          </div>

          <!-- Email (Optional) -->
          <div class="space-y-1.5">
            <label for="reg-merchant-email" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{t('business_email')}</span>
              <span class="text-[10px] text-slate-400">{t('optional')}</span>
            </label>
            <div class="relative">
              <Mail class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="reg-merchant-email"
                bind:value={email}
                oninput={clearErrors}
                type="email"
                placeholder="restaurant@kazi.com"
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.email ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
            {#if errors.email}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.email}</p>
            {/if}
          </div>
        </div>

        <!-- Location Helper / Auto-Detect GPS -->
        <div class="flex items-center justify-between p-3 rounded-2xl bg-orange-500/10 border border-orange-500/20">
          <div class="flex items-center gap-2.5">
            <div class="w-8 h-8 rounded-xl bg-orange-500/20 flex items-center justify-center text-orange-400 shrink-0">
              <Crosshair class="w-4 h-4 {detectingLocation ? 'animate-spin' : ''}" />
            </div>
            <div>
              <div class="text-xs font-bold text-white">
                {t('autodetect_gps_location')}
              </div>
              <div class="text-[11px] text-slate-400">
                {#if detectedCoords}
                  <span class="text-emerald-400 font-mono">📍 {detectedCoords.lat.toFixed(4)}, {detectedCoords.lng.toFixed(4)} ({t('locked')})</span>
                {:else}
                  {t('works_in_any_city_or_country_worldwide')}
                {/if}
              </div>
            </div>
          </div>
          <button
            type="button"
            onclick={detectCurrentLocation}
            disabled={detectingLocation}
            class="px-3 py-1.5 rounded-xl bg-orange-500 hover:bg-orange-600 disabled:opacity-50 text-white text-xs font-semibold flex items-center gap-1.5 transition-all shadow-sm shadow-orange-500/20 shrink-0"
          >
            {#if detectingLocation}
              <Loader2 class="w-3.5 h-3.5 animate-spin" />
              <span>{t('detecting')}</span>
            {:else}
              <Crosshair class="w-3.5 h-3.5" />
              <span>{t('get_gps')}</span>
            {/if}
          </button>
        </div>

        <!-- City & Store Address Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <!-- City -->
          <div class="space-y-1.5 sm:col-span-1">
            <label for="reg-merchant-city" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{t('city_region')}</span>
              <span class="text-rose-400 text-xs">*</span>
            </label>
            <div class="relative">
              <MapPin class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                id="reg-merchant-city"
                bind:value={city}
                oninput={clearErrors}
                list="global-city-options"
                type="text"
                placeholder={t('eg_nilphamari_domar_london')}
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.city ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
              <datalist id="global-city-options">
                {#each availableCities as c}
                  <option value={c.id}>{isBn ? c.nameBn : c.nameEn}</option>
                {/each}
              </datalist>
            </div>
            {#if errors.city}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.city}</p>
            {/if}
          </div>

          <!-- Full Address -->
          <div class="space-y-1.5 sm:col-span-2">
            <label for="reg-merchant-address" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{t('full_store_address')}</span>
              <span class="text-rose-400 text-xs">*</span>
            </label>
            <div class="relative">
              <Building2 class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="reg-merchant-address"
                bind:value={address}
                oninput={handleAddressInput}
                type="text"
                placeholder={t('shop_road_area')}
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.address ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
            {#if errors.address}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.address}</p>
            {/if}
          </div>
        </div>

        {#if requiresPasswordFields}
          {#if useSeparateAccount}
            <!-- Optional Label for linked sub-account -->
            <div class="space-y-1.5">
              <label for="reg-merchant-label" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{isBn ? 'অ্যাকাউন্ট লেবেল (ঐচ্ছিক)' : 'Account Label (Optional)'}</span>
                <span class="text-[10px] text-slate-400">{isBn ? 'সুইচারে দেখাবে' : 'Shown in switcher'}</span>
              </label>
              <input
                id="reg-merchant-label"
                bind:value={accountLabel}
                type="text"
                placeholder={isBn ? 'যেমন: ব্যবসা / স্টোর ২ / পরিবার' : 'e.g. Business, Store 2, Branch'}
                class="w-full px-4 py-2.5 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
          {/if}

          <!-- Passwords Grid -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <!-- Password -->
            <div class="space-y-1.5">
              <label for="reg-merchant-pass" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{t('password')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-merchant-pass"
                  bind:value={password}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={t('min_6_characters')}
                  class="w-full pl-10 pr-10 py-2.5 rounded-2xl bg-white/[0.05] border {errors.password ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
                />
                <button
                  type="button"
                  onclick={() => (showPassword = !showPassword)}
                  class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white transition"
                >
                  {#if showPassword}
                    <EyeOff class="w-3.5 h-3.5" />
                  {:else}
                    <Eye class="w-3.5 h-3.5" />
                  {/if}
                </button>
              </div>
              {#if errors.password}
                <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.password}</p>
              {/if}
            </div>

            <!-- Confirm Password -->
            <div class="space-y-1.5">
              <label for="reg-merchant-conf" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{t('confirm_password')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-merchant-conf"
                  bind:value={confirmPassword}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={t('reenter_password')}
                  class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.confirmPassword ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
                />
              </div>
              {#if errors.confirmPassword}
                <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.confirmPassword}</p>
              {/if}
            </div>
          </div>

          <!-- Password Strength Meter -->
          {#if password}
            <div class="flex items-center gap-2 pt-1" aria-live="polite">
              <div class="flex h-1.5 flex-1 gap-1" aria-hidden="true">
                {#each [1, 2, 3, 4] as seg}
                  <span class="flex-1 rounded-full {strength >= seg ? strengthColor[strength] : 'bg-white/10'}"></span>
                {/each}
              </div>
              <span class="text-[11px] font-semibold text-slate-400">{strengthLabel}</span>
            </div>
          {/if}
        {:else}
          <div class="p-3 rounded-xl bg-white/[0.04] border border-white/10 text-xs text-slate-400 flex items-center gap-2">
            <Lock class="w-4 h-4 text-emerald-400 shrink-0" />
            <span>{t('your_current_logged_in_account_credentials_will_be')}</span>
          </div>
        {/if}

        <!-- Terms Agreement -->
        <div class="pt-1">
          <label class="flex items-start gap-2.5 cursor-pointer">
            <input
              type="checkbox"
              bind:checked={agreeTerms}
              class="mt-1 rounded border-white/20 bg-white/10 text-orange-500 focus:ring-orange-500"
            />
            <span class="text-xs text-slate-300 leading-relaxed">
              {t('i_agree_to_the_kazi_merchant_agreement_commission')}
            </span>
          </label>
          {#if errors.terms}
            <p class="text-[11px] text-rose-400 font-medium pl-1 mt-1">{errors.terms}</p>
          {/if}
        </div>

        <!-- Submit Button -->
        <Button
          type="submit"
          disabled={submitting}
          class="w-full h-12 rounded-2xl bg-gradient-to-r from-amber-500 via-orange-600 to-rose-600 hover:from-amber-600 hover:to-rose-700 text-white font-bold text-sm shadow-lg shadow-orange-500/25 transition-all mt-4 cursor-pointer flex items-center justify-center gap-2"
        >
          {#if submitting}
            <Loader2 class="w-4 h-4 animate-spin" />
            <span>{t('creating_merchant_account')}</span>
          {:else}
            <span>{t('register_store_proceed')}</span>
            <ArrowRight class="w-4 h-4" />
          {/if}
        </Button>

        <!-- Login Switcher -->
        <div class="text-center pt-2">
          <span class="text-xs text-slate-400">
            {t('already_have_a_merchant_account')}
          </span>
          <a
            href="/merchant/login"
            class="text-xs text-amber-400 hover:text-amber-300 font-bold hover:underline ml-1.5 transition-colors"
          >
            {t('sign_in_here')}
          </a>
        </div>
      </form>

      <!-- Perks Strip -->
      <div class="mt-6 pt-5 border-t border-white/[0.08] grid grid-cols-3 gap-2 text-center text-[10px] text-slate-400">
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Clock class="w-3.5 h-3.5 text-amber-400 mx-auto mb-1" />
          <span>{t('realtime_kitchen_kds_124')}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <DollarSign class="w-3.5 h-3.5 text-emerald-400 mx-auto mb-1" />
          <span>{t('daily_auto_payouts')}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Shield class="w-3.5 h-3.5 text-rose-400 mx-auto mb-1" />
          <span>{t('247_dedicated_support')}</span>
        </div>
      </div>
    </div>

    <!-- Portal Switchers -->
    <div class="mt-6 p-4 rounded-2xl bg-white/[0.02] border border-white/[0.06] text-center space-y-2">
      <p class="text-xs text-slate-400 font-semibold">{t('other_portals')}</p>
      <div class="flex items-center justify-center gap-2 flex-wrap">
        <a
          href="/auth/login"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <User class="w-3.5 h-3.5 text-cyan-400" />
          <span>{t('customer_login')}</span>
        </a>
        <a
          href="/rider/register"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <Bike class="w-3.5 h-3.5 text-emerald-400" />
          <span>{t('rider_sign_up')}</span>
        </a>
      </div>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-slate-500">
    <p>© 2026 KAZI SuperApp Merchant Network. {t('all_rights_reserved')}</p>
  </footer>
</div>
