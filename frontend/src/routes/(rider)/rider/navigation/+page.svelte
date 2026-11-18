<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Navigation, MapPin, Camera, ExternalLink, RefreshCw, Sparkles, CheckCircle2 } from 'lucide-svelte';

	interface ActiveOrder {
		id: string;
		order_number: string;
		status: string;
		delivery_address: string;
		delivery_lat?: number;
		delivery_lng?: number;
		merchant_name?: string;
		merchant_lat?: number;
		merchant_lng?: number;
		merchant?: {
			business_name?: string;
			latitude?: number;
			longitude?: number;
		};
		delivery_photo_url?: string;
	}

	interface ETARes {
		estimated_minutes: number;
		road_distance_km: number;
		traffic_level?: string;
		traffic_label_bn: string;
		arrival_time: string;
		optimal_route_hint: string;
	}

	let loading = $state(true);
	let myPos = $state<[number, number]>([23.7465, 90.3742]);
	let activeOrder = $state<ActiveOrder | null>(null);
	let eta = $state<ETARes | null>(null);
	let routeAdvice = $state<string>('');
	let uploadingPhoto = $state(false);
	let fileInputEl: HTMLInputElement;

	let pickupCoord = $derived<[number, number]>([
		activeOrder?.merchant_lat || activeOrder?.merchant?.latitude || 23.7512,
		activeOrder?.merchant_lng || activeOrder?.merchant?.longitude || 90.3785
	]);
	let dropCoord = $derived<[number, number]>([
		activeOrder?.delivery_lat || 23.7625,
		activeOrder?.delivery_lng || 90.3895
	]);

	let markers = $derived<MapMarker[]>([
		{ id: 'me', lat: myPos[0], lng: myPos[1], kind: 'rider', label: i18n.isBangla ? 'আপনার অবস্থান' : 'Your Location' },
		{
			id: 'pickup',
			lat: pickupCoord[0],
			lng: pickupCoord[1],
			kind: 'restaurant',
			label: activeOrder?.merchant_name || activeOrder?.merchant?.business_name || (i18n.isBangla ? 'পিকআপ পয়েন্ট' : 'Pickup Point')
		},
		{
			id: 'drop',
			lat: dropCoord[0],
			lng: dropCoord[1],
			kind: 'customer',
			label: i18n.isBangla ? 'কাস্টমার ড্রপ-অফ' : 'Customer Drop-off',
			popup: activeOrder?.delivery_address || (i18n.isBangla ? 'ডেলিভারি গন্তব্য' : 'Delivery Destination')
		}
	]);

	let routeLine = $derived<[number, number][]>([myPos, pickupCoord, dropCoord]);

	function trafficText(res: ETARes): string {
		if (i18n.isBangla && res.traffic_label_bn) return res.traffic_label_bn;
		if (res.traffic_level === 'heavy') return 'Heavy Traffic';
		if (res.traffic_level === 'moderate') return 'Moderate Traffic';
		return 'Smooth Traffic';
	}

	async function loadNavigation() {
		loading = true;
		try {
			const res = await api.get<ActiveOrder[]>('/logistics/drivers/orders');
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				activeOrder = res.data[0];
			}
			const etaRes = await api.get<ETARes>(
				`/logistics/eta?from_lat=${myPos[0]}&from_lng=${myPos[1]}&to_lat=${dropCoord[0]}&to_lng=${dropCoord[1]}`
			);
			if (etaRes.success && etaRes.data) {
				eta = etaRes.data;
			}
		} catch {
			// graceful fallback
		} finally {
			loading = false;
		}
	}

	async function fetchAIRouteAdvice() {
		try {
			const res = await api.post<{ advice?: string; reply?: string; content?: string }>(
				'/ai/rider/route-advice',
				{
					current_lat: myPos[0],
					current_lng: myPos[1],
					destination: activeOrder?.delivery_address || 'Dhanmondi, Dhaka'
				}
			);
			if (res.success && res.data) {
				routeAdvice =
					res.data.advice ||
					res.data.reply ||
					res.data.content ||
					(i18n.isBangla ? 'মূল সড়ক ব্যবহার করে এগিয়ে যান।' : 'Follow the main road for the fastest route.');
			}
		} catch {
			toast.error(i18n.isBangla ? 'এআই রুট পরামর্শ লোড করা যায়নি' : 'Failed to load AI route advice');
		}
	}

	async function handleDeliveryProofUpload(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !activeOrder) return;
		uploadingPhoto = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=deliveries', fd);
			if (upRes.success && upRes.data?.url) {
				const saveRes = await api.post(`/orders/${activeOrder.id}/photo`, { photo_url: upRes.data.url });
				if (saveRes.success) {
					activeOrder.delivery_photo_url = upRes.data.url;
					toast.success(i18n.isBangla ? 'ডেলিভারি প্রুফ ফটো সফলভাবে সংরক্ষিত হয়েছে!' : 'Delivery proof photo saved!');
				}
			}
		} catch {
			toast.error(i18n.isBangla ? 'ফটো আপলোড করা যায়নি' : 'Photo upload failed');
		} finally {
			uploadingPhoto = false;
			input.value = '';
		}
	}

	onMount(() => {
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.getCurrentPosition(
				(pos) => {
					myPos = [pos.coords.latitude, pos.coords.longitude];
					loadNavigation();
				},
				() => loadNavigation(),
				{ timeout: 3000 }
			);
		} else {
			loadNavigation();
		}
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'টার্ন-বাই-টার্ন নেভিগেশন' : 'Turn-by-Turn Navigation'} | KAZI Rider</title>
</svelte:head>

