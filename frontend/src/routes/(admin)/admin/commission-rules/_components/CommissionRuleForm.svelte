<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import FilterDropdown, { type FilterOption } from '$lib/components/admin/FilterDropdown.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { country } from '$lib/stores/country.svelte';
	import { toast } from 'svelte-sonner';
	import { BadgeDollarSign, Building2, Calendar, Flag, Globe, MapPin, Package, SlidersHorizontal, Store, Tag, Target } from 'lucide-svelte';
	import CommissionModeEditor, { validateTierDrafts, type TierDraft } from '$lib/components/shared/CommissionModeEditor.svelte';
	import type { CommissionRule, CommissionTier, RuleTargets } from '../types';
	import { cleanRuleText, formatBusinessTypeBadge, formatPaisa, toDateTimeLocal } from '../helpers';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	let {
		mode,
		initialRule = null,
		targets,
		saving = false,
		onSave
	}: {
		mode: 'create' | 'edit';
		initialRule?: CommissionRule | null;
		targets: RuleTargets;
		saving?: boolean;
		onSave: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	type ScopeType = 'product' | 'category' | 'merchant' | 'zone' | 'city' | 'country' | 'global';
	type CalcType = 'percentage' | 'flat_amount' | 'tiered';

	const initialRuleType = (
		initialRule && ['product', 'category', 'merchant', 'zone', 'city', 'country', 'global'].includes(initialRule.rule_type)
			? initialRule.rule_type
			: 'global'
	) as ScopeType;
	const initialCalcType = (
		initialRule && ['percentage', 'flat_amount', 'tiered'].includes(initialRule.calc_type || '')
			? initialRule.calc_type
			: 'percentage'
	) as CalcType;
	const initialTierBasis: 'amount' | 'quantity' =
		initialRule?.tier_basis === 'quantity' ? 'quantity' : 'amount';

	const hadScheduleOnEdit = Boolean(initialRule?.starts_at || initialRule?.ends_at);

	let name = $state(cleanRuleText(initialRule?.name ?? ''));
	let ruleType = $state<ScopeType>(initialRuleType);
	let calcType = $state<CalcType>(initialCalcType);
	let tierBasis = $state<'amount' | 'quantity'>(initialTierBasis);
	let applyPer = $state<'order' | 'item'>((initialRule?.apply_per === 'item' ? 'item' : 'order'));
	let countryId = $state(initialRule?.country_id ?? '');
	let cityName = $state(initialRule?.city_name ?? '');
	let zoneId = $state(initialRule?.zone_id ?? '');
	let merchantId = $state(initialRule?.merchant_id ?? '');
	let categoryId = $state(initialRule?.category_id ?? '');
	let productCategoryId = $state(initialRule?.product_category_id ?? '');
	let productId = $state(initialRule?.product_id ?? '');
	let commissionPct = $state<number>(Number(initialRule?.commission_pct ?? 15));
	let flatAmountMajor = $state<number>(Number((((initialRule?.flat_amount ?? 0) as number) / 100).toFixed(2)));
	let serviceFeeAmount = $state<number>(Number((((initialRule?.service_fee ?? 0) as number) / 100).toFixed(2)));
	let minOrderAmount = $state<number>(Number((((initialRule?.min_order ?? 0) as number) / 100).toFixed(2)));
	let priority = $state<number>(Number(initialRule?.priority ?? 10));
	let startsAt = $state(toDateTimeLocal(initialRule?.starts_at));
	let endsAt = $state(toDateTimeLocal(initialRule?.ends_at));
	let isActive = $state(initialRule ? Boolean(initialRule.is_active) : true);
	let fieldErrors = $state<FieldErrors>({});

	const selectedCountryObj = $derived(
		countryId ? (targets.countries ?? []).find((c) => c.id === countryId) ?? null : null
	);
	const selectedCityObj = $derived(
		cityName ? (targets.cities ?? []).find((c) => c.name.toLowerCase() === cityName.toLowerCase()) ?? null : null
	);
	const selectedMerchantObj = $derived(
		merchantId ? targets.merchants.find((m) => m.id === merchantId) ?? null : null
	);
	const selectedZoneObj = $derived(
		zoneId ? targets.zones.find((z) => z.id === zoneId) ?? null : null
	);
	const selectedProductObj = $derived(
		productId ? (targets.products ?? []).find((p) => p.id === productId) ?? null : null
	);
	const CURRENCY_SYM_MAP: Record<string, string> = { BDT: '৳', GBP: '£', USD: '$', EUR: '€', AED: 'د.إ', SAR: '﷼' };
	const activeCurrency = $derived(
		selectedProductObj?.currency ||
			selectedMerchantObj?.currency ||
			selectedZoneObj?.currency ||
			selectedCityObj?.currency ||
			selectedCountryObj?.currency_code ||
			initialRule?.currency ||
			country.current?.currency_code ||
			'BDT'
	);
	const activeCurrencySymbol = $derived(
		CURRENCY_SYM_MAP[activeCurrency] || country.current?.currency_symbol || '৳'
	);

	function clearFieldError(field: string) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	let tiers = $state<TierDraft[]>(
		Array.isArray(initialRule?.tiers) && initialRule.tiers.length > 0
			? initialRule.tiers.map((t) => ({
					min_major:
						initialTierBasis === 'quantity'
							? String(t.min_amount || 0)
							: String((t.min_amount || 0) / 100),
					max_major:
						t.max_amount != null
							? initialTierBasis === 'quantity'
								? String(t.max_amount)
								: String(t.max_amount / 100)
							: '',
					rate_type: t.rate_type === 'flat_amount' ? 'flat_amount' : 'percentage',
					rate_value:
						t.rate_type === 'flat_amount'
							? String(((t.rate_value || 0) / 100).toFixed(2))
							: String(t.rate_value ?? 0)
				}))
			: [
					{ min_major: '0', max_major: '500', rate_type: 'percentage', rate_value: '15' },
					{ min_major: '500', max_major: '', rate_type: 'percentage', rate_value: '12' }
				]
	);

	const filteredProducts = $derived.by(() => {
		const all = targets.products ?? [];
		if (!merchantId) return all;
		return all.filter((p) => p.merchant_id === merchantId);
	});

	const filteredProductCategories = $derived.by(() => {
		const all = targets.product_categories ?? [];
		if (!merchantId) return all;
		return all.filter((c) => c.merchant_id === merchantId);
	});

	const SCOPE_CARDS: Array<{ id: ScopeType; label: string; desc: string; rank: string; icon: any }> = [
		{ id: 'product', label: 'Product', desc: 'Single menu item', rank: '#1 Highest', icon: Package },
		{ id: 'category', label: 'Category', desc: 'Menu or global category', rank: '#2', icon: Tag },
		{ id: 'merchant', label: 'Store', desc: 'Specific merchant', rank: '#3', icon: Store },
		{ id: 'zone', label: 'Zone', desc: 'Delivery zone', rank: '#4', icon: MapPin },
		{ id: 'city', label: 'City', desc: 'City-wide default', rank: '#5', icon: Building2 },
		{ id: 'country', label: 'Country', desc: 'Market / country', rank: '#6', icon: Flag },
		{ id: 'global', label: 'Global', desc: 'Platform default', rank: '#7 Base', icon: Globe }
	];

	const countryDropdownOptions = $derived<FilterOption[]>(
		(targets.countries ?? []).map((c) => ({
			value: c.id,
			label: c.name,
			sublabel: c.code,
			badge: c.currency_code || undefined,
			dotColor: 'indigo'
		}))
	);

	const cityDropdownOptions = $derived<FilterOption[]>(
		(targets.cities ?? []).map((c) => ({
			value: c.name,
			label: c.name,
			sublabel: c.country_code || undefined,
			badge: c.currency || undefined,
			dotColor: 'amber'
		}))
	);

	const zoneDropdownOptions = $derived<FilterOption[]>(
		targets.zones.map((z) => ({
			value: z.id,
			label: z.name,
			sublabel: z.city_name || undefined,
			badge: z.currency || undefined,
			dotColor: 'emerald'
		}))
	);

	const merchantDropdownOptions = $derived<FilterOption[]>(
		targets.merchants.map((m) => ({
			value: m.id,
			label: m.name,
			imageUrl: m.logo_url ? mediaUrl(m.logo_url) : null,
			badge: formatBusinessTypeBadge(m.business_type),
			sublabel: [m.zone_name || 'All Zones', m.currency || ''].filter(Boolean).join(' · ')
		}))
	);

	const prodCatDropdownOptions = $derived<FilterOption[]>(
		filteredProductCategories.map((pc) => ({
			value: pc.id,
			label: pc.name,
			imageUrl: pc.icon_url ? mediaUrl(pc.icon_url) : null,
			sublabel: pc.merchant_name || undefined
		}))
	);

	const globalCatDropdownOptions = $derived<FilterOption[]>(
		targets.categories.map((c) => ({
			value: c.id,
			label: c.name,
			imageUrl: c.icon_url ? mediaUrl(c.icon_url) : null,
			badge: formatBusinessTypeBadge(c.vertical_slug)
		}))
	);

	const productDropdownOptions = $derived<FilterOption[]>(
		filteredProducts.map((p) => ({
			value: p.id,
			label: p.name,
			imageUrl: p.image_url ? mediaUrl(p.image_url) : null,
			sublabel: p.merchant_name || undefined,
			badge: formatPaisa(p.price, p.currency)
		}))
	);

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		const trimmedName = name.trim();
		if (!trimmedName) {
			nextErrors.name = 'Rule name is required.';
		}
		if (ruleType === 'country' && !countryId) {
			nextErrors.country_id = 'Please select a target country.';
		}
		if (ruleType === 'city' && !cityName.trim()) {
			nextErrors.city_name = 'Please select or enter a target city.';
		}
		if (ruleType === 'zone' && !zoneId) {
			nextErrors.zone_id = 'Please select a target zone.';
		}
		if (ruleType === 'merchant' && !merchantId) {
			nextErrors.merchant_id = 'Please select a target store / merchant.';
		}
		if (ruleType === 'category' && !categoryId && !productCategoryId) {
			nextErrors.category_id = 'Please select a store menu category or global category.';
		}
		if (ruleType === 'product' && !productId) {
			nextErrors.product_id = 'Please select a target product.';
		}

		const pct = Number(commissionPct);
		if (calcType === 'percentage' && (!Number.isFinite(pct) || pct < 0 || pct > 100)) {
			nextErrors.commission_pct = 'Commission rate must be between 0 and 100.';
		}
		const flatMajor = Number(flatAmountMajor);
		if (calcType === 'flat_amount' && (!Number.isFinite(flatMajor) || flatMajor < 0)) {
			nextErrors.flat_amount = 'Flat commission amount cannot be negative.';
		}

		let builtTiers: CommissionTier[] = [];
		if (calcType === 'tiered') {
			const tierErr = validateTierDrafts(tiers, tierBasis);
			if (tierErr) {
				nextErrors.tiers = tierErr;
			} else {
				const scale = tierBasis === 'quantity' ? 1 : 100;
				builtTiers = tiers
					.map((td) => {
						const minM = parseFloat(td.min_major);
						const maxM = td.max_major.trim() === '' ? null : parseFloat(td.max_major);
						const rv = parseFloat(td.rate_value);
						return {
							min_amount: Math.round(minM * scale),
							max_amount: maxM === null ? null : Math.round(maxM * scale),
							rate_type: td.rate_type,
							rate_value: td.rate_type === 'flat_amount' ? Math.round(rv * 100) : rv
						};
					})
					.sort((a, b) => a.min_amount - b.min_amount);
			}
		}

		const fee = Number(serviceFeeAmount);
		const minOrder = Number(minOrderAmount);
		if (!Number.isFinite(fee) || fee < 0) {
			nextErrors.service_fee = 'Service fee cannot be negative.';
		}
		if (!Number.isFinite(minOrder) || minOrder < 0) {
			nextErrors.min_order = 'Minimum order threshold cannot be negative.';
		}
		if (startsAt && endsAt && startsAt > endsAt) {
			nextErrors.ends_at = 'End date/time must be after start date/time.';
		}

		const fieldOrder = [
			'name',
			'country_id',
			'city_name',
			'zone_id',
			'merchant_id',
			'category_id',
			'product_id',
			'commission_pct',
			'flat_amount',
			'tiers',
			'service_fee',
			'min_order',
			'ends_at'
		];

		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, fieldOrder);
			return;
		}

		fieldErrors = {};

		const payload: Record<string, unknown> = {
			name: trimmedName,
			rule_type: ruleType,
			calc_type: calcType,
			tier_basis: tierBasis,
			apply_per: applyPer,
			commission_pct: calcType === 'percentage' ? pct : 0,
			flat_amount: calcType === 'flat_amount' ? Math.round(flatMajor * 100) : 0,
			tiers: calcType === 'tiered' ? builtTiers : [],
			service_fee: Math.round(fee * 100),
			min_order: Math.round(minOrder * 100),
			priority: Math.round(Number(priority) || 0),
			is_active: isActive
		};

		if (ruleType === 'country') payload.country_id = countryId;
		if (ruleType === 'city') {
			payload.city_name = cityName.trim();
			if (countryId) payload.country_id = countryId;
		}
		if (ruleType === 'zone') payload.zone_id = zoneId;
		if (ruleType === 'merchant') payload.merchant_id = merchantId;
		if (ruleType === 'category') {
			if (categoryId) payload.category_id = categoryId;
			if (productCategoryId) payload.product_category_id = productCategoryId;
			if (merchantId) payload.merchant_id = merchantId;
		}
		if (ruleType === 'product') {
			payload.product_id = productId;
			if (merchantId) payload.merchant_id = merchantId;
		}

		if (startsAt) payload.starts_at = new Date(startsAt).toISOString();
		if (endsAt) payload.ends_at = new Date(endsAt).toISOString();
		if (mode === 'edit' && hadScheduleOnEdit && !startsAt && !endsAt) {
			payload.clear_schedule = true;
		}

		try {
			await onSave(payload);
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save commission rule.');
			const mapped = mapApiErrorToField(clean, {
				name: /name/i,
				zone_id: /zone/i,
				merchant_id: /merchant|store/i,
				category_id: /category/i,
				product_id: /product/i,
				commission_pct: /percentage|rate/i,
				flat_amount: /flat/i,
				tiers: /tier|overlap/i,
				ends_at: /start|end|date|schedule/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, fieldOrder);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'create'
		? 'Create Hybrid Commission Rule'
		: `Edit Commission Rule: ${initialRule?.name || ''}`}
	subtitle="Priority order: Individual Product > Category > Store > Zone > Global"
	backHref="/admin/commission-rules"
	backLabel="Back to Commission Rules"
	submitLabel={mode === 'create' ? 'Create Rule' : 'Save Changes'}
	{saving}
	formId="admin-commission-rule-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- 1. Scope & Target -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<Target class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Rule Scope &amp; Target</h2>
					<p class="text-[11px] text-slate-500">Product rules override Category rules, which override Store, Zone &amp; Global rules</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5 sm:col-span-2" data-field="name">
					<label for="comm-name" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Rule Name <span class="text-rose-500">*</span>
					</label>
					<input
						id="comm-name"
						type="text"
						required
						bind:value={name}
						oninput={() => clearFieldError('name')}
						placeholder="e.g. High-Ticket Electronics 2% Cap or Superstore Hot Food 10%"
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.name))}"
					/>
					{#if fieldErrors.name}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
					{/if}
				</div>

				<div class="space-y-2 sm:col-span-2">
					<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Rule Scope</span>
					<div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-2" role="radiogroup" aria-label="Rule Scope">
						{#each SCOPE_CARDS as sc (sc.id)}
							{@const Icon = sc.icon}
							{@const selected = ruleType === sc.id}
							<button
								type="button"
								role="radio"
								aria-checked={selected}
								onclick={() => {
									ruleType = sc.id;
									clearFieldError('country_id');
									clearFieldError('city_name');
									clearFieldError('zone_id');
									clearFieldError('merchant_id');
									clearFieldError('category_id');
									clearFieldError('product_id');
								}}
								class="flex flex-col items-start gap-1 rounded-xl border p-2.5 text-left transition-all cursor-pointer {selected
									? 'border-[#5B4DFF] bg-[#5B4DFF]/8 ring-2 ring-[#5B4DFF]/25 dark:bg-[#5B4DFF]/15'
									: 'border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950/60 hover:border-slate-300'}"
							>
								<div class="flex w-full items-center justify-between gap-1">
									<Icon class="w-4 h-4 {selected ? 'text-[#5B4DFF]' : 'text-slate-400'}" />
									<span class="rounded px-1.5 py-0.5 font-mono text-[9px] font-bold {selected ? 'bg-[#5B4DFF] text-white' : 'bg-slate-200/70 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}">
										{sc.rank}
									</span>
								</div>
								<span class="text-xs font-extrabold {selected ? 'text-[#5B4DFF]' : 'text-slate-800 dark:text-slate-200'}">{sc.label}</span>
								<span class="text-[10px] text-slate-500 leading-tight">{sc.desc}</span>
							</button>
						{/each}
					</div>
				</div>

				{#if ruleType === 'country'}
					<div class="space-y-1.5 sm:col-span-2" data-field="country_id">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target Country <span class="text-rose-500">*</span></span>
						<FilterDropdown
							value={countryId || 'ALL'}
							options={countryDropdownOptions}
							allLabel="Select Country..."
							placeholder="Search country..."
							icon={Flag}
							widthClass="w-full"
							menuWidthClass="w-80"
							onchange={(v) => {
								countryId = v === 'ALL' ? '' : v;
								clearFieldError('country_id');
							}}
						/>
						{#if fieldErrors.country_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.country_id}</p>
						{/if}
					</div>
				{/if}

				{#if ruleType === 'city'}
					<div class="space-y-1.5 sm:col-span-2" data-field="city_name">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target City <span class="text-rose-500">*</span></span>
						{#if cityDropdownOptions.length > 0}
							<FilterDropdown
								value={cityName || 'ALL'}
								options={cityDropdownOptions}
								allLabel="Select City..."
								placeholder="Search city..."
								icon={Building2}
								widthClass="w-full"
								menuWidthClass="w-80"
								onchange={(v) => {
									cityName = v === 'ALL' ? '' : v;
									clearFieldError('city_name');
								}}
							/>
						{/if}
						<input
							type="text"
							bind:value={cityName}
							oninput={() => clearFieldError('city_name')}
							placeholder="Or type exact city name (e.g. London, Dhaka, Chattogram)"
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.city_name))}"
						/>
						{#if fieldErrors.city_name}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.city_name}</p>
						{/if}
					</div>
				{/if}

				{#if ruleType === 'zone'}
					<div class="space-y-1.5 sm:col-span-2" data-field="zone_id">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target Zone <span class="text-rose-500">*</span></span>
						<FilterDropdown
							value={zoneId || 'ALL'}
							options={zoneDropdownOptions}
							allLabel="Select Zone..."
							placeholder="Search delivery zone..."
							icon={MapPin}
							widthClass="w-full"
							menuWidthClass="w-80"
							onchange={(v) => {
								zoneId = v === 'ALL' ? '' : v;
								clearFieldError('zone_id');
							}}
						/>
						{#if fieldErrors.zone_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.zone_id}</p>
						{/if}
					</div>
				{/if}

				{#if ruleType === 'merchant' || ruleType === 'category' || ruleType === 'product'}
					<div class="space-y-1.5 sm:col-span-2" data-field="merchant_id">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
							{ruleType === 'merchant' ? 'Target Store / Merchant *' : 'Restrict to Specific Store (Optional — Hybrid Override)'}
						</span>
						<FilterDropdown
							value={merchantId || 'ALL'}
							options={merchantDropdownOptions}
							allLabel={ruleType === 'merchant' ? 'Select Store / Merchant...' : 'All Stores (Global Scope)'}
							placeholder="Search store or merchant..."
							icon={Store}
							widthClass="w-full"
							menuWidthClass="w-88"
							onchange={(v) => {
								merchantId = v === 'ALL' ? '' : v;
								clearFieldError('merchant_id');
							}}
						/>
						{#if fieldErrors.merchant_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.merchant_id}</p>
						{/if}
					</div>
				{/if}

				{#if ruleType === 'category'}
					<div class="space-y-1.5" data-field="category_id">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Store Menu Category</span>
						<FilterDropdown
							value={productCategoryId || 'ALL'}
							options={prodCatDropdownOptions}
							allLabel="None (Any Store Category)"
							placeholder="Search store menu category..."
							icon={Tag}
							widthClass="w-full"
							menuWidthClass="w-80"
							onchange={(v) => {
								productCategoryId = v === 'ALL' ? '' : v;
								clearFieldError('category_id');
							}}
						/>
						{#if fieldErrors.category_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.category_id}</p>
						{/if}
					</div>
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Global Platform Category</span>
						<FilterDropdown
							value={categoryId || 'ALL'}
							options={globalCatDropdownOptions}
							allLabel="None (Any Platform Category)"
							placeholder="Search platform category..."
							icon={Tag}
							widthClass="w-full"
							menuWidthClass="w-80"
							onchange={(v) => {
								categoryId = v === 'ALL' ? '' : v;
								clearFieldError('category_id');
							}}
						/>
					</div>
				{/if}

				{#if ruleType === 'product'}
					<div class="space-y-1.5 sm:col-span-2" data-field="product_id">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Target Product <span class="text-rose-500">*</span></span>
						<FilterDropdown
							value={productId || 'ALL'}
							options={productDropdownOptions}
							allLabel="Select Product..."
							placeholder="Search product by name or store..."
							icon={Package}
							widthClass="w-full"
							menuWidthClass="w-96"
							onchange={(v) => {
								productId = v === 'ALL' ? '' : v;
								clearFieldError('product_id');
							}}
						/>
						{#if fieldErrors.product_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.product_id}</p>
						{/if}
					</div>
				{/if}
			</div>
		</section>

		<!-- 2. Calculation Model -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5">
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
					<BadgeDollarSign class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Commission Calculation Model ({activeCurrency})</h2>
					<p class="text-[11px] text-slate-500">Choose Fixed Percentage, Fixed Flat Amount, or Tiered Range Slabs</p>
				</div>
			</div>

			<CommissionModeEditor
				bind:calcType
				bind:tierBasis
				bind:applyPer
				bind:commissionPct
				bind:flatAmountMajor
				bind:tiers
				currencyCode={activeCurrency}
				currencySymbol={activeCurrencySymbol}
				errors={{
					commission_pct: fieldErrors.commission_pct,
					flat_amount: fieldErrors.flat_amount,
					tiers: fieldErrors.tiers
				}}
				onClearError={clearFieldError}
			/>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
				<div data-field="service_fee">
					<label for="comm-fee" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Additional Service Fee ({activeCurrency})</label>
					<input
						id="comm-fee"
						type="number"
						step="0.01"
						min={0}
						bind:value={serviceFeeAmount}
						oninput={() => clearFieldError('service_fee')}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono {fieldErrorClass(Boolean(fieldErrors.service_fee))}"
					/>
					{#if fieldErrors.service_fee}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.service_fee}</p>
					{/if}
				</div>
				<div data-field="min_order">
					<label for="comm-min-order" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">Min Order Threshold ({activeCurrency})</label>
					<input
						id="comm-min-order"
						type="number"
						step="0.01"
						min={0}
						bind:value={minOrderAmount}
						oninput={() => clearFieldError('min_order')}
						class="w-full h-10 px-3.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono {fieldErrorClass(Boolean(fieldErrors.min_order))}"
					/>
					{#if fieldErrors.min_order}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.min_order}</p>
					{/if}
				</div>
			</div>
		</section>
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 pb-2 border-b border-slate-100">
				<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
				<h3 class="text-xs font-black uppercase tracking-wider text-slate-700">Priority &amp; Schedule</h3>
			</div>
			<div>
				<label for="comm-priority" class="block text-xs font-bold text-slate-700 mb-1">Priority (Higher wins within same scope)</label>
				<input id="comm-priority" type="number" bind:value={priority} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-sm font-mono" />
			</div>
			<div>
				<label for="comm-starts" class="block text-xs font-bold text-slate-700 mb-1"><Calendar class="w-3.5 h-3.5 inline mr-1" />Starts At (Optional)</label>
				<input id="comm-starts" type="datetime-local" bind:value={startsAt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs" />
			</div>
			<div data-field="ends_at">
				<label for="comm-ends" class="block text-xs font-bold text-slate-700 mb-1">Ends At (Optional)</label>
				<input
					id="comm-ends"
					type="datetime-local"
					bind:value={endsAt}
					oninput={() => clearFieldError('ends_at')}
					class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs {fieldErrorClass(Boolean(fieldErrors.ends_at))}"
				/>
				{#if fieldErrors.ends_at}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.ends_at}</p>
				{/if}
			</div>
			<label class="flex items-center justify-between pt-2 border-t border-slate-100 cursor-pointer">
				<span class="text-xs font-bold text-slate-700">Rule Active</span>
				<Switch bind:checked={isActive} />
			</label>
		</section>
	{/snippet}
</EntityFormLayout>
