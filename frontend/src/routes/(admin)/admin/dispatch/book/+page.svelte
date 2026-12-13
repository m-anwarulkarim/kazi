<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import {
		ArrowLeft,
		Car,
		Package,
		Star,
		Search,
		ChevronDown,
		MapPin,
		Check,
		AlertTriangle,
		RefreshCw,
		Loader2,
		Send
	} from 'lucide-svelte';
	import { i18n, t as translate } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { dhakaPresetsFromAreas } from '../_lib/types';
	import { AREA_PRESETS, loadAreaPresets } from '$lib/data/service-areas.svelte';
	import { formatBDT, formatDigits } from '../_lib/helpers';
	import {
		buildSuccess,
		dispatchGet,
		dispatchPost,
		driverStatusText,
		emptyPlace,
		formatAge,
		loadPrefs,
		localizeMessage,
		normalizeBdPhone,
		placeFromPreset,
		placeHasCoords,
		savePrefs,
		searchPlaces,
		toAsciiDigits,
		type BookKind,
		type BookingDriver,
		type BookingSuccess,
		type Estimate,
		type LocationSuggestion,
		type Place
	} from '../_lib/booking';
	import BookingSuccessDialog from '../_components/BookingSuccessDialog.svelte';
	import { fieldErrorClass, sanitizeErrorMessage, scrollToFirstError } from '$lib/utils/form-errors';
	import { Button } from '$lib/components/ui/button/index.js';

	let isBn = $derived(i18n.isBangla);
	const t = (en: string, bn?: string) => (bn === undefined ? translate(en) : isBn ? bn : en);

	type PlaceKey = 'pickup' | 'dropoff';

	const initialMode: BookKind = page.url.searchParams.get('mode') === 'parcel' ? 'parcel' : 'ride';
	let mode = $state<BookKind>(initialMode);

	/* ---------------- form state ---------------- */
	let places = $state<Record<PlaceKey, Place>>({ pickup: emptyPlace(), dropoff: emptyPlace() });
	let ride = $state({ phone: '', vehicle: 'bike', payment: 'cash', driverId: '' });
	let parcel = $state({
		senderName: '',
		senderPhone: '',
		receiverName: '',
		receiverPhone: '',
		category: 'document',
		weight: '1',
		cod: '0',
		fragile: false,
		notes: '',
		driverId: ''
	});
	let touched = $state<Record<string, boolean>>({});
	let attempted = $state(false);
	let serverErr = $state<Record<string, string>>({});
	let banner = $state('');
	let submitting = $state(false);

	let successOpen = $state(false);
	let success = $state<BookingSuccess | null>(null);
	let offlineConfirm = $state<{ name: string } | null>(null);
	let selectedDriver = $state<BookingDriver | null>(null);

	function resetForm() {
		const prefs = loadPrefs();
		places = { pickup: emptyPlace(), dropoff: emptyPlace() };
		ride = {
			phone: '',
			vehicle: ['bike', 'car', 'premium', 'shuttle'].includes(prefs.vehicle ?? '')
				? (prefs.vehicle as string)
				: 'bike',
			payment: ['cash', 'bkash', 'nagad', 'wallet'].includes(prefs.payment ?? '')
				? (prefs.payment as string)
				: 'cash',
			driverId: ''
		};
		parcel = {
			senderName: '',
			senderPhone: '',
			receiverName: '',
			receiverPhone: '',
			category: 'document',
			weight: '1',
			cod: '0',
			fragile: false,
			notes: '',
			driverId: ''
		};
		touched = {};
		attempted = false;
		serverErr = {};
		banner = '';
		selectedDriver = null;
		pickerOpen = false;
		driverQuery = '';
		suggOpen = null;
		offlineConfirm = null;
		est = null;
		estState = 'idle';
	}

	onMount(() => {
		resetForm();
		void loadAreaPresets();
		void loadDrivers();
	});

	function switchMode(next: BookKind) {
		if (mode === next) return;
		mode = next;
		selectedDriver = null;
		serverErr = {};
		banner = '';
		void loadDrivers();
	}

	/* ---------------- validation ---------------- */
	function phoneError(raw: string, required: boolean): string {
		const v = raw.trim();
		if (!v) return required ? t('p4_phone_number_is_required') : '';
		return normalizeBdPhone(v) ? '' : t('p4_enter_a_valid_bangladesh_mobile_number');
	}

	function weightValue(): number | null {
		const n = Number(toAsciiDigits(parcel.weight));
		return Number.isFinite(n) && n >= 0.1 && n <= 100 ? n : null;
	}

	let errors = $derived.by(() => {
		const e: Record<string, string> = {};
		for (const k of ['pickup', 'dropoff'] as PlaceKey[]) {
			const p = places[k];
			if (!p.text.trim()) e[k] = t('p4_address_is_required');
			else if (!placeHasCoords(p)) e[k] = t('p4_pick_a_suggestion_or_preset_so');
		}
		if (mode === 'ride') {
			const m = phoneError(ride.phone, true);
			if (m) e.ride_phone = m;
		} else {
			if (!parcel.receiverName.trim()) e.receiver_name = t('p4_receiver_name_is_required');
			const rp = phoneError(parcel.receiverPhone, true);
			if (rp) e.receiver_phone = rp;
			const sp = phoneError(parcel.senderPhone, false);
			if (sp) e.sender_phone = sp;
			if (weightValue() === null) e.weight = t('p4_weight_must_be_0_1_100');
			const cod = Number(toAsciiDigits(parcel.cod || '0'));
			if (!Number.isFinite(cod) || cod < 0 || cod > 500000 || !Number.isInteger(cod))
				e.cod = t('p4_cod_must_be_a_whole_amount');
			if (parcel.notes.length > 300) e.notes = t('p4_max_300_characters');
		}
		return e;
	});

	function fieldErr(key: string): string {
		if (serverErr[key]) return serverErr[key];
		return touched[key] || attempted ? (errors[key] ?? '') : '';
	}
	function touch(key: string) {
		touched[key] = true;
	}
	function edited(key: string) {
		if (serverErr[key]) {
			const { [key]: _drop, ...rest } = serverErr;
			serverErr = rest;
		}
		banner = '';
	}

	/* ---------------- estimate ---------------- */
	let est = $state<Estimate | null>(null);
	let estState = $state<'idle' | 'loading' | 'ok' | 'error'>('idle');
	let estError = $state('');
	let estNonce = $state(0);

	let estReq = $derived.by(() => {
		if (!placeHasCoords(places.pickup) || !placeHasCoords(places.dropoff)) return null;
		const base = {
			pickup_lat: places.pickup.lat,
			pickup_lng: places.pickup.lng,
			dropoff_lat: places.dropoff.lat,
			dropoff_lng: places.dropoff.lng
		};
		if (mode === 'ride') return { type: 'ride', vehicle_type: ride.vehicle, ...base };
		const w = weightValue();
		if (w === null) return null;
		return { type: 'parcel', weight_kg: w, is_fragile: parcel.fragile, ...base };
	});

	$effect(() => {
		const req = estReq;
		void estNonce;
		if (!req) {
			est = null;
			estState = 'idle';
			return;
		}
		est = null;
		estState = 'loading';
		estError = '';
		const ac = new AbortController();
		const timer = setTimeout(async () => {
			try {
				const res = await dispatchPost<Estimate>('/admin/dispatch/estimate', req, ac.signal);
				if (ac.signal.aborted) return;
				if (res.ok && res.data && Number.isFinite(Number(res.data.fare_bdt ?? res.data.fare_paisa))) {
					est = res.data;
					estState = 'ok';
				} else {
					estState = 'error';
					const f = res.failure;
					estError =
						f?.code === 'invalid_coordinates'
							? t('p4_these_locations_can_t_be_priced')
							: sanitizeErrorMessage(localizeMessage(f?.message, isBn), t('p4_could_not_calculate_the_fare'));
				}
			} catch (e) {
				if ((e as { name?: string })?.name === 'AbortError') return;
				estState = 'error';
				estError = t('p4_could_not_calculate_the_fare');
			}
		}, 400);
		return () => {
			clearTimeout(timer);
			ac.abort();
		};
	});

	let fareBdt = $derived(est ? Number(est.fare_bdt ?? Number(est.fare_paisa) / 100) : null);

	/* ---------------- address autocomplete ---------------- */
	let suggOpen = $state<PlaceKey | null>(null);
	let suggItems = $state<LocationSuggestion[]>([]);
	let suggActive = $state(-1);
	let suggLoading = $state(false);
	let suggTimer: ReturnType<typeof setTimeout> | null = null;
	let suggAbort: AbortController | null = null;
	let blurTimer: ReturnType<typeof setTimeout> | null = null;

	const presets = $derived(dhakaPresetsFromAreas(AREA_PRESETS));

	function searchPlacesLocal(q: string): LocationSuggestion[] {
		const n = q.trim().toLowerCase();
		return presets
			.filter(
				(p) =>
					p.nameEn.toLowerCase().includes(n) ||
					p.nameBn.toLowerCase().includes(n) ||
					p.aliases.some((a) => a.toLowerCase().includes(n))
			)
			.map((p) => ({ display_name: isBn ? p.addressBn : p.addressEn, lat: p.lat, lng: p.lng, preset: true }));
	}

	function onAddressInput(key: PlaceKey, value: string) {
		places[key] = { text: value, lat: null, lng: null };
		edited(key);
		suggOpen = key;
		suggActive = -1;
		if (suggTimer) clearTimeout(suggTimer);
		suggAbort?.abort();
		if (value.trim().length < 2) {
			suggItems = [];
			suggLoading = false;
			return;
		}
		suggItems = searchPlacesLocal(value);
		suggLoading = value.trim().length >= 3;
		suggTimer = setTimeout(async () => {
			const ac = new AbortController();
			suggAbort = ac;
			try {
				const items = await searchPlaces(value, isBn, ac.signal);
				if (ac.signal.aborted || suggOpen !== key) return;
				suggItems = items;
			} catch {
				/* aborted */
			} finally {
				if (!ac.signal.aborted) suggLoading = false;
			}
		}, 300);
	}

	function selectSuggestion(key: PlaceKey, item: LocationSuggestion) {
		places[key] = { text: item.display_name, lat: item.lat, lng: item.lng };
		edited(key);
		closeSuggestions();
	}

	function closeSuggestions() {
		suggOpen = null;
		suggItems = [];
		suggActive = -1;
		suggLoading = false;
		if (suggTimer) clearTimeout(suggTimer);
		suggAbort?.abort();
	}

	function onAddressKey(e: KeyboardEvent, key: PlaceKey) {
		if (suggOpen !== key || suggItems.length === 0) {
			if (e.key === 'Escape' && suggOpen === key) closeSuggestions();
			return;
		}
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			suggActive = (suggActive + 1) % suggItems.length;
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			suggActive = (suggActive - 1 + suggItems.length) % suggItems.length;
		} else if (e.key === 'Enter' && suggActive >= 0) {
			e.preventDefault();
			selectSuggestion(key, suggItems[suggActive]);
		} else if (e.key === 'Escape') {
			closeSuggestions();
		}
	}

	function onAddressBlur(key: PlaceKey) {
		touch(key);
		if (blurTimer) clearTimeout(blurTimer);
		blurTimer = setTimeout(() => {
			if (suggOpen === key) closeSuggestions();
		}, 150);
	}

	/* ---------------- driver picker ---------------- */
	let pickerOpen = $state(false);
	let driverQuery = $state('');
	let driverList = $state<BookingDriver[]>([]);
	let driversLoading = $state(false);
	let driversError = $state(false);

	let shownDrivers = $derived.by(() => {
		const q = driverQuery.trim().toLowerCase();
		if (!q) return driverList;
		return driverList.filter((d) =>
			[d.full_name, d.phone, d.vehicle_number, d.vehicle_type].some((v) =>
				String(v ?? '')
					.toLowerCase()
					.includes(q)
			)
		);
	});

	async function loadDrivers() {
		driversLoading = true;
		driversError = false;
		try {
			const res = await dispatchGet<{ drivers: BookingDriver[] }>(`/admin/dispatch/drivers?entity_type=${mode}`);
			if (res.ok && Array.isArray(res.data?.drivers)) {
				driverList = res.data.drivers;
			} else {
				driversError = true;
			}
		} catch {
			driversError = true;
		} finally {
			driversLoading = false;
		}
	}

	function togglePicker() {
		pickerOpen = !pickerOpen;
		if (pickerOpen) {
			driverQuery = '';
			void loadDrivers();
		}
	}

	let currentDriverId = $derived(mode === 'ride' ? ride.driverId : parcel.driverId);

	function chooseDriver(d: BookingDriver | null) {
		if (mode === 'ride') ride.driverId = d?.id ?? '';
		else parcel.driverId = d?.id ?? '';
		selectedDriver = d;
		pickerOpen = false;
		edited('driver');
	}

	function statusDot(st: string) {
		const s = (st || '').toLowerCase();
		return s === 'online' ? 'bg-emerald-500' : s === 'busy' ? 'bg-amber-500' : 'bg-slate-400';
	}

	/* ---------------- submit ---------------- */
	const FIELD_ORDER = [
		'ride_phone',
		'pickup',
		'dropoff',
		'sender_phone',
		'receiver_name',
		'receiver_phone',
		'weight',
		'cod',
		'notes'
	];

	function buildPayload(force: boolean) {
		const base = {
			pickup_address: places.pickup.text.trim(),
			pickup_lat: places.pickup.lat,
			pickup_lng: places.pickup.lng,
			dropoff_address: places.dropoff.text.trim(),
			dropoff_lat: places.dropoff.lat,
			dropoff_lng: places.dropoff.lng
		};
		if (mode === 'ride') {
			return {
				...base,
				customer_phone: normalizeBdPhone(ride.phone) ?? ride.phone.trim(),
				vehicle_type: ride.vehicle,
				payment_method: ride.payment,
				driver_id: ride.driverId,
				...(force ? { force_offline: true } : {})
			};
		}
		return {
			...base,
			sender_name: parcel.senderName.trim(),
			sender_phone: parcel.senderPhone.trim()
				? (normalizeBdPhone(parcel.senderPhone) ?? parcel.senderPhone.trim())
				: '',
			receiver_name: parcel.receiverName.trim(),
			receiver_phone: normalizeBdPhone(parcel.receiverPhone) ?? parcel.receiverPhone.trim(),
			parcel_category: parcel.category,
			weight_kg: weightValue() ?? 1,
			cod_amount_bdt: Number(toAsciiDigits(parcel.cod || '0')) || 0,
			is_fragile: parcel.fragile,
			driver_id: parcel.driverId,
			notes: parcel.notes.trim(),
			...(force ? { force_offline: true } : {})
		};
	}

	async function submit(force = false) {
		if (submitting) return;
		attempted = true;
		banner = '';
		if (Object.keys(errors).length > 0) {
			void scrollToFirstError(errors, FIELD_ORDER);
			return;
		}
		if (estState !== 'ok') return;

		submitting = true;
		const kind = mode;
		try {
			const res = await dispatchPost<any>(
				kind === 'ride' ? '/admin/dispatch/book-ride' : '/admin/dispatch/book-parcel',
				buildPayload(force)
			);
			if (res.ok) {
				const p = places;
				const customerName = kind === 'parcel' ? parcel.senderName.trim() : '';
				const customerPhone =
					kind === 'ride'
						? (normalizeBdPhone(ride.phone) ?? ride.phone)
						: parcel.senderPhone.trim()
							? (normalizeBdPhone(parcel.senderPhone) ?? '')
							: '';
				success = buildSuccess(kind, res.data, {
					customerName,
					customerPhone,
					fareBdt,
					pickup: p.pickup.text.trim(),
					dropoff: p.dropoff.text.trim(),
					driverName: selectedDriver?.full_name ?? ''
				});
				if (kind === 'ride') savePrefs({ vehicle: ride.vehicle, payment: ride.payment });
				successOpen = true;
				return;
			}
			handleFailure(res.failure!, kind);
		} finally {
			submitting = false;
		}
	}

	function handleFailure(
		f: NonNullable<Awaited<ReturnType<typeof dispatchPost>>['failure']>,
		kind: BookKind
	) {
		const msg = sanitizeErrorMessage(localizeMessage(f.message, isBn), t('p4_booking_failed_please_try_again'));
		const field = typeof f.extra?.field === 'string' ? (f.extra.field as string) : '';
		switch (f.code) {
			case 'driver_offline':
				offlineConfirm = { name: selectedDriver?.full_name ?? t('p4_this_rider') };
				return;
			case 'active_ride_exists': {
				const who = String(f.extra?.customer_name ?? f.extra?.passenger_name ?? '');
				banner = (who && !msg.includes(who) ? `${who}: ` : '') + (msg || t('p4_this_customer_already_has_an_active'));
				serverErr = { ...serverErr, ride_phone: t('p4_this_customer_already_has_an_active_2') };
				void scrollToFirstError(serverErr, FIELD_ORDER);
				return;
			}
			case 'invalid_phone': {
				const target =
					field && FIELD_ORDER.includes(field)
						? [field]
						: kind === 'ride'
							? ['ride_phone']
							: ['receiver_phone', ...(parcel.senderPhone.trim() ? ['sender_phone'] : [])];
				const text = msg || t('p4_invalid_phone_number');
				const next = { ...serverErr };
				for (const k of target) next[k] = text;
				serverErr = next;
				banner = text;
				void scrollToFirstError(serverErr, FIELD_ORDER);
				return;
			}
			case 'invalid_coordinates': {
				const text = t('p4_pick_a_suggestion_or_preset_so');
				const target: PlaceKey[] = field === 'pickup' || field === 'dropoff' ? [field] : ['pickup', 'dropoff'];
				const next = { ...serverErr };
				for (const k of target) next[k] = text;
				serverErr = next;
				banner = msg || text;
				void scrollToFirstError(serverErr, FIELD_ORDER);
				return;
			}
			case 'driver_unavailable':
				serverErr = { ...serverErr, driver: msg };
				banner = msg || t('p4_that_rider_is_not_available');
				void scrollToFirstError(serverErr);
				return;
			case 'network':
				banner = t('p4_could_not_reach_the_server_check');
				return;
			default:
				banner = msg || t('p4_booking_failed_please_try_again');
		}
	}

	const inputBase =
		'w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40';
	const labelCls = 'text-xs font-bold text-slate-700 block mb-1';

	function presetActive(key: PlaceKey, lat: number, lng: number) {
		const p = places[key];
		return p.lat === lat && p.lng === lng;
	}

	const mm = (n: number | undefined) => (n && n > 0 ? formatBDT(n) : '');
	let breakdownRows = $derived.by(() => {
		const b = est?.breakdown;
		if (!b) return [] as { l: string; v: string }[];
		return [
			{ l: t('p4_base_fare'), v: mm(b.base_paisa) },
			{ l: t('p4_distance'), v: mm(b.distance_paisa) },
			{ l: t('p4_time'), v: mm(b.time_paisa) },
			{ l: t('p4_weight'), v: mm(b.weight_paisa) },
			{ l: t('p4_fragile'), v: mm(b.fragile_paisa) }
		].filter((r) => r.v);
	});

	let submitHint = $derived.by(() => {
		if (estState === 'loading') return t('p4_calculating_fare');
		if (estState === 'idle') return t('p4_pick_pickup_and_destination_to_get');
		if (estState === 'error') return t('p4_fix_the_fare_error_to_continue');
		return '';
	});
