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
		CheckCircle2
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
	let configDrawerService = $state<ServiceTreeNode | null>(null);
	let configDrawerOnboarding = $state<Record<string, boolean>>({});
	let configDrawerMenus = $state<string[]>([]);
	let savingConfig = $state(false);

	let totalServices = $derived(serviceTree.reduce((sum, v) => sum + v.services.length, 0));
	let enabledServices = $derived(
		serviceTree.reduce((sum, v) => sum + v.services.filter((s) => s.country_enabled).length, 0)
	);

	async function loadServiceTree() {
		loading = true;
		try {
			const res = await api.get<VerticalTreeNode[]>('/admin/verticals-tree');
			if (res.success && Array.isArray(res.data)) {
				serviceTree = res.data;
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

	function toggleVerticalExpanded(id: string) {
		const next = new Set(expandedVerticals);
		if (next.has(id)) next.delete(id);
		else next.add(id);
		expandedVerticals = next;
	}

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
		<div class="flex items-center gap-2">
			<span class="inline-flex items-center gap-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-950/50 border border-emerald-200/70 dark:border-emerald-800 px-3 py-1.5 text-xs font-bold text-emerald-700 dark:text-emerald-400">
				<Globe class="w-3.5 h-3.5" />
				<span>{country.current.name || country.code || 'Active Country'} ({country.code || '—'})</span>
			</span>
			<Button variant="outline" size="sm" onclick={loadServiceTree} disabled={loading} class="rounded-xl text-xs font-bold">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				Refresh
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
				<div class="flex flex-col items-center justify-center py-14 text-slate-400 gap-2">
					<Inbox class="w-8 h-8" />
					<p class="text-xs font-semibold">No verticals configured yet</p>
				</div>
			{:else}
				<div class="space-y-3">
					{#each serviceTree as v (v.id)}
						<div class="rounded-xl border border-slate-200 dark:border-slate-700 overflow-hidden">
							<button
								type="button"
								onclick={() => toggleVerticalExpanded(v.id)}
								aria-label={v.name}
								class="w-full flex items-center justify-between gap-2 px-4 py-3 bg-slate-50 dark:bg-slate-800/60 hover:bg-slate-100/80 dark:hover:bg-slate-800 transition-colors cursor-pointer"
							>
								<span class="flex items-center gap-2 text-sm font-bold text-slate-900 dark:text-white">
									<ChevronDown class="w-4 h-4 text-slate-500 transition-transform {expandedVerticals.has(v.id) ? '' : '-rotate-90'}" />
									<span>{v.name}</span>
									<span class="text-[11px] font-mono font-normal text-slate-400">({v.slug})</span>
								</span>
								<span class="text-xs font-semibold text-slate-500 dark:text-slate-400">
									{v.services.filter((s) => s.country_enabled).length} / {v.services.length} active
								</span>
							</button>
							{#if expandedVerticals.has(v.id)}
								<div class="divide-y divide-slate-100 dark:divide-slate-800">
									{#each v.services as svc (svc.id)}
										<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
											<div class="flex items-center gap-2.5">
												<span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100">{svc.name}</span>
												<span class="text-[11px] font-mono text-slate-400">{svc.slug}</span>
											</div>
											<div class="flex items-center gap-2.5">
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
													class="h-7 px-2.5 text-[11px] font-bold rounded-lg"
												>
													<Sliders class="w-3 h-3 mr-1" />
													Onboarding Fields
												</Button>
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
								</div>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>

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
			<Button size="sm" onclick={saveConfigDrawer} disabled={savingConfig} class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white">
				{savingConfig ? 'Saving...' : 'Save'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
