<script lang="ts">
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import LeafletMap from '$lib/components/map/leaflet-map.svelte';
	import MediaUploadCard from '$lib/components/shared/MediaUploadCard.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import { isValidCoordinate } from '$lib/utils/geo';
	import { MapPin, Navigation, User, CheckCircle2, AlertTriangle, Zap, Heart, Clock, Loader2, DoorOpen, Package, FileText, Calendar } from 'lucide-svelte';
	import {
		money,
		pickLocale,
		type CheckoutState,
		type MerchantInfo,
		type Quote,
		type UserAddress
	} from './checkout-state.svelte';

	interface Suggestion {
		display_name: string;
		lat: number;
		lng: number;
	}

	let {
		co,
		merchant,
		quote,
		savedAddresses,
		orderMode = 'delivery'
	}: {
		co: CheckoutState;
		merchant: MerchantInfo | null;
		quote: Quote | null;
		savedAddresses: UserAddress[];
		orderMode?: string;
	} = $props();

	let locating = $state(false);
	let suggestions = $state<Suggestion[]>([]);
	let searching = $state(false);
	let debounce: ReturnType<typeof setTimeout> | null = null;
	let searchSeq = 0;

	const inBangladesh = isValidCoordinate;

	// Pharmacy Rx detection (either explicit Rx item in cart or pharmacy store)
	const hasRequiredRxItem = $derived(cart.items.some((i) => Boolean(i.requires_prescription)));
	const showRxUploadCard = $derived(hasRequiredRxItem || Boolean(merchant?.isPharmacy));

	// ASAP vs Schedule Later slot picker
	let scheduleMode = $state<'asap' | 'later'>(co.scheduledAt ? 'later' : 'asap');
	let selectedDayOffset = $state(0);

	const scheduleDays = $derived.by(() => {
		const out: { offset: number; label: string; dateStr: string }[] = [];
		const base = new Date();
		for (let i = 0; i < 5; i++) {
			const d = new Date(base.getFullYear(), base.getMonth(), base.getDate() + i);
			const yyyy = d.getFullYear();
			const mm = String(d.getMonth() + 1).padStart(2, '0');
			const dd = String(d.getDate()).padStart(2, '0');
			const label =
				i === 0
					? 'Today'
					: i === 1
						? 'Tomorrow'
						: d.toLocaleDateString('en-US', { weekday: 'short', day: 'numeric', month: 'short' });
			out.push({ offset: i, label, dateStr: `${yyyy}-${mm}-${dd}` });
		}
		return out;
	});

	const availableTimeSlots = $derived.by(() => {
		const day = scheduleDays[selectedDayOffset] ?? scheduleDays[0];
		if (!day) return [];
		const now = new Date();
		const minTime = new Date(now.getTime() + 45 * 60000); // at least 45 min from now
		const slots: { iso: string; label: string }[] = [];
		const [y, m, d] = day.dateStr.split('-').map(Number);
		for (let h = 8; h <= 22; h++) {
			for (const min of [0, 30]) {
				const slotDate = new Date(y, m - 1, d, h, min, 0, 0);
				if (slotDate.getTime() < minTime.getTime()) continue;
				const label = slotDate.toLocaleTimeString('en-US', {
					hour: 'numeric',
					minute: '2-digit',
					hour12: true
				});
				slots.push({ iso: slotDate.toISOString(), label });
			}
		}
		return slots;
	});

	function selectAsap() {
		scheduleMode = 'asap';
		co.scheduledAt = '';
	}

	function selectLater() {
		scheduleMode = 'later';
		if (!co.scheduledAt) {
			if (availableTimeSlots.length > 0) {
				co.scheduledAt = availableTimeSlots[0].iso;
			} else if (selectedDayOffset === 0) {
				selectedDayOffset = 1;
			}
		}
	}

	function handleRxUploaded(url: string) {
		co.prescriptionUrl = url;
		try {
			if (url) {
				localStorage.setItem('kazi_uploaded_rx', JSON.stringify({ url }));
			} else {
				localStorage.removeItem('kazi_uploaded_rx');
			}
		} catch {}
	}

	function onAddressInput(value: string) {
		co.editAddressText(value);
		if (debounce) clearTimeout(debounce);
		const q = value.trim();
		if (q.length < 2) {
			suggestions = [];
			searching = false;
			return;
		}
		searching = true;
		const id = ++searchSeq;
		debounce = setTimeout(async () => {
			try {
				const params = new URLSearchParams({ q });
				if (country.code && country.code !== 'ALL') {
					params.set('country', country.code);
				}
				if (isValidCoordinate(co.lat, co.lng)) {
					params.set('lat', String(co.lat));
					params.set('lng', String(co.lng));
				}
				const res = await api.get<Suggestion[]>(`/logistics/geocode?${params.toString()}`);
				if (id !== searchSeq) return;
				suggestions =
					res.success && Array.isArray(res.data)
						? res.data.filter((s) => isValidCoordinate(s.lat, s.lng)).slice(0, 8)
						: [];
			} catch {
				if (id === searchSeq) suggestions = [];
			} finally {
				if (id === searchSeq) searching = false;
			}
		}, 280);
	}

	function pickSuggestion(s: Suggestion) {
		suggestions = [];
		co.setPin(s.lat, s.lng, s.display_name);
	}

	function pickSaved(a: UserAddress) {
		suggestions = [];
		const lat = a.latitude ?? a.location?.lat;
		const lng = a.longitude ?? a.location?.lng;
		if (isValidCoordinate(lat, lng)) {
			co.setPin(lat as number, lng as number, a.full_address);
		} else {
			co.address = a.full_address;
			co.pinConfirmed = false;
		}
	}

	async function reverseGeocode(lat: number, lng: number): Promise<string | null> {
		try {
			const res = await api.get<{ address?: string }>(`/logistics/reverse-geocode?lat=${lat}&lng=${lng}`);
			return res.success && res.data?.address ? res.data.address : null;
		} catch {
			return null;
		}
	}

	async function onMapClick(lat: number, lng: number) {
		suggestions = [];
		co.setPin(lat, lng);
		const addr = await reverseGeocode(lat, lng);
		if (addr && co.lat === lat && co.lng === lng) co.address = addr;
	}

	function useCurrentLocation() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(t('co_geo_unsupported'));
			return;
		}
		locating = true;
		navigator.geolocation.getCurrentPosition(
			async (pos) => {
				const { latitude, longitude } = pos.coords;
				co.setPin(latitude, longitude);
				const addr = await reverseGeocode(latitude, longitude);
				if (addr) co.address = addr;
				locating = false;
				toast.success(t('co_geo_set'));
			},
			() => {
				locating = false;
				toast.error(t('co_geo_denied'));
			},
			{ enableHighAccuracy: true, timeout: 8000 }
		);
	}

	const distanceKm = $derived.by(() => {
		if (quote?.distance_km != null) return quote.distance_km;
		return null;
	});

	const estimate = $derived(
		merchant
			? getDeliveryEstimate({
					distanceKm,
					merchantLat: merchant.lat,
					merchantLng: merchant.lng,
					userLat: co.lat,
					userLng: co.lng,
					prepTimeMin: merchant.prepTimeMin
				})
			: null
	);

	const radius = $derived(quote?.delivery_radius_km ?? null);
	const outOfRange = $derived(
		quote?.deliverable === false ||
			(radius != null && estimate != null && estimate.distanceKm >= 0 && estimate.distanceKm > radius)
	);

	const mapMarkers = $derived([
		{ id: 'me', lat: co.lat, lng: co.lng, kind: 'customer' as const, label: t('co_deliver_to') },
		...(merchant && merchant.lat != null && merchant.lng != null
			? [{ id: 'rest', lat: merchant.lat, lng: merchant.lng, kind: 'restaurant' as const }]
			: [])
	]);
