<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { Users, UserPlus, Trash2, Shield, Edit3, Clock, Crown } from 'lucide-svelte';

	let loading = $state(true);
	let staff = $state<any[]>([]);
	let searchQuery = $state('');
	let togglingId = $state<string | null>(null);

	let canCreate = $derived(merchantStore.hasPermission('staff.create'));
	let canEdit = $derived(merchantStore.hasPermission('staff.edit'));
	let canDelete = $derived(merchantStore.hasPermission('staff.delete'));

	let filteredStaff = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return staff;
		return staff.filter((m: any) => {
			const st = (m.status || (m.is_active ? 'active' : 'suspended')).toLowerCase();
			return (
				(m.user?.full_name ?? '').toLowerCase().includes(q) ||
				(m.user?.name ?? '').toLowerCase().includes(q) ||
				(m.user?.phone ?? m.invited_phone ?? '').toLowerCase().includes(q) ||
				(m.user?.email ?? m.invited_email ?? '').toLowerCase().includes(q) ||
				(m.role ?? '').toLowerCase().includes(q) ||
				st.includes(q)
			);
		});
	});

	const roleLabels: Record<string, { label: string; color: string }> = {
		owner: { label: 'Owner', color: 'bg-purple-100 text-purple-700' },
		manager: { label: 'Manager', color: 'bg-blue-100 text-blue-700' },
		cashier: { label: 'Cashier', color: 'bg-emerald-100 text-emerald-700' },
		kitchen: { label: 'Kitchen / Prep', color: 'bg-amber-100 text-amber-700' },
		pharmacist: { label: 'Pharmacist', color: 'bg-teal-100 text-teal-700' },
		dispense: { label: 'Dispense Staff', color: 'bg-cyan-100 text-cyan-700' },
		packer: { label: 'Packer', color: 'bg-orange-100 text-orange-700' },
		waiter: { label: 'Floor / Waiter', color: 'bg-pink-100 text-pink-700' },
		staff: { label: 'Staff', color: 'bg-muted text-foreground' }
	};

	function countPerms(raw: unknown): number {
		if (Array.isArray(raw)) return raw.length;
		if (typeof raw === 'string' && raw.trim()) {
			try {
				const parsed = JSON.parse(raw);
				return Array.isArray(parsed) ? parsed.length : 0;
			} catch {
				return 0;
			}
		}
		return 0;
	}

	function memberStatus(m: any): 'active' | 'invited' | 'suspended' {
		const s = String(m.status || '').toLowerCase();
		if (s === 'invited' || s === 'suspended' || s === 'active') return s;
		return m.is_active ? 'active' : 'suspended';
	}

	async function loadStaff() {
		loading = true;
		try {
			const res = await api.get<any[]>('/restaurants/my/staff');
			if (res.success) staff = res.data || [];
		} catch (err) {
			toast.error(formatApiError(err, 'Failed to load staff list.'));
		} finally {
			loading = false;
		}
	}

	async function toggleStatus(member: any) {
		if (!canEdit) return;
		const st = memberStatus(member);
		if (st === 'invited') return;
		togglingId = member.id;
		try {
			const nextStatus = st === 'active' ? 'suspended' : 'active';
			const res = await api.put(`/restaurants/my/staff/${member.id}`, {
				role: member.role,
				status: nextStatus,
				is_active: nextStatus === 'active'
			});
			if (res.success) {
				toast.success(nextStatus === 'active' ? 'Staff member activated.' : 'Staff member suspended immediately.');
				await loadStaff();
			} else {
				toast.error(res.error || res.message || 'Could not update staff status.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not update staff status.'));
		} finally {
			togglingId = null;
		}
	}

	async function removeStaff(staffId: string) {
		if (!canDelete) return;
		if (!confirm('Are you sure you want to remove this staff member?')) return;
		try {
			const res = await api.delete(`/restaurants/my/staff/${staffId}`);
			if (res.success) {
				toast.success('Staff member removed.');
				await loadStaff();
			} else {
				toast.error(res.error || res.message || 'Could not remove staff member.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Could not remove staff member.'));
		}
	}

	onMount(() => {
		loadStaff();
	});
</script>

<svelte:head>
	<title>Staff Management - Kazi Merchant</title>
</svelte:head>

