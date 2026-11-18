<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		MapPin,
		Send,
		Phone,
		KeyRound,
		ShieldCheck,
		Copy,
		RefreshCw,
		Radio,
		Banknote,
		AlertTriangle,
		Package,
		CheckCircle2,
		XCircle,
		Loader2,
		Store,
		Star,
		Navigation,
		ChevronDown,
		ChevronUp,
		CreditCard
	} from 'lucide-svelte';

	interface NearbyRider {
		id: string;
		full_name: string;
		phone: string;
		vehicle_type: string;
		vehicle_number: string;
		rating_avg: number;
		status: string;
		lat?: number;
		lng?: number;
		distance_km: number;
	}

	interface NearbyRidersResponse {
		online_count: number;
		busy_count: number;
		total_active_count: number;
		shop_lat: number;
		shop_lng: number;
		riders: NearbyRider[];
	}

	interface MerchantRiderRequest {
		id: string;
		tracking_code: string;
		sender_name: string;
		pickup_address: string;
		receiver_name: string;
		receiver_phone: string;
		dropoff_address: string;
		parcel_category: string;
		weight_kg: number;
		is_fragile: boolean;
		delivery_fee: number; // paisa
		cod_amount: number; // paisa
		status: string;
		pickup_pin?: string;
		delivery_otp?: string;
		driver_id?: string;
		driver_name?: string;
		driver_phone?: string;
		driver_vehicle_type?: string;
		driver_vehicle_number?: string;
		driver_rating?: number;
		created_at: string;
	}

	type RequestFilter = 'all' | 'active' | 'delivered' | 'cancelled';

	const BD_PHONE_REGEX = /^(\+?88)?01[3-9]\d{8}$/;

	const DHAKA_AREAS = [
		{ label: 'ধানমন্ডি ২৭', lat: 23.7512, lng: 90.3742 },
		{ label: 'গুলশান ১', lat: 23.7808, lng: 90.4168 },
		{ label: 'বনানী ১১', lat: 23.7937, lng: 90.4066 },
		{ label: 'মিরপুর ১০', lat: 23.8069, lng: 90.3687 },
		{ label: 'উত্তরা ৭', lat: 23.8696, lng: 90.4005 },
		{ label: 'মোহাম্মদপুর', lat: 23.7662, lng: 90.3589 },
		{ label: 'বসুন্ধরা R/A', lat: 23.8151, lng: 90.4255 }
	];

	let shop = $state({
		name: '',
		phone: '',
		address: '',
		lat: 23.7465,
		lng: 90.3742
	});

	let form = $state({
		receiver_name: '',
		receiver_phone: '',
		dropoff_address: '',
		dropoff_lat: 23.7925,
		dropoff_lng: 90.4078,
		parcel_category: 'food',
		weight_kg: 1.0,
		cod_amount_bdt: 0,
		is_fragile: false,
		payment_method: 'cod' as 'cod' | 'prepaid',
		notes: ''
	});

	let onlineRidersCount = $state(0);
	let busyRidersCount = $state(0);
	let nearbyRiders = $state<NearbyRider[]>([]);
	let showNearbyStrip = $state(true);

	let requests = $state<MerchantRiderRequest[]>([]);
	let statusFilter = $state<RequestFilter>('all');

	let loading = $state(true);
	let submitting = $state(false);
	let cancellingId = $state<string | null>(null);
	let phoneError = $state('');
	let pollTimer: ReturnType<typeof setInterval> | null = null;

	function haversineKm(lat1: number, lng1: number, lat2: number, lng2: number): number {
		const R = 6371;
		const toRad = (deg: number) => (deg * Math.PI) / 180;
		const dLat = toRad(lat2 - lat1);
		const dLng = toRad(lng2 - lng1);
		const a =
			Math.sin(dLat / 2) * Math.sin(dLat / 2) +
			Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) * Math.sin(dLng / 2) * Math.sin(dLng / 2);
		const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
		return R * c;
	}

	let estimatedDistanceKm = $derived(
		haversineKm(shop.lat, shop.lng, form.dropoff_lat, form.dropoff_lng)
	);

	let estimatedFee = $derived.by(() => {
		const dist = estimatedDistanceKm;
		const extraDist = Math.max(0, dist - 3) * 8;
		const weightKg = Number(form.weight_kg) || 1;
		return (
			Math.max(60, Math.round(60 + extraDist + Math.max(0, weightKg - 1) * 20)) +
			(form.is_fragile ? 30 : 0)
		);
	});

	let markers = $derived.by<MapMarker[]>(() => {
		const base: MapMarker[] = [
			{
				id: 'shop',
				lat: shop.lat,
				lng: shop.lng,
				kind: 'restaurant',
				label: shop.name || 'আপনার স্টোর (পিকআপ)'
			},
			{
				id: 'drop',
				lat: form.dropoff_lat,
				lng: form.dropoff_lng,
				kind: 'customer',
				label: 'কাস্টমার ড্রপ-অফ'
			}
		];

		for (const r of nearbyRiders) {
			if (Number.isFinite(r.lat) && Number.isFinite(r.lng)) {
				const isOnline = r.status === 'online' || r.status === 'available';
				base.push({
					id: `rider-${r.id}`,
					lat: r.lat as number,
					lng: r.lng as number,
					kind: 'rider',
					color: isOnline ? '#10B981' : '#F59E0B',
					label: `${r.full_name} (${Number(r.distance_km || 0).toFixed(1)} কিমি)`
				});
			}
		}

		return base;
	});

	function isActiveStatus(s: string): boolean {
		return s !== 'delivered' && s !== 'cancelled';
	}

	let filterCounts = $derived({
		all: requests.length,
		active: requests.filter((r) => isActiveStatus(r.status)).length,
		delivered: requests.filter((r) => r.status === 'delivered').length,
		cancelled: requests.filter((r) => r.status === 'cancelled').length
	});

	let filteredRequests = $derived.by(() => {
		if (statusFilter === 'active') return requests.filter((r) => isActiveStatus(r.status));
		if (statusFilter === 'delivered') return requests.filter((r) => r.status === 'delivered');
		if (statusFilter === 'cancelled') return requests.filter((r) => r.status === 'cancelled');
		return requests;
	});

	function setPaymentMethod(method: 'cod' | 'prepaid') {
		form.payment_method = method;
		if (method === 'prepaid') {
			form.cod_amount_bdt = 0;
		}
	}

	function cleanPhone(raw: string): string {
		return raw.replace(/[\s\-()]/g, '').trim();
	}

	function formatBDT(paisa?: number): string {
		return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('bn-BD');
	}

	function statusBadge(s: string): { label: string; cls: string } {
		switch (s) {
			case 'placed':
				return { label: 'রাইডার খোঁজা হচ্ছে', cls: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'rider_assigned':
				return { label: 'রাইডার নিশ্চিত', cls: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'picked_up':
				return { label: 'পিকআপ সম্পন্ন', cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			case 'in_transit':
				return { label: 'পথে আছে', cls: 'bg-violet-50 text-violet-700 border-violet-200' };
			case 'delivered':
				return { label: 'ডেলিভারি সম্পন্ন', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'cancelled':
				return { label: 'বাতিল', cls: 'bg-rose-50 text-rose-700 border-rose-200' };
			default:
				return { label: s, cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	function handleMapClick(lat: number, lng: number) {
		form.dropoff_lat = lat;
		form.dropoff_lng = lng;
		if (!form.dropoff_address.trim()) {
			form.dropoff_address = `ডেলিভারি পিন (${lat.toFixed(4)}, ${lng.toFixed(4)})`;
		}
		toast.info(`ডেলিভারি পিন সেট হয়েছে (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
	}

	function applyArea(area: (typeof DHAKA_AREAS)[number]) {
		form.dropoff_lat = area.lat;
		form.dropoff_lng = area.lng;
		form.dropoff_address = `${area.label}, ঢাকা`;
	}

	async function loadContext(silent = false) {
		if (!silent) loading = true;
		try {
			const [shopRes, nearRes, reqRes] = await Promise.all([
				api.get<any>('/restaurants/my'),
				api.get<NearbyRidersResponse>('/restaurants/my/nearby-riders'),
				api.get<MerchantRiderRequest[]>('/restaurants/my/rider-requests')
			]);
			if (shopRes.success && shopRes.data) {
				shop.name = shopRes.data.business_name || shopRes.data.name || 'আপনার স্টোর';
				shop.phone = shopRes.data.phone || '';
				shop.address = shopRes.data.full_address || shopRes.data.address || 'ঢাকা';
			}
			if (nearRes.success && nearRes.data) {
				onlineRidersCount = nearRes.data.online_count ?? 0;
				busyRidersCount = nearRes.data.busy_count ?? 0;
				nearbyRiders = Array.isArray(nearRes.data.riders) ? nearRes.data.riders : [];
				if (nearRes.data.shop_lat) shop.lat = nearRes.data.shop_lat;
				if (nearRes.data.shop_lng) shop.lng = nearRes.data.shop_lng;
			}
			if (reqRes.success && Array.isArray(reqRes.data)) {
				requests = reqRes.data;
			}
		} catch {
			if (!silent) toast.error('ডাটা লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function bookRider() {
		phoneError = '';
		if (!form.receiver_name.trim() || !form.receiver_phone.trim() || !form.dropoff_address.trim()) {
			toast.error('কাস্টমারের নাম, ফোন নম্বর ও ডেলিভারি ঠিকানা দিন');
			return;
		}

		const normalizedPhone = cleanPhone(form.receiver_phone);
		if (!BD_PHONE_REGEX.test(normalizedPhone)) {
			phoneError = 'সঠিক বাংলাদেশি মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)';
			toast.error(phoneError);
			return;
		}

		const codAmount = form.payment_method === 'prepaid' ? 0 : Math.max(0, Number(form.cod_amount_bdt) || 0);

		submitting = true;
		try {
			const res = await api.post<any>('/restaurants/my/book-rider', {
				sender_name: shop.name,
				sender_phone: shop.phone,
				pickup_address: shop.address,
				pickup_lat: shop.lat,
				pickup_lng: shop.lng,
				...form,
				receiver_phone: normalizedPhone,
				cod_amount_bdt: codAmount
			});
			if (res.success && res.data) {
				if (res.data.assigned && res.data.driver) {
					toast.success(
						`🎉 রাইডার নিশ্চিত হয়েছে! ${res.data.driver.full_name} (${res.data.driver.vehicle_type || 'বাইক'}) পিকআপে আসছেন। ট্র্যাকিং #${res.data.tracking_code} · পিকআপ PIN: ${res.data.pickup_pin}`
					);
				} else {
					toast.success(
						`রাইডার রিকোয়েস্ট তৈরি হয়েছে! কাছাকাছি রাইডারদের জানানো হচ্ছে... ট্র্যাকিং #${res.data.tracking_code} · পিকআপ PIN: ${res.data.pickup_pin}`
					);
				}
				form.receiver_name = '';
				form.receiver_phone = '';
				form.dropoff_address = '';
				form.cod_amount_bdt = 0;
				form.notes = '';
				phoneError = '';
				await loadContext(true);
			} else {
				toast.error(res.error || 'রাইডার বুক করা যায়নি');
			}
		} finally {
			submitting = false;
		}
	}

	async function cancelRequest(req: MerchantRiderRequest) {
		if (!confirm(`ট্র্যাকিং #${req.tracking_code} (${req.receiver_name}) রাইডার রিকোয়েস্টটি বাতিল করতে চান?`)) {
			return;
		}
		cancellingId = req.id;
		try {
			const res = await api.post(`/verticals/parcels/${req.id}/cancel`, {
				reason: 'মার্চেন্ট বাতিল করেছেন'
			});
			if (res.success) {
				toast.success('রাইডার রিকোয়েস্ট বাতিল করা হয়েছে');
				await loadContext(true);
			} else {
				toast.error(res.error || 'বাতিল করা যায়নি');
			}
		} finally {
			cancellingId = null;
		}
	}

	function copyText(val: string, label: string) {
		navigator.clipboard?.writeText(val);
		toast.success(`${label} কপি হয়েছে: ${val}`);
	}

	onMount(async () => {
		await loadContext(false);
		pollTimer = setInterval(() => loadContext(true), 6000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>অন-ডিমান্ড রাইডার বুক করুন | KAZI Merchant</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<Bike class="w-7 h-7 text-[#5B4DFF]" />
				<span>অন-ডিমান্ড KAZI রাইডার বুক করুন</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				ফোন অর্ডার, হোয়াটসঅ্যাপ বা অফলাইন ডেলিভারির জন্য সরাসরি আপনার স্টোর থেকে KAZI রাইডার ডাকুন
			</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold px-3 py-1">
				<Radio class="w-3.5 h-3.5 mr-1.5 animate-pulse" />
				{onlineRidersCount} অনলাইন · {busyRidersCount} ব্যস্ত
			</Badge>
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadContext(false)}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5" /> রিফ্রেশ
			</Button>
		</div>
	</div>

	<!-- Nearby Active Riders Collapsible Horizontal Strip -->
	{#if nearbyRiders.length > 0}
		<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
			<button
				type="button"
				onclick={() => (showNearbyStrip = !showNearbyStrip)}
				class="w-full px-4 py-2.5 flex items-center justify-between text-xs font-bold text-slate-800 hover:bg-slate-50/80 transition-colors cursor-pointer"
			>
				<span class="flex items-center gap-2">
					<Bike class="w-4 h-4 text-[#5B4DFF]" />
					<span>কাছাকাছি অ্যাক্টিভ রাইডার ({nearbyRiders.length})</span>
				</span>
				{#if showNearbyStrip}
					<ChevronUp class="w-4 h-4 text-slate-400" />
				{:else}
					<ChevronDown class="w-4 h-4 text-slate-400" />
				{/if}
			</button>

			{#if showNearbyStrip}
				<div class="px-4 pb-3 pt-1 flex items-stretch gap-2.5 overflow-x-auto">
					{#each nearbyRiders as rider (rider.id)}
						{@const isOnline = rider.status === 'online' || rider.status === 'available'}
						<div
							class="min-w-[210px] p-2.5 rounded-xl border border-slate-200/80 bg-slate-50/70 flex flex-col justify-between gap-1.5 shrink-0"
						>
							<div class="flex items-center justify-between gap-2">
								<span class="text-xs font-bold text-slate-900 truncate">{rider.full_name}</span>
								<span
									class="text-[10px] font-bold px-2 py-0.5 rounded-full shrink-0 {isOnline
										? 'bg-emerald-100 text-emerald-700'
										: 'bg-amber-100 text-amber-700'}"
								>
									{isOnline ? 'অনলাইন' : 'ব্যস্ত'}
								</span>
							</div>
							<div class="flex items-center justify-between text-[11px] text-slate-500">
								<span class="truncate">
									{rider.vehicle_type || 'বাইক'}{rider.vehicle_number ? ` · ${rider.vehicle_number}` : ''}
								</span>
								<span class="font-mono font-bold text-[#5B4DFF] shrink-0">
									{Number(rider.distance_km || 0).toFixed(1)} কিমি
								</span>
							</div>
							<div class="flex items-center justify-between text-[10px] pt-1 border-t border-slate-200/60">
								<span class="inline-flex items-center gap-0.5 text-amber-600 font-bold">
									<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
									{Number(rider.rating_avg || 5).toFixed(1)}
								</span>
								{#if rider.phone}
									<a href="tel:{rider.phone}" class="text-emerald-700 font-bold hover:underline inline-flex items-center gap-0.5">
										<Phone class="w-2.5 h-2.5" /> কল
									</a>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
		<!-- Left: New On-Demand Rider Booking Form -->
		<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 shadow-xs">
			<CardHeader class="border-b border-slate-100 pb-3">
				<CardTitle class="text-sm font-black flex items-center gap-2">
					<Send class="w-4 h-4 text-[#5B4DFF]" /> নতুন রাইডার রিকোয়েস্ট
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3.5 text-xs">
				<!-- Auto-filled Store Pickup Info -->
				<div class="p-3 rounded-2xl bg-violet-50/70 border border-violet-200/80 flex items-start gap-2.5">
					<Store class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" />
					<div class="min-w-0">
						<p class="text-[10px] font-bold text-[#5B4DFF] uppercase">পিকআপ স্টোর (অটো-ফিল)</p>
						<p class="font-bold text-slate-900 truncate">{shop.name || 'লোড হচ্ছে...'}</p>
						<p class="text-[11px] text-slate-600 truncate">
							{shop.address}
							{shop.phone ? `· ${shop.phone}` : ''}
						</p>
					</div>
				</div>

				<!-- Customer Info -->
				<div class="grid grid-cols-2 gap-2.5">
					<div>
						<label for="m-rname" class="text-[11px] font-bold text-slate-600 block mb-1">কাস্টমারের নাম *</label>
						<input
							id="m-rname"
							bind:value={form.receiver_name}
							placeholder="যেমন: রাফি আহমেদ"
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50"
						/>
					</div>
					<div>
						<label for="m-rphone" class="text-[11px] font-bold text-slate-600 block mb-1">কাস্টমারের ফোন *</label>
						<input
							id="m-rphone"
							type="tel"
							bind:value={form.receiver_phone}
							oninput={() => {
								if (phoneError) phoneError = '';
							}}
							placeholder="017XXXXXXXX"
							class="w-full h-10 px-3 rounded-xl border bg-slate-50 {phoneError
								? 'border-rose-400 bg-rose-50/40'
								: 'border-slate-200'}"
						/>
						{#if phoneError}
							<p class="text-[10px] font-semibold text-rose-600 mt-1">{phoneError}</p>
						{/if}
					</div>
				</div>

				<div>
					<label for="m-addr" class="text-[11px] font-bold text-slate-600 block mb-1">ডেলিভারি ঠিকানা *</label>
					<input
						id="m-addr"
						bind:value={form.dropoff_address}
						placeholder="বাড়ি, রোড, এলাকা লিখুন বা ম্যাপে পিন করুন"
						class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50"
					/>
				</div>

				<!-- Quick Dhaka Area Pills -->
				<div class="flex flex-wrap gap-1.5">
					{#each DHAKA_AREAS as a}
						<button
							type="button"
							onclick={() => applyArea(a)}
							class="px-2.5 py-1 rounded-full text-[10px] font-bold bg-slate-100 hover:bg-[#5B4DFF]/15 text-slate-700 hover:text-[#5B4DFF] cursor-pointer"
						>
							{a.label}
						</button>
					{/each}
				</div>

				<!-- Payment Method Toggle (COD vs Prepaid) -->
				<div class="space-y-1.5">
					<span class="text-[10px] font-bold text-slate-500 block">পেমেন্ট পদ্ধতি</span>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							onclick={() => setPaymentMethod('cod')}
							class="flex items-center justify-center gap-1.5 h-9 px-3 rounded-xl border text-[11px] font-bold transition-colors cursor-pointer {form.payment_method === 'cod'
								? 'bg-amber-50 border-amber-400 text-amber-900 shadow-xs'
								: 'bg-white border-slate-200 text-slate-600 hover:bg-slate-50'}"
						>
							<Banknote class="w-3.5 h-3.5" />
							<span>COD (কাস্টমার থেকে সংগ্রহ)</span>
						</button>
						<button
							type="button"
							onclick={() => setPaymentMethod('prepaid')}
							class="flex items-center justify-center gap-1.5 h-9 px-3 rounded-xl border text-[11px] font-bold transition-colors cursor-pointer {form.payment_method === 'prepaid'
								? 'bg-emerald-50 border-emerald-400 text-emerald-900 shadow-xs'
								: 'bg-white border-slate-200 text-slate-600 hover:bg-slate-50'}"
						>
							<CreditCard class="w-3.5 h-3.5" />
							<span>Prepaid (পরিশোধিত)</span>
						</button>
					</div>
				</div>

				<!-- Package & COD -->
				<div class="grid grid-cols-3 gap-2">
					<div>
						<label for="m-cat" class="text-[10px] font-bold text-slate-500 block mb-1">ধরন</label>
						<select id="m-cat" bind:value={form.parcel_category} class="w-full h-10 px-2.5 rounded-xl border border-slate-200 bg-white">
							<option value="food">খাবার (Food)</option>
							<option value="grocery">গ্রোসারি</option>
							<option value="medicine">ওষুধ</option>
							<option value="electronics">ইলেকট্রনিক্স</option>
							<option value="document">ডকুমেন্ট</option>
							<option value="clothing">পোশাক</option>
						</select>
					</div>
					<div>
						<label for="m-wt" class="text-[10px] font-bold text-slate-500 block mb-1">ওজন (কেজি)</label>
						<input
							id="m-wt"
							type="number"
							step="0.5"
							min="0.5"
							max="20"
							bind:value={form.weight_kg}
							class="w-full h-10 px-2.5 rounded-xl border border-slate-200 bg-slate-50"
						/>
					</div>
					<div>
						<label
							for="m-cod"
							class="text-[10px] font-bold block mb-1 {form.payment_method === 'prepaid'
								? 'text-slate-400'
								: 'text-amber-700'}"
						>
							COD সংগ্রহ (৳)
						</label>
						<input
							id="m-cod"
							type="number"
							min="0"
							step="10"
							bind:value={form.cod_amount_bdt}
							disabled={form.payment_method === 'prepaid'}
							placeholder="0"
							class="w-full h-10 px-2.5 rounded-xl border font-mono font-bold {form.payment_method === 'prepaid'
								? 'border-slate-200 bg-slate-100 text-slate-400 cursor-not-allowed'
								: 'border-amber-300 bg-amber-50/40'}"
						/>
					</div>
				</div>

				<input
					bind:value={form.notes}
					placeholder="রাইডারের জন্য নির্দেশনা (যেমন: গরম খাবার, সাবধানে নেবেন)"
					class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50"
				/>

				<label class="flex items-center gap-2 p-2.5 rounded-xl bg-amber-50 border border-amber-200 cursor-pointer">
					<input type="checkbox" bind:checked={form.is_fragile} />
					<AlertTriangle class="w-4 h-4 text-amber-600" />
					<span class="font-bold text-amber-900">ভঙ্গুর / লিকুইড প্যাকেজ — বিশেষ সুরক্ষা (+৳৩০)</span>
				</label>

				<!-- Live Fee & Haversine Distance Bar -->
				<div class="p-4 rounded-2xl bg-[#5B4DFF]/5 border border-[#5B4DFF]/20 flex items-center justify-between gap-2">
					<div class="space-y-0.5">
						<p class="font-bold text-slate-800">আনুমানিক ডেলিভারি চার্জ</p>
						<p class="text-[10px] text-slate-500 flex items-center gap-1.5 flex-wrap">
							<span class="inline-flex items-center gap-1 font-bold text-[#5B4DFF]">
								<Navigation class="w-3 h-3" /> দূরত্ব: {estimatedDistanceKm.toFixed(1)} কিমি
							</span>
							<span>· পিকআপ PIN ও OTP সুরক্ষাসহ</span>
						</p>
					</div>
					<span class="text-2xl font-black text-[#5B4DFF] font-mono shrink-0">৳{estimatedFee}</span>
				</div>

				<Button
					onclick={bookRider}
					disabled={submitting}
					class="w-full h-11 rounded-2xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-black text-xs cursor-pointer shadow-sm"
				>
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" /> রাইডার খোঁজা হচ্ছে...
					{:else}
						<Bike class="w-4 h-4 mr-1.5" /> KAZI রাইডার বুক করুন
					{/if}
				</Button>
			</CardContent>
		</Card>

		<!-- Right: Drop-off Map + Live Dispatched Riders List -->
		<div class="lg:col-span-7 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs overflow-hidden">
				<CardHeader class="pb-2 flex flex-row items-center justify-between gap-2">
					<CardTitle class="text-sm font-bold flex items-center gap-1.5">
						<MapPin class="w-4 h-4 text-[#5B4DFF]" /> ম্যাপে কাস্টমারের ড্রপ-অফ পিন করুন
					</CardTitle>
					<span class="text-[11px] font-mono font-bold text-[#5B4DFF]">
						~{estimatedDistanceKm.toFixed(1)} কিমি
					</span>
				</CardHeader>
				<CardContent class="p-3">
					<LeafletMap
						center={[shop.lat, shop.lng]}
						zoom={12}
						{markers}
						polyline={[
							[shop.lat, shop.lng],
							[form.dropoff_lat, form.dropoff_lng]
						]}
						height="h-64"
						onMapClick={handleMapClick}
					/>
				</CardContent>
			</Card>

			<!-- Live Dispatched Rider Bookings -->
			<Card class="rounded-3xl border-slate-200/80 shadow-xs">
				<CardHeader class="border-b border-slate-100 pb-3 space-y-3">
					<div class="flex flex-wrap items-center justify-between gap-2">
						<CardTitle class="text-sm font-black flex items-center gap-2">
							<Package class="w-4 h-4 text-[#5B4DFF]" />
							<span>আপনার বুক করা রাইডার রিকোয়েস্ট ({requests.length})</span>
						</CardTitle>
					</div>

					<!-- Request Status Filter Tabs -->
					<div class="flex items-center gap-1.5 flex-wrap">
						<button
							type="button"
							onclick={() => (statusFilter = 'all')}
							class="px-3 py-1.5 rounded-xl text-[11px] font-bold transition-colors cursor-pointer {statusFilter === 'all'
								? 'bg-[#5B4DFF] text-white'
								: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80'}"
						>
							সব ({filterCounts.all})
						</button>
						<button
							type="button"
							onclick={() => (statusFilter = 'active')}
							class="px-3 py-1.5 rounded-xl text-[11px] font-bold transition-colors cursor-pointer {statusFilter === 'active'
								? 'bg-amber-600 text-white'
								: 'bg-amber-50 text-amber-800 hover:bg-amber-100'}"
						>
							চলমান ({filterCounts.active})
						</button>
						<button
							type="button"
							onclick={() => (statusFilter = 'delivered')}
							class="px-3 py-1.5 rounded-xl text-[11px] font-bold transition-colors cursor-pointer {statusFilter === 'delivered'
								? 'bg-emerald-600 text-white'
								: 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100'}"
						>
							সম্পন্ন ({filterCounts.delivered})
						</button>
						<button
							type="button"
							onclick={() => (statusFilter = 'cancelled')}
							class="px-3 py-1.5 rounded-xl text-[11px] font-bold transition-colors cursor-pointer {statusFilter === 'cancelled'
								? 'bg-rose-600 text-white'
								: 'bg-rose-50 text-rose-700 hover:bg-rose-100'}"
						>
							বাতিল ({filterCounts.cancelled})
						</button>
					</div>
				</CardHeader>

				<CardContent class="p-4">
					{#if loading}
						<p class="text-center py-8 text-xs text-slate-400">লোড হচ্ছে...</p>
					{:else if requests.length === 0}
						<div class="py-10 text-center space-y-2">
							<Bike class="w-9 h-9 text-slate-300 mx-auto" />
							<p class="text-xs font-bold text-slate-600">এখনো কোনো অন-ডিমান্ড রাইডার বুক করা হয়নি</p>
							<p class="text-[11px] text-slate-400">বাম পাশের ফর্ম পূরণ করে প্রথম রাইডার ডাকুন!</p>
						</div>
					{:else if filteredRequests.length === 0}
						<div class="py-10 text-center space-y-2">
							<Package class="w-8 h-8 text-slate-300 mx-auto" />
							<p class="text-xs font-bold text-slate-600">এই ফিল্টারে কোনো রাইডার রিকোয়েস্ট নেই</p>
							<button
								type="button"
								onclick={() => (statusFilter = 'all')}
								class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer"
							>
								সব রিকোয়েস্ট দেখুন
							</button>
						</div>
					{:else}
						<div class="space-y-3">
							{#each filteredRequests as req (req.id)}
								{@const st = statusBadge(req.status)}
								<div class="p-4 rounded-2xl border border-slate-200 bg-slate-50/50 space-y-3">
									<div class="flex flex-wrap items-center justify-between gap-2">
										<div class="flex items-center gap-2 flex-wrap">
											<span class="font-mono text-xs font-black text-[#5B4DFF]">#{req.tracking_code}</span>
											<Badge class="text-[10px] font-bold {st.cls}">{st.label}</Badge>
											{#if Number(req.cod_amount) > 0}
												<Badge class="bg-amber-50 text-amber-800 border-amber-200 text-[10px] font-mono font-bold">
													<Banknote class="w-3 h-3 mr-1" /> COD: {formatBDT(req.cod_amount)}
												</Badge>
											{:else}
												<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
													Prepaid
												</Badge>
											{/if}
										</div>
										<span class="font-mono text-sm font-black text-slate-900">ফি: {formatBDT(req.delivery_fee)}</span>
									</div>

									<div class="text-xs text-slate-700">
										<b>{req.receiver_name}</b> ({req.receiver_phone}) · {req.dropoff_address}
									</div>

									<!-- PIN & OTP Strip -->
									{#if req.status !== 'cancelled' && req.status !== 'delivered'}
										<div class="flex flex-wrap items-center gap-2 text-[11px]">
											{#if req.pickup_pin}
												<button
													type="button"
													onclick={() => copyText(req.pickup_pin!, 'পিকআপ PIN')}
													class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-amber-100 text-amber-900 font-mono font-black cursor-pointer"
												>
													<KeyRound class="w-3 h-3" /> পিকআপ PIN: {req.pickup_pin}
													<Copy class="w-3 h-3" />
												</button>
											{/if}
											{#if req.delivery_otp}
												<button
													type="button"
													onclick={() => copyText(req.delivery_otp!, 'ডেলিভারি OTP')}
													class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-900 font-mono font-black cursor-pointer"
												>
													<ShieldCheck class="w-3 h-3" /> কাস্টমার OTP: {req.delivery_otp}
													<Copy class="w-3 h-3" />
												</button>
											{/if}
										</div>
									{/if}

									<!-- Assigned Rider Info or Cancel -->
									<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-200/70">
										{#if req.driver_id}
											<div class="flex items-center gap-2 text-xs">
												<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" />
												<span class="font-bold text-slate-900">{req.driver_name || 'KAZI রাইডার'}</span>
												{#if req.driver_vehicle_number}
													<span class="text-slate-500">({req.driver_vehicle_number})</span>
												{/if}
												{#if Number(req.driver_rating) > 0}
													<span class="text-amber-500 font-bold inline-flex items-center gap-0.5">
														<Star class="w-3 h-3 fill-amber-400" /> {Number(req.driver_rating).toFixed(1)}
													</span>
												{/if}
											</div>
											{#if req.driver_phone}
												<a
													href="tel:{req.driver_phone}"
													class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl bg-emerald-600 text-white text-[11px] font-bold"
												>
													<Phone class="w-3 h-3" /> রাইডারকে কল
												</a>
											{/if}
										{:else if req.status === 'placed'}
											<span class="text-[11px] text-amber-700 font-semibold flex items-center gap-1.5">
												<Loader2 class="w-3.5 h-3.5 animate-spin" /> অনলাইন রাইডার খোঁজা হচ্ছে...
											</span>
										{:else}
											<span class="text-[11px] text-slate-400">
												{new Date(req.created_at).toLocaleString('bn-BD')}
											</span>
										{/if}

										{#if req.status === 'placed' || req.status === 'rider_assigned'}
											<button
												type="button"
												onclick={() => cancelRequest(req)}
												disabled={cancellingId === req.id}
												class="inline-flex items-center gap-1 text-[11px] font-bold text-rose-600 hover:underline cursor-pointer disabled:opacity-50"
											>
												<XCircle class="w-3.5 h-3.5" /> বাতিল করুন
											</button>
										{/if}
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>
		</div>
	</div>
</div>
