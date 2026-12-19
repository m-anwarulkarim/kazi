<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Checkbox } from '$lib/components/ui/checkbox/index.js';
	import * as NativeSelect from '$lib/components/ui/native-select/index.js';
	import { Check, Copy, Crown, Eye, EyeOff, Globe2, Shield, Sparkles, UserCog } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { normalizePhone, looksLikeEmail, passwordStrength } from '$lib/auth/phone';
	import { ADMIN_ROLE_PRESETS } from '$lib/rbac/admin-permissions';
	import { assignedRoleIds, generatePassword, presetPermissions, rolePermissions } from './access';
	import MenuAccessGrid from './MenuAccessGrid.svelte';
	import MenuAccessPicker from './MenuAccessPicker.svelte';
	import type { AdminRole, AdminUser } from './types';

	interface Props {
		open: boolean;
		roles: AdminRole[];
		editTarget?: AdminUser | null;
		onclose: () => void;
		onsaved: () => void;
	}

	let { open, roles, editTarget = null, onclose, onsaved }: Props = $props();

	let isEdit = $derived(Boolean(editTarget));
	let isSelf = $derived(Boolean(editTarget && auth.user?.id === editTarget.id));

	let submitting = $state(false);
	let revealPassword = $state(true);
	let countries = $state<{ id: string; code: string; name: string }[]>([]);

	let fullName = $state('');
	let email = $state('');
	let phone = $state('');
	let userRole = $state<'admin' | 'super_admin'>('admin');
	let status = $state<'active' | 'suspended'>('active');
	let password = $state('');
	let forceChange = $state(true);
	let preset = $state('');
	let selectedRoleIds = $state<string[]>([]);
	let directPermissions = $state<string[]>([]);
	let isGlobalScope = $state(true);
	let scopedCountryIds = $state<string[]>([]);
	let result = $state<{ email: string; password?: string } | null>(null);

	let isSuperTier = $derived(userRole === 'super_admin');
	let inherited = $derived(rolePermissions(selectedRoleIds, roles));

	onMount(async () => {
		try {
			const res = await api.get<{ id: string; code: string; name: string }[]>('/admin/countries');
			if (res.success && Array.isArray(res.data)) countries = res.data;
		} catch {
			// Optional country list
		}
	});

	function resetForm(target: AdminUser | null) {
		result = null;
		submitting = false;
		preset = '';
		fullName = target?.full_name ?? '';
		email = target?.email ?? '';
		phone = target?.phone ?? '';
		userRole = target?.role === 'super_admin' ? 'super_admin' : 'admin';
		status = target?.status === 'suspended' ? 'suspended' : 'active';
		password = target ? '' : generatePassword();
		revealPassword = true;
		forceChange = true;
		selectedRoleIds = target ? assignedRoleIds(target) : [];
		directPermissions = [...(target?.direct_permissions ?? [])];
		scopedCountryIds = [...(target?.scoped_country_ids ?? [])];
		isGlobalScope =
			!target || target.role === 'super_admin' || (target.is_global_scope ?? scopedCountryIds.length === 0);
	}

	$effect(() => {
		if (!open) return;
		const target = editTarget;
		untrack(() => resetForm(target));
	});

	function toggle(list: string[], id: string): string[] {
		return list.includes(id) ? list.filter((x) => x !== id) : [...list, id];
	}

	function applyPreset(key: string) {
		const found = ADMIN_ROLE_PRESETS.find((p) => p.key === key);
		if (!found) return;
		directPermissions = presetPermissions(found.tokens, auth.isSuperUser, (p) => auth.hasPermission(p));
	}

	async function copyText(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			toast.success(t('adm_team_copied'));
		} catch {
			toast.error(t('adm_team_copy_failed'));
		}
	}

	function validationError(): string | null {
		if (fullName.trim().length < 2) return t('adm_team_err_name');
		if (!isEdit) {
			if (!looksLikeEmail(email)) return t('adm_team_err_email');
			if (normalizePhone(phone) === null) return t('adm_team_err_phone');
			if (password && (password.length < 8 || passwordStrength(password) < 2)) {
				return t('adm_team_err_password');
			}
		}
		if (!isSuperTier && selectedRoleIds.length === 0 && directPermissions.length === 0) {
			return t('adm_team_err_permission');
		}
		if (!isSuperTier && !isGlobalScope && scopedCountryIds.length === 0) return t('adm_team_err_country');
		return null;
	}

	function accessPayload() {
		return {
			full_name: fullName.trim(),
			role: userRole,
			status,
			role_ids: isSuperTier ? [] : selectedRoleIds,
			direct_permissions: isSuperTier ? ['*'] : directPermissions,
			is_global_scope: isSuperTier ? true : isGlobalScope,
			scoped_country_ids: isSuperTier || isGlobalScope ? [] : scopedCountryIds
		};
	}

	async function update(id: string) {
		const res = await api.put(`/admin/admins/${id}`, accessPayload());
		if (!res.success) {
			toast.error(res.error || res.message || t('adm_team_err_update'));
			return;
		}
		toast.success(t('adm_team_updated'));
		onsaved();
		onclose();
	}

	async function create() {
		// An empty password field means "let the server generate one".
		const inviteMode = password ? 'set_now' : 'generate';
		const res = await api.post<{ email: string; temporary_password?: string }>('/admin/admins', {
			...accessPayload(),
			email: email.trim().toLowerCase(),
			phone: normalizePhone(phone) ?? phone.trim(),
			invite_mode: inviteMode,
			force_change_on_first_login: forceChange,
			...(password ? { password } : {})
		});
		if (!res.success || !res.data) {
			toast.error(res.error || res.message || t('adm_team_err_create'));
			return;
		}
		result = { email: res.data.email, password: res.data.temporary_password ?? (password || undefined) };
		toast.success(t('adm_team_created'));
		onsaved();
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		const problem = validationError();
		if (problem) return toast.error(problem);
		submitting = true;
		try {
			if (editTarget) await update(editTarget.id);
			else await create();
		} catch (e) {
			toast.error(e instanceof Error ? e.message : t('adm_team_err_request'));
		} finally {
			submitting = false;
		}
	}

	const chip = (on: boolean) => [
		'cursor-pointer rounded-lg border px-3 py-1.5 text-xs font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring',
		on ? 'border-primary bg-primary/10 text-primary' : 'border-border text-muted-foreground hover:border-primary/40'
	];
	const tierCard = (on: boolean) => [
		'cursor-pointer rounded-xl border p-3 text-left transition-colors focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-50',
		on ? 'border-primary bg-primary/10' : 'border-border hover:border-primary/40'
	];
