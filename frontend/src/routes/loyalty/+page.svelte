<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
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
		Crown,
		Users,
		CheckCircle2
	} from 'lucide-svelte';

	interface LoyaltyTier {
		id: string;
		name: string;
		name_bn?: string | null;
		min_points: number;
		multiplier: number;
		benefits?: string[];
	}

	interface Challenge {
		id: string;
		title: string;
		title_bn?: string | null;
		description?: string | null;
		type: string;
		target_action: string;
		target_value: number;
		reward_points: number;
		current_value: number;
		is_completed: boolean;
		reward_claimed: boolean;
		ends_at?: string | null;
	}

	interface FamilyPoolMember {
		user_id: string;
		full_name: string;
		available_points: number;
		family_pooled: boolean;
	}

	interface OverviewData {
		account_id: string;
		available_points: number;
		lifetime_points: number;
		tier_name: string;
		tier_multiplier: number;
		next_tier_name: string;
		next_tier_min_points: number;
		tier_progress_percent: number;
		family_pooled: boolean;
		has_family: boolean;
		family_name: string;
		family_pool_total_points: number;
		family_pool_members: FamilyPoolMember[];
		tiers: LoyaltyTier[];
		challenges: Challenge[];
	}

	interface LoyaltyTx {
		id: string;
		type: string;
		points: number;
		balance_after: number;
		description?: string;
		created_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let overview = $state<OverviewData | null>(null);
	let transactions = $state<LoyaltyTx[]>([]);
	let redeemAmount = $state('');
	let redeeming = $state(false);
	let claimingId = $state<string | null>(null);
	let progressId = $state<string | null>(null);
	let togglingPool = $state(false);

	async function loadData() {
		loading = true;
		try {
			const [ovRes, txRes] = await Promise.all([
				api.get<OverviewData>('/loyalty/overview').catch(() => null),
				api.get<{ transactions: LoyaltyTx[]; total: number }>('/loyalty/transactions?limit=25').catch(() => null)
			]);
			if (ovRes?.success && ovRes.data) overview = ovRes.data;
			if (txRes?.success && txRes.data) {
				transactions = (txRes.data as any).transactions ?? txRes.data ?? [];
			}
		} catch {
			toast.error(isBn ? 'লয়ালটি ডাটা লোড করতে সমস্যা হয়েছে' : 'Failed to load loyalty data');
		} finally {
			loading = false;
		}
	}

	async function redeemPoints(e?: SubmitEvent) {
		e?.preventDefault();
		const pts = parseInt(redeemAmount);
		if (isNaN(pts) || pts < 1) {
			toast.error(isBn ? 'সঠিক পয়েন্ট সংখ্যা লিখুন' : 'Enter a valid number of points');
			return;
		}
		redeeming = true;
		try {
			const res = await api.post('/loyalty/redeem', { points: pts });
			if (res.success) {
				toast.success(isBn ? `${pts} পয়েন্ট রিডিম হয়েছে!` : `${pts} points redeemed!`);
				redeemAmount = '';
				await loadData();
			} else {
				toast.error(res.error || (isBn ? 'রিডিম ব্যর্থ' : 'Redeem failed'));
			}
		} finally {
			redeeming = false;
		}
	}

	async function toggleFamilyPool(next: boolean) {
		togglingPool = true;
		try {
			const res = await api.put('/loyalty/family-pool', { enabled: next });
			if (res.success) {
				toast.success(
					next
						? isBn ? 'ফ্যামিলি পয়েন্ট পুলিং চালু হয়েছে!' : 'Family point pooling enabled!'
						: isBn ? 'ফ্যামিলি পয়েন্ট পুলিং বন্ধ করা হয়েছে' : 'Family point pooling disabled'
				);
				await loadData();
			}
		} finally {
			togglingPool = false;
		}
	}

	async function advanceCheckIn(chId: string) {
		progressId = chId;
		try {
			const res = await api.post(`/loyalty/challenges/${chId}/progress`, {});
			if (res.success) {
				toast.success(isBn ? 'মিশন প্রগ্রেস আপডেট হয়েছে!' : 'Mission check-in recorded!');
				await loadData();
			} else {
				toast.error(res.error || 'Could not update progress');
			}
		} finally {
			progressId = null;
		}
	}

	async function claimChallenge(chId: string) {
		claimingId = chId;
		try {
			const res = await api.post<{ reward_points: number }>(`/loyalty/challenges/${chId}/claim`, {});
			if (res.success) {
				toast.success(res.message || (isBn ? 'রিওয়ার্ড পয়েন্ট যুক্ত হয়েছে!' : 'Reward points claimed!'));
				await loadData();
			} else {
				toast.error(res.error || (isBn ? 'ক্লেইম ব্যর্থ' : 'Claim failed'));
			}
		} finally {
			claimingId = null;
		}
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString(i18n.intlLocale || 'en-US', {
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	onMount(() => {
		if (auth.isLoggedIn) loadData();
		else loading = false;
	});
</script>

<svelte:head>
	<title>{isBn ? 'লয়ালটি ক্লাব ও রিওয়ার্ডস — KAZI' : 'Loyalty Club & Missions — KAZI'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-slate-950 py-6 sm:py-8 px-4 sm:px-6 lg:px-8">
	<div class="max-w-5xl mx-auto space-y-6">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Trophy class="w-6 h-6 text-amber-500" />
						{isBn ? 'KAZI লয়ালটি ক্লাব ও মিশন' : 'KAZI Loyalty Club & Missions'}
					</h1>
					<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400">
						{isBn
							? 'টায়ার প্রগ্রেস, ফ্যামিলি পয়েন্ট পুলিং এবং ডেইলি/উইকলি অর্ডার মিশন থেকে বোনাস জিতুন'
							: 'Climb loyalty tiers, pool points with your family, and claim mission rewards'}
					</p>
				</div>
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-amber-500 animate-spin mx-auto" />
			</div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
				<CardContent class="py-12 text-center space-y-3">
					<Trophy class="w-12 h-12 mx-auto text-slate-300" />
					<p class="text-sm font-semibold text-slate-600 dark:text-slate-300">
						{isBn ? 'আপনার পয়েন্ট ও টায়ার প্রগ্রেস দেখতে লগইন করুন' : 'Sign in to view your loyalty points and tier status'}
					</p>
					<a href="/auth/login?redirect=/loyalty">
						<Button class="rounded-xl bg-[#00EB79] text-[#04110D] font-bold text-xs px-6">
							{isBn ? 'লগইন করুন' : 'Sign In'}
						</Button>
					</a>
				</CardContent>
			</Card>
		{:else if overview}
			<!-- Hero + Tier Progress + Redeem -->
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<Card class="lg:col-span-7 rounded-3xl border-0 shadow-lg bg-gradient-to-br from-amber-500 via-orange-500 to-rose-500 text-white overflow-hidden relative">
					<div class="absolute top-0 right-0 w-40 h-40 bg-white/10 rounded-full -translate-y-12 translate-x-10"></div>
					<CardContent class="p-6 space-y-5 relative z-10">
						<div class="flex items-center justify-between flex-wrap gap-2">
							<div class="flex items-center gap-2">
								<Crown class="w-5 h-5" />
								<span class="text-sm sm:text-base font-extrabold tracking-wide">{overview.tier_name} Tier</span>
							</div>
							<Badge class="bg-white/20 text-white border-0 font-extrabold text-xs backdrop-blur-xs">
								{overview.tier_multiplier}x {isBn ? 'পয়েন্ট মাল্টিপ্লায়ার' : 'Multiplier'}
							</Badge>
						</div>

						<div class="flex flex-wrap items-end justify-between gap-4">
							<div>
								<div class="text-4xl sm:text-5xl font-black tracking-tight">{overview.available_points.toLocaleString()}</div>
								<p class="text-xs opacity-90 mt-1">
									{isBn ? 'ব্যবহারযোগ্য পয়েন্ট' : 'Available Redeemable Points'}
								</p>
							</div>
							<div class="text-right">
								<p class="text-xs opacity-80">{isBn ? 'মোট লাইফটাইম পয়েন্ট' : 'Lifetime Earned'}</p>
								<p class="text-lg font-extrabold">{overview.lifetime_points.toLocaleString()} pts</p>
							</div>
						</div>

						<!-- Tier Progress Bar -->
						<div class="space-y-1.5 bg-black/15 rounded-2xl p-3.5">
							<div class="flex justify-between text-xs font-semibold">
								<span>
									{#if overview.next_tier_name}
										{isBn
											? `পরবর্তী টায়ার: ${overview.next_tier_name} (${overview.next_tier_min_points.toLocaleString()} pts)`
											: `Next Tier: ${overview.next_tier_name} (${overview.next_tier_min_points.toLocaleString()} pts)`}
									{:else}
										{isBn ? 'সর্বোচ্চ টায়ার অর্জিত!' : 'Top Tier Unlocked!'}
									{/if}
								</span>
								<span>{overview.tier_progress_percent}%</span>
							</div>
							<div class="h-2.5 w-full rounded-full bg-white/25 overflow-hidden">
								<div class="h-full bg-white rounded-full transition-all duration-500" style="width: {overview.tier_progress_percent}%"></div>
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Redeem + Family Point Pool -->
				<div class="lg:col-span-5 space-y-5">
					<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
						<CardHeader class="pb-3">
							<CardTitle class="text-sm font-extrabold flex items-center gap-2">
								<Gift class="w-4 h-4 text-amber-500" />
								{isBn ? 'পয়েন্ট রিডিম করুন' : 'Redeem Points'}
							</CardTitle>
						</CardHeader>
						<CardContent>
							<form onsubmit={redeemPoints} class="flex gap-2">
								<Input type="number" min="1" placeholder={isBn ? 'পয়েন্ট সংখ্যা' : 'Enter points'} bind:value={redeemAmount} class="rounded-xl h-10" />
								<Button type="submit" disabled={redeeming} class="rounded-xl h-10 px-5 bg-amber-500 hover:bg-amber-600 text-white font-bold text-xs shrink-0 cursor-pointer">
									{#if redeeming}<Loader2 class="w-4 h-4 animate-spin" />{:else}{isBn ? 'রিডিম' : 'Redeem'}{/if}
								</Button>
							</form>
						</CardContent>
					</Card>

					<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
						<CardContent class="p-5 space-y-3">
							<div class="flex items-center justify-between gap-3">
								<div class="flex items-center gap-2">
									<Users class="w-4 h-4 text-indigo-500" />
									<div>
										<p class="text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white">
											{isBn ? 'ফ্যামিলি পয়েন্ট পুলিং' : 'Family Point Pooling'}
										</p>
										<p class="text-[11px] text-slate-500">
											{overview.has_family
												? `${overview.family_name}: ${overview.family_pool_total_points.toLocaleString()} pts`
												: isBn ? 'ফ্যামিলি মেম্বারদের সাথে পয়েন্ট শেয়ার করুন' : 'Combine points with household members'}
										</p>
									</div>
								</div>
								<Switch checked={overview.family_pooled} disabled={togglingPool} onCheckedChange={toggleFamilyPool} />
							</div>

							{#if overview.has_family && overview.family_pool_members?.length > 0}
								<div class="space-y-1.5 pt-2 border-t border-slate-100 dark:border-slate-800">
									{#each overview.family_pool_members as m}
										<div class="flex items-center justify-between text-xs">
											<span class="text-slate-700 dark:text-slate-300 font-medium">{m.full_name}</span>
											<span class="font-bold text-indigo-600 dark:text-indigo-400">{m.available_points} pts</span>
										</div>
									{/each}
								</div>
							{:else if !overview.has_family}
								<a href="/account?tab=family" class="inline-block text-xs font-bold text-indigo-600 hover:underline">
									{isBn ? 'ফ্যামিলি অ্যাকাউন্ট তৈরি করুন →' : 'Set up Family Account →'}
								</a>
							{/if}
						</CardContent>
					</Card>
				</div>
			</div>

			<!-- Tier Ladder Strip -->
			{#if overview.tiers && overview.tiers.length > 0}
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
					{#each overview.tiers as tier (tier.id)}
						{@const active = tier.name === overview.tier_name}
						<div class="rounded-2xl border p-4 transition-all {active ? 'border-amber-400 bg-amber-50/70 dark:bg-amber-950/20 shadow-sm' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'}">
							<div class="flex items-center justify-between gap-2">
								<span class="font-extrabold text-sm text-slate-900 dark:text-white">{tier.name_bn || tier.name}</span>
								<Badge variant={active ? 'default' : 'outline'} class="text-[10px] {active ? 'bg-amber-500 text-white' : ''}">
									{tier.multiplier}x
								</Badge>
							</div>
							<p class="text-[11px] text-slate-500 mt-1">{tier.min_points.toLocaleString()}+ pts</p>
						</div>
					{/each}
				</div>
			{/if}

			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<!-- Challenges -->
				<Card class="lg:col-span-7 rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
					<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
						<CardTitle class="text-base font-extrabold flex items-center gap-2">
							<Target class="w-4 h-4 text-indigo-500" />
							{isBn ? 'অর্ডার মিশন ও চ্যালেঞ্জ' : 'Active Missions & Challenges'}
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-3">
						{#if !overview.challenges || overview.challenges.length === 0}
							<div class="text-center py-8 text-xs text-slate-500">
								{isBn ? 'এই মুহূর্তে কোনো সক্রিয় চ্যালেঞ্জ নেই' : 'No active missions right now'}
							</div>
						{:else}
							{#each overview.challenges as ch (ch.id)}
								{@const pct = Math.min(100, Math.round((ch.current_value / Math.max(1, ch.target_value)) * 100))}
								<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-2.5 bg-slate-50/60 dark:bg-slate-900/50">
									<div class="flex flex-wrap items-start justify-between gap-2">
										<div>
											<div class="flex items-center gap-2">
												<span class="text-sm font-extrabold text-slate-900 dark:text-white">{ch.title_bn || ch.title}</span>
												<Badge variant="outline" class="text-[10px] uppercase">{ch.type}</Badge>
											</div>
											{#if ch.description}
												<p class="text-xs text-slate-500 mt-0.5">{ch.description}</p>
											{/if}
										</div>
										<Badge class="bg-amber-100 text-amber-800 text-[11px] font-bold gap-1 shrink-0">
											<Sparkles class="w-3 h-3" /> +{ch.reward_points} pts
										</Badge>
									</div>

									<div class="space-y-1">
										<div class="h-2 w-full rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
											<div class="h-full bg-[#00EB79] rounded-full transition-all" style="width: {pct}%"></div>
										</div>
										<div class="flex items-center justify-between text-[11px] text-slate-500">
											<span>{ch.current_value} / {ch.target_value}</span>
											<div class="flex items-center gap-2">
												{#if ch.reward_claimed}
													<span class="text-emerald-600 font-bold flex items-center gap-1">
														<CheckCircle2 class="w-3.5 h-3.5" /> {isBn ? 'ক্লেইমড' : 'Claimed'}
													</span>
												{:else if ch.is_completed || ch.current_value >= ch.target_value}
													<Button
														size="sm"
														disabled={claimingId === ch.id}
														onclick={() => claimChallenge(ch.id)}
														class="h-7 px-3 rounded-lg bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-extrabold text-[11px] cursor-pointer"
													>
														{claimingId === ch.id ? '...' : (isBn ? 'রিওয়ার্ড নিন' : 'Claim Reward')}
													</Button>
												{:else if ch.target_action === 'daily_checkin'}
													<Button
														size="sm"
														variant="outline"
														disabled={progressId === ch.id}
														onclick={() => advanceCheckIn(ch.id)}
														class="h-7 px-3 rounded-lg text-[11px] font-bold cursor-pointer"
													>
														{progressId === ch.id ? '...' : (isBn ? 'চেক-ইন করুন (+1)' : 'Check In (+1)')}
													</Button>
												{/if}
											</div>
										</div>
									</div>
								</div>
							{/each}
						{/if}
					</CardContent>
				</Card>

				<!-- Transaction History -->
				<Card class="lg:col-span-5 rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm">
					<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
						<CardTitle class="text-base font-extrabold flex items-center gap-2">
							<Star class="w-4 h-4 text-amber-500" />
							{isBn ? 'পয়েন্ট ইতিহাস' : 'Points History'}
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5">
						{#if transactions.length === 0}
							<p class="text-xs text-slate-500 text-center py-8">
								{isBn ? 'এখনো কোনো পয়েন্ট লেনদেন হয়নি' : 'No points activity yet'}
							</p>
						{:else}
							<div class="space-y-2.5 max-h-[380px] overflow-y-auto pr-1">
								{#each transactions as tx (tx.id)}
									<div class="flex items-center gap-3 p-3 rounded-2xl bg-slate-50 dark:bg-slate-900/60 border border-slate-100 dark:border-slate-800">
										<div class="w-8 h-8 rounded-full flex items-center justify-center shrink-0 {tx.points > 0 ? 'bg-emerald-100 text-emerald-600' : 'bg-rose-100 text-rose-600'}">
											{#if tx.points > 0}<ArrowDownLeft class="w-3.5 h-3.5" />{:else}<ArrowUpRight class="w-3.5 h-3.5" />{/if}
										</div>
										<div class="flex-1 min-w-0">
											<p class="text-xs font-bold text-slate-800 dark:text-white truncate">{tx.description || tx.type}</p>
											<p class="text-[10px] text-slate-400">{formatDate(tx.created_at)}</p>
										</div>
										<span class="text-xs font-extrabold {tx.points > 0 ? 'text-emerald-600' : 'text-rose-600'}">
											{tx.points > 0 ? '+' : ''}{tx.points}
										</span>
									</div>
								{/each}
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>
		{/if}
	</div>
</div>
