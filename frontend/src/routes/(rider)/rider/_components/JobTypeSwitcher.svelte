<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Car, Package, UtensilsCrossed } from "lucide-svelte";
  import { formatNumber, i18n } from "$lib/i18n/index.svelte.js";
  import type { Order } from "../_lib/types";

  interface Props {
    activeInProgressOrders: any;
    availableOrders: Order[];
    jobTab: 'food' | 'parcel';
    parcelCounts: any;
    activeRide?: any;
    availableRidesCount?: number;
  }

  let {
    activeInProgressOrders,
    availableOrders,
    jobTab = $bindable(),
    parcelCounts,
    activeRide = null,
    availableRidesCount = 0,
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 2.5 JOB TYPE SWITCHER (Food Delivery vs Parcel / Express Pickup) -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="flex items-center gap-2 overflow-x-auto pb-1 scrollbar-none sm:flex-wrap">
		<button
			type="button"
			onclick={() => (jobTab = 'food')}
			class="shrink-0 whitespace-nowrap px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'food'
				? 'bg-[#5B4DFF] text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<UtensilsCrossed class="w-4 h-4" />
			<span>{t('food_store_orders')} ({formatNumber(availableOrders.length + activeInProgressOrders.length)})</span>
		</button>
		<button
			type="button"
			onclick={() => (jobTab = 'parcel')}
			class="shrink-0 whitespace-nowrap px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'parcel'
				? 'bg-emerald-600 text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<Package class="w-4 h-4" />
			<span>{t('parcel_express_pickup')} ({formatNumber(parcelCounts.active + parcelCounts.available)})</span>
		</button>
		<a
			href="/rider/rides"
			class="shrink-0 whitespace-nowrap px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {activeRide
				? 'bg-indigo-50 border border-indigo-400 text-indigo-700 shadow-xs'
				: availableRidesCount > 0
				? 'bg-amber-50 border border-amber-300 text-amber-800 shadow-xs'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<Car class="w-4 h-4 {activeRide ? 'text-indigo-600' : availableRidesCount > 0 ? 'text-amber-600' : 'text-slate-600'}" />
			<span>{t('ride_hailing')}</span>
			{#if activeRide}
				<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-black bg-indigo-600 text-white">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
					{t('1_active')}
				</span>
			{:else if availableRidesCount > 0}
				<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-black bg-amber-500 text-white animate-bounce">
					{formatNumber(availableRidesCount)} {t('new')}
				</span>
			{/if}
		</a>
	</div>

	<!-- Incoming Ride Alert Banner when rides are waiting in queue -->
	{#if availableRidesCount > 0 && !activeRide}
		<div class="p-4 rounded-2xl bg-amber-50 border border-amber-300 flex items-center justify-between gap-3 shadow-xs">
			<div class="flex items-center gap-3">
				<span class="w-3 h-3 rounded-full bg-amber-500 animate-ping shrink-0"></span>
				<div>
					<p class="text-xs font-black text-amber-950">
						{i18n.isBangla ? `কাছেই ${formatNumber(availableRidesCount)}টি নতুন প্যাসেঞ্জার রাইড রিকোয়েস্ট এসেছে!` : `You have ${availableRidesCount} new passenger ride request nearby!`}
					</p>
					<p class="text-[11px] text-amber-800 mt-0.5">
						{i18n.isBangla ? 'প্যাসেঞ্জার পিকআপ করতে এখনই রাইড-হেইলিং প্যানেল খুলুন।' : 'Open the Ride Hailing panel to view and accept the ride.'}
					</p>
				</div>
			</div>
			<a
				href="/rider/rides"
				class="px-3.5 py-1.5 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold shrink-0 shadow-xs transition-colors"
			>
				{i18n.isBangla ? 'রাইড দেখুন →' : 'View Ride →'}
			</a>
		</div>
	{/if}

	<!-- Active Parcel Alert Banner when on Food tab -->
	{#if parcelCounts.active > 0 && jobTab !== 'parcel'}
		<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-300 flex items-center justify-between gap-3 shadow-xs">
			<div class="flex items-center gap-3">
				<span class="w-3 h-3 rounded-full bg-emerald-500 animate-ping shrink-0"></span>
				<div>
					<p class="text-xs font-black text-emerald-950">
						{i18n.isBangla ? `আপনার ${formatNumber(parcelCounts.active)}টি সক্রিয় পার্সেল ডেলিভারি চলছে!` : `You have ${parcelCounts.active} active parcel delivery!`}
					</p>
					<p class="text-[11px] text-emerald-700 mt-0.5">
						{t('open_the_parcel_panel_to_verify_pickup_pin_or_deli')}
					</p>
				</div>
			</div>
			<button
				type="button"
				onclick={() => (jobTab = 'parcel')}
				class="px-3.5 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shrink-0 cursor-pointer shadow-xs transition-colors"
			>
				{t('view_parcel')}
			</button>
		</div>
	{/if}
