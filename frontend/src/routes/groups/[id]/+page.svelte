<script lang="ts">
	import { page } from '$app/state';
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
		Users2,
		Crown,
		Shield,
		User,
		Trash2,
		Plus,
		Loader2,
		Building2,
		Home,
		Wallet,
		TrendingUp,
		Settings
	} from 'lucide-svelte';

	interface GroupMember {
		id: string;
		user_id: string;
		full_name?: string;
		phone?: string;
		role: string;
		spending_limit: number;
		total_spent: number;
		joined_at: string;
	}

	interface GroupDashboard {
		id: string;
		name: string;
		type: string;
		owner_id: string;
		budget_limit: number;
		billing_cycle: string;
		total_spent: number;
		member_count: number;
		members: GroupMember[];
		created_at: string;
	}

	let groupId = $derived(page.params.id);
	let dashboard = $state<GroupDashboard | null>(null);
	let loading = $state(true);
	let addPhone = $state('');
	let addingMember = $state(false);
	let removingId = $state('');
	let limitUserId = $state('');
	let limitAmount = $state('');
	let settingLimit = $state(false);

	let isOwner = $derived(dashboard?.owner_id === auth.user?.id);
	let budgetUsedPercent = $derived(
		dashboard && dashboard.budget_limit > 0
			? Math.min(100, Math.round((dashboard.total_spent / dashboard.budget_limit) * 100))
			: 0
	);

	async function loadDashboard() {
		loading = true;
		try {
			const res = await api.get<GroupDashboard>(`/groups/${groupId}/dashboard`);
			if (res.success && res.data) {
				dashboard = res.data;
			} else {
				toast.error('গ্রুপ ডাটা লোড ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			loading = false;
		}
	}

	async function addMember() {
		if (!addPhone.trim()) {
			toast.error('ফোন নম্বর লিখুন');
			return;
		}
		addingMember = true;
		try {
			const res = await api.post(`/groups/${groupId}/members`, { phone: addPhone.trim() });
			if (res.success) {
				toast.success('সদস্য যোগ হয়েছে!');
				addPhone = '';
				await loadDashboard();
			} else {
				toast.error(res.error || 'সদস্য যোগ করা যায়নি');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			addingMember = false;
		}
	}

	async function removeMember(userId: string) {
		removingId = userId;
		try {
			const res = await api.delete(`/groups/${groupId}/members/${userId}`);
			if (res.success) {
				toast.success('সদস্য সরানো হয়েছে');
				await loadDashboard();
			} else {
				toast.error(res.error || 'সদস্য সরাতে ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			removingId = '';
		}
	}

	async function setSpendingLimit() {
		if (!limitUserId || !limitAmount) return;
		settingLimit = true;
		try {
			const amount = parseInt(limitAmount) * 100;
			const res = await api.put(`/groups/${groupId}/members/${limitUserId}/limit`, { spending_limit: amount });
			if (res.success) {
				toast.success('খরচ সীমা সেট হয়েছে');
				limitUserId = '';
				limitAmount = '';
				await loadDashboard();
			} else {
				toast.error(res.error || 'সীমা সেট ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে ত্রুটি');
		} finally {
			settingLimit = false;
		}
	}

	function formatTaka(paisa: number): string {
		return `৳${Math.round(paisa / 100).toLocaleString('bn-BD')}`;
	}

	function roleLabel(role: string): string {
		if (role === 'owner') return 'মালিক';
		if (role === 'admin') return 'অ্যাডমিন';
		return 'সদস্য';
	}

	onMount(() => {
		if (auth.isLoggedIn) loadDashboard();
		else loading = false;
	});
</script>

<svelte:head>
	<title>গ্রুপ বিস্তারিত | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/groups">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
				<Users2 class="w-5 h-5 text-violet-500" />
				{dashboard?.name || 'গ্রুপ বিস্তারিত'}
			</h1>
		</div>

		{#if loading}
			<div class="py-20 text-center"><Loader2 class="w-8 h-8 text-violet-500 animate-spin mx-auto" /></div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">গ্রুপ দেখতে লগইন করুন</p>
				</CardContent>
			</Card>
		{:else if !dashboard}
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardContent class="py-12 text-center">
					<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-600 dark:text-slate-400">গ্রুপ পাওয়া যায়নি</p>
				</CardContent>
			</Card>
		{:else}
			<!-- Group Info Card -->
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br {dashboard.type === 'corporate' ? 'from-blue-500 to-cyan-600' : 'from-violet-500 to-purple-600'} text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center gap-2 mb-3">
						{#if dashboard.type === 'corporate'}
							<Building2 class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">কর্পোরেট গ্রুপ</span>
						{:else}
							<Home class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">পরিবার গ্রুপ</span>
						{/if}
					</div>
					<div class="text-2xl font-black">{dashboard.name}</div>
					<div class="flex gap-6 mt-4 text-xs">
						<div>
							<p class="opacity-75">সদস্য সংখ্যা</p>
							<p class="text-lg font-bold">{dashboard.member_count}</p>
						</div>
						<div>
							<p class="opacity-75">মোট খরচ</p>
							<p class="text-lg font-bold">{formatTaka(dashboard.total_spent)}</p>
						</div>
						{#if dashboard.budget_limit > 0}
							<div>
								<p class="opacity-75">বাজেট লিমিট</p>
								<p class="text-lg font-bold">{formatTaka(dashboard.budget_limit)}</p>
							</div>
						{/if}
					</div>

					{#if dashboard.budget_limit > 0}
						<div class="mt-4">
							<div class="flex justify-between text-xs opacity-75 mb-1">
								<span>বাজেট ব্যবহার</span>
								<span>{budgetUsedPercent}%</span>
							</div>
							<div class="w-full bg-white/20 rounded-full h-2.5">
								<div
									class="h-2.5 rounded-full transition-all {budgetUsedPercent > 80 ? 'bg-red-300' : 'bg-white/70'}"
									style="width: {budgetUsedPercent}%"
								></div>
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>

			<!-- Add Member (Owner only) -->
			{#if isOwner}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold flex items-center gap-2">
							<Plus class="w-4 h-4 text-violet-500" />
							সদস্য যোগ করুন
						</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="flex gap-2">
							<Input placeholder="ফোন নম্বর (01XXXXXXXXX)" bind:value={addPhone} class="rounded-xl" />
							<Button onclick={addMember} disabled={addingMember} class="rounded-xl bg-violet-600 hover:bg-violet-700 shrink-0">
								{#if addingMember}<Loader2 class="w-4 h-4 animate-spin" />{:else}যোগ{/if}
							</Button>
						</div>
					</CardContent>
				</Card>
			{/if}

			<!-- Members List -->
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Users2 class="w-4 h-4 text-violet-500" />
						সদস্যবৃন্দ ({dashboard.members?.length || 0})
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-2">
					{#if !dashboard.members || dashboard.members.length === 0}
						<p class="text-sm text-slate-500 text-center py-6">কোনো সদস্য নেই</p>
					{:else}
						{#each dashboard.members as member}
							<div class="flex items-center gap-3 p-3 rounded-xl bg-slate-50 dark:bg-slate-800/50">
								<div class="w-10 h-10 rounded-full flex items-center justify-center shrink-0
									{member.role === 'owner' ? 'bg-amber-100 text-amber-600' : member.role === 'admin' ? 'bg-blue-100 text-blue-600' : 'bg-slate-200 text-slate-500'}">
									{#if member.role === 'owner'}<Crown class="w-4 h-4" />
									{:else if member.role === 'admin'}<Shield class="w-4 h-4" />
									{:else}<User class="w-4 h-4" />{/if}
								</div>
								<div class="flex-1 min-w-0">
									<div class="flex items-center gap-2">
										<p class="text-sm font-semibold text-slate-800 dark:text-white truncate">
											{member.full_name || member.phone || 'সদস্য'}
										</p>
										<Badge class="text-[10px] {member.role === 'owner' ? 'bg-amber-100 text-amber-700' : member.role === 'admin' ? 'bg-blue-100 text-blue-700' : 'bg-slate-100 text-slate-600'}">
											{roleLabel(member.role)}
										</Badge>
									</div>
									<div class="flex items-center gap-3 text-xs text-slate-500 mt-0.5">
										<span class="flex items-center gap-1">
											<TrendingUp class="w-3 h-3" />
											খরচ: {formatTaka(member.total_spent)}
										</span>
										{#if member.spending_limit > 0}
											<span class="flex items-center gap-1">
												<Wallet class="w-3 h-3" />
												সীমা: {formatTaka(member.spending_limit)}
											</span>
										{/if}
									</div>
								</div>
								{#if isOwner && member.role !== 'owner'}
									<div class="flex items-center gap-1 shrink-0">
										<button
											onclick={() => { limitUserId = member.user_id; }}
											class="p-1.5 rounded-lg text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-700 transition"
											title="খরচ সীমা সেট"
										>
											<Settings class="w-3.5 h-3.5" />
										</button>
										<button
											onclick={() => removeMember(member.user_id)}
											disabled={removingId === member.user_id}
											class="p-1.5 rounded-lg text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
											title="সদস্য সরান"
										>
											{#if removingId === member.user_id}
												<Loader2 class="w-3.5 h-3.5 animate-spin" />
											{:else}
												<Trash2 class="w-3.5 h-3.5" />
											{/if}
										</button>
									</div>
								{/if}
							</div>

							<!-- Inline spending limit form -->
							{#if limitUserId === member.user_id}
								<div class="ml-13 flex gap-2 mt-1 mb-2">
									<Input type="number" placeholder="সীমা (টাকা)" bind:value={limitAmount} class="rounded-xl h-8 text-xs" />
									<Button onclick={setSpendingLimit} disabled={settingLimit} size="sm" class="rounded-xl bg-violet-600 hover:bg-violet-700 h-8 text-xs">
										{#if settingLimit}<Loader2 class="w-3 h-3 animate-spin" />{:else}সেট{/if}
									</Button>
									<Button onclick={() => { limitUserId = ''; limitAmount = ''; }} variant="outline" size="sm" class="rounded-xl h-8 text-xs">বাতিল</Button>
								</div>
							{/if}
						{/each}
					{/if}
				</CardContent>
			</Card>
		{/if}
	</div>
</div>
