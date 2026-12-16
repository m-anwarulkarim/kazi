<script lang="ts">
	import { Search, Check, Lock } from 'lucide-svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import {
		ADMIN_PERMISSION_MODULES,
		ADMIN_ROLE_PRESETS,
		type AdminPermissionModule
	} from '$lib/rbac/admin-permissions';
	import { ALL_ACTIONS, hasPermission, type PermissionAction } from '$lib/rbac/matcher';

	interface Props {
		selected: string[];
		onchange: (next: string[]) => void;
		disabled?: boolean;
	}

	let { selected = $bindable([]), onchange, disabled = false }: Props = $props();

	let search = $state('');

	const ACTION_LABELS: Record<PermissionAction, string> = {
		view: 'View',
		create: 'Create',
		edit: 'Edit',
		delete: 'Delete',
		approve: 'Approve',
		manage_panel: 'Merchant Panel'
	};

	let visibleModules = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return ADMIN_PERMISSION_MODULES;
		return ADMIN_PERMISSION_MODULES.filter(
			(m) =>
				m.label.toLowerCase().includes(q) ||
				m.group.toLowerCase().includes(q) ||
				m.key.toLowerCase().includes(q)
		);
	});

	let groupedModules = $derived.by(() => {
		const map = new Map<string, AdminPermissionModule[]>();
		for (const mod of visibleModules) {
			const list = map.get(mod.group) ?? [];
			list.push(mod);
			map.set(mod.group, list);
		}
		return Array.from(map.entries());
	});

	function canGrant(modKey: string, action: PermissionAction): boolean {
		if (disabled) return false;
		if (auth.isSuperUser) return true;
		if (modKey === 'admin.roles') return false;
		return auth.hasPermission(`${modKey}.${action}`);
	}

	function isChecked(modKey: string, action: PermissionAction): boolean {
		return hasPermission(selected, `${modKey}.${action}`);
	}

	function toggleAction(mod: AdminPermissionModule, action: PermissionAction) {
		if (!canGrant(mod.key, action)) return;
		const key = `${mod.key}.${action}`;
		const currentlyOn = isChecked(mod.key, action);

		// Expand wildcard if present so toggling a single cell works cleanly
		let next = selected.filter((p) => p !== '*' && p !== `${mod.key}.*`);
		if (selected.includes('*')) {
			for (const m of ADMIN_PERMISSION_MODULES) {
				for (const a of m.actions) {
					const k = `${m.key}.${a}`;
					if (!next.includes(k)) next.push(k);
				}
			}
		} else if (selected.includes(`${mod.key}.*`)) {
			for (const a of mod.actions) {
				const k = `${mod.key}.${a}`;
				if (!next.includes(k)) next.push(k);
			}
		}

		if (currentlyOn) {
			next = next.filter((p) => p !== key);
		} else {
			if (!next.includes(key)) next.push(key);
			// Auto-enable view when enabling create/edit/delete/approve
			if (action !== 'view' && mod.actions.includes('view') && canGrant(mod.key, 'view')) {
				if (!next.includes(`${mod.key}.view`)) next.push(`${mod.key}.view`);
			}
		}
		const unique = Array.from(new Set(next));
		selected = unique;
		onchange(unique);
	}

	function toggleRowAll(mod: AdminPermissionModule) {
		const grantable = mod.actions.filter((a) => canGrant(mod.key, a));
		if (!grantable.length) return;
		const allOn = grantable.every((a) => isChecked(mod.key, a));

		let next = selected.filter(
			(p) => p !== `${mod.key}.*` && !mod.actions.some((a) => p === `${mod.key}.${a}`)
		);
		if (selected.includes('*')) {
			next = [];
			for (const m of ADMIN_PERMISSION_MODULES) {
				if (m.key === mod.key) continue;
				for (const a of m.actions) next.push(`${m.key}.${a}`);
			}
		}
		if (!allOn) {
			for (const a of grantable) {
				next.push(`${mod.key}.${a}`);
			}
		}
		const unique = Array.from(new Set(next));
		selected = unique;
		onchange(unique);
	}

	function applyPreset(tokens: string[]) {
		if (disabled) return;
		let next: string[];
		if (auth.isSuperUser) {
			next = [...tokens];
		} else {
			// Filter preset tokens to only what the current admin is allowed to grant
			next = [];
			for (const m of ADMIN_PERMISSION_MODULES) {
				if (m.key === 'admin.roles') continue;
				for (const a of m.actions) {
					const k = `${m.key}.${a}`;
					if (hasPermission(tokens, k) && auth.hasPermission(k)) {
						next.push(k);
					}
				}
			}
		}
		selected = next;
		onchange(next);
	}
