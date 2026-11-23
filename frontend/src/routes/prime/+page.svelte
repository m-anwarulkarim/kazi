<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Sparkles, Crown, Zap, Shield, Clock, Star, CheckCircle2, XCircle, ArrowRight, Bike, Gift, History } from 'lucide-svelte';

	interface VIPPlanInfo {
		plan: string;
		price_bdt: number;
		duration_days: number;
		free_deliveries: number;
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
	let plans = $state<VIPPlanInfo[]>([]);
	let currentSub = $state<VIPSubscription | null>(null);
	let history = $state<VIPSubscription[]>([]);
	let subscribing = $state<string | null>(null);
	let cancelling = $state(false);

	const planMeta: Record<string, { label: string; icon: typeof Crown; accent: string; badgeClass: string; ring: string; popular: boolean }> = {
		MONTHLY: {
			label: 'মাসিক',
			icon: Star,
			accent: 'from-[#072B1F] via-[#0B3D2C] to-[#062218]',
			badgeClass: 'bg-violet-100 text-violet-700 border-violet-200',
			ring: 'ring-violet-200',
			popular: false
		},
		QUARTERLY: {
			label: 'ত্রৈমাসিক',
			icon: Crown,
			accent: 'from-amber-500 to-orange-600',
			badgeClass: 'bg-amber-100 text-amber-700 border-amber-200',
			ring: 'ring-amber-200',
			popular: true
		},
		YEARLY: {
			label: 'বার্ষিক',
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
				api.get<VIPPlanInfo[]>('/payments/subscriptions/plans').catch(() => null),
				api.get<VIPSubscription>('/payments/subscriptions/status').catch(() => null),
				api.get<VIPSubscription[]>('/payments/subscriptions/history').catch(() => null)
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

	async function subscribe(plan: string) {
		try {
			subscribing = plan;
			const res = await api.post<VIPSubscription>('/payments/subscriptions/subscribe', { plan });
			if (res.success && res.data) {
				currentSub = res.data;
				toast.success('কাজী প্রাইম সাবস্ক্রিপশন সফলভাবে সক্রিয় হয়েছে! 🎉');
				await loadData();
			} else {
				toast.error(res.message || 'সাবস্ক্রিপশন ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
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
				toast.success('সাবস্ক্রিপশন সফলভাবে বাতিল হয়েছে');
				await loadData();
			} else {
				toast.error(res.message || 'বাতিল করা সম্ভব হয়নি');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			cancelling = false;
		}
	}

	function formatDate(dateStr: string): string {
		return new Date(dateStr).toLocaleDateString('bn-BD', {
			year: 'numeric',
			month: 'long',
			day: 'numeric'
		});
	}

	function statusLabel(status: string): string {
		switch (status) {
			case 'ACTIVE': return 'সক্রিয়';
			case 'CANCELLED': return 'বাতিল';
			case 'EXPIRED': return 'মেয়াদোত্তীর্ণ';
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
	<title>কাজী প্রাইম | ফ্রি ডেলিভারি ও এক্সক্লুসিভ অফার</title>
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
					<span>কাজী প্রাইম মেম্বারশিপ</span>
				</div>

				<h1 class="text-3xl sm:text-4xl md:text-5xl font-black tracking-tight leading-tight text-slate-900 dark:text-white">
					আনলিমিটেড <span class="text-[#00EB79] dark:text-amber-400">ফ্রি ডেলিভারি</span> ও<br />
					এক্সক্লুসিভ সুবিধা উপভোগ করুন
				</h1>

				<p class="text-sm sm:text-base text-slate-600 dark:text-slate-300 max-w-2xl mx-auto leading-relaxed">
					কাজী প্রাইম সাবস্ক্রাইব করে প্রতিটি ফুড ও টার্বো মার্ট অর্ডারে ডেলিভারি ফি বাঁচান, প্রায়োরিটি সাপোর্ট পান, এবং মেম্বার-অনলি ডিলসে এক্সক্লুসিভ অ্যাক্সেস নিন।
				</p>

				<!-- Benefit Highlights -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-4 max-w-3xl mx-auto">
					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-emerald-500/10 dark:bg-emerald-500/20 text-emerald-600 dark:text-emerald-400 flex items-center justify-center shrink-0 border border-emerald-500/20">
							<Bike class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">ফ্রি ডেলিভারি</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">সব ফুড ও মার্ট অর্ডারে</p>
						</div>
					</div>

					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-violet-500/10 dark:bg-violet-500/20 text-violet-600 dark:text-violet-400 flex items-center justify-center shrink-0 border border-violet-500/20">
							<Shield class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">প্রায়োরিটি সাপোর্ট</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">দ্রুত সমস্যা সমাধান</p>
						</div>
					</div>

					<div class="flex items-center gap-3 px-4 py-3 rounded-2xl bg-slate-100/80 dark:bg-white/[0.04] border border-slate-200/80 dark:border-white/[0.08] backdrop-blur-md transition-all shadow-2xs hover:border-violet-400/30 text-left">
						<div class="w-10 h-10 rounded-xl bg-amber-500/10 dark:bg-amber-500/20 text-amber-600 dark:text-amber-400 flex items-center justify-center shrink-0 border border-amber-500/20">
							<Gift class="w-5 h-5" />
						</div>
						<div>
							<h3 class="text-xs font-black text-slate-900 dark:text-white">এক্সক্লুসিভ অফার</h3>
							<p class="text-[10px] text-slate-500 dark:text-slate-400 font-semibold">মেম্বার-অনলি ডিলস</p>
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
					<span>আপনার বর্তমান সাবস্ক্রিপশন</span>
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
											কাজী প্রাইম — {planMeta[currentSub.plan]?.label || currentSub.plan}
										</h3>
										<Badge class="mt-1 {statusColor(currentSub.status)} text-[10px] font-bold border">
											{statusLabel(currentSub.status)}
										</Badge>
									</div>
								</div>

								<div class="grid grid-cols-2 sm:grid-cols-4 gap-4 pt-2">
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">মেয়াদ বাকি</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">{daysLeft} দিন</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">মেয়াদ শেষ</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">{formatDate(currentSub.expires_at)}</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">ফ্রি ডেলিভারি বাকি</p>
										<p class="text-sm font-black text-emerald-600">{remainingDeliveries} / {currentSub.free_deliveries}</p>
									</div>
									<div class="space-y-0.5">
										<p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider">পরিশোধিত</p>
										<p class="text-sm font-black text-slate-900 dark:text-white">৳{currentSub.price_paid}</p>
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
										বাতিল হচ্ছে...
									{:else}
										<XCircle class="w-3.5 h-3.5 mr-1.5" />
										সাবস্ক্রিপশন বাতিল করুন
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
					<span>প্ল্যান বেছে নিন</span>
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">আপনার প্রয়োজন অনুযায়ী সবচেয়ে উপযুক্ত প্ল্যান সিলেক্ট করুন</p>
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
					{#each plans as plan}
						{@const meta = planMeta[plan.plan] || planMeta.MONTHLY}
						{@const IconComp = meta.icon}
						{@const isCurrentPlan = isActive && currentSub?.plan === plan.plan}
						<Card class="rounded-3xl border border-slate-200/90 dark:border-white/[0.08] bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl shadow-xs hover:shadow-lg dark:shadow-none transition-all overflow-hidden relative {meta.popular ? 'ring-2 ring-[#00EB79]/40 dark:ring-violet-400/50' : ''} {isCurrentPlan ? 'opacity-60 pointer-events-none' : ''}">
							{#if meta.popular}
								<div class="absolute top-0 left-0 right-0 bg-gradient-to-r {meta.accent} text-white text-center py-1.5 text-[10px] font-black uppercase tracking-wider">
									সবচেয়ে জনপ্রিয়
								</div>
							{/if}

							<CardContent class="p-6 sm:p-8 {meta.popular ? 'pt-10' : ''} flex flex-col h-full">
								<div class="flex-1 space-y-5">
									<div class="flex items-center gap-3">
										<div class="w-12 h-12 rounded-2xl bg-gradient-to-br {meta.accent} flex items-center justify-center text-white shadow-sm">
											<IconComp class="w-6 h-6" />
										</div>
										<div>
											<h3 class="font-black text-lg text-slate-900 dark:text-white">{meta.label}</h3>
											<p class="text-[10px] text-slate-500 dark:text-slate-400">{plan.duration_days} দিন মেয়াদ</p>
										</div>
									</div>

									<div class="space-y-1">
										<div class="flex items-baseline gap-1">
											<span class="text-3xl font-black text-slate-900 dark:text-white">৳{plan.price_bdt}</span>
											<span class="text-xs text-slate-400 dark:text-slate-500 font-semibold">/ {meta.label}</span>
										</div>
										{#if plan.plan === 'QUARTERLY'}
											<p class="text-[10px] text-emerald-600 font-bold">মাসিক থেকে ১৭% সাশ্রয়!</p>
										{:else if plan.plan === 'YEARLY'}
											<p class="text-[10px] text-emerald-600 font-bold">মাসিক থেকে ৩৭% সাশ্রয়!</p>
										{/if}
									</div>

									<!-- Features List -->
									<ul class="space-y-2.5">
										<li class="flex items-center gap-2.5 text-xs text-slate-700 dark:text-slate-300">
											<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0" />
											<span><strong class="font-bold">{plan.free_deliveries}</strong> ফ্রি ডেলিভারি</span>
										</li>
										<li class="flex items-center gap-2.5 text-xs text-slate-700 dark:text-slate-300">
											<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0" />
											<span>প্রায়োরিটি কাস্টমার সাপোর্ট</span>
										</li>
										<li class="flex items-center gap-2.5 text-xs text-slate-700 dark:text-slate-300">
											<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0" />
											<span>এক্সক্লুসিভ মেম্বার-অনলি ডিলস</span>
										</li>
										<li class="flex items-center gap-2.5 text-xs text-slate-700 dark:text-slate-300">
											<CheckCircle2 class="w-4 h-4 text-emerald-500 shrink-0" />
											<span>ফ্ল্যাশ সেলে আর্লি অ্যাক্সেস</span>
										</li>
									</ul>
								</div>

								<div class="pt-5">
									{#if isCurrentPlan}
										<Button disabled class="w-full rounded-xl text-xs font-bold h-11">
											<CheckCircle2 class="w-4 h-4 mr-1.5" />
											বর্তমান প্ল্যান
										</Button>
									{:else}
										<Button
											onclick={() => subscribe(plan.plan)}
											disabled={subscribing !== null}
											class="w-full rounded-xl bg-gradient-to-r {meta.accent} hover:opacity-90 text-white text-xs font-bold h-11 shadow-sm transition-all"
										>
											{#if subscribing === plan.plan}
												<Clock class="w-4 h-4 mr-1.5 animate-spin" />
												প্রক্রিয়াধীন...
											{:else}
												<ArrowRight class="w-4 h-4 mr-1.5" />
												সাবস্ক্রাইব করুন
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
					<span>সাবস্ক্রিপশন ইতিহাস</span>
				</h2>

				<Card class="rounded-3xl border border-slate-200/90 dark:border-white/[0.08] bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl shadow-xs dark:shadow-none overflow-hidden">
					<div class="overflow-x-auto">
						<table class="w-full text-left">
							<thead>
								<tr class="border-b border-slate-100 dark:border-white/[0.06] bg-slate-50/80 dark:bg-white/[0.02]">
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">প্ল্যান</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">স্ট্যাটাস</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">মূল্য</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">শুরু</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">মেয়াদ শেষ</th>
									<th class="px-5 py-3.5 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">ডেলিভারি ব্যবহৃত</th>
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
										<td class="px-5 py-3.5 text-xs font-bold text-slate-900 dark:text-white">৳{sub.price_paid}</td>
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
				<span>প্রায়শই জিজ্ঞাসিত প্রশ্নাবলী</span>
			</h2>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4 max-w-3xl mx-auto">
				<div class="p-5 rounded-2xl bg-slate-50/90 dark:bg-white/[0.02] border border-slate-200/70 dark:border-white/[0.06] space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">প্রাইম কখন থেকে সক্রিয় হবে?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">সাবস্ক্রাইব করার সাথে সাথেই প্রাইম সুবিধা সক্রিয় হয়ে যাবে এবং আপনি তৎক্ষণাৎ ফ্রি ডেলিভারি সুবিধা পাবেন।</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">বাতিল করলে টাকা ফেরত পাব?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">বাতিল করলে বাকি মেয়াদের জন্য প্রো-রেটেড রিফান্ড আপনার ওয়ালেটে জমা হবে।</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">ফ্রি ডেলিভারি কি সব রেস্তোরাঁয় প্রযোজ্য?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">হ্যাঁ! প্ল্যাটফর্মের সকল রেস্তোরাঁ, টার্বো মার্ট ও গ্রোসারি স্টোরের অর্ডারে ফ্রি ডেলিভারি প্রযোজ্য।</p>
				</div>
				<div class="p-5 rounded-2xl bg-slate-50/80 dark:bg-slate-800 border border-slate-200/60 space-y-2">
					<h3 class="text-xs font-black text-slate-900 dark:text-white">অটো-রিনিউ কিভাবে কাজ করে?</h3>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-relaxed">মেয়াদ শেষ হলে স্বয়ংক্রিয়ভাবে নবায়ন হবে। যেকোনো সময় বাতিল করতে পারবেন।</p>
				</div>
			</div>
		</section>
	</div>
</div>
