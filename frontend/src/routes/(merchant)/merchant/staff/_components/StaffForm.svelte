<script lang="ts">
	import type { Snippet } from 'svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import {
		Briefcase,
		Check,
		ChefHat,
		CreditCard,
		KeyRound,
		Mail,
		Phone,
		Shield,
		User,
		UserCheck
	} from 'lucide-svelte';

	export interface StaffFormPayload {
		user_id: string;
		role: string;
		permissions: string[];
		is_active: boolean;
	}

	export interface StaffInitialData {
		user_id?: string;
		displayName?: string;
		email?: string;
		phone?: string;
		role?: string;
		permissions?: string[];
		is_active?: boolean;
	}

	let {
		mode = 'create',
		initial = {},
		saving = false,
		headerActions,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: StaffInitialData;
		saving?: boolean;
		headerActions?: Snippet;
		onsubmit: (payload: StaffFormPayload) => void | Promise<void>;
	} = $props();

	const ROLE_OPTIONS = [
		{
			value: 'manager',
			label: 'Manager',
			description: 'Oversees daily operations, menu updates, promotions, and team members.',
			icon: Briefcase,
			badgeClass: 'bg-blue-100 text-blue-700',
			defaultPermissions: [
				'orders:manage',
				'menu:manage',
				'inventory:manage',
				'pos:access',
				'promotions:manage',
				'analytics:view',
				'staff:manage'
			]
		},
		{
			value: 'cashier',
			label: 'Cashier',
			description: 'Handles POS checkout, payments, receipts, and incoming order status.',
			icon: CreditCard,
			badgeClass: 'bg-emerald-100 text-emerald-700',
			defaultPermissions: ['orders:manage', 'pos:access']
		},
		{
			value: 'staff',
			label: 'Staff',
			description: 'General team member for order handling and floor or counter support.',
			icon: UserCheck,
			badgeClass: 'bg-slate-100 text-slate-700',
			defaultPermissions: ['orders:manage']
		},
		{
			value: 'kitchen',
			label: merchantStore.terminology.opsStaffRoleLabel,
			description: merchantStore.isFoodStore
				? 'Views kitchen display tickets and updates order preparation progress.'
				: 'Views incoming order queue, packs items, and marks orders ready for pickup.',
			icon: ChefHat,
			badgeClass: 'bg-amber-100 text-amber-700',
			defaultPermissions: ['orders:manage', 'kitchen:display']
		}
	] as const;

	const PERMISSION_OPTIONS = [
		{
			key: 'orders:manage',
			label: 'Manage Orders',
			description: 'Accept, prepare, update status, and complete customer orders.'
		},
		{
			key: 'menu:manage',
			label: 'Manage Menu & Catalog',
			description: 'Create and edit products, categories, pricing, and availability.'
		},
		{
			key: 'inventory:manage',
			label: 'Manage Inventory',
			description: 'Track stock levels, restocks, and out-of-stock toggles.'
		},
		{
			key: 'pos:access',
			label: 'POS & Billing',
			description: 'Create walk-in orders, process payments, and print receipts.'
		},
		{
			key: 'kitchen:display',
			label: merchantStore.isFoodStore ? 'Kitchen Display' : 'Live Order Queue',
			description: merchantStore.isFoodStore
				? 'Access live kitchen queue and mark items ready.'
				: 'Access live fulfillment queue and mark orders packed & ready.'
		},
		{
			key: 'promotions:manage',
			label: 'Manage Promotions',
			description: 'Create and edit discounts, coupons, and promotional campaigns.'
		},
		{
			key: 'analytics:view',
			label: 'View Analytics',
			description: 'Inspect sales summaries, reports, and store performance.'
		},
		{
			key: 'staff:manage',
			label: 'Manage Staff',
			description: 'Invite team members and adjust staff roles or access.'
		}
	] as const;

	let userId = $state(initial.user_id ?? '');
	let role = $state(initial.role || 'staff');
	let permissions = $state<string[]>(
		Array.isArray(initial.permissions) ? [...initial.permissions] : []
	);
	let isActive = $state(initial.is_active ?? true);

	const selectedRoleMeta = $derived(
		ROLE_OPTIONS.find((r) => r.value === role) ?? {
			value: role,
			label: role.charAt(0).toUpperCase() + role.slice(1),
			description: 'Custom staff role.',
			icon: Shield,
			badgeClass: 'bg-purple-100 text-purple-700',
			defaultPermissions: [] as readonly string[]
		}
	);

	function selectRole(nextRole: string) {
		role = nextRole;
		if (mode === 'create' && permissions.length === 0) {
			const meta = ROLE_OPTIONS.find((r) => r.value === nextRole);
			if (meta) {
				permissions = [...meta.defaultPermissions];
			}
		}
	}

	function applyRoleDefaults() {
		const meta = ROLE_OPTIONS.find((r) => r.value === role);
		if (meta) {
			permissions = [...meta.defaultPermissions];
		}
	}

	function togglePermission(key: string) {
		if (permissions.includes(key)) {
			permissions = permissions.filter((p) => p !== key);
		} else {
			permissions = [...permissions, key];
		}
	}

	function selectAllPermissions() {
		permissions = PERMISSION_OPTIONS.map((p) => p.key);
	}

	function clearAllPermissions() {
		permissions = [];
	}

	async function handleSubmit() {
		await onsubmit({
			user_id: userId.trim(),
			role,
			permissions,
			is_active: isActive
		});
	}
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Add Staff Member' : 'Edit Staff Member'}
	subtitle={mode === 'create'
		? 'Invite a registered Kazi user and assign their store role and permissions.'
		: 'Update role assignment, permissions, and active status for this team member.'}
	backHref="/merchant/staff"
	backLabel="Back to Staff"
	submitLabel={mode === 'create' ? 'Add Staff Member' : 'Save Changes'}
	{saving}
	disabled={mode === 'create' && !userId.trim()}
	formId="staff-entity-form"
	onsubmit={handleSubmit}
	{headerActions}
