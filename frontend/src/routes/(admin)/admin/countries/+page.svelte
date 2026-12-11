<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Pencil,
		Trash2,
		AlertTriangle,
		Globe2,
		Loader2,
		Inbox,
		MapPin,
		X,
		Search
	} from 'lucide-svelte';
	import type { AdminCountryRow } from './_lib/types';

	let rows = $state<AdminCountryRow[]>([]);
	let loading = $state(true);
	let togglingId = $state<string | null>(null);

	// Safe soft-delete modal state
	let deleteTarget = $state<AdminCountryRow | null>(null);
	let deleting = $state(false);
	let deleteConflictMsg = $state<string | null>(null);
	let canForceArchive = $state(false);

	// Search & status filters
	let searchQuery = $state('');
	let statusFilter = $state<'all' | 'active' | 'inactive'>('all');

	const activeCount = $derived(rows.filter((r) => r.is_active).length);
	const inactiveCount = $derived(rows.length - activeCount);

	const filteredRows = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return rows.filter((r) => {
			if (statusFilter === 'active' && !r.is_active) return false;
			if (statusFilter === 'inactive' && r.is_active) return false;
			if (!q) return true;
			return (
				r.name.toLowerCase().includes(q) ||
				r.code.toLowerCase().includes(q) ||
				(r.currency_code || '').toLowerCase().includes(q) ||
				(r.phone_code || '').toLowerCase().includes(q)
			);
		});
	});

	async function load() {
		loading = true;
		try {
			const res = await api.get<AdminCountryRow[]>('/admin/countries');
			if (res.success && Array.isArray(res.data)) {
				rows = res.data;
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load countries');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
	});

	async function toggleActive(row: AdminCountryRow) {
		if (togglingId) return;
		togglingId = row.id;
		const nextActive = !row.is_active;
		try {
			await api.patch(`/admin/countries/${row.id}/toggle`, { is_active: nextActive });
			rows = rows.map((r) => (r.id === row.id ? { ...r, is_active: nextActive } : r));
			toast.success(`${row.name} (${row.code}) ${nextActive ? 'activated' : 'deactivated'}`);
			await country.init();
		} catch (err: any) {
			toast.error(err?.message || 'Could not toggle country');
		} finally {
			togglingId = null;
		}
	}

	function openDeleteDialog(row: AdminCountryRow) {
		deleteTarget = row;
		deleteConflictMsg = null;
		canForceArchive = false;
	}

	function closeDeleteDialog() {
		if (deleting) return;
		deleteTarget = null;
		deleteConflictMsg = null;
		canForceArchive = false;
	}

	async function confirmDeleteCountry(force = false) {
		if (!deleteTarget || deleting) return;
		const target = deleteTarget;
		deleting = true;
		deleteConflictMsg = null;
		try {
			const url = force
				? `/admin/countries/${target.id}?force=true`
				: `/admin/countries/${target.id}`;
			const res = await api.delete(url);
			if (res.success) {
				rows = rows.filter((r) => r.id !== target.id);
				toast.success(
					res.message || `${target.name} (${target.code}) archived successfully`
				);
				deleteTarget = null;
				deleteConflictMsg = null;
				canForceArchive = false;
				await country.init();
			} else {
				const msg = res.error || res.message || 'Could not archive country';
				toast.error(msg);
			}
		} catch (err: any) {
			const msg = err?.message || 'Could not archive country';
			toast.error(msg);
			const isConflict =
				(err instanceof ApiError && err.status === 409) || err?.status === 409;
			if (isConflict) {
				deleteConflictMsg = msg;
				canForceArchive =
					!force &&
					(/force\s*=\s*true/i.test(msg) ||
						Boolean(err?.extra?.force_allowed) ||
						Boolean(err?.extra?.can_force));
			}
		} finally {
			deleting = false;
		}
	}
</script>

<div class="space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-lg font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<Globe2 class="h-5 w-5 text-[#5B4DFF]" />
				{t('ui_countries')}
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				{t('ui_countries_subtitle')}
			</p>
		</div>
		<a href="/admin/countries/new">
			<Button
				size="sm"
				class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			>
				<Plus class="h-3.5 w-3.5 mr-1.5" />
				{t('ui_add_country')}
			</Button>
		</a>
	</div>

	<!-- Search & Status Filter Toolbar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="inline-flex items-center gap-1 rounded-xl bg-slate-100 dark:bg-slate-800/80 p-1">
			<button
				type="button"
				onclick={() => (statusFilter = 'all')}
				class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {statusFilter === 'all'
					? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-2xs'
					: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
			>
				All ({rows.length})
			</button>
			<button
				type="button"
				onclick={() => (statusFilter = 'active')}
				class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {statusFilter === 'active'
					? 'bg-emerald-600 text-white shadow-2xs'
					: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
			>
				Active ({activeCount})
			</button>
			<button
				type="button"
				onclick={() => (statusFilter = 'inactive')}
				class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {statusFilter === 'inactive'
					? 'bg-slate-700 text-white shadow-2xs'
					: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
			>
				Inactive ({inactiveCount})
			</button>
		</div>

		<div class="relative w-full sm:w-72">
			<Search class="h-3.5 w-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<Input
				bind:value={searchQuery}
				placeholder="Search country, ISO code, currency, +dial..."
				class="h-9 pl-8 pr-7 text-xs rounded-xl"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
					aria-label="Clear search"
				>
					<X class="h-3.5 w-3.5" />
				</button>
			{/if}
		</div>
	</div>

	<Card class="border-slate-200 dark:border-slate-800">
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-16 text-slate-400">
					<Loader2 class="h-5 w-5 animate-spin" />
				</div>
			{:else if filteredRows.length === 0}
				<div class="flex flex-col items-center justify-center py-16 text-slate-400 gap-2">
					<Inbox class="h-8 w-8" />
					<p class="text-xs font-semibold">
						{rows.length === 0 ? t('ui_no_countries_yet') : 'No matching countries found'}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left text-xs">
						<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 dark:text-slate-400">
							<tr>
								<th class="px-4 py-2.5 font-semibold">Country</th>
								<th class="px-4 py-2.5 font-semibold">Currency</th>
								<th class="px-4 py-2.5 font-semibold">Phone</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_distance_unit')}</th>
								<th class="px-4 py-2.5 font-semibold">Tax</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_map_center')}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_status_label')}</th>
								<th class="px-4 py-2.5 font-semibold text-right">{t('ui_actions')}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each filteredRows as row (row.id)}
								<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
									<td class="px-4 py-2.5">
										<div class="flex items-center gap-2.5">
											<CountryFlag code={row.code} size="md" />
											<div>
												<div class="font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
													<span>{row.name}</span>
													<span class="px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 font-mono text-[10px] font-bold text-slate-600 dark:text-slate-300">
														{row.code}
													</span>
												</div>
												<div class="text-[11px] text-slate-400">{row.timezone}</div>
											</div>
										</div>
									</td>
									<td class="px-4 py-2.5 whitespace-nowrap">
										<span class="font-mono font-bold text-slate-800 dark:text-slate-200">{row.currency_symbol}</span>
										<span class="text-slate-500 dark:text-slate-400 ml-1">{row.currency_code}</span>
									</td>
									<td class="px-4 py-2.5 font-mono whitespace-nowrap">{row.phone_code}</td>
									<td class="px-4 py-2.5 capitalize">{row.distance_unit}</td>
									<td class="px-4 py-2.5 whitespace-nowrap">
										{#if row.tax_rules?.vat_pct != null}
											<span class="font-semibold text-slate-700 dark:text-slate-200">
												{row.tax_rules.vat_pct}%
											</span>
											<span class="text-slate-400 ml-1">
												{row.tax_rules.label || row.tax_rules.tax_label || 'VAT'}
												{row.tax_rules.tax_inclusive ? '(incl.)' : '(excl.)'}
											</span>
										{:else}
											<span class="text-slate-400">—</span>
										{/if}
									</td>
									<td class="px-4 py-2.5 whitespace-nowrap">
										{#if row.default_lat != null && row.default_lng != null}
											<span class="inline-flex items-center gap-1 text-slate-500 dark:text-slate-400 font-mono text-[11px]">
												<MapPin class="h-3 w-3 shrink-0" />
												{row.default_lat.toFixed(3)}, {row.default_lng.toFixed(3)}
											</span>
										{:else}
											<span class="text-slate-400">—</span>
										{/if}
									</td>
									<td class="px-4 py-2.5">
										<div class="flex items-center gap-2 flex-wrap">
											<Switch
												checked={row.is_active}
												disabled={togglingId === row.id}
												onCheckedChange={() => toggleActive(row)}
												aria-label={`Toggle ${row.name} active status`}
											/>
											<span
												class="text-[11px] font-bold {row.is_active
													? 'text-emerald-700 dark:text-emerald-400'
													: 'text-slate-400'}"
											>
												{row.is_active ? 'Active' : 'Inactive'}
											</span>
											{#if row.operating_status === 'soft_launch'}
												<span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30">
													Soft Launch
												</span>
											{:else if row.operating_status === 'paused'}
												<span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-rose-50 text-rose-700 border border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30">
													Paused
												</span>
											{:else if row.is_active}
												<span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30">
													Live
												</span>
											{/if}
										</div>
									</td>
									<td class="px-4 py-2.5 text-right">
										<div class="inline-flex items-center justify-end gap-1.5">
											<a
												href="/admin/countries/{row.id}/edit"
												class="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
											>
												<Pencil class="h-3 w-3" />
												{t('ui_edit_label')}
											</a>
											<button
												type="button"
												onclick={() => openDeleteDialog(row)}
												title={`Delete ${row.name}`}
												aria-label={`Delete ${row.name}`}
												class="inline-flex items-center justify-center rounded-lg border border-rose-200/80 dark:border-rose-500/30 bg-rose-50/60 dark:bg-rose-500/10 px-2 py-1 text-[11px] font-bold text-rose-600 dark:text-rose-400 hover:bg-rose-100 dark:hover:bg-rose-500/20 transition-colors cursor-pointer"
											>
												<Trash2 class="h-3.5 w-3.5" />
											</button>
										</div>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Safe Soft-Delete Country Confirmation Dialog -->
<Dialog.Root
	open={Boolean(deleteTarget)}
	onOpenChange={(open) => {
		if (!open) closeDeleteDialog();
	}}
>
	<Dialog.Content class="max-w-md">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2 text-rose-600 dark:text-rose-400">
				<AlertTriangle class="h-5 w-5 shrink-0" />
				<span>Archive Country</span>
			</Dialog.Title>
		</Dialog.Header>

		{#if deleteTarget}
			<div class="space-y-3 text-sm text-slate-600 dark:text-slate-300">
				<p>
					Are you sure you want to archive
					<strong class="text-slate-900 dark:text-white">
						{deleteTarget.name} ({deleteTarget.code})
					</strong>? This soft-deletes the country and removes it from active marketplaces.
				</p>

				{#if deleteConflictMsg}
					<div class="rounded-xl border border-amber-300/80 bg-amber-50 p-3 text-xs text-amber-900 dark:border-amber-500/40 dark:bg-amber-950/40 dark:text-amber-200">
						<div class="font-bold mb-1 flex items-center gap-1.5">
							<AlertTriangle class="h-3.5 w-3.5 shrink-0" />
							<span>Cannot archive normally</span>
						</div>
						<p class="leading-relaxed">{deleteConflictMsg}</p>
					</div>
				{/if}
			</div>
		{/if}

		<Dialog.Footer class="gap-2">
			<Button variant="outline" disabled={deleting} onclick={closeDeleteDialog}>
				Cancel
			</Button>
			{#if canForceArchive}
				<Button
					variant="destructive"
					disabled={deleting}
					onclick={() => confirmDeleteCountry(true)}
				>
					{#if deleting}
						<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
					{:else}
						<Trash2 class="mr-1.5 h-4 w-4" />
					{/if}
					<span>{deleting ? 'Archiving...' : 'Force Archive'}</span>
				</Button>
			{:else}
				<Button
					variant="destructive"
					disabled={deleting}
					onclick={() => confirmDeleteCountry(false)}
				>
					{#if deleting}
						<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
					{:else}
						<Trash2 class="mr-1.5 h-4 w-4" />
					{/if}
					<span>{deleting ? 'Archiving...' : 'Archive Country'}</span>
				</Button>
			{/if}
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
