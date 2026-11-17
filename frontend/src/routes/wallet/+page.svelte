<script lang="ts">
	import { onMount } from 'svelte';
	import { walletStore } from '$lib/stores/wallet.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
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

	let customAmount = $state('');
	let selectedMethod = $state('bkash');
	let toppingUp = $state(false);

	const quickAmounts = [100, 200, 500, 1000, 2000, 5000];

	const methods = [
		{ id: 'bkash', label: 'bKash', color: 'bg-pink-500', icon: Smartphone },
		{ id: 'nagad', label: 'নগদ', color: 'bg-orange-500', icon: Smartphone },
		{ id: 'card', label: 'কার্ড', color: 'bg-blue-500', icon: CreditCard }
	];

	async function handleTopUp(amount: number) {
		if (amount < 10) {
			toast.error('সর্বনিম্ন ৳১০ টপ-আপ করতে হবে');
			return;
		}
		toppingUp = true;
		const result = await walletStore.topUp(amount, selectedMethod);
		if (result.success) {
			toast.success(`৳${amount} সফলভাবে টপ-আপ হয়েছে!`);
			customAmount = '';
			await walletStore.fetchTransactions();
		} else {
			toast.error(result.error || 'টপ-আপ ব্যর্থ হয়েছে');
		}
		toppingUp = false;
	}

	function handleCustomTopUp() {
		const amount = parseFloat(customAmount);
		if (isNaN(amount) || amount < 10) {
			toast.error('সঠিক পরিমাণ লিখুন (সর্বনিম্ন ৳১০)');
			return;
		}
		handleTopUp(amount);
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString('bn-BD', {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function txTypeLabel(type: string): string {
		const map: Record<string, string> = {
			credit: 'জমা',
			debit: 'খরচ',
			topup: 'টপ-আপ',
			refund: 'রিফান্ড',
			payment: 'পেমেন্ট',
			cashback: 'ক্যাশব্যাক'
		};
		return map[type?.toLowerCase()] || type || 'লেনদেন';
	}

	onMount(async () => {
		if (auth.isLoggedIn) {
			await Promise.all([walletStore.fetch(), walletStore.fetchTransactions()]);
		}
	});
</script>

<svelte:head>
	<title>আমার ওয়ালেট | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<!-- Header -->
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">আমার ওয়ালেট</h1>
		</div>

		{#if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Wallet class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500 dark:text-slate-400">ওয়ালেট দেখতে লগইন করুন</p>
					<a href="/profile">
						<Button class="mt-4 rounded-xl">লগইন</Button>
					</a>
				</CardContent>
			</Card>
		{:else}
			<!-- Balance Card -->
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-emerald-500 to-teal-600 text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center justify-between mb-4">
						<div class="flex items-center gap-2">
							<Wallet class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">কাজী ওয়ালেট</span>
						</div>
						<button onclick={() => walletStore.fetch()} class="p-1.5 rounded-lg bg-white/20 hover:bg-white/30 transition">
							<RefreshCw class="w-4 h-4" />
						</button>
					</div>
					<div class="text-3xl font-black tracking-tight">
						{walletStore.balanceFormatted}
					</div>
					<p class="text-xs opacity-75 mt-1">বর্তমান ব্যালেন্স</p>
				</CardContent>
			</Card>

			<!-- Quick Top-up -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<Plus class="w-4 h-4" />
						দ্রুত টপ-আপ
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-4">
					<!-- Quick amounts -->
					<div class="grid grid-cols-3 gap-2">
						{#each quickAmounts as amount}
							<button
								onclick={() => handleTopUp(amount)}
								disabled={toppingUp}
								class="py-3 px-2 rounded-xl border-2 border-slate-200 dark:border-slate-700 hover:border-emerald-400 dark:hover:border-emerald-500 hover:bg-emerald-50 dark:hover:bg-emerald-950/30 transition font-bold text-slate-700 dark:text-slate-200 text-sm"
							>
								৳{amount.toLocaleString('bn-BD')}
							</button>
						{/each}
					</div>

					<!-- Custom amount -->
					<div class="flex gap-2">
						<Input
							type="number"
							placeholder="অন্য পরিমাণ লিখুন..."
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
								টপ-আপ
							{/if}
						</Button>
					</div>

					<!-- Payment method -->
					<div class="space-y-2">
						<p class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">পেমেন্ট মাধ্যম</p>
						<div class="flex gap-2">
							{#each methods as method}
								<button
									onclick={() => selectedMethod = method.id}
									class="flex-1 flex items-center justify-center gap-2 py-2.5 rounded-xl border-2 transition text-sm font-medium
										{selectedMethod === method.id
											? 'border-emerald-500 bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400'
											: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:border-slate-300'}"
								>
									<svelte:component this={method.icon} class="w-4 h-4" />
									{method.label}
								</button>
							{/each}
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Transaction History -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<History class="w-4 h-4" />
						লেনদেনের ইতিহাস
					</CardTitle>
				</CardHeader>
				<CardContent>
					{#if walletStore.transactions.length === 0}
						<div class="py-8 text-center">
							<Banknote class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600 mb-2" />
							<p class="text-sm text-slate-500 dark:text-slate-400">এখনো কোনো লেনদেন হয়নি</p>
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
										{tx.type === 'credit' || tx.type === 'topup' || tx.type === 'refund' || tx.type === 'cashback' ? '+' : '-'}৳{((tx.amount ?? 0) / 100).toFixed(0)}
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
