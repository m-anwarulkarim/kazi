<script lang="ts">
	import type { Snippet } from 'svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import {
		MERCHANT_PERMISSION_MODULES,
		detectMerchantVertical,
		getMerchantRolePresets,
		type MerchantPermissionModule
	} from '$lib/rbac/merchant-permissions';
	import { ALL_ACTIONS, hasPermission, type PermissionAction } from '$lib/rbac/matcher';
	import {
		Briefcase,
		Check,
		KeyRound,
		Lock,
		Mail,
		Phone,
		Shield,
		User,
		Sparkles
	} from 'lucide-svelte';

	export interface StaffFormPayload {
		user_id: string;
		email?: string;
		phone?: string;
		role: string;
		permissions: string[];
		is_active: boolean;
		status: 'active' | 'invited' | 'suspended';
	}

	export interface StaffInitialData {
		user_id?: string;
		displayName?: string;
		email?: string;
		phone?: string;
		role?: string;
		permissions?: string[];
		is_active?: boolean;
		status?: 'active' | 'invited' | 'suspended';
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

	let vertical = $derived(
		detectMerchantVertical(merchantStore.merchant?.business_type, merchantStore.serviceSlugs)
	);
	let rolePresets = $derived(
		getMerchantRolePresets(merchantStore.merchant?.business_type, merchantStore.serviceSlugs)
	);

	// Filter permission modules to the store's vertical
	let visibleModules = $derived(
		MERCHANT_PERMISSION_MODULES.filter((m) => !m.verticals || m.verticals.includes(vertical))
	);

	let groupedModules = $derived.by(() => {
		const map = new Map<string, MerchantPermissionModule[]>();
		for (const mod of visibleModules) {
			const list = map.get(mod.group) ?? [];
			list.push(mod);
			map.set(mod.group, list);
		}
		return Array.from(map.entries());
	});

	let identifier = $state(initial.user_id || initial.email || initial.phone || '');
	let role = $state(initial.role || 'cashier');
	let permissions = $state<string[]>(
		Array.isArray(initial.permissions) && initial.permissions.length > 0
			? [...initial.permissions]
			: []
	);
	let status = $state<'active' | 'invited' | 'suspended'>(
		initial.status ?? (initial.is_active === false ? 'suspended' : 'active')
	);
	let initializedDefaults = $state(false);

	$effect(() => {
		if (mode === 'create' && !initializedDefaults && rolePresets.length > 0) {
			initializedDefaults = true;
			const first = rolePresets.find((p) => p.role === role) ?? rolePresets[0];
			if (first) {
				role = first.role;
				permissions = filterPermittedByActor(first.permissions);
			}
		}
	});

	function filterPermittedByActor(perms: string[]): string[] {
		if (merchantStore.isOwner) return [...perms];
		return perms.filter((p) => merchantStore.hasPermission(p));
	}

	function selectPreset(presetRole: string, presetPerms: string[]) {
		role = presetRole;
		permissions = filterPermittedByActor(presetPerms);
	}

	function isPermChecked(modKey: string, action: PermissionAction): boolean {
		return hasPermission(permissions, `${modKey}.${action}`);
	}

	function canActorGrant(modKey: string, action: PermissionAction): boolean {
		if (merchantStore.isOwner) return true;
		return merchantStore.hasPermission(`${modKey}.${action}`);
	}

	function togglePerm(mod: MerchantPermissionModule, action: PermissionAction) {
		if (!canActorGrant(mod.key, action)) return;
		const key = `${mod.key}.${action}`;
		const currentlyOn = isPermChecked(mod.key, action);

		// Expand wildcard for this module if present before toggling individual action
		let next = permissions.filter((p) => p !== '*' && p !== `${mod.key}.*`);
		if (permissions.includes('*') || permissions.includes(`${mod.key}.*`)) {
			for (const a of mod.actions) {
				const k = `${mod.key}.${a}`;
				if (!next.includes(k)) next.push(k);
			}
		}

		if (currentlyOn) {
			next = next.filter((p) => p !== key);
		} else {
			if (!next.includes(key)) next.push(key);
			// Automatically grant .view when granting create/edit/delete/approve
			if (action !== 'view' && mod.actions.includes('view') && !next.includes(`${mod.key}.view`)) {
				if (canActorGrant(mod.key, 'view')) next.push(`${mod.key}.view`);
			}
		}
		permissions = Array.from(new Set(next));
	}

	function toggleRowAll(mod: MerchantPermissionModule) {
		const grantable = mod.actions.filter((a) => canActorGrant(mod.key, a));
		if (!grantable.length) return;
		const allOn = grantable.every((a) => isPermChecked(mod.key, a));
		let next = permissions.filter(
			(p) => p !== `${mod.key}.*` && !mod.actions.some((a) => p === `${mod.key}.${a}`)
		);
		if (!allOn) {
			for (const a of grantable) {
				next.push(`${mod.key}.${a}`);
			}
		}
		permissions = Array.from(new Set(next));
	}

	function handleSubmit() {
		const cleanId = identifier.trim();
		const isEmail = cleanId.includes('@');
		onsubmit({
			user_id: cleanId,
			email: isEmail ? cleanId : undefined,
			phone: !isEmail ? cleanId : undefined,
			role,
			permissions,
			is_active: status === 'active',
			status
		});
	}

	const ACTION_LABELS: Record<PermissionAction, string> = {
		view: 'View',
		create: 'Create',
		edit: 'Edit',
		delete: 'Delete',
		approve: 'Approve',
		manage_panel: 'Merchant Panel'
	};
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Add / Invite Staff Member' : `Edit ${initial.displayName || 'Staff Member'}`}
	subtitle={mode === 'create'
		? 'Add a registered user or invite a new team member by email/phone with granular menu & action permissions.'
		: 'Update staff role, status, and granular menu/action access.'}
	backHref="/merchant/staff"
	backLabel="Back to Staff"
	submitLabel={mode === 'create' ? 'Save Staff Member' : 'Save Changes'}
	{saving}
	onsubmit={handleSubmit}
	{headerActions}
>
	{#snippet main()}
	<div class="space-y-6">
		<!-- 1. Staff Identity -->
		<section class="rounded-2xl border border-border bg-background p-5 space-y-4">
			<div class="flex items-center gap-2.5">
				<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-violet-100 text-primary">
					<User class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-foreground">Team Member Account</h2>
					<p class="text-xs text-muted-foreground">
						{#if mode === 'create'}
							Enter a phone number, email, or User ID. Unregistered emails/phones automatically receive a secure invite link.
						{:else}
							Linked account details and current access status.
						{/if}
					</p>
				</div>
			</div>

			{#if mode === 'create'}
				<div class="space-y-1.5">
					<label for="staff-identifier" class="block text-xs font-bold text-foreground">
						Email, Phone Number, or User ID <span class="text-rose-500">*</span>
					</label>
					<input
						id="staff-identifier"
						type="text"
						bind:value={identifier}
						required
						placeholder={`e.g. cashier@store.com or ${getCountryPlaceholders(country.code, country.current).phone}`}
						class="w-full rounded-xl border border-border bg-muted/60 px-3.5 py-2.5 text-sm text-foreground outline-none focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
					/>
				</div>
			{:else}
				<div class="grid gap-3 sm:grid-cols-3 rounded-xl bg-muted p-3.5 text-xs">
					<div class="flex items-center gap-2 text-foreground">
						<User class="h-3.5 w-3.5 text-muted-foreground" />
						<span class="font-bold truncate">{initial.displayName || 'Pending Invite'}</span>
					</div>
					<div class="flex items-center gap-2 text-muted-foreground">
						<Mail class="h-3.5 w-3.5 text-muted-foreground" />
						<span class="truncate">{initial.email || '—'}</span>
					</div>
					<div class="flex items-center gap-2 text-muted-foreground">
						<Phone class="h-3.5 w-3.5 text-muted-foreground" />
						<span class="truncate">{initial.phone || '—'}</span>
					</div>
				</div>

				<div class="flex flex-wrap items-center gap-2 pt-1">
					<span class="text-xs font-bold text-foreground mr-2">Access Status:</span>
					{#each (['active', 'suspended'] as const) as st}
						<button
							type="button"
							onclick={() => (status = st)}
							class="cursor-pointer rounded-xl px-3.5 py-1.5 text-xs font-bold border transition-all {status === st
								? st === 'active'
									? 'border-emerald-500 bg-emerald-50 text-emerald-700'
									: 'border-rose-500 bg-rose-50 text-rose-700'
								: 'border-border bg-background text-muted-foreground hover:bg-muted'}"
						>
							{st === 'active' ? 'Active' : 'Suspended'}
						</button>
					{/each}
				</div>
			{/if}
		</section>

		<!-- 2. Vertical-Aware Role Presets -->
		<section class="rounded-2xl border border-border bg-background p-5 space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-indigo-100 text-indigo-600">
						<Briefcase class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-foreground">Role Template</h2>
						<p class="text-xs text-muted-foreground">
							Presets tailored for your <span class="font-bold capitalize text-foreground">{vertical}</span> store. Clicking a preset pre-fills the permission matrix below.
						</p>
					</div>
				</div>
				<Badge class="bg-violet-50 text-primary border border-violet-200 text-[10px] font-bold uppercase">
					<Sparkles class="h-3 w-3 mr-1" />
					{vertical} presets
				</Badge>
			</div>

			<div class="grid gap-3 sm:grid-cols-2">
				{#each rolePresets as preset (preset.role)}
					{@const active = role === preset.role}
					<button
						type="button"
						onclick={() => selectPreset(preset.role, preset.permissions)}
						class="cursor-pointer rounded-xl border p-3.5 text-left transition-all {active
							? 'border-primary bg-violet-50/50 ring-2 ring-primary/15'
							: 'border-border bg-background hover:border-border'}"
					>
						<div class="flex items-center justify-between gap-2">
							<span class="text-xs font-black text-foreground">{preset.label}</span>
							{#if active}
								<span class="flex h-5 w-5 items-center justify-center rounded-full bg-primary text-white">
									<Check class="h-3 w-3" />
								</span>
							{/if}
						</div>
						<p class="mt-1 text-[11px] leading-relaxed text-muted-foreground">{preset.description}</p>
					</button>
				{/each}
			</div>
		</section>

		<!-- 3. Granular Menu & Action Permission Matrix -->
		<section class="rounded-2xl border border-border bg-background p-5 space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-100 text-emerald-700">
						<KeyRound class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-foreground">Sidebar Menu & Action Permissions</h2>
						<p class="text-xs text-muted-foreground">
							Control exactly which menus are visible and which actions this staff member can perform.
						</p>
					</div>
				</div>
				<Badge class="bg-muted text-foreground text-[11px] font-bold">
					<Shield class="h-3 w-3 mr-1" />
					{permissions.length} permission{permissions.length === 1 ? '' : 's'}
				</Badge>
			</div>

			<div class="overflow-x-auto rounded-xl border border-border">
				<table class="w-full text-left text-xs">
					<thead class="bg-muted text-[11px] font-bold uppercase tracking-wide text-muted-foreground border-b border-border">
						<tr>
							<th class="px-3.5 py-2.5">Menu / Module</th>
							{#each ALL_ACTIONS as act}
								<th class="px-2 py-2.5 text-center w-16">{ACTION_LABELS[act]}</th>
							{/each}
							<th class="px-3 py-2.5 text-right w-16">All</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-border">
						{#each groupedModules as [groupName, mods]}
							<tr class="bg-muted/70">
								<td colspan={ALL_ACTIONS.length + 2} class="px-3.5 py-1.5 text-[10px] font-black uppercase tracking-wider text-muted-foreground">
									{groupName}
								</td>
							</tr>
							{#each mods as mod (mod.key)}
								{@const rowAllOn = mod.actions
									.filter((a) => canActorGrant(mod.key, a))
									.every((a) => isPermChecked(mod.key, a))}
								<tr class="hover:bg-muted/50">
									<td class="px-3.5 py-2.5 font-semibold text-foreground">{mod.label}</td>
									{#each ALL_ACTIONS as act}
										<td class="px-2 py-2.5 text-center">
											{#if mod.actions.includes(act)}
												{@const checked = isPermChecked(mod.key, act)}
												{@const allowed = canActorGrant(mod.key, act)}
												<button
													type="button"
													disabled={!allowed}
													onclick={() => togglePerm(mod, act)}
													title={!allowed ? 'You cannot grant a permission you do not hold' : `${mod.label}: ${act}`}
													class="inline-flex h-5 w-5 items-center justify-center rounded-md border transition-colors {checked
														? 'border-primary bg-primary text-white'
														: 'border-border bg-background text-transparent hover:border-border'} {!allowed
														? 'opacity-40 cursor-not-allowed'
														: 'cursor-pointer'}"
												>
													{#if !allowed}
														<Lock class="h-3 w-3 text-muted-foreground" />
													{:else}
														<Check class="h-3 w-3" />
													{/if}
												</button>
											{:else}
												<span class="text-muted-foreground">—</span>
											{/if}
										</td>
									{/each}
									<td class="px-3 py-2.5 text-right">
										<button
											type="button"
											onclick={() => toggleRowAll(mod)}
											class="cursor-pointer rounded-md px-2 py-0.5 text-[10px] font-bold transition-colors {rowAllOn
												? 'bg-violet-100 text-primary'
												: 'bg-muted text-muted-foreground hover:bg-muted'}"
										>
											{rowAllOn ? 'Clear' : 'All'}
										</button>
									</td>
								</tr>
							{/each}
						{/each}
					</tbody>
				</table>
			</div>
		</section>
	</div>
	{/snippet}
</EntityFormLayout>
