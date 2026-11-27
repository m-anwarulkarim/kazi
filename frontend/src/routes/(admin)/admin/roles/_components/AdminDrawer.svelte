<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { normalizePhone, looksLikeEmail, passwordStrength } from '$lib/auth/phone';
	import { X, Check, ArrowRight, ArrowLeft, Copy, Mail, User, KeyRound, Shield, ShieldCheck, Eye, EyeOff } from 'lucide-svelte';
	import MenuAccessPicker from './MenuAccessPicker.svelte';

	interface AdminRole { id: string; name: string; display_name: string; permissions: string[] }

	interface Props {
		open: boolean;
		roles: AdminRole[];
		onclose: () => void;
		oncreated: () => void;
	}

	let { open, roles, onclose, oncreated }: Props = $props();

	let step = $state(1);
	let submitting = $state(false);
	let revealPassword = $state(false);

	// Form state
	let fullName = $state('');
	let email = $state('');
	let phone = $state('');
	let userRole = $state<'admin' | 'manager' | 'support' | 'finance' | 'catalog_editor' | 'super_admin'>('admin');
	let inviteMode = $state<'set_now' | 'generate' | 'magic_link'>('generate');
	let password = $state('');
	let forceChange = $state(true);
	let selectedRoleId = $state<string>('');
	let menuPermissions = $state<string[]>([]);

	// Result
	let result = $state<{ email: string; password?: string; invite_mode: string } | null>(null);

	function reset() {
		step = 1; submitting = false; revealPassword = false;
		fullName = ''; email = ''; phone = '';
		userRole = 'admin'; inviteMode = 'generate'; password = '';
		forceChange = true; selectedRoleId = ''; menuPermissions = [];
		result = null;
	}

	$effect(() => { if (!open) setTimeout(reset, 300); });

	const step1Valid = $derived(fullName.trim().length >= 2 && looksLikeEmail(email) && normalizePhone(phone) !== null);
	const step2Valid = $derived(inviteMode !== 'set_now' || (password.length >= 8 && passwordStrength(password) >= 2));
	const step3Valid = $derived(selectedRoleId !== '' || menuPermissions.length > 0);

	function next() {
		if (step === 1 && !step1Valid) return toast.error('Please fill name, valid email and phone');
		if (step === 2 && !step2Valid) return toast.error('Password must be at least 8 chars with mixed casing / digits');
		if (step === 3 && !step3Valid) return toast.error('Pick a role template OR at least one menu permission');
		step += 1;
	}
	function prev() { if (step > 1) step -= 1; }

	async function submit() {
		submitting = true;
		try {
			const payload: Record<string, unknown> = {
				full_name: fullName.trim(),
				email: email.trim().toLowerCase(),
				phone: normalizePhone(phone) ?? phone.trim(),
				role: userRole,
				invite_mode: inviteMode,
				force_change_on_first_login: forceChange
			};
			if (inviteMode === 'set_now') payload.password = password;
			if (selectedRoleId) payload.role_id = selectedRoleId;
			if (menuPermissions.length) payload.menu_permissions = menuPermissions;

			const res = await api.post<{ email: string; temporary_password?: string; invite_mode: string }>('/admin/admins', payload);
			if (!res.success || !res.data) {
				toast.error(res.error || res.message || 'Could not create admin');
				return;
			}
			result = {
				email: res.data.email,
				password: res.data.temporary_password ?? (inviteMode === 'set_now' ? password : undefined),
				invite_mode: res.data.invite_mode
			};
			step = 5;
			oncreated();
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Request failed');
		} finally {
			submitting = false;
		}
	}

	async function copyCreds() {
		if (!result) return;
		const text = `KAZI admin login\nEmail: ${result.email}\nTemporary password: ${result.password ?? '(user will set via invite)'}\n`;
		try {
			await navigator.clipboard.writeText(text);
			toast.success('Credentials copied to clipboard');
		} catch { toast.error('Could not copy to clipboard'); }
	}

	const STEPS = [
		{ n: 1, label: 'Identity',    icon: User },
		{ n: 2, label: 'Credentials', icon: KeyRound },
		{ n: 3, label: 'Menu access', icon: Shield },
		{ n: 4, label: 'Review',      icon: ShieldCheck }
	];

	function pwStrengthLabel(s: number): string {
		return ['Too short', 'Weak', 'Fair', 'Strong', 'Very strong'][s] ?? '';
	}
	function pwStrengthColor(s: number): string {
		return ['bg-red-500','bg-orange-500','bg-amber-500','bg-emerald-500','bg-emerald-600'][s] ?? 'bg-slate-300';
	}
</script>

