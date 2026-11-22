<script lang="ts">
  import { Car, Package, UtensilsCrossed } from "lucide-svelte";
  import { formatNumber, i18n } from "$lib/i18n/index.svelte.js";
  import type { Order } from "../_lib/types";

  interface Props {
    activeInProgressOrders: any;
    availableOrders: Order[];
    jobTab: 'food' | 'parcel';
    parcelCounts: any;
    activeRide?: any;
  }

  let {
    activeInProgressOrders,
    availableOrders,
    jobTab = $bindable(),
    parcelCounts,
    activeRide = null,
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 2.5 JOB TYPE SWITCHER (Food Delivery vs Parcel / Express Pickup) -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="flex items-center gap-2 flex-wrap">
		<button
			type="button"
			onclick={() => (jobTab = 'food')}
			class="px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'food'
				? 'bg-[#5B4DFF] text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<UtensilsCrossed class="w-4 h-4" />
			<span>{i18n.isBangla ? 'ফুড ও স্টোর অর্ডার' : 'Food & Store Orders'} ({formatNumber(availableOrders.length + activeInProgressOrders.length)})</span>
		</button>
		<button
			type="button"
			onclick={() => (jobTab = 'parcel')}
			class="px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {jobTab === 'parcel'
				? 'bg-emerald-600 text-white shadow-sm'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<Package class="w-4 h-4" />
			<span>{i18n.isBangla ? 'পার্সেল ও এক্সপ্রেস পিকআপ' : 'Parcel & Express Pickup'} ({formatNumber(parcelCounts.active + parcelCounts.available)})</span>
		</button>
		<a
			href="/rider/rides"
			class="px-4 py-2.5 rounded-2xl text-xs font-black flex items-center gap-2 transition-all cursor-pointer {activeRide
				? 'bg-indigo-50 border border-indigo-400 text-indigo-700 shadow-xs'
				: 'bg-white text-slate-700 border border-slate-200/80 hover:bg-slate-50'}"
		>
			<Car class="w-4 h-4 text-indigo-600" />
			<span>{i18n.isBangla ? 'রাইড হেইলিং' : 'Ride Hailing'}</span>
			{#if activeRide}
				<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-black bg-indigo-600 text-white">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse"></span>
					{i18n.isBangla ? '১ সক্রিয়' : '1 Active'}
				</span>
			{/if}
		</a>
	</div>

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
						{i18n.isBangla ? 'পিকআপ PIN বা ডেলিভারি OTP ভেরিফাই করে ট্রিপ সম্পন্ন করতে পার্সেল প্যানেলে যান।' : 'Open the parcel panel to verify pickup PIN or delivery OTP.'}
					</p>
				</div>
			</div>
			<button
				type="button"
				onclick={() => (jobTab = 'parcel')}
				class="px-3.5 py-1.5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold shrink-0 cursor-pointer shadow-xs transition-colors"
			>
				{i18n.isBangla ? 'পার্সেল দেখুন →' : 'View Parcel →'}
			</button>
		</div>
	{/if}
