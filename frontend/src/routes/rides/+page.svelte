<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import { goto } from "$app/navigation";
	import { api } from "$lib/api";
	import { auth } from "$lib/stores/auth.svelte";
	import { i18n } from "$lib/i18n/index.svelte.js";
	import type { MapMarker } from "$lib/components/map/leaflet-map.svelte";
	import { Card, CardContent } from "$lib/components/ui/card/index.js";
	import { Button } from "$lib/components/ui/button/index.js";
	import { toast } from "svelte-sonner";
	import { Car, Bike, ShieldCheck, History, Wallet, Crown, Bus, Baby, Users } from "lucide-svelte";
	import type { RideTrip, FareEstimate, CategoryTabKey, LocationSuggestion } from "./_lib/types";
	import { DHAKA_PRESETS, isInsideBangladesh, statusBadgeText } from "./_lib/ride-data";
	import RideHero from "./_components/RideHero.svelte";
	import RideCategorySection from "./_components/RideCategorySection.svelte";
	import RideRatingCard from "./_components/RideRatingCard.svelte";
	import RideMapCard from "./_components/RideMapCard.svelte";
	import ActiveRidePanel from "./_components/ActiveRidePanel.svelte";
	import RideBookingForm from "./_components/RideBookingForm.svelte";
	import RideHistoryCard from "./_components/RideHistoryCard.svelte";
	import FleetSection from "./_components/FleetSection.svelte";
	import FaqSection from "./_components/FaqSection.svelte";
	import { showDesktopNotification } from "$lib/utils/desktop-notification";

	let isBn = $derived(i18n.locale === 'bn');


	let activeCategory = $state<CategoryTabKey>('rides');
	let heroSearchQuery = $state('');
	let showHeroSuggestions = $state(false);
	let openFaqIndex = $state<number | null>(0);
	let activeFleetPill = $state('comfort');

	const CATEGORY_TABS = $derived([
		{
			key: 'rides' as CategoryTabKey,
			title: isBn ? 'রাইডস' : 'Rides',
			subtitle: isBn ? 'প্রতিদিনের এসি কার, অন-ডিমান্ড' : 'Everyday cars, on demand',
			bannerTitle: isBn ? 'রাইডস' : 'Rides',
			bannerDesc: isBn
				? 'কাজী-তে রাইড অর্ডার করুন এবং নিরাপদে ও দ্রুত গন্তব্যে পৌঁছান।'
				: 'Order a ride with KAZI, and go further, faster.',
			bannerImage: '/images/rides/banner-rides.jpg',
			vehicle: 'car' as const,
			showTitleInBanner: true
		},
		{
			key: 'bike' as CategoryTabKey,
			title: isBn ? 'বাইক এক্সপ্রেস' : 'Bike Express',
			subtitle: isBn ? 'ঢাকার সবচেয়ে সাশ্রয়ী দ্রুত রাইড' : "Dhaka's most affordable rides",
			bannerTitle: isBn ? 'বাইক এক্সপ্রেস' : 'Bike Express',
			bannerDesc: isBn
				? 'যানজট এড়িয়ে মুহূর্তেই পৌঁছান অফিস বা ক্লাসে — একদম সাশ্রয়ী ভাড়ায়।'
				: 'Beat city traffic in minutes with verified KAZI bike captains at upfront fares.',
			bannerImage: '/images/rides/fleet-bike.jpg',
			vehicle: 'bike' as const,
			showTitleInBanner: true
		},
		{
			key: 'airport' as CategoryTabKey,
			title: isBn ? 'সিটি ও এয়ারপোর্ট' : 'City & Airport',
			subtitle: isBn ? 'এখন কাজী-তেই প্রিমিয়াম ট্রান্সফার' : 'Now on KAZI',
			bannerTitle: isBn ? 'এয়ারপোর্ট ও ইন্টারসিটি' : 'City & Airport',
			bannerDesc: isBn
				? 'হযরত শাহজালাল আন্তর্জাতিক বিমানবন্দর ও ইন্টারসিটি যাত্রায় প্রশস্ত এসি সেডান।'
				: 'Spacious, reliable pickups and seamless drop-offs at every airport terminal and city route.',
			bannerImage: '/images/rides/need-airport.jpg',
			vehicle: 'premium' as const,
			showTitleInBanner: true
		},
		{
			key: 'school' as CategoryTabKey,
			title: isBn ? 'স্কুল রাইডস' : 'School Rides',
			subtitle: isBn ? 'শিশুদের জন্য নিরাপদ প্যাকেজ' : 'Safe packages for kids',
			bannerTitle: '',
			bannerDesc: isBn
				? 'মাত্র এক ট্যাপেই কাস্টমাইজড স্কুল রাইডস প্যাকেজ নিন — আপনার সন্তানের নিরাপদ ও নিশ্চিন্ত যাতায়াতের জন্য।'
				: "With just a tap, you can purchase a School Rides package that's exclusively customised to meet yours and your child's needs.",
			bannerImage: '/images/rides/banner-school.jpg',
			vehicle: 'car' as const,
			showTitleInBanner: false
		}
	]);

	let currentTab = $derived(CATEGORY_TABS.find((t) => t.key === activeCategory) || CATEGORY_TABS[0]);

	const SCHOOL_HIGHLIGHTS = $derived([
		{
			title: isBn ? 'নিয়মিত স্কুল যাতায়াত' : 'Daily School Commute',
			desc: isBn ? 'বাচ্চাদের প্রতিদিনের স্কুল পিক ও ড্রপের জন্য বিশ্বস্ত ভেরিফায়েড ক্যাপ্টেন।' : 'Trusted verified captains for daily school pickups and drop-offs.'
		},
		{
			title: isBn ? 'স্বচ্ছ আপফ্রন্ট ভাড়া' : 'Upfront Fares',
			desc: isBn
				? 'পিক-আওয়ারের যানজটেও অতিরিক্ত কোনো হিডেন চার্জ ছাড়াই স্বচ্ছ আপফ্রন্ট রেট।'
				: 'Transparent upfront rates with zero hidden charges during morning school rush.'
		},
		{
			title: isBn ? 'সন্তান থাকুক নিরাপদ হাতে' : 'Your kids are in safe hands',
			desc: isBn
				? 'রিয়েল-টাইম GPS ট্র্যাকিং, ৪-ডিজিট Safety PIN ও লাইভ আপডেটে প্রতিটি মুহূর্তের নজরদারি।'
				: "Real-time tracking, 4-digit Safety PIN, and notifications to keep you updated on your child's journey."
		}
	]);

	const RIDE_NEEDS = $derived([
		{
			id: 'effortless',
			title: isBn ? 'সহজ রাইড বুকিং' : 'Effortless ride booking',
			desc: isBn
				? 'ইকোনমি বাইক থেকে প্রিমিয়াম সেডান — অগ্রিম ভাড়া দেখে মুহূর্তেই রাইড বেছে নিন।'
				: 'From economy to premium options — pick the ride that fits the moment, with upfront fares.',
			image: '/images/rides/fleet-comfort.jpg',
			vehicle: 'car' as const,
			presetDropoff: null as (typeof DHAKA_PRESETS)[number] | null
		},
		{
			id: 'airport',
			title: isBn ? 'এয়ারপোর্ট রাইডস' : 'Airport rides',
			desc: isBn
				? 'প্রশস্ত ও আরামদায়ক গাড়িতে বিমানবন্দরের যেকোনো টার্মিনালে ঝামেলামুক্ত ড্রপ-অফ।'
				: 'Comfortable and spacious rides with seamless drop-offs at every airport terminal.',
			image: '/images/rides/need-airport.jpg',
			vehicle: 'premium' as const,
			presetDropoff: DHAKA_PRESETS[7]
		},
		{
			id: 'intercity',
			title: isBn ? 'ইন্টারসিটি রুটস' : 'Intercity routes',
			desc: isBn
				? 'ঢাকা থেকে গাজীপুর, নারায়ণগঞ্জ, সাভার বা আশেপাশের শহরে আরামদায়ক ভ্রমণ।'
				: 'Convenient city-to-city travel across Dhaka, Gazipur, Narayanganj, and beyond.',
			image: '/images/rides/need-intercity.jpg',
			vehicle: 'shuttle' as const,
			presetDropoff: DHAKA_PRESETS[4]
		},
		{
			id: 'flexible',
			title: isBn ? 'ফ্লেক্সিবল ট্রাভেল অপশন' : 'Flexible travel options',
			desc: isBn
				? 'অফিস যাতায়াত, গেস্ট বুকিং ও ৪-ডিজিট সেফটি পিন সহ সম্পূর্ণ নিরাপদ রাইড।'
				: 'On-demand pickups, guest bookings, and 4-digit Safety Start PIN protection.',
			image: '/images/rides/need-flexible.jpg',
			vehicle: 'bike' as const,
			presetDropoff: DHAKA_PRESETS[1]
		}
	]);

	const FLEET_ITEMS = $derived([
		{
			id: 'comfort',
			name: isBn ? 'কমফোর্ট' : 'Comfort',
			pillSub: isBn ? 'প্রতিদিনের প্রিমিয়াম' : 'Everyday premium',
			desc: isBn
				? 'প্রতিদিনের অফিস ও শহরের ভ্রমণের জন্য আমাদের প্রিমিয়াম এসি সেডান ব্যবহার করুন। আরামে ও নিশ্চিন্তে পৌঁছে যান আপনার গন্তব্যে।'
				: "Use our Premium AC rides for everyday trips and commutes. We'll get you where you need to go so you don't have to.",
			cta: isBn ? 'কমফোর্ট বুক করুন' : 'Book Comfort',
			image: '/images/rides/fleet-comfort.jpg',
			vehicle: 'car' as const,
			icon: Car
		},
		{
			id: 'executive',
			name: isBn ? 'এক্সিকিউটিভ' : 'Executive',
			pillSub: isBn ? 'বিজনেস ক্লাস' : 'Business class',
			desc: isBn
				? 'মাত্র কয়েক ক্লিকেই উপভোগ করুন সর্বোচ্চ আরাম ও আভিজাত্য। কর্পোরেট মিটিং বা বিশেষ উপলক্ষে স্টাইলে ভ্রমণ করুন।'
				: 'Enjoy the ultimate convenience in a ride, with just a few clicks. Travel in comfort and in style.',
			cta: isBn ? 'এক্সিকিউটিভ বুক করুন' : 'Book Executive',
			image: '/images/rides/fleet-executive.jpg',
			vehicle: 'premium' as const,
			icon: Crown
		},
		{
			id: 'max',
			name: isBn ? 'ম্যাক্স' : 'Max',
			pillSub: isBn ? '৬ সিট পর্যন্ত' : 'Up to 6 seats',
			desc: isBn
				? 'বন্ধু বা বড় পরিবারের সাথে ভ্রমণ করছেন? আমাদের প্রশস্ত ম্যাক্স রাইডে একসাথে ৬ জন পর্যন্ত আরামে যেতে পারবেন।'
				: 'Are you traveling in a big group? Take our spacious Max rides; we can take up to six people to their next destination.',
			cta: isBn ? 'ম্যাক্স বুক করুন' : 'Book Max',
			image: '/images/rides/fleet-max.jpg',
			vehicle: 'shuttle' as const,
			icon: Users
		},
		{
			id: 'premier-max',
			name: isBn ? 'প্রিমিয়ার ম্যাক্স / শাটল' : 'Premier Max',
			pillSub: isBn ? 'লাক্সারি ৬ সিট' : 'Luxury 6 seats',
			desc: isBn
				? 'বড় পরিবার, ফ্রেন্ডস গ্রুপ বা এয়ারপোর্ট লাগেজ সহ ভ্রমণের জন্য প্রশস্ত ৬ সিটের আরামদায়ক মিনিভ্যান।'
				: 'Comfortable 6-seat minivan for large families, group outings, and airport transfers with generous luggage space.',
			cta: isBn ? 'ম্যাক্স বুক করুন' : 'Book Premier Max',
			image: '/images/rides/fleet-premier-max.jpg',
			vehicle: 'shuttle' as const,
			icon: Bus
		},
		{
			id: 'kids',
			name: isBn ? 'কিডস ও ফ্যামিলি' : 'Kids & Family',
			pillSub: isBn ? 'চাইল্ড সেফটি ও কেয়ার' : 'Child Safety & Care',
			desc: isBn
				? 'শিশুদের নিরাপদ ভ্রমণের জন্য প্রশিক্ষিত ও বিশ্বস্ত ক্যাপ্টেন, ৪-ডিজিট সেফটি স্টার্ট পিন এবং সার্বক্ষণিক লাইভ GPS ট্র্যাকিং।'
				: 'Safe family rides with courteous vetted captains, 4-digit Safety PIN, and 24/7 real-time tracking.',
			cta: isBn ? 'কিডস রাইড বুক করুন' : 'Book Kids',
			image: '/images/rides/fleet-kids.jpg',
			vehicle: 'car' as const,
			icon: Baby
		},
		{
			id: 'bike',
			name: isBn ? 'বাইক এক্সপ্রেস' : 'Bike Express',
			pillSub: isBn ? 'দ্রুত ও সাশ্রয়ী' : 'Fast & affordable',
			desc: isBn
				? 'ঢাকার যানজট কাটিয়ে সবচেয়ে কম সময়ে ও কম খরচে গন্তব্যে পৌঁছানোর সেরা মাধ্যম — প্রতিটি রাইডে হেলমেট ও লাইভ ট্র্যাকিং নিশ্চিত।'
				: 'Zip through city traffic in half the time with verified KAZI bike riders, protective helmets, and upfront fares.',
			cta: isBn ? 'বাইক বুক করুন' : 'Book Bike Express',
			image: '/images/rides/fleet-bike.jpg',
			vehicle: 'bike' as const,
			icon: Bike
		}
	]);

	const FAQS = $derived([
		{
			q: isBn ? 'কাজী সুপারঅ্যাপে কীভাবে রাইড বুক করব?' : 'How do I book a ride on KAZI?',
			a: isBn
				? 'উপরের "কোথায় যাবেন?" সার্চ বারে অথবা লাইভ বুকিং ম্যাপে পিকআপ ও গন্তব্য নির্বাচন করুন, পছন্দের গাড়ি/বাইক বেছে অগ্রিম ভাড়া দেখে "রাইড কনফার্ম করুন" বাটনে ক্লিক করুন। কাছাকাছি অনলাইন ক্যাপ্টেন সাথে সাথেই গ্রহণ করবেন।'
				: 'Enter your destination in the "Where to?" search bar or pin your pickup and dropoff on the live map, choose your vehicle type, check the upfront fare estimate, and tap Confirm Ride.'
		},
		{
			q: isBn ? 'কাজী কি ইন্টারসিটি ও এয়ারপোর্ট ট্রাভেল সেবা দেয়?' : 'Does KAZI offer Airport and Intercity travel?',
			a: isBn
				? 'হ্যাঁ! হযরত শাহজালাল আন্তর্জাতিক বিমানবন্দর পিকআপ/ড্রপ-অফ ছাড়াও ঢাকা থেকে গাজীপুর, নারায়ণগঞ্জ, সাভার ও আশেপাশের রুটে কমফোর্ট, এক্সিকিউটিভ ও প্রিমিয়ার ম্যাক্স গাড়ি বুক করা যায়।'
				: 'Yes! You can book Comfort, Executive, or Premier Max vehicles for seamless Airport transfers and intercity trips around Dhaka, Gazipur, Narayanganj, and beyond.'
		},
		{
			q: isBn ? 'বাইক এক্সপ্রেস ও কমফোর্ট কারের মধ্যে পার্থক্য কী?' : "What's the difference between Bike Express and Comfort rides?",
			a: isBn
				? 'বাইক এক্সপ্রেস একজনের দ্রুত ও সাশ্রয়ী যাতায়াতের জন্য আদর্শ, আর কমফোর্ট/এক্সিকিউটিভ হলো শীতাতপ নিয়ন্ত্রিত (AC) প্রিমিয়াম সেডান যা পরিবার, অফিস বা বৃষ্টির দিনের জন্য আরামদায়ক।'
				: 'Bike Express is designed for ultra-fast, budget-friendly solo city commutes, while Comfort and Executive offer air-conditioned sedans with extra legroom and luggage space.'
		},
		{
			q: isBn ? 'কাজী রাইডের ভাড়া কীভাবে হিসাব করা হয়?' : 'How is my KAZI ride fare calculated?',
			a: isBn
				? 'রাইড কনফার্ম করার আগেই বেস ফেয়ার ও GPS দূরত্ব অনুযায়ী স্বচ্ছ অগ্রিম ভাড়া (Upfront Fare) দেখানো হয়। আপনি ক্যাশ, কাজী ওয়ালেট বা বিকাশে পেমেন্ট করতে পারবেন।'
				: 'Your fare is calculated transparently before booking using a base fare plus GPS route distance, with zero hidden charges. Pay via Cash, KAZI Wallet, or bKash.'
		},
		{
			q: isBn ? 'যাত্রীদের নিরাপত্তার জন্য কাজী কী ব্যবস্থা রেখেছে?' : 'How does KAZI ensure passenger safety?',
			a: isBn
				? 'প্রতিটি বুকিংয়ে একটি ইউনিক ৪-ডিজিট সেফটি স্টার্ট পিন তৈরি হয় — আপনি গাড়িতে উঠে পিন বললে তবেই ট্রিপ শুরু হবে। এছাড়াও প্রতিটি ড্রাইভার NID ভেরিফায়েড এবং পুরো যাত্রা লাইভ GPS-এ ট্র্যাক হয়।'
				: 'Every booking generates a unique 4-digit Safety Start PIN that only you can share with the Captain to begin the trip, backed by verified driver profiles and real-time GPS tracking.'
		}
	]);

	// ── Real Phase 1 Booking State ─────────────────────────────────────
	let pickupAddress = $state('');
	let dropoffAddress = $state('');
	let pickup = $state<[number, number] | null>(null);
	let dropoff = $state<[number, number] | null>(null);
	let pinMode = $state<'pickup' | 'dropoff'>('pickup');
	let vehicleType = $state<'bike' | 'car' | 'premium' | 'shuttle'>('car');
	let paymentMethod = $state<'cash' | 'wallet' | 'bkash'>('cash');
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

		// Match local high-speed presets first (zero latency & compliant)
		const presetMatches: LocationSuggestion[] = DHAKA_PRESETS.filter(
			(p) =>
				p.label.toLowerCase().includes(trimmed.toLowerCase()) ||
				p.labelEn.toLowerCase().includes(trimmed.toLowerCase())
		).map((p) => ({
			display_name: isBn ? `${p.label}, ঢাকা` : `${p.labelEn}, Dhaka`,
			lat: p.lat,
			lng: p.lng
		}));

		if (presetMatches.length >= 4) {
			return presetMatches;
		}

		// Controlled backend proxy with Redis cache & compliant User-Agent
		if (trimmed.length >= 3) {
			try {
				const res = await api.get<LocationSuggestion[]>(`/logistics/geocode?q=${encodeURIComponent(trimmed)}`);
				if (res.success && Array.isArray(res.data) && res.data.length > 0) {
					const uniqueRemote = res.data
						.filter((r) => isInsideBangladesh(r.lat, r.lng))
						.filter(
							(r) => !presetMatches.some((p) => Math.abs(p.lat - r.lat) < 0.005 && Math.abs(p.lng - r.lng) < 0.005)
						);
					return [...presetMatches, ...uniqueRemote];
				}
			} catch {
				// fallback to preset matches on network error
			}
		}
		return presetMatches;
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
			toast.warning(isBn ? 'নির্বাচিত অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে' : 'Selected location is outside Bangladesh');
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
			toast.info(isBn ? 'গন্তব্য সেট হয়েছে। এখন কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।' : 'Destination set. Now set your pickup point.');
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
			toast.warning(isBn ? 'নির্বাচিত অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে' : 'Selected location is outside Bangladesh');
			return;
		}
		dropoff = [item.lat, item.lng];
		dropoffAddress = item.display_name;
		dropoffSuggestions = [];
		if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
			getEstimate();
		} else {
			toast.info(isBn ? 'গন্তব্য সেট হয়েছে। এখন কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।' : 'Destination set. Now set your pickup point.');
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
			toast.warning(isBn ? 'নির্বাচিত অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে' : 'Selected location is outside Bangladesh');
			return;
		}
		pickup = [item.lat, item.lng];
		pickupAddress = item.display_name;
		pickupSuggestions = [];
		if (dropoff && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
		} else {
			toast.info(isBn ? 'পিকআপ সেট হয়েছে। এখন কোথায় যাবেন (গন্তব্য) নির্বাচন করুন।' : 'Pickup set. Now select your destination.');
		}
	}


	function statusLabelBn(status?: string): string {
		switch (status) {
			case 'requested': return isBn ? 'খোঁজা হচ্ছে' : 'Searching';
			case 'accepted': return isBn ? 'ড্রাইভার নিশ্চিত' : 'Driver Accepted';
			case 'driver_arriving': return isBn ? 'পিকআপে আসছে' : 'Arriving';
			case 'in_progress': return isBn ? 'চলমান' : 'In Progress';
			case 'completed': return isBn ? 'সম্পন্ন' : 'Completed';
			case 'cancelled': return isBn ? 'বাতিল' : 'Cancelled';
			default: return status || '';
		}
	}

	function paymentMethodLabel(method?: string): string {
		switch (method) {
			case 'wallet': return isBn ? 'কাজী ওয়ালেট' : 'Wallet';
			case 'bkash': return isBn ? 'বিকাশ' : 'bKash';
			default: return isBn ? 'ক্যাশ' : 'Cash';
		}
	}

	let mapCenter = $derived<[number, number]>(
		activeRide?.pickup_location?.lat
			? [activeRide.pickup_location.lat, activeRide.pickup_location.lng]
			: pickup
				? pickup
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
		vType: 'bike' | 'car' | 'premium' | 'shuttle',
		label: string,
		presetDrop?: (typeof DHAKA_PRESETS)[number] | null
	) {
		vehicleType = vType;
		if (presetDrop && !activeRide) {
			dropoff = [presetDrop.lat, presetDrop.lng];
			dropoffAddress = isBn ? `${presetDrop.label}, ঢাকা` : `${presetDrop.labelEn}, Dhaka`;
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
		const matched = DHAKA_PRESETS.find(
			(p) => p.label.toLowerCase().includes(q.toLowerCase()) || p.labelEn.toLowerCase().includes(q.toLowerCase())
		);
		if (matched) {
			dropoff = [matched.lat, matched.lng];
			dropoffAddress = isBn ? `${matched.label}, ঢাকা` : `${matched.labelEn}, Dhaka`;
			showHeroSuggestions = false;
			if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
				getEstimate();
			} else {
				toast.info(isBn ? 'গন্তব্য সেট হয়েছে। এখন কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।' : 'Destination set. Now set pickup location.');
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
		toast.warning(isBn ? 'তালিকা থেকে সুনির্দিষ্ট গন্তব্য নির্বাচন করুন' : 'Please select an exact location from the list');
		showHeroSuggestions = true;
	}

	function pickHeroPreset(preset: (typeof DHAKA_PRESETS)[number]) {
		heroSearchQuery = isBn ? preset.label : preset.labelEn;
		if (!activeRide) {
			dropoff = [preset.lat, preset.lng];
			dropoffAddress = isBn ? `${preset.label}, ঢাকা` : `${preset.labelEn}, Dhaka`;
			if (pickup && isInsideBangladesh(pickup[0], pickup[1])) {
				getEstimate();
			} else {
				toast.info(isBn ? 'গন্তব্য সেট হয়েছে। এখন কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।' : 'Destination set. Now set pickup location.');
			}
		}
		showHeroSuggestions = false;
		scrollToElement('ride-booking-studio');
	}

	function handleMapClick(lat: number, lng: number) {
		if (activeRide) return;
		if (!isInsideBangladesh(lat, lng)) {
			toast.warning(isBn ? 'নির্বাচিত অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে' : 'Selected point is outside Bangladesh');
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

	function applyPreset(preset: (typeof DHAKA_PRESETS)[number]) {
		if (activeRide) return;
		if (pinMode === 'pickup') {
			pickup = [preset.lat, preset.lng];
			pickupAddress = isBn ? `${preset.label}, ঢাকা` : `${preset.labelEn}, Dhaka`;
		} else {
			dropoff = [preset.lat, preset.lng];
			dropoffAddress = isBn ? `${preset.label}, ঢাকা` : `${preset.labelEn}, Dhaka`;
		}
		if (pickup && dropoff && isInsideBangladesh(pickup[0], pickup[1]) && isInsideBangladesh(dropoff[0], dropoff[1])) {
			getEstimate();
		}
	}

	function useMyLocation() {
		if (typeof navigator === 'undefined' || !navigator.geolocation) {
			toast.error(isBn ? 'আপনার ব্রাউজার GPS সাপোর্ট করে না' : 'Browser does not support GPS');
			return;
		}
		navigator.geolocation.getCurrentPosition(
			(pos) => {
				const { latitude, longitude } = pos.coords;
				if (!isInsideBangladesh(latitude, longitude)) {
					toast.warning(
						isBn
							? 'আপনার ডিভাইসের বর্তমান অবস্থান বাংলাদেশ সার্ভিস জোনের বাইরে। অনুগ্রহ করে সার্চ বা ম্যাপ থেকে পিকআপ নির্বাচন করুন।'
							: 'Current device position is outside Bangladesh service zone. Please search or pin on map.'
					);
					return;
				}
				pickup = [latitude, longitude];
				pickupAddress = isBn ? 'আমার বর্তমান GPS অবস্থান' : 'My Current GPS Location';
				toast.success(isBn ? 'বর্তমান GPS অবস্থান পিকআপ হিসেবে সেট হয়েছে' : 'Current GPS location set as pickup');
				if (dropoff && isInsideBangladesh(dropoff[0], dropoff[1])) {
					getEstimate();
				} else {
					toast.info(isBn ? 'এখন কোথায় যাবেন (গন্তব্য) নির্বাচন করুন' : 'Now select your dropoff destination');
				}
			},
			() => toast.error(isBn ? 'লোকেশন পারমিশন পাওয়া যায়নি' : 'Location permission denied'),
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
				toast.error(isBn ? 'পিকআপ বা গন্তব্য বাংলাদেশ সার্ভিস জোনের বাইরে বা অবৈধ' : 'Location outside Bangladesh service zone');
			}
			return;
		}
		estimating = true;
		try {
			const res = await api.post<FareEstimate>('/logistics/rides/estimate', {
				vehicle_type: vehicleType,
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
							accepted:        'ড্রাইভার নিশ্চিত হয়েছে! 👍',
							driver_arriving: 'ড্রাইভার আসছে! 🚗',
							in_progress:     'যাত্রা শুরু হয়েছে! 🛣️',
							completed:       'যাত্রা সম্পন্ন! 🎉',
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
							toast.success('🎉 আপনার যাত্রা সফলভাবে সম্পন্ন হয়েছে! অনুগ্রহ করে ড্রাইভারকে রেটিং দিন।');
						} else if (finished && finished.status === 'cancelled') {
							if (finished.cancel_reason === 'no_driver_found') {
								toast.warning('কাছাকাছি কোনো সক্রিয় ক্যাপ্টেন পাওয়া যায়নি। অনুগ্রহ করে আবার চেষ্টা করুন।');
							} else {
								toast.warning('রাইডটি বাতিল করা হয়েছে');
							}
						}
					} else {
						activeRide = null;
					}
				}
			}
		} catch {
			if (!silent) toast.error('লাইভ স্ট্যাটাস চেক করা যায়নি');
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
			toast.error(isBn ? 'অনুগ্রহ করে পিকআপ এবং গন্তব্য নির্বাচন করুন' : 'Please select both pickup and destination');
			return;
		}
		if (!isInsideBangladesh(pickup[0], pickup[1]) || !isInsideBangladesh(dropoff[0], dropoff[1])) {
			toast.error(isBn ? 'পিকআপ বা গন্তব্য অবস্থানটি বাংলাদেশ সার্ভিস জোনের বাইরে' : 'Location is outside Bangladesh service zone');
			return;
		}
		if (!estimate) {
			toast.error(isBn ? 'ভাড়া নির্ধারণ করা যায়নি, অনুগ্রহ করে আবার চেষ্টা করুন' : 'Fare not calculated, please retry');
			return;
		}

		const cleanPhone = guestPhone.trim().replace(/[\s-]/g, '');
		if (!auth.isLoggedIn) {
			if (!cleanPhone) {
				toast.error(isBn ? 'রাইড বুক করতে মোবাইল নম্বর দিন' : 'Please enter your phone number to book');
				return;
			}
			if (!/^(\+?8801|01)[3-9]\d{8}$/.test(cleanPhone)) {
				toast.error(isBn ? 'সঠিক ১১ সংখ্যার বাংলাদেশি মোবাইল নম্বর দিন (যেমন: 017XXXXXXXX)' : 'Please enter a valid 11-digit Bangladeshi mobile number');
				return;
			}
			if (paymentMethod === 'wallet') {
				toast.error(isBn ? 'ওয়ালেট ব্যবহারের জন্য লগইন প্রয়োজন, ক্যাশ বা বিকাশ নির্বাচন করুন' : 'Wallet requires login. Please select Cash or bKash');
				paymentMethod = 'cash';
				return;
			}
		}

		booking = true;
		try {
			const payload: Record<string, unknown> = {
				vehicle_type: vehicleType,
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
				payload.customer_name = guestName.trim() || (isBn ? 'গেস্ট রাইডার' : 'Guest Rider');
				payload.customer_phone = cleanPhone;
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
				activeRide = (res.data as any).ride || res.data;
				toast.success(isBn ? 'রাইড রিকোয়েস্ট পাঠানো হয়েছে! অনলাইন ড্রাইভার গ্রহণ করলেই কনফার্ম হবে।' : 'Ride requested! A nearby driver will accept soon.');
			} else {
				toast.error(res.error || (isBn ? 'রাইড বুক করা যায়নি' : 'Could not book ride'));
			}
		} catch (err: any) {
			if (err.message && err.message.includes('ভাড়া পরিবর্তিত')) {
				toast.warning(err.message);
				getEstimate(true);
			} else {
				toast.error(err.message || (isBn ? 'রাইড বুক করা যায়নি' : 'Could not book ride'));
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
				toast.success('রাইড বাতিল করা হয়েছে');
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
				toast.success(`ধন্যবাদ! আপনি ${selectedRating}★ রেটিং দিয়েছেন।`);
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
		if (auth.isLoggedIn) {
			await Promise.all([syncActiveRide(true), loadHistory()]);
			pollTimer = setInterval(() => {
				if (activeRide) syncActiveRide(true);
			}, 4000);
		}

		// Gently detect GPS only if inside Bangladesh; never set invalid coordinates and never fire estimate without dropoff
		if (typeof navigator !== 'undefined' && navigator.geolocation) {
			navigator.geolocation.getCurrentPosition(
				(pos) => {
					const { latitude, longitude } = pos.coords;
					if (isInsideBangladesh(latitude, longitude)) {
						pickup = [latitude, longitude];
						pickupAddress = isBn ? 'আমার বর্তমান অবস্থান (GPS)' : 'Current Location (GPS)';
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
	<title>{isBn ? 'কাজী রাইডস ও ট্যাক্সি | KAZI SuperApp' : 'Book Rides & Taxis | KAZI SuperApp'}</title>
</svelte:head>

<div class="w-full overflow-x-clip">
	<RideHero {activeRide} {booking} {handleHeroSearchInput} {handleHeroSearchSubmit} bind:heroSearchQuery {heroSuggestions} {isBn} {isSearchingHero} {pickHeroPreset} {scrollToElement} {selectHeroSuggestion} bind:showHeroSuggestions />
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
					<span>{isBn ? 'লাইভ GPS ও ৪-ডিজিট সেফটি পিন' : 'LIVE GPS & 4-DIGIT SAFETY PIN'}</span>
				</div>
				<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
					{activeRide
						? isBn
							? 'আপনার চলমান রাইড ট্র্যাকার'
							: 'Your Live Ride Tracker'
						: isBn
							? 'ম্যাপে রাইড বুক করুন ও অগ্রিম ভাড়া দেখুন'
							: 'Book Your Ride & Check Upfront Fare'}
				</h2>
			</div>
			<div class="flex items-center gap-2">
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
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<RideMapCard {activeRide} {applyPreset} {dropoff} {handleMapClick} {isBn} {mapCenter} {markers} {pickup} bind:pinMode {polyline} {syncActiveRide} {useMyLocation} />

			<!-- Right: Active Ride Tracker OR Booking Form -->
			<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-white/10 shadow-xs">
				<CardContent class="p-6 space-y-5">
					{#if activeRide}
						<ActiveRidePanel {activeRide} {cancelActiveRide} bind:cancelReason {cancelling} {copyPIN} {driverDistanceKm} {isBn} {paymentMethodLabel} bind:showCancelBox />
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

		<RideHistoryCard bind:completedToRate {isBn} {paymentMethodLabel} {rideHistory} bind:showHistory {statusLabelBn} />
	</section>

	<FleetSection {FLEET_ITEMS} bind:activeFleetPill {isBn} {scrollToElement} {selectAndBook} />

	<FaqSection {FAQS} {isBn} bind:openFaqIndex />
</div>

