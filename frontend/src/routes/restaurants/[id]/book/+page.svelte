<script lang="ts">
  import { onMount } from "svelte";
  import { page } from "$app/state";
  import { goto } from "$app/navigation";
  import { api } from "$lib/api";
  import { auth } from "$lib/stores/auth.svelte";
  import { country } from "$lib/stores/country.svelte";
  import { getCountryPlaceholders } from "$lib/utils/country-placeholders";
  import { i18n, formatNumber, t } from "$lib/i18n/index.svelte.js";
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
  let allowTableChoice = $state(false);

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
      labelBn: '',
      descEn: "Natural light & street view",
      descBn: '',
      icon: Sun,
    },
    {
      id: "main_hall",
      labelEn: "Main Dining",
      labelBn: '',
      descEn: "Lively central ambiance",
      descBn: '',
      icon: UtensilsCrossed,
    },
    {
      id: "booth",
      labelEn: "Family Booth",
      labelBn: '',
      descEn: "Cozy seating for groups",
      descBn: '',
      icon: Armchair,
    },
    {
      id: "quiet",
      labelEn: "Quiet Corner",
      labelBn: '',
      descEn: "Private & peaceful spot",
      descBn: '',
      icon: VolumeX,
    },
  ];

  const occasionChips = [
    { id: "Birthday", en: "Birthday", bn: '' },
    { id: "Anniversary", en: "Anniversary", bn: '' },
    { id: "Business", en: "Business Meal", bn: '' },
    { id: "High Chair", en: "Baby High Chair", bn: '' },
    { id: "Window View", en: "Window View", bn: '' },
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
        allow_table_choice?: boolean;
        slots?: SlotItem[];
      }>(
        `/dine-in/merchants/${merchantId}/availability?date=${encodeURIComponent(selectedDate)}&party=${partySize}`,
      );
      if (res.success && res.data) {
        bookingEnabled = res.data.enabled ?? false;
        hasFloorPlan = res.data.has_floor_plan ?? false;
        allowTableChoice = res.data.allow_table_choice ?? false;
        slots = res.data.slots || [];
        const firstOpen = slots.find((s) => s.available);
        if (firstOpen) {
          selectedSlot = firstOpen.time;
        } else {
          selectedSlot = "";
        }
        if (hasFloorPlan && bookingEnabled && allowTableChoice) {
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
    if (!merchantId || !hasFloorPlan || !allowTableChoice) return;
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
    if (hasFloorPlan && allowTableChoice) {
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
        t('ui_please_sign_in_to_confirm_your_booking'),
      );
      goto(`/login?redirect=${encodeURIComponent(`/restaurants/${restParam}/book`)}`);
      return;
    }
    if (!selectedSlot) {
      toast.error(
        t('ui_please_select_an_available_time_slot'),
      );
      return;
    }
    if (!guestName.trim() || !guestPhone.trim()) {
      toast.error(
        t('ui_please_enter_your_name_and_phone_number'),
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
          t('ui_table_booked_opening_your_instant_qr_pass'),
        );
        goto(`/dine-in/track/${res.data.id}`);
      } else {
        toast.error(
          res.error ||
            (t('ui_could_not_complete_booking')),
        );
      }
    } catch {
      toast.error(
        t('ui_network_error_while_booking'),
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
    {t('ui_book_a_table')} | {merchant?.business_name ||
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
          aria-label={t('ui_back_to_menu_2')}
        >
          <ArrowLeft class="w-4 h-4" />
        </a>
        <div class="min-w-0">
          <p
            class="text-[10px] font-black uppercase tracking-wider text-emerald-600 dark:text-emerald-400"
          >
            {t('ui_visual_table_booking')}
          </p>
          <h1
            class="text-sm sm:text-base font-black text-slate-900 dark:text-white truncate"
          >
            {merchant?.business_name || (t('ui_restaurant'))}
          </h1>
        </div>
      </div>

      <a
        href="/restaurants/{restParam}"
        class="text-xs font-bold text-slate-600 dark:text-slate-300 hover:text-emerald-600 dark:hover:text-emerald-400 shrink-0"
      >
        {t('view_menu')}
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
            {t('ui_table_booking_unavailable')}
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            {t('ui_you_can_still_order_delivery_or_pickup_dir')}
          </p>
        </div>
        <a
          href="/restaurants/{restParam}"
          class="inline-flex items-center justify-center gap-2 px-5 py-2.5 rounded-xl bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] text-xs font-black"
        >
          <ArrowLeft class="w-4 h-4" />
          {t('ui_back_to_menu')}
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
                {t('ui_guests_6')}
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
                  {""}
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
              {t('ui_date_3')}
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
                {t('ui_today')}
              </button>
              <button
                type="button"
                onclick={() => handleDateChange(tomorrowStr)}
                class="h-9 px-3.5 rounded-xl text-xs font-black transition-all cursor-pointer border shrink-0 {selectedDate ===
                tomorrowStr
                  ? 'bg-slate-900 dark:bg-[#00EB79] text-white dark:text-[#04110D] border-slate-900 dark:border-[#00EB79]'
                  : 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700'}"
              >
                {t('tomorrow')}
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
              {t('ui_select_time_slot')}
            </span>
            {#if loadingSlots}
              <span class="inline-flex items-center gap-1 text-[11px] text-slate-400">
                <Loader2 class="w-3 h-3 animate-spin" />
                {t('ui_checking')}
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
              {t('ui_no_open_time_slots_on_this_date_please_try')}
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
                  ? t('ui_tap_a_table_on_the_floor_plan')
                  : t('ui_choose_your_seating_area')}
              </h2>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {hasFloorPlan && areas.length > 0
                  ? t('ui_green_tables_are_available_tap_any_table_t')
                  : t('ui_the_restaurant_will_prepare_the_best_match')}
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
                  ? t('ui_multi_table_on')
                  : t('ui_combine_tables')}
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
                  {t('ui_loading_live_floor_plan')}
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
              <span>{t('ui_booking_summary')}</span>
              <span class="text-emerald-400 inline-flex items-center gap-1">
                <QrCode class="w-3 h-3" />
                {t('ui_instant_qr')}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-2 text-xs font-black">
              <span class="px-2.5 py-1 rounded-lg bg-white/10">
                {formatNumber(partySize)} {t('ui_guests_7')}
              </span>
              <span class="px-2.5 py-1 rounded-lg bg-white/10">
                {selectedDate === todayStr
                  ? t('ui_today')
                  : selectedDate === tomorrowStr
                    ? t('tomorrow')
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
                  {t('ui_selected_table')}
                </span>
                <span class="font-black text-emerald-400">
                  {selectedTables.map((t) => t.code).join(", ")}
                </span>
              </div>
            {:else if !hasFloorPlan || areas.length === 0}
              <div class="pt-1 border-t border-white/10 flex items-center justify-between text-xs">
                <span class="text-slate-300 font-semibold">
                  {t('ui_seating')}
                </span>
                <span class="font-black text-emerald-400 capitalize">
                  {seatingOptions.find((o) => o.id === seatingPreference)?.[
                    isBn ? "labelBn" : "labelEn"
                  ] || (t('ui_best_available'))}
                </span>
              </div>
            {:else}
              <p class="text-[11px] text-slate-400">
                {t('ui_tap_a_table_on_the_map_or_leave_blank_for_')}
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
                {t('ui_guest_name')}
              </label>
              <input
                id="book-guest-name"
                type="text"
                required
                bind:value={guestName}
                placeholder={t('ui_enter_your_full_name')}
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
                {t('phone')}
              </label>
              <input
                id="book-guest-phone"
                type="tel"
                required
                bind:value={guestPhone}
                placeholder={getCountryPlaceholders(country.code, country.current).phone}
                class="w-full h-10 px-3.5 rounded-xl text-xs font-semibold bg-slate-50 dark:bg-slate-800/80 text-slate-900 dark:text-white border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40"
              />
            </div>

            <!-- Quick Occasion / Request Chips -->
            <div class="space-y-1.5">
              <span
                class="text-[11px] font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5"
              >
                <Sparkles class="w-3.5 h-3.5 text-amber-500" />
                {t('ui_occasion_requests_optional')}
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
                {t('ui_notes')}
              </label>
              <textarea
                id="book-notes"
                rows="2"
                bind:value={notes}
                placeholder={t('ui_allergies_seating_note_or_special_setup')}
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
                <span>{t('ui_confirming')}</span>
              {:else}
                <QrCode class="w-4 h-4" />
                <span>
                  {t('ui_confirm_get_qr_pass')}
                </span>
              {/if}
            </button>
          </form>
        </section>
      </div>
    {/if}
  </main>
</div>
