<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import AddressSearch from '$lib/components/shared/address-search.svelte';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Package, MapPin, Send, Truck, ShieldAlert } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	let form = $state({
		sender_name: auth.user?.full_name || '',
		sender_phone: auth.user?.phone || '',
		pickup_address: '',
		pickup_lat: userLocation.lat,
		pickup_lng: userLocation.lng,
		receiver_name: '',
		receiver_phone: '',
		dropoff_address: '',
		dropoff_lat: userLocation.lat + 0.015,
		dropoff_lng: userLocation.lng + 0.015,
		parcel_category: 'document',
		weight_kg: 1.0,
		cod_amount_bdt: 0,
		is_fragile: false,
		payment_method: 'cod',
		notes: ''
	});

	let pinMode = $state<'pickup' | 'dropoff'>('pickup');
	let submitting = $state(false);
	let parcels = $state<any[]>([]);

	let estimatedFee = $derived.by(() => {
		const dLat = (form.dropoff_lat - form.pickup_lat) * 111;
		const dLng = (form.dropoff_lng - form.pickup_lng) * 101;
		const dist = Math.sqrt(dLat * dLat + dLng * dLng);
		const extraDist = Math.max(0, dist - 3) * 8;
		return Math.round(Math.max(60, 60 + extraDist + Math.max(0, form.weight_kg - 1) * 20)) + (form.is_fragile ? 30 : 0);
	});

	let markers = $derived<MapMarker[]>([
		{ id: 'pickup', lat: form.pickup_lat, lng: form.pickup_lng, kind: 'restaurant', label: t('otype_pickup') },
		{ id: 'drop', lat: form.dropoff_lat, lng: form.dropoff_lng, kind: 'customer', label: t('dropoff_155') }
	]);

	function handleMapClick(lat: number, lng: number) {
		if (pinMode === 'pickup') {
			form.pickup_lat = lat;
			form.pickup_lng = lng;
			toast.info(t('ui_pickup_pin_set', { p0: lat.toFixed(4), p1: lng.toFixed(4) }));
		} else {
			form.dropoff_lat = lat;
			form.dropoff_lng = lng;
			toast.info(t('ui_drop_off_pin_set', { p0: lat.toFixed(4), p1: lng.toFixed(4) }));
		}
	}

	async function loadMyParcels() {
		if (!auth.isLoggedIn) return;
		try {
			const res = await api.get<any[]>('/verticals/parcels');
			if (res.success && Array.isArray(res.data)) parcels = res.data;
		} catch {
			// ignore
		}
	}

	async function bookParcel() {
		if (!form.sender_phone.trim()) {
			toast.error(t('please_enter_sender_phone_number'));
			return;
		}
		if (!form.receiver_name.trim() || !form.receiver_phone.trim()) {
			toast.error(t('please_enter_receiver_name_and_phone_number'));
			return;
		}
		submitting = true;
		try {
			const res = await api.post<{ id: string; tracking_code: string }>('/verticals/parcels', form);
			if (res.success && res.data) {
				toast.success(t('ui_parcel_booked_tracking_code', { p0: res.data.tracking_code }));
				goto(`/parcel/track/${res.data.tracking_code}`);
			} else {
				toast.error(res.error || (t('booking_failed')));
			}
		} finally {
			submitting = false;
		}
	}

	onMount(loadMyParcels);
</script>

