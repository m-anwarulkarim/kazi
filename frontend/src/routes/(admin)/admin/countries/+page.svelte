<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country, type CountryConfig } from '$lib/stores/country.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { ISO_COUNTRIES, countryCodeToFlag, findIsoCountry, VALID_ISO_CURRENCIES } from '$lib/config/iso-countries';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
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
		Power,
		Check,
		X
	} from 'lucide-svelte';

	interface AdminCountryRow {
		id: string;
		code: string;
		name: string;
		currency_code: string;
		currency_symbol: string;
		phone_code: string;
		distance_unit: 'km' | 'miles';
		tax_rules?: { vat_pct?: number; tax_inclusive?: boolean; label?: string };
		default_lat?: number;
		default_lng?: number;
		default_locale: string;
		timezone: string;
		is_active: boolean;
		config?: Record<string, unknown>;
		created_at: string;
		updated_at: string;
	}

	let isBn = $derived(i18n.isBangla);
	let rows = $state<AdminCountryRow[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let modalOpen = $state(false);
	let editing = $state<AdminCountryRow | null>(null);

	// Form state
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
	let confirmedMismatchKey = $state('');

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
		confirmedMismatchKey = '';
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
		fTaxLabel = row.tax_rules?.label || 'VAT';
		fDefaultLat = row.default_lat ?? null;
		fDefaultLng = row.default_lng ?? null;
		fDefaultLocale = row.default_locale || 'en';
		fTimezone = row.timezone || 'UTC';
		fIsActive = row.is_active;
		quickFillCode = '';
		confirmedMismatchKey = '';
		modalOpen = true;
	}

	async function save() {
		if (!fCode.trim() || !fName.trim()) {
			toast.error(t('ui_code_and_name_are_required') || 'Code and name are required');
			return;
		}
		if (!currencyFormatValid || !currencyIsKnownIso) {
			toast.error(
				t('ui_invalid_currency_code') ||
					`"${fCurrencyCode.trim().toUpperCase()}" is not a recognized ISO-4217 currency code.`
			);
			return;
		}
		if (!phoneCodeValid) {
			toast.error(t('ui_invalid_phone_code') || 'Phone dial code must look like +880 (1-4 digits after +).');
			return;
		}
		if (!vatPctValid) {
			toast.error(t('ui_invalid_vat_pct') || 'Tax rate must be between 0 and 100.');
			return;
		}
		if (currencyMismatchesStandard && !mismatchConfirmed) {
			toast.warning(
				t('ui_confirm_currency_mismatch') ||
					`${currencyCodeTrimmed} is unusual for ${fCode.trim().toUpperCase()} — click Save again to confirm.`
			);
			confirmedMismatchKey = mismatchKey;
			return;
		}
		saving = true;
		const payload = {
			code: fCode.trim().toUpperCase(),
			name: fName.trim(),
			currency_code: fCurrencyCode.trim().toUpperCase(),
			currency_symbol: fCurrencySymbol.trim(),
			phone_code: fPhoneCode.trim(),
			distance_unit: fDistanceUnit,
			tax_rules: {
				vat_pct: fVatPct ?? undefined,
				tax_inclusive: fTaxInclusive,
				label: fTaxLabel.trim() || undefined
			},
			default_lat: fDefaultLat,
			default_lng: fDefaultLng,
			default_locale: fDefaultLocale.trim() || 'en',
			timezone: fTimezone.trim() || 'UTC',
			is_active: fIsActive
		};
		try {
			if (editing) {
				await api.put(`/admin/countries/${editing.id}`, payload);
				toast.success(t('ui_country_updated') || 'Country updated');
			} else {
				await api.post('/admin/countries', payload);
				toast.success(t('ui_country_created') || 'Country created');
			}
			modalOpen = false;
			await load();
			// A newly created/renamed/reconfigured country should show up in the
			// topbar switcher and public /config/countries list immediately —
			// re-pull the live catalog rather than waiting for the next full reload.
			await country.init();
		} catch (err: any) {
			toast.error(err?.message || 'Could not save country');
		} finally {
			saving = false;
		}
	}

	async function toggleActive(row: AdminCountryRow) {
		try {
			await api.patch(`/admin/countries/${row.id}/toggle`, { is_active: !row.is_active });
			await load();
			await country.init();
		} catch (err: any) {
			toast.error(err?.message || 'Could not toggle country');
		}
	}
</script>

