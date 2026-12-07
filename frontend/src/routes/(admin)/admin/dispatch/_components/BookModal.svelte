<script lang="ts">
	import { untrack } from 'svelte';
	import { Car, Package, X, Star, Search, ChevronDown, MapPin, Check, AlertTriangle, RefreshCw } from 'lucide-svelte';
	import { i18n, t as translate } from '$lib/i18n/index.svelte.js';
	import { dhakaPresetsFromAreas } from '../_lib/types';
	import { AREA_PRESETS, loadAreaPresets } from '$lib/data/service-areas.svelte';
	import { formatBDT, formatBDTPlain, formatDigits } from '../_lib/helpers';
	import {
		buildSuccess,
		dialogTrap,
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
	import BookingSuccessDialog from './BookingSuccessDialog.svelte';

	let {
		open = $bindable(),
		mode = $bindable<BookKind>(),
		drivers = [],
		onbooked
	}: {
		open?: boolean;
		mode?: BookKind;
		drivers?: any[];
		onbooked: (kind: BookKind) => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	// two strings = inline English/Bangla; one string = a translation key
	const t = (en: string, bn?: string) => (bn === undefined ? translate(en) : isBn ? bn : en);

	type PlaceKey = 'pickup' | 'dropoff';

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
	let snapshot = $state('');

	let successOpen = $state(false);
	let success = $state<BookingSuccess | null>(null);

	type Confirm = { kind: 'discard' } | { kind: 'offline'; name: string };
	let confirm = $state<Confirm | null>(null);

	let selectedDriver = $state<BookingDriver | null>(null);

	function currentSnapshot() {
		return JSON.stringify([places, ride, parcel]);
	}
	let dirty = $derived(open && snapshot !== '' && currentSnapshot() !== snapshot);

	function resetForm() {
		const prefs = loadPrefs();
		places = { pickup: emptyPlace(), dropoff: emptyPlace() };
		ride = {
			phone: '',
			vehicle: ['bike', 'car', 'premium', 'shuttle'].includes(prefs.vehicle ?? '') ? (prefs.vehicle as string) : 'bike',
			payment: ['cash', 'bkash', 'nagad', 'wallet'].includes(prefs.payment ?? '') ? (prefs.payment as string) : 'cash',
			driverId: ''
		};
		parcel = { senderName: '', senderPhone: '', receiverName: '', receiverPhone: '', category: 'document', weight: '1', cod: '0', fragile: false, notes: '', driverId: '' };
		touched = {};
		attempted = false;
		serverErr = {};
		banner = '';
		selectedDriver = null;
		pickerOpen = false;
		driverQuery = '';
		suggOpen = null;
		confirm = null;
		est = null;
		estState = 'idle';
		snapshot = currentSnapshot();
	}

	let wasOpen = false;
	$effect(() => {
		const o = Boolean(open);
		if (o && !wasOpen) untrack(resetForm);
		wasOpen = o;
	});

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
			if (!Number.isFinite(cod) || cod < 0 || cod > 500000 || !Number.isInteger(cod)) e.cod = t('p4_cod_must_be_a_whole_amount');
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
		if (!open || !placeHasCoords(places.pickup) || !placeHasCoords(places.dropoff)) return null;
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
							: localizeMessage(f?.message, isBn) || t('p4_could_not_calculate_the_fare');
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

	function onAddressInput(key: PlaceKey, value: string) {
		// Editing the text invalidates the previous coordinates until something is re-selected.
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

	const presets = $derived(dhakaPresetsFromAreas(AREA_PRESETS));
	void loadAreaPresets();

	function searchPlacesLocal(q: string): LocationSuggestion[] {
		const n = q.trim().toLowerCase();
		return presets.filter((p) => p.nameEn.toLowerCase().includes(n) || p.nameBn.toLowerCase().includes(n) || p.aliases.some((a) => a.toLowerCase().includes(n))).map(
			(p) => ({ display_name: isBn ? p.addressBn : p.addressEn, lat: p.lat, lng: p.lng, preset: true })
		);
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
			if (e.key === 'Escape' && suggOpen === key) {
				e.stopPropagation();
				closeSuggestions();
			}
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
			e.stopPropagation();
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
	let driverList = $state<BookingDriver[] | null>(null);
	let driversLoading = $state(false);
	let driversError = $state(false);

	let fallbackDrivers = $derived<BookingDriver[]>(
		(drivers ?? []).map((d: any) => ({
			id: d.id,
			full_name: d.full_name,
			phone: d.phone,
			status: d.status,
			vehicle_type: d.vehicle_type,
			vehicle_number: d.vehicle_number,
			rating_avg: d.rating_avg,
			active_total: d.active_total,
			location_age_sec: d.location_age_sec ?? null,
			distance_km: d.distance_km ?? null,
			assignable: d.assignable,
			unassignable_reason: d.unassignable_reason ?? null
		}))
	);

	let shownDrivers = $derived.by(() => {
		const list = driverList ?? fallbackDrivers;
		const q = driverQuery.trim().toLowerCase();
		if (!q) return list;
		return list.filter((d) => [d.full_name, d.phone, d.vehicle_number, d.vehicle_type].some((v) => String(v ?? '').toLowerCase().includes(q)));
	});

	async function loadDrivers() {
		driversLoading = true;
		driversError = false;
		try {
			const res = await dispatchGet<{ drivers: BookingDriver[] }>(`/admin/dispatch/drivers?entity_type=${mode}`);
			if (res.ok && Array.isArray(res.data?.drivers)) {
				driverList = res.data.drivers;
			} else driversError = true;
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

	/* ---------------- closing ---------------- */
	function requestClose() {
		if (submitting) return;
		if (dirty) {
			confirm = { kind: 'discard' };
			return;
		}
		open = false;
	}

	function onEscape() {
		if (confirm) return;
		if (pickerOpen) {
			pickerOpen = false;
			return;
		}
		requestClose();
	}

	/* ---------------- submit ---------------- */
	const FIELD_ORDER = ['ride_phone', 'pickup', 'dropoff', 'sender_phone', 'receiver_name', 'receiver_phone', 'weight', 'cod', 'notes'];

	function focusFirstInvalid(map: Record<string, string>) {
		const key = FIELD_ORDER.find((k) => map[k]);
		if (key) document.getElementById(`bk-${key}`)?.focus();
	}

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
			sender_phone: parcel.senderPhone.trim() ? (normalizeBdPhone(parcel.senderPhone) ?? parcel.senderPhone.trim()) : '',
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
			focusFirstInvalid(errors);
			return;
		}
		if (estState !== 'ok') return;

		submitting = true;
		const kind = mode;
		try {
			const res = await dispatchPost<any>(kind === 'ride' ? '/admin/dispatch/book-ride' : '/admin/dispatch/book-parcel', buildPayload(force));
			if (res.ok) {
				const p = places;
				const customerName = kind === 'parcel' ? parcel.senderName.trim() : '';
				const customerPhone = kind === 'ride' ? (normalizeBdPhone(ride.phone) ?? ride.phone) : parcel.senderPhone.trim() ? (normalizeBdPhone(parcel.senderPhone) ?? '') : '';
				success = buildSuccess(kind, res.data, {
					customerName,
					customerPhone,
					fareBdt,
					pickup: p.pickup.text.trim(),
					dropoff: p.dropoff.text.trim(),
					driverName: selectedDriver?.full_name ?? ''
				});
				if (kind === 'ride') savePrefs({ vehicle: ride.vehicle, payment: ride.payment });
				snapshot = '';
				successOpen = true;
				open = false;
				onbooked(kind);
				return;
			}
			handleFailure(res.failure!, kind);
		} finally {
			submitting = false;
		}
	}

	function handleFailure(f: NonNullable<Awaited<ReturnType<typeof dispatchPost>>['failure']>, kind: BookKind) {
		const msg = localizeMessage(f.message, isBn);
		const field = typeof f.extra?.field === 'string' ? (f.extra.field as string) : '';
		switch (f.code) {
			case 'driver_offline':
				confirm = { kind: 'offline', name: selectedDriver?.full_name ?? t('p4_this_rider') };
				return;
			case 'active_ride_exists': {
				const who = String(f.extra?.customer_name ?? f.extra?.passenger_name ?? '');
				banner = (who && !msg.includes(who) ? `${who}: ` : '') + (msg || t('p4_this_customer_already_has_an_active'));
				serverErr.ride_phone = t('p4_this_customer_already_has_an_active_2');
				document.getElementById('bk-ride_phone')?.focus();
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
				for (const k of target) serverErr[k] = text;
				banner = text;
				document.getElementById(`bk-${target[0]}`)?.focus();
				return;
			}
			case 'invalid_coordinates': {
				const text = t('p4_pick_a_suggestion_or_preset_so');
				const target: PlaceKey[] = field === 'pickup' || field === 'dropoff' ? [field] : ['pickup', 'dropoff'];
				for (const k of target) serverErr[k] = text;
				banner = msg || text;
				document.getElementById(`bk-${target[0]}`)?.focus();
				return;
			}
			case 'driver_unavailable':
				serverErr.driver = msg;
				banner = msg || t('p4_that_rider_is_not_available');
				return;
			case 'network':
				banner = t('p4_could_not_reach_the_server_check');
				return;
			default:
				banner = msg || t('p4_booking_failed_please_try_again');
		}
	}

	function onConfirmYes() {
		const c = confirm;
		confirm = null;
		if (c?.kind === 'discard') {
			snapshot = '';
			open = false;
		} else if (c?.kind === 'offline') {
			void submit(true);
		}
	}

	function bookAnother() {
		resetForm();
		open = true;
	}

	/* ---------------- styles ---------------- */
	const inputBase =
		'w-full h-11 sm:h-10 px-3 rounded-xl border bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/50';
	const okBorder = 'border-slate-200 dark:border-slate-700';
	const badBorder = 'border-rose-500 dark:border-rose-500';
	const labelCls = 'text-[11px] font-bold text-slate-600 dark:text-slate-400 block mb-1';

	function presetActive(key: PlaceKey, lat: number, lng: number) {
		const p = places[key];
		return p.lat === lat && p.lng === lng;
	}

	const mm = (n: number | undefined) => (n && n > 0 ? formatBDT(n) : '');
	let breakdownRows = $derived.by(() => {
		const b = est?.breakdown;
		if (!b) return [] as { l: string; v: string }[];
		const rows = [
			{ l: t('p4_base_fare'), v: mm(b.base_paisa) },
			{ l: t('p4_distance'), v: mm(b.distance_paisa) },
			{ l: t('p4_time'), v: mm(b.time_paisa) },
			{ l: t('p4_weight'), v: mm(b.weight_paisa) },
			{ l: t('p4_fragile'), v: mm(b.fragile_paisa) }
		];
		return rows.filter((r) => r.v);
	});

	let submitHint = $derived.by(() => {
		if (estState === 'loading') return t('p4_calculating_fare');
		if (estState === 'idle') return t('p4_pick_pickup_and_destination_to_get');
		if (estState === 'error') return t('p4_fix_the_fare_error_to_continue');
		return '';
	});
</script>

{#snippet fieldError(key: string)}
	{#if fieldErr(key)}
		<p id="bk-{key}-err" class="mt-1 text-[11px] font-semibold text-rose-600 dark:text-rose-400" role="alert">{fieldErr(key)}</p>
	{/if}
{/snippet}

{#snippet addressField(key: PlaceKey, label: string, autoComplete: string)}
	{@const p = places[key]}
	{@const listId = `bk-${key}-list`}
	<div class="relative">
		<label for="bk-{key}" class={labelCls}>{label} <span class="text-rose-500" aria-hidden="true">*</span></label>
		<input
			id="bk-{key}"
			type="text"
			role="combobox"
			aria-expanded={suggOpen === key && suggItems.length > 0}
			aria-controls={listId}
			aria-autocomplete="list"
			aria-activedescendant={suggOpen === key && suggActive >= 0 ? `bk-${key}-opt-${suggActive}` : undefined}
			aria-required="true"
			aria-invalid={fieldErr(key) ? 'true' : undefined}
			aria-describedby={fieldErr(key) ? `bk-${key}-err` : `bk-${key}-hint`}
			autocomplete={autoComplete as any}
			value={p.text}
			oninput={(e) => onAddressInput(key, e.currentTarget.value)}
			onkeydown={(e) => onAddressKey(e, key)}
			onblur={() => onAddressBlur(key)}
			placeholder={t('p4_type_an_area_road_or_landmark')}
			class="{inputBase} {fieldErr(key) ? badBorder : okBorder}"
		/>
		{#if suggOpen === key && (suggItems.length > 0 || suggLoading)}
			<ul id={listId} role="listbox" class="absolute z-20 left-0 right-0 mt-1 max-h-56 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg">
				{#each suggItems as s, i (s.display_name + i)}
					<li
						id="bk-{key}-opt-{i}"
						role="option"
						aria-selected={suggActive === i}
						class="px-3 py-2 cursor-pointer flex items-start gap-2 {suggActive === i ? 'bg-indigo-50 dark:bg-indigo-950/50' : 'hover:bg-slate-50 dark:hover:bg-slate-800'}"
						onmousedown={(e) => {
							e.preventDefault();
							selectSuggestion(key, s);
						}}
					>
						<MapPin class="w-3.5 h-3.5 mt-0.5 shrink-0 text-slate-400" />
						<span class="text-slate-800 dark:text-slate-200">{s.display_name}</span>
					</li>
				{/each}
				{#if suggLoading}
					<li class="px-3 py-2 text-slate-500 dark:text-slate-400" role="presentation">{t('p4_searching')}</li>
				{/if}
			</ul>
		{/if}
		{@render fieldError(key)}
		<p id="bk-{key}-hint" class="mt-1 text-[11px]">
			{#if placeHasCoords(p)}
				<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400"><Check class="w-3 h-3" /> {t('p4_pin_placed')}</span>
			{:else if p.text.trim() && !fieldErr(key)}
				<span class="text-amber-700 dark:text-amber-400">{t('p4_pick_a_suggestion_or_preset_so')}</span>
			{/if}
		</p>
		<div class="flex flex-wrap gap-1 mt-1" role="group" aria-label={t('p4_quick_presets')}>
			{#each presets as preset (preset.nameEn)}
				<button
					type="button"
					onclick={() => {
						places[key] = placeFromPreset(preset, isBn);
						edited(key);
						closeSuggestions();
					}}
					aria-pressed={presetActive(key, preset.lat, preset.lng)}
					class="px-2 py-1 rounded-lg text-[10px] font-bold cursor-pointer border transition-colors {presetActive(key, preset.lat, preset.lng)
						? key === 'pickup'
							? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
							: 'bg-emerald-600 text-white border-emerald-600'
						: 'bg-slate-100 text-slate-600 border-slate-200 hover:bg-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700 dark:hover:bg-slate-700'}"
				>
					{isBn ? preset.nameBn : preset.nameEn}
				</button>
			{/each}
		</div>
	</div>
{/snippet}

{#snippet phoneField(key: string, label: string, required: boolean, value: string, set: (v: string) => void, autoComplete: string)}
	<div>
		<label for="bk-{key}" class={labelCls}>{label}{#if required} <span class="text-rose-500" aria-hidden="true">*</span>{/if}</label>
		<input
			id="bk-{key}"
			type="tel"
			inputmode="tel"
			autocomplete={autoComplete as any}
			aria-required={required}
			aria-invalid={fieldErr(key) ? 'true' : undefined}
			aria-describedby={fieldErr(key) ? `bk-${key}-err` : undefined}
			placeholder="01XXXXXXXXX"
			{value}
			oninput={(e) => {
				set(toAsciiDigits(e.currentTarget.value));
				edited(key);
			}}
			onblur={() => touch(key)}
			class="{inputBase} font-mono {fieldErr(key) ? badBorder : okBorder}"
		/>
		{@render fieldError(key)}
	</div>
{/snippet}

{#snippet driverPicker()}
	<div class="relative">
		<label for="bk-driver-btn" class={labelCls}>
			{mode === 'ride' ? t('p4_assign_driver_optional') : t('p4_assign_rider_optional')}
		</label>
		<button
			id="bk-driver-btn"
			type="button"
			aria-haspopup="listbox"
			aria-expanded={pickerOpen}
			onclick={togglePicker}
			class="{inputBase} {okBorder} flex items-center justify-between gap-2 text-left cursor-pointer"
		>
			<span class="truncate">
				{#if currentDriverId && selectedDriver}
					<span class="inline-block w-2 h-2 rounded-full mr-1 {statusDot(selectedDriver.status)}"></span>{selectedDriver.full_name}
				{:else}
					{t('p4_unassigned_auto_queue_visible_to_online')}
				{/if}
			</span>
			<ChevronDown class="w-4 h-4 shrink-0 text-slate-400" />
		</button>
		{#if serverErr.driver}<p class="mt-1 text-[11px] font-semibold text-rose-600" role="alert">{serverErr.driver}</p>{/if}
		{#if selectedDriver && currentDriverId && selectedDriver.status === 'offline'}
			<p class="mt-1 text-[11px] text-amber-700 dark:text-amber-400">{t('p4_this_rider_is_offline_you_will')}</p>
		{/if}

		{#if pickerOpen}
			<div class="absolute z-20 left-0 right-0 mt-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg">
				<div class="p-2 border-b border-slate-100 dark:border-slate-800 relative">
					<Search class="w-3.5 h-3.5 absolute left-4 top-1/2 -translate-y-1/2 text-slate-400" />
					<input
						type="search"
						bind:value={driverQuery}
						onkeydown={(e) => {
							if (e.key === 'Enter') e.preventDefault();
						}}
						aria-label={t('p4_search_riders')}
						placeholder={t('p4_search_name_phone_plate')}
						class="w-full h-9 pl-8 pr-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white"
					/>
				</div>
				<ul role="listbox" aria-label={t('p4_riders_3')} class="max-h-64 overflow-y-auto p-1">
					<li role="option" aria-selected={!currentDriverId}>
						<button type="button" onclick={() => chooseDriver(null)} class="w-full text-left px-3 py-2 rounded-lg hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer font-bold text-slate-700 dark:text-slate-200">
							{t('p4_unassigned_auto_queue')}
						</button>
					</li>
					{#if driversLoading && !driverList}
						<li class="px-3 py-3 text-slate-500" role="presentation">{t('p4_loading_riders')}</li>
					{/if}
					{#if driversError}
						<li class="px-3 py-2 text-amber-700 dark:text-amber-400 flex items-center gap-2" role="presentation">
							<AlertTriangle class="w-3.5 h-3.5" /> {t('p4_could_not_load_the_latest_rider')}
							<button type="button" class="underline font-bold cursor-pointer" onclick={loadDrivers}>{t('p4_retry')}</button>
						</li>
					{/if}
					{#each shownDrivers as d (d.id)}
						{@const blocked = d.assignable === false}
						<li role="option" aria-selected={currentDriverId === d.id} aria-disabled={blocked}>
							<button
								type="button"
								disabled={blocked}
								onclick={() => chooseDriver(d)}
								class="w-full text-left px-3 py-2 rounded-lg flex flex-col gap-0.5 {blocked ? 'opacity-50 cursor-not-allowed' : 'hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer'} {currentDriverId === d.id ? 'bg-indigo-50 dark:bg-indigo-950/40' : ''}"
							>
								<span class="flex items-center gap-1.5 font-bold text-slate-900 dark:text-white">
									<span class="w-2 h-2 rounded-full shrink-0 {statusDot(d.status)}"></span>
									<span class="truncate">{d.full_name}</span>
									<span class="text-[10px] font-semibold text-slate-500">{driverStatusText(d.status, isBn)}</span>
								</span>
								<span class="text-[11px] text-slate-500 dark:text-slate-400 flex flex-wrap items-center gap-x-2">
									<span>{d.vehicle_type ?? ''}{d.vehicle_number ? ` · ${d.vehicle_number}` : ''}</span>
									<span class="inline-flex items-center gap-0.5"><Star class="w-3 h-3 text-amber-500" />{Number(d.rating_avg || 5).toFixed(1)}</span>
									<span>{t('p4_active_3')}: {formatDigits(d.active_total ?? 0)}</span>
									{#if d.distance_km !== null && d.distance_km !== undefined}<span>{formatDigits(Number(d.distance_km).toFixed(1))} {t('p4_km')}</span>{/if}
									{#if d.location_age_sec !== null && d.location_age_sec !== undefined}<span>{t('p4_gps')} {formatAge(d.location_age_sec, isBn)}</span>{/if}
								</span>
								{#if blocked && d.unassignable_reason}
									<span class="text-[11px] font-semibold text-rose-600 dark:text-rose-400">{localizeMessage(d.unassignable_reason, isBn)}</span>
								{/if}
							</button>
						</li>
					{/each}
					{#if !driversLoading && shownDrivers.length === 0}
						<li class="px-3 py-3 text-slate-500" role="presentation">{t('p4_no_riders_match')}</li>
					{/if}
				</ul>
			</div>
		{/if}
	</div>
{/snippet}

{#if open}
	<div class="fixed inset-0 z-50 flex items-stretch sm:items-center justify-center sm:p-4">
		<button type="button" tabindex="-1" aria-hidden="true" onclick={requestClose} class="absolute inset-0 w-full h-full bg-black/50 backdrop-blur-xs cursor-default"></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="book-modal-title"
			aria-busy={submitting}
			tabindex="-1"
			inert={!!confirm}
			use:dialogTrap={{ onEscape }}
			class="relative z-10 bg-white dark:bg-slate-900 sm:rounded-3xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full sm:max-w-xl h-full sm:h-auto sm:max-h-[92vh] flex flex-col overflow-hidden text-xs"
		>
		<form
			novalidate
			onsubmit={(e) => {
				e.preventDefault();
				void submit();
			}}
			class="flex flex-col flex-1 min-h-0"
		>
			<div class="px-4 sm:px-6 py-3 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between shrink-0">
				<h2 id="book-modal-title" class="text-base font-black text-slate-900 dark:text-white">{t('p4_manual_booking')}</h2>
				<button
					type="button"
					onclick={requestClose}
					disabled={submitting}
					class="w-9 h-9 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center cursor-pointer text-slate-500 dark:text-slate-400 disabled:opacity-40"
					aria-label={t('p4_close')}
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="px-4 sm:px-6 py-4 space-y-4 overflow-y-auto flex-1">
				<div class="grid grid-cols-2 gap-2" role="tablist" aria-label={t('p4_booking_type')}>
					{#each [{ k: 'ride', en: 'Passenger ride', bn: 'প্যাসেঞ্জার রাইড' }, { k: 'parcel', en: 'Parcel delivery', bn: 'পার্সেল ডেলিভারি' }] as tab (tab.k)}
						<button
							type="button"
							role="tab"
							aria-selected={mode === tab.k}
							onclick={() => {
								mode = tab.k as BookKind;
								pickerOpen = false;
								banner = '';
							}}
							class="py-2.5 rounded-xl font-black cursor-pointer transition-colors inline-flex items-center justify-center gap-1.5 {mode === tab.k
								? 'bg-[#5B4DFF] text-white shadow-xs'
								: 'bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300'}"
						>
							{#if tab.k === 'ride'}<Car class="w-4 h-4" />{:else}<Package class="w-4 h-4" />{/if}
							{isBn ? tab.bn : tab.en}
						</button>
					{/each}
				</div>

				<p class="text-[11px] text-slate-500 dark:text-slate-400"><span class="text-rose-500">*</span> {t('p4_required')}</p>

				{#if mode === 'ride'}
					<div class="space-y-3">
						{@render phoneField('ride_phone', t('p4_customer_phone'), true, ride.phone, (v) => (ride.phone = v), 'tel')}
						<div class="grid grid-cols-2 gap-2">
							<div>
								<label for="bk-vehicle" class={labelCls}>{t('p4_vehicle')}</label>
								<select id="bk-vehicle" bind:value={ride.vehicle} class="{inputBase} {okBorder}">
									<option value="bike">{t('p4_bike')}</option>
									<option value="car">{t('p4_car')}</option>
									<option value="premium">{t('p4_premium')}</option>
									<option value="shuttle">{t('p4_shuttle')}</option>
								</select>
							</div>
							<div>
								<label for="bk-payment" class={labelCls}>{t('p4_payment_2')}</label>
								<select id="bk-payment" bind:value={ride.payment} class="{inputBase} {okBorder}">
									<option value="cash">{t('p4_cash')}</option>
									<option value="bkash">{t('p4_bkash')}</option>
									<option value="nagad">{t('p4_nagad')}</option>
									<option value="wallet">{t('p4_wallet')}</option>
								</select>
							</div>
						</div>
						{@render addressField('pickup', t('p4_pickup_address'), 'street-address')}
						{@render addressField('dropoff', t('p4_destination_address'), 'off')}
					</div>
				{:else}
					<div class="space-y-3">
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
							<div>
								<label for="bk-sender_name" class={labelCls}>{t('p4_sender_name')}</label>
								<input id="bk-sender_name" type="text" autocomplete="name" bind:value={parcel.senderName} class="{inputBase} {okBorder}" />
							</div>
							{@render phoneField('sender_phone', t('p4_sender_phone'), false, parcel.senderPhone, (v) => (parcel.senderPhone = v), 'tel')}
						</div>
						{@render addressField('pickup', t('p4_pickup_address'), 'street-address')}
						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
							<div>
								<label for="bk-receiver_name" class={labelCls}>{t('p4_receiver_name')} <span class="text-rose-500" aria-hidden="true">*</span></label>
								<input
									id="bk-receiver_name"
									type="text"
									autocomplete="off"
									aria-required="true"
									aria-invalid={fieldErr('receiver_name') ? 'true' : undefined}
									aria-describedby={fieldErr('receiver_name') ? 'bk-receiver_name-err' : undefined}
									bind:value={parcel.receiverName}
									oninput={() => edited('receiver_name')}
									onblur={() => touch('receiver_name')}
									class="{inputBase} {fieldErr('receiver_name') ? badBorder : okBorder}"
								/>
								{@render fieldError('receiver_name')}
							</div>
							{@render phoneField('receiver_phone', t('p4_receiver_phone'), true, parcel.receiverPhone, (v) => (parcel.receiverPhone = v), 'off')}
						</div>
						{@render addressField('dropoff', t('p4_drop_off_address'), 'off')}

						<div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
							<div>
								<label for="bk-category" class={labelCls}>{t('p4_category_2')}</label>
								<select id="bk-category" bind:value={parcel.category} class="{inputBase} {okBorder}">
									<option value="document">{t('p4_document')}</option>
									<option value="food">{t('p4_food')}</option>
									<option value="electronics">{t('p4_electronics')}</option>
									<option value="medicine">{t('p4_medicine')}</option>
									<option value="clothing">{t('p4_clothing')}</option>
									<option value="other">{t('p4_other')}</option>
								</select>
							</div>
							<div>
								<label for="bk-weight" class={labelCls}>{t('p4_weight_kg')} <span class="text-rose-500" aria-hidden="true">*</span></label>
								<input
									id="bk-weight"
									type="text"
									inputmode="decimal"
									aria-required="true"
									aria-invalid={fieldErr('weight') ? 'true' : undefined}
									aria-describedby={fieldErr('weight') ? 'bk-weight-err' : undefined}
									value={parcel.weight}
									oninput={(e) => {
										parcel.weight = toAsciiDigits(e.currentTarget.value).replace(/[^0-9.]/g, '');
										e.currentTarget.value = parcel.weight;
										edited('weight');
									}}
									onblur={() => touch('weight')}
									class="{inputBase} {fieldErr('weight') ? badBorder : okBorder}"
								/>
								{@render fieldError('weight')}
							</div>
							<div>
								<label for="bk-cod" class={labelCls}>{t('p4_cod_amount')}</label>
								<input
									id="bk-cod"
									type="text"
									inputmode="numeric"
									aria-invalid={fieldErr('cod') ? 'true' : undefined}
									aria-describedby={fieldErr('cod') ? 'bk-cod-err' : undefined}
									value={parcel.cod}
									oninput={(e) => {
										parcel.cod = toAsciiDigits(e.currentTarget.value).replace(/[^0-9]/g, '');
										e.currentTarget.value = parcel.cod;
										edited('cod');
									}}
									onblur={() => touch('cod')}
									class="{inputBase} {fieldErr('cod') ? badBorder : okBorder}"
								/>
								{@render fieldError('cod')}
							</div>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-2 items-start">
							<label class="inline-flex items-center gap-2 h-11 sm:h-10 px-3 rounded-xl border {okBorder} bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-bold cursor-pointer">
								<input type="checkbox" bind:checked={parcel.fragile} class="rounded" />
								<span>{t('p4_fragile_item')}</span>
							</label>
							<div>
								<label for="bk-notes" class="sr-only">{t('p4_notes')}</label>
								<input
									id="bk-notes"
									type="text"
									maxlength="300"
									autocomplete="off"
									bind:value={parcel.notes}
									placeholder={t('p4_notes_for_the_rider_optional')}
									class="{inputBase} {okBorder}"
								/>
							</div>
						</div>
					</div>
				{/if}

				<!-- Fare estimate from the backend -->
				<div class="rounded-2xl border border-indigo-200 dark:border-indigo-900/80 bg-indigo-50/70 dark:bg-indigo-950/40 p-3" aria-live="polite" aria-busy={estState === 'loading'}>
					{#if estState === 'idle'}
						<p class="text-slate-600 dark:text-slate-400">{t('p4_choose_pickup_and_destination_suggestion_or')}</p>
					{:else if estState === 'loading'}
						<div class="flex items-center justify-between gap-3 animate-pulse" role="status" aria-label={t('p4_calculating_fare_2')}>
							<div class="space-y-1.5">
								<div class="h-2.5 w-24 rounded bg-indigo-200 dark:bg-indigo-900"></div>
								<div class="h-3.5 w-36 rounded bg-indigo-200 dark:bg-indigo-900"></div>
							</div>
							<div class="h-7 w-20 rounded bg-emerald-200 dark:bg-emerald-900"></div>
						</div>
					{:else if estState === 'error'}
						<div class="flex items-center justify-between gap-2 text-rose-700 dark:text-rose-400">
							<span class="flex items-center gap-1.5"><AlertTriangle class="w-4 h-4 shrink-0" /> {estError}</span>
							<button type="button" class="inline-flex items-center gap-1 font-bold underline cursor-pointer shrink-0" onclick={() => estNonce++}>
								<RefreshCw class="w-3.5 h-3.5" /> {t('p4_retry')}
							</button>
						</div>
					{:else if est}
						<div class="flex items-center justify-between gap-3">
							<div class="space-y-0.5">
								<p class="text-[10px] font-bold text-indigo-700 dark:text-indigo-300 uppercase">{t('p4_distance_time')}</p>
								<p class="text-xs font-black text-slate-900 dark:text-white font-mono">
									{formatDigits(Number(est.distance_km).toFixed(1))} {t('p4_km')}{#if mode === 'ride' || est.duration_min} · ~{formatDigits(Math.round(Number(est.duration_min)))} {t('p4_min_2')}{/if}
								</p>
							</div>
							<div class="text-right">
								<p class="text-[10px] font-bold text-emerald-700 dark:text-emerald-400">{mode === 'ride' ? t('p4_fare') : t('p4_delivery_fee')}</p>
								<p class="text-lg font-black text-emerald-700 dark:text-emerald-300 font-mono">{formatBDTPlain(fareBdt ?? 0)}</p>
							</div>
						</div>
						{#if breakdownRows.length > 0 || est.breakdown?.min_fare_applied}
							<ul class="mt-2 pt-2 border-t border-indigo-200/70 dark:border-indigo-900 grid grid-cols-2 gap-x-4 gap-y-0.5 text-[11px] text-slate-600 dark:text-slate-300">
								{#each breakdownRows as r (r.l)}
									<li class="flex justify-between"><span>{r.l}</span><span class="font-mono">{r.v}</span></li>
								{/each}
							</ul>
							{#if est.breakdown?.min_fare_applied}
								<p class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">{t('p4_minimum_fare_applied')}</p>
							{/if}
						{/if}
					{/if}
				</div>

				{@render driverPicker()}
			</div>

			<div class="px-4 sm:px-6 py-3 border-t border-slate-100 dark:border-slate-800 shrink-0 space-y-2 bg-white dark:bg-slate-900">
				{#if banner}
					<p class="rounded-xl bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-900 text-rose-700 dark:text-rose-300 px-3 py-2 font-semibold" role="alert">{banner}</p>
				{/if}
				{#if submitHint}
					<p class="text-[11px] text-slate-500 dark:text-slate-400">{submitHint}</p>
				{/if}
				<div class="flex gap-2">
					<button
						type="button"
						onclick={requestClose}
						disabled={submitting}
						class="flex-1 h-11 sm:h-10 rounded-xl border border-slate-200 dark:border-slate-700 font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50"
					>
						{t('p4_cancel')}
					</button>
					<button
						type="submit"
						disabled={submitting || estState !== 'ok'}
						class="flex-1 h-11 sm:h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-black cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
					>
						{submitting ? t('p4_booking_2') : t('p4_confirm_booking_2')}
					</button>
				</div>
			</div>
		</form>
		</div>
	</div>
{/if}

{#if open && confirm}
	<div class="fixed inset-0 z-[70] flex items-center justify-center p-4">
		<div class="absolute inset-0 bg-black/40" aria-hidden="true"></div>
		<div
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="book-confirm-title"
			aria-describedby="book-confirm-desc"
			tabindex="-1"
			use:dialogTrap={{ onEscape: () => (confirm = null) }}
			class="relative bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-2xl w-full max-w-sm p-5 space-y-3 text-xs"
		>
			{#if confirm.kind === 'offline'}
				<h3 id="book-confirm-title" class="text-sm font-black text-slate-900 dark:text-white">{t('p4_rider_is_offline')}</h3>
				<p id="book-confirm-desc" class="text-slate-600 dark:text-slate-300">
					{t(`${confirm.name} is offline and may not see this job. Assign anyway?`, `${confirm.name} অফলাইন, কাজটি নাও দেখতে পারেন। তবুও অ্যাসাইন করবেন?`)}
				</p>
			{:else}
				<h3 id="book-confirm-title" class="text-sm font-black text-slate-900 dark:text-white">{t('p4_discard_this_booking')}</h3>
				<p id="book-confirm-desc" class="text-slate-600 dark:text-slate-300">{t('p4_the_details_you_entered_will_be')}</p>
			{/if}
			<div class="flex gap-2 pt-1">
				<button type="button" data-autofocus onclick={() => (confirm = null)} class="flex-1 h-10 rounded-xl border border-slate-200 dark:border-slate-700 font-bold text-slate-700 dark:text-slate-200 cursor-pointer">
					{confirm.kind === 'offline' ? t('p4_go_back') : t('p4_keep_editing')}
				</button>
				<button type="button" onclick={onConfirmYes} class="flex-1 h-10 rounded-xl bg-[#5B4DFF] text-white font-black cursor-pointer">
					{confirm.kind === 'offline' ? t('p4_assign_anyway') : t('p4_discard')}
				</button>
			</div>
		</div>
	</div>
{/if}

<BookingSuccessDialog bind:open={successOpen} result={success} onbookanother={bookAnother} />
