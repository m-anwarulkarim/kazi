<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Users2,
		Plus,
		Loader2,
		Building2,
		Home,
		Crown,
		Wallet,
		ChevronRight
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface GroupAccount {
		id: string;
		name: string;
		type: string;
		owner_id: string;
		budget_limit: number;
		billing_cycle: string;
		member_count?: number;
		total_spent?: number;
		created_at: string;
	}

	let groups = $state<GroupAccount[]>([]);
	let loading = $state(true);
	let showCreate = $state(false);
	let creating = $state(false);
	let newName = $state('');
	let newType = $state('family');
	let newBudget = $state('');

	async function loadGroups() {
		loading = true;
		try {
			const res = await api.get<any>('/groups');
			if (res.success && res.data) {
				const data = res.data as any;
				groups = data.groups ?? data.items ?? data ?? [];
			}
		} catch {
			toast.error(isBn ? 'গ্রুপ লোড করতে সমস্যা' : 'Failed to load groups');
		} finally {
			loading = false;
		}
	}

	async function createGroup() {
		if (!newName.trim()) {
			toast.error(isBn ? 'গ্রুপের নাম লিখুন' : 'Enter a group name');
			return;
		}
		let budget = 0;
		if (newBudget.trim()) {
			const parsed = parseFloat(newBudget);
			if (isNaN(parsed) || parsed < 0) {
				toast.error(isBn ? 'সঠিক বাজেট লিখুন' : 'Enter a valid budget');
				return;
			}
			budget = Math.round(parsed * 100);
		}
		creating = true;
		try {
			const res = await api.post('/groups', {
				name: newName.trim(),
				type: newType,
				budget_limit: budget
			});
			if (res.success) {
				toast.success(isBn ? 'গ্রুপ তৈরি হয়েছে!' : 'Group created!');
				newName = '';
				newBudget = '';
				showCreate = false;
				await loadGroups();
			} else {
				toast.error(res.error || (isBn ? 'গ্রুপ তৈরি ব্যর্থ' : 'Failed to create group'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে যোগাযোগে ত্রুটি' : 'Server connection error');
		} finally {
			creating = false;
		}
	}

	function formatTaka(paisa: number): string {
		return `৳${(paisa / 100).toLocaleString(isBn ? 'bn-BD' : 'en-US')}`;
	}

	onMount(() => {
		if (auth.isLoggedIn) loadGroups();
		else loading = false;
	});
</script>

<svelte:head>
	<title>{isBn ? 'গ্রুপ অ্যাকাউন্ট' : 'Group Accounts'} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-lg mx-auto space-y-6">
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<Users2 class="w-5 h-5 text-violet-500" />
					{isBn ? 'গ্রুপ অ্যাকাউন্ট' : 'Group Accounts'}
				</h1>
			</div>
			<Button onclick={() => showCreate = !showCreate} size="sm" class="rounded-xl bg-violet-600 hover:bg-violet-700">
				<Plus class="w-4 h-4 mr-1" />
				{isBn ? 'নতুন গ্রুপ' : 'New Group'}
			</Button>
		</div>

		{#if loading}
			<div class="py-20 text-center"><Loader2 class="w-8 h-8 text-violet-500 animate-spin mx-auto" /></div>
		{:else if !auth.isLoggedIn}
			<Card class="rounded-2xl border-0 shadow-lg">
				<CardContent class="py-12 text-center">
					<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
					<p class="text-slate-500">{isBn ? 'গ্রুপ দেখতে লগইন করুন' : 'Sign in to view groups'}</p>
				</CardContent>
			</Card>
		{:else}
			<!-- Create Form -->
			{#if showCreate}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardHeader class="pb-3">
						<CardTitle class="text-base font-bold">{isBn ? 'নতুন গ্রুপ তৈরি' : 'Create New Group'}</CardTitle>
					</CardHeader>
					<CardContent class="space-y-3">
						<Input placeholder={isBn ? 'গ্রুপের নাম' : 'Group name'} bind:value={newName} class="rounded-xl" />
						<div class="grid grid-cols-2 gap-2">
							<button
								onclick={() => newType = 'family'}
								class="p-3 rounded-xl border-2 transition flex items-center gap-2
									{newType === 'family' ? 'border-violet-500 bg-violet-50 dark:bg-violet-900/20' : 'border-slate-200 dark:border-slate-700'}"
							>
								<Home class="w-4 h-4 {newType === 'family' ? 'text-violet-600' : 'text-slate-400'}" />
								<span class="text-sm font-medium {newType === 'family' ? 'text-violet-700' : 'text-slate-600'}">{isBn ? 'পরিবার' : 'Family'}</span>
							</button>
							<button
								onclick={() => newType = 'corporate'}
								class="p-3 rounded-xl border-2 transition flex items-center gap-2
									{newType === 'corporate' ? 'border-violet-500 bg-violet-50 dark:bg-violet-900/20' : 'border-slate-200 dark:border-slate-700'}"
							>
								<Building2 class="w-4 h-4 {newType === 'corporate' ? 'text-violet-600' : 'text-slate-400'}" />
								<span class="text-sm font-medium {newType === 'corporate' ? 'text-violet-700' : 'text-slate-600'}">{isBn ? 'কর্পোরেট' : 'Corporate'}</span>
							</button>
						</div>
						<Input type="number" placeholder={isBn ? 'বাজেট লিমিট (টাকা, ঐচ্ছিক)' : 'Budget limit (BDT, optional)'} bind:value={newBudget} class="rounded-xl" />
						<Button onclick={createGroup} disabled={creating} class="w-full rounded-xl bg-violet-600 hover:bg-violet-700">
							{#if creating}<Loader2 class="w-4 h-4 animate-spin mr-1" />{/if}
							{isBn ? 'গ্রুপ তৈরি করুন' : 'Create Group'}
						</Button>
					</CardContent>
				</Card>
			{/if}

			<!-- Groups List -->
			{#if groups.length === 0 && !showCreate}
				<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900">
					<CardContent class="py-12 text-center">
						<Users2 class="w-12 h-12 mx-auto text-slate-300 mb-4" />
						<p class="text-slate-600 dark:text-slate-400 font-medium">{isBn ? 'কোনো গ্রুপ নেই' : 'No groups yet'}</p>
						<p class="text-sm text-slate-400 mt-1">{isBn ? 'পরিবার বা কর্পোরেট গ্রুপ তৈরি করে শেয়ারড বাজেটে অর্ডার দিন' : 'Create a family or corporate group to order on a shared budget'}</p>
					</CardContent>
				</Card>
			{:else}
				<div class="space-y-3">
					{#each groups as group}
						<a href="/groups/{group.id}">
							<Card class="rounded-2xl border-0 shadow-lg dark:bg-slate-900 hover:shadow-xl transition cursor-pointer">
								<CardContent class="p-4">
									<div class="flex items-center gap-3">
										<div class="w-11 h-11 rounded-xl flex items-center justify-center shrink-0
											{group.type === 'corporate' ? 'bg-blue-100 text-blue-600' : 'bg-violet-100 text-violet-600'}">
											{#if group.type === 'corporate'}
												<Building2 class="w-5 h-5" />
											{:else}
												<Home class="w-5 h-5" />
											{/if}
										</div>
										<div class="flex-1 min-w-0">
											<div class="flex items-center gap-2">
												<p class="font-bold text-slate-800 dark:text-white truncate">{group.name}</p>
												{#if group.owner_id === auth.user?.id}
													<Crown class="w-3.5 h-3.5 text-amber-500 shrink-0" />
												{/if}
											</div>
											<div class="flex items-center gap-3 mt-0.5 text-xs text-slate-500">
												<span class="flex items-center gap-1">
													<Users2 class="w-3 h-3" />
													{group.member_count ?? '—'} {isBn ? 'সদস্য' : 'members'}
												</span>
												{#if group.budget_limit > 0}
													<span class="flex items-center gap-1">
														<Wallet class="w-3 h-3" />
														{formatTaka(group.budget_limit)}
													</span>
												{/if}
											</div>
										</div>
										<ChevronRight class="w-4 h-4 text-slate-400 shrink-0" />
									</div>
								</CardContent>
							</Card>
						</a>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
</div>
