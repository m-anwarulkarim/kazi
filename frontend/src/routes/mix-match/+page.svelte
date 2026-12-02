<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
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
		const lat = userLocation.lat || 23.8103;
		const lng = userLocation.lng || 90.4125;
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
			toast.error(isBn ? 'দোকানের ঠিকানা লিখুন' : 'Enter shop address first');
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
				toast.success(isBn ? 'Google ম্যাপ পিন সেট হয়েছে' : 'Location pinned for driver navigation');
			} else {
				toast.error(isBn ? 'লোকেশন পাওয়া যায়নি' : 'Could not locate address');
			}
		} catch {
			toast.error(isBn ? 'লোকেশন খোঁজা ব্যর্থ হয়েছে' : 'Location lookup failed');
		}
	}

	async function submitMixMatch() {
		if (!auth.isLoggedIn) {
			toast.error(isBn ? 'অর্ডার করতে আগে লগইন করুন' : 'Please log in to place a Mix & Match order');
			goto('/login');
			return;
		}
		if (!deliveryAddress.trim()) {
			toast.error(isBn ? 'ডেলিভারি ঠিকানা দিন' : 'Please enter your delivery address');
			return;
		}
		const validStops = stops.filter((s) => s.items_text.trim().length > 0 && (s.merchant_id || s.shop_name.trim()));
		if (validStops.length === 0) {
			toast.error(isBn ? 'কমপক্ষে একটি দোকান ও আইটেম যোগ করুন' : 'Add at least one shop and item list');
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

			// Send as a parcel/errand multi-stop request so driver receives chained Google Maps stops
			const res = await api.post<{ id?: string; tracking_code?: string }>('/logistics/parcels', {
				pickup_address: validStops[0].address || deliveryAddress.trim(),
				pickup_lat: validStops[0].lat || deliveryLat || 23.8103,
				pickup_lng: validStops[0].lng || deliveryLng || 90.4125,
				dropoff_address: deliveryAddress.trim(),
				dropoff_lat: deliveryLat || 23.8103,
				dropoff_lng: deliveryLng || 90.4125,
				package_description: `Mix & Match Multi-Stop (${validStops.length} shops): ${stopNotes}`,
				recipient_name: auth.user?.full_name || 'Customer',
				recipient_phone: auth.user?.phone || '+8801700000000',
				payment_method: 'cod'
			});

			if (res.success) {
				toast.success(isBn ? 'মিক্স অ্যান্ড ম্যাচ অর্ডার পাঠানো হয়েছে!' : 'Mix & Match order submitted!');
				await goto('/orders');
			} else {
				toast.error(res.error || (isBn ? 'অর্ডার পাঠানো যায়নি' : 'Failed to submit Mix & Match order'));
			}
		} catch {
			toast.error(isBn ? 'সার্ভারে সংযোগ করা যায়নি' : 'Could not connect to server');
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'মিক্স অ্যান্ড ম্যাচ অর্ডার | KAZI' : 'Mix & Match Multi-Shop Order | KAZI'}</title>
</svelte:head>

<div class="max-w-4xl mx-auto px-4 py-8 space-y-6">
	<div class="flex items-center gap-3">
		<button type="button" onclick={() => goto('/')} class="w-9 h-9 rounded-xl bg-slate-100 hover:bg-slate-200 flex items-center justify-center cursor-pointer">
			<ArrowLeft class="w-4 h-4" />
		</button>
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<ShoppingBag class="w-6 h-6 text-[#5B4DFF]" />
				<span>{isBn ? 'মিক্স অ্যান্ড ম্যাচ (এক অর্ডারে সব দোকান)' : 'Mix & Match Multi-Shop Order'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn
					? 'গ্রোসারি, ফার্মেসি, ফাস্ট ফুড বা পাড়ার যেকোনো দোকান মিলিয়ে এক অর্ডারে নিন — ড্রাইভার Google Maps-এ ঘুরে এনে দেবে।'
					: 'Combine grocery, pharmacy, fast food, or unregistered local stops in one chained delivery.'}
			</p>
		</div>
	</div>

	<div class="flex flex-wrap gap-2">
		<Button variant="outline" size="sm" onclick={() => addStop('registered')} class="rounded-xl text-xs font-bold cursor-pointer">
			<Store class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
			{isBn ? '+ রেজিস্টার্ড দোকান যোগ করুন' : '+ Add Registered Shop'}
		</Button>
		<Button variant="outline" size="sm" onclick={() => addStop('unregistered')} class="rounded-xl text-xs font-bold cursor-pointer">
			<Navigation class="w-3.5 h-3.5 mr-1.5 text-indigo-600" />
			{isBn ? '+ আনরেজিস্টার্ড দোকান (Google Maps)' : '+ Add Unregistered Shop (Google Maps)'}
		</Button>
	</div>

	<div class="space-y-4">
		{#each stops as stop, idx (stop.id)}
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-5 space-y-3">
					<div class="flex items-center justify-between">
						<span class="text-xs font-black uppercase tracking-wider text-[#5B4DFF]">
							{isBn ? `স্টপ #${idx + 1}` : `Stop #${idx + 1}`} · {stop.kind === 'registered' ? (isBn ? 'রেজিস্টার্ড স্টোর' : 'Registered Store') : (isBn ? 'লোকাল স্টপ (Google Maps)' : 'Local Stop (Google Maps)')}
						</span>
						{#if stops.length > 1}
							<button type="button" onclick={() => removeStop(stop.id)} class="text-rose-600 hover:bg-rose-50 p-1.5 rounded-lg cursor-pointer">
								<Trash2 class="w-4 h-4" />
							</button>
						{/if}
					</div>

					{#if stop.kind === 'registered'}
						<div>
							<label class="text-xs font-bold text-slate-700 block mb-1">{isBn ? 'কাছাকাছি রেজিস্টার্ড দোকান বাছুন' : 'Choose Nearby Registered Store'}</label>
							<select
								value={stop.merchant_id}
								onchange={(e) => onSelectMerchant(stop.id, (e.target as HTMLSelectElement).value)}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs font-semibold"
							>
								<option value="">{loadingStores ? 'Loading nearby stores...' : (isBn ? '-- দোকান সিলেক্ট করুন --' : '-- Select a store --')}</option>
								{#each nearbyStores as m (m.id)}
									<option value={m.id}>{m.business_name} ({m.business_type}) {m.distance_km ? `· ${m.distance_km.toFixed(1)} km` : ''}</option>
								{/each}
							</select>
						</div>
					{:else}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
							<div>
								<label class="text-xs font-bold text-slate-700 block mb-1">{isBn ? 'দোকানের নাম' : 'Shop Name'}</label>
								<input bind:value={stop.shop_name} placeholder="e.g. Corner Pound Shop / Local Pharmacy" class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
							</div>
							<div>
								<label class="text-xs font-bold text-slate-700 block mb-1">{isBn ? 'দোকানের ঠিকানা (ড্রাইভারের ম্যাপের জন্য)' : 'Shop Address (for Driver Navigation)'}</label>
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
							<label class="text-xs font-bold text-slate-700 block mb-1">{isBn ? 'কী কী লাগবে?' : 'Items Needed'}</label>
							<input bind:value={stop.items_text} placeholder={isBn ? 'যেমন: দুধ ১ লিটার, চিনি ১ কেজি, প্যারাসিটামল ২ পাতা' : 'e.g. 1L Milk, Paracetamol, Fast food'} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
						</div>
						<div>
							<label class="text-xs font-bold text-slate-700 block mb-1">{isBn ? 'আনুমানিক বাজেট' : 'Est. Budget'}</label>
							<input bind:value={stop.estimated_budget} placeholder="e.g. 500 / £15" class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs font-mono" />
						</div>
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>

	<Card class="rounded-2xl border-slate-200/80 shadow-xs">
		<CardContent class="p-5 space-y-3">
			<label class="text-xs font-bold text-slate-700 block">{isBn ? 'আপনার ডেলিভারি ঠিকানা *' : 'Your Delivery Address *'}</label>
			<input bind:value={deliveryAddress} placeholder={isBn ? 'বাসা/অফিসের পূর্ণ ঠিকানা লিখুন' : 'Enter full delivery address'} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-xs" />
			<div class="flex justify-end pt-2">
				<Button onclick={submitMixMatch} disabled={submitting} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold h-10 px-6 cursor-pointer">
					{#if submitting}<Loader2 class="w-4 h-4 animate-spin mr-1.5" />{/if}
					{isBn ? 'মিক্স অ্যান্ড ম্যাচ অর্ডার কনফার্ম করুন' : 'Place Mix & Match Order'}
				</Button>
			</div>
		</CardContent>
	</Card>
</div>
