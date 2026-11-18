<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Search,
		Star,
		Clock,
		Plus,
		Minus,
		ShoppingBag,
		SlidersHorizontal,
		Sparkles,
		Flame,
		ShieldCheck,
		UtensilsCrossed,
		MapPin,
		Tag,
		Award,
		ChevronRight
	} from 'lucide-svelte';

	interface BrandMeta {
		id: string;
		title: string;
		titleEn: string;
		subtitle: string;
		tagline: string;
		logoType: 'mcdonalds' | 'kfc' | 'kacchi' | 'sultans' | 'chillox' | 'pizzahut' | 'burgerking' | 'dominos' | 'takeout' | 'secretrecipe' | 'cp' | 'bfc' | 'generic';
		bannerImage: string;
		gradient: string;
		rating: number;
		reviewsCount: string;
		avgDeliveryTime: string;
		offerText: string;
		keywords: string[];
	}

	const brandDirectory: Record<string, BrandMeta> = {
		'kacchi-bhai': {
			id: 'kacchi-bhai',
			title: 'কাচ্চি ভাই',
			titleEn: 'Kacchi Bhai',
			subtitle: 'খাঁটি বাসমতি কাচ্চি, শাহী মোরগ পোলাও, বিফ ভুনা ও স্পেশাল বোরহানি',
			tagline: 'শাহী স্বাদের ঐতিহ্য',
			logoType: 'kacchi',
			bannerImage: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-yellow-950 to-slate-900',
			rating: 4.9,
			reviewsCount: '২.৪k+',
			avgDeliveryTime: '২৫-৩৫ মিনিট',
			offerText: 'ফ্রি বোরহানি ও কম্বো ছাড়',
			keywords: ['kacchi', 'কাচ্চি', 'বিরিয়ানি', 'পোলাও', 'ভাই', 'bhai', 'খাসি', 'মোরগ', 'বোরহানি']
		},
		chillox: {
			id: 'chillox',
			title: 'চিলক্স',
			titleEn: 'Chillox Burgers',
			subtitle: 'রসালো জুসি বিফ প্যাটি, চিজ ব্লাস্ট, ক্রিস্পি চিকেন বার্গার ও নাগা উইংস',
			tagline: 'জুসি বার্গারের সেরা ঠিকানা',
			logoType: 'chillox',
			bannerImage: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-stone-950 to-neutral-900',
			rating: 4.8,
			reviewsCount: '৩.১k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: '১৫% ফ্ল্যাট ছাড়',
			keywords: ['chillox', 'চিলক্স', 'burger', 'বার্গার', 'beef', 'বিফ', 'উইংস', 'fries']
		},
		kfc: {
			id: 'kfc',
			title: 'কেএফসি',
			titleEn: 'KFC Bangladesh',
			subtitle: 'ফিঙ্গার লিকিন গুড সিক্রেট রেসিপির ক্রাঞ্চি হট অ্যান্ড ক্রিস্পি চিকেন',
			tagline: "It's Finger Lickin' Good",
			logoType: 'kfc',
			bannerImage: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-rose-950 to-slate-900',
			rating: 4.8,
			reviewsCount: '৫k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: 'স্পেশাল বাকেট ডিল',
			keywords: ['kfc', 'কেএফসি', 'chicken', 'চিকেন', 'zinger', 'জিঙ্গার', 'উইংস', 'ফ্রাই']
		},
		'sultans-dine': {
			id: 'sultans-dine',
			title: "সুলতান্স ডাইন",
			titleEn: "Sultan's Dine",
			subtitle: 'ঢাকাইয়া বিরিয়ানি প্রেমীদের প্রিয় নবাবী শাহী কাচ্চি, জালি কাবাব ও ফিরনি',
			tagline: 'রাজকীয় কাচ্চির স্বাদ',
			logoType: 'sultans',
			bannerImage: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-amber-950 to-slate-950',
			rating: 4.9,
			reviewsCount: '৪.২k+',
			avgDeliveryTime: '৩০-৪০ মিনিট',
			offerText: 'কম্বো প্ল্যাটার অফার',
			keywords: ['sultan', 'সুলতান', 'কাচ্চি', 'বিরিয়ানি', 'kabab', 'ফিরনি', 'dine']
		},
		'pizza-hut': {
			id: 'pizza-hut',
			title: 'পিজ্জা হাট',
			titleEn: 'Pizza Hut',
			subtitle: 'আমেরিকান প্যান পিজ্জা, চিজি স্টাফড ক্রাস্ট, গার্লিক ব্রেড ও পাস্তা',
			tagline: 'শেয়ার দ্য গুড টাইমস',
			logoType: 'pizzahut',
			bannerImage: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-orange-950 to-slate-900',
			rating: 4.7,
			reviewsCount: '১.৮k+',
			avgDeliveryTime: '২৫-৩৫ মিনিট',
			offerText: '১টি কিনলে ১টি ফ্রি অফার',
			keywords: ['pizza', 'hut', 'পিজ্জা', 'হাট', 'pasta', 'পাস্তা', 'ক্রাস্ট']
		},
		dominos: {
			id: 'dominos',
			title: "ডমিনোজ পিজ্জা",
			titleEn: "Domino's Pizza",
			subtitle: '৩০ মিনিটে গরম হট পিজ্জা ডেলিভারি, চিজি ডিপ ও চকো লাভার্স কেক',
			tagline: 'গরম গরম পিজ্জা দ্রুত ডেলিভারি',
			logoType: 'dominos',
			bannerImage: 'https://images.unsplash.com/photo-1534308983496-4fabb1a015ee?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-blue-950 via-slate-950 to-red-950',
			rating: 4.8,
			reviewsCount: '৩.৫k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: 'রেগুলার পিজ্জা কম্বো অফার',
			keywords: ['domino', 'ডমিনোজ', 'pizza', 'পিজ্জা', 'চিজ', 'গার্লিক']
		},
		'burger-king': {
			id: 'burger-king',
			title: 'বার্গার কিং',
			titleEn: 'Burger King',
			subtitle: 'ফ্লেম গ্রিলড সিগনেচার হপার, ক্রিস্পি চিকেন রয়্যাল ও গোল্ডেন ফ্রাইস',
			tagline: 'টেস্ট ইজ কিং',
			logoType: 'burgerking',
			bannerImage: 'https://images.unsplash.com/photo-1550547660-d9450f859349?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-orange-950 to-red-950',
			rating: 4.7,
			reviewsCount: '২.১k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: 'হপার মিল ডিল',
			keywords: ['burger', 'king', 'বার্গার', 'কিং', 'whopper', 'হপার', 'beef']
		},
		mcdonalds: {
			id: 'mcdonalds',
			title: "ম্যাকডোনাল্ডস",
			titleEn: "McDonald's",
			subtitle: 'ক্লাসিক বিগ ম্যাক, ম্যাকচিকেন, গোল্ডেন ক্রিস্পি ফ্রাইস ও নাগেটস',
			tagline: "I'm Lovin' It",
			logoType: 'mcdonalds',
			bannerImage: 'https://images.unsplash.com/photo-1552895638-f7fe08d2f7d5?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-amber-950 to-slate-900',
			rating: 4.8,
			reviewsCount: '৪.৮k+',
			avgDeliveryTime: '১৫-২৫ মিনিট',
			offerText: 'হ্যাপি মিল অফার',
			keywords: ['mcdonald', 'ম্যাকডোনাল্ডস', 'burger', 'বার্গার', 'nugget', 'fries']
		},
		takeout: {
			id: 'takeout',
			title: 'টেকআউট',
			titleEn: 'Takeout Burgers',
			subtitle: 'ঢাকাইয়া প্রিমিয়াম বিফ ও চিকেন বার্গারের অগ্রদূত ও চিজ সসের জাদু',
			tagline: 'প্রিমিয়াম টেস্ট বার্গার',
			logoType: 'takeout',
			bannerImage: 'https://images.unsplash.com/photo-1586190848861-99aa4a171e90?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-stone-950 via-amber-950 to-slate-900',
			rating: 4.7,
			reviewsCount: '১.৯k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: 'বিফ বার্গার কম্বো ২০% ছাড়',
			keywords: ['takeout', 'টেকআউট', 'burger', 'বার্গার', 'বিফ', 'beef']
		},
		'secret-recipe': {
			id: 'secret-recipe',
			title: 'সিক্রেট রেসিপি',
			titleEn: 'Secret Recipe',
			subtitle: 'আন্তর্জাতিক মানের গুরমেট কেক, পেস্ট্রি, টম ইয়াম স্যুপ ও কন্টিনেন্টাল মিলস',
			tagline: 'মিষ্টি মুহূর্তের সঙ্গী',
			logoType: 'secretrecipe',
			bannerImage: 'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-rose-950 via-red-950 to-slate-950',
			rating: 4.8,
			reviewsCount: '১.৫k+',
			avgDeliveryTime: '২৫-৩৫ মিনিট',
			offerText: 'কেক অর্ডারে বিশেষ ছাড়',
			keywords: ['secret', 'recipe', 'সিক্রেট', 'রেসিপি', 'cake', 'কেক', 'dessert']
		},
		'cp-five-star': {
			id: 'cp-five-star',
			title: 'সিপি ফাইভ স্টার',
			titleEn: 'CP Five Star',
			subtitle: 'হট অ্যান্ড স্পাইসি ফ্রাইড চিকেন, চিকেন রোল, ক্রিস্পি স্ট্রিপস ও উইংস',
			tagline: 'ক্রিস্পি অ্যান্ড ক্রাঞ্চি',
			logoType: 'cp',
			bannerImage: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-yellow-950 to-slate-900',
			rating: 4.6,
			reviewsCount: '১.২k+',
			avgDeliveryTime: '১৫-২৫ মিনিট',
			offerText: 'স্ন্যাকস ডিল অফার',
			keywords: ['cp', 'সিপি', 'chicken', 'চিকেন', 'fried', 'ফ্রাইড', 'wings']
		},
		bfc: {
			id: 'bfc',
			title: 'বিএফসি',
			titleEn: 'BFC (Best Fried Chicken)',
			subtitle: 'দেশীয় স্বাদের ঐতিহ্যবাহী স্পাইসি ফ্রাইড চিকেন, চিকেন ড্রামস্টিক ও বার্গার',
			tagline: 'বেস্ট ফ্রাইড চিকেন',
			logoType: 'bfc',
			bannerImage: 'https://images.unsplash.com/photo-1569058242253-92a9c755a0ec?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-slate-950 to-red-900',
			rating: 4.7,
			reviewsCount: '২.৩k+',
			avgDeliveryTime: '২০-৩০ মিনিট',
			offerText: 'কম্বো মিলে স্পেশাল ছাড়',
			keywords: ['bfc', 'বিএফসি', 'chicken', 'চিকেন', 'fried', 'ড্রামস্টিক', 'burger']
		}
	};

	const allBrandsList = Object.values(brandDirectory);

	interface BrandProduct {
		id: string;
		restaurantId: string;
		restaurantName: string;
		name: string;
		description: string;
		basePrice: number;
		discountPrice: number;
		imageUrl: string;
		foodType: string;
		spicyLevel: string;
		rating: number;
		prepTime: number;
		isSpecial?: boolean;
		distanceKm?: number;
		merchantLat?: number;
		merchantLng?: number;
		merchantAddress?: string;
	}

	let loading = $state(true);
	let allDishes = $state<BrandProduct[]>([]);
	let searchQuery = $state('');
	let sortBy = $state<'serial' | 'price_asc' | 'price_desc' | 'rating'>('serial');
	let filterFoodType = $state<'ALL' | 'HALAL' | 'VEG' | 'SPECIAL'>('ALL');

	let slug = $derived(page.params.slug || 'kacchi-bhai');
	let meta = $derived(
		brandDirectory[slug] || {
			id: slug,
			title: slug.split('-').map((s) => s.charAt(0).toUpperCase() + s.slice(1)).join(' '),
			titleEn: `${slug} Official`,
			subtitle: 'এই ব্র্যান্ডের সকল স্পেশাল খাবার ও মেনু কালেকশন',
			tagline: 'অফিশিয়াল ব্র্যান্ড কালেকশন',
			logoType: 'generic' as const,
			bannerImage: 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-violet-950 via-indigo-950 to-slate-900',
			rating: 4.8,
			reviewsCount: '১k+',
			avgDeliveryTime: '২০-৩৫ মিনিট',
			offerText: 'স্পেশাল ব্র্যান্ড অফার',
			keywords: [slug.toLowerCase()]
		}
	);

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	async function loadBrandDishes() {
		try {
			loading = true;
			const lat = userLocation.lat;
			const lng = userLocation.lng;
			const restRes = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&radius_km=25`);
			const dishes: BrandProduct[] = [];

			if (restRes.success && restRes.data) {
				const keywords = meta.keywords;
				const matchingRestaurants = restRes.data.filter((r) =>
					keywords.some((kw) =>
						(r.business_name || '').toLowerCase().includes(kw.toLowerCase()) ||
						(r.description || '').toLowerCase().includes(kw.toLowerCase())
					)
				);

				const targetRestaurants = matchingRestaurants.length > 0 ? matchingRestaurants : restRes.data;

				const menuPromises = targetRestaurants.map((r) =>
					api
						.get<any[]>(`/restaurants/${r.id}/menu`)
						.then((mRes) => {
							if (mRes.success && mRes.data) {
								mRes.data.forEach((cat) => {
									const items = cat.products || cat.items || [];
									items.forEach((it: any) => {
										const searchStr = `${it.name} ${it.description || ''} ${cat.name || ''} ${r.business_name || ''}`.toLowerCase();
										const matches = keywords.some((kw) => searchStr.includes(kw.toLowerCase()));
										if (matches || matchingRestaurants.some((mr) => mr.id === r.id)) {
											const basePrice = it.price ? Math.round(it.price / 100) : (it.base_price || 250);
											const discountPrice = it.compare_at_price ? Math.round(it.compare_at_price / 100) : (it.discount_price || 0);
											dishes.push({
												id: it.id,
												restaurantId: r.id,
												restaurantName: r.business_name || r.name,
												name: it.name,
												description: it.description || '',
												basePrice,
												discountPrice,
												imageUrl:
													(it.image_urls && it.image_urls[0]) ||
													it.image_url ||
													meta.bannerImage,
												foodType: it.food_type || 'HALAL',
												spicyLevel: it.spicy_level || 'MEDIUM',
												rating: r.rating_avg || r.rating || meta.rating,
												prepTime: r.prep_time_avg || r.avg_prep_time || 25,
												isSpecial: discountPrice > 0,
												distanceKm: r.distance_km,
												merchantLat: r.location?.lat,
												merchantLng: r.location?.lng,
												merchantAddress: r.full_address
											});
										}
									});
								});
							}
						})
						.catch(() => {})
				);
				await Promise.all(menuPromises);
			}

			// If fewer than 4 items found in live DB for this brand, supplement with rich curated dishes
			if (dishes.length < 4) {
				const curated = getCuratedBrandDishes(slug);
				curated.forEach((c) => {
					if (!dishes.some((d) => d.name === c.name)) {
						dishes.push(c);
					}
				});
			}

			allDishes = dishes;
		} catch (err) {
			console.error('Failed to load brand products:', err);
			toast.error('ব্র্যান্ড প্রোডাক্ট লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	function getCuratedBrandDishes(brandSlug: string): BrandProduct[] {
		switch (brandSlug) {
			case 'kacchi-bhai':
				return [
					{
						id: 'kb-1',
						restaurantId: 'b0000000-0000-0000-0000-000000000001',
						restaurantName: 'কাচ্চি ভাই - প্রধান আউটলেট',
						name: 'বাসমতি খাসির কাচ্চি বিরিয়ানি (স্পেশাল ১:১)',
						description: 'সুগন্ধি বাসমতি চাল, নরম রসালো খাসির মাংস, খাঁটি গাওয়া ঘি ও শাহী আলু।',
						basePrice: 350,
						discountPrice: 320,
						imageUrl: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.9,
						prepTime: 25,
						isSpecial: true
					},
					{
						id: 'kb-2',
						restaurantId: 'b0000000-0000-0000-0000-000000000001',
						restaurantName: 'কাচ্চি ভাই - প্রধান আউটলেট',
						name: 'কাচ্চি ভাই সুপার কম্বো (কাচ্চি + বোরহানি + ফিরনি)',
						description: '১ প্লেট বাসমতি কাচ্চি, এক গ্লাস স্পেশাল টক-মিষ্টি বোরহানি ও জাফরানি ফিরনি।',
						basePrice: 460,
						discountPrice: 410,
						imageUrl: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.9,
						prepTime: 25,
						isSpecial: true
					},
					{
						id: 'kb-3',
						restaurantId: 'b0000000-0000-0000-0000-000000000001',
						restaurantName: 'কাচ্চি ভাই - প্রধান আউটলেট',
						name: 'শাহী মোরগ পোলাও (দেশী মুরগি)',
						description: 'চিনিগুড়া চালের হালকা শাহী মশলার পোলাও সাথে দেশি মুরগির সুস্বাদু রোস্ট ও ডিম।',
						basePrice: 280,
						discountPrice: 260,
						imageUrl: 'https://images.unsplash.com/photo-1512058564366-18510be2db19?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.8,
						prepTime: 20
					},
					{
						id: 'kb-4',
						restaurantId: 'b0000000-0000-0000-0000-000000000001',
						restaurantName: 'কাচ্চি ভাই - প্রধান আউটলেট',
						name: 'শাহী বোরহানি (১ লিটার ফ্যামিলি প্যাক)',
						description: 'পুদিনা, ধনিয়া, বিট লবণ ও টক দইয়ের ঐতিহ্যবাহী শাহী রিফ্রেশিং বোরহানি।',
						basePrice: 190,
						discountPrice: 170,
						imageUrl: 'https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.9,
						prepTime: 10
					},
					{
						id: 'kb-5',
						restaurantId: 'b0000000-0000-0000-0000-000000000001',
						restaurantName: 'কাচ্চি ভাই - প্রধান আউটলেট',
						name: 'জাফরানি শাহী ফিরনি',
						description: 'ঘরোয়া দুধ ও সুগন্ধি চালের খাঁটি জাফরান যুক্ত মিষ্টি স্বাদের নবাবী ফিরনি।',
						basePrice: 85,
						discountPrice: 75,
						imageUrl: 'https://images.unsplash.com/photo-1509440159596-0249088772ff?w=800&auto=format&fit=crop&q=80',
						foodType: 'VEG',
						spicyLevel: 'NONE',
						rating: 4.8,
						prepTime: 10
					}
				];

			case 'chillox':
				return [
					{
						id: 'cx-1',
						restaurantId: 'b0000000-0000-0000-0000-000000000005',
						restaurantName: 'Chillox - আউটলেট',
						name: 'বিফ চিজ ব্লাস্টার বার্গার',
						description: 'স্মোকি গ্রিলড বিফ প্যাটি, ডাবল চেডার চিজ, ক্যারামেলাইজড অনিয়ন ও সিগনেচার সস।',
						basePrice: 340,
						discountPrice: 299,
						imageUrl: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 20,
						isSpecial: true
					},
					{
						id: 'cx-2',
						restaurantId: 'b0000000-0000-0000-0000-000000000005',
						restaurantName: 'Chillox - আউটলেট',
						name: 'নাগা বিফ বার্গার (এক্সট্রিম হট)',
						description: 'খাঁটি নাগা মরিচের ঝাল ফ্লেভার, রসালো বিফ প্যাটি ও ক্রিস্পি লেটুস কম্বিনেশন।',
						basePrice: 360,
						discountPrice: 320,
						imageUrl: 'https://images.unsplash.com/photo-1550547660-d9450f859349?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'EXTRA_HOT',
						rating: 4.7,
						prepTime: 20
					},
					{
						id: 'cx-3',
						restaurantId: 'b0000000-0000-0000-0000-000000000005',
						restaurantName: 'Chillox - আউটলেট',
						name: 'ক্রিস্পি চিকেন বার্গার উইথ চিজ',
						description: 'গোল্ডেন ক্রাঞ্চি চিকেন ফিলেট, গলানো চিজ স্লাইস ও ফ্রেশ হার্ব মেয়োনেজ।',
						basePrice: 280,
						discountPrice: 250,
						imageUrl: 'https://images.unsplash.com/photo-1625813506062-0aeb1d7a094b?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.8,
						prepTime: 18
					},
					{
						id: 'cx-4',
						restaurantId: 'b0000000-0000-0000-0000-000000000005',
						restaurantName: 'Chillox - আউটলেট',
						name: 'স্পাইসি নাগা উইংস (৬ পিস)',
						description: 'ডিপ ফ্রাইড ক্রিস্পি উইংস ডিপ করা আগুনের মতো ঝাল নাগা গ্লেজ সসে।',
						basePrice: 240,
						discountPrice: 210,
						imageUrl: 'https://images.unsplash.com/photo-1527477396000-e27163b481c2?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'HOT',
						rating: 4.7,
						prepTime: 15
					},
					{
						id: 'cx-5',
						restaurantId: 'b0000000-0000-0000-0000-000000000005',
						restaurantName: 'Chillox - আউটলেট',
						name: 'পটেটো ওয়েজেস উইথ গার্লিক সস',
						description: 'সিজনড ক্রিস্পি পটেটো ওয়েজেস এবং স্পেশাল ঘরোয়া গার্লিক ডিপিং সস।',
						basePrice: 160,
						discountPrice: 140,
						imageUrl: 'https://images.unsplash.com/photo-1573080496219-bb080dd4f877?w=800&auto=format&fit=crop&q=80',
						foodType: 'VEG',
						spicyLevel: 'MILD',
						rating: 4.6,
						prepTime: 12
					}
				];

			case 'kfc':
				return [
					{
						id: 'kfc-1',
						restaurantId: 'kfc-store-1',
						restaurantName: 'KFC Bangladesh',
						name: 'হট অ্যান্ড ক্রিস্পি চিকেন বাকেট (৮ পিস)',
						description: 'KFC-এর সিক্রেট রেসিপির ক্রাঞ্চি ও সুস্বাদু গোল্ডেন ফ্রাইড চিকেন বাকেট।',
						basePrice: 890,
						discountPrice: 799,
						imageUrl: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'HOT',
						rating: 4.9,
						prepTime: 25,
						isSpecial: true
					},
					{
						id: 'kfc-2',
						restaurantId: 'kfc-store-1',
						restaurantName: 'KFC Bangladesh',
						name: 'ক্লাসিক জিঙ্গার বার্গার মিল',
						description: 'হট অ্যান্ড ক্রিস্পি চিকেন ফিলেট বার্গার সাথে রেগুলার ফ্রাইস ও কোল্ড ড্রিংক।',
						basePrice: 420,
						discountPrice: 380,
						imageUrl: 'https://images.unsplash.com/photo-1550547660-d9450f859349?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 18
					},
					{
						id: 'kfc-3',
						restaurantId: 'kfc-store-1',
						restaurantName: 'KFC Bangladesh',
						name: 'চিকেন পপকর্ন (লার্জ সাইজ)',
						description: 'বাইটস সাইজ ক্রিস্পি চিকেন নাগেটস, পারফেক্ট অন-দ্য-গো ইভনিং স্ন্যাকস।',
						basePrice: 280,
						discountPrice: 250,
						imageUrl: 'https://images.unsplash.com/photo-1562967914-608f82629710?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.7,
						prepTime: 15
					}
				];

			case 'dominos':
				return [
					{
						id: 'dom-1',
						restaurantId: 'dom-store-1',
						restaurantName: "Domino's Pizza",
						name: 'চিকেন পেপারোনি ফেস্ট পিজ্জা (১০ ইঞ্চি)',
						description: 'মোৎজারেলা চিজ ক্রাস্ট, ইতালিয়ান হার্বস সস ও চিকেন পেপারোনি স্লাইস।',
						basePrice: 650,
						discountPrice: 580,
						imageUrl: 'https://images.unsplash.com/photo-1534308983496-4fabb1a015ee?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 22,
						isSpecial: true
					},
					{
						id: 'dom-2',
						restaurantId: 'dom-store-1',
						restaurantName: "Domino's Pizza",
						name: 'বারবিকিউ চিকেন পিজ্জা উইথ চিজ বাস্ট',
						description: 'স্মোকি চিকেন কিউবস, অনিয়ন, ক্যাপসিকাম এবং অতিরিক্ত গলানো চিজ বাস্ট।',
						basePrice: 720,
						discountPrice: 650,
						imageUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.7,
						prepTime: 25
					},
					{
						id: 'dom-3',
						restaurantId: 'dom-store-1',
						restaurantName: "Domino's Pizza",
						name: 'গার্লিক ব্রেডস্টিকস উইথ চিজি ডিপ',
						description: 'ওভেন বেকড মাখন ও রসুনের সুবাসিত ব্রেড সাথে গরম চিজি ডিপিং সস।',
						basePrice: 220,
						discountPrice: 195,
						imageUrl: 'https://images.unsplash.com/photo-1573080496219-bb080dd4f877?w=800&auto=format&fit=crop&q=80',
						foodType: 'VEG',
						spicyLevel: 'NONE',
						rating: 4.8,
						prepTime: 15
					}
				];

			case 'sultans-dine':
				return [
					{
						id: 'sd-1',
						restaurantId: 'sd-store-1',
						restaurantName: "Sultan's Dine",
						name: "সুলতান্স শাহী খাসির কাচ্চি (১:১)",
						description: 'গাওয়া ঘি ও শাহী মসলায় প্রস্তুত নবাবী কাচ্চি, জালি কাবাব ও আলু।',
						basePrice: 380,
						discountPrice: 350,
						imageUrl: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.9,
						prepTime: 30,
						isSpecial: true
					},
					{
						id: 'sd-2',
						restaurantId: 'sd-store-1',
						restaurantName: "Sultan's Dine",
						name: 'নবাবী জালি কাবাব (২ পিস)',
						description: 'খাঁটি বিফ কিমা ও ডিমের জালি আবরণে মচমচে শাহী জালি কাবাব।',
						basePrice: 120,
						discountPrice: 100,
						imageUrl: 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 15
					}
				];

			case 'pizza-hut':
				return [
					{
						id: 'ph-1',
						restaurantId: 'ph-store-1',
						restaurantName: 'Pizza Hut',
						name: 'সুপার সুপ্রিম আমেরিকান প্যান পিজ্জা',
						description: 'বিফ পেপারোনি, চিকেন, মাশরুম, ব্ল্যাক অলিভ ও অতিরিক্ত চিজি ক্রাস্ট।',
						basePrice: 850,
						discountPrice: 750,
						imageUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 25,
						isSpecial: true
					},
					{
						id: 'ph-2',
						restaurantId: 'ph-store-1',
						restaurantName: 'Pizza Hut',
						name: 'স্পাইসি চিকেন পাস্তা উইথ মোৎজারেলা',
						description: 'ওভেন বেকড পাস্তা রিচ ক্রিমি হোয়াইট সস ও চিজি চিকেন টপিং।',
						basePrice: 380,
						discountPrice: 340,
						imageUrl: 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=800&auto=format&fit=crop&q=80',
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.7,
						prepTime: 20
					}
				];

			default:
				return [
					{
						id: `${brandSlug}-1`,
						restaurantId: 'generic-store-1',
						restaurantName: `${meta.title} আউটলেট`,
						name: `${meta.title} সিগনেচার স্পেশাল প্ল্যাট ১`,
						description: 'ব্র্যান্ডের নিজস্ব সিক্রেট রেসিপিতে তৈরি জনপ্রিয় সুস্বাদু ডিশ।',
						basePrice: 320,
						discountPrice: 280,
						imageUrl: meta.bannerImage,
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.8,
						prepTime: 22,
						isSpecial: true
					},
					{
						id: `${brandSlug}-2`,
						restaurantId: 'generic-store-1',
						restaurantName: `${meta.title} আউটলেট`,
						name: `${meta.title} ফ্যামিলি কম্বো মিল`,
						description: 'জনপ্রিয় মেনু আইটেম, ক্রিস্পি সাইডস ও রিফ্রেশিং ড্রিংকস কম্বিনেশন।',
						basePrice: 480,
						discountPrice: 420,
						imageUrl: meta.bannerImage,
						foodType: 'HALAL',
						spicyLevel: 'MILD',
						rating: 4.7,
						prepTime: 25,
						isSpecial: true
					},
					{
						id: `${brandSlug}-3`,
						restaurantId: 'generic-store-1',
						restaurantName: `${meta.title} আউটলেট`,
						name: `${meta.title} ক্রাঞ্চি স্ন্যাকস বাস্কেট`,
						description: 'গরম গরম স্পেশাল ডিপিং সস সহ ফ্রেশ ও মচমচে স্ন্যাকস প্ল্যাটার।',
						basePrice: 210,
						discountPrice: 190,
						imageUrl: meta.bannerImage,
						foodType: 'HALAL',
						spicyLevel: 'MEDIUM',
						rating: 4.6,
						prepTime: 18
					}
				];
		}
	}

	// Filtered & Sorted Dishes
	let processedDishes = $derived.by(() => {
		let list = [...allDishes];

		// Filter by search query
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(d) =>
					d.name.toLowerCase().includes(q) ||
					d.description.toLowerCase().includes(q) ||
					d.restaurantName.toLowerCase().includes(q)
			);
		}

		// Filter by food type
		if (filterFoodType === 'HALAL') {
			list = list.filter((d) => d.foodType === 'HALAL');
		} else if (filterFoodType === 'VEG') {
			list = list.filter((d) => d.foodType === 'VEG');
		} else if (filterFoodType === 'SPECIAL') {
			list = list.filter((d) => d.isSpecial || d.discountPrice > 0);
		}

		// Sorting
		if (sortBy === 'price_asc') {
			list.sort((a, b) => {
				const pa = a.discountPrice > 0 ? a.discountPrice : a.basePrice;
				const pb = b.discountPrice > 0 ? b.discountPrice : b.basePrice;
				return pa - pb;
			});
		} else if (sortBy === 'price_desc') {
			list.sort((a, b) => {
				const pa = a.discountPrice > 0 ? a.discountPrice : a.basePrice;
				const pb = b.discountPrice > 0 ? b.discountPrice : b.basePrice;
				return pb - pa;
			});
		} else if (sortBy === 'rating') {
			list.sort((a, b) => b.rating - a.rating);
		}

		return list;
	});

	let uniqueOutletsCount = $derived.by(() => {
		const set = new Set(processedDishes.map((d) => d.restaurantId));
		return Math.max(set.size, 1);
	});

	function handleAddToCart(dish: BrandProduct) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{ id: dish.id, name: dish.name, price },
			1,
			[]
		);

		if (added) {
			toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`);
		}
	}

	function getCartItemQuantity(dishId: string): number {
		const item = cart.items.find((i) => i.menuItemId === dishId);
		return item ? item.quantity : 0;
	}

	function updateCartQuantity(dishId: string, delta: number) {
		const item = cart.items.find((i) => i.menuItemId === dishId);
		if (item) {
			cart.updateQuantity(item.id, delta);
		}
	}

	onMount(() => {
		loadBrandDishes();
	});

	// Reactively reload if route slug changes
	$effect(() => {
		if (slug) {
			loadBrandDishes();
		}
	});
