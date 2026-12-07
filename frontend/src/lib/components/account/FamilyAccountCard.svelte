<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Users,
		UserPlus,
		Shield,
		CheckCircle2,
		Clock,
		Trash2,
		Settings2,
		Wallet
	} from 'lucide-svelte';

	interface FamilyMember {
		id: string;
		user_id: string;
		role: 'adult' | 'teen' | 'child';
		spending_limit_bdt: number;
		spent_bdt: number;
		is_approved: boolean;
		full_name: string;
		phone: string;
		email: string;
		is_me: boolean;
	}

	interface FamilyAccount {
		id: string;
		owner_id: string;
		is_owner: boolean;
		name: string;
		monthly_budget_bdt: number;
		members: FamilyMember[];
		created_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let family = $state<FamilyAccount | null>(null);

	// Setup / Edit Family Modal
	let familyModalOpen = $state(false);
	let savingFamily = $state(false);
	let famName = $state('My Family');
	let famBudget = $state(15000);

	// Invite Member Modal
	let inviteOpen = $state(false);
	let inviting = $state(false);
	let inviteIdentifier = $state('');
	let inviteRole = $state<'adult' | 'teen' | 'child'>('teen');
	let inviteLimit = $state(3000);

	// Edit Member Modal
	let editMember = $state<FamilyMember | null>(null);
	let editRole = $state<'adult' | 'teen' | 'child'>('teen');
	let editLimit = $state(3000);
	let editApproved = $state(true);
	let updatingMember = $state(false);

	// Remove Confirm Dialog
	let removeTarget = $state<FamilyMember | null>(null);
	let removing = $state(false);

	let totalSpent = $derived(
		family?.members?.reduce((acc, m) => acc + Number(m.spent_bdt || 0), 0) || 0
	);

	export async function loadFamily() {
		loading = true;
		try {
			const res = await api.get<FamilyAccount | null>('/family');
			if (res.success) {
				family = res.data || null;
				if (family) {
					famName = family.name;
					famBudget = Number(family.monthly_budget_bdt || 10000);
				}
			}
		} catch {
			toast.error(t('p4_failed_to_load_family_account'));
		} finally {
			loading = false;
		}
	}

	async function saveFamilyAccount(e: SubmitEvent) {
		e.preventDefault();
		if (!famName.trim()) return;
		savingFamily = true;
		try {
			const res = await api.post('/family', {
				name: famName.trim(),
				monthly_budget_bdt: Number(famBudget || 0)
			});
			if (res.success) {
				toast.success(t('p4_family_account_saved'));
				familyModalOpen = false;
				await loadFamily();
			} else {
				toast.error(res.error || (t('p4_failed_to_save_family_account')));
			}
		} finally {
			savingFamily = false;
		}
	}

	async function addMember(e: SubmitEvent) {
		e.preventDefault();
		if (!inviteIdentifier.trim()) return;
		inviting = true;
		try {
			const res = await api.post('/family/members', {
				identifier: inviteIdentifier.trim(),
				role: inviteRole,
				spending_limit_bdt: Number(inviteLimit || 0)
			});
			if (res.success) {
				toast.success(t('p4_member_added_to_family'));
				inviteOpen = false;
				inviteIdentifier = '';
				await loadFamily();
			} else {
				toast.error(res.error || (t('p4_failed_to_add_member')));
			}
		} finally {
			inviting = false;
		}
	}

	function openEditMember(m: FamilyMember) {
		editMember = m;
		editRole = m.role;
		editLimit = Number(m.spending_limit_bdt || 0);
		editApproved = m.is_approved;
	}

	async function saveMemberUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!editMember) return;
		updatingMember = true;
		try {
			const res = await api.put(`/family/members/${editMember.id}`, {
				role: editRole,
				spending_limit_bdt: Number(editLimit || 0),
				is_approved: editApproved
			});
			if (res.success) {
				toast.success(t('p4_parental_controls_updated'));
				editMember = null;
				await loadFamily();
			} else {
				toast.error(res.error || (t('p4_failed_to_update_member')));
			}
		} finally {
			updatingMember = false;
		}
	}

	async function toggleQuickApprove(m: FamilyMember) {
		try {
			const res = await api.put(`/family/members/${m.id}`, {
				role: m.role,
				spending_limit_bdt: Number(m.spending_limit_bdt || 0),
				is_approved: !m.is_approved
			});
			if (res.success) {
				toast.success(
					!m.is_approved
						? (t('p4_p0_approved', { p0: m.full_name }))
						: (t('p4_p0_paused', { p0: m.full_name }))
				);
				await loadFamily();
			}
		} catch {
			toast.error(t('p4_failed_to_update_status_2'));
		}
	}

	async function confirmRemoveMember() {
		if (!removeTarget) return;
		removing = true;
		try {
			const res = await api.delete(`/family/members/${removeTarget.id}`);
			if (res.success) {
				toast.success(t('p4_member_removed'));
				removeTarget = null;
				await loadFamily();
			} else {
				toast.error(res.error || (t('p4_failed_to_remove_member')));
			}
		} finally {
			removing = false;
		}
	}

	function roleLabel(role: string) {
		if (role === 'child') return t('p4_child');
		if (role === 'teen') return t('p4_teen');
		return t('p4_adult');
	}

	onMount(loadFamily);
