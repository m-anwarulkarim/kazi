<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { getMapDefaults } from '$lib/utils/formatters';
	import { formatDistanceLabel } from '$lib/utils/delivery-eta';
	import { auth } from '$lib/stores/auth.svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { ShoppingBag, MapPin, Plus, Trash2, Navigation, Store, Loader2, ArrowLeft } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface NearbyStore {
		id: string;
		business_name: string;
		business_type: string;
		full_address?: string;
		distance_km?: number;
	}

	interface MixStop {
		id: string;
		kind: 'registered' | 'unregistered';
		merchant_id?: string;
		shop_name: string;
		address: string;
		lat?: number;
		lng?: number;
		items_text: string;
		estimated_budget: string;
	}

	let nearbyStores = $state<NearbyStore[]>([]);
	let loadingStores = $state(false);
	let stops = $state<MixStop[]>([
		{
			id: 'stop_1',
			kind: 'registered',
			merchant_id: '',
			shop_name: '',
			address: '',
			items_text: '',
			estimated_budget: ''
		}
	]);
	let deliveryAddress = $state('');
	let deliveryLat = $state<number | null>(null);
	let deliveryLng = $state<number | null>(null);
	let submitting = $state(false);

	onMount(async () => {
		const fallback = getMapDefaults(country.current);
		const lat = userLocation.lat || fallback.lat;
		const lng = userLocation.lng || fallback.lng;
		deliveryLat = lat;
		deliveryLng = lng;
		deliveryAddress = userLocation.address || '';
		loadingStores = true;
		try {
			const res = await api.get<NearbyStore[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&limit=30`);
			if (res.success && Array.isArray(res.data)) {
				nearbyStores = res.data;
			}
		} catch {
			// ignore
		} finally {
			loadingStores = false;
		}
	});

	function addStop(kind: 'registered' | 'unregistered') {
		stops = [
			...stops,
			{
				id: `stop_${Date.now()}`,
				kind,
				merchant_id: '',
				shop_name: '',
				address: '',
				items_text: '',
				estimated_budget: ''
			}
		];
	}

	function removeStop(id: string) {
		if (stops.length <= 1) return;
		stops = stops.filter((s) => s.id !== id);
	}

	function onSelectMerchant(stopId: string, merchantId: string) {
		const st = nearbyStores.find((m) => m.id === merchantId);
		stops = stops.map((s) =>
			s.id === stopId
				? {
						...s,
						merchant_id: merchantId,
						shop_name: st?.business_name || '',
						address: st?.full_address || ''
					}
				: s
		);
	}

	async function lookupStopAddress(stopId: string) {
		const target = stops.find((s) => s.id === stopId);
		if (!target || target.address.trim().length < 2) {
			toast.error(t('ui_enter_shop_address_first'));
			return;
		}
		try {
			const res = await api.get<Array<{ display_name: string; lat: number; lng: number }>>(
				`/logistics/geocode?q=${encodeURIComponent(target.address.trim())}`
			);
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				const top = res.data[0];
				stops = stops.map((s) =>
					s.id === stopId ? { ...s, lat: Number(top.lat), lng: Number(top.lng), address: top.display_name } : s
				);
				toast.success(t('ui_location_pinned_for_driver_navigation'));
			} else {
				toast.error(t('ui_could_not_locate_address'));
			}
		} catch {
			toast.error(t('ui_location_lookup_failed'));
		}
	}

	async function submitMixMatch() {
		if (!auth.isLoggedIn) {
			toast.error(t('ui_please_log_in_to_place_a_mix_match_order'));
			goto('/login');
			return;
		}
		if (!deliveryAddress.trim()) {
			toast.error(t('ui_please_enter_your_delivery_address_2'));
			return;
		}
		const validStops = stops.filter((s) => s.items_text.trim().length > 0 && (s.merchant_id || s.shop_name.trim()));
		if (validStops.length === 0) {
			toast.error(t('ui_add_at_least_one_shop_and_item_list'));
			return;
		}

		submitting = true;
		try {
			const stopNotes = validStops
				.map((s, idx) => {
					const nav = s.lat && s.lng ? ` | Maps: https://maps.google.com/?q=${s.lat},${s.lng}` : '';
					const tag = s.kind === 'registered' ? 'Registered Shop' : 'Unregistered Local Stop';
					return `Stop ${idx + 1} [${tag}] ${s.shop_name} (${s.address})${nav}: ${s.items_text} (Est: ${s.estimated_budget || 'N/A'})`;
				})
				.join(' || ');

			const fallbackCenter = getMapDefaults(country.current);
			// Send as a parcel/errand multi-stop request so driver receives chained Google Maps stops
			const res = await api.post<{ id?: string; tracking_code?: string }>('/logistics/parcels', {
				pickup_address: validStops[0].address || deliveryAddress.trim(),
				pickup_lat: validStops[0].lat || deliveryLat || fallbackCenter.lat,
				pickup_lng: validStops[0].lng || deliveryLng || fallbackCenter.lng,
				dropoff_address: deliveryAddress.trim(),
				dropoff_lat: deliveryLat || fallbackCenter.lat,
				dropoff_lng: deliveryLng || fallbackCenter.lng,
				package_description: `Mix & Match Multi-Stop (${validStops.length} shops): ${stopNotes}`,
				recipient_name: auth.user?.full_name || 'Customer',
				recipient_phone: auth.user?.phone || '',
				payment_method: 'cod'
			});

			if (res.success) {
				toast.success(t('ui_mix_match_order_submitted'));
				await goto('/orders');
			} else {
				toast.error(res.error || (t('ui_failed_to_submit_mix_match_order')));
			}
		} catch {
			toast.error(t('ui_could_not_connect_to_server'));
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{t('ui_mix_match_multi_shop_order_kazi')}</title>
</svelte:head>

<div class="max-w-4xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center gap-3">
		<button type="button" onclick={() => goto('/')} class="w-9 h-9 rounded-xl bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer">
			<ArrowLeft class="w-4 h-4" />
		</button>
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<ShoppingBag class="w-6 h-6 text-[#5B4DFF]" />
				<span>{t('ui_mix_match_multi_shop_order')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{t('ui_combine_grocery_pharmacy_fast_food_or_unre')}
			</p>
		</div>
	</div>

	<div class="flex flex-wrap gap-2">
		<Button variant="outline" size="sm" onclick={() => addStop('registered')} class="rounded-xl text-xs font-bold cursor-pointer">
			<Store class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
			{t('ui_add_registered_shop')}
		</Button>
		<Button variant="outline" size="sm" onclick={() => addStop('unregistered')} class="rounded-xl text-xs font-bold cursor-pointer">
			<Navigation class="w-3.5 h-3.5 mr-1.5 text-indigo-600" />
			{t('ui_add_unregistered_shop_google_maps')}
		</Button>
	</div>

	<div class="space-y-4">
		{#each stops as stop, idx (stop.id)}
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-5 space-y-3">
					<div class="flex items-center justify-between">
						<span class="text-xs font-black uppercase tracking-wider text-[#5B4DFF]">
							{t('ui_stop', { p0: idx + 1 })} · {stop.kind === 'registered' ? (t('ui_registered_store')) : (t('ui_local_stop_google_maps'))}
						</span>
						{#if stops.length > 1}
							<button type="button" onclick={() => removeStop(stop.id)} class="text-rose-600 hover:bg-rose-50 p-1.5 rounded-lg cursor-pointer">
								<Trash2 class="w-4 h-4" />
							</button>
						{/if}
					</div>

					{#if stop.kind === 'registered'}
						<div>
							<label class="text-xs font-bold text-slate-700 block mb-1">{t('ui_choose_nearby_registered_store')}</label>
							<select
								value={stop.merchant_id}
								onchange={(e) => onSelectMerchant(stop.id, (e.target as HTMLSelectElement).value)}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold"
							>
								<option value="">{loadingStores ? 'Loading nearby stores...' : (t('ui_select_a_store_2'))}</option>
								{#each nearbyStores as m (m.id)}
									<option value={m.id}>{m.business_name} ({m.business_type}) {m.distance_km ? `· ${formatDistanceLabel(m.distance_km)}` : ''}</option>
								{/each}
							</select>
						</div>
					{:else}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div>
								<label class="text-xs font-bold text-slate-700 block mb-1">{t('ui_shop_name')}</label>
								<input bind:value={stop.shop_name} placeholder={getCountryPlaceholders(country.code, country.current).shopExample} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
							</div>
							<div>
								<label class="text-xs font-bold text-slate-700 block mb-1">{t('ui_shop_address_for_driver_navigation')}</label>
								<div class="flex gap-1.5">
									<input bind:value={stop.address} placeholder="Street / Area / Postcode" class="flex-1 h-10 px-3 rounded-xl border border-slate-200 text-xs" />
									<Button type="button" variant="outline" size="sm" onclick={() => lookupStopAddress(stop.id)} class="h-10 rounded-xl text-xs font-bold cursor-pointer">
										<MapPin class="w-3.5 h-3.5" />
									</Button>
								</div>
							</div>
						</div>
					{/if}

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
						<div class="sm:col-span-2">
							<label class="text-xs font-bold text-slate-700 block mb-1">{t('ui_items_needed')}</label>
							<input bind:value={stop.items_text} placeholder={t('ui_e_g_1l_milk_paracetamol_fast_food')} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
						</div>
						<div>
							<label class="text-xs font-bold text-slate-700 block mb-1">{t('ui_est_budget')}</label>
							<input bind:value={stop.estimated_budget} placeholder={getCountryPlaceholders(country.code, country.current).budgetExample} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs font-mono" />
						</div>
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>

	<Card class="rounded-2xl border-slate-200/80 shadow-xs">
		<CardContent class="p-5 space-y-3">
			<label class="text-xs font-bold text-slate-700 block">{t('ui_your_delivery_address')}</label>
			<input bind:value={deliveryAddress} placeholder={t('ui_enter_full_delivery_address')} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
			<div class="flex justify-end pt-2">
				<Button onclick={submitMixMatch} disabled={submitting} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold h-10 px-6 cursor-pointer">
					{#if submitting}<Loader2 class="w-4 h-4 animate-spin mr-1.5" />{/if}
					{t('ui_place_mix_match_order')}
				</Button>
			</div>
		</CardContent>
	</Card>
</div>