<svelte:head>
	<title>{t('kazi_parcel_courier_kazi_superapp')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-8">
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3F2D] to-[#062218] border border-[#00EB79]/25 text-white p-6 sm:p-8 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2">
			<Truck class="w-3.5 h-3.5 mr-1" /> {t('sameday_express_parcel')}
		</Badge>
		<h1 class="text-2xl sm:text-3xl font-black">
			{t('kazi_parcel_safe_pickup_delivery')}
		</h1>
		<p class="text-xs sm:text-sm text-white/90 mt-1">
			{t('send_documents_gadgets_gifts_or_urgent_packages_in')}
		</p>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
		<div class="lg:col-span-7 space-y-4">
			<Card class="rounded-3xl border-slate-200/80 dark:border-white/10">
				<CardHeader class="border-b border-slate-100 dark:border-white/10 pb-3 flex flex-row items-center justify-between">
					<CardTitle class="text-sm font-bold flex items-center gap-2">
						<MapPin class="w-4 h-4 text-[#00EB79]" />
						{t('pin_pickup_dropoff_on_map')}
					</CardTitle>
					<div class="flex gap-1.5">
						<button type="button" onclick={() => (pinMode = 'pickup')} class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer {pinMode === 'pickup' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300'}">
							{t('pickup_pin')}
						</button>
						<button type="button" onclick={() => (pinMode = 'dropoff')} class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer {pinMode === 'dropoff' ? 'bg-emerald-600 text-white' : 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300'}">
							{t('dropoff_pin')}
						</button>
					</div>
				</CardHeader>
				<CardContent class="p-3">
					<LeafletMap center={[form.pickup_lat, form.pickup_lng]} zoom={12} {markers} polyline={[[form.pickup_lat, form.pickup_lng], [form.dropoff_lat, form.dropoff_lng]]} height="h-72" onMapClick={handleMapClick} />
				</CardContent>
			</Card>

			{#if parcels.length > 0}
				<Card class="rounded-3xl border-slate-200/80 dark:border-white/10">
					<CardHeader class="pb-2">
						<CardTitle class="text-sm font-bold">{t('your_recent_parcels')}</CardTitle>
					</CardHeader>
					<CardContent class="space-y-2">
						{#each parcels.slice(0, 5) as p}
							<a href="/parcel/track/{p.tracking_code}" class="flex items-center justify-between p-3 rounded-xl bg-slate-50 dark:bg-white/5 hover:bg-emerald-50 dark:hover:bg-white/10 border border-slate-200/70 dark:border-white/10 text-xs">
								<div>
									<span class="font-mono font-black text-[#00EB79]">{p.tracking_code}</span>
									<span class="text-slate-600 dark:text-slate-300 ml-2">→ {p.receiver_name} ({p.dropoff_address})</span>
								</div>
								<Badge class="bg-[#00EB79]/15 text-[#00EB79] text-[10px]">{p.status}</Badge>
							</a>
						{/each}
					</CardContent>
				</Card>
			{/if}
		</div>

		<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-white/10">
			<CardHeader class="border-b border-slate-100 dark:border-white/10 pb-3">
				<CardTitle class="text-sm font-bold flex items-center gap-2">
					<Package class="w-4 h-4 text-[#00EB79]" />
					{t('parcel_booking_details')}
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3 text-xs">
				<div class="grid grid-cols-2 gap-2">
					<input bind:value={form.sender_name} placeholder={t('sender_name')} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.sender_phone} placeholder={`${t('sender_phone')} (${getCountryPlaceholders(country.code, country.current).phone})`} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<AddressSearch
					bind:value={form.pickup_address}
					countryCode={country.code}
					biasLat={form.pickup_lat}
					biasLng={form.pickup_lng}
					placeholder={t('pickup_address_156')}
					onselect={(p) => {
						form.pickup_address = p.display_name;
						form.pickup_lat = p.lat;
						form.pickup_lng = p.lng;
					}}
					inputClass="w-full h-10 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-sm"
				/>
				<div class="grid grid-cols-2 gap-2 pt-2 border-t border-slate-100 dark:border-white/10">
					<input bind:value={form.receiver_name} placeholder={t('receiver_name')} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.receiver_phone} placeholder={`${t('receiver_phone')} (${getCountryPlaceholders(country.code, country.current).phone})`} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<AddressSearch
					bind:value={form.dropoff_address}
					countryCode={country.code}
					biasLat={form.dropoff_lat}
					biasLng={form.dropoff_lng}
					placeholder={t('dropoff_address_157')}
					onselect={(p) => {
						form.dropoff_address = p.display_name;
						form.dropoff_lat = p.lat;
						form.dropoff_lng = p.lng;
					}}
					inputClass="w-full h-10 pl-8 pr-8 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-sm"
				/>
				<div class="grid grid-cols-2 gap-2">
					<select bind:value={form.parcel_category} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900">
						<option value="document">{t('document')}</option>
						<option value="electronics">{t('electronics')}</option>
						<option value="clothing">{t('clothing')}</option>
						<option value="food">{t('home_food')}</option>
						<option value="medicine">{t('medicine')}</option>
						<option value="fragile">{t('fragile_item')}</option>
					</select>
					<input type="number" step="0.5" min="0.5" max="20" bind:value={form.weight_kg} placeholder={t('weight_kg')} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<div class="grid grid-cols-2 gap-2">
					<input type="number" min="0" step="10" bind:value={form.cod_amount_bdt} placeholder={getCountryPlaceholders(country.code, country.current).codLabel} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.notes} placeholder={t('special_notes_optional')} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<label class="flex items-center gap-2 p-2.5 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800/50 cursor-pointer">
					<input type="checkbox" bind:checked={form.is_fragile} />
					<ShieldAlert class="w-4 h-4 text-amber-600" />
					<span class="font-bold text-amber-900 dark:text-amber-200">
						{t('ui_fragile_item_extra_care_30')}
					</span>
				</label>
				<div class="p-4 rounded-2xl bg-emerald-50 dark:bg-[#0B3828]/60 border border-emerald-200 dark:border-[#00EB79]/25 flex items-center justify-between">
					<div>
						<span class="font-bold text-slate-700 dark:text-white block">{t('estimated_delivery_fee')}</span>
						<span class="text-[10px] text-slate-500 dark:text-slate-400">{t('includes_pickup_pin_delivery_otp_protection')}</span>
					</div>
					<span class="text-xl font-black text-emerald-700 dark:text-[#00EB79] font-mono">{formatPrice(estimatedFee)}</span>
				</div>
				<Button onclick={bookParcel} disabled={submitting} class="w-full h-11 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-sm cursor-pointer">
					<Send class="w-4 h-4 mr-1.5" />
					{submitting ? (t('booking_158')) : (t('book_parcel_now'))}
				</Button>
			</CardContent>
		</Card>
	</div>
</div>
