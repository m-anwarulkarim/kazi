<script lang="ts">
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { toast } from 'svelte-sonner';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import { ArrowLeft, Store, Sliders, Save, Loader2, FileCheck2, Plus, X } from 'lucide-svelte';
	import {
		ICON_CHOICES,
		KYC_DOC_PRESETS,
		MERCHANT_SETTINGS_MODULES,
		STATUS_OPTIONS,
		defaultSettingsModulesForSlug,
		fieldsForVertical,
		slugify,
		type KycDocDef,
		type LifecycleStatus,
		type ServiceTreeNode,
		type VerticalTreeNode
	} from '../_lib/constants';

	let {
		mode,
		verticals = [],
		initial = null,
		initialVerticalId = '',
		initialCountryCode = '',
		initialTab = 'details'
	}: {
		mode: 'create' | 'edit';
		verticals: VerticalTreeNode[];
		initial?: ServiceTreeNode | null;
		initialVerticalId?: string;
		initialCountryCode?: string;
		initialTab?: 'details' | 'config';
	} = $props();

	let activeTab = $state<'details' | 'config'>(mode === 'edit' ? initialTab : 'details');

	// Core service fields
	let verticalId = $state(initial?.vertical_id || initialVerticalId || verticals[0]?.id || '');
	let name = $state(initial?.name ?? '');
	let nameBn = $state(initial?.name_bn ?? '');
	let slug = $state(initial?.slug ?? '');
	let icon = $state(initial?.icon || 'store');
	let sortOrder = $state(initial?.sort_order ?? 10);
	let status = $state<LifecycleStatus>(
		initial?.status ?? (initial?.is_active === false ? 'inactive' : 'active')
	);
	let enableInCurrentCountry = $state(true);
	let metaTitle = $state(initial?.meta_title ?? '');
	let metaDescription = $state(initial?.meta_description ?? '');
	let metaKeywords = $state<string[]>(Array.isArray(initial?.meta_keywords) ? [...initial.meta_keywords] : []);
	let saving = $state(false);

	// Country Config fields (for Edit mode)
	let configCountryCode = $state(initialCountryCode || (!country.isGlobalView ? country.code : '') || country.countries[0]?.code || 'BD');
	let configLoading = $state(false);
	let savingConfig = $state(false);
	let countryEnabled = $state(initial?.country_enabled ?? true);
	let countrySortOrder = $state(initial?.country_sort_order ?? initial?.sort_order ?? 10);
	let rawCountryConfig = $state<Record<string, any>>(initial?.country_config || {});
	let availabilityMode = $state<'live' | 'coming_soon' | 'maintenance'>('live');
	let promoBadge = $state('');
	let ageRestricted = $state(false);
	let rxRequired = $state(false);
	let onboardingFields = $state<Record<string, boolean>>({});
	let defaultMenus = $state<string[]>([]);
	let kycDocs = $state<KycDocDef[]>([]);
	let settingsModules = $state<string[]>([]);
	let kycCustomKey = $state('');
	let kycCustomLabel = $state('');

	let activeVerticals = $derived(verticals.filter((v) => !v.deleted_at));
	let selectedVertical = $derived(activeVerticals.find((v) => v.id === verticalId) ?? activeVerticals[0]);
	let selectedCountry = $derived(
		country.countries.find((c) => c.code === configCountryCode) ?? country.countries[0] ?? country.current
	);
	let statusLabel = $derived(STATUS_OPTIONS.find((s) => s.value === status)?.label ?? 'Active');
	let availabilityLabel = $derived(
		availabilityMode === 'coming_soon'
			? 'Coming Soon (Badge Only)'
			: availabilityMode === 'maintenance'
				? 'Maintenance (Temporarily Paused)'
				: 'Live (Bookable)'
	);

	function hydrateCountryConfig(svc: ServiceTreeNode, vSlug: string) {
		const cfg = svc.country_config || {};
		rawCountryConfig = cfg;
		countryEnabled = svc.country_enabled;
		countrySortOrder = svc.country_sort_order ?? svc.sort_order ?? 0;
		const fields = fieldsForVertical(vSlug);
		const nextOnboarding: Record<string, boolean> = {};
		for (const f of fields) {
			nextOnboarding[f.key] = !!(cfg.onboarding_fields && cfg.onboarding_fields[f.key]);
		}
		onboardingFields = nextOnboarding;
		defaultMenus = Array.isArray(cfg.default_menus) ? [...cfg.default_menus] : [];
		kycDocs = Array.isArray(cfg.kyc_documents) ? [...cfg.kyc_documents] : [];
		settingsModules = Array.isArray(cfg.settings_modules)
			? [...cfg.settings_modules]
			: defaultSettingsModulesForSlug(svc.slug);
		availabilityMode =
			cfg.availability_mode === 'coming_soon' || cfg.availability_mode === 'maintenance'
				? cfg.availability_mode
				: 'live';
		promoBadge = typeof cfg.promo_badge === 'string' ? cfg.promo_badge : '';
		ageRestricted = Boolean(cfg.age_restricted);
		rxRequired = Boolean(cfg.rx_required);
	}

	$effect(() => {
		if (initial) {
			verticalId = initial.vertical_id || initialVerticalId || verticals[0]?.id || '';
			name = initial.name ?? '';
			nameBn = initial.name_bn ?? '';
			slug = initial.slug ?? '';
			icon = initial.icon || 'store';
			sortOrder = initial.sort_order ?? 10;
			status = initial.status ?? (initial.is_active === false ? 'inactive' : 'active');
			metaTitle = initial.meta_title ?? '';
			metaDescription = initial.meta_description ?? '';
			metaKeywords = Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : [];
			const v = verticals.find((x) => x.id === initial.vertical_id);
			hydrateCountryConfig(initial, v?.slug || '');
		} else if (!verticalId && activeVerticals.length > 0) {
			verticalId = initialVerticalId || activeVerticals[0].id;
		}
	});

	async function reloadConfigForCountry(code: string) {
		configCountryCode = code;
		if (mode !== 'edit' || !initial?.id) return;
		const c = country.countries.find((x) => x.code === code);
		if (!c?.id) return;
		configLoading = true;
		try {
			const res = await api.get<ServiceTreeNode>(`/admin/vertical-services/${initial.id}`, {
				'X-Country-ID': c.id,
				'X-Country-Code': c.code
			});
			if (res.success && res.data) {
				hydrateCountryConfig(res.data, selectedVertical?.slug || '');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not load country configuration');
		} finally {
			configLoading = false;
		}
	}

	function toggleSettingsModule(key: string) {
		settingsModules = settingsModules.includes(key)
			? settingsModules.filter((k) => k !== key)
			: [...settingsModules, key];
	}

	function addKycPreset(preset: { key: string; label: string }) {
		if (kycDocs.some((d) => d.key === preset.key)) return;
		kycDocs = [...kycDocs, { key: preset.key, label: preset.label, required: true }];
	}

	function addCustomKycDoc() {
		const key = slugify(kycCustomKey || kycCustomLabel);
		const label = kycCustomLabel.trim() || kycCustomKey.trim();
		if (!key || !label) {
			toast.error('Enter a key or label for the custom document');
			return;
		}
		if (kycDocs.some((d) => d.key === key)) {
			toast.error('That document key is already in the list');
			return;
		}
		kycDocs = [...kycDocs, { key, label, required: true }];
		kycCustomKey = '';
		kycCustomLabel = '';
	}

	function toggleKycRequired(key: string) {
		kycDocs = kycDocs.map((d) => (d.key === key ? { ...d, required: !d.required } : d));
	}

	function removeKycDoc(key: string) {
		kycDocs = kycDocs.filter((d) => d.key !== key);
	}

	async function handleSaveDetails(e: Event) {
		e.preventDefault();
		const cleanName = name.trim();
		const cleanSlug = (slug.trim() || slugify(cleanName)).toLowerCase();
		if (!cleanName || !cleanSlug || !verticalId) {
			toast.error('Parent vertical, service name, and slug are required');
			return;
		}
		saving = true;
		try {
			const payload: Record<string, any> = {
				vertical_id: verticalId,
				name: cleanName,
				name_bn: nameBn.trim(),
				slug: cleanSlug,
				icon: icon.trim() || 'store',
				sort_order: Number(sortOrder) || 0,
				status,
				is_active: status === 'active',
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords
			};
			if (mode === 'edit' && initial?.id) {
				const res = await api.put(`/admin/vertical-services/${initial.id}`, payload);
				if (!res.success) throw new Error(res.error || 'Failed to update service');
				toast.success('Service updated');
			} else {
				if (enableInCurrentCountry && selectedCountry?.id) {
					payload.enable_in_country_id = selectedCountry.id;
				}
				const res = await api.post('/admin/vertical-services', payload);
				if (!res.success) throw new Error(res.error || 'Failed to create service');
				toast.success('Service created');
			}
			await goto('/admin/verticals-tree');
		} catch (err: any) {
			toast.error(err?.message || 'Could not save service');
		} finally {
			saving = false;
		}
	}

	async function handleSaveCountryConfig() {
		if (!initial?.id || !selectedCountry?.id) return;
		savingConfig = true;
		const newConfig = {
			...rawCountryConfig,
			onboarding_fields: onboardingFields,
			default_menus: defaultMenus,
			kyc_documents: kycDocs,
			settings_modules: settingsModules,
			availability_mode: availabilityMode,
			promo_badge: promoBadge.trim(),
			age_restricted: ageRestricted,
			rx_required: rxRequired
		};
		try {
			const res = await api.put(
				`/admin/country-services/${initial.id}`,
				{
					country_id: selectedCountry.id,
					is_active: countryEnabled,
					sort_order: Number(countrySortOrder) || 0,
					config: newConfig
				},
				{
					'X-Country-ID': selectedCountry.id,
					'X-Country-Code': selectedCountry.code
				}
			);
			if (!res.success) throw new Error(res.error || 'Failed to save configuration');
			rawCountryConfig = newConfig;
			toast.success(`Country configuration saved for ${name || initial.name} (${selectedCountry.code})`);
		} catch (err: any) {
			toast.error(err?.message || 'Could not save configuration');
		} finally {
			savingConfig = false;
		}
	}
</script>

<div class="max-w-3xl mx-auto space-y-6 pb-24">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/verticals-tree"
				class="inline-flex items-center justify-center w-9 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
				aria-label="Back to Verticals & Services"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<Store class="w-5 h-5 text-[#5B4DFF]" />
					<span>{mode === 'edit' ? `Edit Service — ${initial?.name || ''}` : 'Add New Service'}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{mode === 'edit'
						? 'Update parent vertical, localized names, SEO metadata, or country-specific onboarding rules.'
						: `Create a new child service under ${selectedVertical?.name || 'a vertical'}.`}
				</p>
			</div>
		</div>

		{#if mode === 'edit'}
			<div class="inline-flex items-center gap-1 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1">
				<button
					type="button"
					onclick={() => (activeTab = 'details')}
					class="px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {activeTab === 'details'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
				>
					Details &amp; SEO
				</button>
				<button
					type="button"
					onclick={() => (activeTab = 'config')}
					class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold transition-colors cursor-pointer {activeTab === 'config'
						? 'bg-[#5B4DFF] text-white'
						: 'text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800'}"
				>
					<Sliders class="w-3.5 h-3.5" />
					<span>Country Config</span>
				</button>
			</div>
		{/if}
	</div>

	{#if activeTab === 'details'}
		<form onsubmit={handleSaveDetails} class="space-y-5">
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
				<CardContent class="p-6 space-y-5">
					<!-- Parent Vertical -->
					<div class="space-y-1.5">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
							Parent Vertical <span class="text-rose-500">*</span>
						</span>
						<Select.Root
							type="single"
							value={verticalId}
							onValueChange={(v) => {
								if (v) verticalId = v;
							}}
						>
							<Select.Trigger class="w-full h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold">
								{selectedVertical ? `${selectedVertical.name} (${selectedVertical.slug})` : 'Select parent vertical'}
							</Select.Trigger>
							<Select.Content class="rounded-xl max-h-72">
								{#each activeVerticals as v (v.id)}
									<Select.Item value={v.id} label={v.name}>
										<span>{v.name}</span>
										<span class="ml-2 text-[10px] font-mono text-slate-400">({v.slug})</span>
									</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label for="s-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
								Service Name (EN) <span class="text-rose-500">*</span>
							</label>
							<Input
								id="s-name"
								bind:value={name}
								oninput={() => {
									if (mode === 'create') slug = slugify(name);
								}}
								placeholder="e.g. Meat & Fish Market"
								class="h-10 rounded-xl text-sm"
								required
							/>
						</div>

						<div class="space-y-1.5">
							<label for="s-name-bn" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
								Service Name (Bengali)
							</label>
							<Input
								id="s-name-bn"
								bind:value={nameBn}
								placeholder="e.g. মাংস ও মাছের বাজার"
								class="h-10 rounded-xl text-sm"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div class="space-y-1.5">
							<label for="s-slug" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
								Slug <span class="text-rose-500">*</span>
							</label>
							<Input
								id="s-slug"
								bind:value={slug}
								placeholder="e.g. meat_fish"
								class="h-10 rounded-xl font-mono text-xs"
								required
							/>
						</div>

						<div class="space-y-1.5">
							<label for="s-sort" class="text-xs font-bold text-slate-700 dark:text-slate-300 block">
								Sort Order
							</label>
							<Input
								id="s-sort"
								type="number"
								bind:value={sortOrder}
								class="h-10 rounded-xl text-sm"
							/>
						</div>

						<div class="space-y-1.5">
							<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Status</span>
							<Select.Root
								type="single"
								value={status}
								onValueChange={(v) => {
									if (v) status = v as LifecycleStatus;
								}}
							>
								<Select.Trigger class="w-full h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold">
									{statusLabel}
								</Select.Trigger>
								<Select.Content class="rounded-xl">
									{#each STATUS_OPTIONS as opt (opt.value)}
										<Select.Item value={opt.value} label={opt.label}>{opt.label}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						</div>
					</div>

					<!-- Icon Picker -->
					<div class="space-y-2">
						<span class="text-xs font-bold text-slate-700 dark:text-slate-300 block">Icon</span>
						<div class="grid grid-cols-6 sm:grid-cols-9 gap-1.5 p-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40">
							{#each ICON_CHOICES as ic (ic.key)}
								{@const Ic = ic.icon}
								<button
									type="button"
									title={ic.label}
									onclick={() => (icon = ic.key)}
									class="flex flex-col items-center justify-center gap-1 rounded-lg p-2 text-[10px] font-semibold transition-colors cursor-pointer {icon === ic.key
										? 'bg-[#5B4DFF] text-white shadow-xs'
										: 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/70 dark:hover:bg-slate-700'}"
								>
									<Ic class="w-4 h-4" />
									<span class="truncate max-w-full">{ic.label}</span>
								</button>
							{/each}
						</div>
					</div>

					{#if mode === 'create' && selectedCountry?.id}
						<label class="flex items-center gap-2.5 rounded-xl border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50/60 dark:bg-emerald-950/30 px-3.5 py-2.5 text-xs font-semibold text-emerald-800 dark:text-emerald-200 cursor-pointer">
							<input type="checkbox" bind:checked={enableInCurrentCountry} class="accent-emerald-600" />
							<span>Enable immediately in {selectedCountry.name} ({selectedCountry.code})</span>
						</label>
					{/if}
				</CardContent>
			</Card>

			<!-- Universal SEO Metadata -->
			<SeoMetadataSection
				bind:slug
				bind:metaTitle
				bind:metaDescription
				bind:metaKeywords
				sourceName={name}
				showSlug={false}
				urlPrefix="https://kaziai.tech/service/"
			/>

			<div class="flex items-center justify-end gap-2.5 pt-2">
				<a
					href="/admin/verticals-tree"
					class="inline-flex items-center justify-center h-10 px-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
				>
					Cancel
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
				>
					{#if saving}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						<span>Saving...</span>
					{:else}
						<Save class="w-4 h-4 mr-1.5" />
						<span>{mode === 'edit' ? 'Update Service' : 'Create Service'}</span>
					{/if}
				</Button>
			</div>
		</form>
	{:else}
		<!-- Full-Page Country Configuration Tab -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xs">
			<CardContent class="p-6 space-y-5">
				<div class="flex flex-wrap items-center justify-between gap-3 pb-3 border-b border-slate-100 dark:border-slate-800">
					<div>
						<h2 class="text-sm font-black text-slate-900 dark:text-white">
							Country Availability, Onboarding &amp; KYC Rules
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							Configure per-country visibility, storefront badges, KYC documents, and merchant settings modules.
						</p>
					</div>
					<Select.Root
						type="single"
						value={configCountryCode}
						onValueChange={(v) => {
							if (v) void reloadConfigForCountry(v);
						}}
					>
						<Select.Trigger class="h-9 min-w-[170px] rounded-xl border-emerald-200 dark:border-emerald-800 bg-emerald-50/70 dark:bg-emerald-950/40 text-xs font-bold text-emerald-700 dark:text-emerald-300">
							<span class="inline-flex items-center gap-1.5">
								<CountryFlag code={selectedCountry?.code} size="xs" />
								<span>{selectedCountry?.name} ({selectedCountry?.code})</span>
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
				</div>

				{#if configLoading}
					<div class="flex items-center justify-center py-12 text-slate-400">
						<Loader2 class="w-5 h-5 animate-spin mr-2" />
						<span class="text-xs font-semibold">Loading configuration for {configCountryCode}...</span>
					</div>
				{:else}
					<!-- Storefront Availability, Promo Badge & Compliance Flags -->
					<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/60 p-4 space-y-3.5">
						<p class="text-[11px] font-bold uppercase tracking-wide text-slate-500">
							Storefront Availability &amp; Badges ({selectedCountry?.code})
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
							<div class="space-y-1.5">
								<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Availability Mode</span>
								<Select.Root
									type="single"
									value={availabilityMode}
									onValueChange={(v) => {
										if (v) availabilityMode = v as 'live' | 'coming_soon' | 'maintenance';
									}}
								>
									<Select.Trigger class="w-full h-9 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-semibold">
										{availabilityLabel}
									</Select.Trigger>
									<Select.Content class="rounded-xl">
										<Select.Item value="live" label="Live (Bookable)">Live (Bookable)</Select.Item>
										<Select.Item value="coming_soon" label="Coming Soon (Badge Only)">Coming Soon (Badge Only)</Select.Item>
										<Select.Item value="maintenance" label="Maintenance (Temporarily Paused)">Maintenance (Temporarily Paused)</Select.Item>
									</Select.Content>
								</Select.Root>
							</div>
							<div class="space-y-1.5">
								<label for="svc-promo-badge" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
									Promo Badge (Optional)
								</label>
								<Input
									id="svc-promo-badge"
									bind:value={promoBadge}
									placeholder="e.g. NEW, 24/7, 15 min"
									class="h-9 rounded-xl text-xs"
								/>
							</div>
						</div>
						<div class="flex flex-wrap items-center gap-5 pt-1">
							<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
								<input type="checkbox" bind:checked={ageRestricted} class="accent-[#5B4DFF]" />
								<span>Age 18+ Restricted</span>
							</label>
							<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
								<input type="checkbox" bind:checked={rxRequired} class="accent-[#5B4DFF]" />
								<span>Prescription Required (Rx)</span>
							</label>
						</div>
					</div>

					<!-- Onboarding Fields -->
					<div>
						<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400 mb-2">
							Onboarding Fields for <span class="text-slate-700 dark:text-slate-200">{name || initial?.name}</span> in {selectedCountry?.name} ({selectedCountry?.code})
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each fieldsForVertical(selectedVertical?.slug || '') as f (f.key)}
								<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer rounded-xl border border-slate-200/80 dark:border-slate-800 px-3 py-2.5 hover:bg-slate-50 dark:hover:bg-slate-800/60">
									<input
										type="checkbox"
										checked={onboardingFields[f.key] ?? false}
										onchange={(e: Event) =>
											(onboardingFields = {
												...onboardingFields,
												[f.key]: (e.target as HTMLInputElement).checked
											})}
										class="accent-[#5B4DFF]"
									/>
									<span>{f.label}</span>
								</label>
							{/each}
						</div>
					</div>

					<!-- Required KYC Documents -->
					<div class="border-t border-slate-100 dark:border-slate-800 pt-4">
						<p class="text-[11px] font-bold uppercase tracking-wide text-slate-400 mb-2.5 flex items-center gap-1.5">
							<FileCheck2 class="w-3.5 h-3.5" />
							Required KYC Documents
						</p>

						{#if kycDocs.length > 0}
							<div class="space-y-1.5 mb-3">
								{#each kycDocs as doc (doc.key)}
									<div class="flex items-center justify-between gap-2 rounded-xl border border-slate-200/80 dark:border-slate-800 px-3 py-2">
										<label class="flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200 cursor-pointer">
											<input
												type="checkbox"
												checked={doc.required}
												onchange={() => toggleKycRequired(doc.key)}
												class="accent-[#5B4DFF]"
											/>
											<span>{doc.label}</span>
											<span class="text-[10px] font-mono text-slate-400">({doc.key})</span>
											{#if !doc.required}
												<span class="text-[10px] font-bold text-slate-400">optional</span>
											{/if}
										</label>
										<button
											type="button"
											aria-label="Remove {doc.label}"
											onclick={() => removeKycDoc(doc.key)}
											class="p-1 rounded text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer"
										>
											<X class="w-3.5 h-3.5" />
										</button>
									</div>
								{/each}
							</div>
						{/if}

						<p class="text-[10px] font-semibold text-slate-400 mb-1.5">Quick add:</p>
						<div class="flex flex-wrap gap-1.5 mb-3">
							{#each KYC_DOC_PRESETS as preset (preset.key)}
								<button
									type="button"
									disabled={kycDocs.some((d) => d.key === preset.key)}
									onclick={() => addKycPreset(preset)}
									class="text-[11px] font-bold rounded-lg border border-slate-200 dark:border-slate-700 px-2.5 py-1 hover:bg-slate-50 dark:hover:bg-slate-800 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
								>
									+ {preset.label}
								</button>
							{/each}
						</div>

						<div class="flex items-center gap-2">
							<Input bind:value={kycCustomKey} placeholder="custom_key" class="h-8 rounded-lg text-xs font-mono" />
							<Input bind:value={kycCustomLabel} placeholder="Custom Document Label" class="h-8 rounded-lg text-xs" />
							<Button type="button" variant="outline" size="sm" onclick={addCustomKycDoc} class="h-8 px-2.5 rounded-lg text-xs font-bold shrink-0 cursor-pointer">
								<Plus class="w-3.5 h-3.5" />
							</Button>
						</div>
					</div>

					<!-- Merchant Settings Modules -->
					<div class="border-t border-slate-100 dark:border-slate-800 pt-4">
						<p class="text-[11px] font-bold text-slate-700 dark:text-slate-200 uppercase tracking-wider mb-1">
							Merchant Settings Modules
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400 mb-3">
							Controls which service-specific sections appear in /merchant/settings for this service in {selectedCountry?.code ?? 'this country'}.
						</p>
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
							{#each MERCHANT_SETTINGS_MODULES as mod (mod.key)}
								{@const checked = settingsModules.includes(mod.key)}
								<label
									class="flex items-start gap-2.5 rounded-xl border px-3 py-2.5 text-xs cursor-pointer transition-colors {checked
										? 'border-[#5B4DFF]/40 bg-[#5B4DFF]/5 dark:bg-violet-500/10'
										: 'border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-800/60'}"
								>
									<input
										type="checkbox"
										{checked}
										onchange={() => toggleSettingsModule(mod.key)}
										class="mt-0.5 rounded border-slate-300 text-[#5B4DFF] focus:ring-[#5B4DFF]"
									/>
									<span class="min-w-0">
										<span class="block font-bold text-slate-800 dark:text-slate-100 leading-tight">{mod.label}</span>
										<span class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">{mod.hint}</span>
									</span>
								</label>
							{/each}
						</div>
					</div>

					<div class="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-slate-800">
						<a
							href="/admin/verticals-tree"
							class="inline-flex items-center justify-center h-10 px-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
						>
							Back to Tree
						</a>
						<Button
							type="button"
							onclick={handleSaveCountryConfig}
							disabled={savingConfig}
							class="h-10 px-5 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
						>
							{#if savingConfig}
								<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
								<span>Saving...</span>
							{:else}
								<Save class="w-4 h-4 mr-1.5" />
								<span>Save Country Config</span>
							{/if}
						</Button>
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}
</div>
