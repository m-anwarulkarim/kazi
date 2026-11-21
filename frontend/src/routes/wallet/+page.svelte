<script lang="ts">
	import { onMount } from 'svelte';
	import { walletStore } from '$lib/stores/wallet.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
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
		RefreshCw
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let customAmount = $state('');
	let selectedMethod = $state('bkash');
	let toppingUp = $state(false);

	const quickAmounts = [100, 200, 500, 1000, 2000, 5000];

	const methods = $derived([
		{
			id: 'bkash',
			label: isBn ? 'বিকাশ' : 'bKash',
			badge: isBn ? 'সরাসরি' : 'Direct',
			desc: isBn ? 'বিকাশের নিজস্ব পেমেন্ট পেজে যাবেন' : 'You are taken to the bKash payment page',
			icon: Smartphone
		},
		{
			id: 'card',
			label: isBn ? 'কার্ড / মোবাইল ব্যাংকিং' : 'Card / Mobile banking',
			badge: 'SSLCommerz',
			desc: isBn ? 'ভিসা, মাস্টারকার্ড, নগদ, রকেট ইত্যাদি — SSLCommerz পেজে বেছে নেবেন' : 'Visa, Mastercard, Nagad, Rocket etc. — you choose on the SSLCommerz page',
			icon: CreditCard
		}
	]);

	async function handleTopUp(amount: number) {
		if (amount < 10) {
			toast.error(isBn ? 'সর্বনিম্ন ৳১০ টপ-আপ করতে হবে' : 'Minimum top-up amount is ৳10');
			return;
		}
		toppingUp = true;
		const result = await walletStore.topUp(Math.round(amount * 100), selectedMethod);
		if (result.success) {
			if (result.gateway_url) {
				const gatewayName = selectedMethod === 'bkash' ? (isBn ? 'বিকাশ' : 'bKash') : 'SSLCommerz';
				toast.info(isBn ? `${gatewayName} পেমেন্ট পেজে নিয়ে যাওয়া হচ্ছে...` : `Redirecting to ${gatewayName} payment gateway...`);
				window.location.href = result.gateway_url;
				return;
			}
			if (result.pending) {
				toast.success(
					isBn
						? `৳${amount} টপ-আপ অনুরোধ জমা হয়েছে — পেমেন্ট নিশ্চিত হলে ব্যালেন্সে যোগ হবে`
						: `৳${amount} top-up request submitted — your balance updates once the payment is confirmed`
				);
			} else {
				toast.success(isBn ? `৳${amount} সফলভাবে টপ-আপ হয়েছে!` : `৳${amount} topped up successfully!`);
			}
			customAmount = '';
			await walletStore.fetchTransactions();
		} else {
			toast.error(result.error || (isBn ? 'টপ-আপ ব্যর্থ হয়েছে' : 'Top-up failed'));
		}
		toppingUp = false;
	}

	function handleCustomTopUp() {
		const amount = parseFloat(customAmount);
		if (isNaN(amount) || amount < 10) {
			toast.error(isBn ? 'সঠিক পরিমাণ লিখুন (সর্বনিম্ন ৳১০)' : 'Enter a valid amount (min ৳10)');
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
		return map[type?.toLowerCase()] || type || (isBn ? 'লেনদেন' : 'Transaction');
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
			const gatewayTitle = gateway === 'bkash' ? 'bKash' : (gateway === 'sslcommerz' ? (isBn ? 'SSLCommerz (কার্ড / মোবাইল ব্যাংকিং)' : 'SSLCommerz (card / mobile banking)') : '');
			const methodLabel = gatewayTitle ? `${gatewayTitle} ` : '';

			if (status === 'success') {
				toast.success(
					isBn
						? `🎉 ${methodLabel}পেমেন্ট সফল হয়েছে! ${amount ? `৳${amount}` : ''} ওয়ালেটে যোগ হয়েছে (TrxID: ${trxID || ''})`
						: `🎉 ${methodLabel}payment successful! ${amount ? `৳${amount}` : ''} credited to your wallet (TrxID: ${trxID || ''})`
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
	<title>{isBn ? 'আমার ওয়ালেট | KAZI SuperApp' : 'My Wallet | KAZI SuperApp'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">
				{isBn ? 'আমার ওয়ালেট' : 'My Wallet'}
			</h1>
		</div>

		{#if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Wallet class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500 dark:text-slate-400">
						{isBn ? 'ওয়ালেট দেখতে লগইন করুন' : 'Sign in to view your wallet'}
					</p>
					<a href="/auth/login">
						<Button class="mt-4 rounded-xl bg-[#00EB79] text-[#04110D] font-bold">{isBn ? 'লগইন' : 'Sign In'}</Button>
					</a>
				</CardContent>
			</Card>
		{:else}
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-emerald-500 to-teal-600 text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center justify-between mb-4">
						<div class="flex items-center gap-2">
							<Wallet class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">{isBn ? 'কাজী ওয়ালেট' : 'KAZI Wallet'}</span>
						</div>
						<button onclick={() => walletStore.fetch()} class="p-1.5 rounded-lg bg-white/20 hover:bg-white/30 transition cursor-pointer">
							<RefreshCw class="w-4 h-4" />
						</button>
					</div>
					<div class="text-3xl font-black tracking-tight">{walletStore.balanceFormatted}</div>
					<p class="text-xs opacity-75 mt-1">{isBn ? 'বর্তমান ব্যালেন্স' : 'Current Balance'}</p>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<Plus class="w-4 h-4" />
						{isBn ? 'দ্রুত টপ-আপ' : 'Quick Top-Up'}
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
								{formatPrice(amount)}
							</button>
						{/each}
					</div>

					<div class="flex gap-2">
						<Input
							type="number"
							placeholder={isBn ? 'অন্য পরিমাণ লিখুন...' : 'Enter custom amount...'}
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
								{isBn ? 'টপ-আপ' : 'Top Up'}
							{/if}
						</Button>
					</div>

					<div class="grid grid-cols-2 gap-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
						<a href="/wallet/transfer" class="p-3 rounded-xl bg-emerald-50 dark:bg-[#0B3828] hover:bg-emerald-100 border border-emerald-200 dark:border-[#00EB79]/25 text-center text-xs font-bold text-emerald-700 dark:text-[#00EB79] transition-colors">
							💸 {isBn ? 'সেন্ড মানি (P2P)' : 'Send Money (P2P)'}
						</a>
						<a href="/wallet/bills" class="p-3 rounded-xl bg-amber-50 dark:bg-amber-950/40 hover:bg-amber-100 border border-amber-200 dark:border-amber-800/40 text-center text-xs font-bold text-amber-800 dark:text-amber-300 transition-colors">
							🧾 {isBn ? 'বিল পেমেন্ট ও রিচার্জ' : 'Bill Pay & Recharge'}
						</a>
					</div>

					<div class="space-y-2">
						<p class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
							{isBn ? 'পেমেন্ট মাধ্যম' : 'Payment Method'}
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

			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<History class="w-4 h-4" />
						{isBn ? 'লেনদেনের ইতিহাস' : 'Transaction History'}
					</CardTitle>
				</CardHeader>
				<CardContent>
					{#if walletStore.transactions.length === 0}
						<div class="py-8 text-center">
							<Banknote class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600 mb-2" />
							<p class="text-sm text-slate-500 dark:text-slate-400">
								{isBn ? 'এখনো কোনো লেনদেন হয়নি' : 'No transactions yet'}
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
		{/if}
	</div>
</div>
