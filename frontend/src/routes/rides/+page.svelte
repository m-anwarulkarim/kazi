<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { userLocation } from '$lib/stores/location.svelte';
	import { onMount, onDestroy } from "svelte";
	import { goto } from "$app/navigation";
	import { api } from "$lib/api";
	import { auth } from "$lib/stores/auth.svelte";
	import { country } from "$lib/stores/country.svelte";
	import { normalizePhoneForCountry, normalizePhone } from "$lib/auth/phone";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import type { MapMarker } from "$lib/components/map/leaflet-map.svelte";
	import { Card, CardContent } from "$lib/components/ui/card/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import { toast } from "svelte-sonner";
	import { Car, Bike, ShieldCheck, History, Wallet, Crown, Bus, Baby, Users, MapPin } from "lucide-svelte";
	import type { RideTrip, FareEstimate, CategoryTabKey, LocationSuggestion } from "./_lib/types";
	import { ALL_RIDE_PRESETS, DHAKA_PRESETS, getLocationPresets, isInsideBangladesh, presetDisplayAddress, statusBadgeText, toBackendVehicleType, type RidePreset } from "./_lib/ride-data";
	import RideHero from "./_components/RideHero.svelte";
	import RideCategorySection from "./_components/RideCategorySection.svelte";
	import RideRatingCard from "./_components/RideRatingCard.svelte";
	import RideMapCard from "./_components/RideMapCard.svelte";
	import ActiveRidePanel from "./_components/ActiveRidePanel.svelte";
	import RideBookingForm from "./_components/RideBookingForm.svelte";
	import RideHistoryCard from "./_components/RideHistoryCard.svelte";
	import FleetSection from "./_components/FleetSection.svelte";
	import FaqSection from "./_components/FaqSection.svelte";
	import KidsSafeRideSection from "./_components/KidsSafeRideSection.svelte";
	import { showDesktopNotification } from "$lib/utils/desktop-notification";

	let isBn = $derived(i18n.locale === 'bn');


	let activeCategory = $state<CategoryTabKey>('rides');
	let kidsSubTab = $state<'single' | 'recurring' | 'profiles' | 'school_mgmt'>('school_mgmt');
	let heroSearchQuery = $state('');
	let showHeroSuggestions = $state(false);
	let openFaqIndex = $state<number | null>(0);
	let activeFleetPill = $state('comfort');

	const CATEGORY_TABS = $derived([
		{
			key: 'rides' as CategoryTabKey,
			title: t('rides'),
			subtitle: t('everyday_cars_on_demand'),
			bannerTitle: t('rides'),
			bannerDesc: t('order_a_ride_with_kazi_and_go_further_faster'),
			bannerImage: '/images/rides/banner-rides.jpg',
			vehicle: 'car' as const,
			showTitleInBanner: true
		},
		{
			key: 'bike' as CategoryTabKey,
			title: t('bike_express'),
			subtitle: t('dhakas_most_affordable_rides'),
			bannerTitle: t('bike_express'),
			bannerDesc: t('beat_city_traffic_in_minutes_with_verified_kazi_bi'),
			bannerImage: '/images/rides/fleet-bike.jpg',
			vehicle: 'bike' as const,
			showTitleInBanner: true
		},
		{
			key: 'airport' as CategoryTabKey,
			title: t('city_airport'),
			subtitle: t('now_on_kazi'),
			bannerTitle: t('city_airport'),
			bannerDesc: t('spacious_reliable_pickups_and_seamless_dropoffs_at'),
			bannerImage: '/images/rides/need-airport.jpg',
			vehicle: 'premium' as const,
			showTitleInBanner: true
		},
		{
			key: 'school' as CategoryTabKey,
			title: isBn ? 'স্কুল রাইডস ও ম্যানেজমেন্ট' : 'School Rides & Management',
			subtitle: isBn ? 'নিরাপদ স্কুল পুল, অ্যাটেনডেন্স ও মাসিক পাস' : 'Safe school hub, attendance & passes',
			bannerTitle: isBn ? 'স্কুল ম্যানেজমেন্ট ও সেফরাইড™' : 'School Management & SafeRide™',
			bannerDesc: isBn
				? 'ভেরিফায়েড স্কুল ও মাদ্রাসা ডিরেক্টরি, ৪-ডিজিট গেট হ্যান্ডওভার পিন, ১-ট্যাপ ছুটি (Absent), লাইভ ট্র্যাকিং ও মাসিক ট্রান্সপোর্ট পাস — সব এক জায়গায়।'
				: 'Verified school directory, 4-digit Gate Handover PIN, 1-tap Absent toggle, live parent tracking & monthly school transport passes — all in one hub.',
			bannerImage: '/images/rides/banner-school.jpg',
			vehicle: 'car' as const,
			showTitleInBanner: true
		}
	]);

	let currentTab = $derived(CATEGORY_TABS.find((t) => t.key === activeCategory) || CATEGORY_TABS[0]);

	const SCHOOL_HIGHLIGHTS = $derived([
		{
			title: isBn ? 'ভেরিফায়েড স্কুল ও গেট পিন' : 'Verified Schools & Gate PIN',
			desc: isBn
				? 'ডেইলি ৪-ডিজিট গেট হ্যান্ডওভার পিন দিয়ে টিচার বা গার্ডের কাছে নিরাপদ হস্তান্তর ও ইনস্ট্যান্ট নোটিফিকেশন।'
				: 'Daily 4-digit Gate Handover PIN verified with school guards & teachers, with instant parent alerts.'
		},
		{
			title: isBn ? 'ডেইলি অ্যাটেনডেন্স ও ১-ট্যাপ ছুটি' : 'Daily Attendance & 1-Tap Absent',
			desc: isBn
				? 'সন্তান স্কুলে না গেলে ১ ট্যাপে Absent মার্ক করুন — ড্রাইভারের রুট থেকে আজকের পিকআপ অটো স্কিপ হবে।'
				: 'Mark your child absent in 1 tap so the driver automatically skips today’s pickup without calls.'
		},
		{
			title: isBn ? 'মাসিক ও টার্ম ট্রান্সপোর্ট পাস' : 'Monthly & Term Transport Pass',
			desc: isBn
				? 'সাপ্তাহিক, মাসিক বা ৩ মাসের ফিক্সড স্কুল পাস — নির্ধারিত চাইল্ডকেয়ার-ভেরিফায়েড ক্যাপ্টেন ও লাইভ ট্র্যাকিং।'
				: 'Flexible weekly, monthly, or term school passes with dedicated vetted captains & 24/7 live tracking.'
		}
	]);

	const RIDE_NEEDS = $derived([
		{
			id: 'effortless',
			title: t('effortless_ride_booking'),
			desc: t('from_economy_to_premium_options_pick_the_ride_that'),
			image: '/images/rides/fleet-comfort.jpg',
			vehicle: 'car' as const,
			presetDropoff: null as (typeof DHAKA_PRESETS)[number] | null
		},
		{
			id: 'airport',
			title: t('airport_rides'),
			desc: t('comfortable_and_spacious_rides_with_seamless_dropo'),
			image: '/images/rides/need-airport.jpg',
			vehicle: 'premium' as const,
			presetDropoff: DHAKA_PRESETS[7]
		},
		{
			id: 'intercity',
			title: t('intercity_routes'),
			desc: t('convenient_citytocity_travel_across_dhaka_gazipur'),
			image: '/images/rides/need-intercity.jpg',
			vehicle: 'shuttle' as const,
			presetDropoff: DHAKA_PRESETS[4]
		},
		{
			id: 'flexible',
			title: t('flexible_travel_options'),
			desc: t('ondemand_pickups_guest_bookings_and_4digit_safety'),
			image: '/images/rides/need-flexible.jpg',
			vehicle: 'bike' as const,
			presetDropoff: DHAKA_PRESETS[1]
		}
	]);

	const FLEET_ITEMS = $derived([
		{
			id: 'comfort',
			name: t('comfort'),
			pillSub: t('everyday_premium'),
			desc: t('use_our_premium_ac_rides_for_everyday_trips_and_co'),
			cta: t('book_comfort'),
			image: '/images/rides/fleet-comfort.jpg',
			vehicle: 'car' as const,
			icon: Car
		},
		{
			id: 'executive',
			name: t('executive'),
			pillSub: t('business_class'),
			desc: t('enjoy_the_ultimate_convenience_in_a_ride_with_just'),
			cta: t('book_executive'),
			image: '/images/rides/fleet-executive.jpg',
			vehicle: 'premium' as const,
			icon: Crown
		},
		{
			id: 'max',
			name: t('max'),
			pillSub: t('up_to_6_seats'),
			desc: t('are_you_traveling_in_a_big_group_take_our_spacious'),
			cta: t('book_max'),
			image: '/images/rides/fleet-max.jpg',
			vehicle: 'shuttle' as const,
			icon: Users
		},
		{
			id: 'premier-max',
			name: t('premier_max'),
			pillSub: t('luxury_6_seats'),
			desc: t('comfortable_6seat_minivan_for_large_families_group'),
			cta: t('book_premier_max'),
			image: '/images/rides/fleet-premier-max.jpg',
			vehicle: 'shuttle' as const,
			icon: Bus
		},
		{
			id: 'kids',
			name: isBn ? 'কিডস, ফ্যামিলি ও স্কুল ম্যানেজমেন্ট' : 'Kids, Family & School Management',
			pillSub: isBn ? 'স্কুল হাব ও সেফরাইড™' : 'School Hub & SafeRide™',
			desc: isBn
				? 'সম্পূর্ণ স্কুল ট্রান্সপোর্ট ও ম্যানেজমেন্ট সিস্টেম — ভেরিফায়েড স্কুল ও মাদ্রাসা, ৪-ডিজিট গেট হ্যান্ডওভার পিন, ডেইলি অ্যাটেনডেন্স, ১-ট্যাপ ছুটি (Absent), মাসিক স্কুল পাস এবং ২৪/৭ লাইভ ট্র্যাকিং।'
				: 'Complete School Management & Safe Family Rides — verified schools & campuses, 4-digit Gate Handover PIN, daily attendance & 1-tap Absent toggle, monthly transport passes, and 24/7 live tracking.',
			cta: isBn ? 'স্কুল ম্যানেজমেন্ট হাব খুলুন →' : 'Open School Management Hub →',
			badges: isBn
				? ['ভেরিফায়েড স্কুল', 'গেট হ্যান্ডওভার পিন', '১-ট্যাপ ছুটি', 'মাসিক পাস']
				: ['Verified Schools', 'Gate Handover PIN', '1-Tap Absent', 'Monthly Pass'],
			image: '/images/rides/fleet-kids.jpg',
			vehicle: 'car' as const,
			icon: Baby
		},
		{
			id: 'bike',
			name: t('bike_express'),
			pillSub: t('fast_affordable'),
			desc: t('zip_through_city_traffic_in_half_the_time_with_ver'),
			cta: t('book_bike_express'),
			image: '/images/rides/fleet-bike.jpg',
			vehicle: 'bike' as const,
			icon: Bike
		}
	]);

	const FAQS = $derived([
		{
			q: t('how_do_i_book_a_ride_on_kazi'),
			a: t('enter_your_destination_in_the_where_to_search_bar')
		},
		{
			q: t('does_kazi_offer_airport_and_intercity_travel'),
			a: t('yes_you_can_book_comfort_executive_or_premier_max')
		},
		{
			q: t('whats_the_difference_between_bike_express_and_comf'),
			a: t('bike_express_is_designed_for_ultrafast_budgetfrien')
		},
		{
			q: t('how_is_my_kazi_ride_fare_calculated'),
			a: t('your_fare_is_calculated_transparently_before_booki')
		},
		{
			q: t('how_does_kazi_ensure_passenger_safety'),
			a: t('every_booking_generates_a_unique_4digit_safety_sta')
		}
	]);

	// ── Real Phase 1 Booking State ─────────────────────────────────────
	let pickupAddress = $state('');
	let dropoffAddress = $state('');
	let pickup = $state<[number, number] | null>(null);
	let dropoff = $state<[number, number] | null>(null);
	let pinMode = $state<'pickup' | 'dropoff'>('pickup');
	let vehicleType = $state<string>('bike');
	let paymentMethod = $state<'cash' | 'wallet' | 'bkash' | 'card'>('cash');
	let guestName = $state('');
	let guestPhone = $state('');

	let estimate = $state<FareEstimate | null>(null);
	let activeRide = $state<RideTrip | null>(null);
	let completedToRate = $state<RideTrip | null>(null);
	let rideHistory = $state<RideTrip[]>([]);

	let estimating = $state(false);
	let booking = $state(false);
	let cancelling = $state(false);
	let cancelReason = $state('পরিকল্পনা পরিবর্তন হয়েছে');
	let showCancelBox = $state(false);
	let selectedRating = $state(5);
	let submittingRating = $state(false);
	let showHistory = $state(false);
	let showLiveRouteMap = $state(false);

	let pollTimer: ReturnType<typeof setInterval> | null = null;

	// Autocomplete & Geocoding State

	let heroSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingHero = $state(false);
	let heroDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	let dropoffSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingDropoff = $state(false);
	let dropoffDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	let pickupSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingPickup = $state(false);
	let pickupDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	async function queryNominatim(q: string): Promise<LocationSuggestion[]> {
		const trimmed = q.trim();
		if (!trimmed || trimmed.length < 2) return [];

		// Match local high-speed presets first (location-aware + global BD/UK/US)
		const presetPool = [...locationPresets, ...ALL_RIDE_PRESETS.filter((p) => !locationPresets.includes(p))];
		const presetMatches: LocationSuggestion[] = presetPool.filter(
			(p) =>
				p.label.toLowerCase().includes(trimmed.toLowerCase()) ||
				p.labelBn.toLowerCase().includes(trimmed.toLowerCase()) ||
				p.city.toLowerCase().includes(trimmed.toLowerCase())
		).map((p) => ({
			display_name: presetDisplayAddress(p, isBn),
			lat: p.lat,
			lng: p.lng
		}));

		if (presetMatches.length >= 4) {
			return presetMatches;
		}

		// Real places: the backend geocoder plus the shared place search (handles short and
		// partial names like "dom" or "mirpur 10"), merged without duplicates.
		const [backend, shared] = await Promise.allSettled([
			trimmed.length >= 3
				? api.get<LocationSuggestion[]>(`/logistics/geocode?q=${encodeURIComponent(trimmed)}`)
				: Promise.resolve(null),
			userLocation.searchPlaces(trimmed, { bangla: isBn })
		]);
		const merged: LocationSuggestion[] = [...presetMatches];
		const pushUnique = (r: LocationSuggestion) => {
			if (!isInsideBangladesh(r.lat, r.lng)) return;
			if (merged.some((m) => Math.abs(m.lat - r.lat) < 0.003 && Math.abs(m.lng - r.lng) < 0.003)) return;
			merged.push(r);
		};
		if (shared.status === 'fulfilled') {
			for (const p of shared.value) pushUnique({ display_name: p.subtitle ? `${p.title}, ${p.subtitle}` : p.title, lat: p.lat, lng: p.lng });
		}
		if (backend.status === 'fulfilled' && backend.value?.success && Array.isArray(backend.value.data)) {
			for (const r of backend.value.data) pushUnique(r);
		}
		return merged.slice(0, 10);
	}

	function handleHeroSearchInput(query: string) {
		if (heroDebounceTimer) clearTimeout(heroDebounceTimer);
		if (!query.trim()) {
			heroSuggestions = [];
			isSearchingHero = false;
			return;
		}
		isSearchingHero = true;
		heroDebounceTimer = setTimeout(async () => {
			heroSuggestions = await queryNominatim(query);
			isSearchingHero = false;
		}, 280);
	}

	function selectHeroSuggestion(item: LocationSuggestion) {
		if (!isInsideBangladesh(item.lat, item.lng)) {
			toast.warning(isBn ? 'অনুগ্রহ করে সঠিক লোকেশন নির্বাচন করুন' : 'Please select a valid location');
			return;
		}
		dropoff = [item.lat, item.lng];
		dropoffAddress = item.display_name;
		heroSearchQuery = item.display_name;
		showHeroSuggestions = false;
		heroSuggestions = [];
		if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
			getEstimate();
		} else {
			toast.info(t('destination_set_now_set_your_pickup_point'));
		}
		scrollToElement('ride-booking-studio');
	}

	function handleDropoffInput(query: string) {
		if (dropoffDebounceTimer) clearTimeout(dropoffDebounceTimer);
		if (!query.trim()) {
			dropoffSuggestions = [];
			isSearchingDropoff = false;
			return;
		}
		isSearchingDropoff = true;
		dropoffDebounceTimer = setTimeout(async () => {
			dropoffSuggestions = await queryNominatim(query);
			isSearchingDropoff = false;
		}, 280);
	}

	function selectDropoffSuggestion(item: LocationSuggestion) {
		if (!isInsideBangladesh(item.lat, item.lng)) {
			toast.warning(isBn ? 'অনুগ্রহ করে সঠিক লোকেশন নির্বাচন করুন' : 'Please select a valid location');
			return;
		}
		dropoff = [item.lat, item.lng];
		dropoffAddress = item.display_name;
		dropoffSuggestions = [];
		if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
			getEstimate();
		} else {
			toast.info(t('destination_set_now_set_your_pickup_point'));
		}
	}

	function handlePickupInput(query: string) {
		if (pickupDebounceTimer) clearTimeout(pickupDebounceTimer);
		if (!query.trim()) {
			pickupSuggestions = [];
			isSearchingPickup = false;
			return;
		}
		isSearchingPickup = true;
		pickupDebounceTimer = setTimeout(async () => {
			pickupSuggestions = await queryNominatim(query);
			isSearchingPickup = false;
		}, 280);
	}

	function selectPickupSuggestion(item: LocationSuggestion) {
		if (!isInsideBangladesh(item.lat, item.lng)) {
			toast.warning(isBn ? 'অনুগ্রহ করে সঠিক লোকেশন নির্বাচন করুন' : 'Please select a valid location');
			return;
		}
		pickup = [item.lat, item.lng];
		pickupAddress = item.display_name;
		pickupSuggestions = [];
		if (dropoff && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
		} else {
			toast.info(t('pickup_set_now_select_your_destination'));
		}
	}


	function statusLabelBn(status?: string): string {
		switch (status) {
			case 'requested': return t('searching');
			case 'accepted': return t('driver_accepted');
			case 'driver_arriving': return t('arriving');
			case 'in_progress': return t('in_progress');
			case 'completed': return t('ref_tab_completed');
			case 'cancelled': return t('cancelled');
			default: return status || '';
		}
	}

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

	const locationPresets = $derived(
		getLocationPresets(
			country.code,
			pickup?.[0] ?? (userLocation.locationDetected ? userLocation.lat : null),
			pickup?.[1] ?? (userLocation.locationDetected ? userLocation.lng : null),
			10
		)
	);

	let mapCenter = $derived<[number, number]>(
		activeRide?.pickup_location?.lat
			? [activeRide.pickup_location.lat, activeRide.pickup_location.lng]
			: pickup
				? pickup
				: country.isUk
					? [51.5074, -0.1278]
					: country.isUs
						? [40.7128, -74.006]
						: userLocation.locationDetected
							? [userLocation.lat, userLocation.lng]
							: [23.7808, 90.4168]
	);

	let markers = $derived.by<MapMarker[]>(() => {
		const list: MapMarker[] = [];
		const pLat = activeRide?.pickup_location?.lat ?? pickup?.[0];
		const pLng = activeRide?.pickup_location?.lng ?? pickup?.[1];
		if (pLat != null && pLng != null) {
			list.push({ id: 'p', lat: pLat, lng: pLng, kind: 'customer', label: 'পিকআপ' });
		}
		const dLat = activeRide?.dropoff_location?.lat ?? dropoff?.[0];
		const dLng = activeRide?.dropoff_location?.lng ?? dropoff?.[1];
		if (dLat != null && dLng != null) {
			list.push({ id: 'd', lat: dLat, lng: dLng, kind: 'customer', label: 'গন্তব্য' });
		}

		if (
			activeRide?.driver?.current_location &&
			(activeRide.driver.current_location.lat !== 0 || activeRide.driver.current_location.lng !== 0)
		) {
			list.push({
				id: 'driver',
				lat: activeRide.driver.current_location.lat,
				lng: activeRide.driver.current_location.lng,
				kind: 'rider',
				label: activeRide.driver.user?.full_name || 'আপনার ড্রাইভার'
			});
		}
		return list;
	});

	let polyline = $derived.by<[number, number][]>(() => {
		const pLat = activeRide?.pickup_location?.lat ?? pickup?.[0];
		const pLng = activeRide?.pickup_location?.lng ?? pickup?.[1];
		const dLat = activeRide?.dropoff_location?.lat ?? dropoff?.[0];
		const dLng = activeRide?.dropoff_location?.lng ?? dropoff?.[1];
		if (pLat != null && pLng != null && dLat != null && dLng != null) {
			return [
				[pLat, pLng],
				[dLat, dLng]
			];
		}
		return [];
	});

	let driverDistanceKm = $derived.by<number | null>(() => {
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

	function scrollToElement(id: string) {
		const el = document.getElementById(id);
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}

	function selectAndBook(
		vType: string,
		label: string,
		presetDrop?: RidePreset | null
	) {
		if (label.toLowerCase().includes('kids') || label.toLowerCase().includes('child') || label.toLowerCase().includes('school') || label.includes('স্কুল') || label.includes('কিডস')) {
			activeCategory = 'school';
			kidsSubTab = 'school_mgmt';
			scrollToElement('ride-booking-studio');
			toast.info(isBn ? 'স্কুল ম্যানেজমেন্ট ও কিডস সেফরাইড™ হাব ওপেন হয়েছে' : 'School Management & Kids SafeRide™ Hub opened');
			return;
		}

		vehicleType = vType;
		if (activeCategory === 'school') {
			activeCategory = 'rides';
		}
		if (presetDrop && !activeRide) {
			dropoff = [presetDrop.lat, presetDrop.lng];
			dropoffAddress = presetDisplayAddress(presetDrop, isBn);
		}
		if (pickup && dropoff && isInsideBangladesh(pickup[0], pickup[1]) && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
			toast.info(isBn ? `${label} নির্বাচিত হয়েছে — ভাড়া দেখে কনফার্ম করুন` : `${label} selected — check fare`);
		} else if (!pickup) {
			toast.info(isBn ? `${label} নির্বাচিত হয়েছে — কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন` : `${label} selected — enter pickup location`);
		} else {
			toast.info(isBn ? `${label} নির্বাচিত হয়েছে — গন্তব্য নির্বাচন করুন` : `${label} selected — enter destination`);
		}
		scrollToElement('ride-booking-studio');
	}

	function handleHeroSearchSubmit(e?: Event) {
		e?.preventDefault();
		const q = heroSearchQuery.trim();
		if (!q || activeRide) return;

		// 1. Check presets
		const matched = ALL_RIDE_PRESETS.find(
			(p) => p.label.toLowerCase().includes(q.toLowerCase()) || p.labelBn.toLowerCase().includes(q.toLowerCase())
		);
		if (matched) {
			dropoff = [matched.lat, matched.lng];
			dropoffAddress = presetDisplayAddress(matched, isBn);
			showHeroSuggestions = false;
			if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
				getEstimate();
			} else {
				toast.info(t('destination_set_now_set_pickup_location'));
			}
			scrollToElement('ride-booking-studio');
			return;
		}

		// 2. If suggestions were loaded, pick top suggestion
		if (heroSuggestions.length > 0) {
			selectHeroSuggestion(heroSuggestions[0]);
			return;
		}

		// 3. Otherwise warn user to select an exact location from dropdown
		toast.warning(t('please_select_an_exact_location_from_the_list'));
		showHeroSuggestions = true;
	}

	function pickHeroPreset(preset: RidePreset) {
		heroSearchQuery = isBn ? preset.labelBn : preset.label;
		if (!activeRide) {
			dropoff = [preset.lat, preset.lng];
			dropoffAddress = presetDisplayAddress(preset, isBn);
			if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
				getEstimate();
			} else {
				toast.info(t('destination_set_now_set_pickup_location'));
			}
		}
		showHeroSuggestions = false;
		scrollToElement('ride-booking-studio');
	}

	function handleMapClick(lat: number, lng: number) {
		if (activeRide) return;
		if (!isInsideBangladesh(lat, lng)) {
			toast.warning(isBn ? 'অনুগ্রহ করে সঠিক ম্যাপ পয়েন্ট নির্বাচন করুন' : 'Please select a valid map location');
			return;
		}
		if (pinMode === 'pickup') {
			pickup = [lat, lng];
			pickupAddress = isBn ? `ম্যাপ পিকআপ পিন (${lat.toFixed(4)}, ${lng.toFixed(4)})` : `Map Pickup Pin (${lat.toFixed(4)}, ${lng.toFixed(4)})`;
		} else {
			dropoff = [lat, lng];
			dropoffAddress = isBn ? `ম্যাপ গন্তব্য পিন (${lat.toFixed(4)}, ${lng.toFixed(4)})` : `Map Destination Pin (${lat.toFixed(4)}, ${lng.toFixed(4)})`;
		}
		if (pickup && dropoff && isInsideBangladesh(pickup[0], pickup[1]) && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
		}
	}

	function applyPreset(preset: RidePreset) {
		if (activeRide) return;
		if (pinMode === 'pickup') {
			pickup = [preset.lat, preset.lng];
			pickupAddress = presetDisplayAddress(preset, isBn);
		} else {
			dropoff = [preset.lat, preset.lng];
			dropoffAddress = presetDisplayAddress(preset, isBn);
		}
		if (pickup && dropoff && isInsideBangladesh(pickup[0], pickup[1]) && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
		}
	}

	function useMyLocation() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(t('browser_does_not_support_gps'));
			return;
		}
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				const { latitude, longitude } = pos.coords;
				if (!isInsideBangladesh(latitude, longitude)) {
					toast.warning(
						isBn ? 'সঠিক GPS লোকেশন পাওয়া যায়নি' : 'Could not determine valid GPS coordinates'
					);
					return;
				}
				pickup = [latitude, longitude];
				pickupAddress = t('my_current_gps_location');
				toast.success(t('current_gps_location_set_as_pickup'));
				if (dropoff && isInsideBangladesh(dropoff[0], dropoff[1])) {
					getEstimate();
				} else {
					toast.info(t('now_select_your_dropoff_destination'));
				}
			},
			() => toast.error(t('location_permission_denied')),
			{ timeout: 8000, enableHighAccuracy: true }
		);
	}

	async function getEstimate(silent?: boolean | unknown) {
		const isSilent = typeof silent === 'boolean' ? silent : false;
		if (!pickup || !dropoff) {
			estimate = null;
			estimating = false;
			return;
		}
		if (!isInsideBangladesh(pickup[0], pickup[1]) || !isInsideBangladesh(dropoff[0], dropoff[1])) {
			estimate = null;
			estimating = false;
			if (!isSilent) {
				toast.error(isBn ? 'সঠিক পিকআপ ও গন্তব্য নির্বাচন করুন' : 'Please select valid pickup and drop-off locations');
			}
			return;
		}
		estimating = true;
		try {
			const res = await api.post<FareEstimate>('/logistics/rides/estimate', {
				vehicle_type: toBackendVehicleType(vehicleType),
				pickup_lat: pickup[0],
				pickup_lng: pickup[1],
				dropoff_lat: dropoff[0],
				dropoff_lng: dropoff[1],
				pickup_address: pickupAddress,
				dropoff_address: dropoffAddress
			});
			if (res.success && res.data) {
				estimate = res.data;
			}
		} catch (err: any) {
			estimate = null;
			if (!isSilent) toast.error(err.message || 'ভাড়া নির্ধারণ করা যায়নি');
		} finally {
			estimating = false;
		}
	}

	async function syncActiveRide(silent = false) {
		if (!auth.isLoggedIn) return;
		try {
			const prevRide = activeRide;
			const res = await api.get<RideTrip | null>('/logistics/rides/active');
			if (res.success) {
				if (res.data) {
					if (prevRide && prevRide.status !== res.data.status) {
						const label = statusBadgeText(res.data.status);
						toast.info(label);
						// Device push notification
						const notifTitles: Record<string, string> = {
							accepted:        'ড্রাইভার নিশ্চিত হয়েছে!',
							driver_arriving: 'ড্রাইভার আসছে!',
							in_progress:     'যাত্রা শুরু হয়েছে!',
							completed:       'যাত্রা সম্পন্ন!',
							cancelled:       'রাইড বাতিল হয়েছে',
						};
						const title = notifTitles[res.data.status] ?? label;
						showDesktopNotification(title, {
							body: `রাইড আপডেট: ${label}`,
							tag: `ride-status-${res.data.id}`,
						});
					}
					activeRide = res.data;
				} else {
					if (prevRide) {
						activeRide = null;
						await loadHistory();
						const finished = rideHistory.find((t) => t.id === prevRide.id);
						if (finished && finished.status === 'completed' && !finished.rating_by_rider) {
							completedToRate = finished;
							toast.success(t('p4_toast_787b1713'));
						} else if (finished && finished.status === 'cancelled') {
							if (finished.cancel_reason === 'no_driver_found') {
								toast.warning(t('p4_toast_4d36b5a5'));
							} else {
								toast.warning(t('p4_toast_54d61245'));
							}
						}
					} else {
						activeRide = null;
					}
				}
			}
		} catch {
			if (!silent) toast.error(t('p4_toast_157cf57d'));
		}
	}

	async function loadHistory() {
		if (!auth.isLoggedIn) return;
		try {
			const res = await api.get<RideTrip[]>('/logistics/rides/history?limit=12');
			if (res.success && Array.isArray(res.data)) {
				rideHistory = res.data;
			}
		} catch {
			// ignore
		}
	}

	async function requestRide() {
		if (!pickup || !dropoff || !pickupAddress.trim() || !dropoffAddress.trim()) {
			toast.error(t('please_select_both_pickup_and_destination'));
			return;
		}
		if (!isInsideBangladesh(pickup[0], pickup[1]) || !isInsideBangladesh(dropoff[0], dropoff[1])) {
			toast.error(isBn ? 'সঠিক পিকআপ ও গন্তব্য নির্বাচন করুন' : 'Please select valid pickup and drop-off locations');
			return;
		}
		if (!estimate) {
			toast.error(t('fare_not_calculated_please_retry'));
			return;
		}

		const cleanPhone = guestPhone.trim().replace(/[\s-]/g, '');
		let normalizedGuestPhone = cleanPhone;
		if (!auth.isLoggedIn) {
			if (!cleanPhone) {
				toast.error(t('please_enter_your_phone_number_to_book'));
				return;
			}
			const parsed = normalizePhoneForCountry(guestPhone, country.code);
			if (!parsed) {
				toast.error(
					country.isBd
						? t('please_enter_a_valid_11digit_bangladeshi_mobile_nu')
						: isBn
							? 'সঠিক মোবাইল নম্বর দিন (যেমন +44... বা +1...)'
							: 'Please enter a valid mobile number for your selected country'
				);
				return;
			}
			normalizedGuestPhone = parsed;
			if (paymentMethod === 'wallet') {
				toast.error(t('wallet_requires_login_please_select_cash_or_bkash'));
				paymentMethod = 'cash';
				return;
			}
		}

		booking = true;
		try {
			const payload: Record<string, unknown> = {
				vehicle_type: toBackendVehicleType(vehicleType),
				pickup_lat: pickup[0],
				pickup_lng: pickup[1],
				dropoff_lat: dropoff[0],
				dropoff_lng: dropoff[1],
				pickup_address: pickupAddress.trim(),
				dropoff_address: dropoffAddress.trim(),
				payment_method: paymentMethod,
				expected_fare: estimate?.total_fare
			};
			if (!auth.isLoggedIn) {
				payload.customer_name = guestName.trim() || (t('guest_rider'));
				payload.customer_phone = normalizedGuestPhone;
			}

			const res = await api.post<{
				access_token?: string;
				refresh_token?: string;
				user?: any;
				ride?: RideTrip;
			} & RideTrip>('/logistics/rides/request', payload);
			if (res.success && res.data) {
				if (res.data.access_token && res.data.user) {
					auth.setSession({
						access_token: res.data.access_token,
						refresh_token: res.data.refresh_token,
						user: res.data.user
					});
				}
				const createdRide = (res.data as any).ride || res.data;
				toast.success(t('ride_requested_a_nearby_driver_will_accept_soon'));
				goto(`/rides/track/${createdRide.id}`);
				return;
			} else {
				toast.error(res.error || (t('could_not_book_ride')));
			}
		} catch (err: any) {
			if (err.message && err.message.includes('ভাড়া পরিবর্তিত')) {
				toast.warning(err.message);
				getEstimate(true);
			} else {
				toast.error(err.message || (t('could_not_book_ride')));
			}
		} finally {
			booking = false;
		}
	}

	async function cancelActiveRide() {
		if (!activeRide) return;
		cancelling = true;
		try {
			const res = await api.post(`/logistics/rides/${activeRide.id}/cancel`, {
				reason: cancelReason.trim() || 'প্যাসেঞ্জার বাতিল করেছেন'
			});
			if (res.success) {
				toast.success(t('p4_toast_35304e7a'));
				activeRide = null;
				showCancelBox = false;
				cancelReason = 'পরিকল্পনা পরিবর্তন হয়েছে';
				await loadHistory();
			} else {
				toast.error(res.error || 'বাতিল করা যায়নি');
			}
		} catch (err: any) {
			toast.error(err.message || 'বাতিল করা যায়নি');
		} finally {
			cancelling = false;
		}
	}

	async function submitRating(rideId: string) {
		submittingRating = true;
		try {
			const res = await api.post(`/logistics/rides/${rideId}/rate`, { rating: selectedRating });
			if (res.success) {
				toast.success(`ধন্যবাদ! আপনি ${selectedRating} রেটিং দিয়েছেন।`);
				completedToRate = null;
				await loadHistory();
			} else {
				toast.error(res.error || 'রেটিং দেওয়া যায়নি');
			}
		} catch (err: any) {
			toast.error(err.message || 'রেটিং দেওয়া যায়নি');
		} finally {
			submittingRating = false;
		}
	}

	function copyPIN(pin: string) {
		navigator.clipboard?.writeText(pin);
		toast.success(`স্টার্ট পিন কপি হয়েছে: ${pin}`);
	}

	onMount(async () => {
		if (typeof window !== 'undefined') {
			const params = new URLSearchParams(window.location.search);
			const cat = params.get('category');
			if (cat === 'school' || cat === 'kids') {
				activeCategory = 'school';
				setTimeout(() => scrollToElement('ride-booking-studio'), 150);
			}
			const veh = (params.get('vehicle') || '').toLowerCase();
			if (veh && ['bike', 'cng', 'car', 'micro', 'premium', 'shuttle', 'xl'].includes(veh)) {
				vehicleType = veh;
				setTimeout(() => scrollToElement('ride-booking-studio'), 150);
			}
		}

		if (auth.isLoggedIn) {
			await Promise.all([syncActiveRide(true), loadHistory()]);
			// Tracking now lives on its own page — don't render it inline here.
			if (activeRide) {
				goto(`/rides/track/${activeRide.id}`);
				return;
			}
		}

		// Gently detect GPS only if inside Bangladesh; never set invalid coordinates and never fire estimate without dropoff
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.getCurrentPosition(
				(pos) => {
					const { latitude, longitude } = pos.coords;
					if (isInsideBangladesh(latitude, longitude)) {
						pickup = [latitude, longitude];
						pickupAddress = t('current_location_gps');
						if (dropoff && isInsideBangladesh(dropoff[0], dropoff[1])) {
							getEstimate(true);
						}
					}
				},
				() => {
					// Ignore permission deny/timeout silently
				},
				{ timeout: 5000, enableHighAccuracy: false }
			);
		}
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>{t('book_rides_taxis_kazi_superapp')}</title>
</svelte:head>

<div class="w-full overflow-x-clip">
	<RideHero {activeRide} {booking} {handleHeroSearchInput} {handleHeroSearchSubmit} bind:heroSearchQuery {heroSuggestions} {isBn} {isSearchingHero} {pickHeroPreset} presets={locationPresets.slice(0, 8)} {scrollToElement} {selectHeroSuggestion} bind:showHeroSuggestions />
	<RideCategorySection {CATEGORY_TABS} {RIDE_NEEDS} {SCHOOL_HIGHLIGHTS} bind:activeCategory {currentTab} {isBn} {selectAndBook} />
	<!-- ================================================================= -->
	<!-- 3. LIVE INTERACTIVE RIDE BOOKING STUDIO & ACTIVE RIDE TRACKER     -->
	<!-- ================================================================= -->
	<section id="ride-booking-studio" class="max-w-6xl mx-auto px-4 sm:px-6 py-10 space-y-5 scroll-mt-20">
		<!-- Section Header -->
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div>
				<div class="inline-flex items-center gap-1.5 text-xs font-extrabold uppercase tracking-wider text-emerald-600 dark:text-[#00EB79] mb-1">
					<ShieldCheck class="w-4 h-4" />
					<span>{t('live_gps_4digit_safety_pin')}</span>
				</div>
				<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
					{activeRide
						? t('your_live_ride_tracker')
						: t('book_your_ride_check_upfront_fare')}
				</h2>
			</div>
			<div class="flex items-center gap-2">
				{#if activeRide}
					<Button
						variant="outline"
						size="sm"
						onclick={() => (showLiveRouteMap = !showLiveRouteMap)}
						class="rounded-xl text-xs font-bold cursor-pointer gap-1.5 {showLiveRouteMap ? 'border-[#00EB79] text-emerald-600 dark:text-[#00EB79] bg-emerald-500/10' : ''}"
					>
						<MapPin class="w-3.5 h-3.5" />
						<span>{showLiveRouteMap ? (isBn ? 'ম্যাপ লুকান' : 'Hide Live Map') : (isBn ? 'লাইভ রুট ম্যাপ দেখুন' : 'View Live Route Map')}</span>
					</Button>
				{/if}
				{#if auth.isLoggedIn}
					<Button
						variant="outline"
						size="sm"
						onclick={() => (showHistory = !showHistory)}
						class="rounded-xl text-xs font-bold cursor-pointer gap-1.5"
					>
						<History class="w-3.5 h-3.5" />
						<span>{isBn ? `ট্রিপ হিস্ট্রি (${rideHistory.length})` : `Trip History (${rideHistory.length})`}</span>
					</Button>
				{/if}
			</div>
		</div>

		<RideRatingCard bind:completedToRate bind:selectedRating {submitRating} {submittingRating} />

		<!-- Map + Booking Form / Live Tracker Grid -->
		{#if activeRide}
			{#if showLiveRouteMap}
				<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
					<RideMapCard {activeRide} {applyPreset} {dropoff} {handleMapClick} {isBn} {mapCenter} {markers} {pickup} bind:pinMode {polyline} presets={locationPresets} {syncActiveRide} {useMyLocation} />

					<!-- Right: Active Ride Tracker -->
					<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-white/10 shadow-xs">
						<CardContent class="p-6 space-y-5">
							<ActiveRidePanel {activeRide} {cancelActiveRide} bind:cancelReason {cancelling} {copyPIN} {driverDistanceKm} {isBn} {paymentMethodLabel} bind:showCancelBox />
						</CardContent>
					</Card>
				</div>
			{:else}
				<div class="max-w-xl mx-auto w-full">
					<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-sm">
						<CardContent class="p-6 space-y-5">
							<ActiveRidePanel {activeRide} {cancelActiveRide} bind:cancelReason {cancelling} {copyPIN} {driverDistanceKm} {isBn} {paymentMethodLabel} bind:showCancelBox />
						</CardContent>
					</Card>
				</div>
			{/if}
		{:else}
			<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
				<RideMapCard {activeRide} {applyPreset} {dropoff} {handleMapClick} {isBn} {mapCenter} {markers} {pickup} bind:pinMode {polyline} presets={locationPresets} {syncActiveRide} {useMyLocation} />

				<!-- Right: Booking Form -->
				<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-white/10 shadow-xs">
					<CardContent class="p-6 space-y-5">
						{#if activeCategory === 'school'}
							<KidsSafeRideSection
								bind:subTab={kidsSubTab}
								bind:pickupAddress
								bind:dropoffAddress
								bind:pinMode
								{pickup}
								{dropoff}
								pickupLat={pickup ? pickup[0] : 0}
								pickupLng={pickup ? pickup[1] : 0}
								dropoffLat={dropoff ? dropoff[0] : 0}
								dropoffLng={dropoff ? dropoff[1] : 0}
								{pickupSuggestions}
								{dropoffSuggestions}
								{handlePickupInput}
								{handleDropoffInput}
								{selectPickupSuggestion}
								{selectDropoffSuggestion}
								onBookSuccess={(t) => {
									activeRide = t;
									syncActiveRide(true);
								}}
							/>
						{:else}
							<RideBookingForm
								{booking}
								{dropoff}
								bind:dropoffAddress
								{dropoffSuggestions}
								{estimate}
								{estimating}
								{getEstimate}
								bind:guestName
								bind:guestPhone
								{handleDropoffInput}
								{handlePickupInput}
								{isBn}
								isLoggedIn={auth.isLoggedIn}
								onOpenSchoolPortal={() => (activeCategory = 'school')}
								bind:paymentMethod
								{pickup}
								bind:pickupAddress
								{pickupSuggestions}
								bind:pinMode
								{requestRide}
								{selectDropoffSuggestion}
								{selectPickupSuggestion}
								bind:vehicleType
							/>
						{/if}
					</CardContent>
				</Card>
			</div>
		{/if}

		<RideHistoryCard bind:completedToRate {isBn} {paymentMethodLabel} {rideHistory} bind:showHistory {statusLabelBn} />
	</section>

	<FleetSection {FLEET_ITEMS} bind:activeFleetPill {isBn} {scrollToElement} {selectAndBook} />

	<FaqSection {FAQS} {isBn} bind:openFaqIndex />
</div>

