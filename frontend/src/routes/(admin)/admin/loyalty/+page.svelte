<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import { Trophy, Target, Plus, Pencil, Trash2, RefreshCw, Crown, Sparkles } from 'lucide-svelte';

	interface Tier {
		id: string;
		name: string;
		name_bn?: string | null;
		min_points: number;
		multiplier: number;
		benefits?: string[];
		sort_order: number;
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
		is_active: boolean;
		ends_at?: string | null;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let tiers = $state<Tier[]>([]);
	let challenges = $state<Challenge[]>([]);

	// Tier modal
	let tierOpen = $state(false);
	let editTierId = $state<string | null>(null);
	let tName = $state('');
	let tNameBn = $state('');
	let tMinPts = $state(0);
	let tMultiplier = $state(1.0);
	let tBenefitsText = $state('');
	let tOrder = $state(1);
	let savingTier = $state(false);

	// Challenge modal
	let chOpen = $state(false);
	let editChId = $state<string | null>(null);
	let cTitle = $state('');
	let cTitleBn = $state('');
	let cDesc = $state('');
	let cType = $state<'daily' | 'weekly' | 'monthly' | 'milestone' | 'streak'>('weekly');
	let cAction = $state<'orders' | 'daily_checkin'>('orders');
	let cTarget = $state(3);
	let cReward = $state(150);
	let cActive = $state(true);
	let savingCh = $state(false);

	// Delete confirm
	let deleteConfirm = $state<{ kind: 'tier' | 'challenge'; id: string; label: string } | null>(null);
	let deleting = $state(false);

	async function loadAll() {
		loading = true;
		try {
			const [tRes, cRes] = await Promise.all([
				api.get<Tier[]>('/admin/loyalty/tiers'),
				api.get<Challenge[]>('/admin/loyalty/challenges')
			]);
			if (tRes.success) tiers = tRes.data || [];
			if (cRes.success) challenges = cRes.data || [];
		} catch {
			toast.error(isBn ? 'লয়ালটি কনফিগ লোড ব্যর্থ' : 'Failed to load loyalty configuration');
		} finally {
			loading = false;
		}
	}

	function openTierModal(t?: Tier) {
		if (t) {
			editTierId = t.id;
			tName = t.name;
			tNameBn = t.name_bn || '';
			tMinPts = t.min_points;
			tMultiplier = t.multiplier;
			tBenefitsText = Array.isArray(t.benefits) ? t.benefits.join(', ') : '';
			tOrder = t.sort_order || 1;
		} else {
			editTierId = null;
			tName = '';
			tNameBn = '';
			tMinPts = 10000;
			tMultiplier = 2.5;
			tBenefitsText = 'Free priority delivery, Birthday bonus';
			tOrder = tiers.length + 1;
		}
		tierOpen = true;
	}

	async function saveTier(e: SubmitEvent) {
		e.preventDefault();
		if (!tName.trim()) return;
		savingTier = true;
		try {
			const payload = {
				name: tName.trim(),
				name_bn: tNameBn.trim(),
				min_points: Number(tMinPts || 0),
				multiplier: Number(tMultiplier || 1.0),
				benefits: tBenefitsText
					.split(',')
					.map((s) => s.trim())
					.filter(Boolean),
				sort_order: Number(tOrder || 1)
			};
			const res = editTierId
				? await api.put(`/admin/loyalty/tiers/${editTierId}`, payload)
				: await api.post('/admin/loyalty/tiers', payload);
			if (res.success) {
				toast.success(isBn ? 'লয়ালটি টায়ার সংরক্ষিত হয়েছে' : 'Loyalty tier saved');
				tierOpen = false;
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to save tier');
			}
		} finally {
			savingTier = false;
		}
	}

	function openChallengeModal(c?: Challenge) {
		if (c) {
			editChId = c.id;
			cTitle = c.title;
			cTitleBn = c.title_bn || '';
			cDesc = c.description || '';
			cType = (c.type as any) || 'weekly';
			cAction = (c.target_action as any) || 'orders';
			cTarget = c.target_value || 3;
			cReward = c.reward_points || 100;
			cActive = !!c.is_active;
		} else {
			editChId = null;
			cTitle = '';
			cTitleBn = '';
			cDesc = '';
			cType = 'weekly';
			cAction = 'orders';
			cTarget = 3;
			cReward = 150;
			cActive = true;
		}
		chOpen = true;
	}

	async function saveChallenge(e: SubmitEvent) {
		e.preventDefault();
		if (!cTitle.trim()) return;
		savingCh = true;
		try {
			const payload = {
				title: cTitle.trim(),
				title_bn: cTitleBn.trim(),
				description: cDesc.trim(),
				type: cType,
				target_action: cAction,
				target_value: Number(cTarget || 1),
				reward_points: Number(cReward || 50),
				is_active: cActive
			};
			const res = editChId
				? await api.put(`/admin/loyalty/challenges/${editChId}`, payload)
				: await api.post('/admin/loyalty/challenges', payload);
			if (res.success) {
				toast.success(isBn ? 'গেমিফিকেশন চ্যালেঞ্জ সংরক্ষিত হয়েছে' : 'Challenge saved');
				chOpen = false;
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to save challenge');
			}
		} finally {
			savingCh = false;
		}
	}

	async function executeDelete() {
		if (!deleteConfirm) return;
		deleting = true;
		try {
			const ep =
				deleteConfirm.kind === 'tier'
					? `/admin/loyalty/tiers/${deleteConfirm.id}`
					: `/admin/loyalty/challenges/${deleteConfirm.id}`;
			const res = await api.delete(ep);
			if (res.success) {
				toast.success(isBn ? 'সফলভাবে মুছে ফেলা হয়েছে' : 'Deleted successfully');
				deleteConfirm = null;
				await loadAll();
			} else {
				toast.error(res.error || 'Failed to delete');
			}
		} finally {
			deleting = false;
		}
	}

	onMount(loadAll);
</script>

<svelte:head>
	<title>{isBn ? 'লয়ালটি টায়ার ও চ্যালেঞ্জ — KAZI Admin' : 'Loyalty Tiers & Challenges — KAZI Admin'}</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 flex items-center gap-2.5">
				<Trophy class="w-6 h-6 text-[#5B4DFF]" />
				{isBn ? 'লয়ালটি টায়ার ও মিশন কনফিগারেশন' : 'Loyalty Tiers & Gamification Missions'}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{isBn
					? 'সদস্যদের টায়ার মাল্টিপ্লায়ার (Bronze → Platinum/Diamond) ও সক্রিয় অর্ডার/চেক-ইন চ্যালেঞ্জ পরিচালনা করুন'
					: 'Configure customer loyalty tier thresholds, point multipliers, and active reward missions'}
			</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadAll} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
		<!-- Tiers Manager -->
		<Card class="rounded-2xl border-slate-200 bg-white">
			<CardHeader class="border-b border-slate-100 pb-4 flex flex-row items-center justify-between">
				<CardTitle class="text-base font-extrabold flex items-center gap-2">
					<Crown class="w-4 h-4 text-amber-500" />
					{isBn ? 'লয়ালটি টায়ারসমূহ' : 'Loyalty Tiers'}
				</CardTitle>
				<Button size="sm" onclick={() => openTierModal()} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4b3de0] text-white text-xs font-bold gap-1 cursor-pointer">
					<Plus class="w-3.5 h-3.5" />
					{isBn ? 'টায়ার যোগ করুন' : 'Add Tier'}
				</Button>
			</CardHeader>
			<CardContent class="p-5 space-y-3">
				{#if loading}
					{#each [1, 2, 3] as _}<div class="h-16 rounded-xl bg-slate-100 animate-pulse"></div>{/each}
				{:else if tiers.length === 0}
					<p class="text-xs text-slate-500 text-center py-6">{isBn ? 'কোনো টায়ার তৈরি হয়নি' : 'No tiers configured'}</p>
				{:else}
					{#each tiers as tier (tier.id)}
						<div class="rounded-2xl border border-slate-200 p-4 flex items-start justify-between gap-3">
							<div class="space-y-1">
								<div class="flex items-center gap-2">
									<span class="font-extrabold text-sm text-slate-900">{tier.name}</span>
									{#if tier.name_bn}<span class="text-xs text-slate-500">({tier.name_bn})</span>{/if}
									<Badge class="bg-amber-100 text-amber-800 text-[10px] font-bold">{tier.multiplier}x</Badge>
								</div>
								<p class="text-xs text-slate-500">
									{isBn ? 'ন্যূনতম লাইফটাইম পয়েন্ট:' : 'Min Lifetime Points:'} <strong>{tier.min_points.toLocaleString()}</strong>
								</p>
							</div>
							<div class="flex items-center gap-1 shrink-0">
								<Button variant="ghost" size="icon-sm" onclick={() => openTierModal(tier)} class="cursor-pointer">
									<Pencil class="w-3.5 h-3.5" />
								</Button>
								<Button variant="ghost" size="icon-sm" onclick={() => (deleteConfirm = { kind: 'tier', id: tier.id, label: tier.name })} class="text-rose-600 cursor-pointer">
									<Trash2 class="w-3.5 h-3.5" />
								</Button>
							</div>
						</div>
					{/each}
				{/if}
			</CardContent>
		</Card>

		<!-- Challenges Manager -->
		<Card class="rounded-2xl border-slate-200 bg-white">
			<CardHeader class="border-b border-slate-100 pb-4 flex flex-row items-center justify-between">
				<CardTitle class="text-base font-extrabold flex items-center gap-2">
					<Target class="w-4 h-4 text-[#5B4DFF]" />
					{isBn ? 'গেমিফিকেশন চ্যালেঞ্জ ও মিশন' : 'Gamification Missions'}
				</CardTitle>
				<Button size="sm" onclick={() => openChallengeModal()} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4b3de0] text-white text-xs font-bold gap-1 cursor-pointer">
					<Plus class="w-3.5 h-3.5" />
					{isBn ? 'মিশন যোগ করুন' : 'New Mission'}
				</Button>
			</CardHeader>
			<CardContent class="p-5 space-y-3">
				{#if loading}
					{#each [1, 2] as _}<div class="h-16 rounded-xl bg-slate-100 animate-pulse"></div>{/each}
				{:else if challenges.length === 0}
					<p class="text-xs text-slate-500 text-center py-6">
						{isBn ? 'এখনো কোনো সক্রিয় চ্যালেঞ্জ নেই — নতুন মিশন তৈরি করুন' : 'No missions yet — create one to engage customers'}
					</p>
				{:else}
					{#each challenges as ch (ch.id)}
						<div class="rounded-2xl border border-slate-200 p-4 flex items-start justify-between gap-3">
							<div class="space-y-1 min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="font-extrabold text-sm text-slate-900">{ch.title_bn || ch.title}</span>
									<Badge variant="outline" class="text-[10px] uppercase">{ch.type}</Badge>
									<Badge class="{ch.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'} text-[10px]">
										{ch.is_active ? (isBn ? 'সক্রিয়' : 'Active') : (isBn ? 'বন্ধ' : 'Paused')}
									</Badge>
								</div>
								<p class="text-xs text-slate-500">
									Target: <strong>{ch.target_value} {ch.target_action}</strong> · Reward:
									<span class="text-amber-600 font-bold"><Sparkles class="w-3 h-3 inline" /> +{ch.reward_points} pts</span>
								</p>
							</div>
							<div class="flex items-center gap-1 shrink-0">
								<Button variant="ghost" size="icon-sm" onclick={() => openChallengeModal(ch)} class="cursor-pointer">
									<Pencil class="w-3.5 h-3.5" />
								</Button>
								<Button variant="ghost" size="icon-sm" onclick={() => (deleteConfirm = { kind: 'challenge', id: ch.id, label: ch.title })} class="text-rose-600 cursor-pointer">
									<Trash2 class="w-3.5 h-3.5" />
								</Button>
							</div>
						</div>
					{/each}
				{/if}
			</CardContent>
		</Card>
	</div>
</div>

<!-- Tier Upsert Dialog -->
<Dialog.Root open={tierOpen} onOpenChange={(o) => (tierOpen = o)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{editTierId ? (isBn ? 'টায়ার এডিট করুন' : 'Edit Loyalty Tier') : (isBn ? 'নতুন লয়ালটি টায়ার' : 'Create Loyalty Tier')}</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={saveTier} class="space-y-3.5 pt-2">
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">Tier Name *</Label>
					<Input bind:value={tName} required placeholder="Diamond" class="h-9 rounded-xl" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">বাংলা নাম</Label>
					<Input bind:value={tNameBn} placeholder="ডায়মন্ড" class="h-9 rounded-xl" />
				</div>
			</div>
			<div class="grid grid-cols-3 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">Min Points</Label>
					<Input type="number" min="0" bind:value={tMinPts} required class="h-9 rounded-xl" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">Multiplier</Label>
					<Input type="number" min="1" step="0.1" bind:value={tMultiplier} required class="h-9 rounded-xl" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">Sort Order</Label>
					<Input type="number" min="1" bind:value={tOrder} class="h-9 rounded-xl" />
				</div>
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">Benefits (comma separated)</Label>
				<Input bind:value={tBenefitsText} placeholder="Free delivery, Priority support" class="h-9 rounded-xl" />
			</div>
			<Dialog.Footer class="gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (tierOpen = false)} class="rounded-xl text-xs cursor-pointer">Cancel</Button>
				<Button type="submit" disabled={savingTier} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
					{savingTier ? 'Saving...' : 'Save Tier'}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Challenge Upsert Dialog -->
<Dialog.Root open={chOpen} onOpenChange={(o) => (chOpen = o)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{editChId ? (isBn ? 'মিশন আপডেট' : 'Edit Mission') : (isBn ? 'নতুন মিশন তৈরি' : 'Create Gamification Mission')}</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={saveChallenge} class="space-y-3.5 pt-2">
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">Title (EN) *</Label>
					<Input bind:value={cTitle} required placeholder="Weekend 3-Order Streak" class="h-9 rounded-xl" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">Title (BN)</Label>
					<Input bind:value={cTitleBn} placeholder="সাপ্তাহিক ৩ অর্ডার মিশন" class="h-9 rounded-xl" />
				</div>
			</div>
			<div class="space-y-1">
				<Label class="text-xs font-bold">Description</Label>
				<Input bind:value={cDesc} placeholder="Complete orders or check-ins to unlock bonus points" class="h-9 rounded-xl" />
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">Cadence</Label>
					<select bind:value={cType} class="w-full h-9 rounded-xl border border-input bg-background px-3 text-xs">
						<option value="daily">Daily</option>
						<option value="weekly">Weekly</option>
						<option value="monthly">Monthly</option>
						<option value="streak">Streak</option>
						<option value="milestone">Milestone</option>
					</select>
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">Target Action</Label>
					<select bind:value={cAction} class="w-full h-9 rounded-xl border border-input bg-background px-3 text-xs">
						<option value="orders">Orders Placed</option>
						<option value="daily_checkin">Daily Check-In Button</option>
					</select>
				</div>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label class="text-xs font-bold">Target Count</Label>
					<Input type="number" min="1" bind:value={cTarget} required class="h-9 rounded-xl" />
				</div>
				<div class="space-y-1">
					<Label class="text-xs font-bold">Reward Points</Label>
					<Input type="number" min="10" bind:value={cReward} required class="h-9 rounded-xl" />
				</div>
			</div>
			<label class="flex items-center gap-2 text-xs font-semibold cursor-pointer">
				<input type="checkbox" bind:checked={cActive} class="w-4 h-4 accent-[#5B4DFF]" />
				<span>Mission Active</span>
			</label>
			<Dialog.Footer class="gap-2 pt-2">
				<Button type="button" variant="outline" onclick={() => (chOpen = false)} class="rounded-xl text-xs cursor-pointer">Cancel</Button>
				<Button type="submit" disabled={savingCh} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
					{savingCh ? 'Saving...' : 'Save Mission'}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Delete Confirm Dialog -->
<Dialog.Root open={!!deleteConfirm} onOpenChange={(o) => !o && (deleteConfirm = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>Confirm Delete</Dialog.Title>
			<Dialog.Description class="text-xs">
				Delete "{deleteConfirm?.label}"?
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2">
			<Button variant="outline" onclick={() => (deleteConfirm = null)} class="rounded-xl text-xs cursor-pointer">Cancel</Button>
			<Button variant="destructive" onclick={executeDelete} disabled={deleting} class="rounded-xl text-xs font-bold cursor-pointer">
				{deleting ? 'Deleting...' : 'Delete'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
