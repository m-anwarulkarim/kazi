<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import InviteWidget from '$lib/components/shared/invite-widget.svelte';
	import {
		ArrowLeft,
		Users,
		Gift,
		Loader2,
		CheckCircle,
		Clock,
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
	let applyCode = $state('');
	let loading = $state(true);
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
			}
			if (statsRes?.success && statsRes.data) stats = statsRes.data;
		} catch {
			// silent
		} finally {
			loading = false;
		}
	}

	async function handleApply() {
		if (!applyCode.trim()) {
			toast.error(t('p4_toast_58acd10e'));
			return;
		}
		applying = true;
		try {
			const res = await api.post('/referrals/apply', { code: applyCode.trim() });
			if (res.success) {
				toast.success(t('p4_toast_68323af2'));
				applyCode = '';
			} else {
				toast.error(res.error || 'Could not apply code');
			}
		} catch {
			toast.error(t('p4_toast_e2b56036'));
		} finally {
			applying = false;
		}
	}

	function formatDate(iso: string): string {
		return new Date(iso).toLocaleDateString(i18n.intlLocale, { month: 'short', day: 'numeric', year: 'numeric' });
	}

	onMount(() => {
		if (auth.isLoggedIn) loadData();
		else loading = false;
	});
</script>

<svelte:head>
	<title>Referrals | KAZI SuperApp</title>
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
				<Users class="w-5 h-5 text-indigo-500" />
				Referral Program
			</h1>
		</div>

		{#if loading}
			<div class="py-20 text-center"><Loader2 class="w-8 h-8 text-indigo-500 animate-spin mx-auto" /></div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Users class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">Log in to view your referrals</p>
				</CardContent>
			</Card>
		{:else}
			<!-- My Code -->
			<InviteWidget role="customer" />

			<!-- Stats -->
			{#if stats}
				<div class="grid grid-cols-3 gap-3">
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-indigo-600">{stats.total_referrals}</p>
						<p class="text-xs text-slate-500 mt-1">Total Referrals</p>
					</Card>
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-emerald-600">{stats.completed_referrals}</p>
						<p class="text-xs text-slate-500 mt-1">Completed</p>
					</Card>
					<Card class="rounded-xl border-0 shadow-sm dark:bg-slate-900 text-center p-4">
						<p class="text-2xl font-bold text-amber-600">{stats.total_points_earned}</p>
						<p class="text-xs text-slate-500 mt-1">Points Earned</p>
					</Card>
				</div>
			{/if}

			<!-- Apply Code -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Gift class="w-4 h-4 text-pink-500" />
						Apply Referral Code
					</CardTitle>
				</CardHeader>
				<CardContent>
					<div class="flex gap-2">
						<Input placeholder="Enter code..." bind:value={applyCode} class="rounded-xl" />
						<Button onclick={handleApply} disabled={applying} class="rounded-xl bg-indigo-600 hover:bg-indigo-700 shrink-0">
							{#if applying}<Loader2 class="w-4 h-4 animate-spin" />{:else}Apply{/if}
						</Button>
					</div>
				</CardContent>
			</Card>

			<!-- Referral History -->
			{#if referrals.length > 0}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold">Referral History</CardTitle>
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
									{ref.status === 'completed' ? 'Completed' : 'Pending'}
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
