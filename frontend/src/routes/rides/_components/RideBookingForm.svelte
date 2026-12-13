<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
  import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
  import { country } from '$lib/stores/country.svelte';
  import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
  import { Button } from "$lib/components/ui/button/index.js";
  import { Check, ChevronDown, Clock, Layers, MapPin, Phone, ShieldCheck, Sparkles, User } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { PAYMENT_METHODS, VEHICLES, PRIMARY_VEHICLES, MORE_VEHICLES, formatBDT } from "../_lib/ride-data";
  import type { LocationSuggestion, FareEstimate } from "../_lib/types";

  interface Props {
    booking: boolean;
    dropoff: [number, number] | null;
    dropoffAddress: string;
    dropoffSuggestions: LocationSuggestion[];
    estimate: FareEstimate | null;
    estimateError?: string;
    estimating: boolean;
    getEstimate: (...args: any[]) => any;
    guestName?: string;
    guestPhone?: string;
    handleDropoffInput: (...args: any[]) => any;
    handlePickupInput: (...args: any[]) => any;
    isBn: any;
    isLoggedIn?: boolean;
    onOpenSchoolPortal?: () => void;
    paymentMethod: "cash" | "wallet" | "bkash" | "card";
    pickup: [number, number] | null;
    pickupAddress: string;
    pickupSuggestions: LocationSuggestion[];
    pinMode: "pickup" | "dropoff";
    requestRide: (...args: any[]) => any;
    selectDropoffSuggestion: (...args: any[]) => any;
    selectPickupSuggestion: (...args: any[]) => any;
    vehicleType: string;
  }

  let {
    booking,
    dropoff,
    dropoffAddress = $bindable(),
    dropoffSuggestions,
    estimate,
    estimateError = '',
    estimating,
    getEstimate,
    guestName = $bindable(),
    guestPhone = $bindable(),
    handleDropoffInput,
    handlePickupInput,
    isBn,
    isLoggedIn = false,
    onOpenSchoolPortal,
    paymentMethod = $bindable(),
    pickup,
    pickupAddress = $bindable(),
    pickupSuggestions,
    pinMode = $bindable(),
    requestRide,
    selectDropoffSuggestion,
    selectPickupSuggestion,
    vehicleType = $bindable(),
  }: Props = $props();

  let isDropdownOpen = $state(false);
  const currentVehicle = $derived(VEHICLES.find((v) => v.id === vehicleType));
  const isMoreOptionSelected = $derived(MORE_VEHICLES.some((v) => v.id === vehicleType));

  // If user selected an option from the extra fleet, keep the drawer expanded
  $effect(() => {
    if (isMoreOptionSelected) {
      isDropdownOpen = true;
    }
  });
</script>

