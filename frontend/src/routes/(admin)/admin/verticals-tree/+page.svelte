<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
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
		name_bn?: string | null;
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
		name_bn?: string | null;
		icon?: string | null;
		sort_order: number;
		is_active: boolean;
		services: ServiceTreeNode[];
	}

	const ONBOARDING_FIELD_KEYS: { key: string; label: string }[] = [
		{ key: 'cuisines', label: 'Cuisines' },
		{ key: 'spice_level', label: 'Spice Level' },
		{ key: 'prep_time', label: 'Avg Prep Time' },
		{ key: 'drug_license', label: 'Drug License' },
		{ key: 'barcode_inventory', label: 'Barcode / SKU Inventory' },
		{ key: 'postcode', label: 'Postcode Required' }
	];

	let serviceTree = $state<VerticalTreeNode[]>([]);
	let loading = $state(true);
	let expandedVerticals = $state<Set<string>>(new Set());

	// Onboarding config modal
	let configDrawerService = $state<ServiceTreeNode | null>(null);
	let configDrawerOnboarding = $state<Record<string, boolean>>({});
	let configDrawerMenus = $state<string[]>([]);
	let savingConfig = $state(false);

	// Vertical create/edit modal
	let verticalModalOpen = $state(false);
	let verticalModalMode = $state<'create' | 'edit'>('create');
	let editingVerticalId = $state<string | null>(null);
	let vName = $state('');
	let vNameBn = $state('');
	let vSlug = $state('');
	let vSlugTouched = $state(false);
	let vIcon = $state('');
	let vSortOrder = $state(0);
	let vIsActive = $state(true);
	let savingVertical = $state(false);

	// Service create/edit modal
	let serviceModalOpen = $state(false);
	let serviceModalMode = $state<'create' | 'edit'>('create');
	let editingServiceId = $state<string | null>(null);
	let sVerticalId = $state('');
	let sName = $state('');
	let sNameBn = $state('');
	let sSlug = $state('');
	let sSlugTouched = $state(false);
	let sIcon = $state('');
	let sSortOrder = $state(0);
	let sIsActive = $state(true);
	let savingService = $state(false);

	// Delete confirmation modal
	let deleteTarget = $state<{ kind: 'vertical' | 'service'; id: string; name: string; childCount?: number } | null>(null);
	let deleting = $state(false);

	let totalServices = $derived(serviceTree.reduce((sum, v) => sum + (v.services?.length || 0), 0));
	let enabledServices = $derived(
		serviceTree.reduce((sum, v) => sum + (v.services || []).filter((s) => s.country_enabled).length, 0)
	);

	function toSlug(raw: string): string {
		return raw
			.toLowerCase()
			.trim()
			.replace(/[^a-z0-9]+/g, '_')
			.replace(/^_+|_+$/g, '');
	}

	async function loadServiceTree() {
		loading = true;
		try {
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree');
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data.map((v) => ({ ...v, services: Array.isArray(v.services) ? v.services : [] }));
				if (expandedVerticals.size === 0) {
					expandedVerticals = new Set(serviceTree.map((v) => v.id));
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

	// Re-fetch when admin switches active country in topbar
	let lastCountryId = '';
	$effect(() => {
		const cid = country.countryId || '';
		if (cid && cid !== lastCountryId) {
			lastCountryId = cid;
			void loadServiceTree();
		}
	});

	function toggleVerticalExpanded(id: string) {
		const next = new Set(expandedVerticals);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedVerticals = next;
	}

	// ── Vertical CRUD ───────────────────────────────────────────────────────

	function openCreateVertical() {
		verticalModalMode = 'create';
		editingVerticalId = null;
		vName = '';
		vNameBn = '';
		vSlug = '';
		vSlugTouched = false;
		vIcon = 'layers';
		vSortOrder = (serviceTree.reduce((max, v) => Math.max(max, v.sort_order ?? 0), 0) || 0) + 10;
		vIsActive = true;
		verticalModalOpen = true;
	}

	function openEditVertical(v: VerticalTreeNode) {
		verticalModalMode = 'edit';
		editingVerticalId = v.id;
		vName = v.name;
		vNameBn = v.name_bn || '';
		vSlug = v.slug;
		vSlugTouched = true;
		vIcon = v.icon || '';
		vSortOrder = v.sort_order ?? 0;
		vIsActive = v.is_active;
		verticalModalOpen = true;
	}

	async function saveVertical() {
		const name = vName.trim();
		const slug = toSlug(vSlug || name);
		if (!name || !slug) {
			toast.error('Name and slug are required');
			return;
		}
		savingVertical = true;
		try {
			const payload = {
				name,
				name_bn: vNameBn.trim() || null,
				slug,
				icon: vIcon.trim() || null,
				sort_order: Number(vSortOrder) || 0,
				is_active: vIsActive
			};
			const res =
				verticalModalMode === 'create'
					? await api.post<{ id?: string }>('/admin/verticals', payload)
					: await api.put<{ id?: string }>(`/admin/verticals/${editingVerticalId}`, payload);
			if (!res.success) {
				toast.error(res.error || res.message || 'Could not save vertical');
				return;
			}
			toast.success(verticalModalMode === 'create' ? 'Vertical created' : 'Vertical updated');
			verticalModalOpen = false;
			if (verticalModalMode === 'create' && res.data?.id) {
				expandedVerticals = new Set([...expandedVerticals, res.data.id]);
			}
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save vertical');
		} finally {
			savingVertical = false;
		}
	}

	// ── Service CRUD ────────────────────────────────────────────────────────

	function openCreateService(v: VerticalTreeNode) {
		serviceModalMode = 'create';
		editingServiceId = null;
		sVerticalId = v.id;
		sName = '';
		sNameBn = '';
		sSlug = '';
		sSlugTouched = false;
		sIcon = 'store';
		sSortOrder = ((v.services || []).reduce((max, s) => Math.max(max, s.sort_order ?? 0), 0) || 0) + 10;
		sIsActive = true;
		serviceModalOpen = true;
	}

	function openEditService(svc: ServiceTreeNode) {
		serviceModalMode = 'edit';
		editingServiceId = svc.id;
		sVerticalId = svc.vertical_id;
		sName = svc.name;
		sNameBn = svc.name_bn || '';
		sSlug = svc.slug;
		sSlugTouched = true;
		sIcon = svc.icon || '';
		sSortOrder = svc.sort_order ?? 0;
		sIsActive = svc.is_active;
		serviceModalOpen = true;
	}

	async function saveService() {
		const name = sName.trim();
		const slug = toSlug(sSlug || name);
		if (!sVerticalId || !name || !slug) {
			toast.error('Vertical, name, and slug are required');
			return;
		}
		savingService = true;
		try {
			const payload = {
				vertical_id: sVerticalId,
				name,
				name_bn: sNameBn.trim() || null,
				slug,
				icon: sIcon.trim() || null,
				sort_order: Number(sSortOrder) || 0,
				is_active: sIsActive
			};
			const res =
				serviceModalMode === 'create'
					? await api.post<{ id: string }>('/admin/services', payload)
					: await api.put(`/admin/services/${editingServiceId}`, payload);
			if (!res.success) {
				toast.error(res.error || res.message || 'Could not save service');
				return;
			}
			toast.success(serviceModalMode === 'create' ? 'Service created' : 'Service updated');
			serviceModalOpen = false;
			expandedVerticals = new Set([...expandedVerticals, sVerticalId]);
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save service');
		} finally {
			savingService = false;
		}
	}

	// ── Delete Vertical or Service ──────────────────────────────────────────

	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const url =
				deleteTarget.kind === 'vertical'
					? `/admin/verticals/${deleteTarget.id}`
					: `/admin/services/${deleteTarget.id}`;
			const res = await api.delete(url);
			if (!res.success) {
				toast.error(res.error || res.message || `Could not delete ${deleteTarget.kind}`);
				return;
			}
			toast.success(`${deleteTarget.kind === 'vertical' ? 'Vertical' : 'Service'} deleted`);
			deleteTarget = null;
			await loadServiceTree();
		} catch (err: any) {
			toast.error(err?.message || 'Delete failed');
		} finally {
			deleting = false;
		}
	}

	// ── Per-Country Service Toggle & Onboarding Config ──────────────────────

	async function toggleServiceEnabled(svc: ServiceTreeNode) {
		const nextEnabled = !svc.country_enabled;
		svc.country_enabled = nextEnabled;
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: nextEnabled,
				sort_order: svc.country_sort_order,
				config: svc.country_config || {}
			});
			toast.success(`${svc.name} ${nextEnabled ? 'enabled' : 'disabled'} for ${country.code}`);
		} catch (err: any) {
			svc.country_enabled = !nextEnabled;
			toast.error(err?.message || 'Could not update service');
		}
	}

	async function updateServiceSortOrder(svc: ServiceTreeNode, value: number) {
		svc.country_sort_order = value;
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: svc.country_enabled,
				sort_order: value,
				config: svc.country_config || {}
			});
		} catch (err: any) {
			toast.error(err?.message || 'Could not update sort order');
		}
	}

	function openConfigDrawer(svc: ServiceTreeNode) {
		configDrawerService = svc;
		const cfg = svc.country_config || {};
		const onboarding: Record<string, boolean> = {};
		for (const f of ONBOARDING_FIELD_KEYS) {
			onboarding[f.key] = !!(cfg.onboarding_fields && cfg.onboarding_fields[f.key]);
		}
		configDrawerOnboarding = onboarding;
		configDrawerMenus = Array.isArray(cfg.default_menus) ? [...cfg.default_menus] : [];
	}

	async function saveConfigDrawer() {
		if (!configDrawerService) return;
		savingConfig = true;
		const svc = configDrawerService;
		const newConfig = {
			...(svc.country_config || {}),
			onboarding_fields: configDrawerOnboarding,
			default_menus: configDrawerMenus
		};
		try {
			await api.put(`/admin/country-services/${svc.id}`, {
				country_id: country.countryId,
				is_active: svc.country_enabled,
				sort_order: svc.country_sort_order,
				config: newConfig
			});
			svc.country_config = newConfig;
			toast.success('Onboarding configuration saved');
			configDrawerService = null;
		} catch (err: any) {
			toast.error(err?.message || 'Could not save onboarding configuration');
		} finally {
			savingConfig = false;
		}
	}

	onMount(() => {
		lastCountryId = country.countryId || '';
		void loadServiceTree();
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
				Manage the root Vertical → Service hierarchy, toggle active services per country, set display order, and configure merchant onboarding fields.
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<span class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/70 dark:border-emerald-800 px-3 py-1.5 text-xs font-bold text-emerald-700 dark:text-emerald-400">
				<Globe class="w-3.5 h-3.5" />
				<span>{country.current.name || country.code || 'Active Country'} ({country.code || '—'})</span>
			</span>
			<Button variant="outline" size="sm" onclick={loadServiceTree} disabled={loading} class="rounded-xl text-xs font-bold cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
			</Button>
			<Button
				size="sm"
				onclick={openCreateVertical}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 cursor-pointer"
			>
				<Plus class="w-3.5 h-3.5 mr-1" />
				Add Vertical
			</Button>
		</div>
	</div>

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
					<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Enabled in {country.code || 'Country'}</p>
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
				<div class="flex flex-col items-center justify-center py-14 text-slate-400 gap-3">
					<Inbox class="w-8 h-8" />
					<p class="text-xs font-semibold">No verticals configured yet</p>
					<Button size="sm" onclick={openCreateVertical} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
						<Plus class="w-3.5 h-3.5 mr-1" /> Add First Vertical
					</Button>
				</div>
			{:else}
				<div class="space-y-3">
					{#each serviceTree as v (v.id)}
						<div class="rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden">
							<div class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 bg-slate-50 dark:bg-slate-800/60">
								<button
									type="button"
									onclick={() => toggleVerticalExpanded(v.id)}
									aria-label="Toggle {v.name}"
									class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white hover:text-[#5B4DFF] transition-colors cursor-pointer"
								>
									<ChevronDown class="w-4 h-4 text-slate-500 transition-transform {expandedVerticals.has(v.id) ? '' : '-rotate-90'}" />
									<span>{v.name}</span>
									<span class="text-[11px] font-mono font-normal text-slate-400">({v.slug})</span>
									{#if !v.is_active}
										<span class="rounded bg-rose-100 dark:bg-rose-950/60 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:text-rose-300">
											Inactive
										</span>
									{/if}
								</button>

								<div class="flex items-center gap-2">
									<span class="text-xs font-semibold text-slate-500 dark:text-slate-400 mr-1">
										{v.services.filter((s) => s.country_enabled).length} / {v.services.length} active
									</span>
									<Button
										type="button"
										variant="outline"
										size="sm"
										onclick={() => openCreateService(v)}
										class="h-7 px-2.5 text-[11px] font-bold rounded-lg border-indigo-200 dark:border-indigo-500/40 text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-50 dark:hover:bg-indigo-950/50 cursor-pointer"
									>
										<Plus class="w-3 h-3 mr-1" />
										Add Service
									</Button>
									<button
										type="button"
										onclick={() => openEditVertical(v)}
										title="Edit vertical"
										aria-label="Edit {v.name}"
										class="inline-flex items-center justify-center w-7 h-7 rounded-lg text-slate-500 hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-700 dark:hover:text-white transition-colors cursor-pointer"
									>
										<Pencil class="w-3.5 h-3.5" />
									</button>
									<button
										type="button"
										onclick={() => (deleteTarget = { kind: 'vertical', id: v.id, name: v.name, childCount: v.services.length })}
										title="Delete vertical"
										aria-label="Delete {v.name}"
										class="inline-flex items-center justify-center w-7 h-7 rounded-lg text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50 dark:hover:text-rose-400 transition-colors cursor-pointer"
									>
										<Trash2 class="w-3.5 h-3.5" />
									</button>
								</div>
							</div>

							{#if expandedVerticals.has(v.id)}
								<div class="divide-y divide-slate-100 dark:divide-slate-800">
									{#if v.services.length === 0}
										<div class="flex items-center justify-between px-4 py-3 text-xs text-slate-400">
											<span>No services under this vertical yet.</span>
											<button
												type="button"
												onclick={() => openCreateService(v)}
												class="font-bold text-[#5B4DFF] hover:underline cursor-pointer"
											>
												+ Add Service
											</button>
										</div>
									{:else}
										{#each v.services as svc (svc.id)}
											<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
												<div class="flex items-center gap-2.5 min-w-0">
													<span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100">{svc.name}</span>
													<span class="text-[11px] font-mono text-slate-400">{svc.slug}</span>
													{#if !svc.is_active}
														<span class="rounded bg-rose-100 dark:bg-rose-950/60 px-1.5 py-0.5 text-[10px] font-bold text-rose-700 dark:text-rose-300">
															Global Off
														</span>
													{/if}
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
														onclick={() => openConfigDrawer(svc)}
														class="h-7 px-2.5 text-[11px] font-bold rounded-lg cursor-pointer"
													>
														<Sliders class="w-3 h-3 mr-1" />
														Onboarding Fields
													</Button>
													<button
														type="button"
														aria-label="Toggle {svc.name} for {country.code}"
														title="Enable / Disable in {country.code}"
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
													<button
														type="button"
														onclick={() => openEditService(svc)}
														title="Edit service"
														aria-label="Edit {svc.name}"
														class="inline-flex items-center justify-center w-7 h-7 rounded-lg text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white transition-colors cursor-pointer"
													>
														<Pencil class="w-3.5 h-3.5" />
													</button>
													<button
														type="button"
														onclick={() => (deleteTarget = { kind: 'service', id: svc.id, name: svc.name })}
														title="Delete service"
														aria-label="Delete {svc.name}"
														class="inline-flex items-center justify-center w-7 h-7 rounded-lg text-slate-400 hover:bg-rose-50 hover:text-rose-600 dark:hover:bg-rose-950/50 dark:hover:text-rose-400 transition-colors cursor-pointer"
													>
														<Trash2 class="w-3.5 h-3.5" />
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

<!-- Create / Edit Vertical Modal -->
<Dialog.Root bind:open={verticalModalOpen}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{verticalModalMode === 'create' ? 'Add Vertical' : 'Edit Vertical'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3.5 py-2">
			<div class="space-y-1">
				<Label for="v-name" class="text-xs font-bold">Vertical Name *</Label>
				<Input
					id="v-name"
					value={vName}
					oninput={(e: Event) => {
						vName = (e.target as HTMLInputElement).value;
						if (!vSlugTouched) vSlug = toSlug(vName);
					}}
					placeholder="e.g. Food Delivery"
					class="h-9 text-xs"
				/>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label for="v-slug" class="text-xs font-bold">Slug *</Label>
					<Input
						id="v-slug"
						value={vSlug}
						oninput={(e: Event) => {
							vSlugTouched = true;
							vSlug = (e.target as HTMLInputElement).value;
						}}
						placeholder="e.g. food_delivery"
						class="h-9 text-xs font-mono"
					/>
				</div>
				<div class="space-y-1">
					<Label for="v-icon" class="text-xs font-bold">Icon Key</Label>
					<Input
						id="v-icon"
						bind:value={vIcon}
						placeholder="e.g. utensils, shopping-bag"
						class="h-9 text-xs font-mono"
					/>
				</div>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label for="v-name-bn" class="text-xs font-bold">Localized Name (Optional)</Label>
					<Input
						id="v-name-bn"
						bind:value={vNameBn}
						placeholder="Optional secondary label"
						class="h-9 text-xs"
					/>
				</div>
				<div class="space-y-1">
					<Label for="v-order" class="text-xs font-bold">Sort Order</Label>
					<Input
						id="v-order"
						type="number"
						bind:value={vSortOrder}
						class="h-9 text-xs"
					/>
				</div>
			</div>
			<div class="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-800 px-3 py-2.5">
				<div>
					<p class="text-xs font-bold text-slate-900 dark:text-white">Active Globally</p>
					<p class="text-[11px] text-slate-500">Show this vertical across the platform</p>
				</div>
				<Switch bind:checked={vIsActive} />
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (verticalModalOpen = false)} disabled={savingVertical}>
				Cancel
			</Button>
			<Button size="sm" onclick={saveVertical} disabled={savingVertical} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer">
				{savingVertical ? 'Saving...' : verticalModalMode === 'create' ? 'Create Vertical' : 'Save Changes'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Create / Edit Service Modal -->
<Dialog.Root bind:open={serviceModalOpen}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				{serviceModalMode === 'create' ? 'Add Service' : 'Edit Service'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3.5 py-2">
			<div class="space-y-1">
				<Label for="s-vertical" class="text-xs font-bold">Parent Vertical *</Label>
				<select
					id="s-vertical"
					bind:value={sVerticalId}
					class="w-full h-9 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 px-2.5 text-xs font-medium text-slate-900 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
				>
					{#each serviceTree as v (v.id)}
						<option value={v.id}>{v.name} ({v.slug})</option>
					{/each}
				</select>
			</div>
			<div class="space-y-1">
				<Label for="s-name" class="text-xs font-bold">Service Name *</Label>
				<Input
					id="s-name"
					value={sName}
					oninput={(e: Event) => {
						sName = (e.target as HTMLInputElement).value;
						if (!sSlugTouched) sSlug = toSlug(sName);
					}}
					placeholder="e.g. Supermarket"
					class="h-9 text-xs"
				/>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label for="s-slug" class="text-xs font-bold">Slug *</Label>
					<Input
						id="s-slug"
						value={sSlug}
						oninput={(e: Event) => {
							sSlugTouched = true;
							sSlug = (e.target as HTMLInputElement).value;
						}}
						placeholder="e.g. supermarket"
						class="h-9 text-xs font-mono"
					/>
				</div>
				<div class="space-y-1">
					<Label for="s-icon" class="text-xs font-bold">Icon Key</Label>
					<Input
						id="s-icon"
						bind:value={sIcon}
						placeholder="e.g. shopping-cart, pill"
						class="h-9 text-xs font-mono"
					/>
				</div>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div class="space-y-1">
					<Label for="s-name-bn" class="text-xs font-bold">Localized Name (Optional)</Label>
					<Input
						id="s-name-bn"
						bind:value={sNameBn}
						placeholder="Optional secondary label"
						class="h-9 text-xs"
					/>
				</div>
				<div class="space-y-1">
					<Label for="s-order" class="text-xs font-bold">Sort Order</Label>
					<Input
						id="s-order"
						type="number"
						bind:value={sSortOrder}
						class="h-9 text-xs"
					/>
				</div>
			</div>
			<div class="flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-800 px-3 py-2.5">
				<div>
					<p class="text-xs font-bold text-slate-900 dark:text-white">Active Globally</p>
					<p class="text-[11px] text-slate-500">Allow countries to enable this service</p>
				</div>
				<Switch bind:checked={sIsActive} />
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (serviceModalOpen = false)} disabled={savingService}>
				Cancel
			</Button>
			<Button size="sm" onclick={saveService} disabled={savingService} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer">
				{savingService ? 'Saving...' : serviceModalMode === 'create' ? 'Create Service' : 'Save Changes'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Configure Onboarding Fields Modal -->
<Dialog.Root open={!!configDrawerService} onOpenChange={(v) => !v && (configDrawerService = null)}>
	<Dialog.Content class="max-w-md rounded-3xl p-6 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 dark:text-white">
				Onboarding Fields — {configDrawerService?.name}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-3 py-2">
			<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400">
				Fields shown to merchants registering for this service in {country.code || 'this country'}
			</p>
			<div class="grid grid-cols-2 gap-2.5">
				{#each ONBOARDING_FIELD_KEYS as f (f.key)}
					<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
						<input
							type="checkbox"
							checked={configDrawerOnboarding[f.key] ?? false}
							onchange={(e: Event) => (configDrawerOnboarding = { ...configDrawerOnboarding, [f.key]: (e.target as HTMLInputElement).checked })}
							class="accent-[#5B4DFF]"
						/>
						{f.label}
					</label>
				{/each}
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (configDrawerService = null)}>
				Cancel
			</Button>
			<Button size="sm" onclick={saveConfigDrawer} disabled={savingConfig} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer">
				{savingConfig ? 'Saving...' : 'Save'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Delete Confirmation Modal -->
<AlertDialog.Root open={deleteTarget !== null} onOpenChange={(o) => { if (!o && !deleting) deleteTarget = null; }}>
	<AlertDialog.Content class="max-w-md rounded-2xl">
		<AlertDialog.Header>
			<AlertDialog.Title class="text-base font-black">
				Delete {deleteTarget?.kind === 'vertical' ? 'Vertical' : 'Service'}?
			</AlertDialog.Title>
			<AlertDialog.Description class="text-xs leading-relaxed">
				Are you sure you want to permanently delete <strong>"{deleteTarget?.name}"</strong>?
				{#if deleteTarget?.kind === 'vertical' && (deleteTarget.childCount ?? 0) > 0}
					<span class="block mt-2 text-rose-600 font-semibold">
						This vertical still has {deleteTarget.childCount} service(s) under it — move or delete them first.
					</span>
				{/if}
			</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel disabled={deleting}>Cancel</AlertDialog.Cancel>
			<AlertDialog.Action
				onclick={confirmDelete}
				disabled={deleting || (deleteTarget?.kind === 'vertical' && (deleteTarget.childCount ?? 0) > 0)}
				class="bg-destructive text-white hover:bg-destructive/90 cursor-pointer"
			>
				{deleting ? 'Deleting...' : 'Delete'}
			</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
