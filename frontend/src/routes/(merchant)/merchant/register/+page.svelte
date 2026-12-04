<script lang="ts">
  import { onMount } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { country } from "$lib/stores/country.svelte";
  import { userLocation, type PlaceSuggestion } from "$lib/stores/location.svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { WORLD_COUNTRY_DIALS } from "$lib/data/country-dial-codes";
  import { getAllBusinessTypes } from "$lib/config/business-types";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Label } from "$lib/components/ui/label/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import * as Popover from "$lib/components/ui/popover/index.js";
  import * as Select from "$lib/components/ui/select/index.js";
  import { toast } from "svelte-sonner";
  import SignupVisualPanel from "./_components/SignupVisualPanel.svelte";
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
    Search,
    Check
  } from "lucide-svelte";

  const VERTICALS = getAllBusinessTypes();

  // Unified smart focus ring across every Input, Textarea & Select.Trigger
  const smartFocus =
    "focus-visible:border-[#00EB79] focus-visible:ring-2 focus-visible:ring-[#00EB79]/25 dark:focus-visible:border-[#00EB79] dark:focus-visible:ring-[#00EB79]/25 transition-all";

  let businessType = $state("restaurant");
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

  // Live duplicate-check (phone / email) — validated on this page, before the user
  // ever submits, instead of only surfacing as a 409 after a full round trip.
  type Availability = "idle" | "checking" | "available" | "taken";
  let phoneAvailability = $state<Availability>("idle");
  let emailAvailability = $state<Availability>("idle");
  let availabilityTimer: ReturnType<typeof setTimeout> | undefined;
  let availabilityAbort: AbortController | undefined;

  let submitting = $state(false);
  let errorMsg = $state("");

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
  let activeVertical = $derived(VERTICALS.find((v) => v.id === businessType) ?? VERTICALS[0]);
  let phoneValid = $derived(Boolean(phone.trim() && normalizePhone(phone, selectedCountry)));
  let emailValid = $derived(/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim()));
  let isBn = $derived(i18n.isBangla);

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
    if (!normPhone && !hasEmail) {
      phoneAvailability = "idle";
      emailAvailability = "idle";
      return;
    }
    if (normPhone) phoneAvailability = "checking";
    if (hasEmail) emailAvailability = "checking";

    availabilityAbort?.abort();
    availabilityAbort = new AbortController();
    try {
      const params = new URLSearchParams();
      if (normPhone) params.set("phone", normPhone);
      if (hasEmail) params.set("email", email.trim());
      const res = await api.get<{ phone_taken: boolean; email_taken: boolean }>(
        `/restaurants/signup/check-availability?${params.toString()}`
      );
      if (res.success && res.data) {
        if (normPhone) phoneAvailability = res.data.phone_taken ? "taken" : "available";
        if (hasEmail) emailAvailability = res.data.email_taken ? "taken" : "available";
      }
    } catch {
      // Silent: the final submit still performs an authoritative server-side check.
      if (normPhone) phoneAvailability = "idle";
      if (hasEmail) emailAvailability = "idle";
    }
  }

  onMount(() => {
    const urlType = page.url.searchParams.get("type");
    if (urlType && VERTICALS.some((v) => v.id === urlType)) {
      businessType = urlType;
    }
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
    if (phoneAvailability === "taken") {
      errorMsg = "This mobile number is already registered. Please sign in or use another number.";
      return;
    }
    if (!emailValid) {
      errorMsg = "Please enter a valid email address.";
      return;
    }
    if (emailAvailability === "taken") {
      errorMsg = "This email address is already registered. Please sign in or use another email.";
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
        toast.success("Verification code sent to your phone (use 123456)");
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

<div class="min-h-[calc(100vh-4rem)] bg-white dark:bg-[#0B0F0E] text-slate-900 dark:text-white flex flex-col font-sans transition-colors">
  <!-- Main 2-Column Content -->
  <main class="flex-1 max-w-6xl w-full mx-auto px-4 sm:px-6 py-10 sm:py-14">
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-12 items-stretch">
      <!-- Right Column on Desktop: Registration Form -->
      <div class="order-1 lg:order-2 lg:col-span-7 space-y-6">
        <div class="space-y-2">
          <h1 class="text-3xl sm:text-4xl font-black tracking-tight text-slate-900 dark:text-white">
            {isBn ? "মার্চেন্ট হিসেবে যুক্ত হোন" : "Become a merchant"}
          </h1>
          <p class="text-sm text-slate-600 dark:text-slate-400">
            {isBn ? "একটি দোকান বা বড় ব্র্যান্ড — সাইন-আপ করতে মাত্র দুই মিনিট লাগবে।" : "One shop or a national brand: sign-up takes two minutes."}
          </p>
        </div>

        <form onsubmit={handleFormSubmit} autocomplete="off" class="space-y-5">
          <!-- Business Name & Your Name -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <Label for="ms-business-name" class="text-xs font-semibold text-foreground/90">
                {isBn ? "দোকান বা ব্যবসার নাম" : "Business name"}
              </Label>
              <div class="relative">
                <Store class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-business-name"
                  type="text"
                  required
                  bind:value={businessName}
                  placeholder="e.g. Green Valley Store"
                  class="h-11 pl-9 {smartFocus}"
                />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label for="ms-your-name" class="text-xs font-semibold text-foreground/90">
                {isBn ? "আপনার নাম" : "Your name"}
              </Label>
              <div class="relative">
                <User class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-your-name"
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
                <Label for="ms-phone" class="text-xs font-semibold text-foreground/90">
                  {isBn ? "মোবাইল নম্বর" : "Mobile number"}
                </Label>
                {#if phoneAvailability === "checking"}
                  <span class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
                    <Loader2 class="w-3 h-3 animate-spin" /> {isBn ? "যাচাই হচ্ছে..." : "Checking..."}
                  </span>
                {:else if phoneAvailability === "taken"}
                  <span class="text-[11px] font-semibold text-destructive inline-flex items-center gap-1">
                    <XCircle class="w-3 h-3" /> {isBn ? "আগে থেকেই নিবন্ধিত" : "Already registered"}
                  </span>
                {:else if phoneValid}
                  <span class="text-[11px] font-semibold text-emerald-600 dark:text-[#00EB79] inline-flex items-center gap-1">
                    <CheckCircle2 class="w-3 h-3" /> {activeCountry.name}
                  </span>
                {:else}
                  <span class="text-[11px] text-muted-foreground">{activeCountry.hint}</span>
                {/if}
              </div>
              <div class="flex items-center h-11 rounded-lg border {phoneAvailability === 'taken' ? 'border-destructive' : 'border-input'} bg-transparent dark:bg-input/30 focus-within:border-[#00EB79] focus-within:ring-2 focus-within:ring-[#00EB79]/25 transition-all overflow-hidden">
                <Popover.Root bind:open={countryPickerOpen}>
                  <Popover.Trigger
                    type="button"
                    class="h-full inline-flex items-center gap-1.5 px-3 shrink-0 text-xs font-bold bg-muted/40 dark:bg-white/[0.03] hover:bg-muted/70 border-r border-input cursor-pointer transition-colors"
                    title={activeCountry.name}
                  >
                    <span class="whitespace-nowrap">{activeCountry.code} {activeCountry.dial}</span>
                    <ChevronDown class="w-3.5 h-3.5 text-muted-foreground" />
                  </Popover.Trigger>
                  <Popover.Content align="start" sideOffset={6} class="w-44 p-1.5 z-50">
                    <div class="relative mb-1.5">
                      <Search class="w-3.5 h-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
                      <Input
                        type="text"
                        bind:value={countrySearch}
                        placeholder="BD, +880..."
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
                            ? 'bg-[#00EB79]/15 text-emerald-600 dark:text-[#00EB79]'
                            : 'hover:bg-accent hover:text-accent-foreground'}"
                        >
                          <span>{c.code} {c.dial}</span>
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
                  {isBn ? "এই নম্বরে আগে থেকেই একটি অ্যাকাউন্ট আছে।" : "This mobile number is already registered."}
                  <a href="/merchant/login" class="underline font-semibold">{isBn ? "সাইন ইন করুন" : "Sign in instead"}</a>
                </p>
              {/if}
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <span>{isBn ? "কোড পাঠান:" : "Send the code by"}</span>
                <div class="inline-flex rounded-full bg-muted border border-border p-0.5">
                  <button
                    type="button"
                    onclick={() => (channel = "sms")}
                    class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'sms'
                      ? 'bg-foreground text-background'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    SMS
                  </button>
                  <button
                    type="button"
                    onclick={() => (channel = "whatsapp")}
                    class="px-2.5 py-1 rounded-full text-[11px] font-bold transition-colors cursor-pointer {channel === 'whatsapp'
                      ? 'bg-foreground text-background'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    WhatsApp
                  </button>
                </div>
              </div>
            </div>

            <div class="space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <Label for="ms-email" class="text-xs font-semibold text-foreground/90">
                  {isBn ? "ইমেইল অ্যাড্রেস" : "Email address"}
                </Label>
                {#if emailAvailability === "checking"}
                  <span class="text-[11px] text-muted-foreground inline-flex items-center gap-1">
                    <Loader2 class="w-3 h-3 animate-spin" /> {isBn ? "যাচাই হচ্ছে..." : "Checking..."}
                  </span>
                {:else if emailAvailability === "taken"}
                  <span class="text-[11px] font-semibold text-destructive inline-flex items-center gap-1">
                    <XCircle class="w-3 h-3" /> {isBn ? "আগে থেকেই নিবন্ধিত" : "Already registered"}
                  </span>
                {:else if emailAvailability === "available"}
                  <span class="text-[11px] font-semibold text-emerald-600 dark:text-[#00EB79] inline-flex items-center gap-1">
                    <CheckCircle2 class="w-3 h-3" /> {isBn ? "উপলব্ধ" : "Available"}
                  </span>
                {/if}
              </div>
              <div class="relative">
                <Mail class="w-4 h-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none z-10" />
                <Input
                  id="ms-email"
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
                  {isBn ? "এই ইমেইলে আগে থেকেই একটি অ্যাকাউন্ট আছে।" : "This email address is already registered."}
                  <a href="/merchant/login" class="underline font-semibold">{isBn ? "সাইন ইন করুন" : "Sign in instead"}</a>
                </p>
              {:else}
                <p class="text-[11px] text-muted-foreground leading-snug">
                  {isBn ? "কনফার্ম করার জন্য ইমেইলে কোড পাঠানো হবে।" : "We will email a code to confirm it. You can sign in with it or your mobile."}
                </p>
              {/if}
            </div>
          </div>

          <!-- Store / Pickup Address with Expanded Point-by-Point Suggestions -->
          <div class="space-y-1.5 relative">
            <div class="flex items-center justify-between gap-2">
              <Label for="ms-pickup-address" class="text-xs font-semibold text-foreground/90">
                {isBn ? "স্টোর / পিকআপ ঠিকানা" : "Store / Pickup address"}
              </Label>
              {#if pinnedLat !== null && pinnedLng !== null}
                <span class="text-[11px] font-semibold text-emerald-600 dark:text-[#00EB79]">
                  Exact location pinned ({pinnedLat.toFixed(4)}, {pinnedLng.toFixed(4)})
                </span>
              {/if}
            </div>
            <div class="relative">
              <Textarea
                id="ms-pickup-address"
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
              <div class="absolute left-0 right-0 top-full mt-1 z-30 rounded-xl border border-border bg-popover text-popover-foreground shadow-2xl max-h-60 overflow-y-auto divide-y divide-border">
                {#each suggestions as sug}
                  <button
                    type="button"
                    onmousedown={() => selectSuggestion(sug)}
                    class="w-full text-left px-3.5 py-2.5 hover:bg-accent hover:text-accent-foreground flex items-start gap-2.5 cursor-pointer transition-colors"
                  >
                    <MapPin class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0 mt-0.5" />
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

          <!-- Business Type Shadcn Select (Single line right above Password) -->
          <div class="space-y-1.5">
            <Label for="ms-business-type" class="text-xs font-semibold text-foreground/90">
              {isBn ? "ব্যবসার ধরন" : "Business type"}
            </Label>
            <Select.Root type="single" bind:value={businessType}>
              {@const ActiveIcon = activeVertical.icon}
              <Select.Trigger id="ms-business-type" class="w-full h-11 text-sm font-medium {smartFocus}">
                <span class="inline-flex items-center gap-2 truncate">
                  <ActiveIcon class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
                  <span class="truncate">{isBn ? activeVertical.labelBn : activeVertical.labelEn}</span>
                </span>
              </Select.Trigger>
              <Select.Content
                side="top"
                sideOffset={6}
                avoidCollisions={true}
                class="w-[var(--bits-select-anchor-width)] max-h-60 overflow-y-auto z-50"
              >
                {#each VERTICALS as v (v.id)}
                  {@const VIcon = v.icon}
                  <Select.Item value={v.id} label={isBn ? v.labelBn : v.labelEn} class="py-2.5 cursor-pointer">
                    <span class="inline-flex items-center gap-2.5">
                      <VIcon class="w-4 h-4 text-emerald-600 dark:text-[#00EB79] shrink-0" />
                      <span class="font-medium">{isBn ? v.labelBn : v.labelEn}</span>
                    </span>
                  </Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <!-- Password & Confirm Password -->
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div class="space-y-1.5">
              <Label for="ms-password" class="text-xs font-semibold text-foreground/90">
                {isBn ? "পাসওয়ার্ড" : "Password"}
              </Label>
              <div class="relative">
                <Input
                  id="ms-password"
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
              <Label for="ms-confirm-password" class="text-xs font-semibold text-foreground/90">
                {isBn ? "পাসওয়ার্ড নিশ্চিত করুন" : "Confirm password"}
              </Label>
              <div class="relative">
                <Input
                  id="ms-confirm-password"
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
            class="w-full h-12 rounded-lg bg-[#00EB79] hover:bg-[#00d46d] text-[#04110D] font-bold text-sm cursor-pointer"
          >
            {#if submitting}
              <Loader2 class="w-4 h-4 animate-spin mr-2" />
              <span>Sending code...</span>
            {:else}
              <span>{isBn ? "পরবর্তী ধাপ" : "Continue"}</span>
            {/if}
          </Button>

          <div class="pt-2 border-t border-border text-xs text-muted-foreground">
            {isBn ? "আগেই মার্চেন্ট অ্যাকাউন্ট আছে?" : "Already a merchant?"}
            <a href="/merchant/login" class="text-emerald-600 dark:text-[#00EB79] font-semibold hover:underline ml-1 inline-flex items-center gap-1">
              {isBn ? "সাইন ইন করুন" : "Sign in"} <ArrowRight class="w-3 h-3" />
            </a>
          </div>
        </form>
      </div>

      <SignupVisualPanel step="form" verticalLabel={isBn ? activeVertical.labelBn : activeVertical.labelEn} />
    </div>
  </main>
</div>
