<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import { ISO_COUNTRIES, findIsoCountry, VALID_ISO_CURRENCIES } from '$lib/config/iso-countries';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Globe2,
		MapPin,
		Plus,
		Receipt,
		Settings2,
		Sparkles,
		Trash2,
		CreditCard,
		Check
	} from 'lucide-svelte';
	import type { AdminCountryRow, CustomFieldEntry } from '../_lib/types';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	let {
		mode,
		initialCountry = null,
		saving = false,
		onSave
	}: {
		mode: 'create' | 'edit';
		initialCountry?: AdminCountryRow | null;
		saving?: boolean;
		onSave: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	const reservedTax = new Set(['vat_pct', 'tax_inclusive', 'label', 'tax_label']);
	const reservedConfig = new Set(['payment_gateways', 'phone_example', 'phone_regex']);

	const PAYMENT_GATEWAY_OPTIONS = [
		{ id: 'cod', label: 'Cash on Delivery (COD)' },
		{ id: 'stripe', label: 'Stripe (Cards / Apple Pay)' },
		{ id: 'bkash', label: 'bKash' },
		{ id: 'nagad', label: 'Nagad' },
		{ id: 'sslcommerz', label: 'SSLCommerz' },
		{ id: 'paypal', label: 'PayPal' },
		{ id: 'kazi_wallet', label: 'Kazi Wallet' }
	] as const;

	let fCode = $state(initialCountry?.code ?? '');
	let fName = $state(initialCountry?.name ?? '');
	let fCurrencyCode = $state(initialCountry?.currency_code ?? '');
	let fCurrencySymbol = $state(initialCountry?.currency_symbol ?? '');
	let fCurrencyDecimals = $state<0 | 2>(initialCountry?.currency_decimals === 0 ? 0 : 2);
	let fPhoneCode = $state(initialCountry?.phone_code ?? '');
	let fDistanceUnit = $state<'km' | 'miles'>(initialCountry?.distance_unit || 'km');
	let fVatPct = $state<number | null>(initialCountry?.tax_rules?.vat_pct ?? null);
	let fTaxInclusive = $state(initialCountry?.tax_rules?.tax_inclusive ?? true);
	let fTaxLabel = $state(
		(initialCountry?.tax_rules?.label || initialCountry?.tax_rules?.tax_label || 'VAT') as string
	);
	let fDefaultLat = $state<number | null>(initialCountry?.default_lat ?? null);
	let fDefaultLng = $state<number | null>(initialCountry?.default_lng ?? null);
	let fDefaultLocale = $state(initialCountry?.default_locale || 'en');
	let fTimezone = $state(initialCountry?.timezone || 'UTC');
	let fIsActive = $state(initialCountry ? initialCountry.is_active : true);
	let fOperatingStatus = $state<'live' | 'soft_launch' | 'paused'>(
		initialCountry?.operating_status || 'live'
	);
	let fPaymentGateways = $state<string[]>(
		Array.isArray(initialCountry?.config?.payment_gateways)
			? (initialCountry.config.payment_gateways as string[])
			: ['cod', 'kazi_wallet']
	);
	let fPhoneExample = $state(
		typeof initialCountry?.config?.phone_example === 'string'
			? initialCountry.config.phone_example
			: ''
	);
	let fPhoneRegex = $state(
		typeof initialCountry?.config?.phone_regex === 'string'
			? initialCountry.config.phone_regex
			: ''
	);
	let quickFillCode = $state('');
	let quickFillSearch = $state('');
	let confirmedMismatchKey = $state('');
	let fieldErrors = $state<FieldErrors>({});

	function clearFieldError(field: string) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	function toggleGateway(id: string) {
		if (fPaymentGateways.includes(id)) {
			fPaymentGateways = fPaymentGateways.filter((g) => g !== id);
		} else {
			fPaymentGateways = [...fPaymentGateways, id];
		}
	}

	let customTaxFields = $state<CustomFieldEntry[]>(
		Object.entries(initialCountry?.tax_rules || {})
			.filter(([k]) => !reservedTax.has(k))
			.map(([k, v]) => ({ key: k, value: String(v ?? '') }))
	);

	let customConfigFields = $state<CustomFieldEntry[]>(
		Object.entries(initialCountry?.config || {})
			.filter(([k]) => !reservedConfig.has(k))
			.map(([k, v]) => ({
				key: k,
				value: typeof v === 'object' ? JSON.stringify(v) : String(v ?? '')
			}))
	);

	const filteredIsoPresets = $derived.by(() => {
		const q = quickFillSearch.trim().toLowerCase();
		if (!q) return ISO_COUNTRIES;
		return ISO_COUNTRIES.filter(
			(iso) =>
				iso.name.toLowerCase().includes(q) ||
				iso.code.toLowerCase().includes(q) ||
				iso.currency_code.toLowerCase().includes(q) ||
				iso.phone_code.includes(q)
		);
	});

	let currencyCodeTrimmed = $derived(fCurrencyCode.trim().toUpperCase());
	let currencyFormatValid = $derived(
		currencyCodeTrimmed === '' || /^[A-Z]{3}$/.test(currencyCodeTrimmed)
	);
	let currencyIsKnownIso = $derived(
		currencyCodeTrimmed === '' || VALID_ISO_CURRENCIES.has(currencyCodeTrimmed)
	);
	let standardCountryForCode = $derived(findIsoCountry(fCode));
	let currencyMismatchesStandard = $derived(
		currencyFormatValid &&
			currencyIsKnownIso &&
			currencyCodeTrimmed !== '' &&
			standardCountryForCode != null &&
			currencyCodeTrimmed !== standardCountryForCode.currency_code
	);
	let mismatchKey = $derived(`${fCode.trim().toUpperCase()}|${currencyCodeTrimmed}`);
	let mismatchConfirmed = $derived(confirmedMismatchKey === mismatchKey);
	let phoneCodeValid = $derived(
		fPhoneCode.trim() === '' || /^\+\d{1,4}$/.test(fPhoneCode.trim())
	);
	let vatPctValid = $derived(fVatPct == null || (fVatPct >= 0 && fVatPct <= 100));

	let isFormBlocked = $derived(
		!currencyMismatchesStandard &&
			(!currencyFormatValid || !currencyIsKnownIso || !phoneCodeValid || !vatPctValid)
	);

	function applyQuickFill(code: string) {
		const iso = findIsoCountry(code);
		if (!iso) return;
		fCode = iso.code;
		fName = iso.name;
		fCurrencyCode = iso.currency_code;
		fCurrencySymbol = iso.currency_symbol;
		fPhoneCode = iso.phone_code;
		fDistanceUnit = iso.distance_unit;
		fDefaultLat = iso.default_lat;
		fDefaultLng = iso.default_lng;
		fDefaultLocale = iso.default_locale;
		fTimezone = iso.timezone;
		fTaxLabel = iso.tax_label;
		fVatPct = iso.default_vat_pct;
		confirmedMismatchKey = '';
		fieldErrors = {};
	}

	function onCodeInput() {
		clearFieldError('code');
		if (mode === 'edit') return;
		const code = fCode.trim().toUpperCase();
		if (/^[A-Z]{2}$/.test(code) && findIsoCountry(code)) {
			quickFillCode = code;
			applyQuickFill(code);
		}
	}

	function parseTypedValue(raw: string): unknown {
		const trimmed = raw.trim();
		if (trimmed === 'true') return true;
		if (trimmed === 'false') return false;
		if (trimmed !== '' && !Number.isNaN(Number(trimmed))) return Number(trimmed);
		return trimmed;
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		const trimmedCode = fCode.trim().toUpperCase();
		if (!trimmedCode || !/^[A-Z]{2}$/.test(trimmedCode)) {
			nextErrors.code = 'Enter a valid 2-letter ISO-3166 country code (e.g. BD, GB).';
		}
		if (!fName.trim()) {
			nextErrors.name = 'Country name is required.';
		}
		if (!currencyFormatValid || !currencyIsKnownIso) {
			nextErrors.currency_code = `"${currencyCodeTrimmed}" is not a recognized ISO-4217 currency code.`;
		}
		if (!phoneCodeValid) {
			nextErrors.phone_code = 'Phone dial code must look like +880 (1-4 digits after +).';
		}
		if (!vatPctValid) {
			nextErrors.vat_pct = 'Tax rate must be between 0 and 100.';
		}

		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, ['code', 'name', 'currency_code', 'phone_code', 'vat_pct']);
			return;
		}

		if (currencyMismatchesStandard && !mismatchConfirmed) {
			toast.warning(
				`${currencyCodeTrimmed} is unusual for ${trimmedCode} — click Confirm & Save again to proceed.`
			);
			confirmedMismatchKey = mismatchKey;
			return;
		}

		fieldErrors = {};

		const taxRules: Record<string, unknown> = {
			vat_pct: fVatPct ?? undefined,
			tax_inclusive: fTaxInclusive,
			label: fTaxLabel.trim() || undefined
		};
		for (const f of customTaxFields) {
			const k = f.key.trim();
			if (k) taxRules[k] = parseTypedValue(f.value);
		}

		const configObj: Record<string, unknown> = {
			payment_gateways: fPaymentGateways
		};
		if (fPhoneExample.trim()) configObj.phone_example = fPhoneExample.trim();
		if (fPhoneRegex.trim()) configObj.phone_regex = fPhoneRegex.trim();
		for (const f of customConfigFields) {
			const k = f.key.trim();
			if (k && !reservedConfig.has(k)) configObj[k] = parseTypedValue(f.value);
		}

		const payload: Record<string, unknown> = {
			code: trimmedCode,
			name: fName.trim(),
			currency_code: fCurrencyCode.trim().toUpperCase(),
			currency_symbol: fCurrencySymbol.trim(),
			currency_decimals: fCurrencyDecimals,
			phone_code: fPhoneCode.trim(),
			distance_unit: fDistanceUnit,
			tax_rules: taxRules,
			default_lat: fDefaultLat,
			default_lng: fDefaultLng,
			default_locale: fDefaultLocale.trim() || 'en',
			timezone: fTimezone.trim() || 'UTC',
			is_active: fIsActive,
			operating_status: fOperatingStatus,
			config: configObj
		};

		try {
			await onSave(payload);
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save country.');
			const mapped = mapApiErrorToField(clean, {
				code: /code|already exists|duplicate/i,
				name: /name/i,
				currency_code: /currency/i,
				phone_code: /phone|dial/i,
				vat_pct: /vat|tax/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, ['code', 'name', 'currency_code', 'phone_code', 'vat_pct']);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'create'
		? 'Add Country'
		: `Edit Country: ${initialCountry?.name || fName || ''}`}
	subtitle={mode === 'create'
		? 'Configure a new marketplace country using ISO presets, currency, tax rules, and map defaults'
		: 'Update currency, dial code, VAT/tax rules, localization, and custom country configuration'}
	backHref="/admin/countries"
	backLabel="Back to Countries"
	submitLabel={currencyMismatchesStandard && !mismatchConfirmed
		? 'Confirm & Save'
		: mode === 'create'
			? 'Create Country'
			: 'Save Changes'}
	{saving}
	formId="admin-country-form"
	onsubmit={handleSubmit}
>
	{#snippet headerActions()}
		{#if fCode.trim().length === 2}
			<div
				class="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-slate-50 px-3 py-1.5 text-xs font-bold text-slate-700"
			>
				<CountryFlag code={fCode} size="sm" />
				<span class="font-mono uppercase">{fCode.trim().toUpperCase()}</span>
			</div>
		{/if}
	{/snippet}

	{#snippet main()}
		<!-- Quick Fill from ISO Preset -->
		<section
			class="rounded-2xl border border-[#5B4DFF]/25 dark:border-[#5B4DFF]/30 bg-gradient-to-br from-[#5B4DFF]/[0.04] to-white dark:from-[#5B4DFF]/10 dark:to-slate-900 p-5 shadow-2xs space-y-3"
		>
			<div class="flex items-center gap-2">
				<div
					class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
				>
					<Sparkles class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">
						Quick Fill from ISO Preset
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						Auto-fills currency, dial code, tax rules, timezone, and map center — all fields remain editable below.
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
				<Input
					bind:value={quickFillSearch}
					placeholder="Filter presets (e.g. UAE, GBP, +44)..."
					class="h-9 text-xs bg-white dark:bg-slate-950"
				/>
				<select
					bind:value={quickFillCode}
					onchange={() => quickFillCode && applyQuickFill(quickFillCode)}
					class="h-9 w-full px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-200 text-xs font-bold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				>
					<option value="">Select ISO preset ({filteredIsoPresets.length})</option>
					{#each filteredIsoPresets as iso (iso.code)}
						<option value={iso.code}>
							{iso.name} ({iso.code}) · {iso.currency_code} · {iso.phone_code}
						</option>
					{/each}
				</select>
			</div>
		</section>

		<!-- Country Identity & Currency -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
		>
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div
					class="w-8 h-8 rounded-xl bg-sky-500/10 text-sky-600 dark:text-sky-400 flex items-center justify-center"
				>
					<Globe2 class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">
						Country Identity & Currency
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						ISO-3166 alpha-2 code, ISO-4217 currency validation, dial prefix, and distance unit
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5" data-field="code">
					<Label for="country-code" class="text-xs font-bold">
						Country Code (ISO-2) <span class="text-rose-500">*</span>
					</Label>
					<div class="flex items-center gap-2">
						<Input
							id="country-code"
							bind:value={fCode}
							maxlength={2}
							placeholder="BD"
							class="uppercase font-mono {fieldErrorClass(Boolean(fieldErrors.code))}"
							oninput={onCodeInput}
						/>
						{#if fCode.trim().length === 2}
							<div class="shrink-0">
								<CountryFlag code={fCode} size="md" />
							</div>
						{/if}
					</div>
					{#if fieldErrors.code}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.code}</p>
					{/if}
				</div>

				<div class="space-y-1.5" data-field="name">
					<Label for="country-name" class="text-xs font-bold">
						Country Name <span class="text-rose-500">*</span>
					</Label>
					<Input
						id="country-name"
						bind:value={fName}
						oninput={() => clearFieldError('name')}
						placeholder="Bangladesh"
						class={fieldErrorClass(Boolean(fieldErrors.name))}
					/>
					{#if fieldErrors.name}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
					{/if}
				</div>

				<div class="space-y-1.5" data-field="currency_code">
					<Label for="country-currency-code" class="text-xs font-bold">
						Currency Code (ISO-4217)
					</Label>
					<Input
						id="country-currency-code"
						bind:value={fCurrencyCode}
						oninput={() => clearFieldError('currency_code')}
						maxlength={3}
						placeholder="BDT"
						class="uppercase font-mono {fieldErrorClass(Boolean(fieldErrors.currency_code) || (currencyCodeTrimmed !== '' && (!currencyFormatValid || !currencyIsKnownIso)))}"
					/>
					{#if fieldErrors.currency_code}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.currency_code}</p>
					{:else if currencyCodeTrimmed !== '' && (!currencyFormatValid || !currencyIsKnownIso)}
						<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
							{currencyCodeTrimmed} is not a recognized ISO-4217 currency code.
							{#if standardCountryForCode}
								Did you mean {standardCountryForCode.currency_code}?
							{/if}
						</p>
					{:else if currencyMismatchesStandard}
						<p class="text-[11px] font-semibold text-amber-600 dark:text-amber-400">
							{currencyCodeTrimmed} is unusual for {fCode.trim().toUpperCase()} — standard is {standardCountryForCode?.currency_code}.
							{mismatchConfirmed
								? 'Confirmed — click Save to proceed.'
								: 'Click Confirm & Save to proceed.'}
						</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<Label for="country-currency-symbol" class="text-xs font-bold">
						Currency Symbol
					</Label>
					<Input id="country-currency-symbol" bind:value={fCurrencySymbol} placeholder="$" />
				</div>

				<div class="space-y-1.5" data-field="phone_code">
					<Label for="country-phone-code" class="text-xs font-bold">
						Phone Dial Code
					</Label>
					<Input
						id="country-phone-code"
						bind:value={fPhoneCode}
						oninput={() => clearFieldError('phone_code')}
						placeholder="+880"
						class="font-mono {fieldErrorClass(Boolean(fieldErrors.phone_code) || !phoneCodeValid)}"
					/>
					{#if fieldErrors.phone_code}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.phone_code}</p>
					{:else if !phoneCodeValid}
						<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
							Must look like +880 (1-4 digits after +).
						</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<Label for="country-distance-unit" class="text-xs font-bold">
						Distance Unit
					</Label>
					<select
						id="country-distance-unit"
						bind:value={fDistanceUnit}
						class="h-10 w-full px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-200 text-xs font-bold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					>
						<option value="km">Kilometers (km)</option>
						<option value="miles">Miles</option>
					</select>
				</div>
			</div>
		</section>

		<!-- Tax Rules & Custom Tax JSONB -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-5"
		>
			<div class="flex items-center gap-2.5 pb-3 border-b border-slate-100 dark:border-slate-800">
				<div
					class="w-8 h-8 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center"
				>
					<Receipt class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Tax Rules</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						Default VAT/GST rate, tax-inclusive pricing, and custom tax_rules JSONB fields
					</p>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5" data-field="vat_pct">
					<Label for="country-vat-pct" class="text-xs font-bold">Tax / VAT Rate (%)</Label>
					<Input
						id="country-vat-pct"
						type="number"
						step="0.1"
						bind:value={fVatPct}
						oninput={() => clearFieldError('vat_pct')}
						placeholder="5"
						class={fieldErrorClass(Boolean(fieldErrors.vat_pct) || !vatPctValid)}
					/>
					{#if fieldErrors.vat_pct}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.vat_pct}</p>
					{:else if !vatPctValid}
						<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
							Tax rate must be between 0 and 100.
						</p>
					{/if}
				</div>

				<div class="space-y-1.5">
					<Label for="country-tax-label" class="text-xs font-bold">Tax Label</Label>
					<Input id="country-tax-label" bind:value={fTaxLabel} placeholder="VAT" />
				</div>

				<div
					class="sm:col-span-2 flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950/60 px-3.5 py-2.5"
				>
					<div class="space-y-0.5">
						<Label for="country-tax-inclusive" class="text-xs font-bold">
							Prices Include Tax
						</Label>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							Enable when storefront prices already include VAT or sales tax
						</p>
					</div>
					<Switch id="country-tax-inclusive" bind:checked={fTaxInclusive} />
				</div>
			</div>

			<!-- Custom Tax Rules JSONB Editor -->
			<div class="space-y-2.5 rounded-xl border border-slate-200 dark:border-slate-800 p-3.5">
				<div class="flex items-center justify-between">
					<Label class="text-xs font-bold">Custom Tax Rules (JSONB, optional)</Label>
					<button
						type="button"
						onclick={() => (customTaxFields = [...customTaxFields, { key: '', value: '' }])}
						class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
					>
						<Plus class="h-3 w-3" /> Add Tax Field
					</button>
				</div>
				{#if customTaxFields.length === 0}
					<p class="text-[11px] text-slate-400 dark:text-slate-500">
						No custom tax fields. Add key-value pairs (numbers and booleans are typed automatically).
					</p>
				{:else}
					<div class="space-y-2">
						{#each customTaxFields as field, idx (idx)}
							<div class="flex items-center gap-2">
								<Input
									bind:value={field.key}
									placeholder="e.g. service_tax_pct"
									class="h-8 text-xs font-mono"
								/>
								<Input bind:value={field.value} placeholder="e.g. 5" class="h-8 text-xs" />
								<button
									type="button"
									onclick={() => (customTaxFields = customTaxFields.filter((_, i) => i !== idx))}
									class="p-1.5 text-slate-400 hover:text-rose-600 cursor-pointer"
									aria-label="Remove tax field"
								>
									<Trash2 class="h-3.5 w-3.5" />
								</button>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		</section>

		<!-- Payment Gateways, Precision & Phone Guardrails -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
		>
			<div class="flex items-center gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
				<CreditCard class="w-4 h-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					Payment Gateways, Currency Precision &amp; Phone Format
				</h2>
			</div>

			<div class="space-y-2">
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
					Enabled Payment Gateways
				</span>
				<div class="flex flex-wrap gap-2">
					{#each PAYMENT_GATEWAY_OPTIONS as gw (gw.id)}
						{@const active = fPaymentGateways.includes(gw.id)}
						<button
							type="button"
							onclick={() => toggleGateway(gw.id)}
							aria-pressed={active}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold border transition-all cursor-pointer {active
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
								: 'bg-slate-50 dark:bg-slate-950 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
						>
							{#if active}<Check class="w-3.5 h-3.5" />{/if}
							<span>{gw.label}</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-1">
				<div class="space-y-1.5">
					<Label for="country-decimals" class="text-xs font-bold">Currency Decimals</Label>
					<select
						id="country-decimals"
						bind:value={fCurrencyDecimals}
						class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
					>
						<option value={2}>2 decimals (e.g. £12.50)</option>
						<option value={0}>0 decimals (e.g. ৳450)</option>
					</select>
				</div>

				<div class="space-y-1.5">
					<Label for="country-phone-example" class="text-xs font-bold">Phone Example Hint</Label>
					<Input
						id="country-phone-example"
						bind:value={fPhoneExample}
						placeholder="e.g. +44 7700 900123"
						class="font-mono text-xs"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="country-phone-regex" class="text-xs font-bold">Phone Regex (Optional)</Label>
					<Input
						id="country-phone-regex"
						bind:value={fPhoneRegex}
						placeholder="e.g. ^\+44[0-9]{10}$"
						class="font-mono text-xs"
					/>
				</div>
			</div>
		</section>

		<!-- Custom Country Config JSONB -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-3"
		>
			<div class="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-slate-800">
				<div class="flex items-center gap-2">
					<Settings2 class="w-4 h-4 text-[#5B4DFF]" />
					<h2 class="text-sm font-black text-slate-900 dark:text-white">
						Custom Country Config (JSONB, optional)
					</h2>
				</div>
				<button
					type="button"
					onclick={() => (customConfigFields = [...customConfigFields, { key: '', value: '' }])}
					class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
				>
					<Plus class="h-3 w-3" /> Add Config Field
				</button>
			</div>

			{#if customConfigFields.length === 0}
				<p class="text-[11px] text-slate-400 dark:text-slate-500">
					No custom configuration fields defined.
				</p>
			{:else}
				<div class="space-y-2">
					{#each customConfigFields as field, idx (idx)}
						<div class="flex items-center gap-2">
							<Input
								bind:value={field.key}
								placeholder="e.g. delivery_fee_minor"
								class="h-8 text-xs font-mono"
							/>
							<Input bind:value={field.value} placeholder="e.g. 250" class="h-8 text-xs" />
							<button
								type="button"
								onclick={() =>
									(customConfigFields = customConfigFields.filter((_, i) => i !== idx))}
								class="p-1.5 text-slate-400 hover:text-rose-600 cursor-pointer"
								aria-label="Remove config field"
							>
								<Trash2 class="h-3.5 w-3.5" />
							</button>
						</div>
					{/each}
				</div>
			{/if}
		</section>
	{/snippet}

	{#snippet sidebar()}
		<!-- Status & Live Preview -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
		>
			<h2
				class="text-sm font-black text-slate-900 dark:text-white pb-2 border-b border-slate-100 dark:border-slate-800"
			>
				Status & Summary
			</h2>

			<div
				class="flex items-center gap-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 p-3"
			>
				{#if fCode.trim().length === 2}
					<CountryFlag code={fCode} size="lg" />
				{:else}
					<div
						class="w-8 h-6 rounded bg-slate-200 dark:bg-slate-800 flex items-center justify-center text-slate-400"
					>
						<Globe2 class="w-4 h-4" />
					</div>
				{/if}
				<div class="min-w-0">
					<div class="text-xs font-black text-slate-900 dark:text-white truncate">
						{fName.trim() || 'Untitled Country'}
					</div>
					<div class="text-[11px] font-mono text-slate-500 dark:text-slate-400">
						{fCode.trim().toUpperCase() || '--'} · {fCurrencyCode.trim().toUpperCase() || '---'} · {fPhoneCode.trim() || '+--'}
					</div>
				</div>
			</div>

			<div
				class="flex items-center justify-between gap-2 p-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60"
			>
				<label for="country-active" class="cursor-pointer select-none space-y-0.5">
					<span class="block text-xs font-bold text-slate-800 dark:text-slate-100">Active</span>
					<span class="block text-[10px] text-slate-500 dark:text-slate-400">
						Available for customer and merchant onboarding
					</span>
				</label>
				<Switch id="country-active" bind:checked={fIsActive} />
			</div>

			<div class="space-y-1.5">
				<Label for="country-operating-status" class="text-xs font-bold">Operating Status</Label>
				<select
					id="country-operating-status"
					bind:value={fOperatingStatus}
					class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-white text-xs font-semibold focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				>
					<option value="live">Live (Full Operations)</option>
					<option value="soft_launch">Soft Launch (Limited / Beta)</option>
					<option value="paused">Paused (Maintenance)</option>
				</select>
			</div>
		</section>

		<!-- Map Center & Localization -->
		<section
			class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4"
		>
			<div class="flex items-center gap-2 pb-2 border-b border-slate-100 dark:border-slate-800">
				<MapPin class="w-4 h-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					Map Center & Localization
				</h2>
			</div>

			<div class="space-y-3">
				<div class="space-y-1.5">
					<Label for="country-lat" class="text-xs font-bold">Default Latitude</Label>
					<Input
						id="country-lat"
						type="number"
						step="0.0001"
						bind:value={fDefaultLat}
						placeholder="23.8103"
						class="font-mono"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="country-lng" class="text-xs font-bold">Default Longitude</Label>
					<Input
						id="country-lng"
						type="number"
						step="0.0001"
						bind:value={fDefaultLng}
						placeholder="90.4125"
						class="font-mono"
					/>
				</div>

				<div class="space-y-1.5">
					<Label for="country-locale" class="text-xs font-bold">Default Locale</Label>
					<Input id="country-locale" bind:value={fDefaultLocale} placeholder="en" />
				</div>

				<div class="space-y-1.5">
					<Label for="country-timezone" class="text-xs font-bold">Timezone</Label>
					<Input id="country-timezone" bind:value={fTimezone} placeholder="Asia/Dhaka" />
				</div>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
