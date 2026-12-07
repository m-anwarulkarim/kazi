<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import CustomerFloorExplorer from "$lib/components/floorplan/CustomerFloorExplorer.svelte";
  import type { FloorArea } from "$lib/components/floorplan/types";
  import { toast } from "svelte-sonner";
  import {
    ArrowLeft,
    Calendar,
    Clock,
    Users,
    UtensilsCrossed,
    CheckCircle2,
    QrCode,
    Sparkles,
    Loader2,
    Store,
    Minus,
    Plus,
    Armchair,
    Sun,
    Heart,
    VolumeX,
    User,
    Phone,
    MessageSquare,
    AlertCircle,
    Layers,
  } from "lucide-svelte";

  interface SlotItem {
    time: string;
    label: string;
    available: boolean;
    available_count?: number;
  }

  interface MerchantSummary {
    id: string;
    business_name: string;
    slug?: string;
    logo_url?: string;
    full_address?: string;
  }

  let isBn = $derived(i18n.isBangla);
  let restParam = $derived(page.params.id ?? "");

  // Merchant & availability state
  let merchant = $state<MerchantSummary | null>(null);
  let merchantId = $derived(merchant?.id || restParam);
  let loadingMerchant = $state(true);
  let loadingSlots = $state(true);
  let loadingFloor = $state(false);
  let bookingEnabled = $state(true);
  let hasFloorPlan = $state(false);

  // Booking selection state
  function localIsoDate(offsetDays = 0): string {
    const d = new Date();
    d.setDate(d.getDate() + offsetDays);
    return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 10);
  }

  let todayStr = localIsoDate(0);
  let tomorrowStr = localIsoDate(1);

  let partySize = $state(2);
  let selectedDate = $state(todayStr);
  let slots = $state<SlotItem[]>([]);
  let selectedSlot = $state<string>("");

  // Floor plan state
  let areas = $state<FloorArea[]>([]);
  let availableTableIds = $state<string[]>([]);
  let selectedTableIds = $state<string[]>([]);
  let multiTableMode = $state(false);
  let seatingPreference = $state<string>("any");

  // Guest info state
  let guestName = $state("");
  let guestPhone = $state("");
  let selectedOccasions = $state<string[]>([]);
  let notes = $state("");
  let submitting = $state(false);

  const quickPartySizes = [2, 4, 6, 8];

  const seatingOptions = [
    {
      id: "window",
      labelEn: "Window Seat",
      labelBn: "জানালার পাশে",
      descEn: "Natural light & street view",
      descBn: "আলো-বাতাস ও বাইরের ভিউ",
      icon: Sun,
    },
    {
      id: "main_hall",
      labelEn: "Main Dining",
      labelBn: "মেইন ডাইনিং",
      descEn: "Lively central ambiance",
      descBn: "প্রাণবন্ত মূল হলরুম",
      icon: UtensilsCrossed,
    },
    {
      id: "booth",
      labelEn: "Family Booth",
      labelBn: "ফ্যামিলি বুথ",
      descEn: "Cozy seating for groups",
      descBn: "পরিবার ও বন্ধুদের জন্য আরামদায়ক",
      icon: Armchair,
    },
    {
      id: "quiet",
      labelEn: "Quiet Corner",
      labelBn: "নিরিবিলি কোণা",
      descEn: "Private & peaceful spot",
      descBn: "শান্ত ও প্রাইভেট পরিবেশ",
      icon: VolumeX,
    },
  ];

  const occasionChips = [
    { id: "Birthday", en: "Birthday", bn: "জন্মদিন" },
    { id: "Anniversary", en: "Anniversary", bn: "বার্ষিকী" },
    { id: "Business", en: "Business Meal", bn: "বিজনেস মিটিং" },
    { id: "High Chair", en: "Baby High Chair", bn: "বেবি চেয়ার" },
    { id: "Window View", en: "Window View", bn: "জানালার ভিউ" },
  ];

  let allTables = $derived(areas.flatMap((a) => a.tables || []));
  let selectedTables = $derived(
    selectedTableIds
      .map((id) => allTables.find((t) => t.id === id))
      .filter((t): t is NonNullable<typeof t> => Boolean(t)),
  );
  let selectedAreaId = $derived(() => {
    if (selectedTableIds.length === 0) return "";
    const area = areas.find((a) =>
      a.tables?.some((t) => selectedTableIds.includes(t.id)),
    );
    return area?.id || "";
  });

  let selectedSlotLabel = $derived(
    slots.find((s) => s.time === selectedSlot)?.label || "",
  );

  // Auto-enable multi-table selection when party size > 6
  $effect(() => {
    if (partySize > 6) {
      multiTableMode = true;
    }
  });

  async function loadMerchant() {
    loadingMerchant = true;
    try {
      const res = await api.get<{ merchant?: MerchantSummary; restaurant?: MerchantSummary; id?: string; business_name?: string }>(
        `/restaurants/${restParam}/menu`,
      );
      if (res.success && res.data) {
        const m =
          res.data.merchant ||
          res.data.restaurant ||
          (res.data.id
            ? {
                id: res.data.id,
                business_name: res.data.business_name || "Restaurant",
              }
            : null);
        if (m) merchant = m;
      }
    } catch {
      // Fallback to restParam
    } finally {
      loadingMerchant = false;
    }
  }

  async function loadAvailability() {
    if (!merchantId) return;
    loadingSlots = true;
    selectedTableIds = [];
    try {
      const res = await api.get<{
        enabled?: boolean;
        has_floor_plan?: boolean;
        slots?: SlotItem[];
      }>(
        `/dine-in/merchants/${merchantId}/availability?date=${encodeURIComponent(selectedDate)}&party=${partySize}`,
      );
      if (res.success && res.data) {
        bookingEnabled = res.data.enabled ?? false;
        hasFloorPlan = res.data.has_floor_plan ?? false;
        slots = res.data.slots || [];
        const firstOpen = slots.find((s) => s.available);
        if (firstOpen) {
          selectedSlot = firstOpen.time;
        } else {
          selectedSlot = "";
        }
        if (hasFloorPlan && bookingEnabled) {
          await loadFloorPlan(selectedSlot);
        } else {
          areas = [];
          availableTableIds = [];
        }
      } else {
        slots = [];
        selectedSlot = "";
      }
    } catch {
      slots = [];
      selectedSlot = "";
    } finally {
      loadingSlots = false;
    }
  }

  async function loadFloorPlan(slotTime: string) {
    if (!merchantId || !hasFloorPlan) return;
    loadingFloor = true;
    selectedTableIds = [];
    try {
      const qs = slotTime
        ? `?time=${encodeURIComponent(slotTime)}&party=${partySize}`
        : `?party=${partySize}`;
      const res = await api.get<{
        areas?: FloorArea[];
        available_table_ids?: string[];
      }>(`/dine-in/merchants/${merchantId}/floor${qs}`);
      if (res.success && res.data) {
        areas = res.data.areas || [];
        availableTableIds = res.data.available_table_ids || [];
      }
    } catch {
      areas = [];
      availableTableIds = [];
    } finally {
      loadingFloor = false;
    }
  }

  function handleSlotSelect(slot: SlotItem) {
    if (!slot.available) return;
    selectedSlot = slot.time;
    if (hasFloorPlan) {
      loadFloorPlan(slot.time);
    }
  }

  function handleDateChange(nextDate: string) {
    if (nextDate === selectedDate) return;
    selectedDate = nextDate;
    loadAvailability();
  }

  function handlePartyChange(nextSize: number) {
    const clamped = Math.max(1, Math.min(20, nextSize));
    if (clamped === partySize) return;
    partySize = clamped;
    loadAvailability();
  }

  function toggleOccasion(id: string) {
    if (selectedOccasions.includes(id)) {
      selectedOccasions = selectedOccasions.filter((o) => o !== id);
    } else {
      selectedOccasions = [...selectedOccasions, id];
    }
  }

  async function confirmBooking(e: SubmitEvent) {
    e.preventDefault();
    if (!auth.isLoggedIn) {
      toast.error(
        isBn
          ? "টেবিল বুক করতে আগে লগইন করুন"
          : "Please sign in to confirm your booking",
      );
      goto(`/login?redirect=${encodeURIComponent(`/restaurants/${restParam}/book`)}`);
      return;
    }
    if (!selectedSlot) {
      toast.error(
        isBn ? "একটি খালি সময় নির্বাচন করুন" : "Please select an available time slot",
      );
      return;
    }
    if (!guestName.trim() || !guestPhone.trim()) {
      toast.error(
        isBn
          ? "আপনার নাম ও ফোন নম্বর দিন"
          : "Please enter your name and phone number",
      );
      return;
    }

    submitting = true;
    try {
      const res = await api.post<{ id: string; qr_token?: string }>(
        "/dine-in/reservations",
        {
          merchant_id: merchantId,
          booking_type: "dine_in",
          party_size: partySize,
          reservation_time: selectedSlot,
          guest_name: guestName.trim(),
          guest_phone: guestPhone.trim(),
          notes: notes.trim(),
          special_requests: selectedOccasions.join(", "),
          bill_split_mode: "single",
          seating_preference:
            selectedTableIds.length > 0 ? "specific_table" : seatingPreference,
          area_id: selectedAreaId() || undefined,
          table_ids: selectedTableIds.length > 0 ? selectedTableIds : undefined,
        },
      );
      if (res.success && res.data?.id) {
        toast.success(
          isBn
            ? "টেবিল বুকিং সম্পন্ন হয়েছে! আপনার QR পাস তৈরি হচ্ছে..."
            : "Table booked! Opening your instant QR pass...",
        );
        goto(`/dine-in/track/${res.data.id}`);
      } else {
        toast.error(
          res.error ||
            (isBn ? "বুকিং সম্পন্ন করা যায়নি" : "Could not complete booking"),
        );
      }
    } catch {
      toast.error(
        isBn ? "সার্ভারে সংযোগ করা যায়নি" : "Network error while booking",
      );
    } finally {
      submitting = false;
    }
  }

  onMount(async () => {
    if (auth.user) {
      guestName = auth.user.full_name || "";
      guestPhone = auth.user.phone || "";
    }
    await loadMerchant();
    await loadAvailability();
  });
