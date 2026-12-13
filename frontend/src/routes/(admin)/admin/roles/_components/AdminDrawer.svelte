<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { normalizePhone, looksLikeEmail, passwordStrength } from '$lib/auth/phone';
	import {
		X, Check, Copy, Globe2, Shield, Crown, Eye, EyeOff, Lock
	} from 'lucide-svelte';
	import MenuAccessPicker from './MenuAccessPicker.svelte';

	export interface AdminRoleOption {
		id: string;
		name: string;
		display_name: string;
		permissions: string[];
	}

	export interface EditableAdminUser {
		id: string;
		full_name: string;
		email: string;
		phone: string;
		role: string;
		status: string;
		role_id?: string | null;
		role_ids?: string[];
		direct_permissions?: string[];
		denied_permissions?: string[];
		scoped_country_ids?: string[];
		is_global_scope?: boolean;
	}

	interface CountryOption {
		id: string;
		code: string;
		name: string;
	}

	interface Props {
		open: boolean;
		roles: AdminRoleOption[];
		editTarget?: EditableAdminUser | null;
		onclose: () => void;
		onsaved: () => void;
	}

	let { open, roles, editTarget = null, onclose, onsaved }: Props = $props();

	let isEdit = $derived(Boolean(editTarget));
	let isSelf = $derived(Boolean(editTarget && auth.user?.id === editTarget.id));

	let submitting = $state(false);
	let revealPassword = $state(false);
	let countries = $state<CountryOption[]>([]);

	// Form state
	let fullName = $state('');
	let email = $state('');
	let phone = $state('');
	let userRole = $state<'admin' | 'super_admin'>('admin');
	let status = $state<'active' | 'suspended'>('active');
	let inviteMode = $state<'set_now' | 'generate'>('generate');
	let password = $state('');
	let forceChange = $state(true);
	let selectedRoleIds = $state<string[]>([]);
	let directPermissions = $state<string[]>([]);
	let isGlobalScope = $state(true);
	let scopedCountryIds = $state<string[]>([]);

	// Created result
	let result = $state<{ email: string; password?: string } | null>(null);

	onMount(async () => {
		try {
			const res = await api.get<CountryOption[]>('/admin/countries');
			if (res.success && Array.isArray(res.data)) {
				countries = res.data;
			}
		} catch {
			// Optional country list
		}
	});

	$effect(() => {
		if (!open) return;
		result = null;
		submitting = false;
		revealPassword = false;
		if (editTarget) {
			fullName = editTarget.full_name ?? '';
			email = editTarget.email ?? '';
			phone = editTarget.phone ?? '';
			userRole = editTarget.role === 'super_admin' ? 'super_admin' : 'admin';
			status = editTarget.status === 'suspended' ? 'suspended' : 'active';
			selectedRoleIds = Array.isArray(editTarget.role_ids) && editTarget.role_ids.length
				? [...editTarget.role_ids]
				: editTarget.role_id
					? [editTarget.role_id]
					: [];
			directPermissions = Array.isArray(editTarget.direct_permissions)
				? [...editTarget.direct_permissions]
				: [];
			scopedCountryIds = Array.isArray(editTarget.scoped_country_ids)
				? [...editTarget.scoped_country_ids]
				: [];
			isGlobalScope = editTarget.role === 'super_admin' || (editTarget.is_global_scope ?? scopedCountryIds.length === 0);
		} else {
			fullName = '';
			email = '';
			phone = '';
			userRole = 'admin';
			status = 'active';
			inviteMode = 'generate';
			password = '';
			forceChange = true;
			selectedRoleIds = [];
			directPermissions = [];
			isGlobalScope = true;
			scopedCountryIds = [];
		}
	});

	function toggleRole(rid: string) {
		if (selectedRoleIds.includes(rid)) {
			selectedRoleIds = selectedRoleIds.filter((id) => id !== rid);
		} else {
			selectedRoleIds = [...selectedRoleIds, rid];
		}
	}

	function toggleCountry(cid: string) {
		if (scopedCountryIds.includes(cid)) {
			scopedCountryIds = scopedCountryIds.filter((id) => id !== cid);
		} else {
			scopedCountryIds = [...scopedCountryIds, cid];
		}
	}

	async function submit() {
		if (fullName.trim().length < 2) return toast.error('Full name is required');
		if (!isEdit) {
			if (!looksLikeEmail(email)) return toast.error('Valid email is required');
			if (normalizePhone(phone) === null) return toast.error('Valid phone number is required');
			if (inviteMode === 'set_now' && (password.length < 8 || passwordStrength(password) < 2)) {
				return toast.error('Password must be at least 8 characters with mixed casing or numbers');
			}
		}
		if (userRole !== 'super_admin' && selectedRoleIds.length === 0 && directPermissions.length === 0) {
			return toast.error('Assign at least one RBAC role or granular menu permission');
		}
		if (userRole !== 'super_admin' && !isGlobalScope && scopedCountryIds.length === 0) {
			return toast.error('Select at least one country or switch to Global Scope');
		}

		submitting = true;
		try {
			if (isEdit && editTarget) {
				const res = await api.put(`/admin/admins/${editTarget.id}`, {
					full_name: fullName.trim(),
					role: userRole,
					status,
					role_ids: userRole === 'super_admin' ? [] : selectedRoleIds,
					direct_permissions: userRole === 'super_admin' ? ['*'] : directPermissions,
					is_global_scope: userRole === 'super_admin' ? true : isGlobalScope,
					scoped_country_ids: userRole === 'super_admin' || isGlobalScope ? [] : scopedCountryIds
				});
				if (!res.success) {
					toast.error(res.error || res.message || 'Could not update admin');
					return;
				}
				toast.success('Admin access updated');
				onsaved();
				onclose();
			} else {
				const payload: Record<string, unknown> = {
					full_name: fullName.trim(),
					email: email.trim().toLowerCase(),
					phone: normalizePhone(phone) ?? phone.trim(),
					role: userRole,
					invite_mode: inviteMode,
					force_change_on_first_login: forceChange,
					role_ids: userRole === 'super_admin' ? [] : selectedRoleIds,
					direct_permissions: userRole === 'super_admin' ? ['*'] : directPermissions,
					is_global_scope: userRole === 'super_admin' ? true : isGlobalScope,
					scoped_country_ids: userRole === 'super_admin' || isGlobalScope ? [] : scopedCountryIds
				};
				if (inviteMode === 'set_now') payload.password = password;

				const res = await api.post<{ email: string; temporary_password?: string }>('/admin/admins', payload);
				if (!res.success || !res.data) {
					toast.error(res.error || res.message || 'Could not create admin');
					return;
				}
				result = {
					email: res.data.email,
					password: res.data.temporary_password ?? (inviteMode === 'set_now' ? password : undefined)
				};
				toast.success('Admin account created');
				onsaved();
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Request failed');
		} finally {
			submitting = false;
		}
	}

	async function copyCreds() {
		if (!result) return;
		const text = `Kazi Admin Login\nEmail: ${result.email}${result.password ? `\nTemporary Password: ${result.password}` : ''}`;
		await navigator.clipboard.writeText(text);
		toast.success('Credentials copied to clipboard');
	}
</script>

{#if open}
	<div class="fixed inset-0 z-50 flex justify-end bg-slate-950/50 backdrop-blur-xs">
		<div class="relative w-full max-w-2xl bg-white dark:bg-slate-950 h-full overflow-y-auto shadow-2xl border-l border-slate-200 dark:border-slate-800 flex flex-col">
			<!-- Header -->
			<div class="sticky top-0 z-20 flex items-center justify-between px-6 py-4 bg-white/95 dark:bg-slate-950/95 backdrop-blur border-b border-slate-200 dark:border-slate-800">
				<div>
					<h2 class="text-base font-black text-slate-900 dark:text-white">
						{isEdit ? `Edit Admin — ${editTarget?.full_name}` : 'Add Admin / Sub-Admin'}
					</h2>
					<p class="text-xs text-slate-500">
						{isEdit
							? 'Modify admin tier, RBAC roles, granular menu permissions, and country scope.'
							: 'Create a peer Super Admin or a scoped Admin Staff member with granular permissions.'}
					</p>
				</div>
				<button type="button" onclick={onclose} class="p-2 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="flex-1 p-6 space-y-6">
				{#if result}
					<div class="rounded-2xl border border-emerald-200 bg-emerald-50/60 dark:bg-emerald-950/30 p-5 space-y-3">
						<div class="flex items-center gap-2 text-emerald-700 dark:text-emerald-400 font-black text-sm">
							<Check class="w-5 h-5" /> Admin Account Ready
						</div>
						<p class="text-xs text-slate-600 dark:text-slate-300">
							Share these credentials securely. The password is shown only once.
						</p>
						<div class="rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 p-3.5 font-mono text-xs space-y-1">
							<div><span class="text-slate-400">Email:</span> {result.email}</div>
							{#if result.password}
								<div><span class="text-slate-400">Password:</span> {result.password}</div>
							{/if}
						</div>
						<div class="flex items-center gap-2 pt-2">
							<button type="button" onclick={copyCreds} class="cursor-pointer inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-900 text-white text-xs font-bold">
								<Copy class="w-3.5 h-3.5" /> Copy Credentials
							</button>
							<button type="button" onclick={onclose} class="cursor-pointer px-4 py-2 rounded-xl border border-slate-200 text-xs font-bold">
								Done
							</button>
						</div>
					</div>
				{:else}
					<!-- 1. Identity -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<div class="sm:col-span-2">
							<label for="adm-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Full Name</label>
							<input id="adm-name" type="text" bind:value={fullName} placeholder="e.g. Sarah Rahman" class="w-full px-3 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900" />
						</div>
						<div>
							<label for="adm-email" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Email</label>
							<input id="adm-email" type="email" bind:value={email} disabled={isEdit} placeholder="sarah@kazi.com" class="w-full px-3 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 disabled:opacity-60" />
						</div>
						<div>
							<label for="adm-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Phone</label>
							<input id="adm-phone" type="text" bind:value={phone} disabled={isEdit} placeholder={getCountryPlaceholders(country.code, country.current).phone} class="w-full px-3 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 disabled:opacity-60" />
						</div>
					</div>

					<!-- 2. Password (create mode only) -->
					{#if !isEdit}
						<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-3">
							<p class="text-xs font-bold text-slate-700 dark:text-slate-300">Password Setup</p>
							<div class="flex gap-2">
								<button type="button" onclick={() => (inviteMode = 'generate')} class="cursor-pointer flex-1 py-2 px-3 rounded-xl border text-xs font-bold {inviteMode === 'generate' ? 'border-indigo-600 bg-indigo-50 text-indigo-700' : 'border-slate-200 text-slate-600'}">
									Auto-generate Strong Password
								</button>
								<button type="button" onclick={() => (inviteMode = 'set_now')} class="cursor-pointer flex-1 py-2 px-3 rounded-xl border text-xs font-bold {inviteMode === 'set_now' ? 'border-indigo-600 bg-indigo-50 text-indigo-700' : 'border-slate-200 text-slate-600'}">
									Set Password Manually
								</button>
							</div>
							{#if inviteMode === 'set_now'}
								<div class="relative">
									<input type={revealPassword ? 'text' : 'password'} bind:value={password} placeholder="Min 8 characters, mixed case & numbers" class="w-full px-3 py-2 pr-9 text-xs rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900" />
									<button type="button" onclick={() => (revealPassword = !revealPassword)} class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 cursor-pointer">
										{#if revealPassword}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
									</button>
								</div>
							{/if}
							<label class="flex items-center gap-2 text-xs text-slate-600 dark:text-slate-400 cursor-pointer">
								<input type="checkbox" bind:checked={forceChange} class="rounded" />
								Require password change on first login
							</label>
						</div>
					{/if}

					<!-- 3. Admin Tier & Status -->
					<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-3">
						<p class="text-xs font-bold text-slate-700 dark:text-slate-300">Account Tier</p>
						<div class="grid grid-cols-2 gap-2.5">
							<button
								type="button"
								disabled={isSelf}
								onclick={() => (userRole = 'admin')}
								class="cursor-pointer rounded-xl border p-3 text-left transition-all disabled:opacity-50 {userRole === 'admin'
									? 'border-indigo-600 bg-indigo-50/70 dark:bg-indigo-950/40'
									: 'border-slate-200 dark:border-slate-700'}"
							>
								<div class="flex items-center gap-1.5 text-xs font-black text-slate-900 dark:text-white">
									<Shield class="w-4 h-4 text-indigo-600" /> Admin Staff / Sub-Admin
								</div>
								<p class="text-[11px] text-slate-500 mt-0.5">Controlled by RBAC roles, menu matrix & country scope.</p>
							</button>

							<button
								type="button"
								disabled={!auth.isSuperUser || isSelf}
								onclick={() => (userRole = 'super_admin')}
								title={!auth.isSuperUser ? 'Only a Super Admin can assign Super Admin tier' : ''}
								class="rounded-xl border p-3 text-left transition-all {!auth.isSuperUser || isSelf ? 'opacity-50 cursor-not-allowed' : 'cursor-pointer'} {userRole === 'super_admin'
									? 'border-amber-500 bg-amber-50/70 dark:bg-amber-950/30'
									: 'border-slate-200 dark:border-slate-700'}"
							>
								<div class="flex items-center gap-1.5 text-xs font-black text-slate-900 dark:text-white">
									{#if !auth.isSuperUser}<Lock class="w-3.5 h-3.5 text-slate-400" />{:else}<Crown class="w-4 h-4 text-amber-500" />{/if}
									Super Admin
								</div>
								<p class="text-[11px] text-slate-500 mt-0.5">Unrestricted global access including RBAC management.</p>
							</button>
						</div>

						{#if isEdit && !isSelf}
							<div class="flex items-center gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
								<span class="text-xs font-bold text-slate-600">Status:</span>
								{#each (['active', 'suspended'] as const) as st}
									<button
										type="button"
										onclick={() => (status = st)}
										class="cursor-pointer rounded-lg px-3 py-1 text-xs font-bold border {status === st
											? st === 'active'
												? 'border-emerald-500 bg-emerald-50 text-emerald-700'
												: 'border-rose-500 bg-rose-50 text-rose-700'
											: 'border-slate-200 text-slate-500'}"
									>
										{st === 'active' ? 'Active' : 'Suspended'}
									</button>
								{/each}
							</div>
						{/if}
					</div>

					{#if userRole !== 'super_admin'}
						<!-- 4. Country Scope -->
						<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-3">
							<div class="flex items-center justify-between">
								<div class="flex items-center gap-1.5">
									<Globe2 class="w-4 h-4 text-sky-600" />
									<p class="text-xs font-bold text-slate-700 dark:text-slate-300">Country Scope</p>
								</div>
								<label class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 cursor-pointer">
									<input type="checkbox" bind:checked={isGlobalScope} class="rounded" />
									Global (All Countries)
								</label>
							</div>
							{#if !isGlobalScope}
								<div class="flex flex-wrap gap-1.5">
									{#each countries as c (c.id)}
										{@const active = scopedCountryIds.includes(c.id)}
										<button
											type="button"
											onclick={() => toggleCountry(c.id)}
											class="cursor-pointer rounded-lg border px-2.5 py-1 text-xs font-semibold transition-colors {active
												? 'border-sky-600 bg-sky-50 text-sky-700'
												: 'border-slate-200 text-slate-600 hover:bg-slate-50'}"
										>
											{c.name} ({c.code})
										</button>
									{/each}
									{#if countries.length === 0}
										<p class="text-[11px] text-slate-400">No countries loaded.</p>
									{/if}
								</div>
							{/if}
						</div>

						<!-- 5. Assign RBAC Role Templates -->
						<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-2.5">
							<p class="text-xs font-bold text-slate-700 dark:text-slate-300">Assigned Role Templates (Optional)</p>
							<div class="flex flex-wrap gap-1.5">
								{#each roles.filter((r) => r.name !== 'super_admin') as r (r.id)}
									{@const active = selectedRoleIds.includes(r.id)}
									<button
										type="button"
										onclick={() => toggleRole(r.id)}
										class="cursor-pointer rounded-lg border px-3 py-1.5 text-xs font-semibold transition-colors {active
											? 'border-emerald-600 bg-emerald-50 text-emerald-700'
											: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50'}"
									>
										{r.display_name}
									</button>
								{/each}
							</div>
						</div>

						<!-- 6. Granular Menu & Action Permission Matrix -->
						<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-4 space-y-2.5">
							<p class="text-xs font-bold text-slate-700 dark:text-slate-300">
								Custom Menu & Action Permissions
							</p>
							<p class="text-[11px] text-slate-500">
								Union with any assigned role template above. Only permissions checked here (or in assigned roles) will appear in their Admin sidebar and be allowed by the API.
							</p>
							<MenuAccessPicker
								bind:selected={directPermissions}
								onchange={(next) => (directPermissions = next)}
							/>
						</div>
					{/if}
				{/if}
			</div>

			{#if !result}
				<div class="sticky bottom-0 z-20 flex items-center justify-end gap-2 px-6 py-3.5 bg-white dark:bg-slate-950 border-t border-slate-200 dark:border-slate-800">
					<button type="button" onclick={onclose} class="cursor-pointer px-4 py-2 rounded-xl border border-slate-200 dark:border-slate-700 text-xs font-bold">
						Cancel
					</button>
					<button
						type="button"
						disabled={submitting}
						onclick={submit}
						class="cursor-pointer px-5 py-2 rounded-xl bg-slate-900 dark:bg-white text-white dark:text-slate-900 text-xs font-bold disabled:opacity-50"
					>
						{submitting ? 'Saving…' : isEdit ? 'Save Changes' : 'Create Admin'}
					</button>
				</div>
			{/if}
		</div>
	</div>
{/if}
