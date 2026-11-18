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
		Sparkles,
		X,
		Loader2,
		TrendingUp,
		UserCheck,
		Ban,
		Landmark,
		Info,
		BookmarkCheck
	} from 'lucide-svelte';

	type MethodKey = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'wallet';
	type HistoryFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled';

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

	interface CashoutSummary {
		available_balance: number;
		pending_cashouts: number;
		pending_count?: number;
		total_cashed_out: number;
		total_earnings?: number;
		wallet_balance?: number;
		min_cashout?: number;
		max_daily_cashout?: number;
		today_cashed_out?: number;
		saved_payout_account?: SavedPayoutAccount;
	}

	interface CashoutRequest {
		id: string;
		amount: number;
		method: string;
		account_number: string;
		account_name?: string;
		status: string;
		reference_id?: string;
		failure_reason?: string;
		processed_at?: string;
		created_at: string;
	}

	interface MethodConfig {
		value: MethodKey;
		labelBn: string;
		labelEn: string;
		badgeBn: string;
		badgeEn: string;
		etaBn: string;
		etaEn: string;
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
			badgeBn: '০% ফি • ১-৬ ঘণ্টা',
			badgeEn: '0% Fee • 1-6 hrs',
			etaBn: '১–৬ ঘণ্টার মধ্যে',
			etaEn: 'Within 1–6 hours',
			icon: Smartphone,
			iconBg: 'bg-pink-500',
			activeRing:
				'border-pink-500 bg-pink-50/70 dark:bg-pink-500/10 ring-2 ring-pink-500/20',
			pillCls:
				'bg-pink-100 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
		},
		{
			value: 'nagad',
			labelBn: 'নগদ',
			labelEn: 'Nagad',
			badgeBn: '০% ফি • ১-৬ ঘণ্টা',
			badgeEn: '0% Fee • 1-6 hrs',
			etaBn: '১–৬ ঘণ্টার মধ্যে',
			etaEn: 'Within 1–6 hours',
			icon: Smartphone,
			iconBg: 'bg-orange-500',
			activeRing:
				'border-orange-500 bg-orange-50/70 dark:bg-orange-500/10 ring-2 ring-orange-500/20',
			pillCls:
				'bg-orange-100 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
		},
		{
			value: 'rocket',
			labelBn: 'রকেট',
			labelEn: 'Rocket',
			badgeBn: '০% ফি • ১-৬ ঘণ্টা',
			badgeEn: '0% Fee • 1-6 hrs',
			etaBn: '১–৬ ঘণ্টার মধ্যে',
			etaEn: 'Within 1–6 hours',
			icon: Smartphone,
			iconBg: 'bg-purple-600',
			activeRing:
				'border-purple-500 bg-purple-50/70 dark:bg-purple-500/10 ring-2 ring-purple-500/20',
			pillCls:
				'bg-purple-100 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30'
		},
		{
			value: 'bank',
			labelBn: 'ব্যাংক',
			labelEn: 'Bank',
			badgeBn: '০% ফি • ২৪ ঘণ্টা',
			badgeEn: '0% Fee • 24 hrs',
			etaBn: '২৪ ঘণ্টার মধ্যে',
			etaEn: 'Within 24 hours',
			icon: Building2,
			iconBg: 'bg-blue-600',
			activeRing:
				'border-blue-500 bg-blue-50/70 dark:bg-blue-500/10 ring-2 ring-blue-500/20',
			pillCls:
				'bg-blue-100 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
		},
		{
			value: 'wallet',
			labelBn: 'কাজী ওয়ালেট',
			labelEn: 'KAZI Wallet',
			badgeBn: 'তাৎক্ষণিক ⚡',
			badgeEn: 'Instant ⚡',
			etaBn: 'তাৎক্ষণিক ক্রেডিট',
			etaEn: 'Instant credit',
			icon: Wallet,
			iconBg: 'bg-[#5B4DFF]',
			activeRing:
				'border-[#5B4DFF] bg-[#5B4DFF]/5 dark:bg-[#5B4DFF]/15 ring-2 ring-[#5B4DFF]/25',
			pillCls:
				'bg-violet-100 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
		}
	];

	const PRESET_AMOUNTS = [100, 500, 1000, 2000];
	const BANK_SUGGESTIONS = ['BRAC Bank', 'Dutch-Bangla Bank', 'Islami Bank', 'City Bank', 'EBL'];

	let summary = $state<CashoutSummary | null>(null);
	let history = $state<CashoutRequest[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let submitting = $state(false);
	let hasInitializedMethod = $state(false);

	// Form state
	let selectedMethod = $state<MethodKey>('bkash');
	let amountInput = $state('');
	let accountNumber = $state('');
	let accountName = $state('');
	let bankName = $state('');
	let saveAccount = $state(true);

	// History & modals state
	let statusFilter = $state<HistoryFilter>('all');
	let copiedId = $state<string | null>(null);
	let showConfirmModal = $state(false);
	let cancelTarget = $state<CashoutRequest | null>(null);
	let cancelling = $state(false);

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

	function normalizeDigits(raw: string): string {
		return raw.replace(/[০-৯]/g, (ch) => bnToEnMap[ch] ?? ch);
	}

	function formatMoney(paisa: number | null | undefined): string {
		const taka = (Number(paisa) || 0) / 100;
		const hasDecimals = Math.abs(taka % 1) > 0.001;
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

	function getMethodBadge(m: MethodConfig): string {
		return i18n.isBangla ? m.badgeBn : m.badgeEn;
	}

	function getStatusBadge(status: string): { label: string; cls: string } {
		switch (status) {
			case 'pending':
				return {
					label: i18n.isBangla ? 'পেন্ডিং' : 'Pending',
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

	// Derived limits & balances
	const availableBalancePaisa = $derived(summary?.available_balance ?? 0);
	const pendingCashoutsPaisa = $derived(summary?.pending_cashouts ?? 0);
	const totalCashedOutPaisa = $derived(summary?.total_cashed_out ?? 0);
	const walletBalancePaisa = $derived(summary?.wallet_balance ?? 0);
	const minCashoutPaisa = $derived(
		summary?.min_cashout && summary.min_cashout > 0 ? summary.min_cashout : 5000
	);
	const maxDailyCashoutPaisa = $derived(
		summary?.max_daily_cashout && summary.max_daily_cashout > 0
			? summary.max_daily_cashout
			: 2500000
	);
	const todayCashedOutPaisa = $derived(summary?.today_cashed_out ?? 0);
	const dailyRemainingPaisa = $derived(Math.max(0, maxDailyCashoutPaisa - todayCashedOutPaisa));
	const dailyProgressPct = $derived(
		maxDailyCashoutPaisa > 0
			? Math.min(100, Math.round((todayCashedOutPaisa / maxDailyCashoutPaisa) * 100))
			: 0
	);
	const pendingCount = $derived(
		summary?.pending_count ??
			history.filter((h) => h.status === 'pending' || h.status === 'processing').length
	);

	const activeMethodConfig = $derived(getMethodConfig(selectedMethod));

	// Parsed amount from string state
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

	const projectedWalletBalancePaisa = $derived(walletBalancePaisa + parsedAmountPaisa);

	const amountFeedback = $derived.by((): { tone: 'idle' | 'error' | 'warn' | 'ok'; text: string } => {
		if (!amountInput.trim()) {
			return {
				tone: 'idle',
				text: i18n.isBangla
					? `সর্বনিম্ন ${formatMoney(minCashoutPaisa)} • দৈনিক বাকি ${formatMoney(dailyRemainingPaisa)}`
					: `Min ${formatMoney(minCashoutPaisa)} • Daily left ${formatMoney(dailyRemainingPaisa)}`
			};
		}
		if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa <= 0) {
			return {
				tone: 'error',
				text: i18n.isBangla ? 'সঠিক সংখ্যা লিখুন' : 'Please enter a valid amount'
			};
		}
		if (parsedAmountPaisa < minCashoutPaisa) {
			return {
				tone: 'error',
				text: i18n.isBangla
					? `সর্বনিম্ন ক্যাশআউট পরিমাণ ${formatMoney(minCashoutPaisa)}`
					: `Minimum cashout amount is ${formatMoney(minCashoutPaisa)}`
			};
		}
		if (parsedAmountPaisa > availableBalancePaisa) {
			return {
				tone: 'error',
				text: i18n.isBangla
					? `উপলব্ধ ব্যালেন্স (${formatMoney(availableBalancePaisa)}) অতিক্রম করেছে`
					: `Exceeds available balance (${formatMoney(availableBalancePaisa)})`
			};
		}
		if (parsedAmountPaisa > dailyRemainingPaisa) {
			return {
				tone: 'warn',
				text: i18n.isBangla
					? `আজকের উত্তোলন সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
					: `Exceeds today's remaining limit (${formatMoney(dailyRemainingPaisa)})`
			};
		}
		return {
			tone: 'ok',
			text: i18n.isBangla
				? `ফি: ৳০ • আপনি পাবেন: ${formatMoney(parsedAmountPaisa)}`
				: `Fee: ৳0 • You will receive: ${formatMoney(parsedAmountPaisa)}`
		};
	});

	// Saved payout account helpers
	function getSavedDataForMethod(method: MethodKey): {
		number: string;
		name: string;
		bank: string;
		hasAny: boolean;
	} {
		const saved = summary?.saved_payout_account;
		if (!saved) return { number: '', name: '', bank: '', hasAny: false };
		if (method === 'bkash') {
			const num = (saved.bkash_number || '').trim();
			return { number: num, name: '', bank: '', hasAny: num.length > 0 };
		}
		if (method === 'nagad') {
			const num = (saved.nagad_number || '').trim();
			return { number: num, name: '', bank: '', hasAny: num.length > 0 };
		}
		if (method === 'rocket') {
			const num = (saved.rocket_number || '').trim();
			return { number: num, name: '', bank: '', hasAny: num.length > 0 };
		}
		if (method === 'bank') {
			const num = (saved.bank_account_number || '').trim();
			const name = (saved.bank_account_name || '').trim();
			const bank = (saved.bank_name || '').trim();
			return {
				number: num,
				name,
				bank,
				hasAny: num.length > 0 || name.length > 0 || bank.length > 0
			};
		}
		return { number: '', name: '', bank: '', hasAny: false };
	}

	const savedForSelected = $derived(getSavedDataForMethod(selectedMethod));

	function applySavedAccount(method: MethodKey, notify = false) {
		const data = getSavedDataForMethod(method);
		if (method === 'wallet') {
			accountNumber = '';
			accountName = '';
			bankName = '';
			return;
		}
		if (data.hasAny) {
			accountNumber = data.number;
			if (method === 'bank') {
				accountName = data.name;
				bankName = data.bank;
			} else {
				bankName = '';
			}
			if (notify) {
				toast.success(
					i18n.isBangla
						? 'সেভড অ্যাকাউন্টের তথ্য পূরণ করা হয়েছে'
						: 'Filled from your saved payout account'
				);
			}
		} else if (!notify) {
			accountNumber = '';
			if (method === 'bank') {
				bankName = '';
				accountName = '';
			}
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

	// History filtering & counts
	const historyCounts = $derived({
		all: history.length,
		pending: history.filter((r) => r.status === 'pending').length,
		processing: history.filter((r) => r.status === 'processing').length,
		completed: history.filter((r) => r.status === 'completed').length,
		failed: history.filter((r) => r.status === 'failed').length,
		cancelled: history.filter((r) => r.status === 'cancelled').length
	});

	const filterTabs = $derived<{ key: HistoryFilter; label: string }[]>([
		{ key: 'all', label: i18n.isBangla ? 'সব' : 'All' },
		{ key: 'pending', label: i18n.isBangla ? 'পেন্ডিং' : 'Pending' },
		{ key: 'processing', label: i18n.isBangla ? 'প্রসেসিং' : 'Processing' },
		{ key: 'completed', label: i18n.isBangla ? 'সম্পন্ন' : 'Completed' },
		{ key: 'failed', label: i18n.isBangla ? 'ব্যর্থ' : 'Failed' },
		{ key: 'cancelled', label: i18n.isBangla ? 'বাতিল' : 'Cancelled' }
	]);

	const filteredHistory = $derived(
		statusFilter === 'all' ? history : history.filter((r) => r.status === statusFilter)
	);

	// Data loading
	async function loadData(isManualRefresh = false) {
		if (isManualRefresh) {
			refreshing = true;
		} else {
			loading = true;
		}
		try {
			const [sumRes, histRes] = await Promise.all([
				api.get<CashoutSummary>('/logistics/drivers/cashout/summary'),
				api.get<CashoutRequest[]>('/logistics/drivers/cashout/history?limit=50')
			]);
			if (sumRes.success && sumRes.data) {
				summary = sumRes.data;
				if (!hasInitializedMethod) {
					hasInitializedMethod = true;
					const def = sumRes.data.saved_payout_account?.default_method;
					if (isValidMethod(def)) {
						selectedMethod = def;
					}
					applySavedAccount(selectedMethod, false);
				}
			}
			if (histRes.success && Array.isArray(histRes.data)) {
				history = histRes.data;
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'ক্যাশআউট তথ্য লোড করতে সমস্যা হয়েছে'
					: 'Failed to load cashout data'
			);
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	// Client-side validation before opening confirmation modal
	function validateAndOpenReview(e?: SubmitEvent) {
		if (e) e.preventDefault();

		if (!Number.isFinite(parsedAmountTaka) || parsedAmountPaisa < minCashoutPaisa) {
			toast.error(
				i18n.isBangla
					? `সর্বনিম্ন ক্যাশআউট ${formatMoney(minCashoutPaisa)}`
					: `Minimum cashout is ${formatMoney(minCashoutPaisa)}`
			);
			return;
		}

		if (parsedAmountPaisa > availableBalancePaisa) {
			toast.error(
				i18n.isBangla
					? `উপলব্ধ ব্যালেন্সের চেয়ে বেশি তোলা যাবে না (সর্বোচ্চ: ${formatMoney(availableBalancePaisa)})`
					: `Cannot exceed available balance (Max: ${formatMoney(availableBalancePaisa)})`
			);
			return;
		}

		if (parsedAmountPaisa > dailyRemainingPaisa) {
			toast.error(
				i18n.isBangla
					? `আজকের দৈনিক সীমা অতিক্রম করেছে (বাকি: ${formatMoney(dailyRemainingPaisa)})`
					: `Exceeds daily withdrawal limit (Remaining: ${formatMoney(dailyRemainingPaisa)})`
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
						: 'Please enter a valid bank account number (min 6 characters)'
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

	async function submitCashout() {
		submitting = true;
		try {
			const payload: Record<string, unknown> = {
				amount: parsedAmountPaisa,
				method: selectedMethod
			};

			if (selectedMethod !== 'wallet') {
				payload.account_number = accountNumber.trim();
				if (accountName.trim()) {
					payload.account_name = accountName.trim();
				}
				if (selectedMethod === 'bank' && bankName.trim()) {
					payload.bank_name = bankName.trim();
				}
				payload.save_account = saveAccount;
			}

			const res = await api.post('/logistics/drivers/cashout', payload);
			if (res.success) {
				const wasWallet = selectedMethod === 'wallet';
				const amtLabel = formatMoney(parsedAmountPaisa);
				showConfirmModal = false;
				amountInput = '';
				if (wasWallet) {
					toast.success(
						i18n.isBangla
							? `${amtLabel} তাৎক্ষণিকভাবে আপনার কাজী ওয়ালেটে যুক্ত হয়েছে!`
							: `${amtLabel} has been instantly credited to your KAZI Wallet!`
					);
				} else {
					toast.success(
						i18n.isBangla
							? `${amtLabel} ক্যাশআউট রিকোয়েস্ট সফলভাবে জমা হয়েছে!`
							: `${amtLabel} cashout request submitted successfully!`
					);
				}
				await loadData(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'ক্যাশআউট ব্যর্থ হয়েছে' : 'Cashout request failed')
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

	async function confirmCancelCashout() {
		if (!cancelTarget) return;
		cancelling = true;
		try {
			const res = await api.post(`/logistics/drivers/cashout/${cancelTarget.id}/cancel`, {});
			if (res.success) {
				const refundedAmt = formatMoney(cancelTarget.amount);
				cancelTarget = null;
				toast.success(
					i18n.isBangla
						? `রিকোয়েস্ট বাতিল হয়েছে — ${refundedAmt} ব্যালেন্সে ফেরত এসেছে`
						: `Request cancelled — ${refundedAmt} refunded to your available balance`
				);
				await loadData(true);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'বাতিল করতে সমস্যা হয়েছে' : 'Failed to cancel request')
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

	async function copyReference(refId: string, reqId: string) {
		try {
			await navigator.clipboard.writeText(refId);
			copiedId = reqId;
			toast.success(
				i18n.isBangla ? `TrxID কপি হয়েছে: ${refId}` : `Copied TrxID: ${refId}`
			);
			setTimeout(() => {
				if (copiedId === reqId) copiedId = null;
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
		loadData(false);
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'ইনস্ট্যান্ট ক্যাশআউট' : 'Instant Cashout'} | KAZI Rider</title>
</svelte:head>
<svelte:window onkeydown={handleKeydown} />

<div class="space-y-6 max-w-5xl pb-8">
	<!-- Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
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
				<span>{i18n.isBangla ? 'ইনস্ট্যান্ট ক্যাশআউট' : 'Instant Cashout'}</span>
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				{i18n.isBangla
					? 'আপনার আয় তাৎক্ষণিকভাবে বিকাশ, নগদ, রকেট, ব্যাংক বা কাজী ওয়ালেটে উত্তোলন করুন'
					: 'Withdraw your delivery earnings to bKash, Nagad, Rocket, Bank or KAZI Wallet'}
			</p>
		</div>

		<div class="flex items-center flex-wrap gap-2">
			<a
				href="/rider/earnings"
				class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
			>
				<TrendingUp class="w-3.5 h-3.5 text-emerald-500" />
				<span>{i18n.isBangla ? 'আয়ের হিসাব' : 'Earnings'}</span>
			</a>
			<a
				href="/rider/profile"
				class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
			>
				<UserCheck class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-violet-400" />
				<span>{i18n.isBangla ? 'পেআউট অ্যাকাউন্ট' : 'Payout Account'}</span>
			</a>
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadData(true)}
				disabled={refreshing || loading}
				class="rounded-xl text-xs font-bold h-9 px-3 border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {refreshing ? 'animate-spin' : ''}" />
				<span>{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3.5">
			{#each [1, 2, 3, 4] as idx (idx)}
				<div
					class="h-32 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse"
				>
					<div class="h-3 w-24 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
					<div class="h-7 w-28 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
					<div class="h-2 w-full bg-slate-100 dark:bg-slate-800/70 rounded"></div>
				</div>
			{/each}
		</div>
	{:else}
		<!-- 4 Responsive Summary KPI Cards -->
		<div class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3.5">
			<!-- 1. Available Balance + Daily Limit Progress -->
			<div
				class="rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
			>
				<div>
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-emerald-800 dark:text-emerald-300 uppercase tracking-wide">
							{i18n.isBangla ? 'উপলব্ধ ব্যালেন্স' : 'Available Balance'}
						</span>
						<span
							class="w-7 h-7 rounded-lg bg-emerald-500/15 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
						>
							<Wallet class="w-4 h-4" />
						</span>
					</div>
					<p class="text-2xl font-black text-emerald-700 dark:text-emerald-300 mt-1.5 tracking-tight font-mono">
						{formatMoney(availableBalancePaisa)}
					</p>
				</div>

				<div class="space-y-1">
					<div class="flex items-center justify-between text-[10px] font-semibold text-emerald-700/80 dark:text-emerald-300/80">
						<span>
							{i18n.isBangla
								? `আজ উত্তোলন: ${formatMoney(todayCashedOutPaisa)} / ${formatMoney(maxDailyCashoutPaisa)}`
								: `Today: ${formatMoney(todayCashedOutPaisa)} / ${formatMoney(maxDailyCashoutPaisa)}`}
						</span>
						<span>{formatNumber(dailyProgressPct)}%</span>
					</div>
					<div class="w-full h-1.5 rounded-full bg-emerald-200/80 dark:bg-emerald-950/60 overflow-hidden">
						<div
							class="h-full rounded-full transition-all duration-500 {dailyProgressPct >= 90
								? 'bg-amber-500'
								: 'bg-emerald-500'}"
							style="width: {dailyProgressPct}%"
						></div>
					</div>
				</div>
			</div>

			<!-- 2. Pending Cashouts -->
			<div
				class="rounded-2xl border border-amber-200/80 dark:border-amber-500/25 bg-amber-50/50 dark:bg-amber-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
			>
				<div>
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-amber-800 dark:text-amber-300 uppercase tracking-wide">
							{i18n.isBangla ? 'পেন্ডিং' : 'Pending'}
						</span>
						<span
							class="w-7 h-7 rounded-lg bg-amber-500/15 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center"
						>
							<Clock class="w-4 h-4" />
						</span>
					</div>
					<p class="text-2xl font-black text-amber-700 dark:text-amber-300 mt-1.5 tracking-tight font-mono">
						{formatMoney(pendingCashoutsPaisa)}
					</p>
				</div>

				<div class="flex items-center justify-between gap-2">
					<Badge
						variant="outline"
						class="text-[10px] font-bold bg-amber-100/80 text-amber-800 border-amber-300/80 dark:bg-amber-500/20 dark:text-amber-200 dark:border-amber-500/30"
					>
						{i18n.isBangla
							? `${formatNumber(pendingCount)}টি রিকোয়েস্ট প্রক্রিয়াধীন`
							: `${pendingCount} request${pendingCount === 1 ? '' : 's'} in queue`}
					</Badge>
				</div>
			</div>

			<!-- 3. Total Cashed Out -->
			<div
				class="rounded-2xl border border-indigo-200/80 dark:border-indigo-500/25 bg-indigo-50/50 dark:bg-indigo-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
			>
				<div>
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-indigo-800 dark:text-indigo-300 uppercase tracking-wide">
							{i18n.isBangla ? 'মোট ক্যাশআউট' : 'Total Cashed Out'}
						</span>
						<span
							class="w-7 h-7 rounded-lg bg-indigo-500/15 dark:bg-indigo-500/20 text-indigo-600 dark:text-indigo-400 flex items-center justify-center"
						>
							<CheckCircle2 class="w-4 h-4" />
						</span>
					</div>
					<p class="text-2xl font-black text-indigo-700 dark:text-indigo-300 mt-1.5 tracking-tight font-mono">
						{formatMoney(totalCashedOutPaisa)}
					</p>
				</div>

				<p class="text-[11px] font-medium text-indigo-700/80 dark:text-indigo-300/80 truncate">
					{#if typeof summary?.total_earnings === 'number'}
						{i18n.isBangla
							? `মোট আয়: ${formatMoney(summary.total_earnings)}`
							: `Total earnings: ${formatMoney(summary.total_earnings)}`}
					{:else}
						{i18n.isBangla ? 'সফলভাবে পরিশোধিত মোট অর্থ' : 'Lifetime completed payouts'}
					{/if}
				</p>
			</div>

			<!-- 4. KAZI Wallet -->
			<div
				class="rounded-2xl border border-violet-200/80 dark:border-violet-500/25 bg-violet-50/50 dark:bg-violet-500/10 p-4 shadow-xs flex flex-col justify-between gap-2.5"
			>
				<div>
					<div class="flex items-center justify-between gap-2">
						<span class="text-[11px] font-bold text-violet-800 dark:text-violet-300 uppercase tracking-wide">
							{i18n.isBangla ? 'কাজী ওয়ালেট' : 'KAZI Wallet'}
						</span>
						<span
							class="w-7 h-7 rounded-lg bg-[#5B4DFF]/15 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center"
						>
							<Zap class="w-4 h-4" />
						</span>
					</div>
					<p class="text-2xl font-black text-[#5B4DFF] dark:text-violet-300 mt-1.5 tracking-tight font-mono">
						{formatMoney(walletBalancePaisa)}
					</p>
				</div>

				<div class="flex items-center justify-between gap-2">
					<Badge
						variant="outline"
						class="text-[10px] font-bold bg-violet-100/90 text-[#5B4DFF] border-violet-300/80 dark:bg-violet-500/20 dark:text-violet-200 dark:border-violet-500/30 gap-1"
					>
						<Zap class="w-3 h-3" />
						<span>{i18n.isBangla ? 'ইনস্ট্যান্ট ট্রান্সফার' : 'Instant Transfer'}</span>
					</Badge>
				</div>
			</div>
		</div>

		<!-- Smart Method-Aware Cashout Form -->
		<form
			onsubmit={validateAndOpenReview}
			class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-5 sm:p-6 shadow-xs space-y-6"
		>
			<div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div>
					<h2 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
						<Sparkles class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
						<span>{i18n.isBangla ? 'নতুন ক্যাশআউট রিকোয়েস্ট' : 'New Cashout Request'}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla
							? 'কোনো সার্ভিস চার্জ নেই (০% ফি) — পছন্দের মাধ্যম নির্বাচন করুন'
							: 'Zero service fee (0% fee) — pick your preferred payout method'}
					</p>
				</div>
				<Badge
					variant="outline"
					class="text-[11px] font-bold bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30"
				>
					<ShieldCheck class="w-3.5 h-3.5 mr-1" />
					{i18n.isBangla ? '০% ক্যাশআউট ফি' : '0% Cashout Fee'}
				</Badge>
			</div>

			<!-- 5 Payment Methods -->
			<div class="space-y-2.5">
				<div class="flex items-center justify-between gap-2 flex-wrap">
					<p
						id="payment-method-label"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 uppercase tracking-wide"
					>
						{i18n.isBangla ? 'পেমেন্ট মাধ্যম নির্বাচন করুন' : 'Select Payment Method'}
					</p>
					{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
						<button
							type="button"
							onclick={() => applySavedAccount(selectedMethod, true)}
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 text-[11px] font-bold hover:bg-[#5B4DFF]/15 dark:hover:bg-violet-500/30 transition-colors cursor-pointer"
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

				<div
					role="radiogroup"
					aria-labelledby="payment-method-label"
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
							class="relative p-3 rounded-2xl border-2 text-left transition-all cursor-pointer flex flex-col justify-between gap-2 {isSelected
								? m.activeRing
								: 'border-slate-200/90 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/60 hover:border-slate-300 dark:hover:border-slate-700'}"
						>
							<div class="flex items-center justify-between gap-2">
								<div
									class="w-9 h-9 rounded-xl {m.iconBg} flex items-center justify-center text-white shadow-xs shrink-0"
								>
									<Icon class="w-4 h-4" />
								</div>
								{#if isSelected}
									<span class="w-5 h-5 rounded-full bg-emerald-500 text-white flex items-center justify-center">
										<Check class="w-3 h-3" />
									</span>
								{/if}
							</div>
							<div>
								<p class="text-xs font-extrabold text-slate-900 dark:text-white leading-tight">
									{getMethodLabel(m)}
								</p>
								<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5 leading-snug">
									{getMethodBadge(m)}
								</p>
							</div>
						</button>
					{/each}
				</div>
			</div>

			<!-- Amount & Dynamic Method Fields -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-5">
				<!-- Amount Column -->
				<div class="lg:col-span-5 space-y-2.5">
					<div class="flex items-center justify-between gap-2">
						<label
							for="cashout-amount"
							class="text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							{i18n.isBangla ? 'উত্তোলনের পরিমাণ (৳)' : 'Withdrawal Amount (৳)'}
							<span class="text-rose-500">*</span>
						</label>
						<span class="text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
							{i18n.isBangla ? 'উপলব্ধ:' : 'Available:'} {formatMoney(availableBalancePaisa)}
						</span>
					</div>

					<div class="relative">
						<span
							class="absolute left-3.5 top-1/2 -translate-y-1/2 text-base font-black text-slate-400 dark:text-slate-500 pointer-events-none"
						>
							৳
						</span>
						<input
							id="cashout-amount"
							type="text"
							inputmode="decimal"
							autocomplete="off"
							bind:value={amountInput}
							placeholder={i18n.isBangla
								? `যেমন: ${formatNumber(Math.round(minCashoutPaisa / 100))}`
								: `e.g. ${Math.round(minCashoutPaisa / 100)}`}
							class="w-full h-12 pl-9 pr-10 rounded-xl border bg-slate-50 dark:bg-slate-950 text-base font-black font-mono text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 transition-colors {amountFeedback.tone ===
							'error'
								? 'border-rose-400 dark:border-rose-500/70 focus:ring-rose-500/20'
								: amountFeedback.tone === 'warn'
									? 'border-amber-400 dark:border-amber-500/70 focus:ring-amber-500/20'
									: amountFeedback.tone === 'ok'
										? 'border-emerald-400 dark:border-emerald-500/60 focus:ring-emerald-500/20'
										: 'border-slate-200 dark:border-slate-700 focus:border-[#5B4DFF] focus:ring-[#5B4DFF]/20'}"
						/>
						{#if amountInput}
							<button
								type="button"
								onclick={() => (amountInput = '')}
								aria-label={i18n.isBangla ? 'পরিমাণ মুছুন' : 'Clear amount'}
								class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
							>
								<X class="w-4 h-4" />
							</button>
						{/if}
					</div>

					<!-- Live Validation Feedback -->
					<p
						class="text-[11px] font-semibold flex items-center gap-1.5 {amountFeedback.tone === 'error'
							? 'text-rose-600 dark:text-rose-400'
							: amountFeedback.tone === 'warn'
								? 'text-amber-600 dark:text-amber-400'
								: amountFeedback.tone === 'ok'
									? 'text-emerald-600 dark:text-emerald-400'
									: 'text-slate-500 dark:text-slate-400'}"
					>
						{#if amountFeedback.tone === 'error' || amountFeedback.tone === 'warn'}
							<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
						{:else if amountFeedback.tone === 'ok'}
							<CheckCircle2 class="w-3.5 h-3.5 shrink-0" />
						{:else}
							<Info class="w-3.5 h-3.5 shrink-0" />
						{/if}
						<span>{amountFeedback.text}</span>
					</p>

					<!-- Quick Preset Chips -->
					<div class="flex items-center flex-wrap gap-1.5 pt-1">
						{#each PRESET_AMOUNTS as preset (preset)}
							{@const disabled = preset * 100 > availableBalancePaisa || preset * 100 > dailyRemainingPaisa}
							{@const isActive = parsedAmountPaisa === preset * 100}
							<button
								type="button"
								{disabled}
								onclick={() => setAmountFromTaka(preset)}
								class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {disabled
									? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
									: isActive
										? 'border-[#5B4DFF] bg-[#5B4DFF] text-white cursor-pointer shadow-xs'
										: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF]/50 hover:bg-[#5B4DFF]/5 cursor-pointer'}"
							>
								৳{formatNumber(preset.toLocaleString('en-US'))}
							</button>
						{/each}

						<button
							type="button"
							disabled={Math.floor(availableBalancePaisa * 0.5) < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa}
							onclick={() => setPercentageAmount(50)}
							class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {Math.floor(
								availableBalancePaisa * 0.5
							) < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa
								? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
								: 'border-indigo-200 dark:border-indigo-500/30 bg-indigo-50/70 dark:bg-indigo-500/10 text-indigo-700 dark:text-indigo-300 hover:bg-indigo-100 dark:hover:bg-indigo-500/20 cursor-pointer'}"
						>
							{i18n.isBangla ? '৫০%' : '50%'}
						</button>

						<button
							type="button"
							disabled={availableBalancePaisa < minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa}
							onclick={() => setPercentageAmount(100)}
							class="px-2.5 py-1.5 rounded-xl border text-[11px] font-bold transition-all {availableBalancePaisa <
								minCashoutPaisa || dailyRemainingPaisa < minCashoutPaisa
								? 'border-slate-200/70 dark:border-slate-800 text-slate-300 dark:text-slate-600 bg-slate-50/50 dark:bg-slate-900/40 cursor-not-allowed'
								: 'border-[#5B4DFF]/40 bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-300 hover:bg-[#5B4DFF]/15 dark:hover:bg-[#5B4DFF]/30 cursor-pointer'}"
						>
							{i18n.isBangla ? 'সব ব্যালেন্স' : 'All Balance'}
						</button>
					</div>
				</div>

				<!-- Dynamic Method Details Column -->
				<div class="lg:col-span-7 space-y-4">
					{#if selectedMethod === 'wallet'}
						<div
							class="rounded-2xl border border-violet-200/90 dark:border-violet-500/30 bg-gradient-to-br from-violet-50/90 via-indigo-50/60 to-white dark:from-violet-500/15 dark:via-indigo-500/10 dark:to-slate-950 p-5 space-y-4"
						>
							<div class="flex items-start gap-3">
								<div
									class="w-10 h-10 rounded-xl bg-[#5B4DFF] text-white flex items-center justify-center shrink-0 shadow-sm shadow-[#5B4DFF]/30"
								>
									<Zap class="w-5 h-5" />
								</div>
								<div>
									<h3 class="text-sm font-black text-slate-900 dark:text-white">
										{i18n.isBangla
											? 'আপনার কাজী ওয়ালেটে তাৎক্ষণিকভাবে টাকা যুক্ত হবে — কোনো অপেক্ষা নেই!'
											: 'Funds will be credited to your KAZI Wallet instantly — no waiting!'}
									</h3>
									<p class="text-xs text-slate-600 dark:text-slate-300 mt-1">
										{i18n.isBangla
											? 'কোনো অ্যাকাউন্ট নম্বর লাগবে না। আপনার রাইডার অ্যাকাউন্টের সাথে সংযুক্ত কাজী ওয়ালেটে সাথে সাথেই ব্যালেন্স যুক্ত হবে।'
											: 'No account number needed. Balance is instantly added to your linked KAZI Wallet.'}
									</p>
								</div>
							</div>

							<div
								class="rounded-xl bg-white/90 dark:bg-slate-900/80 border border-violet-200/70 dark:border-violet-500/20 p-3.5 flex items-center justify-between gap-3 flex-wrap"
							>
								<div>
									<p class="text-[10px] font-bold uppercase text-slate-500 dark:text-slate-400">
										{i18n.isBangla ? 'বর্তমান ওয়ালেট ব্যালেন্স' : 'Current Wallet Balance'}
									</p>
									<p class="text-base font-black font-mono text-slate-800 dark:text-slate-200 mt-0.5">
										{formatMoney(walletBalancePaisa)}
									</p>
								</div>

								<div
									class="w-8 h-8 rounded-full bg-violet-100 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 flex items-center justify-center shrink-0"
								>
									<ArrowRight class="w-4 h-4" />
								</div>

								<div class="text-right">
									<p class="text-[10px] font-bold uppercase text-emerald-600 dark:text-emerald-400">
										{i18n.isBangla ? 'ট্রান্সফারের পর নতুন ব্যালেন্স' : 'Projected New Balance'}
									</p>
									<p class="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 mt-0.5">
										{formatMoney(projectedWalletBalancePaisa)}
									</p>
								</div>
							</div>
						</div>
					{:else if selectedMethod === 'bank'}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
							<div class="space-y-1.5 sm:col-span-2">
								<label
									for="cashout-bank-name"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
								>
									{i18n.isBangla ? 'ব্যাংকের নাম' : 'Bank Name'}
									<span class="text-rose-500">*</span>
								</label>
								<input
									id="cashout-bank-name"
									type="text"
									bind:value={bankName}
									placeholder={i18n.isBangla
										? 'যেমন: BRAC Bank / Dutch-Bangla / Islami Bank'
										: 'e.g. BRAC Bank / Dutch-Bangla / Islami Bank'}
									class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
								/>
								<div class="flex items-center flex-wrap gap-1.5 pt-0.5">
									{#each BANK_SUGGESTIONS as bankOpt (bankOpt)}
										<button
											type="button"
											onclick={() => (bankName = bankOpt)}
											class="px-2 py-0.5 rounded-lg border text-[10px] font-semibold transition-colors cursor-pointer {bankName ===
											bankOpt
												? 'border-blue-500 bg-blue-50 dark:bg-blue-500/20 text-blue-700 dark:text-blue-300'
												: 'border-slate-200 dark:border-slate-700 text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
										>
											{bankOpt}
										</button>
									{/each}
								</div>
							</div>

							<div class="space-y-1.5">
								<label
									for="cashout-bank-account"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
								>
									{i18n.isBangla ? 'অ্যাকাউন্ট নম্বর' : 'Bank Account Number'}
									<span class="text-rose-500">*</span>
								</label>
								<input
									id="cashout-bank-account"
									type="text"
									bind:value={accountNumber}
									placeholder={i18n.isBangla ? 'ব্যাংক অ্যাকাউন্ট নম্বর' : 'Enter account number'}
									class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono font-bold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
								/>
							</div>

							<div class="space-y-1.5">
								<label
									for="cashout-bank-holder"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
								>
									{i18n.isBangla ? 'অ্যাকাউন্ট হোল্ডারের নাম' : 'Account Holder Name'}
									<span class="text-rose-500">*</span>
								</label>
								<input
									id="cashout-bank-holder"
									type="text"
									bind:value={accountName}
									placeholder={i18n.isBangla ? 'ব্যাংক অ্যাকাউন্টে থাকা নাম' : 'Full name on bank account'}
									class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
								/>
							</div>
						</div>
					{:else}
						<!-- bKash / Nagad / Rocket -->
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
							<div class="space-y-1.5">
								<label
									for="cashout-mfs-number"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
								>
									{i18n.isBangla
										? `${getMethodLabel(activeMethodConfig)} অ্যাকাউন্ট নম্বর`
										: `${getMethodLabel(activeMethodConfig)} Account Number`}
									<span class="text-rose-500">*</span>
								</label>
								<input
									id="cashout-mfs-number"
									type="tel"
									inputmode="numeric"
									bind:value={accountNumber}
									placeholder={selectedMethod === 'rocket' ? '017XXXXXXXXX' : '017XXXXXXXX'}
									class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono font-bold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
								/>
								<p class="text-[11px] text-slate-500 dark:text-slate-400">
									{#if selectedMethod === 'rocket'}
										{i18n.isBangla
											? '১১ বা ১২ ডিজিটের রকেট নম্বর (যেমন: 017112233445)'
											: '11 or 12-digit Rocket number (e.g. 017112233445)'}
									{:else}
										{i18n.isBangla
											? '১১ ডিজিটের পার্সোনাল নম্বর (013–019)'
											: '11-digit BD personal mobile number (013–019)'}
									{/if}
								</p>
							</div>

							<div class="space-y-1.5">
								<label
									for="cashout-mfs-name"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
								>
									{i18n.isBangla
										? 'অ্যাকাউন্ট হোল্ডারের নাম (ঐচ্ছিক)'
										: 'Account Holder Name (Optional)'}
								</label>
								<input
									id="cashout-mfs-name"
									type="text"
									bind:value={accountName}
									placeholder={i18n.isBangla ? 'আপনার নাম লিখুন' : 'Enter account name'}
									class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
								/>
							</div>
						</div>
					{/if}

					{#if selectedMethod !== 'wallet'}
						<div class="pt-1">
							<label
								for="save-payout-account"
								class="inline-flex items-center gap-2.5 cursor-pointer select-none"
							>
								<input
									id="save-payout-account"
									type="checkbox"
									bind:checked={saveAccount}
									class="w-4 h-4 rounded border-slate-300 dark:border-slate-600 text-[#5B4DFF] focus:ring-[#5B4DFF]"
								/>
								<span class="text-xs font-semibold text-slate-700 dark:text-slate-300">
									{i18n.isBangla
										? 'পরবর্তী বারের জন্য এই পেআউট অ্যাকাউন্ট সেভ রাখুন'
										: 'Save this payout account for future cashouts'}
								</span>
							</label>
						</div>
					{/if}
				</div>
			</div>

			<!-- Submit Review Button -->
			<div class="pt-1 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
				<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1.5">
					<ShieldCheck class="w-4 h-4 text-emerald-500 shrink-0" />
					<span>
						{i18n.isBangla
							? 'পরবর্তী ধাপে আপনি সম্পূর্ণ বিস্তারিত রিভিউ করে নিশ্চিত করতে পারবেন'
							: 'You will review all payout details before final confirmation'}
					</span>
				</p>
				<Button
					type="submit"
					disabled={submitting || availableBalancePaisa < minCashoutPaisa}
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-11 px-6 text-xs sm:text-sm font-bold shadow-sm shadow-[#5B4DFF]/25 cursor-pointer shrink-0"
				>
					<ArrowDownToLine class="w-4 h-4 mr-2" />
					<span>
						{i18n.isBangla
							? 'ক্যাশআউট রিভিউ ও নিশ্চিত করুন'
							: 'Review & Confirm Cashout'}
					</span>
				</Button>
			</div>
		</form>

		<!-- Cashout History Section (ALWAYS Visible) -->
		<div
			class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 shadow-xs overflow-hidden"
		>
			<div
				class="p-5 border-b border-slate-100 dark:border-slate-800 flex flex-col md:flex-row md:items-center justify-between gap-3"
			>
				<div class="flex items-center gap-2.5">
					<span
						class="w-9 h-9 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0"
					>
						<History class="w-4 h-4" />
					</span>
					<div>
						<h2 class="text-base font-black text-slate-900 dark:text-white">
							{i18n.isBangla ? 'ক্যাশআউট ইতিহাস' : 'Cashout History'}
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? `মোট ${formatNumber(history.length)}টি লেনদেন`
								: `${history.length} total request${history.length === 1 ? '' : 's'}`}
						</p>
					</div>
				</div>

				<!-- Status Filter Pills -->
				<div class="flex items-center flex-wrap gap-1.5">
					{#each filterTabs as tab (tab.key)}
						{@const count = historyCounts[tab.key]}
						<button
							type="button"
							onclick={() => (statusFilter = tab.key)}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {statusFilter ===
							tab.key
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
								: 'bg-slate-50 dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800'}"
						>
							<span>{tab.label}</span>
							<span
								class="px-1.5 py-0.5 rounded-full text-[10px] font-bold {statusFilter === tab.key
									? 'bg-white/20 text-white'
									: 'bg-slate-200/80 dark:bg-slate-800 text-slate-600 dark:text-slate-400'}"
							>
								{formatNumber(count)}
							</span>
						</button>
					{/each}
				</div>
			</div>

			{#if history.length === 0}
				<div class="py-14 px-6 text-center space-y-2.5">
					<div
						class="w-14 h-14 rounded-2xl bg-slate-100 dark:bg-slate-800 text-slate-400 dark:text-slate-500 flex items-center justify-center mx-auto"
					>
						<Landmark class="w-7 h-7" />
					</div>
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{i18n.isBangla
							? 'এখনো কোনো ক্যাশআউট করা হয়নি'
							: 'No cashout requests yet'}
					</p>
					<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
						{i18n.isBangla
							? 'উপরের ফর্ম ব্যবহার করে আপনার প্রথম ইনস্ট্যান্ট ক্যাশআউট রিকোয়েস্ট জমা দিন।'
							: 'Use the form above to make your first instant cashout request.'}
					</p>
				</div>
			{:else if filteredHistory.length === 0}
				<div class="py-12 px-6 text-center space-y-3">
					<History class="w-10 h-10 text-slate-300 dark:text-slate-700 mx-auto" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">
						{i18n.isBangla
							? 'এই স্ট্যাটাসে কোনো ক্যাশআউট পাওয়া যায়নি'
							: 'No cashouts match this status filter'}
					</p>
					<Button
						variant="outline"
						size="sm"
						onclick={() => (statusFilter = 'all')}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						{i18n.isBangla ? 'সব দেখুন' : 'Show All'}
					</Button>
				</div>
			{:else}
				<div class="divide-y divide-slate-100 dark:divide-slate-800">
					{#each filteredHistory as req (req.id)}
						{@const mCfg = getMethodConfig(req.method)}
						{@const MIcon = mCfg.icon}
						{@const st = getStatusBadge(req.status)}
						<div
							class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col sm:flex-row sm:items-start justify-between gap-4"
						>
							<div class="flex items-start gap-3.5 min-w-0 flex-1">
								<div
									class="w-10 h-10 rounded-xl {mCfg.iconBg} text-white flex items-center justify-center shrink-0 shadow-xs mt-0.5"
								>
									<MIcon class="w-5 h-5" />
								</div>

								<div class="space-y-1.5 min-w-0 flex-1">
									<div class="flex items-center flex-wrap gap-2">
										<span class="text-base font-black font-mono text-slate-900 dark:text-white">
											{formatMoney(req.amount)}
										</span>
										<Badge variant="outline" class="text-[11px] font-bold {mCfg.pillCls}">
											{getMethodLabel(mCfg)}
										</Badge>
										<Badge variant="outline" class="text-[11px] font-bold {st.cls}">
											{st.label}
										</Badge>
									</div>

									<div
										class="flex items-center flex-wrap gap-x-3 gap-y-1 text-xs text-slate-600 dark:text-slate-400"
									>
										{#if req.method.toLowerCase() === 'wallet'}
											<span class="font-semibold text-[#5B4DFF] dark:text-violet-400">
												{i18n.isBangla ? 'কাজী ওয়ালেট (তাৎক্ষণিক)' : 'KAZI Wallet (Instant)'}
											</span>
										{:else}
											{#if req.account_number}
												<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
													{req.account_number}
												</span>
											{/if}
											{#if req.account_name}
												<span class="text-slate-500 dark:text-slate-400">
													({req.account_name})
												</span>
											{/if}
										{/if}
									</div>

									<div
										class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400"
									>
										<span class="inline-flex items-center gap-1">
											<Clock class="w-3 h-3" />
											{i18n.isBangla ? 'অনুরোধ:' : 'Requested:'}
											{formatDateTime(req.created_at)}
										</span>
										{#if req.processed_at}
											<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
												<CheckCircle2 class="w-3 h-3" />
												{i18n.isBangla ? 'প্রসেসড:' : 'Processed:'}
												{formatDateTime(req.processed_at)}
											</span>
										{/if}
									</div>

									{#if req.reference_id}
										<div class="pt-1">
											<span
												class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-50 dark:bg-emerald-500/15 border border-emerald-200/80 dark:border-emerald-500/30 text-[11px] font-mono font-bold text-emerald-700 dark:text-emerald-300"
											>
												<span>TrxID: {req.reference_id}</span>
												<button
													type="button"
													onclick={() => copyReference(req.reference_id!, req.id)}
													aria-label={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
													title={i18n.isBangla ? 'TrxID কপি করুন' : 'Copy TrxID'}
													class="p-0.5 rounded hover:bg-emerald-200/60 dark:hover:bg-emerald-500/25 transition-colors cursor-pointer"
												>
													{#if copiedId === req.id}
														<Check class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-300" />
													{:else}
														<Copy class="w-3.5 h-3.5" />
													{/if}
												</button>
											</span>
										</div>
									{/if}

									{#if req.failure_reason}
										<div
											class="mt-1.5 inline-flex items-start gap-2 px-3 py-2 rounded-xl bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-xs text-rose-700 dark:text-rose-300"
										>
											<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" />
											<span>
												<strong>
													{req.status === 'cancelled'
														? i18n.isBangla
															? 'বাতিলের কারণ:'
															: 'Reason:'
														: i18n.isBangla
															? 'ব্যর্থতার কারণ:'
															: 'Failure Reason:'}
												</strong>
												{req.failure_reason}
											</span>
										</div>
									{/if}
								</div>
							</div>

							{#if req.status === 'pending'}
								<div class="shrink-0 sm:self-center">
									<Button
										variant="outline"
										size="sm"
										onclick={() => (cancelTarget = req)}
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
			aria-labelledby="cashout-review-title"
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
							id="cashout-review-title"
							class="text-base font-black text-slate-900 dark:text-white"
						>
							{i18n.isBangla ? 'ক্যাশআউট নিশ্চিত করুন' : 'Confirm Cashout'}
						</h2>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{i18n.isBangla
								? 'জমা দেওয়ার আগে তথ্যগুলো যাচাই করে নিন'
								: 'Please verify your payout details before submitting'}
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
							{i18n.isBangla ? 'উত্তোলনের পরিমাণ' : 'Cashout Amount'}
						</span>
						<span class="font-mono font-bold text-slate-900 dark:text-white">
							{formatMoney(parsedAmountPaisa)}
						</span>
					</div>

					<div class="flex items-center justify-between gap-2">
						<span class="text-slate-500 dark:text-slate-400 font-semibold">
							{i18n.isBangla ? 'সার্ভিস ফি' : 'Service Fee'}
						</span>
						<span class="font-mono font-bold text-emerald-600 dark:text-emerald-400">
							{i18n.isBangla ? '৳০' : '৳0'}
						</span>
					</div>

					<div
						class="pt-2.5 border-t border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-2"
					>
						<span class="font-bold text-slate-800 dark:text-slate-200">
							{i18n.isBangla ? 'মোট প্রাপ্য' : 'Net Receivable'}
						</span>
						<span class="text-lg font-black font-mono text-emerald-600 dark:text-emerald-400">
							{formatMoney(parsedAmountPaisa)}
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
									? 'কাজী ওয়ালেট ইনস্ট্যান্ট ক্রেডিট'
									: 'KAZI Wallet Instant Credit'}
							</p>
							<p class="text-[11px] opacity-90">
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
									: 'Will be saved to your payout account'}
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
						onclick={submitCashout}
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
									: 'Confirm Cashout'}
						</span>
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}

<!-- Cancel Pending Cashout Confirmation Modal -->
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
			aria-labelledby="cancel-cashout-title"
			class="relative z-10 w-full max-w-sm rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2"
			>
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-5 h-5 text-rose-500" />
					<h2
						id="cancel-cashout-title"
						class="text-base font-black text-slate-900 dark:text-white"
					>
						{i18n.isBangla ? 'ক্যাশআউট বাতিল করবেন?' : 'Cancel Cashout Request?'}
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
						? 'এই পেন্ডিং রিকোয়েস্টটি বাতিল করলে পুরো টাকা সাথে সাথে আপনার উপলব্ধ ব্যালেন্সে ফেরত চলে আসবে।'
						: 'Cancelling this pending request will immediately refund the full amount back to your available balance.'}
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
						onclick={confirmCancelCashout}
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
