<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, X, Save, Sliders, RefreshCw, MapPin, Calculator } from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface GeoZone {
		id: string;
		name: string;
		city_name?: string;
	}

	interface PricingConfig {
		id: string;
		name: string;
		config_type: string;
		base_fare: number;
		per_km_rate: number;
		per_min_rate: number;
		min_fare: number;
		max_fare?: number | null;
		rain_multiplier: number;
		night_multiplier: number;
		peak_multiplier: number;
		zone_id?: string;
		zone_name?: string;
		is_active: boolean;
		created_at: string;
	}

	let configs = $state<PricingConfig[]>([]);
	let geoZones = $state<GeoZone[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);

	let searchQuery = $state('');
	const sq = $derived(searchQuery.trim().toLowerCase());
	const filteredConfigs = $derived(
		sq.length === 0
			? configs
			: configs.filter(
					(c) =>
						(c.id ?? '').toLowerCase().includes(sq) ||
						(c.name ?? '').toLowerCase().includes(sq) ||
						(getConfigDisplayName(c) ?? '').toLowerCase().includes(sq) ||
						(c.config_type ?? '').toLowerCase().includes(sq) ||
						(getTypeLabel(c.config_type) ?? '').toLowerCase().includes(sq) ||
						(c.zone_name ?? '').toLowerCase().includes(sq) ||
						(c.is_active ? 'active' : 'inactive').includes(sq)
				)
	);

	const isBn = $derived(i18n.isBangla);

	function getConfigDisplayName(c: PricingConfig): string {
		if (c.config_type === 'ride_bike' || c.id === 'bb000000-0000-0000-0000-000000000001') {
			return t('ui_bike_express_regular');
		}
		if (c.config_type === 'ride_car' || c.id === 'bb000000-0000-0000-0000-000000000002') {
			return t('ui_comfort_ac_car');
		}
		if (c.config_type === 'ride_premium' || c.id === 'bb000000-0000-0000-0000-000000000003') {
			return t('ui_executive_premium_sedan');
		}
		if (c.config_type === 'ride_shuttle' || c.id === 'bb000000-0000-0000-0000-000000000004') {
			return t('ui_max_shuttle_6_seater');
		}
		if (c.config_type === 'delivery') {
			return t('ui_standard_food_delivery');
		}
		if (c.config_type === 'parcel') {
			return t('ui_on_demand_parcel_courier');
		}
		if (c.name && (c.name.includes('à¦') || c.name.includes('Ã'))) {
			return getTypeLabel(c.config_type);
		}
		return c.name;
	}

	// Admin edits in BDT (৳) for clarity; converted to paisa (x100) for API
	let form = $state({
		name: '',
		config_type: 'delivery' as string,
		zone_id: '',
		base_fare_bdt: 30,
		per_km_bdt: 5,
		per_min_bdt: 2,
		min_fare_bdt: 20,
		max_fare_bdt: '',
		rain_multiplier: 1.2,
		night_multiplier: 1.15,
		peak_multiplier: 1.3
	});

	// Live Fare Simulator
	let simDistanceKm = $state(3);
	let simDurationMin = $state(15);
	let simRain = $state(false);
	let simNight = $state(false);
	let simPeak = $state(false);

	let simulatedFareBDT = $derived.by(() => {
		const activeDelivery = configs.find((c) => c.is_active && c.config_type === 'delivery');
		const base = activeDelivery ? activeDelivery.base_fare / 100 : 30;
		const perKm = activeDelivery ? activeDelivery.per_km_rate / 100 : 5;
		const perMin = activeDelivery ? activeDelivery.per_min_rate / 100 : 2;
		const minFare = activeDelivery ? activeDelivery.min_fare / 100 : 20;
		const maxFare = activeDelivery?.max_fare ? activeDelivery.max_fare / 100 : null;
		const rainM = activeDelivery ? Number(activeDelivery.rain_multiplier) : 1.2;
		const nightM = activeDelivery ? Number(activeDelivery.night_multiplier) : 1.15;
		const peakM = activeDelivery ? Number(activeDelivery.peak_multiplier) : 1.3;

		let raw = base + Math.max(0, simDistanceKm) * perKm + Math.max(0, simDurationMin) * perMin;
		if (raw < minFare) raw = minFare;
		if (simRain) raw *= rainM;
		if (simNight) raw *= nightM;
		if (simPeak) raw *= peakM;
		if (maxFare && maxFare > 0 && raw > maxFare) raw = maxFare;
		return Math.round(raw);
	});

	function resetForm() {
		form = {
			name: '',
			config_type: 'delivery',
			zone_id: '',
			base_fare_bdt: 30,
			per_km_bdt: 5,
			per_min_bdt: 2,
			min_fare_bdt: 20,
			max_fare_bdt: '',
			rain_multiplier: 1.2,
			night_multiplier: 1.15,
			peak_multiplier: 1.3
		};
		editingId = null;
		showForm = false;
	}

	async function loadConfigs() {
		loading = true;
		try {
			const [cfgRes, zoneRes] = await Promise.all([
				api.get<PricingConfig[]>('/admin/pricing-configs'),
				api.get<GeoZone[]>('/admin/zones')
			]);
			if (cfgRes.success && Array.isArray(cfgRes.data)) {
				configs = cfgRes.data;
			} else {
				configs = [];
				if (cfgRes.message) toast.error(cfgRes.message);
			}
			if (zoneRes.success && Array.isArray(zoneRes.data)) {
				geoZones = zoneRes.data;
			}
		} catch {
			toast.error(t('failed_to_load_pricing_configs'));
		} finally {
			loading = false;
		}
	}

	async function saveConfig() {
		const trimmedName = form.name.trim();
		if (trimmedName.length < 2) {
			toast.error(t('name_must_be_at_least_2_characters'));
			return;
		}
		const basePaisa = Math.round(Math.max(0, Number(form.base_fare_bdt) || 0) * 100);
		const kmPaisa = Math.round(Math.max(0, Number(form.per_km_bdt) || 0) * 100);
		const minRatePaisa = Math.round(Math.max(0, Number(form.per_min_bdt) || 0) * 100);
		const minFarePaisa = Math.round(Math.max(0, Number(form.min_fare_bdt) || 0) * 100);
		const maxStr = String(form.max_fare_bdt ?? '').trim();
		const maxFarePaisa = maxStr !== '' ? Math.round(Math.max(0, Number(maxStr)) * 100) : undefined;

		if (maxFarePaisa !== undefined && maxFarePaisa > 0 && maxFarePaisa < minFarePaisa) {
			toast.error(t('max_fare_cannot_be_less_than_min_fare'));
			return;
		}

		saving = true;
		try {
			let res;
			if (editingId) {
				res = await api.put(`/admin/pricing-configs/${editingId}`, {
					name: trimmedName,
					config_type: form.config_type,
					zone_id: form.zone_id || undefined,
					clear_zone: !form.zone_id,
					base_fare: basePaisa,
					per_km_rate: kmPaisa,
					per_min_rate: minRatePaisa,
					min_fare: minFarePaisa,
					max_fare: maxFarePaisa,
					clear_max_fare: maxStr === '',
					rain_multiplier: Number(form.rain_multiplier) || 1.0,
					night_multiplier: Number(form.night_multiplier) || 1.0,
					peak_multiplier: Number(form.peak_multiplier) || 1.0
				});
			} else {
				res = await api.post('/admin/pricing-configs', {
					name: trimmedName,
					config_type: form.config_type,
					zone_id: form.zone_id || undefined,
					base_fare: basePaisa,
					per_km_rate: kmPaisa,
					per_min_rate: minRatePaisa,
					min_fare: minFarePaisa,
					max_fare: maxFarePaisa,
					rain_multiplier: Number(form.rain_multiplier) || 1.0,
					night_multiplier: Number(form.night_multiplier) || 1.0,
					peak_multiplier: Number(form.peak_multiplier) || 1.0
				});
			}

			if (res.success) {
				toast.success(
					editingId
						? (t('pricing_config_updated'))
						: (t('pricing_config_created'))
				);
				resetForm();
				await loadConfigs();
			} else {
				toast.error(res.message || (t('failed_to_save_config')));
			}
		} catch {
			toast.error(t('could_not_connect_to_server'));
		} finally {
			saving = false;
		}
	}

	async function toggleActive(c: PricingConfig) {
		try {
			const nextActive = !c.is_active;
			const res = await api.put(`/admin/pricing-configs/${c.id}`, { is_active: nextActive });
			if (res.success) {
				toast.success(
					nextActive
						? (t('config_activated'))
						: (t('config_deactivated'))
				);
				await loadConfigs();
			} else {
				toast.error(res.message || (t('failed_to_update_status')));
			}
		} catch {
			toast.error(t('could_not_connect_to_server'));
		}
	}

	async function deleteConfig(id: string) {
		const ok = confirm(
			t('are_you_sure_you_want_to_delete_this_pricing_confi')
		);
		if (!ok) return;
		try {
			const res = await api.delete(`/admin/pricing-configs/${id}`);
			if (res.success) {
				toast.success(t('pricing_config_deleted'));
				await loadConfigs();
			} else {
				toast.error(res.message || (t('failed_to_delete_config')));
			}
		} catch {
			toast.error(t('could_not_connect_to_server'));
		}
	}

	function editConfig(c: PricingConfig) {
		form = {
			name: c.name,
			config_type: c.config_type,
			zone_id: c.zone_id || '',
			base_fare_bdt: Number((c.base_fare / 100).toFixed(2)),
			per_km_bdt: Number((c.per_km_rate / 100).toFixed(2)),
			per_min_bdt: Number((c.per_min_rate / 100).toFixed(2)),
			min_fare_bdt: Number((c.min_fare / 100).toFixed(2)),
			max_fare_bdt: c.max_fare != null && c.max_fare > 0 ? String(Number((c.max_fare / 100).toFixed(2))) : '',
			rain_multiplier: Number(c.rain_multiplier) || 1.0,
			night_multiplier: Number(c.night_multiplier) || 1.0,
			peak_multiplier: Number(c.peak_multiplier) || 1.0
		};
		editingId = c.id;
		showForm = true;
	}

	function getTypeLabel(type: string): string {
		switch (type) {
			case 'delivery':
				return t('delivery_fee');
			case 'parcel':
				return t('parcel_delivery');
			case 'ride_bike':
				return t('bike_ride');
			case 'ride_car':
				return t('car_ride');
			case 'ride_premium':
				return t('premium_ride');
			case 'ride_shuttle':
				return t('shuttle_ride');
			case 'service_fee':
				return t('comm_col_fee');
			case 'platform_fee':
				return t('platform_fee');
			default:
				return type;
		}
	}

	onMount(loadConfigs);