</script>

<svelte:head>
  <title>
    {isBn ? "টেবিল বুকিং" : "Book a Table"} | {merchant?.business_name ||
      "KAZI"}
  </title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 pb-28">
  <!-- Slim Sticky Header -->
  <header
    class="sticky top-0 z-30 bg-white/90 dark:bg-slate-950/90 backdrop-blur-md border-b border-slate-200/80 dark:border-slate-800/80"
  >
    <div
      class="max-w-6xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-3"
    >
      <div class="flex items-center gap-3 min-w-0">
        <a
          href="/restaurants/{restParam}"
          class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-slate-900 hover:bg-slate-200 dark:hover:bg-slate-800 border border-slate-200 dark:border-slate-800 flex items-center justify-center text-slate-700 dark:text-slate-200 shrink-0 transition-colors"
          aria-label={isBn ? "মেনুতে ফিরুন" : "Back to Menu"}
        >
          <ArrowLeft class="w-4 h-4" />
        </a>
        <div class="min-w-0">
          <p
            class="text-[10px] font-black uppercase tracking-wider text-emerald-600 dark:text-emerald-400"
          >
            {isBn ? "ভিজ্যুয়াল টেবিল বুকিং" : "Visual Table Booking"}
          </p>
          <h1
            class="text-sm sm:text-base font-black text-slate-900 dark:text-white truncate"
          >
            {merchant?.business_name || (isBn ? "রেস্টুরেন্ট" : "Restaurant")}
          </h1>
        </div>
      </div>

      <a
        href="/restaurants/{restParam}"
        class="text-xs font-bold text-slate-600 dark:text-slate-300 hover:text-emerald-600 dark:hover:text-emerald-400 shrink-0"
      >
        {isBn ? "মেনু দেখুন" : "View Menu"}
      </a>
    </div>
  </header>

  <main class="max-w-6xl mx-auto px-4 sm:px-6 pt-5 space-y-5">
    {#if !loadingMerchant && !loadingSlots && !bookingEnabled}
      <!-- Booking Disabled Graceful State -->
      <div
        class="max-w-md mx-auto mt-12 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-8 text-center space-y-4 shadow-sm"
      >
        <div
          class="w-14 h-14 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-500 mx-auto flex items-center justify-center"
        >
          <UtensilsCrossed class="w-6 h-6" />
        </div>
        <div class="space-y-1">
          <h2 class="text-lg font-black text-slate-900 dark:text-white">
            {isBn
              ? "এই মুহূর্তে টেবিল বুকিং চালু নেই"
              : "Table Booking Unavailable"}
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            {isBn
              ? "আপনি চাইলে সরাসরি মেনু থেকে ডেলিভারি বা পিকআপ অর্ডার করতে পারেন।"
              : "You can still order Delivery or Pickup directly from the menu."}
          </p>
        </div>
        <a
          href="/restaurants/{restParam}"
          class="inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black"
        >
          <ArrowLeft class="w-4 h-4" />
          {isBn ? "মেনুতে ফিরে যান" : "Back to Menu"}
        </a>
      </div>
    {:else}
      <!-- STEP 1: Guests, Date & Time Slot Strip -->
      <section
        class="rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 p-4 sm:p-5 shadow-xs space-y-4"
      >
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <!-- Party Size -->
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <span
                class="inline-flex items-center gap-1.5 text-xs font-black text-slate-700 dark:text-slate-200"
              >
                <Users class="w-3.5 h-3.5 text-emerald-500" />
                {isBn ? "কতজন অতিথি?" : "Guests"}
              </span>
              <div class="inline-flex items-center gap-1.5">
                <button
                  type="button"
                  onclick={() => handlePartyChange(partySize - 1)}
                  disabled={partySize <= 1}
                  class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-700 dark:text-slate-200 disabled:opacity-40 cursor-pointer"
                  aria-label="Decrease guests"
                >
                  <Minus class="w-3.5 h-3.5" />
                </button>
                <span
                  class="min-w-[2.2rem] text-center text-xs font-black text-slate-900 dark:text-white"
                >
                  {formatNumber(partySize)}
                </span>
                <button
                  type="button"
                  onclick={() => handlePartyChange(partySize + 1)}
                  disabled={partySize >= 20}
                  class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 flex items-center justify-center text-slate-700 dark:text-slate-200 disabled:opacity-40 cursor-pointer"
                  aria-label="Increase guests"
                >
                  <Plus class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
            <div class="grid grid-cols-4 gap-2">
              {#each quickPartySizes as n}
                <button
                  type="button"
                  onclick={() => handlePartyChange(n)}
                  class="h-9 rounded-xl text-xs font-black transition-all cursor-pointer border {partySize ===
                  n
                    ? 'bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] border-slate-900 dark:border-[#00EB79] shadow-xs'
                    : 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700 hover:border-emerald-500/50'}"
                >
                  {formatNumber(n)}
                  {isBn ? "জন" : ""}
                </button>
              {/each}
            </div>
          </div>

          <!-- Date Picker -->
          <div class="space-y-2">
            <span
              class="inline-flex items-center gap-1.5 text-xs font-black text-slate-700 dark:text-slate-200"
            >
              <Calendar class="w-3.5 h-3.5 text-emerald-500" />
              {isBn ? "তারিখ নির্বাচন করুন" : "Date"}
            </span>
            <div class="flex items-center gap-2">
              <button
                type="button"
                onclick={() => handleDateChange(todayStr)}
                class="h-9 px-3.5 rounded-xl text-xs font-black transition-all cursor-pointer border shrink-0 {selectedDate ===
                todayStr
                  ? 'bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] border-slate-900 dark:border-[#00EB79]'
                  : 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700'}"
              >
                {isBn ? "আজ" : "Today"}
              </button>
              <button
                type="button"
                onclick={() => handleDateChange(tomorrowStr)}
                class="h-9 px-3.5 rounded-xl text-xs font-black transition-all cursor-pointer border shrink-0 {selectedDate ===
                tomorrowStr
                  ? 'bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] border-slate-900 dark:border-[#00EB79]'
                  : 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700'}"
              >
                {isBn ? "আগামীকাল" : "Tomorrow"}
              </button>
              <input
                type="date"
                min={todayStr}
                value={selectedDate}
                onchange={(e) => handleDateChange(e.currentTarget.value)}
                class="flex-1 min-w-0 h-9 px-3 rounded-xl text-xs font-bold bg-slate-50 dark:bg-slate-800/70 text-slate-800 dark:text-slate-100 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
              />
            </div>
          </div>
        </div>

        <!-- Time Slots Strip -->
        <div class="space-y-2 pt-1 border-t border-slate-100 dark:border-slate-800">
          <div class="flex items-center justify-between">
            <span
              class="inline-flex items-center gap-1.5 text-xs font-black text-slate-700 dark:text-slate-200"
            >
              <Clock class="w-3.5 h-3.5 text-emerald-500" />
              {isBn ? "খালি সময় বেছে নিন" : "Select Time Slot"}
            </span>
            {#if loadingSlots}
              <span class="inline-flex items-center gap-1 text-[11px] text-slate-400">
                <Loader2 class="w-3 h-3 animate-spin" />
                {isBn ? "লোড হচ্ছে..." : "Checking..."}
              </span>
            {/if}
          </div>

          {#if loadingSlots}
            <div class="flex gap-2 overflow-x-auto pb-1">
              {#each [1, 2, 3, 4, 5, 6] as _}
                <div
                  class="h-9 w-20 rounded-xl bg-slate-100 dark:bg-slate-800 animate-pulse shrink-0"
                ></div>
              {/each}
            </div>
          {:else if slots.length === 0}
            <p class="text-xs text-amber-600 dark:text-amber-400 font-semibold flex items-center gap-1.5">
              <AlertCircle class="w-4 h-4 shrink-0" />
              {isBn
                ? "এই তারিখে কোনো খালি স্লট নেই। অন্য তারিখ বেছে নিন।"
                : "No open time slots on this date. Please try another date."}
            </p>
          {:else}
            <div class="flex items-center gap-2 overflow-x-auto pb-1 no-scrollbar">
              {#each slots as slot}
                <button
                  type="button"
                  disabled={!slot.available}
                  onclick={() => handleSlotSelect(slot)}
                  class="h-9 px-3.5 rounded-xl text-xs font-bold shrink-0 border transition-all {selectedSlot ===
                  slot.time
                    ? 'bg-emerald-500 text-slate-950 border-emerald-500 shadow-xs cursor-pointer'
                    : slot.available
                      ? 'bg-slate-50 dark:bg-slate-800/70 text-slate-800 dark:text-slate-100 border-slate-200 dark:border-slate-700 hover:border-emerald-500/60 cursor-pointer'
                      : 'bg-slate-100 dark:bg-slate-900 text-slate-400 dark:text-slate-600 border-slate-200/60 dark:border-slate-800 line-through cursor-not-allowed'}"
                >
                  {slot.label}
                </button>
              {/each}
            </div>
          {/if}
        </div>
      </section>

      <!-- STEP 2 & 3: Visual Floor Map Hero + Confirmation Panel -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
        <!-- Left / Main: Interactive Visual Floor Map or Visual Seating Grid -->
        <section
          class="lg:col-span-7 xl:col-span-8 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 overflow-hidden shadow-xs"
        >
          <div
            class="px-4 sm:px-5 py-3.5 border-b border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2"
          >
            <div>
              <h2
                class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2"
              >
                <Layers class="w-4 h-4 text-emerald-500" />
                {hasFloorPlan && areas.length > 0
                  ? isBn
                    ? "ম্যাপ থেকে পছন্দের টেবিল সিলেক্ট করুন"
                    : "Tap a Table on the Floor Plan"
                  : isBn
                    ? "পছন্দের বসার জায়গা বাছুন"
                    : "Choose Your Seating Area"}
              </h2>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {hasFloorPlan && areas.length > 0
                  ? isBn
                    ? "সবুজ টেবিলগুলো খালি আছে — ক্লিক করে আপনার টেবিল ঠিক করুন"
                    : "Green tables are available — tap any table to reserve it"
                  : isBn
                    ? "রেস্টুরেন্ট আপনার পছন্দের জায়গায় সেরা টেবিল সাজিয়ে রাখবে"
                    : "The restaurant will prepare the best matching table for you"}
              </p>
            </div>

            {#if hasFloorPlan && areas.length > 0}
              <button
                type="button"
                onclick={() => {
                  multiTableMode = !multiTableMode;
                  if (!multiTableMode && selectedTableIds.length > 1) {
                    selectedTableIds = [selectedTableIds[0]];
                  }
                }}
                class="px-2.5 py-1 rounded-lg text-[11px] font-bold border cursor-pointer transition-colors {multiTableMode
                  ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/30'
                  : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700'}"
              >
                {multiTableMode
                  ? isBn
                    ? "একাধিক টেবিল: চালু"
                    : "Multi-Table: ON"
                  : isBn
                    ? "একাধিক টেবিল"
                    : "Combine Tables"}
              </button>
            {/if}
          </div>

          <div class="p-3 sm:p-4">
            {#if loadingFloor}
              <div
                class="h-72 sm:h-96 rounded-2xl bg-slate-100 dark:bg-slate-800/60 flex flex-col items-center justify-center gap-2 text-slate-500"
              >
                <Loader2 class="w-6 h-6 animate-spin text-emerald-500" />
                <p class="text-xs font-bold">
                  {isBn ? "ফ্লোর ম্যাপ লোড হচ্ছে..." : "Loading live floor plan..."}
                </p>
              </div>
            {:else if hasFloorPlan && areas.length > 0}
              <CustomerFloorExplorer
                {areas}
                freeIds={availableTableIds}
                {selectedTableIds}
                multiSelect={multiTableMode}
                {isBn}
                restaurantName={merchant?.business_name || ""}
                subtitle={selectedSlotLabel
                  ? `${selectedDate} · ${selectedSlotLabel}`
                  : selectedDate}
                onselect={(ids) => {
                  selectedTableIds = ids;
                }}
              />
            {:else}
              <!-- Graceful Visual Seating Cards Fallback -->
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 py-2">
                {#each seatingOptions as opt}
                  {@const Icon = opt.icon}
                  {@const active = seatingPreference === opt.id}
                  <button
                    type="button"
                    onclick={() => (seatingPreference = opt.id)}
                    class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex items-start gap-3 {active
                      ? 'bg-emerald-500/10 border-emerald-500 ring-1 ring-emerald-500/40'
                      : 'bg-slate-50 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 hover:border-emerald-500/40'}"
                  >
                    <div
                      class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 {active
                        ? 'bg-emerald-500 text-slate-950'
                        : 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700'}"
                    >
                      <Icon class="w-5 h-5" />
                    </div>
                    <div class="min-w-0">
                      <p
                        class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5"
                      >
                        {isBn ? opt.labelBn : opt.labelEn}
                        {#if active}
                          <CheckCircle2 class="w-3.5 h-3.5 text-emerald-500" />
                        {/if}
                      </p>
                      <p
                        class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5"
                      >
                        {isBn ? opt.descBn : opt.descEn}
                      </p>
                    </div>
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        </section>

        <!-- Right: Guest Details & Instant Confirm Card -->
        <section
          class="lg:col-span-5 xl:col-span-4 rounded-3xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 p-4 sm:p-5 shadow-xs space-y-4 lg:sticky lg:top-20"
        >
          <!-- Live Selection Summary Pill -->
          <div
            class="rounded-2xl bg-slate-900 dark:bg-slate-950 text-white p-3.5 space-y-2 border border-slate-800"
          >
            <div class="flex items-center justify-between text-[11px] text-slate-400 font-bold">
              <span>{isBn ? "আপনার বুকিং সারসংক্ষেপ" : "Booking Summary"}</span>
              <span class="text-emerald-400 inline-flex items-center gap-1">
                <QrCode class="w-3 h-3" />
                {isBn ? "ফ্রি QR পাস" : "Instant QR"}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-2 text-xs font-black">
              <span class="px-2.5 py-1 rounded-lg bg-white/10">
                {formatNumber(partySize)} {isBn ? "জন" : "Guests"}
              </span>
              <span class="px-2.5 py-1 rounded-lg bg-white/10">
                {selectedDate === todayStr
                  ? isBn
                    ? "আজ"
                    : "Today"
                  : selectedDate === tomorrowStr
                    ? isBn
                      ? "আগামীকাল"
                      : "Tomorrow"
                    : selectedDate}
              </span>
              {#if selectedSlotLabel}
                <span class="px-2.5 py-1 rounded-lg bg-emerald-500 text-slate-950">
                  {selectedSlotLabel}
                </span>
              {/if}
            </div>

            {#if selectedTables.length > 0}
              <div class="pt-1 border-t border-white/10 flex items-center justify-between text-xs">
                <span class="text-slate-300 font-semibold">
                  {isBn ? "নির্বাচিত টেবিল:" : "Selected Table:"}
                </span>
                <span class="font-black text-emerald-400">
                  {selectedTables.map((t) => t.label || t.table_number).join(", ")}
                </span>
              </div>
            {:else if !hasFloorPlan || areas.length === 0}
              <div class="pt-1 border-t border-white/10 flex items-center justify-between text-xs">
                <span class="text-slate-300 font-semibold">
                  {isBn ? "বসার পছন্দ:" : "Seating:"}
                </span>
                <span class="font-black text-emerald-400 capitalize">
                  {seatingOptions.find((o) => o.id === seatingPreference)?.[
                    isBn ? "labelBn" : "labelEn"
                  ] || (isBn ? "যেকোনো সেরা টেবিল" : "Best Available")}
                </span>
              </div>
            {:else}
              <p class="text-[11px] text-slate-400">
                {isBn
                  ? "ম্যাপ থেকে টেবিল বাছুন, অথবা না বাছলে সেরা টেবিল অটো বরাদ্দ হবে।"
                  : "Tap a table on the map, or leave blank for best available."}
              </p>
            {/if}
          </div>

          <form onsubmit={confirmBooking} class="space-y-3.5">
            <!-- Guest Name -->
            <div class="space-y-1">
              <label
                for="book-guest-name"
                class="text-[11px] font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5"
              >
                <User class="w-3.5 h-3.5 text-slate-400" />
                {isBn ? "আপনার নাম" : "Guest Name"}
              </label>
              <input
                id="book-guest-name"
                type="text"
                required
                bind:value={guestName}
                placeholder={isBn ? "আপনার পুরো নাম লিখুন" : "Enter your full name"}
                class="w-full h-10 px-3.5 rounded-xl text-xs font-semibold bg-slate-50 dark:bg-slate-800/80 text-slate-900 dark:text-white border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
              />
            </div>

            <!-- Guest Phone -->
            <div class="space-y-1">
              <label
                for="book-guest-phone"
                class="text-[11px] font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5"
              >
                <Phone class="w-3.5 h-3.5 text-slate-400" />
                {isBn ? "ফোন নম্বর" : "Phone Number"}
              </label>
              <input
                id="book-guest-phone"
                type="tel"
                required
                bind:value={guestPhone}
                placeholder="+880 1XXX-XXXXXX"
                class="w-full h-10 px-3.5 rounded-xl text-xs font-semibold bg-slate-50 dark:bg-slate-800/80 text-slate-900 dark:text-white border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
              />
            </div>

            <!-- Quick Occasion / Request Chips -->
            <div class="space-y-1.5">
              <span
                class="text-[11px] font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5"
              >
                <Sparkles class="w-3.5 h-3.5 text-amber-500" />
                {isBn ? "বিশেষ অনুরোধ (ঐচ্ছিক)" : "Occasion / Requests (Optional)"}
              </span>
              <div class="flex flex-wrap gap-1.5">
                {#each occasionChips as chip}
                  {@const active = selectedOccasions.includes(chip.id)}
                  <button
                    type="button"
                    onclick={() => toggleOccasion(chip.id)}
                    class="px-2.5 py-1 rounded-full text-[11px] font-bold border cursor-pointer transition-colors {active
                      ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/40'
                      : 'bg-slate-50 dark:bg-slate-800/60 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-emerald-500/40'}"
                  >
                    {isBn ? chip.bn : chip.en}
                  </button>
                {/each}
              </div>
            </div>

            <!-- Notes -->
            <div class="space-y-1">
              <label
                for="book-notes"
                class="text-[11px] font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5"
              >
                <MessageSquare class="w-3.5 h-3.5 text-slate-400" />
                {isBn ? "অতিরিক্ত নোট" : "Notes"}
              </label>
              <textarea
                id="book-notes"
                rows="2"
                bind:value={notes}
                placeholder={isBn
                  ? "যেমন: অ্যালার্জি বা কেক রেডি রাখার অনুরোধ..."
                  : "Allergies, seating note, or special setup..."}
                class="w-full px-3.5 py-2 rounded-xl text-xs font-medium bg-slate-50 dark:bg-slate-800/80 text-slate-900 dark:text-white border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40 resize-none"
              ></textarea>
            </div>

            <button
              type="submit"
              disabled={submitting || !selectedSlot}
              class="w-full h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-black text-xs shadow-sm flex items-center justify-center gap-2 cursor-pointer transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {#if submitting}
                <Loader2 class="w-4 h-4 animate-spin" />
                <span>{isBn ? "বুকিং হচ্ছে..." : "Confirming..."}</span>
              {:else}
                <QrCode class="w-4 h-4" />
                <span>
                  {isBn
                    ? "কনফার্ম করুন ও QR পাস নিন"
                    : "Confirm & Get QR Pass"}
                </span>
              {/if}
            </button>
          </form>
        </section>
      </div>
    {/if}
  </main>
</div>
