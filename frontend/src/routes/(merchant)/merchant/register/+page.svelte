<script lang="ts">
  import { goto } from "$app/navigation";
  import { onMount } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { api } from "$lib/api";
  import { toast } from "svelte-sonner";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import AuthAlert from "$lib/components/auth/AuthAlert.svelte";
  import LanguageSwitcher from "$lib/components/layout/language-switcher.svelte";
  import { normalizeBdPhone, looksLikeEmail, passwordStrength } from "$lib/auth/phone";
  import { describeAuthFailure, type AuthFeedback } from "$lib/auth/login-feedback";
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
    Clock
  } from "lucide-svelte";

  let businessName = $state("");
  let businessType = $state("restaurant");
  let ownerName = $state("");
  let phone = $state("");
  let email = $state("");
  let city = $state("Dhaka");
  let address = $state("");
  let password = $state("");
  let confirmPassword = $state("");
  let showPassword = $state(false);
  let agreeTerms = $state(true);

  let submitting = $state(false);
  let feedback = $state<AuthFeedback | null>(null);
  let errors = $state<{
    businessName?: string;
    businessType?: string;
    ownerName?: string;
    phone?: string;
    email?: string;
    address?: string;
    password?: string;
    confirmPassword?: string;
    terms?: string;
  }>({});

  const isBn = $derived(i18n.isBangla);
  const strength = $derived(passwordStrength(password));
  const strengthLabel = $derived(
    [
      isBn ? "অন্তত ৬ অক্ষর" : "At least 6 characters",
      isBn ? "দুর্বল" : "Weak",
      isBn ? "মোটামুটি" : "Fair",
      isBn ? "ভালো" : "Good",
      isBn ? "শক্তিশালী" : "Strong"
    ][strength]
  );
  const strengthColor = ["bg-slate-300", "bg-rose-500", "bg-amber-500", "bg-orange-400", "bg-emerald-400"];

  const CATEGORIES = [
    { id: "restaurant", labelBn: "রেস্তোরাঁ ও ক্যাফে", labelEn: "Restaurant & Cafe", icon: UtensilsCrossed, descBn: "খাবার ও ফাস্টফুড", descEn: "Dine-in & takeaways" },
    { id: "grocery", labelBn: "গ্রোসারি ও সুপারশপ", labelEn: "Grocery & Mart", icon: ShoppingBag, descBn: "মুদি ও নিত্যপ্রয়োজনীয়", descEn: "Groceries & FMCG" },
    { id: "cloud_kitchen", labelBn: "ক্লাউড কিচেন", labelEn: "Cloud Kitchen", icon: CookingPot, descBn: "হোমমেড ও ডেলিভারি অনলি", descEn: "Delivery-only food" },
    { id: "pharmacy", labelBn: "ফার্মেসি", labelEn: "Pharmacy", icon: Pill, descBn: "ওষুধ ও হেলথকেয়ার", descEn: "Medicine & Health" }
  ];

  const CITIES = [
    { id: "Dhaka", nameBn: "ঢাকা", nameEn: "Dhaka" },
    { id: "Chattogram", nameBn: "চট্টগ্রাম", nameEn: "Chattogram" },
    { id: "Sylhet", nameBn: "সিলেট", nameEn: "Sylhet" },
    { id: "Rajshahi", nameBn: "রাজশাহী", nameEn: "Rajshahi" },
    { id: "Khulna", nameBn: "খুলনা", nameEn: "Khulna" }
  ];

  const CITY_COORDS: Record<string, { lat: number; lng: number }> = {
    Dhaka: { lat: 23.8103, lng: 90.4125 },
    Chattogram: { lat: 22.3569, lng: 91.7832 },
    Sylhet: { lat: 24.8949, lng: 91.8687 },
    Rajshahi: { lat: 24.3745, lng: 88.6042 },
    Khulna: { lat: 22.8456, lng: 89.5403 }
  };

  onMount(() => {
    if (auth.isLoggedIn) {
      if (auth.isMerchant) {
        goto("/merchant");
        return;
      }
      if (auth.user) {
        if (!ownerName && auth.user.full_name) ownerName = auth.user.full_name;
        if (!phone && auth.user.phone) phone = auth.user.phone;
        if (!email && auth.user.email) email = auth.user.email;
      }
    }
  });

  function clearErrors() {
    errors = {};
    feedback = null;
  }

  async function handleRegister(e: SubmitEvent) {
    e.preventDefault();
    clearErrors();

    const normalizedPhone = normalizeBdPhone(phone);
    if (!businessName.trim() || businessName.trim().length < 2) {
      errors.businessName = isBn ? "দোকান বা রেস্তোরাঁর নাম লিখুন (কমপক্ষে ২ অক্ষর)" : "Enter store or business name";
    }
    if (!ownerName.trim() || ownerName.trim().length < 2) {
      errors.ownerName = isBn ? "মালিক বা ম্যানেজারের পুরো নাম লিখুন" : "Enter owner or manager's full name";
    }
    if (!normalizedPhone) {
      errors.phone = isBn ? "সঠিক ১১ ডিজিট বাংলাদেশি মোবাইল নম্বর দিন (01XXXXXXXXX)" : "Enter a valid 11-digit mobile number";
    }
    if (email.trim() && !looksLikeEmail(email)) {
      errors.email = isBn ? "সঠিক ইমেইল ঠিকানা দিন" : "Enter a valid email address";
    }
    if (!address.trim() || address.trim().length < 5) {
      errors.address = isBn ? "দোকানের সম্পূর্ণ ঠিকানা লিখুন (রোড, এরিয়া)" : "Enter complete store address";
    }
    if (!auth.isLoggedIn) {
      if (!password || password.length < 6) {
        errors.password = isBn ? "পাসওয়ার্ড কমপক্ষে ৬ অক্ষরের হতে হবে" : "Password must be at least 6 characters";
      }
      if (password !== confirmPassword) {
        errors.confirmPassword = isBn ? "পাসওয়ার্ড দুটি মিলছে না" : "Passwords do not match";
      }
    }
    if (!agreeTerms) {
      errors.terms = isBn ? "শর্তাবলীতে সম্মতি দেওয়া আবশ্যক" : "You must agree to the merchant terms";
    }

    if (Object.keys(errors).length > 0) return;

    submitting = true;
    try {
      const coords = CITY_COORDS[city] || { lat: 23.8103, lng: 90.4125 };

      const createOnboardingDraft = async () => {
        try {
          await api.post("/restaurants/onboarding", {
            business_name: businessName.trim(),
            business_type: businessType,
            store_phone: normalizedPhone,
            full_address: `${address.trim()}, ${city}`,
            latitude: coords.lat,
            longitude: coords.lng
          });
        } catch (err) {
          console.warn("Initial merchant onboarding apply notice:", err);
        }
      };

      // Case 1: Already logged in as customer
      if (auth.isLoggedIn) {
        await createOnboardingDraft();
        toast.success(
          isBn
            ? "মার্চেন্ট আবেদন শুরু হয়েছে! পরবর্তী ধাপে শপ প্রোফাইল সম্পন্ন করুন।"
            : "Merchant application started! Please complete your shop profile."
        );
        goto("/merchant/onboarding");
        return;
      }

      // Case 2: Visitor not logged in -> Register new user
      const regPayload: { full_name: string; phone: string; password: string; email?: string } = {
        full_name: ownerName.trim(),
        phone: normalizedPhone!,
        password
      };
      if (email.trim()) regPayload.email = email.trim();

      const regResult = await auth.register(regPayload);
      if (!regResult.success) {
        // If phone already registered, try signing in with the provided password
        if (regResult.code === "phone_taken" || (regResult.error && regResult.error.includes("নিবন্ধিত"))) {
          const loginRes = await auth.login(normalizedPhone!, password);
          if (loginRes.success) {
            await createOnboardingDraft();
            toast.success(
              isBn
                ? "আপনার অ্যাকাউন্টে লগইন সম্পন্ন হয়েছে! পরবর্তী ধাপে শপ প্রোফাইল সম্পন্ন করুন।"
                : "Signed in successfully! Please complete your merchant store profile."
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
        isBn
          ? "মার্চেন্ট রেজিস্ট্রেশন সফল! পরবর্তী ধাপে শপ প্রোফাইল সম্পন্ন করুন।"
          : "Registration successful! Please complete your merchant store profile."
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
  <title>{isBn ? "KAZI মার্চেন্ট রেজিস্ট্রেশন | রেস্তোরাঁ ও কিচেন পার্টনার সাইন আপ" : "KAZI Merchant Registration | Restaurant & Kitchen Sign Up"}</title>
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
          {isBn ? "রেস্তোরাঁ ও লাইভ কিচেন পার্টনার" : "Restaurant & Live Kitchen Partner"}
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
        <span>{isBn ? "ইতিমধ্যে পার্টনার? লগইন" : "Already a partner? Sign in"}</span>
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
          <span>{isBn ? "নতুন মার্চেন্ট পার্টনার সাইন আপ" : "New Merchant Sign Up"}</span>
        </div>
        <h1 class="text-2xl font-black text-white tracking-tight">
          {isBn ? "আপনার ব্যবসা কাজী প্ল্যাটফর্মে যুক্ত করুন" : "Register Your Business on KAZI"}
        </h1>
        <p class="text-xs text-slate-400 mt-1.5 leading-relaxed">
          {isBn
            ? "রেস্তোরাঁ, ক্লাউড কিচেন বা গ্রোসারি স্টোর সাইন আপ করুন এবং দ্রুত ডেলিভারির মাধ্যমে আপনার সেলস বাড়ান।"
            : "Reach thousands of hungry customers and grow your restaurant with real-time orders."}
        </p>
      </div>

      <!-- Form Inputs -->
      <form onsubmit={handleRegister} class="space-y-4" novalidate>
        <AuthAlert {feedback} variant="dark" onDismiss={() => (feedback = null)} />

        {#if auth.isLoggedIn}
          <div class="p-4 rounded-2xl bg-amber-500/10 border border-amber-500/25 flex items-start justify-between gap-3 text-xs">
            <div class="space-y-1">
              <div class="font-bold text-amber-300 flex items-center gap-1.5">
                <CheckCircle2 class="w-4 h-4 text-emerald-400" />
                <span>{isBn ? `আপনি ${auth.user?.full_name || 'ইউজার'} (${auth.user?.phone || ''}) হিসেবে লগইন আছেন` : `Logged in as ${auth.user?.full_name || 'User'}`}</span>
              </div>
              <p class="text-slate-300 text-[11px] leading-relaxed">
                {isBn
                  ? 'আপনার বর্তমান অ্যাকাউন্ট দিয়ে সরাসরি মার্চেন্ট অনবোর্ডিং শুরু করতে পারেন, অথবা নিচে শপের তথ্য পূরণ করে জমা দিন।'
                  : 'You can proceed directly to onboarding, or fill in your store details below.'}
              </p>
            </div>
            <a
              href="/merchant/onboarding"
              class="px-3 py-1.5 rounded-xl bg-amber-500 hover:bg-amber-600 text-white font-bold text-xs shrink-0 transition shadow-sm"
            >
              {isBn ? 'সরাসরি আবেদন' : 'Go to Onboarding'}
            </a>
          </div>
        {/if}

        <!-- Store / Business Name -->
        <div class="space-y-1.5">
          <label for="reg-bizname" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{isBn ? "রেস্তোরাঁ বা দোকানের নাম" : "Store or Restaurant Name"}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <Store class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="reg-bizname"
              bind:value={businessName}
              oninput={clearErrors}
              type="text"
              placeholder={isBn ? "যেমন: কাচ্চি ভাই বা গ্রিন গ্রোসারি" : "e.g. Sultan's Dine or Green Grocery"}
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
            <span>{isBn ? "ব্যবসার ধরন নির্বাচন করুন" : "Business Category"}</span>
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

        <!-- Owner Name -->
        <div class="space-y-1.5">
          <label for="reg-owner" class="text-xs font-bold text-slate-300 flex items-center justify-between">
            <span>{isBn ? "মালিক বা ম্যানেজারের নাম" : "Owner / Manager Full Name"}</span>
            <span class="text-rose-400 text-xs">*</span>
          </label>
          <div class="relative">
            <User class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              id="reg-owner"
              bind:value={ownerName}
              oninput={clearErrors}
              type="text"
              placeholder={isBn ? "আপনার পুরো নাম লিখুন" : "e.g. Md. Anwarul Karim"}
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
            <label for="reg-merchant-phone" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{isBn ? "যোগাযোগের ফোন নম্বর" : "Contact Phone"}</span>
              <span class="text-rose-400 text-xs">*</span>
            </label>
            <div class="relative">
              <Phone class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="reg-merchant-phone"
                bind:value={phone}
                oninput={clearErrors}
                type="tel"
                placeholder="01XXXXXXXXX"
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.phone ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
            {#if errors.phone}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.phone}</p>
            {/if}
          </div>

          <!-- Email (Optional) -->
          <div class="space-y-1.5">
            <label for="reg-merchant-email" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{isBn ? "ব্যবসায়িক ইমেইল" : "Business Email"}</span>
              <span class="text-[10px] text-slate-400">{isBn ? "ঐচ্ছিক" : "Optional"}</span>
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

        <!-- City & Store Address Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <!-- City -->
          <div class="space-y-1.5 sm:col-span-1">
            <label for="reg-merchant-city" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{isBn ? "শহর" : "City"}</span>
              <span class="text-rose-400 text-xs">*</span>
            </label>
            <div class="relative">
              <MapPin class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <select
                id="reg-merchant-city"
                bind:value={city}
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-[#171024] border border-white/10 text-white text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all appearance-none cursor-pointer"
              >
                {#each CITIES as c}
                  <option value={c.id} class="bg-[#171024] text-white">
                    {isBn ? c.nameBn : c.nameEn}
                  </option>
                {/each}
              </select>
            </div>
          </div>

          <!-- Full Address -->
          <div class="space-y-1.5 sm:col-span-2">
            <label for="reg-merchant-address" class="text-xs font-bold text-slate-300 flex items-center justify-between">
              <span>{isBn ? "দোকান বা কিচেনের সম্পূর্ণ ঠিকানা" : "Full Store Address"}</span>
              <span class="text-rose-400 text-xs">*</span>
            </label>
            <div class="relative">
              <Building2 class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
              <input
                id="reg-merchant-address"
                bind:value={address}
                oninput={clearErrors}
                type="text"
                placeholder={isBn ? "হাউস #, রোড #, এলাকা (যেমন: বনানী, ঢাকা)" : "Shop #, Road #, Area"}
                class="w-full pl-10 pr-4 py-2.5 rounded-2xl bg-white/[0.05] border {errors.address ? 'border-rose-500' : 'border-white/10'} text-white placeholder-slate-500 text-sm focus:outline-none focus:border-orange-500 focus:ring-2 focus:ring-orange-500/20 transition-all"
              />
            </div>
            {#if errors.address}
              <p class="text-[11px] text-rose-400 font-medium pl-1">{errors.address}</p>
            {/if}
          </div>
        </div>

        {#if !auth.isLoggedIn}
          <!-- Passwords Grid -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <!-- Password -->
            <div class="space-y-1.5">
              <label for="reg-merchant-pass" class="text-xs font-bold text-slate-300 flex items-center justify-between">
                <span>{isBn ? "লগইন পাসওয়ার্ড" : "Password"}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-merchant-pass"
                  bind:value={password}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={isBn ? "কমপক্ষে ৬ অক্ষর" : "Min 6 characters"}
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
                <span>{isBn ? "পাসওয়ার্ড নিশ্চিত করুন" : "Confirm Password"}</span>
                <span class="text-rose-400 text-xs">*</span>
              </label>
              <div class="relative">
                <Lock class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
                <input
                  id="reg-merchant-conf"
                  bind:value={confirmPassword}
                  oninput={clearErrors}
                  type={showPassword ? "text" : "password"}
                  placeholder={isBn ? "একই পাসওয়ার্ড দিন" : "Re-enter password"}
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
            <span>{isBn ? "আপনার বর্তমান লগইন অ্যাকাউন্টের ক্রেডেনশিয়াল ব্যবহৃত হবে।" : "Your current logged in account credentials will be used."}</span>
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
              {isBn
                ? "আমি KAZI মার্চেন্ট চুক্তি, কমিশন হার, খাদ্যমান নীতিমালা এবং অটো পেআউট পলিসি মেনে চলতে সম্মত।"
                : "I agree to the KAZI Merchant Agreement, commission terms, food safety guidelines, and payout terms."}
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
            <span>{isBn ? "মার্চেন্ট একাউন্ট তৈরি হচ্ছে..." : "Creating Merchant Account..."}</span>
          {:else}
            <span>{isBn ? "অ্যাকাউন্ট তৈরি করুন ও শপ সেটআপ করুন" : "Register Store & Proceed"}</span>
            <ArrowRight class="w-4 h-4" />
          {/if}
        </Button>

        <!-- Login Switcher -->
        <div class="text-center pt-2">
          <span class="text-xs text-slate-400">
            {isBn ? "ইতিমধ্যে মার্চেন্ট অ্যাকাউন্ট আছে?" : "Already have a merchant account?"}
          </span>
          <a
            href="/merchant/login"
            class="text-xs text-amber-400 hover:text-amber-300 font-bold hover:underline ml-1.5 transition-colors"
          >
            {isBn ? "লগইন করুন" : "Sign in here"}
          </a>
        </div>
      </form>

      <!-- Perks Strip -->
      <div class="mt-6 pt-5 border-t border-white/[0.08] grid grid-cols-3 gap-2 text-center text-[10px] text-slate-400">
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Clock class="w-3.5 h-3.5 text-amber-400 mx-auto mb-1" />
          <span>{isBn ? "রিয়েল-টাইম কিচেন KDS" : "Real-time kitchen KDS"}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <DollarSign class="w-3.5 h-3.5 text-emerald-400 mx-auto mb-1" />
          <span>{isBn ? "দৈনিক অটো পেআউট" : "Daily auto payouts"}</span>
        </div>
        <div class="p-2 rounded-xl bg-white/[0.02] border border-white/[0.04]">
          <Shield class="w-3.5 h-3.5 text-rose-400 mx-auto mb-1" />
          <span>{isBn ? "মার্চেন্ট ডেডিকেটেড সাপোর্ট" : "24/7 dedicated support"}</span>
        </div>
      </div>
    </div>

    <!-- Portal Switchers -->
    <div class="mt-6 p-4 rounded-2xl bg-white/[0.02] border border-white/[0.06] text-center space-y-2">
      <p class="text-xs text-slate-400 font-semibold">{isBn ? "অন্যান্য পোর্টাল?" : "Other Portals"}</p>
      <div class="flex items-center justify-center gap-2 flex-wrap">
        <a
          href="/auth/login"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <User class="w-3.5 h-3.5 text-cyan-400" />
          <span>{isBn ? "কাস্টমার লগইন" : "Customer Login"}</span>
        </a>
        <a
          href="/rider/register"
          class="px-3 py-1.5 rounded-xl bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 font-medium transition-all flex items-center gap-1.5"
        >
          <Bike class="w-3.5 h-3.5 text-emerald-400" />
          <span>{isBn ? "রাইডার রেজিস্ট্রেশন" : "Rider Sign Up"}</span>
        </a>
      </div>
    </div>
  </main>

  <!-- Footer -->
  <footer class="relative z-10 py-4 text-center text-xs text-slate-500">
    <p>© 2026 KAZI SuperApp Merchant Network. {isBn ? "সর্বস্বত্ব সংরক্ষিত।" : "All rights reserved."}</p>
  </footer>
</div>
