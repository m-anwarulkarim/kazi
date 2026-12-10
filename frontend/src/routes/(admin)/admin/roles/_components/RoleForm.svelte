<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import MenuAccessPicker from './MenuAccessPicker.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Shield, KeyRound, Info, Lock } from 'lucide-svelte';

	export interface AdminRoleData {
		id?: string;
		name: string;
		display_name: string;
		description?: string;
		permissions: string[];
		is_system?: boolean;
	}

	let {
		mode = 'create',
		initial = null,
		saving = false,
		onSave
	}: {
		mode?: 'create' | 'edit';
		initial?: AdminRoleData | null;
		saving?: boolean;
		onSave: (payload: {
			name: string;
			display_name: string;
			description: string;
			permissions: string[];
		}) => Promise<void> | void;
	} = $props();

	let displayName = $state('');
	let name = $state('');
	let slugTouched = $state(false);
	let description = $state('');
	let permissions = $state<string[]>([]);

	$effect(() => {
		if (initial) {
			displayName = initial.display_name || '';
			name = initial.name || '';
			description = initial.description || '';
			permissions = Array.isArray(initial.permissions) ? [...initial.permissions] : [];
			slugTouched = true;
		}
	});

	function slugify(input: string): string {
		return input
			.toLowerCase()
			.trim()
			.replace(/[^a-z0-9]+/g, '_')
			.replace(/^_+|_+$/g, '');
	}

	function handleDisplayNameInput() {
		if (mode === 'create' && !slugTouched) {
			name = slugify(displayName);
		}
	}

	function handleSlugInput() {
		slugTouched = true;
	}

	const isFullAccess = $derived(permissions.includes('*'));
	const canSubmit = $derived(displayName.trim().length > 0 && (mode === 'edit' || name.trim().length > 0));

	async function handleSubmit() {
		if (!canSubmit) return;
		await onSave({
			name: name.trim(),
			display_name: displayName.trim(),
			description: description.trim(),
			permissions: [...permissions]
		});
	}

	const inputCls =
		'w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none disabled:opacity-60';
	const labelCls = 'block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5';
</script>

<EntityFormLayout
	title={mode === 'edit' ? `Edit Role: ${initial?.display_name || name}` : 'Create Admin Role'}
	subtitle={mode === 'edit'
		? 'Update role metadata and fine-grained admin menu permissions.'
		: 'Define a custom admin role with granular menu and action permissions.'}
	backHref="/admin/roles?tab=roles"
	backLabel="Back to Roles & Admins"
	submitLabel={mode === 'edit' ? 'Save Role' : 'Create Role'}
	{saving}
	disabled={!canSubmit}
	formId="role-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Role Identity -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center shrink-0">
					<Shield class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Role Details</h2>
					<p class="text-xs text-slate-500">Display name, internal slug key, and summary description.</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div>
					<label for="role-display-name" class={labelCls}>
						Display Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="role-display-name"
						type="text"
						required
						bind:value={displayName}
						oninput={handleDisplayNameInput}
						placeholder="e.g. Finance Manager"
						class={inputCls}
					/>
				</div>

				<div>
					<label for="role-slug" class={labelCls}>
						Internal Slug <span class="text-rose-500">*</span>
					</label>
					<input
						id="role-slug"
						type="text"
						required
						disabled={mode === 'edit'}
						bind:value={name}
						oninput={handleSlugInput}
						placeholder="e.g. finance_manager"
						class="{inputCls} font-mono"
					/>
					{#if mode === 'edit'}
						<p class="text-[11px] text-slate-400 mt-1">Internal slug keys cannot be changed after creation.</p>
					{/if}
				</div>
			</div>

			<div>
				<label for="role-description" class={labelCls}>Description</label>
				<textarea
					id="role-description"
					rows="3"
					bind:value={description}
					placeholder="Describe what responsibilities and admin areas this role covers..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-slate-100 text-sm focus:border-[#5B4DFF] focus:outline-none"
				></textarea>
			</div>
		</div>

		<!-- Permissions Matrix -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 sm:p-6 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-indigo-500/10 text-indigo-600 flex items-center justify-center shrink-0">
					<KeyRound class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Permission Matrix</h2>
					<p class="text-xs text-slate-500">Select presets or toggle individual module permissions.</p>
				</div>
			</div>

			<MenuAccessPicker bind:selected={permissions} onchange={(next) => (permissions = next)} />
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Role Summary -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center justify-between">
				<h3 class="text-sm font-black text-slate-900 dark:text-white">Role Summary</h3>
				{#if initial?.is_system}
					<Badge class="bg-slate-100 text-slate-700 border-slate-200 text-[10px] font-bold">
						<Lock class="w-3 h-3 mr-1" /> System Role
					</Badge>
				{/if}
			</div>

			<div class="space-y-2.5 text-xs">
				<div class="flex items-center justify-between py-1.5 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Display Name</span>
					<span class="font-bold text-slate-900 dark:text-white truncate max-w-[160px]">
						{displayName.trim() || '—'}
					</span>
				</div>
				<div class="flex items-center justify-between py-1.5 border-b border-slate-100 dark:border-slate-800">
					<span class="text-slate-500">Slug Key</span>
					<code class="font-mono text-[11px] text-slate-700 dark:text-slate-300">{name.trim() || '—'}</code>
				</div>
				<div class="flex items-center justify-between py-1.5">
					<span class="text-slate-500">Permissions</span>
					{#if isFullAccess}
						<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
							Full Access (*)
						</Badge>
					{:else}
						<span class="font-mono font-bold text-slate-900 dark:text-white">
							{permissions.length} selected
						</span>
					{/if}
				</div>
			</div>

			{#if permissions.length > 0 && !isFullAccess}
				<div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-1.5">
					<p class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">Selected Keys</p>
					<div class="flex flex-wrap gap-1">
						{#each permissions.slice(0, 10) as perm (perm)}
							<code class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-mono">
								{perm}
							</code>
						{/each}
						{#if permissions.length > 10}
							<span class="text-[10px] font-bold text-slate-400 px-1 py-0.5">
								+{permissions.length - 10} more
							</span>
						{/if}
					</div>
				</div>
			{/if}
		</div>

		<!-- Guidance Card -->
		<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 p-4 space-y-2 text-xs text-slate-600 dark:text-slate-400">
			<div class="flex items-center gap-1.5 font-bold text-slate-800 dark:text-slate-200">
				<Info class="w-3.5 h-3.5 text-[#5B4DFF]" />
				<span>Access Control Notes</span>
			</div>
			<p class="leading-relaxed">
				Changes to role permissions apply immediately to all admins currently assigned to this role on their next request.
			</p>
		</div>
	{/snippet}
</EntityFormLayout>
