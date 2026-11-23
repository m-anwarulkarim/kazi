<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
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
	let confirmRemoveId = $state('');
	let limitUserId = $state('');
	let limitAmount = $state('');
	let settingLimit = $state(false);

	const BD_PHONE_RE = /^(?:\+?880|0)1[3-9]\d{8}$/;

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
				toast.error(t('failed_to_load_group_details'));
			}
		} catch {
			toast.error(t('server_connection_error'));
		} finally {
			loading = false;
		}
	}

	async function addMember() {
		const trimmedPhone = addPhone.trim();
		if (!trimmedPhone) {
			toast.error(t('please_enter_a_phone_number'));
			return;
		}
		if (!BD_PHONE_RE.test(trimmedPhone)) {
			toast.error(t('enter_a_valid_bangladeshi_phone_number_eg_01xxxxxx'));
			return;
		}
		addingMember = true;
		try {
			const res = await api.post(`/groups/${groupId}/members`, { phone: addPhone.trim() });
			if (res.success) {
				toast.success(t('member_added'));
				addPhone = '';
				await loadDashboard();
			} else {
				toast.error(res.error || (t('could_not_add_member')));
			}
		} catch {
			toast.error(t('server_connection_error'));
		} finally {
			addingMember = false;
		}
	}

	async function removeMember(userId: string) {
		if (confirmRemoveId !== userId) {
			confirmRemoveId = userId;
			return;
		}
		confirmRemoveId = '';
		removingId = userId;
		try {
			const res = await api.delete(`/groups/${groupId}/members/${userId}`);
			if (res.success) {
				toast.success(t('member_removed'));
				await loadDashboard();
			} else {
				toast.error(res.error || (t('failed_to_remove_member')));
			}
		} catch {
			toast.error(t('server_connection_error'));
		} finally {
			removingId = '';
		}
	}

	async function setSpendingLimit() {
		if (!limitUserId || !limitAmount) return;
		const parsed = parseFloat(limitAmount);
		if (isNaN(parsed) || parsed < 0) {
			toast.error(t('enter_a_valid_amount'));
			return;
		}
		settingLimit = true;
		try {
			const amount = Math.round(parsed * 100);
			const res = await api.put(`/groups/${groupId}/members/${limitUserId}/limit`, { spending_limit: amount });
			if (res.success) {
				toast.success(t('spending_limit_updated'));
				limitUserId = '';
				limitAmount = '';
				await loadDashboard();
			} else {
				toast.error(res.error || (t('failed_to_update_limit')));
			}
		} catch {
			toast.error(t('server_connection_error'));
		} finally {
			settingLimit = false;
		}
	}

	function formatTaka(paisa: number): string {
		return `৳${Math.round(paisa / 100).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}`;
	}

	function roleLabel(role: string): string {
		if (role === 'owner') return t('owner');
		if (role === 'admin') return t('admin');
		return t('member');
	}

	onMount(() => {
		if (auth.isLoggedIn) loadDashboard();
		else loading = false;
	});
</script>

