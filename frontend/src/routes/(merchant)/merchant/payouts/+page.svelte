<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Wallet,
		ArrowDownToLine,
		Clock,
		CheckCircle2,
		XCircle,
		Smartphone,
		Building2,
		History,
		AlertTriangle,
		RefreshCw,
		Zap,
		Copy,
		Check,
		ArrowRight,
		ShieldCheck,
		X,
		Loader2,
		TrendingUp,
		Ban,
		Landmark,
		BookmarkCheck,
		Download,
		Settings,
		ShoppingBag,
		Receipt,
		Percent,
		Calculator
	} from 'lucide-svelte';

	type MethodKey = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';
	type HistoryFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed_rejected' | 'cancelled';

	interface SavedPayoutAccount {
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

	interface PayoutSummary {
		available_balance: number;
		pending_payouts: number;
		pending_count?: number;
		total_paid_out: number;
		total_fees_paid?: number;
		lifetime_revenue?: number;
		lifetime_commission?: number;
		lifetime_net?: number;
		this_month_revenue: number;
		this_month_commission: number;
		commission_rate?: number;
		mfs_fee_percent?: number;
		wallet_balance?: number;
		min_payout?: number;
		max_daily_payout?: number;
		today_payouts?: number;
		saved_payout_account?: SavedPayoutAccount;
	}

	interface MerchantPayout {
		id: string;
		amount: number;
		fee: number;
		net_amount: number;
		method: string;
		account_number?: string;
		account_name?: string;
		reference_id?: string;
		failure_reason?: string;
		status: string;
		settled_at?: string;
		created_at: string;
	}

	interface CommissionEntry {
		id: string;
		order_id: string;
		order_number?: string;
		order_status?: string;
		payment_method?: string;
		order_total: number;
		commission_rate: number;
		commission_amt: number;
		tax_on_commission?: number;
		net_to_merchant: number;
		created_at: string;
	}

	interface MethodConfig {
		value: MethodKey;
		labelBn: string;
		labelEn: string;
		etaBn: string;
		etaEn: string;
		isMfs: boolean;
		icon: typeof Smartphone;
		iconBg: string;
		activeRing: string;
		pillCls: string;
	}

	const METHODS: MethodConfig[] = [
		{
			value: 'bkash',
			labelBn: 'বিকাশ',
			labelEn: 'bKash',
			etaBn: '১–৬ ঘণ্টা',
			etaEn: '1–6 hrs',
			isMfs: true,
			icon: Smartphone,
			iconBg: 'bg-pink-500',
			activeRing: 'border-pink-500 bg-pink-50/70 dark:bg-pink-500/10 ring-2 ring-pink-500/20',
			pillCls:
				'bg-pink-100 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
		},
		{
			value: 'nagad',
			labelBn: 'নগদ',
			labelEn: 'Nagad',
			etaBn: '১–৬ ঘণ্টা',
			etaEn: '1–6 hrs',
			isMfs: true,
			icon: Smartphone,
			iconBg: 'bg-orange-500',
			activeRing: 'border-orange-500 bg-orange-50/70 dark:bg-orange-500/10 ring-2 ring-orange-500/20',
			pillCls:
				'bg-orange-100 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
		},
		{
			value: 'rocket',
			labelBn: 'রকেট',
			labelEn: 'Rocket',
			etaBn: '১–৬ ঘণ্টা',
			etaEn: '1–6 hrs',
			isMfs: true,
			icon: Smartphone,
			iconBg: 'bg-purple-600',
			activeRing: 'border-purple-500 bg-purple-50/70 dark:bg-purple-500/10 ring-2 ring-purple-500/20',
			pillCls:
				'bg-purple-100 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30'
		},
		{
			value: 'bank',
			labelBn: 'ব্যাংক ট্রান্সফার',
			labelEn: 'Bank Transfer',
			etaBn: '২৪ ঘণ্টা',
			etaEn: '24 hrs',
			isMfs: false,
			icon: Building2,
			iconBg: 'bg-blue-600',
			activeRing: 'border-blue-500 bg-blue-50/70 dark:bg-blue-500/10 ring-2 ring-blue-500/20',
			pillCls:
				'bg-blue-100 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
		},
		{
			value: 'wallet',
			labelBn: 'কাজী ওয়ালেট',
			labelEn: 'KAZI Wallet',
			etaBn: 'তাৎক্ষণিক ⚡',
			etaEn: 'Instant ⚡',
			isMfs: false,
			icon: Wallet,
			iconBg: 'bg-[#5B4DFF]',
			activeRing: 'border-[#5B4DFF] bg-[#5B4DFF]/5 dark:bg-[#5B4DFF]/15 ring-2 ring-[#5B4DFF]/25',
			pillCls:
				'bg-violet-100 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
		}
	];

	const PRESET_AMOUNTS = [500, 1000, 2000, 5000];
	const BANK_SUGGESTIONS = ['BRAC Bank', 'Dutch-Bangla Bank', 'City Bank', 'Islami Bank'];

	const bnToEnMap: Record<string, string> = {
		'০': '0',
		'১': '1',
		'২': '2',
		'৩': '3',
		'৪': '4',
		'৫': '5',
		'৬': '6',
		'৭': '7',
		'৮': '8',
		'৯': '9'
	};

	// Core data state
	let summary = $state<PayoutSummary | null>(null);
	let payouts = $state<MerchantPayout[]>([]);
	let commissions = $state<CommissionEntry[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let loadError = $state<string | null>(null);
	let hasInitializedMethod = $state(false);

	// Form state (strictly empty initial values — never hardcoded)
	let selectedMethod = $state<MethodKey>('bkash');
	let amountInput = $state('');
	let accountNumber = $state('');
	let accountName = $state('');
	let bankName = $state('');
	let saveAccount = $state(true);

	// Tabs, filters, modals & actions state
	let activeTab = $state<'history' | 'commission'>('history');
	let statusFilter = $state<HistoryFilter>('all');
	let copiedId = $state<string | null>(null);
	let showConfirmModal = $state(false);
	let submitting = $state(false);
	let cancelTarget = $state<MerchantPayout | null>(null);
	let cancelling = $state(false);

	function normalizeDigits(raw: string): string {
		return raw.replace(/[০-৯]/g, (ch) => bnToEnMap[ch] ?? ch);
	}

	function formatMoney(paisa: number | null | undefined, forceDecimals = false): string {
		const taka = (Number(paisa) || 0) / 100;
		const hasDecimals = forceDecimals || Math.abs(taka % 1) > 0.001;
		return (
			'৳' +
			taka.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
				minimumFractionDigits: hasDecimals ? 2 : 0,
				maximumFractionDigits: 2
			})
		);
	}

	function formatDateTime(dateStr: string | null | undefined): string {
		if (!dateStr) return '—';
		const d = new Date(dateStr);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function isValidMethod(val?: string): val is MethodKey {
		return (
			val === 'bkash' ||
			val === 'nagad' ||
			val === 'rocket' ||
			val === 'bank' ||
			val === 'wallet'
		);
	}

	function getMethodConfig(method: string): MethodConfig {
		const norm = (method || '').trim().toLowerCase();
		return METHODS.find((m) => m.value === norm) ?? METHODS[0];
	}

	function getMethodLabel(m: MethodConfig): string {
		return i18n.isBangla ? m.labelBn : m.labelEn;
	}

	function getMethodSubtitle(m: MethodConfig): string {
		const feePct = m.isMfs ? mfsFeePercent : 0;
		const feeText = i18n.isBangla ? `${formatNumber(feePct)}% ফি` : `${feePct}% Fee`;
		const eta = i18n.isBangla ? m.etaBn : m.etaEn;
		return `${feeText} • ${eta}`;
	}

	function getStatusBadge(status: string): { label: string; cls: string } {
		switch (status) {
			case 'pending':
				return {
					label: i18n.isBangla ? 'অপেক্ষমান' : 'Pending',
					cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
				};
			case 'processing':
				return {
					label: i18n.isBangla ? 'প্রসেসিং' : 'Processing',
					cls: 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30'
				};
			case 'completed':
				return {
					label: i18n.isBangla ? 'সম্পন্ন' : 'Completed',
					cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
				};
			case 'failed':
				return {
					label: i18n.isBangla ? 'ব্যর্থ' : 'Failed',
					cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
				};
			case 'rejected':
				return {
					label: i18n.isBangla ? 'রিজেক্টেড' : 'Rejected',
					cls: 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/30'
				};
			case 'cancelled':
				return {
					label: i18n.isBangla ? 'বাতিল' : 'Cancelled',
					cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
				};
			default:
				return {
					label: status,
					cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
				};
		}
	}

	function getPaymentMethodBadge(pm?: string): { label: string; cls: string } {
		const norm = (pm || '').trim().toLowerCase();
		if (norm === 'cod' || norm === 'cash') {
			return {
				label: i18n.isBangla ? 'ক্যাশ (COD)' : 'Cash (COD)',
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		}
		if (norm === 'bkash') {
			return {
				label: i18n.isBangla ? 'বিকাশ' : 'bKash',
				cls: 'bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
			};
		}
		if (norm === 'nagad') {
			return {
				label: i18n.isBangla ? 'নগদ' : 'Nagad',
				cls: 'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
			};
		}
		if (norm === 'wallet') {
			return {
				label: i18n.isBangla ? 'ওয়ালেট' : 'Wallet',
				cls: 'bg-violet-50 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
			};
		}
		if (norm === 'card' || norm === 'sslcommerz' || norm === 'online') {
			return {
				label: i18n.isBangla ? 'অনলাইন / কার্ড' : 'Online / Card',
				cls: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
			};
		}
		return {
			label: pm || (i18n.isBangla ? 'অন্যান্য' : 'Other'),
			cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
		};
	}

	function formatOrderRef(c: CommissionEntry): string {
		if (c.order_number && c.order_number.trim()) {
			return c.order_number.startsWith('#') ? c.order_number : `#${c.order_number}`;
		}
		const shortId = (c.order_id || '').slice(0, 8).toUpperCase();
		return shortId ? `#${shortId}` : '#—';
	}

	// Derived summary metrics
	const availableBalancePaisa = $derived(summary?.available_balance ?? 0);
	const pendingPayoutsPaisa = $derived(summary?.pending_payouts ?? 0);
	const totalPaidOutPaisa = $derived(summary?.total_paid_out ?? 0);
	const totalFeesPaidPaisa = $derived(summary?.total_fees_paid ?? 0);
	const thisMonthRevenuePaisa = $derived(summary?.this_month_revenue ?? 0);
	const thisMonthCommissionPaisa = $derived(summary?.this_month_commission ?? 0);
	const commissionRate = $derived(summary?.commission_rate ?? 15);
	const walletBalancePaisa = $derived(summary?.wallet_balance ?? 0);
	const mfsFeePercent = $derived(
		typeof summary?.mfs_fee_percent === 'number' && summary.mfs_fee_percent >= 0
			? summary.mfs_fee_percent
			: 1.5
	);
	const minPayoutPaisa = $derived(
		summary?.min_payout && summary.min_payout > 0 ? summary.min_payout : 5000
	);
	const maxDailyPayoutPaisa = $derived(
		summary?.max_daily_payout && summary.max_daily_payout > 0
			? summary.max_daily_payout
			: 10000000
	);
	const todayPayoutsPaisa = $derived(summary?.today_payouts ?? 0);
	const dailyRemainingPaisa = $derived(Math.max(0, maxDailyPayoutPaisa - todayPayoutsPaisa));
	const dailyProgressPct = $derived(
		maxDailyPayoutPaisa > 0
			? Math.min(100, Math.round((todayPayoutsPaisa / maxDailyPayoutPaisa) * 100))
			: 0
	);
	const pendingCount = $derived(
		summary?.pending_count ??
			payouts.filter((p) => p.status === 'pending' || p.status === 'processing').length
	);

	const activeMethodConfig = $derived(getMethodConfig(selectedMethod));

	// Parsed amount & live fee/net calculator
	const parsedAmountTaka = $derived.by(() => {
		const cleaned = normalizeDigits(amountInput).replace(/,/g, '').trim();
		if (!cleaned) return NaN;
		const n = Number(cleaned);
		return Number.isFinite(n) ? n : NaN;
	});

	const parsedAmountPaisa = $derived(
		Number.isFinite(parsedAmountTaka) && parsedAmountTaka > 0
			? Math.round(parsedAmountTaka * 100)
			: 0
	);

	const activeFeePercent = $derived(activeMethodConfig.isMfs ? mfsFeePercent : 0);
	const estimatedFeePaisa = $derived(
		parsedAmountPaisa > 0 && activeFeePercent > 0
			? Math.round((parsedAmountPaisa * activeFeePercent) / 100)
			: 0
	);
	const estimatedNetPaisa = $derived(Math.max(0, parsedAmountPaisa - estimatedFeePaisa));
	const projectedWalletBalancePaisa = $derived(walletBalancePaisa + parsedAmountPaisa);

	const amountFeedback = $derived.by(
		(): { tone: 'idle' | 'error' | 'warn' | 'ok'; text: string } => {
			if (!amountInput.trim()) {
				return {
					tone: 'idle',
					text: i18n.isBangla
						? `সর্বনিম্ন ${formatMoney(minPayoutPaisa)} • দৈনিক বাকি ${formatMoney(dailyRemainingPaisa)}`
						: `Min ${formatMoney(minPayoutPaisa)} • Daily remaining ${formatMoney(dailyRemainingPaisa)}`
				};
			}
			if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa <= 0) {
				return {
					tone: 'error',
					text: i18n.isBangla ? 'সঠিক সংখ্যা লিখুন' : 'Please enter a valid number'
				};
			}
			if (parsedAmountPaisa < minPayoutPaisa) {
				return {
					tone: 'error',
					text: i18n.isBangla
						? `সর্বনিম্ন উত্তোলনের পরিমাণ ${formatMoney(minPayoutPaisa)}`
						: `Minimum payout amount is ${formatMoney(minPayoutPaisa)}`
				};
			}
			if (parsedAmountPaisa > availableBalancePaisa) {
				return {
					tone: 'error',
					text: i18n.isBangla
						? `উত্তোলনযোগ্য ব্যালেন্স (${formatMoney(availableBalancePaisa)}) অতিক্রম করেছে`
						: `Exceeds available balance (${formatMoney(availableBalancePaisa)})`
				};
			}
			if (parsedAmountPaisa > dailyRemainingPaisa) {
				return {
					tone: 'warn',
					text: i18n.isBangla
						? `আজকের দৈনিক সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
						: `Exceeds today's daily limit (Remaining: ${formatMoney(dailyRemainingPaisa)})`
				};
			}
			return {
				tone: 'ok',
				text: i18n.isBangla
					? `প্রসেসিং ফি: ${estimatedFeePaisa > 0 ? formatMoney(estimatedFeePaisa) : '৳০'} • নেট প্রাপ্য: ${formatMoney(estimatedNetPaisa)}`
					: `Processing fee: ${estimatedFeePaisa > 0 ? formatMoney(estimatedFeePaisa) : '৳0'} • Net receivable: ${formatMoney(estimatedNetPaisa)}`
			};
		}
	);

	// Saved account & recent payout lookup (zero hardcoded defaults)
	function getSavedDataForMethod(method: MethodKey): {
		number: string;
		name: string;
		bank: string;
		hasAny: boolean;
		source: 'saved' | 'recent' | 'none';
	} {
		if (method === 'wallet') {
			return { number: '', name: '', bank: '', hasAny: false, source: 'none' };
		}

		const saved = summary?.saved_payout_account;
		if (saved) {
			if (method === 'bkash' && (saved.bkash_number || '').trim()) {
				return {
					number: saved.bkash_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'nagad' && (saved.nagad_number || '').trim()) {
				return {
					number: saved.nagad_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'rocket' && (saved.rocket_number || '').trim()) {
				return {
					number: saved.rocket_number!.trim(),
					name: '',
					bank: '',
					hasAny: true,
					source: 'saved'
				};
			}
			if (method === 'bank') {
				const num = (saved.bank_account_number || '').trim();
				const name = (saved.bank_account_name || '').trim();
				const bank = (saved.bank_name || '').trim();
				if (num || name || bank) {
					return { number: num, name, bank, hasAny: true, source: 'saved' };
				}
			}
		}

		// Fallback to most recent payout for the same method
		const recent = payouts.find(
			(p) => (p.method || '').trim().toLowerCase() === method && (p.account_number || '').trim()
		);
		if (recent) {
			return {
				number: (recent.account_number || '').trim(),
				name: (recent.account_name || '').trim(),
				bank: '',
				hasAny: true,
				source: 'recent'
			};
		}

		return { number: '', name: '', bank: '', hasAny: false, source: 'none' };
	}

	const savedForSelected = $derived(getSavedDataForMethod(selectedMethod));

	function applySavedAccount(method: MethodKey, notify = false) {
		if (method === 'wallet') {
			accountNumber = '';
			accountName = '';
			bankName = '';
			return;
		}
		const data = getSavedDataForMethod(method);
		if (data.hasAny) {
			accountNumber = data.number;
			accountName = data.name;
			bankName = method === 'bank' ? data.bank : '';
			if (notify) {
				toast.success(
					data.source === 'saved'
						? i18n.isBangla
							? 'সেভড অ্যাকাউন্ট থেকে তথ্য পূরণ করা হয়েছে'
							: 'Filled from your saved payout account'
						: i18n.isBangla
							? 'সর্বশেষ পেআউট অ্যাকাউন্ট থেকে তথ্য পূরণ করা হয়েছে'
							: 'Filled from your most recent payout'
				);
			}
		} else if (!notify) {
			accountNumber = '';
			accountName = '';
			bankName = '';
		}
	}

	function selectMethod(method: MethodKey) {
		selectedMethod = method;
		applySavedAccount(method, false);
	}

	function setAmountFromTaka(taka: number) {
		if (taka <= 0) return;
		amountInput = String(taka);
	}

	function setPercentageAmount(pct: number) {
		const maxAllowed = Math.min(availableBalancePaisa, dailyRemainingPaisa);
		const targetPaisa = Math.floor((availableBalancePaisa * pct) / 100);
		const clampedPaisa = Math.min(targetPaisa, maxAllowed);
		const wholeTaka = Math.floor(clampedPaisa / 100);
		if (wholeTaka > 0) {
			amountInput = String(wholeTaka);
		}
	}

	// History filters & counts
	const historyCounts = $derived({
		all: payouts.length,
		pending: payouts.filter((p) => p.status === 'pending').length,
		processing: payouts.filter((p) => p.status === 'processing').length,
		completed: payouts.filter((p) => p.status === 'completed').length,
		failed_rejected: payouts.filter((p) => p.status === 'failed' || p.status === 'rejected').length,
		cancelled: payouts.filter((p) => p.status === 'cancelled').length
	});

	const filterTabs = $derived<{ key: HistoryFilter; label: string }[]>([
		{ key: 'all', label: i18n.isBangla ? 'সব' : 'All' },
		{ key: 'pending', label: i18n.isBangla ? 'অপেক্ষমান' : 'Pending' },
		{ key: 'processing', label: i18n.isBangla ? 'প্রসেসিং' : 'Processing' },
		{ key: 'completed', label: i18n.isBangla ? 'সম্পন্ন' : 'Completed' },
		{ key: 'failed_rejected', label: i18n.isBangla ? 'ব্যর্থ/রিজেক্ট' : 'Failed / Rejected' },
		{ key: 'cancelled', label: i18n.isBangla ? 'বাতিল' : 'Cancelled' }
	]);

	const filteredPayouts = $derived.by(() => {
		if (statusFilter === 'all') return payouts;
		if (statusFilter === 'failed_rejected') {
			return payouts.filter((p) => p.status === 'failed' || p.status === 'rejected');
		}
		return payouts.filter((p) => p.status === statusFilter);
	});

	// Commission ledger totals
	const commissionTotals = $derived.by(() => {
		let gross = 0;
		let commission = 0;
		let tax = 0;
		let net = 0;
		for (const c of commissions) {
			gross += Number(c.order_total) || 0;
			commission += Number(c.commission_amt) || 0;
			tax += Number(c.tax_on_commission) || 0;
			net += Number(c.net_to_merchant) || 0;
		}
		return { gross, commission, tax, net };
	});

	// Data loading via Promise.allSettled with inline error banner
	async function loadAll(isManualRefresh = false) {
		if (isManualRefresh) {
			refreshing = true;
		} else {
			loading = true;
		}
		loadError = null;

		const [sumRes, histRes, commRes] = await Promise.allSettled([
			api.get<PayoutSummary>('/restaurants/my/payouts/summary'),
			api.get<MerchantPayout[]>('/restaurants/my/payouts/history?limit=50'),
			api.get<CommissionEntry[]>('/restaurants/my/payouts/commissions?limit=50')
		]);

		const errors: string[] = [];

		if (sumRes.status === 'fulfilled' && sumRes.value.success && sumRes.value.data) {
			summary = sumRes.value.data;
		} else {
			const msg =
				sumRes.status === 'fulfilled'
					? sumRes.value.error || sumRes.value.message
					: undefined;
			errors.push(
				msg || (i18n.isBangla ? 'সামারি লোড হয়নি' : 'Failed to load summary')
			);
		}

		if (histRes.status === 'fulfilled' && histRes.value.success && Array.isArray(histRes.value.data)) {
			payouts = histRes.value.data;
		} else if (histRes.status === 'fulfilled' && histRes.value.success) {
			payouts = [];
		} else {
			const msg =
				histRes.status === 'fulfilled'
					? histRes.value.error || histRes.value.message
					: undefined;
			errors.push(
				msg || (i18n.isBangla ? 'পেআউট হিস্টোরি লোড হয়নি' : 'Failed to load payout history')
			);
		}

		if (commRes.status === 'fulfilled' && commRes.value.success && Array.isArray(commRes.value.data)) {
			commissions = commRes.value.data;
		} else if (commRes.status === 'fulfilled' && commRes.value.success) {
			commissions = [];
		} else {
			const msg =
				commRes.status === 'fulfilled'
					? commRes.value.error || commRes.value.message
					: undefined;
			errors.push(
				msg || (i18n.isBangla ? 'কমিশন ব্রেকডাউন লোড হয়নি' : 'Failed to load commissions')
			);
		}

		if (!hasInitializedMethod && (summary || payouts.length > 0)) {
			hasInitializedMethod = true;
			const saved = summary?.saved_payout_account;
			if (isValidMethod(saved?.default_method)) {
				selectedMethod = saved.default_method;
			} else if (saved?.bkash_number) {
				selectedMethod = 'bkash';
			} else if (saved?.nagad_number) {
				selectedMethod = 'nagad';
			} else if (saved?.rocket_number) {
				selectedMethod = 'rocket';
			} else if (saved?.bank_account_number) {
				selectedMethod = 'bank';
			} else if (payouts.length > 0 && isValidMethod(payouts[0].method)) {
				selectedMethod = payouts[0].method;
			}
			applySavedAccount(selectedMethod, false);
		}

		if (errors.length > 0) {
			loadError = errors.join(' • ');
		}

		loading = false;
		refreshing = false;
	}

	// CSV Export (UTF-8 BOM Blob for active tab)
	function csvCell(val: unknown): string {
		const str = val === null || val === undefined ? '' : String(val);
		if (/[",\r\n]/.test(str)) {
			return `"${str.replace(/"/g, '""')}"`;
		}
		return str;
	}

	function exportCsv() {
		const dateStamp = new Date().toISOString().slice(0, 10);
		let filename = '';
		let rows: string[][] = [];

		if (activeTab === 'history') {
			if (filteredPayouts.length === 0) {
				toast.error(
					i18n.isBangla
						? 'এক্সপোর্ট করার মতো কোনো পেআউট রেকর্ড নেই'
						: 'No payout records available to export'
				);
				return;
			}
			filename = `kazi-merchant-payouts-${dateStamp}.csv`;
			rows.push([
				'ID',
				'Date',
				'Settled At',
				'Method',
				'Status',
				'Gross (BDT)',
				'Fee (BDT)',
				'Net (BDT)',
				'Account Number',
				'Account Name',
				'Reference ID',
				'Failure Reason'
			]);
			for (const p of filteredPayouts) {
				rows.push([
					p.id,
					p.created_at,
					p.settled_at || '',
					p.method,
					p.status,
					((Number(p.amount) || 0) / 100).toFixed(2),
					((Number(p.fee) || 0) / 100).toFixed(2),
					((Number(p.net_amount) || 0) / 100).toFixed(2),
					p.account_number || '',
					p.account_name || '',
					p.reference_id || '',
					p.failure_reason || ''
				]);
			}
		} else {
			if (commissions.length === 0) {
				toast.error(
					i18n.isBangla
						? 'এক্সপোর্ট করার মতো কোনো কমিশন রেকর্ড নেই'
						: 'No commission records available to export'
				);
				return;
			}
			filename = `kazi-merchant-commissions-${dateStamp}.csv`;
			rows.push([
				'Entry ID',
				'Order Number',
				'Order ID',
				'Date',
				'Order Status',
				'Payment Method',
				'Order Total (BDT)',
				'Commission Rate (%)',
				'Commission (BDT)',
				'Tax on Commission (BDT)',
				'Net to Merchant (BDT)'
			]);
			for (const c of commissions) {
				rows.push([
					c.id,
					c.order_number || '',
					c.order_id,
					c.created_at,
					c.order_status || '',
					c.payment_method || '',
					((Number(c.order_total) || 0) / 100).toFixed(2),
					String(c.commission_rate ?? 0),
					((Number(c.commission_amt) || 0) / 100).toFixed(2),
					((Number(c.tax_on_commission) || 0) / 100).toFixed(2),
					((Number(c.net_to_merchant) || 0) / 100).toFixed(2)
				]);
			}
		}

		const csvContent = '\uFEFF' + rows.map((r) => r.map(csvCell).join(',')).join('\r\n');
		const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const link = document.createElement('a');
		link.href = url;
		link.download = filename;
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		URL.revokeObjectURL(url);

		toast.success(
			i18n.isBangla ? `CSV এক্সপোর্ট সম্পন্ন: ${filename}` : `Exported CSV: ${filename}`
		);
	}

	// Client-side validation before opening confirmation modal
	function validateAndOpenReview(e?: SubmitEvent) {
		if (e) e.preventDefault();

		if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa < minPayoutPaisa) {
			toast.error(
				i18n.isBangla
					? `সর্বনিম্ন উত্তোলনের পরিমাণ ${formatMoney(minPayoutPaisa)}`
					: `Minimum payout amount is ${formatMoney(minPayoutPaisa)}`
			);
			return;
		}

		if (parsedAmountPaisa > availableBalancePaisa) {
			toast.error(
				i18n.isBangla
					? `অপর্যাপ্ত ব্যালেন্স! সর্বোচ্চ উত্তোলনযোগ্য: ${formatMoney(availableBalancePaisa)}`
					: `Insufficient balance! Maximum available: ${formatMoney(availableBalancePaisa)}`
			);
			return;
		}

		if (parsedAmountPaisa > dailyRemainingPaisa) {
			toast.error(
				i18n.isBangla
					? `আজকের দৈনিক সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
					: `Exceeds daily payout limit (Remaining: ${formatMoney(dailyRemainingPaisa)})`
			);
			return;
		}

		if (selectedMethod === 'bkash' || selectedMethod === 'nagad') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8}$/.test(cleanNum)) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ১১ ডিজিটের বাংলাদেশি মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)'
						: 'Enter a valid 11-digit BD mobile number (e.g. 017XXXXXXXX)'
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'rocket') {
			const cleanNum = normalizeDigits(accountNumber).replace(/[\s-]/g, '');
			if (!/^01[3-9]\d{8,9}$/.test(cleanNum)) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ১১ বা ১২ ডিজিটের রকেট নম্বর দিন (যেমন: 017XXXXXXXXX)'
						: 'Enter a valid 11 or 12-digit Rocket number'
				);
				return;
			}
			accountNumber = cleanNum;
		} else if (selectedMethod === 'bank') {
			if (!bankName.trim()) {
				toast.error(
					i18n.isBangla ? 'ব্যাংকের নাম লিখুন' : 'Please enter your bank name'
				);
				return;
			}
			const cleanAcc = normalizeDigits(accountNumber).trim();
			if (cleanAcc.length < 6) {
				toast.error(
					i18n.isBangla
						? 'সঠিক ব্যাংক অ্যাকাউন্ট নম্বর দিন (কমপক্ষে ৬ অক্ষর)'
						: 'Enter a valid bank account number (min 6 characters)'
				);
				return;
			}
			accountNumber = cleanAcc;
			if (!accountName.trim()) {
				toast.error(
					i18n.isBangla
						? 'অ্যাকাউন্ট হোল্ডারের নাম লিখুন'
						: 'Please enter the account holder name'
				);
				return;
			}
		}

		showConfirmModal = true;
	}

	async function submitPayout() {
		submitting = true;
		try {
			const payload = {
				amount: parsedAmountPaisa,
				method: selectedMethod,
				account_number: selectedMethod === 'wallet' ? '' : accountNumber.trim(),
				account_name: selectedMethod === 'wallet' ? '' : accountName.trim(),
				bank_name: selectedMethod === 'bank' ? bankName.trim() : '',
				save_account: selectedMethod !== 'wallet' ? saveAccount : false
			};

			const res = await api.post('/restaurants/my/payouts/request', payload);
			if (res.success) {
				const wasWallet = selectedMethod === 'wallet';
				const netLabel = formatMoney(estimatedNetPaisa);
				showConfirmModal = false;
				amountInput = '';
				if (wasWallet) {
					toast.success(
						i18n.isBangla
							? `${netLabel} তাৎক্ষণিকভাবে আপনার কাজী ওয়ালেটে যুক্ত হয়েছে!`
							: `${netLabel} has been instantly credited to your KAZI Wallet!`
					);
				} else {
					toast.success(
						i18n.isBangla
							? `${netLabel} পেআউট অনুরোধ সফলভাবে জমা হয়েছে!`
							: `${netLabel} payout request submitted successfully!`
					);
				}
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'পেআউট অনুরোধ ব্যর্থ হয়েছে' : 'Payout request failed')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
					: 'Server connection error'
			);
		} finally {
			submitting = false;
		}
	}

	async function confirmCancelPayout() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/restaurants/my/payouts/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				const refundedAmt = formatMoney(cancelTarget.amount);
				cancelTarget = null;
				toast.success(
					i18n.isBangla
						? `পেআউট বাতিল হয়েছে — ${refundedAmt} উত্তোলনযোগ্য ব্যালেন্সে ফেরত এসেছে`
						: `Payout cancelled — ${refundedAmt} restored to your available balance`
				);
				await loadAll(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'বাতিল করতে সমস্যা হয়েছে' : 'Failed to cancel payout')
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে'
					: 'Server connection error'
			);
		} finally {
			cancelling = false;
		}
	}

	async function copyReference(refId: string, rowId: string) {
		try {
			await navigator.clipboard.writeText(refId);
			copiedId = rowId;
			toast.success(
				i18n.isBangla ? `TrxID কপি হয়েছে: ${refId}` : `Copied TrxID: ${refId}`
			);
			setTimeout(() => {
				if (copiedId === rowId) copiedId = null;
			}, 1800);
		} catch {
			toast.error(i18n.isBangla ? 'কপি করা যায়নি' : 'Failed to copy');
		}
	}

	function closeModals() {
		if (submitting || cancelling) return;
		showConfirmModal = false;
		cancelTarget = null;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && (showConfirmModal || cancelTarget)) {
			closeModals();
		}
	}

	onMount(() => {
		loadAll(false);
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'পেআউট ও সেটলমেন্ট' : 'Payouts & Settlement'} | KAZI Merchant</title>
</svelte:head>
<svelte:window onkeydown={handleKeydown} />

<div class="space-y-6 max-w-6xl pb-10">
	<!-- Header -->
	<div
		class="flex flex-col md:flex-row md:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
	>
		<div>
			<h1
				class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5"
			>
				<span
					class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
				>
					<ArrowDownToLine class="w-5 h-5" />
				</span>
				<span>{i18n.isBangla ? 'পেআউট ও সেটলমেন্ট' : 'Payouts & Settlement'}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla
					? 'উপার্জন উত্তোলন, লাইভ ফি হিসাব, ট্রানজেকশন হিস্টোরি ও কমিশন ব্রেকডাউন'
					: 'Withdraw merchant earnings, preview live fees, and audit settlement & commission ledgers'}
			</p>
		</div>

		<div class="flex items-center flex-wrap gap-2">
			<a
				href="/merchant/settings#payout-accounts"
				class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
			>
				<Settings class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
				<span>{i18n.isBangla ? 'পেআউট অ্যাকাউন্ট সেটিংস' : 'Payout Accounts'}</span>
			</a>
			<a
				href="/merchant/orders"
				class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
			>
				<ShoppingBag class="w-3.5 h-3.5 text-emerald-500" />
				<span>{i18n.isBangla ? 'অর্ডারসমূহ' : 'Orders'}</span>
			</a>
			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={exportCsv}
				disabled={loading}
				class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
			>
				<Download class="w-3.5 h-3.5 mr-1.5 text-sky-500" />
				<span>{i18n.isBangla ? 'CSV এক্সপোর্ট' : 'Export CSV'}</span>
			</Button>
			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={() => loadAll(true)}
				disabled={refreshing || loading}
				class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	<!-- Inline Error Retry Banner -->
	{#if loadError}
		<div
			role="alert"
			class="rounded-2xl border border-rose-200 dark:border-rose-500/30 bg-rose-50/90 dark:bg-rose-500/10 px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
		>
			<div class="flex items-start gap-2.5 text-xs text-rose-700 dark:text-rose-300">
				<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
				<div>
					<p class="font-bold">
						{i18n.isBangla
							? 'কিছু তথ্য লোড করতে সমস্যা হয়েছে'
							: 'Some payout data could not be loaded'}
					</p>
					<p class="opacity-90 mt-0.5">{loadError}</p>
				</div>
			</div>
			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={() => loadAll(true)}
				disabled={refreshing}
				class="rounded-xl text-xs font-bold border-rose-300 dark:border-rose-500/40 text-rose-700 dark:text-rose-200 hover:bg-rose-100 dark:hover:bg-rose-500/20 shrink-0 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'পুনরায় চেষ্টা করুন' : 'Retry'}</span>
			</Button>
		</div>
	{/if}

	{#if loading}
		<!-- Loading Skeletons -->
		<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
			{#each [1, 2, 3, 4, 5] as idx (idx)}
				<div
					class="h-36 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse {idx === 1 ? 'col-span-2 lg:col-span-1' : ''}"
				>
					<div class="h-3 w-24 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
					<div class="h-7 w-28 bg-slate-200 dark:bg-slate-800 rounded mb-4"></div>
					<div class="h-2.5 w-full bg-slate-200 dark:bg-slate-800 rounded"></div>
				</div>
			{/each}
		</div>
		<div
			class="h-96 rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-6 animate-pulse"
		>
			<div class="h-5 w-48 bg-slate-200 dark:bg-slate-800 rounded mb-6"></div>
			<div class="grid grid-cols-2 sm:grid-cols-5 gap-3 mb-6">
				{#each [1, 2, 3, 4, 5] as m (m)}
					<div class="h-20 rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
				{/each}
			</div>
			<div class="h-28 rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
		</div>
	{:else}
		<!-- 5 KPI Summary Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-5 gap-3.5">
			<!-- Card 1: Available Balance (Hero Indigo + Daily Limit Progress) -->
			<div
				class="col-span-2 lg:col-span-1 relative overflow-hidden rounded-2xl bg-gradient-to-br from-[#5B4DFF] via-indigo-600 to-violet-700 p-4 text-white shadow-lg shadow-[#5B4DFF]/20 flex flex-col justify-between"
			>
				<div class="flex items-start justify-between gap-2">
					<div>
						<p class="text-[11px] font-semibold text-white/80">
							{i18n.isBangla ? 'উত্তোলনযোগ্য ব্যালেন্স' : 'Available Balance'}
						</p>
						<p class="text-2xl font-black font-mono tracking-tight mt-1">
							{formatMoney(availableBalancePaisa)}
						</p>
					</div>
					<span class="w-8 h-8 rounded-xl bg-white/15 flex items-center justify-center shrink-0">
						<Wallet class="w-4 h-4 text-white" />
					</span>
				</div>

				<div class="mt-3.5 pt-2.5 border-t border-white/15 space-y-1.5">
					<div class="flex items-center justify-between text-[10px] font-semibold text-white/85">
						<span>{i18n.isBangla ? 'দৈনিক সীমা' : 'Daily Limit'}</span>
						<span class="font-mono">{formatNumber(dailyProgressPct)}%</span>
					</div>
					<div class="h-1.5 w-full rounded-full bg-white/20 overflow-hidden">
						<div
							class="h-full rounded-full bg-white transition-all duration-300"
							style="width: {dailyProgressPct}%"
						></div>
					</div>
					<p class="text-[10px] text-white/80 font-mono truncate">
						{formatMoney(todayPayoutsPaisa)} / {formatMoney(maxDailyPayoutPaisa)}
					</p>
				</div>
			</div>

			<!-- Card 2: Pending Payouts -->
			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
			>
				<div class="flex items-start justify-between gap-2">
					<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'অপেক্ষমান পেআউট' : 'Pending Payouts'}
					</p>
					<span
						class="w-7 h-7 rounded-lg bg-amber-50 dark:bg-amber-500/15 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0"
					>
						<Clock class="w-3.5 h-3.5" />
					</span>
				</div>
				<p class="text-xl font-black font-mono text-amber-600 dark:text-amber-400 mt-1.5">
					{formatMoney(pendingPayoutsPaisa)}
				</p>
				<div class="mt-3 flex items-center gap-1.5">
					<span
						class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200/80 dark:border-amber-500/30"
					>
						{i18n.isBangla
							? `${formatNumber(pendingCount)} টি রিকোয়েস্ট`
							: `${pendingCount} ${pendingCount === 1 ? 'request' : 'requests'}`}
					</span>
				</div>
			</div>

			<!-- Card 3: This Month Revenue -->
			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
			>
				<div class="flex items-start justify-between gap-2">
					<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'এই মাসের রেভিনিউ' : 'This Month Revenue'}
					</p>
					<span
						class="w-7 h-7 rounded-lg bg-sky-50 dark:bg-sky-500/15 text-sky-600 dark:text-sky-400 flex items-center justify-center shrink-0"
					>
						<TrendingUp class="w-3.5 h-3.5" />
					</span>
				</div>
				<p class="text-xl font-black font-mono text-slate-900 dark:text-white mt-1.5">
					{formatMoney(thisMonthRevenuePaisa)}
				</p>
				<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-3 leading-snug">
					{i18n.isBangla ? 'কমিশন:' : 'Comm:'}
					<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
						{formatMoney(thisMonthCommissionPaisa)}
					</span>
					<span class="text-slate-400 dark:text-slate-500">
						({formatNumber(commissionRate)}%)
					</span>
				</p>
			</div>

			<!-- Card 4: Total Paid Out -->
			<div
				class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 flex flex-col justify-between"
			>
				<div class="flex items-start justify-between gap-2">
					<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						{i18n.isBangla ? 'সর্বমোট উত্তোলিত' : 'Total Paid Out'}
					</p>
					<span
						class="w-7 h-7 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0"
					>
						<CheckCircle2 class="w-3.5 h-3.5" />
					</span>
				</div>
				<p class="text-xl font-black font-mono text-emerald-600 dark:text-emerald-400 mt-1.5">
					{formatMoney(totalPaidOutPaisa)}
				</p>
				<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-3 leading-snug">
					{#if totalFeesPaidPaisa > 0}
						{i18n.isBangla ? 'মোট প্রসেসিং ফি:' : 'Total fees paid:'}
						<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
							{formatMoney(totalFeesPaidPaisa)}
						</span>
					{:else if summary?.lifetime_net && summary.lifetime_net > 0}
						{i18n.isBangla ? 'মোট নেট উপার্জন:' : 'Lifetime net:'}
						<span class="font-mono font-bold text-slate-700 dark:text-slate-300">
							{formatMoney(summary.lifetime_net)}
						</span>
					{:else}
						{i18n.isBangla ? 'সেটলড উত্তোলনসমূহ' : 'Settled withdrawals'}
					{/if}
				</p>
			</div>

			<!-- Card 5: KAZI Wallet -->
			<div
				class="rounded-2xl border border-violet-200/80 dark:border-violet-500/30 bg-violet-50/40 dark:bg-violet-500/10 p-4 flex flex-col justify-between"
			>
				<div class="flex items-start justify-between gap-2">
					<p class="text-[11px] font-semibold text-violet-700 dark:text-violet-300">
						{i18n.isBangla ? 'কাজী ওয়ালেট' : 'KAZI Wallet'}
					</p>
					<span
						class="w-7 h-7 rounded-lg bg-[#5B4DFF]/15 dark:bg-[#5B4DFF]/30 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
					>
						<Zap class="w-3.5 h-3.5" />
					</span>
				</div>
				<p class="text-xl font-black font-mono text-[#5B4DFF] dark:text-violet-300 mt-1.5">
					{formatMoney(walletBalancePaisa)}
				</p>
				<div class="mt-3">
					<span
						class="inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-bold bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/25 text-[#5B4DFF] dark:text-violet-200 border border-[#5B4DFF]/20 dark:border-violet-400/30"
					>
						{i18n.isBangla ? 'তাৎক্ষণিক ⚡ • ০% ফি' : 'Instant ⚡ • 0% Fee'}
					</span>
				</div>
			</div>
		</div>

		<!-- Smart Method-Aware Payout Request Form + Live Fee Calculator -->
		<form
			onsubmit={validateAndOpenReview}
			class="rounded-3xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-xs space-y-6"
		>
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
				<div>
					<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<span>{i18n.isBangla ? 'নতুন উত্তোলন অনুরোধ' : 'New Payout Request'}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla
							? 'পেমেন্ট মাধ্যম বেছে নিন, পরিমাণ লিখুন এবং লাইভ ফি ও নেট প্রাপ্য দেখে নিশ্চিত করুন'
							: 'Choose your payout channel, enter the amount, and review live fees before confirming'}
					</p>
				</div>
				<span
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 text-[11px] font-bold text-slate-600 dark:text-slate-300 self-start sm:self-auto"
				>
					<ShieldCheck class="w-3.5 h-3.5 text-emerald-500" />
					<span>
						{i18n.isBangla
							? `সর্বনিম্ন ${formatMoney(minPayoutPaisa)}`
							: `Min ${formatMoney(minPayoutPaisa)}`}
					</span>
				</span>
			</div>

			<!-- Step 1: Payment Method Radio Group -->
			<div class="space-y-2.5">
				<span
					id="payout-method-label"
					class="block text-xs font-bold text-slate-700 dark:text-slate-200"
				>
					{i18n.isBangla ? '১. পেমেন্ট মাধ্যম নির্বাচন করুন' : '1. Select Payout Method'}
				</span>
				<div
					role="radiogroup"
					aria-labelledby="payout-method-label"
					class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5"
				>
					{#each METHODS as m (m.value)}
						{@const Icon = m.icon}
						{@const isSelected = selectedMethod === m.value}
						<button
							type="button"
							role="radio"
							aria-checked={isSelected}
							onclick={() => selectMethod(m.value)}
							class="text-left rounded-2xl border p-3 transition-all cursor-pointer flex flex-col justify-between gap-2.5 {isSelected
								? m.activeRing
								: 'border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/60 hover:border-slate-300 dark:hover:border-slate-700'}"
						>
							<div class="flex items-center justify-between gap-2">
								<span
									class="w-8 h-8 rounded-xl {m.iconBg} text-white flex items-center justify-center shrink-0 shadow-xs"
								>
									<Icon class="w-4 h-4" />
								</span>
								{#if isSelected}
									<span
										class="w-5 h-5 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shrink-0"
									>
										<Check class="w-3 h-3" />
									</span>
								{/if}
							</div>
							<div>
								<p class="text-xs font-black text-slate-900 dark:text-white leading-tight">
									{getMethodLabel(m)}
								</p>
								<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5">
									{getMethodSubtitle(m)}
								</p>
							</div>
						</button>
					{/each}
				</div>
			</div>

			<!-- Step 2: Amount + Presets + Live Fee & Net Preview Strip -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
				<div class="lg:col-span-6 space-y-3">
					<label
						for="payout-amount-input"
						class="block text-xs font-bold text-slate-700 dark:text-slate-200"
					>
						{i18n.isBangla ? '২. উত্তোলনের পরিমাণ (টাকায়)' : '2. Withdrawal Amount (BDT)'}
					</label>

					<div class="relative">
						<span
							class="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400 dark:text-slate-500 font-black text-base select-none"
						>
							৳
						</span>
						<input
							id="payout-amount-input"
							type="text"
							inputmode="decimal"
							autocomplete="off"
							bind:value={amountInput}
							placeholder={i18n.isBangla ? 'যেমন: ৫০০ বা 1000' : 'e.g. 500 or 1000'}
							class="w-full pl-9 pr-16 py-3 rounded-2xl border text-base font-black font-mono bg-white dark:bg-slate-950 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none transition-all {amountFeedback.tone === 'error'
								? 'border-rose-400 focus:border-rose-500 focus:ring-2 focus:ring-rose-500/20'
								: amountFeedback.tone === 'warn'
									? 'border-amber-400 focus:border-amber-500 focus:ring-2 focus:ring-amber-500/20'
									: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20'}"
						/>
						{#if amountInput}
							<button
								type="button"
								onclick={() => (amountInput = '')}
								aria-label={i18n.isBangla ? 'পরিমাণ মুছুন' : 'Clear amount'}
								class="absolute right-3 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
							>
								<X class="w-4 h-4" />
							</button>
						{/if}
					</div>

					<!-- Quick Preset Chips -->
					<div class="flex flex-wrap gap-1.5">
						{#each PRESET_AMOUNTS as amt (amt)}
							{@const exceeds = amt * 100 > availableBalancePaisa}
							<button
								type="button"
								disabled={exceeds}
								onclick={() => setAmountFromTaka(amt)}
								class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold font-mono transition-colors {exceeds
									? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
									: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:hover:border-violet-400 dark:hover:text-violet-300 cursor-pointer'}"
							>
								৳{amt.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
							</button>
						{/each}
						<button
							type="button"
							disabled={availableBalancePaisa < minPayoutPaisa}
							onclick={() => setPercentageAmount(50)}
							class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
							minPayoutPaisa
								? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
								: 'border-indigo-200 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-violet-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/25 cursor-pointer'}"
						>
							{i18n.isBangla ? '৫০%' : '50%'}
						</button>
						<button
							type="button"
							disabled={availableBalancePaisa < minPayoutPaisa}
							onclick={() => setPercentageAmount(100)}
							class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-colors {availableBalancePaisa <
							minPayoutPaisa
								? 'border-slate-100 dark:border-slate-800 bg-slate-50 dark:bg-slate-900/50 text-slate-300 dark:text-slate-600 cursor-not-allowed'
								: 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-500/25 cursor-pointer'}"
						>
							{i18n.isBangla ? 'সব ব্যালেন্স' : 'All Balance'}
						</button>
					</div>

					<!-- Amount Feedback Line -->
					<p
						class="text-[11px] font-semibold {amountFeedback.tone === 'error'
							? 'text-rose-600 dark:text-rose-400'
							: amountFeedback.tone === 'warn'
								? 'text-amber-600 dark:text-amber-400'
								: amountFeedback.tone === 'ok'
									? 'text-emerald-600 dark:text-emerald-400'
									: 'text-slate-500 dark:text-slate-400'}"
					>
						{amountFeedback.text}
					</p>

					<!-- Live Fee & Net Receivable Preview Strip -->
					<div
						class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/70 p-3.5 space-y-2.5"
					>
						<div class="flex items-center justify-between text-[11px] font-bold text-slate-600 dark:text-slate-300">
							<span class="inline-flex items-center gap-1.5">
								<Calculator class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
								<span>
									{i18n.isBangla ? 'লাইভ ফি ও নেট হিসাব' : 'Live Fee & Net Preview'}
								</span>
							</span>
							<span
								class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeFeePercent > 0
									? 'bg-amber-100 text-amber-700 dark:bg-amber-500/15 dark:text-amber-300'
									: 'bg-emerald-100 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'}"
							>
								{i18n.isBangla
									? `${formatNumber(activeFeePercent)}% প্রসেসিং ফি`
									: `${activeFeePercent}% Processing Fee`}
							</span>
						</div>

						<div class="grid grid-cols-3 gap-2 pt-1 border-t border-slate-200/70 dark:border-slate-800">
							<div>
								<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
									{i18n.isBangla ? 'উত্তোলন পরিমাণ' : 'Gross Amount'}
								</p>
								<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
									{formatMoney(parsedAmountPaisa)}
								</p>
							</div>
							<div>
								<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
									{i18n.isBangla
										? `− ফি (${formatNumber(activeFeePercent)}%)`
										: `− Fee (${activeFeePercent}%)`}
								</p>
								<p
									class="text-sm font-black font-mono mt-0.5 {estimatedFeePaisa > 0
										? 'text-rose-600 dark:text-rose-400'
										: 'text-emerald-600 dark:text-emerald-400'}"
								>
									{estimatedFeePaisa > 0
										? `-${formatMoney(estimatedFeePaisa)}`
										: i18n.isBangla
											? '৳০'
											: '৳0'}
								</p>
							</div>
							<div class="text-right">
								<p class="text-[10px] font-bold text-[#5B4DFF] dark:text-violet-400">
									{i18n.isBangla ? '= নেট প্রাপ্য' : '= Net Receivable'}
								</p>
								<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
									{formatMoney(estimatedNetPaisa)}
								</p>
							</div>
						</div>
					</div>
				</div>

				<!-- Step 3: Dynamic Method-Specific Account Fields -->
				<div class="lg:col-span-6 space-y-3.5">
					<div class="flex items-center justify-between gap-2 flex-wrap">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-200">
							{i18n.isBangla ? '৩. প্রাপক অ্যাকাউন্ট তথ্য' : '3. Destination Account Details'}
						</span>
						{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
							<button
								type="button"
								onclick={() => applySavedAccount(selectedMethod, true)}
								class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 hover:bg-[#5B4DFF]/15 dark:hover:bg-[#5B4DFF]/30 text-[11px] font-bold transition-colors cursor-pointer"
							>
								<BookmarkCheck class="w-3.5 h-3.5" />
								<span>
									{i18n.isBangla
										? 'সেভড অ্যাকাউন্ট থেকে পূরণ করুন'
										: 'Fill from saved account'}
								</span>
							</button>
						{/if}
					</div>

					{#if selectedMethod === 'wallet'}
						<!-- KAZI Wallet Instant Credit Preview -->
						<div
							class="rounded-2xl border border-violet-200/90 dark:border-violet-500/30 bg-gradient-to-br from-violet-50/90 to-indigo-50/70 dark:from-violet-500/15 dark:to-indigo-500/10 p-4 space-y-3"
						>
							<div class="flex items-start gap-3">
								<span
									class="w-10 h-10 rounded-2xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-sm"
								>
									<Zap class="w-5 h-5" />
								</span>
								<div>
									<p class="text-sm font-black text-slate-900 dark:text-white">
										{i18n.isBangla
											? 'কাজী ওয়ালেট তাৎক্ষণিক ক্রেডিট'
											: 'KAZI Wallet Instant Credit'}
									</p>
									<p class="text-xs text-slate-600 dark:text-slate-300 mt-0.5 leading-relaxed">
										{i18n.isBangla
											? 'কোনো প্রসেসিং ফি নেই (০%) এবং কোনো অ্যাকাউন্ট নম্বরের প্রয়োজন নেই — অনুমোদনের অপেক্ষা ছাড়াই তাৎক্ষণিক ব্যালেন্স যুক্ত হবে।'
											: 'Zero processing fee (0%) and no account number required — credited immediately to your KAZI Wallet.'}
									</p>
								</div>
							</div>

							<div
								class="rounded-xl bg-white/85 dark:bg-slate-900/80 border border-violet-200/70 dark:border-violet-500/25 p-3 flex items-center justify-between gap-2 text-xs"
							>
								<div>
									<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
										{i18n.isBangla ? 'বর্তমান ওয়ালেট ব্যালেন্স' : 'Current Wallet Balance'}
									</p>
									<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
										{formatMoney(walletBalancePaisa)}
									</p>
								</div>
								<ArrowRight class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400 shrink-0" />
								<div class="text-right">
									<p class="text-[10px] font-semibold text-violet-600 dark:text-violet-300">
										{i18n.isBangla ? 'নতুন ব্যালেন্স' : 'New Balance'}
									</p>
									<p class="text-base font-black font-mono text-[#5B4DFF] dark:text-violet-300 mt-0.5">
										{formatMoney(projectedWalletBalancePaisa)}
									</p>
								</div>
							</div>
						</div>
					{:else if selectedMethod === 'bank'}
						<!-- Bank Transfer Fields -->
						<div class="space-y-3">
							<div>
								<label
									for="payout-bank-name"
									class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
								>
									{i18n.isBangla ? 'ব্যাংকের নাম *' : 'Bank Name *'}
								</label>
								<div class="relative">
									<Landmark
										class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
									/>
									<input
										id="payout-bank-name"
										type="text"
										bind:value={bankName}
										placeholder={i18n.isBangla ? 'যেমন: BRAC Bank' : 'e.g. BRAC Bank'}
										class="w-full pl-9 pr-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
									/>
								</div>
								<div class="flex flex-wrap gap-1.5 mt-2">
									{#each BANK_SUGGESTIONS as bank (bank)}
										<button
											type="button"
											onclick={() => (bankName = bank)}
											class="px-2 py-1 rounded-lg border text-[10px] font-bold transition-colors cursor-pointer {bankName ===
											bank
												? 'border-blue-500 bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300'
												: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/60 text-slate-600 dark:text-slate-300 hover:border-blue-400'}"
										>
											{bank}
										</button>
									{/each}
								</div>
							</div>

							<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
								<div>
									<label
										for="payout-account-number"
										class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
									>
										{i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট নম্বর *' : 'Bank Account Number *'}
									</label>
									<input
										id="payout-account-number"
										type="text"
										bind:value={accountNumber}
										placeholder={i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account number'}
										class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
									/>
								</div>
								<div>
									<label
										for="payout-account-name"
										class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
									>
										{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম *' : 'Account Holder Name *'}
									</label>
									<input
										id="payout-account-name"
										type="text"
										bind:value={accountName}
										placeholder={i18n.isBangla ? 'হোল্ডারের পূর্ণ নাম' : 'Full holder name'}
										class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
									/>
								</div>
							</div>
						</div>
					{:else}
						<!-- MFS Fields (bKash / Nagad / Rocket) -->
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div>
								<label
									for="payout-account-number"
									class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
								>
									{#if selectedMethod === 'rocket'}
										{i18n.isBangla ? 'রকেট নম্বর (১১–১২ ডিজিট) *' : 'Rocket Number (11–12 digits) *'}
									{:else}
										{i18n.isBangla
											? `${getMethodLabel(activeMethodConfig)} নম্বর (১১ ডিজিট) *`
											: `${getMethodLabel(activeMethodConfig)} Number (11 digits) *`}
									{/if}
								</label>
								<input
									id="payout-account-number"
									type="tel"
									inputmode="numeric"
									bind:value={accountNumber}
									placeholder={selectedMethod === 'rocket' ? '017XXXXXXXXX' : '017XXXXXXXX'}
									class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
								/>
							</div>
							<div>
								<label
									for="payout-account-name"
									class="block text-[11px] font-bold text-slate-600 dark:text-slate-300 mb-1"
								>
									{i18n.isBangla ? 'অ্যাকাউন্ট নাম (ঐচ্ছিক)' : 'Account Name (Optional)'}
								</label>
								<input
									id="payout-account-name"
									type="text"
									bind:value={accountName}
									placeholder={i18n.isBangla ? 'অ্যাকাউন্টের নাম' : 'Account holder name'}
									class="w-full px-3 py-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-sm text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
								/>
							</div>
						</div>
					{/if}

					{#if selectedMethod !== 'wallet'}
						<div class="flex items-center gap-2 pt-1">
							<input
								id="payout-save-account"
								type="checkbox"
								bind:checked={saveAccount}
								class="w-4 h-4 rounded border-slate-300 dark:border-slate-600 text-[#5B4DFF] focus:ring-[#5B4DFF] cursor-pointer"
							/>
							<label
								for="payout-save-account"
								class="text-xs font-semibold text-slate-600 dark:text-slate-300 cursor-pointer select-none"
							>
								{i18n.isBangla
									? 'পরবর্তী বারের জন্য সেভ রাখুন'
									: 'Save this account for future payouts'}
							</label>
						</div>
					{/if}

					<div class="pt-2 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? `আনুমানিক সময়: ${activeMethodConfig.etaBn}`
								: `Estimated time: ${activeMethodConfig.etaEn}`}
						</p>
						<Button
							type="submit"
							disabled={submitting || availableBalancePaisa < minPayoutPaisa}
							class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold h-11 px-6 shadow-md shadow-[#5B4DFF]/20 cursor-pointer"
						>
							<ArrowDownToLine class="w-4 h-4 mr-2" />
							<span>
								{selectedMethod === 'wallet'
									? i18n.isBangla
										? 'ওয়ালেটে তাৎক্ষণিক নিন'
										: 'Credit to Wallet Instantly'
									: i18n.isBangla
										? 'রিভিউ ও উত্তোলন করুন'
										: 'Review & Request Payout'}
							</span>
						</Button>
					</div>
				</div>
			</div>
		</form>

		<!-- 2-Tab History & Commission Ledger -->
		<div
			class="rounded-3xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs"
		>
			<!-- Tab Header Bar -->
			<div
				class="px-5 py-4 border-b border-slate-200/80 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
			>
				<div
					role="tablist"
					aria-label={i18n.isBangla ? 'লেজার ট্যাবসমূহ' : 'Ledger Tabs'}
					class="inline-flex items-center p-1 rounded-2xl bg-slate-100 dark:bg-slate-800/80 self-start"
				>
					<button
						type="button"
						role="tab"
						aria-selected={activeTab === 'history'}
						onclick={() => (activeTab = 'history')}
						class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
						'history'
							? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-violet-300 shadow-xs'
							: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
					>
						<History class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'পেআউট হিস্টোরি' : 'Payout History'}</span>
						<span
							class="ml-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-mono {activeTab === 'history'
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/25 text-[#5B4DFF] dark:text-violet-300'
								: 'bg-slate-200/80 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{formatNumber(payouts.length)}
						</span>
					</button>
					<button
						type="button"
						role="tab"
						aria-selected={activeTab === 'commission'}
						onclick={() => (activeTab = 'commission')}
						class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer {activeTab ===
						'commission'
							? 'bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-violet-300 shadow-xs'
							: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
					>
						<Receipt class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'কমিশন ব্রেকডাউন' : 'Commission Breakdown'}</span>
						<span
							class="ml-0.5 px-1.5 py-0.5 rounded-full text-[10px] font-mono {activeTab ===
							'commission'
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/25 text-[#5B4DFF] dark:text-violet-300'
								: 'bg-slate-200/80 dark:bg-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{formatNumber(commissions.length)}
						</span>
					</button>
				</div>

				<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
					{#if activeTab === 'history'}
						{i18n.isBangla
							? `সর্বশেষ ${formatNumber(payouts.length)} টি পেআউট রেকর্ড`
							: `Showing latest ${payouts.length} payout records`}
					{:else}
						{i18n.isBangla
							? `সর্বশেষ ${formatNumber(commissions.length)} টি অর্ডার কমিশন`
							: `Showing latest ${commissions.length} order commissions`}
					{/if}
				</p>
			</div>

			{#if activeTab === 'history'}
				<!-- Status Filter Pills -->
				<div
					class="px-5 py-3 border-b border-slate-100 dark:border-slate-800/80 bg-slate-50/50 dark:bg-slate-950/40 flex items-center flex-wrap gap-1.5"
				>
					{#each filterTabs as f (f.key)}
						{@const count = historyCounts[f.key]}
						{@const isActive = statusFilter === f.key}
						<button
							type="button"
							onclick={() => (statusFilter = f.key)}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-[11px] font-bold transition-all cursor-pointer border {isActive
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
								: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-300 dark:hover:border-slate-600'}"
						>
							<span>{f.label}</span>
							<span
								class="px-1.5 py-0.2 rounded-full text-[10px] font-mono {isActive
									? 'bg-white/20 text-white'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400'}"
							>
								{formatNumber(count)}
							</span>
						</button>
					{/each}
				</div>

				<!-- Payout History List -->
				{#if filteredPayouts.length === 0}
					<div class="p-12 text-center space-y-2">
						<div
							class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
						>
							<History class="w-6 h-6" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							{i18n.isBangla ? 'কোনো পেআউট রেকর্ড পাওয়া যায়নি' : 'No payout records found'}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{statusFilter === 'all'
								? i18n.isBangla
									? 'উপরের ফর্ম থেকে আপনার প্রথম উত্তোলন অনুরোধ জমা দিন।'
									: 'Submit your first payout request using the form above.'
								: i18n.isBangla
									? 'এই স্ট্যাটাসে কোনো পেআউট নেই।'
									: 'There are no payouts with this status.'}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each filteredPayouts as p (p.id)}
							{@const mCfg = getMethodConfig(p.method)}
							{@const MethodIcon = mCfg.icon}
							{@const st = getStatusBadge(p.status)}
							<div
								class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-start justify-between gap-4 hover:bg-slate-50/70 dark:hover:bg-slate-800/30 transition-colors"
							>
								<div class="flex items-start gap-3.5 min-w-0">
									<div
										class="w-10 h-10 rounded-xl {mCfg.iconBg} text-white flex items-center justify-center shrink-0 mt-0.5 shadow-xs"
									>
										<MethodIcon class="w-5 h-5" />
									</div>

									<div class="min-w-0 space-y-1.5">
										<div class="flex items-center flex-wrap gap-2">
											<span class="text-base font-black font-mono text-slate-900 dark:text-white">
												{formatMoney(p.net_amount)}
											</span>
											<Badge class="{st.cls} border text-[10px] font-bold">
												{st.label}
											</Badge>
											<span
												class="inline-flex items-center px-2 py-0.5 rounded-lg border text-[10px] font-bold {mCfg.pillCls}"
											>
												{getMethodLabel(mCfg)}
											</span>
										</div>

										<!-- Gross & Fee Breakdown when fee > 0 -->
										{#if p.fee > 0}
											<div
												class="flex items-center flex-wrap gap-x-2.5 gap-y-0.5 text-[11px] text-slate-500 dark:text-slate-400 font-mono"
											>
												<span>
													{i18n.isBangla ? 'মোট:' : 'Gross:'}
													<strong class="text-slate-700 dark:text-slate-200">
														{formatMoney(p.amount)}
													</strong>
												</span>
												<span>•</span>
												<span class="text-rose-600 dark:text-rose-400">
													{i18n.isBangla ? 'ফি:' : 'Fee:'} -{formatMoney(p.fee)}
												</span>
												<span>•</span>
												<span class="text-emerald-600 dark:text-emerald-400 font-bold">
													{i18n.isBangla ? 'নেট:' : 'Net:'} {formatMoney(p.net_amount)}
												</span>
											</div>
										{/if}

										<!-- Account Info -->
										<div class="flex items-center flex-wrap gap-x-2 gap-y-0.5 text-xs">
											{#if mCfg.value === 'wallet'}
												<span class="font-semibold text-[#5B4DFF] dark:text-violet-300">
													{i18n.isBangla
														? 'কাজী ওয়ালেট (তাৎক্ষণিক ক্রেডিট)'
														: 'KAZI Wallet (Instant Credit)'}
												</span>
											{:else}
												{#if p.account_number}
													<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
														{p.account_number}
													</span>
												{/if}
												{#if p.account_name}
													<span class="text-slate-500 dark:text-slate-400">
														({p.account_name})
													</span>
												{/if}
											{/if}
										</div>

										<!-- Timestamps -->
										<div
											class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400"
										>
											<span class="inline-flex items-center gap-1">
												<Clock class="w-3 h-3" />
												{i18n.isBangla ? 'অনুরোধ:' : 'Requested:'}
												{formatDateTime(p.created_at)}
											</span>
											{#if p.settled_at}
												<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
													<CheckCircle2 class="w-3 h-3" />
													{i18n.isBangla ? 'সেটলড:' : 'Settled:'}
													{formatDateTime(p.settled_at)}
												</span>
											{/if}
										</div>

										<!-- Reference ID (TrxID) with 1-click Copy -->
										{#if p.reference_id}
											<div class="pt-0.5">
												<span
													class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200/80 dark:border-emerald-500/30 text-[11px] font-mono font-bold text-emerald-700 dark:text-emerald-300"
												>
													<span>TrxID: {p.reference_id}</span>
													<button
														type="button"
														onclick={() => copyReference(p.reference_id!, p.id)}
														aria-label={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
														title={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
														class="p-0.5 rounded hover:bg-emerald-200/60 dark:hover:bg-emerald-500/25 transition-colors cursor-pointer"
													>
														{#if copiedId === p.id}
															<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-300" />
														{:else}
															<Copy class="w-3.5 h-3.5" />
														{/if}
													</button>
												</span>
											</div>
										{/if}

										<!-- Failure / Rejection Reason Callout -->
										{#if p.failure_reason}
											<div
												class="mt-1.5 inline-flex items-start gap-2 px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-xs text-rose-700 dark:text-rose-300"
											>
												<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
												<span>
													<strong>
														{p.status === 'cancelled'
															? i18n.isBangla
																? 'বাতিলের কারণ:'
																: 'Cancel Reason:'
															: p.status === 'rejected'
																? i18n.isBangla
																	? 'রিজেকশনের কারণ:'
																	: 'Rejection Reason:'
																: i18n.isBangla
																	? 'ব্যর্থতার কারণ:'
																	: 'Failure Reason:'}
													</strong>
													{p.failure_reason}
												</span>
											</div>
										{/if}
									</div>
								</div>

								{#if p.status === 'pending'}
									<div class="shrink-0 sm:self-center">
										<Button
											type="button"
											variant="outline"
											size="sm"
											onclick={() => (cancelTarget = p)}
											class="rounded-xl text-xs font-bold border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 bg-rose-50/50 dark:bg-rose-500/10 hover:bg-rose-100 dark:hover:bg-rose-500/20 cursor-pointer"
										>
											<Ban class="w-3.5 h-3.5 mr-1.5" />
											<span>{i18n.isBangla ? 'বাতিল করুন' : 'Cancel'}</span>
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{:else}
				<!-- Tab 2: Commission Breakdown Ledger -->
				{#if commissions.length === 0}
					<div class="p-12 text-center space-y-2">
						<div
							class="w-12 h-12 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto"
						>
							<Percent class="w-6 h-6" />
						</div>
						<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
							{i18n.isBangla ? 'কোনো কমিশন রেকর্ড নেই' : 'No commission records yet'}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? 'অর্ডার ডেলিভারি সম্পন্ন হলে প্রতিটি অর্ডারের কমিশন ও নেট প্রাপ্য এখানে দেখাবে।'
								: 'Commission breakdown and net payouts for delivered orders will appear here.'}
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each commissions as c (c.id)}
							{@const pmBadge = getPaymentMethodBadge(c.payment_method)}
							<div
								class="p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-slate-50/70 dark:hover:bg-slate-800/30 transition-colors"
							>
								<div class="space-y-1.5 min-w-0">
									<div class="flex items-center flex-wrap gap-2">
										<span class="text-sm font-black font-mono text-slate-900 dark:text-white">
											{formatOrderRef(c)}
										</span>
										{#if c.payment_method}
											<span
												class="inline-flex items-center px-2 py-0.5 rounded-lg border text-[10px] font-bold {pmBadge.cls}"
											>
												{pmBadge.label}
											</span>
										{/if}
										{#if c.order_status}
											<span
												class="inline-flex items-center px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-[10px] font-bold text-slate-600 dark:text-slate-300 capitalize"
											>
												{c.order_status}
											</span>
										{/if}
									</div>

									<div
										class="flex items-center flex-wrap gap-x-3 gap-y-1 text-xs text-slate-600 dark:text-slate-300"
									>
										<span>
											{i18n.isBangla ? 'অর্ডার মোট:' : 'Order Total:'}
											<strong class="font-mono text-slate-900 dark:text-white">
												{formatMoney(c.order_total)}
											</strong>
										</span>
										<span class="text-slate-300 dark:text-slate-700">|</span>
										<span class="text-rose-600 dark:text-rose-400">
											{i18n.isBangla
												? `কমিশন (${formatNumber(c.commission_rate)}%):`
												: `Commission (${c.commission_rate}%):`}
											<strong class="font-mono">-{formatMoney(c.commission_amt)}</strong>
										</span>
										{#if c.tax_on_commission && c.tax_on_commission > 0}
											<span class="text-slate-300 dark:text-slate-700">|</span>
											<span class="text-amber-600 dark:text-amber-400">
												{i18n.isBangla ? 'ভ্যাট/ট্যাক্স:' : 'Tax:'}
												<strong class="font-mono">-{formatMoney(c.tax_on_commission)}</strong>
											</span>
										{/if}
									</div>

									<p class="text-[11px] text-slate-400 dark:text-slate-500 inline-flex items-center gap-1">
										<Clock class="w-3 h-3" />
										<span>{formatDateTime(c.created_at)}</span>
									</p>
								</div>

								<div class="sm:text-right shrink-0 flex sm:flex-col items-baseline sm:items-end justify-between gap-1 pt-2 sm:pt-0 border-t sm:border-t-0 border-slate-100 dark:border-slate-800">
									<span class="text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500">
										{i18n.isBangla ? 'মার্চেন্ট নেট' : 'Net to Merchant'}
									</span>
									<span class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400">
										{formatMoney(c.net_to_merchant)}
									</span>
								</div>
							</div>
						{/each}
					</div>

					<!-- Commission Summary Footer -->
					<div
						class="px-5 py-4 border-t border-slate-200 dark:border-slate-800 bg-slate-50/90 dark:bg-slate-950/70 grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs"
					>
						<div>
							<p class="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
								{i18n.isBangla
									? `মোট অর্ডার মূল্য (${formatNumber(commissions.length)} টি)`
									: `Total Gross (${commissions.length} orders)`}
							</p>
							<p class="text-sm font-black font-mono text-slate-900 dark:text-white mt-0.5">
								{formatMoney(commissionTotals.gross)}
							</p>
						</div>
						<div>
							<p class="text-[10px] font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'মোট কমিশন ও ট্যাক্স' : 'Total Commission & Tax'}
							</p>
							<p class="text-sm font-black font-mono text-rose-600 dark:text-rose-400 mt-0.5">
								-{formatMoney(commissionTotals.commission + commissionTotals.tax)}
								{#if commissionTotals.tax > 0}
									<span class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 ml-1">
										({i18n.isBangla ? 'ট্যাক্স:' : 'Tax:'} {formatMoney(commissionTotals.tax)})
									</span>
								{/if}
							</p>
						</div>
						<div class="sm:text-right">
							<p class="text-[10px] font-bold uppercase tracking-wider text-emerald-600 dark:text-emerald-400">
								{i18n.isBangla ? 'মোট নেট উপার্জন' : 'Total Net to Merchant'}
							</p>
							<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
								{formatMoney(commissionTotals.net)}
							</p>
						</div>
					</div>
				{/if}
			{/if}
		</div>
	{/if}
</div>

<!-- Confirmation Review Modal -->
{#if showConfirmModal}
	{@const ReviewIcon = activeMethodConfig.icon}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={i18n.isBangla ? 'মডাল বন্ধ করুন' : 'Close modal'}
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="payout-review-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
			>
				<div class="flex items-center gap-2.5">
					<div
						class="w-9 h-9 rounded-xl {activeMethodConfig.iconBg} text-white flex items-center justify-center shrink-0"
					>
						<ReviewIcon class="w-4 h-4" />
					</div>
					<div>
						<h2
							id="payout-review-title"
							class="text-base font-black text-slate-900 dark:text-white"
						>
							{i18n.isBangla ? 'পেআউট নিশ্চিত করুন' : 'Confirm Payout Request'}
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? 'জমা দেওয়ার আগে পরিমাণ, ফি ও অ্যাকাউন্ট যাচাই করুন'
								: 'Please verify amount, fee, and destination details'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/70 p-4 space-y-2.5 text-xs"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla ? 'পেমেন্ট মাধ্যম' : 'Payment Method'}
						</span>
						<span class="font-bold text-slate-900 dark:text-white inline-flex items-center gap-1.5">
							{getMethodLabel(activeMethodConfig)}
							<span class="text-[10px] font-semibold text-slate-500 dark:text-slate-400">
								({i18n.isBangla ? activeMethodConfig.etaBn : activeMethodConfig.etaEn})
							</span>
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla ? 'উত্তোলন পরিমাণ (Gross)' : 'Gross Amount'}
						</span>
						<span class="font-mono font-bold text-slate-900 dark:text-white">
							{formatMoney(parsedAmountPaisa)}
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla
								? `প্রসেসিং ফি (${formatNumber(activeFeePercent)}%)`
								: `Processing Fee (${activeFeePercent}%)`}
						</span>
						<span
							class="font-mono font-bold {estimatedFeePaisa > 0
								? 'text-rose-600 dark:text-rose-400'
								: 'text-emerald-600 dark:text-emerald-400'}"
						>
							{estimatedFeePaisa > 0
								? `-${formatMoney(estimatedFeePaisa)}`
								: i18n.isBangla
									? '৳০'
									: '৳0'}
						</span>
					</div>

					<div
						class="pt-2.5 border-t border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-2"
					>
						<span class="font-bold text-slate-800 dark:text-slate-200">
							{i18n.isBangla ? 'নেট প্রাপ্য (Net Receivable)' : 'Net Receivable'}
						</span>
						<span class="text-lg font-black font-mono text-emerald-600 dark:text-emerald-400">
							{formatMoney(estimatedNetPaisa)}
						</span>
					</div>
				</div>

				{#if selectedMethod === 'wallet'}
					<div
						class="rounded-2xl border border-violet-200/80 dark:border-violet-500/30 bg-violet-50/70 dark:bg-violet-500/15 p-3.5 flex items-start gap-2.5 text-xs text-violet-900 dark:text-violet-200"
					>
						<Zap class="w-4 h-4 text-[#5B4DFF] dark:text-violet-300 shrink-0 mt-0.5" />
						<div class="space-y-1">
							<p class="font-bold">
								{i18n.isBangla
									? 'কাজী ওয়ালেট তাৎক্ষণিক ক্রেডিট • ০% ফি'
									: 'KAZI Wallet Instant Credit • 0% Fee'}
							</p>
							<p class="text-[11px] font-mono opacity-90">
								{formatMoney(walletBalancePaisa)} → <strong>{formatMoney(projectedWalletBalancePaisa)}</strong>
							</p>
						</div>
					</div>
				{:else}
					<div
						class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950 p-3.5 space-y-1.5 text-xs"
					>
						{#if selectedMethod === 'bank' && bankName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-slate-500 dark:text-slate-400">
									{i18n.isBangla ? 'ব্যাংক' : 'Bank'}
								</span>
								<span class="font-bold text-slate-900 dark:text-white">{bankName.trim()}</span>
							</div>
						{/if}
						<div class="flex items-center justify-between gap-2">
							<span class="text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Account Number'}
							</span>
							<span class="font-mono font-bold text-slate-900 dark:text-white">
								{accountNumber.trim()}
							</span>
						</div>
						{#if accountName.trim()}
							<div class="flex items-center justify-between gap-2">
								<span class="text-slate-500 dark:text-slate-400">
									{i18n.isBangla ? 'অ্যাকাউন্ট নাম' : 'Account Name'}
								</span>
								<span class="font-bold text-slate-900 dark:text-white">{accountName.trim()}</span>
							</div>
						{/if}
						{#if saveAccount}
							<p class="text-[10px] font-semibold text-[#5B4DFF] dark:text-violet-400 pt-1">
								✓ {i18n.isBangla
									? 'পরবর্তী বারের জন্য অ্যাকাউন্ট সেভ করা হবে'
									: 'Account will be saved for future payouts'}
							</p>
						{/if}
					</div>
				{/if}

				<div class="flex items-center justify-end gap-2 pt-1">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={submitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'ফিরে যান' : 'Back'}
					</Button>
					<Button
						type="button"
						onclick={submitPayout}
						disabled={submitting}
						class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
					>
						{#if submitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						<span>
							{submitting
								? i18n.isBangla
									? 'প্রসেস হচ্ছে...'
									: 'Submitting...'
								: i18n.isBangla
									? 'নিশ্চিত করুন'
									: 'Confirm Payout'}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- Cancel Pending Payout Confirmation Modal -->
{#if cancelTarget}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label={i18n.isBangla ? 'মডাল বন্ধ করুন' : 'Close modal'}
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="cancel-payout-title"
			class="relative z-10 w-full max-w-sm rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
			>
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-5 h-5 text-rose-500" />
					<h2
						id="cancel-payout-title"
						class="text-base font-black text-slate-900 dark:text-white"
					>
						{i18n.isBangla ? 'পেআউট বাতিল করবেন?' : 'Cancel Payout Request?'}
					</h2>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-rose-200/80 dark:border-rose-500/25 bg-rose-50/50 dark:bg-rose-500/10 p-3.5 text-xs text-rose-800 dark:text-rose-200 space-y-1"
				>
					<p class="font-black font-mono text-base">{formatMoney(cancelTarget.amount)}</p>
					<p>
						{getMethodLabel(getMethodConfig(cancelTarget.method))}
						{#if cancelTarget.account_number}
							· <span class="font-mono font-bold">{cancelTarget.account_number}</span>
						{/if}
					</p>
				</div>

				<p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
					{i18n.isBangla
						? 'এই অপেক্ষমান পেআউট অনুরোধটি বাতিল করলে সম্পূর্ণ টাকা সাথে সাথে আপনার উত্তোলনযোগ্য ব্যালেন্সে ফেরত চলে আসবে।'
						: 'Cancelling this pending payout request will immediately restore the full amount back to your available balance.'}
				</p>

				<div class="flex items-center justify-end gap-2 pt-1">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={cancelling}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'না, থাকুক' : 'Keep Request'}
					</Button>
					<Button
						type="button"
						onclick={confirmCancelPayout}
						disabled={cancelling}
						class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if cancelling}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						<span>
							{cancelling
								? i18n.isBangla
									? 'বাতিল হচ্ছে...'
									: 'Cancelling...'
								: i18n.isBangla
									? 'হ্যাঁ, বাতিল করুন'
									: 'Yes, Cancel'}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
