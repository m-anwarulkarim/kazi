<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation, type PlaceSuggestion } from "$lib/stores/location.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import {
    Store,
    User,
    Mail,
    MapPin,
    CheckCircle2,
    Loader2,
    ArrowRight,
    UtensilsCrossed,
    ShoppingBasket,
    Zap,
    Pill,
    ChefHat,
    ChevronDown,
    Plus
  } from "lucide-svelte";

  type Step = "form" | "phone" | "email";
  type VerticalId = "restaurant" | "grocery" | "grocery_mart" | "pharmacy" | "cloud_kitchen";

  const VERTICALS: Array<{ id: VerticalId; label: string; icon: typeof Store }> = [
    { id: "restaurant", label: "Food / Restaurant", icon: UtensilsCrossed },
    { id: "grocery", label: "Grocery", icon: ShoppingBasket },
    { id: "grocery_mart", label: "Turbo Mart", icon: Zap },
    { id: "pharmacy", label: "Pharmacy", icon: Pill },
    { id: "cloud_kitchen", label: "Cloud Kitchen", icon: ChefHat }
  ];

  const COUNTRY_META: Record<string, { dial: string; flag: string; placeholder: string; minDigits: number; maxDigits: number }> = {
    BD: { dial: "+880", flag: "🇧🇩", placeholder: "01712345678", minDigits: 10, maxDigits: 11 },
    GB: { dial: "+44", flag: "🇬🇧", placeholder: "07123456789", minDigits: 10, maxDigits: 11 },
    US: { dial: "+1", flag: "🇺🇸", placeholder: "2025550123", minDigits: 10, maxDigits: 10 }
  };

  let step = $state<Step>("form");
  let businessType = $state<VerticalId>("restaurant");
  let businessName = $state("");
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

  // Verification steps
  let sessionId = $state("");
  let phoneCode = $state("");
  let emailCode = $state("");
  let emailSentReal = $state(false);
  let resendCountdown = $state(0);
  let resendTimer: ReturnType<typeof setInterval> | undefined;
  let showChangeEmail = $state(false);
  let alternateEmail = $state("");
  let submitting = $state(false);
  let errorMsg = $state("");

  let activeCountry = $derived(COUNTRY_META[selectedCountry] ?? COUNTRY_META.BD);
  let isBn = $derived(i18n.isBangla);

  onMount(() => {
    // Auto-select country from detected market
    if (country.code && COUNTRY_META[country.code]) {
      selectedCountry = country.code;
    }
    void country.init().then(() => {
      if (country.code && COUNTRY_META[country.code]) {
        selectedCountry = country.code;
      }
    });
    return () => {
      clearTimeout(addrTimer);
      clearInterval(resendTimer);
      addrAbort?.abort();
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
    if (cc === "US") {
      if (/^\d{10}$/.test(digits)) return `+1${digits}`;
      if (/^1\d{10}$/.test(digits)) return `+${digits}`;
      return null;
    }
    return digits.length >= 8 ? `+${digits}` : null;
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
    if (s.countryCode && COUNTRY_META[s.countryCode]) {
      selectedCountry = s.countryCode;
    }
    showSuggestions = false;
    suggestions = [];
  }

  function startResendCooldown(seconds = 40) {
    clearInterval(resendTimer);
    resendCountdown = seconds;
    resendTimer = setInterval(() => {
      if (resendCountdown <= 1) {
        resendCountdown = 0;
        clearInterval(resendTimer);
      } else {
        resendCountdown -= 1;
      }
    }, 1000);
  }

  async function handleFormSubmit(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";

    if (!businessName.trim() || businessName.trim().length < 2) {
      errorMsg = "Please enter your business name.";
      return;
    }
    if (!fullName.trim() || fullName.trim().length < 2) {
      errorMsg = "Please enter your full name.";
      return;
    }
    const normPhone = normalizePhone(phone, selectedCountry);
    if (!normPhone) {
      errorMsg = `Please enter a valid ${selectedCountry} mobile number (e.g. ${activeCountry.placeholder}).`;
      return;
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      errorMsg = "Please enter a valid email address.";
      return;
    }
    if (!pickupAddress.trim() || pickupAddress.trim().length < 4) {
      errorMsg = "Please enter your exact store / pickup address.";
      return;
    }
    if (password.length < 6) {
      errorMsg = "Password must be at least 6 characters.";
      return;
    }
    if (password !== confirmPassword) {
      errorMsg = "Passwords do not match.";
      return;
    }

    submitting = true;
    try {
      const res = await api.post<{ session_id: string; phone: string }>("/restaurants/signup/send-phone-code", {
        business_type: businessType,
        business_name: businessName.trim(),
        full_name: fullName.trim(),
        phone: normPhone,
        country_code: selectedCountry,
        email: email.trim(),
        pickup_address: pickupAddress.trim(),
        latitude: pinnedLat,
        longitude: pinnedLng,
        password,
        channel
      });
      if (res.success && res.data?.session_id) {
        sessionId = res.data.session_id;
        phoneCode = "";
        step = "phone";
        toast.success("Verification code sent to your phone (use 123456)");
      } else {
        errorMsg = res.error || res.message || "Could not start signup. Please check your details.";
      }
    } catch {
      errorMsg = "Network error. Please try again.";
    } finally {
      submitting = false;
    }
  }

  async function handleVerifyPhone(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";
    if (!phoneCode.trim()) {
      errorMsg = "Please enter the 6-digit verification code.";
      return;
    }
    submitting = true;
    try {
      const res = await api.post<{ phone_verified: boolean; email_sent: boolean }>("/restaurants/signup/verify-phone", {
        session_id: sessionId,
        code: phoneCode.trim()
      });
      if (res.success) {
        emailSentReal = Boolean(res.data?.email_sent);
        emailCode = "";
        step = "email";
        startResendCooldown(40);
        toast.success(emailSentReal ? `Verification code sent to ${email}` : "Phone confirmed! Enter email code (or 123456)");
      } else {
        errorMsg = res.error || "Invalid verification code.";
      }
    } catch {
      errorMsg = "Verification failed. Please try again.";
    } finally {
      submitting = false;
    }
  }

  async function handleResendEmail(newEmail?: string) {
    if (resendCountdown > 0 && !newEmail) return;
    errorMsg = "";
    submitting = true;
    try {
      const res = await api.post<{ email_sent: boolean; email: string }>("/restaurants/signup/resend-email", {
        session_id: sessionId,
        email: newEmail?.trim() || undefined
      });
      if (res.success) {
        if (res.data?.email) email = res.data.email;
        emailSentReal = Boolean(res.data?.email_sent);
        showChangeEmail = false;
        alternateEmail = "";
        startResendCooldown(40);
        toast.success(`Code sent to ${email}`);
      } else {
        errorMsg = res.error || "Could not send code.";
      }
    } catch {
      errorMsg = "Failed to resend email code.";
    } finally {
      submitting = false;
    }
  }

  async function handleCompleteSignup(e: SubmitEvent) {
    e.preventDefault();
    errorMsg = "";
    if (!emailCode.trim()) {
      errorMsg = "Please enter the 6-digit email code.";
      return;
    }
    submitting = true;
    try {
      const res = await api.post<{
        access_token: string;
        refresh_token?: string;
        user: any;
      }>("/restaurants/signup/complete", {
        session_id: sessionId,
        code: emailCode.trim()
      });
      if (res.success && res.data?.access_token) {
        auth.setSession({
          access_token: res.data.access_token,
          refresh_token: res.data.refresh_token,
          user: res.data.user
        });
        toast.success("Welcome! Your merchant panel is ready.");
        await goto("/merchant/dashboard");
      } else {
        errorMsg = res.error || "Could not verify email code.";
      }
    } catch {
      errorMsg = "Signup completion failed. Please try again.";
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>Become a Merchant | KAZI</title>
</svelte:head>

<div class="min-h-[calc(100vh-4rem)] bg-white dark:bg-[#0B0F0E] text-slate-900 dark:text-white flex flex-col font-sans transition-colors">
  <!-- Main 2-Column Content -->
  <main class="flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
      <!-- Left Column: Form / Step 1 / Step 2 -->
      <div class="lg:col-span-7 space-y-6">
        {#if step === "form"}
          <div class="space-y-2">
            <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white">
              {isBn ? "মার্চেন্ট হিসেবে যুক্ত হোন" : "Become a merchant"}
            </h1>
            <p class="text-sm text-slate-600 dark:text-slate-400">
              {isBn ? "একটি দোকান বা বড় ব্র্যান্ড — সাইন-আপ করতে মাত্র দুই মিনিট লাগবে।" : "One shop or a national brand: sign-up takes two minutes."}
            </p>
          </div>

          <form onsubmit={handleFormSubmit} autocomplete="off" class="space-y-5">
            <!-- Business Type Selector -->
            <div class="space-y-2">
              <span class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                {isBn ? "আপনার ব্যবসার ধরন কোনটি?" : "What type of business are you?"}
              </span>
              <div class="flex flex-wrap gap-2">
                {#each VERTICALS as v (v.id)}
                  {@const Icon = v.icon}
                  {@const active = businessType === v.id}
                  <button
                    type="button"
                    onclick={() => (businessType = v.id)}
                    class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-bold border transition-all cursor-pointer {active
                      ? 'bg-[#00EB79]/15 border-[#00c965] dark:border-[#00EB79] text-emerald-700 dark:text-[#00EB79]'
                      : 'bg-slate-50 dark:bg-[#121816] border-slate-200 dark:border-white/10 text-slate-700 dark:text-slate-300 hover:border-slate-300 dark:hover:border-white/25'}"
                  >
                    <Icon class="w-3.5 h-3.5" />
                    <span>{v.label}</span>
                  </button>
                {/each}
              </div>
            </div>

            <!-- Business Name & Your Name -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="ms-business-name" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "দোকান বা ব্যবসার নাম" : "Business name"}
                </label>
                <div class="relative">
                  <Store class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    id="ms-business-name"
                    type="text"
                    required
                    bind:value={businessName}
                    placeholder="e.g. Green Valley Store"
                    class="w-full h-11 pl-10 pr-3.5 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500"
                  />
                </div>
              </div>

              <div class="space-y-1.5">
                <label for="ms-your-name" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "আপনার নাম" : "Your name"}
                </label>
                <div class="relative">
                  <User class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    id="ms-your-name"
                    type="text"
                    required
                    bind:value={fullName}
                    placeholder="Full name"
                    class="w-full h-11 pl-10 pr-3.5 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500"
                  />
                </div>
              </div>
            </div>

            <!-- Mobile Number + Email Address -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-2">
                <label for="ms-phone" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "মোবাইল নম্বর" : "Mobile number"}
                </label>
                <div class="flex rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus-within:border-[#00c965] dark:focus-within:border-[#00EB79] overflow-hidden">
                  <div class="relative flex items-center border-r border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/[0.03]">
                    <select
                      aria-label="Country code"
                      bind:value={selectedCountry}
                      class="appearance-none bg-transparent pl-3 pr-7 h-11 text-xs font-bold text-slate-700 dark:text-slate-200 focus:outline-none cursor-pointer"
                    >
                      <option value="BD" class="bg-white dark:bg-[#121816]">🇧🇩 +880</option>
                      <option value="GB" class="bg-white dark:bg-[#121816]">🇬🇧 +44</option>
                      <option value="US" class="bg-white dark:bg-[#121816]">🇺🇸 +1</option>
                    </select>
                    <ChevronDown class="w-3 h-3 text-slate-400 absolute right-2 pointer-events-none" />
                  </div>
                  <input
                    id="ms-phone"
                    type="tel"
                    required
                    bind:value={phone}
                    placeholder={activeCountry.placeholder}
                    class="flex-1 h-11 px-3 bg-transparent text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none"
                  />
                </div>
                <div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400">
                  <span>{isBn ? "কোড পাঠান:" : "Send the code by"}</span>
                  <div class="inline-flex rounded-full bg-slate-100 dark:bg-[#121816] border border-slate-200 dark:border-white/10 p-0.5">
                    <button
                      type="button"
                      onclick={() => (channel = "sms")}
                      class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'sms'
                        ? 'bg-slate-900 text-white dark:bg-white dark:text-[#04110D]'
                        : 'text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white'}"
                    >
                      SMS
                    </button>
                    <button
                      type="button"
                      onclick={() => (channel = "whatsapp")}
                      class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'whatsapp'
                        ? 'bg-slate-900 text-white dark:bg-white dark:text-[#04110D]'
                        : 'text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white'}"
                    >
                      WhatsApp
                    </button>
                  </div>
                </div>
              </div>

              <div class="space-y-1.5">
                <label for="ms-email" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "ইমেইল অ্যাড্রেস" : "Email address"}
                </label>
                <div class="relative">
                  <Mail class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <input
                    id="ms-email"
                    type="email"
                    required
                    bind:value={email}
                    placeholder="you@business.com"
                    class="w-full h-11 pl-10 pr-3.5 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500"
                  />
                </div>
                <p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">
                  {isBn ? "কনফার্ম করার জন্য ইমেইলে কোড পাঠানো হবে।" : "We will email a code to confirm it. You can sign in with it or your mobile."}
                </p>
              </div>
            </div>

            <!-- Store / Pickup Address with Expanded Point-by-Point Suggestions -->
            <div class="space-y-1.5 relative">
              <div class="flex items-center justify-between gap-2">
                <label for="ms-pickup-address" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "স্টোর / পিকআপ ঠিকানা" : "Store / Pickup address"}
                </label>
                {#if pinnedLat !== null && pinnedLng !== null}
                  <span class="text-[11px] font-semibold text-emerald-600 dark:text-[#00EB79]">
                    Exact location pinned ({pinnedLat.toFixed(4)}, {pinnedLng.toFixed(4)})
                  </span>
                {/if}
              </div>
              <div class="relative">
                <textarea
                  id="ms-pickup-address"
                  name="kazi_store_pickup_search"
                  rows="3"
                  required
                  autocomplete="new-password"
                  value={pickupAddress}
                  oninput={(e) => handleAddressInput((e.currentTarget as HTMLTextAreaElement).value)}
                  onblur={() => setTimeout(() => (showSuggestions = false), 180)}
                  placeholder="House, road, village, thana, district (e.g. College Road, Debiganj, Panchagarh)..."
                  class="w-full px-3.5 py-2.5 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 resize-none"
                ></textarea>
                {#if searchingAddress}
                  <span class="absolute right-3 top-2.5 text-[11px] text-slate-400">Searching places...</span>
                {/if}
              </div>

              {#if showSuggestions && suggestions.length > 0}
                <div class="absolute left-0 right-0 top-full mt-1 z-30 rounded-xl border border-slate-200 dark:border-white/15 bg-white dark:bg-[#121816] shadow-2xl max-h-60 overflow-y-auto divide-y divide-slate-100 dark:divide-white/10">
                  {#each suggestions as sug}
                    <button
                      type="button"
                      onmousedown={() => selectSuggestion(sug)}
                      class="w-full text-left px-3.5 py-2.5 hover:bg-slate-50 dark:hover:bg-white/[0.06] flex items-start gap-2.5 cursor-pointer transition-colors"
                    >
                      <MapPin class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0 mt-0.5" />
                      <div class="min-w-0">
                        <div class="text-xs font-bold text-slate-900 dark:text-white truncate">{sug.title}</div>
                        {#if sug.subtitle}
                          <div class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{sug.subtitle}</div>
                        {/if}
                      </div>
                    </button>
                  {/each}
                </div>
              {/if}
            </div>

            <!-- Password & Confirm Password -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div class="space-y-1.5">
                <label for="ms-password" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "পাসওয়ার্ড" : "Password"}
                </label>
                <div class="relative">
                  <input
                    id="ms-password"
                    type={showPassword ? "text" : "password"}
                    required
                    minlength="6"
                    bind:value={password}
                    autocomplete="new-password"
                    class="w-full h-11 pl-3.5 pr-14 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white"
                  />
                  <button
                    type="button"
                    onclick={() => (showPassword = !showPassword)}
                    class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white cursor-pointer"
                  >
                    {showPassword ? "Hide" : "Show"}
                  </button>
                </div>
              </div>

              <div class="space-y-1.5">
                <label for="ms-confirm-password" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">
                  {isBn ? "পাসওয়ার্ড নিশ্চিত করুন" : "Confirm password"}
                </label>
                <div class="relative">
                  <input
                    id="ms-confirm-password"
                    type={showConfirmPassword ? "text" : "password"}
                    required
                    minlength="6"
                    bind:value={confirmPassword}
                    autocomplete="new-password"
                    class="w-full h-11 pl-3.5 pr-14 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-sm text-slate-900 dark:text-white"
                  />
                  <button
                    type="button"
                    onclick={() => (showConfirmPassword = !showConfirmPassword)}
                    class="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-semibold text-slate-500 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white cursor-pointer"
                  >
                    {showConfirmPassword ? "Hide" : "Show"}
                  </button>
                </div>
              </div>
            </div>

            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              At least 6 characters. By creating an account you agree to the KAZI Merchant terms and conditions.
            </p>

            {#if errorMsg}
              <div class="p-3 rounded-lg bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 text-xs font-medium text-rose-700 dark:text-rose-300">
                {errorMsg}
              </div>
            {/if}

            <button
              type="submit"
              disabled={submitting}
              class="w-full h-12 rounded-lg bg-[#00EB79] hover:bg-[#00d46d] disabled:opacity-60 text-[#04110D] font-bold text-sm flex items-center justify-center gap-2 transition-colors cursor-pointer"
            >
              {#if submitting}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>Sending code...</span>
              {:else}
                <span>{isBn ? "পরবর্তী ধাপ" : "Continue"}</span>
              {/if}
            </button>

            <div class="pt-2 border-t border-slate-200 dark:border-white/10 text-xs text-slate-500 dark:text-slate-400">
              {isBn ? "আগেই মার্চেন্ট অ্যাকাউন্ট আছে?" : "Already a merchant?"}
              <a href="/merchant/login" class="text-emerald-600 dark:text-[#00EB79] font-semibold hover:underline ml-1 inline-flex items-center gap-1">
                {isBn ? "সাইন ইন করুন" : "Sign in"} <ArrowRight class="w-3 h-3" />
              </a>
            </div>
          </form>

        {:else if step === "phone"}
          <!-- Step 1 of 2: Confirm your phone -->
          <div class="space-y-6">
            <div class="grid grid-cols-2 gap-2">
              <div class="h-1 rounded-full bg-[#00EB79]"></div>
              <div class="h-1 rounded-full bg-slate-200 dark:bg-white/15"></div>
            </div>

            <div class="space-y-1.5">
              <p class="text-xs font-semibold text-slate-500 dark:text-slate-400">Step 1 of 2</p>
              <h1 class="text-3xl font-black text-slate-900 dark:text-white">Confirm your phone</h1>
              <p class="text-sm text-slate-600 dark:text-slate-400">
                We sent a 6-digit code by {channel === "whatsapp" ? "WhatsApp" : "SMS"}. Default test code: <span class="font-mono font-bold text-emerald-600 dark:text-[#00EB79]">123456</span>.
              </p>
            </div>

            <form onsubmit={handleVerifyPhone} class="space-y-4">
              <div class="space-y-1.5">
                <label for="ms-phone-code" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">Verification code</label>
                <input
                  id="ms-phone-code"
                  type="text"
                  inputmode="numeric"
                  maxlength="6"
                  required
                  bind:value={phoneCode}
                  placeholder="123456"
                  class="w-full h-12 px-4 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-base font-mono tracking-[0.35em] text-slate-900 dark:text-white"
                />
              </div>

              {#if errorMsg}
                <div class="p-3 rounded-lg bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 text-xs font-medium text-rose-700 dark:text-rose-300">
                  {errorMsg}
                </div>
              {/if}

              <button
                type="submit"
                disabled={submitting}
                class="w-full h-12 rounded-lg bg-[#00EB79] hover:bg-[#00d46d] disabled:opacity-60 text-[#04110D] font-bold text-sm flex items-center justify-center gap-2 transition-colors cursor-pointer"
              >
                {#if submitting}
                  <Loader2 class="w-4 h-4 animate-spin" />
                {/if}
                <span>Verify and continue</span>
              </button>
            </form>

            <div class="text-xs text-slate-500 dark:text-slate-400">
              Entered the wrong number?
              <button
                type="button"
                onclick={() => {
                  errorMsg = "";
                  step = "form";
                }}
                class="text-emerald-600 dark:text-[#00EB79] font-semibold hover:underline ml-1 cursor-pointer"
              >
                Go back
              </button>
            </div>
          </div>

        {:else}
          <!-- Step 2 of 2: Confirm your email -->
          <div class="space-y-6">
            <div class="grid grid-cols-2 gap-2">
              <div class="h-1 rounded-full bg-[#00EB79]"></div>
              <div class="h-1 rounded-full bg-[#00EB79]"></div>
            </div>

            <div class="space-y-1.5">
              <p class="text-xs font-semibold text-slate-500 dark:text-slate-400">Step 2 of 2 · Your phone is confirmed.</p>
              <h1 class="text-3xl font-black text-slate-900 dark:text-white">Confirm your email</h1>
              <p class="text-sm text-slate-600 dark:text-slate-400">
                We sent a 6-digit code to <span class="text-slate-900 dark:text-white font-medium">{email}</span>.
                {#if !emailSentReal}
                  <span class="text-emerald-600 dark:text-[#00EB79] font-mono font-semibold"> (Use 123456)</span>
                {/if}
              </p>
            </div>

            <form onsubmit={handleCompleteSignup} class="space-y-3">
              <div class="space-y-1.5">
                <label for="ms-email-code" class="block text-xs font-semibold text-slate-700 dark:text-slate-300">Verification code</label>
                <input
                  id="ms-email-code"
                  type="text"
                  inputmode="numeric"
                  maxlength="6"
                  required
                  bind:value={emailCode}
                  placeholder="123456"
                  class="w-full h-12 px-4 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none text-base font-mono tracking-[0.35em] text-slate-900 dark:text-white"
                />
              </div>

              {#if errorMsg}
                <div class="p-3 rounded-lg bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 text-xs font-medium text-rose-700 dark:text-rose-300">
                  {errorMsg}
                </div>
              {/if}

              <button
                type="submit"
                disabled={submitting}
                class="w-full h-12 rounded-lg bg-[#00EB79] hover:bg-[#00d46d] disabled:opacity-60 text-[#04110D] font-bold text-sm flex items-center justify-center gap-2 transition-colors cursor-pointer"
              >
                {#if submitting}
                  <Loader2 class="w-4 h-4 animate-spin" />
                {/if}
                <span>Verify and create account</span>
              </button>

              <button
                type="button"
                disabled={resendCountdown > 0 || submitting}
                onclick={() => handleResendEmail()}
                class="w-full h-11 rounded-lg bg-slate-100 dark:bg-[#121816] border border-slate-200 dark:border-white/10 text-xs font-semibold text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white disabled:opacity-50 cursor-pointer transition-colors"
              >
                {resendCountdown > 0 ? `Send a new code in ${resendCountdown} s` : "Send a new code"}
              </button>
            </form>

            <div class="border-t border-slate-200 dark:border-white/10 pt-4 space-y-3">
              <button
                type="button"
                onclick={() => (showChangeEmail = !showChangeEmail)}
                class="w-full flex items-center justify-between text-xs font-semibold text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white cursor-pointer"
              >
                <span>Wrong email address? Use a different email</span>
                <Plus class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] transition-transform {showChangeEmail ? 'rotate-45' : ''}" />
              </button>

              {#if showChangeEmail}
                <div class="flex gap-2">
                  <input
                    type="email"
                    bind:value={alternateEmail}
                    placeholder="new@business.com"
                    class="flex-1 h-10 px-3 rounded-lg bg-white dark:bg-[#121816] border border-slate-300 dark:border-white/15 text-xs text-slate-900 dark:text-white focus:border-[#00c965] dark:focus:border-[#00EB79] focus:outline-none"
                  />
                  <button
                    type="button"
                    disabled={submitting || !alternateEmail.trim()}
                    onclick={() => handleResendEmail(alternateEmail)}
                    class="px-4 h-10 rounded-lg bg-[#00EB79] text-[#04110D] font-bold text-xs cursor-pointer"
                  >
                    Update & Send
                  </button>
                </div>
              {/if}

              <div class="text-xs text-slate-500 dark:text-slate-400">
                Start over?
                <button
                  type="button"
                  onclick={() => {
                    errorMsg = "";
                    step = "form";
                  }}
                  class="text-emerald-600 dark:text-[#00EB79] font-semibold hover:underline ml-1 cursor-pointer"
                >
                  Go back
                </button>
              </div>
            </div>
          </div>
        {/if}
      </div>

      <!-- Right Column: "What happens next" + Bespoke Illustration -->
      <div class="lg:col-span-5">
        <div class="rounded-2xl bg-[#0D1311] text-white border border-slate-200/20 dark:border-white/10 p-6 space-y-6 shadow-xl">
          <h2 class="text-lg font-bold text-white">What happens next</h2>

          <div class="space-y-4">
            <div class="flex items-start gap-3 pb-4 border-b border-white/10">
              <span class="w-6 h-6 rounded-full bg-[#00EB79] text-[#04110D] text-xs font-black flex items-center justify-center shrink-0 mt-0.5">
                {#if step !== "form"}<CheckCircle2 class="w-4 h-4" />{:else}1{/if}
              </span>
              <div>
                <p class="text-sm font-bold text-white">Confirm your phone</p>
                <p class="text-xs text-slate-400 mt-0.5">Enter the 6-digit code we text you.</p>
              </div>
            </div>

            <div class="flex items-start gap-3 pb-4 border-b border-white/10">
              <span class="w-6 h-6 rounded-full {step === 'email' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-[#00EB79]/20 text-[#00EB79]'} text-xs font-black flex items-center justify-center shrink-0 mt-0.5">
                2
              </span>
              <div>
                <p class="text-sm font-bold text-white">Confirm your email</p>
                <p class="text-xs text-slate-400 mt-0.5">Enter the code we email you, and your account is ready.</p>
              </div>
            </div>

            <div class="flex items-start gap-3">
              <span class="w-6 h-6 rounded-full bg-[#00EB79]/20 text-[#00EB79] text-xs font-black flex items-center justify-center shrink-0 mt-0.5">
                3
              </span>
              <div>
                <p class="text-sm font-bold text-white">Open your merchant panel</p>
                <p class="text-xs text-slate-400 mt-0.5">Manage products, orders, and complete KYB verification anytime.</p>
              </div>
            </div>
          </div>

          <div class="rounded-2xl overflow-hidden bg-[#ECFDF5] p-3">
            <img
              src="/images/merchant-signup-hero.jpg"
              alt="KAZI Merchant Onboarding"
              class="w-full h-auto rounded-xl object-cover"
            />
          </div>
        </div>
      </div>
    </div>
  </main>
</div>
