<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import { Users, UserPlus, Trash2, Shield, Edit3 } from 'lucide-svelte';

	let loading = $state(true);
	let staff = $state<any[]>([]);
	let searchQuery = $state('');
	let togglingId = $state<string | null>(null);

	let filteredStaff = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return staff;
		return staff.filter(
			(m: any) =>
				(m.user?.full_name ?? '').toLowerCase().includes(q) ||
				(m.user?.name ?? '').toLowerCase().includes(q) ||
				(m.user?.phone ?? '').toLowerCase().includes(q) ||
				(m.user?.email ?? '').toLowerCase().includes(q) ||
				(m.user_id ?? '').toLowerCase().includes(q) ||
				(m.role ?? '').toLowerCase().includes(q) ||
				(m.is_active ? 'active' : 'inactive').includes(q)
		);
	});

	const roleLabels: Record<string, { label: string; color: string }> = {
		owner: { label: 'Owner', color: 'bg-purple-100 text-purple-700' },
		manager: { label: 'Manager', color: 'bg-blue-100 text-blue-700' },
		cashier: { label: 'Cashier', color: 'bg-emerald-100 text-emerald-700' },
		staff: { label: 'Staff', color: 'bg-slate-100 text-slate-700' },
		kitchen: { label: 'Kitchen', color: 'bg-amber-100 text-amber-700' }
	};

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

	async function toggleActive(member: any) {
		togglingId = member.id;
		try {
			const nextActive = !member.is_active;
			const res = await api.put(`/restaurants/my/staff/${member.id}`, {
				role: member.role,
				is_active: nextActive
			});
			if (res.success) {
				toast.success(nextActive ? 'Staff member activated.' : 'Staff member deactivated.');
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
			<h1 class="text-xl font-black text-slate-900">Staff Management</h1>
			<p class="mt-1 text-sm text-slate-500">Manage employee roles, permissions, and access status.</p>
		</div>
		<a href="/merchant/staff/new">
			<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-[#5B4DFF] px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
				<UserPlus class="h-3.5 w-3.5" />
				Add Staff
			</Button>
		</a>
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
			<div class="h-8 w-8 animate-spin rounded-full border-4 border-[#5B4DFF] border-t-transparent"></div>
		</div>
	{:else if staff.length === 0}
		<div class="rounded-2xl border border-slate-200 bg-white p-12 text-center space-y-3">
			<Users class="mx-auto h-10 w-10 text-slate-300" />
			<p class="text-sm font-medium text-slate-500">No staff members added yet.</p>
			<a href="/merchant/staff/new" class="inline-block">
				<Button class="h-9 cursor-pointer gap-1.5 rounded-xl bg-[#5B4DFF] px-4 text-xs font-bold text-white hover:bg-[#4F3FE6]">
					<UserPlus class="h-3.5 w-3.5" />
					Add First Staff Member
				</Button>
			</a>
		</div>
	{:else if filteredStaff.length === 0}
		<div class="space-y-3 rounded-2xl border border-dashed border-slate-300 p-12 text-center">
			<p class="text-sm text-slate-500">No staff members match your search.</p>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (searchQuery = '')}
				class="cursor-pointer rounded-xl text-xs"
			>
				Clear search
			</Button>
		</div>
	{:else}
		<div class="space-y-3">
			{#each filteredStaff as member (member.id)}
				{@const rl = roleLabels[member.role] || roleLabels.staff}
				<div class="rounded-2xl border border-slate-200 bg-white p-4">
					<div class="flex flex-wrap items-center justify-between gap-3">
						<div class="flex items-center gap-3 min-w-0">
							<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-violet-100">
								<Shield class="h-5 w-5 text-[#5B4DFF]" />
							</div>
							<div class="min-w-0">
								<p class="truncate text-sm font-bold text-slate-900">
									{member.user?.full_name || member.user?.name || 'User'}
								</p>
								<p class="truncate text-[11px] text-slate-500">
									{member.user?.phone || member.user?.email || member.user_id}
								</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<Badge class="{rl.color} text-[10px] font-bold">
								{rl.label}
							</Badge>
							<button
								type="button"
								disabled={togglingId === member.id}
								onclick={() => toggleActive(member)}
								title={member.is_active ? 'Deactivate staff member' : 'Activate staff member'}
								class="cursor-pointer rounded-full transition-opacity disabled:opacity-50"
							>
								<Badge
									class="{member.is_active
										? 'bg-emerald-100 text-emerald-700 hover:bg-emerald-200'
										: 'bg-slate-100 text-slate-500 hover:bg-slate-200'} text-[10px]"
								>
									{member.is_active ? 'Active' : 'Inactive'}
								</Badge>
							</button>
							<a
								href="/merchant/staff/{member.id}/edit"
								class="rounded-lg p-1.5 text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-800"
								title="Edit staff member"
							>
								<Edit3 class="h-4 w-4" />
							</a>
							<button
								type="button"
								class="cursor-pointer rounded-lg p-1.5 text-red-500 transition-colors hover:bg-red-50"
								title="Remove staff member"
								onclick={() => removeStaff(member.id)}
							>
								<Trash2 class="h-4 w-4" />
							</button>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
