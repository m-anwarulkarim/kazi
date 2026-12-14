<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import {
		Layers,
		ChevronDown,
		Sliders,
		Loader2,
		Inbox,
		RefreshCw,
		CheckCircle2,
		Plus,
		Pencil,
		Trash2,
		Archive,
		RotateCcw,
		MapPin,
		X,
		Search,
		Store
	} from 'lucide-svelte';
	import {
		STATUS_OPTIONS,
		resolveIcon,
		type LifecycleStatus,
		type ServiceTreeNode,
		type VerticalTreeNode,
		type ZoneRow
	} from './_lib/constants';

	// Concrete country selector (never ambiguous "All Countries" mode)
	let selectedCountryCode = $state<string>('');
	let selectedCountry = $derived.by(() => {
		const list = country.countries;
		if (!list.length) return country.current;
		return (
			list.find((c) => c.code === selectedCountryCode) ??
			(!country.isGlobalView ? list.find((c) => c.code === country.code) : undefined) ??
			list[0]
		);
	});

	let serviceTree = $state<VerticalTreeNode[]>([]);
	let loading = $state(true);
	let activeVerticalId = $state<string | null>(null);
	let didInitAccordion = $state(false);
	let showArchived = $state(false);
	let searchQuery = $state('');
	let statusFilter = $state<'all' | LifecycleStatus>('all');

	// Zone-Service overrides
	let zones = $state<ZoneRow[]>([]);
	let selectedZoneId = $state<string>('');
	let zoneOverrides = $state<Record<string, { status: LifecycleStatus; is_active: boolean; inherited: boolean }>>({});
	let zonesForSelectedCountry = $derived(
		zones.filter((z) => !selectedCountry?.code || z.country_code === selectedCountry.code)
	);
	let selectedZoneLabel = $derived.by(() => {
		if (!selectedZoneId) return 'All zones';
		const z = zonesForSelectedCountry.find((x) => x.id === selectedZoneId);
		return z ? `${z.name} — ${z.city_name}` : 'All zones';
	});

	// Destructive Delete confirmation dialog only
	let deleteTarget = $state<{ kind: 'vertical' | 'service'; id: string; name: string } | null>(null);
	let deleting = $state(false);

	let totalServices = $derived(serviceTree.reduce((sum, v) => sum + (v.services?.length || 0), 0));
	let enabledServices = $derived(
		serviceTree.reduce((sum, v) => sum + (v.services || []).filter((s) => s.country_enabled).length, 0)
	);

	function countryHeaders(): Record<string, string> {
		const c = selectedCountry;
		const h: Record<string, string> = {};
		if (c?.id) h['X-Country-ID'] = c.id;
		if (c?.code) h['X-Country-Code'] = c.code;
		return h;
	}

	async function loadServiceTree() {
		loading = true;
		try {
			const qs = showArchived ? '?include_deleted=true' : '';
			const res = await api.get<VerticalTreeNode[]>(`/admin/verticals-tree${qs}`, countryHeaders());
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data.map((v) => ({ ...v, services: v.services || [] }));
				if (!didInitAccordion && serviceTree.length > 0) {
					activeVerticalId = serviceTree[0].id;
					didInitAccordion = true;
				}
			} else {
				toast.error(res.error || 'Failed to load Verticals & Services');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load Verticals & Services');
		} finally {
			loading = false;
		}
		if (selectedZoneId) {
			void loadZoneServices();
		}
	}

	function toggleShowArchived() {
		showArchived = !showArchived;
		void loadServiceTree();
	}

	async function loadZones() {
		try {
			const res = await api.get<ZoneRow[]>('/admin/zones');
			if (res.success && Array.isArray(res.data)) {
				zones = res.data;
			}
		} catch {
			zones = [];
		}
	}

	async function handleZoneChange(zoneId: string) {
		selectedZoneId = zoneId === '__all__' ? '' : zoneId;
		zoneOverrides = {};
		if (selectedZoneId) {
			await loadZoneServices();
		}
	}

	async function loadZoneServices() {
		if (!selectedZoneId) return;
		try {
			const res = await api.get<
				Array<{ service_id: string; status: LifecycleStatus; is_active: boolean; inherited_active: boolean }>
			>(`/admin/zones/${selectedZoneId}/services`, countryHeaders());
			if (res.success && Array.isArray(res.data)) {
				const map: typeof zoneOverrides = {};
				for (const row of res.data) {
					map[row.service_id] = {
						status: row.status || (row.is_active ? 'active' : 'inactive'),
						is_active: row.is_active,
						inherited: row.inherited_active
					};
				}
				zoneOverrides = map;
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not load zone service overrides');
		}
	}

	function handleCountryChange(code: string) {
		selectedCountryCode = code;
		selectedZoneId = '';
		zoneOverrides = {};
		if (!country.isGlobalView && country.code !== code) {
			country.select(code);
		}
		void loadServiceTree();
	}

	function toggleVerticalExpanded(id: string) {
		activeVerticalId = activeVerticalId === id ? null : id;
	}

	let filteredTree = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return serviceTree
			.map((v) => {
				const verticalMatches = !q || v.name.toLowerCase().includes(q) || v.slug.toLowerCase().includes(q);
				const services = (v.services || []).filter((s) => {
					const st = effectiveServiceStatus(s);
					if (statusFilter !== 'all' && st !== statusFilter) return false;
					if (!q) return true;
					return verticalMatches || s.name.toLowerCase().includes(q) || s.slug.toLowerCase().includes(q);
				});
				if (q && !verticalMatches && services.length === 0) return null;
				if (statusFilter !== 'all' && services.length === 0) return null;
				return { ...v, services };
			})
			.filter((v): v is VerticalTreeNode => v !== null);
	});

	function isVerticalOpen(id: string): boolean {
		if (searchQuery.trim().length > 0 || statusFilter !== 'all') return true;
		return activeVerticalId === id;
	}

	function effectiveServiceStatus(svc: ServiceTreeNode): LifecycleStatus {
		if (selectedZoneId) {
			return zoneOverrides[svc.id]?.status ?? (svc.country_enabled ? 'active' : 'inactive');
		}
		return svc.status ?? (svc.country_enabled ? 'active' : 'inactive');
	}

	function statusLabel(st: LifecycleStatus): string {
		return STATUS_OPTIONS.find((o) => o.value === st)?.label ?? 'Active';
	}

	async function setServiceStatus(svc: ServiceTreeNode, status: LifecycleStatus) {
		const c = selectedCountry;
		if (!c?.id) {
			toast.error('Select a country first');
			return;
		}
		const isActive = status === 'active';

		if (selectedZoneId) {
			const prev = zoneOverrides[svc.id];
			zoneOverrides = { ...zoneOverrides, [svc.id]: { status, is_active: isActive, inherited: false } };
			try {
				await api.put(
					`/admin/zones/${selectedZoneId}/services/${svc.id}`,
					{ status, is_active: isActive, config: {} },
					countryHeaders()
				);
				toast.success(`${svc.name} set to ${status} for this zone`);
			} catch (err: any) {
				zoneOverrides = { ...zoneOverrides, [svc.id]: prev } as typeof zoneOverrides;
				toast.error(err?.message || 'Could not update zone service override');
			}
			return;
		}

		const prevStatus = svc.status;
		const prevEnabled = svc.country_enabled;
		svc.status = status;
		svc.country_enabled = isActive;
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: c.id,
					status,
					is_active: isActive,
					sort_order: svc.country_sort_order,
					config: svc.country_config || {}
				},
				countryHeaders()
			);
			toast.success(`${svc.name} set to ${status} for ${c.code}`);
		} catch (err: any) {
			svc.status = prevStatus;
			svc.country_enabled = prevEnabled;
			toast.error(err?.message || 'Could not update service');
		}
	}

	async function updateServiceSortOrder(svc: ServiceTreeNode, value: number) {
		const c = selectedCountry;
		if (!c?.id) return;
		svc.country_sort_order = value;
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: c.id,
					is_active: svc.country_enabled,
					sort_order: value,
					config: svc.country_config || {}
				},
				countryHeaders()
			);
		} catch (err: any) {
			toast.error(err?.message || 'Could not update sort order');
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const url =
				deleteTarget.kind === 'vertical'
					? `/admin/verticals/${deleteTarget.id}`
					: `/admin/vertical-services/${deleteTarget.id}`;
			const res = await api.delete(url);
			if (!res.success) throw new Error(res.error || `Failed to delete ${deleteTarget.kind}`);
			toast.success(`${deleteTarget.kind === 'vertical' ? 'Vertical' : 'Service'} deleted`);
			deleteTarget = null;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not delete');
		} finally {
			deleting = false;
		}
	}

	async function restoreVertical(id: string) {
		try {
			const res = await api.post(`/admin/verticals/${id}/restore`, {});
			if (!res.success) throw new Error(res.error || 'Failed to restore vertical');
			toast.success('Vertical restored');
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not restore vertical');
		}
	}

	async function restoreService(id: string) {
		try {
			const res = await api.post(`/admin/vertical-services/${id}/restore`, {});
			if (!res.success) throw new Error(res.error || 'Failed to restore service');
			toast.success('Service restored');
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not restore service');
		}
	}

	onMount(async () => {
		if (!country.loaded) {
			await country.init();
		}
		selectedCountryCode =
			(!country.isGlobalView && country.code) || country.countries[0]?.code || 'BD';
		await Promise.all([loadServiceTree(), loadZones()]);
	});
