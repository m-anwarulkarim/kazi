<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { ISO_COUNTRIES, findIsoCountry, VALID_ISO_CURRENCIES } from '$lib/config/iso-countries';
	import CountryFlag from '$lib/components/CountryFlag.svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Plus,
		Pencil,
		Globe2,
		Loader2,
		Inbox,
		MapPin,
		Check,
		X,
		Search,
		Trash2
	} from 'lucide-svelte';

	interface AdminCountryRow {
		id: string;
		code: string;
		name: string;
		currency_code: string;
		currency_symbol: string;
		phone_code: string;
		distance_unit: 'km' | 'miles';
		tax_rules?: { vat_pct?: number; tax_inclusive?: boolean; label?: string; tax_label?: string; [key: string]: unknown };
		default_lat?: number;
		default_lng?: number;
		default_locale: string;
		timezone: string;
		is_active: boolean;
		config?: Record<string, unknown>;
		created_at: string;
		updated_at: string;
	}

	interface CustomFieldEntry {
		key: string;
		value: string;
	}

	let rows = $state<AdminCountryRow[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let togglingId = $state<string | null>(null);
	let modalOpen = $state(false);
	let editing = $state<AdminCountryRow | null>(null);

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

	// Modal Form state
	let fCode = $state('');
	let fName = $state('');
	let fCurrencyCode = $state('');
	let fCurrencySymbol = $state('');
	let fPhoneCode = $state('');
	let fDistanceUnit = $state<'km' | 'miles'>('km');
	let fVatPct = $state<number | null>(null);
	let fTaxInclusive = $state(true);
	let fTaxLabel = $state('VAT');
	let fDefaultLat = $state<number | null>(null);
	let fDefaultLng = $state<number | null>(null);
	let fDefaultLocale = $state('en');
	let fTimezone = $state('UTC');
	let fIsActive = $state(true);
	let quickFillCode = $state('');
	let quickFillSearch = $state('');
	let confirmedMismatchKey = $state('');
	let customTaxFields = $state<CustomFieldEntry[]>([]);
	let customConfigFields = $state<CustomFieldEntry[]>([]);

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
	let currencyFormatValid = $derived(currencyCodeTrimmed === '' || /^[A-Z]{3}$/.test(currencyCodeTrimmed));
	let currencyIsKnownIso = $derived(currencyCodeTrimmed === '' || VALID_ISO_CURRENCIES.has(currencyCodeTrimmed));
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
	let phoneCodeValid = $derived(fPhoneCode.trim() === '' || /^\+\d{1,4}$/.test(fPhoneCode.trim()));
	let vatPctValid = $derived(fVatPct == null || (fVatPct >= 0 && fVatPct <= 100));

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
	}

	function onCodeInput() {
		if (editing) return;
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

	function resetForm() {
		fCode = '';
		fName = '';
		fCurrencyCode = '';
		fCurrencySymbol = '';
		fPhoneCode = '';
		fDistanceUnit = 'km';
		fVatPct = null;
		fTaxInclusive = true;
		fTaxLabel = 'VAT';
		fDefaultLat = null;
		fDefaultLng = null;
		fDefaultLocale = 'en';
		fTimezone = 'UTC';
		fIsActive = true;
		quickFillCode = '';
		quickFillSearch = '';
		confirmedMismatchKey = '';
		customTaxFields = [];
		customConfigFields = [];
	}

	function openCreate() {
		editing = null;
		resetForm();
		modalOpen = true;
	}

	function openEdit(row: AdminCountryRow) {
		editing = row;
		fCode = row.code;
		fName = row.name;
		fCurrencyCode = row.currency_code;
		fCurrencySymbol = row.currency_symbol;
		fPhoneCode = row.phone_code;
		fDistanceUnit = row.distance_unit || 'km';
		fVatPct = row.tax_rules?.vat_pct ?? null;
		fTaxInclusive = row.tax_rules?.tax_inclusive ?? true;
		fTaxLabel = (row.tax_rules?.label || row.tax_rules?.tax_label || 'VAT') as string;
		fDefaultLat = row.default_lat ?? null;
		fDefaultLng = row.default_lng ?? null;
		fDefaultLocale = row.default_locale || 'en';
		fTimezone = row.timezone || 'UTC';
		fIsActive = row.is_active;
		quickFillCode = '';
		quickFillSearch = '';
		confirmedMismatchKey = '';

		const reservedTax = new Set(['vat_pct', 'tax_inclusive', 'label', 'tax_label']);
		customTaxFields = Object.entries(row.tax_rules || {})
			.filter(([k]) => !reservedTax.has(k))
			.map(([k, v]) => ({ key: k, value: String(v ?? '') }));

		customConfigFields = Object.entries(row.config || {}).map(([k, v]) => ({
			key: k,
			value: typeof v === 'object' ? JSON.stringify(v) : String(v ?? '')
		}));
		modalOpen = true;
	}

	async function save() {
		if (!fCode.trim() || !fName.trim()) {
			toast.error(t('ui_code_and_name_are_required'));
			return;
		}
		if (!currencyFormatValid || !currencyIsKnownIso) {
			toast.error(`"${fCurrencyCode.trim().toUpperCase()}" is not a recognized ISO-4217 currency code.`);
			return;
		}
		if (!phoneCodeValid) {
			toast.error('Phone dial code must look like +880 (1-4 digits after +).');
			return;
		}
		if (!vatPctValid) {
			toast.error('Tax rate must be between 0 and 100.');
			return;
		}
		if (currencyMismatchesStandard && !mismatchConfirmed) {
			toast.warning(
				`${currencyCodeTrimmed} is unusual for ${fCode.trim().toUpperCase()} — click Save again to confirm.`
			);
			confirmedMismatchKey = mismatchKey;
			return;
		}
		saving = true;

		const taxRules: Record<string, unknown> = {
			vat_pct: fVatPct ?? undefined,
			tax_inclusive: fTaxInclusive,
			label: fTaxLabel.trim() || undefined
		};
		for (const f of customTaxFields) {
			const k = f.key.trim();
			if (k) taxRules[k] = parseTypedValue(f.value);
		}

		const configObj: Record<string, unknown> = {};
		for (const f of customConfigFields) {
			const k = f.key.trim();
			if (k) configObj[k] = parseTypedValue(f.value);
		}

		const payload = {
			code: fCode.trim().toUpperCase(),
			name: fName.trim(),
			currency_code: fCurrencyCode.trim().toUpperCase(),
			currency_symbol: fCurrencySymbol.trim(),
			phone_code: fPhoneCode.trim(),
			distance_unit: fDistanceUnit,
			tax_rules: taxRules,
			default_lat: fDefaultLat,
			default_lng: fDefaultLng,
			default_locale: fDefaultLocale.trim() || 'en',
			timezone: fTimezone.trim() || 'UTC',
			is_active: fIsActive,
			config: configObj
		};
		try {
			if (editing) {
				await api.put(`/admin/countries/${editing.id}`, payload);
				toast.success(t('ui_country_updated'));
			} else {
				await api.post('/admin/countries', payload);
				toast.success(t('ui_country_created'));
			}
			modalOpen = false;
			await load();
			await country.init();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save country');
		} finally {
			saving = false;
		}
	}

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
		<Button
			size="sm"
			onclick={openCreate}
			class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
		>
			<Plus class="h-3.5 w-3.5 mr-1.5" />
			{t('ui_add_country')}
		</Button>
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
										<div class="inline-flex items-center gap-2">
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
										</div>
									</td>
									<td class="px-4 py-2.5 text-right">
										<button
											type="button"
											onclick={() => openEdit(row)}
											class="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 px-2.5 py-1 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
										>
											<Pencil class="h-3 w-3" />
											{t('ui_edit_label')}
										</button>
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

<Dialog.Root bind:open={modalOpen}>
	<Dialog.Content class="max-w-xl max-h-[90vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				{#if fCode.trim().length === 2}
					<CountryFlag code={fCode} size="md" />
				{/if}
				<span>{editing ? t('ui_edit_country') : t('ui_add_country')}</span>
			</Dialog.Title>
		</Dialog.Header>

		<!-- Quick Fill from ISO Preset -->
		<div class="space-y-1.5 py-1 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/40 p-3">
			<Label class="text-xs font-bold">{t('ui_quick_fill_country')}</Label>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
				<Input
					bind:value={quickFillSearch}
					placeholder="Filter presets (e.g. UAE, GBP, +44)..."
					class="h-8 text-xs"
				/>
				<select
					bind:value={quickFillCode}
					onchange={() => quickFillCode && applyQuickFill(quickFillCode)}
					class="h-8 w-full px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold"
				>
					<option value="">— Select ISO preset ({filteredIsoPresets.length}) —</option>
					{#each filteredIsoPresets as iso (iso.code)}
						<option value={iso.code}>{iso.name} ({iso.code}) · {iso.currency_code} · {iso.phone_code}</option>
					{/each}
				</select>
			</div>
			<p class="text-[11px] text-slate-400 dark:text-slate-500">
				Auto-fills currency, dial code, tax rules, timezone, and map center — still editable below.
			</p>
		</div>

		<div class="grid grid-cols-2 gap-3 py-2">
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_country_code')}</Label>
				<Input bind:value={fCode} maxlength={2} placeholder="BD" class="uppercase" oninput={onCodeInput} />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_country_name')}</Label>
				<Input bind:value={fName} placeholder="Bangladesh" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_currency_code')}</Label>
				<Input bind:value={fCurrencyCode} maxlength={3} placeholder="BDT" class="uppercase" />
				{#if currencyCodeTrimmed !== '' && (!currencyFormatValid || !currencyIsKnownIso)}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						{currencyCodeTrimmed} is not a recognized ISO-4217 currency code.
						{#if standardCountryForCode}
							Did you mean {standardCountryForCode.currency_code}?
						{/if}
					</p>
				{:else if currencyMismatchesStandard}
					<p class="text-[11px] font-semibold text-amber-600 dark:text-amber-400">
						{currencyCodeTrimmed} is unusual for {fCode.trim().toUpperCase()} — standard is {standardCountryForCode?.currency_code}.
						{mismatchConfirmed ? 'Confirmed — click Save to proceed.' : 'Click Save again to confirm.'}
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_currency_symbol')}</Label>
				<Input bind:value={fCurrencySymbol} placeholder="৳" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_phone_code')}</Label>
				<Input bind:value={fPhoneCode} placeholder="+880" />
				{#if !phoneCodeValid}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						Must look like +880 (1-4 digits after +).
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_distance_unit')}</Label>
				<select
					bind:value={fDistanceUnit}
					class="h-9 w-full px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold"
				>
					<option value="km">Kilometers (km)</option>
					<option value="miles">Miles</option>
				</select>
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_vat_percent')}</Label>
				<Input type="number" step="0.1" bind:value={fVatPct} placeholder="5" />
				{#if !vatPctValid}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						Tax rate must be between 0 and 100.
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_tax_label')}</Label>
				<Input bind:value={fTaxLabel} placeholder="VAT" />
			</div>
			<div class="col-span-2 flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2">
				<Label class="text-xs">{t('ui_prices_include_tax')}</Label>
				<Switch bind:checked={fTaxInclusive} />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_latitude')}</Label>
				<Input type="number" step="0.0001" bind:value={fDefaultLat} placeholder="23.8103" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_longitude')}</Label>
				<Input type="number" step="0.0001" bind:value={fDefaultLng} placeholder="90.4125" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_locale')}</Label>
				<Input bind:value={fDefaultLocale} placeholder="en" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_timezone')}</Label>
				<Input bind:value={fTimezone} placeholder="Asia/Dhaka" />
			</div>

			<!-- Custom Tax Rules JSONB Editor -->
			<div class="col-span-2 space-y-2 rounded-xl border border-slate-200 dark:border-slate-800 p-3">
				<div class="flex items-center justify-between">
					<Label class="text-xs font-bold">Custom Tax Rules (optional)</Label>
					<button
						type="button"
						onclick={() => (customTaxFields = [...customTaxFields, { key: '', value: '' }])}
						class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
					>
						<Plus class="h-3 w-3" /> Add Tax Field
					</button>
				</div>
				{#each customTaxFields as field, idx (idx)}
					<div class="flex items-center gap-2">
						<Input bind:value={field.key} placeholder="e.g. service_tax_pct" class="h-8 text-xs font-mono" />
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

			<!-- Custom Country Config JSONB Editor -->
			<div class="col-span-2 space-y-2 rounded-xl border border-slate-200 dark:border-slate-800 p-3">
				<div class="flex items-center justify-between">
					<Label class="text-xs font-bold">Custom Country Config (optional)</Label>
					<button
						type="button"
						onclick={() => (customConfigFields = [...customConfigFields, { key: '', value: '' }])}
						class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
					>
						<Plus class="h-3 w-3" /> Add Config Field
					</button>
				</div>
				{#each customConfigFields as field, idx (idx)}
					<div class="flex items-center gap-2">
						<Input bind:value={field.key} placeholder="e.g. delivery_fee_minor" class="h-8 text-xs font-mono" />
						<Input bind:value={field.value} placeholder="e.g. 250" class="h-8 text-xs" />
						<button
							type="button"
							onclick={() => (customConfigFields = customConfigFields.filter((_, i) => i !== idx))}
							class="p-1.5 text-slate-400 hover:text-rose-600 cursor-pointer"
							aria-label="Remove config field"
						>
							<Trash2 class="h-3.5 w-3.5" />
						</button>
					</div>
				{/each}
			</div>

			<div class="col-span-2 flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2">
				<Label class="text-xs">Active</Label>
				<Switch bind:checked={fIsActive} />
			</div>
		</div>

		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (modalOpen = false)} class="cursor-pointer">
				<X class="h-3.5 w-3.5 mr-1" />
				Cancel
			</Button>
			<Button
				size="sm"
				onclick={save}
				disabled={saving || (!currencyMismatchesStandard && (!currencyFormatValid || !currencyIsKnownIso || !phoneCodeValid || !vatPctValid))}
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer"
			>
				{#if saving}
					<Loader2 class="h-3.5 w-3.5 mr-1 animate-spin" />
				{:else}
					<Check class="h-3.5 w-3.5 mr-1" />
				{/if}
				{currencyMismatchesStandard && !mismatchConfirmed ? 'Confirm & Save' : 'Save'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