</script>

<div class="space-y-6">
	<!-- Contact -->
	{#if !auth.isLoggedIn}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
			<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
						<User class="w-4 h-4 text-[#00EB79]" />
						<span>{t('co_contact_info')}</span>
					</CardTitle>
					<span class="text-xs text-slate-500 dark:text-slate-400">
						{t('co_guest_line')}
						<a href="/auth/login?redirect=/cart" class="font-bold text-[#5B4DFF] hover:underline">{t('co_sign_in')}</a>
					</span>
				</div>
			</CardHeader>
			<CardContent class="p-6 space-y-4">
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					<div>
						<label for="co-name" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">{t('co_name')} *</label>
						<Input id="co-name" bind:value={co.guestName} autocomplete="name" placeholder={t('co_name_ph')}
							class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs" />
					</div>
					<div>
						<label for="co-phone" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">{t('co_phone')} *</label>
						<Input id="co-phone" type="tel" inputmode="tel" autocomplete="tel" bind:value={co.guestPhone} placeholder={getCountryPlaceholders(country.code, country.current).phone}
							class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs" />
					</div>
				</div>
				<div>
					<label for="co-email" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">{t('co_email_opt')}</label>
					<Input id="co-email" type="email" autocomplete="email" bind:value={co.guestEmail}
						class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs" />
				</div>
			</CardContent>
		</Card>
	{:else}
		<div class="px-5 py-3 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200/80 dark:border-slate-800 flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300">
			<User class="w-4 h-4 text-[#00EB79]" />
			<span>{t('co_ordering_as', { name: auth.user?.full_name || auth.user?.phone || auth.user?.email || '' })}</span>
		</div>
	{/if}

	<!-- Address & pin -->
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
			<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
				<MapPin class="w-4 h-4 text-[#00EB79]" />
				<span>{t('co_address_label')}</span>
			</CardTitle>
		</CardHeader>
		<CardContent class="p-6 space-y-4">
			{#if savedAddresses.length > 0}
				<div class="space-y-2">
					<div class="text-xs font-bold text-slate-700 dark:text-slate-300">{t('co_saved_addresses')}</div>
					<div class="flex flex-wrap gap-2">
						{#each savedAddresses as a (a.id)}
							<button
								type="button"
								onclick={() => pickSaved(a)}
								class="px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {co.address === a.full_address
									? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]'
									: 'bg-white dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
							>
								{a.label}
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<Button type="button" variant="outline" class="rounded-xl h-10 text-xs font-bold" onclick={useCurrentLocation} disabled={locating}>
				{#if locating}<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />{t('co_locating')}{:else}<Navigation class="w-4 h-4 mr-1.5" />{t('co_use_current_location')}{/if}
			</Button>

			<div class="relative">
				<label for="co-address" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">{t('full_address')} *</label>
				<Input
					id="co-address"
					value={co.address}
					oninput={(e) => onAddressInput((e.currentTarget as HTMLInputElement).value)}
					autocomplete="street-address"
					placeholder={getCountryPlaceholders(country.code, country.current).streetAddress}
					class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs"
				/>
				{#if suggestions.length > 0}
					<ul class="absolute z-20 left-0 right-0 mt-1 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg overflow-hidden">
						{#each suggestions as s}
							<li>
								<button type="button" onclick={() => pickSuggestion(s)}
									class="w-full text-left px-3 py-2.5 text-xs text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
									{s.display_name}
								</button>
							</li>
						{/each}
					</ul>
				{:else if searching}
					<div class="absolute right-3 top-9"><Loader2 class="w-4 h-4 animate-spin text-slate-400" /></div>
				{/if}
			</div>

			{#if co.pinConfirmed}
				<div class="flex items-center gap-1.5 text-[11px] font-bold text-emerald-600 dark:text-emerald-400">
					<CheckCircle2 class="w-3.5 h-3.5" /><span>{t('co_pin_confirmed')}</span>
				</div>
			{:else}
				<div class="flex items-start gap-1.5 text-[11px] font-semibold text-amber-600 dark:text-amber-400">
					<AlertTriangle class="w-3.5 h-3.5 mt-0.5 shrink-0" /><span>{t('co_pin_unconfirmed')}</span>
				</div>
			{/if}

			<div class="space-y-1.5">
				<LeafletMap center={[co.lat, co.lng]} zoom={16} markers={mapMarkers} height="h-56" {onMapClick} />
				<p class="text-[11px] text-slate-500 dark:text-slate-400">{t('co_pin_hint')}</p>
			</div>

			{#if estimate && estimate.distanceKm >= 0 && !outOfRange}
				<div class="px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-200">
					{t('co_distance_eta', { distance: estimate.distanceText, eta: estimate.etaText })}
				</div>
			{/if}

			{#if outOfRange}
				<div class="p-3 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 text-xs font-semibold text-rose-700 dark:text-rose-300 flex items-start gap-2" role="alert">
					<AlertTriangle class="w-4 h-4 mt-0.5 shrink-0" />
					<span>
						{#if quote?.reason}{pickLocale(quote.reason)}
						{:else if radius}{t('co_out_of_range', { radius })}
						{:else}{t('co_out_of_range_generic')}{/if}
					</span>
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Options -->
	<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
		<CardContent class="p-6 space-y-5">
			<!-- Delivery Timing: ASAP vs Schedule Later -->
			<div class="space-y-3">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
					<Clock class="w-3.5 h-3.5 text-[#00EB79]" />
					<span>Delivery Time</span>
				</span>
				<div class="grid grid-cols-2 gap-2">
					<button
						type="button"
						onclick={selectAsap}
						aria-pressed={scheduleMode === 'asap'}
						class="h-11 px-3 rounded-xl border text-xs font-bold flex items-center justify-center gap-2 transition-all cursor-pointer {scheduleMode === 'asap'
							? 'bg-emerald-50 dark:bg-emerald-950/30 border-[#00EB79] text-emerald-900 dark:text-emerald-200 shadow-2xs'
							: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
					>
						<Zap class="w-3.5 h-3.5 text-emerald-500" />
						<span>ASAP (Standard)</span>
					</button>
					<button
						type="button"
						onclick={selectLater}
						aria-pressed={scheduleMode === 'later'}
						class="h-11 px-3 rounded-xl border text-xs font-bold flex items-center justify-center gap-2 transition-all cursor-pointer {scheduleMode === 'later'
							? 'bg-indigo-50 dark:bg-indigo-950/30 border-[#5B4DFF] text-[#5B4DFF] dark:text-indigo-200 shadow-2xs'
							: 'bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
					>
						<Calendar class="w-3.5 h-3.5" />
						<span>Schedule Later</span>
					</button>
				</div>

				{#if scheduleMode === 'later'}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40 p-3 space-y-3">
						<!-- Date Tabs -->
						<div class="flex items-center gap-1.5 overflow-x-auto pb-1">
							{#each scheduleDays as day (day.offset)}
								<button
									type="button"
									onclick={() => {
										selectedDayOffset = day.offset;
									}}
									class="px-3 py-1.5 rounded-lg text-[11px] font-bold whitespace-nowrap transition-colors cursor-pointer {selectedDayOffset === day.offset
										? 'bg-[#5B4DFF] text-white'
										: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
								>
									{day.label}
								</button>
							{/each}
						</div>

						<!-- 30-min Time Slots -->
						{#if availableTimeSlots.length === 0}
							<p class="text-[11px] text-slate-500 italic py-2 text-center">
								No remaining slots for today — select Tomorrow above.
							</p>
						{:else}
							<div class="grid grid-cols-3 sm:grid-cols-4 gap-1.5 max-h-40 overflow-y-auto pr-1">
								{#each availableTimeSlots as slot (slot.iso)}
									{@const active = co.scheduledAt === slot.iso}
									<button
										type="button"
										onclick={() => (co.scheduledAt = slot.iso)}
										class="py-1.5 px-2 rounded-lg text-[11px] font-bold border transition-all cursor-pointer {active
											? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
											: 'bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
									>
										{slot.label}
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</div>

			<div>
				<label for="co-notes" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">{t('co_notes')}</label>
				<Input id="co-notes" bind:value={co.deliveryNotes} maxlength={200} placeholder={t('co_notes_ph')}
					class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs" />
			</div>

			{#if showRxUploadCard}
				<div class="rounded-2xl border p-4 space-y-3 {hasRequiredRxItem && !co.prescriptionUrl
					? 'border-rose-300 bg-rose-50/50 dark:bg-rose-950/20 dark:border-rose-800'
					: 'border-emerald-200 bg-emerald-50/40 dark:bg-emerald-950/20 dark:border-emerald-800'}">
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-1.5">
							<FileText class="w-4 h-4 text-emerald-600" />
							<span>Pharmacy Prescription (Rx)</span>
						</span>
						{#if co.prescriptionUrl}
							<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-100 text-emerald-700">
								Attached
							</span>
						{:else if hasRequiredRxItem}
							<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-rose-100 text-rose-700">
								Required
							</span>
						{:else}
							<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-slate-100 text-slate-600">
								Optional
							</span>
						{/if}
					</div>
					<MediaUploadCard
						label="Upload Doctor's Prescription"
						value={co.prescriptionUrl}
						folder="prescriptions"
						aspect="banner"
						hint="Clear photo of valid prescription (JPG, PNG, WebP) for pharmacist verification."
						onUploaded={handleRxUploaded}
					/>
				</div>
			{/if}

			<button
				type="button"
				onclick={() => (co.isPriority = !co.isPriority)}
				aria-pressed={co.isPriority}
				class="w-full p-3 rounded-2xl border text-left flex items-center justify-between transition-all cursor-pointer {co.isPriority
					? 'bg-amber-50 dark:bg-amber-950/30 border-amber-400 text-amber-900 dark:text-amber-200'
					: 'bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
			>
				<span class="flex items-center gap-2">
					<Zap class="w-4 h-4 text-amber-500" />
					<span>
						<span class="block text-xs font-bold">{t('co_priority')}</span>
						<span class="block text-[10px] text-slate-500 dark:text-slate-400">
							{t('co_priority_desc')}{#if quote && quote.priority_fee > 0} (+{money(quote.priority_fee, quote.currency)}){/if}
						</span>
					</span>
				</span>
				<span class="text-xs font-black">{co.isPriority ? t('co_on') : t('co_add')}</span>
			</button>

			{#if orderMode === 'delivery'}
				<div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-2.5">
					<span class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
						<DoorOpen class="w-3.5 h-3.5 text-[#00EB79]" />
						{t('ui_dropoff_preference')}
					</span>
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
						{#each [
							{
								value: 'meet_at_door',
								titleEn: 'Meet at Door',
								titleBn: '',
								descEn: 'OTP code verification',
								descBn: '',
								Icon: DoorOpen
							},
							{
								value: 'meet_outside',
								titleEn: 'Meet Outside',
								titleBn: '',
								descEn: 'Meet rider at gate/curb',
								descBn: '',
								Icon: User
							},
							{
								value: 'leave_at_door',
								titleEn: 'Leave at Door',
								titleBn: '',
								descEn: 'Photo proof · No OTP',
								descBn: '',
								Icon: Package
							}
						] as const as opt}
							{@const ModeIcon = opt.Icon}
							<button
								type="button"
								onclick={() => (co.dropoffMode = opt.value)}
								aria-pressed={co.dropoffMode === opt.value}
								class="p-2.5 rounded-2xl border text-left transition-all cursor-pointer flex items-start gap-2 {co.dropoffMode === opt.value
									? 'bg-emerald-50 dark:bg-emerald-950/30 border-[#00EB79] text-emerald-950 dark:text-emerald-100'
									: 'bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
							>
								<ModeIcon class="w-4 h-4 shrink-0 mt-0.5 {co.dropoffMode === opt.value ? 'text-[#00EB79]' : 'text-slate-400'}" />
								<span class="min-w-0">
									<span class="block text-xs font-bold leading-tight">{i18n.isBangla ? opt.titleBn : opt.titleEn}</span>
									<span class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">{i18n.isBangla ? opt.descBn : opt.descEn}</span>
								</span>
							</button>
						{/each}
					</div>
				</div>
			{/if}

			<div class="pt-2 border-t border-slate-100 dark:border-slate-800 space-y-2">
				<span class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
					<Heart class="w-3.5 h-3.5 text-rose-500" />{t('co_tip')}
				</span>
				<div class="flex flex-wrap gap-2">
					{#each ((quote?.currency ?? country.current.currency) === 'BDT' ? [0, 20, 30, 50, 100] : [0, 1, 2, 5, 10]) as amt}
						<button
							type="button"
							onclick={() => (co.tip = amt)}
							class="px-3.5 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer {co.tip === amt
								? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]'
								: 'bg-white dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'}"
						>
							{amt === 0 ? t('co_tip_none') : money(amt * 100, quote?.currency ?? country.current.currency)}
						</button>
					{/each}
				</div>
			</div>
		</CardContent>
	</Card>
</div>