</script>

<svelte:head>
	<title>{meta.title} ({meta.titleEn}) | সকল ফুড প্রোডাক্ট | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-6 pb-36 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-5">
	<!-- Top Navigation Header -->
	<div class="flex items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<span>{meta.title}</span>
					</h1>
					<Badge class="bg-violet-50 text-[#00EB79] border-violet-200 text-[11px] font-bold">
						{meta.titleEn}
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
					<MapPin class="w-3.5 h-3.5 text-rose-500" />
					<span>ডেলিভারি লোকেশন: {userLocation.areaName || 'আপনার এলাকা'}</span>
				</p>
			</div>
		</div>

		<!-- Direct Link to Cart if items present -->
		{#if cart.totalCount > 0}
			<a href="/cart">
				<Button class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2 cursor-pointer">
					<ShoppingBag class="w-4 h-4" />
					<span>কার্ট ({toBengaliNum(cart.totalCount)})</span>
				</Button>
			</a>
		{/if}
	</div>

	<!-- Brand Hero Banner with Authentic Branding & Badges -->
	<div class="bg-gradient-to-r {meta.gradient} text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden">
		<!-- Subtle ambient glow -->
		<div class="absolute -right-20 -bottom-20 w-80 h-80 rounded-full bg-white/5 blur-3xl pointer-events-none"></div>

		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div class="space-y-3.5 max-w-2xl">
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white/10 backdrop-blur-md text-amber-300 text-xs font-bold border border-white/15">
					<Award class="w-3.5 h-3.5 text-amber-400" />
					<span>অফিশিয়াল ব্র্যান্ড শপ ও ফ্রেশ ফুড পার্টনার</span>
				</div>

				<div class="flex items-center gap-3.5">
					<!-- Brand Authentic Circle Logo -->
					<div class="w-14 h-14 sm:w-16 sm:h-16 rounded-full overflow-hidden border-2 border-white/30 shadow-lg shrink-0 flex items-center justify-center bg-white dark:bg-slate-900">
						{#if meta.logoType === 'mcdonalds'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#DA291C] p-2">
								<path d="M22 80V50c0-12 7-22 18-22 10 0 16 8 18 18 2-10 8-18 18-18 11 0 18 10 18 22v30h-7V50c0-9-5-16-13-16s-13 7-13 16v30h-6V50c0-9-5-16-13-16s-13 7-13 16v30h-7z" fill="#FFC72C"/>
							</svg>
						{:else if meta.logoType === 'kfc'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#A3080C] p-0.5">
								<circle cx="50" cy="50" r="48" fill="#A3080C"/>
								<rect x="26" y="2" width="15" height="96" fill="white"/>
								<rect x="59" y="2" width="15" height="96" fill="white"/>
								<circle cx="50" cy="50" r="26" fill="white"/>
								<text x="50" y="57" font-family="Arial, sans-serif" font-weight="900" font-size="18" fill="#A3080C" text-anchor="middle">KFC</text>
							</svg>
						{:else if meta.logoType === 'kacchi'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#181510] p-1">
								<circle cx="50" cy="50" r="44" fill="#241B10" stroke="#D4AF37" stroke-width="2"/>
								<text x="50" y="44" font-family="'Hind Siliguri', sans-serif" font-weight="900" font-size="12" fill="#D4AF37" text-anchor="middle">কাচ্চি ভাই</text>
								<text x="50" y="62" font-family="Arial, sans-serif" font-weight="800" font-size="7.5" fill="#F5DEB3" text-anchor="middle">KACCHI BHAI</text>
							</svg>
						{:else if meta.logoType === 'sultans'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#3D0A13] p-1">
								<circle cx="50" cy="50" r="44" fill="#58081A" stroke="#E6C280" stroke-width="2"/>
								<text x="50" y="44" font-family="'Hind Siliguri', sans-serif" font-weight="900" font-size="10.5" fill="#E6C280" text-anchor="middle">সুলতান্স ডাইন</text>
								<text x="50" y="62" font-family="Arial, sans-serif" font-weight="800" font-size="7" fill="#FFF8E7" text-anchor="middle">SULTAN'S DINE</text>
							</svg>
						{:else if meta.logoType === 'chillox'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-black p-1">
								<circle cx="50" cy="50" r="44" fill="#141414" stroke="#FFD200" stroke-width="2"/>
								<text x="50" y="56" font-family="Impact, Arial, sans-serif" font-weight="900" font-size="14" fill="#FFD200" text-anchor="middle">CHILLOX</text>
							</svg>
						{:else if meta.logoType === 'pizzahut'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#EE3124] p-1">
								<circle cx="50" cy="50" r="44" fill="#EE3124"/>
								<path d="M20 50 Q50 34 80 50 L75 60 Q50 48 25 60 Z" fill="#FFC836"/>
								<text x="50" y="75" font-family="Arial, sans-serif" font-weight="900" font-size="11" fill="white" text-anchor="middle">PIZZA HUT</text>
							</svg>
						{:else if meta.logoType === 'burgerking'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#005A9C] p-1">
								<circle cx="50" cy="50" r="44" fill="#D62300"/>
								<ellipse cx="50" cy="36" rx="30" ry="11" fill="#FBB034"/>
								<ellipse cx="50" cy="64" rx="30" ry="11" fill="#FBB034"/>
								<text x="50" y="53" font-family="Arial, sans-serif" font-weight="900" font-size="10" fill="white" text-anchor="middle">BURGER KING</text>
							</svg>
						{:else if meta.logoType === 'dominos'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#006491] p-1">
								<g transform="translate(30, 24) rotate(45)">
									<rect x="0" y="0" width="22" height="22" rx="4" fill="#E31837"/>
									<circle cx="11" cy="11" r="3.5" fill="white"/>
									<rect x="25" y="0" width="22" height="22" rx="4" fill="#006491"/>
									<circle cx="31" cy="6" r="3.5" fill="white"/>
									<circle cx="41" cy="16" r="3.5" fill="white"/>
								</g>
							</svg>
						{:else if meta.logoType === 'takeout'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#2B1B17] p-1">
								<circle cx="50" cy="44" fill="#3D2B1F" stroke="#E5A65E" stroke-width="2"/>
								<text x="50" y="55" font-family="Arial, sans-serif" font-weight="900" font-size="13" fill="#E5A65E" text-anchor="middle">TAKEOUT</text>
							</svg>
						{:else if meta.logoType === 'secretrecipe'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#C8102E] p-1">
								<text x="50" y="44" font-family="Arial, sans-serif" font-weight="900" font-size="10.5" fill="white" text-anchor="middle">Secret</text>
								<text x="50" y="60" font-family="Arial, sans-serif" font-weight="900" font-size="10.5" fill="white" text-anchor="middle">Recipe</text>
							</svg>
						{:else if meta.logoType === 'cp'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#E51B24] p-1">
								<circle cx="50" cy="50" r="40" fill="#FEE300"/>
								<text x="50" y="58" font-family="Arial, sans-serif" font-weight="900" font-size="22" fill="#E51B24" text-anchor="middle">CP</text>
							</svg>
						{:else if meta.logoType === 'bfc'}
							<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#ED1C24] p-1">
								<circle cx="50" cy="50" r="44" fill="#ED1C24"/>
								<text x="50" y="57" font-family="Arial, sans-serif" font-weight="900" font-size="22" fill="white" text-anchor="middle">BFC</text>
							</svg>
						{:else}
							<div class="w-full h-full bg-[#00EB79] flex items-center justify-center font-black text-[#04110D] text-lg">
								{meta.title.slice(0, 2)}
							</div>
						{/if}
					</div>

					<div>
						<h2 class="text-2xl sm:text-3xl font-black leading-tight text-white">
							{meta.title}
						</h2>
						<p class="text-xs text-amber-300 font-semibold">{meta.tagline}</p>
					</div>
				</div>

				<p class="text-xs sm:text-sm text-slate-300 leading-relaxed">
					{meta.subtitle}
				</p>

				<!-- Stats Pills -->
				<div class="flex flex-wrap items-center gap-2.5 pt-1 text-xs">
					<div class="px-3 py-1.5 rounded-xl bg-white/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<UtensilsCrossed class="w-3.5 h-3.5 text-amber-400" />
						<span>মোট {toBengaliNum(processedDishes.length)} টি আইটেম</span>
					</div>
					<div class="px-3 py-1.5 rounded-xl bg-white/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<Star class="w-3.5 h-3.5 text-amber-400 fill-amber-400" />
						<span>{meta.rating} ({meta.reviewsCount})</span>
					</div>
					<div class="px-3 py-1.5 rounded-xl bg-white/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<Clock class="w-3.5 h-3.5 text-emerald-400" />
						<span>গড় ডেলিভারি: {meta.avgDeliveryTime}</span>
					</div>
					<div class="px-3 py-1.5 rounded-xl bg-amber-400/20 backdrop-blur-md font-bold text-amber-300 border border-amber-400/30 flex items-center gap-1.5">
						<Sparkles class="w-3.5 h-3.5" />
						<span>{meta.offerText}</span>
					</div>
				</div>
			</div>

			<!-- Image Preview Thumbnail -->
			<div class="hidden md:block shrink-0">
				<div class="w-52 h-40 rounded-2xl overflow-hidden border border-white/20 shadow-2xl relative group">
					<img
						src={meta.bannerImage}
						alt={meta.title}
						class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
					/>
					<div class="absolute inset-0 bg-gradient-to-t from-slate-950/85 via-transparent to-transparent"></div>
					<div class="absolute bottom-2.5 left-2.5 text-[11px] font-bold text-amber-300 flex items-center gap-1">
						<ShieldCheck class="w-3.5 h-3.5 text-emerald-400" />
						<span>১০০% অথেনটিক স্বাদ</span>
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- Other Top Brands Strip for Instant Switch -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl p-3 border border-slate-200/80 dark:border-slate-800 shadow-2xs">
		<div class="flex items-center justify-between mb-2 px-1">
			<span class="text-xs font-bold text-slate-600 dark:text-slate-300 flex items-center gap-1.5">
				<Flame class="w-3.5 h-3.5 text-[#00EB79]" />
				<span>অন্যান্য জনপ্রিয় ব্র্যান্ড দেখুন:</span>
			</span>
			<a href="/" class="text-[11px] text-[#00EB79] font-semibold hover:underline">সকল ব্র্যান্ড →</a>
		</div>
		<div class="flex items-center gap-2 overflow-x-auto no-scrollbar scrollbar-none py-1">
			{#each allBrandsList as b}
				<a
					href="/brand/{b.id}"
					class="flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs font-bold transition-all shrink-0 border {b.id === slug
						? 'bg-violet-50 dark:bg-violet-950/40 text-[#00EB79] border-violet-300 dark:border-violet-700 shadow-xs ring-1 ring-violet-400/30'
						: 'bg-slate-50 dark:bg-slate-800/80 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					<span>{b.title}</span>
				</a>
			{/each}
		</div>
	</div>

	<!-- Controls Bar: Search & Sorting Filters -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 border border-slate-200/80 dark:border-slate-800 shadow-2xs space-y-3">
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- In-Brand Search -->
			<div class="relative flex-1 max-w-md">
				<Search class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 dark:text-slate-500" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder="{meta.title}-এর খাবার বা আইটেম খুঁজুন..."
					class="w-full pl-10 pr-4 py-2 text-xs rounded-xl border border-slate-200 dark:border-slate-700 focus:outline-none focus:border-[#00EB79] focus:ring-2 focus:ring-[#00EB79]/20 transition-all text-slate-900 dark:text-white bg-slate-50/50 dark:bg-slate-800"
				/>
			</div>

			<!-- Sorting Tabs -->
			<div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar">
				<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 shrink-0 mr-1 flex items-center gap-1">
					<SlidersHorizontal class="w-3 h-3" />
					<span>সর্টিং:</span>
				</span>

				<button
					onclick={() => (sortBy = 'serial')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'serial'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					সিরিয়াল অনুযায়ী
				</button>

				<button
					onclick={() => (sortBy = 'price_asc')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'price_asc'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					দাম: কম থেকে বেশি
				</button>

				<button
					onclick={() => (sortBy = 'price_desc')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'price_desc'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					দাম: বেশি থেকে কম
				</button>

				<button
					onclick={() => (sortBy = 'rating')}
					class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all whitespace-nowrap cursor-pointer border {sortBy === 'rating'
						? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
						: 'bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-700'}"
				>
					সেরা রেটিং
				</button>
			</div>
		</div>

		<!-- Secondary Category Filter Badges -->
		<div class="flex items-center gap-2 pt-1 border-t border-slate-100 dark:border-slate-800 overflow-x-auto no-scrollbar">
			<span class="text-[11px] font-bold text-slate-400 dark:text-slate-500 shrink-0">ফিল্টার:</span>
			<button
				onclick={() => (filterFoodType = 'ALL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'ALL'
					? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'}"
			>
				সকল আইটেম
			</button>
			<button
				onclick={() => (filterFoodType = 'SPECIAL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'SPECIAL'
					? 'bg-amber-500 text-white'
					: 'bg-amber-50 dark:bg-amber-950/30 text-amber-700 dark:text-amber-400 border border-amber-200 dark:border-amber-800 hover:bg-amber-100'}"
			>
				স্পেশাল অফার
			</button>
			<button
				onclick={() => (filterFoodType = 'HALAL')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'HALAL'
					? 'bg-emerald-600 text-white'
					: 'bg-emerald-50 dark:bg-emerald-950/30 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800 hover:bg-emerald-100'}"
			>
				১০০% হালাল
			</button>
			<button
				onclick={() => (filterFoodType = 'VEG')}
				class="px-2.5 py-1 rounded-lg text-[11px] font-bold cursor-pointer transition-all {filterFoodType === 'VEG'
					? 'bg-emerald-600 text-white'
					: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'}"
			>
				ভেজ ও সাইডস
			</button>
		</div>
	</div>

	<!-- Product Cards Grid -->
	{#if loading}
		<div class="py-24 text-center space-y-3">
			<div class="w-8 h-8 border-3 border-[#00EB79] border-t-transparent rounded-full animate-spin mx-auto"></div>
			<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">{meta.title}-এর প্রোডাক্টসমূহ লোড হচ্ছে...</p>
		</div>
	{:else if processedDishes.length > 0}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-5">
			{#each processedDishes as dish, idx}
				{@const finalPrice = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
				{@const cartQty = getCartItemQuantity(dish.id)}
				{@const dishEta = getDeliveryEstimate({
					distanceKm: dish.distanceKm,
					merchantLat: dish.merchantLat,
					merchantLng: dish.merchantLng,
					userLat: userLocation.lat,
					userLng: userLocation.lng,
					prepTimeMin: dish.prepTime
				})}

				<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 hover:border-[#00EB79]/40 hover:shadow-md transition-all duration-200 overflow-hidden flex flex-col justify-between group">
					<!-- Top Image Container with Serial & Offer Badges -->
					<div>
						<div class="relative aspect-4/3 overflow-hidden bg-slate-100 dark:bg-slate-800">
							<img
								src={dish.imageUrl}
								alt={dish.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-slate-950/65 via-transparent to-transparent"></div>

							<!-- Serial Badge (#১, #২, ...) -->
							<div class="absolute top-2.5 left-2.5 z-10">
								<div class="px-2.5 py-1 rounded-xl bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-xs font-black tracking-wide shadow-md flex items-center gap-1">
									<span class="text-[10px] text-amber-300/80">#</span>
									<span>{toBengaliNum(idx + 1)}</span>
								</div>
							</div>

							<!-- Badges on Top Right -->
							<div class="absolute top-2.5 right-2.5 z-10 flex items-center gap-1.5">
								{#if dish.discountPrice > 0}
									<div class="px-2 py-0.5 rounded-lg bg-rose-600 text-white text-[10px] font-bold shadow-xs">
										ছাড়
									</div>
								{/if}
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-cyan-300 text-[10px] font-bold border border-cyan-400/30 flex items-center gap-1">
									<MapPin class="w-3 h-3" />
									<span>{dishEta.distanceText}</span>
								</div>
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-emerald-400 text-[10px] font-bold border border-emerald-400/30 flex items-center gap-1">
									<Clock class="w-3 h-3" />
									<span>{dishEta.etaShortText}</span>
								</div>
							</div>

							<!-- Outlet & Rating Overlay at Bottom of Image -->
							<div class="absolute bottom-2.5 inset-x-2.5 text-white flex items-center justify-between">
								<a
									href="/restaurants/{dish.restaurantId}"
									class="text-[11px] font-bold text-white/95 hover:text-amber-300 transition-colors truncate flex items-center gap-1 bg-black/50 backdrop-blur-xs px-2 py-0.5 rounded-md"
								>
									<span>{dish.restaurantName}</span>
									<span class="text-amber-300">→</span>
								</a>

								<div class="flex items-center gap-1 bg-black/50 backdrop-blur-xs px-1.5 py-0.5 rounded-md text-[10px] font-bold text-amber-400 shrink-0">
									<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
									<span>{dish.rating}</span>
								</div>
							</div>
						</div>

						<!-- Content Details -->
						<div class="p-3.5 space-y-2">
							<div class="flex items-start justify-between gap-2">
								<h3 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79] transition-colors leading-snug line-clamp-1">
									{dish.name}
								</h3>
							</div>

							<p class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2 leading-relaxed">
								{dish.description}
							</p>
							<div class="flex flex-wrap items-center gap-1.5 pt-1">
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[10px] font-bold">
									<MapPin class="w-3 h-3 shrink-0" />
									{dishEta.distanceText} {i18n.isBangla ? 'দূরে' : 'away'}
								</span>
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold">
									<Clock class="w-3 h-3 shrink-0" />
									{dishEta.etaText}
								</span>
							</div>
						</div>
					</div>

					<!-- Bottom Pricing & Add to Cart Controls -->
					<div class="p-3.5 pt-0 border-t border-slate-100 dark:border-slate-800/80 mt-2 flex items-center justify-between gap-3">
						<div>
							<div class="flex items-baseline gap-1.5">
								<span class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(finalPrice)}</span>
								{#if dish.discountPrice > 0}
									<span class="text-xs text-slate-400 dark:text-slate-500 line-through">৳{toBengaliNum(dish.basePrice)}</span>
								{/if}
							</div>
							<span class="text-[10px] text-emerald-600 font-semibold block">তাজা ডেলিভারি</span>
						</div>

						<!-- Quick Add Button or Quantity Stepper -->
						<div>
							{#if cartQty > 0}
								<div class="flex items-center gap-1.5 bg-violet-50 dark:bg-violet-950/40 border border-violet-200 dark:border-violet-700/60 p-1 rounded-xl">
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, -1)}
										class="w-6 h-6 rounded-lg bg-white dark:bg-slate-800 flex items-center justify-center text-[#00EB79] hover:bg-violet-100 transition-colors shadow-2xs font-bold cursor-pointer"
										title="কমান"
									>
										<Minus class="w-3 h-3" />
									</button>
									<span class="w-5 text-center text-xs font-black text-[#00EB79]">
										{toBengaliNum(cartQty)}
									</span>
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, 1)}
										class="w-6 h-6 rounded-lg bg-[#00EB79] flex items-center justify-center text-[#04110D] hover:bg-indigo-600 transition-colors shadow-2xs font-bold cursor-pointer"
										title="বাড়ান"
									>
										<Plus class="w-3 h-3" />
									</button>
								</div>
							{:else}
								<Button
									onclick={() => handleAddToCart(dish)}
									class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-8 px-3.5 shadow-xs flex items-center gap-1.5 cursor-pointer active:scale-95 transition-all"
								>
									<Plus class="w-3.5 h-3.5" />
									<span>কার্টে যোগ</span>
								</Button>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>
	{:else}
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 dark:border-slate-800 p-8 space-y-4">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
			<div class="space-y-1">
				<h3 class="text-base font-bold text-slate-800 dark:text-slate-200">কোনো খাবার পাওয়া যায়নি</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">আপনার সার্চ বা ফিল্টার পরিবর্তন করে পুনরায় চেষ্টা করুন।</p>
			</div>
			<Button
				variant="outline"
				onclick={() => {
					searchQuery = '';
					filterFoodType = 'ALL';
					sortBy = 'serial';
				}}
				class="text-xs rounded-xl cursor-pointer"
			>
				সকল ফিল্টার ক্লিয়ার করুন
			</Button>
		</div>
	{/if}

	<!-- Floating Bottom Cart Bar (when cart has items) -->
	{#if cart.totalCount > 0}
		<div class="fixed bottom-20 lg:bottom-6 inset-x-4 max-w-2xl mx-auto z-40 animate-in fade-in slide-in-from-bottom-4 duration-200">
			<div class="bg-[#0F172A] text-white p-4 rounded-2xl shadow-2xl flex items-center justify-between border border-slate-700 gap-4">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#00EB79] flex items-center justify-center text-[#04110D] font-bold shrink-0">
						<ShoppingBag class="w-5 h-5" />
					</div>
					<div>
						<div class="text-xs text-slate-400">
							{toBengaliNum(cart.totalCount)} টি আইটেম ({cart.restaurantName || 'রেস্তোরাঁ'})
						</div>
						<div class="text-base font-black text-white">
							৳{toBengaliNum(cart.itemsTotal)}
						</div>
					</div>
				</div>

				<a href="/cart">
					<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs font-bold h-10 px-5 shadow-lg shadow-[#00EB79]/30 cursor-pointer">
						<span>কার্ট দেখুন ও অর্ডার করুন →</span>
					</Button>
				</a>
			</div>
		</div>
	{/if}
</div>