</script>

<Dialog.Root {open} onOpenChange={(next) => !next && onclose()}>
	<Dialog.Content
		class="flex max-h-[92dvh] flex-col gap-0 rounded-3xl p-0 sm:max-w-3xl"
		interactOutsideBehavior="ignore"
	>
		<Dialog.Header class="flex-row items-center gap-3 border-b border-border p-4 pr-12 sm:p-6 sm:pr-12">
			<span class="grid size-12 shrink-0 place-items-center rounded-2xl bg-primary/10 text-primary" aria-hidden="true">
				<UserCog class="size-6" />
			</span>
			<div class="text-left">
				<Dialog.Title class="text-base font-black sm:text-lg">
					{isEdit ? t('adm_team_edit_title', { name: editTarget?.full_name }) : t('adm_team_add')}
				</Dialog.Title>
				<Dialog.Description class="text-xs">{t('adm_team_dialog_help')}</Dialog.Description>
			</div>
		</Dialog.Header>

		{#if result}
			<div class="space-y-3 overflow-y-auto p-4 sm:p-6" aria-live="polite">
				<p class="flex items-center gap-2 text-sm font-black text-emerald-600">
					<Check class="size-5" /> {t('adm_team_ready')}
				</p>
				<p class="text-xs text-muted-foreground">{t('adm_team_shown_once')}</p>
				<div class="space-y-1 rounded-xl border border-border bg-muted p-3.5 font-mono text-xs break-all">
					<p>{t('adm_team_email')}: {result.email}</p>
					{#if result.password}<p>{t('adm_team_password')}: {result.password}</p>{/if}
				</div>
				<div class="flex gap-2 pt-2">
					<Button
						class="cursor-pointer gap-1.5"
						onclick={() =>
							result &&
							copyText(`Kazi Admin Login\nEmail: ${result.email}${result.password ? `\nTemporary Password: ${result.password}` : ''}`)}
					>
						<Copy class="size-4" /> {t('adm_team_copy_credentials')}
					</Button>
					<Button variant="outline" class="cursor-pointer" onclick={onclose}>{t('adm_team_done')}</Button>
				</div>
			</div>
		{:else}
			<form class="flex min-h-0 flex-1 flex-col" onsubmit={submit} novalidate>
				<div class="min-h-0 flex-1 space-y-5 overflow-y-auto p-4 sm:p-6">
					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div class="space-y-1.5">
							<Label for="adm-name">{t('adm_team_full_name')} *</Label>
							<Input id="adm-name" class="bg-card text-foreground hover:bg-card focus:bg-card" bind:value={fullName} required placeholder={t('adm_team_name_example')} />
						</div>
						<div class="space-y-1.5">
							<Label for="adm-phone">{t('adm_team_phone')} *</Label>
							<Input id="adm-phone" class="bg-card text-foreground hover:bg-card focus:bg-card" type="tel" bind:value={phone} disabled={isEdit} required placeholder={getCountryPlaceholders(country.code, country.current).phone} />
						</div>
						<div class="space-y-1.5">
							<Label for="adm-email">{t('adm_team_login_email')} *</Label>
							<Input id="adm-email" class="bg-card text-foreground hover:bg-card focus:bg-card" type="email" bind:value={email} disabled={isEdit} required placeholder="name@example.com" />
						</div>
						{#if !isEdit}
							<div class="space-y-1.5">
								<div class="flex items-center justify-between gap-2">
									<Label for="adm-password">{t('adm_team_login_password')}</Label>
									<button type="button" class="inline-flex cursor-pointer items-center gap-1 text-xs font-bold text-primary" onclick={() => (password = generatePassword())}>
										<Sparkles class="size-3.5" /> {t('adm_team_auto_generate')}
									</button>
								</div>
								<div class="relative">
									<Input id="adm-password" type={revealPassword ? 'text' : 'password'} bind:value={password} autocomplete="new-password" class="bg-card pr-16 font-mono text-foreground hover:bg-card focus:bg-card" placeholder={t('adm_team_password_empty_hint')} />
									<div class="absolute top-1/2 right-1 flex -translate-y-1/2">
										<Button type="button" variant="ghost" size="icon-sm" class="cursor-pointer" aria-label={t('adm_team_show_password')} aria-pressed={revealPassword} onclick={() => (revealPassword = !revealPassword)}>
											{#if revealPassword}<EyeOff class="size-4" />{:else}<Eye class="size-4" />{/if}
										</Button>
										<Button type="button" variant="ghost" size="icon-sm" class="cursor-pointer" aria-label={t('adm_team_copy_password')} disabled={!password} onclick={() => copyText(password)}>
											<Copy class="size-4" />
										</Button>
									</div>
								</div>
								<label class="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground">
									<Checkbox bind:checked={forceChange} /> {t('adm_team_force_change')}
								</label>
							</div>
						{/if}
						{#if !isSuperTier}
							<div class="space-y-1.5">
								<Label for="adm-preset">{t('adm_team_preset')}</Label>
								<NativeSelect.Root id="adm-preset" class="w-full" bind:value={preset} onchange={() => applyPreset(preset)}>
									<NativeSelect.Option value="">{t('adm_team_preset_custom')}</NativeSelect.Option>
									{#each ADMIN_ROLE_PRESETS.filter((p) => p.key !== 'super_admin') as p (p.key)}
										<NativeSelect.Option value={p.key}>{t(`adm_team_preset_${p.key}`)}</NativeSelect.Option>
									{/each}
								</NativeSelect.Root>
							</div>
						{/if}
						<div class="space-y-1.5">
							<Label for="adm-status">{t('adm_team_access_status')}</Label>
							<NativeSelect.Root id="adm-status" class="w-full" bind:value={status} disabled={isSelf}>
								<NativeSelect.Option value="active">{t('adm_team_active')}</NativeSelect.Option>
								<NativeSelect.Option value="suspended">{t('adm_team_suspended')}</NativeSelect.Option>
							</NativeSelect.Root>
						</div>
					</div>

					<fieldset class="space-y-2">
						<legend class="mb-2 text-sm font-bold">{t('adm_team_tier')}</legend>
						<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
							<button type="button" disabled={isSelf} aria-pressed={!isSuperTier} class={tierCard(!isSuperTier)} onclick={() => (userRole = 'admin')}>
								<span class="flex items-center gap-1.5 text-xs font-black"><Shield class="size-4 text-primary" /> {t('adm_team_tier_staff')}</span>
								<span class="mt-0.5 block text-[11px] text-muted-foreground">{t('adm_team_tier_staff_help')}</span>
							</button>
							<button type="button" disabled={!auth.isSuperUser || isSelf} aria-pressed={isSuperTier} class={tierCard(isSuperTier)} onclick={() => (userRole = 'super_admin')}>
								<span class="flex items-center gap-1.5 text-xs font-black"><Crown class="size-4 text-amber-600" /> {t('adm_team_super_admin')}</span>
								<span class="mt-0.5 block text-[11px] text-muted-foreground">{t('adm_team_tier_super_help')}</span>
							</button>
						</div>
					</fieldset>

					{#if !isSuperTier}
						<fieldset class="space-y-2">
							<legend class="mb-2 text-sm font-bold">{t('adm_team_role_templates')}</legend>
							<div class="flex flex-wrap gap-1.5">
								{#each roles.filter((r) => r.name !== 'super_admin') as r (r.id)}
									<button type="button" aria-pressed={selectedRoleIds.includes(r.id)} class={chip(selectedRoleIds.includes(r.id))} onclick={() => (selectedRoleIds = toggle(selectedRoleIds, r.id))}>
										{r.display_name}
									</button>
								{/each}
							</div>
						</fieldset>

						<div class="space-y-2">
							<div class="flex flex-wrap items-center justify-between gap-2">
								<p class="flex items-center gap-1.5 text-sm font-bold"><Globe2 class="size-4 text-sky-600" /> {t('adm_team_country_scope')}</p>
								<label class="flex cursor-pointer items-center gap-2 text-xs font-semibold">
									<Checkbox bind:checked={isGlobalScope} /> {t('adm_team_all_countries')}
								</label>
							</div>
							{#if !isGlobalScope}
								<div class="flex flex-wrap gap-1.5">
									{#each countries as c (c.id)}
										<button type="button" aria-pressed={scopedCountryIds.includes(c.id)} class={chip(scopedCountryIds.includes(c.id))} onclick={() => (scopedCountryIds = toggle(scopedCountryIds, c.id))}>
											{c.name} ({c.code})
										</button>
									{:else}
										<p class="text-xs text-muted-foreground">{t('adm_team_no_countries')}</p>
									{/each}
								</div>
							{/if}
						</div>

						<MenuAccessGrid selected={directPermissions} {inherited} onchange={(next) => (directPermissions = next)} />

						<details class="rounded-2xl border border-border p-4">
							<summary class="cursor-pointer text-sm font-bold">{t('adm_team_advanced')}</summary>
							<p class="my-2 text-xs text-muted-foreground">{t('adm_team_advanced_help')}</p>
							<MenuAccessPicker bind:selected={directPermissions} onchange={(next) => (directPermissions = next)} />
						</details>
					{/if}
				</div>

				<div class="flex justify-end gap-2 border-t border-border p-4 sm:px-6">
					<Button type="button" variant="ghost" class="cursor-pointer" onclick={onclose}>{t('adm_team_cancel')}</Button>
					<Button type="submit" class="cursor-pointer" disabled={submitting}>
						{submitting ? t('adm_team_saving') : isEdit ? t('adm_team_save') : t('adm_team_create')}
					</Button>
				</div>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