<!-- NEW RIDE BOOKING FORM -->
<div class="space-y-4">
  <div class="space-y-2.5">
    <div class="relative">
      <label
        for="ride-pickup"
        class="text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-1 uppercase tracking-wider"
      >
        {t('pickup_location_166')}
      </label>
      <input
        id="ride-pickup"
        bind:value={pickupAddress}
        onfocus={() => (pinMode = "pickup")}
        oninput={(e) => handlePickupInput(e.currentTarget.value)}
        onkeydown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            if (pickupSuggestions.length > 0) {
              selectPickupSuggestion(pickupSuggestions[0]);
            }
          }
        }}
        placeholder={getCountryPlaceholders(country.code, country.current).pickupExample}
        class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#00EB79] transition-all"
      />
      {#if pickupSuggestions.length > 0}
        <div
          class="absolute z-20 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-lg overflow-hidden max-h-48 overflow-y-auto"
        >
          {#each pickupSuggestions as item}
            <button
              type="button"
              onclick={() => selectPickupSuggestion(item)}
              class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/5 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200"
            >
              <MapPin class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
              <span class="truncate">{item.display_name}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <div class="relative">
      <label
        for="ride-dropoff"
        class="text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-1 uppercase tracking-wider"
      >
        {t('dropoff_destination')}
      </label>
      <input
        id="ride-dropoff"
        bind:value={dropoffAddress}
        onfocus={() => (pinMode = "dropoff")}
        oninput={(e) => handleDropoffInput(e.currentTarget.value)}
        onkeydown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            if (dropoffSuggestions.length > 0) {
              selectDropoffSuggestion(dropoffSuggestions[0]);
            }
          }
        }}
        placeholder={getCountryPlaceholders(country.code, country.current).dropoffExample}
        class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#00EB79] transition-all"
      />
      {#if dropoffSuggestions.length > 0}
        <div
          class="absolute z-20 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-lg overflow-hidden max-h-48 overflow-y-auto"
        >
          {#each dropoffSuggestions as item}
            <button
              type="button"
              onclick={() => selectDropoffSuggestion(item)}
              class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/5 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200"
            >
              <MapPin class="w-3.5 h-3.5 text-rose-500 shrink-0" />
              <span class="truncate">{item.display_name}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>

  <!-- Vehicle Selector -->
  <div>
    <div class="flex items-center justify-between mb-2">
      <p
        class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider"
      >
        {t('select_ride_class')}
      </p>
      <span
        class="text-[10px] font-semibold text-emerald-600 dark:text-[#00EB79]"
      >
        {currentVehicle ? (isBn ? currentVehicle.labelBn : currentVehicle.label) : ""}
      </span>
    </div>

    <!-- 4 Primary Visible Ride Cards (Bike, Comfort, Kids SafeRide, Max) -->
    <div class="grid grid-cols-2 gap-2 sm:gap-2.5">
      {#each PRIMARY_VEHICLES as v}
        {@const isSelected = vehicleType === v.id}
        <button
          type="button"
          onclick={() => {
            vehicleType = v.id;
            getEstimate();
          }}
          aria-pressed={isSelected}
          class="group relative p-2.5 sm:p-3 rounded-2xl border text-left transition-all duration-200 cursor-pointer flex flex-col justify-between min-h-[92px] sm:min-h-[100px] overflow-hidden {isSelected
            ? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] shadow-sm ring-1 ring-emerald-500/40 dark:ring-[#00EB79]/40'
            : 'bg-slate-50/80 dark:bg-white/5 border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25 hover:bg-slate-100 dark:hover:bg-white/10'}"
        >
          <div class="flex items-center justify-between w-full mb-1.5">
            <div class="w-11 h-7 sm:w-13 sm:h-8 rounded-lg overflow-hidden bg-slate-200 dark:bg-white/10 border border-slate-200/60 dark:border-white/15 shrink-0 shadow-xs">
              <img
                src={v.image}
                alt={v.label}
                loading="eager"
                decoding="async"
                onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
                class="w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-300"
              />
            </div>
            <div class="flex items-center gap-1.5">
              <v.icon
                class="w-4 h-4 transition-colors {isSelected
                  ? 'text-emerald-600 dark:text-[#00EB79]'
                  : 'text-slate-400 dark:text-slate-400 group-hover:text-slate-700 dark:group-hover:text-white'}"
              />
              {#if isSelected}
                <span
                  class="w-2 h-2 rounded-full bg-emerald-500 dark:bg-[#00EB79] animate-pulse"
                ></span>
              {/if}
            </div>
          </div>
          <div class="min-w-0">
            <div
              class="text-xs sm:text-[13px] font-black leading-tight truncate {isSelected
                ? 'text-emerald-950 dark:text-[#00EB79]'
                : 'text-slate-800 dark:text-slate-100 group-hover:text-slate-950 dark:group-hover:text-white'}"
            >
              {isBn ? v.labelBn : v.label}
            </div>
            <div
              class="text-[10px] sm:text-[11px] mt-0.5 leading-tight truncate {isSelected
                ? 'text-emerald-700 dark:text-[#8fb8a8] font-medium'
                : 'text-slate-500 dark:text-slate-400 group-hover:text-slate-600 dark:group-hover:text-slate-300'}"
            >
              {isBn ? v.descBn : v.desc}
            </div>
          </div>
        </button>
      {/each}
    </div>

    <!-- Toggle to expand/collapse additional ride classes INLINE in the exact same card format -->
    <div class="mt-2.5">
      <button
        type="button"
        onclick={() => (isDropdownOpen = !isDropdownOpen)}
        aria-expanded={isDropdownOpen}
        class="w-full flex items-center justify-between px-3.5 py-2.5 rounded-2xl border text-xs font-bold transition-all cursor-pointer {isMoreOptionSelected
          ? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] text-emerald-950 dark:text-[#00EB79] ring-1 ring-emerald-500/30 shadow-xs'
          : 'bg-slate-50/80 dark:bg-white/5 border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/20 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10'}"
      >
        <div class="flex items-center gap-2.5 min-w-0">
          <div
            class="w-6 h-6 rounded-lg flex items-center justify-center shrink-0 {isMoreOptionSelected
              ? 'bg-emerald-500/20 text-emerald-600 dark:text-[#00EB79]'
              : 'bg-slate-200/70 dark:bg-white/10 text-slate-500 dark:text-slate-400'}"
          >
            {#if isMoreOptionSelected && currentVehicle}
              <currentVehicle.icon class="w-3.5 h-3.5" />
            {:else}
              <Layers class="w-3.5 h-3.5" />
            {/if}
          </div>
          <div class="min-w-0 text-left">
            {#if isMoreOptionSelected && currentVehicle}
              <div class="text-[10px] text-emerald-600 dark:text-[#00EB79] uppercase font-extrabold tracking-wider leading-none">
                {t('ui_selected_class')}
              </div>
              <div class="text-xs font-black truncate text-slate-900 dark:text-white leading-tight mt-0.5">
                {isBn ? currentVehicle.labelBn : currentVehicle.label} <span class="font-normal text-slate-500 dark:text-slate-400 text-[11px]">({isBn ? currentVehicle.descBn : currentVehicle.desc})</span>
              </div>
            {:else}
              <div class="text-xs font-bold text-slate-700 dark:text-slate-200">
                {isDropdownOpen
                  ? (t('ui_hide_additional_classes'))
                  : (t('ui_more_ride_classes_executive_premier_max_ai'))}
              </div>
              <div class="text-[10px] text-slate-400 dark:text-slate-500 font-normal">
                {isDropdownOpen
                  ? (t('ui_tap_to_collapse_additional_cards'))
                  : (t('ui_tap_to_expand_4_more_fleet_cards_below'))}
              </div>
            {/if}
          </div>
        </div>
        <div class="flex items-center gap-2 shrink-0 ml-2">
          <span class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {isDropdownOpen ? (t('ui_collapse_2')) : '+4 ' + (t('more'))}
          </span>
          <ChevronDown
            class="w-4 h-4 text-slate-400 transition-transform duration-200 {isDropdownOpen
              ? 'rotate-180 text-emerald-600 dark:text-[#00EB79]'
              : ''}"
          />
        </div>
      </button>
    </div>

    <!-- Additional Ride Cards: Rendered INLINE in the exact same 2-column card design -->
    {#if isDropdownOpen}
      <div class="pt-2.5 space-y-2">
        <div class="flex items-center justify-between px-1">
          <span class="text-[10px] font-extrabold uppercase tracking-wider text-slate-400 dark:text-slate-500">
            {t('ui_additional_fleet_specialty_rides')}
          </span>
          <span class="text-[10px] text-emerald-600 dark:text-[#00EB79] font-bold">
            {MORE_VEHICLES.length} {t('ui_classes')}
          </span>
        </div>

        <div class="grid grid-cols-2 gap-2 sm:gap-2.5">
          {#each MORE_VEHICLES as v}
            {@const isSelected = vehicleType === v.id}
            <button
              type="button"
              onclick={() => {
                vehicleType = v.id;
                getEstimate();
              }}
              aria-pressed={isSelected}
              class="group relative p-2.5 sm:p-3 rounded-2xl border text-left transition-all duration-200 cursor-pointer flex flex-col justify-between min-h-[92px] sm:min-h-[100px] overflow-hidden {isSelected
                ? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] shadow-sm ring-1 ring-emerald-500/40 dark:ring-[#00EB79]/40'
                : 'bg-slate-50/80 dark:bg-white/5 border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25 hover:bg-slate-100 dark:hover:bg-white/10'}"
            >
              <div class="flex items-center justify-between w-full mb-1.5">
                <div class="w-11 h-7 sm:w-13 sm:h-8 rounded-lg overflow-hidden bg-slate-200 dark:bg-white/10 border border-slate-200/60 dark:border-white/15 shrink-0 shadow-xs">
                  <img
                    src={v.image}
                    alt={v.label}
                    class="w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-300"
                    loading="lazy"
                  />
                </div>
                <div class="flex items-center gap-1.5">
                  <v.icon
                    class="w-4 h-4 transition-colors {isSelected
                      ? 'text-emerald-600 dark:text-[#00EB79]'
                      : 'text-slate-400 dark:text-slate-400 group-hover:text-slate-700 dark:group-hover:text-white'}"
                  />
                  {#if isSelected}
                    <span
                      class="w-2 h-2 rounded-full bg-emerald-500 dark:bg-[#00EB79] animate-pulse"
                    ></span>
                  {/if}
                </div>
              </div>
              <div class="min-w-0">
                <div
                  class="text-xs sm:text-[13px] font-black leading-tight truncate {isSelected
                    ? 'text-emerald-950 dark:text-[#00EB79]'
                    : 'text-slate-800 dark:text-slate-100 group-hover:text-slate-950 dark:group-hover:text-white'}"
                >
                  {isBn ? v.labelBn : v.label}
                </div>
                <div
                  class="text-[10px] sm:text-[11px] mt-0.5 leading-tight truncate {isSelected
                    ? 'text-emerald-700 dark:text-[#8fb8a8] font-medium'
                    : 'text-slate-500 dark:text-slate-400 group-hover:text-slate-600 dark:group-hover:text-slate-300'}"
                >
                  {isBn ? v.descBn : v.desc}
                </div>
              </div>
            </button>
          {/each}
        </div>
      </div>
    {/if}

    <!-- Kids SafeRide Active Banner -->
    {#if vehicleType === 'kids'}
      <div class="mt-2.5 p-2.5 rounded-xl bg-emerald-500/10 dark:bg-[#00EB79]/10 border border-emerald-500/25 dark:border-[#00EB79]/30 flex items-center justify-between gap-2 text-xs">
        <div class="flex items-center gap-2 text-emerald-900 dark:text-[#00EB79] min-w-0">
          <ShieldCheck class="w-4 h-4 shrink-0 text-[#00EB79]" />
          <span class="text-[11px] font-bold leading-tight truncate">
            {t('ui_kids_saferide_secret_codeword_vetted_cared')}
          </span>
        </div>
        {#if onOpenSchoolPortal}
          <button
            type="button"
            onclick={onOpenSchoolPortal}
            class="px-2.5 py-1 rounded-lg bg-emerald-500/20 hover:bg-emerald-500/30 text-emerald-900 dark:text-[#00EB79] font-black text-[10px] shrink-0 transition-colors cursor-pointer"
          >
            {t('ui_school_studio')} →
          </button>
        {/if}
      </div>
    {/if}
  </div>

  <!-- Payment Method -->
  <div>
    <p
      class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-2"
    >
      {t('payment_method_167')}
    </p>
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
      {#each PAYMENT_METHODS as pm}
        {@const isSelected = paymentMethod === pm.id}
        <button
          type="button"
          onclick={() => {
            if (!isLoggedIn && pm.id === "wallet") {
              toast.info(
                t('login_required_to_pay_with_wallet_please_choose_ca'),
              );
              return;
            }
            paymentMethod = pm.id;
          }}
          aria-pressed={isSelected}
          class="py-2.5 px-2 rounded-xl border text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer transition-all {isSelected
            ? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] text-emerald-800 dark:text-[#00EB79] shadow-xs ring-1 ring-emerald-500/30 dark:ring-[#00EB79]/30'
            : 'bg-slate-50/80 dark:bg-white/5 border-slate-200 dark:border-white/10 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10 hover:text-slate-900 dark:hover:text-white'}"
        >
          <pm.icon
            class="w-3.5 h-3.5 shrink-0 {isSelected
              ? 'text-emerald-600 dark:text-[#00EB79]'
              : 'text-slate-500 dark:text-slate-400'}"
          />
          <span class="truncate">{isBn ? pm.labelBn : pm.label}</span>
        </button>
      {/each}
    </div>
  </div>

  <!-- Guest Rider Contact Info (Only for unauthenticated users) -->
  {#if !isLoggedIn}
    <div
      class="p-3.5 sm:p-4 rounded-2xl bg-emerald-500/5 dark:bg-white/5 border border-emerald-500/25 dark:border-white/10 space-y-2.5"
    >
      <div class="flex items-center justify-between">
        <p
          class="text-xs font-bold text-slate-900 dark:text-white flex items-center gap-1.5"
        >
          <User class="w-3.5 h-3.5 text-[#00EB79]" />
          <span
            >{t('rider_contact_guest_booking')}</span
          >
        </p>
        <span
          class="text-[10px] text-emerald-600 dark:text-emerald-400 font-bold bg-emerald-500/10 px-2 py-0.5 rounded-full"
        >
          {t('instant_guest_booking')}
        </span>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div>
          <label
            for="guest-phone"
            class="text-[10px] font-bold text-slate-600 dark:text-slate-400 block mb-1"
          >
            {t('mobile_number')}
          </label>
          <div class="relative">
            <Phone
              class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-3 pointer-events-none"
            />
            <input
              id="guest-phone"
              type="tel"
              bind:value={guestPhone}
              placeholder={country.current.config.phone_example || '01XXXXXXXXX'}
              class="w-full h-9 pl-8 pr-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
            />
          </div>
        </div>
        <div>
          <label
            for="guest-name"
            class="text-[10px] font-bold text-slate-600 dark:text-slate-400 block mb-1"
          >
            {t('your_name_optional')}
          </label>
          <input
            id="guest-name"
            type="text"
            bind:value={guestName}
            placeholder={t('eg_rahim')}
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
          />
        </div>
      </div>
      <p class="text-[10px] text-slate-500 dark:text-slate-400 leading-tight">
        {t('required_for_driver_coordination_and_your_4digit_t')}
      </p>
    </div>
  {/if}

  <!-- Fare Estimate Card -->
  {#if estimate}
    <div
      class="p-4 rounded-2xl bg-[#00EB79]/10 border border-[#00EB79]/35 flex items-center justify-between gap-3"
    >
      <div class="min-w-0">
        <p class="text-xs font-bold text-slate-800 dark:text-white">
          {t('upfront_fare')}
        </p>
        <p
          class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 mt-0.5 flex-wrap"
        >
          <Clock class="w-3 h-3 shrink-0" />
          <span
            >{estimate.estimated_minutes} min · {(
              estimate.distance_km || 0
            ).toFixed(1)} km</span
          >
          {#if estimate.surge_multiplier > 1}
            <span class="text-amber-500 font-bold"
              >· {estimate.surge_multiplier}x peak</span
            >
          {/if}
        </p>
      </div>
      <div
        class="text-2xl font-black text-emerald-600 dark:text-[#00EB79] font-mono shrink-0"
      >
        {i18n.formatPrice((estimate.total_fare || 0) / 100, 'BDT')}
      </div>
    </div>
  {:else}
    {#if pickup && dropoff && estimateError && !estimating}
      <div
        class="p-3.5 rounded-2xl bg-amber-500/10 border border-amber-500/30 text-xs text-amber-800 dark:text-amber-300 space-y-1"
      >
        <p class="font-bold">Could not calculate upfront fare</p>
        <p class="text-[11px] opacity-90">{estimateError}</p>
      </div>
    {:else if !pickup && !dropoff}
      <div
        class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/80 dark:border-white/10 text-center space-y-1"
      >
        <p
          class="text-xs font-bold text-slate-700 dark:text-slate-200 flex items-center justify-center gap-1.5"
        >
          <MapPin class="w-3.5 h-3.5 text-emerald-500" />
          <span
            >{t('select_pickup_destination')}</span
          >
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400">
          {t('upfront_fare_will_appear_once_both_locations_are_c')}
        </p>
      </div>
    {:else if pickup && !dropoff}
      <div
        class="p-3.5 rounded-2xl bg-amber-500/10 border border-amber-500/30 flex items-center gap-2.5 text-xs text-amber-800 dark:text-amber-300"
      >
        <MapPin class="w-4 h-4 text-amber-500 shrink-0" />
        <span
          >{t('pickup_set_now_enter_your_dropoff_destination')}</span
        >
      </div>
    {:else if !pickup && dropoff}
      <div
        class="p-3.5 rounded-2xl bg-emerald-500/10 border border-emerald-500/30 flex items-center gap-2.5 text-xs text-emerald-800 dark:text-emerald-300"
      >
        <MapPin class="w-4 h-4 text-emerald-500 shrink-0" />
        <span
          >{t('destination_set_now_set_your_pickup_location')}</span
        >
      </div>
    {/if}
  {/if}

  <div class="flex flex-col sm:flex-row gap-2 pt-1">
    {#if estimate}
      <Button
        variant="outline"
        onclick={getEstimate}
        disabled={estimating || booking}
        class="flex-1 h-11 rounded-2xl text-xs font-bold border-slate-300 dark:border-white/10 bg-white dark:bg-white/5 text-slate-900 dark:text-white hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer shadow-xs"
      >
        {estimating
          ? t('calculating_fare')
          : t('refresh_fare')}
      </Button>
    {/if}
    <Button
      onclick={requestRide}
      disabled={booking || !pickup || !dropoff || !estimate}
      class="flex-1 h-11 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-black cursor-pointer shadow-sm hover:shadow disabled:opacity-50 disabled:cursor-not-allowed"
    >
      {#if booking}
        {t('booking_158')}
      {:else if !pickup || !dropoff}
        {t('set_pickup_destination')}
      {:else if estimating}
        {t('calculating_fare')}
      {:else}
        {t('confirm_ride')}
      {/if}
    </Button>
  </div>
</div>