</script>

{#if loading}
	<Card class="rounded-3xl p-6 space-y-4">
		<div class="h-7 w-52 rounded-xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
		<div class="h-28 rounded-2xl bg-slate-100 dark:bg-slate-800 animate-pulse"></div>
	</Card>
{:else if !family}
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800">
			<CardTitle class="text-base sm:text-lg font-extrabold flex items-center gap-2 text-slate-900 dark:text-white">
				<Users class="w-5 h-5 text-[#00EB79]" />
				{t('p4_family_account_parental_controls')}
			</CardTitle>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				{t('p4_create_a_shared_family_budget_invite')}
			</p>
		</CardHeader>
		<CardContent class="p-6">
			<form onsubmit={saveFamilyAccount} class="max-w-lg space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<Label for="fam-init-name" class="text-xs font-bold">
							{t('p4_family_name')}
						</Label>
						<Input id="fam-init-name" bind:value={famName} required class="h-10 rounded-xl" />
					</div>
					<div class="space-y-1.5">
						<Label for="fam-init-budget" class="text-xs font-bold">
							{t('p4_monthly_budget_bdt')}
						</Label>
						<Input id="fam-init-budget" type="number" min="0" step="100" bind:value={famBudget} required class="h-10 rounded-xl" />
					</div>
				</div>
				<Button
					type="submit"
					disabled={savingFamily}
					class="rounded-xl h-10 px-5 bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] font-bold text-xs gap-1.5 cursor-pointer"
				>
					<Users class="w-4 h-4" />
					{savingFamily ? (t('p4_creating')) : (t('p4_create_family_account'))}
				</Button>
			</form>
		</CardContent>
	</Card>
{:else}
	<Card class="rounded-3xl border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
		<CardHeader class="border-b border-slate-100 dark:border-slate-800 pb-4">
			<div class="flex flex-wrap items-center justify-between gap-3">
				<div>
					<div class="flex items-center gap-2">
						<CardTitle class="text-base sm:text-lg font-extrabold flex items-center gap-2 text-slate-900 dark:text-white">
							<Users class="w-5 h-5 text-[#00EB79]" />
							{family.name}
						</CardTitle>
						<Badge variant="outline" class="text-[11px] font-bold">
							{family.is_owner ? (t('p4_owner')) : (t('p4_member'))}
						</Badge>
					</div>
					<p class="text-xs text-slate-500 mt-1">
						{t('p4_manage_monthly_household_budget_teen_child')}
					</p>
				</div>
				{#if family.is_owner}
					<div class="flex items-center gap-2">
						<Button variant="outline" size="sm" onclick={() => (familyModalOpen = true)} class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
							<Settings2 class="w-3.5 h-3.5" />
							{t('p4_budget')}
						</Button>
						<Button
							size="sm"
							onclick={() => (inviteOpen = true)}
							class="rounded-xl text-xs font-bold bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] gap-1.5 cursor-pointer"
						>
							<UserPlus class="w-3.5 h-3.5" />
							{t('p4_add_member')}
						</Button>
					</div>
				{/if}
			</div>
		</CardHeader>

		<CardContent class="p-5 sm:p-6 space-y-5">
			<!-- Monthly Family Budget Summary -->
			{@const pct = family.monthly_budget_bdt > 0 ? Math.min(100, Math.round((totalSpent / family.monthly_budget_bdt) * 100)) : 0}
			<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60 p-4 space-y-2.5">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
						<Wallet class="w-4 h-4 text-[#00EB79]" />
						{t('p4_monthly_household_usage')}
					</span>
					<span class="text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white">
						{formatPrice(totalSpent)} / {formatPrice(family.monthly_budget_bdt)} ({pct}%)
					</span>
				</div>
				<div class="h-2.5 w-full rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
					<div
						class="h-full rounded-full transition-all {pct >= 90 ? 'bg-rose-500' : 'bg-[#00EB79]'}"
						style="width: {pct}%"
					></div>
				</div>
			</div>

			<!-- Members List -->
			{#if !family.members || family.members.length === 0}
				<div class="rounded-2xl border border-dashed border-slate-200 dark:border-slate-700 p-6 text-center space-y-2">
					<Users class="w-8 h-8 text-slate-400 mx-auto" />
					<p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						{t('p4_no_family_members_added_yet')}
					</p>
					<p class="text-[11px] text-slate-500">
						{t('p4_add_family_members_using_their_registered')}
					</p>
				</div>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 gap-3.5">
					{#each family.members as m (m.id)}
						{@const memPct = m.spending_limit_bdt > 0 ? Math.min(100, Math.round((m.spent_bdt / m.spending_limit_bdt) * 100)) : 0}
						<div class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-3 bg-white dark:bg-slate-950/60">
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<div class="flex items-center gap-2 flex-wrap">
										<p class="text-sm font-extrabold text-slate-900 dark:text-white truncate">{m.full_name}</p>
										{#if m.is_me}
											<Badge class="bg-indigo-100 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300 text-[10px]">
												{t('p4_you')}
											</Badge>
										{/if}
									</div>
									<p class="text-[11px] text-slate-500 truncate">{m.phone || m.email}</p>
								</div>
								<div class="flex items-center gap-1.5 shrink-0">
									<Badge variant="outline" class="text-[10px] font-bold">{roleLabel(m.role)}</Badge>
									{#if m.is_approved}
										<Badge class="bg-emerald-100 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-300 text-[10px] gap-1">
											<CheckCircle2 class="w-3 h-3" />
											{t('p4_active_4')}
										</Badge>
									{:else}
										<Badge class="bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300 text-[10px] gap-1">
											<Clock class="w-3 h-3" />
											{t('p4_paused_2')}
										</Badge>
									{/if}
								</div>
							</div>

							<div class="space-y-1">
								<div class="flex justify-between text-[11px] text-slate-600 dark:text-slate-400">
									<span>{t('p4_spend_limit')}</span>
									<span class="font-bold text-slate-900 dark:text-white">
										{formatPrice(m.spent_bdt)} / {formatPrice(m.spending_limit_bdt)}
									</span>
								</div>
								<div class="h-1.5 w-full rounded-full bg-slate-100 dark:bg-slate-800 overflow-hidden">
									<div class="h-full bg-indigo-500 rounded-full" style="width: {memPct}%"></div>
								</div>
							</div>

							{#if family.is_owner}
								<div class="flex items-center justify-between gap-2 pt-1 border-t border-slate-100 dark:border-slate-800/80">
									<Button
										variant="ghost"
										size="sm"
										onclick={() => toggleQuickApprove(m)}
										class="h-8 px-2.5 text-[11px] font-bold cursor-pointer {m.is_approved ? 'text-amber-600' : 'text-emerald-600'}"
									>
										<Shield class="w-3.5 h-3.5 mr-1" />
										{m.is_approved ? (t('p4_pause_2')) : (t('p4_approve'))}
									</Button>
									<div class="flex items-center gap-1">
										<Button variant="outline" size="sm" onclick={() => openEditMember(m)} class="h-8 px-2.5 rounded-lg text-[11px] font-bold cursor-pointer">
											{t('p4_controls')}
										</Button>
										<Button
											variant="ghost"
											size="icon-sm"
											onclick={() => (removeTarget = m)}
											aria-label="Remove member"
											class="text-rose-600 hover:bg-rose-50 cursor-pointer"
										>
											<Trash2 class="w-3.5 h-3.5" />
										</Button>
									</div>
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
{/if}

<!-- Edit Family Budget Modal -->
<Dialog.Root open={familyModalOpen} onOpenChange={(o) => (familyModalOpen = o)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('p4_family_budget_settings')}</Dialog.Title>
		</Dialog.Header>
		<form onsubmit={saveFamilyAccount} class="space-y-4 pt-2">
			<div class="space-y-1.5">
				<Label class="text-xs font-bold">{t('p4_family_name')}</Label>
				<Input bind:value={famName} required class="h-10 rounded-xl" />
			</div>
			<div class="space-y-1.5">
				<Label class="text-xs font-bold">{t('p4_monthly_budget_bdt')}</Label>
				<Input type="number" min="0" step="100" bind:value={famBudget} required class="h-10 rounded-xl" />
			</div>
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (familyModalOpen = false)} class="rounded-xl text-xs cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button type="submit" disabled={savingFamily} class="rounded-xl text-xs font-bold bg-[#00EB79] text-[#04110D] cursor-pointer">
					{savingFamily ? (t('p4_saving')) : (t('p4_save_4'))}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Invite Family Member Modal -->
<Dialog.Root open={inviteOpen} onOpenChange={(o) => (inviteOpen = o)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('p4_add_family_member')}</Dialog.Title>
			<Dialog.Description class="text-xs">
				{t('p4_enter_the_member_s_registered_kazi')}
			</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={addMember} class="space-y-4 pt-2">
			<div class="space-y-1.5">
				<Label class="text-xs font-bold">{t('p4_phone_or_email')}</Label>
				<Input bind:value={inviteIdentifier} required placeholder="01XXXXXXXXX or user@example.com" class="h-10 rounded-xl" />
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1.5">
					<Label class="text-xs font-bold">{t('p4_member_role')}</Label>
					<select bind:value={inviteRole} class="w-full h-10 rounded-xl border border-input bg-background px-3 text-xs font-medium">
						<option value="adult">{t('p4_adult')}</option>
						<option value="teen">{t('p4_teen_2')}</option>
						<option value="child">{t('p4_child_2')}</option>
					</select>
				</div>
				<div class="space-y-1.5">
					<Label class="text-xs font-bold">{t('p4_monthly_limit_bdt')}</Label>
					<Input type="number" min="0" step="100" bind:value={inviteLimit} required class="h-10 rounded-xl" />
				</div>
			</div>
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (inviteOpen = false)} class="rounded-xl text-xs cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button type="submit" disabled={inviting} class="rounded-xl text-xs font-bold bg-[#00EB79] text-[#04110D] cursor-pointer">
					{inviting ? (t('p4_adding')) : (t('p4_add_member'))}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Edit Member Controls Modal -->
<Dialog.Root open={!!editMember} onOpenChange={(o) => !o && (editMember = null)}>
	<Dialog.Content class="max-w-md rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('p4_edit_parental_controls')}</Dialog.Title>
			<Dialog.Description class="text-xs">{editMember?.full_name} ({editMember?.phone || editMember?.email})</Dialog.Description>
		</Dialog.Header>
		<form onsubmit={saveMemberUpdate} class="space-y-4 pt-2">
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1.5">
					<Label class="text-xs font-bold">{t('p4_role')}</Label>
					<select bind:value={editRole} class="w-full h-10 rounded-xl border border-input bg-background px-3 text-xs font-medium">
						<option value="adult">{t('p4_adult')}</option>
						<option value="teen">{t('p4_teen')}</option>
						<option value="child">{t('p4_child')}</option>
					</select>
				</div>
				<div class="space-y-1.5">
					<Label class="text-xs font-bold">{t('p4_monthly_limit_bdt_2')}</Label>
					<Input type="number" min="0" step="100" bind:value={editLimit} required class="h-10 rounded-xl" />
				</div>
			</div>
			<label class="flex items-center gap-2.5 text-xs font-semibold cursor-pointer">
				<input type="checkbox" bind:checked={editApproved} class="w-4 h-4 accent-[#00EB79]" />
				<span>{t('p4_approved_to_spend_from_family_account')}</span>
			</label>
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (editMember = null)} class="rounded-xl text-xs cursor-pointer">
					{t('p4_cancel')}
				</Button>
				<Button type="submit" disabled={updatingMember} class="rounded-xl text-xs font-bold bg-[#00EB79] text-[#04110D] cursor-pointer">
					{updatingMember ? (t('p4_saving_2')) : (t('p4_save_controls'))}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<!-- Remove Member Confirm Dialog -->
<Dialog.Root open={!!removeTarget} onOpenChange={(o) => !o && (removeTarget = null)}>
	<Dialog.Content class="max-w-sm rounded-3xl">
		<Dialog.Header>
			<Dialog.Title>{t('p4_remove_member')}</Dialog.Title>
			<Dialog.Description class="text-xs pt-1">
				{t('p4_remove_p0_from_your_family_account', { p0: removeTarget?.full_name ?? '' })}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2 pt-2">
			<Button variant="outline" onclick={() => (removeTarget = null)} class="rounded-xl text-xs cursor-pointer">
				{t('p4_cancel_2')}
			</Button>
			<Button variant="destructive" onclick={confirmRemoveMember} disabled={removing} class="rounded-xl text-xs font-bold cursor-pointer">
				{removing ? (t('p4_removing')) : (t('p4_remove'))}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