</script>

<div class="space-y-3">
	<!-- Presets -->
	<div class="flex flex-wrap items-center gap-1.5">
		<span class="text-[11px] font-bold text-slate-500 mr-1">Presets:</span>
		{#each ADMIN_ROLE_PRESETS as preset (preset.key)}
			{#if preset.key !== 'super_admin' || auth.isSuperUser}
				<button
					type="button"
					{disabled}
					onclick={() => applyPreset(preset.tokens)}
					title={preset.description}
					class="cursor-pointer rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1 text-[11px] font-semibold text-slate-700 dark:text-slate-300 hover:border-indigo-400 hover:text-indigo-600 disabled:opacity-40"
				>
					{preset.label}
				</button>
			{/if}
		{/each}
		{#if selected.length > 0 && !disabled}
			<button
				type="button"
				onclick={() => {
					selected = [];
					onchange([]);
				}}
				class="cursor-pointer rounded-lg px-2 py-1 text-[11px] font-semibold text-rose-600 hover:bg-rose-50"
			>
				Clear all
			</button>
		{/if}
	</div>

	<!-- Search -->
	<div class="relative">
		<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-slate-400" />
		<input
			type="text"
			bind:value={search}
			placeholder="Filter modules (e.g. orders, finance, catalog, settings)..."
			class="w-full pl-8 pr-3 py-1.5 text-xs rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700"
		/>
	</div>

	<!-- Module × Action Matrix -->
	<div class="overflow-x-auto rounded-xl border border-slate-200 dark:border-slate-800 max-h-[380px] overflow-y-auto">
		<table class="w-full text-left text-xs">
			<thead class="sticky top-0 z-10 bg-slate-50 dark:bg-slate-900 text-[10px] font-bold uppercase tracking-wide text-slate-500 border-b border-slate-200 dark:border-slate-800">
				<tr>
					<th class="px-3 py-2">Admin Menu / Module</th>
					{#each ALL_ACTIONS as act}
						<th class="px-1.5 py-2 text-center w-14">{ACTION_LABELS[act]}</th>
					{/each}
					<th class="px-2.5 py-2 text-right w-14">Row</th>
				</tr>
			</thead>
			<tbody class="divide-y divide-slate-100 dark:divide-slate-800 bg-white dark:bg-slate-950">
				{#each groupedModules as [groupName, mods]}
					<tr class="bg-slate-50/80 dark:bg-slate-900/60">
						<td colspan={ALL_ACTIONS.length + 2} class="px-3 py-1 text-[10px] font-black uppercase tracking-wider text-slate-400">
							{groupName}
						</td>
					</tr>
					{#each mods as mod (mod.key)}
						{@const rowAllOn = mod.actions
							.filter((a) => canGrant(mod.key, a))
							.every((a) => isChecked(mod.key, a))}
						<tr class="hover:bg-slate-50/50 dark:hover:bg-slate-900/40">
							<td class="px-3 py-2">
								<p class="font-semibold text-slate-800 dark:text-slate-200">{mod.label}</p>
								<code class="text-[10px] text-slate-400 font-mono">{mod.key}</code>
							</td>
							{#each ALL_ACTIONS as act}
								<td class="px-1.5 py-2 text-center">
									{#if mod.actions.includes(act)}
										{@const checked = isChecked(mod.key, act)}
										{@const allowed = canGrant(mod.key, act)}
										<button
											type="button"
											disabled={!allowed}
											onclick={() => toggleAction(mod, act)}
											title={!allowed ? 'Requires higher privilege to grant' : `${mod.label}: ${act}`}
											class="inline-flex h-5 w-5 items-center justify-center rounded-md border transition-colors {checked
												? 'border-indigo-600 bg-indigo-600 text-white'
												: 'border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-900 text-transparent hover:border-slate-400'} {!allowed
												? 'opacity-40 cursor-not-allowed'
												: 'cursor-pointer'}"
										>
											{#if !allowed}
												<Lock class="h-3 w-3 text-slate-400" />
											{:else}
												<Check class="h-3 w-3" />
											{/if}
										</button>
									{:else}
										<span class="text-slate-300 dark:text-slate-700">—</span>
									{/if}
								</td>
							{/each}
							<td class="px-2.5 py-2 text-right">
								<button
									type="button"
									disabled={disabled || (!auth.isSuperUser && mod.key === 'admin.roles')}
									onclick={() => toggleRowAll(mod)}
									class="cursor-pointer rounded px-1.5 py-0.5 text-[10px] font-bold transition-colors disabled:opacity-40 {rowAllOn
										? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-300'
										: 'bg-slate-100 text-slate-500 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-400'}"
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
</div>
