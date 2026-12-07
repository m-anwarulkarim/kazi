<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { showDesktopNotification } from '$lib/utils/desktop-notification';
	import type { MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ArrowLeft, ChevronDown, ChevronUp, Loader2, Map, MapPin, PartyPopper, XCircle } from 'lucide-svelte';
	import type { RideTrip } from '../../_lib/types';
	import { statusBadgeText } from '../../_lib/ride-data';
	import RideMapCard from '../../_components/RideMapCard.svelte';
	import ActiveRidePanel from '../../_components/ActiveRidePanel.svelte';
	import RideRatingCard from '../../_components/RideRatingCard.svelte';

	const isBn = $derived(i18n.isBangla);
	const rideId = $derived(page.params.id);

	let loading = $state(true);
	let activeRide = $state<RideTrip | null>(null);
	let finishedRide = $state<RideTrip | null>(null); // completed or cancelled — terminal view
	let completedToRate = $state<RideTrip | null>(null);
	let selectedRating = $state(5);
	let reviewComment = $state('');
	let submittingRating = $state(false);
	let cancelReason = $state('প্ল্যান পরিবর্তন হয়েছে');
	let cancelling = $state(false);
	let showCancelBox = $state(false);
	let showMap = $state(false);

	let pollTimer: ReturnType<typeof setInterval> | null = null;

	function paymentMethodLabel(method?: string): string {
		switch (method) {
			case 'wallet': return t('wallet');
			case 'bkash': return t('pm_bkash');
			case 'card':
			case 'stripe':
			case 'apple_pay':
			case 'google_pay':
				return t('ui_card_stripe');
			default: return t('cod_tag');
		}
	}

	const mapCenter = $derived<[number, number]>(
		activeRide?.pickup_location?.lat
			? [activeRide.pickup_location.lat, activeRide.pickup_location.lng]
			: [23.7808, 90.4168]
	);

	const markers = $derived.by<MapMarker[]>(() => {
		if (!activeRide) return [];
		const list: MapMarker[] = [];
		if (activeRide.pickup_location) {
			list.push({ id: 'p', lat: activeRide.pickup_location.lat, lng: activeRide.pickup_location.lng, kind: 'customer', label: t('otype_pickup') });
		}
		if (activeRide.dropoff_location) {
			list.push({ id: 'd', lat: activeRide.dropoff_location.lat, lng: activeRide.dropoff_location.lng, kind: 'customer', label: t('ui_dropoff') });
		}
		if (
			activeRide.driver?.current_location &&
			(activeRide.driver.current_location.lat !== 0 || activeRide.driver.current_location.lng !== 0)
		) {
			list.push({
				id: 'driver',
				lat: activeRide.driver.current_location.lat,
				lng: activeRide.driver.current_location.lng,
				kind: 'rider',
				label: activeRide.driver.user?.full_name || (t('ui_your_driver'))
			});
		}
		return list;
	});

	const polyline = $derived.by<[number, number][]>(() => {
		const p = activeRide?.pickup_location;
		const d = activeRide?.dropoff_location;
		if (p && d) return [[p.lat, p.lng], [d.lat, d.lng]];
		return [];
	});

	const driverDistanceKm = $derived.by<number | null>(() => {
		if (!activeRide?.driver?.current_location || !activeRide.pickup_location) return null;
		const dLat = activeRide.driver.current_location.lat;
		const dLng = activeRide.driver.current_location.lng;
		if (dLat === 0 && dLng === 0) return null;
		const targetLat = activeRide.status === 'in_progress' ? activeRide.dropoff_location?.lat : activeRide.pickup_location.lat;
		const targetLng = activeRide.status === 'in_progress' ? activeRide.dropoff_location?.lng : activeRide.pickup_location.lng;
		if (!targetLat || !targetLng) return null;

		const R = 6371;
		const dL = ((targetLat - dLat) * Math.PI) / 180;
		const dG = ((targetLng - dLng) * Math.PI) / 180;
		const a =
			Math.sin(dL / 2) * Math.sin(dL / 2) +
			Math.cos((dLat * Math.PI) / 180) * Math.cos((targetLat * Math.PI) / 180) * Math.sin(dG / 2) * Math.sin(dG / 2);
		const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
		return Math.round(R * c * 10) / 10;
	});

	async function syncActiveRide(silent = true) {
		if (!auth.isLoggedIn) return;
		try {
			const prevStatus = activeRide?.status;
			const res = await api.get<RideTrip | null>('/logistics/rides/active');
			if (res.success) {
				if (res.data && res.data.id === rideId) {
					if (prevStatus && prevStatus !== res.data.status) {
						toast.info(statusBadgeText(res.data.status, isBn));
						showDesktopNotification(statusBadgeText(res.data.status, isBn), {
							body: t('ride_update'),
							tag: `ride-status-${res.data.id}`
						});
					}
					activeRide = res.data;
				} else {
					// No longer this ride's active session — it finished. Look it up in history.
					activeRide = null;
					await resolveFinishedRide();
				}
			}
		} catch {
			if (!silent) toast.error(t('ui_could_not_refresh_ride_status'));
		} finally {
			loading = false;
		}
	}

	async function resolveFinishedRide() {
		try {
			const res = await api.get<RideTrip[]>('/logistics/rides/history?limit=12');
			if (res.success && Array.isArray(res.data)) {
				const match = res.data.find((r) => r.id === rideId);
				if (match) {
					finishedRide = match;
					if (match.status === 'completed' && !match.rating_by_rider) {
						completedToRate = match;
					}
				}
			}
		} catch {
			// ignore — finishedRide stays null, falls back to the generic "not found" state
		}
	}

	async function cancelActiveRide() {
		if (!activeRide) return;
		cancelling = true;
		try {
			const res = await api.post(`/logistics/rides/${activeRide.id}/cancel`, {
				reason: cancelReason.trim() || (t('ui_cancelled_by_passenger'))
			});
			if (res.success) {
				toast.success(t('ride_cancelled'));
				showCancelBox = false;
				activeRide = null;
				await resolveFinishedRide();
			} else {
				toast.error(res.error || (t('ui_could_not_cancel_2')));
			}
		} catch (err: any) {
			toast.error(err.message || (t('ui_could_not_cancel_2')));
		} finally {
			cancelling = false;
		}
	}

	async function submitRating(rideIdToRate: string, comment?: string) {
		submittingRating = true;
		try {
			const payload: Record<string, any> = { rating: selectedRating };
			if (comment && comment.trim()) {
				payload.comment = comment.trim();
			}
			const res = await api.post(`/logistics/rides/${rideIdToRate}/rate`, payload);
			if (res.success) {
				toast.success(isBn ? `ধন্যবাদ! আপনার রেটিং ও রিভিউ গ্রহণ করা হয়েছে।` : `Thanks! Your rating and feedback were submitted.`);
				completedToRate = null;
			} else {
				toast.error(res.error || (t('ui_could_not_submit_rating')));
			}
		} catch (err: any) {
			toast.error(err.message || (t('ui_could_not_submit_rating')));
		} finally {
			submittingRating = false;
		}
	}

	function copyPIN(pin: string) {
		navigator.clipboard?.writeText(pin);
		toast.success(isBn ? `স্টার্ট পিন কপি হয়েছে: ${pin}` : `Start PIN copied: ${pin}`);
	}

	const noop = () => {};

	onMount(async () => {
		if (!auth.isLoggedIn) {
			goto('/rides');
			return;
		}
		await syncActiveRide(true);
		if (!activeRide && !finishedRide) {
			// Nothing matched this id at all — it's not this rider's ride.
			loading = false;
		}
		pollTimer = setInterval(() => syncActiveRide(true), 4000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>{t('ui_track_your_ride')} | KAZI</title>
</svelte:head>

<div class="min-h-[70vh] max-w-6xl mx-auto px-4 sm:px-6 py-8 space-y-6">
	<a href="/rides" class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-[#00EB79] transition-colors">
		<ArrowLeft class="w-3.5 h-3.5" />
		{t('ui_back_to_ride_booking')}
	</a>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<Loader2 class="w-8 h-8 animate-spin mx-auto mb-3 text-[#00EB79]" />
			{t('ui_loading_your_ride')}
		</div>
	{:else if activeRide}
		<div class="text-center space-y-1.5">
			<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#00EB79]/10 text-emerald-700 dark:text-[#00EB79] text-[11px] font-black uppercase tracking-wide">
				{t('ui_live_gps_safety_pin')}
			</div>
			<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
				{t('ui_your_ride_is_on_the_way')}
			</h1>
		</div>

		<div class="max-w-2xl mx-auto space-y-6">
			<!-- Main Active Ride Card (Expanded, Clearer Progress) -->
			<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-lg bg-white dark:bg-[#061510] overflow-hidden">
				<CardContent class="p-6 sm:p-7 space-y-6">
					<ActiveRidePanel {activeRide} {cancelActiveRide} bind:cancelReason {cancelling} {copyPIN} {driverDistanceKm} {isBn} {paymentMethodLabel} bind:showCancelBox />
				</CardContent>
			</Card>

			<!-- Map Toggle Section (Below by default, toggleable) -->
			<div class="space-y-3">
				<button
					type="button"
					onclick={() => (showMap = !showMap)}
					class="w-full flex items-center justify-between p-4 rounded-2xl bg-white dark:bg-[#071913] border border-slate-200 dark:border-white/10 hover:border-[#00EB79]/40 text-slate-800 dark:text-slate-200 shadow-sm transition-all cursor-pointer group"
				>
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-[#00EB79]/15 text-[#00EB79] flex items-center justify-center group-hover:scale-105 transition-transform">
							<Map class="w-4 h-4" />
						</div>
						<div class="text-left">
							<p class="text-xs font-black text-slate-900 dark:text-white flex items-center gap-2">
								{t('live_route_map')}
								<span class="text-[10px] px-2 py-0.5 rounded-full bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] font-bold">
									{showMap ? (t('pm_hide')) : (t('view'))}
								</span>
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{t('ui_tap_to_inspect_real_time_captain_location_')}
							</p>
						</div>
					</div>
					<div class="p-1 rounded-lg bg-slate-100 dark:bg-white/5 text-slate-400 group-hover:text-[#00EB79] transition-colors">
						{#if showMap}
							<ChevronUp class="w-4 h-4" />
						{:else}
							<ChevronDown class="w-4 h-4" />
						{/if}
					</div>
				</button>

				{#if showMap}
					<div class="animate-in fade-in slide-in-from-top-2 duration-300">
						<RideMapCard
							{activeRide}
							applyPreset={noop}
							dropoff={null}
							handleMapClick={noop}
							{isBn}
							{mapCenter}
							{markers}
							pickup={null}
							pinMode="pickup"
							{polyline}
							presets={[]}
							{syncActiveRide}
							useMyLocation={noop}
						/>
					</div>
				{/if}
			</div>
		</div>
	{:else if completedToRate}
		<div class="max-w-xl mx-auto space-y-4">
			<div class="text-center space-y-1.5">
				<PartyPopper class="w-10 h-10 text-[#00EB79] mx-auto" />
				<h1 class="text-2xl font-black text-slate-900 dark:text-white">
					{t('ui_trip_completed')}
				</h1>
				<p class="text-xs text-slate-500">{t('ui_tell_us_about_your_experience')}</p>
			</div>
			<RideRatingCard bind:completedToRate bind:selectedRating bind:reviewComment {submitRating} {submittingRating} />
			<div class="text-center">
				<a href="/rides">
					<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
						{t('ui_book_another_ride')}
					</Button>
				</a>
			</div>
		</div>
	{:else if finishedRide}
		<div class="max-w-md mx-auto text-center space-y-4 py-10">
			{#if finishedRide.status === 'cancelled'}
				<XCircle class="w-12 h-12 text-rose-500 mx-auto" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('ui_ride_cancelled')}</h1>
			{:else}
				<PartyPopper class="w-12 h-12 text-[#00EB79] mx-auto" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('ui_trip_completed_2')}</h1>
			{/if}
			<a href="/rides">
				<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
					{t('ui_book_another_ride')}
				</Button>
			</a>
		</div>
	{:else}
		<div class="max-w-md mx-auto text-center space-y-4 py-10">
			<XCircle class="w-12 h-12 text-slate-400 mx-auto" />
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{t('ui_ride_not_found')}</h1>
			<a href="/rides">
				<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
					{t('ui_back_to_ride_booking')}
				</Button>
			</a>
		</div>
	{/if}
</div>
