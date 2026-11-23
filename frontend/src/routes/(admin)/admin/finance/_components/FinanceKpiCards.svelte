<script lang="ts">
	import { Wallet, TrendingUp, Banknote, Bike, Store, Receipt } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { formatTaka } from '../helpers';

	let { summary, settlements, cashouts, ledger, loading, activeTab, statusFilter, loadFinance, pendingSettlementCount, pendingCashoutCount, totalPaidOutCombined, jumpTo } = $props();
</script>

{#if loading && !summary}
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-3.5">
		{#each [1, 2, 3, 4, 5, 6] as i (i)}
			<div
				class="h-28 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse"
			>
				<div class="h-3 w-24 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
				<div class="h-7 w-28 bg-slate-200 dark:bg-slate-800 rounded mb-2"></div>
				<div class="h-2.5 w-20 bg-slate-100 dark:bg-slate-800/70 rounded"></div>
			</div>
		{/each}
	</div>
{:else}
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-3.5">
		<!-- 1. Total Delivered GMV -->
		<button
			type="button"
			onclick={() => jumpTo('ledger', 'all')}
			class="text-left group rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs hover:shadow-md hover:border-slate-300 dark:hover:border-slate-700 transition-all cursor-pointer"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
					{i18n.isBangla ? 'মোট ডেলিভার্ড GMV' : 'Total Delivered GMV'}
				</span>
				<TrendingUp class="w-4 h-4 text-slate-400 dark:text-slate-500 group-hover:text-[#5B4DFF] transition-colors" />
			</div>
			<p class="text-xl font-black text-slate-900 dark:text-white mt-2 tracking-tight">
				{formatTaka(summary?.total_gmv)}
			</p>
			<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla ? `${(summary?.completed_orders || 0).toLocaleString()}টি সম্পন্ন অর্ডার` : `${(summary?.completed_orders || 0).toLocaleString()} completed orders`}
			</p>
		</button>

		<!-- 2. Total Commission -->
		<button
			type="button"
			onclick={() => jumpTo('ledger', 'all')}
			class="text-left group rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 shadow-xs hover:shadow-md hover:border-emerald-300 dark:hover:border-emerald-500/40 transition-all cursor-pointer {activeTab ===
			'ledger'
				? 'ring-2 ring-emerald-500/40'
				: ''}"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-emerald-700 dark:text-emerald-300">
					{i18n.isBangla ? 'মোট কমিশন আয়' : 'Total Commission'}
				</span>
				<Receipt class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
			</div>
			<p class="text-xl font-black text-emerald-700 dark:text-emerald-300 mt-2 tracking-tight">
				{formatTaka(summary?.total_commission)}
			</p>
			<p class="text-[11px] text-emerald-600/90 dark:text-emerald-400/80 mt-1">
				{i18n.isBangla ? 'কমিশন লেজার দেখুন →' : 'View Commission Ledger →'}
			</p>
		</button>

		<!-- 3. Pending Merchant Settlements -->
		<button
			type="button"
			onclick={() => jumpTo('settlements', 'pending')}
			class="text-left group rounded-2xl border border-amber-200/80 dark:border-amber-500/25 bg-amber-50/50 dark:bg-amber-500/10 p-4 shadow-xs hover:shadow-md hover:border-amber-300 dark:hover:border-amber-500/40 transition-all cursor-pointer {activeTab ===
				'settlements' && statusFilter === 'pending'
				? 'ring-2 ring-amber-500/40'
				: ''}"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-amber-800 dark:text-amber-300">
					{i18n.isBangla ? 'পেন্ডিং মার্চেন্ট সেটেলমেন্ট' : 'Pending Merchant Payouts'}
				</span>
				<Store class="w-4 h-4 text-amber-600 dark:text-amber-400" />
			</div>
			<p class="text-xl font-black text-amber-700 dark:text-amber-300 mt-2 tracking-tight">
				{formatTaka(summary?.pending_settlements)}
			</p>
			<p class="text-[11px] font-semibold text-amber-700/90 dark:text-amber-400/80 mt-1">
				{i18n.isBangla ? `${pendingSettlementCount}টি রিকোয়েস্ট অপেক্ষমাণ` : `${pendingSettlementCount} request(s) awaiting`}
			</p>
		</button>

		<!-- 4. Pending Driver Cashouts -->
		<button
			type="button"
			onclick={() => jumpTo('cashouts', 'pending')}
			class="text-left group rounded-2xl border border-orange-200/80 dark:border-orange-500/25 bg-orange-50/50 dark:bg-orange-500/10 p-4 shadow-xs hover:shadow-md hover:border-orange-300 dark:hover:border-orange-500/40 transition-all cursor-pointer {activeTab ===
				'cashouts' && statusFilter === 'pending'
				? 'ring-2 ring-orange-500/40'
				: ''}"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-orange-800 dark:text-orange-300">
					{i18n.isBangla ? 'পেন্ডিং রাইডার ক্যাশআউট' : 'Pending Rider Cashouts'}
				</span>
				<Bike class="w-4 h-4 text-orange-600 dark:text-orange-400" />
			</div>
			<p class="text-xl font-black text-orange-700 dark:text-orange-300 mt-2 tracking-tight">
				{formatTaka(summary?.pending_driver_cashouts)}
			</p>
			<p class="text-[11px] font-semibold text-orange-700/90 dark:text-orange-400/80 mt-1">
				{i18n.isBangla ? `${pendingCashoutCount}টি ক্যাশআউট অপেক্ষমাণ` : `${pendingCashoutCount} cashout(s) awaiting`}
			</p>
		</button>

		<!-- 5. Total Paid Out (Merchant + Rider) -->
		<button
			type="button"
			onclick={() => jumpTo('settlements', 'completed')}
			class="text-left group rounded-2xl border border-sky-200/80 dark:border-sky-500/25 bg-sky-50/40 dark:bg-sky-500/10 p-4 shadow-xs hover:shadow-md hover:border-sky-300 dark:hover:border-sky-500/40 transition-all cursor-pointer"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-sky-800 dark:text-sky-300">
					{i18n.isBangla ? 'মোট পরিশোধিত' : 'Total Paid Out'}
				</span>
				<Banknote class="w-4 h-4 text-sky-600 dark:text-sky-400" />
			</div>
			<p class="text-xl font-black text-sky-700 dark:text-sky-300 mt-2 tracking-tight">
				{formatTaka(totalPaidOutCombined)}
			</p>
			<p class="text-[10px] text-sky-700/80 dark:text-sky-400/80 mt-1 truncate">
				{i18n.isBangla ? `মার্চেন্ট ${formatTaka(summary?.total_paid_out)} · রাইডার ${formatTaka(summary?.total_driver_paid_out)}` : `Merchants ${formatTaka(summary?.total_paid_out)} · Riders ${formatTaka(summary?.total_driver_paid_out)}`}
			</p>
		</button>

		<!-- 6. Customer Wallet Float -->
		<button
			type="button"
			onclick={() => loadFinance()}
			class="text-left group rounded-2xl border border-violet-200/80 dark:border-violet-500/25 bg-violet-50/40 dark:bg-violet-500/10 p-4 shadow-xs hover:shadow-md hover:border-violet-300 dark:hover:border-violet-500/40 transition-all cursor-pointer"
		>
			<div class="flex items-center justify-between gap-2">
				<span class="text-[11px] font-semibold text-violet-800 dark:text-violet-300">
					{i18n.isBangla ? 'কাস্টমার ওয়ালেট ফ্লোট' : 'Customer Wallet Float'}
				</span>
				<Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
			</div>
			<p class="text-xl font-black text-[#5B4DFF] dark:text-violet-300 mt-2 tracking-tight">
				{formatTaka(summary?.wallet_float)}
			</p>
			<p class="text-[11px] text-violet-700/80 dark:text-violet-400/80 mt-1">
				{i18n.isBangla ? 'প্ল্যাটফর্ম ওয়ালেট ব্যালেন্স' : 'Platform wallet escrow balance'}
			</p>
		</button>
	</div>
{/if}
