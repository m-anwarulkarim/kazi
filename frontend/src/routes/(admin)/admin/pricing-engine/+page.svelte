<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { Plus, Pencil, Trash2, X, Save, Sliders, RefreshCw, MapPin, Calculator } from 'lucide-svelte';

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
			toast.error(i18n.isBangla ? 'প্রাইসিং কনফিগ লোড ব্যর্থ হয়েছে' : 'Failed to load pricing configs');
		} finally {
			loading = false;
		}
	}

	async function saveConfig() {
		const trimmedName = form.name.trim();
		if (trimmedName.length < 2) {
			toast.error(i18n.isBangla ? 'কমপক্ষে ২ অক্ষরের নাম লিখুন' : 'Name must be at least 2 characters');
			return;
		}
		const basePaisa = Math.round(Math.max(0, Number(form.base_fare_bdt) || 0) * 100);
		const kmPaisa = Math.round(Math.max(0, Number(form.per_km_bdt) || 0) * 100);
		const minRatePaisa = Math.round(Math.max(0, Number(form.per_min_bdt) || 0) * 100);
		const minFarePaisa = Math.round(Math.max(0, Number(form.min_fare_bdt) || 0) * 100);
		const maxStr = String(form.max_fare_bdt ?? '').trim();
		const maxFarePaisa = maxStr !== '' ? Math.round(Math.max(0, Number(maxStr)) * 100) : undefined;

		if (maxFarePaisa !== undefined && maxFarePaisa > 0 && maxFarePaisa < minFarePaisa) {
			toast.error(i18n.isBangla ? 'সর্বোচ্চ ভাড়া ন্যূনতম ভাড়ার চেয়ে কম হতে পারবে না' : 'Max fare cannot be less than min fare');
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
						? (i18n.isBangla ? 'প্রাইসিং কনফিগ আপডেট হয়েছে' : 'Pricing config updated')
						: (i18n.isBangla ? 'প্রাইসিং কনফিগ তৈরি হয়েছে' : 'Pricing config created')
				);
				resetForm();
				await loadConfigs();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'সেভ করতে ব্যর্থ' : 'Failed to save config'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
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
						? (i18n.isBangla ? 'কনফিগ সক্রিয় করা হয়েছে' : 'Config activated')
						: (i18n.isBangla ? 'কনফিগ নিষ্ক্রিয় করা হয়েছে' : 'Config deactivated')
				);
				await loadConfigs();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to update status'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
		}
	}

	async function deleteConfig(id: string) {
		const ok = confirm(
			i18n.isBangla ? 'এই প্রাইসিং কনফিগ মুছে ফেলতে চান?' : 'Are you sure you want to delete this pricing config?'
		);
		if (!ok) return;
		try {
			const res = await api.delete(`/admin/pricing-configs/${id}`);
			if (res.success) {
				toast.success(i18n.isBangla ? 'কনফিগ মুছে ফেলা হয়েছে' : 'Pricing config deleted');
				await loadConfigs();
			} else {
				toast.error(res.message || (i18n.isBangla ? 'মুছতে ব্যর্থ' : 'Failed to delete config'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে যোগাযোগ করা যায়নি' : 'Could not connect to server');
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
				return i18n.isBangla ? 'ডেলিভারি ফি' : 'Delivery Fee';
			case 'parcel':
				return i18n.isBangla ? 'পার্সেল ডেলিভারি' : 'Parcel Delivery';
			case 'ride_bike':
				return i18n.isBangla ? 'বাইক রাইড' : 'Bike Ride';
			case 'ride_car':
				return i18n.isBangla ? 'কার রাইড' : 'Car Ride';
			case 'ride_premium':
				return i18n.isBangla ? 'প্রিমিয়াম রাইড' : 'Premium Ride';
			case 'ride_shuttle':
				return i18n.isBangla ? 'শাটল রাইড' : 'Shuttle Ride';
			case 'service_fee':
				return i18n.isBangla ? 'সার্ভিস ফি' : 'Service Fee';
			case 'platform_fee':
				return i18n.isBangla ? 'প্ল্যাটফর্ম ফি' : 'Platform Fee';
			default:
				return type;
		}
	}

	onMount(loadConfigs);
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'ডায়নামিক প্রাইসিং ইঞ্জিন' : 'Dynamic Pricing Engine'} | KAZI Admin</title>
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
					{i18n.isBangla ? 'ডায়নামিক প্রাইসিং ইঞ্জিন' : 'Dynamic Pricing Engine'}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					{i18n.isBangla
						? 'ডেলিভারি, সার্ভিস এবং প্ল্যাটফর্ম ফি ও মাল্টিপ্লায়ার কনফিগারেশন'
						: 'Configure live delivery, service, and platform fee rules with weather, night, and peak multipliers'}
				</p>
			</div>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" class="rounded-xl border-slate-200/80 h-9 px-3 text-xs" onclick={loadConfigs} disabled={loading}>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			</Button>
			<Button size="sm" class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 px-4 text-xs font-semibold" onclick={() => { resetForm(); showForm = true; }}>
				<Plus class="w-3.5 h-3.5 mr-1.5" />
				{i18n.isBangla ? 'নতুন কনফিগ' : 'New Config'}
			</Button>
		</div>
	</div>

	<!-- Create / Edit Form -->
	{#if showForm}
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="pb-3 border-b border-slate-100">
				<CardTitle class="text-sm font-bold text-slate-900">
					{editingId
						? (i18n.isBangla ? 'প্রাইসিং কনফিগ এডিট করুন' : 'Edit Pricing Config')
						: (i18n.isBangla ? 'নতুন প্রাইসিং কনফিগ' : 'New Pricing Config')}
				</CardTitle>
			</CardHeader>
			<CardContent class="pt-5 space-y-4">
				<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
					<div>
						<label for="cfg-name" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'কনফিগের নাম *' : 'Config Name *'}
						</label>
						<Input id="cfg-name" bind:value={form.name} placeholder={i18n.isBangla ? 'যেমন: ঢাকা স্ট্যান্ডার্ড ডেলিভারি' : 'e.g. Dhaka Standard Delivery'} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-type" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'ধরন *' : 'Fee Type *'}
						</label>
						<select id="cfg-type" bind:value={form.config_type} class="w-full h-10 rounded-xl border border-slate-200/80 bg-white px-3 text-sm text-slate-800">
							<option value="delivery">{i18n.isBangla ? 'ফুড / ডেলিভারি ফি' : 'Food Delivery Fee'}</option>
							<option value="parcel">{i18n.isBangla ? 'পার্সেল ডেলিভারি (Parcel)' : 'Parcel Delivery'}</option>
							<option value="ride_bike">{i18n.isBangla ? 'বাইক রাইড (Bike Ride)' : 'Bike Ride'}</option>
							<option value="ride_car">{i18n.isBangla ? 'কার রাইড (Car Ride)' : 'Car Ride'}</option>
							<option value="ride_premium">{i18n.isBangla ? 'প্রিমিয়াম রাইড (Premium Ride)' : 'Premium Ride'}</option>
							<option value="ride_shuttle">{i18n.isBangla ? 'শাটল রাইড (Shuttle Ride)' : 'Shuttle Ride'}</option>
							<option value="service_fee">{i18n.isBangla ? 'সার্ভিস ফি' : 'Service Fee'}</option>
							<option value="platform_fee">{i18n.isBangla ? 'প্ল্যাটফর্ম ফি' : 'Platform Fee'}</option>
						</select>
					</div>

					<div>
						<label for="cfg-zone" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'সার্ভিস জোন (ঐচ্ছিক)' : 'Service Zone (Optional)'}
						</label>
						<select id="cfg-zone" bind:value={form.zone_id} class="w-full h-10 rounded-xl border border-slate-200/80 bg-white px-3 text-sm text-slate-800">
							<option value="">{i18n.isBangla ? 'সব জোন (গ্লোবাল)' : 'All Zones (Global)'}</option>
							{#each geoZones as gz}
								<option value={gz.id}>{gz.name}{gz.city_name ? ` (${gz.city_name})` : ''}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="cfg-base" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'বেস ফেয়ার (৳)' : 'Base Fare (BDT)'}
						</label>
						<Input id="cfg-base" type="number" bind:value={form.base_fare_bdt} min={0} step={1} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-km" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'প্রতি কি.মি. (৳)' : 'Per km Rate (BDT)'}
						</label>
						<Input id="cfg-km" type="number" bind:value={form.per_km_bdt} min={0} step={0.5} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-min-rate" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'প্রতি মিনিট (৳)' : 'Per min Rate (BDT)'}
						</label>
						<Input id="cfg-min-rate" type="number" bind:value={form.per_min_bdt} min={0} step={0.5} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-min-fare" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'মিনিমাম ফেয়ার (৳)' : 'Min Fare (BDT)'}
						</label>
						<Input id="cfg-min-fare" type="number" bind:value={form.min_fare_bdt} min={0} step={1} class="rounded-xl border-slate-200/80" />
					</div>

					<div>
						<label for="cfg-max-fare" class="text-xs font-semibold text-slate-700 mb-1.5 block">
							{i18n.isBangla ? 'সর্বোচ্চ ফেয়ার ক্যাপ (৳, ঐচ্ছিক)' : 'Max Fare Cap (BDT, Optional)'}
						</label>
						<Input id="cfg-max-fare" type="number" bind:value={form.max_fare_bdt} min={0} step={1} placeholder={i18n.isBangla ? 'সীমাহীন' : 'No cap'} class="rounded-xl border-slate-200/80" />
					</div>

					<div class="grid grid-cols-3 gap-2">
						<div>
							<label for="cfg-rain" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{i18n.isBangla ? 'বৃষ্টি' : 'Rain'}
							</label>
							<Input id="cfg-rain" type="number" bind:value={form.rain_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
						<div>
							<label for="cfg-night" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{i18n.isBangla ? 'রাত' : 'Night'}
							</label>
							<Input id="cfg-night" type="number" bind:value={form.night_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
						<div>
							<label for="cfg-peak" class="text-[11px] font-semibold text-slate-600 mb-1.5 block">
								{i18n.isBangla ? 'পিক' : 'Peak'}
							</label>
							<Input id="cfg-peak" type="number" bind:value={form.peak_multiplier} min={1} max={5} step={0.05} class="rounded-xl border-slate-200/80 px-2 text-xs" />
						</div>
					</div>
				</div>

				<div class="flex gap-2 pt-2">
					<Button onclick={saveConfig} disabled={saving} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs h-9 px-4">
						<Save class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'সংরক্ষণ করুন' : 'Save Config'}
					</Button>
					<Button variant="outline" onclick={resetForm} class="rounded-xl border-slate-200/80 text-xs h-9 px-4">
						<X class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'বাতিল' : 'Cancel'}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Pricing Rules Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardContent class="p-0">
			{#if loading}
				<div class="flex items-center justify-center py-14">
					<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
				</div>
			{:else if configs.length === 0}
				<div class="text-center py-14 px-6">
					<div class="w-12 h-12 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Sliders class="w-6 h-6" />
					</div>
					<h3 class="text-sm font-bold text-slate-700">
						{i18n.isBangla ? 'কোনো প্রাইসিং কনফিগ নেই' : 'No Pricing Configs Configured'}
					</h3>
					<p class="text-xs text-slate-400 mt-1">
						{i18n.isBangla
							? 'কোনো কনফিগ না থাকলে ডিফল্ট ৳৩০ ডেলিভারি ফি ও ৳৫ সার্ভিস ফি প্রযোজ্য হয়।'
							: 'When no active config is set, checkout defaults to ৳30 delivery fee and ৳5 service fee.'}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<Table.Root>
						<Table.Header class="bg-slate-50/80 border-b border-slate-100">
							<Table.Row>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'কনফিগ ও জোন' : 'Config & Zone'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'ধরন' : 'Type'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'বেস' : 'Base'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? '/কি.মি. · /মি.' : '/km · /min'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'মিন / ম্যাক্স' : 'Min / Max'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'মাল্টিপ্লায়ার' : 'Multipliers'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600">{i18n.isBangla ? 'স্ট্যাটাস' : 'Status'}</Table.Head>
								<Table.Head class="text-xs font-bold text-slate-600 text-right">{i18n.isBangla ? 'অ্যাকশন' : 'Actions'}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body>
							{#each configs as c}
								<Table.Row class="hover:bg-slate-50/50">
									<Table.Cell>
										<div class="font-bold text-xs text-slate-900">{c.name}</div>
										<div class="text-[11px] text-slate-400 mt-0.5 inline-flex items-center gap-1">
											<MapPin class="w-3 h-3" />
											<span>{c.zone_name || (i18n.isBangla ? 'গ্লোবাল' : 'Global')}</span>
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
													{i18n.isBangla ? 'সক্রিয়' : 'Active'}
												</Badge>
											{:else}
												<Badge variant="outline" class="border-slate-200 text-slate-500 text-[11px]">
													{i18n.isBangla ? 'নিষ্ক্রিয়' : 'Inactive'}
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
				<span>{i18n.isBangla ? 'লাইভ ডেলিভারি ফেয়ার সিমুলেটর' : 'Live Delivery Fare Simulator'}</span>
			</CardTitle>
		</CardHeader>
		<CardContent class="pt-5">
			<div class="grid grid-cols-1 md:grid-cols-4 gap-4 items-end">
				<div>
					<label for="sim-km" class="text-xs font-semibold text-slate-600 mb-1.5 block">
						{i18n.isBangla ? 'দূরত্ব (কি.মি.)' : 'Distance (km)'}
					</label>
					<Input id="sim-km" type="number" bind:value={simDistanceKm} min={0} max={50} step={0.5} class="rounded-xl border-slate-200/80" />
				</div>
				<div>
					<label for="sim-min" class="text-xs font-semibold text-slate-600 mb-1.5 block">
						{i18n.isBangla ? 'সময় (মিনিট)' : 'Duration (min)'}
					</label>
					<Input id="sim-min" type="number" bind:value={simDurationMin} min={0} max={180} step={1} class="rounded-xl border-slate-200/80" />
				</div>
				<div class="flex flex-wrap gap-3 pb-2">
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simRain} class="rounded border-slate-300" />
						<span>{i18n.isBangla ? 'বৃষ্টি' : 'Rain'}</span>
					</label>
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simNight} class="rounded border-slate-300" />
						<span>{i18n.isBangla ? 'রাত' : 'Night'}</span>
					</label>
					<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 cursor-pointer">
						<input type="checkbox" bind:checked={simPeak} class="rounded border-slate-300" />
						<span>{i18n.isBangla ? 'পিক' : 'Peak'}</span>
					</label>
				</div>
				<div class="p-3.5 rounded-xl bg-violet-50/70 border border-violet-200/70 text-right">
					<div class="text-[11px] font-semibold text-slate-500">{i18n.isBangla ? 'আনুমানিক ডেলিভারি ফি' : 'Estimated Delivery Fee'}</div>
					<div class="text-2xl font-black text-[#5B4DFF] font-mono mt-0.5">{formatPrice(simulatedFareBDT)}</div>
				</div>
			</div>
		</CardContent>
	</Card>
</div>