<div class="space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-lg font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
				<Globe2 class="h-5 w-5 text-[#5B4DFF]" />
				{t('ui_countries') || 'Countries'}
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
				{t('ui_countries_subtitle') ||
					'Every market the platform serves — currency, phone format, distance unit, tax rules, and map defaults all come from here.'}
			</p>
		</div>
		<Button size="sm" onclick={openCreate} class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold">
			<Plus class="h-3.5 w-3.5 mr-1.5" />
			{t('ui_add_country') || 'Add Country'}
		</Button>
	</div>

	<Card class="border-slate-200 dark:border-slate-800">
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-16 text-slate-400">
					<Loader2 class="h-5 w-5 animate-spin" />
				</div>
			{:else if rows.length === 0}
				<div class="flex flex-col items-center justify-center py-16 text-slate-400 gap-2">
					<Inbox class="h-8 w-8" />
					<p class="text-xs font-semibold">{t('ui_no_countries_yet') || 'No countries yet'}</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left text-xs">
						<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 dark:text-slate-400">
							<tr>
								<th class="px-4 py-2.5 font-semibold">{t('ui_country') || 'Country'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_currency') || 'Currency'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_phone') || 'Phone'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_distance_unit') || 'Distance'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_tax') || 'Tax'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_map_center') || 'Map center'}</th>
								<th class="px-4 py-2.5 font-semibold">{t('ui_status') || 'Status'}</th>
								<th class="px-4 py-2.5 font-semibold text-right">{t('ui_actions') || 'Actions'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each rows as row (row.id)}
								<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
									<td class="px-4 py-2.5">
										<div class="font-bold text-slate-900 dark:text-white flex items-center gap-1.5">
											<span class="text-base leading-none">{countryCodeToFlag(row.code)}</span>
											{row.code}
										</div>
										<div class="text-slate-500 dark:text-slate-400">{row.name}</div>
									</td>
									<td class="px-4 py-2.5">
										<span class="font-mono">{row.currency_symbol}</span> {row.currency_code}
									</td>
									<td class="px-4 py-2.5 font-mono">{row.phone_code}</td>
									<td class="px-4 py-2.5 capitalize">{row.distance_unit}</td>
									<td class="px-4 py-2.5">
										{#if row.tax_rules?.vat_pct}
											{row.tax_rules.vat_pct}% {row.tax_rules.tax_inclusive ? '(incl.)' : '(excl.)'}
										{:else}
											<span class="text-slate-400">—</span>
										{/if}
									</td>
									<td class="px-4 py-2.5">
										{#if row.default_lat != null && row.default_lng != null}
											<span class="inline-flex items-center gap-1 text-slate-500 dark:text-slate-400">
												<MapPin class="h-3 w-3" />
												{row.default_lat.toFixed(3)}, {row.default_lng.toFixed(3)}
											</span>
										{:else}
											<span class="text-slate-400">—</span>
										{/if}
									</td>
									<td class="px-4 py-2.5">
										<button
											type="button"
											onclick={() => toggleActive(row)}
											class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1 text-[11px] font-bold cursor-pointer {row.is_active
												? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/50 dark:text-emerald-400'
												: 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400'}"
										>
											<Power class="h-3 w-3" />
											{row.is_active ? (t('ui_active') || 'Active') : (t('ui_inactive') || 'Inactive')}
										</button>
									</td>
									<td class="px-4 py-2.5 text-right">
										<button
											type="button"
											onclick={() => openEdit(row)}
											class="inline-flex items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 px-2 py-1 text-[11px] font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
										>
											<Pencil class="h-3 w-3" />
											{t('ui_edit') || 'Edit'}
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
	<Dialog.Content class="max-w-xl">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				{#if fCode.trim().length === 2}
					<span class="text-base leading-none">{countryCodeToFlag(fCode)}</span>
				{/if}
				{editing ? (t('ui_edit_country') || 'Edit Country') : (t('ui_add_country') || 'Add Country')}
			</Dialog.Title>
		</Dialog.Header>

		<div class="space-y-1 py-1">
			<Label class="text-xs">{t('ui_quick_fill_country') || 'Quick Fill from Standard Country'}</Label>
			<select
				bind:value={quickFillCode}
				onchange={() => quickFillCode && applyQuickFill(quickFillCode)}
				class="h-9 w-full px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold"
			>
				<option value="">{t('ui_select_country') || '— Select a country —'}</option>
				{#each ISO_COUNTRIES as iso (iso.code)}
					<option value={iso.code}>{iso.flag} {iso.name} ({iso.code})</option>
				{/each}
			</select>
			<p class="text-[11px] text-slate-400 dark:text-slate-500">
				{t('ui_quick_fill_note') || 'Auto-fills every field below — still editable afterwards.'}
			</p>
		</div>

		<div class="grid grid-cols-2 gap-3 py-2">
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_country_code') || 'Code (ISO)'}</Label>
				<Input bind:value={fCode} maxlength={2} placeholder="BD" class="uppercase" oninput={onCodeInput} />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_country_name') || 'Name'}</Label>
				<Input bind:value={fName} placeholder="Bangladesh" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_currency_code') || 'Currency code'}</Label>
				<Input bind:value={fCurrencyCode} maxlength={3} placeholder="BDT" class="uppercase" />
				{#if currencyCodeTrimmed !== '' && (!currencyFormatValid || !currencyIsKnownIso)}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						{currencyCodeTrimmed} {t('ui_not_recognized_iso_currency') || 'is not a recognized ISO-4217 currency code.'}
						{#if standardCountryForCode}
							{t('ui_did_you_mean') || 'Did you mean'} {standardCountryForCode.currency_code}?
						{/if}
					</p>
				{:else if currencyMismatchesStandard}
					<p class="text-[11px] font-semibold text-amber-600 dark:text-amber-400">
						{currencyCodeTrimmed} {t('ui_unusual_for_country') || 'is unusual for'} {fCode.trim().toUpperCase()}
						{t('ui_standard_is') || '— standard is'} {standardCountryForCode?.currency_code}.
						{mismatchConfirmed
							? t('ui_confirmed_will_save') || 'Confirmed — click Save to proceed.'
							: t('ui_click_save_to_confirm') || 'Click Save again to confirm.'}
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_currency_symbol') || 'Currency symbol'}</Label>
				<Input bind:value={fCurrencySymbol} placeholder="৳" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_phone_code') || 'Phone dial code'}</Label>
				<Input bind:value={fPhoneCode} placeholder="+880" />
				{#if !phoneCodeValid}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						{t('ui_invalid_phone_code') || 'Must look like +880 (1-4 digits after +).'}
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_distance_unit') || 'Distance unit'}</Label>
				<select
					bind:value={fDistanceUnit}
					class="h-9 w-full px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-800 dark:text-slate-200 text-xs font-bold"
				>
					<option value="km">{t('ui_kilometers') || 'Kilometers (km)'}</option>
					<option value="miles">{t('ui_miles') || 'Miles'}</option>
				</select>
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_vat_percent') || 'Tax rate (%)'}</Label>
				<Input type="number" bind:value={fVatPct} placeholder="5" />
				{#if !vatPctValid}
					<p class="text-[11px] font-semibold text-red-600 dark:text-red-400">
						{t('ui_invalid_vat_pct') || 'Tax rate must be between 0 and 100.'}
					</p>
				{/if}
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_tax_label') || 'Tax label'}</Label>
				<Input bind:value={fTaxLabel} placeholder="VAT" />
			</div>
			<div class="col-span-2 flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2">
				<Label class="text-xs">{t('ui_prices_include_tax') || 'Prices include tax'}</Label>
				<Switch bind:checked={fTaxInclusive} />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_latitude') || 'Default latitude'}</Label>
				<Input type="number" step="0.0001" bind:value={fDefaultLat} placeholder="23.8103" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_longitude') || 'Default longitude'}</Label>
				<Input type="number" step="0.0001" bind:value={fDefaultLng} placeholder="90.4125" />
			</div>
			<p class="col-span-2 -mt-1 text-[11px] text-slate-400 dark:text-slate-500">
				{t('ui_map_pin_picker_note') ||
					'Tip: open any map (e.g. Google Maps), right-click the city center, and paste the lat/lng shown there.'}
			</p>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_default_locale') || 'Default locale'}</Label>
				<Input bind:value={fDefaultLocale} placeholder="en" />
			</div>
			<div class="space-y-1">
				<Label class="text-xs">{t('ui_timezone') || 'Timezone'}</Label>
				<Input bind:value={fTimezone} placeholder="Asia/Dhaka" />
			</div>
			<div class="col-span-2 flex items-center justify-between rounded-xl border border-slate-200 dark:border-slate-700 px-3 py-2">
				<Label class="text-xs">{t('ui_active') || 'Active'}</Label>
				<Switch bind:checked={fIsActive} />
			</div>
		</div>

		<Dialog.Footer>
			<Button variant="outline" size="sm" onclick={() => (modalOpen = false)}>
				<X class="h-3.5 w-3.5 mr-1" />
				{t('ui_cancel') || 'Cancel'}
			</Button>
			<Button
				size="sm"
				onclick={save}
				disabled={saving || (!currencyMismatchesStandard && (!currencyFormatValid || !currencyIsKnownIso || !phoneCodeValid || !vatPctValid))}
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white"
			>
				{#if saving}
					<Loader2 class="h-3.5 w-3.5 mr-1 animate-spin" />
				{:else}
					<Check class="h-3.5 w-3.5 mr-1" />
				{/if}
				{currencyMismatchesStandard && !mismatchConfirmed ? (t('ui_confirm_and_save') || 'Confirm & Save') : (t('ui_save') || 'Save')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
