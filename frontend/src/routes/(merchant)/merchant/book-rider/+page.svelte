<script lang="ts">
	/**
	 * Merchant "book an on-demand rider" page.
	 *  - Nearby riders are ANONYMISED by the backend: counts, nearest distance, ETA and per-vehicle chips only.
	 *  - Pickup is always the store (the backend uses the saved store location); the drop-off MUST be a chosen
	 *    place (suggestion / area chip / map tap) - there is no default coordinate.
	 *  - There is no merchant fare-estimate endpoint, so the fare is shown in the confirmation after booking.
	 *  - No rider phone number anywhere (backend no longer sends it).
	 */
	import { onMount, tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api, ApiError } from '$lib/api';
	import { formatNumber, i18n } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		AlertTriangle,
		Banknote,
		Bike,
		CheckCircle2,
		Clock,
		Copy,
		CreditCard,
		KeyRound,
		Loader2,
		MapPin,
		Navigation,
		Package,
		Radio,
		RefreshCw,
		Send,
		ShieldCheck,
		Store,
		XCircle
	} from 'lucide-svelte';
	import { errorCode, errorText, formatMoney, formatPaisa, toNum, tr } from '../_lib/format';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { Poller } from '../_lib/poller.svelte';
	import { clock } from '../_lib/clock.svelte';
	import {
		AREA_PRESETS,
		isInsideBangladesh,
		normalizeBdPhone,
		presetText,
		searchPlaces,
		type PlaceSuggestion
	} from '../_lib/places';
	import ConfirmDialog from '../_components/ConfirmDialog.svelte';
	import LiveIndicator from '../_components/LiveIndicator.svelte';

	// ------------------------------------------------------------------ types

	interface NearbyRiders {
		online_count: number;
		busy_count: number;
		total_active_count: number;
		nearest_distance_km: number | null;
		eta_minutes: number | null;
		riders: Array<{ distance_km: number; vehicle_type: string; status: string }>;
	}

	interface RiderRequest {
		id: string;
		tracking_code: string;
		receiver_name: string;
		receiver_phone: string;
		dropoff_address: string;
		delivery_fee: number; // paisa
		cod_amount: number; // paisa
		status: string;
		pickup_pin?: string;
		delivery_otp?: string;
		driver_id?: string;
		driver_name?: string;
		driver_vehicle_type?: string;
		driver_vehicle_number?: string;
		created_at: string;
	}

	interface BookingResult {
		id: string;
		tracking_code: string;
		delivery_fee?: number;
		delivery_fee_bdt?: number;
		cod_amount?: number;
		distance_km?: number;
		pickup_pin?: string;
		delivery_otp?: string;
		status?: string;
		assigned?: boolean;
		driver?: { full_name?: string; vehicle_type?: string; vehicle_number?: string } | null;
		receiver: string;
		dropoff: string;
	}

	type Filter = 'all' | 'active' | 'delivered' | 'cancelled';
	type FieldKey = 'name' | 'phone' | 'dropoff' | 'cod' | 'weight';

	// ------------------------------------------------------------------ state

	const allowed = $derived(merchantStore.canAccess('book_rider'));
	const profile = $derived(merchantStore.profile);

	let nearby = $state<NearbyRiders | null>(null);
	let nearbyFailed = $state(false);
	let requests = $state<RiderRequest[]>([]);
	let statusFilter = $state<Filter>('all');

	const poller = new Poller<{ nearby: NearbyRiders | null; requests: RiderRequest[] | null }>({
		intervalMs: 10000,
		fetcher: async () => {
			const [n, r] = await Promise.allSettled([
				api.get<NearbyRiders>('/restaurants/my/nearby-riders'),
				api.get<RiderRequest[]>('/restaurants/my/rider-requests')
			]);
			if (n.status === 'rejected' && r.status === 'rejected') throw r.reason;
			return {
				nearby: n.status === 'fulfilled' ? (n.value.data ?? null) : null,
				requests: r.status === 'fulfilled' && Array.isArray(r.value.data) ? r.value.data : null
			};
		},
		onData: (d) => {
			nearbyFailed = d.nearby === null;
			if (d.nearby) nearby = d.nearby;
			if (d.requests) requests = d.requests;
		},
		toMessage: (e) => errorText(e, tr('Could not refresh riders', 'রাইডারের তথ্য রিফ্রেশ করা যায়নি'))
	});

	let receiverName = $state('');
	let receiverPhone = $state('');
	let addressText = $state('');
	let dropLat = $state<number | null>(null);
	let dropLng = $state<number | null>(null);
	let category = $state('food');
	let weightKg = $state<number | null>(1);
	let paymentMethod = $state<'cod' | 'prepaid'>('cod');
	let codAmount = $state<number | null>(0);
	let isFragile = $state(false);
	let notes = $state('');

	let errors = $state<Partial<Record<FieldKey, string>>>({});
	let formError = $state('');
	let submitting = $state(false);
	let result = $state<BookingResult | null>(null);

	let cancelTarget = $state<RiderRequest | null>(null);
	let cancelling = $state(false);

	// address autocomplete
	let suggestions = $state<PlaceSuggestion[]>([]);
	let suggOpen = $state(false);
	let suggActive = $state(-1);
	let searching = $state(false);
	let searchTimer: ReturnType<typeof setTimeout> | null = null;
	let searchAbort: AbortController | null = null;

	const dropSet = $derived(dropLat !== null && dropLng !== null);

	const CATEGORIES: Array<[string, string, string]> = [
		['food', 'Food', 'খাবার'],
		['grocery', 'Grocery', 'গ্রোসারি'],
		['medicine', 'Medicine', 'ওষুধ'],
		['electronics', 'Electronics', 'ইলেকট্রনিক্স'],
		['document', 'Document', 'ডকুমেন্ট'],
		['clothing', 'Clothing', 'পোশাক']
	];

	// ------------------------------------------------------------------ derived

	/** per-vehicle chips: "Bike ×3 · nearest 1.5 km" */
	const vehicleChips = $derived.by(() => {
		const map = new Map<string, { count: number; nearest: number }>();
		for (const r of nearby?.riders ?? []) {
			const key = (r.vehicle_type || 'bike').toLowerCase();
			const cur = map.get(key);
			const d = toNum(r.distance_km);
			if (!cur) map.set(key, { count: 1, nearest: d });
			else {
				cur.count++;
				cur.nearest = Math.min(cur.nearest, d);
			}
		}
		return [...map.entries()].map(([type, v]) => ({ type, ...v }));
	});

	const markers = $derived<MapMarker[]>(
		dropSet ? [{ id: 'drop', lat: dropLat as number, lng: dropLng as number, kind: 'customer', label: tr('Customer drop-off', 'কাস্টমারের ড্রপ-অফ') }] : []
	);

	const isActive = (s: string) => s !== 'delivered' && s !== 'cancelled';
	const counts = $derived({
		all: requests.length,
		active: requests.filter((r) => isActive(r.status)).length,
		delivered: requests.filter((r) => r.status === 'delivered').length,
		cancelled: requests.filter((r) => r.status === 'cancelled').length
	});
	const filtered = $derived(
		statusFilter === 'active'
			? requests.filter((r) => isActive(r.status))
			: statusFilter === 'delivered'
				? requests.filter((r) => r.status === 'delivered')
				: statusFilter === 'cancelled'
					? requests.filter((r) => r.status === 'cancelled')
					: requests
	);

	// ------------------------------------------------------------------ helpers

	function vehicleLabel(t: string): string {
		switch (t.toLowerCase()) {
			case 'bike':
			case 'motorcycle': return tr('Bike', 'বাইক');
			case 'cycle':
			case 'bicycle': return tr('Bicycle', 'সাইকেল');
			case 'car': return tr('Car', 'গাড়ি');
			case 'van': return tr('Van', 'ভ্যান');
			default: return t;
		}
	}

	function km(n: number): string {
		return i18n.isBangla ? `${formatNumber(n.toFixed(1))} কিমি` : `${n.toFixed(1)} km`;
	}

	function statusBadge(s: string): { label: string; cls: string } {
		switch (s) {
			case 'placed': return { label: tr('Finding a rider', 'রাইডার খোঁজা হচ্ছে'), cls: 'bg-amber-50 text-amber-700 border-amber-200' };
			case 'rider_assigned': return { label: tr('Rider confirmed', 'রাইডার নিশ্চিত'), cls: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'picked_up': return { label: tr('Picked up', 'পিকআপ সম্পন্ন'), cls: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			case 'in_transit': return { label: tr('On the way', 'পথে আছে'), cls: 'bg-violet-50 text-violet-700 border-violet-200' };
			case 'delivered': return { label: tr('Delivered', 'ডেলিভারি সম্পন্ন'), cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'cancelled': return { label: tr('Cancelled', 'বাতিল'), cls: 'bg-rose-50 text-rose-700 border-rose-200' };
			default: return { label: tr('In progress', 'চলমান'), cls: 'bg-slate-100 text-slate-600 border-slate-200' };
		}
	}

	async function copy(value: string, label: string) {
		try {
			await navigator.clipboard.writeText(value);
			toast.success(tr(`${label} copied`, `${label} কপি হয়েছে`));
		} catch {
			toast.error(tr('Could not copy — select and copy it manually', 'কপি করা যায়নি — হাতে সিলেক্ট করে কপি করুন'));
		}
	}

	function focusField(id: string) {
		void tick().then(() => document.getElementById(id)?.focus());
	}

	// ------------------------------------------------------------------ drop-off picking

	function setDrop(lat: number, lng: number, text?: string) {
		dropLat = lat;
		dropLng = lng;
		if (text !== undefined) addressText = text;
		else if (!addressText.trim()) addressText = tr(`Dropped pin (${lat.toFixed(4)}, ${lng.toFixed(4)})`, `ম্যাপ পিন (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
		errors = { ...errors, dropoff: undefined };
	}

	function onMapClick(lat: number, lng: number) {
		if (!isInsideBangladesh(lat, lng)) {
			toast.error(tr('Please pick a point inside Bangladesh', 'বাংলাদেশের ভেতরের একটি স্থান বাছাই করুন'));
			return;
		}
		setDrop(lat, lng);
		toast.info(tr('Drop-off pin set', 'ড্রপ-অফ পিন সেট হয়েছে'));
	}

	function pickSuggestion(s: PlaceSuggestion) {
		setDrop(s.lat, s.lng, s.display_name);
		suggOpen = false;
		suggActive = -1;
	}

	function onAddressInput() {
		// typing invalidates the previously chosen point: the merchant must choose again
		dropLat = null;
		dropLng = null;
		errors = { ...errors, dropoff: undefined };
		if (searchTimer) clearTimeout(searchTimer);
		searchAbort?.abort();
		const q = addressText.trim();
		if (q.length < 2) {
			suggestions = [];
			suggOpen = false;
			return;
		}
		searchTimer = setTimeout(async () => {
			const ac = new AbortController();
			searchAbort = ac;
			searching = true;
			try {
				const items = await searchPlaces(q, i18n.isBangla, ac.signal);
				if (ac.signal.aborted) return;
				suggestions = items;
				suggOpen = items.length > 0;
				suggActive = -1;
			} catch {
				/* aborted */
			} finally {
				if (searchAbort === ac) searching = false;
			}
		}, 300);
	}

	function onAddressKey(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			if (suggOpen) {
				e.stopPropagation();
				suggOpen = false;
			}
			return;
		}
		if (!suggOpen || suggestions.length === 0) return;
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			suggActive = (suggActive + 1) % suggestions.length;
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			suggActive = (suggActive - 1 + suggestions.length) % suggestions.length;
		} else if (e.key === 'Enter' && suggActive >= 0) {
			e.preventDefault();
			pickSuggestion(suggestions[suggActive]);
		}
	}

	// ------------------------------------------------------------------ booking

	function validate(): boolean {
		const e: Partial<Record<FieldKey, string>> = {};
		if (!receiverName.trim()) e.name = tr('Enter the customer name', 'কাস্টমারের নাম দিন');
		if (!normalizeBdPhone(receiverPhone)) e.phone = tr('Enter a valid mobile number (e.g. 017XXXXXXXX)', 'সঠিক মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)');
		if (!addressText.trim()) e.dropoff = tr('Enter the delivery address', 'ডেলিভারি ঠিকানা দিন');
		else if (dropLat === null || dropLng === null || !isInsideBangladesh(dropLat, dropLng))
			e.dropoff = tr('Choose a suggestion or tap the map to set the exact drop-off point', 'একটি সাজেশন বাছুন অথবা ম্যাপে ট্যাপ করে সঠিক ড্রপ-অফ পয়েন্ট দিন');
		const w = toNum(weightKg, 0);
		if (!(w > 0 && w <= 20)) e.weight = tr('Weight must be 0.5–20 kg', 'ওজন ০.৫–২০ কেজির মধ্যে হতে হবে');
		const cod = toNum(codAmount, 0);
		if (paymentMethod === 'cod' && (cod < 0 || cod > 1_000_000)) e.cod = tr('Enter a valid amount', 'সঠিক পরিমাণ দিন');
		errors = e;
		const first = (['name', 'phone', 'dropoff', 'weight', 'cod'] as FieldKey[]).find((k) => e[k]);
		if (first) {
			focusField(`br-${first}`);
			return false;
		}
		return true;
	}

	function applyApiError(err: unknown) {
		const code = errorCode(err);
		const msg = errorText(err, '');
		const by = (en: string, bn: string) => msg || tr(en, bn);
		formError = '';
		switch (code) {
			case 'invalid_coordinates':
				errors = { ...errors, dropoff: by('Pick the customer location on the map inside Bangladesh', 'বাংলাদেশের ভেতরে ম্যাপে কাস্টমারের লোকেশন বাছাই করুন') };
				focusField('br-dropoff');
				break;
			case 'invalid_phone':
				errors = { ...errors, phone: by('Enter a valid mobile number (e.g. 017XXXXXXXX)', 'সঠিক মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)') };
				focusField('br-phone');
				break;
			case 'receiver_required':
				errors = { ...errors, name: by('Customer name and delivery address are required', 'কাস্টমারের নাম ও ডেলিভারি ঠিকানা আবশ্যক') };
				focusField('br-name');
				break;
			case 'invalid_cod':
				errors = { ...errors, cod: by('Invalid cash-on-delivery amount', 'ক্যাশ অন ডেলিভারির পরিমাণ সঠিক নয়') };
				focusField('br-cod');
				break;
			case 'invalid_weight':
				errors = { ...errors, weight: by('Invalid parcel weight', 'পার্সেলের ওজন সঠিক নয়') };
				focusField('br-weight');
				break;
			case 'address_required':
				formError = by('Your store has no saved address. Add it in Settings or contact support.', 'আপনার স্টোরের ঠিকানা সেভ করা নেই। সেটিংসে ঠিকানা দিন অথবা সাপোর্টে যোগাযোগ করুন।');
				break;
			case 'invalid_payment_method':
				formError = by('This payment method is not supported. Choose cash on delivery or prepaid.', 'এই পেমেন্ট পদ্ধতি সমর্থিত নয়। ক্যাশ অন ডেলিভারি বা প্রিপেইড বাছুন।');
				break;
			case 'staff_forbidden':
				formError = by('Your staff role cannot book paid riders. Ask the owner or a manager.', 'আপনার স্টাফ ভূমিকায় রাইডার বুক করা যাবে না। মালিক বা ম্যানেজারকে বলুন।');
				break;
			case 'merchant_required':
			case 'no_merchant':
				formError = by('No store is linked to this account.', 'এই অ্যাকাউন্টে কোনো স্টোর যুক্ত নেই।');
				break;
			default:
				formError =
					err instanceof ApiError && err.status === 0
						? errorText(err, '')
						: by('Could not book a rider right now. Please try again.', 'এখন রাইডার বুক করা যায়নি। আবার চেষ্টা করুন।');
		}
		if (formError) toast.error(formError);
	}

	async function book() {
		if (submitting) return;
		formError = '';
		if (!validate()) return;
		submitting = true;
		try {
			const res = await api.post<Omit<BookingResult, 'receiver' | 'dropoff'>>('/restaurants/my/book-rider', {
				// pickup omitted on purpose: the backend uses the saved store location and address
				receiver_name: receiverName.trim(),
				receiver_phone: normalizeBdPhone(receiverPhone),
				dropoff_address: addressText.trim(),
				dropoff_lat: dropLat,
				dropoff_lng: dropLng,
				parcel_category: category,
				weight_kg: toNum(weightKg, 1),
				is_fragile: isFragile,
				payment_method: paymentMethod,
				cod_amount_bdt: paymentMethod === 'prepaid' ? 0 : Math.max(0, toNum(codAmount, 0)),
				notes: notes.trim()
			});
			if (res.data) {
				result = { ...res.data, receiver: receiverName.trim(), dropoff: addressText.trim() };
				receiverName = '';
				receiverPhone = '';
				addressText = '';
				dropLat = null;
				dropLng = null;
				codAmount = 0;
				notes = '';
				errors = {};
				void poller.refresh(true);
			}
		} catch (e) {
			applyApiError(e);
		} finally {
			submitting = false;
		}
	}

	async function confirmCancel() {
		const req = cancelTarget;
		if (!req || cancelling) return;
		cancelling = true;
		try {
			await api.post(`/verticals/parcels/${req.id}/cancel`, { reason: 'Cancelled by merchant' });
			toast.success(tr('Rider request cancelled', 'রাইডার রিকোয়েস্ট বাতিল করা হয়েছে'));
			cancelTarget = null;
			void poller.refresh(true);
		} catch (e) {
			toast.error(errorText(e, tr('Could not cancel the request', 'রিকোয়েস্ট বাতিল করা যায়নি')));
		} finally {
			cancelling = false;
		}
	}

	onMount(() => {
		const release = clock.retain();
		void merchantStore.ready();
		poller.start();
		return () => {
			poller.stop();
			release();
			if (searchTimer) clearTimeout(searchTimer);
			searchAbort?.abort();
		};
	});

	const inputCls = 'w-full min-h-11 px-3 rounded-xl border bg-slate-50 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30';
	const labelCls = 'text-xs font-bold text-slate-600 block mb-1';
</script>

<svelte:head>
	<title>{tr('Book a rider | KAZI Merchant', 'রাইডার বুক করুন | KAZI Merchant')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<Bike class="w-7 h-7 text-[#5B4DFF]" aria-hidden="true" />
				{tr('Book an on-demand KAZI rider', 'অন-ডিমান্ড KAZI রাইডার বুক করুন')}
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{tr(
					'For phone, WhatsApp or walk-in orders: call a KAZI rider straight from your store.',
					'ফোন, হোয়াটসঅ্যাপ বা অফলাইন অর্ডারের জন্য সরাসরি আপনার স্টোর থেকে KAZI রাইডার ডাকুন।'
				)}
			</p>
		</div>
		<div class="flex items-center gap-2 flex-wrap">
			<LiveIndicator
				failed={poller.failed}
				hidden={poller.hidden}
				lastUpdated={poller.lastUpdated}
				errorMessage={poller.errorMessage}
				onretry={() => poller.refresh(true)}
			/>
			<Button variant="outline" onclick={() => poller.refresh(true)} disabled={poller.refreshing} class="rounded-xl min-h-10 text-xs font-bold cursor-pointer gap-1.5" aria-label={tr('Refresh', 'রিফ্রেশ')}>
				<RefreshCw class="w-4 h-4 {poller.refreshing ? 'animate-spin' : ''}" />
				<span class="hidden sm:inline">{tr('Refresh', 'রিফ্রেশ')}</span>
			</Button>
		</div>
	</div>

	{#if !allowed}
		<div class="p-8 rounded-3xl bg-white border border-amber-200 text-center space-y-2" role="alert">
			<AlertTriangle class="w-9 h-9 text-amber-500 mx-auto" />
			<p class="text-sm font-black text-slate-900">{tr('Your role cannot book riders', 'আপনার ভূমিকায় রাইডার বুক করা যায় না')}</p>
			<p class="text-xs text-slate-500">{tr('Ask the store owner or a manager.', 'স্টোরের মালিক বা ম্যানেজারকে বলুন।')}</p>
		</div>
	{:else}
		<!-- Anonymised nearby riders -->
		<section class="rounded-2xl border border-slate-200/80 bg-white shadow-xs p-4 space-y-3" aria-label={tr('Riders near your store', 'আপনার স্টোরের কাছের রাইডার')}>
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Radio class="w-4 h-4 text-emerald-600" aria-hidden="true" />{tr('Riders near your store', 'আপনার স্টোরের কাছের রাইডার')}
				</h2>
				<span class="text-[11px] text-slate-400">{tr('Names and phone numbers are private.', 'রাইডারের নাম ও ফোন নম্বর গোপন রাখা হয়।')}</span>
			</div>
			{#if poller.loading}
				<div class="h-16 rounded-xl bg-slate-100 animate-pulse" role="status" aria-label={tr('Loading', 'লোড হচ্ছে')}></div>
			{:else if nearbyFailed && !nearby}
				<p class="text-xs text-slate-500">{tr('Nearby rider info is unavailable right now. You can still book.', 'কাছের রাইডারের তথ্য এখন পাওয়া যাচ্ছে না। তবুও বুক করতে পারবেন।')}</p>
			{:else if nearby}
				<div class="grid grid-cols-2 md:grid-cols-4 gap-3">
					<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200">
						<div class="text-[11px] font-bold text-emerald-800">{tr('Online', 'অনলাইন')}</div>
						<div class="text-2xl font-black text-emerald-950">{formatNumber(nearby.online_count)}</div>
					</div>
					<div class="p-3 rounded-xl bg-amber-50 border border-amber-200">
						<div class="text-[11px] font-bold text-amber-800">{tr('Busy', 'ব্যস্ত')}</div>
						<div class="text-2xl font-black text-amber-950">{formatNumber(nearby.busy_count)}</div>
					</div>
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200">
						<div class="text-[11px] font-bold text-slate-600">{tr('Nearest', 'সবচেয়ে কাছে')}</div>
						<div class="text-2xl font-black text-slate-900">{nearby.nearest_distance_km !== null ? km(nearby.nearest_distance_km) : '—'}</div>
					</div>
					<div class="p-3 rounded-xl bg-violet-50 border border-violet-200">
						<div class="text-[11px] font-bold text-violet-800">{tr('Pickup in about', 'পিকআপে আসতে প্রায়')}</div>
						<div class="text-2xl font-black text-violet-950">
							{nearby.eta_minutes !== null ? tr(`${nearby.eta_minutes} min`, `${formatNumber(nearby.eta_minutes)} মি.`) : '—'}
						</div>
					</div>
				</div>
				{#if vehicleChips.length > 0}
					<ul class="flex flex-wrap gap-2" aria-label={tr('Riders by vehicle', 'যানবাহন অনুযায়ী রাইডার')}>
						{#each vehicleChips as v (v.type)}
							<li class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 text-xs font-bold text-slate-700">
								<Bike class="w-3.5 h-3.5 text-[#5B4DFF]" aria-hidden="true" />
								{vehicleLabel(v.type)} ×{formatNumber(v.count)}
								<span class="font-semibold text-slate-500">· {tr('nearest', 'সবচেয়ে কাছে')} {km(v.nearest)}</span>
							</li>
						{/each}
					</ul>
				{:else}
					<p class="text-xs text-slate-500">
						{tr(
							'No riders with a fresh location near your store right now. You can still book — we keep searching.',
							'এই মুহূর্তে আপনার স্টোরের কাছে কোনো রাইডার নেই। তবুও বুক করতে পারবেন — আমরা খুঁজতে থাকব।'
						)}
					</p>
				{/if}
			{/if}
		</section>

		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Booking form -->
			<form
				class="lg:col-span-5 rounded-3xl border border-slate-200/80 bg-white shadow-xs p-5 space-y-4 text-xs"
				onsubmit={(e) => {
					e.preventDefault();
					void book();
				}}
				novalidate
			>
				<h2 class="text-sm font-black flex items-center gap-2"><Send class="w-4 h-4 text-[#5B4DFF]" aria-hidden="true" />{tr('New rider request', 'নতুন রাইডার রিকোয়েস্ট')}</h2>

				<div class="p-3 rounded-2xl bg-violet-50/70 border border-violet-200/80 flex items-start gap-2.5">
					<Store class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" aria-hidden="true" />
					<div class="min-w-0">
						<p class="text-[10px] font-bold text-[#5B4DFF] uppercase">{tr('Pickup: your store', 'পিকআপ: আপনার স্টোর')}</p>
						<p class="font-bold text-slate-900 truncate">{profile?.name || tr('Loading…', 'লোড হচ্ছে…')}</p>
						<p class="text-[11px] text-slate-600">{profile?.address || tr('Your saved store address and location are used.', 'আপনার সেভ করা স্টোরের ঠিকানা ও লোকেশন ব্যবহার হবে।')}</p>
					</div>
				</div>

				{#if formError}
					<div class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-rose-700 font-semibold flex items-start gap-2" role="alert">
						<AlertTriangle class="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />{formError}
					</div>
				{/if}

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label for="br-name" class={labelCls}>{tr('Customer name', 'কাস্টমারের নাম')} <span class="text-rose-500" aria-hidden="true">*</span></label>
						<input
							id="br-name"
							bind:value={receiverName}
							oninput={() => (errors = { ...errors, name: undefined })}
							autocomplete="off"
							aria-required="true"
							aria-invalid={errors.name ? 'true' : undefined}
							aria-describedby={errors.name ? 'br-name-err' : undefined}
							placeholder={tr('e.g. Rafi Ahmed', 'যেমন: রাফি আহমেদ')}
							class="{inputCls} {errors.name ? 'border-rose-400 bg-rose-50/40' : 'border-slate-200'}"
						/>
						{#if errors.name}<p id="br-name-err" class="text-[11px] font-semibold text-rose-600 mt-1">{errors.name}</p>{/if}
					</div>
					<div>
						<label for="br-phone" class={labelCls}>{tr('Customer phone', 'কাস্টমারের ফোন')} <span class="text-rose-500" aria-hidden="true">*</span></label>
						<input
							id="br-phone"
							type="tel"
							inputmode="tel"
							bind:value={receiverPhone}
							oninput={() => (errors = { ...errors, phone: undefined })}
							autocomplete="off"
							aria-required="true"
							aria-invalid={errors.phone ? 'true' : undefined}
							aria-describedby={errors.phone ? 'br-phone-err' : undefined}
							placeholder="017XXXXXXXX"
							class="{inputCls} {errors.phone ? 'border-rose-400 bg-rose-50/40' : 'border-slate-200'}"
						/>
						{#if errors.phone}<p id="br-phone-err" class="text-[11px] font-semibold text-rose-600 mt-1">{errors.phone}</p>{/if}
					</div>
				</div>

				<div class="relative">
					<label for="br-dropoff" class={labelCls}>{tr('Delivery address', 'ডেলিভারি ঠিকানা')} <span class="text-rose-500" aria-hidden="true">*</span></label>
					<input
						id="br-dropoff"
						role="combobox"
						aria-expanded={suggOpen && suggestions.length > 0}
						aria-controls="br-dropoff-list"
						aria-autocomplete="list"
						aria-activedescendant={suggOpen && suggActive >= 0 ? `br-dropoff-opt-${suggActive}` : undefined}
						aria-required="true"
						aria-invalid={errors.dropoff ? 'true' : undefined}
						aria-describedby="br-dropoff-hint"
						bind:value={addressText}
						oninput={onAddressInput}
						onkeydown={onAddressKey}
						onblur={() => setTimeout(() => (suggOpen = false), 150)}
						autocomplete="off"
						placeholder={tr('Type the area / road, then pick a suggestion', 'এলাকা / রোড লিখে সাজেশন বাছুন')}
						class="{inputCls} {errors.dropoff ? 'border-rose-400 bg-rose-50/40' : 'border-slate-200'}"
					/>
					{#if searching}<Loader2 class="w-4 h-4 animate-spin text-slate-400 absolute right-3 top-9" aria-hidden="true" />{/if}
					{#if suggOpen && suggestions.length > 0}
						<ul id="br-dropoff-list" role="listbox" class="absolute z-20 left-0 right-0 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 bg-white shadow-lg">
							{#each suggestions as s, i (s.display_name + i)}
								<li
									id="br-dropoff-opt-{i}"
									role="option"
									aria-selected={suggActive === i}
									class="px-3 py-2.5 cursor-pointer text-xs {suggActive === i ? 'bg-[#5B4DFF]/10' : 'hover:bg-slate-50'}"
									onmousedown={(e) => {
										e.preventDefault();
										pickSuggestion(s);
									}}
								>
									<span class="flex items-center gap-1.5"><MapPin class="w-3.5 h-3.5 text-slate-400 shrink-0" aria-hidden="true" /><span class="line-clamp-2">{s.display_name}</span></span>
								</li>
							{/each}
						</ul>
					{/if}
					<p id="br-dropoff-hint" class="text-[11px] mt-1 {dropSet ? 'text-emerald-700 font-semibold' : 'text-slate-500'}">
						{#if dropSet}
							<span class="inline-flex items-center gap-1"><CheckCircle2 class="w-3.5 h-3.5" aria-hidden="true" />{tr('Drop-off point set', 'ড্রপ-অফ পয়েন্ট সেট হয়েছে')}</span>
						{:else}
							{tr('Pick a suggestion, an area below, or tap the map to set the exact point.', 'সাজেশন, নিচের এলাকা অথবা ম্যাপে ট্যাপ করে সঠিক পয়েন্ট দিন।')}
						{/if}
					</p>
					{#if errors.dropoff}<p class="text-[11px] font-semibold text-rose-600 mt-1" role="alert">{errors.dropoff}</p>{/if}
					<div class="flex flex-wrap gap-1.5 mt-2" role="group" aria-label={tr('Quick areas', 'দ্রুত এলাকা')}>
						{#each AREA_PRESETS as a (a.en)}
							<button
								type="button"
								onclick={() => setDrop(a.lat, a.lng, presetText(a, i18n.isBangla))}
								class="px-3 min-h-9 rounded-full text-[11px] font-bold bg-slate-100 hover:bg-[#5B4DFF]/15 text-slate-700 hover:text-[#5B4DFF] cursor-pointer"
							>
								{i18n.isBangla ? a.bn : a.en}
							</button>
						{/each}
					</div>
				</div>

				<fieldset class="space-y-1.5">
					<legend class="text-[11px] font-bold text-slate-500 mb-1">{tr('Payment', 'পেমেন্ট পদ্ধতি')}</legend>
					<div class="grid grid-cols-2 gap-2">
						<button
							type="button"
							aria-pressed={paymentMethod === 'cod'}
							onclick={() => (paymentMethod = 'cod')}
							class="flex items-center justify-center gap-1.5 min-h-11 px-3 rounded-xl border text-[11px] font-bold cursor-pointer {paymentMethod === 'cod' ? 'bg-amber-50 border-amber-400 text-amber-900' : 'bg-white border-slate-200 text-slate-600'}"
						>
							<Banknote class="w-4 h-4" aria-hidden="true" />{tr('Cash on delivery', 'ক্যাশ অন ডেলিভারি')}
						</button>
						<button
							type="button"
							aria-pressed={paymentMethod === 'prepaid'}
							onclick={() => {
								paymentMethod = 'prepaid';
								codAmount = 0;
							}}
							class="flex items-center justify-center gap-1.5 min-h-11 px-3 rounded-xl border text-[11px] font-bold cursor-pointer {paymentMethod === 'prepaid' ? 'bg-emerald-50 border-emerald-400 text-emerald-900' : 'bg-white border-slate-200 text-slate-600'}"
						>
							<CreditCard class="w-4 h-4" aria-hidden="true" />{tr('Prepaid', 'প্রিপেইড')}
						</button>
					</div>
				</fieldset>

				<div class="grid grid-cols-3 gap-2.5">
					<div>
						<label for="br-cat" class={labelCls}>{tr('Type', 'ধরন')}</label>
						<select id="br-cat" bind:value={category} class="{inputCls} border-slate-200 bg-white px-2">
							{#each CATEGORIES as [v, en, bn] (v)}<option value={v}>{tr(en, bn)}</option>{/each}
						</select>
					</div>
					<div>
						<label for="br-weight" class={labelCls}>{tr('Weight (kg)', 'ওজন (কেজি)')}</label>
						<input
							id="br-weight"
							type="number"
							step="0.5"
							min="0.5"
							max="20"
							inputmode="decimal"
							bind:value={weightKg}
							aria-invalid={errors.weight ? 'true' : undefined}
							class="{inputCls} {errors.weight ? 'border-rose-400' : 'border-slate-200'} px-2"
						/>
					</div>
					<div>
						<label for="br-cod" class="{labelCls} {paymentMethod === 'prepaid' ? 'text-slate-400' : 'text-amber-700'}">{tr('Collect (৳)', 'সংগ্রহ (৳)')}</label>
						<input
							id="br-cod"
							type="number"
							min="0"
							step="1"
							inputmode="decimal"
							bind:value={codAmount}
							disabled={paymentMethod === 'prepaid'}
							aria-invalid={errors.cod ? 'true' : undefined}
							class="{inputCls} font-mono font-bold px-2 {paymentMethod === 'prepaid' ? 'border-slate-200 bg-slate-100 text-slate-400' : errors.cod ? 'border-rose-400' : 'border-amber-300 bg-amber-50/40'}"
						/>
					</div>
				</div>
				{#if errors.weight}<p class="text-[11px] font-semibold text-rose-600 -mt-2" role="alert">{errors.weight}</p>{/if}
				{#if errors.cod}<p class="text-[11px] font-semibold text-rose-600 -mt-2" role="alert">{errors.cod}</p>{/if}

				<div>
					<label for="br-notes" class={labelCls}>{tr('Note for the rider (optional)', 'রাইডারের জন্য নির্দেশনা (ঐচ্ছিক)')}</label>
					<input id="br-notes" bind:value={notes} maxlength="500" class="{inputCls} border-slate-200" placeholder={tr('e.g. hot food, handle carefully', 'যেমন: গরম খাবার, সাবধানে নেবেন')} />
				</div>

				<label class="flex items-center gap-2.5 p-3 rounded-xl bg-amber-50 border border-amber-200 cursor-pointer min-h-11">
					<input type="checkbox" bind:checked={isFragile} class="w-5 h-5 accent-amber-600" />
					<AlertTriangle class="w-4 h-4 text-amber-600" aria-hidden="true" />
					<span class="font-bold text-amber-900">{tr('Fragile / liquid — extra care', 'ভঙ্গুর / লিকুইড — বিশেষ সুরক্ষা')}</span>
				</label>

				<div class="p-3.5 rounded-2xl bg-[#5B4DFF]/5 border border-[#5B4DFF]/20 flex items-start gap-2.5">
					<Navigation class="w-4 h-4 text-[#5B4DFF] shrink-0 mt-0.5" aria-hidden="true" />
					<p class="text-[11px] text-slate-600">
						{tr(
							'The delivery fee is calculated by KAZI from the real distance and shown right after you book.',
							'ডেলিভারি ফি আসল দূরত্ব ধরে KAZI হিসাব করে — বুক করার পরপরই দেখানো হবে।'
						)}
					</p>
				</div>

				<Button type="submit" disabled={submitting} class="w-full min-h-12 rounded-2xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-black text-sm cursor-pointer shadow-sm">
					{#if submitting}
						<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />{tr('Finding a rider…', 'রাইডার খোঁজা হচ্ছে…')}
					{:else}
						<Bike class="w-4 h-4 mr-1.5" />{tr('Book KAZI rider', 'KAZI রাইডার বুক করুন')}
					{/if}
				</Button>
			</form>

			<!-- Map + requests -->
			<div class="lg:col-span-7 space-y-6">
				<section class="rounded-3xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
					<div class="px-5 pt-4 pb-2 flex items-center justify-between gap-2">
						<h2 class="text-sm font-bold flex items-center gap-1.5"><MapPin class="w-4 h-4 text-[#5B4DFF]" aria-hidden="true" />{tr('Tap the map to set the drop-off', 'ম্যাপে ট্যাপ করে ড্রপ-অফ দিন')}</h2>
					</div>
					<div class="p-3">
						<LeafletMap zoom={12} {markers} fitBounds={dropSet} height="h-64" {onMapClick} />
					</div>
				</section>

				<section class="rounded-3xl border border-slate-200/80 bg-white shadow-xs">
					<div class="p-5 border-b border-slate-100 space-y-3">
						<h2 class="text-sm font-black flex items-center gap-2"><Package class="w-4 h-4 text-[#5B4DFF]" aria-hidden="true" />{tr(`Your rider requests (${requests.length})`, `আপনার রাইডার রিকোয়েস্ট (${formatNumber(requests.length)})`)}</h2>
						<div class="flex items-center gap-1.5 flex-wrap" role="group" aria-label={tr('Filter requests', 'রিকোয়েস্ট ফিল্টার')}>
							{#each [['all', 'All', 'সব'], ['active', 'Active', 'চলমান'], ['delivered', 'Done', 'সম্পন্ন'], ['cancelled', 'Cancelled', 'বাতিল']] as [k, en, bn] (k)}
								<button
									type="button"
									aria-pressed={statusFilter === k}
									onclick={() => (statusFilter = k as Filter)}
									class="px-3.5 min-h-10 rounded-xl text-[11px] font-bold cursor-pointer {statusFilter === k ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-600 hover:bg-slate-200/80'}"
								>
									{tr(en, bn)} ({formatNumber(counts[k as Filter])})
								</button>
							{/each}
						</div>
					</div>

					<div class="p-4">
						{#if poller.loading}
							<div class="space-y-3" role="status" aria-label={tr('Loading', 'লোড হচ্ছে')}>
								<div class="h-24 rounded-2xl bg-slate-100 animate-pulse"></div>
								<div class="h-24 rounded-2xl bg-slate-100 animate-pulse"></div>
							</div>
						{:else if requests.length === 0}
							<div class="py-10 text-center space-y-2">
								<Bike class="w-9 h-9 text-slate-300 mx-auto" />
								<p class="text-xs font-bold text-slate-600">{tr('No rider booked yet', 'এখনো কোনো রাইডার বুক করা হয়নি')}</p>
								<p class="text-[11px] text-slate-400">{tr('Fill in the form to call your first rider.', 'ফর্ম পূরণ করে প্রথম রাইডার ডাকুন।')}</p>
							</div>
						{:else if filtered.length === 0}
							<div class="py-10 text-center space-y-2">
								<Package class="w-8 h-8 text-slate-300 mx-auto" />
								<p class="text-xs font-bold text-slate-600">{tr('No requests in this filter', 'এই ফিল্টারে কোনো রিকোয়েস্ট নেই')}</p>
								<button type="button" onclick={() => (statusFilter = 'all')} class="text-[11px] font-bold text-[#5B4DFF] hover:underline cursor-pointer min-h-10">{tr('Show all', 'সব দেখুন')}</button>
							</div>
						{:else}
							<ul class="space-y-3">
								{#each filtered as req (req.id)}
									{@const st = statusBadge(req.status)}
									<li class="p-4 rounded-2xl border border-slate-200 bg-slate-50/50 space-y-3">
										<div class="flex flex-wrap items-center justify-between gap-2">
											<div class="flex items-center gap-2 flex-wrap">
												<span class="font-mono text-xs font-black text-[#5B4DFF]">#{req.tracking_code}</span>
												<span class="text-[10px] font-bold px-2 py-0.5 rounded-full border {st.cls}">{st.label}</span>
												{#if toNum(req.cod_amount) > 0}
													<span class="text-[10px] font-mono font-bold px-2 py-0.5 rounded-full bg-amber-50 text-amber-800 border border-amber-200">COD {formatPaisa(req.cod_amount)}</span>
												{:else}
													<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 border border-emerald-200">{tr('Prepaid', 'প্রিপেইড')}</span>
												{/if}
											</div>
											<span class="font-mono text-sm font-black text-slate-900">{tr('Fee', 'ফি')}: {formatPaisa(req.delivery_fee)}</span>
										</div>
										<p class="text-xs text-slate-700"><b>{req.receiver_name}</b> ({req.receiver_phone}) · {req.dropoff_address}</p>

										{#if isActive(req.status)}
											<div class="flex flex-wrap items-center gap-2 text-[11px]">
												{#if req.pickup_pin}
													<button type="button" onclick={() => copy(req.pickup_pin as string, tr('Pickup PIN', 'পিকআপ পিন'))} class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-lg bg-amber-100 text-amber-900 font-mono font-black cursor-pointer" aria-label={tr(`Copy pickup PIN ${req.pickup_pin}`, `পিকআপ পিন ${req.pickup_pin} কপি করুন`)}>
														<KeyRound class="w-3.5 h-3.5" aria-hidden="true" />{tr('Pickup PIN', 'পিকআপ পিন')}: {req.pickup_pin}<Copy class="w-3 h-3" aria-hidden="true" />
													</button>
												{/if}
												{#if req.delivery_otp}
													<button type="button" onclick={() => copy(req.delivery_otp as string, tr('Delivery OTP', 'ডেলিভারি ওটিপি'))} class="inline-flex items-center gap-1.5 px-3 min-h-10 rounded-lg bg-emerald-100 text-emerald-900 font-mono font-black cursor-pointer" aria-label={tr(`Copy delivery OTP ${req.delivery_otp}`, `ডেলিভারি ওটিপি ${req.delivery_otp} কপি করুন`)}>
														<ShieldCheck class="w-3.5 h-3.5" aria-hidden="true" />{tr('Customer OTP', 'কাস্টমার ওটিপি')}: {req.delivery_otp}<Copy class="w-3 h-3" aria-hidden="true" />
													</button>
												{/if}
											</div>
										{/if}

										<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-200/70">
											{#if req.driver_id}
												<div class="flex items-center gap-2 text-xs">
													<CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0" aria-hidden="true" />
													<span class="font-bold text-slate-900">{req.driver_name || tr('KAZI rider', 'KAZI রাইডার')}</span>
													{#if req.driver_vehicle_number}<span class="text-slate-500">({req.driver_vehicle_number})</span>{/if}
												</div>
											{:else if req.status === 'placed'}
												<span class="text-[11px] text-amber-700 font-semibold flex items-center gap-1.5"><Loader2 class="w-3.5 h-3.5 animate-spin" aria-hidden="true" />{tr('Looking for an online rider…', 'অনলাইন রাইডার খোঁজা হচ্ছে…')}</span>
											{:else}
												<span class="text-[11px] text-slate-400 inline-flex items-center gap-1"><Clock class="w-3 h-3" aria-hidden="true" />{new Date(req.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', { timeZone: 'Asia/Dhaka' })}</span>
											{/if}

											{#if req.status === 'placed' || req.status === 'rider_assigned'}
												<button
													type="button"
													onclick={() => (cancelTarget = req)}
													class="inline-flex items-center gap-1 px-3 min-h-10 text-[11px] font-bold text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer"
													aria-label={tr(`Cancel rider request ${req.tracking_code}`, `রাইডার রিকোয়েস্ট ${req.tracking_code} বাতিল করুন`)}
												>
													<XCircle class="w-4 h-4" aria-hidden="true" />{tr('Cancel', 'বাতিল করুন')}
												</button>
											{/if}
										</div>
									</li>
								{/each}
							</ul>
						{/if}
					</div>
				</section>
			</div>
		</div>
	{/if}
</div>

<!-- Booking success: copyable tracking code, PIN and OTP (never the rider phone) -->
<ConfirmDialog
	open={result !== null}
	tone="info"
	title={result?.assigned ? tr('Rider confirmed!', 'রাইডার নিশ্চিত হয়েছে!') : tr('Rider request created', 'রাইডার রিকোয়েস্ট তৈরি হয়েছে')}
	confirmLabel={tr('Done', 'ঠিক আছে')}
	cancelLabel={tr('Close', 'বন্ধ করুন')}
	onconfirm={() => (result = null)}
	oncancel={() => (result = null)}
>
	{#if result}
		{@const r = result}
		<p class="text-xs text-slate-600">
			{#if r.assigned && r.driver}
				{tr(
					`${r.driver.full_name ?? 'A rider'}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ''} ${r.driver.vehicle_number})` : ''} is heading to your store.`,
					`${r.driver.full_name ?? 'একজন রাইডার'}${r.driver.vehicle_number ? ` (${r.driver.vehicle_type ?? ''} ${r.driver.vehicle_number})` : ''} আপনার স্টোরে আসছেন।`
				)}
			{:else}
				{tr('No rider accepted yet — nearby riders are being notified. You will see the rider here once assigned.', 'এখনো কোনো রাইডার নেননি — কাছের রাইডারদের জানানো হচ্ছে। রাইডার নির্ধারিত হলে এখানে দেখতে পাবেন।')}
			{/if}
		</p>

		<div class="rounded-xl border border-slate-200 divide-y divide-slate-100 text-xs">
			<div class="flex items-center justify-between gap-2 p-3">
				<div class="min-w-0">
					<div class="text-[10px] font-bold text-slate-500 uppercase">{tr('Tracking code', 'ট্র্যাকিং কোড')}</div>
					<div class="font-mono font-black text-sm text-[#5B4DFF] break-all">{r.tracking_code}</div>
				</div>
				<button type="button" data-autofocus onclick={() => copy(r.tracking_code, tr('Tracking code', 'ট্র্যাকিং কোড'))} class="w-11 h-11 shrink-0 rounded-xl border border-slate-200 hover:bg-slate-50 flex items-center justify-center cursor-pointer" aria-label={tr('Copy tracking code', 'ট্র্যাকিং কোড কপি করুন')}>
					<Copy class="w-4 h-4" />
				</button>
			</div>
			{#if r.pickup_pin}
				<div class="flex items-center justify-between gap-2 p-3 bg-amber-50/50">
					<div>
						<div class="text-[10px] font-bold text-amber-800 uppercase">{tr('Pickup PIN — tell the rider', 'পিকআপ পিন — রাইডারকে বলুন')}</div>
						<div class="font-mono font-black text-xl tracking-widest text-amber-950">{r.pickup_pin}</div>
					</div>
					<button type="button" onclick={() => copy(r.pickup_pin as string, tr('Pickup PIN', 'পিকআপ পিন'))} class="w-11 h-11 shrink-0 rounded-xl border border-amber-200 hover:bg-amber-100 flex items-center justify-center cursor-pointer" aria-label={tr('Copy pickup PIN', 'পিকআপ পিন কপি করুন')}>
						<Copy class="w-4 h-4" />
					</button>
				</div>
			{/if}
			{#if r.delivery_otp}
				<div class="flex items-center justify-between gap-2 p-3 bg-emerald-50/50">
					<div>
						<div class="text-[10px] font-bold text-emerald-800 uppercase">{tr('Customer OTP — give to the customer', 'কাস্টমার ওটিপি — কাস্টমারকে দিন')}</div>
						<div class="font-mono font-black text-xl tracking-widest text-emerald-950">{r.delivery_otp}</div>
					</div>
					<button type="button" onclick={() => copy(r.delivery_otp as string, tr('Delivery OTP', 'ডেলিভারি ওটিপি'))} class="w-11 h-11 shrink-0 rounded-xl border border-emerald-200 hover:bg-emerald-100 flex items-center justify-center cursor-pointer" aria-label={tr('Copy delivery OTP', 'ডেলিভারি ওটিপি কপি করুন')}>
						<Copy class="w-4 h-4" />
					</button>
				</div>
			{/if}
			<div class="flex items-center justify-between gap-2 p-3">
				<span class="text-slate-500">{tr('Delivery fee', 'ডেলিভারি ফি')}</span>
				<span class="font-mono font-black text-slate-900">
					{r.delivery_fee_bdt !== undefined ? formatMoney(r.delivery_fee_bdt) : r.delivery_fee !== undefined ? formatPaisa(r.delivery_fee) : '—'}
					{#if r.distance_km}<span class="text-slate-400 font-semibold"> · {km(toNum(r.distance_km))}</span>{/if}
				</span>
			</div>
			<div class="p-3 text-slate-600">
				<b>{r.receiver}</b> · {r.dropoff}
			</div>
		</div>
		<p class="text-[11px] text-slate-500">{tr('Share the OTP only with the customer. The rider asks for it at delivery.', 'ওটিপি শুধু কাস্টমারকে দিন। ডেলিভারির সময় রাইডার এটি চাইবেন।')}</p>
	{/if}
</ConfirmDialog>

<ConfirmDialog
	open={cancelTarget !== null}
	tone="danger"
	busy={cancelling}
	title={tr('Cancel this rider request?', 'এই রাইডার রিকোয়েস্ট বাতিল করবেন?')}
	confirmLabel={tr('Yes, cancel request', 'হ্যাঁ, বাতিল করুন')}
	cancelLabel={tr('Keep it', 'রেখে দিন')}
	onconfirm={confirmCancel}
	oncancel={() => (cancelTarget = null)}
>
	{#if cancelTarget}
		<p>
			{tr(`Tracking #${cancelTarget.tracking_code} for ${cancelTarget.receiver_name} will be cancelled.`, `${cancelTarget.receiver_name} এর ট্র্যাকিং #${cancelTarget.tracking_code} বাতিল হবে।`)}
		</p>
	{/if}
</ConfirmDialog>
