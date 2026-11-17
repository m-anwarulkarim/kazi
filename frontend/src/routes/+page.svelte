<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import OfferCampaignSlider from '$lib/components/home/offer-campaign-slider.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Search,
		MapPin,
		Star,
		Clock,
		Flame,
		Store,
		UtensilsCrossed,
		ArrowRight,
		ArrowLeft,
		Percent,
		ShieldCheck,
		Bike,
		Sparkles,
		Check,
		Copy,
		Plus,
		Zap,
		ChevronRight,
		ChevronLeft,
		Mic,
		Camera,
		ChevronDown,
		Heart,
		Info,
		Phone,
		Tag,
		ShoppingBag,
		ShoppingBasket,
		Pill,
		Package,
		Cake,
		Smartphone,
		QrCode,
		X
	} from 'lucide-svelte';
	import Pizza from 'lucide-svelte/icons/pizza';
	import Soup from 'lucide-svelte/icons/soup';
	import Coffee from 'lucide-svelte/icons/coffee';
	import Drumstick from 'lucide-svelte/icons/drumstick';
	import Sandwich from 'lucide-svelte/icons/sandwich';

	interface RestaurantNearby {
		id: string;
		business_name: string;
		slug: string;
		business_type?: string;
		description?: string;
		full_address?: string;
		rating_avg: number;
		rating_count: number;
		prep_time_avg?: number;
		distance_km: number;
		banner_url?: string;
		logo_url?: string;
		cover_image_url?: string;
		user_id?: string;
		phone?: string;
		location?: { lat: number; lng: number };
		city_id?: string;
		zone_id?: string;
		commission_rate?: number;
		is_verified?: boolean;
		is_featured?: boolean;
		status?: string;
	}

	interface MenuItemAPI {
		id: string;
		merchant_id: string;
		category_id: string;
		name: string;
		name_bn?: string;
		description: string;
		description_bn?: string;
		price: number;
		compare_at_price?: number;
		image_urls?: string[];
		is_available: boolean;
	}

	interface CategoryWithItems {
		id: string;
		name: string;
		products?: MenuItemAPI[];
	}

	interface TrendingDish {
		id: string;
		restaurantId: string;
		restaurantName: string;
		name: string;
		description: string;
		basePrice: number;
		discountPrice: number;
		imageUrl: string;
	}

	interface AIRecommendation {
		restaurant_id: string;
		restaurant_name: string;
		score: number;
		reason: string;
	}

	interface AITrendingItem {
		menu_item_id: string;
		name: string;
		restaurant_name: string;
		order_count: number;
	}

	interface ApiBanner {
		id: string;
		title: string;
		subtitle: string;
		image_url: string;
		link_url: string;
		coupon_code: string;
		position: string;
		bg_gradient: string;
		priority: number;
		is_active: boolean;
		click_count: number;
		view_count: number;
	}

	interface ApiCuisineTag {
		id: string;
		name: string;
		name_bn: string;
		slug: string;
		icon_url: string;
		priority: number;
		is_active: boolean;
	}

	interface ApiCampaign {
		id: string;
		code: string;
		title: string;
		title_bn?: string;
		description?: string;
		type?: string;
		value: number;
		max_discount?: number;
		min_order_amount?: number;
		max_uses_total?: number;
		max_uses_per_user: number;
		used_count: number;
		applicable_to?: string;
		starts_at: string;
		expires_at: string;
		is_active: boolean;
	}

	// Fallback instant restaurants while API loads
	const fallbackRestaurants: RestaurantNearby[] = [
		{
			id: 'b0000000-0000-0000-0000-000000000001',
			user_id: 'a0000000-0000-0000-0000-000000000002',
			business_name: 'কাচ্চি ভাই - ধানমন্ডি',
			slug: 'kacchi-bhai-dhanmondi',
			business_type: 'restaurant',
			description: 'ঐতিহ্যবাহী বাসমতি চালের কাচ্চি বিরিয়ানি ও মোগলাই খাবারের সেরা ঠিকানা',
			phone: '+8801811111111',
			location: { lat: 23.7465, lng: 90.3742 },
			full_address: 'বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫',
			city_id: 'c1000000-0000-0000-0000-000000000001',
			zone_id: 'c2000000-0000-0000-0000-000000000001',
			commission_rate: 18,
			is_verified: true,
			is_featured: true,
			status: 'active',
			rating_avg: 4.8,
			rating_count: 1250,
			prep_time_avg: 35,
			banner_url: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80',
			distance_km: 0.8
		},
		{
			id: 'b0000000-0000-0000-0000-000000000003',
			user_id: 'a0000000-0000-0000-0000-000000000006',
			business_name: 'Pizza Palace',
			slug: 'pizza-palace-dhanmondi',
			business_type: 'restaurant',
			description: 'Wood-fired artisan pizzas with premium imported cheese',
			phone: '+8801833333333',
			location: { lat: 23.749, lng: 90.376 },
			full_address: 'Road 11, Dhanmondi, Dhaka 1205',
			city_id: 'c1000000-0000-0000-0000-000000000001',
			zone_id: 'c2000000-0000-0000-0000-000000000001',
			commission_rate: 15,
			is_verified: true,
			is_featured: true,
			status: 'active',
			rating_avg: 4.5,
			rating_count: 670,
			prep_time_avg: 30,
			banner_url: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&auto=format&fit=crop&q=80',
			distance_km: 1.2
		},
		{
			id: 'b0000000-0000-0000-0000-000000000007',
			user_id: 'a0000000-0000-0000-0000-000000000010',
			business_name: 'Kolkata Kitchen',
			slug: 'kolkata-kitchen',
			business_type: 'restaurant',
			description: 'Classic Kolkata-style rolls, biryanis, and Bengali thalis',
			phone: '+8801877777777',
			location: { lat: 23.7475, lng: 90.3755 },
			full_address: 'House 3, Road 9, Dhanmondi, Dhaka',
			city_id: 'c1000000-0000-0000-0000-000000000001',
			zone_id: 'c2000000-0000-0000-0000-000000000001',
			commission_rate: 15,
			is_verified: true,
			is_featured: false,
			status: 'active',
			rating_avg: 4.3,
			rating_count: 310,
			prep_time_avg: 30,
			banner_url: 'https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800&auto=format&fit=crop&q=80',
			distance_km: 1.5
		}
	];

	const fallbackTrendingDishes: TrendingDish[] = [
		{
			id: 'd1',
			restaurantId: 'b0000000-0000-0000-0000-000000000001',
			restaurantName: 'কাচ্চি ভাই - ধানমন্ডি',
			name: 'বাসমতি মাটন কাচ্চি বিরিয়ানি',
			description: 'ঐতিহ্যবাহী জাফরানি দম কাচ্চি বিরিয়ানি ও আলু বোরহানি',
			basePrice: 380,
			discountPrice: 340,
			imageUrl: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=600&auto=format&fit=crop&q=80'
		},
		{
			id: 'd2',
			restaurantId: 'b0000000-0000-0000-0000-000000000003',
			restaurantName: 'Pizza Palace',
			name: 'ক্লাসিক পেপেরনি চিজ পিজ্জা',
			description: 'উড ফায়ার ওভেনে বেকড পাতলা ক্রাস্ট পেপেরনি পিজ্জা',
			basePrice: 550,
			discountPrice: 490,
			imageUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80'
		},
		{
			id: 'd3',
			restaurantId: 'b0000000-0000-0000-0000-000000000005',
			restaurantName: 'Burger Lab',
			name: 'ডাবল স্ম্যাশ বিফ বার্গার',
			description: 'জুসি প্রিমিয়াম বিফ প্যাটি, মেল্টেড শেডার ও সিগনেচার সস',
			basePrice: 320,
			discountPrice: 280,
			imageUrl: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=600&auto=format&fit=crop&q=80'
		},
		{
			id: 'd4',
			restaurantId: 'b0000000-0000-0000-0000-000000000010',
			restaurantName: 'Istanbul Shawarma',
			name: 'টার্কিশ স্পেশাল চিকেন শাওয়ার্মা',
			description: 'স্পেশাল গার্লিক সস ও ফ্রেঞ্চ ফ্রাই সহ খাঁটি টার্কিশ রুটিতে মোড়ানো',
			basePrice: 220,
			discountPrice: 195,
			imageUrl: 'https://images.unsplash.com/photo-1529006557810-274b9b2fc783?w=600&auto=format&fit=crop&q=80'
		},
		{
			id: 'd5',
			restaurantId: 'b0000000-0000-0000-0000-000000000006',
			restaurantName: 'Chai & Bites',
			name: 'ক্রিস্পি পানি পুরি ফুচকা প্লেটার',
			description: 'টক-ঝাল পুদিনা পানি ও স্পেশাল চাট মসলা সহ ৮ পিস',
			basePrice: 120,
			discountPrice: 99,
			imageUrl: 'https://images.unsplash.com/photo-1601050690597-df0568f70950?w=600&auto=format&fit=crop&q=80'
		},
		{
			id: 'd6',
			restaurantId: 'b0000000-0000-0000-0000-000000000008',
			restaurantName: 'Alauddin Sweets',
			name: 'ঐতিহ্যবাহী স্পেশাল মালাই চমচম',
			description: 'খাঁটি ছানা ও গাঢ় মালাইয়ে ডুবানো সুস্বাদু মিষ্টি',
			basePrice: 180,
			discountPrice: 160,
			imageUrl: 'https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=600&auto=format&fit=crop&q=80'
		}
	];

	// State
	let loading = $state(false);
	let loadingDishes = $state(false);
	let restaurants = $state<RestaurantNearby[]>(fallbackRestaurants);
	let trendingDishes = $state<TrendingDish[]>(fallbackTrendingDishes);
	let apiBanners = $state<ApiBanner[]>([]);
	let apiCuisines = $state<ApiCuisineTag[]>([]);
	let apiCampaigns = $state<ApiCampaign[]>([]);
	let searchQuery = $state('');
	let selectedCuisine = $state('ALL');
	let favoriteStoreIds = $state<Record<string, boolean>>({});
	let showLocationModal = $state(false);
	let showAppQrModal = $state(false);
	let aiRecommendations = $state<AIRecommendation[]>([]);
	let aiTrending = $state<AITrendingItem[]>([]);

	// Sync global searchModal store with home page data and search query
	$effect(() => {
		searchModal.setData(
			restaurants.map((r) => ({
				id: r.id,
				business_name: r.business_name,
				slug: r.slug,
				rating_avg: r.rating_avg,
				distance_km: r.distance_km,
				prep_time_avg: r.prep_time_avg,
				banner_url: r.banner_url,
				logo_url: r.logo_url
			})),
			trendingDishes
		);
	});

	$effect(() => {
		searchModal.onSelectKeywordCallback = (kw) => {
			searchQuery = kw;
		};
	});

	$effect(() => {
		if (searchModal.searchQuery !== searchQuery) {
			searchQuery = searchModal.searchQuery;
		}
	});

	// GPS Location State linked to userLocation store
	let currentLat = $derived(userLocation.lat);
	let currentLng = $derived(userLocation.lng);
	let currentLocationName = $derived(userLocation.areaName || 'ধানমন্ডি');

	// Turbo Mart mode — activated by /?type=GROCERY_MART
	let isMartMode = $derived(page.url.searchParams.get('type') === 'GROCERY_MART');

	// Popular Regional & City Hubs
	const locationHubs = [
		{ name: 'ডোমার (নীলফামারী)', lat: 26.1044, lng: 88.8354 },
		{ name: 'নীলফামারী সদর', lat: 25.9318, lng: 88.8475 },
		{ name: 'দেবীগঞ্জ', lat: 26.1214, lng: 88.7591 },
		{ name: 'সৈয়দপুর', lat: 25.7787, lng: 88.8974 },
		{ name: 'রংপুর', lat: 25.7439, lng: 89.2752 },
		{ name: 'ধানমন্ডি', lat: 23.7461, lng: 90.3742 },
		{ name: 'বনানী ও গুলশান', lat: 23.7942, lng: 90.4045 },
		{ name: 'মিরপুর', lat: 23.8041, lng: 90.3654 },
		{ name: 'উত্তরা', lat: 23.8759, lng: 90.3795 }
	];

	// Foodpanda-Style "Your favourite cuisines" Data
	interface FoodCuisineItem {
		id: string;
		title: string;
		subtitle: string;
		imageUrl: string;
	}

	const foodpandaCuisines: FoodCuisineItem[] = [
		{
			id: 'biryani',
			title: 'Biryani',
			subtitle: 'কাচ্চি ও বিরিয়ানি',
			imageUrl: 'https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'pizza',
			title: 'Pizza',
			subtitle: 'পিজ্জা ও পাস্তা',
			imageUrl: 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'burger',
			title: 'Burgers',
			subtitle: 'জুসি বার্গার',
			imageUrl: 'https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'chicken',
			title: 'Fried Chicken',
			subtitle: 'ফ্রাইড চিকেন ও উইংস',
			imageUrl: 'https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'dessert',
			title: 'Cakes',
			subtitle: 'কেক ও পেস্ট্রি',
			imageUrl: 'https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'rice',
			title: 'Rice Dishes',
			subtitle: 'ফ্রাইড রাইস ও পোলাও',
			imageUrl: 'https://images.unsplash.com/photo-1512058564366-18510be2db19?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'rezala',
			title: 'Curry & Rezala',
			subtitle: 'শাহী রেজালা ও কারি',
			imageUrl: 'https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'chinese',
			title: 'Chinese & Soup',
			subtitle: 'চাইনিজ ও স্যুপ',
			imageUrl: 'https://images.unsplash.com/photo-1555949258-eb67b1ef0ceb?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'shawarma',
			title: 'Shawarma & Rolls',
			subtitle: 'শর্মা ও রোলস',
			imageUrl: 'https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'beverage',
			title: 'Coffee & Drinks',
			subtitle: 'কফি, শেক ও জুস',
			imageUrl: 'https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'khichuri',
			title: 'Khichuri Feast',
			subtitle: 'খিচুড়ি ও ভুনা মাংস',
			imageUrl: 'https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'sweets',
			title: 'Sweets & Doi',
			subtitle: 'টাটকা মিষ্টি ও দই',
			imageUrl: 'https://images.unsplash.com/photo-1509440159596-0249088772ff?w=500&auto=format&fit=crop&q=80'
		}
	];

	// Turbo Mart Categories
	const martCategories: FoodCuisineItem[] = [
		{
			id: 'grocery',
			title: 'ডেইরি ও ডিম',
			subtitle: 'দুধ, মাখন ও ডিম',
			imageUrl: 'https://images.unsplash.com/photo-1550583724-b2692b85b150?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'তাজা শাকসবজি',
			subtitle: 'ক্ষেতের টাটকা সবজি',
			imageUrl: 'https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'চাল, ডাল ও তেল',
			subtitle: 'নিত্য প্রয়োজনীয় চাল ও ডাল',
			imageUrl: 'https://images.unsplash.com/photo-1586201375761-83865001e31c?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'স্ন্যাক্স ও চিপস',
			subtitle: 'চিপস ও কুকিজ',
			imageUrl: 'https://images.unsplash.com/photo-1558961363-fa8fdf82db35?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'জুস ও পানীয়',
			subtitle: 'ঠান্ডা বেভারেজ',
			imageUrl: 'https://images.unsplash.com/photo-1546173159-315724a31696?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'pharmacy',
			title: 'ফার্মেসি ও সুরক্ষা',
			subtitle: 'ওষুধ ও ফার্স্ট এইড',
			imageUrl: 'https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'পার্সোনাল কেয়ার',
			subtitle: 'সাবান, শ্যাম্পু ও পেস্ট',
			imageUrl: 'https://images.unsplash.com/photo-1607602132700-068258431c6c?w=500&auto=format&fit=crop&q=80'
		},
		{
			id: 'grocery',
			title: 'চা ও কফি',
			subtitle: 'অ্যারোমা কফি ও চা পাতা',
			imageUrl: 'https://images.unsplash.com/photo-1514432324607-a09d9b4aefdd?w=500&auto=format&fit=crop&q=80'
		}
	];

	let activeSliderItems = $derived(isMartMode ? martCategories : foodpandaCuisines);

	// Cuisine Auto & Manual Drag Slider State
	let cuisineSliderRef = $state<HTMLDivElement | null>(null);
	let canScrollLeft = $state(false);
	let canScrollRight = $state(true);
	let isSliderHovered = $state(false);
	let isDragging = $state(false);
	let startX = 0;
	let scrollLeftPos = 0;
	let hasDragged = false;
	let cuisineAutoScrollInterval: any = null;

	function checkScrollPosition() {
		if (!cuisineSliderRef) return;
		canScrollLeft = cuisineSliderRef.scrollLeft > 10;
		canScrollRight =
			cuisineSliderRef.scrollLeft + cuisineSliderRef.clientWidth <
			cuisineSliderRef.scrollWidth - 10;
	}

	function slideCuisines(direction: 'left' | 'right') {
		if (!cuisineSliderRef) return;
		const amount = Math.max(cuisineSliderRef.clientWidth * 0.7, 260);
		cuisineSliderRef.scrollBy({
			left: direction === 'right' ? amount : -amount,
			behavior: 'smooth'
		});
		setTimeout(checkScrollPosition, 350);
	}

	function handleSliderMouseDown(e: MouseEvent) {
		if (!cuisineSliderRef) return;
		isDragging = true;
		hasDragged = false;
		startX = e.pageX - cuisineSliderRef.offsetLeft;
		scrollLeftPos = cuisineSliderRef.scrollLeft;
	}

	function handleSliderMouseMove(e: MouseEvent) {
		if (!isDragging || !cuisineSliderRef) return;
		e.preventDefault();
		const x = e.pageX - cuisineSliderRef.offsetLeft;
		const walk = (x - startX) * 1.5;
		if (Math.abs(walk) > 6) {
			hasDragged = true;
		}
		cuisineSliderRef.scrollLeft = scrollLeftPos - walk;
		checkScrollPosition();
	}

	function handleSliderMouseUp() {
		isDragging = false;
	}

	function handleSliderMouseLeave() {
		isDragging = false;
		isSliderHovered = false;
	}

	function handleCuisineItemClick(cuisineId: string) {
		if (hasDragged) {
			hasDragged = false;
			return;
		}
		goto(`/category/${cuisineId}`);
	}

	// Foodpanda/Rappi Style "Top Brands" Data
	interface TopBrandItem {
		id: string;
		name: string;
		logoType: 'mcdonalds' | 'kfc' | 'kacchi' | 'sultans' | 'chillox' | 'pizzahut' | 'burgerking' | 'dominos' | 'takeout' | 'secretrecipe' | 'cp' | 'bfc';
		query: string;
	}

	const topBrands: TopBrandItem[] = [
		{ id: 'mcdonalds', name: "McDonald's", logoType: 'mcdonalds', query: 'বার্গার' },
		{ id: 'kfc', name: 'KFC', logoType: 'kfc', query: 'কেএফসি' },
		{ id: 'kacchi-bhai', name: 'কাচ্চি ভাই', logoType: 'kacchi', query: 'কাচ্চি ভাই' },
		{ id: 'sultans-dine', name: "Sultan's Dine", logoType: 'sultans', query: 'সুলতান' },
		{ id: 'chillox', name: 'Chillox', logoType: 'chillox', query: 'চিলক্স' },
		{ id: 'pizza-hut', name: 'Pizza Hut', logoType: 'pizzahut', query: 'পিজ্জা হাট' },
		{ id: 'burger-king', name: 'Burger King', logoType: 'burgerking', query: 'বার্গার কিং' },
		{ id: 'dominos', name: "Domino's", logoType: 'dominos', query: 'ডমিনোজ' },
		{ id: 'takeout', name: 'Takeout', logoType: 'takeout', query: 'টেকআউট' },
		{ id: 'secret-recipe', name: 'Secret Recipe', logoType: 'secretrecipe', query: 'সিক্রেট রেসিপি' },
		{ id: 'cp-five-star', name: 'CP Five Star', logoType: 'cp', query: 'সিপি' },
		{ id: 'bfc', name: 'BFC', logoType: 'bfc', query: 'বিএফসি' }
	];

	// Top Brands Slider State
	let brandSliderRef = $state<HTMLDivElement | null>(null);
	let canBrandScrollLeft = $state(false);
	let canBrandScrollRight = $state(true);
	let isBrandSliderHovered = $state(false);
	let isBrandDragging = $state(false);
	let brandStartX = 0;
	let brandScrollLeftPos = 0;
	let hasBrandDragged = false;
	let brandAutoScrollInterval: any = null;
	let selectedBrand = $state<string | null>(null);

	function checkBrandScrollPosition() {
		if (!brandSliderRef) return;
		canBrandScrollLeft = brandSliderRef.scrollLeft > 10;
		canBrandScrollRight =
			brandSliderRef.scrollLeft + brandSliderRef.clientWidth <
			brandSliderRef.scrollWidth - 10;
	}

	function slideBrands(direction: 'left' | 'right') {
		if (!brandSliderRef) return;
		const amount = Math.max(brandSliderRef.clientWidth * 0.7, 260);
		brandSliderRef.scrollBy({
			left: direction === 'right' ? amount : -amount,
			behavior: 'smooth'
		});
		setTimeout(checkBrandScrollPosition, 350);
	}

	function handleBrandSliderMouseDown(e: MouseEvent) {
		if (!brandSliderRef) return;
		isBrandDragging = true;
		hasBrandDragged = false;
		brandStartX = e.pageX - brandSliderRef.offsetLeft;
		brandScrollLeftPos = brandSliderRef.scrollLeft;
	}

	function handleBrandSliderMouseMove(e: MouseEvent) {
		if (!isBrandDragging || !brandSliderRef) return;
		e.preventDefault();
		const x = e.pageX - brandSliderRef.offsetLeft;
		const walk = (x - brandStartX) * 1.5;
		if (Math.abs(walk) > 6) {
			hasBrandDragged = true;
		}
		brandSliderRef.scrollLeft = brandScrollLeftPos - walk;
		checkBrandScrollPosition();
	}

	function handleBrandSliderMouseUp() {
		isBrandDragging = false;
	}

	function handleBrandSliderMouseLeave() {
		isBrandDragging = false;
		isBrandSliderHovered = false;
	}

	function handleBrandClick(brand: TopBrandItem) {
		if (hasBrandDragged) {
			hasBrandDragged = false;
			return;
		}
		goto(`/brand/${brand.id}`);
	}

	// Gradient presets for banners that don't have a bg_gradient
	const gradientPresets = [
		'from-violet-900 via-indigo-900 to-slate-900',
		'from-slate-950 via-emerald-950 to-slate-900',
		'from-amber-950 via-orange-950 to-slate-900'
	];
	const accentPillPresets = [
		'bg-violet-500/20 text-violet-200 border-violet-400/30',
		'bg-emerald-500/20 text-emerald-200 border-emerald-400/30',
		'bg-amber-500/20 text-amber-200 border-amber-400/30'
	];

	let campaignDealRestaurants = $derived(
		restaurants.length > 0
			? restaurants.slice(0, 6).map((r, idx) => ({
					id: r.id,
					name: r.business_name,
					rating: r.rating_avg || 4.8,
					totalReviews: `${r.rating_count || 500}+`,
					deliveryTime: `From ${r.prep_time_avg || 20} min`,
					priceLevel: '৳৳',
					cuisine: r.business_type === 'restaurant' ? 'রেস্তোরাঁ' : 'মার্ট',
					imageUrl: r.banner_url || 'https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80',
					discountText: idx === 0 ? 'ফ্রি ডেলিভারি' : '২৫% ছাড়'
			  }))
			: undefined
	);

	// Build cuisine list from API (with hardcoded fallback)
	const fallbackCuisines = [
		{ id: 'ALL', name: 'সকল খাবার', filter: '', icon: UtensilsCrossed },
		{ id: 'biryani', name: 'কাচ্চি ও বিরিয়ানি', filter: 'কাচ্চি', icon: Flame },
		{ id: 'burger', name: 'জুসি বার্গার', filter: 'বার্গার', icon: Sandwich },
		{ id: 'pizza', name: 'পিজ্জা ও পাস্তা', filter: 'পিজ্জা', icon: Pizza },
		{ id: 'chicken', name: 'ফ্রাইড চিকেন ও রোস্ট', filter: 'মোরগ', icon: Drumstick },
		{ id: 'rezala', name: 'শাহী রেজালা ও কারি', filter: 'রেজালা', icon: UtensilsCrossed },
		{ id: 'chinese', name: 'চাইনিজ ও স্যুপ', filter: 'স্যুপ', icon: Soup },
		{ id: 'dessert', name: 'মিষ্টি ও ডেজার্ট', filter: 'মিষ্টি', icon: Cake },
		{ id: 'beverage', name: 'চা, কফি ও ড্রিংকস', filter: 'কফি', icon: Coffee },
		{ id: 'rice', name: 'রাইস ডিশ ও পোলাও', filter: 'রাইস', icon: UtensilsCrossed },
		{ id: 'shawarma', name: 'শর্মা ও রোলস', filter: 'বার্গার', icon: Sandwich },
		{ id: 'khichuri', name: 'খিচুড়ি ও ভুনা মাংস', filter: 'কাচ্চি', icon: Flame },
		{ id: 'sweets', name: 'মিষ্টি ও দই', filter: 'মিষ্টি', icon: Cake },
		{ id: 'mart', name: '১০-মি. এক্সপ্রেস মার্ট', filter: 'দুধ', icon: Zap }
	];

	let cuisines = $derived.by(() => {
		if (apiCuisines.length > 0) {
			const items: typeof fallbackCuisines = [
				{ id: 'ALL', name: 'সকল খাবার', filter: '', icon: UtensilsCrossed }
			];
			apiCuisines.forEach((c) => {
				items.push({
					id: c.slug,
					name: c.name_bn || c.name,
					filter: c.name_bn || c.name,
					icon: UtensilsCrossed
				});
			});
			return items;
		}
		return fallbackCuisines;
	});


	async function loadPlatformData() {
		try {
			loading = true;
			loadingDishes = true;
			const lat = userLocation.lat ?? 23.7461;
			const lng = userLocation.lng ?? 90.3742;
			const martParam = isMartMode ? '&business_type=GROCERY_MART' : '';

			const [restRes, bannerRes, cuisineRes, campaignRes] = await Promise.all([
				api.get<RestaurantNearby[]>(`/restaurants/nearby?lat=${lat}&lng=${lng}&radius_km=15${martParam}`).catch(() => ({ success: true, message: '', data: [] as RestaurantNearby[] })),
				api.get<ApiBanner[]>('/orders/banners').catch(() => null),
				api.get<ApiCuisineTag[]>('/restaurants/cuisines').catch(() => null),
				api.get<ApiCampaign[]>('/orders/campaigns').catch(() => null)
			]);

			if (bannerRes?.success && Array.isArray(bannerRes.data) && bannerRes.data.length > 0) {
				apiBanners = bannerRes.data;
			}
			if (cuisineRes?.success && Array.isArray(cuisineRes.data) && cuisineRes.data.length > 0) {
				apiCuisines = cuisineRes.data;
			}
			if (campaignRes?.success && Array.isArray(campaignRes.data) && campaignRes.data.length > 0) {
				apiCampaigns = campaignRes.data;
			}

			if (restRes?.success && Array.isArray(restRes.data)) {
				restaurants = restRes.data;
			}
			// Restaurants ready immediately without waiting for dish menus
			loading = false;

			// Fetch dish menus asynchronously in background
			const activeRestaurants = restaurants.length > 0 ? restaurants : fallbackRestaurants;
			const targetRestaurants = activeRestaurants.slice(0, 8);
			const dishList: TrendingDish[] = [];
			const menuPromises = targetRestaurants.map((r) =>
				api
					.get<CategoryWithItems[]>(`/restaurants/${r.id}/menu`)
					.then((mRes) => {
						if (mRes?.success && Array.isArray(mRes.data)) {
							mRes.data.forEach((cat) => {
								cat?.products?.forEach((it) => {
									if (it) {
										dishList.push({
											id: it.id,
											restaurantId: r.id,
											restaurantName: r.business_name,
											name: it.name_bn || it.name,
											description: it.description_bn || it.description,
											basePrice: Math.round((it.price || 0) / 100),
											discountPrice: it.compare_at_price ? Math.round(it.compare_at_price / 100) : 0,
											imageUrl:
												it.image_urls?.[0] ||
												'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600&auto=format&fit=crop&q=80'
										});
									}
								});
							});
						}
					})
					.catch(() => {})
			);

			Promise.all(menuPromises).then(() => {
				if (dishList.length > 0) {
					trendingDishes = dishList;
				}
				loadingDishes = false;
			});

			// AI features (non-blocking)
			Promise.all([
				api.get<AIRecommendation[]>(`/ai/recommendations?lat=${lat}&lng=${lng}&limit=6`).catch(() => null),
				api.get<AITrendingItem[]>('/ai/trending?limit=8').catch(() => null)
			]).then(([recRes, trendRes]) => {
				if (recRes?.success && recRes.data) aiRecommendations = Array.isArray(recRes.data) ? recRes.data : [];
				if (trendRes?.success && trendRes.data) aiTrending = Array.isArray(trendRes.data) ? trendRes.data : [];
			});
		} catch (err) {
			console.warn('loadPlatformData error:', err);
			if (restaurants.length === 0) {
				toast.error('রেস্তোরাঁ ও মেনু লোড করতে সমস্যা হয়েছে');
			}
		} finally {
			loading = false;
		}
	}

	function trackBannerClick(bannerId: number) {
		api.post(`/orders/banners/${bannerId}/click`, {}).catch(() => {});
	}

	function setLocation(hub: (typeof locationHubs)[0]) {
		const fullAddress = hub.name.includes('ঢাকা') || hub.name.includes('নীলফামারী') || hub.name.includes('রংপুর')
			? hub.name
			: `${hub.name}, বাংলাদেশ`;
		userLocation.setLocation(fullAddress, hub.lat, hub.lng, hub.name);
		showLocationModal = false;
		toast.success(`ডেলিভারি লোকেশন নির্ধারিত হয়েছে: ${hub.name}`);
	}

	function handleLocationChanged(address: string, lat: number, lng: number) {
		const area = userLocation.extractAreaFromAddress(address);
		userLocation.setLocation(address, lat, lng, area);
	}

	function toggleFavorite(id: string) {
		favoriteStoreIds[id] = !favoriteStoreIds[id];
		if (favoriteStoreIds[id]) {
			toast.success('পছন্দের রেস্তোরাঁ তালিকায় যুক্ত হয়েছে!');
		}
	}

	function handleAddToCart(dish: TrendingDish) {
		const price = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice;
		const added = cart.addItem(
			dish.restaurantId,
			dish.restaurantName,
			{
				id: dish.id,
				name: dish.name,
				price: price
			},
			1,
			[]
		);

		if (added) {
			toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`, {
				action: {
					label: 'কার্ট দেখুন',
					onClick: () => {
						window.location.href = '/cart';
					}
				}
			});
		}
	}

	function filterByCuisine(cuisineId: string) {
		if (selectedCuisine === cuisineId) {
			selectedCuisine = 'ALL';
			toast.info('সব খাবার প্রদর্শিত হচ্ছে');
		} else {
			selectedCuisine = cuisineId;
			const target = cuisines.find((c) => c.id === cuisineId);
			if (target) {
				toast.info(`ফিল্টার করা হচ্ছে: ${target.name}`);
			}
			const el = document.getElementById('restaurants');
			if (el) el.scrollIntoView({ behavior: 'smooth' });
		}
	}

	// Filtered Restaurants based on search, cuisine, and mart mode
	let filteredRestaurants = $derived.by(() => {
		let list = restaurants;

		// In Turbo Mart mode: show only grocery/mart type merchants
		if (isMartMode) {
			const martTypes = ['grocery_mart', 'GROCERY_MART', 'grocery', 'mart', 'supermart', 'pharmacy', 'convenience'];
			list = list.filter((r) =>
				martTypes.some((t) => r.business_type?.toLowerCase().includes(t.toLowerCase()))
			);
		}

		if (selectedCuisine !== 'ALL') {
			const target = cuisines.find((c) => c.id === selectedCuisine);
			if (target && target.filter) {
				const f = target.filter.toLowerCase();
				list = list.filter(
					(r) =>
						r.business_name.toLowerCase().includes(f) ||
						(r.description && r.description.toLowerCase().includes(f))
				);
			}
		}

		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(r) =>
					r.business_name.toLowerCase().includes(q) ||
					(r.description && r.description.toLowerCase().includes(q))
			);
		}

		return list;
	});

	// Filtered Dishes based on search and cuisine
	let filteredDishes = $derived.by(() => {
		let list = trendingDishes;

		if (selectedCuisine !== 'ALL') {
			const target = cuisines.find((c) => c.id === selectedCuisine);
			if (target && target.filter) {
				const f = target.filter.toLowerCase();
				list = list.filter(
					(d) =>
						d.name.toLowerCase().includes(f) ||
						(d.description && d.description.toLowerCase().includes(f))
				);
			}
		}

		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(d) =>
					d.name.toLowerCase().includes(q) ||
					(d.description && d.description.toLowerCase().includes(q))
			);
		}

		return list;
	});

	let lastFetchedCoords = '';

	// Reactively re-load whenever GPS location or mart mode changes
	$effect(() => {
		const lat = userLocation.lat;
		const lng = userLocation.lng;
		const martFlag = isMartMode ? '_mart' : '';
		const coordKey = `${lat.toFixed(4)},${lng.toFixed(4)}${martFlag}`;
		if (coordKey !== lastFetchedCoords) {
			lastFetchedCoords = coordKey;
			loadPlatformData();
		}
	});

	onMount(() => {
		loadPlatformData();

		cuisineAutoScrollInterval = setInterval(() => {
			if (isSliderHovered || isDragging || !cuisineSliderRef) return;
			if (
				cuisineSliderRef.scrollLeft + cuisineSliderRef.clientWidth >=
				cuisineSliderRef.scrollWidth - 15
			) {
				cuisineSliderRef.scrollTo({ left: 0, behavior: 'smooth' });
			} else {
				cuisineSliderRef.scrollBy({ left: 220, behavior: 'smooth' });
			}
			setTimeout(checkScrollPosition, 400);
		}, 3500);

		brandAutoScrollInterval = setInterval(() => {
			if (isBrandSliderHovered || isBrandDragging || !brandSliderRef) return;
			if (
				brandSliderRef.scrollLeft + brandSliderRef.clientWidth >=
				brandSliderRef.scrollWidth - 15
			) {
				brandSliderRef.scrollTo({ left: 0, behavior: 'smooth' });
			} else {
				brandSliderRef.scrollBy({ left: 240, behavior: 'smooth' });
			}
			setTimeout(checkBrandScrollPosition, 400);
		}, 4200);
	});

	onDestroy(() => {
		if (cuisineAutoScrollInterval) clearInterval(cuisineAutoScrollInterval);
		if (brandAutoScrollInterval) clearInterval(brandAutoScrollInterval);
	});
</script>

<svelte:head>
	<title>KAZI SuperApp | ফুড, ১০-মিনিট টার্বো মার্ট ও পার্সেল কুরিয়ার</title>
</svelte:head>

<div class="min-h-screen pb-20 space-y-8 bg-slate-50 dark:bg-[#0a0a1a] text-slate-900 dark:text-white transition-colors duration-200 relative overflow-hidden">
	<!-- ========================================== -->
	<!-- 1. GLASS SEARCH & LOCATION CONTEXT BAR     -->
	<!-- ========================================== -->
	<section class="relative z-10 bg-white/95 dark:bg-white/[0.04] backdrop-blur-2xl border-b border-slate-200/90 dark:border-white/[0.06] py-2.5 sm:py-3.5 shadow-2xs dark:shadow-none transition-colors">
		<div class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8">
			<div class="flex items-center justify-between gap-2 sm:gap-4">
				<!-- Left: Location Selector Pill -->
				<div class="relative flex items-center gap-1.5 shrink-0">
					<span class="text-xs font-bold text-slate-500 dark:text-slate-400 hidden md:inline">ডেলিভারি লোকেশন:</span>
					<button
						type="button"
						onclick={() => (showLocationModal = true)}
						class="flex items-center gap-1.5 px-3 py-2 sm:px-3.5 sm:py-2 rounded-full bg-slate-100 hover:bg-slate-200/80 dark:bg-white/[0.06] dark:hover:bg-white/[0.1] text-slate-800 dark:text-white text-xs font-bold transition-all border border-slate-200 dark:border-white/[0.08] cursor-pointer shrink-0 hover:border-cyan-400/30 hover:shadow-[0_0_15px_rgba(34,211,238,0.1)]"
					>
						<MapPin class="w-3.5 h-3.5 text-cyan-600 dark:text-cyan-400 shrink-0" />
						<span class="truncate max-w-[90px] sm:max-w-[160px]">{userLocation.areaName || currentLocationName}</span>
						<ChevronDown class="w-3 h-3 text-slate-400 dark:text-slate-500 shrink-0" />
					</button>
				</div>

				<!-- Right: Search Bar Trigger -->
				<div class="flex-1 max-w-xl">
					<div
						role="button"
						tabindex="0"
						onclick={() => searchModal.open(searchQuery)}
						onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && searchModal.open(searchQuery)}
						class="w-full flex items-center justify-between gap-2 px-3 sm:px-4 py-2 sm:py-2.5 rounded-full bg-slate-100 hover:bg-slate-200/70 dark:bg-white/[0.06] dark:hover:bg-white/[0.1] border border-slate-200 dark:border-white/[0.08] text-xs text-left group transition-all cursor-pointer hover:border-violet-400/30 hover:shadow-[0_0_20px_rgba(139,92,246,0.1)]"
					>
						<div class="flex items-center gap-2 min-w-0">
							<Search class="w-4 h-4 text-slate-400 dark:text-slate-500 group-hover:text-violet-500 dark:group-hover:text-violet-400 transition-colors shrink-0" />
							<span class="truncate text-slate-500 dark:text-slate-400 font-medium text-[11px] sm:text-xs">
								{searchQuery ? searchQuery : 'খাবার বা রেস্তোরাঁ খুঁজুন...'}
							</span>
						</div>

						<div class="flex items-center gap-1 shrink-0">
							{#if searchQuery}
								<button
									type="button"
									onclick={(e) => {
										e.stopPropagation();
										searchQuery = '';
										searchModal.searchQuery = '';
									}}
									class="w-5 h-5 rounded-full bg-slate-200 dark:bg-white/10 hover:bg-slate-300 dark:hover:bg-white/20 text-slate-600 dark:text-slate-400 flex items-center justify-center text-xs shrink-0 cursor-pointer"
									aria-label="Clear search"
								>
									<X class="w-3 h-3" />
								</button>
							{/if}

							<!-- Direct Voice Search Button -->
							<button
								type="button"
								onclick={(e) => {
									e.stopPropagation();
									searchModal.openWithVoice();
								}}
								title="ভয়েসে বলুন (যেমন: কাচ্চি)"
								class="p-1.5 rounded-full hover:bg-red-50 dark:hover:bg-red-950/40 text-slate-500 hover:text-red-500 dark:text-slate-400 dark:hover:text-red-400 transition-colors cursor-pointer"
								aria-label="ভয়েস সার্চ"
							>
								<Mic class="w-3.5 h-3.5" />
							</button>

							<!-- Direct Image Search Button -->
							<button
								type="button"
								onclick={(e) => {
									e.stopPropagation();
									searchModal.openWithImage();
								}}
								title="ছবি দিয়ে খুঁজুন"
								class="p-1.5 rounded-full hover:bg-violet-50 dark:hover:bg-violet-950/40 text-slate-500 hover:text-[#5B4DFF] dark:text-slate-400 dark:hover:text-violet-400 transition-colors cursor-pointer"
								aria-label="ছবি সার্চ"
							>
								<Camera class="w-3.5 h-3.5" />
							</button>

							{#if !searchQuery}
								<span class="hidden sm:inline-flex px-1.5 py-0.5 rounded-md bg-slate-200/80 dark:bg-white/[0.06] text-[10px] font-bold text-slate-500 dark:text-slate-400 border border-slate-300 dark:border-white/[0.08] shrink-0 ml-1">
									Ctrl K
								</span>
							{/if}
						</div>
					</div>
				</div>

				<!-- Trust Highlights (Desktop) -->
				<div class="hidden lg:flex items-center gap-3 text-xs font-bold shrink-0">
					<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-violet-500/10 text-violet-700 dark:text-violet-400 border border-violet-500/20">
						<Clock class="w-3.5 h-3.5" />
						<span>২৫-৩৫ মিনিট ডেলিভারি</span>
					</div>
					<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border border-emerald-500/20">
						<ShieldCheck class="w-3.5 h-3.5" />
						<span>১০০% হালাল</span>
					</div>
				</div>
			</div>
		</div>
	</section>

	<div class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-6 sm:space-y-7">
		<!-- ========================================== -->
		<!-- TURBO MART HERO BANNER (mart mode only)   -->
		<!-- ========================================== -->
		{#if isMartMode}
			<section class="rounded-3xl overflow-hidden relative p-6 sm:p-8 bg-white dark:bg-white/[0.04] backdrop-blur-2xl border border-slate-200/90 dark:border-white/[0.08] shadow-sm dark:shadow-none transition-all">
				<!-- Subtle ambient glows matching homepage -->
				<div class="absolute -right-16 -top-16 w-72 h-72 rounded-full bg-emerald-500/10 dark:bg-emerald-500/15 blur-3xl pointer-events-none"></div>
				<div class="absolute -left-10 -bottom-10 w-64 h-64 rounded-full bg-violet-500/10 dark:bg-violet-600/15 blur-3xl pointer-events-none"></div>
				<div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-96 h-96 rounded-full bg-cyan-400/5 dark:bg-cyan-500/10 blur-3xl pointer-events-none"></div>

				<!-- Subtle radial dots pattern matching homepage -->
				<div class="absolute inset-0 opacity-[0.04] dark:opacity-[0.06] pointer-events-none" style="background-image: radial-gradient(circle at 20% 50%, currentColor 1px, transparent 1px), radial-gradient(circle at 80% 20%, currentColor 1px, transparent 1px); background-size: 60px 60px;"></div>

				<div class="relative z-10 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
					<div class="space-y-2.5">
						<div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-500/10 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 text-xs font-bold backdrop-blur-md border border-emerald-500/25">
							<Zap class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
							<span>এক্সপ্রেস ডেলিভারি মোড সক্রিয়</span>
						</div>
						<div class="flex items-center gap-2.5 flex-wrap">
							<h2 class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white leading-tight">
								⚡ টার্বো মার্ট
							</h2>
							<span class="text-[11px] font-black px-2.5 py-0.5 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300 border border-[#5B4DFF]/20">
								১০ মিনিট
							</span>
						</div>
						<p class="text-slate-600 dark:text-slate-300 text-xs sm:text-sm font-medium max-w-md leading-relaxed">
							মাত্র <span class="font-black text-slate-900 dark:text-white">১০ মিনিটে</span> গ্রোসারি, ফার্মেসি ও দৈনন্দিন প্রয়োজনীয় পণ্য ডেলিভারি — <span class="text-[#5B4DFF] dark:text-violet-400 font-bold">{userLocation.areaName || 'আপনার এলাকায়'}</span>
						</p>
						<div class="flex items-center gap-2 flex-wrap pt-1">
							<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100/90 dark:bg-white/[0.06] text-slate-700 dark:text-slate-300 text-[11px] sm:text-xs font-bold border border-slate-200/90 dark:border-white/[0.08] shadow-2xs">
								<ShieldCheck class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" /> ১০০% হালাল পণ্য
							</span>
							<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100/90 dark:bg-white/[0.06] text-slate-700 dark:text-slate-300 text-[11px] sm:text-xs font-bold border border-slate-200/90 dark:border-white/[0.08] shadow-2xs">
								<Bike class="w-3.5 h-3.5 text-cyan-600 dark:text-cyan-400" /> লাইভ ট্র্যাকিং
							</span>
							<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100/90 dark:bg-white/[0.06] text-slate-700 dark:text-slate-300 text-[11px] sm:text-xs font-bold border border-slate-200/90 dark:border-white/[0.08] shadow-2xs">
								<Check class="w-3.5 h-3.5 text-violet-600 dark:text-violet-400" /> নো মিনিমাম অর্ডার
							</span>
						</div>
					</div>
					<div class="flex flex-col items-start sm:items-end gap-3 shrink-0">
						<div class="text-5xl font-black select-none">🛒</div>
						<a
							href="/"
							class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200/80 dark:bg-white/[0.08] dark:hover:bg-white/[0.14] text-slate-800 dark:text-white font-bold text-xs transition-all border border-slate-200 dark:border-white/[0.1] shadow-2xs hover:scale-102"
						>
							<Store class="w-3.5 h-3.5 text-[#5B4DFF]" />
							রেস্তোরাঁ ফুডে ফিরুন
						</a>
					</div>
				</div>

				{#if filteredRestaurants.length === 0 && !loading}
					<div class="mt-5 p-5 rounded-2xl bg-slate-50/90 dark:bg-white/[0.02] border border-slate-200/90 dark:border-white/[0.08] text-center space-y-1">
						<p class="text-slate-900 dark:text-white font-bold text-sm">আপনার এলাকায় এখনো টার্বো মার্ট সার্ভিস চালু হয়নি</p>
						<p class="text-slate-500 dark:text-slate-400 text-xs">শীঘ্রই {userLocation.areaName || 'আপনার এলাকায়'} আসছে! আপাতত রেস্তোরাঁ অর্ডার করুন</p>
						<a href="/" class="inline-flex items-center gap-1.5 mt-3 px-4 py-2 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 text-white font-bold text-xs transition-all shadow-xs">
							<Store class="w-3.5 h-3.5" /> রেস্তোরাঁ ব্রাউজ করুন
						</a>
					</div>
				{/if}
			</section>
		{/if}

		<!-- ========================================== -->
		<!-- 2. COMPACT CLEAN CUISINES SLIDER           -->
		<!-- ========================================== -->
		<section class="space-y-1.5">
			<!-- Slider Track Wrapper with Floating Navigation Buttons -->
			<div class="relative group/slider">
				<!-- Left Floating Circular Button -->
				{#if canScrollLeft}
					<button
						type="button"
						onclick={() => slideCuisines('left')}
						aria-label="Previous cuisines"
						class="absolute -left-2 sm:-left-3 top-1/2 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
					>
						<ArrowLeft class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
					</button>
				{/if}

				{#if canScrollRight}
					<button
						type="button"
						onclick={() => slideCuisines('right')}
						aria-label="Next cuisines"
						class="absolute -right-2 sm:-right-3 top-1/2 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
					>
						<ArrowRight class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
					</button>
				{/if}

				<!-- Scrollable Track -->
				<div
					bind:this={cuisineSliderRef}
					onscroll={checkScrollPosition}
					onmouseenter={() => (isSliderHovered = true)}
					onmouseleave={handleSliderMouseLeave}
					ontouchstart={() => (isSliderHovered = true)}
					ontouchend={() => (isSliderHovered = false)}
					onmousedown={handleSliderMouseDown}
					onmousemove={handleSliderMouseMove}
					onmouseup={handleSliderMouseUp}
					class="flex items-center gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none {isDragging ? 'cursor-grabbing scroll-auto' : 'cursor-grab scroll-smooth'}"
					style="scroll-behavior: {isDragging ? 'auto' : 'smooth'}; -webkit-overflow-scrolling: touch;"
				>
					{#each activeSliderItems as cuisine}
						<button
							type="button"
							onclick={() => handleCuisineItemClick(cuisine.id)}
							class="flex flex-col items-center flex-shrink-0 w-16 sm:w-20 group text-center cursor-pointer transition-transform duration-150 active:scale-95"
						>
							<div
								class="w-13 h-13 sm:w-16 sm:h-16 rounded-2xl overflow-hidden border transition-all duration-200 relative flex items-center justify-center p-0.5 group-hover:scale-108 {selectedCuisine === cuisine.id ? 'border-cyan-500 ring-2 ring-cyan-400/40 shadow-sm dark:shadow-[0_0_15px_rgba(34,211,238,0.3)] bg-cyan-50 dark:bg-cyan-500/10' : 'border-slate-200 dark:border-white/[0.08] bg-white dark:bg-white/[0.04] shadow-2xs group-hover:border-violet-400/30 group-hover:shadow-sm'}"
							>
								<img
									src={cuisine.imageUrl}
									alt={cuisine.title}
									loading="lazy"
									class="w-full h-full object-cover rounded-xl pointer-events-none"
								/>
							</div>
							<span
								class="mt-1 text-[11px] sm:text-xs font-semibold text-center transition-colors truncate max-w-full px-0.5 {selectedCuisine === cuisine.id ? 'text-cyan-600 dark:text-cyan-400 font-bold' : 'text-slate-600 dark:text-slate-400 group-hover:text-violet-600 dark:group-hover:text-violet-400'}"
							>
								{cuisine.title}
							</span>
						</button>
					{/each}
				</div>
			</div>
		</section>

		<!-- ========================================== -->
		<!-- 2.3 PROMOTIONAL OFFER CAMPAIGN SLIDER     -->
		<!-- ========================================== -->
		{#if apiCampaigns.length > 0}
			{@const camp = apiCampaigns[0]}
			<OfferCampaignSlider
				title={camp.type === 'percentage' ? `Get ${camp.value / 100}% off` : camp.type === 'free_delivery' ? 'Free Delivery!' : `৳${camp.value / 100} off`}
				subtitle="Use code {camp.code}{camp.max_discount ? `, Max Tk ${camp.max_discount / 100}` : ''}{camp.min_order_amount ? `, Min order Tk ${camp.min_order_amount / 100}` : ''}"
				discountPercent={camp.type === 'percentage' ? camp.value / 100 : 0}
				restaurants={campaignDealRestaurants}
			/>
		{:else}
			<OfferCampaignSlider restaurants={campaignDealRestaurants} />
		{/if}

		<!-- ========================================== -->
		<!-- 2.5 COMPACT CLEAN TOP BRANDS SLIDER        -->
		<!-- ========================================== -->
		<section class="space-y-2 pt-0.5">
			<div class="flex items-center justify-between">
				<h2 class="text-base sm:text-lg font-black tracking-tight text-slate-900 dark:text-white flex items-center gap-2">
					<Sparkles class="w-4 h-4 text-amber-500 dark:text-amber-400" />
					সেরা ১০টি পছন্দের ব্র্যান্ড!
				</h2>
			</div>

			<!-- Slider Track Wrapper with Floating Navigation Buttons -->
			<div class="relative group/brand-slider">
				{#if canBrandScrollLeft}
					<button
						type="button"
						onclick={() => slideBrands('left')}
						aria-label="Previous brands"
						class="absolute -left-2 sm:-left-3 top-7 sm:top-8 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
					>
						<ArrowLeft class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
					</button>
				{/if}

				{#if canBrandScrollRight}
					<button
						type="button"
						onclick={() => slideBrands('right')}
						aria-label="Next brands"
						class="absolute -right-2 sm:-right-3 top-7 sm:top-8 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
					>
						<ArrowRight class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
					</button>
				{/if}

				<!-- Scrollable Track -->
				<div
					bind:this={brandSliderRef}
					onscroll={checkBrandScrollPosition}
					onmouseenter={() => (isBrandSliderHovered = true)}
					onmouseleave={handleBrandSliderMouseLeave}
					ontouchstart={() => (isBrandSliderHovered = true)}
					ontouchend={() => (isBrandSliderHovered = false)}
					onmousedown={handleBrandSliderMouseDown}
					onmousemove={handleBrandSliderMouseMove}
					onmouseup={handleBrandSliderMouseUp}
					class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none {isBrandDragging ? 'cursor-grabbing scroll-auto' : 'cursor-grab scroll-smooth'}"
					style="scroll-behavior: {isBrandDragging ? 'auto' : 'smooth'}; -webkit-overflow-scrolling: touch;"
				>
					{#each topBrands as brand}
						<button
							type="button"
							onclick={() => handleBrandClick(brand)}
							class="flex flex-col items-center flex-shrink-0 w-20 sm:w-24 group text-center cursor-pointer transition-transform duration-150 active:scale-95"
						>
								<div
								class="w-14 h-14 sm:w-16 sm:h-16 rounded-full overflow-hidden border transition-all duration-200 relative flex items-center justify-center shadow-2xs group-hover:scale-108 {selectedBrand === brand.id ? 'border-violet-500 ring-2 ring-violet-400/40 shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]' : 'border-slate-200 dark:border-white/[0.1] bg-white dark:bg-slate-900 group-hover:border-violet-400/30 group-hover:shadow-[0_0_12px_rgba(139,92,246,0.15)]'}"
							>
								{#if brand.logoType === 'mcdonalds'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#DA291C] p-2.5">
										<path d="M22 80V50c0-12 7-22 18-22 10 0 16 8 18 18 2-10 8-18 18-18 11 0 18 10 18 22v30h-7V50c0-9-5-16-13-16s-13 7-13 16v30h-6V50c0-9-5-16-13-16s-13 7-13 16v30h-7z" fill="#FFC72C"/>
									</svg>
								{:else if brand.logoType === 'kfc'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#1a1a2e] border border-white/10 p-0.5">
										<circle cx="50" cy="50" r="48" fill="#A3080C"/>
										<rect x="26" y="2" width="15" height="96" fill="white"/>
										<rect x="59" y="2" width="15" height="96" fill="white"/>
										<circle cx="50" cy="50" r="26" fill="white"/>
										<text x="50" y="57" font-family="Arial, sans-serif" font-weight="900" font-size="18" fill="#A3080C" text-anchor="middle">KFC</text>
									</svg>
								{:else if brand.logoType === 'kacchi'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#181510] p-1">
										<circle cx="50" cy="50" r="44" fill="#241B10" stroke="#D4AF37" stroke-width="2"/>
										<text x="50" y="44" font-family="'Hind Siliguri', sans-serif" font-weight="900" font-size="12" fill="#D4AF37" text-anchor="middle">কাচ্চি ভাই</text>
										<text x="50" y="62" font-family="Arial, sans-serif" font-weight="800" font-size="7.5" fill="#F5DEB3" text-anchor="middle">KACCHI BHAI</text>
									</svg>
								{:else if brand.logoType === 'sultans'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#3D0A13] p-1">
										<circle cx="50" cy="50" r="44" fill="#58081A" stroke="#E6C280" stroke-width="2"/>
										<text x="50" y="44" font-family="'Hind Siliguri', sans-serif" font-weight="900" font-size="10.5" fill="#E6C280" text-anchor="middle">সুলতান্স ডাইন</text>
										<text x="50" y="62" font-family="Arial, sans-serif" font-weight="800" font-size="7" fill="#FFF8E7" text-anchor="middle">SULTAN'S DINE</text>
									</svg>
								{:else if brand.logoType === 'chillox'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-black p-1">
										<circle cx="50" cy="50" r="44" fill="#141414" stroke="#FFD200" stroke-width="2"/>
										<text x="50" y="56" font-family="Impact, Arial, sans-serif" font-weight="900" font-size="14" fill="#FFD200" text-anchor="middle">CHILLOX</text>
									</svg>
								{:else if brand.logoType === 'pizzahut'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#EE3124] p-1">
										<circle cx="50" cy="50" r="44" fill="#EE3124"/>
										<path d="M20 50 Q50 34 80 50 L75 60 Q50 48 25 60 Z" fill="#FFC836"/>
										<text x="50" y="75" font-family="Arial, sans-serif" font-weight="900" font-size="11" fill="white" text-anchor="middle">PIZZA HUT</text>
									</svg>
								{:else if brand.logoType === 'burgerking'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#005A9C] p-1">
										<circle cx="50" cy="50" r="44" fill="#D62300"/>
										<ellipse cx="50" cy="36" rx="30" ry="11" fill="#FBB034"/>
										<ellipse cx="50" cy="64" rx="30" ry="11" fill="#FBB034"/>
										<text x="50" y="53" font-family="Arial, sans-serif" font-weight="900" font-size="10" fill="white" text-anchor="middle">BURGER KING</text>
									</svg>
								{:else if brand.logoType === 'dominos'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#006491] p-1">
										<g transform="translate(30, 24) rotate(45)">
											<rect x="0" y="0" width="22" height="22" rx="4" fill="#E31837"/>
											<circle cx="11" cy="11" r="3.5" fill="white"/>
											<rect x="25" y="0" width="22" height="22" rx="4" fill="#006491"/>
											<circle cx="31" cy="6" r="3.5" fill="white"/>
											<circle cx="41" cy="16" r="3.5" fill="white"/>
										</g>
									</svg>
								{:else if brand.logoType === 'takeout'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#2B1B17] p-1">
										<circle cx="50" cy="50" r="44" fill="#3D2B1F" stroke="#E5A65E" stroke-width="2"/>
										<text x="50" y="55" font-family="Arial, sans-serif" font-weight="900" font-size="13" fill="#E5A65E" text-anchor="middle">TAKEOUT</text>
									</svg>
								{:else if brand.logoType === 'secretrecipe'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#C8102E] p-1">
										<text x="50" y="44" font-family="Arial, sans-serif" font-weight="900" font-size="10.5" fill="white" text-anchor="middle">Secret</text>
										<text x="50" y="60" font-family="Arial, sans-serif" font-weight="900" font-size="10.5" fill="white" text-anchor="middle">Recipe</text>
									</svg>
								{:else if brand.logoType === 'cp'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#E51B24] p-1">
										<circle cx="50" cy="50" r="40" fill="#FEE300"/>
										<text x="50" y="58" font-family="Arial, sans-serif" font-weight="900" font-size="22" fill="#E51B24" text-anchor="middle">CP</text>
									</svg>
								{:else if brand.logoType === 'bfc'}
									<svg viewBox="0 0 100 100" class="w-full h-full rounded-full bg-[#ED1C24] p-1">
										<circle cx="50" cy="50" r="44" fill="#ED1C24"/>
										<text x="50" y="57" font-family="Arial, sans-serif" font-weight="900" font-size="22" fill="white" text-anchor="middle">BFC</text>
									</svg>
								{/if}
							</div>

							<div class="mt-1.5 w-full px-1.5 py-0.5 rounded-lg bg-slate-100 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] group-hover:bg-violet-50 dark:group-hover:bg-violet-500/10 group-hover:border-violet-400/20 transition-all text-center">
								<span class="text-[11px] sm:text-xs font-bold text-violet-700 dark:text-violet-400 block truncate">
									{brand.name}
								</span>
							</div>
						</button>
					{/each}
				</div>
			</div>
		</section>

		<!-- ========================================== -->
		<!-- RAPPI CIRCULAR CUISINE TAXONOMY RAIL       -->
		<!-- ========================================== -->
		<section class="space-y-2.5">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-1">
				<div class="flex items-center gap-2">
					<UtensilsCrossed class="w-4 h-4 text-violet-600 dark:text-violet-400" />
					<h2 class="text-base font-black text-slate-900 dark:text-white tracking-tight">জনপ্রিয় কুজিন ও খাবারের ধরন</h2>
				</div>
				<span class="text-[11px] sm:text-xs text-slate-500 dark:text-slate-400">পছন্দের খাবার বেছে নিতে ক্যাটাগরিতে ক্লিক করুন</span>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none">
				{#each cuisines as c}
					{@const IconComp = c.icon}
					<button
						onclick={() => filterByCuisine(c.id)}
						class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all border cursor-pointer shrink-0 active:scale-95 shadow-2xs dark:shadow-none {selectedCuisine === c.id ? 'bg-gradient-to-r from-violet-600 to-cyan-500 text-white border-transparent shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]' : 'bg-white dark:bg-white/[0.05] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-white/[0.08] hover:border-violet-400/40 hover:bg-slate-50 dark:hover:bg-white/[0.08] hover:text-violet-600 dark:hover:text-violet-400'}"
					>
						<IconComp class="w-3.5 h-3.5 {selectedCuisine === c.id ? 'text-white' : 'text-violet-500 dark:text-violet-400'}" />
						<span>{c.name}</span>
					</button>
				{/each}
			</div>
		</section>

		<!-- ========================================== -->
		<!-- 7. RAPPI RESTAURANT CARDS GRID             -->
		<!-- ========================================== -->
		<section id="restaurants" class="space-y-4">
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-1">
				<div>
					<h2 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Store class="w-4 h-4 sm:w-5 sm:h-5 text-violet-600 dark:text-violet-400" />
						<span>{isMartMode ? 'আপনার এলাকায় সেরা ও দ্রুততম মার্ট' : 'আপনার এলাকায় সেরা ও জনপ্রিয় রেস্তোরাঁ'}</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{#if loading && filteredRestaurants.length === 0}
							{isMartMode ? 'মার্ট খোঁজা হচ্ছে...' : 'রেস্তোরাঁ খোঁজা হচ্ছে...'}
						{:else}
							{currentLocationName}-এ {filteredRestaurants.length}টি {isMartMode ? 'মার্ট ও গ্রোসারি শপ' : 'রেস্তোরাঁ ও আউটলেট'} সরাসরি অর্ডার গ্রহণ করছে
						{/if}
					</p>
				</div>
			</div>

			{#if loading && filteredRestaurants.length === 0}
				<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
					{#each [1, 2, 3] as _}
						<div class="h-72 rounded-3xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"></div>
					{/each}
				</div>
			{:else if filteredRestaurants.length === 0}
				<div class="bg-white dark:bg-white/[0.04] backdrop-blur-xl rounded-3xl border border-slate-200 dark:border-white/[0.08] p-12 text-center space-y-3 shadow-xs dark:shadow-none">
					<Store class="w-12 h-12 text-slate-400 dark:text-slate-600 mx-auto" />
					<h3 class="font-bold text-slate-700 dark:text-slate-300">{isMartMode ? 'কোনো মার্ট পাওয়া যায়নি' : 'কোনো রেস্তোরাঁ পাওয়া যায়নি'}</h3>
					<p class="text-xs text-slate-500 dark:text-slate-400">{isMartMode ? 'অনুগ্রহ করে ভিন্ন কোনো পণ্য বা এরিয়া দিয়ে চেষ্টা করুন।' : 'অনুগ্রহ করে ভিন্ন কোনো খাবার বা ক্যাটাগরি দিয়ে চেষ্টা করুন।'}</p>
					<Button onclick={() => { selectedCuisine = 'ALL'; searchQuery = ''; searchModal.searchQuery = ''; }} variant="outline" class="rounded-full text-xs font-bold border-slate-300 dark:border-white/20 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10">
						সব ফিল্টার রিসেট করুন
					</Button>
				</div>
			{:else}
				{#if (filteredRestaurants[0]?.distance_km ?? 0) > 30}
					<div class="p-3.5 sm:p-4 rounded-2xl bg-amber-500/10 backdrop-blur-sm border border-amber-500/20 flex items-start gap-3">
						<MapPin class="w-5 h-5 text-rose-500 dark:text-rose-400 shrink-0 mt-0.5" />
						<div class="text-xs leading-relaxed space-y-0.5">
							<p class="font-bold text-slate-900 dark:text-white">
								বর্তমান লাইভ অবস্থান: <span class="text-rose-600 dark:text-rose-400">{userLocation.address || currentLocationName}</span>
							</p>
							<p class="text-slate-600 dark:text-slate-400">
								{currentLocationName} এলাকায় এখনো সরাসরি স্থানীয় মার্চেন্ট অনবোর্ডিং চলছে। তবে আপনি প্ল্যাটফর্মের সকল রেস্তোরাঁ ও মেনু সরাসরি এক্সপ্লোর ও প্রিভিউ করতে পারছেন।
							</p>
						</div>
					</div>
				{/if}
				<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
					{#each filteredRestaurants as r}
						<Card class="rounded-3xl border border-slate-200 dark:border-white/[0.08] shadow-xs hover:shadow-lg dark:shadow-none dark:hover:shadow-[0_0_30px_rgba(139,92,246,0.1)] transition-all overflow-hidden flex flex-col justify-between group bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl hover:border-violet-400/40">
							<div>
								<!-- Rappi Cover Image with tags & Logo Avatar (Clickable to Restaurant Menu) -->
								<a
									href="/restaurants/{r.slug || r.id}"
									class="block relative h-44 w-full bg-white/[0.02] overflow-hidden cursor-pointer group/img"
									title="{r.business_name} - {isMartMode ? 'পণ্য ও অর্ডার' : 'মেনু ও অর্ডার'}"
								>
									<img
										src={r.cover_image_url || r.banner_url || (isMartMode ? 'https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800' : 'https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800')}
										alt={r.business_name}
										class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105 pointer-events-none"
									/>
									<div class="absolute inset-0 bg-gradient-to-t from-[#0a0a1a]/80 via-transparent to-transparent pointer-events-none"></div>

									<!-- Floating Promo Badges -->
									<div class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none">
										<Badge class="bg-black/60 backdrop-blur-md text-white border-0 text-[10px] font-bold">
											<Clock class="w-3 h-3 text-cyan-400 mr-1" />
											{r.prep_time_avg || 25} মিনিট
										</Badge>
										{#if r.distance_km < 1.0}
											<Badge class="bg-emerald-500/80 backdrop-blur-md text-white border-0 text-[10px] font-bold">
												ফ্রি ডেলিভারি
											</Badge>
										{/if}
									</div>

									<!-- Wishlist Heart Button -->
									<button
										type="button"
										onclick={(e) => {
											e.preventDefault();
											e.stopPropagation();
											toggleFavorite(r.id);
										}}
										class="absolute top-3 right-3 z-10 w-8 h-8 rounded-full bg-black/40 hover:bg-black/60 backdrop-blur-md flex items-center justify-center transition-colors cursor-pointer"
										title="পছন্দের তালিকায় রাখুন"
									>
										<Heart class="w-4 h-4 {favoriteStoreIds[r.id] ? 'fill-rose-500 text-rose-500' : 'text-white/70'}" />
									</button>

									<!-- Distance Chip -->
									<div class="absolute bottom-3 right-3 pointer-events-none">
										<span class="px-2 py-0.5 rounded-full bg-black/60 text-white text-[10px] font-bold backdrop-blur-md flex items-center gap-1">
											<MapPin class="w-3 h-3 text-cyan-400" />
											{r.distance_km} কিমি
										</span>
									</div>
								</a>

								<!-- Content & Metadata -->
								<CardContent class="p-5 space-y-3">
									<div class="flex items-start justify-between gap-2">
										<div>
											<a href="/restaurants/{r.slug || r.id}" class="hover:underline block">
												<h3 class="font-black text-slate-900 dark:text-white text-base leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors">
													{r.business_name}
												</h3>
											</a>
											<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1">{r.description}</p>
										</div>
										<div class="flex items-center gap-1 px-2 py-1 rounded-xl bg-amber-500/10 text-amber-500 dark:text-amber-400 border border-amber-500/20 text-xs font-bold shrink-0">
											<Star class="w-3.5 h-3.5 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400" />
											<span>{r.rating_avg || '৪.৮'}</span>
										</div>
									</div>

									<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1">
										<MapPin class="w-3 h-3 text-slate-400 dark:text-slate-600 shrink-0" />
										<span class="truncate">{r.full_address}</span>
									</p>
								</CardContent>
							</div>

							<!-- Footer Action -->
							<div class="px-5 pb-5 pt-0 flex items-center justify-between border-t border-slate-100 dark:border-white/[0.06] pt-3">
								<Badge variant="outline" class="border-emerald-500/20 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 text-[10px] font-bold">
									হালাল ফুড
								</Badge>
								<a
									href="/restaurants/{r.slug || r.id}"
									class="inline-flex items-center gap-1.5 text-xs font-black text-violet-600 dark:text-violet-400 hover:text-cyan-600 dark:hover:text-cyan-400 transition-colors cursor-pointer"
								>
									<span>মেনু দেখুন ও অর্ডার করুন</span>
									<ArrowRight class="w-3.5 h-3.5 transition-transform group-hover:translate-x-1" />
								</a>
							</div>
						</Card>
					{/each}
				</div>
			{/if}
		</section>

		<!-- ========================================== -->
		<!-- 8. RAPPI TRENDING DISHES (1-CLICK CART)    -->
		<!-- ========================================== -->
		<section class="space-y-4">
			<div class="flex items-center justify-between">
				<div>
					<h2 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Flame class="w-5 h-5 text-amber-500 dark:text-amber-400" />
						<span>জনপ্রিয় খাবার সমূহ (সরাসরি কার্ট যোগ করুন)</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">সবচেয়ে বেশি অর্ডার হওয়া পছন্দের খাবার মুহূর্তেই অর্ডার করুন</p>
				</div>
			</div>

			{#if loadingDishes && filteredDishes.length === 0}
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each [1, 2, 3, 4, 5, 6] as _}
						<div class="h-28 rounded-2xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"></div>
					{/each}
				</div>
			{:else}
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each filteredDishes.slice(0, 6) as dish}
						{@const finalPrice = dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
						<div class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-3.5 flex items-center gap-3.5 shadow-xs hover:shadow-md dark:shadow-none hover:border-violet-400/30 dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.08)] transition-all group">
							<a
								href="/restaurants/{dish.restaurantId}"
								class="relative w-20 h-20 rounded-xl overflow-hidden bg-slate-100 dark:bg-white/[0.04] shrink-0 block cursor-pointer"
								title="{dish.restaurantName} - {dish.name}"
							>
								<img
									src={dish.imageUrl}
									alt={dish.name}
									class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
								/>
								{#if dish.discountPrice > 0}
									<span class="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-rose-500/90 text-white font-bold text-[8px]">
										অফার
									</span>
								{/if}
							</a>

							<div class="flex-1 min-w-0">
								<a href="/restaurants/{dish.restaurantId}" class="hover:underline block">
									<p class="text-[10px] font-bold text-slate-500 dark:text-slate-400 truncate">{dish.restaurantName}</p>
									<h4 class="font-bold text-xs text-slate-900 dark:text-white truncate leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors">
										{dish.name}
									</h4>
								</a>
								<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5">{dish.description}</p>
								<div class="flex items-center justify-between mt-2">
									<div class="flex items-baseline gap-1.5">
										<span class="text-xs font-black text-slate-900 dark:text-white">৳{finalPrice}</span>
										{#if dish.discountPrice > 0}
											<span class="text-[10px] text-slate-400 dark:text-slate-500 line-through">৳{dish.basePrice}</span>
										{/if}
									</div>
									<Button
										onclick={() => handleAddToCart(dish)}
										size="sm"
										class="h-7 px-2.5 rounded-lg bg-gradient-to-r from-violet-600 to-cyan-500 hover:from-violet-500 hover:to-cyan-400 text-white text-[11px] font-bold shadow-[0_0_10px_rgba(139,92,246,0.3)] cursor-pointer border-0"
									>
										<Plus class="w-3.5 h-3.5 mr-0.5" />
										<span>কার্ট</span>
									</Button>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<!-- ========================================== -->
		<!-- AI RECOMMENDATIONS (আপনার জন্য)            -->
		<!-- ========================================== -->
		{#if aiRecommendations.length > 0}
			<section class="space-y-4">
				<div>
					<h2 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Sparkles class="w-5 h-5 text-violet-600 dark:text-violet-400" />
						<span>আপনার জন্য সাজানো</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">AI আপনার পছন্দ ও লোকেশন বিশ্লেষণ করে বেছে দিয়েছে</p>
				</div>
				<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
					{#each aiRecommendations as rec}
						<a
							href="/restaurants/{rec.restaurant_id}"
							class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-3.5 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.1)] transition-all group text-center"
						>
							<div class="w-12 h-12 mx-auto rounded-xl bg-violet-500/10 text-violet-600 dark:text-violet-400 flex items-center justify-center mb-2 group-hover:scale-110 transition-transform">
								<Store class="w-5 h-5" />
							</div>
							<h4 class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors">
								{rec.restaurant_name}
							</h4>
							<Badge class="mt-1.5 bg-violet-500/10 text-violet-600 dark:text-violet-400 border-violet-500/20 text-[10px]">
								{rec.reason}
							</Badge>
						</a>
					{/each}
				</div>
			</section>
		{/if}

		<!-- ========================================== -->
		<!-- AI TRENDING (ট্রেন্ডিং এখন)                 -->
		<!-- ========================================== -->
		{#if aiTrending.length > 0}
			<section class="space-y-4">
				<div>
					<h2 class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Flame class="w-5 h-5 text-rose-500 dark:text-rose-400" />
						<span>ট্রেন্ডিং এখন</span>
					</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">গত ৭ দিনে সবচেয়ে বেশি অর্ডার হওয়া আইটেম</p>
				</div>
				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
					{#each aiTrending as item, i}
						<div class="flex items-center gap-3 p-3 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] hover:border-rose-400/30 shadow-xs hover:shadow-md dark:shadow-none transition-all">
							<div class="w-9 h-9 rounded-xl bg-rose-500/10 text-rose-500 dark:text-rose-400 flex items-center justify-center shrink-0 font-black text-sm">
								{i + 1}
							</div>
							<div class="flex-1 min-w-0">
								<p class="text-xs font-bold text-slate-900 dark:text-white truncate">{item.name}</p>
								<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate">{item.restaurant_name}</p>
							</div>
							<Badge class="bg-rose-500/10 text-rose-500 dark:text-rose-400 border-rose-500/20 text-[10px] shrink-0">
								{item.order_count}+ অর্ডার
							</Badge>
						</div>
					{/each}
				</div>
			</section>
		{/if}

		<!-- ========================================== -->
		<!-- 9. RAPPI 3-STEP ORDERING PROCESS GUIDE     -->
		<!-- ========================================== -->
		<section class="text-center space-y-6 sm:space-y-8">
			<div class="max-w-xl mx-auto space-y-2">
				<Badge variant="outline" class="border-violet-500/30 text-violet-600 dark:text-violet-400 bg-violet-500/10 text-xs font-bold">
					সহজ ৩টি ধাপ
				</Badge>
				<h2 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight">কীভাবে খাবার আপনার দরজায় পৌঁছায়?</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400">অর্ডার থেকে শুরু করে গরম খাবার পাওয়া পর্যন্ত নিখুঁত ও সুরক্ষিত প্রক্রিয়া</p>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-3 gap-4 sm:gap-6 relative">
				<!-- Step 1 -->
				<div class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all">
					<div class="w-10 h-10 rounded-xl bg-gradient-to-br from-violet-600 to-violet-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(139,92,246,0.3)]">
						১
					</div>
					<h3 class="font-black text-sm text-slate-900 dark:text-white">পছন্দের খাবার বাছুন</h3>
					<p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
						কাচ্চি বিরিয়ানি, বার্গার বা ডেজার্ট—সেরা রেস্তোরাঁর মেনু দেখে পছন্দের খাবার কার্টে যুক্ত করুন।
					</p>
				</div>

				<!-- Step 2 -->
				<div class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all">
					<div class="w-10 h-10 rounded-xl bg-gradient-to-br from-cyan-600 to-cyan-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(34,211,238,0.3)]">
						২
					</div>
					<h3 class="font-black text-sm text-slate-900 dark:text-white">অর্ডার কনফার্ম করুন</h3>
					<p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
						ক্যাশ অন ডেলিভারি বা বিকাশ/কার্ড পেমেন্ট করুন। সাথে সাথেই রেস্তোরাঁ খাবার তৈরি শুরু করবে।
					</p>
				</div>

				<!-- Step 3 -->
				<div class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all">
					<div class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-600 to-emerald-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(16,185,129,0.3)]">
						৩
					</div>
					<h3 class="font-black text-sm text-slate-900 dark:text-white">গরম খাবার বুঝে নিন</h3>
					<p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
						আমাদের দায়িত্বশীল রাইটার মাত্র ২৫-৩৫ মিনিটে গরম ও ফ্রেশ খাবার পৌঁছে দেবে আপনার দরজায়।
					</p>
				</div>
			</div>
		</section>
	</div>

	<!-- ========================================== -->
	<!-- 10. RAPPI-STYLE FLOATING APP QR WIDGET     -->
	<!-- ========================================== -->
	<aside class="fixed bottom-5 right-5 z-40 hidden md:block" aria-label="Mobile app download">
		<div class="relative">
			<button
				onclick={() => (showAppQrModal = !showAppQrModal)}
				class="flex items-center gap-2 px-4 py-2.5 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-2xl hover:bg-slate-50 dark:hover:bg-white/[0.12] text-slate-800 dark:text-white text-xs font-bold shadow-md dark:shadow-[0_0_20px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] transition-all cursor-pointer hover:scale-105"
			>
				<Smartphone class="w-4 h-4 text-cyan-500 dark:text-cyan-400" />
				<span>মোবাইল অ্যাপ</span>
				<QrCode class="w-3.5 h-3.5 text-amber-500 dark:text-amber-400" />
			</button>

			{#if showAppQrModal}
				<div class="absolute bottom-12 right-0 w-64 bg-white dark:bg-[#0a0a1a]/95 backdrop-blur-2xl rounded-2xl shadow-xl dark:shadow-[0_0_30px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] p-4 text-center space-y-3 z-50">
					<div class="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-white/[0.06]">
						<span class="text-xs font-black text-slate-900 dark:text-white">KAZI মোবাইল অ্যাপ</span>
						<button onclick={() => (showAppQrModal = false)} class="text-slate-400 hover:text-slate-700 dark:text-slate-500 dark:hover:text-white transition-colors cursor-pointer">
							<X class="w-3.5 h-3.5" />
						</button>
					</div>
					<div class="w-36 h-36 mx-auto bg-slate-50 dark:bg-white/[0.06] rounded-xl flex items-center justify-center border border-slate-200 dark:border-white/[0.08] p-2">
						<img
							src="https://api.qrserver.com/v1/create-qr-code/?size=140x140&data=http://localhost:5174/"
							alt="KAZI App QR"
							class="w-full h-full rounded"
						/>
					</div>
					<p class="text-[11px] text-slate-600 dark:text-slate-400 leading-snug">
						মোবাইল ক্যামেরা দিয়ে স্ক্যান করে সহজেই ব্রাউজ করুন ও দ্রুত অর্ডার করুন।
					</p>
				</div>
			{/if}
		</div>
	</aside>

	<!-- Location Selector Popup Modal (What's your exact location + Map + Realtime Geocoding) -->
	<LocationModal
		bind:isOpen={showLocationModal}
		onLocationChange={handleLocationChanged}
	/>
</div>

