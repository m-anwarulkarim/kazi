<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import {
		Layers,
		ChevronDown,
		Sliders,
		Loader2,
		Inbox,
		RefreshCw,
		Globe,
		CheckCircle2,
		Plus,
		Pencil,
		Trash2
	} from 'lucide-svelte';

	interface ServiceTreeNode {
		id: string;
		vertical_id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		country_service_id?: string | null;
		country_enabled: boolean;
		country_sort_order: number;
		country_config?: Record<string, any> | null;
	}

	interface VerticalTreeNode {
		id: string;
		slug: string;
		name: string;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		services: ServiceTreeNode[];
	}

	interface OnboardingFieldOption {
		key: string;
		label: string;
	}

	const VERTICAL_ONBOARDING_FIELDS: Record<string, OnboardingFieldOption[]> = {
		food_delivery: [
			{ key: 'cuisines', label: 'Cuisines' },
			{ key: 'prep_time', label: 'Avg Prep Time' },
			{ key: 'spice_level', label: 'Spice Level' },
			{ key: 'dietary_allergens', label: 'Dietary / Allergens' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		grocery_retail: [
			{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
			{ key: 'brand', label: 'Brand' },
			{ key: 'weight_unit', label: 'Weight / Unit' },
			{ key: 'stock_tracking', label: 'Stock Tracking' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		pharmacy_health: [
			{ key: 'drug_license', label: 'Drug License' },
			{ key: 'rx_required', label: 'Rx / Prescription Required' },
			{ key: 'expiry_tracking', label: 'Expiry Tracking' },
			{ key: 'stock_tracking', label: 'Stock Tracking' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		rides_mobility: [
			{ key: 'vehicle_type_plate', label: 'Vehicle Type & Plate' },
			{ key: 'driver_license', label: 'Driver License Verification' },
			{ key: 'vehicle_insurance', label: 'Vehicle Insurance' },
			{ key: 'zone_lock', label: 'Zone Lock' }
		],
		parcel_courier: [
			{ key: 'max_weight_dims', label: 'Max Weight / Dimensions' },
			{ key: 'cod_enabled', label: 'COD Enabled' },
			{ key: 'pickup_dropoff_verify', label: 'Pickup / Dropoff Verification' },
			{ key: 'postcode', label: 'Postcode Required' }
		],
		home_services: [
			{ key: 'service_skill', label: 'Service Category / Skill' },
			{ key: 'nid_kyc', label: 'NID / KYC Verification' },
			{ key: 'hourly_fixed_pricing', label: 'Hourly / Fixed Pricing' },
			{ key: 'service_radius', label: 'Service Radius' }
		]
	};

	const DEFAULT_ONBOARDING_FIELDS: OnboardingFieldOption[] = [
		{ key: 'kyc_verification', label: 'KYC Verification' },
		{ key: 'postcode', label: 'Postcode Required' },
		{ key: 'service_radius', label: 'Service Radius' }
	];

	function fieldsForVertical(verticalSlug: string): OnboardingFieldOption[] {
		return VERTICAL_ONBOARDING_FIELDS[verticalSlug] ?? DEFAULT_ONBOARDING_FIELDS;
	}

	function slugify(raw: string): string {
		return raw
			.trim()
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '_')
			.replace(/^_+|_+$/g, '');
	}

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
	let expandedVerticals = $state<Set<string>>(new Set());

	// Onboarding fields modal
	let configDrawerService = $state<ServiceTreeNode | null>(null);
	let configDrawerVerticalSlug = $state<string>('');
	let configDrawerOnboarding = $state<Record<string, boolean>>({});
	let configDrawerMenus = $state<string[]>([]);
	let savingConfig = $state(false);

	// Vertical Create / Edit modal
	let verticalModalOpen = $state(false);
	let editingVertical = $state<VerticalTreeNode | null>(null);
	let vName = $state('');
	let vSlug = $state('');
	let vIcon = $state('layers');
	let vSortOrder = $state(10);
	let savingVertical = $state(false);

	// Service Create / Edit modal
	let serviceModalOpen = $state(false);
	let editingService = $state<ServiceTreeNode | null>(null);
	let sVerticalId = $state('');
	let sVerticalName = $state('');
	let sName = $state('');
	let sSlug = $state('');
	let sIcon = $state('store');
	let sSortOrder = $state(10);
	let savingService = $state(false);

	// Delete confirmation modal
	let deleteTarget = $state<{ kind: 'vertical' | 'service'; id: string; name: string } | null>(null);
	let deleting = $state(false);

	let totalServices = $derived(serviceTree.reduce((sum, v) => sum + (v.services?.length || 0), 0));
	let enabledServices = $derived(
		serviceTree.reduce(
			(sum, v) => sum + (v.services || []).filter((s) => s.country_enabled).length,
			0
		)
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
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree', countryHeaders());
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data.map((v) => ({ ...v, services: v.services || [] }));
				if (expandedVerticals.size === 0) {
					expandedVerticals = new Set(res.data.map((v) => v.id));
				}
			} else {
				toast.error(res.error || 'Failed to load Verticals & Services');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load Verticals & Services');
		} finally {
			loading = false;
		}
	}

	function handleCountryChange(code: string) {
		selectedCountryCode = code;
		if (!country.isGlobalView && country.code !== code) {
			country.select(code);
		}
		void loadServiceTree();
	}

	function toggleVerticalExpanded(id: string) {
		const next = new Set(expandedVerticals);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedVerticals = next;
	}

	async function toggleServiceEnabled(svc: ServiceTreeNode) {
		const c = selectedCountry;
		if (!c?.id) {
			toast.error('Select a country first');
			return;
		}
		const nextEnabled = !svc.country_enabled;
		svc.country_enabled = nextEnabled;
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: c.id,
					is_active: nextEnabled,
					sort_order: svc.country_sort_order,
					config: svc.country_config || {}
				},
				countryHeaders()
			);
			toast.success(`${svc.name} ${nextEnabled ? 'enabled' : 'disabled'} for ${c.code}`);
		} catch (err: any) {
			svc.country_enabled = !nextEnabled;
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

	function openConfigDrawer(v: VerticalTreeNode, svc: ServiceTreeNode) {
		configDrawerService = svc;
		configDrawerVerticalSlug = v.slug;
		const cfg = svc.country_config || {};
		const fields = fieldsForVertical(v.slug);
		const onboarding: Record<string, boolean> = {};
		for (const f of fields) {
			onboarding[f.key] = !!(cfg.onboarding_fields && cfg.onboarding_fields[f.key]);
		}
		configDrawerOnboarding = onboarding;
		configDrawerMenus = Array.isArray(cfg.default_menus) ? [...cfg.default_menus] : [];
	}

	async function saveConfigDrawer() {
		if (!configDrawerService || !selectedCountry?.id) return;
		savingConfig = true;
		const svc = configDrawerService;
		const newConfig = {
			...(svc.country_config || {}),
			onboarding_fields: configDrawerOnboarding,
			default_menus: configDrawerMenus
		};
		try {
			await api.put(
				`/admin/country-services/${svc.id}`,
				{
					country_id: selectedCountry.id,
					is_active: svc.country_enabled,
					sort_order: svc.country_sort_order,
					config: newConfig
				},
				countryHeaders()
			);
			svc.country_config = newConfig;
			toast.success(`Onboarding fields saved for ${svc.name} (${selectedCountry.code})`);
			configDrawerService = null;
		} catch (err: any) {
			toast.error(err?.message || 'Could not save onboarding configuration');
		} finally {
			savingConfig = false;
		}
	}

	// ── Vertical CRUD ────────────────────────────────────────────────────────
	function openCreateVertical() {
		editingVertical = null;
		vName = '';
		vSlug = '';
		vIcon = 'layers';
		vSortOrder = (serviceTree.length + 1) * 10;
		verticalModalOpen = true;
	}

	function openEditVertical(v: VerticalTreeNode, e: MouseEvent) {
		e.stopPropagation();
		editingVertical = v;
		vName = v.name;
		vSlug = v.slug;
		vIcon = v.icon || 'layers';
		vSortOrder = v.sort_order ?? 0;
		verticalModalOpen = true;
	}

	async function saveVertical() {
		const name = vName.trim();
		const slug = (vSlug.trim() || slugify(name)).toLowerCase();
		if (!name || !slug) {
			toast.error('Vertical name and slug are required');
			return;
		}
		savingVertical = true;
		try {
			if (editingVertical) {
				const res = await api.put(`/admin/verticals/${editingVertical.id}`, {
					name,
					slug,
					icon: vIcon.trim() || 'layers',
					sort_order: Number(vSortOrder) || 0
				});
				if (!res.success) throw new Error(res.error || 'Failed to update vertical');
				toast.success('Vertical updated');
			} else {
				const res = await api.post('/admin/verticals', {
					name,
					slug,
					icon: vIcon.trim() || 'layers',
					sort_order: Number(vSortOrder) || 0,
					is_active: true
				});
				if (!res.success) throw new Error(res.error || 'Failed to create vertical');
				toast.success('Vertical created');
			}
			verticalModalOpen = false;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save vertical');
		} finally {
			savingVertical = false;
		}
	}

	// ── Service CRUD ─────────────────────────────────────────────────────────
	function openCreateService(v: VerticalTreeNode, e: MouseEvent) {
		e.stopPropagation();
		editingService = null;
		sVerticalId = v.id;
		sVerticalName = v.name;
		sName = '';
		sSlug = '';
		sIcon = 'store';
		sSortOrder = ((v.services?.length || 0) + 1) * 10;
		serviceModalOpen = true;
	}

	function openEditService(v: VerticalTreeNode, svc: ServiceTreeNode) {
		editingService = svc;
		sVerticalId = v.id;
		sVerticalName = v.name;
		sName = svc.name;
		sSlug = svc.slug;
		sIcon = svc.icon || 'store';
		sSortOrder = svc.sort_order ?? 0;
		serviceModalOpen = true;
	}

	async function saveService() {
		const name = sName.trim();
		const slug = (sSlug.trim() || slugify(name)).toLowerCase();
		if (!name || !slug || !sVerticalId) {
			toast.error('Service name and slug are required');
			return;
		}
		savingService = true;
		try {
			if (editingService) {
				const res = await api.put(`/admin/services/${editingService.id}`, {
					vertical_id: sVerticalId,
					name,
					slug,
					icon: sIcon.trim() || 'store',
					sort_order: Number(sSortOrder) || 0
				});
				if (!res.success) throw new Error(res.error || 'Failed to update service');
				toast.success('Service updated');
			} else {
				const res = await api.post('/admin/services', {
					vertical_id: sVerticalId,
					name,
					slug,
					icon: sIcon.trim() || 'store',
					sort_order: Number(sSortOrder) || 0,
					is_active: true
				});
				if (!res.success) throw new Error(res.error || 'Failed to create service');
				toast.success('Service created');
			}
			serviceModalOpen = false;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save service');
		} finally {
			savingService = false;
		}
	}

	// ── Delete Vertical / Service ────────────────────────────────────────────
	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const url =
				deleteTarget.kind === 'vertical'
					? `/admin/verticals/${deleteTarget.id}`
					: `/admin/services/${deleteTarget.id}`;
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

	onMount(async () => {
		if (!country.loaded) {
			await country.init();
		}
		selectedCountryCode =
			(!country.isGlobalView && country.code) || country.countries[0]?.code || 'BD';
		await loadServiceTree();
	});
</script>

<svelte:head>
	<title>Verticals & Services | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Layers class="w-5 h-5" />
				</span>
				<span>Verticals & Services</span>
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				Manage the root Vertical → Service hierarchy, toggle active services per country, set display order, and configure vertical-specific merchant onboarding fields.
			</p>
		</div>

		<div class="flex flex-wrap items-center gap-2">
			<!-- Explicit Concrete Country Selector (prevents All Countries ambiguity) -->
			<label class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/80 dark:border-emerald-800 px-2.5 py-1 text-xs font-bold text-emerald-700 dark:text-emerald-300">
				<Globe class="w-3.5 h-3.5 shrink-0" />
				<span class="hidden sm:inline text-[11px] font-semibold opacity-80">Country:</span>
				<select
					aria-label="Select country to configure"
					value={selectedCountry?.code || ''}
					onchange={(e: Event) => handleCountryChange((e.target as HTMLSelectElement).value)}
					class="bg-transparent font-extrabold text-xs focus:outline-none cursor-pointer pr-1"
				>
					{#each country.countries as c (c.code)}
						<option value={c.code} class="text-slate-900 bg-white">
							{c.name} ({c.code})
						</option>
					{/each}
				</select>
			</label>

			<Button variant="outline" size="sm" onclick={loadServiceTree} disabled={loading} class="rounded-xl text-xs font-bold">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
			</Button>

			<Button size="sm" onclick={openCreateVertical} class="rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				<Plus class="w-3.5 h-3.5 mr-1" />
				Add Vertical
			</Button>
		</div>
	</div>

	{#if country.isGlobalView}
		<div class="rounded-xl border border-amber-200 dark:border-amber-800/70 bg-amber-50/80 dark:bg-amber-950/30 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-200 flex items-center justify-between gap-2">
			<span>
				Topbar is set to <strong>All Countries</strong>. Service toggles and onboarding fields are per-country, so you are editing <strong>{selectedCountry?.name} ({selectedCountry?.code})</strong> below.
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

	<!-- Vertical -> Service Dynamic Tree -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
		<CardContent class="p-5 sm:p-6 space-y-3">
			{#if loading}
				<div class="flex items-center justify-center py-14 text-slate-400">
					<Loader2 class="w-5 h-5 animate-spin mr-2" />
					<span class="text-xs font-semibold">Loading Verticals & Services...</span>
				</div>
			{:else if serviceTree.length === 0}
				<div class="flex flex-col items-center justify-center py-14 text-slate-400 gap-2">
					<Inbox class="w-8 h-8" />
					<p class="text-xs font-semibold">No verticals configured yet</p>
				</div>
			{:else}
				<div class="space-y-3">
					{#each serviceTree as v (v.id)}
						<div class="rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden">
							<div
								class="w-full flex flex-wrap items-center justify-between gap-2 px-4 py-3 bg-slate-50 dark:bg-slate-800/60"
							>
								<button
									type="button"
									onclick={() => toggleVerticalExpanded(v.id)}
									aria-label="Toggle {v.name}"
									class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white cursor-pointer"
								>
									<ChevronDown class="w-4 h-4 text-slate-500 transition-transform {expandedVerticals.has(v.id) ? '' : '-rotate-90'}" />
									<span>{v.name}</span>
									<span class="text-[11px] font-mono font-normal text-slate-400">({v.slug})</span>
								</button>

								<div class="flex items-center gap-2">
									<span class="text-xs font-semibold text-slate-500 dark:text-slate-400 mr-1">
										{v.services.filter((s) => s.country_enabled).length} / {v.services.length} active
									</span>
									<Button
										type="button"
										variant="outline"
										size="sm"
										onclick={(e: MouseEvent) => openCreateService(v, e)}
										class="h-7 px-2.5 text-[11px] font-bold rounded-lg"
									>
										<Plus class="w-3 h-3 mr-1" />
										Add Service
									</Button>
									<button
										type="button"
										aria-label="Edit {v.name}"
										title="Edit vertical"
										onclick={(e: MouseEvent) => openEditVertical(v, e)}
										class="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-200/70 dark:hover:bg-slate-700 cursor-pointer"
									>
										<Pencil class="w-3.5 h-3.5" />
									</button>
									<button
										type="button"
										aria-label="Delete {v.name}"
										title="Delete vertical"
										onclick={() => (deleteTarget = { kind: 'vertical', id: v.id, name: v.name })}
										class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
									>
										<Trash2 class="w-3.5 h-3.5" />
									</button>
								</div>
							</div>

							{#if expandedVerticals.has(v.id)}
								<div class="divide-y divide-slate-100 dark:divide-slate-800">
									{#if v.services.length === 0}
										<div class="px-4 py-4 text-xs text-slate-400 flex items-center justify-between">
											<span>No child services under {v.name} yet.</span>
											<button
												type="button"
												onclick={(e: MouseEvent) => openCreateService(v, e)}
												class="text-[#5B4DFF] font-bold hover:underline cursor-pointer"
											>
												+ Add first service
											</button>
										</div>
									{:else}
										{#each v.services as svc (svc.id)}
											<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
												<div class="flex items-center gap-2.5">
													<span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100">{svc.name}</span>
													<span class="text-[11px] font-mono text-slate-400">{svc.slug}</span>
												</div>
												<div class="flex flex-wrap items-center gap-2">
													<div class="flex items-center gap-1.5">
														<span class="text-[11px] text-slate-400">Order</span>
														<Input
															type="number"
															value={svc.country_sort_order}
															oninput={(e: Event) => updateServiceSortOrder(svc, Number((e.target as HTMLInputElement).value) || 0)}
															class="h-7 w-16 text-center text-xs px-1"
														/>
													</div>
													<Button
														type="button"
														variant="outline"
														size="sm"
														onclick={() => openConfigDrawer(v, svc)}
														class="h-7 px-2.5 text-[11px] font-bold rounded-lg"
													>
														<Sliders class="w-3 h-3 mr-1" />
														Onboarding Fields
													</Button>
													<button
														type="button"
														aria-label="Edit {svc.name}"
														title="Edit service"
														onclick={() => openEditService(v, svc)}
														class="p-1.5 rounded-lg text-slate-500 hover:text-slate-900 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
													>
														<Pencil class="w-3.5 h-3.5" />
													</button>
													<button
														type="button"
														aria-label="Delete {svc.name}"
														title="Delete service"
														onclick={() => (deleteTarget = { kind: 'service', id: svc.id, name: svc.name })}
														class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
													>
														<Trash2 class="w-3.5 h-3.5" />
													</button>
													<button
														type="button"
														aria-label="Toggle {svc.name}"
														onclick={() => toggleServiceEnabled(svc)}
														class="relative inline-flex h-5 w-9 items-center rounded-full transition-colors cursor-pointer {svc.country_enabled
															? 'bg-emerald-500'
															: 'bg-slate-300 dark:bg-slate-600'}"
													>
														<span
															class="inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform {svc.country_enabled
																? 'translate-x-4.5'
																: 'translate-x-0.5'}"
														></span>
													</button>
												</div>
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

<!-- Vertical-Aware Onboarding Fields Modal -->
<Dialog.Root open={!!configDrawerService} onOpenChange={(v) => !v && (configDrawerService = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Onboarding Fields — {configDrawerService?.name}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400">
				Fields shown for <span class="text-slate-700 dark:text-slate-200">{configDrawerService?.name}</span> in {selectedCountry?.name} ({selectedCountry?.code})
			</p>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
				{#each fieldsForVertical(configDrawerVerticalSlug) as f (f.key)}
					<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer rounded-lg border border-slate-100 dark:border-slate-800 px-2.5 py-2 hover:bg-slate-50 dark:hover:bg-slate-800/60">
						<input
							type="checkbox"
							checked={configDrawerOnboarding[f.key] ?? false}
							onchange={(e: Event) => (configDrawerOnboarding = { ...configDrawerOnboarding, [f.key]: (e.target as HTMLInputElement).checked })}
							class="accent-[#5B4DFF]"
						/>
						<span>{f.label}</span>
					</label>
				{/each}
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (configDrawerService = null)}>
				Cancel
			</Button>
			<Button size="sm" onclick={saveConfigDrawer} disabled={savingConfig} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingConfig ? 'Saving...' : 'Save'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Create / Edit Vertical Modal -->
<Dialog.Root open={verticalModalOpen} onOpenChange={(v) => (verticalModalOpen = v)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{editingVertical ? `Edit Vertical — ${editingVertical.name}` : 'Add Root Vertical'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<div>
				<label for="v-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Name *</label>
				<Input
					id="v-name"
					bind:value={vName}
					oninput={() => { if (!editingVertical) vSlug = slugify(vName); }}
					placeholder="e.g. Pet Care"
					class="text-xs"
				/>
			</div>
			<div>
				<label for="v-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Slug *</label>
				<Input id="v-slug" bind:value={vSlug} placeholder="e.g. pet_care" class="font-mono text-xs" />
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label for="v-icon" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Icon key</label>
					<Input id="v-icon" bind:value={vIcon} placeholder="layers" class="text-xs" />
				</div>
				<div>
					<label for="v-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Sort Order</label>
					<Input id="v-sort" type="number" bind:value={vSortOrder} class="text-xs" />
				</div>
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (verticalModalOpen = false)}>Cancel</Button>
			<Button size="sm" onclick={saveVertical} disabled={savingVertical} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingVertical ? 'Saving...' : editingVertical ? 'Update' : 'Create'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Create / Edit Service Modal -->
<Dialog.Root open={serviceModalOpen} onOpenChange={(v) => (serviceModalOpen = v)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{editingService ? `Edit Service — ${editingService.name}` : `Add Service under ${sVerticalName}`}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<div>
				<label for="s-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Service Name *</label>
				<Input
					id="s-name"
					bind:value={sName}
					oninput={() => { if (!editingService) sSlug = slugify(sName); }}
					placeholder="e.g. Butcher & Meat"
					class="text-xs"
				/>
			</div>
			<div>
				<label for="s-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Slug *</label>
				<Input id="s-slug" bind:value={sSlug} placeholder="e.g. butcher_meat" class="font-mono text-xs" />
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label for="s-icon" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Icon key</label>
					<Input id="s-icon" bind:value={sIcon} placeholder="store" class="text-xs" />
				</div>
				<div>
					<label for="s-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1">Sort Order</label>
					<Input id="s-sort" type="number" bind:value={sSortOrder} class="text-xs" />
				</div>
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (serviceModalOpen = false)}>Cancel</Button>
			<Button size="sm" onclick={saveService} disabled={savingService} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingService ? 'Saving...' : editingService ? 'Update' : 'Create'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Delete Confirmation Modal -->
<Dialog.Root open={!!deleteTarget} onOpenChange={(v) => !v && (deleteTarget = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Delete {deleteTarget?.kind === 'vertical' ? 'Vertical' : 'Service'}?
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500 dark:text-slate-400 pt-1">
				Are you sure you want to permanently delete <strong>{deleteTarget?.name}</strong>?
				{#if deleteTarget?.kind === 'vertical'}
					Verticals with child services must have their services removed first.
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