>
	{#snippet main()}
		<!-- Account / Identity Card -->
		<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
					<User class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900">
						{mode === 'create' ? 'Staff Account Lookup' : 'Staff Member Details'}
					</h2>
					<p class="text-xs text-slate-500">
						{mode === 'create'
							? 'Enter an existing user phone number, email address, or user ID.'
							: 'Account information linked to this staff record.'}
					</p>
				</div>
			</div>

			{#if mode === 'create'}
				<div class="space-y-1.5">
					<label for="staff-user-id" class="block text-xs font-bold text-slate-700">
						Phone Number, Email, or User ID <span class="text-rose-500">*</span>
					</label>
					<input
						id="staff-user-id"
						type="text"
						required
						bind:value={userId}
						placeholder="e.g. +8801712345678 or staff@example.com"
						class="w-full rounded-xl border border-slate-200 bg-slate-50/50 px-3.5 py-2.5 text-sm font-medium text-slate-900 outline-none transition-all focus:border-[#5B4DFF] focus:bg-white focus:ring-2 focus:ring-[#5B4DFF]/15"
					/>
					<p class="text-[11px] text-slate-500">
						The person must already have a Kazi account registered with this phone number or email.
					</p>
				</div>
			{:else}
				<div class="flex flex-wrap items-center gap-4 rounded-xl border border-slate-100 bg-slate-50/70 p-4">
					<div class="flex h-12 w-12 items-center justify-center rounded-full bg-violet-100 text-[#5B4DFF]">
						<Shield class="h-6 w-6" />
					</div>
					<div class="min-w-0 flex-1 space-y-1">
						<p class="truncate text-sm font-bold text-slate-900">
							{initial.displayName || 'Staff Member'}
						</p>
						<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500">
							{#if initial.phone}
								<span class="inline-flex items-center gap-1">
									<Phone class="h-3.5 w-3.5 text-slate-400" />
									{initial.phone}
								</span>
							{/if}
							{#if initial.email}
								<span class="inline-flex items-center gap-1">
									<Mail class="h-3.5 w-3.5 text-slate-400" />
									{initial.email}
								</span>
							{/if}
							{#if !initial.phone && !initial.email && initial.user_id}
								<span class="font-mono text-[11px] text-slate-500">{initial.user_id}</span>
							{/if}
						</div>
					</div>
				</div>
			{/if}
		</div>

		<!-- Role Assignment Card -->
		<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between gap-2 border-b border-slate-100 pb-3">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
						<Shield class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-slate-900">Role Assignment</h2>
						<p class="text-xs text-slate-500">Select the primary operational role for this staff member.</p>
					</div>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
				{#each ROLE_OPTIONS as opt (opt.value)}
					{@const Icon = opt.icon}
					{@const selected = role === opt.value}
					<button
						type="button"
						onclick={() => selectRole(opt.value)}
						class="flex cursor-pointer flex-col gap-2 rounded-2xl border p-4 text-left transition-all {selected
							? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-1 ring-[#5B4DFF]'
							: 'border-slate-200 bg-slate-50/40 hover:border-slate-300 hover:bg-slate-50'}"
					>
						<div class="flex items-center justify-between gap-2">
							<div class="flex items-center gap-2">
								<div
									class="flex h-8 w-8 items-center justify-center rounded-lg {selected
										? 'bg-[#5B4DFF] text-white'
										: 'bg-white text-slate-600 border border-slate-200'}"
								>
									<Icon class="h-4 w-4" />
								</div>
								<span class="text-sm font-bold text-slate-900">{opt.label}</span>
							</div>
							{#if selected}
								<span class="flex h-5 w-5 items-center justify-center rounded-full bg-[#5B4DFF] text-white">
									<Check class="h-3 w-3" />
								</span>
							{/if}
						</div>
						<p class="text-xs leading-relaxed text-slate-500">{opt.description}</p>
					</button>
				{/each}
			</div>
		</div>

		<!-- Permissions Card -->
		<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
						<KeyRound class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-slate-900">Permissions</h2>
						<p class="text-xs text-slate-500">Fine-tune which merchant tools this staff member can access.</p>
					</div>
				</div>
				<div class="flex items-center gap-2 text-xs font-semibold">
					<button
						type="button"
						onclick={applyRoleDefaults}
						class="cursor-pointer rounded-lg px-2.5 py-1 text-[#5B4DFF] transition-colors hover:bg-[#5B4DFF]/10"
					>
						Role Defaults
					</button>
					<button
						type="button"
						onclick={selectAllPermissions}
						class="cursor-pointer rounded-lg px-2.5 py-1 text-slate-600 transition-colors hover:bg-slate-100"
					>
						Select All
					</button>
					<button
						type="button"
						onclick={clearAllPermissions}
						class="cursor-pointer rounded-lg px-2.5 py-1 text-slate-500 transition-colors hover:bg-slate-100"
					>
						Clear
					</button>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
				{#each PERMISSION_OPTIONS as perm (perm.key)}
					{@const checked = permissions.includes(perm.key)}
					<label
						class="flex cursor-pointer items-start gap-3 rounded-xl border p-3 transition-all {checked
							? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/5'
							: 'border-slate-200/80 bg-white hover:border-slate-300'}"
					>
						<input
							type="checkbox"
							checked={checked}
							onchange={() => togglePermission(perm.key)}
							class="mt-0.5 h-4 w-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]"
						/>
						<div class="min-w-0">
							<p class="text-xs font-bold text-slate-800">{perm.label}</p>
							<p class="mt-0.5 text-[11px] leading-snug text-slate-500">{perm.description}</p>
						</div>
					</label>
				{/each}
			</div>
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Active Status Card -->
		<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs space-y-4">
			<h3 class="text-sm font-bold text-slate-900">Access Status</h3>
			<label class="flex cursor-pointer items-center justify-between gap-3 rounded-xl border border-slate-200 bg-slate-50/70 p-3.5">
				<div>
					<p class="text-xs font-bold text-slate-800">Active Member</p>
					<p class="text-[11px] text-slate-500">
						{isActive
							? 'Can sign in and access assigned merchant tools.'
							: 'Access is suspended until re-enabled.'}
					</p>
				</div>
				<input
					type="checkbox"
					bind:checked={isActive}
					disabled={mode === 'create'}
					class="h-4 w-4 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF] disabled:opacity-60"
				/>
			</label>
			{#if mode === 'create'}
				<p class="text-[11px] text-slate-500">
					Newly added staff members are enabled immediately. You can suspend access anytime from Edit Staff.
				</p>
			{/if}
		</div>

		<!-- Summary Card -->
		<div class="rounded-2xl border border-slate-200 bg-white p-5 shadow-2xs space-y-3">
			<h3 class="text-sm font-bold text-slate-900">Assignment Summary</h3>
			<div class="space-y-2.5 text-xs">
				<div class="flex items-center justify-between">
					<span class="text-slate-500">Role</span>
					<Badge class="{selectedRoleMeta.badgeClass} text-[11px] font-bold">
						{selectedRoleMeta.label}
					</Badge>
				</div>
				<div class="flex items-center justify-between">
					<span class="text-slate-500">Status</span>
					<Badge class="{isActive ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-500'} text-[11px] font-bold">
						{isActive ? 'Active' : 'Inactive'}
					</Badge>
				</div>
				<div class="flex items-center justify-between">
					<span class="text-slate-500">Permissions</span>
					<span class="font-bold text-slate-900">{permissions.length} of {PERMISSION_OPTIONS.length}</span>
				</div>
			</div>
		</div>
	{/snippet}
</EntityFormLayout>