{#if open}
	<!-- Backdrop -->
	<button
		type="button"
		aria-label="Close drawer"
		onclick={onclose}
		class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-40 animate-in fade-in duration-200"
	></button>

	<!-- Drawer -->
	<aside
		class="fixed right-0 top-0 bottom-0 w-full sm:w-[560px] bg-white dark:bg-slate-950 border-l border-slate-200 dark:border-slate-800 shadow-2xl z-50 flex flex-col animate-in slide-in-from-right duration-200"
		aria-label="Create admin wizard"
	>
		<!-- Header -->
		<header class="flex items-center justify-between p-4 border-b border-slate-200 dark:border-slate-800 shrink-0">
			<div>
				<h2 class="text-base font-black text-slate-900 dark:text-white">Invite a new admin</h2>
				<p class="text-[11px] text-slate-500">Set credentials and the menus they can access.</p>
			</div>
			<button type="button" onclick={onclose} aria-label="Close" class="w-8 h-8 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center cursor-pointer">
				<X class="w-4 h-4" />
			</button>
		</header>

		<!-- Stepper -->
		{#if step <= 4}
			<nav class="flex items-center gap-1 px-4 py-3 border-b border-slate-200 dark:border-slate-800 shrink-0" aria-label="Progress">
				{#each STEPS as s}
					<div class={['flex items-center gap-1.5 px-2 py-1 rounded-lg text-[11px] font-bold', step === s.n ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300' : step > s.n ? 'text-emerald-600' : 'text-slate-400'].join(' ')}>
						{#if step > s.n}<Check class="w-3 h-3" />{:else}<span>{s.n}</span>{/if}
						<span class="hidden sm:inline">{s.label}</span>
					</div>
					{#if s.n < 4}<span class="flex-1 h-px bg-slate-200 dark:bg-slate-800"></span>{/if}
				{/each}
			</nav>
		{/if}

		<!-- Body -->
		<div class="flex-1 overflow-y-auto p-4 space-y-4">
			{#if step === 1}
				<div class="space-y-3">
					<label class="block">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Full name</span>
						<input type="text" bind:value={fullName} placeholder="Rakib Hasan" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
					</label>
					<label class="block">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Work email</span>
						<input type="email" bind:value={email} placeholder="rakib@kazi.com" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
						{#if email && !looksLikeEmail(email)}<p class="text-[11px] text-red-600 mt-1">Enter a valid email address</p>{/if}
					</label>
					<label class="block">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Mobile number</span>
						<input type="tel" bind:value={phone} placeholder="+1 202 555 0123 / +44 7123 456789 / 01712345678" class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
					</label>
					<label class="block">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Account tier</span>
						<select bind:value={userRole} class="mt-1 w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700">
							<option value="admin">Admin</option>
							<option value="manager">Manager</option>
							<option value="support">Support</option>
							<option value="finance">Finance</option>
							<option value="catalog_editor">Catalog editor</option>
							<option value="super_admin">Super admin (owner-level)</option>
						</select>
					</label>
				</div>
			{:else if step === 2}
				<div class="space-y-3">
					<div class="grid grid-cols-1 gap-2">
						{#each [['generate','Auto-generate','System creates a strong password and shows it once'],['set_now','Set now','You type a specific password below'],['magic_link','Email invite link (coming soon)','Send a 7-day link so the user picks their own']] as opt (opt[0])}
							<label class={['flex items-start gap-3 p-3 rounded-2xl border cursor-pointer', inviteMode === opt[0] ? 'border-emerald-500 bg-emerald-50 dark:bg-emerald-950/30' : 'border-slate-200 dark:border-slate-700 hover:border-slate-300'].join(' ')}>
								<input type="radio" bind:group={inviteMode} value={opt[0]} class="mt-0.5 accent-emerald-600" />
								<div>
									<p class="font-bold text-sm text-slate-900 dark:text-white">{opt[1]}</p>
									<p class="text-[11px] text-slate-500">{opt[2]}</p>
								</div>
							</label>
						{/each}
					</div>
					{#if inviteMode === 'set_now'}
						<label class="block">
							<span class="text-xs font-bold text-slate-700 dark:text-slate-300">Password</span>
							<div class="relative mt-1">
								<input type={revealPassword ? 'text' : 'password'} bind:value={password} placeholder="At least 8 characters" class="w-full px-3 py-2 pr-10 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/40" />
								<button type="button" onclick={() => (revealPassword = !revealPassword)} class="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer" aria-label="Toggle password visibility">
									{#if revealPassword}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
								</button>
							</div>
							{#if password.length > 0}
								<div class="mt-1.5 flex items-center gap-2">
									<div class="flex-1 h-1.5 rounded-full bg-slate-200 overflow-hidden">
										<div class={['h-full transition-all', pwStrengthColor(passwordStrength(password))].join(' ')} style="width: {(passwordStrength(password)+1) * 20}%"></div>
									</div>
									<span class="text-[11px] font-bold text-slate-600 dark:text-slate-400">{pwStrengthLabel(passwordStrength(password))}</span>
								</div>
							{/if}
						</label>
					{/if}
					<label class="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer">
						<input type="checkbox" bind:checked={forceChange} class="accent-emerald-600" />
						<span>Force password change on first login</span>
					</label>
				</div>
			{:else if step === 3}
				<div class="space-y-3">
					<div>
						<p class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">RBAC role (optional — gives this admin everything in the role)</p>
						<select bind:value={selectedRoleId} class="w-full px-3 py-2 text-sm rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700">
							<option value="">— none, use menu checkboxes below —</option>
							{#each roles as r (r.id)}<option value={r.id}>{r.display_name}</option>{/each}
						</select>
					</div>
					<div>
						<p class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">Menu access</p>
						<MenuAccessPicker bind:selected={menuPermissions} onchange={(n) => (menuPermissions = n)} />
					</div>
				</div>
			{:else if step === 4}
				<div class="space-y-3 text-sm">
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
						<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-1">Identity</p>
						<p class="font-bold text-slate-900 dark:text-white">{fullName}</p>
						<p class="text-xs text-slate-600 dark:text-slate-400">{email} · {phone}</p>
						<p class="text-[11px] text-slate-500 mt-1">Account tier: <span class="font-bold">{userRole}</span></p>
					</div>
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
						<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-1">Credentials</p>
						<p class="text-xs text-slate-600 dark:text-slate-400">
							{#if inviteMode === 'set_now'}Password set by you{:else if inviteMode === 'generate'}System-generated (shown once on next screen){:else}Email invite link{/if}
						</p>
						<p class="text-[11px] text-slate-500 mt-1">{forceChange ? 'Must change password on first login' : 'May keep the initial password'}</p>
					</div>
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
						<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider mb-1">Access</p>
						{#if selectedRoleId}
							<p class="text-xs text-slate-600 dark:text-slate-400">RBAC role: <span class="font-bold">{roles.find((r) => r.id === selectedRoleId)?.display_name}</span></p>
						{/if}
						<p class="text-xs text-slate-600 dark:text-slate-400">
							{#if menuPermissions.includes('*')}Full menu access{:else}{menuPermissions.length} menu permissions{/if}
						</p>
					</div>
				</div>
			{:else if step === 5 && result}
				<div class="space-y-3">
					<div class="p-4 rounded-2xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-800">
						<div class="flex items-center gap-2 text-emerald-700 dark:text-emerald-300">
							<Check class="w-5 h-5" />
							<p class="font-bold">Admin created successfully</p>
						</div>
						<p class="text-xs text-emerald-800 dark:text-emerald-200 mt-1">
							{result.password ? 'Share these credentials with the new admin securely. This is the only time the password is shown.' : 'An invite link will be sent (feature in rollout).'}
						</p>
					</div>
					<div class="p-3 rounded-2xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 font-mono text-xs space-y-1.5">
						<div><span class="text-slate-500">Email:</span> <span class="font-bold">{result.email}</span></div>
						{#if result.password}<div><span class="text-slate-500">Password:</span> <span class="font-bold">{result.password}</span></div>{/if}
					</div>
					<div class="flex gap-2">
						<button type="button" onclick={copyCreds} class="flex-1 inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs cursor-pointer"><Copy class="w-3.5 h-3.5" /> Copy credentials</button>
						<button type="button" class="inline-flex items-center justify-center gap-1.5 px-3 py-2 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 font-bold text-xs text-slate-600 opacity-60" title="Email delivery coming soon"><Mail class="w-3.5 h-3.5" /> Email</button>
					</div>
				</div>
			{/if}
		</div>

		<!-- Footer -->
		<footer class="flex items-center justify-between gap-2 p-3 border-t border-slate-200 dark:border-slate-800 shrink-0 bg-slate-50 dark:bg-slate-950">
			{#if step <= 4}
				<button type="button" onclick={prev} disabled={step === 1} class="inline-flex items-center gap-1 px-3 py-2 rounded-xl text-xs font-bold text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer">
					<ArrowLeft class="w-3.5 h-3.5" /> Back
				</button>
				{#if step < 4}
					<button type="button" onclick={next} class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs cursor-pointer">
						Next <ArrowRight class="w-3.5 h-3.5" />
					</button>
				{:else}
					<button type="button" onclick={submit} disabled={submitting} class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold text-xs cursor-pointer disabled:opacity-60">
						{submitting ? 'Creating…' : 'Create admin'} <Check class="w-3.5 h-3.5" />
					</button>
				{/if}
			{:else}
				<span></span>
				<button type="button" onclick={onclose} class="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs cursor-pointer">Done</button>
			{/if}
		</footer>
	</aside>
{/if}