<div class="space-y-5 max-w-5xl mx-auto">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<Navigation class="w-6 h-6 text-emerald-600" />
				<span>{i18n.isBangla ? 'লাইভ নেভিগেশন ও রুট গাইড' : 'Live Navigation & Route Guide'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'পিকআপ থেকে ড্রপ-অফ পর্যন্ত রিয়েল-টাইম রুট, ট্রাফিক সময় এবং ডেলিভারি প্রুফ'
					: 'Real-time pickup to drop-off routing, live traffic ETA & delivery proof'}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Button variant="outline" size="sm" onclick={fetchAIRouteAdvice} class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer">
				<Sparkles class="w-3.5 h-3.5 mr-1.5 text-violet-600" />
				{i18n.isBangla ? 'এআই রুট টিপস' : 'AI Route Tips'}
			</Button>
			<Button variant="outline" size="sm" onclick={loadNavigation} disabled={loading} class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	{#if eta}
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
			<Card class="rounded-2xl border-emerald-200 bg-emerald-50/40">
				<CardContent class="p-3.5">
					<p class="text-[11px] text-emerald-700 font-semibold">{i18n.isBangla ? 'সম্ভাব্য সময়' : 'Estimated ETA'}</p>
					<p class="text-xl font-black text-emerald-800">{eta.estimated_minutes} {i18n.isBangla ? 'মিনিট' : 'min'}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-3.5">
					<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'রুট দূরত্ব' : 'Route Distance'}</p>
					<p class="text-xl font-black text-slate-900">{(eta.road_distance_km ?? 0).toFixed(1)} {i18n.isBangla ? 'কিমি' : 'km'}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-3.5">
					<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'ট্রাফিক অবস্থা' : 'Traffic Status'}</p>
					<p class="text-sm font-black text-amber-600 mt-1">{trafficText(eta)}</p>
				</CardContent>
			</Card>
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-3.5">
					<p class="text-[11px] text-slate-500 font-semibold">{i18n.isBangla ? 'পৌঁছানোর সময়' : 'Arrival Time'}</p>
					<p class="text-lg font-black text-violet-700">{eta.arrival_time}</p>
				</CardContent>
			</Card>
		</div>
	{/if}

	{#if routeAdvice}
		<div class="p-4 rounded-2xl bg-violet-50 border border-violet-200 text-xs text-violet-900 flex items-start gap-2.5">
			<Sparkles class="w-4 h-4 text-violet-600 shrink-0 mt-0.5" />
			<div>
				<span class="font-bold">{i18n.isBangla ? 'এআই রুট পরামর্শ:' : 'AI Route Advice:'}</span> {routeAdvice}
			</div>
		</div>
	{/if}

	<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs">
		<CardContent class="p-3">
			<LeafletMap center={myPos} zoom={14} {markers} polyline={routeLine} height="h-[400px]" fitBounds={true} />
		</CardContent>
	</Card>

	<Card class="rounded-2xl border-slate-200/80">
		<CardContent class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="space-y-1">
				<div class="flex items-center gap-2">
					<Badge class="bg-emerald-100 text-emerald-700 font-bold">
						{activeOrder
							? (i18n.isBangla ? `অর্ডার #${activeOrder.order_number}` : `Order #${activeOrder.order_number}`)
							: (i18n.isBangla ? 'ডেমো নেভিগেশন রুট' : 'Demo Navigation Route')}
					</Badge>
					{#if activeOrder?.delivery_photo_url}
						<Badge class="bg-violet-100 text-violet-700">
							<CheckCircle2 class="w-3 h-3 mr-1" /> {i18n.isBangla ? 'প্রুফ যুক্ত' : 'Proof Attached'}
						</Badge>
					{/if}
				</div>
				<p class="text-sm font-bold text-slate-900 flex items-center gap-1.5">
					<MapPin class="w-4 h-4 text-emerald-600" />
					{activeOrder?.delivery_address || 'Dhanmondi 27, Dhaka 1209'}
				</p>
				{#if eta?.optimal_route_hint}
					<p class="text-xs text-slate-500">{eta.optimal_route_hint}</p>
				{/if}
			</div>

			<div class="flex items-center gap-2 flex-wrap">
				<input bind:this={fileInputEl} type="file" accept="image/*" class="hidden" onchange={handleDeliveryProofUpload} />
				{#if activeOrder}
					<Button
						variant="outline"
						size="sm"
						disabled={uploadingPhoto}
						onclick={() => fileInputEl?.click()}
						class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
					>
						<Camera class="w-3.5 h-3.5 mr-1.5" />
						{uploadingPhoto
							? (i18n.isBangla ? 'আপলোড হচ্ছে...' : 'Uploading...')
							: (i18n.isBangla ? 'ডেলিভারি প্রুফ ছবি' : 'Delivery Proof Photo')}
					</Button>
				{/if}
				<Button
					size="sm"
					onclick={() => window.open(`https://www.google.com/maps/dir/?api=1&origin=${myPos[0]},${myPos[1]}&destination=${dropCoord[0]},${dropCoord[1]}`, '_blank')}
					class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
				>
					<ExternalLink class="w-3.5 h-3.5 mr-1.5" />
					{i18n.isBangla ? 'গুগল ম্যাপস খুলুন' : 'Open Google Maps'}
				</Button>
			</div>
		</CardContent>
	</Card>
</div>