<svelte:head>
	<title>{t('group_details')} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center gap-3">
			<a href="/groups">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
				<Users2 class="w-5 h-5 text-violet-500" />
				{dashboard?.name || (t('group_details'))}
			</h1>
		</div>

		{#if loading}
			<div class="py-20 text-center"><Loader2 class="w-8 h-8 text-violet-500 animate-spin mx-auto" /></div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">{t('sign_in_to_view_this_group')}</p>
				</CardContent>
			</Card>
		{:else if !dashboard}
			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardContent class="py-12 text-center">
					<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-600 dark:text-slate-400">{t('group_not_found')}</p>
				</CardContent>
			</Card>
		{:else}
			<Card class="rounded-2xl border-0 shadow-lg bg-gradient-to-br {dashboard.type === 'corporate' ? 'from-blue-500 to-cyan-600' : 'from-violet-500 to-purple-600'} text-white overflow-hidden relative">
				<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
				<CardContent class="p-6">
					<div class="flex items-center gap-2 mb-3">
						{#if dashboard.type === 'corporate'}
							<Building2 class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">{t('corporate_group')}</span>
						{:else}
							<Home class="w-5 h-5" />
							<span class="text-sm font-medium opacity-90">{t('family_group')}</span>
						{/if}
					</div>
					<div class="text-2xl font-black">{dashboard.name}</div>
					<div class="flex gap-6 mt-4 text-xs">
						<div>
							<p class="opacity-75">{t('members_147')}</p>
							<p class="text-lg font-bold">{dashboard.member_count}</p>
						</div>
						<div>
							<p class="opacity-75">{t('total_spent')}</p>
							<p class="text-lg font-bold">{formatTaka(dashboard.total_spent)}</p>
						</div>
						{#if dashboard.budget_limit > 0}
							<div>
								<p class="opacity-75">{t('budget_limit')}</p>
								<p class="text-lg font-bold">{formatTaka(dashboard.budget_limit)}</p>
							</div>
						{/if}
					</div>

					{#if dashboard.budget_limit > 0}
						<div class="mt-4">
							<div class="flex justify-between text-xs opacity-75 mb-1">
								<span>{t('budget_usage')}</span>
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

			{#if isOwner}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold flex items-center gap-2">
							<Plus class="w-4 h-4 text-violet-500" />
							{t('add_member')}
						</CardTitle>
					</CardHeader>
					<CardContent>
						<div class="flex gap-2">
							<Input placeholder={t('phone_number_01xxxxxxxxx')} bind:value={addPhone} class="rounded-xl" />
							<Button onclick={addMember} disabled={addingMember} class="rounded-xl bg-violet-600 hover:bg-violet-700 shrink-0">
								{#if addingMember}<Loader2 class="w-4 h-4 animate-spin" />{:else}{t('add')}{/if}
							</Button>
						</div>
					</CardContent>
				</Card>
			{/if}

			<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
				<CardHeader class="pb-3">
					<CardTitle class="text-base font-bold flex items-center gap-2">
						<Users2 class="w-4 h-4 text-violet-500" />
						{i18n.isBangla ? `সদস্যবৃন্দ (${dashboard.members?.length || 0})` : `Members (${dashboard.members?.length || 0})`}
					</CardTitle>
				</CardHeader>
				<CardContent class="space-y-2">
					{#if !dashboard.members || dashboard.members.length === 0}
						<p class="text-sm text-slate-500 text-center py-6">
							{t('no_members_yet')}
						</p>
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
											{member.full_name || member.phone || (t('member'))}
										</p>
										<Badge class="text-[10px] {member.role === 'owner' ? 'bg-amber-100 text-amber-700' : member.role === 'admin' ? 'bg-blue-100 text-blue-700' : 'bg-slate-100 text-slate-600'}">
											{roleLabel(member.role)}
										</Badge>
									</div>
									<div class="flex items-center gap-3 text-xs text-slate-500 mt-0.5">
										<span class="flex items-center gap-1">
											<TrendingUp class="w-3 h-3" />
											{t('spent')} {formatTaka(member.total_spent)}
										</span>
										{#if member.spending_limit > 0}
											<span class="flex items-center gap-1">
												<Wallet class="w-3 h-3" />
												{t('limit')} {formatTaka(member.spending_limit)}
											</span>
										{/if}
									</div>
								</div>
								{#if isOwner && member.role !== 'owner'}
									<div class="flex items-center gap-1 shrink-0">
										<button
											onclick={() => { limitUserId = member.user_id; }}
											class="p-1.5 rounded-lg text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-700 transition"
											title={t('set_spending_limit')}
										>
											<Settings class="w-3.5 h-3.5" />
										</button>
										<button
											onclick={() => removeMember(member.user_id)}
											disabled={removingId === member.user_id}
											class="p-1.5 rounded-lg text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
											title={t('remove_member')}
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

							{#if confirmRemoveId === member.user_id}
								<div class="ml-13 flex items-center gap-2 mt-1 mb-2 p-2.5 rounded-xl bg-red-50 dark:bg-red-900/20">
									<p class="text-xs text-red-700 dark:text-red-300 flex-1">
										{i18n.isBangla ? `${member.full_name || member.phone || 'সদস্য'}-কে সরাতে চান?` : `Remove ${member.full_name || member.phone || 'member'}?`}
									</p>
									<Button onclick={() => removeMember(member.user_id)} size="sm" class="rounded-xl bg-red-600 hover:bg-red-700 h-8 text-xs">
										{t('confirm')}
									</Button>
									<Button onclick={() => (confirmRemoveId = '')} variant="outline" size="sm" class="rounded-xl h-8 text-xs">
										{t('cancel')}
									</Button>
								</div>
							{/if}

							{#if limitUserId === member.user_id}
								<div class="ml-13 flex gap-2 mt-1 mb-2">
									<Input type="number" placeholder={t('limit_bdt')} bind:value={limitAmount} class="rounded-xl h-8 text-xs" />
									<Button onclick={setSpendingLimit} disabled={settingLimit} size="sm" class="rounded-xl bg-violet-600 hover:bg-violet-700 h-8 text-xs">
										{#if settingLimit}<Loader2 class="w-3 h-3 animate-spin" />{:else}{t('pm_secret_set')}{/if}
									</Button>
									<Button onclick={() => { limitUserId = ''; limitAmount = ''; }} variant="outline" size="sm" class="rounded-xl h-8 text-xs">
										{t('cancel')}
									</Button>
								</div>
							{/if}
						{/each}
					{/if}
				</CardContent>
			</Card>
		{/if}
	</div>
</div>