<div class="space-y-6">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-foreground">Staff & Access Control</h1>
			<p class="mt-1 text-sm text-muted-foreground">
				Manage store team members, vertical role presets, and granular menu/action permissions.
			</p>
		</div>
		{#if canCreate}
			<a href="/merchant/staff/new">
				<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-primary px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
					<UserPlus class="h-3.5 w-3.5" />
					Add / Invite Staff
				</Button>
			</a>
		{/if}
	</div>

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search staff by name, phone, email, role, or status..."
		compact
		resultCount={filteredStaff.length}
		totalCount={staff.length}
	/>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent"></div>
		</div>
	{:else if staff.length === 0}
		<div class="rounded-2xl border border-border bg-background p-12 text-center space-y-3">
			<Users class="mx-auto h-10 w-10 text-muted-foreground" />
			<p class="text-sm font-medium text-muted-foreground">No staff members added yet.</p>
			{#if canCreate}
				<a href="/merchant/staff/new" class="inline-block">
					<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-primary px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
						<UserPlus class="h-3.5 w-3.5" />
						Add First Staff Member
					</Button>
				</a>
			{/if}
		</div>
	{:else if filteredStaff.length === 0}
		<div class="space-y-3 rounded-2xl border border-dashed border-border p-12 text-center">
			<p class="text-sm text-muted-foreground">No staff members match your search.</p>
			<Button variant="outline" size="sm" onclick={() => (searchQuery = '')} class="cursor-pointer rounded-xl text-xs">
				Clear search
			</Button>
		</div>
	{:else}
		<div class="space-y-3">
			{#each filteredStaff as member (member.id)}
				{@const rl = roleLabels[member.role] || roleLabels.staff}
				{@const st = memberStatus(member)}
				{@const permCount = countPerms(member.permissions)}
				<div class="rounded-2xl border border-border bg-background p-4">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div class="flex items-center gap-3 min-w-0">
							<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full {st === 'invited' ? 'bg-amber-100 text-amber-600' : 'bg-violet-100 text-primary'}">
								{#if member.role === 'owner'}
									<Crown class="h-5 w-5" />
								{:else if st === 'invited'}
									<Clock class="h-5 w-5" />
								{:else}
									<Shield class="h-5 w-5" />
								{/if}
							</div>
							<div class="min-w-0">
								<p class="truncate text-sm font-bold text-foreground">
									{member.user?.full_name || member.user?.name || (st === 'invited' ? 'Pending Invitation' : 'Staff Member')}
								</p>
								<p class="truncate text-[11px] text-muted-foreground">
									{member.user?.phone || member.invited_phone || member.user?.email || member.invited_email || member.user_id}
								</p>
							</div>
						</div>
						<div class="flex flex-wrap items-center gap-2">
							<Badge class="{rl.color} text-[10px] font-bold">{rl.label}</Badge>
							<Badge class="bg-muted text-muted-foreground text-[10px] font-semibold">
								{permCount} perm{permCount === 1 ? '' : 's'}
							</Badge>
							<button
								type="button"
								disabled={togglingId === member.id || !canEdit || st === 'invited'}
								onclick={() => toggleStatus(member)}
								title={st === 'invited' ? 'Awaiting invite acceptance' : st === 'active' ? 'Suspend staff member' : 'Reactivate staff member'}
								class="rounded-full transition-opacity disabled:opacity-60 {canEdit && st !== 'invited' ? 'cursor-pointer' : 'cursor-default'}"
							>
								<Badge
									class="{st === 'active'
										? 'bg-emerald-100 text-emerald-700 hover:bg-emerald-200'
										: st === 'invited'
											? 'bg-amber-100 text-amber-700'
											: 'bg-rose-100 text-rose-700 hover:bg-rose-200'} text-[10px] font-bold capitalize"
								>
									{st}
								</Badge>
							</button>
							{#if canEdit}
								<a
									href="/merchant/staff/{member.id}/edit"
									class="rounded-lg p-1.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
									title="Edit staff permissions"
								>
									<Edit3 class="h-4 w-4" />
								</a>
							{/if}
							{#if canDelete}
								<button
									type="button"
									class="cursor-pointer rounded-lg p-1.5 text-red-500 transition-colors hover:bg-red-50"
									title="Remove staff member"
									onclick={() => removeStaff(member.id)}
								>
									<Trash2 class="h-4 w-4" />
								</button>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
