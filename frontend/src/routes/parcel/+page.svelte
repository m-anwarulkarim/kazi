<script lang="ts">
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice } from '$lib/i18n/index.svelte.js';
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
		pickup_address: 'Dhanmondi 27, Dhaka',
		pickup_lat: userLocation.lat,
		pickup_lng: userLocation.lng,
		receiver_name: '',
		receiver_phone: '',
		dropoff_address: 'Gulshan 2, Dhaka',
		dropoff_lat: 23.7925,
		dropoff_lng: 90.4078,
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
		{ id: 'pickup', lat: form.pickup_lat, lng: form.pickup_lng, kind: 'restaurant', label: isBn ? 'পিকআপ' : 'Pickup' },
		{ id: 'drop', lat: form.dropoff_lat, lng: form.dropoff_lng, kind: 'customer', label: isBn ? 'ড্রপ-অফ' : 'Drop-off' }
	]);

	function handleMapClick(lat: number, lng: number) {
		if (pinMode === 'pickup') {
			form.pickup_lat = lat;
			form.pickup_lng = lng;
			toast.info(isBn ? `পিকআপ পিন সেট হয়েছে (${lat.toFixed(4)}, ${lng.toFixed(4)})` : `Pickup pin set (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
		} else {
			form.dropoff_lat = lat;
			form.dropoff_lng = lng;
			toast.info(isBn ? `ড্রপ-অফ পিন সেট হয়েছে (${lat.toFixed(4)}, ${lng.toFixed(4)})` : `Drop-off pin set (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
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
			toast.error(isBn ? 'প্রেরকের মোবাইল নম্বর দিন' : 'Please enter sender phone number');
			return;
		}
		if (!form.receiver_name.trim() || !form.receiver_phone.trim()) {
			toast.error(isBn ? 'প্রাপকের নাম ও ফোন নম্বর দিন' : 'Please enter receiver name and phone number');
			return;
		}
		submitting = true;
		try {
			const res = await api.post<{ id: string; tracking_code: string }>('/verticals/parcels', form);
			if (res.success && res.data) {
				toast.success(isBn ? `পার্সেল বুকিং সফল! ট্র্যাকিং কোড: ${res.data.tracking_code}` : `Parcel booked! Tracking code: ${res.data.tracking_code}`);
				goto(`/parcel/track/${res.data.tracking_code}`);
			} else {
				toast.error(res.error || (isBn ? 'বুকিং ব্যর্থ হয়েছে' : 'Booking failed'));
			}
		} finally {
			submitting = false;
		}
	}

	onMount(loadMyParcels);
</script>

<svelte:head>
	<title>{isBn ? 'কাজী পার্সেল ও কুরিয়ার | KAZI SuperApp' : 'KAZI Parcel & Courier | KAZI SuperApp'}</title>
</svelte:head>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-8">
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3F2D] to-[#062218] border border-[#00EB79]/25 text-white p-6 sm:p-8 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2">
			<Truck class="w-3.5 h-3.5 mr-1" /> {isBn ? 'সেম-ডে এক্সপ্রেস পার্সেল' : 'Same-Day Express Parcel'}
		</Badge>
		<h1 class="text-2xl sm:text-3xl font-black">
			{isBn ? 'কাজী পার্সেল — নিরাপদ পিকআপ ও ডেলিভারি' : 'KAZI Parcel — Safe Pickup & Delivery'}
		</h1>
		<p class="text-xs sm:text-sm text-white/90 mt-1">
			{isBn
				? 'ডকুমেন্ট, গ্যাজেট, গিফট বা জরুরি পণ্য ম্যাপ পিন করে ৬০ মিনিটে পাঠান'
				: 'Send documents, gadgets, gifts, or urgent packages in 60 minutes with live map pinning'}
		</p>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
		<div class="lg:col-span-7 space-y-4">
			<Card class="rounded-3xl border-slate-200/80 dark:border-white/10">
				<CardHeader class="border-b border-slate-100 dark:border-white/10 pb-3 flex flex-row items-center justify-between">
					<CardTitle class="text-sm font-bold flex items-center gap-2">
						<MapPin class="w-4 h-4 text-[#00EB79]" />
						{isBn ? 'ম্যাপে পিকআপ ও ড্রপ-অফ পিন করুন' : 'Pin Pickup & Drop-off on Map'}
					</CardTitle>
					<div class="flex gap-1.5">
						<button type="button" onclick={() => (pinMode = 'pickup')} class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer {pinMode === 'pickup' ? 'bg-[#00EB79] text-[#04110D]' : 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300'}">
							{isBn ? 'পিকআপ পিন' : 'Pickup Pin'}
						</button>
						<button type="button" onclick={() => (pinMode = 'dropoff')} class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer {pinMode === 'dropoff' ? 'bg-emerald-600 text-white' : 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300'}">
							{isBn ? 'ড্রপ-অফ পিন' : 'Drop-off Pin'}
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
						<CardTitle class="text-sm font-bold">{isBn ? 'আপনার সাম্প্রতিক পার্সেলসমূহ' : 'Your Recent Parcels'}</CardTitle>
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
					{isBn ? 'পার্সেল বুকিং তথ্য' : 'Parcel Booking Details'}
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3 text-xs">
				<div class="grid grid-cols-2 gap-2">
					<input bind:value={form.sender_name} placeholder={isBn ? 'প্রেরকের নাম *' : 'Sender Name *'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.sender_phone} placeholder={isBn ? 'প্রেরকের ফোন *' : 'Sender Phone *'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<input bind:value={form.pickup_address} placeholder={isBn ? 'পিকআপ ঠিকানা *' : 'Pickup Address *'} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				<div class="grid grid-cols-2 gap-2 pt-2 border-t border-slate-100 dark:border-white/10">
					<input bind:value={form.receiver_name} placeholder={isBn ? 'প্রাপকের নাম *' : 'Receiver Name *'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.receiver_phone} placeholder={isBn ? 'প্রাপকের ফোন *' : 'Receiver Phone *'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<input bind:value={form.dropoff_address} placeholder={isBn ? 'ড্রপ-অফ ঠিকানা *' : 'Drop-off Address *'} class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				<div class="grid grid-cols-2 gap-2">
					<select bind:value={form.parcel_category} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900">
						<option value="document">{isBn ? 'ডকুমেন্ট' : 'Document'}</option>
						<option value="electronics">{isBn ? 'ইলেকট্রনিক্স' : 'Electronics'}</option>
						<option value="clothing">{isBn ? 'পোশাক' : 'Clothing'}</option>
						<option value="food">{isBn ? 'ঘরের খাবার' : 'Home Food'}</option>
						<option value="medicine">{isBn ? 'ওষুধ' : 'Medicine'}</option>
						<option value="fragile">{isBn ? 'ভঙ্গুর পণ্য' : 'Fragile Item'}</option>
					</select>
					<input type="number" step="0.5" min="0.5" max="20" bind:value={form.weight_kg} placeholder={isBn ? 'ওজন (কেজি)' : 'Weight (kg)'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<div class="grid grid-cols-2 gap-2">
					<input type="number" min="0" step="10" bind:value={form.cod_amount_bdt} placeholder={isBn ? 'ক্যাশ কালেকশন / COD (৳)' : 'COD Collection (৳)'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
					<input bind:value={form.notes} placeholder={isBn ? 'বিশেষ নির্দেশনা (ঐচ্ছিক)' : 'Special Notes (optional)'} class="h-10 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5" />
				</div>
				<label class="flex items-center gap-2 p-2.5 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-800/50 cursor-pointer">
					<input type="checkbox" bind:checked={form.is_fragile} />
					<ShieldAlert class="w-4 h-4 text-amber-600" />
					<span class="font-bold text-amber-900 dark:text-amber-200">
						{isBn ? 'ভঙ্গুর পণ্য — বিশেষ সুরক্ষা (+৳৩০)' : 'Fragile Item — Extra Care (+৳30)'}
					</span>
				</label>
				<div class="p-4 rounded-2xl bg-emerald-50 dark:bg-[#0B3828]/60 border border-emerald-200 dark:border-[#00EB79]/25 flex items-center justify-between">
					<div>
						<span class="font-bold text-slate-700 dark:text-white block">{isBn ? 'আনুমানিক ডেলিভারি চার্জ' : 'Estimated Delivery Fee'}</span>
						<span class="text-[10px] text-slate-500 dark:text-slate-400">{isBn ? 'পিকআপ PIN ও ডেলিভারি OTP সুরক্ষাসহ' : 'Includes Pickup PIN & Delivery OTP protection'}</span>
					</div>
					<span class="text-xl font-black text-emerald-700 dark:text-[#00EB79] font-mono">{formatPrice(estimatedFee)}</span>
				</div>
				<Button onclick={bookParcel} disabled={submitting} class="w-full h-11 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-sm cursor-pointer">
					<Send class="w-4 h-4 mr-1.5" />
					{submitting ? (isBn ? 'বুকিং হচ্ছে...' : 'Booking...') : (isBn ? 'পার্সেল বুক করুন' : 'Book Parcel Now')}
				</Button>
			</CardContent>
		</Card>
	</div>
</div>
