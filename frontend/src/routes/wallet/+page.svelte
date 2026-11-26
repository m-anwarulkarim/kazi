<script lang="ts">
	import { onMount } from 'svelte';
	import { walletStore } from '$lib/stores/wallet.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Wallet,
		ArrowLeft,
		Plus,
		ArrowUpRight,
		ArrowDownLeft,
		CreditCard,
		Smartphone,
		Banknote,
		Loader2,
		History,
		RefreshCw,
		PiggyBank,
		Zap,
		Users, Receipt, Send } from 'lucide-svelte';
	import SavingsPocketsPanel from './_components/SavingsPocketsPanel.svelte';
	import AutoTopupBnplPanel from './_components/AutoTopupBnplPanel.svelte';
	import BillSplitPanel from './_components/BillSplitPanel.svelte';
	import SpendingCoachAndBundles from '$lib/components/ai/SpendingCoachAndBundles.svelte';
	import { Sparkles } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	const wCur = $derived((walletStore.wallet?.currency || country.current.currency || 'BDT').toUpperCase());
	let activeTab = $state<'overview' | 'savings' | 'autopay' | 'splits' | 'coach'>('overview');
	let customAmount = $state('');
	let selectedMethod = $state('bkash');
	let toppingUp = $state(false);

	const quickAmounts = $derived(wCur === 'BDT' ? [100, 200, 500, 1000, 2000, 5000] : [10, 25, 50, 100, 250, 500]);

	const methods = $derived(
		wCur !== 'BDT'
			? [
					{
						id: 'stripe',
						label: 'Debit / Credit Card (Stripe)',
						badge: wCur,
						desc: 'Visa, Mastercard, Amex (UK / International)',
						icon: CreditCard
					},
					{
						id: 'apple_pay',
						label: 'Apple Pay / Google Pay',
						badge: 'Fast',
						desc: 'Instant digital wallet top-up',
						icon: Smartphone
					}
				]
			: [
					{
						id: 'bkash',
						label: t('pm_bkash'),
						badge: t('direct'),
						desc: t('you_are_taken_to_the_bkash_payment_page'),
						icon: Smartphone
					},
					{
						id: 'card',
						label: t('card_mobile_banking'),
						badge: 'SSLCommerz',
						desc: t('visa_mastercard_nagad_rocket_etc_you_choose_on_the'),
						icon: CreditCard
					}
				]
	);

	$effect(() => {
		if (methods.length > 0 && !methods.some((m) => m.id === selectedMethod)) {
			selectedMethod = methods[0].id;
		}
	});

	async function handleTopUp(amount: number) {
		if (amount < 10) {
			const minStr = formatPrice(10, wCur);
			toast.error(isBn ? `সর্বনিম্ন ${minStr} টপ-আপ করতে হবে` : `Minimum top-up amount is ${minStr}`);
			return;
		}
		toppingUp = true;
		const result = await walletStore.topUp(Math.round(amount * 100), selectedMethod);
		if (result.success) {
			if (result.gateway_url) {
				const gatewayName = selectedMethod === 'bkash' ? (t('pm_bkash')) : 'Payment Gateway';
				toast.info(isBn ? `${gatewayName} পেমেন্ট পেজে নিয়ে যাওয়া হচ্ছে...` : `Redirecting to ${gatewayName}...`);
				window.location.href = result.gateway_url;
				return;
			}
			const amtStr = formatPrice(amount, wCur);
			if (result.pending) {
				toast.success(
					isBn
						? `${amtStr} টপ-আপ অনুরোধ জমা হয়েছে — পেমেন্ট নিশ্চিত হলে ব্যালেন্সে যোগ হবে`
						: `${amtStr} top-up request submitted — your balance updates once confirmed`
				);
			} else {
				toast.success(isBn ? `${amtStr} সফলভাবে টপ-আপ হয়েছে!` : `${amtStr} topped up successfully!`);
			}
			customAmount = '';
			await walletStore.fetchTransactions();
		} else {
			toast.error(result.error || (t('topup_failed')));
		}
		toppingUp = false;
	}

	function handleCustomTopUp() {
		const amount = parseFloat(customAmount);
		if (isNaN(amount) || amount < 10) {
			const minStr = formatPrice(10, wCur);
			toast.error(isBn ? `সঠিক পরিমাণ লিখুন (সর্বনিম্ন ${minStr})` : `Enter a valid amount (min ${minStr})`);
			return;
		}
		handleTopUp(amount);
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function txTypeLabel(type: string): string {
		const mapEn: Record<string, string> = {
			credit: 'Credit',
			debit: 'Debit',
			topup: 'Top-up',
			refund: 'Refund',
			payment: 'Payment',
			cashback: 'Cashback'
		};
		const mapBn: Record<string, string> = {
			credit: 'জমা',
			debit: 'খরচ',
			topup: 'টপ-আপ',
			refund: 'রিফান্ড',
			payment: 'পেমেন্ট',
			cashback: 'ক্যাশব্যাক'
		};
		const map = isBn ? mapBn : mapEn;
		return map[type?.toLowerCase()] || type || (t('transaction'));
	}

	onMount(async () => {
		if (auth.isLoggedIn) {
			await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]);
		}

		if (typeof window !== 'undefined') {
			const urlParams = new URLSearchParams(window.location.search);
			const status = urlParams.get('status');
			const trxID = urlParams.get('trxID');
			const amount = urlParams.get('amount');
			const gateway = urlParams.get('gateway') || '';
			const gatewayTitle = gateway === 'bkash' ? 'bKash' : (gateway === 'sslcommerz' ? (t('sslcommerz_card_mobile_banking')) : '');
			const methodLabel = gatewayTitle ? `${gatewayTitle} ` : '';

			if (status === 'success') {
				toast.success(
					isBn
						? `${methodLabel}পেমেন্ট সফল হয়েছে! ${amount ? `৳${amount}` : ''} ওয়ালেটে যোগ হয়েছে (TrxID: ${trxID || ''})`
						: `${methodLabel}payment successful! ${amount ? `৳${amount}` : ''} credited to your wallet (TrxID: ${trxID || ''})`
				);
				await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]);
				window.history.replaceState({}, '', window.location.pathname);
			} else if (status === 'cancelled') {
				toast.info(isBn ? `${methodLabel}পেমেন্ট বাতিল করা হয়েছে` : `${methodLabel}payment was cancelled`);
				window.history.replaceState({}, '', window.location.pathname);
			} else if (status === 'failed') {
				const errMsg = urlParams.get('error') || '';
				toast.error(
					isBn
						? `${methodLabel}পেমেন্ট সম্পন্ন করা যায়নি ${errMsg ? `(${errMsg})` : ''}`
						: `${methodLabel}payment failed ${errMsg ? `(${errMsg})` : ''}`
				);
				window.history.replaceState({}, '', window.location.pathname);
			}
		}
	});
