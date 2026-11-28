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
				return isBn ? 'কার্ড / স্ট্রাইপ' : 'Card / Stripe';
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
			list.push({ id: 'p', lat: activeRide.pickup_location.lat, lng: activeRide.pickup_location.lng, kind: 'customer', label: isBn ? 'পিকআপ' : 'Pickup' });
		}
		if (activeRide.dropoff_location) {
			list.push({ id: 'd', lat: activeRide.dropoff_location.lat, lng: activeRide.dropoff_location.lng, kind: 'customer', label: isBn ? 'গন্তব্য' : 'Dropoff' });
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
				label: activeRide.driver.user?.full_name || (isBn ? 'আপনার ড্রাইভার' : 'Your driver')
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
							body: isBn ? 'রাইড আপডেট' : 'Ride update',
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
			if (!silent) toast.error(isBn ? 'আপডেট আনা যায়নি' : 'Could not refresh ride status');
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
				reason: cancelReason.trim() || (isBn ? 'প্যাসেঞ্জার বাতিল করেছেন' : 'Cancelled by passenger')
			});
			if (res.success) {
				toast.success(isBn ? 'রাইড বাতিল হয়েছে' : 'Ride cancelled');
				showCancelBox = false;
				activeRide = null;
				await resolveFinishedRide();
			} else {
				toast.error(res.error || (isBn ? 'বাতিল করা যায়নি' : 'Could not cancel'));
			}
		} catch (err: any) {
			toast.error(err.message || (isBn ? 'বাতিল করা যায়নি' : 'Could not cancel'));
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
				toast.error(res.error || (isBn ? 'রেটিং দেওয়া যায়নি' : 'Could not submit rating'));
			}
		} catch (err: any) {
			toast.error(err.message || (isBn ? 'রেটিং দেওয়া যায়নি' : 'Could not submit rating'));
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
	<title>{isBn ? 'আপনার রাইড ট্র্যাক করুন' : 'Track Your Ride'} | KAZI</title>
</svelte:head>

<div class="min-h-[70vh] max-w-6xl mx-auto px-4 sm:px-6 py-8 space-y-6">
	<a href="/rides" class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-[#00EB79] transition-colors">
		<ArrowLeft class="w-3.5 h-3.5" />
		{isBn ? 'রাইড বুকিং-এ ফিরে যান' : 'Back to ride booking'}
	</a>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<Loader2 class="w-8 h-8 animate-spin mx-auto mb-3 text-[#00EB79]" />
			{isBn ? 'আপনার রাইড লোড হচ্ছে...' : 'Loading your ride...'}
		</div>
	{:else if activeRide}
		<div class="text-center space-y-1.5">
			<div class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#00EB79]/10 text-emerald-700 dark:text-[#00EB79] text-[11px] font-black uppercase tracking-wide">
				{isBn ? 'লাইভ জিপিএস ও সেফটি পিন' : 'Live GPS & Safety PIN'}
			</div>
			<h1 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
				{isBn ? 'আপনার রাইড ট্র্যাক করুন' : 'Your Ride Is On The Way'}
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
								{isBn ? 'লাইভ রুট ম্যাপ' : 'Live Route Map'}
								<span class="text-[10px] px-2 py-0.5 rounded-full bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] font-bold">
									{showMap ? (isBn ? 'লুকান' : 'Hide') : (isBn ? 'দেখুন' : 'View')}
								</span>
							</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400">
								{isBn ? 'ড্রাইভারের বর্তমান অবস্থান ও ভ্রমণের পথ দেখতে ট্যাপ করুন' : 'Tap to inspect real-time captain location & route'}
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
					{isBn ? 'যাত্রা সম্পন্ন হয়েছে!' : 'Trip Completed!'}
				</h1>
				<p class="text-xs text-slate-500">{isBn ? 'আপনার অভিজ্ঞতা জানান' : 'Tell us about your experience'}</p>
			</div>
			<RideRatingCard bind:completedToRate bind:selectedRating bind:reviewComment {submitRating} {submittingRating} />
			<div class="text-center">
				<a href="/rides">
					<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
						{isBn ? 'আরেকটা রাইড বুক করুন' : 'Book Another Ride'}
					</Button>
				</a>
			</div>
		</div>
	{:else if finishedRide}
		<div class="max-w-md mx-auto text-center space-y-4 py-10">
			{#if finishedRide.status === 'cancelled'}
				<XCircle class="w-12 h-12 text-rose-500 mx-auto" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">{isBn ? 'রাইড বাতিল হয়েছে' : 'Ride Cancelled'}</h1>
			{:else}
				<PartyPopper class="w-12 h-12 text-[#00EB79] mx-auto" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">{isBn ? 'যাত্রা সম্পন্ন হয়েছে' : 'Trip Completed'}</h1>
			{/if}
			<a href="/rides">
				<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
					{isBn ? 'আরেকটা রাইড বুক করুন' : 'Book Another Ride'}
				</Button>
			</a>
		</div>
	{:else}
		<div class="max-w-md mx-auto text-center space-y-4 py-10">
			<XCircle class="w-12 h-12 text-slate-400 mx-auto" />
			<h1 class="text-xl font-black text-slate-900 dark:text-white">{isBn ? 'এই রাইড খুঁজে পাওয়া যায়নি' : 'Ride not found'}</h1>
			<a href="/rides">
				<Button class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs h-10 px-6 cursor-pointer">
					{isBn ? 'রাইড বুকিং-এ ফিরে যান' : 'Back to ride booking'}
				</Button>
			</a>
		</div>
	{/if}
</div>
