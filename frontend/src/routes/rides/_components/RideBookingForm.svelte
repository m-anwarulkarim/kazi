<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Clock, MapPin, Phone, User } from "lucide-svelte";
  import { toast } from "svelte-sonner";
  import { PAYMENT_METHODS, VEHICLES, formatBDT } from "../_lib/ride-data";
  import type { LocationSuggestion, FareEstimate } from "../_lib/types";

  interface Props {
    booking: boolean;
    dropoff: [number, number] | null;
    dropoffAddress: string;
    dropoffSuggestions: LocationSuggestion[];
    estimate: FareEstimate | null;
    estimating: boolean;
    getEstimate: (...args: any[]) => any;
    guestName?: string;
    guestPhone?: string;
    handleDropoffInput: (...args: any[]) => any;
    handlePickupInput: (...args: any[]) => any;
    isBn: any;
    isLoggedIn?: boolean;
    paymentMethod: "cash" | "wallet" | "bkash";
    pickup: [number, number] | null;
    pickupAddress: string;
    pickupSuggestions: LocationSuggestion[];
    pinMode: "pickup" | "dropoff";
    requestRide: (...args: any[]) => any;
    selectDropoffSuggestion: (...args: any[]) => any;
    selectPickupSuggestion: (...args: any[]) => any;
    vehicleType: "bike" | "car" | "premium" | "shuttle";
  }

  let {
    booking,
    dropoff,
    dropoffAddress = $bindable(),
    dropoffSuggestions,
    estimate,
    estimating,
    getEstimate,
    guestName = $bindable(""),
    guestPhone = $bindable(""),
    handleDropoffInput,
    handlePickupInput,
    isBn,
    isLoggedIn = false,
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
</script>

<!-- NEW RIDE BOOKING FORM -->
<div class="space-y-4">
  <div class="space-y-2.5">
    <div class="relative">
      <label
        for="ride-pickup"
        class="text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-1 uppercase tracking-wider"
      >
        {isBn ? "পিকআপ ঠিকানা" : "Pickup location"}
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
        placeholder={isBn
          ? "পিকআপ ঠিকানা লিখুন (যেমন: ধানমন্ডি ২৭)"
          : "Enter pickup location (e.g. Dhanmondi 27)"}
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
        {isBn ? "গন্তব্যের ঠিকানা" : "Dropoff destination"}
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
        placeholder={isBn
          ? "গন্তব্যের ঠিকানা লিখুন (যেমন: গুলশান ১, বনানী ১১)"
          : "Enter destination (e.g. Gulshan 1, Banani 11)"}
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
        {isBn ? "যানবাহন নির্বাচন করুন" : "Select ride class"}
      </p>
      <span
        class="text-[10px] font-semibold text-emerald-600 dark:text-[#00EB79]"
      >
        {VEHICLES.find((v) => v.id === vehicleType)?.[
          isBn ? "label" : "labelEn"
        ] || ""}
      </span>
    </div>
    <div class="grid grid-cols-2 gap-2 sm:gap-2.5">
      {#each VEHICLES as v}
        {@const isSelected = vehicleType === v.id}
        <button
          type="button"
          onclick={() => {
            vehicleType = v.id;
            getEstimate();
          }}
          aria-pressed={isSelected}
          class="group relative p-2.5 sm:p-3 rounded-2xl border text-left transition-all duration-200 cursor-pointer flex flex-col justify-between min-h-[76px] sm:min-h-[82px] {isSelected
            ? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] shadow-sm ring-1 ring-emerald-500/40 dark:ring-[#00EB79]/40'
            : 'bg-slate-50/80 dark:bg-white/5 border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25 hover:bg-slate-100 dark:hover:bg-white/10'}"
        >
          <div class="flex items-center justify-between w-full mb-1">
            <v.icon
              class="w-5 h-5 transition-colors {isSelected
                ? 'text-emerald-600 dark:text-[#00EB79]'
                : 'text-slate-500 dark:text-slate-300 group-hover:text-slate-800 dark:group-hover:text-white'}"
            />
            {#if isSelected}
              <span
                class="w-2 h-2 rounded-full bg-emerald-500 dark:bg-[#00EB79] animate-pulse"
              ></span>
            {/if}
          </div>
          <div class="min-w-0">
            <div
              class="text-xs sm:text-[13px] font-black leading-tight truncate {isSelected
                ? 'text-emerald-900 dark:text-[#00EB79]'
                : 'text-slate-800 dark:text-slate-100 group-hover:text-slate-950 dark:group-hover:text-white'}"
            >
              {isBn ? v.label : v.labelEn}
            </div>
            <div
              class="text-[10px] sm:text-[11px] mt-0.5 leading-tight truncate {isSelected
                ? 'text-emerald-700 dark:text-[#8fb8a8] font-medium'
                : 'text-slate-500 dark:text-slate-400 group-hover:text-slate-600 dark:group-hover:text-slate-300'}"
            >
              {isBn ? v.desc : v.descEn}
            </div>
          </div>
        </button>
      {/each}
    </div>
  </div>

  <!-- Payment Method -->
  <div>
    <p
      class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-2"
    >
      {isBn ? "পেমেন্ট মেথড" : "Payment method"}
    </p>
    <div class="grid grid-cols-3 gap-2">
      {#each PAYMENT_METHODS as pm}
        {@const isSelected = paymentMethod === pm.id}
        <button
          type="button"
          onclick={() => {
            if (!isLoggedIn && pm.id === "wallet") {
              toast.info(
                isBn
                  ? "ওয়ালেটে টাকা দিয়ে বুক করতে লগইন প্রয়োজন, ক্যাশ বা বিকাশ নির্বাচন করুন"
                  : "Login required to pay with Wallet. Please choose Cash or bKash",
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
          <span class="truncate">{isBn ? pm.label : pm.labelEn}</span>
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
            >{isBn
              ? "রাইডারের তথ্য (গেস্ট বুকিং)"
              : "Rider Contact (Guest Booking)"}</span
          >
        </p>
        <span
          class="text-[10px] text-emerald-600 dark:text-emerald-400 font-bold bg-emerald-500/10 px-2 py-0.5 rounded-full"
        >
          {isBn ? "লগইন ছাড়াই বুকিং" : "Instant Guest Booking"}
        </span>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <div>
          <label
            for="guest-phone"
            class="text-[10px] font-bold text-slate-600 dark:text-slate-400 block mb-1"
          >
            {isBn ? "মোবাইল নম্বর *" : "Mobile Number *"}
          </label>
          <div class="relative">
            <Phone
              class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-3 pointer-events-none"
            />
            <input
              id="guest-phone"
              type="tel"
              bind:value={guestPhone}
              placeholder="01XXXXXXXXX"
              class="w-full h-9 pl-8 pr-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs font-mono focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
            />
          </div>
        </div>
        <div>
          <label
            for="guest-name"
            class="text-[10px] font-bold text-slate-600 dark:text-slate-400 block mb-1"
          >
            {isBn ? "আপনার নাম (ঐচ্ছিক)" : "Your Name (Optional)"}
          </label>
          <input
            id="guest-name"
            type="text"
            bind:value={guestName}
            placeholder={isBn ? "যেমন: রহিম" : "e.g. Rahim"}
            class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
          />
        </div>
      </div>
      <p class="text-[10px] text-slate-500 dark:text-slate-400 leading-tight">
        {isBn
          ? "ড্রাইভারের কল ও ট্রিপ শুরুর ৪-সংখ্যার পিন (PIN) পাওয়ার জন্য মোবাইল নম্বরটি আবশ্যক।"
          : "Required for driver coordination and your 4-digit trip start PIN."}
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
          {isBn ? "আনুমানিক ভাড়া" : "Upfront Fare"}
        </p>
        <p
          class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 mt-0.5 flex-wrap"
        >
          <Clock class="w-3 h-3 shrink-0" />
          <span
            >{estimate.estimated_minutes} মি. · {(
              estimate.distance_km || 0
            ).toFixed(1)} কিমি</span
          >
          {#if estimate.surge_multiplier > 1}
            <span class="text-amber-500 font-bold"
              >· {estimate.surge_multiplier}x পিক</span
            >
          {/if}
        </p>
      </div>
      <div
        class="text-2xl font-black text-emerald-600 dark:text-[#00EB79] font-mono shrink-0"
      >
        {formatBDT(estimate.total_fare)}
      </div>
    </div>
  {:else}
    {#if !pickup && !dropoff}
      <div
        class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/80 dark:border-white/10 text-center space-y-1"
      >
        <p
          class="text-xs font-bold text-slate-700 dark:text-slate-200 flex items-center justify-center gap-1.5"
        >
          <MapPin class="w-3.5 h-3.5 text-emerald-500" />
          <span
            >{isBn
              ? "পিকআপ ও গন্তব্য নির্ধারণ করুন"
              : "Select Pickup & Destination"}</span
          >
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400">
          {isBn
            ? "পিকআপ ও গন্তব্য উভয়টি নির্বাচন করার পর স্বচ্ছ অগ্রিম ভাড়া দেখতে পাবেন।"
            : "Upfront fare will appear once both locations are chosen."}
        </p>
      </div>
    {:else if pickup && !dropoff}
      <div
        class="p-3.5 rounded-2xl bg-amber-500/10 border border-amber-500/30 flex items-center gap-2.5 text-xs text-amber-800 dark:text-amber-300"
      >
        <MapPin class="w-4 h-4 text-amber-500 shrink-0" />
        <span
          >{isBn
            ? "পিকআপ নির্ধারিত হয়েছে। এবার কোথায় যাবেন (গন্তব্য) লিখুন।"
            : "Pickup set. Now enter your dropoff destination."}</span
        >
      </div>
    {:else if !pickup && dropoff}
      <div
        class="p-3.5 rounded-2xl bg-emerald-500/10 border border-emerald-500/30 flex items-center gap-2.5 text-xs text-emerald-800 dark:text-emerald-300"
      >
        <MapPin class="w-4 h-4 text-emerald-500 shrink-0" />
        <span
          >{isBn
            ? "গন্তব্য নির্ধারিত হয়েছে। কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।"
            : "Destination set. Now set your pickup location."}</span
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
        class="flex-1 h-11 rounded-2xl text-xs font-bold border-slate-200 dark:border-white/10 dark:text-white hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer"
      >
        {estimating
          ? isBn
            ? "হিসাব হচ্ছে..."
            : "Calculating..."
          : isBn
            ? "ভাড়া রিফ্রেশ"
            : "Refresh Fare"}
      </Button>
    {/if}
    <Button
      onclick={requestRide}
      disabled={booking || !pickup || !dropoff || !estimate}
      class="flex-1 h-11 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-black cursor-pointer shadow-sm hover:shadow disabled:opacity-50 disabled:cursor-not-allowed"
    >
      {#if booking}
        {isBn ? "বুকিং হচ্ছে..." : "Booking..."}
      {:else if !pickup || !dropoff}
        {isBn ? "পিকআপ ও গন্তব্য নির্ধারণ করুন" : "Set Pickup & Destination"}
      {:else if estimating}
        {isBn ? "ভাড়া হিসাব হচ্ছে..." : "Calculating Fare..."}
      {:else}
        {isBn ? "রাইড কনফার্ম করুন" : "Confirm Ride"}
      {/if}
    </Button>
  </div>
</div>
