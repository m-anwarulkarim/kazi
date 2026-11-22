<script lang="ts">
	import type { MethodKey, HistoryFilter, CashoutSummary, CashoutRequest } from './types';
	import { normalizeDigits, formatMoney, isValidMethod, getMethodConfig } from './helpers';
	import CashoutHeader from './_components/CashoutHeader.svelte';
	import CashoutKpiCards from './_components/CashoutKpiCards.svelte';
	import CashoutMethodPicker from './_components/CashoutMethodPicker.svelte';
	import CashoutAmountFields from './_components/CashoutAmountFields.svelte';
	import CashoutHistory from './_components/CashoutHistory.svelte';
	import CashoutReviewModal from './_components/CashoutReviewModal.svelte';
	import CancelCashoutModal from './_components/CancelCashoutModal.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import CashInHand from '$lib/components/rider/cash-in-hand.svelte';
	import { ApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Wallet, ArrowDownToLine, History, ShieldCheck, Sparkles } from 'lucide-svelte';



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



	// Derived limits & balances
	const availableBalancePaisa = $derived(summary?.available_balance ?? 0);
	const pendingCashoutsPaisa = $derived(summary?.pending_cashouts ?? 0);
	const totalCashedOutPaisa = $derived(summary?.total_cashed_out ?? 0);
	const walletBalancePaisa = $derived(summary?.wallet_balance ?? 0);
	const cashHeldPaisa = $derived(summary?.cash_held ?? 0);
	const cashNettedPaisa = $derived(summary?.cash_netted ?? 0);
	const depositRequiredPaisa = $derived(summary?.deposit_required ?? 0);
	let cashCard = $state<{ refresh: () => Promise<void> } | undefined>();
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
			history.filter((h) => h.status === 'pending' || h.status === 'processing' || h.status === 'awaiting_second_approval').length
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
		pending: history.filter((r) => r.status === 'pending' || r.status === 'awaiting_second_approval').length,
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
		statusFilter === 'all' ? history : history.filter((r) => r.status === statusFilter || (statusFilter === 'pending' && r.status === 'awaiting_second_approval'))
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
			void cashCard?.refresh();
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
		} catch (err) {
			toast.error(
				err instanceof ApiError && err.status > 0
					? err.message
					: i18n.isBangla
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
	<CashoutHeader {loading} {refreshing} {loadData} />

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
		<CashInHand bind:this={cashCard} onchange={() => loadData(true)} />

		<!-- 4 Responsive Summary KPI Cards -->
		<CashoutKpiCards
			{summary}
			{availableBalancePaisa}
			{pendingCashoutsPaisa}
			{totalCashedOutPaisa}
			{walletBalancePaisa}
			{cashHeldPaisa}
			{cashNettedPaisa}
			{depositRequiredPaisa}
			{maxDailyCashoutPaisa}
			{todayCashedOutPaisa}
			{dailyProgressPct}
			{pendingCount}
		/>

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
			<CashoutMethodPicker {selectedMethod} {savedForSelected} {applySavedAccount} {selectMethod} />

			<!-- Amount & Dynamic Method Fields -->
			<CashoutAmountFields
				{selectedMethod}
				bind:amountInput
				bind:accountNumber
				bind:accountName
				bind:bankName
				bind:saveAccount
				{availableBalancePaisa}
				{walletBalancePaisa}
				{minCashoutPaisa}
				{dailyRemainingPaisa}
				{activeMethodConfig}
				{parsedAmountPaisa}
				{projectedWalletBalancePaisa}
				{amountFeedback}
				{setAmountFromTaka}
				{setPercentageAmount}
			/>

			<!-- Blocked Cashout Reason Banner -->
			{#if depositRequiredPaisa > 0}
				<div class="rounded-xl border border-amber-300 dark:border-amber-500/40 bg-amber-50 dark:bg-amber-500/10 px-4 py-3 flex items-start gap-3">
					<svg class="w-5 h-5 text-amber-500 shrink-0 mt-0.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126zM12 15.75h.007v.008H12v-.008z"/></svg>
					<div>
						<p class="text-sm font-black text-amber-700 dark:text-amber-300">
							{i18n.isBangla ? 'আগে ক্যাশ ডিপোজিট করুন' : 'Cash deposit required first'}
						</p>
						<p class="text-xs text-amber-600 dark:text-amber-400 mt-0.5">
							{i18n.isBangla
								? `আপনার কাছে প্ল্যাটফর্মের ৳${Math.round(depositRequiredPaisa / 100)} টাকা আছে। ক্যাশআউটের আগে এই টাকা হাবে জমা দিন।`
								: `You are holding ৳${Math.round(depositRequiredPaisa / 100)} of platform cash. Deposit it at a hub before cashout.`}
						</p>
					</div>
				</div>
			{:else if availableBalancePaisa < minCashoutPaisa && availableBalancePaisa > 0}
				<div class="rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 px-4 py-3 flex items-start gap-3">
					<svg class="w-5 h-5 text-slate-400 shrink-0 mt-0.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10"/><path stroke-linecap="round" stroke-linejoin="round" d="M12 16v-4m0-4h.01"/></svg>
					<p class="text-xs text-slate-600 dark:text-slate-400">
						{i18n.isBangla
							? `সর্বনিম্ন ক্যাশআউট পরিমাণ ৳${Math.round(minCashoutPaisa / 100)}। আরো ডেলিভারি করুন এবং ব্যালেন্স বাড়লে ক্যাশআউট করা যাবে।`
							: `Minimum cashout is ৳${Math.round(minCashoutPaisa / 100)}. Complete more deliveries to reach the minimum.`}
					</p>
				</div>
			{/if}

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
		<CashoutHistory
			{history}
			bind:statusFilter
			{copiedId}
			bind:cancelTarget
			{historyCounts}
			{filterTabs}
			{filteredHistory}
			{copyReference}
		/>
	{/if}
</div>

<!-- Confirmation Review Modal -->
<CashoutReviewModal
	{submitting}
	{selectedMethod}
	{accountNumber}
	{accountName}
	{bankName}
	{saveAccount}
	{showConfirmModal}
	{walletBalancePaisa}
	{activeMethodConfig}
	{parsedAmountPaisa}
	{projectedWalletBalancePaisa}
	{submitCashout}
	{closeModals}
/>

<!-- Cancel Pending Cashout Confirmation Modal -->
<CancelCashoutModal {cancelTarget} {cancelling} {confirmCancelCashout} {closeModals} />
