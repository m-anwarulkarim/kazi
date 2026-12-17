<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Sparkles, Crown, Zap, Shield, Clock, Star, CheckCircle2, XCircle, ArrowRight, Bike, Gift, History } from 'lucide-svelte';

	interface PlanInfo {
		id: string;
		name: string;
		name_bn?: string;
		price_monthly_bdt?: number;
		price_yearly_bdt?: number;
		benefits?: string[] | Record<string, any> | null;
	}

	interface VIPSubscription {
		id: string;
		plan: string;
		status: string;
		price_paid: number;
		currency: string;
		starts_at: string;
		expires_at: string;
		auto_renew: boolean;
		free_deliveries: number;
		used_deliveries: number;
		cancelled_at: string | null;
		created_at: string;
	}

	let loading = $state(true);
	let plans = $state<PlanInfo[]>([]);
	let billingCycle = $state<'monthly' | 'yearly'>('monthly');
	let currentSub = $state<VIPSubscription | null>(null);
	let history = $state<VIPSubscription[]>([]);
	let subscribing = $state<string | null>(null);
	let cancelling = $state(false);

	const planMeta: Record<string, { label: string; icon: typeof Crown; accent: string; badgeClass: string; ring: string; popular: boolean }> = {
		MONTHLY: {
			label: 'Monthly',
			icon: Star,
			accent: 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
			badgeClass: 'bg-violet-100 text-violet-700 border-violet-200',
			ring: 'ring-violet-200',
			popular: false
		},
		QUARTERLY: {
			label: 'Quarterly',
			icon: Crown,
			accent: 'from-amber-500 to-orange-600',
			badgeClass: 'bg-amber-100 text-amber-700 border-amber-200',
			ring: 'ring-amber-200',
			popular: true
		},
		YEARLY: {
			label: 'Yearly',
			icon: Sparkles,
			accent: 'from-emerald-500 to-teal-600',
			badgeClass: 'bg-emerald-100 text-emerald-700 border-emerald-200',
			ring: 'ring-emerald-200',
			popular: false
		}
	};

	let isActive = $derived(currentSub !== null && currentSub.status === 'ACTIVE');

	let remainingDeliveries = $derived(
		currentSub ? currentSub.free_deliveries - currentSub.used_deliveries : 0
	);

	let daysLeft = $derived.by(() => {
		if (!currentSub) return 0;
		const diff = new Date(currentSub.expires_at).getTime() - Date.now();
		return Math.max(0, Math.ceil(diff / (1000 * 60 * 60 * 24)));
	});

	let plansError = $state('');

	async function loadData() {
		try {
			loading = true;
			const [plansRes, statusRes, historyRes] = await Promise.all([
				api.get<PlanInfo[]>('/payments/subscriptions/plans').catch(() => null),
				auth.isLoggedIn
					? api.get<VIPSubscription>('/payments/subscriptions/status').catch(() => null)
					: Promise.resolve(null),
				auth.isLoggedIn
					? api.get<VIPSubscription[]>('/payments/subscriptions/history').catch(() => null)
					: Promise.resolve(null)
			]);

			plans = plansRes?.success && Array.isArray(plansRes.data) ? plansRes.data : [];
			plansError = plansRes?.success
				? ''
				: t('could_not_load_subscription_plans_please_try_again');
			if (statusRes?.success && statusRes.data) currentSub = statusRes.data;
			if (historyRes?.success && historyRes.data) history = historyRes.data;
		} catch {
			plans = [];
			plansError = t('could_not_load_subscription_plans_please_try_again');
		} finally {
			loading = false;
		}
	}

	function planPriceBDT(p: PlanInfo): number {
		if (billingCycle === 'yearly' && (p.price_yearly_bdt ?? 0) > 0) {
			return Number(p.price_yearly_bdt || 0);
		}
		return Number(p.price_monthly_bdt ?? p.price_yearly_bdt ?? 0);
	}

	function titleCaseKey(key: string): string {
		return key
			.replace(/_/g, ' ')
			.replace(/\b\w/g, (c) => c.toUpperCase());
	}

	function planBenefitsList(p: PlanInfo): string[] {
		const fallbackPerks = [
			'Free doorstep delivery on eligible orders',
			'Priority customer support',
			'Exclusive member-only deals',
			'Early access to flash sales'
		];

		if (Array.isArray(p.benefits)) {
			const list = p.benefits
				.filter((b) => typeof b === 'string' && b.trim().length > 0)
				.map((b) => b.trim());
			return list.length > 0 ? list : fallbackPerks;
		}

		if (p.benefits && typeof p.benefits === 'object') {
			const entries = Object.entries(p.benefits);
			const formatted: string[] = [];

			for (const [rawKey, value] of entries) {
				if (value === false || value === null || value === undefined || value === '' || value === 0) {
					continue;
				}
				const key = rawKey.trim().toLowerCase();
				switch (key) {
					case 'free_deliveries': {
						const num = Number(value);
						if (String(value).toLowerCase() === 'unlimited' || (Number.isFinite(num) && num < 0)) {
							formatted.push('Unlimited free deliveries');
						} else if (Number.isFinite(num) && num > 0) {
							formatted.push(`Up to ${num} free deliveries per month`);
						}
						break;
					}
					case 'discount_pct': {
						const num = Number(value);
						if (Number.isFinite(num) && num > 0) {
							formatted.push(`Extra ${num}% off on eligible orders`);
						}
						break;
					}
					case 'priority_support':
						if (value === true) formatted.push('Priority 24/7 customer support');
						break;
					case 'cashback_pct': {
						const num = Number(value);
						if (Number.isFinite(num) && num > 0) {
							formatted.push(`${num}% cashback on every order`);
						}
						break;
					}
					case 'early_access':
						if (value === true) formatted.push('Early access to flash sales & deals');
						break;
					case 'zero_surge':
						if (value === true) formatted.push('Zero surge fees on peak hours');
						break;
					default:
						if (typeof value === 'boolean') {
							formatted.push(titleCaseKey(rawKey));
						} else {
							formatted.push(`${titleCaseKey(rawKey)}: ${value}`);
						}
						break;
				}
			}

			return formatted.length > 0 ? formatted : fallbackPerks;
		}

		return fallbackPerks;
	}

	async function subscribe(planId: string) {
		if (!auth.isLoggedIn) {
			toast.info(i18n.isBangla ? 'সাবস্ক্রাইব করতে আগে সাইন ইন করুন' : 'Please sign in to subscribe to KAZI Prime');
			goto('/login?redirect=/prime');
			return;
		}
		try {
			subscribing = planId;
			const res = await api.post<VIPSubscription>('/payments/subscriptions/subscribe', {
				plan_id: planId,
				billing_cycle: billingCycle
			});
			if (res.success && res.data) {
				currentSub = res.data;
				toast.success(t('p4_toast_2e1f4ffc'));
				await loadData();
			} else {
				toast.error(res.message || 'Subscription failed');
			}
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				toast.info(i18n.isBangla ? 'সাবস্ক্রাইব করতে আগে সাইন ইন করুন' : 'Please sign in to subscribe to KAZI Prime');
				goto('/login?redirect=/prime');
			} else {
				toast.error(err instanceof ApiError ? err.message : t('p4_toast_d910c26b'));
			}
		} finally {
			subscribing = null;
		}
	}

	async function cancelSubscription() {
		try {
			cancelling = true;
			const res = await api.post('/payments/subscriptions/cancel', {});
			if (res.success) {
				currentSub = null;
				toast.success(t('p4_toast_ad96e9e5'));
				await loadData();
			} else {
				toast.error(res.message || 'Could not cancel');
			}
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				goto('/login?redirect=/prime');
			} else {
				toast.error(err instanceof ApiError ? err.message : t('p4_toast_d910c26b'));
			}
		} finally {
			cancelling = false;
		}
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString(i18n.intlLocale, {
			year: 'numeric',
			month: 'long',
			day: 'numeric'
		});
	}

	function statusLabel(status: string): string {
		switch (status) {
			case 'ACTIVE': return 'Active';
			case 'CANCELLED': return 'Cancelled';
			case 'EXPIRED': return 'Expired';
			default: return status;
		}
	}

	function statusColor(status: string): string {
		switch (status) {
			case 'ACTIVE': return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED': return 'bg-rose-50 text-rose-700 border-rose-200';
			case 'EXPIRED': return 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700';
			default: return 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700';
		}
	}

	onMount(() => {
		loadData();
	});