</script>

<svelte:head>
	<title>Verticals &amp; Services | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-24">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Layers class="w-5 h-5" />
				</span>
				<span>Verticals &amp; Services</span>
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				Manage the root Vertical → Service hierarchy, toggle active services per country, set display order, and configure vertical-specific merchant onboarding fields.
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<!-- Concrete Country Selector (shadcn Select — zero native select) -->
			<Select.Root
				type="single"
				value={selectedCountry?.code || ''}
				onValueChange={(v) => {
					if (v) handleCountryChange(v);
				}}
			>
				<Select.Trigger
					aria-label="Select country to configure"
					class="h-8 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border-emerald-200/80 dark:border-emerald-800 px-2.5 text-xs font-bold text-emerald-700 dark:text-emerald-300 gap-1.5"
				>
					<span class="inline-flex items-center gap-1.5">
						<CountryFlag code={selectedCountry?.code} size="xs" />
						<span>{selectedCountry?.name || 'Country'} ({selectedCountry?.code || ''})</span>
					</span>
				</Select.Trigger>
				<Select.Content class="rounded-xl">
					{#each country.countries as c (c.code)}
						<Select.Item value={c.code} label={`${c.name} (${c.code})`}>
							{c.name} ({c.code})
						</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>

			<!-- Zone Filter (shadcn Select — zero native select) -->
			<Select.Root
				type="single"
				value={selectedZoneId || '__all__'}
				onValueChange={(v) => {
					if (v) void handleZoneChange(v);
				}}
			>
				<Select.Trigger
					aria-label="Filter by zone"
					class="h-8 rounded-xl bg-indigo-50 dark:bg-indigo-950/50 border-indigo-200/80 dark:border-indigo-800 px-2.5 text-xs font-bold text-indigo-700 dark:text-indigo-300 gap-1.5 max-w-[13rem]"
				>
					<span class="inline-flex items-center gap-1.5 truncate">
						<MapPin class="w-3.5 h-3.5 shrink-0" />
						<span class="truncate">{selectedZoneLabel}</span>
					</span>
				</Select.Trigger>
				<Select.Content class="rounded-xl max-h-72">
					<Select.Item value="__all__" label="All zones (country-level)">
						All zones (country-level)
					</Select.Item>
					{#each zonesForSelectedCountry as z (z.id)}
						<Select.Item value={z.id} label={`${z.name} — ${z.city_name}`}>
							{z.name} — {z.city_name}
						</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>

			<Button
				variant="outline"
				size="sm"
				onclick={toggleShowArchived}
				class="h-8 rounded-xl text-xs font-bold cursor-pointer {showArchived ? 'bg-slate-900 text-white hover:bg-slate-800 dark:bg-white dark:text-slate-900' : ''}"
			>
				<Archive class="w-3.5 h-3.5 mr-1.5" />
				{showArchived ? 'Showing Archived' : 'Show Archived'}
			</Button>

			<Button variant="outline" size="sm" onclick={loadServiceTree} disabled={loading} class="h-8 rounded-xl text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
			</Button>

			<a
				href="/admin/verticals-tree/verticals/new"
				class="inline-flex items-center justify-center h-8 px-3 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white transition-colors"
			>
				<Plus class="w-3.5 h-3.5 mr-1" />
				Add Vertical
			</a>
		</div>
	</div>

	{#if country.isGlobalView}
		<div class="rounded-xl border border-amber-200 dark:border-amber-800/70 bg-amber-50/80 dark:bg-amber-950/30 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-200 flex items-center justify-between gap-2">
			<span>
				Topbar is set to <strong>All Countries</strong>. Service toggles and onboarding fields are per-country, so you are editing <strong>{selectedCountry?.name} ({selectedCountry?.code})</strong> below.
			</span>
		</div>
	{/if}

	{#if selectedZoneId}
		<div class="rounded-xl border border-indigo-200 dark:border-indigo-800/70 bg-indigo-50/80 dark:bg-indigo-950/30 px-4 py-2.5 text-xs text-indigo-800 dark:text-indigo-200 flex items-center justify-between gap-2">
			<span>
				Editing status for zone <strong>{zones.find((z) => z.id === selectedZoneId)?.name}</strong> — status changes below apply only to this zone and override the country-level default.
			</span>
		</div>
	{/if}

	<!-- KPI Summary -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Root Verticals</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white mt-0.5">{serviceTree.length}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-indigo-50 dark:bg-indigo-950/50 text-indigo-600 dark:text-indigo-400 flex items-center justify-center">
					<Layers class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Total Services</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white mt-0.5">{totalServices}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center">
					<Sliders class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
						Enabled in {selectedCountry?.code || 'Country'}
					</p>
					<p class="text-2xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5">{enabledServices}</p>
				</div>
				<span class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5" />
				</span>
			</CardContent>
		</Card>
	</div>

	<!-- Search & Status Filter Toolbar -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="relative flex-1 min-w-[220px] max-w-md">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder="Search verticals or services (e.g. grocery, pharmacy, ride)..."
				class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:border-[#5B4DFF] focus:outline-none"
			/>
			{#if searchQuery}
				<button
					type="button"
					onclick={() => (searchQuery = '')}
					aria-label="Clear search"
					class="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
		</div>

		<div class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1">
			{#each [
				{ id: 'all', label: 'All' },
				{ id: 'active', label: 'Active' },
				{ id: 'inactive', label: 'Inactive' },
				{ id: 'suspended', label: 'Suspended' }
			] as f (f.id)}
				<button
					type="button"
					onclick={() => (statusFilter = f.id as 'all' | LifecycleStatus)}
					class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition-colors cursor-pointer {statusFilter === f.id
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
				>
					{f.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Vertical -> Service Dynamic Tree -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
		<CardContent class="p-4 sm:p-5 space-y-2.5">
			{#if loading}
				<div class="flex items-center justify-center py-14 text-slate-400">
					<Loader2 class="w-5 h-5 animate-spin mr-2" />
					<span class="text-xs font-semibold">Loading Verticals &amp; Services...</span>
				</div>
			{:else if filteredTree.length === 0}
				<div class="flex flex-col items-center justify-center py-14 text-slate-400 gap-2">
					<Inbox class="w-8 h-8" />
					<p class="text-xs font-semibold">
						{searchQuery || statusFilter !== 'all' ? 'No verticals or services match your filter' : 'No verticals configured yet'}
					</p>
					{#if searchQuery || statusFilter !== 'all'}
						<Button variant="outline" size="sm" onclick={() => { searchQuery = ''; statusFilter = 'all'; }} class="rounded-xl text-xs cursor-pointer">
							Reset Filters
						</Button>
					{/if}
				</div>
			{:else}
				<div class="space-y-2.5">
					{#each filteredTree as v (v.id)}
						{@const VIcon = resolveIcon(v.icon, Layers)}
						{@const open = isVerticalOpen(v.id)}
						{@const countryParam = selectedCountry?.code ? `&country=${encodeURIComponent(selectedCountry.code)}` : ''}
						<div class="rounded-xl border transition-colors overflow-hidden {open
							? 'border-[#5B4DFF]/40 dark:border-indigo-500/40 shadow-xs'
							: 'border-slate-200 dark:border-slate-700/80'} {v.deleted_at ? 'opacity-60' : ''}">
							<div
								class="w-full flex flex-wrap items-center justify-between gap-2 px-4 py-3 transition-colors {open
									? 'bg-indigo-50/50 dark:bg-indigo-950/25'
									: 'bg-slate-50/80 dark:bg-slate-800/50 hover:bg-slate-100/80 dark:hover:bg-slate-800'}"
							>
								<button
									type="button"
									onclick={() => toggleVerticalExpanded(v.id)}
									aria-expanded={open}
									aria-label="Toggle {v.name}"
									class="flex items-center gap-2.5 text-sm font-bold text-slate-900 dark:text-white cursor-pointer flex-1 text-left"
								>
									<ChevronDown class="w-4 h-4 text-slate-500 transition-transform shrink-0 {open ? '' : '-rotate-90'}" />
									<span class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center shrink-0">
										<VIcon class="w-3.5 h-3.5" />
									</span>
									<span class={v.deleted_at ? 'line-through' : ''}>{v.name}</span>
									<span class="text-[11px] font-mono font-normal text-slate-400">({v.slug})</span>
									{#if v.deleted_at}
										<span class="text-[10px] font-bold uppercase tracking-wide text-rose-500 bg-rose-50 dark:bg-rose-950/40 rounded px-1.5 py-0.5">Archived</span>
									{/if}
								</button>

								<div class="flex items-center gap-2">
									{#if !v.deleted_at}
										<span class="rounded-full bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2.5 py-0.5 text-[11px] font-bold text-slate-600 dark:text-slate-300">
											{v.services.filter((s) => effectiveServiceStatus(s) === 'active').length} / {v.services.length} active
										</span>
										<a
											href={`/admin/verticals-tree/services/new?vertical=${encodeURIComponent(v.id)}${countryParam}`}
											class="inline-flex items-center justify-center h-7 px-2.5 text-[11px] font-bold rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
										>
											<Plus class="w-3 h-3 mr-1" />
											Add Service
										</a>
										<a
											href={`/admin/verticals-tree/verticals/${v.id}/edit`}
											aria-label="Edit {v.name}"
											title="Edit vertical"
											class="inline-flex items-center justify-center p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-white hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors"
										>
											<Pencil class="w-3.5 h-3.5" />
										</a>
										<button
											type="button"
											aria-label="Delete {v.name}"
											title="Delete vertical"
											onclick={() => (deleteTarget = { kind: 'vertical', id: v.id, name: v.name })}
											class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
										>
											<Trash2 class="w-3.5 h-3.5" />
										</button>
									{:else}
										<Button
											type="button"
											variant="outline"
											size="sm"
											onclick={() => restoreVertical(v.id)}
											class="h-7 px-2.5 text-[11px] font-bold rounded-lg text-emerald-700 border-emerald-300 hover:bg-emerald-50 dark:text-emerald-400 dark:border-emerald-800 cursor-pointer"
										>
											<RotateCcw class="w-3 h-3 mr-1" />
											Restore
										</Button>
									{/if}
								</div>
							</div>

							{#if open}
								<div class="divide-y divide-slate-100 dark:divide-slate-800 bg-white dark:bg-slate-900">
									{#if v.services.length === 0}
										<div class="px-4 py-4 text-xs text-slate-400 flex items-center justify-between">
											<span>No child services under {v.name} yet.</span>
											<a
												href={`/admin/verticals-tree/services/new?vertical=${encodeURIComponent(v.id)}${countryParam}`}
												class="text-[#5B4DFF] font-bold hover:underline"
											>
												+ Add first service
											</a>
										</div>
									{:else}
										{#each v.services as svc (svc.id)}
											{@const SIcon = resolveIcon(svc.icon || v.icon, Store)}
											{@const rowStatus = effectiveServiceStatus(svc)}
											{@const countryQs = selectedCountry?.code ? `country=${encodeURIComponent(selectedCountry.code)}` : ''}
											<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-2.5 hover:bg-slate-50/70 dark:hover:bg-slate-800/30 transition-colors {svc.deleted_at ? 'opacity-60' : ''}">
												<div class="flex items-center gap-2.5 min-w-0">
													<span class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center shrink-0">
														<SIcon class="w-3.5 h-3.5" />
													</span>
													<div class="min-w-0">
														<div class="flex flex-wrap items-center gap-1.5">
															<span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100 {svc.deleted_at ? 'line-through' : ''}">{svc.name}</span>
															<span class="text-[11px] font-mono text-slate-400">{svc.slug}</span>
															{#if (svc.merchant_count ?? 0) > 0}
																<span class="inline-flex items-center gap-1 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-bold text-slate-600 dark:text-slate-300">
																	<Store class="w-2.5 h-2.5" />
																	{svc.merchant_count} {svc.merchant_count === 1 ? 'store' : 'stores'}
																</span>
															{/if}
															{#if svc.deleted_at}
																<span class="text-[10px] font-bold uppercase tracking-wide text-rose-500 bg-rose-50 dark:bg-rose-950/40 rounded px-1.5 py-0.5">Archived</span>
															{:else if selectedZoneId && zoneOverrides[svc.id]?.inherited === false}
																<span class="text-[10px] font-bold uppercase tracking-wide text-indigo-500 bg-indigo-50 dark:bg-indigo-950/40 rounded px-1.5 py-0.5">Zone override</span>
															{/if}
														</div>
													</div>
												</div>
												{#if svc.deleted_at}
													<Button
														type="button"
														variant="outline"
														size="sm"
														onclick={() => restoreService(svc.id)}
														class="h-7 px-2.5 text-[11px] font-bold rounded-lg text-emerald-700 border-emerald-300 hover:bg-emerald-50 dark:text-emerald-400 dark:border-emerald-800 cursor-pointer"
													>
														<RotateCcw class="w-3 h-3 mr-1" />
														Restore
													</Button>
												{:else}
													<div class="flex flex-wrap items-center gap-2">
														<div class="flex items-center gap-1">
															<span class="text-[10px] font-semibold text-slate-400">Order</span>
															<Input
																type="number"
																value={svc.country_sort_order}
																oninput={(e: Event) => updateServiceSortOrder(svc, Number((e.target as HTMLInputElement).value) || 0)}
																class="h-7 w-14 text-center text-xs px-1"
															/>
														</div>
														<a
															href={`/admin/verticals-tree/services/${svc.id}/edit?tab=config${countryQs ? `&${countryQs}` : ''}`}
															class="inline-flex items-center justify-center h-7 px-2.5 text-[11px] font-bold rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
														>
															<Sliders class="w-3 h-3 mr-1" />
															Configure
														</a>
														<Select.Root
															type="single"
															value={rowStatus}
															onValueChange={(val) => {
																if (val) void setServiceStatus(svc, val as LifecycleStatus);
															}}
														>
															<Select.Trigger
																aria-label="Status for {svc.name}"
																class="h-7 min-w-[98px] rounded-lg border text-[11px] font-bold px-2 {rowStatus === 'active'
																	? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400 dark:border-emerald-800'
																	: rowStatus === 'suspended'
																		? 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-400 dark:border-amber-800'
																		: 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-slate-800 dark:text-slate-400 dark:border-slate-700'}"
															>
																{statusLabel(rowStatus)}
															</Select.Trigger>
															<Select.Content class="rounded-xl">
																{#each STATUS_OPTIONS as opt (opt.value)}
																	<Select.Item value={opt.value} label={opt.label}>{opt.label}</Select.Item>
																{/each}
															</Select.Content>
														</Select.Root>
														<a
															href={`/admin/verticals-tree/services/${svc.id}/edit${countryQs ? `?${countryQs}` : ''}`}
															aria-label="Edit {svc.name}"
															title="Edit service"
															class="inline-flex items-center justify-center p-1.5 rounded-lg text-slate-500 hover:text-slate-900 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
														>
															<Pencil class="w-3.5 h-3.5" />
														</a>
														<button
															type="button"
															aria-label="Delete {svc.name}"
															title="Delete service"
															onclick={() => (deleteTarget = { kind: 'service', id: svc.id, name: svc.name })}
															class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
														>
															<Trash2 class="w-3.5 h-3.5" />
														</button>
													</div>
												{/if}
											</div>
										{/each}
									{/if}
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Destructive Delete Confirmation Dialog -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Delete {deleteTarget?.kind === 'vertical' ? 'Vertical' : 'Service'}?
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1">
				Are you sure you want to delete <strong>{deleteTarget?.name}</strong>?
				{#if deleteTarget?.kind === 'vertical'}
					Verticals with child services must have their services removed or moved first.
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-3">
			<Button variant="outline" size="sm" onclick={() => (deleteTarget = null)} disabled={deleting}>Cancel</Button>
			<Button variant="destructive" size="sm" onclick={confirmDelete} disabled={deleting}>
				{deleting ? 'Deleting...' : 'Delete'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
