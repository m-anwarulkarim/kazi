<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { goto } from "$app/navigation";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import AuthAlert from "$lib/components/auth/AuthAlert.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import CountrySwitcher from "$lib/components/shared/country-switcher.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { normalizePhone, normalizePhoneForCountry, looksLikeEmail, passwordStrength } from "$lib/auth/phone";
  import { describeAuthFailure, type AuthFeedback } from "$lib/auth/login-feedback";
  import { getPendingReferral, clearPendingReferral } from "$lib/utils/referral";
  import {
    Bike,
    Car,
    Zap,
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
    Store,
    HelpCircle,
    UserPlus,
    Sparkles
  } from "lucide-svelte";

  let fullName = $state("");
  let phone = $state("");
  let email = $state("");
  let vehicleType = $state("motorcycle");
  let city = $state("");
  let password = $state("");
  let confirmPassword = $state("");
  let showPassword = $state(false);
  let agreeTerms = $state(true);
  let accountMode = $state<"current" | "separate">("current");
  let accountLabel = $state("");

  let submitting = $state(false);
  let feedback = $state<AuthFeedback | null>(null);
  let errors = $state<{
    fullName?: string;
    phone?: string;
    email?: string;
    city?: string;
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
  const strengthColor = ["bg-slate-300", "bg-rose-500", "bg-amber-500", "bg-teal-500", "bg-emerald-400"];

  const VEHICLES = [
    { id: "motorcycle", labelBn: "মোটরবাইক", labelEn: "Motorcycle", icon: Bike, descBn: "দ্রুততম ডেলিভারি", descEn: "Fast delivery" },
    { id: "bicycle", labelBn: "সাইকেল", labelEn: "Bicycle", icon: Bike, descBn: "পরিবেশবান্ধব ও সাশ্রয়ী", descEn: "Eco-friendly" },
    { id: "ev_bike", labelBn: "ই-বাইক", labelEn: "EV Bike", icon: Zap, descBn: "কম খরচে বিদ্যুৎচালিত", descEn: "Low operating cost" },
    { id: "car", labelBn: "কার / সিএনজি", labelEn: "Car / CNG", icon: Car, descBn: "বড় পার্সেল ডেলিভারি", descEn: "Heavy parcels" }
  ];

  const CITIES = [
    { id: "Nilphamari", nameBn: "নীলফামারী", nameEn: "Nilphamari" },
    { id: "Domar", nameBn: "ডোমার", nameEn: "Domar" },
    { id: "Saidpur", nameBn: "সৈয়দপুর", nameEn: "Saidpur" },
    { id: "Rangpur", nameBn: "রংপুর", nameEn: "Rangpur" },
    { id: "Dinajpur", nameBn: "দিনাজপুর", nameEn: "Dinajpur" },
    { id: "Dhaka", nameBn: "ঢাকা", nameEn: "Dhaka" },
    { id: "Chattogram", nameBn: "চট্টগ্রাম", nameEn: "Chattogram" },
    { id: "Sylhet", nameBn: "সিলেট", nameEn: "Sylhet" },
    { id: "Rajshahi", nameBn: "রাজশাহী", nameEn: "Rajshahi" },
    { id: "Khulna", nameBn: "খুলনা", nameEn: "Khulna" },
    { id: "Barishal", nameBn: "বরিশাল", nameEn: "Barishal" },
    { id: "Mymensingh", nameBn: "ময়মনসিংহ", nameEn: "Mymensingh" },
    { id: "Bogura", nameBn: "বগুড়া", nameEn: "Bogura" },
    { id: "Cumilla", nameBn: "কুমিল্লা", nameEn: "Cumilla" },
    { id: "Cox's Bazar", nameBn: "কক্সবাজার", nameEn: "Cox's Bazar" },
    { id: "London", nameBn: "লন্ডন", nameEn: "London" },
    { id: "Manchester", nameBn: "ম্যানচেস্টার", nameEn: "Manchester" },
    { id: "Birmingham", nameBn: "বার্মিংহাম", nameEn: "Birmingham" },
    { id: "Leeds", nameBn: "লিডস", nameEn: "Leeds" },
    { id: "Edinburgh", nameBn: "এডিনবরা", nameEn: "Edinburgh" },
    { id: "Dubai", nameBn: "দুবাই", nameEn: "Dubai" },
    { id: "New York", nameBn: "নিউ ইয়র্ক", nameEn: "New York" }
  ];

  const DEFAULT_CITY_ID = "c1000000-0000-0000-0000-000000000001"; // Fallback if API unreachable
  let backendCities = $state<Array<{ id: string; name: string }>>([]);

  // Prefer live active cities from `/logistics/cities` so newly onboarded global cities appear immediately.
  const availableCities = $derived.by(() => {
    if (backendCities.length === 0) return CITIES;
    return backendCities.map((bc) => {
      const match = CITIES.find((c) => c.id.toLowerCase() === bc.name.toLowerCase() || c.nameEn.toLowerCase() === bc.name.toLowerCase());
      return match ?? { id: bc.name, nameBn: bc.name, nameEn: bc.name };
    });
  });

  onMount(async () => {
    if (auth.isLoggedIn && auth.user) {
      if (!fullName && auth.user.full_name) fullName = auth.user.full_name;
      if (!phone && auth.user.phone) phone = auth.user.phone;
      if (!email && auth.user.email) email = auth.user.email;
    }
    try {
      const res = await api.get<Array<{ id: string; name: string }>>("/logistics/cities");
      if (res.success && Array.isArray(res.data) && res.data.length > 0) {
        backendCities = res.data;
      }
    } catch {}
  });

  function clearErrors() {
    errors = {};
    feedback = null;
  }

  async function handleRegister(e: SubmitEvent) {
    e.preventDefault();
    clearErrors();

    const normalizedPhone = normalizePhoneForCountry(phone, country.code);
    if (!fullName.trim() || fullName.trim().length < 2) {
      errors.fullName = t('enter_your_full_name_at_least_2_characters');
    }
    if (!normalizedPhone) {
      errors.phone = t('enter_a_valid_mobile_number_for_your_country');
    }
    if (email.trim() && !looksLikeEmail(email)) {
      errors.email = t('enter_a_valid_email_address');
    }
    if (!city.trim()) {
      errors.city = t('enter_operating_city_or_area');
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
      errors.terms = t('you_must_agree_to_the_terms');
    }

    if (Object.keys(errors).length > 0) return;

    submitting = true;
    try {
      const selectedCityId =
        backendCities.find((c) => c.name.toLowerCase() === city.toLowerCase())?.id ||
        (backendCities.length > 0 ? backendCities[0].id : DEFAULT_CITY_ID);

      const createRiderDraft = async () => {
        try {
          localStorage.setItem("kazi_rider_pref_vehicle", vehicleType);
          localStorage.setItem("kazi_rider_pref_city", selectedCityId);
        } catch {}
        try {
          await api.post("/logistics/onboarding/apply", {
            vehicle_type: vehicleType,
            city_id: selectedCityId
          });
        } catch (err) {
          console.warn("Initial onboarding apply notice:", err);
        }
      };

      // Case 1A: Logged in + creating a separate linked account with a different phone number
      if (auth.isLoggedIn && useSeparateAccount) {
        const subResult = await auth.registerAndLinkSub({
          full_name: fullName.trim(),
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
        await createRiderDraft();
        toast.success(
          isBn
            ? 'নতুন রাইডার অ্যাকাউন্ট তৈরি ও লিংক করা হয়েছে! এখন KYC সম্পন্ন করুন।'
            : 'New linked rider account created! Please complete KYC onboarding.'
        );
        goto("/rider/onboarding");
        return;
      }

      // Case 1B: Already logged in -> submit on current account (multi-role)
      if (auth.isLoggedIn) {
        await createRiderDraft();
        toast.success(
          t('rider_application_started_please_provide_your_veri')
        );
        goto("/rider/onboarding");
        return;
      }

      // Case 2: Visitor not logged in -> Register new user
      const regPayload: { full_name: string; phone: string; password: string; country_code?: string; email?: string; referral_code?: string } = {
        full_name: fullName.trim(),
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
        // If phone already registered, try signing in with the entered password
        if (regResult.code === "phone_taken" || (regResult.error && regResult.error.includes("নিবন্ধিত"))) {
          const loginRes = await auth.login(normalizedPhone!, password);
          if (loginRes.success) {
            await createRiderDraft();
            toast.success(
              t('signed_in_successfully_please_complete_your_rider')
            );
            goto("/rider/onboarding");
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
      await createRiderDraft();

      toast.success(
        t('registration_successful_please_upload_your_verific')
      );
      goto("/rider/onboarding");
    } catch (err: any) {
      feedback = describeAuthFailure({ status: 500, message: err?.message }, isBn);
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>{t('kazi_rider_registration_delivery_partner_sign_up')}</title>
</svelte:head>

<div
  class="min-h-screen bg-[#07130f] text-white flex flex-col justify-between relative overflow-hidden select-none"
>
  <!-- Background Glows -->
  <div
    class="absolute -top-40 -left-40 w-96 h-96 rounded-full bg-emerald-500/20 blur-[130px] pointer-events-none"
  ></div>
  <div
    class="absolute top-1/3 -right-40 w-96 h-96 rounded-full bg-cyan-600/20 blur-[140px] pointer-events-none"
  ></div>
  <div
    class="absolute -bottom-40 left-1/3 w-96 h-96 rounded-full bg-teal-500/15 blur-[130px] pointer-events-none"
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
        class="w-10 h-10 rounded-2xl bg-gradient-to-br from-emerald-500 via-teal-600 to-cyan-600 flex items-center justify-center text-white shadow-lg shadow-emerald-500/25 group-hover:scale-105 transition-transform"
      >
        <Bike class="w-5 h-5" />
      </div>
      <div>
        <div class="font-black text-base text-white tracking-tight flex items-center gap-1.5">
          <span>KAZI SUPERAPP</span>
          <span
            class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 font-black"
            >RIDER</span
          >
        </div>
        <div class="text-[11px] text-slate-400">
          {t('delivery_hero_rider_fleet')}
        </div>
      </div>
    </a>

    <div class="flex items-center gap-2.5">
      <LanguageSwitcher
        variant="compact"
        class="!h-8.5 !px-2.5 !rounded-full !bg-white/[0.08] !border-white/15 !text-white hover:!bg-white/[0.15] hover:!text-emerald-300 shadow-sm"
      />
      <a
        href="/rider/login"
        class="px-3.5 py-1.5 rounded-full bg-white/[0.06] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-semibold transition-all flex items-center gap-1.5"
      >
        <span>{t('already_have_an_account_sign_in')}</span>
        <ArrowRight class="w-3.5 h-3.5 text-emerald-400" />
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
        class="absolute top-0 inset-x-0 h-1 bg-gradient-to-r from-emerald-400 via-teal-500 to-cyan-500"
      ></div>

      <!-- Header -->
      <div class="text-center mb-6">
        <div
          class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 text-xs font-bold mb-3"
        >
          <Bike class="w-4 h-4 text-emerald-400" />
          <span>{t('new_rider_sign_up')}</span>
        </div>
        <h1 class="text-2xl font-black text-white tracking-tight">
          {t('join_kazi_rider_fleet')}
        </h1>
        <p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
          {t('deliver_food_groceries_and_parcels_earn_on_your_ow')}
        </p>
      </div>

      <!-- Form Inputs -->
      <form onsubmit={handleRegister} class="space-y-4" novalidate>
        <AuthAlert {feedback} variant="dark" onDismiss={() => (feedback = null)} />

        {#if auth.isLoggedIn}
          <div class="p-4 rounded-2xl bg-emerald-500/10 border border-emerald-500/25 space-y-3 text-xs">
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1">
                <div class="font-bold text-emerald-300 flex items-center gap-1.5">
                  <CheckCircle2 class="w-4 h-4 text-emerald-400 shrink-0" />
                  <span>{isBn ? `আপনি ${auth.user?.full_name || 'ইউজার'} (${auth.user?.phone || ''}) হিসেবে লগইন আছেন` : `Logged in as ${auth.user?.full_name || 'User'} (${auth.user?.phone || ''})`}</span>
                </div>
                <p class="text-slate-300 text-[11px] leading-relaxed">
                  {isBn
                    ? 'একই অ্যাকাউন্টে রাইডার রোল যোগ করুন অথবা নতুন মোবাইল নাম্বার দিয়ে আলাদা লিংকড অ্যাকাউন্ট খুলুন।'
                    : 'Apply on your current account (multi-role) or register a separate linked account with another phone number.'}
                </p>
              </div>
              <a
                href={auth.isRider ? "/rider" : "/rider/onboarding"}
                class="px-3 py-1.5 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-white font-bold text-xs shrink-0 transition shadow-sm"
              >
                {auth.isRider ? (isBn ? 'রাইডার পোর্টাল' : 'Rider Portal') : t('go_to_onboarding')}
              </a>
            </div>

            <!-- Smart dual-mode toggle -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 pt-1">
              <button
                type="button"
                onclick={() => {
                  accountMode = "current";
                  phone = auth.user?.phone || "";
                  fullName = auth.user?.full_name || fullName;
                  email = auth.user?.email || email;
                  clearErrors();
                }}
                class="flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl border text-[11px] font-bold transition-all cursor-pointer {!useSeparateAccount
                  ? 'bg-emerald-500/25 border-emerald-400 text-white shadow-xs'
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
                  ? 'bg-cyan-500/25 border-cyan-400 text-white shadow-xs'
                  : 'bg-white/[0.04] border-white/10 text-slate-300 hover:bg-white/[0.08]'}"
              >
                <UserPlus class="w-3.5 h-3.5 shrink-0" />
                <span>{isBn ? 'নতুন নাম্বারে আলাদা অ্যাকাউন্ট খুলুন' : 'Apply with another number'}</span>
              </button>
            </div>

            {#if isDifferentPhone}
              <div class="px-3 py-2 rounded-xl bg-cyan-500/15 border border-cyan-400/30 text-cyan-200 text-[11px] font-semibold flex items-center gap-2">
                <Sparkles class="w-3.5 h-3.5 text-cyan-300 shrink-0" />
                <span>
                  {isBn
                    ? 'নতুন নাম্বার শনাক্ত হয়েছে — আপনার বর্তমান অ্যাকাউন্টের সাথে লিংকড আলাদা রাইডার অ্যাকাউন্ট তৈরি হবে।'
                    : 'Different phone number detected — a separate linked rider account will be created & linked.'}
                </span>
              </div>
            {/if}
          </div>
        {/if}

        <!-- Full Name -->
        <div class="space-y-1.5">
          <label for="reg-name" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('full_name_as_on_nid')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <User class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="reg-name"
              bind:value={fullName}
              oninput={clearErrors}
              type="text"
              placeholder={t('eg_md_karim_rahman')}
              class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.fullName ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
            />
          </div>
          {#if errors.fullName}
            <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.fullName}</p>
          {/if}
        </div>

        <!-- Phone & Email Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <!-- Mobile Phone -->
          <div class="space-y-1.5">
            <div class="flex items-center justify-between gap-2">
              <label for="reg-phone" class="text-xs font-bold text-slate-300 flex items-center gap-1">
                <span>{t('mobile_phone')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <CountrySwitcher class="scale-90" />
            </div>
            <div class="relative flex items-center">
              <span class="absolute left-3 text-xs font-bold text-emerald-400 select-none pointer-events-none">
                {country.current.config.phone_prefix ?? '+880'}
              </span>
              <input
                id="reg-phone"
                bind:value={phone}
                oninput={clearErrors}
                type="tel"
                placeholder={country.current.config.phone_example ?? '01XXXXXXXXX'}
                class="w-full pl-14 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.phone ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
              />
            </div>
            {#if errors.phone}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.phone}</p>
            {/if}
          </div>

          <!-- Email (Optional) -->
          <div class="space-y-1.5">
            <label for="reg-email" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{t('email_optional')}</span>
              <span class="text-[10px] text-slate-400">{t('optional')}</span>
            </label>
            <div class="relative">
              <Mail class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="reg-email"
                bind:value={email}
                oninput={clearErrors}
                type="email"
                placeholder="rider@example.com"
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.email ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
              />
            </div>
            {#if errors.email}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.email}</p>
            {/if}
          </div>
        </div>

        <!-- Vehicle Type Selector -->
        <div class="space-y-1.5">
          <label class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('select_your_vehicle_type')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
            {#each VEHICLES as v}
              {@const Icon = v.icon}
              {@const selected = vehicleType === v.id}
              <button
                type="button"
                onclick={() => (vehicleType = v.id)}
                class="p-2.5 rounded-2xl border text-left transition-all flex flex-col justify-between {selected ? 'bg-emerald-500/20 border-emerald-400 text-white shadow-md shadow-emerald-500/10' : 'bg-white/[0.03] border-white/10 text-slate-300 hover:bg-white/[0.06]'}"
              >
                <div class="flex items-center justify-between">
                  <Icon class="w-4 h-4 {selected ? 'text-emerald-400' : 'text-slate-400'}" />
                  {#if selected}
                    <CheckCircle2 class="w-3.5 h-3.5 text-emerald-400" />
                  {/if}
                </div>
                <div class="mt-2">
                  <div class="text-xs font-bold leading-tight">{isBn ? v.labelBn : v.labelEn}</div>
                  <div class="text-[10px] text-slate-400 mt-0.5 leading-tight">{isBn ? v.descBn : v.descEn}</div>
                </div>
              </button>
            {/each}
          </div>
        </div>

        <!-- Operating City -->
        <div class="space-y-1.5">
          <label for="reg-city" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{t('operating_city_hub')}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <MapPin class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              id="reg-city"
              bind:value={city}
              oninput={clearErrors}
              list="rider-city-options"
              type="text"
              placeholder={t('eg_nilphamari_domar_rangpur_london')}
              class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.city ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
            />
            <datalist id="rider-city-options">
              {#each availableCities as c}
                <option value={c.id}>{isBn ? c.nameBn : c.nameEn}</option>
              {/each}
            </datalist>
          </div>
          {#if errors.city}
            <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.city}</p>
          {/if}
        </div>

        {#if requiresPasswordFields}
          {#if useSeparateAccount}
            <!-- Optional Label for linked sub-account -->
            <div class="space-y-1.5">
              <label for="reg-rider-label" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{isBn ? 'অ্যাকাউন্ট লেবেল (ঐচ্ছিক)' : 'Account Label (Optional)'}</span>
                <span class="text-[10px] text-slate-400">{isBn ? 'সুইচারে দেখাবে' : 'Shown in switcher'}</span>
              </label>
              <input
                id="reg-rider-label"
                bind:value={accountLabel}
                type="text"
                placeholder={isBn ? 'যেমন: রাইডার / কাজ / পরিবার' : 'e.g. Work, Rider, Business'}
                class="w-full px-4 py-2.5 rounded-2xl bg-white/[0.05] border border-white/10 text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
              />
            </div>
          {/if}

          <!-- Passwords Grid -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <!-- Password -->
            <div class="space-y-1.5">
              <label for="reg-pass" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{t('password')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-pass"
                  bind:value={password}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={t('min_6_characters')}
                  class="w-full pl-10 pr-10 py-2.5 rounded-2xl bg-white/[0.05] border {errors.password ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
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
              <label for="reg-pass-conf" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{t('confirm_password')}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-pass-conf"
                  bind:value={confirmPassword}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={t('reenter_password')}
                  class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.confirmPassword ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition-all"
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
              class="mt-1 rounded border-white/20 bg-white/10 text-emerald-500 focus:ring-emerald-500"
            />
            <span class="text-xs text-slate-300 leading-relaxed">
              {t('i_agree_to_the_kazi_rider_partner_terms_code_of_co')}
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
          class="w-full h-12 rounded-2xl bg-gradient-to-r from-emerald-500 via-teal-600 to-cyan-600 hover:from-emerald-600 hover:to-cyan-700 text-white font-bold text-sm shadow-lg shadow-emerald-500/25 transition-all mt-4 cursor-pointer flex items-center justify-center gap-2"
        >
          {#if submitting}
            <Loader2 class="w-4 h-4 animate-spin" />
            <span>{t('creating_account')}</span>
          {:else}
            <span>{t('create_account_upload_kyc')}</span>
            <ArrowRight class="w-4 h-4" />
          {/if}
        </Button>

        <!-- Login Switcher -->
        <div class="text-center pt-2">
          <span class="text-xs text-slate-400">
            {t('already_have_a_rider_account')}
          </span>
          <a
            href="/rider/login"
            class="text-xs text-emerald-400 hover:text-emerald-300 font-bold hover:underline ml-1.5 transition-colors"
          >
            {t('sign_in_here')}
          </a>
        </div>
      </form>

      <!-- Perks Strip -->
      <div class="mt-6 pt-5 border-t border-white/[0.08] grid grid-cols-3 gap-2 text-center text-[10px] text-slate-400">
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <DollarSign class="w-3.5 h-3.5 text-emerald-400 mx-auto mb-1" />
          <span>{t('daily_earnings_bonus')}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Zap class="w-3.5 h-3.5 text-cyan-400 mx-auto mb-1" />
          <span>{t('flexible_shift_hours')}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Shield class="w-3.5 h-3.5 text-teal-400 mx-auto mb-1" />
          <span>{t('onroad_insurance')}</span>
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
          href="/merchant/register"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <Store class="w-3.5 h-3.5 text-amber-400" />
          <span>{t('merchant_sign_up')}</span>
        </a>
      </div>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-slate-500">
    <p>© 2026 KAZI SuperApp Rider Fleet. {t('all_rights_reserved')}</p>
  </footer>
</div>
