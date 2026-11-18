<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Trophy,
		Star,
		Gift,
		Target,
		ArrowUpRight,
		ArrowDownLeft,
		Loader2,
		Sparkles,
		Crown
	} from 'lucide-svelte';

	interface LoyaltyAccount {
		id: string;
		total_points: number;
		available_points: number;
		lifetime_points: number;
		tier?: { name: string; name_bn?: string; min_points: number; multiplier: number };
	}

	interface LoyaltyTx {
		id: string;
		type: string;
		points: number;
		balance_after: number;
		description?: string;
		created_at: string;
	}

	interface Challenge {
		id: string;
		title: string;
		title_bn?: string;
		description?: string;
		target_value: number;
		reward_points: number;
		current_value: number;
		is_completed: boolean;
		ends_at?: string;
	}

	let account = $state<LoyaltyAccount | null>(null);
	let transactions = $state<LoyaltyTx[]>([]);
	let challenges = $state<Challenge[]>([]);
	let loading = $state(true);
	let redeemAmount = $state('');
	let redeeming = $state(false);

	async function loadData() {
		loading = true;
		try {
			const [accRes, txRes, chRes] = await Promise.all([
				api.get<LoyaltyAccount>('/loyalty/account').catch(() => null),
				api.get<{ transactions: LoyaltyTx[]; total: number }>('/loyalty/transactions?limit=20').catch(() => null),
				api.get<Challenge[]>('/loyalty/challenges').catch(() => null)
			]);
			if (accRes?.success && accRes.data) account = accRes.data;
			if (txRes?.success && txRes.data) transactions = (txRes.data as any).transactions ?? txRes.data ?? [];
			if (chRes?.success && chRes.data) challenges = Array.isArray(chRes.data) ? chRes.data : [];
		} catch {
			toast.error('লয়ালটি ডাটা লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	async function redeemPoints() {
		const pts = parseInt(redeemAmount);
		if (isNaN(pts) || pts < 1) {
			toast.error('সঠিক পয়েন্ট সংখ্যা লিখুন');
			return;
		}
		redeeming = true;
		try {
			const res = await api.post('/loyalty/redeem', { points: pts });
			if (res.success) {
				toast.success(`${pts} পয়েন্ট রিডিম হয়েছে!`);
				redeemAmount = '';
				await loadData();
			} else {
				toast.error(res.error || 'রিডিম ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			redeeming = false;
		}
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString('bn-BD', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
	}

	onMount(() => {
		if (auth.isLoggedIn) loadData();
		else loading = false;
	});
</script>

<svelte:head>
	<title>লয়ালটি ও পয়েন্ট | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
				<Trophy class="w-5 h-5 text-amber-500" />
				লয়ালটি পয়েন্ট
			</h1>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-amber-500 animate-spin mx-auto" />
			</div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Trophy class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">পয়েন্ট দেখতে লগইন করুন</p>
				</CardContent>
			</Card>
		{:else}
			<!-- Points Card -->
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-amber-500 to-orange-600 text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center gap-2 mb-3">
						<Crown class="w-5 h-5" />
						<span class="text-sm font-medium opacity-90">
							{account?.tier?.name_bn || account?.tier?.name || 'ব্রোঞ্জ'}
						</span>
					</div>
					<div class="text-4xl font-black">{account?.available_points ?? 0}</div>
					<p class="text-xs opacity-75 mt-1">ব্যবহারযোগ্য পয়েন্ট</p>
					<div class="flex gap-4 mt-4 text-xs">
						<div>
							<p class="opacity-75">মোট অর্জিত</p>
							<p class="font-bold">{account?.lifetime_points ?? 0}</p>
						</div>
						<div>
							<p class="opacity-75">মোট পয়েন্ট</p>
							<p class="font-bold">{account?.total_points ?? 0}</p>
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Redeem -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Gift class="w-4 h-4 text-amber-500" />
						পয়েন্ট রিডিম করুন
					</CardTitle>
				</CardHeader>
				<CardContent>
					<div class="flex gap-2">
						<Input type="number" placeholder="পয়েন্ট সংখ্যা" bind:value={redeemAmount} class="rounded-xl" />
						<Button onclick={redeemPoints} disabled={redeeming} class="rounded-xl bg-amber-500 hover:bg-amber-600 shrink-0">
							{#if redeeming}<Loader2 class="w-4 h-4 animate-spin" />{:else}রিডিম{/if}
						</Button>
					</div>
				</CardContent>
			</Card>

			<!-- Challenges -->
			{#if challenges.length > 0}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold flex items-center gap-2">
							<Target class="w-4 h-4 text-indigo-500" />
							চ্যালেঞ্জ
						</CardTitle>
					</CardHeader>
					<CardContent class="space-y-3">
						{#each challenges as ch}
							<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50">
								<div class="flex items-center justify-between mb-1">
									<span class="text-sm font-semibold text-slate-800 dark:text-white">{ch.title_bn || ch.title}</span>
									{#if ch.is_completed}
										<Badge class="bg-emerald-100 text-emerald-700 text-xs">সম্পন্ন</Badge>
									{/if}
								</div>
								{#if ch.description}
									<p class="text-xs text-slate-500 mb-2">{ch.description}</p>
								{/if}
								<div class="w-full bg-slate-200 dark:bg-slate-700 rounded-full h-2">
									<div
										class="bg-amber-500 h-2 rounded-full transition-all"
										style="width: {Math.min(100, (ch.current_value / ch.target_value) * 100)}%"
									></div>
								</div>
								<div class="flex justify-between mt-1 text-xs text-slate-500">
									<span>{ch.current_value}/{ch.target_value}</span>
									<span class="flex items-center gap-1"><Sparkles class="w-3 h-3" />{ch.reward_points} পয়েন্ট</span>
								</div>
							</div>
						{/each}
					</CardContent>
				</Card>
			{/if}

			<!-- Transaction History -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Star class="w-4 h-4 text-amber-500" />
						পয়েন্ট ইতিহাস
					</CardTitle>
				</CardHeader>
				<CardContent>
					{#if transactions.length === 0}
						<p class="text-sm text-slate-500 text-center py-6">এখনো কোনো লেনদেন হয়নি</p>
					{:else}
						<div class="space-y-2">
							{#each transactions as tx}
								<div class="flex items-center gap-3 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/50">
									<div class="w-8 h-8 rounded-full flex items-center justify-center shrink-0
										{tx.points > 0 ? 'bg-emerald-100 text-emerald-600' : 'bg-red-100 text-red-600'}">
										{#if tx.points > 0}<ArrowDownLeft class="w-3.5 h-3.5" />{:else}<ArrowUpRight class="w-3.5 h-3.5" />{/if}
									</div>
									<div class="flex-1 min-w-0">
										<p class="text-sm font-medium text-slate-800 dark:text-white truncate">{tx.description || tx.type}</p>
										<p class="text-xs text-slate-400">{formatDate(tx.created_at)}</p>
									</div>
									<span class="text-sm font-bold {tx.points > 0 ? 'text-emerald-600' : 'text-red-600'}">
										{tx.points > 0 ? '+' : ''}{tx.points}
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