</script>

<svelte:head>
	<title>{t('dynamic_pricing_engine')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3">
			<div class="w-10 h-10 rounded-xl bg-indigo-50 border border-indigo-200/70 flex items-center justify-center text-[#5B4DFF]">
				<Sliders class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-bold text-slate-900 tracking-tight">
					{t('dynamic_pricing_engine')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{t('configure_live_delivery_service_and_platform_fee_r')}
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 h-9 px-3 text-xs" onclick={loadConfigs} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
			<Button size="sm" class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 px-4 text-xs font-semibold" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-3.5 h-3.5 mr-1.5" />
				{t('new_config')}
			</Button>
		</div>
	</div>

	<!-- Create / Edit Form -->
	{#if showForm}
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="pb-3 border-b border-slate-100">
				<CardTitle class="text-sm font-bold text-slate-900">
					{editingId
						? (t('edit_pricing_config'))
						: (t('new_pricing_config'))}
				</CardTitle>
			</CardHeader>
			<CardContent class="pt-5 space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label for="cfg-name" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('config_name')}
						</label>
						<Input id="cfg-name" bind:value={form.name} placeholder={`e.g. ${getCountryPlaceholders(country.code, country.current).city} Standard Delivery`} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-type" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('fee_type')}
						</label>
						<select id="cfg-type" bind:value={form.config_type} class="w-full h-10 rounded-xl border border-slate-200/80 bg-white px-3 text-sm text-slate-800">
							<option value="delivery">{t('food_delivery_fee')}</option>
							<option value="parcel">{t('parcel_delivery')}</option>
							<option value="ride_bike">{t('bike_ride')}</option>
							<option value="ride_car">{t('car_ride')}</option>
							<option value="ride_premium">{t('premium_ride')}</option>
							<option value="ride_shuttle">{t('shuttle_ride')}</option>
							<option value="service_fee">{t('comm_col_fee')}</option>
							<option value="platform_fee">{t('platform_fee')}</option>
						</select>
					</div>

					<div>
						<label for="cfg-zone" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('service_zone_optional')}
						</label>
						<select id="cfg-zone" bind:value={form.zone_id} class="w-full h-10 rounded-xl border border-slate-200/80 bg-white px-3 text-sm text-slate-800">
							<option value="">{t('all_zones_global')}</option>
							{#each geoZones as gz}
								<option value={gz.id}>{gz.name}{gz.city_name ? ` (${gz.city_name})` : ''}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="cfg-base" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('base_fare_bdt')}
						</label>
						<Input id="cfg-base" type="number" bind:value={form.base_fare_bdt} min={0} step={0.01} inputmode="decimal" class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-km" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('per_km_rate_bdt')}
						</label>
						<Input id="cfg-km" type="number" bind:value={form.per_km_bdt} min={0} step={0.01} inputmode="decimal" class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-min-rate" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('per_min_rate_bdt')}
						</label>
						<Input id="cfg-min-rate" type="number" bind:value={form.per_min_bdt} min={0} step={0.01} inputmode="decimal" class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-min-fare" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('min_fare_bdt')}
						</label>
						<Input id="cfg-min-fare" type="number" bind:value={form.min_fare_bdt} min={0} step={0.01} inputmode="decimal" class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-max-fare" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{t('max_fare_cap_bdt_optional')}
						</label>
						<Input id="cfg-max-fare" type="number" bind:value={form.max_fare_bdt} min={0} step={0.01} inputmode="decimal" placeholder={t('no_cap')} class="rounded-xl border-slate-200/80" />
					</div>

					<div class="grid grid-cols-3 gap-2">
						<div>
							<label for="cfg-rain" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{t('rain')}
							</label>
							<Input id="cfg-rain" type="number" bind:value={form.rain_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
						<div>
							<label for="cfg-night" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{t('night')}
							</label>
							<Input id="cfg-night" type="number" bind:value={form.night_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
						<div>
							<label for="cfg-peak" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{t('peak')}
							</label>
							<Input id="cfg-peak" type="number" bind:value={form.peak_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
					</div>
				</div>

				<div class="flex gap-2 pt-2">
					<Button onclick={saveConfig} disabled={saving} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs h-9 px-4">
						<Save class="w-3.5 h-3.5 mr-1.5" />
						{t('save_config')}
					</Button>
					<Button variant="outline" onclick={resetForm} class="rounded-xl border-slate-200/80 text-xs h-9 px-4">
						<X class="w-3.5 h-3.5 mr-1.5" />
						{t('cancel')}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<SearchToolbar
		bind:value={searchQuery}
		placeholder="Search pricing configs by name, type, zone, or status..."
		compact
		resultCount={filteredConfigs.length}
		totalCount={configs.length}
	/>

	<!-- Pricing Rules Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-14">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if filteredConfigs.length === 0}
				<div class="text-center py-14 px-6 space-y-2">
					<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Sliders class="w-6 h-6" />
					</div>
					{#if sq.length > 0}
						<h3 class="text-sm font-bold text-slate-700">No matching pricing configs found</h3>
						<p class="text-xs text-slate-400">Try a different search term or clear your search.</p>
						<div class="pt-1">
							<Button variant="outline" size="sm" class="rounded-xl text-xs font-semibold" onclick={() => (searchQuery = '')}>
								Clear search
							</Button>
						</div>
					{:else}
						<h3 class="text-sm font-bold text-slate-700">
							{t('no_pricing_configs_configured')}
						</h3>
						<p class="text-xs text-slate-400 mt-1">
							{t('ui_when_no_active_config_is_set_checkout_defa')}
						</p>
					{/if}
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header class="bg-slate-50/80 border-b border-slate-100">
							<Table.Row>
								<Table.Head class="text-xs font-bold text-slate-600">{t('config_zone')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_type')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('base')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('km_min')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('min_max')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('multipliers')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{t('admin_col_status')}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600 text-right">{t('actions')}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each filteredConfigs as c}
								<Table.Row class="hover:bg-slate-50/50">
									<Table.Cell>
										<div class="font-bold text-xs text-slate-900">{getConfigDisplayName(c)}</div>
										<div class="text-[11px] text-slate-400 mt-0.5 inline-flex items-center gap-1">
											<MapPin class="w-3 h-3" />
											<span>{c.zone_name || (t('comm_type_global'))}</span>
										</div>
									</Table.Cell>
									<Table.Cell>
										<Badge variant="outline" class="border-slate-200 text-slate-700 text-[11px]">{getTypeLabel(c.config_type)}</Badge>
									</Table.Cell>
									<Table.Cell class="font-bold text-xs font-mono">{formatPrice(c.base_fare / 100)}</Table.Cell>
									<Table.Cell class="text-xs font-mono text-slate-600">
										{formatPrice(c.per_km_rate / 100)} · {formatPrice(c.per_min_rate / 100)}
									</Table.Cell>
									<Table.Cell class="text-xs font-mono text-slate-600">
										{formatPrice(c.min_fare / 100)} / {c.max_fare ? formatPrice(c.max_fare / 100) : '∞'}
									</Table.Cell>
									<Table.Cell>
										<div class="flex flex-wrap gap-1">
											<Badge variant="outline" class="border-slate-200 text-[10px] font-mono">R {Number(c.rain_multiplier).toFixed(2)}x</Badge>
											<Badge variant="outline" class="border-slate-200 text-[10px] font-mono">N {Number(c.night_multiplier).toFixed(2)}x</Badge>
											<Badge variant="outline" class="border-slate-200 text-[10px] font-mono">P {Number(c.peak_multiplier).toFixed(2)}x</Badge>
										</div>
									</Table.Cell>
									<Table.Cell>
										<button type="button" onclick={() => toggleActive(c)} class="cursor-pointer">
											{#if c.is_active}
												<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[11px] font-bold">
													{t('active')}
												</Badge>
											{:else}
												<Badge variant="outline" class="border-slate-200 text-slate-500 text-[11px]">
													{t('inactive')}
												</Badge>
											{/if}
										</button>
									</Table.Cell>
									<Table.Cell class="text-right">
										<div class="flex items-center justify-end gap-1">
											<Button variant="ghost" size="icon" class="h-8 w-8 rounded-lg" onclick={() => editConfig(c)}>
												<Pencil class="w-3.5 h-3.5 text-slate-600" />
											</Button>
											<Button variant="ghost" size="icon" class="h-8 w-8 rounded-lg text-rose-600 hover:bg-rose-50" onclick={() => deleteConfig(c.id)}>
												<Trash2 class="w-3.5 h-3.5" />
											</Button>
										</div>
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Live Fare Simulator -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
		<CardHeader class="pb-3 border-b border-slate-100">
			<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
				<Calculator class="w-4 h-4 text-[#5B4DFF]" />
				<span>{t('live_delivery_fare_simulator')}</span>
			</CardTitle>
		</CardHeader>
		<CardContent class="pt-5">
			<div class="grid grid-cols-1 md:grid-cols-4 gap-4 items-end">
				<div>
					<label for="sim-km" class="text-xs font-semibold text-slate-600 mb-1.5 block">
						{t('distance_km')}
					</label>
					<Input id="sim-km" type="number" bind:value={simDistanceKm} min={0} max={50} step={0.5} class="rounded-xl border-slate-200/80" />
				</div>
				<div>
					<label for="sim-min" class="text-xs font-semibold text-slate-600 mb-1.5 block">
						{t('duration_min')}
					</label>
					<Input id="sim-min" type="number" bind:value={simDurationMin} min={0} max={180} step={1} class="rounded-xl border-slate-200/80" />
				</div>
				<div class="flex flex-wrap gap-3 pb-2">
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simRain} class="rounded border-slate-300" />
						<span>{t('rain')}</span>
					</label>
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simNight} class="rounded border-slate-300" />
						<span>{t('night')}</span>
					</label>
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simPeak} class="rounded border-slate-300" />
						<span>{t('peak')}</span>
					</label>
				</div>
				<div class="p-3.5 rounded-xl bg-violet-50/70 border border-violet-200/70 text-right">
					<div class="text-[11px] font-semibold text-slate-500">{t('estimated_delivery_fee')}</div>
					<div class="text-2xl font-black text-[#5B4DFF] font-mono mt-0.5">{formatPrice(simulatedFareBDT)}</div>
				</div>
			</div>
		</CardContent>
	</Card>
</div>
