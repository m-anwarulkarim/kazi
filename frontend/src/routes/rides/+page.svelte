<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Car,
		Bike,
		Clock,
		ShieldCheck,
		Phone,
		Star,
		MapPin,
		KeyRound,
		CheckCircle2,
		XCircle,
		Loader2,
		LocateFixed,
		History,
		Copy,
		Wallet,
		Banknote,
		Smartphone,
		Crown,
		Bus,
		RefreshCw,
		Search,
		ChevronDown,
		ArrowRight,
		Baby,
		Users
	} from 'lucide-svelte';

	interface GeoPoint {
		lat: number;
		lng: number;
	}

	interface RideTrip {
		id: string;
		status: string;
		vehicle_type: string;
		pickup_location?: GeoPoint;
		pickup_address?: string;
		dropoff_location?: GeoPoint;
		dropoff_address?: string;
		distance_meters?: number;
		duration_seconds?: number;
		base_fare?: number;
		surge_multiplier?: number;
		total_fare: number;
		payment_method?: string;
		driver_id?: string;
		rating_by_rider?: number;
		created_at: string;
		accepted_at?: string;
		picked_up_at?: string;
		completed_at?: string;
		cancelled_at?: string;
		cancel_reason?: string;
		cancelled_by?: string;
		metadata?: {
			start_pin?: string;
			estimated_minutes?: number;
			distance_km?: number;
		};
		driver?: {
			id: string;
			vehicle_type?: string;
			vehicle_number?: string;
			rating_avg?: number;
			current_location?: GeoPoint;
			user?: {
				full_name?: string;
				phone?: string;
			};
		};
	}

	interface FareEstimate {
		base_fare: number;
		distance_fare: number;
		surge_multiplier: number;
		total_fare: number;
		estimated_minutes: number;
		distance_km: number;
	}

	let isBn = $derived(i18n.locale === 'bn');

	const DHAKA_PRESETS = [
		{ label: 'ধানমন্ডি ২৭', labelEn: 'Dhanmondi 27', lat: 23.7512, lng: 90.3742 },
		{ label: 'ধানমন্ডি ৩২ (লেকপার)', labelEn: 'Dhanmondi 32', lat: 23.7525, lng: 90.3789 },
		{ label: 'সীমান্ত স্কয়ার (ধানমন্ডি)', labelEn: 'Shimanto Square Dhanmondi', lat: 23.7397, lng: 90.3752 },
		{ label: 'গুলশান ১ (সার্কেল)', labelEn: 'Gulshan 1 Circle', lat: 23.7808, lng: 90.4168 },
		{ label: 'গুলশান ২ (সার্কেল)', labelEn: 'Gulshan 2 Circle', lat: 23.7925, lng: 90.4144 },
		{ label: 'বনানী ১১', labelEn: 'Banani 11', lat: 23.7937, lng: 90.4066 },
		{ label: 'কামাল আতাতুর্ক এভিনিউ', labelEn: 'Kemal Ataturk Ave Banani', lat: 23.7933, lng: 90.4045 },
		{ label: 'মিরপুর ১০ (গোলচত্বর)', labelEn: 'Mirpur 10 Circle', lat: 23.8069, lng: 90.3687 },
		{ label: 'মিরপুর ১', labelEn: 'Mirpur 1', lat: 23.7956, lng: 90.3537 },
		{ label: 'মিরপুর ১২', labelEn: 'Mirpur 12', lat: 23.8272, lng: 90.3644 },
		{ label: 'মিরপুর ডিওএইচএস', labelEn: 'Mirpur DOHS', lat: 23.8341, lng: 90.3678 },
		{ label: 'উত্তরা সেক্টর ৭', labelEn: 'Uttara Sector 7', lat: 23.8696, lng: 90.4005 },
		{ label: 'উত্তরা সেক্টর ৩ (ফ্রেন্ডস ক্লাব)', labelEn: 'Uttara Sector 3', lat: 23.8654, lng: 90.3952 },
		{ label: 'উত্তরা সেক্টর ১০', labelEn: 'Uttara Sector 10', lat: 23.8821, lng: 90.3884 },
		{ label: 'মতিঝিল শাপলা চত্বর', labelEn: 'Motijheel Shapla Chattar', lat: 23.733, lng: 90.4172 },
		{ label: 'বসুন্ধরা R/A (গেট)', labelEn: 'Bashundhara Main Gate', lat: 23.8151, lng: 90.4255 },
		{ label: 'বসুন্ধরা ব্লক সি', labelEn: 'Bashundhara Block C', lat: 23.8188, lng: 90.4312 },
		{ label: 'শাহজালাল আন্তর্জাতিক বিমানবন্দর', labelEn: 'HSIA Airport Terminal 1 & 2', lat: 23.8433, lng: 90.3978 },
		{ label: 'মহাখালী বাস টার্মিনাল', labelEn: 'Mohakhali Bus Terminal', lat: 23.7777, lng: 90.4005 },
		{ label: 'মহাখালী আমতলী', labelEn: 'Mohakhali Amtoli', lat: 23.7801, lng: 90.4035 },
		{ label: 'ফার্মগেট (আনন্দ সিনেমা)', labelEn: 'Farmgate Ananda', lat: 23.7571, lng: 90.3888 },
		{ label: 'শাহবাগ (পিজি হাসপাতাল)', labelEn: 'Shahbagh BSMMU', lat: 23.7388, lng: 90.3958 },
		{ label: 'কারওয়ান বাজার', labelEn: 'Karwan Bazar', lat: 23.7516, lng: 90.3934 },
		{ label: 'পান্থপথ (স্কয়ার হাসপাতাল)', labelEn: 'Panthapath Square Hospital', lat: 23.7519, lng: 90.3855 },
		{ label: 'তেজগাঁও শিল্পাঞ্চল', labelEn: 'Tejgaon Industrial Area', lat: 23.7644, lng: 90.4048 },
		{ label: 'শ্যামলী স্কয়ার', labelEn: 'Shyamoli Square', lat: 23.7717, lng: 90.3625 },
		{ label: 'মোহাম্মদপুর টাউন হল', labelEn: 'Mohammadpur Town Hall', lat: 23.7594, lng: 90.3621 },
		{ label: 'মোহাম্মদপুর রিং রোড', labelEn: 'Mohammadpur Ring Road', lat: 23.7661, lng: 90.3582 },
		{ label: 'বারিধারা ডিপ্লোম্যাটিক জোন', labelEn: 'Baridhara Diplomatic Zone', lat: 23.8005, lng: 90.4218 },
		{ label: 'বাড্ডা লিংক রোড', labelEn: 'Badda Link Road', lat: 23.7802, lng: 90.4261 },
		{ label: 'রামপুরা ব্রিজ', labelEn: 'Rampura Bridge', lat: 23.7628, lng: 90.4244 },
		{ label: 'খিলগাঁও তালতলা', labelEn: 'Khilgaon Taltola', lat: 23.7518, lng: 90.4228 },
		{ label: 'মালিবাগ মোড়', labelEn: 'Malibagh Mor', lat: 23.7478, lng: 90.4132 },
		{ label: 'যাত্রাবাড়ী চৌরাস্তা', labelEn: 'Jatrabari Chowrasta', lat: 23.7118, lng: 90.4344 },
		{ label: 'সদরঘাট লঞ্চ টার্মিনাল', labelEn: 'Sadarghat Launch Terminal', lat: 23.7045, lng: 90.4125 },
		{ label: 'লালবাগ কেল্লা', labelEn: 'Lalbagh Fort', lat: 23.7196, lng: 90.3881 },
		{ label: 'গাবতলী বাস টার্মিনাল', labelEn: 'Gabtoli Bus Terminal', lat: 23.7845, lng: 90.3448 },
		{ label: 'সায়েদাবাদ বাস টার্মিনাল', labelEn: 'Sayedabad Bus Terminal', lat: 23.7192, lng: 90.4278 },
		{ label: 'কুড়িল বিশ্বরোড ফ্লাইওভার', labelEn: 'Kuril Bishwa Road', lat: 23.8185, lng: 90.4195 },
		{ label: 'আগারগাঁও নির্বাচন কমিশন ভবন', labelEn: 'Agargaon EC Bhaban', lat: 23.7788, lng: 90.3785 }
	];

	const VEHICLES = [
		{ id: 'bike', label: 'কাজী বাইক', labelEn: 'Bike Express', desc: 'সবচেয়ে দ্রুত', descEn: 'Fastest commute', icon: Bike },
		{ id: 'car', label: 'কমফোর্ট কার', labelEn: 'Comfort', desc: 'এসি প্রিমিয়াম', descEn: 'Everyday AC sedan', icon: Car },
		{ id: 'premium', label: 'এক্সিকিউটিভ', labelEn: 'Executive', desc: 'বিজনেস ক্লাস', descEn: 'Business class', icon: Crown },
		{ id: 'shuttle', label: 'ম্যাক্স / শাটল', labelEn: 'Max (6 Seats)', desc: 'গ্রুপ ও ফ্যামিলি', descEn: 'Up to 6 seats', icon: Bus }
	] as const;

	const PAYMENT_METHODS = [
		{ id: 'cash', label: 'ক্যাশ', labelEn: 'Cash', icon: Banknote },
		{ id: 'wallet', label: 'কাজী ওয়ালেট', labelEn: 'KAZI Wallet', icon: Wallet },
		{ id: 'bkash', label: 'বিকাশ', labelEn: 'bKash', icon: Smartphone }
	] as const;

	const STATUS_STEPS = [
		{ key: 'requested', label: 'ড্রাইভার খোঁজা হচ্ছে' },
		{ key: 'accepted', label: 'ড্রাইভার নিশ্চিত' },
		{ key: 'driver_arriving', label: 'পিকআপে পৌঁছেছে' },
		{ key: 'in_progress', label: 'যাত্রা চলছে' },
		{ key: 'completed', label: 'সম্পন্ন' }
	];

	type CategoryTabKey = 'rides' | 'bike' | 'airport' | 'school';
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

	let estimate = $state<FareEstimate | null>(null);
	let activeRide = $state<RideTrip | null>(null);
	let completedToRate = $state<RideTrip | null>(null);
	let rideHistory = $state<RideTrip[]>([]);

	let estimating = $state(false);
	let booking = $state(false);
	let cancelling = $state(false);
	let cancelReason = $state('পরিকল্পনা পরিবর্তন হয়েছে');
	const CANCEL_REASONS = [
		'পরিকল্পনা পরিবর্তন হয়েছে',
		'ড্রাইভার অনেক দূরে',
		'অপেক্ষা করার সময় অনেক বেশি',
		'ভুল লোকেশন দিয়েছি',
		'অন্য যানবাহন পেয়েছি'
	];
	let showCancelBox = $state(false);
	let selectedRating = $state(5);
	let submittingRating = $state(false);
	let showHistory = $state(false);

	let pollTimer: ReturnType<typeof setInterval> | null = null;

	// Autocomplete & Geocoding State
	interface LocationSuggestion {
		display_name: string;
		lat: number;
		lng: number;
	}

	let heroSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingHero = $state(false);
	let heroDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	let dropoffSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingDropoff = $state(false);
	let dropoffDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	let pickupSuggestions = $state<LocationSuggestion[]>([]);
	let isSearchingPickup = $state(false);
	let pickupDebounceTimer: ReturnType<typeof setTimeout> | null = null;

	function isInsideBangladesh(lat?: number | null, lng?: number | null): boolean {
		if (lat == null || lng == null) return false;
		return lat >= 20.5 && lat <= 26.7 && lng >= 88.0 && lng <= 92.8;
	}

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

	function formatBDT(paisa?: number): string {
		const val = Number.isFinite(paisa) ? (paisa as number) : 0;
		return '৳' + Math.round(val / 100).toLocaleString('bn-BD');
	}

	function stepIndex(status?: string): number {
		const idx = STATUS_STEPS.findIndex((s) => s.key === status);
		return idx >= 0 ? idx : 0;
	}

	function statusBadgeText(status?: string): string {
		switch (status) {
			case 'requested':
				return 'নিকটস্থ ড্রাইভার খোঁজা হচ্ছে...';
			case 'accepted':
				return 'ড্রাইভার নিশ্চিত হয়েছেন!';
			case 'driver_arriving':
				return 'ড্রাইভার পিকআপ পয়েন্টের দিকে আসছেন';
			case 'in_progress':
				return 'আপনার যাত্রা চলছে';
			case 'completed':
				return 'যাত্রা সম্পন্ন হয়েছে';
			case 'cancelled':
				return 'রাইড বাতিল হয়েছে';
			default:
				return status || 'প্রসেসিং';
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
						toast.info(statusBadgeText(res.data.status));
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
		if (!auth.isLoggedIn) {
			toast.error(isBn ? 'রাইড বুক করতে অনুগ্রহ করে লগইন করুন' : 'Please login to book a ride');
			goto('/auth/login?redirect=/rides');
			return;
		}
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
		booking = true;
		try {
			const res = await api.post<RideTrip>('/logistics/rides/request', {
				vehicle_type: vehicleType,
				pickup_lat: pickup[0],
				pickup_lng: pickup[1],
				dropoff_lat: dropoff[0],
				dropoff_lng: dropoff[1],
				pickup_address: pickupAddress.trim(),
				dropoff_address: dropoffAddress.trim(),
				payment_method: paymentMethod,
				expected_fare: estimate?.total_fare
			});
			if (res.success && res.data) {
				activeRide = res.data;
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
	<!-- ================================================================= -->
	<!-- 1. FULL-BLEED CINEMATIC NIGHT HERO (Careem-style Screenshot 1)    -->
	<!-- ================================================================= -->
	<section
		class="kazi-hero-always-dark relative w-full h-[calc(100vh-4rem)] min-h-[540px] max-h-[820px] bg-[#04110D] text-white overflow-hidden flex flex-col items-center justify-center"
	>
		<!-- Luxury Night Sedan Background -->
		<img
			src="/images/rides/hero-car.jpg"
			alt="KAZI Rides & Taxis"
			class="absolute inset-0 w-full h-full object-cover object-center scale-[1.01] select-none pointer-events-none"
		/>

		<!-- Rich Cinematic Vignette -->
		<div
			class="absolute inset-0 bg-gradient-to-b from-[#04110D]/70 via-[#04110D]/35 to-[#04110D]/85 pointer-events-none"
		></div>
		<div
			class="absolute inset-0 pointer-events-none"
			style="background: radial-gradient(circle at 50% 48%, rgba(4, 17, 13, 0.45) 0%, rgba(4, 17, 13, 0.15) 55%, rgba(4, 17, 13, 0.72) 100%);"
		></div>

		<!-- Centered Eyebrow + Headline + "Where to?" Pill Search -->
		<div class="relative z-10 w-full max-w-3xl mx-auto px-5 text-center flex flex-col items-center">
			<!-- Eyebrow Badge -->
			<div class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-[#00EB79] tracking-wide mb-3 drop-shadow">
				<Car class="w-4 h-4" />
				<span>{isBn ? 'কাজী রাইডস' : 'Rides'}</span>
			</div>

			<!-- Big Display Title -->
			<h1 class="text-4xl sm:text-6xl md:text-[68px] font-black tracking-tight leading-[1.08] mb-7 drop-shadow-[0_6px_24px_rgba(0,0,0,0.55)]">
				<span class="text-white">{isBn ? 'বুক করুন' : 'Book'}</span>
				<span class="text-[#00EB79]"> {isBn ? 'রাইডস ও ট্যাক্সি' : 'Rides & Taxis'}</span>
			</h1>

			<!-- Careem Signature White Pill Search Bar ("Where to?") -->
			<div class="relative w-full max-w-[540px]">
				<form
					onsubmit={handleHeroSearchSubmit}
					data-keep-light
					class="w-full h-14 sm:h-[60px] rounded-full bg-white shadow-[0_18px_45px_rgba(0,0,0,0.45)] flex items-center pl-6 pr-2 border border-white/80 focus-within:ring-4 focus-within:ring-[#00EB79]/35 transition-all"
				>
					<input
						type="text"
						bind:value={heroSearchQuery}
						onfocus={() => (showHeroSuggestions = true)}
						oninput={() => {
							showHeroSuggestions = true;
							handleHeroSearchInput(heroSearchQuery);
						}}
						onblur={() => setTimeout(() => (showHeroSuggestions = false), 220)}
						placeholder={isBn ? 'কোথায় যাবেন? (যেমন: বনানী ১১, মিরপুর ২, এয়ারপোর্ট...)' : 'Where to?'}
						data-keep-light
						class="flex-1 bg-transparent border-0 outline-none text-sm sm:text-base font-medium text-slate-800 placeholder:text-slate-400"
					/>
					<button
						type="submit"
						aria-label="Search destination"
						class="w-11 h-11 rounded-full bg-[#064E3B] hover:bg-[#00EB79] text-white hover:text-[#04110D] flex items-center justify-center transition-colors shrink-0 cursor-pointer shadow-sm"
					>
						<Search class="w-5 h-5" />
					</button>
				</form>

				<!-- Instant Destination Suggestions Dropdown -->
				{#if showHeroSuggestions}
					<div
						data-keep-light
						class="absolute left-0 right-0 top-[calc(100%+10px)] rounded-2xl bg-white text-slate-900 shadow-2xl border border-slate-100 p-2 z-30 text-left max-h-72 overflow-y-auto"
					>
						{#if isSearchingHero}
							<div class="p-3 text-xs text-slate-400 flex items-center gap-2">
								<Loader2 class="w-3.5 h-3.5 animate-spin text-emerald-600" />
								<span>{isBn ? 'ঠিকানা খোঁজা হচ্ছে...' : 'Searching address...'}</span>
							</div>
						{:else if heroSuggestions.length > 0}
							<p class="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
								{isBn ? 'অনুসন্ধান ফলাফল' : 'Search Results'}
							</p>
							<div class="space-y-1">
								{#each heroSuggestions as item}
									<button
										type="button"
										onmousedown={() => selectHeroSuggestion(item)}
										class="w-full flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-emerald-50 text-xs font-semibold text-slate-700 hover:text-emerald-800 transition-colors cursor-pointer text-left"
									>
										<MapPin class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
										<span class="truncate">{item.display_name}</span>
									</button>
								{/each}
							</div>
						{:else}
							<p class="px-3 py-1.5 text-[10px] font-bold uppercase tracking-wider text-slate-400">
								{isBn ? 'জনপ্রিয় গন্তব্য (ঢাকা)' : 'Popular destinations in Dhaka'}
							</p>
							<div class="grid grid-cols-2 gap-1">
								{#each DHAKA_PRESETS as preset}
									<button
										type="button"
										onmousedown={() => pickHeroPreset(preset)}
										class="flex items-center gap-2 px-3 py-2 rounded-xl hover:bg-emerald-50 text-xs font-semibold text-slate-700 hover:text-emerald-800 transition-colors cursor-pointer"
									>
										<MapPin class="w-3.5 h-3.5 text-emerald-600 shrink-0" />
										<span class="truncate">{isBn ? preset.label : preset.labelEn}</span>
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</div>

			{#if activeRide}
				<button
					type="button"
					onclick={() => scrollToElement('ride-booking-studio')}
					class="mt-5 inline-flex items-center gap-2 px-4 py-2 rounded-full bg-[#00EB79] text-[#04110D] text-xs font-black shadow-lg hover:bg-[#00d16b] transition-colors cursor-pointer"
				>
					<span class="w-2 h-2 rounded-full bg-[#04110D] animate-ping"></span>
					<span>চলমান রাইড দেখুন ({statusBadgeText(activeRide.status)}) →</span>
				</button>
			{/if}
		</div>

		<!-- Bottom Explore Indicator -->
		<button
			type="button"
			onclick={() => scrollToElement('ride-services')}
			class="absolute bottom-6 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-2 text-white/85 hover:text-[#00EB79] transition-colors cursor-pointer"
		>
			<span class="text-xs font-semibold tracking-wider">{isBn ? 'এক্সপ্লোর করুন' : 'Explore'}</span>
			<span class="w-[1.5px] h-7 bg-gradient-to-b from-[#00EB79] to-transparent"></span>
		</button>
	</section>

	<!-- ================================================================= -->
	<!-- 2. CATEGORY TABS + ANGLED SPLIT BANNER + RIDES FOR EVERY NEED     -->
	<!--    (Screenshots 2 & 3)                                            -->
	<!-- ================================================================= -->
	<section id="ride-services" class="max-w-6xl mx-auto px-4 sm:px-6 pt-12 pb-10 space-y-6">
		<!-- 4 Rounded Category Selector Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
			{#each CATEGORY_TABS as tab}
				{@const isActive = activeCategory === tab.key}
				<button
					type="button"
					onclick={() => (activeCategory = tab.key)}
					class="text-left p-4 sm:p-5 rounded-2xl border transition-all cursor-pointer {isActive
						? 'bg-emerald-50 dark:bg-[#00EB79]/12 border-[#00EB79] shadow-sm'
						: 'bg-white dark:bg-[#091d16] border-slate-200/80 dark:border-white/10 hover:border-emerald-300 dark:hover:border-[#00EB79]/40'}"
				>
					<h3
						class="text-base sm:text-lg font-extrabold tracking-tight {isActive
							? 'text-[#052e22] dark:text-[#00EB79]'
							: 'text-slate-900 dark:text-white'}"
					>
						{tab.title}
					</h3>
					<p class="text-xs text-slate-500 dark:text-[#8fb8a8] mt-1 leading-snug">
						{tab.subtitle}
					</p>
				</button>
			{/each}
		</div>

		<!-- Iconic Careem Angled Split Feature Banner -->
		<div
			class="kazi-hero-always-dark relative rounded-[28px] overflow-hidden bg-[#061813] text-white min-h-[290px] sm:min-h-[340px] shadow-xl border border-white/10 grid grid-cols-1 md:grid-cols-12"
		>
			<!-- Right Side Full-Bleed Lifestyle Photo -->
			<div class="relative md:col-span-7 md:col-start-6 h-56 md:h-auto order-1 md:order-2 overflow-hidden">
				<img
					src={currentTab.bannerImage}
					alt={currentTab.title}
					class="w-full h-full object-cover object-center transition-all duration-500"
				/>
			</div>

			<!-- Left Side Obsidian-Emerald Panel with Diagonal Chevron Edge -->
			<div
				class="relative z-10 md:col-span-6 md:row-start-1 md:col-start-1 order-2 md:order-1 bg-[#061813] px-7 sm:px-11 py-8 sm:py-12 flex flex-col justify-center items-start md:pr-20 kazi-banner-wedge"
			>
				{#if currentTab.showTitleInBanner}
					<h2 class="text-3xl sm:text-5xl font-black text-[#00EB79] tracking-tight mb-3">
						{currentTab.bannerTitle}
					</h2>
				{/if}
				<p class="text-sm sm:text-base text-white/90 leading-relaxed max-w-md font-medium">
					{currentTab.bannerDesc}
				</p>
				<button
					type="button"
					onclick={() => selectAndBook(currentTab.vehicle, currentTab.title)}
					class="mt-6 inline-flex items-center gap-2 px-5 py-2.5 rounded-full bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] text-xs sm:text-sm font-black transition-all cursor-pointer shadow-md"
				>
					<span>{isBn ? 'এখনই বুক করুন' : 'Book now'}</span>
					<ArrowRight class="w-4 h-4" />
				</button>
			</div>
		</div>

		<!-- Dynamic Below-Banner Section: School 3-Card Highlights OR 4-Card "Rides for every need" -->
		{#if activeCategory === 'school'}
			<div class="grid grid-cols-1 md:grid-cols-3 gap-4 pt-2">
				{#each SCHOOL_HIGHLIGHTS as item}
					<div
						class="p-6 sm:p-7 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 text-center space-y-2 shadow-xs"
					>
						<h3 class="text-sm sm:text-base font-extrabold text-slate-900 dark:text-white">
							{item.title}
						</h3>
						<p class="text-xs sm:text-[13px] text-slate-500 dark:text-[#8fb8a8] leading-relaxed">
							{item.desc}
						</p>
					</div>
				{/each}
			</div>
		{:else}
			<div class="pt-4 space-y-5">
				<h2 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
					{isBn ? 'সকল প্রয়োজনের জন্য রাইড' : 'Rides for every need'}
				</h2>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
					{#each RIDE_NEEDS as card}
						<button
							type="button"
							onclick={() => selectAndBook(card.vehicle, card.title, card.presetDropoff)}
							class="group relative h-[280px] sm:h-[310px] rounded-2xl overflow-hidden text-left shadow-md border border-slate-200/60 dark:border-white/10 cursor-pointer"
						>
							<img
								src={card.image}
								alt={card.title}
								class="absolute inset-0 w-full h-full object-cover object-center group-hover:scale-105 transition-transform duration-500"
							/>
							<div
								class="absolute inset-0 bg-gradient-to-b from-[#04110D]/85 via-[#04110D]/35 to-[#04110D]/70"
							></div>
							<div class="relative z-10 p-5 flex flex-col justify-between h-full text-white">
								<div>
									<h3 class="text-lg font-extrabold leading-snug drop-shadow-sm">
										{card.title}
									</h3>
									<p class="text-xs text-white/85 mt-2 leading-relaxed">
										{card.desc}
									</p>
								</div>
								<span
									class="inline-flex items-center gap-1.5 text-xs font-bold text-[#00EB79] group-hover:translate-x-1 transition-transform"
								>
									<span>{isBn ? 'বুক করুন' : 'Book ride'}</span>
									<ArrowRight class="w-3.5 h-3.5" />
								</span>
							</div>
						</button>
					{/each}
				</div>
			</div>
		{/if}
	</section>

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

		<!-- Post-trip 5-Star Rating Card -->
		{#if completedToRate}
			<Card class="rounded-3xl border-emerald-500/40 bg-emerald-50/50 shadow-lg">
				<CardContent class="p-6 flex flex-col md:flex-row items-center justify-between gap-4">
					<div class="space-y-1 text-center md:text-left">
						<div class="inline-flex items-center gap-1.5 text-emerald-600 dark:text-[#00EB79] text-xs font-black">
							<CheckCircle2 class="w-4 h-4" /> যাত্রা সম্পন্ন হয়েছে ({formatBDT(completedToRate.total_fare)})
						</div>
						<h3 class="text-lg font-black text-slate-900 dark:text-white">
							{completedToRate.driver?.user?.full_name || 'আপনার ড্রাইভার'}-এর সাথে যাত্রা কেমন ছিল?
						</h3>
						<p class="text-xs text-slate-500">
							{completedToRate.pickup_address} → {completedToRate.dropoff_address}
						</p>
					</div>
					<div class="flex items-center gap-3 flex-wrap justify-center">
						<div class="flex items-center gap-1">
							{#each [1, 2, 3, 4, 5] as star}
								<button
									type="button"
									onclick={() => (selectedRating = star)}
									class="p-1.5 cursor-pointer transition-transform hover:scale-110"
									aria-label="{star} star"
								>
									<Star
										class="w-6 h-6 {star <= selectedRating
											? 'fill-amber-400 text-amber-400'
											: 'text-slate-300 dark:text-white/25'}"
									/>
								</button>
							{/each}
						</div>
						<Button
							onclick={() => completedToRate && submitRating(completedToRate.id)}
							disabled={submittingRating}
							class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold text-xs cursor-pointer"
						>
							{submittingRating ? 'সাবমিট হচ্ছে...' : 'রেটিং সাবমিট করুন'}
						</Button>
						<button
							type="button"
							onclick={() => (completedToRate = null)}
							class="text-xs text-slate-400 hover:text-slate-600 cursor-pointer"
						>
							পরে
						</button>
					</div>
				</CardContent>
			</Card>
		{/if}

		<!-- Map + Booking Form / Live Tracker Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Left: Interactive Route Map -->
			<Card class="lg:col-span-7 rounded-3xl border-slate-200/80 dark:border-white/10 overflow-hidden shadow-xs">
				<CardHeader class="pb-2 flex flex-row items-center justify-between flex-wrap gap-2">
					<CardTitle class="text-sm font-bold flex items-center gap-2">
						<MapPin class="w-4 h-4 text-[#00EB79]" />
						<span>{isBn ? 'লাইভ রুট ম্যাপ' : 'Live Route Map'}</span>
					</CardTitle>
					{#if !activeRide}
						<div class="flex items-center gap-1.5 flex-wrap">
							<button
								type="button"
								onclick={useMyLocation}
								class="px-2.5 py-1 rounded-full text-[11px] font-bold bg-slate-100 dark:bg-white/10 text-slate-700 dark:text-slate-200 hover:bg-slate-200 dark:hover:bg-white/20 flex items-center gap-1 cursor-pointer transition-colors"
							>
								<LocateFixed class="w-3 h-3" /> {isBn ? 'আমার GPS' : 'My GPS'}
							</button>
							<button
								type="button"
								onclick={() => (pinMode = 'pickup')}
								class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-colors {pinMode === 'pickup'
									? 'bg-[#00EB79] text-[#04110D]'
									: 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-white/15'}"
							>
								{isBn ? 'পিকআপ পিন' : 'Pickup Pin'}
							</button>
							<button
								type="button"
								onclick={() => (pinMode = 'dropoff')}
								class="px-3 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-colors {pinMode === 'dropoff'
									? 'bg-emerald-600 dark:bg-[#00EB79] text-white dark:text-[#04110D]'
									: 'bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-white/15'}"
							>
								{isBn ? 'গন্তব্য পিন' : 'Dropoff Pin'}
							</button>
						</div>
					{:else}
						<button
							type="button"
							onclick={() => syncActiveRide(false)}
							class="inline-flex items-center gap-1 text-[11px] font-bold text-[#00EB79] hover:underline cursor-pointer"
						>
							<RefreshCw class="w-3 h-3" /> লাইভ আপডেট
						</button>
					{/if}
				</CardHeader>
				<CardContent class="p-3 space-y-3">
					<LeafletMap
						center={mapCenter}
						zoom={13}
						{markers}
						{polyline}
						height="h-[280px] sm:h-[350px] lg:h-[440px]"
						onMapClick={handleMapClick}
					/>
					{#if !activeRide}
						<div class="px-1">
							<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400 mb-1.5">
								{isBn
									? `দ্রুত নির্বাচন করুন (${pinMode === 'pickup' ? 'পিকআপ' : 'গন্তব্য'}):`
									: `Quick pick (${pinMode}):`}
							</p>
							<div class="flex flex-wrap gap-1.5">
								{#each DHAKA_PRESETS as preset}
									<button
										type="button"
										onclick={() => applyPreset(preset)}
										class="px-2.5 py-1 rounded-full text-[11px] font-semibold bg-slate-100 dark:bg-white/5 hover:bg-[#00EB79]/20 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:hover:text-[#00EB79] border border-slate-200 dark:border-white/10 transition-colors cursor-pointer"
									>
										{isBn ? preset.label : preset.labelEn}
									</button>
								{/each}
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>

			<!-- Right: Active Ride Tracker OR Booking Form -->
			<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-white/10 shadow-xs">
				<CardContent class="p-6 space-y-5">
					{#if activeRide}
						<!-- ACTIVE RIDE LIVE CONSOLE -->
						<div class="space-y-4">
							<div class="flex items-center justify-between gap-2">
								<Badge class="bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] border-[#00EB79]/30 text-xs font-black px-3 py-1">
									{#if activeRide.status === 'requested'}
										<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
									{:else}
										<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
									{/if}
									{statusBadgeText(activeRide.status)}
								</Badge>
								<span class="text-xl font-black text-emerald-600 dark:text-[#00EB79] font-mono">
									{formatBDT(activeRide.total_fare)}
								</span>
							</div>

							<!-- 4-Step Progress -->
							<div class="grid grid-cols-4 gap-1.5 pt-1">
								{#each STATUS_STEPS.slice(0, 4) as step, idx}
									{@const active = stepIndex(activeRide.status) >= idx}
									<div class="space-y-1">
										<div
											class="h-1.5 rounded-full transition-all {active
												? 'bg-[#00EB79]'
												: 'bg-slate-200 dark:bg-white/10'}"
										></div>
										<p class="text-[10px] font-bold truncate {active ? 'text-emerald-600 dark:text-[#00EB79]' : 'text-slate-400'}">
											{step.label}
										</p>
									</div>
								{/each}
							</div>

							<!-- 4-Digit Safety Start PIN -->
							{#if activeRide.metadata?.start_pin && activeRide.status !== 'in_progress' && activeRide.status !== 'completed'}
								<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 flex items-center justify-between gap-3">
									<div>
										<p class="text-[11px] font-bold text-slate-600 flex items-center gap-1">
											<KeyRound class="w-3.5 h-3.5 text-[#00EB79]" />
											<span>৪-ডিজিট সেফটি স্টার্ট পিন</span>
										</p>
										<p class="text-[10px] text-slate-500 mt-0.5">
											গাড়িতে ওঠার সময় ড্রাইভারকে এই পিনটি বলুন
										</p>
									</div>
									<button
										type="button"
										onclick={() => activeRide?.metadata?.start_pin && copyPIN(activeRide.metadata.start_pin)}
										class="inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-[#00EB79] text-[#04110D] font-mono font-black text-lg tracking-[0.2em] cursor-pointer shadow-sm"
										title="কপি করুন"
									>
										<span>{activeRide.metadata.start_pin}</span>
										<Copy class="w-3.5 h-3.5" />
									</button>
								</div>
							{/if}

							<!-- Assigned Driver Card -->
							{#if activeRide.driver}
								<div class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 space-y-3">
									<div class="flex items-center justify-between gap-3">
										<div class="flex items-center gap-3">
											<div class="w-11 h-11 rounded-2xl bg-[#00EB79]/15 text-emerald-700 dark:text-[#00EB79] font-black flex items-center justify-center text-base">
												{(activeRide.driver.user?.full_name || 'D').charAt(0)}
											</div>
											<div>
												<p class="text-sm font-black text-slate-900 dark:text-white">
													{activeRide.driver.user?.full_name || 'KAZI ক্যাপ্টেন'}
												</p>
												<p class="text-[11px] text-slate-500 dark:text-slate-400 flex flex-wrap items-center gap-1.5">
													<span class="uppercase font-bold">{activeRide.driver.vehicle_type || activeRide.vehicle_type}</span>
													{#if activeRide.driver.vehicle_number}
														<span>• {activeRide.driver.vehicle_number}</span>
													{/if}
													{#if activeRide.driver.rating_avg && activeRide.driver.rating_avg > 0}
														<span class="inline-flex items-center gap-0.5 text-amber-500 font-bold">
															<Star class="w-3 h-3 fill-amber-400" />
															{activeRide.driver.rating_avg.toFixed(1)}
														</span>
													{:else}
														<span class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-[#00EB79] font-bold text-[10px]">
															<Star class="w-3 h-3 fill-emerald-400" />
															{isBn ? 'নতুন ক্যাপ্টেন' : 'New Captain'}
														</span>
													{/if}
													{#if driverDistanceKm !== null}
														<span class="text-emerald-600 dark:text-[#00EB79] font-semibold text-[10px]">
															• {driverDistanceKm} কিমি দূরে
														</span>
													{/if}
												</p>
											</div>
										</div>
										{#if activeRide.driver.user?.phone}
											<a
												href="tel:{activeRide.driver.user.phone}"
												class="inline-flex items-center gap-1.5 px-3 py-2 rounded-xl bg-[#00EB79] text-[#04110D] text-xs font-black shadow-xs hover:bg-[#00D16B] transition-colors"
											>
												<Phone class="w-3.5 h-3.5" /> {isBn ? 'কল' : 'Call'}
											</a>
										{/if}
									</div>
								</div>
							{:else}
								<div class="p-4 rounded-2xl bg-amber-50 dark:bg-amber-950/20 border border-amber-200/80 dark:border-amber-500/30 text-xs text-amber-700 dark:text-amber-300 flex items-center gap-3">
									<Loader2 class="w-5 h-5 animate-spin shrink-0 text-amber-500" />
									<div>
										<p class="font-bold">{isBn ? 'কাছাকাছি অনলাইন ড্রাইভারদের কাছে রিকোয়েস্ট পাঠানো হয়েছে' : 'Request sent to nearby online drivers'}</p>
										<p class="text-[11px] opacity-80 mt-0.5">
											{isBn ? 'যেকোনো ড্রাইভার গ্রহণ করার সাথে সাথে এখানে ড্রাইভারের নাম ও নম্বর দেখাবে।' : 'Once a driver accepts, driver details and real-time tracking will appear here.'}
										</p>
									</div>
								</div>
							{/if}

							<!-- Route Summary -->
							<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 space-y-2 text-xs">
								<div class="flex items-start gap-2">
									<span class="w-2.5 h-2.5 rounded-full bg-[#00EB79] mt-1 shrink-0"></span>
									<div>
										<p class="text-[10px] text-slate-500 dark:text-slate-400 font-bold">{isBn ? 'পিকআপ' : 'Pickup'}</p>
										<p class="font-semibold text-slate-900 dark:text-white">{activeRide.pickup_address || 'নির্ধারিত পিকআপ'}</p>
									</div>
								</div>
								<div class="flex items-start gap-2">
									<span class="w-2.5 h-2.5 rounded-full bg-rose-500 mt-1 shrink-0"></span>
									<div>
										<p class="text-[10px] text-slate-500 dark:text-slate-400 font-bold">{isBn ? 'গন্তব্য' : 'Dropoff'}</p>
										<p class="font-semibold text-slate-900 dark:text-white">{activeRide.dropoff_address || 'নির্ধারিত গন্তব্য'}</p>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-200 dark:border-white/10 flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
									<span>{isBn ? 'পেমেন্ট' : 'Payment'}: <b class="text-slate-800 dark:text-white">{paymentMethodLabel(activeRide.payment_method)}</b></span>
									{#if activeRide.distance_meters}
										<span>{isBn ? 'দূরত্ব' : 'Distance'}: <b>{(activeRide.distance_meters / 1000).toFixed(1)} {isBn ? 'কিমি' : 'km'}</b></span>
									{/if}
								</div>
							</div>

							<!-- Cancel Action -->
							{#if activeRide.status !== 'in_progress'}
								{#if !showCancelBox}
									<Button
										variant="outline"
										onclick={() => (showCancelBox = true)}
										class="w-full h-10 rounded-xl border-rose-500/30 text-rose-500 hover:bg-rose-500/10 text-xs font-bold cursor-pointer"
									>
										<XCircle class="w-4 h-4 mr-1.5" /> {isBn ? 'রাইড বাতিল করুন' : 'Cancel Ride'}
									</Button>
								{:else}
									<div class="p-3.5 rounded-2xl border border-rose-500/30 space-y-3 bg-rose-50/20 dark:bg-rose-950/20">
										<p class="text-xs font-bold text-slate-800 dark:text-white">{isBn ? 'রাইড বাতিলের কারণ নির্বাচন করুন:' : 'Select cancellation reason:'}</p>
										<div class="space-y-1.5">
											{#each CANCEL_REASONS as reason}
												<label class="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-300 cursor-pointer">
													<input
														type="radio"
														name="cancel-reason"
														value={reason}
														bind:group={cancelReason}
														class="text-rose-600 focus:ring-rose-500"
													/>
													<span>{reason}</span>
												</label>
											{/each}
										</div>
										<input
											bind:value={cancelReason}
											placeholder={isBn ? 'অথবা অন্য কোনো কারণ লিখুন' : 'Or enter custom reason'}
											class="w-full h-8 px-3 rounded-xl border border-slate-200 dark:border-white/10 text-xs bg-white dark:bg-[#04110D] text-slate-900 dark:text-white"
										/>
										<div class="flex gap-2 pt-1">
											<Button
												variant="outline"
												size="sm"
												onclick={() => (showCancelBox = false)}
												class="flex-1 rounded-xl text-xs cursor-pointer border-slate-200 dark:border-white/10 dark:text-white"
											>
												{isBn ? 'ফিরে যান' : 'Back'}
											</Button>
											<Button
												size="sm"
												onclick={cancelActiveRide}
												disabled={cancelling}
												class="flex-1 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
											>
												{cancelling ? (isBn ? 'বাতিল হচ্ছে...' : 'Cancelling...') : isBn ? 'নিশ্চিত বাতিল' : 'Confirm Cancel'}
											</Button>
										</div>
									</div>
								{/if}
							{/if}
						</div>
					{:else}
						<!-- NEW RIDE BOOKING FORM -->
						<div class="space-y-4">
							<div class="space-y-2.5">
								<div class="relative">
									<label for="ride-pickup" class="text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-1 uppercase tracking-wider">
										{isBn ? 'পিকআপ ঠিকানা' : 'Pickup location'}
									</label>
									<input
										id="ride-pickup"
										bind:value={pickupAddress}
										onfocus={() => (pinMode = 'pickup')}
										oninput={(e) => handlePickupInput(e.currentTarget.value)}
										onkeydown={(e) => {
											if (e.key === 'Enter') {
												e.preventDefault();
												if (pickupSuggestions.length > 0) {
													selectPickupSuggestion(pickupSuggestions[0]);
												}
											}
										}}
										placeholder={isBn ? 'পিকআপ ঠিকানা লিখুন (যেমন: ধানমন্ডি ২৭)' : 'Enter pickup location (e.g. Dhanmondi 27)'}
										class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#00EB79] transition-all"
									/>
									{#if pickupSuggestions.length > 0}
										<div class="absolute z-20 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-lg overflow-hidden max-h-48 overflow-y-auto">
											{#each pickupSuggestions as item}
												<button
													type="button"
													onclick={() => selectPickupSuggestion(item)}
													class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/5 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200"
												>
													<MapPin class="w-3.5 h-3.5 text-emerald-500 shrink-0" />
													<span class="truncate">{item.display_name}</span>
												</button>
											{/each}
										</div>
									{/if}
								</div>
								<div class="relative">
									<label for="ride-dropoff" class="text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-1 uppercase tracking-wider">
										{isBn ? 'গন্তব্যের ঠিকানা' : 'Dropoff destination'}
									</label>
									<input
										id="ride-dropoff"
										bind:value={dropoffAddress}
										onfocus={() => (pinMode = 'dropoff')}
										oninput={(e) => handleDropoffInput(e.currentTarget.value)}
										onkeydown={(e) => {
											if (e.key === 'Enter') {
												e.preventDefault();
												if (dropoffSuggestions.length > 0) {
													selectDropoffSuggestion(dropoffSuggestions[0]);
												}
											}
										}}
										placeholder={isBn ? 'গন্তব্যের ঠিকানা লিখুন (যেমন: গুলশান ১, বনানী ১১)' : 'Enter destination (e.g. Gulshan 1, Banani 11)'}
										class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-slate-900 dark:text-white placeholder:text-slate-400 dark:placeholder:text-slate-500 text-sm focus:outline-none focus:ring-2 focus:ring-[#00EB79] transition-all"
									/>
									{#if dropoffSuggestions.length > 0}
										<div class="absolute z-20 left-0 right-0 mt-1 bg-white dark:bg-[#091d16] border border-slate-200 dark:border-white/10 rounded-xl shadow-lg overflow-hidden max-h-48 overflow-y-auto">
											{#each dropoffSuggestions as item}
												<button
													type="button"
													onclick={() => selectDropoffSuggestion(item)}
													class="w-full px-3 py-2 text-left text-xs hover:bg-slate-50 dark:hover:bg-white/5 flex items-center gap-2 border-b border-slate-100 dark:border-white/5 last:border-none cursor-pointer text-slate-800 dark:text-slate-200"
												>
													<MapPin class="w-3.5 h-3.5 text-rose-500 shrink-0" />
													<span class="truncate">{item.display_name}</span>
												</button>
											{/each}
										</div>
									{/if}
								</div>
							</div>

							<!-- Vehicle Selector -->
							<div>
								<div class="flex items-center justify-between mb-2">
									<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
										{isBn ? 'যানবাহন নির্বাচন করুন' : 'Select ride class'}
									</p>
									<span class="text-[10px] font-semibold text-emerald-600 dark:text-[#00EB79]">
										{VEHICLES.find((v) => v.id === vehicleType)?.[isBn ? 'label' : 'labelEn'] || ''}
									</span>
								</div>
								<div class="grid grid-cols-2 gap-2 sm:gap-2.5">
									{#each VEHICLES as v}
										{@const isSelected = vehicleType === v.id}
										<button
											type="button"
											onclick={() => {
												vehicleType = v.id;
												getEstimate();
											}}
											class="group relative p-2.5 sm:p-3 rounded-2xl border text-left transition-all duration-200 cursor-pointer flex flex-col justify-between min-h-[76px] sm:min-h-[82px] {isSelected
												? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] shadow-sm ring-1 ring-emerald-500/40 dark:ring-[#00EB79]/40'
												: 'bg-white dark:bg-white/5 border-slate-200 dark:border-white/10 hover:border-slate-300 dark:hover:border-white/25 hover:bg-slate-50/80 dark:hover:bg-white/10'}"
										>
											<div class="flex items-center justify-between w-full mb-1">
												<v.icon class="w-5 h-5 transition-colors {isSelected ? 'text-emerald-600 dark:text-[#00EB79]' : 'text-slate-600 dark:text-slate-300 group-hover:text-slate-900 dark:group-hover:text-white'}" />
												{#if isSelected}
													<span class="w-2 h-2 rounded-full bg-emerald-500 dark:bg-[#00EB79] animate-pulse"></span>
												{/if}
											</div>
											<div class="min-w-0">
												<div class="text-xs sm:text-[13px] font-black leading-tight truncate {isSelected ? 'text-emerald-900 dark:text-[#00EB79]' : 'text-slate-800 dark:text-white group-hover:text-slate-950 dark:group-hover:text-white'}">
													{isBn ? v.label : v.labelEn}
												</div>
												<div class="text-[10px] sm:text-[11px] mt-0.5 leading-tight truncate {isSelected ? 'text-emerald-700 dark:text-[#8fb8a8] font-medium' : 'text-slate-500 dark:text-slate-400'}">
													{isBn ? v.desc : v.descEn}
												</div>
											</div>
										</button>
									{/each}
								</div>
							</div>

							<!-- Payment Method -->
							<div>
								<p class="text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-2">
									{isBn ? 'পেমেন্ট মেথড' : 'Payment method'}
								</p>
								<div class="grid grid-cols-3 gap-2">
									{#each PAYMENT_METHODS as pm}
										{@const isSelected = paymentMethod === pm.id}
										<button
											type="button"
											onclick={() => (paymentMethod = pm.id)}
											class="py-2.5 px-2 rounded-xl border text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer transition-all {isSelected
												? 'bg-emerald-500/10 dark:bg-[#00EB79]/15 border-emerald-500 dark:border-[#00EB79] text-emerald-800 dark:text-[#00EB79] shadow-xs ring-1 ring-emerald-500/30 dark:ring-[#00EB79]/30'
												: 'bg-white dark:bg-white/5 border-slate-200 dark:border-white/10 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-white/10 hover:text-slate-900 dark:hover:text-white'}"
										>
											<pm.icon class="w-3.5 h-3.5 shrink-0 {isSelected ? 'text-emerald-600 dark:text-[#00EB79]' : 'text-slate-500 dark:text-slate-400'}" />
											<span class="truncate">{isBn ? pm.label : pm.labelEn}</span>
										</button>
									{/each}
								</div>
							</div>

							<!-- Fare Estimate Card -->
							{#if estimate}
								<div class="p-4 rounded-2xl bg-[#00EB79]/10 border border-[#00EB79]/35 flex items-center justify-between gap-3">
									<div class="min-w-0">
										<p class="text-xs font-bold text-slate-800 dark:text-white">
											{isBn ? 'আনুমানিক ভাড়া' : 'Upfront Fare'}
										</p>
										<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1 mt-0.5 flex-wrap">
											<Clock class="w-3 h-3 shrink-0" />
											<span>{estimate.estimated_minutes} মি. · {(estimate.distance_km || 0).toFixed(1)} কিমি</span>
											{#if estimate.surge_multiplier > 1}
												<span class="text-amber-500 font-bold">· {estimate.surge_multiplier}x পিক</span>
											{/if}
										</p>
									</div>
									<div class="text-2xl font-black text-emerald-600 dark:text-[#00EB79] font-mono shrink-0">
										{formatBDT(estimate.total_fare)}
									</div>
								</div>
							{:else}
								{#if !pickup && !dropoff}
									<div class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200/80 dark:border-white/10 text-center space-y-1">
										<p class="text-xs font-bold text-slate-700 dark:text-slate-200 flex items-center justify-center gap-1.5">
											<MapPin class="w-3.5 h-3.5 text-emerald-500" />
											<span>{isBn ? 'পিকআপ ও গন্তব্য নির্ধারণ করুন' : 'Select Pickup & Destination'}</span>
										</p>
										<p class="text-[11px] text-slate-500 dark:text-slate-400">
											{isBn ? 'পিকআপ ও গন্তব্য উভয়টি নির্বাচন করার পর স্বচ্ছ অগ্রিম ভাড়া দেখতে পাবেন।' : 'Upfront fare will appear once both locations are chosen.'}
										</p>
									</div>
								{:else if pickup && !dropoff}
									<div class="p-3.5 rounded-2xl bg-amber-500/10 border border-amber-500/30 flex items-center gap-2.5 text-xs text-amber-800 dark:text-amber-300">
										<MapPin class="w-4 h-4 text-amber-500 shrink-0" />
										<span>{isBn ? 'পিকআপ নির্ধারিত হয়েছে। এবার কোথায় যাবেন (গন্তব্য) লিখুন।' : 'Pickup set. Now enter your dropoff destination.'}</span>
									</div>
								{:else if !pickup && dropoff}
									<div class="p-3.5 rounded-2xl bg-emerald-500/10 border border-emerald-500/30 flex items-center gap-2.5 text-xs text-emerald-800 dark:text-emerald-300">
										<MapPin class="w-4 h-4 text-emerald-500 shrink-0" />
										<span>{isBn ? 'গন্তব্য নির্ধারিত হয়েছে। কোথা থেকে উঠবেন (পিকআপ) নির্বাচন করুন।' : 'Destination set. Now set your pickup location.'}</span>
									</div>
								{/if}
							{/if}

							<div class="flex flex-col sm:flex-row gap-2 pt-1">
								{#if estimate}
									<Button
										variant="outline"
										onclick={getEstimate}
										disabled={estimating || booking}
										class="flex-1 h-11 rounded-2xl text-xs font-bold border-slate-200 dark:border-white/10 dark:text-white hover:bg-slate-100 dark:hover:bg-white/10 cursor-pointer"
									>
										{estimating ? (isBn ? 'হিসাব হচ্ছে...' : 'Calculating...') : isBn ? 'ভাড়া রিফ্রেশ' : 'Refresh Fare'}
									</Button>
								{/if}
								<Button
									onclick={requestRide}
									disabled={booking || !pickup || !dropoff || !estimate}
									class="flex-1 h-11 rounded-2xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-black cursor-pointer shadow-sm hover:shadow disabled:opacity-50 disabled:cursor-not-allowed"
								>
									{#if booking}
										{isBn ? 'বুকিং হচ্ছে...' : 'Booking...'}
									{:else if !pickup || !dropoff}
										{isBn ? 'পিকআপ ও গন্তব্য নির্ধারণ করুন' : 'Set Pickup & Destination'}
									{:else if estimating}
										{isBn ? 'ভাড়া হিসাব হচ্ছে...' : 'Calculating Fare...'}
									{:else}
										{isBn ? 'রাইড কনফার্ম করুন' : 'Confirm Ride'}
									{/if}
								</Button>
							</div>
						</div>
					{/if}
				</CardContent>
			</Card>
		</div>

		<!-- Expandable Trip History -->
		{#if showHistory && auth.isLoggedIn}
			<Card class="rounded-3xl border-slate-200/80 dark:border-white/10">
				<CardHeader class="pb-3 flex flex-row items-center justify-between">
					<CardTitle class="text-base font-black flex items-center gap-2">
						<History class="w-4 h-4 text-[#00EB79]" />
						<span>{isBn ? 'সাম্প্রতিক রাইড হিস্ট্রি' : 'Recent Ride History'}</span>
					</CardTitle>
					<button
						type="button"
						onclick={() => (showHistory = false)}
						class="text-xs font-bold text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-white cursor-pointer"
					>
						{isBn ? 'বন্ধ করুন ✕' : 'Close ✕'}
					</button>
				</CardHeader>
				<CardContent>
					{#if rideHistory.length === 0}
						<p class="text-xs text-slate-500 dark:text-slate-400 text-center py-6">{isBn ? 'এখনো কোনো রাইড হিস্ট্রি নেই।' : 'No ride history found.'}</p>
					{:else}
						<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
							{#each rideHistory as trip}
								<div class="p-4 rounded-2xl bg-slate-50 dark:bg-white/5 border border-slate-200 dark:border-white/10 flex items-center justify-between gap-3">
									<div class="min-w-0 space-y-1">
										<div class="flex items-center gap-2 flex-wrap">
											<Badge class="text-[10px] uppercase font-bold">{trip.vehicle_type}</Badge>
											<Badge
												class="text-[10px] font-bold {trip.status === 'completed'
													? 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30'
													: trip.status === 'cancelled'
														? 'bg-rose-50 dark:bg-rose-950/30 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-500/30'
														: 'bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30'}"
											>
												{statusLabelBn(trip.status)}
											</Badge>
											<span class="text-[10px] text-slate-500 dark:text-slate-400">
												{paymentMethodLabel(trip.payment_method)}
											</span>
										</div>
										<p class="text-xs font-bold text-slate-900 dark:text-white truncate">
											{trip.pickup_address || 'পিকআপ'} → {trip.dropoff_address || 'গন্তব্য'}
										</p>
										<p class="text-[11px] text-slate-500 dark:text-slate-400">
											{trip.driver?.user?.full_name ? `ড্রাইভার: ${trip.driver.user.full_name} · ` : ''}
											{new Date(trip.created_at).toLocaleString('bn-BD')}
										</p>
									</div>
									<div class="text-right shrink-0 space-y-1">
										<div class="text-sm font-black font-mono text-emerald-600 dark:text-[#00EB79]">{formatBDT(trip.total_fare)}</div>
										{#if trip.rating_by_rider}
											<div class="text-[11px] text-amber-500 font-bold flex items-center justify-end gap-0.5">
												<Star class="w-3 h-3 fill-amber-400" /> {trip.rating_by_rider}
											</div>
										{:else if trip.status === 'completed'}
											<button
												type="button"
												onclick={() => (completedToRate = trip)}
												class="text-[10px] font-bold text-emerald-600 dark:text-[#00EB79] hover:underline cursor-pointer"
											>
												{isBn ? 'রেটিং দিন' : 'Rate Ride'}
											</button>
										{/if}
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>
		{/if}
	</section>

	<!-- ================================================================= -->
	<!-- 4. "OUR CAR FLEET" — PILL SELECTOR + ALTERNATING SHOWCASE CARDS   -->
	<!--    (Screenshots 4, 5 & 6)                                         -->
	<!-- ================================================================= -->
	<section class="max-w-6xl mx-auto px-4 sm:px-6 py-12 space-y-6">
		<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
			{isBn ? 'আমাদের গাড়ি ও রাইড ফ্লিট' : 'Our car fleet'}
		</h2>

		<!-- Horizontal Fleet Pill Strip -->
		<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
			{#each FLEET_ITEMS as fleet}
				{@const selected = activeFleetPill === fleet.id}
				<button
					type="button"
					onclick={() => {
						activeFleetPill = fleet.id;
						scrollToElement(`fleet-card-${fleet.id}`);
					}}
					class="flex items-center gap-3 p-3.5 rounded-2xl border text-left transition-all cursor-pointer {selected
						? 'bg-emerald-50 dark:bg-[#00EB79]/12 border-[#00EB79] shadow-xs'
						: 'bg-white dark:bg-[#091d16] border-slate-200/80 dark:border-white/10 hover:border-emerald-300 dark:hover:border-[#00EB79]/40'}"
				>
					<div class="w-10 h-10 rounded-xl bg-slate-100 dark:bg-white/10 flex items-center justify-center shrink-0 overflow-hidden">
						<img src={fleet.image} alt={fleet.name} class="w-full h-full object-cover" />
					</div>
					<div class="min-w-0">
						<div class="text-xs sm:text-sm font-extrabold text-slate-900 dark:text-white truncate">
							{fleet.name}
						</div>
						<div class="text-[11px] text-slate-500 dark:text-[#8fb8a8] truncate">
							{fleet.pillSub}
						</div>
					</div>
				</button>
			{/each}
		</div>

		<!-- Alternating Left/Right Large Fleet Feature Cards -->
		<div class="space-y-6 pt-2">
			{#each FLEET_ITEMS as fleet, idx}
				{@const imageOnLeft = idx % 2 === 0}
				<article
					id="fleet-card-{fleet.id}"
					class="scroll-mt-24 rounded-[28px] bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 p-5 sm:p-8 shadow-xs hover:shadow-md transition-shadow"
				>
					<div class="grid grid-cols-1 md:grid-cols-12 gap-6 md:gap-10 items-center">
						<!-- Photo Column -->
						<div class="md:col-span-6 {imageOnLeft ? 'md:order-1' : 'md:order-2'}">
							<div class="rounded-2xl overflow-hidden aspect-[16/10] bg-slate-100 dark:bg-[#04110D]">
								<img
									src={fleet.image}
									alt={fleet.name}
									loading="lazy"
									class="w-full h-full object-cover object-center hover:scale-[1.03] transition-transform duration-500"
								/>
							</div>
						</div>

						<!-- Copy + CTA Column -->
						<div class="md:col-span-6 {imageOnLeft ? 'md:order-2 md:pl-4' : 'md:order-1 md:pr-4'} space-y-4">
							<h3 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
								{fleet.name}
							</h3>
							<p class="text-sm sm:text-[15px] text-slate-600 dark:text-[#9dc2b5] leading-relaxed max-w-md">
								{fleet.desc}
							</p>
							<div class="pt-1">
								<button
									type="button"
									onclick={() => selectAndBook(fleet.vehicle, fleet.name)}
									class="inline-flex items-center justify-center px-6 py-3 rounded-xl border border-slate-300 dark:border-white/20 bg-white dark:bg-white/5 hover:border-[#00EB79] hover:bg-[#00EB79] text-slate-900 dark:text-white hover:text-[#04110D] text-sm font-bold transition-all cursor-pointer shadow-2xs"
								>
									{fleet.cta}
								</button>
							</div>
						</div>
					</div>
				</article>
			{/each}
		</div>
	</section>

	<!-- ================================================================= -->
	<!-- 5. FREQUENTLY ASKED QUESTIONS ACCORDION (Screenshot 7)            -->
	<!-- ================================================================= -->
	<section class="max-w-6xl mx-auto px-4 sm:px-6 pt-6 pb-20 space-y-5">
		<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight">
			{isBn ? 'সাধারণ জিজ্ঞাসা' : 'Frequently asked questions'}
		</h2>

		<div
			class="rounded-3xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 divide-y divide-slate-200/80 dark:divide-white/10 overflow-hidden shadow-xs"
		>
			{#each FAQS as faq, i}
				{@const isOpen = openFaqIndex === i}
				<div>
					<button
						type="button"
						onclick={() => (openFaqIndex = isOpen ? null : i)}
						class="w-full px-6 py-5 flex items-center justify-between gap-4 text-left hover:bg-slate-50/70 dark:hover:bg-white/[0.03] transition-colors cursor-pointer"
					>
						<span class="text-sm sm:text-base font-bold text-slate-900 dark:text-white">
							{faq.q}
						</span>
						<ChevronDown
							class="w-5 h-5 text-slate-400 shrink-0 transition-transform duration-200 {isOpen ? 'rotate-180 text-[#00EB79]' : ''}"
						/>
					</button>
					{#if isOpen}
						<div class="px-6 pb-5 text-sm text-slate-600 dark:text-[#9dc2b5] leading-relaxed">
							{faq.a}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</section>
</div>

<style>
	@media (min-width: 768px) {
		.kazi-banner-wedge {
			clip-path: polygon(0 0, 84% 0, 100% 50%, 84% 100%, 0 100%);
		}
	}
</style>
