<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import CashInHand from '$lib/components/rider/cash-in-hand.svelte';
	import { toast } from 'svelte-sonner';
	import {
		DollarSign,
		TrendingUp,
		CheckCircle2,
		Wallet,
		Download,
		MapPin,
		RefreshCw,
		ArrowUpRight,
		Settings,
		AlertCircle,
		Clock,
		ReceiptText,
		PackageCheck,
		Sparkles,
		Gift,
		Flame,
		Building2,
		Smartphone,
		Coins
	} from 'lucide-svelte';

	interface EarningsSummary {
		today_earnings: number;
		today_deliveries: number;
		today_tips: number;
		week_earnings: number;
		week_deliveries: number;
		month_earnings: number;
		month_deliveries: number;
		pending_payout: number;
	}

	interface DriverEarningEntry {
		id: string;
		driver_id?: string;
		order_id?: string;
		type?: string;
		category?: string;
		amount: number;
		surge_bonus?: number;
		currency?: string;
		description?: string;
		reference?: string;
		address?: string;
		period_date: string;
		created_at: string;
	}

	type EarningsLedgerPayload =
		| DriverEarningEntry[]
		| { items?: DriverEarningEntry[]; total?: number; total_amount?: number };

	interface DeliveryOrder {
		id: string;
		order_number: string;
		delivery_address: string;
		delivery_fee?: number;
		tip_amount?: number;
		grand_total?: number;
		total_amount?: number;
		delivered_at?: string;
		updated_at: string;
	}

	interface DriverPayoutAccount {
		default_method?: string;
		bkash_number?: string;
		nagad_number?: string;
		rocket_number?: string;
		bank_name?: string;
		bank_branch?: string;
		bank_account_number?: string;
		bank_account_name?: string;
		routing_number?: string;
	}

	interface CashoutSummary {
		available_balance: number;
		pending_cashouts: number;
		total_cashed_out: number;
		wallet_balance?: number;
		cash_held?: number;
		saved_payout_account?: DriverPayoutAccount;
	}

	type ActiveTab = 'ledger' | 'deliveries';
	type LedgerFilter = 'all' | 'delivery' | 'tip' | 'incentive' | 'bonus';

	let earnings = $state<EarningsSummary | null>(null);
	let ledger = $state<DriverEarningEntry[]>([]);
	let deliveries = $state<DeliveryOrder[]>([]);
	let payoutAccount = $state<DriverPayoutAccount | null>(null);
	let cashoutSummary = $state<CashoutSummary | null>(null);

	let loading = $state(true);
	let refreshing = $state(false);
	let loadError = $state<string | null>(null);

	let activeTab = $state<ActiveTab>('ledger');
	let ledgerFilter = $state<LedgerFilter>('all');

	const availableBalance = $derived(
		cashoutSummary?.available_balance ?? earnings?.pending_payout ?? 0
	);
	const pendingCashouts = $derived(cashoutSummary?.pending_cashouts ?? 0);
	const walletBalance = $derived(cashoutSummary?.wallet_balance ?? 0);
	const cashHeld = $derived(cashoutSummary?.cash_held ?? 0);
	let cashCard = $state<{ refresh: () => Promise<void> } | undefined>();

	const breakdown = $derived.by(() => {
		let trip = 0;
		let tips = 0;
		let bonus = 0;
		for (const e of ledger) {
			const t = e.type ?? '';
			const amt = e.amount ?? 0;
			if (t === 'tip') tips += amt;
			else if (t === 'incentive' || t === 'referral' || t.endsWith('_bonus')) bonus += amt;
			else trip += amt;
		}
		return { trip, tips, bonus, total: trip + tips + bonus };
	});
	const resolvedPayoutAccount = $derived(
		payoutAccount ?? cashoutSummary?.saved_payout_account ?? null
	);

	function formatTaka(paisaAmount: number): string {
		const taka = (paisaAmount || 0) / 100;
		return (
			'৳' +
			taka.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
				minimumFractionDigits: 0,
				maximumFractionDigits: 2
			})
		);
	}

	function formatDateTime(iso?: string): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return iso;
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			dateStyle: 'medium',
			timeStyle: 'short'
		});
	}

	function getDeliveryEarning(d: DeliveryOrder) {
		const rawFee = d.delivery_fee ?? 0;
		const isEstimated = rawFee <= 0;
		const baseFee = Math.max(rawFee, 8000);
		const tip = d.tip_amount ?? 0;
		return {
			total: baseFee + tip,
			baseFee,
			tip,
			isEstimated
		};
	}

	const payoutDisplay = $derived.by(() => {
		const acc = resolvedPayoutAccount;
		const bn = i18n.isBangla;

		const empty = {
			configured: false,
			method: '',
			methodLabel: bn ? 'পেআউট অ্যাকাউন্ট সেট করা নেই' : 'No Payout Account Configured',
			accountDetail: '',
			iconBg:
				'bg-amber-50 dark:bg-amber-950/40 border-amber-200 dark:border-amber-800/60 text-amber-600 dark:text-amber-400',
			kind: 'none' as 'mfs' | 'bank' | 'wallet' | 'none'
		};

		if (!acc) return empty;

		const methodOrder = [
			acc.default_method,
			acc.bkash_number ? 'bkash' : '',
			acc.nagad_number ? 'nagad' : '',
			acc.rocket_number ? 'rocket' : '',
			acc.bank_account_number ? 'bank' : ''
		].filter(Boolean) as string[];

		for (const m of methodOrder) {
			if (m === 'bkash' && acc.bkash_number?.trim()) {
				return {
					configured: true,
					method: 'bkash',
					methodLabel: bn ? 'বিকাশ' : 'bKash',
					accountDetail: acc.bkash_number.trim(),
					iconBg:
						'bg-pink-50 dark:bg-pink-950/40 border-pink-200 dark:border-pink-800/60 text-pink-600 dark:text-pink-400',
					kind: 'mfs' as const
				};
			}
			if (m === 'nagad' && acc.nagad_number?.trim()) {
				return {
					configured: true,
					method: 'nagad',
					methodLabel: bn ? 'নগদ' : 'Nagad',
					accountDetail: acc.nagad_number.trim(),
					iconBg:
						'bg-orange-50 dark:bg-orange-950/40 border-orange-200 dark:border-orange-800/60 text-orange-600 dark:text-orange-400',
					kind: 'mfs' as const
				};
			}
			if (m === 'rocket' && acc.rocket_number?.trim()) {
				return {
					configured: true,
					method: 'rocket',
					methodLabel: bn ? 'রকেট' : 'Rocket',
					accountDetail: acc.rocket_number.trim(),
					iconBg:
						'bg-purple-50 dark:bg-purple-950/40 border-purple-200 dark:border-purple-800/60 text-purple-600 dark:text-purple-400',
					kind: 'mfs' as const
				};
			}
			if (m === 'bank' && acc.bank_account_number?.trim()) {
				const bankDetail = [acc.bank_name?.trim(), acc.bank_account_number.trim()]
					.filter(Boolean)
					.join(' • ');
				return {
					configured: true,
					method: 'bank',
					methodLabel: bn ? 'ব্যাংক অ্যাকাউন্ট' : 'Bank Account',
					accountDetail: bankDetail,
					iconBg:
						'bg-blue-50 dark:bg-blue-950/40 border-blue-200 dark:border-blue-800/60 text-blue-600 dark:text-blue-400',
					kind: 'bank' as const
				};
			}
			if (m === 'wallet') {
				return {
					configured: true,
					method: 'wallet',
					methodLabel: bn ? 'কাজী ওয়ালেট' : 'KAZI Wallet',
					accountDetail: bn
						? `ওয়ালেট ব্যালেন্স: ${formatTaka(walletBalance)}`
						: `Wallet Balance: ${formatTaka(walletBalance)}`,
					iconBg:
						'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 border-[#5B4DFF]/25 text-[#5B4DFF] dark:text-[#8A7FFF]',
					kind: 'wallet' as const
				};
			}
		}

		return empty;
	});

	const FILTER_CHIPS = $derived<{ value: LedgerFilter; label: string }[]>([
		{ value: 'all', label: i18n.isBangla ? 'সব' : 'All' },
		{ value: 'delivery', label: i18n.isBangla ? 'ডেলিভারি ও ট্রিপ' : 'Deliveries & Trips' },
		{ value: 'tip', label: i18n.isBangla ? 'টিপস' : 'Tips' },
		{ value: 'incentive', label: i18n.isBangla ? 'ইনসেন্টিভ বোনাস' : 'Incentive Bonus' },
		{ value: 'bonus', label: i18n.isBangla ? 'সার্জ/পিক বোনাস' : 'Surge / Peak Bonus' }
	]);

	const filteredLedger = $derived.by(() => {
		if (ledgerFilter === 'all') return ledger;
		return ledger.filter((entry) => {
			const t = (entry.type || 'delivery').toLowerCase();
			if (ledgerFilter === 'delivery') return t === 'delivery';
			if (ledgerFilter === 'tip') return t === 'tip';
			if (ledgerFilter === 'incentive') return t === 'incentive';
			if (ledgerFilter === 'bonus') return t === 'surge_bonus' || t === 'peak_bonus';
			return true;
		});
	});

	function getEntryMeta(type?: string) {
		const bn = i18n.isBangla;
		switch ((type || 'delivery').toLowerCase()) {
			case 'tip':
				return {
					label: bn ? 'টিপস' : 'Tip',
					fallbackDesc: bn ? 'গ্রাহকের বকশিশ (টিপ)' : 'Customer tip',
					badgeClass:
						'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800/60',
					icon: Coins
				};
			case 'incentive':
				return {
					label: bn ? 'ইনসেন্টিভ বোনাস' : 'Incentive Bonus',
					fallbackDesc: bn ? 'ইনসেন্টিভ টার্গেট পূরণ বোনাস' : 'Incentive target bonus',
					badgeClass:
						'bg-violet-50 text-violet-700 border-violet-200 dark:bg-violet-950/50 dark:text-violet-300 dark:border-violet-800/60',
					icon: Sparkles
				};
			case 'surge_bonus':
				return {
					label: bn ? 'সার্জ বোনাস' : 'Surge Bonus',
					fallbackDesc: bn ? 'হাই-ডিমান্ড সার্জ বোনাস' : 'High-demand surge bonus',
					badgeClass:
						'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-950/50 dark:text-orange-300 dark:border-orange-800/60',
					icon: Flame
				};
			case 'peak_bonus':
				return {
					label: bn ? 'পিক বোনাস' : 'Peak Bonus',
					fallbackDesc: bn ? 'পিক আওয়ার বোনাস' : 'Peak hour bonus',
					badgeClass:
						'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/50 dark:text-rose-300 dark:border-rose-800/60',
					icon: Flame
				};
			case 'referral':
				return {
					label: bn ? 'রেফারেল বোনাস' : 'Referral Bonus',
					fallbackDesc: bn ? 'রাইডার রেফারেল বোনাস' : 'Rider referral bonus',
					badgeClass:
						'bg-cyan-50 text-cyan-700 border-cyan-200 dark:bg-cyan-950/50 dark:text-cyan-300 dark:border-cyan-800/60',
					icon: Gift
				};
			case 'adjustment':
				return {
					label: bn ? 'সমন্বয়' : 'Adjustment',
					fallbackDesc: bn ? 'অ্যাকাউন্ট সমন্বয়' : 'Account adjustment',
					badgeClass:
						'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700',
					icon: ReceiptText
				};
			default:
				return {
					label: bn ? 'ডেলিভারি ও ট্রিপ' : 'Delivery & Trip',
					fallbackDesc: bn ? 'ডেলিভারি / ট্রিপ উপার্জন' : 'Delivery / trip earning',
					badgeClass:
						'bg-indigo-50 text-[#5B4DFF] border-indigo-200 dark:bg-indigo-950/50 dark:text-indigo-300 dark:border-indigo-800/60',
					icon: PackageCheck
				};
		}
	}

	function csvCell(value: unknown): string {
		const str = String(value ?? '');
		if (/[",\r\n]/.test(str)) {
			return `"${str.replace(/"/g, '""')}"`;
		}
		return str;
	}

	function downloadStatement() {
		const bn = i18n.isBangla;
		let headers: string[] = [];
		let rows: string[][] = [];
		let filePrefix = 'rider_earnings_ledger';

		if (activeTab === 'ledger') {
			if (!filteredLedger.length) {
				toast.info(
					bn
						? 'ডাউনলোড করার মতো কোনো লেজার এন্ট্রি পাওয়া যায়নি'
						: 'No ledger entries available to export'
				);
				return;
			}
			headers = bn
				? ['তারিখ ও সময়', 'ধরন', 'বিবরণ', 'সার্জ বোনাস (৳)', 'রাইডার আয় (৳)', 'পিরিয়ড তারিখ']
				: ['Date & Time', 'Type', 'Description', 'Surge Bonus (BDT)', 'Rider Earning (BDT)', 'Period Date'];

			rows = filteredLedger.map((entry) => {
				const meta = getEntryMeta(entry.type);
				return [
					csvCell(formatDateTime(entry.created_at)),
					csvCell(meta.label),
					csvCell(entry.description || meta.fallbackDesc),
					csvCell(((entry.surge_bonus ?? 0) / 100).toFixed(2)),
					csvCell((entry.amount / 100).toFixed(2)),
					csvCell(entry.period_date || '')
				];
			});
		} else {
			filePrefix = 'rider_completed_deliveries';
			if (!deliveries.length) {
				toast.info(
					bn
						? 'ডাউনলোড করার মতো কোনো ডেলিভারি হিস্ট্রি পাওয়া যায়নি'
						: 'No completed deliveries available to export'
				);
				return;
			}
			headers = bn
				? ['অর্ডার নম্বর', 'ডেলিভারি ঠিকানা', 'রাইডার আয় (৳)', 'টিপস (৳)', 'অর্ডার মূল্য (৳)', 'সম্পন্ন তারিখ', 'স্ট্যাটাস']
				: ['Order Number', 'Delivery Address', 'Rider Earning (BDT)', 'Tip (BDT)', 'Order Total (BDT)', 'Delivered At', 'Status'];

			rows = deliveries.map((d) => {
				const earn = getDeliveryEarning(d);
				return [
					csvCell(`#${d.order_number}`),
					csvCell(d.delivery_address || 'N/A'),
					csvCell((earn.total / 100).toFixed(2)),
					csvCell((earn.tip / 100).toFixed(2)),
					csvCell(((d.total_amount ?? d.grand_total ?? 0) / 100).toFixed(2)),
					csvCell(formatDateTime(d.delivered_at || d.updated_at)),
					csvCell(bn ? 'সম্পন্ন' : 'Completed')
				];
			});
		}

		const csvString = [headers.map(csvCell).join(','), ...rows.map((r) => r.join(','))].join('\r\n');
		const blob = new Blob(['\uFEFF' + csvString], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const link = document.createElement('a');
		link.href = url;
		link.download = `${filePrefix}_${new Date().toISOString().slice(0, 10)}.csv`;
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		setTimeout(() => URL.revokeObjectURL(url), 1000);

		toast.success(
			bn ? 'স্টেটমেন্ট সফলভাবে ডাউনলোড হয়েছে!' : 'Statement exported successfully!'
		);
	}

	async function loadAllData(isRefresh = false) {
		if (isRefresh) {
			refreshing = true;
		} else {
			loading = true;
		}
		loadError = null;

		const results = await Promise.allSettled([
			api.get<EarningsSummary>('/logistics/drivers/earnings'),
			api.get<EarningsLedgerPayload>('/logistics/drivers/earnings/ledger?limit=50'),
			api.get<DeliveryOrder[]>('/logistics/drivers/deliveries?limit=20'),
			api.get<DriverPayoutAccount>('/logistics/drivers/payout-accounts'),
			api.get<CashoutSummary>('/logistics/drivers/cashout/summary')
		]);

		let successCount = 0;

		const [earnRes, ledgerRes, delivRes, payoutRes, cashoutRes] = results;

		if (earnRes.status === 'fulfilled' && earnRes.value.success && earnRes.value.data) {
			earnings = earnRes.value.data;
			successCount++;
		}
		if (ledgerRes.status === 'fulfilled' && ledgerRes.value.success && ledgerRes.value.data) {
			const rawLedger = ledgerRes.value.data;
			if (Array.isArray(rawLedger)) {
				ledger = rawLedger;
				successCount++;
			} else if (Array.isArray(rawLedger.items)) {
				ledger = rawLedger.items;
				successCount++;
			}
		}
		if (delivRes.status === 'fulfilled' && delivRes.value.success && Array.isArray(delivRes.value.data)) {
			deliveries = delivRes.value.data;
			successCount++;
		}
		if (payoutRes.status === 'fulfilled' && payoutRes.value.success && payoutRes.value.data) {
			payoutAccount = payoutRes.value.data;
			successCount++;
		}
		if (cashoutRes.status === 'fulfilled' && cashoutRes.value.success && cashoutRes.value.data) {
			cashoutSummary = cashoutRes.value.data;
			successCount++;
		}

		if (successCount === 0) {
			const msg = i18n.isBangla
				? 'আয়ের তথ্য লোড করতে সমস্যা হয়েছে। অনুগ্রহ করে আবার চেষ্টা করুন।'
				: 'Failed to load earnings data. Please try again.';
			loadError = msg;
			toast.error(msg);
		} else if (isRefresh) {
			toast.success(
				i18n.isBangla ? 'আয়ের তথ্য রিফ্রেশ হয়েছে' : 'Earnings data refreshed'
			);
		}

		loading = false;
		refreshing = false;
	}

	onMount(() => {
		loadAllData(false);
	});
</script>

<svelte:head>
	<title>
		{i18n.isBangla ? 'উপার্জন ও হিসাব | রাইডার এক্সপ্রেস' : 'Earnings & Accounts | KAZI Rider'}
	</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<!-- Page Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
	>
		<div>
			<h1
				class="text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2.5"
			>
				<div
					class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-[#8A7FFF] flex items-center justify-center shrink-0"
				>
					<DollarSign class="w-5 h-5" />
				</div>
				<span>
					{i18n.isBangla ? 'উপার্জন ও পেমেন্ট হিস্ট্রি' : 'Earnings & Payout Ledger'}
				</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla
					? 'ডেলিভারি ফি, রাইড ট্রিপ, গ্রাহক টিপস, সার্জ এবং ইনসেন্টিভ বোনাসের সম্পূর্ণ হিসাব'
					: 'Real-time breakdown of delivery fees, ride trips, tips, surge & incentive bonuses'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				variant="outline"
				class="h-10 rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold gap-2 text-slate-700 dark:text-slate-200 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
				onclick={() => loadAllData(true)}
				disabled={refreshing || loading}
			>
				<RefreshCw class="w-4 h-4 text-slate-500 dark:text-slate-400 {refreshing ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>

			<Button
				variant="outline"
				class="h-10 rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold gap-2 text-slate-700 dark:text-slate-200 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
				onclick={downloadStatement}
				disabled={loading}
			>
				<Download class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span>{i18n.isBangla ? 'CSV স্টেটমেন্ট' : 'Export CSV'}</span>
			</Button>
		</div>
	</div>

	{#if loadError}
		<div
			class="p-4 rounded-2xl bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-800/60 flex items-center justify-between gap-3"
		>
			<div class="flex items-center gap-2.5 text-rose-700 dark:text-rose-300 text-xs font-semibold">
				<AlertCircle class="w-4 h-4 shrink-0" />
				<span>{loadError}</span>
			</div>
			<Button
				size="sm"
				variant="outline"
				class="h-8 rounded-lg border-rose-200 dark:border-rose-800 text-rose-700 dark:text-rose-300 text-xs font-bold cursor-pointer"
				onclick={() => loadAllData(true)}
			>
				{i18n.isBangla ? 'পুনরায় চেষ্টা' : 'Retry'}
			</Button>
		</div>
	{/if}

	{#if loading}
		<div class="py-24 text-center">
			<div
				class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
			></div>
			<p class="text-xs font-semibold text-slate-500 dark:text-slate-400">
				{i18n.isBangla ? 'আয়ের তথ্য লোড হচ্ছে...' : 'Loading earnings data...'}
			</p>
		</div>
	{:else}
		<!-- Top Metrics Grid -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<!-- Today -->
			<div
				class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1"
			>
				<span
					class="text-xs font-bold text-slate-400 uppercase tracking-wider block"
				>
					{i18n.isBangla ? 'আজকের মোট আয়' : "Today's Earnings"}
				</span>
				<div class="text-3xl font-black text-slate-900 font-mono">
					{formatTaka(earnings?.today_earnings ?? 0)}
				</div>
				<div
					class="text-xs text-emerald-600 font-semibold flex items-center justify-between gap-2 pt-1"
				>
					<span class="inline-flex items-center gap-1">
						<CheckCircle2 class="w-3.5 h-3.5" />
						{i18n.isBangla
							? `${formatNumber(earnings?.today_deliveries ?? 0)}টি ট্রিপ সম্পন্ন`
							: `${earnings?.today_deliveries ?? 0} trips done`}
					</span>
					{#if (earnings?.today_tips ?? 0) > 0}
						<span class="text-[11px] text-amber-600 font-bold">
							+{formatTaka(earnings?.today_tips ?? 0)} {i18n.isBangla ? 'টিপ' : 'tip'}
						</span>
					{/if}
				</div>
			</div>

			<!-- This Week -->
			<div
				class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1"
			>
				<span
					class="text-xs font-bold text-slate-400 uppercase tracking-wider block"
				>
					{i18n.isBangla ? 'এই সপ্তাহের আয়' : 'This Week'}
				</span>
				<div class="text-3xl font-black text-[#5B4DFF] font-mono">
					{formatTaka(earnings?.week_earnings ?? 0)}
				</div>
				<div class="text-xs text-slate-500 font-medium pt-1">
					{i18n.isBangla
						? `${formatNumber(earnings?.week_deliveries ?? 0)}টি ডেলিভারি`
						: `${earnings?.week_deliveries ?? 0} deliveries`}
				</div>
			</div>

			<!-- This Month -->
			<div
				class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1"
			>
				<span
					class="text-xs font-bold text-slate-400 uppercase tracking-wider block"
				>
					{i18n.isBangla ? 'মাসিক মোট উপার্জন' : 'Monthly Earnings'}
				</span>
				<div class="text-3xl font-black text-slate-900 font-mono">
					{formatTaka(earnings?.month_earnings ?? 0)}
				</div>
				<div
					class="text-xs text-emerald-600 font-semibold flex items-center gap-1 pt-1"
				>
					<TrendingUp class="w-3.5 h-3.5" />
					<span>
						{i18n.isBangla
							? `${formatNumber(earnings?.month_deliveries ?? 0)}টি ডেলিভারি এই মাসে`
							: `${earnings?.month_deliveries ?? 0} deliveries this month`}
					</span>
				</div>
			</div>

			<!-- Available Balance -->
			<div
				class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1"
			>
				<span
					class="text-xs font-bold text-slate-400 uppercase tracking-wider block"
				>
					{i18n.isBangla ? 'উত্তোলনযোগ্য ব্যালেন্স' : 'Available Balance'}
				</span>
				<div class="text-3xl font-black text-emerald-600 font-mono">
					{formatTaka(availableBalance)}
				</div>
				<div class="text-xs font-medium pt-1 space-y-0.5">
					{#if pendingCashouts > 0}
						<div class="text-amber-600 font-semibold inline-flex items-center gap-1">
							<Clock class="w-3.5 h-3.5" />
							<span>
								{i18n.isBangla
									? `পেন্ডিং ক্যাশআউট: ${formatTaka(pendingCashouts)}`
									: `Pending cashout: ${formatTaka(pendingCashouts)}`}
							</span>
						</div>
					{:else}
						<div class="text-slate-500">
							{i18n.isBangla ? 'তাৎক্ষণিক ক্যাশআউট উপলব্ধ' : 'Instant cashout available'}
						</div>
					{/if}
				</div>
			</div>
		</div>

		<!-- Earnings breakdown (from the loaded ledger entries) -->
		<div
			class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-3"
		>
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					{i18n.isBangla ? 'আয়ের বিভাজন' : 'Earnings breakdown'}
				</h2>
				<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">
					{i18n.isBangla
						? `সর্বশেষ ${formatNumber(ledger.length)}টি এন্ট্রি`
						: `Latest ${ledger.length} entries`}
				</span>
			</div>
			<div class="grid grid-cols-3 gap-3">
				<div class="rounded-xl bg-emerald-50/70 dark:bg-emerald-500/10 border border-emerald-100 dark:border-emerald-500/20 p-3">
					<p class="text-[10px] font-bold uppercase tracking-wide text-emerald-700 dark:text-emerald-300">
						{i18n.isBangla ? 'ডেলিভারি/রাইড' : 'Delivery / ride pay'}
					</p>
					<p class="text-lg font-black font-mono text-emerald-700 dark:text-emerald-300 mt-1">{formatTaka(breakdown.trip)}</p>
				</div>
				<div class="rounded-xl bg-sky-50/70 dark:bg-sky-500/10 border border-sky-100 dark:border-sky-500/20 p-3">
					<p class="text-[10px] font-bold uppercase tracking-wide text-sky-700 dark:text-sky-300">
						{i18n.isBangla ? 'টিপ' : 'Tips'}
					</p>
					<p class="text-lg font-black font-mono text-sky-700 dark:text-sky-300 mt-1">{formatTaka(breakdown.tips)}</p>
				</div>
				<div class="rounded-xl bg-violet-50/70 dark:bg-violet-500/10 border border-violet-100 dark:border-violet-500/20 p-3">
					<p class="text-[10px] font-bold uppercase tracking-wide text-violet-700 dark:text-violet-300">
						{i18n.isBangla ? 'ইনসেন্টিভ ও বোনাস' : 'Incentives & bonuses'}
					</p>
					<p class="text-lg font-black font-mono text-violet-700 dark:text-violet-300 mt-1">{formatTaka(breakdown.bonus)}</p>
				</div>
			</div>
			{#if cashHeld > 0}
				<p class="text-[11px] font-semibold text-amber-700 dark:text-amber-300">
					{i18n.isBangla
						? `উত্তোলনযোগ্য ব্যালেন্স থেকে হাতের নগদ ${formatTaka(cashHeld)} বাদ গেছে — জমা দিলে আবার যোগ হবে।`
						: `${formatTaka(cashHeld)} cash in hand is netted from your withdrawable balance — it is released once you deposit.`}
				</p>
			{/if}
		</div>

		<CashInHand bind:this={cashCard} onchange={() => loadAllData(true)} />

		<!-- Real Payout Account Card -->
		<div
			class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col md:flex-row md:items-center justify-between gap-4"
		>
			<div class="flex items-start sm:items-center gap-3.5 min-w-0">
				<div
					class="w-12 h-12 rounded-xl border flex items-center justify-center shrink-0 {payoutDisplay.iconBg}"
				>
					{#if payoutDisplay.kind === 'bank'}
						<Building2 class="w-6 h-6" />
					{:else if payoutDisplay.kind === 'mfs'}
						<Smartphone class="w-6 h-6" />
					{:else if payoutDisplay.kind === 'wallet'}
						<Wallet class="w-6 h-6" />
					{:else}
						<AlertCircle class="w-6 h-6" />
					{/if}
				</div>

				<div class="min-w-0">
					{#if payoutDisplay.configured}
						<div class="flex flex-wrap items-center gap-2">
							<h3 class="text-sm font-bold text-slate-900 dark:text-slate-100 truncate">
								{i18n.isBangla ? 'পে-আউট অ্যাকাউন্ট:' : 'Payout Account:'}
								{payoutDisplay.methodLabel} •
								<span class="font-mono text-[#5B4DFF] dark:text-[#8A7FFF]">
									{payoutDisplay.accountDetail}
								</span>
							</h3>
						</div>
						<div class="flex flex-wrap items-center gap-2 mt-1.5">
							<Badge
								class="bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800/60 font-bold text-[11px] px-2.5 py-0.5"
							>
								{i18n.isBangla ? 'তাৎক্ষণিক ক্যাশআউট উপলব্ধ' : 'Instant Cashout Available'}
							</Badge>
							{#if pendingCashouts > 0}
								<Badge
									class="bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-300 dark:border-amber-800/60 font-bold text-[11px] px-2.5 py-0.5 gap-1"
								>
									<Clock class="w-3 h-3" />
									<span>
										{i18n.isBangla
											? `প্রক্রিয়াধীন: ${formatTaka(pendingCashouts)}`
											: `Pending: ${formatTaka(pendingCashouts)}`}
									</span>
								</Badge>
							{/if}
							{#if walletBalance > 0 && payoutDisplay.kind !== 'wallet'}
								<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
									{i18n.isBangla
										? `ওয়ালেট: ${formatTaka(walletBalance)}`
										: `Wallet: ${formatTaka(walletBalance)}`}
								</span>
							{/if}
						</div>
					{:else}
						<h3 class="text-sm font-bold text-slate-900 dark:text-slate-100">
							{i18n.isBangla ? 'পেআউট অ্যাকাউন্ট সেট করা নেই' : 'No Payout Account Configured'}
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{i18n.isBangla
								? 'তাৎক্ষণিক ক্যাশআউট পেতে আপনার বিকাশ, নগদ, রকেট বা ব্যাংক অ্যাকাউন্ট সেট করুন'
								: 'Add your bKash, Nagad, Rocket or bank account to withdraw earnings instantly'}
						</p>
					{/if}
				</div>
			</div>

			<div class="flex items-center gap-2.5 flex-wrap shrink-0">
				<a href="/rider/profile#payout-accounts">
					<Button
						size="sm"
						variant="outline"
						class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 text-xs font-bold h-9 px-3.5 gap-1.5 cursor-pointer"
					>
						<Settings class="w-3.5 h-3.5" />
						<span>
							{payoutDisplay.configured
								? i18n.isBangla
									? 'পরিবর্তন করুন'
									: 'Change'
								: i18n.isBangla
									? 'অ্যাকাউন্ট যুক্ত করুন'
									: 'Setup Account'}
						</span>
					</Button>
				</a>
				<a href="/rider/cashout">
					<Button
						size="sm"
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-9 px-4 gap-1.5 shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
					>
						<span>{i18n.isBangla ? 'ক্যাশআউট করুন' : 'Cashout'}</span>
						<ArrowUpRight class="w-3.5 h-3.5" />
					</Button>
				</a>
			</div>
		</div>

		<!-- Tabs Container -->
		<div
			class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden"
		>
			<!-- Tab Bar -->
			<div
				class="px-5 pt-4 pb-3 border-b border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
			>
				<div
					class="inline-flex p-1 rounded-xl bg-slate-100 dark:bg-slate-800/80 border border-slate-200/60 dark:border-slate-700/60 self-start"
					role="tablist"
				>
					<button
						type="button"
						role="tab"
						aria-selected={activeTab === 'ledger'}
						onclick={() => (activeTab = 'ledger')}
						class="px-3.5 py-2 rounded-lg text-xs font-bold transition-all inline-flex items-center gap-2 cursor-pointer {activeTab ===
						'ledger'
							? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-[#8A7FFF] shadow-xs'
							: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
					>
						<ReceiptText class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'আয়ের লেজার' : 'Earnings Ledger'}</span>
						<span
							class="px-1.5 py-0.2 rounded-md text-[10px] font-mono {activeTab === 'ledger'
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#5B4DFF]/20 dark:text-[#8A7FFF]'
								: 'bg-slate-200/70 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{formatNumber(ledger.length)}
						</span>
					</button>

					<button
						type="button"
						role="tab"
						aria-selected={activeTab === 'deliveries'}
						onclick={() => (activeTab = 'deliveries')}
						class="px-3.5 py-2 rounded-lg text-xs font-bold transition-all inline-flex items-center gap-2 cursor-pointer {activeTab ===
						'deliveries'
							? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-[#8A7FFF] shadow-xs'
							: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
					>
						<PackageCheck class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'সম্পন্ন ডেলিভারি' : 'Food Deliveries'}</span>
						<span
							class="px-1.5 py-0.2 rounded-md text-[10px] font-mono {activeTab === 'deliveries'
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#5B4DFF]/20 dark:text-[#8A7FFF]'
								: 'bg-slate-200/70 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{formatNumber(deliveries.length)}
						</span>
					</button>
				</div>

				<p class="text-[11px] text-slate-500 dark:text-slate-400 font-medium">
					{#if activeTab === 'ledger'}
						{i18n.isBangla
							? 'প্রতিটি ট্রিপ, টিপস এবং বোনাসের প্রকৃত রাইডার আয়'
							: 'Actual rider earnings credited for every trip, tip & bonus'}
					{:else}
						{i18n.isBangla
							? 'সাম্প্রতিক সম্পন্ন ফুড ডেলিভারি ও আলাদা ডেলিভারি ফি হিসাব'
							: 'Recent completed food deliveries with rider fee separate from order total'}
					{/if}
				</p>
			</div>

			{#if activeTab === 'ledger'}
				<!-- Filter Chips -->
				<div
					class="px-5 py-3 bg-slate-50/70 dark:bg-slate-950/40 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2 flex-wrap"
				>
					{#each FILTER_CHIPS as chip}
						<button
							type="button"
							onclick={() => (ledgerFilter = chip.value)}
							class="px-3 py-1.5 rounded-full text-xs font-bold transition-all border cursor-pointer {ledgerFilter ===
							chip.value
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs shadow-[#5B4DFF]/25'
								: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300 dark:hover:border-slate-600'}"
						>
							{chip.label}
						</button>
					{/each}
				</div>

				{#if filteredLedger.length === 0}
					<div class="p-12 text-center space-y-2">
						<ReceiptText class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla
								? 'এই ক্যাটাগরিতে এখনো কোনো আয়ের এন্ট্রি নেই'
								: 'No earnings entries found for this filter'}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? 'ডেলিভারি, রাইড বা বোনাস সম্পন্ন হলে সাথে সাথেই এখানে যুক্ত হবে'
								: 'Completed deliveries, rides, tips and bonuses will appear here automatically'}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each filteredLedger as entry (entry.id)}
							{@const meta = getEntryMeta(entry.type)}
							{@const EntryIcon = meta.icon}
							{@const isNegative = entry.amount < 0}
							<div
								class="px-5 py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors"
							>
								<div class="flex items-start gap-3 min-w-0">
									<div
										class="w-9 h-9 rounded-xl border flex items-center justify-center shrink-0 mt-0.5 {meta.badgeClass}"
									>
										<EntryIcon class="w-4 h-4" />
									</div>
									<div class="min-w-0 space-y-1">
										<div class="flex flex-wrap items-center gap-2">
											<Badge class="text-[10px] font-bold px-2 py-0.5 border {meta.badgeClass}">
												{meta.label}
											</Badge>
											{#if entry.surge_bonus && entry.surge_bonus > 0}
												<Badge
													class="bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-950/50 dark:text-orange-300 dark:border-orange-800/60 text-[10px] font-bold px-2 py-0.5"
												>
													+{formatTaka(entry.surge_bonus)}
													{i18n.isBangla ? 'সার্জ' : 'surge'}
												</Badge>
											{/if}
										</div>
										<p class="text-xs font-semibold text-slate-800 dark:text-slate-200 break-words">
											{entry.description || meta.fallbackDesc}
										</p>
										<p class="text-[11px] text-slate-400 dark:text-slate-500 font-medium">
											{formatDateTime(entry.created_at)}
										</p>
									</div>
								</div>

								<div class="sm:text-right shrink-0 pl-12 sm:pl-0">
									<div
										class="text-base font-black font-mono {isNegative
											? 'text-rose-600 dark:text-rose-400'
											: 'text-emerald-600 dark:text-emerald-400'}"
									>
										{isNegative ? '-' : '+'}{formatTaka(Math.abs(entry.amount))}
									</div>
									<span class="text-[10px] font-semibold text-slate-400 dark:text-slate-500">
										{i18n.isBangla ? 'রাইডার আয়' : 'Rider Earning'}
									</span>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			{:else}
				<!-- Completed Food Deliveries Tab -->
				{#if deliveries.length === 0}
					<div class="p-12 text-center space-y-2">
						<PackageCheck class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
							{i18n.isBangla
								? 'এখনো কোনো ডেলিভারি সম্পন্ন হয়নি'
								: 'No completed deliveries yet'}
						</p>
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-left text-xs">
							<thead
								class="bg-slate-50 dark:bg-slate-950/50 text-slate-500 dark:text-slate-400 uppercase tracking-wider text-[11px] font-bold border-b border-slate-100 dark:border-slate-800"
							>
								<tr>
									<th class="py-3 px-5">{i18n.isBangla ? 'অর্ডার নম্বর' : 'Order #'}</th>
									<th class="py-3 px-5">{i18n.isBangla ? 'ডেলিভারি ঠিকানা' : 'Delivery Address'}</th>
									<th class="py-3 px-5">{i18n.isBangla ? 'ডেলিভারি ফি / আয়' : 'Delivery Fee / Earning'}</th>
									<th class="py-3 px-5">{i18n.isBangla ? 'অর্ডার মূল্য' : 'Order Total'}</th>
									<th class="py-3 px-5">{i18n.isBangla ? 'তারিখ ও সময়' : 'Delivered At'}</th>
									<th class="py-3 px-5 text-right">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
								{#each deliveries as delivery (delivery.id)}
									{@const earn = getDeliveryEarning(delivery)}
									<tr class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors">
										<td class="py-3.5 px-5 font-mono font-bold text-slate-900 dark:text-slate-100 whitespace-nowrap">
											#{delivery.order_number}
										</td>
										<td class="py-3.5 px-5 text-slate-600 dark:text-slate-300 max-w-[220px] truncate">
											<span class="inline-flex items-center gap-1">
												<MapPin class="w-3 h-3 text-slate-400 dark:text-slate-500 shrink-0" />
												<span class="truncate">{delivery.delivery_address || 'N/A'}</span>
											</span>
										</td>
										<td class="py-3.5 px-5 whitespace-nowrap">
											<div class="font-mono font-black text-emerald-600 dark:text-emerald-400">
												+{formatTaka(earn.total)}
											</div>
											<div class="text-[10px] text-slate-400 dark:text-slate-500 font-medium">
												{#if earn.tip > 0}
													{i18n.isBangla
														? `ফি ${formatTaka(earn.baseFee)} + টিপ ${formatTaka(earn.tip)}`
														: `Fee ${formatTaka(earn.baseFee)} + Tip ${formatTaka(earn.tip)}`}
												{:else if earn.isEstimated}
													{i18n.isBangla ? 'বেস ডেলিভারি ফি' : 'Base delivery fee'}
												{:else}
													{i18n.isBangla ? 'ডেলিভারি ফি' : 'Delivery fee'}
												{/if}
											</div>
										</td>
										<td class="py-3.5 px-5 font-mono font-semibold text-slate-500 dark:text-slate-400 whitespace-nowrap">
											{formatTaka(delivery.total_amount ?? delivery.grand_total ?? 0)}
										</td>
										<td class="py-3.5 px-5 text-slate-500 dark:text-slate-400 font-medium whitespace-nowrap">
											{formatDateTime(delivery.delivered_at || delivery.updated_at)}
										</td>
										<td class="py-3.5 px-5 text-right whitespace-nowrap">
											<Badge
												class="bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/50 dark:text-emerald-300 dark:border-emerald-800/60 text-[10px] font-bold"
											>
												{i18n.isBangla ? 'সম্পন্ন' : 'Completed'}
											</Badge>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			{/if}
		</div>
	{/if}
</div>