</script>

<svelte:head>
	<title>KAZI Prime | Free delivery & exclusive offers</title>
</svelte:head>

<div class="min-h-screen pb-20 space-y-8 bg-slate-50 dark:bg-[#0a0a1a] text-slate-900 dark:text-white transition-colors duration-200 relative overflow-hidden">
	<!-- ============================================ -->
	<!-- HERO: KAZI PRIME BENEFITS SHOWCASE            -->
	<!-- ============================================ -->
	<div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-4">
		<section class="relative overflow-hidden rounded-3xl bg-white dark:bg-white/[0.04] backdrop-blur-2xl border border-slate-200/90 dark:border-white/[0.08] p-8 sm:p-12 shadow-sm dark:shadow-none transition-all">
			<!-- Subtle ambient gradients matching homepage -->
			<div class="absolute -right-20 -top-20 w-80 h-80 rounded-full bg-violet-400/10 dark:bg-violet-600/15 blur-3xl pointer-events-none"></div>
			<div class="absolute -left-10 -bottom-10 w-60 h-60 rounded-full bg-amber-400/10 dark:bg-amber-500/15 blur-3xl pointer-events-none"></div>
			<div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-96 h-96 rounded-full bg-cyan-400/5 dark:bg-cyan-500/10 blur-3xl pointer-events-none"></div>

			<!-- Subtle radial dots pattern matching homepage -->
			<div class="absolute inset-0 opacity-[0.04] dark:opacity-[0.06] pointer-events-none" style="background-image: radial-gradient(circle at 20% 50%, currentColor 1px, transparent 1px), radial-gradient(circle at 80% 20%, currentColor 1px, transparent 1px); background-size: 60px 60px;"></div>

			<div class="relative z-10 max-w-4xl mx-auto text-center space-y-6">
				<div class="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-amber-500/10 dark:bg-amber-500/15 border border-amber-500/25 text-amber-700 dark:text-amber-300 text-xs font-bold backdrop-blur-md">
					<Crown class="w-4 h-4 text-amber-500 dark:text-amber-400 fill-amber-400" />
					<span>KAZI Prime Membership</span>
				</div>

				<h1 class="text-3xl sm:text-4xl md:text-5xl font-black tracking-tight leading-tight text-slate-900 dark:text-white">
					Unlimited <span class="text-[#00EB79] dark:text-amber-400">free deliveries</span><br />
					and enjoy exclusive perks
				</h1>

				<p class="text-sm sm:text-base text-slate-600 dark:text-slate-300 max-w-2xl mx-auto leading-relaxed">
					Subscribe to KAZI Prime to save delivery fees on every food & Turbo Mart order, get priority support, and unlock member-only deals.
				</p>

				<!-- Benefit Highlights -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-4 max-w-3xl mx-auto">
					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0 border border-emerald-500/20">
							<Bike class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">free deliveries</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">On every food & mart order</p>
						</div>
					</div>

					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-violet-500/10 dark:bg-violet-500/20 text-violet-600 dark:text-violet-400 flex items-center justify-center shrink-0 border border-violet-500/20">
							<Shield class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">Priority Support</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">Fast issue resolution</p>
						</div>
					</div>

					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-amber-500/10 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0 border border-amber-500/20">
							<Gift class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">Exclusive Offers</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">Member-only deals</p>
						</div>
					</div>
				</div>
			</div>
		</section>
	</div>

	<div class="relative z-10 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10">
		<!-- ============================================ -->
		<!-- CURRENT SUBSCRIPTION STATUS                   -->
		<!-- ============================================ -->
		{#if isActive && currentSub}
			<section class="space-y-3">
				<h2 class="text-base font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<CheckCircle2 class="w-5 h-5 text-emerald-500" />
					<span>Your Current Subscription</span>
				</h2>

				<Card class="rounded-3xl border border-emerald-200/80 dark:border-emerald-800/40 shadow-xs dark:shadow-none bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl overflow-hidden">
					<CardContent class="p-6 sm:p-8">
						<div class="flex flex-col md:flex-row md:items-center justify-between gap-6">
							<div class="space-y-3">
								<div class="flex items-center gap-3">
									<div class="w-12 h-12 rounded-2xl bg-gradient-to-br {planMeta[currentSub.plan]?.accent || 'from-[#072B1F] via-[#0B3D2C] to-[#062218]'} flex items-center justify-center text-white shadow-sm">
										<Crown class="w-6 h-6" />
									</div>
									<div>
										<h3 class="font-black text-lg text-slate-900 dark:text-white">
											KAZI Prime — {planMeta[currentSub.plan]?.label || currentSub.plan}
										</h3>
										<Badge class="mt-1 {statusColor(currentSub.status)} text-[10px] font-bold border">
											{statusLabel(currentSub.status)}
										</Badge>
									</div>
								</div>

								<div class="grid grid-cols-2 sm:grid-cols-4 gap-4 pt-2">
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">Days Left</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">{daysLeft} days</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">Expires</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">{formatDate(currentSub.expires_at)}</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">Free Deliveries Left</p>
										<p class="text-sm font-black text-emerald-600">{remainingDeliveries} / {currentSub.free_deliveries}</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">Paid</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">{formatPrice(currentSub?.price_paid ?? 0)}</p>
									</div>
								</div>
							</div>

							<div class="shrink-0">
								<Button
									onclick={cancelSubscription}
									disabled={cancelling}
									variant="outline"
									class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 hover:text-rose-700 text-xs font-bold px-5"
								>
									{#if cancelling}
										<Clock class="w-3.5 h-3.5 mr-1.5 animate-spin" />
										Cancelling...
									{:else}
										<XCircle class="w-3.5 h-3.5 mr-1.5" />
										Cancel Subscription
									{/if}
								</Button>
							</div>
						</div>
					</CardContent>
				</Card>
			</section>
		{/if}

		<!-- ============================================ -->
		<!-- SUBSCRIPTION PLANS                            -->
		<!-- ============================================ -->
		<section class="space-y-4">
			<div class="text-center space-y-2">
				<h2 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center justify-center gap-2">
					<Sparkles class="w-5 h-5 text-[#00EB79]" />
					<span>Choose a Plan</span>
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">Pick the plan that best fits your needs</p>
				<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1 text-xs font-bold">
					<button
						type="button"
						onclick={() => (billingCycle = 'monthly')}
						class="px-3.5 py-1.5 rounded-lg transition-colors cursor-pointer {billingCycle === 'monthly'
							? 'bg-[#00EB79] text-[#04110D]'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						Monthly
					</button>
					<button
						type="button"
						onclick={() => (billingCycle = 'yearly')}
						class="px-3.5 py-1.5 rounded-lg transition-colors cursor-pointer {billingCycle === 'yearly'
							? 'bg-[#00EB79] text-[#04110D]'
							: 'text-slate-500 dark:text-slate-400'}"
					>
						Yearly (Save)
					</button>
				</div>
			</div>

			{#if loading}
				<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
					{#each [1, 2, 3] as _}
						<div class="h-72 rounded-3xl bg-slate-200 animate-pulse"></div>
					{/each}
				</div>
			{:else if plans.length === 0}
				<div class="rounded-3xl border border-rose-200 bg-rose-50 dark:bg-rose-950/30 dark:border-rose-900 p-8 text-center text-sm font-semibold text-rose-700 dark:text-rose-300">
					{plansError || (t('no_subscription_plans_are_available_right_now'))}
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
					{#each plans as plan, idx (plan.id)}
						{@const isPopular = idx === 1 || (plans.length === 1 && idx === 0)}
						{@const accent = isPopular ? 'from-amber-500 to-orange-600' : idx === 2 ? 'from-emerald-500 to-teal-600' : 'from-[#072B1F] via-[#0B3D2C] to-[#062218]'}
						{@const IconComp = isPopular ? Crown : idx === 2 ? Sparkles : Star}
						{@const displayPrice = planPriceBDT(plan)}
						{@const validityDays = billingCycle === 'yearly' ? 365 : 30}
						{@const benefits = planBenefitsList(plan)}
						{@const isCurrentPlan = isActive && currentSub?.plan?.toLowerCase() === (plan.name || '').toLowerCase()}
						<Card class="rounded-3xl border border-slate-200/90 dark:border-white/[0.08] bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl shadow-xs hover:shadow-lg dark:shadow-none transition-all overflow-hidden relative {isPopular ? 'ring-2 ring-[#00EB79]/40 dark:ring-violet-400/50' : ''} {isCurrentPlan ? 'opacity-60 pointer-events-none' : ''}">
							{#if isPopular}
								<div class="absolute top-0 left-0 right-0 bg-gradient-to-r {accent} text-white text-center py-1.5 text-[10px] font-black uppercase tracking-wider">
									Most Popular
								</div>
							{/if}

							<CardContent class="p-6 sm:p-8 {isPopular ? 'pt-10' : ''} flex flex-col h-full">
								<div class="flex-1 space-y-5">
									<div class="flex items-center gap-3">
										<div class="w-12 h-12 rounded-2xl bg-gradient-to-br {accent} flex items-center justify-center text-white shadow-sm">
											<IconComp class="w-6 h-6" />
										</div>
										<div>
											<h3 class="font-black text-lg text-slate-900 dark:text-white">{i18n.isBangla && plan.name_bn ? plan.name_bn : plan.name}</h3>
											<p class="text-[10px] text-slate-500 dark:text-slate-400">{validityDays} day validity</p>
										</div>
									</div>

									<div class="space-y-1">
										<div class="flex items-baseline gap-1">
											<span class="text-3xl font-black text-slate-900 dark:text-white">{formatPrice(displayPrice, 'BDT')}</span>
											<span class="text-xs text-slate-400 dark:text-slate-500 font-semibold">/ {billingCycle === 'yearly' ? 'Year' : 'Month'}</span>
										</div>
									</div>

									<!-- Features List -->
									<ul class="space-y-2.5">
										{#each benefits as feat}
											<li class="flex items-center gap-2.5 text-xs text-slate-700 dark:text-slate-300">
												<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0" />
												<span>{feat}</span>
											</li>
										{/each}
									</ul>
								</div>

								<div class="pt-5">
									{#if isCurrentPlan}
										<Button disabled class="w-full rounded-xl text-xs font-bold h-11">
											<CheckCircle2 class="w-4 h-4 mr-1.5" />
											Current Plan
										</Button>
									{:else}
										<Button
											onclick={() => subscribe(plan.id)}
											disabled={subscribing !== null}
											class="w-full rounded-xl bg-gradient-to-r {accent} hover:opacity-90 text-white text-xs font-bold h-11 shadow-sm transition-all cursor-pointer"
										>
											{#if subscribing === plan.id}
												<Clock class="w-4 h-4 mr-1.5 animate-spin" />
												Processing...
											{:else}
												<ArrowRight class="w-4 h-4 mr-1.5" />
												Subscribe
											{/if}
										</Button>
									{/if}
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		</section>

		<!-- ============================================ -->
		<!-- SUBSCRIPTION HISTORY                          -->
		<!-- ============================================ -->
		{#if history.length > 0}
			<section class="space-y-4">
				<h2 class="text-base font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<History class="w-5 h-5 text-[#00EB79]" />
					<span>Subscription History</span>
				</h2>

				<Card class="rounded-3xl border border-slate-200/90 dark:border-white/[0.08] bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl shadow-xs dark:shadow-none overflow-hidden">
					<div class="overflow-x-auto">
						<table class="w-full text-left">
							<thead>
								<tr class="border-b border-slate-100 dark:border-white/[0.06] bg-slate-50/80 dark:bg-white/[0.02]">
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Plan</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Status</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Price</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Start</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Expires</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Deliveries Used</th>
								</tr>
							</thead>
							<tbody>
								{#each history as sub}
									<tr class="border-b border-slate-100 dark:border-white/[0.04] hover:bg-slate-50/50 dark:hover:bg-white/[0.02] transition-colors">
										<td class="px-5 py-3.5">
											<div class="flex items-center gap-2">
												<Crown class="w-4 h-4 text-amber-500" />
												<span class="text-xs font-bold text-slate-900 dark:text-white">{planMeta[sub.plan]?.label || sub.plan}</span>
											</div>
										</td>
										<td class="px-5 py-3.5">
											<Badge class="{statusColor(sub.status)} text-[10px] font-bold border">
												{statusLabel(sub.status)}
											</Badge>
										</td>
										<td class="px-5 py-3.5 text-xs font-bold text-slate-900 dark:text-white">{formatPrice(sub?.price_paid ?? 0)}</td>
										<td class="px-5 py-3.5 text-xs text-slate-600 dark:text-slate-400">{formatDate(sub.starts_at)}</td>
										<td class="px-5 py-3.5 text-xs text-slate-600 dark:text-slate-400">{formatDate(sub.expires_at)}</td>
										<td class="px-5 py-3.5 text-xs font-bold text-slate-700 dark:text-slate-300">{sub.used_deliveries} / {sub.free_deliveries}</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</Card>
			</section>
		{/if}

		<!-- ============================================ -->
		<!-- FAQ / TRUST SECTION                           -->
		<!-- ============================================ -->
		<section class="rounded-3xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200/90 dark:border-white/[0.08] p-8 sm:p-10 space-y-6 shadow-xs dark:shadow-none">
			<h2 class="text-lg font-black text-slate-900 dark:text-white tracking-tight text-center flex items-center justify-center gap-2">
				<Shield class="w-5 h-5 text-[#00EB79]" />
				<span>Frequently Asked Questions</span>
			</h2>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4 max-w-3xl mx-auto">
				<div class="p-5 rounded-2xl bg-slate-50/90 dark:bg-white/[0.02] border border-slate-200/70 dark:border-white/[0.06] space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">When does Prime become active?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">Prime benefits activate as soon as you subscribe, and you can use free delivery immediately.</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">Will I get a refund if I cancel?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">If you cancel, a pro-rated refund for the remaining period is credited to your wallet.</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">Is free delivery available at every restaurant?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">Yes! Free delivery applies to orders from all platform restaurants, Turbo Mart and grocery stores.</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">How does auto-renewal work?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">Your plan renews automatically on expiry. You can cancel any time.</p>
				</div>
			</div>
		</section>
	</div>
</div>