</script>

<svelte:head>
	<title>{mode === 'ride' ? 'Book Ride' : 'Book Parcel'} | Dispatch Center</title>
</svelte:head>

{#snippet fieldError(key: string)}
	{#if fieldErr(key)}
		<p class="mt-1 text-xs font-medium text-red-600" role="alert">{fieldErr(key)}</p>
	{/if}
{/snippet}

{#snippet addressField(key: PlaceKey, label: string)}
	{@const p = places[key]}
	<div class="relative" data-field={key}>
		<label for="bk-{key}" class={labelCls}>
			{label} <span class="text-rose-500">*</span>
		</label>
		<input
			id="bk-{key}"
			type="text"
			value={p.text}
			oninput={(e) => onAddressInput(key, e.currentTarget.value)}
			onkeydown={(e) => onAddressKey(e, key)}
			onblur={() => onAddressBlur(key)}
			placeholder={t('p4_type_an_area_road_or_landmark')}
			class="{inputBase} {fieldErrorClass(Boolean(fieldErr(key)))}"
		/>
		{#if placeHasCoords(p)}
			<p class="mt-1 flex items-center gap-1 text-[11px] font-semibold text-emerald-600">
				<MapPin class="h-3 w-3" />
				<span>Coordinates pinned ({p.lat?.toFixed(4)}, {p.lng?.toFixed(4)})</span>
			</p>
		{/if}
		{@render fieldError(key)}

		{#if suggOpen === key && (suggItems.length > 0 || suggLoading)}
			<div class="absolute left-0 right-0 z-30 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 bg-white p-1 shadow-xl">
				{#each suggItems as item, idx (idx)}
					<button
						type="button"
						onmousedown={() => selectSuggestion(key, item)}
						class="flex w-full cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-left text-xs hover:bg-slate-100 {idx === suggActive
							? 'bg-slate-100 font-semibold'
							: ''}"
					>
						<MapPin class="h-3.5 w-3.5 shrink-0 text-slate-400" />
						<span class="truncate">{item.display_name}</span>
					</button>
				{/each}
				{#if suggLoading}
					<div class="flex items-center gap-2 px-3 py-2 text-xs text-slate-400">
						<Loader2 class="h-3.5 w-3.5 animate-spin" />
						<span>Searching places...</span>
					</div>
				{/if}
			</div>
		{/if}

		<!-- Quick Area Presets -->
		{#if presets.length > 0}
			<div class="mt-2 flex flex-wrap gap-1.5">
				{#each presets.slice(0, 6) as pr (pr.nameEn)}
					{@const active = presetActive(key, pr.lat, pr.lng)}
					<button
						type="button"
						onclick={() => {
							places[key] = placeFromPreset(pr, isBn);
							edited(key);
						}}
						class="cursor-pointer rounded-lg border px-2 py-1 text-[11px] font-semibold transition {active
							? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
							: 'border-slate-200 bg-white text-slate-600 hover:border-[#5B4DFF]/50'}"
					>
						{isBn ? pr.nameBn : pr.nameEn}
					</button>
				{/each}
			</div>
		{/if}
	</div>
{/snippet}

<div class="mx-auto max-w-6xl space-y-6 pb-16">
	<!-- Sticky Header -->
	<div class="sticky top-0 z-20 rounded-2xl border border-slate-200/90 bg-white/95 px-5 py-4 shadow-2xs backdrop-blur">
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="space-y-1">
				<a
					href="/admin/dispatch"
					class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-[#5B4DFF]"
				>
					<ArrowLeft class="h-3.5 w-3.5" />
					<span>Back to Dispatch Center</span>
				</a>
				<h1 class="text-xl font-black tracking-tight text-slate-900 sm:text-2xl">
					{mode === 'ride' ? 'Book Manual Ride' : 'Book Manual Parcel'}
				</h1>
			</div>

			<!-- Mode Switcher -->
			<div class="inline-flex rounded-xl border border-slate-200 bg-slate-100 p-1">
				<button
					type="button"
					onclick={() => switchMode('ride')}
					class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-bold transition {mode === 'ride'
						? 'bg-white text-[#5B4DFF] shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<Car class="h-3.5 w-3.5" />
					<span>Ride</span>
				</button>
				<button
					type="button"
					onclick={() => switchMode('parcel')}
					class="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-3.5 py-1.5 text-xs font-bold transition {mode === 'parcel'
						? 'bg-white text-[#5B4DFF] shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<Package class="h-3.5 w-3.5" />
					<span>Parcel</span>
				</button>
			</div>
		</div>
	</div>

	{#if banner}
		<div class="flex items-center gap-2.5 rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs font-semibold text-rose-700" role="alert">
			<AlertTriangle class="h-4 w-4 shrink-0" />
			<span>{banner}</span>
		</div>
	{/if}

	<form
		onsubmit={(e) => {
			e.preventDefault();
			void submit(false);
		}}
		class="grid grid-cols-1 gap-6 lg:grid-cols-12"
	>
		<!-- Left Column: Locations + Ride/Parcel Details (8 cols) -->
		<div class="space-y-6 lg:col-span-8">
			<!-- Locations -->
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
				<h2 class="border-b border-slate-100 pb-2.5 text-sm font-black text-slate-900">
					1. Pickup &amp; Dropoff Locations
				</h2>
				{@render addressField('pickup', t('p4_pickup_location'))}
				{@render addressField('dropoff', t('p4_dropoff_location'))}
			</section>

			<!-- Ride OR Parcel Specific Fields -->
			{#if mode === 'ride'}
				<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
					<h2 class="border-b border-slate-100 pb-2.5 text-sm font-black text-slate-900">
						2. Passenger &amp; Vehicle Details
					</h2>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
						<div data-field="ride_phone">
							<label for="bk-ride_phone" class={labelCls}>
								Customer Phone <span class="text-rose-500">*</span>
							</label>
							<input
								id="bk-ride_phone"
								type="tel"
								bind:value={ride.phone}
								oninput={() => edited('ride_phone')}
								onblur={() => touch('ride_phone')}
								placeholder={getCountryPlaceholders(country.code, country.current).phone}
								class="{inputBase} font-mono {fieldErrorClass(Boolean(fieldErr('ride_phone')))}"
							/>
							{@render fieldError('ride_phone')}
						</div>

						<div>
							<label for="bk-vehicle" class={labelCls}>Vehicle Type</label>
							<select id="bk-vehicle" bind:value={ride.vehicle} class={inputBase}>
								<option value="bike">Motorbike</option>
								<option value="car">Car</option>
								<option value="premium">Premium Car</option>
								<option value="shuttle">Shuttle</option>
							</select>
						</div>

						<div>
							<label for="bk-payment" class={labelCls}>Payment Method</label>
							<select id="bk-payment" bind:value={ride.payment} class={inputBase}>
								<option value="cash">Cash</option>
								<option value="bkash">bKash</option>
								<option value="nagad">Nagad</option>
								<option value="wallet">Wallet</option>
							</select>
						</div>
					</div>
				</section>
			{:else}
				<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
					<h2 class="border-b border-slate-100 pb-2.5 text-sm font-black text-slate-900">
						2. Sender, Receiver &amp; Package Details
					</h2>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div>
							<label for="bk-sender_name" class={labelCls}>Sender Name (Optional)</label>
							<input id="bk-sender_name" type="text" bind:value={parcel.senderName} class={inputBase} placeholder="Sender full name" />
						</div>
						<div data-field="sender_phone">
							<label for="bk-sender_phone" class={labelCls}>Sender Phone (Optional)</label>
							<input
								id="bk-sender_phone"
								type="tel"
								bind:value={parcel.senderPhone}
								oninput={() => edited('sender_phone')}
								onblur={() => touch('sender_phone')}
								class="{inputBase} font-mono {fieldErrorClass(Boolean(fieldErr('sender_phone')))}"
								placeholder={getCountryPlaceholders(country.code, country.current).phone}
							/>
							{@render fieldError('sender_phone')}
						</div>

						<div data-field="receiver_name">
							<label for="bk-receiver_name" class={labelCls}>
								Receiver Name <span class="text-rose-500">*</span>
							</label>
							<input
								id="bk-receiver_name"
								type="text"
								bind:value={parcel.receiverName}
								oninput={() => edited('receiver_name')}
								onblur={() => touch('receiver_name')}
								class="{inputBase} {fieldErrorClass(Boolean(fieldErr('receiver_name')))}"
								placeholder="Recipient full name"
							/>
							{@render fieldError('receiver_name')}
						</div>

						<div data-field="receiver_phone">
							<label for="bk-receiver_phone" class={labelCls}>
								Receiver Phone <span class="text-rose-500">*</span>
							</label>
							<input
								id="bk-receiver_phone"
								type="tel"
								bind:value={parcel.receiverPhone}
								oninput={() => edited('receiver_phone')}
								onblur={() => touch('receiver_phone')}
								class="{inputBase} font-mono {fieldErrorClass(Boolean(fieldErr('receiver_phone')))}"
								placeholder={getCountryPlaceholders(country.code, country.current).phone}
							/>
							{@render fieldError('receiver_phone')}
						</div>
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
						<div>
							<label for="bk-cat" class={labelCls}>Category</label>
							<select id="bk-cat" bind:value={parcel.category} class={inputBase}>
								<option value="document">Document</option>
								<option value="food">Food</option>
								<option value="electronics">Electronics</option>
								<option value="clothing">Clothing</option>
								<option value="other">Other</option>
							</select>
						</div>

						<div data-field="weight">
							<label for="bk-weight" class={labelCls}>Weight (kg) *</label>
							<input
								id="bk-weight"
								type="text"
								bind:value={parcel.weight}
								oninput={() => edited('weight')}
								onblur={() => touch('weight')}
								class="{inputBase} font-mono {fieldErrorClass(Boolean(fieldErr('weight')))}"
							/>
							{@render fieldError('weight')}
						</div>

						<div data-field="cod">
							<label for="bk-cod" class={labelCls}>COD Amount</label>
							<input
								id="bk-cod"
								type="text"
								bind:value={parcel.cod}
								oninput={() => edited('cod')}
								onblur={() => touch('cod')}
								class="{inputBase} font-mono {fieldErrorClass(Boolean(fieldErr('cod')))}"
							/>
							{@render fieldError('cod')}
						</div>
					</div>

					<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-semibold text-slate-700">
						<input type="checkbox" bind:checked={parcel.fragile} class="h-4 w-4 rounded border-slate-300 text-[#5B4DFF]" />
						<span>Fragile parcel (requires extra care)</span>
					</label>

					<div data-field="notes">
						<label for="bk-notes" class={labelCls}>Delivery Notes</label>
						<textarea
							id="bk-notes"
							rows="2"
							bind:value={parcel.notes}
							oninput={() => edited('notes')}
							placeholder="Optional instructions for pickup or dropoff..."
							class="w-full rounded-xl border border-slate-200 bg-slate-50 p-3 text-sm text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40 {fieldErrorClass(Boolean(fieldErr('notes')))}"
						></textarea>
						{@render fieldError('notes')}
					</div>
				</section>
			{/if}
		</div>

		<!-- Right Column: Fare Estimate + Driver Picker + Submit (4 cols) -->
		<div class="space-y-6 lg:col-span-4">
			<!-- Live Fare Estimate -->
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-3">
				<div class="flex items-center justify-between border-b border-slate-100 pb-2.5">
					<h2 class="text-sm font-black text-slate-900">Live Fare Estimate</h2>
					{#if estState === 'error'}
						<button type="button" onclick={() => estNonce++} class="inline-flex cursor-pointer items-center gap-1 text-xs font-bold text-[#5B4DFF] hover:underline">
							<RefreshCw class="h-3 w-3" /> Retry
						</button>
					{/if}
				</div>

				{#if estState === 'loading'}
					<div class="flex items-center gap-2 py-4 text-xs text-slate-500">
						<Loader2 class="h-4 w-4 animate-spin text-[#5B4DFF]" />
						<span>{t('p4_calculating_fare')}</span>
					</div>
				{:else if estState === 'ok' && fareBdt != null}
					<div class="rounded-xl bg-emerald-50/70 p-3.5 text-center">
						<p class="text-[11px] font-bold uppercase text-emerald-700">Estimated Total</p>
						<p class="mt-0.5 text-2xl font-black text-emerald-900">{formatBDT(fareBdt * 100)}</p>
						{#if est?.distance_km}
							<p class="mt-0.5 text-[11px] text-emerald-700">
								{formatDigits(Number(est.distance_km).toFixed(1))} km
							</p>
						{/if}
					</div>
					{#if breakdownRows.length > 0}
						<div class="space-y-1 pt-1 text-xs text-slate-600">
							{#each breakdownRows as row}
								<div class="flex items-center justify-between">
									<span>{row.l}</span>
									<span class="font-mono font-semibold">{row.v}</span>
								</div>
							{/each}
						</div>
					{/if}
				{:else if estState === 'error'}
					<p class="text-xs font-semibold text-rose-600">{estError}</p>
				{:else}
					<p class="text-xs text-slate-500">{t('p4_pick_pickup_and_destination_to_get')}</p>
				{/if}
			</section>

			<!-- Optional Rider Assignment -->
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-3" data-field="driver">
				<h2 class="border-b border-slate-100 pb-2.5 text-sm font-black text-slate-900">
					Assign Rider (Optional)
				</h2>
				<button
					type="button"
					onclick={togglePicker}
					class="flex w-full cursor-pointer items-center justify-between rounded-xl border border-slate-200 bg-slate-50 px-3 py-2.5 text-left text-xs font-semibold text-slate-800 hover:bg-slate-100"
				>
					<span class="truncate">
						{selectedDriver ? `${selectedDriver.full_name} (${selectedDriver.vehicle_type || 'rider'})` : 'Auto-dispatch (let system pick nearest)'}
					</span>
					<ChevronDown class="h-4 w-4 shrink-0 text-slate-400" />
				</button>
				{@render fieldError('driver')}

				{#if pickerOpen}
					<div class="space-y-2 rounded-xl border border-slate-200 bg-slate-50 p-2.5">
						<div class="relative">
							<Search class="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
							<input
								type="text"
								bind:value={driverQuery}
								placeholder="Search riders..."
								class="h-8 w-full rounded-lg border border-slate-200 bg-white pl-8 pr-2 text-xs focus:outline-none"
							/>
						</div>
						<div class="max-h-52 space-y-1 overflow-y-auto">
							<button
								type="button"
								onclick={() => chooseDriver(null)}
								class="flex w-full cursor-pointer items-center justify-between rounded-lg px-2.5 py-2 text-left text-xs hover:bg-white {!currentDriverId
									? 'bg-white font-bold text-[#5B4DFF]'
									: 'text-slate-600'}"
							>
								<span>Auto-dispatch</span>
								{#if !currentDriverId}<Check class="h-3.5 w-3.5" />{/if}
							</button>
							{#if driversLoading}
								<p class="py-3 text-center text-xs text-slate-400">Loading riders...</p>
							{:else if driversError}
								<p class="py-3 text-center text-xs text-rose-500">Failed to load riders</p>
							{:else}
								{#each shownDrivers as d (d.id)}
									{@const picked = currentDriverId === d.id}
									<button
										type="button"
										onclick={() => chooseDriver(d)}
										class="flex w-full cursor-pointer items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-left text-xs hover:bg-white {picked
											? 'bg-white font-bold text-[#5B4DFF]'
											: 'text-slate-700'}"
									>
										<div class="min-w-0">
											<div class="flex items-center gap-1.5">
												<span class="h-2 w-2 rounded-full {statusDot(d.status)}"></span>
												<span class="truncate font-semibold">{d.full_name}</span>
											</div>
											<p class="truncate text-[10px] text-slate-500">
												{driverStatusText(d.status, isBn)} · {d.vehicle_type || 'rider'}
												{#if d.location_age_sec != null} · {formatAge(d.location_age_sec, isBn)}{/if}
											</p>
										</div>
										{#if d.rating_avg}
											<span class="inline-flex shrink-0 items-center gap-0.5 text-[11px] font-semibold text-amber-600">
												<Star class="h-3 w-3 fill-amber-400 text-amber-400" />
												{Number(d.rating_avg).toFixed(1)}
											</span>
										{/if}
									</button>
								{/each}
							{/if}
						</div>
					</div>
				{/if}
			</section>

			<!-- Offline Rider Confirm Banner -->
			{#if offlineConfirm}
				<div class="rounded-2xl border border-amber-300 bg-amber-50 p-4 space-y-2.5">
					<p class="text-xs font-bold text-amber-900">
						{offlineConfirm.name} is currently offline. Force-assign anyway?
					</p>
					<div class="flex items-center gap-2">
						<Button type="button" size="sm" variant="outline" onclick={() => (offlineConfirm = null)} class="h-8 text-xs cursor-pointer">
							Cancel
						</Button>
						<Button
							type="button"
							size="sm"
							onclick={() => {
								offlineConfirm = null;
								void submit(true);
							}}
							class="h-8 bg-amber-600 text-xs font-bold text-white hover:bg-amber-700 cursor-pointer"
						>
							Force Assign
						</Button>
					</div>
				</div>
			{/if}

			<!-- Submit CTA -->
			<div class="space-y-2">
				<Button
					type="submit"
					disabled={submitting || estState !== 'ok'}
					class="h-11 w-full rounded-xl bg-[#5B4DFF] text-sm font-bold text-white shadow-sm hover:bg-[#493CE8] cursor-pointer gap-2"
				>
					{#if submitting}
						<Loader2 class="h-4 w-4 animate-spin" />
						<span>Booking...</span>
					{:else}
						<Send class="h-4 w-4" />
						<span>{mode === 'ride' ? 'Confirm & Book Ride' : 'Confirm & Book Parcel'}</span>
					{/if}
				</Button>
				{#if submitHint}
					<p class="text-center text-[11px] text-slate-500">{submitHint}</p>
				{/if}
			</div>
		</div>
	</form>
</div>

<BookingSuccessDialog
	bind:open={successOpen}
	result={success}
	onbookanother={() => {
		successOpen = false;
		resetForm();
	}}
	onclose={() => {
		successOpen = false;
		void goto('/admin/dispatch');
	}}
/>