</script>

<svelte:head>
	<title>{t('my_wallet_kazi_superapp')}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-5xl mx-auto space-y-6">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{t('my_wallet')}
				</h1>
			</div>

			{#if auth.isLoggedIn}
				<div class="flex items-center gap-1.5 overflow-x-auto pb-1 max-w-full">
					{#each [
						{ id: 'overview', en: 'Overview & Top-Up', bn: 'ব্যালেন্স ও টপ-আপ', icon: Wallet },
						{ id: 'savings', en: 'Savings & Round-Up', bn: 'সেভিংস ও রাউন্ড-আপ', icon: PiggyBank },
						{ id: 'autopay', en: 'Auto Top-Up & PayLater', bn: 'অটো টপ-আপ ও BNPL', icon: Zap },
						{ id: 'splits', en: 'Bill Splitting', bn: 'বিল স্প্লিট', icon: Users },
						{ id: 'coach', en: 'AI Coach & Bundles', bn: 'AI কোচ ও বান্ডেল', icon: Sparkles }
					] as tb}
						{@const TbIcon = tb.icon}
						<button
							type="button"
							onclick={() => (activeTab = tb.id as any)}
							class={`px-3.5 py-2 rounded-xl text-xs font-bold whitespace-nowrap inline-flex items-center gap-1.5 cursor-pointer border transition-all ${
								activeTab === tb.id
									? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
									: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-white/10 text-slate-600 dark:text-slate-300'
							}`}
						>
							<TbIcon class="w-3.5 h-3.5" />
							{isBn ? tb.bn : tb.en}
						</button>
					{/each}
				</div>
			{/if}
		</div>

		{#if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Wallet class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500 dark:text-slate-400">
						{t('sign_in_to_view_your_wallet')}
					</p>
					<a href="/auth/login">
						<Button class="mt-4 rounded-xl bg-[#00EB79] text-[#04110D] font-bold">{t('sign_in')}</Button>
					</a>
				</CardContent>
			</Card>
		{:else if activeTab === 'savings'}
			<SavingsPocketsPanel onBalanceChanged={async () => { await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]); }} />
		{:else if activeTab === 'autopay'}
			<AutoTopupBnplPanel onBalanceChanged={async () => { await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]); }} />
		{:else if activeTab === 'splits'}
			<BillSplitPanel onBalanceChanged={async () => { await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]); }} />
		{:else if activeTab === 'coach'}
			<SpendingCoachAndBundles />
		{:else}
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
				<div class="lg:col-span-6 space-y-5">
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-emerald-500 to-teal-600 text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center justify-between mb-4">
						<div class="flex items-center gap-2">
							<Wallet class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">{t('ref_method_wallet')}</span>
						</div>
						<button onclick={() => walletStore.fetch()} class="p-1.5 rounded-lg bg-white/20 hover:bg-white/30 transition cursor-pointer">
							<RefreshCw class="w-4 h-4" />
						</button>
					</div>
					<div class="text-3xl font-black tracking-tight">{walletStore.balanceFormatted}</div>
					<p class="text-xs opacity-75 mt-1">{t('current_balance')}</p>
				</CardContent>
			</Card>
				</div>

				<div class="lg:col-span-6">
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<Plus class="w-4 h-4" />
						{t('quick_topup')}
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-4">
					<div class="grid grid-cols-3 gap-2">
						{#each quickAmounts as amount}
							<button
								onclick={() => handleTopUp(amount)}
								disabled={toppingUp}
								class="py-3 px-2 rounded-xl border-2 border-slate-200 dark:border-slate-700 hover:border-emerald-400 dark:hover:border-emerald-500 hover:bg-emerald-50 dark:hover:bg-emerald-950/30 transition font-bold text-slate-700 dark:text-slate-200 text-sm cursor-pointer"
							>
								{formatPrice(amount, wCur)}
							</button>
						{/each}
					</div>

					<div class="flex gap-2">
						<Input
							type="number"
							placeholder={t('enter_custom_amount')}
							bind:value={customAmount}
							class="rounded-xl"
						/>
						<Button
							onclick={handleCustomTopUp}
							disabled={toppingUp || !customAmount}
							class="rounded-xl bg-emerald-600 hover:bg-emerald-700 shrink-0"
						>
							{#if toppingUp}
								<Loader2 class="w-4 h-4 animate-spin" />
							{:else}
								{t('top_up')}
							{/if}
						</Button>
					</div>

					<div class="grid grid-cols-2 gap-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
						<a href="/wallet/transfer" class="p-3 rounded-xl bg-emerald-50 dark:bg-[#0B3828] hover:bg-emerald-100 border border-emerald-200 dark:border-[#00EB79]/25 text-center text-xs font-bold text-emerald-700 dark:text-[#00EB79] transition-colors">
							<Send class="h-4 w-4" strokeWidth={2} aria-hidden="true" /> {t('send_money_p2p')}
						</a>
						<a href="/wallet/bills" class="p-3 rounded-xl bg-amber-50 dark:bg-amber-950/40 hover:bg-amber-100 border border-amber-200 dark:border-amber-800/40 text-center text-xs font-bold text-amber-800 dark:text-amber-300 transition-colors">
							<Receipt class="h-4 w-4" strokeWidth={2} aria-hidden="true" /> {t('bill_pay_recharge')}
						</a>
					</div>

					<div class="space-y-2">
						<p class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
							{t('payment')}
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each methods as method}
								{@const MethodIcon = method.icon}
								<button
									onclick={() => (selectedMethod = method.id)}
									class="flex items-center gap-2.5 p-2.5 sm:p-3 rounded-xl border-2 transition text-left cursor-pointer
										{selectedMethod === method.id
											? 'border-emerald-500 bg-emerald-50/80 dark:bg-emerald-950/30 text-emerald-900 dark:text-emerald-300 shadow-xs'
											: 'border-slate-200 dark:border-slate-700 hover:border-slate-300 text-slate-700 dark:text-slate-300 bg-white dark:bg-slate-900'}"
								>
									<div class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0 {selectedMethod === method.id ? 'bg-emerald-500 text-white' : 'bg-slate-100 dark:bg-slate-800 text-slate-500'}">
										<MethodIcon class="w-4 h-4" />
									</div>
									<div class="min-w-0 flex-1">
										<div class="flex items-center gap-1.5 flex-wrap">
											<span class="text-xs sm:text-sm font-bold truncate">{method.label}</span>
											{#if method.badge}
												<span class="text-[9px] font-semibold px-1.5 py-0.2 rounded-md bg-slate-200/80 dark:bg-slate-700 text-slate-600 dark:text-slate-300">
													{method.badge}
												</span>
											{/if}
										</div>
										<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5">{method.desc}</p>
									</div>
								</button>
							{/each}
						</div>
					</div>
				</CardContent>
			</Card>
				</div>

				<div class="lg:col-span-6">
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<History class="w-4 h-4" />
						{t('transaction_history')}
					</CardTitle>
				</CardHeader>
				<CardContent>
					{#if walletStore.transactions.length === 0}
						<div class="py-8 text-center">
							<Banknote class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600 mb-2" />
							<p class="text-sm text-slate-500 dark:text-slate-400">
								{t('no_transactions_yet')}
							</p>
						</div>
					{:else}
						<div class="space-y-3">
							{#each walletStore.transactions as tx}
								<div class="flex items-center gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50">
									<div class="w-9 h-9 rounded-full flex items-center justify-center shrink-0
										{tx.type === 'credit' || tx.type === 'topup' || tx.type === 'refund' || tx.type === 'cashback'
											? 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600'
											: 'bg-red-100 dark:bg-red-900/30 text-red-600'}">
										{#if tx.type === 'credit' || tx.type === 'topup' || tx.type === 'refund' || tx.type === 'cashback'}
											<ArrowDownLeft class="w-4 h-4" />
										{:else}
											<ArrowUpRight class="w-4 h-4" />
										{/if}
									</div>
									<div class="flex-1 min-w-0">
										<p class="text-sm font-semibold text-slate-800 dark:text-white truncate">
											{tx.description || txTypeLabel(tx.type)}
										</p>
										<p class="text-xs text-slate-500 dark:text-slate-400">{formatDate(tx.created_at)}</p>
									</div>
									<span class="text-sm font-bold shrink-0
										{tx.type === 'credit' || tx.type === 'topup' || tx.type === 'refund' || tx.type === 'cashback'
											? 'text-emerald-600'
											: 'text-red-600'}">
										{tx.type === 'credit' || tx.type === 'topup' || tx.type === 'refund' || tx.type === 'cashback' ? '+' : '-'}{formatPrice(((tx.amount ?? 0) / 100).toFixed(0))}
									</span>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>
				</div>
			</div>
		{/if}
	</div>
</div>
