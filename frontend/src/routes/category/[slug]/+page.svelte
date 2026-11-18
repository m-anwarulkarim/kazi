<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { getDeliveryEstimate } from '$lib/utils/delivery-eta';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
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
		CheckCircle2,
		Sparkles,
		Flame,
		ShieldCheck,
		UtensilsCrossed,
		MapPin,
		Tag
	} from 'lucide-svelte';

	interface CategoryMeta {
		title: string;
		titleEn: string;
		subtitle: string;
		keywords: string[];
		bannerImage: string;
		gradient: string;
	}

	const categoryDirectory: Record<string, CategoryMeta> = {
		biryani: {
			title: 'কাচ্চি ও বিরিয়ানি',
			titleEn: 'Biryani & Polao Collection',
			subtitle: 'শহরের সেরা বাসমতি ও চিনিগুড়া কাচ্চি, শাহী মোরগ পোলাও ও ঢাকাইয়া তেহারি',
			keywords: ['biryani', 'কাচ্চি', 'বিরিয়ানি', 'পোলাও', 'তেহারি', 'kacchi', 'polao'],
			bannerImage: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-orange-950 to-slate-900'
		},
		pizza: {
			title: 'পিজ্জা ও পাস্তা',
			titleEn: 'Oven Fresh Pizzas & Pastas',
			subtitle: 'চিজি ক্রাস্ট, ইতালিয়ান সস ও সুস্বাদু টপিংয়ে ভরপুর ওভেন-ফ্রেশ হট পিজ্জা',
			keywords: ['pizza', 'পিজ্জা', 'পাস্তা', 'ক্রাস্ট', 'cheese', 'চিজ'],
			bannerImage: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-rose-950 via-red-950 to-slate-900'
		},
		burger: {
			title: 'জুসি বার্গার ও ফ্রাইস',
			titleEn: 'Gourmet Burgers & Sides',
			subtitle: 'স্মোকি গ্রিলড বিফ প্যাটি, চিজ ব্লাস্ট ও ক্রিস্পি চিকেন বার্গারের সেরা কালেকশন',
			keywords: ['burger', 'বার্গার', 'প্যাটি', 'চিলক্স', 'chillox', 'beef', 'বিফ'],
			bannerImage: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-slate-950 to-indigo-950'
		},
		chicken: {
			title: 'ফ্রাইড চিকেন ও উইংস',
			titleEn: 'Crispy Fried Chicken & Wings',
			subtitle: 'ক্রাঞ্চি ক্রিস্পি ফ্রাইড চিকেন, নাগা উইংস, চিকেন স্ট্রিপস ও পপকর্ন চিকেন',
			keywords: ['chicken', 'চিকেন', 'উইংস', 'ফ্রাই', 'kfc', 'bfc', 'cp', 'নাগা'],
			bannerImage: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-red-950 via-amber-950 to-slate-900'
		},
		dessert: {
			title: 'কেক ও ডেজার্ট',
			titleEn: 'Cakes, Pastries & Desserts',
			subtitle: 'তাজা বেকারি কেক, রেড ভেলভেট পেস্ট্রি, চকোলেট মাডপাই ও সুস্বাদু পুডিং',
			keywords: ['dessert', 'cake', 'কেক', 'মিষ্টি', 'ডেজার্ট', 'পেস্ট্রি', 'sweet'],
			bannerImage: 'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-pink-950 via-rose-950 to-slate-900'
		},
		rice: {
			title: 'রাইস ডিশেস ও কম্বো',
			titleEn: 'Fried Rice & Rice Bowls',
			subtitle: 'চাইনিজ এগ ফ্রাইড রাইস, বাসমতি চালের স্পেশাল ডিশ ও কম্বো প্ল্যাটস',
			keywords: ['rice', 'রাইস', 'পোলাও', 'ভাত', 'চাল'],
			bannerImage: 'https://images.unsplash.com/photo-1512058564366-18510be2db19?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-yellow-950 to-slate-900'
		},
		rezala: {
			title: 'শাহী রেজালা ও কারি',
			titleEn: 'Shahi Rezala & Rich Curries',
			subtitle: 'খাঁটি গাওয়া ঘি ও শাহী বাটা মসলায় রান্না সুস্বাদু খাসির রেজালা ও বিফ ভুনা',
			keywords: ['rezala', 'রেজালা', 'কারি', 'মাংস', 'খাসি', 'মাটন', 'বিফ'],
			bannerImage: 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-amber-950 via-red-950 to-slate-900'
		},
		chinese: {
			title: 'চাইনিজ ও থাই স্যুপ',
			titleEn: 'Chinese, Thai & Soups',
			subtitle: 'হট অ্যান্ড সাওয়ার থাই স্যুপ, সিচুয়ান চিকেন ও প্রন সিজলিং',
			keywords: ['chinese', 'চাইনিজ', 'স্যুপ', 'থাই', 'চাওমিন', 'সিচুয়ান'],
			bannerImage: 'https://images.unsplash.com/photo-1555949258-eb67b1ef0ceb?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-indigo-950 via-slate-950 to-violet-950'
		},
		shawarma: {
			title: 'শর্মা ও রোলস',
			titleEn: 'Shawarma, Rolls & Momos',
			subtitle: 'অ্যারাবিক চিকেন শর্মা, স্পাইসি কাঠি রোল ও স্টিমড মোমো প্ল্যাটস',
			keywords: ['shawarma', 'শর্মা', 'রোল', 'মোমো', 'মম'],
			bannerImage: 'https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-orange-950 via-amber-950 to-slate-900'
		},
		beverage: {
			title: 'কফি, শেক ও জুস',
			titleEn: 'Coffee, Shakes & Drinks',
			subtitle: 'কোল্ড ব্রু কফি, ওরিও মিল্কশেক ও তাজা রিফ্রেশিং ফ্রুট জুস',
			keywords: ['beverage', 'drinks', 'coffee', 'কফি', 'জুস', 'শেক', 'পানীয়', 'চা'],
			bannerImage: 'https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-cyan-950 via-blue-950 to-slate-900'
		},
		khichuri: {
			title: 'খিচুড়ি ও ভুনা মাংস',
			titleEn: 'Khichuri & Bhuna Meat',
			subtitle: 'বৃষ্টির দিনের স্পেশাল ভুনা খিচুড়ি, মুগ ডালের খিচুড়ি ও ইলিশ ফ্রাই',
			keywords: ['khichuri', 'খিচুড়ি', 'ভুনা', 'মাংস'],
			bannerImage: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-yellow-950 via-amber-950 to-slate-900'
		},
		sweets: {
			title: 'টাটকা মিষ্টি ও দই',
			titleEn: 'Fresh Sweets & Doi',
			subtitle: 'বগুড়ার স্পেশাল দই, রসমালাই, চমচম ও খাঁটি ছানার মিষ্টি',
			keywords: ['sweets', 'মিষ্টি', 'দই', 'রসমালাই', 'সন্দেশ'],
			bannerImage: 'https://images.unsplash.com/photo-1509440159596-0249088772ff?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-rose-950 via-amber-950 to-slate-900'
		}
	};

	interface CategoryProduct {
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
		distanceKm?: number;
		merchantLat?: number;
		merchantLng?: number;
		merchantAddress?: string;
	}

	let loading = $state(true);
	let allDishes = $state<CategoryProduct[]>([]);
	let searchQuery = $state('');
	let sortBy = $state<'serial' | 'price_asc' | 'price_desc' | 'rating'>('serial');
	let filterFoodType = $state<'ALL' | 'HALAL' | 'VEG'>('ALL');

	let slug = $derived(page.params.slug || 'biryani');
	let meta = $derived(
		categoryDirectory[slug] || {
			title: slug.charAt(0).toUpperCase() + slug.slice(1),
			titleEn: `${slug} Collection`,
			subtitle: 'এই ক্যাটাগরির সেরা খাবার ও রেস্তোরাঁসমূহ',
			keywords: [slug.toLowerCase()],
			bannerImage: 'https://images.unsplash.com/photo-1555396273-367ea4eb4db5?w=1200&auto=format&fit=crop&q=80',
			gradient: 'from-violet-950 via-indigo-950 to-slate-900'
		}
	);

	function toBengaliNum(num: number): string {
		const bengaliDigits = ['০', '১', '২', '৩', '৪', '৫', '৬', '৭', '৮', '৯'];
		return String(num)
			.split('')
			.map((d) => bengaliDigits[Number(d)] ?? d)
			.join('');
	}

	async function loadCategoryDishes() {
		try {
			loading = true;
			const lat = userLocation.lat ?? 23.7461;
			const lng = userLocation.lng ?? 90.3742;
			const restRes = await api.get<any[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&radius_km=25`);
			const dishes: CategoryProduct[] = [];

			if (restRes.success && restRes.data) {
				const keywords = meta.keywords;
				const menuPromises = restRes.data.map((r) =>
					api
						.get<any[]>(`/restaurants/${r.id}/menu`)
						.then((mRes) => {
							if (mRes.success && mRes.data) {
								mRes.data.forEach((cat) => {
									const items = cat.products || cat.items || [];
									items.forEach((it: any) => {
										const searchStr = `${it.name} ${it.description || ''} ${cat.name || ''}`.toLowerCase();
										const matches = keywords.some((kw) => searchStr.includes(kw.toLowerCase()));
										if (matches) {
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
													'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&auto=format&fit=crop&q=80',
												foodType: it.food_type || 'HALAL',
												spicyLevel: it.spicy_level || 'MEDIUM',
												rating: r.rating_avg || r.rating || 4.8,
												prepTime: r.prep_time_avg || r.avg_prep_time || 25,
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

			// If fewer than 4 items found in mock DB, supplement with curated category dishes
			if (dishes.length < 4) {
				const curated = getCuratedDishes(slug);
				curated.forEach((c) => {
					if (!dishes.some((d) => d.name === c.name)) {
						dishes.push(c);
					}
				});
			}

			allDishes = dishes;
		} catch {
			toast.error('ক্যাটাগরি ডাটা লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	function getCuratedDishes(categorySlug: string): CategoryProduct[] {
		if (categorySlug === 'biryani') {
			return [
				{
					id: '101',
					restaurantId: '1',
					restaurantName: 'কাচ্চি ভাই - ধানমন্ডি',
					name: 'বাসমতি খাসির কাচ্চি বিরিয়ানি',
					description: '১:১ স্পেশাল বাসমতি চালের সুস্বাদু কাচ্চি, নরম খাসির মাংস, আলু ও বোরহানি কম্বো।',
					basePrice: 320,
					discountPrice: 290,
					imageUrl: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.8,
					prepTime: 25
				},
				{
					id: '102',
					restaurantId: '1',
					restaurantName: 'কাচ্চি ভাই - ধানমন্ডি',
					name: 'শাহী মোরগ পোলাও ও রোস্ট',
					description: 'খাঁটি দেশি গাওয়া ঘিয়ে রান্না সুগন্ধি চিনিগুড়া চাল ও আস্ত চিকেন রোস্ট পিস।',
					basePrice: 260,
					discountPrice: 240,
					imageUrl: 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MILD',
					rating: 4.8,
					prepTime: 20
				},
				{
					id: '103',
					restaurantId: '1',
					restaurantName: "সুলতান্স ডাইন - গুলশান",
					name: 'সুলতানি বাসমতি কাচ্চি ফেস্ট',
					description: 'মায়াবী সুবাসের স্পেশাল কাচ্চি বিরিয়ানি, ফিরনি, জালি কাবাব ও প্রিমিয়াম বোরহানি।',
					basePrice: 420,
					discountPrice: 380,
					imageUrl: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.9,
					prepTime: 30
				},
				{
					id: '104',
					restaurantId: '1',
					restaurantName: 'হাজীর বিরিয়ানি - পুরান ঢাকা',
					name: 'ঐতিহ্যবাহী ঢাকাইয়া মাটন বিরিয়ানি',
					description: 'সরিষার তেলে রান্না খাঁটি পুরান ঢাকার শতবর্ষী ঐতিহ্যবাহী খাসির বিরিয়ানি।',
					basePrice: 280,
					discountPrice: 270,
					imageUrl: 'https://images.unsplash.com/photo-1544025162-d76694265947?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.7,
					prepTime: 25
				},
				{
					id: '105',
					restaurantId: '1',
					restaurantName: 'কাচ্চি ডাইন - বেইলি রোড',
					name: 'বিফ দম তেহারি ও স্পেশাল কাবাব',
					description: 'ছোট ছোট নরম গরুর মাংসের টুকরো দিয়ে খাঁটি সরিষার তেলে দমে বসানো তেহারি।',
					basePrice: 250,
					discountPrice: 230,
					imageUrl: 'https://images.unsplash.com/photo-1512058564366-18510be2db19?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'HOT',
					rating: 4.6,
					prepTime: 20
				},
				{
					id: '106',
					restaurantId: '1',
					restaurantName: 'কাচ্চি ভাই - ধানমন্ডি',
					name: 'স্পেশাল শাহী মাটন রেজালা',
					description: 'গাওয়া ঘি ও কাজুবাদাম বাটা গ্রেভিতে রান্না নরম রসালো মাটন রেজালা।',
					basePrice: 380,
					discountPrice: 350,
					imageUrl: 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.8,
					prepTime: 25
				}
			];
		}
		if (categorySlug === 'burger') {
			return [
				{
					id: '201',
					restaurantId: '3',
					restaurantName: 'চিলক্স বার্গার্স - বনানী',
					name: 'বিফ চিজ ব্লাস্ট বার্গার',
					description: 'ডাবল বিফ প্যাটি, মল্টেন চিজ ফিলিং এবং সিগনেচার স্পাইসি চিলক্স মেয়ো সস।',
					basePrice: 350,
					discountPrice: 320,
					imageUrl: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'HOT',
					rating: 4.7,
					prepTime: 20
				},
				{
					id: '202',
					restaurantId: '3',
					restaurantName: 'টেকআউট - ধানমন্ডি',
					name: 'স্মোকি চিকেন বার্গার উইথ ব্যাকন',
					description: 'গ্রিলড চিকেন ব্রেস্ট, স্মোকড সস, আমেরিকান চেডার চিজ ও ফ্রেশ লেটুস।',
					basePrice: 280,
					discountPrice: 260,
					imageUrl: 'https://images.unsplash.com/photo-1550547660-d9450f859349?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.8,
					prepTime: 18
				},
				{
					id: '203',
					restaurantId: '3',
					restaurantName: 'বার্গার কিং - গুলশান',
					name: 'হুপার ডাবল বিফ কম্বো',
					description: 'ফ্লেম গ্রিলড ১০০% বিফ প্যাটি, সিডস বান, ফ্রেঞ্চ ফ্রাইস ও আনলিমিটেড ড্রিংকস।',
					basePrice: 450,
					discountPrice: 399,
					imageUrl: 'https://images.unsplash.com/photo-1586190848861-99aa4a171e90?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MILD',
					rating: 4.6,
					prepTime: 22
				},
				{
					id: '204',
					restaurantId: '3',
					restaurantName: 'ম্যাডশেফ - বনানী',
					name: 'ম্যাড নাগা ক্রাঞ্চ বার্গার',
					description: 'মারাত্মক ঝাল খাঁটি নাগা মরিচের সস, ক্রিস্পি ফ্রাইড প্যাটি ও চিজি ডিপ।',
					basePrice: 320,
					discountPrice: 290,
					imageUrl: 'https://images.unsplash.com/photo-1572802419224-296b0aeee0d9?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'HOT',
					rating: 4.7,
					prepTime: 20
				}
			];
		}
		if (categorySlug === 'pizza') {
			return [
				{
					id: '301',
					restaurantId: '3',
					restaurantName: 'পিজ্জা হাট - ধানমন্ডি',
					name: 'চিজ ট্রিপল ক্রাউন পিজ্জা (১২ ইঞ্চি)',
					description: 'মোৎজারেলা, চেডার ও পারমেজান চিজের ব্লেন্ড সাথে স্পাইসি চিকেন ও মাশরুম।',
					basePrice: 799,
					discountPrice: 699,
					imageUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.8,
					prepTime: 25
				},
				{
					id: '302',
					restaurantId: '3',
					restaurantName: "ডমিনোজ পিজ্জা - গুলশান",
					name: 'পেপারোনি ফেস্ট পিজ্জা',
					description: 'ক্রিস্পি ক্রাস্ট, ওরিগানো ফ্লেভারড ইতালিয়ান টমেটো সস ও প্রিমিয়াম বিফ পেপারোনি।',
					basePrice: 650,
					discountPrice: 580,
					imageUrl: 'https://images.unsplash.com/photo-1534308983496-4fabb1a015ee?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MILD',
					rating: 4.7,
					prepTime: 20
				},
				{
					id: '303',
					restaurantId: '3',
					restaurantName: 'পিজ্জাগায় ঢাকা - বনানী',
					name: 'বারবিকিউ চিকেন পিজ্জা (১০ ইঞ্চি)',
					description: 'স্মোকি বারবিকিউ চিকেন স্লাইস, লাল পেঁয়াজ, বেল পেপার ও এক্সট্রা চিজ টপিং।',
					basePrice: 550,
					discountPrice: 490,
					imageUrl: 'https://images.unsplash.com/photo-1593560708920-61dd98c46a4e?w=800&auto=format&fit=crop&q=80',
					foodType: 'HALAL',
					spicyLevel: 'MEDIUM',
					rating: 4.6,
					prepTime: 22
				}
			];
		}
		// Generic default dishes
		return [
			{
				id: '401',
				restaurantId: '1',
				restaurantName: 'কাচ্চি ভাই - ধানমন্ডি',
				name: `${meta.title} স্পেশাল প্ল্যাট ১`,
				description: 'তাজা ও খাঁটি উপাদানে তৈরি শহরের অন্যতম জনপ্রিয় সুস্বাদু ডিশ।',
				basePrice: 280,
				discountPrice: 250,
				imageUrl: meta.bannerImage,
				foodType: 'HALAL',
				spicyLevel: 'MEDIUM',
				rating: 4.8,
				prepTime: 20
			},
			{
				id: '402',
				restaurantId: '3',
				restaurantName: 'চিলক্স - বনানী',
				name: `${meta.title} প্রিমিয়াম প্ল্যাটার ২`,
				description: 'গরম গরম স্পেশাল সিগনেচার সস ও সাইডস সহ উপভোগ করুন।',
				basePrice: 340,
				discountPrice: 310,
				imageUrl: meta.bannerImage,
				foodType: 'HALAL',
				spicyLevel: 'MILD',
				rating: 4.7,
				prepTime: 25
			}
		];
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
		if (filterFoodType !== 'ALL') {
			list = list.filter((d) => d.foodType === filterFoodType);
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
		// 'serial' keeps original featured ranking

		return list;
	});

	let uniqueRestaurantsCount = $derived.by(() => {
		const set = new Set(processedDishes.map((d) => d.restaurantId));
		return set.size;
	});

	function handleAddToCart(dish: CategoryProduct) {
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
		loadCategoryDishes();
	});
</script>

<svelte:head>
	<title>{meta.title} | সিরিয়াল প্রোডাক্ট তালিকা | KAZI SuperApp</title>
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
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight">
						{meta.title}
					</h1>
					<Badge class="bg-violet-50 text-[#00EB79] border-violet-200 text-[11px] font-bold">
						{meta.titleEn}
					</Badge>
				</div>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1.5">
					<MapPin class="w-3.5 h-3.5 text-rose-500" />
					<span>ডেলিভারি এরিয়া: ধানমন্ডি ও আশেপাশের জোন</span>
				</p>
			</div>
		</div>

		<!-- Direct Link to Cart if items present -->
		{#if cart.totalCount > 0}
			<a href="/cart">
				<Button class="bg-[#00EB79] hover:bg-indigo-600 text-[#04110D] rounded-xl text-xs font-bold h-10 px-4 shadow-sm flex items-center gap-2">
					<ShoppingBag class="w-4 h-4" />
					<span>কার্ট ({toBengaliNum(cart.totalCount)})</span>
				</Button>
			</a>
		{/if}
	</div>

	<!-- Category Hero Banner with Statistics -->
	<div class="bg-gradient-to-r {meta.gradient} text-white rounded-3xl p-6 sm:p-8 shadow-xl border border-slate-800 relative overflow-hidden">
		<!-- Subtle ambient glow -->
		<div class="absolute -right-20 -bottom-20 w-80 h-80 rounded-full bg-white dark:bg-slate-900/5 blur-3xl pointer-events-none"></div>

		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div class="space-y-3 max-w-2xl">
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-white dark:bg-slate-900/10 backdrop-blur-md text-amber-300 text-xs font-bold border border-white/15">
					<Sparkles class="w-3.5 h-3.5 text-amber-400" />
					<span>সিরিয়াল অনুযায়ী সাজানো সকল প্রোডাক্ট তালিকা</span>
				</div>

				<h2 class="text-2xl sm:text-3xl font-black leading-tight text-white">
					{meta.title}
				</h2>

				<p class="text-xs sm:text-sm text-slate-300 leading-relaxed">
					{meta.subtitle}
				</p>

				<div class="flex flex-wrap items-center gap-3 pt-1 text-xs">
					<div class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<UtensilsCrossed class="w-3.5 h-3.5 text-amber-400" />
						<span>মোট {toBengaliNum(processedDishes.length)} টি প্রোডাক্ট</span>
					</div>
					<div class="px-3 py-1.5 rounded-xl bg-white dark:bg-slate-900/10 backdrop-blur-md font-bold text-slate-200 border border-white/10 flex items-center gap-1.5">
						<ShieldCheck class="w-3.5 h-3.5 text-emerald-400" />
						<span>{toBengaliNum(uniqueRestaurantsCount)} টি বিশ্বস্ত রেস্তোরাঁ</span>
					</div>
				</div>
			</div>

			<!-- Image Preview Thumbnail -->
			<div class="hidden md:block shrink-0">
				<div class="w-48 h-36 rounded-2xl overflow-hidden border border-white/20 shadow-2xl relative group">
					<img
						src={meta.bannerImage}
						alt={meta.title}
						class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
					/>
					<div class="absolute inset-0 bg-gradient-to-t from-slate-950/80 via-transparent to-transparent"></div>
					<div class="absolute bottom-2 left-2 text-[10px] font-bold text-amber-300">
						১০০% হালাল ও ফ্রেশ
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- Controls Bar: Search & Sorting Filters -->
	<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 border border-slate-200/80 shadow-2xs space-y-3">
		<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
			<!-- In-Category Search -->
			<div class="relative flex-1 max-w-md">
				<Search class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 dark:text-slate-500" />
				<input
					type="text"
					bind:value={searchQuery}
					placeholder="{meta.title}-এর মধ্যে খুঁজুন (খাবার বা রেস্তোরাঁ)..."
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
	</div>

	<!-- Serial Product Cards Grid -->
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

				<div class="rounded-2xl border border-slate-200/80 bg-white dark:bg-slate-900 hover:border-[#00EB79]/40 hover:shadow-md transition-all duration-200 overflow-hidden flex flex-col justify-between group">
					<!-- Top Image Container with Serial Badge -->
					<div>
						<div class="relative aspect-4/3 overflow-hidden bg-slate-100 dark:bg-slate-800">
							<img
								src={dish.imageUrl}
								alt={dish.name}
								class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-slate-950/60 via-transparent to-transparent"></div>

							<!-- Prominent Serial Number Badge (#১, #২, #৩...) -->
							<div class="absolute top-2.5 left-2.5 z-10">
								<div class="px-2.5 py-1 rounded-xl bg-slate-950/85 backdrop-blur-md text-amber-400 border border-amber-400/40 text-xs font-black tracking-wide shadow-md flex items-center gap-1">
									<span class="text-[10px] text-amber-300/80">#</span>
									<span>{toBengaliNum(idx + 1)}</span>
								</div>
							</div>

							<!-- Distance & ETA Badges on Top Right -->
							<div class="absolute top-2.5 right-2.5 z-10 flex items-center gap-1.5">
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-cyan-300 text-[10px] font-bold border border-cyan-400/30 flex items-center gap-1">
									<MapPin class="w-3 h-3" />
									<span>{dishEta.distanceText}</span>
								</div>
								<div class="px-2 py-0.5 rounded-lg bg-slate-950/80 backdrop-blur-md text-emerald-400 text-[10px] font-bold border border-emerald-400/30 flex items-center gap-1">
									<Clock class="w-3 h-3" />
									<span>{dishEta.etaShortText}</span>
								</div>
							</div>

							<!-- Restaurant Name Overlay at Bottom of Image -->
							<div class="absolute bottom-2.5 inset-x-2.5 text-white flex items-center justify-between">
								<a
									href="/restaurants/{dish.restaurantId}"
									class="text-[11px] font-bold text-white/95 hover:text-amber-300 transition-colors truncate flex items-center gap-1 bg-black/40 backdrop-blur-xs px-2 py-0.5 rounded-md"
								>
									<span>{dish.restaurantName}</span>
									<span class="text-amber-300">→</span>
								</a>

								<div class="flex items-center gap-1 bg-black/40 backdrop-blur-xs px-1.5 py-0.5 rounded-md text-[10px] font-bold text-amber-400 shrink-0">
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
								<div class="flex items-center gap-1.5 bg-violet-50 border border-violet-200 p-1 rounded-xl">
									<button
										type="button"
										onclick={() => updateCartQuantity(dish.id, -1)}
										class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-[#00EB79] hover:bg-violet-100 transition-colors shadow-2xs font-bold cursor-pointer"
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
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 p-8 space-y-4">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 mx-auto" />
			<div class="space-y-1">
				<h3 class="text-base font-bold text-slate-800">কোনো খাবার পাওয়া যায়নি</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400">আপনার সার্চ বা ফিল্টার পরিবর্তন করে পুনরায় চেষ্টা করুন।</p>
			</div>
			<Button
				variant="outline"
				onclick={() => {
					searchQuery = '';
					filterFoodType = 'ALL';
					sortBy = 'serial';
				}}
				class="text-xs rounded-xl"
			>
				সকল ফিল্টার ক্লিয়ার করুন
			</Button>
		</div>
	{/if}

	<!-- Floating Bottom Cart Bar (when cart has items) -->
	{#if cart.totalCount > 0}
		<div class="fixed bottom-20 lg:bottom-6 inset-x-4 max-w-2xl mx-auto z-40">
			<div class="bg-[#0F172A] text-white p-4 rounded-2xl shadow-2xl flex items-center justify-between border border-slate-700 gap-4">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#00EB79] flex items-center justify-center text-[#04110D] font-bold shrink-0">
						<ShoppingBag class="w-5 h-5" />
					</div>
					<div>
						<div class="text-xs text-slate-400 dark:text-slate-500">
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
