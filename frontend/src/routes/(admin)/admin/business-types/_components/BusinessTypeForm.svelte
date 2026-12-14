<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import { Layers } from 'lucide-svelte';
	import { country } from '$lib/stores/country.svelte';
	import { BUSINESS_TYPE_ICONS } from '$lib/config/business-types';
	import { toast } from 'svelte-sonner';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	export interface AdminBusinessType {
		id: string;
		slug: string;
		label?: string;
		label_en: string;
		label_bn?: string;
		description?: string;
		description_en: string;
		description_bn?: string;
		icon: string;
		base_type: string;
		sort_order: number;
		is_active: boolean;
		is_system: boolean;
		parent_id?: string | null;
		allowed_countries?: string[];
		allowed_cities?: string[];
		default_menus?: string[];
		merchant_count: number;
	}

	const ALL_MERCHANT_MENUS: { key: string; label: string }[] = [
		{ key: 'live_kds', label: 'Live Dashboard' },
		{ key: 'kanban_kds', label: 'Kitchen / Order Board' },
		{ key: 'orders', label: 'Order History' },
		{ key: 'book_rider', label: 'Deliveries / Rider' },
		{ key: 'menu', label: 'Menu / Products' },
		{ key: 'prescription_vault', label: 'Prescription / Report Vault' },
		{ key: 'dine_in', label: 'Dine-In / Bookings' },
		{ key: 'floor_live', label: 'Live Floor' },
		{ key: 'floor_plan', label: 'Floor Plan & Tables' },
		{ key: 'returns', label: 'Returns & Refunds' },
		{ key: 'subscriptions', label: 'Subscriptions / Boxes' },
		{ key: 'inventory', label: 'Inventory & Stock' },
		{ key: 'import_export', label: 'Bulk Import / Export' },
		{ key: 'global_shipping', label: 'Global Shipping' },
		{ key: 'reels', label: 'Reels & Live' },
		{ key: 'ads', label: 'Sponsored Ads' },
		{ key: 'pricing_ai', label: 'AI Pricing' },
		{ key: 'copilot', label: 'AI Copilot' },
		{ key: 'promotions', label: 'Promotions & Offers' },
		{ key: 'analytics', label: 'Analytics' },
		{ key: 'payouts', label: 'Payouts & Balance' },
		{ key: 'reviews', label: 'Customer Reviews' },
		{ key: 'staff', label: 'Staff Management' },
		{ key: 'tutorials', label: 'Video Academy' },
		{ key: 'settings', label: 'Store Settings' },
		{ key: 'support', label: 'Partner Support' },
		{ key: 'onboarding', label: 'Onboarding Profile' }
	];

	const BASE_TYPES = [
		{ id: 'restaurant', label: 'Restaurant-style (KDS, dine-in, menu)' },
		{ id: 'cloud_kitchen', label: 'Cloud kitchen (delivery only)' },
		{ id: 'grocery_mart', label: 'Grocery / retail (products & stock)' },
		{ id: 'pharmacy', label: 'Pharmacy (prescriptions)' }
	];

	const DEFAULT_MENUS = [
		'live_kds',
		'orders',
		'book_rider',
		'menu',
		'promotions',
		'analytics',
		'payouts',
		'reviews',
		'staff',
		'settings',
		'support',
		'onboarding'
	];

	let {
		mode = 'create',
		initial = null,
		allTypes = [],
		saving = false,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: Partial<AdminBusinessType> | null;
		allTypes?: AdminBusinessType[];
		saving?: boolean;
		onsubmit: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	let label = $state('');
	let description = $state('');
	let icon = $state('store');
	let base_type = $state('restaurant');
	let sort_order = $state(100);
	let is_active = $state(true);
	let parent_id = $state('');
	let allowed_countries = $state<string[]>([]);
	let allowed_cities_csv = $state('');
	let default_menus = $state<string[]>([...DEFAULT_MENUS]);
	let fieldErrors = $state<FieldErrors>({});

	function clearFieldError(field: string) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	$effect(() => {
		if (initial) {
			label = initial.label || initial.label_en || '';
			description = initial.description || initial.description_en || '';
			icon = initial.icon || 'store';
			base_type = initial.base_type || 'restaurant';
			sort_order = initial.sort_order ?? 100;
			is_active = initial.is_active ?? true;
			parent_id = initial.parent_id || '';
			allowed_countries = Array.isArray(initial.allowed_countries)
				? [...initial.allowed_countries]
				: [];
			allowed_cities_csv = Array.isArray(initial.allowed_cities)
				? initial.allowed_cities.join(', ')
				: '';
			default_menus = Array.isArray(initial.default_menus)
				? [...initial.default_menus]
				: [...DEFAULT_MENUS];
		}
	});

	let parentOptions = $derived(allTypes.filter((x) => x.id !== initial?.id));

	function parseCsv(raw: string): string[] {
		return raw
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);
	}

	function toggleCountry(code: string) {
		if (allowed_countries.includes(code)) {
			allowed_countries = allowed_countries.filter((c) => c !== code);
		} else {
			allowed_countries = [...allowed_countries, code];
		}
	}

	function toggleDefaultMenu(key: string) {
		if (default_menus.includes(key)) {
			default_menus = default_menus.filter((k) => k !== key);
		} else {
			default_menus = [...default_menus, key];
		}
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		const trimmedLabel = label.trim();
		if (trimmedLabel.length < 2) {
			nextErrors.label = 'Business type label must be at least 2 characters.';
		}
		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, ['label']);
			return;
		}
		fieldErrors = {};
		const trimmedDesc = description.trim();
		try {
			await onsubmit({
				label: trimmedLabel,
				label_en: trimmedLabel,
				label_bn: initial?.label_bn ?? '',
				description: trimmedDesc,
				description_en: trimmedDesc,
				description_bn: initial?.description_bn ?? '',
				icon,
				base_type,
				sort_order: Number(sort_order) || 100,
				is_active,
				parent_id: parent_id || '',
				allowed_countries,
				allowed_cities: parseCsv(allowed_cities_csv),
				default_menus
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save business type.');
			const mapped = mapApiErrorToField(clean, {
				label: /label|name|slug|duplicate|already exists/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, ['label']);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'edit' ? 'Edit Business Type' : 'New Business Type'}
	subtitle={mode === 'edit'
		? 'Update merchant category settings, icon, and default panel menus'
		: 'Create a new merchant business type available across onboarding and storefronts'}
	backHref="/admin/business-types"
	backLabel="Back to Business Types"
	submitLabel={mode === 'edit' ? 'Save Changes' : 'Create Business Type'}
	{saving}
	formId="business-type-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">General Information</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-1.5" data-field="label">
					<Label for="bt-label" class="text-xs font-semibold text-slate-700">Label *</Label>
					<Input
						id="bt-label"
						bind:value={label}
						oninput={() => clearFieldError('label')}
						maxlength={80}
						placeholder="e.g. Bakery"
						class="rounded-xl {fieldErrorClass(Boolean(fieldErrors.label))}"
					/>
					{#if fieldErrors.label}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.label}</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<Label for="bt-desc" class="text-xs font-semibold text-slate-700">Description</Label>
					<Input
						id="bt-desc"
						bind:value={description}
						maxlength={160}
						placeholder="Short description shown to merchants during onboarding"
						class="rounded-xl"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="bt-base" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						Panel Behaviour (Base Type)
					</Label>
					<Select.Root
						type="single"
						value={base_type}
						onValueChange={(v) => {
							if (v) base_type = v;
						}}
					>
						<Select.Trigger
							id="bt-base"
							class="w-full data-[size=default]:h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-xs font-semibold text-slate-800 dark:text-slate-100 shadow-2xs"
						>
							<span>{BASE_TYPES.find((b) => b.id === base_type)?.label ?? base_type}</span>
						</Select.Trigger>
						<Select.Content class="rounded-xl border-slate-200 dark:border-slate-700 p-1">
							{#each BASE_TYPES as b (b.id)}
								<Select.Item value={b.id} label={b.label} class="rounded-lg text-xs font-medium">
									{b.label}
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>

				<div class="space-y-2">
					<Label class="text-xs font-semibold text-slate-700">Icon</Label>
					<div class="flex flex-wrap gap-2">
						{#each Object.keys(BUSINESS_TYPE_ICONS) as key (key)}
							{@const Ico = BUSINESS_TYPE_ICONS[key]}
							<button
								type="button"
								title={key}
								onclick={() => (icon = key)}
								class="flex h-10 w-10 cursor-pointer items-center justify-center rounded-xl border transition-all {icon === key
									? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
									: 'border-slate-200 text-slate-500 hover:border-slate-300'}"
							>
								<Ico class="h-4 w-4" />
							</button>
						{/each}
					</div>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<CardTitle class="text-sm font-bold text-slate-900">
						Default Merchant Menus ({default_menus.length} selected)
					</CardTitle>
					<div class="flex items-center gap-2 text-xs">
						<button
							type="button"
							onclick={() => (default_menus = ALL_MERCHANT_MENUS.map((m) => m.key))}
							class="cursor-pointer font-semibold text-[#5B4DFF] hover:underline"
						>
							Select all
						</button>
						<span class="text-slate-300">|</span>
						<button
							type="button"
							onclick={() => (default_menus = ['live_kds', 'orders', 'menu', 'payouts', 'settings'])}
							class="cursor-pointer font-semibold text-slate-500 hover:underline"
						>
							Minimal
						</button>
					</div>
				</div>
			</CardHeader>
			<CardContent>
				<div class="grid max-h-72 grid-cols-2 gap-2 overflow-y-auto rounded-xl border border-slate-200 bg-slate-50/70 p-3 sm:grid-cols-3">
					{#each ALL_MERCHANT_MENUS as m (m.key)}
						{@const checked = default_menus.includes(m.key)}
						<label
							class="flex cursor-pointer items-center gap-2 rounded-lg border px-2.5 py-2 text-xs font-medium transition-colors {checked
								? 'border-[#5B4DFF]/50 bg-[#5B4DFF]/10 font-semibold text-[#5B4DFF]'
								: 'border-slate-200/80 bg-white text-slate-600'}"
						>
							<input
								type="checkbox"
								{checked}
								onchange={() => toggleDefaultMenu(m.key)}
								class="shrink-0 accent-[#5B4DFF]"
							/>
							<span class="truncate">{m.label}</span>
						</label>
					{/each}
				</div>
			</CardContent>
		</Card>
	{/snippet}

	{#snippet sidebar()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Status & Hierarchy</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/60 px-3.5 py-3">
					<div>
						<p class="text-xs font-bold text-slate-800">Active</p>
						<p class="text-[11px] text-slate-500">Visible in onboarding and filters</p>
					</div>
					<Switch bind:checked={is_active} aria-label="Toggle active status" />
				</div>

				<div class="space-y-1.5">
					<Label for="bt-order" class="text-xs font-semibold text-slate-700">Sort Order</Label>
					<Input id="bt-order" type="number" bind:value={sort_order} class="rounded-xl" />
				</div>

				<div class="space-y-1.5">
					<Label for="bt-parent" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						Parent Type (Optional)
					</Label>
					<FilterDropdown
						value={parent_id || 'ALL'}
						allLabel="None (Top-level)"
						placeholder="Search parent type..."
						widthClass="w-full"
						icon={Layers}
						options={parentOptions.map((p) => ({
							value: p.id,
							label: p.label || p.label_en,
							badge: p.slug
						}))}
						onchange={(v) => (parent_id = v === 'ALL' ? '' : v)}
					/>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Regional Availability</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-1.5">
					<Label class="text-xs font-semibold text-slate-700">Allowed Countries</Label>
					<div class="flex flex-wrap gap-1.5 rounded-xl border border-slate-200 p-2.5">
						{#each country.countries as c (c.code)}
							{@const selected = allowed_countries.includes(c.code)}
							<button
								type="button"
								onclick={() => toggleCountry(c.code)}
								class="cursor-pointer rounded-lg px-2 py-1 text-[11px] font-bold transition-colors {selected
									? 'bg-[#5B4DFF] text-white'
									: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
							>
								{c.code}
							</button>
						{/each}
					</div>
					<p class="text-[11px] text-slate-400">No selection means allowed in every country.</p>
				</div>

				<div class="space-y-1.5">
					<Label for="bt-cities" class="text-xs font-semibold text-slate-700">
						Allowed Cities (Comma-separated)
					</Label>
					<Input
						id="bt-cities"
						bind:value={allowed_cities_csv}
						placeholder="Dhaka, London (empty = all)"
						class="rounded-xl"
					/>
				</div>
			</CardContent>
		</Card>
	{/snippet}
</EntityFormLayout>
