<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import LeafletMap from '$lib/components/map/leaflet-map.svelte';
	import { searchPlaces, type PlaceSuggestion } from '../../../routes/(merchant)/merchant/_lib/places';
	import { userLocation } from '$lib/stores/location.svelte';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { MapPin, Search, Loader2, Undo2, AlertTriangle, Crosshair } from 'lucide-svelte';

	export interface LocationValue {
		latitude: number;
		longitude: number;
		country: string;
		address: string;
	}
	interface ZonePreset {
		id: string;
		name: string;
		city_name: string;
		lat: number;
		lng: number;
	}

	let {
		open = $bindable(false),
		title = '',
		/** Location the merchant originally submitted (null if none). Shown as a reference pin. */
		submitted = null,
		/** Currently saved location, used as the starting point. */
		initial = null,
		saving = false,
		onSave
	}: {
		open?: boolean;
		title?: string;
		submitted?: { lat: number; lng: number } | null;
		initial?: Partial<LocationValue> | null;
		saving?: boolean;
		onSave: (v: LocationValue) => void | Promise<void>;
	} = $props();

	const COUNTRIES = [
		{ value: 'BD', label: 'BD — Bangladesh', center: [23.685, 90.356] as [number, number] },
		{ value: 'GB', label: 'GB — United Kingdom', center: [54.0, -2.0] as [number, number] },
		{ value: 'US', label: 'US — United States', center: [39.8, -98.5] as [number, number] }
	];
	// Rough bounding boxes used only to warn about a country/coordinate mismatch.
	const BBOX: Record<string, [number, number, number, number]> = {
		BD: [20.5, 26.7, 88.0, 92.8],
		GB: [49.8, 60.9, -8.7, 1.8],
		US: [18.0, 72.0, -180, -65]
	};

	const isBn = $derived(i18n.isBangla);

	let lat = $state('');
	let lng = $state('');
	let country = $state('BD');
	let address = $state('');
	let query = $state('');
	let results = $state<PlaceSuggestion[]>([]);
	let searching = $state(false);
	let reverseGeocoding = $state(false);
	let zones = $state<ZonePreset[]>([]);
	let zonesLoaded = false;
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	let searchSeq = 0;
	let reverseSeq = 0;

	const point = $derived.by(() => {
		const la = lat.trim() === '' ? NaN : Number(lat);
		const ln = lng.trim() === '' ? NaN : Number(lng);
		return isValidCoordinate(la, ln) ? { lat: la, lng: ln } : null;
	});
	const countryCenter = $derived(COUNTRIES.find((c) => c.value === country)?.center ?? COUNTRIES[0].center);
	const mismatch = $derived.by(() => {
		if (!point) return false;
		const b = BBOX[country];
		return b ? !(point.lat >= b[0] && point.lat <= b[1] && point.lng >= b[2] && point.lng <= b[3]) : false;
	});
	const movedKm = $derived.by(() => {
		if (!point || !submitted) return null;
		return haversineKm(point.lat, point.lng, submitted.lat, submitted.lng);
	});
	const markers = $derived([
		...(point
			? [{ id: 'chosen', lat: point.lat, lng: point.lng, kind: 'restaurant' as const, label: isBn ? 'স্টোর' : 'Store' }]
			: []),
		...(submitted && (movedKm === null || movedKm > 0.02)
			? [{ id: 'submitted', lat: submitted.lat, lng: submitted.lng, kind: 'pin' as const, label: isBn ? 'মার্চেন্টের পিন' : 'Merchant pin' }]
			: [])
	]);

	function haversineKm(aLat: number, aLng: number, bLat: number, bLng: number): number {
		const rad = (d: number) => (d * Math.PI) / 180;
		const dLat = rad(bLat - aLat);
		const dLng = rad(bLng - aLng);
		const h = Math.sin(dLat / 2) ** 2 + Math.cos(rad(aLat)) * Math.cos(rad(bLat)) * Math.sin(dLng / 2) ** 2;
		return 6371 * 2 * Math.asin(Math.sqrt(h));
	}

	function setPoint(la: number, ln: number) {
		lat = la.toFixed(6);
		lng = ln.toFixed(6);
	}

	function countryFor(la: number, ln: number): string | null {
		for (const [code, b] of Object.entries(BBOX)) {
			if (la >= b[0] && la <= b[1] && ln >= b[2] && ln <= b[3]) return code;
		}
		return null;
	}

	function pick(s: PlaceSuggestion) {
		setPoint(s.lat, s.lng);
		address = s.display_name;
		const c = countryFor(s.lat, s.lng);
		if (c) country = c;
		results = [];
		query = '';
	}

	async function onMapClick(la: number, ln: number, autoReverse = true) {
		setPoint(la, ln);
		const c = countryFor(la, ln);
		if (c) country = c;
		if (!autoReverse) {
			reverseSeq++;
			reverseGeocoding = false;
			return;
		}
		const mine = ++reverseSeq;
		reverseGeocoding = true;
		try {
			const geo = await userLocation.reverseGeocode(la, ln);
			if (mine !== reverseSeq) return;
			if (geo?.address && !/^\s*-?\d+(?:\.\d+)?\s*,\s*-?\d+(?:\.\d+)?\s*$/.test(geo.address)) {
				address = geo.address;
			}
			if (geo?.countryCode && COUNTRIES.some((item) => item.value === geo.countryCode)) {
				country = geo.countryCode;
			}
		} catch {
			// Keep existing address on reverse-geocode failure
		} finally {
			if (mine === reverseSeq) reverseGeocoding = false;
		}
	}

	function onQuery(v: string) {
		query = v;
		clearTimeout(searchTimer);
		if (v.trim().length < 2) {
			results = [];
			searching = false;
			return;
		}
		searching = true;
		searchTimer = setTimeout(async () => {
			const mine = ++searchSeq;
			try {
				const r = await searchPlaces(v, isBn);
				if (mine === searchSeq) results = r;
			} catch {
				if (mine === searchSeq) results = [];
			} finally {
				if (mine === searchSeq) searching = false;
			}
		}, 350);
	}

	async function loadZones() {
		if (zonesLoaded) return;
		zonesLoaded = true;
		try {
			const res = await api.get<
				{ id: string; name: string; city_name: string; is_active: boolean; lat?: number | null; lng?: number | null }[]
			>('/admin/zones');
			if (res.success && Array.isArray(res.data)) {
				zones = res.data
					.filter((z) => z.is_active && isValidCoordinate(z.lat, z.lng))
					.map((z) => ({ id: z.id, name: z.name, city_name: z.city_name, lat: z.lat as number, lng: z.lng as number }));
			}
		} catch {
			zones = [];
		}
	}

	// Re-seed the form every time the dialog opens: never default to a made-up city.
	$effect(() => {
		if (!open) return;
		const la = initial?.latitude;
		const ln = initial?.longitude;
		if (isValidCoordinate(la, ln)) setPoint(la as number, ln as number);
		else if (submitted) setPoint(submitted.lat, submitted.lng);
		else {
			lat = '';
			lng = '';
		}
		country = initial?.country || 'BD';
		address = initial?.address || '';
		query = '';
		results = [];
		void loadZones();
	});

	function useDeviceLocation() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) return;
		navigator.geolocation.getCurrentPosition((p) => onMapClick(p.coords.latitude, p.coords.longitude));
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (!point || saving) return;
		void onSave({ latitude: point.lat, longitude: point.lng, country, address: address.trim() });
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[92vh] overflow-y-auto sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<MapPin class="h-4 w-4 text-sky-600" />
				{isBn ? 'স্টোর লোকেশন সেট করুন' : 'Set Store Location'}
			</Dialog.Title>
			<Dialog.Description>{title}</Dialog.Description>
		</Dialog.Header>

		<form onsubmit={submit} class="space-y-4">
			<!-- Address search -->
			<div class="relative space-y-1.5">
				<Label for="loc-search" class="text-xs font-bold">{isBn ? 'ঠিকানা খুঁজুন' : 'Search address'}</Label>
				<div class="relative">
					<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
					<Input
						id="loc-search"
						value={query}
						oninput={(e) => onQuery((e.currentTarget as HTMLInputElement).value)}
						autocomplete="off"
						placeholder={isBn ? 'এলাকা, রাস্তা বা ল্যান্ডমার্ক লিখুন...' : 'Area, street or landmark...'}
						class="h-10 pl-9 pr-9 text-sm"
					/>
					{#if searching}
						<Loader2 class="absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 animate-spin text-muted-foreground" />
					{/if}
				</div>
				{#if results.length > 0}
					<ul class="absolute z-20 mt-1 max-h-56 w-full overflow-y-auto rounded-xl border bg-popover text-popover-foreground shadow-lg">
						{#each results as r, i (i)}
							<li>
								<button type="button" onclick={() => pick(r)} class="flex w-full items-start gap-2 px-3 py-2 text-left text-xs hover:bg-accent">
									<MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-sky-600" />
									<span class="min-w-0">
										<span class="block truncate font-semibold">{r.display_name}</span>
										<span class="font-mono text-[10px] text-muted-foreground">{r.lat.toFixed(4)}, {r.lng.toFixed(4)}</span>
									</span>
								</button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>

			<!-- Service-zone presets (from the zones the admin already manages) -->
			{#if zones.length > 0}
				<div class="space-y-1.5">
					<p class="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">{isBn ? 'সার্ভিস জোন' : 'Service zones'}</p>
					<div class="flex max-h-20 flex-wrap gap-1.5 overflow-y-auto">
						{#each zones as z (z.id)}
							<button
								type="button"
								onclick={() => {
									void onMapClick(z.lat, z.lng, false);
									address = `${z.name}, ${z.city_name}`;
								}}
								class="rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors hover:bg-accent"
							>
								{z.name} <span class="text-muted-foreground">· {z.city_name}</span>
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<!-- Map -->
			<div class="space-y-1.5">
				<div class="flex items-center justify-between gap-2">
					<p class="text-[11px] font-bold uppercase tracking-wider text-muted-foreground">
						{isBn ? 'ম্যাপে ক্লিক করে পিন বসান' : 'Click the map to place the pin'}
					</p>
					<div class="flex items-center gap-1.5">
						{#if submitted}
							<Button type="button" variant="outline" size="sm" class="h-7 gap-1 text-[11px]" onclick={() => setPoint(submitted.lat, submitted.lng)}>
								<Undo2 class="h-3 w-3" />{isBn ? 'মার্চেন্টের পিন' : "Merchant's pin"}
							</Button>
						{/if}
						<Button type="button" variant="outline" size="sm" class="h-7 gap-1 text-[11px]" onclick={useDeviceLocation}>
							<Crosshair class="h-3 w-3" />{isBn ? 'আমার লোকেশন' : 'My location'}
						</Button>
					</div>
				</div>
				<LeafletMap center={point ? [point.lat, point.lng] : countryCenter} zoom={point ? 16 : 6} {markers} height="h-64" {onMapClick} />
				{#if movedKm !== null}
					<p class="text-[11px] text-muted-foreground">
						{isBn ? 'মার্চেন্টের দেওয়া পিন থেকে দূরত্ব:' : 'Distance from merchant pin:'}
						<Badge variant={movedKm > 2 ? 'destructive' : 'secondary'} class="ml-1">
							{movedKm < 1 ? `${Math.round(movedKm * 1000)} m` : `${movedKm.toFixed(1)} km`}
						</Badge>
					</p>
				{/if}
			</div>

			{#if mismatch}
				<Alert.Root class="border-amber-300 bg-amber-50 text-amber-900">
					<AlertTriangle class="h-4 w-4" />
					<Alert.Description>
						{isBn
							? 'এই কোঅর্ডিনেট নির্বাচিত দেশের সীমার বাইরে। দেশ বা পিন ঠিক আছে কিনা দেখুন।'
							: 'These coordinates fall outside the selected country. Check the country or the pin.'}
					</Alert.Description>
				</Alert.Root>
			{/if}

			<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
				<div class="space-y-1.5">
					<Label for="loc-lat" class="text-[11px] font-bold">{isBn ? 'অক্ষাংশ' : 'Latitude'}</Label>
					<Input id="loc-lat" type="number" step="any" bind:value={lat} placeholder="—" class="h-9 font-mono text-xs" />
				</div>
				<div class="space-y-1.5">
					<Label for="loc-lng" class="text-[11px] font-bold">{isBn ? 'দ্রাঘিমাংশ' : 'Longitude'}</Label>
					<Input id="loc-lng" type="number" step="any" bind:value={lng} placeholder="—" class="h-9 font-mono text-xs" />
				</div>
				<div class="space-y-1.5">
					<Label for="loc-country" class="text-[11px] font-bold">{isBn ? 'দেশ' : 'Country'}</Label>
					<Select.Root type="single" bind:value={country}>
						<Select.Trigger id="loc-country" class="h-9 w-full text-xs">
							{COUNTRIES.find((c) => c.value === country)?.label ?? country}
						</Select.Trigger>
						<Select.Content>
							{#each COUNTRIES as c (c.value)}
								<Select.Item value={c.value} label={c.label}>{c.label}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			</div>

			<div class="space-y-1.5">
				<Label for="loc-address" class="text-[11px] font-bold flex items-center gap-1.5">
					<span>{isBn ? 'ঠিকানা' : 'Address'}</span>
					{#if reverseGeocoding}
						<Loader2 class="h-3 w-3 animate-spin text-muted-foreground" />
					{/if}
				</Label>
				<Input id="loc-address" bind:value={address} placeholder={isBn ? 'স্টোরের পূর্ণ ঠিকানা' : 'Full store address'} class="h-9 text-xs" />
			</div>

			<Dialog.Footer class="gap-2 sm:justify-between">
				<p class="self-center text-[11px] text-muted-foreground">
					{point ? '' : isBn ? 'সেভ করতে একটি লোকেশন বেছে নিন।' : 'Pick a location to enable saving.'}
				</p>
				<div class="flex gap-2">
					<Button type="button" variant="outline" disabled={saving} onclick={() => (open = false)}>{isBn ? 'বাতিল' : 'Cancel'}</Button>
					<Button type="submit" disabled={!point || saving} class="gap-1.5">
						{#if saving}<Loader2 class="h-4 w-4 animate-spin" />{:else}<MapPin class="h-4 w-4" />{/if}
						{isBn ? 'লোকেশন সেভ করুন' : 'Save Location'}
					</Button>
				</div>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
