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
		Users,
		Copy,
		Gift,
		Loader2,
		CheckCircle,
		Clock,
		Share2,
		Sparkles
	} from 'lucide-svelte';

	interface Referral {
		id: string;
		code: string;
		status: string;
		reward_points: number;
		created_at: string;
		completed_at?: string;
	}

	interface ReferralStats {
		total_referrals: number;
		completed_referrals: number;
		total_points_earned: number;
	}

	let referrals = $state<Referral[]>([]);
	let stats = $state<ReferralStats | null>(null);
	let myCode = $state('');
	let applyCode = $state('');
	let loading = $state(true);
	let generating = $state(false);
	let applying = $state(false);

	async function loadData() {
		loading = true;
		try {
			const [refRes, statsRes] = await Promise.all([
				api.get<{ referrals: Referral[]; total: number }>('/referrals/my').catch(() => null),
				api.get<ReferralStats>('/referrals/stats').catch(() => null)
			]);
			if (refRes?.success && refRes.data) {
				const data = refRes.data as any;
				referrals = data.referrals ?? data ?? [];
				if (referrals.length > 0) myCode = referrals[0].code;
			}
			if (statsRes?.success && statsRes.data) stats = statsRes.data;
		} catch {
			// silent
		} finally {
			loading = false;
		}
	}

	async function generateCode() {
		generating = true;
		try {
			const res = await api.post<Referral>('/referrals/generate', {});
			if (res.success && res.data) {
				myCode = res.data.code;
				toast.success('রেফারেল কোড তৈরি হয়েছে!');
				await loadData();
			}
		} catch {
			toast.error('কোড তৈরি করতে সমস্যা');
		} finally {
			generating = false;
		}
	}

	async function handleApply() {
		if (!applyCode.trim()) {
			toast.error('রেফারেল কোড লিখুন');
			return;
		}
		applying = true;
		try {
			const res = await api.post('/referrals/apply', { code: applyCode.trim() });
			if (res.success) {
				toast.success('রেফারেল কোড সফলভাবে ব্যবহার হয়েছে!');
				applyCode = '';
			} else {
				toast.error(res.error || 'কোড ব্যবহার করা যায়নি');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			applying = false;
		}
	}

	function copyCode() {
		navigator.clipboard.writeText(myCode);
		toast.success('কোড কপি হয়েছে!');
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString('bn-BD', { month: 'short', day: 'numeric', year: 'numeric' });
	}

	onMount(() => {
		if (auth.isLoggedIn) loadData();
		else loading = false;
	});
</script>

<svelte:head>
	<title>রেফারেল | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
				<Users class="w-5 h-5 text-indigo-500" />
				রেফারেল প্রোগ্রাম
			</h1>
		</div>

		{#if loading}
			<div class="py-20 text-center"><Loader2 class="w-8 h-8 text-indigo-500 animate-spin mx-auto" /></div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Users class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">রেফারেল দেখতে লগইন করুন</p>
				</CardContent>
			</Card>
		{:else}
			<!-- My Code -->
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-indigo-500 to-purple-600 text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6 space-y-4">
					<div class="flex items-center gap-2">
						<Share2 class="w-5 h-5" />
						<span class="text-sm font-medium opacity-90">আপনার রেফারেল কোড</span>
					</div>
					{#if myCode}
						<div class="flex items-center gap-2">
							<span class="text-2xl font-black tracking-widest">{myCode}</span>
							<button onclick={copyCode} class="p-2 rounded-lg bg-white/20 hover:bg-white/30 transition">
								<Copy class="w-4 h-4" />
							</button>
						</div>
						<p class="text-xs opacity-75">বন্ধুদের সাথে শেয়ার করুন — প্রতি রেফারেলে ১০০ পয়েন্ট!</p>
					{:else}
						<Button onclick={generateCode} disabled={generating} class="bg-white/20 hover:bg-white/30 text-white rounded-xl">
							{#if generating}<Loader2 class="w-4 h-4 animate-spin mr-1" />{/if}
							কোড তৈরি করুন
						</Button>
					{/if}
				</CardContent>
			</Card>

			<!-- Stats -->
			{#if stats}
				<div class="grid grid-cols-3 gap-3">
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-indigo-600">{stats.total_referrals}</p>
						<p class="text-xs text-slate-500 mt-1">মোট রেফারেল</p>
					</Card>
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-emerald-600">{stats.completed_referrals}</p>
						<p class="text-xs text-slate-500 mt-1">সম্পন্ন</p>
					</Card>
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-amber-600">{stats.total_points_earned}</p>
						<p class="text-xs text-slate-500 mt-1">অর্জিত পয়েন্ট</p>
					</Card>
				</div>
			{/if}

			<!-- Apply Code -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Gift class="w-4 h-4 text-pink-500" />
						রেফারেল কোড ব্যবহার করুন
					</CardTitle>
				</CardHeader>
				<CardContent>
					<div class="flex gap-2">
						<Input placeholder="কোড লিখুন..." bind:value={applyCode} class="rounded-xl" />
						<Button onclick={handleApply} disabled={applying} class="rounded-xl bg-indigo-600 hover:bg-indigo-700 shrink-0">
							{#if applying}<Loader2 class="w-4 h-4 animate-spin" />{:else}ব্যবহার{/if}
						</Button>
					</div>
				</CardContent>
			</Card>

			<!-- Referral History -->
			{#if referrals.length > 0}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold">রেফারেল ইতিহাস</CardTitle>
					</CardHeader>
					<CardContent class="space-y-2">
						{#each referrals as ref}
							<div class="flex items-center gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50">
								<div class="w-9 h-9 rounded-full flex items-center justify-center shrink-0
									{ref.status === 'completed' ? 'bg-emerald-100 text-emerald-600' : 'bg-slate-100 text-slate-500'}">
									{#if ref.status === 'completed'}<CheckCircle class="w-4 h-4" />{:else}<Clock class="w-4 h-4" />{/if}
								</div>
								<div class="flex-1">
									<p class="text-sm font-semibold text-slate-800 dark:text-white">{ref.code}</p>
									<p class="text-xs text-slate-400">{formatDate(ref.created_at)}</p>
								</div>
								<Badge class="{ref.status === 'completed' ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'} text-xs">
									{ref.status === 'completed' ? 'সম্পন্ন' : 'অপেক্ষমাণ'}
								</Badge>
								{#if ref.reward_points > 0}
									<span class="text-xs font-bold text-amber-600 flex items-center gap-0.5">
										<Sparkles class="w-3 h-3" />{ref.reward_points}
									</span>
								{/if}
							</div>
						{/each}
					</CardContent>
				</Card>
			{/if}
		{/if}
	</div>
</div>
