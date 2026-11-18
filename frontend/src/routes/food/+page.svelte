<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api } from "$lib/api";
  import { cart } from "$lib/stores/cart.svelte";
  import {
    Card,
    CardHeader,
    CardTitle,
    CardContent,
  } from "$lib/components/ui/card/index.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { searchModal } from "$lib/stores/search-modal.svelte";
  import { getDeliveryEstimate } from "$lib/utils/delivery-eta";
  import LocationModal from "$lib/components/layout/location-modal.svelte";
  import OfferCampaignSlider from "$lib/components/home/offer-campaign-slider.svelte";
  import { userLocation } from "$lib/stores/location.svelte";
  import {
    t,
    formatPrice,
    formatNumber,
    field,
    i18n,
  } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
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
    X,
  } from "lucide-svelte";
  import Pizza from "lucide-svelte/icons/pizza";
  import Soup from "lucide-svelte/icons/soup";
  import Coffee from "lucide-svelte/icons/coffee";
  import Drumstick from "lucide-svelte/icons/drumstick";
  import Sandwich from "lucide-svelte/icons/sandwich";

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
    distanceKm?: number;
    prepTime?: number;
    merchantLat?: number;
    merchantLng?: number;
    merchantAddress?: string;
  }

  interface AIRecommendation {
    restaurant_id: string;
    restaurant_name: string;
    score: number;
    reason: string;
    distance_km?: number;
    prep_time_avg?: number;
  }

  interface AITrendingItem {
    menu_item_id: string;
    merchant_id?: string;
    name: string;
    restaurant_name: string;
    merchant_address?: string;
    prep_time_avg?: number;
    distance_km?: number;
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
      id: "b0000000-0000-0000-0000-000000000001",
      user_id: "a0000000-0000-0000-0000-000000000002",
      business_name: "কাচ্চি ভাই - ধানমন্ডি",
      slug: "kacchi-bhai-dhanmondi",
      business_type: "restaurant",
      description:
        "ঐতিহ্যবাহী বাসমতি চালের কাচ্চি বিরিয়ানি ও মোগলাই খাবারের সেরা ঠিকানা",
      phone: "+8801811111111",
      location: { lat: 23.7465, lng: 90.3742 },
      full_address: "বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা ১২০৫",
      city_id: "c1000000-0000-0000-0000-000000000001",
      zone_id: "c2000000-0000-0000-0000-000000000001",
      commission_rate: 18,
      is_verified: true,
      is_featured: true,
      status: "active",
      rating_avg: 4.8,
      rating_count: 1250,
      prep_time_avg: 35,
      banner_url:
        "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=800&auto=format&fit=crop&q=80",
      distance_km: 0.8,
    },
    {
      id: "b0000000-0000-0000-0000-000000000003",
      user_id: "a0000000-0000-0000-0000-000000000006",
      business_name: "Pizza Palace",
      slug: "pizza-palace-dhanmondi",
      business_type: "restaurant",
      description: "Wood-fired artisan pizzas with premium imported cheese",
      phone: "+8801833333333",
      location: { lat: 23.749, lng: 90.376 },
      full_address: "Road 11, Dhanmondi, Dhaka 1205",
      city_id: "c1000000-0000-0000-0000-000000000001",
      zone_id: "c2000000-0000-0000-0000-000000000001",
      commission_rate: 15,
      is_verified: true,
      is_featured: true,
      status: "active",
      rating_avg: 4.5,
      rating_count: 670,
      prep_time_avg: 30,
      banner_url:
        "https://images.unsplash.com/photo-1513104890138-7c749659a591?w=800&auto=format&fit=crop&q=80",
      distance_km: 1.2,
    },
    {
      id: "b0000000-0000-0000-0000-000000000007",
      user_id: "a0000000-0000-0000-0000-000000000010",
      business_name: "Kolkata Kitchen",
      slug: "kolkata-kitchen",
      business_type: "restaurant",
      description: "Classic Kolkata-style rolls, biryanis, and Bengali thalis",
      phone: "+8801877777777",
      location: { lat: 23.7475, lng: 90.3755 },
      full_address: "House 3, Road 9, Dhanmondi, Dhaka",
      city_id: "c1000000-0000-0000-0000-000000000001",
      zone_id: "c2000000-0000-0000-0000-000000000001",
      commission_rate: 15,
      is_verified: true,
      is_featured: false,
      status: "active",
      rating_avg: 4.3,
      rating_count: 310,
      prep_time_avg: 30,
      banner_url:
        "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800&auto=format&fit=crop&q=80",
      distance_km: 1.5,
    },
  ];

  const fallbackTrendingDishes: TrendingDish[] = [
    {
      id: "d1",
      restaurantId: "b0000000-0000-0000-0000-000000000001",
      restaurantName: "কাচ্চি ভাই - ধানমন্ডি",
      name: "বাসমতি মাটন কাচ্চি বিরিয়ানি",
      description: "ঐতিহ্যবাহী জাফরানি দম কাচ্চি বিরিয়ানি ও আলু বোরহানি",
      basePrice: 380,
      discountPrice: 340,
      imageUrl:
        "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=600&auto=format&fit=crop&q=80",
    },
    {
      id: "d2",
      restaurantId: "b0000000-0000-0000-0000-000000000003",
      restaurantName: "Pizza Palace",
      name: "ক্লাসিক পেপেরনি চিজ পিজ্জা",
      description: "উড ফায়ার ওভেনে বেকড পাতলা ক্রাস্ট পেপেরনি পিজ্জা",
      basePrice: 550,
      discountPrice: 490,
      imageUrl:
        "https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80",
    },
    {
      id: "d3",
      restaurantId: "b0000000-0000-0000-0000-000000000005",
      restaurantName: "Burger Lab",
      name: "ডাবল স্ম্যাশ বিফ বার্গার",
      description: "জুসি প্রিমিয়াম বিফ প্যাটি, মেল্টেড শেডার ও সিগনেচার সস",
      basePrice: 320,
      discountPrice: 280,
      imageUrl:
        "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=600&auto=format&fit=crop&q=80",
    },
    {
      id: "d4",
      restaurantId: "b0000000-0000-0000-0000-000000000010",
      restaurantName: "Istanbul Shawarma",
      name: "টার্কিশ স্পেশাল চিকেন শাওয়ার্মা",
      description:
        "স্পেশাল গার্লিক সস ও ফ্রেঞ্চ ফ্রাই সহ খাঁটি টার্কিশ রুটিতে মোড়ানো",
      basePrice: 220,
      discountPrice: 195,
      imageUrl:
        "https://images.unsplash.com/photo-1529006557810-274b9b2fc783?w=600&auto=format&fit=crop&q=80",
    },
    {
      id: "d5",
      restaurantId: "b0000000-0000-0000-0000-000000000006",
      restaurantName: "Chai & Bites",
      name: "ক্রিস্পি পানি পুরি ফুচকা প্লেটার",
      description: "টক-ঝাল পুদিনা পানি ও স্পেশাল চাট মসলা সহ ৮ পিস",
      basePrice: 120,
      discountPrice: 99,
      imageUrl:
        "https://images.unsplash.com/photo-1601050690597-df0568f70950?w=600&auto=format&fit=crop&q=80",
    },
    {
      id: "d6",
      restaurantId: "b0000000-0000-0000-0000-000000000008",
      restaurantName: "Alauddin Sweets",
      name: "ঐতিহ্যবাহী স্পেশাল মালাই চমচম",
      description: "খাঁটি ছানা ও গাঢ় মালাইয়ে ডুবানো সুস্বাদু মিষ্টি",
      basePrice: 180,
      discountPrice: 160,
      imageUrl:
        "https://images.unsplash.com/photo-1589301760014-d929f3979dbc?w=600&auto=format&fit=crop&q=80",
    },
  ];

  // State
  let loading = $state(false);
  let loadingDishes = $state(false);
  let restaurants = $state<RestaurantNearby[]>(fallbackRestaurants);
  let trendingDishes = $state<TrendingDish[]>(fallbackTrendingDishes);
  let apiBanners = $state<ApiBanner[]>([]);
  let apiCuisines = $state<ApiCuisineTag[]>([]);
  let apiCampaigns = $state<ApiCampaign[]>([]);
  let searchQuery = $state("");
  let selectedCuisine = $state("ALL");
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
        logo_url: r.logo_url,
      })),
      trendingDishes,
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
  let currentLocationName = $derived(userLocation.areaName || "ধানমন্ডি");

  // Turbo Mart mode — activated by /?type=GROCERY_MART
  let isMartMode = $derived(
    page.url.searchParams.get("type") === "GROCERY_MART",
  );

  // Popular Regional & City Hubs
  const locationHubs = [
    { name: "ডোমার (নীলফামারী)", lat: 26.1044, lng: 88.8354 },
    { name: "নীলফামারী সদর", lat: 25.9318, lng: 88.8475 },
    { name: "দেবীগঞ্জ", lat: 26.1214, lng: 88.7591 },
    { name: "সৈয়দপুর", lat: 25.7787, lng: 88.8974 },
    { name: "রংপুর", lat: 25.7439, lng: 89.2752 },
    { name: "ধানমন্ডি", lat: 23.7461, lng: 90.3742 },
    { name: "বনানী ও গুলশান", lat: 23.7942, lng: 90.4045 },
    { name: "মিরপুর", lat: 23.8041, lng: 90.3654 },
    { name: "উত্তরা", lat: 23.8759, lng: 90.3795 },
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
      id: "biryani",
      title: "Biryani",
      subtitle: "কাচ্চি ও বিরিয়ানি",
      imageUrl:
        "https://images.unsplash.com/photo-1563379091339-03b21ab4a4f8?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "pizza",
      title: "Pizza",
      subtitle: "পিজ্জা ও পাস্তা",
      imageUrl:
        "https://images.unsplash.com/photo-1513104890138-7c749659a591?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "burger",
      title: "Burgers",
      subtitle: "জুসি বার্গার",
      imageUrl:
        "https://images.unsplash.com/photo-1568901346375-23c9450c58cd?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "chicken",
      title: "Fried Chicken",
      subtitle: "ফ্রাইড চিকেন ও উইংস",
      imageUrl:
        "https://images.unsplash.com/photo-1626082927389-6cd097cdc6ec?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "dessert",
      title: "Cakes",
      subtitle: "কেক ও পেস্ট্রি",
      imageUrl:
        "https://images.unsplash.com/photo-1578985545062-69928b1d9587?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "rice",
      title: "Rice Dishes",
      subtitle: "ফ্রাইড রাইস ও পোলাও",
      imageUrl:
        "https://images.unsplash.com/photo-1512058564366-18510be2db19?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "rezala",
      title: "Curry & Rezala",
      subtitle: "শাহী রেজালা ও কারি",
      imageUrl:
        "https://images.unsplash.com/photo-1546833999-b9f581a1996d?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "chinese",
      title: "Chinese & Soup",
      subtitle: "চাইনিজ ও স্যুপ",
      imageUrl:
        "https://images.unsplash.com/photo-1555949258-eb67b1ef0ceb?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "shawarma",
      title: "Shawarma & Rolls",
      subtitle: "শর্মা ও রোলস",
      imageUrl:
        "https://images.unsplash.com/photo-1626700051175-6818013e1d4f?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "beverage",
      title: "Coffee & Drinks",
      subtitle: "কফি, শেক ও জুস",
      imageUrl:
        "https://images.unsplash.com/photo-1517256064527-09c73fc73e38?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "khichuri",
      title: "Khichuri Feast",
      subtitle: "খিচুড়ি ও ভুনা মাংস",
      imageUrl:
        "https://images.unsplash.com/photo-1589302168068-964664d93dc0?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "sweets",
      title: "Sweets & Doi",
      subtitle: "টাটকা মিষ্টি ও দই",
      imageUrl:
        "https://images.unsplash.com/photo-1509440159596-0249088772ff?w=500&auto=format&fit=crop&q=80",
    },
  ];

  // Turbo Mart Categories
  const martCategories: FoodCuisineItem[] = [
    {
      id: "grocery",
      title: "ডেইরি ও ডিম",
      subtitle: "দুধ, মাখন ও ডিম",
      imageUrl:
        "https://images.unsplash.com/photo-1550583724-b2692b85b150?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "তাজা শাকসবজি",
      subtitle: "ক্ষেতের টাটকা সবজি",
      imageUrl:
        "https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "চাল, ডাল ও তেল",
      subtitle: "নিত্য প্রয়োজনীয় চাল ও ডাল",
      imageUrl:
        "https://images.unsplash.com/photo-1586201375761-83865001e31c?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "স্ন্যাক্স ও চিপস",
      subtitle: "চিপস ও কুকিজ",
      imageUrl:
        "https://images.unsplash.com/photo-1558961363-fa8fdf82db35?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "জুস ও পানীয়",
      subtitle: "ঠান্ডা বেভারেজ",
      imageUrl:
        "https://images.unsplash.com/photo-1546173159-315724a31696?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "pharmacy",
      title: "ফার্মেসি ও সুরক্ষা",
      subtitle: "ওষুধ ও ফার্স্ট এইড",
      imageUrl:
        "https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "পার্সোনাল কেয়ার",
      subtitle: "সাবান, শ্যাম্পু ও পেস্ট",
      imageUrl:
        "https://images.unsplash.com/photo-1607602132700-068258431c6c?w=500&auto=format&fit=crop&q=80",
    },
    {
      id: "grocery",
      title: "চা ও কফি",
      subtitle: "অ্যারোমা কফি ও চা পাতা",
      imageUrl:
        "https://images.unsplash.com/photo-1514432324607-a09d9b4aefdd?w=500&auto=format&fit=crop&q=80",
    },
  ];

  let activeSliderItems = $derived(
    isMartMode ? martCategories : foodpandaCuisines,
  );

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

  function slideCuisines(direction: "left" | "right") {
    if (!cuisineSliderRef) return;
    const amount = Math.max(cuisineSliderRef.clientWidth * 0.7, 260);
    cuisineSliderRef.scrollBy({
      left: direction === "right" ? amount : -amount,
      behavior: "smooth",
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
    logoType:
      | "mcdonalds"
      | "kfc"
      | "kacchi"
      | "sultans"
      | "chillox"
      | "pizzahut"
      | "burgerking"
      | "dominos"
      | "takeout"
      | "secretrecipe"
      | "cp"
      | "bfc";
    query: string;
  }

  const topBrands: TopBrandItem[] = [
    {
      id: "mcdonalds",
      name: "McDonald's",
      logoType: "mcdonalds",
      query: "বার্গার",
    },
    { id: "kfc", name: "KFC", logoType: "kfc", query: "কেএফসি" },
    {
      id: "kacchi-bhai",
      name: "কাচ্চি ভাই",
      logoType: "kacchi",
      query: "কাচ্চি ভাই",
    },
    {
      id: "sultans-dine",
      name: "Sultan's Dine",
      logoType: "sultans",
      query: "সুলতান",
    },
    { id: "chillox", name: "Chillox", logoType: "chillox", query: "চিলক্স" },
    {
      id: "pizza-hut",
      name: "Pizza Hut",
      logoType: "pizzahut",
      query: "পিজ্জা হাট",
    },
    {
      id: "burger-king",
      name: "Burger King",
      logoType: "burgerking",
      query: "বার্গার কিং",
    },
    { id: "dominos", name: "Domino's", logoType: "dominos", query: "ডমিনোজ" },
    { id: "takeout", name: "Takeout", logoType: "takeout", query: "টেকআউট" },
    {
      id: "secret-recipe",
      name: "Secret Recipe",
      logoType: "secretrecipe",
      query: "সিক্রেট রেসিপি",
    },
    { id: "cp-five-star", name: "CP Five Star", logoType: "cp", query: "সিপি" },
    { id: "bfc", name: "BFC", logoType: "bfc", query: "বিএফসি" },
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

  function slideBrands(direction: "left" | "right") {
    if (!brandSliderRef) return;
    const amount = Math.max(brandSliderRef.clientWidth * 0.7, 260);
    brandSliderRef.scrollBy({
      left: direction === "right" ? amount : -amount,
      behavior: "smooth",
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
    "from-violet-900 via-indigo-900 to-slate-900",
    "from-slate-950 via-emerald-950 to-slate-900",
    "from-amber-950 via-orange-950 to-slate-900",
  ];
  const accentPillPresets = [
    "bg-violet-500/20 text-violet-200 border-violet-400/30",
    "bg-emerald-500/20 text-emerald-200 border-emerald-400/30",
    "bg-amber-500/20 text-amber-200 border-amber-400/30",
  ];

  let campaignDealRestaurants = $derived(
    restaurants.length > 0
      ? restaurants.slice(0, 6).map((r, idx) => {
          const est = getDeliveryEstimate({
            distanceKm: r.distance_km,
            merchantLat: r.location?.lat,
            merchantLng: r.location?.lng,
            userLat: userLocation.lat,
            userLng: userLocation.lng,
            prepTimeMin: r.prep_time_avg || 20,
          });
          return {
            id: r.id,
            name: r.business_name,
            rating: r.rating_avg || 4.8,
            totalReviews: `${r.rating_count || 500}+`,
            deliveryTime: est.etaShortText,
            distanceText: est.distanceText,
            priceLevel: "৳৳",
            cuisine:
              r.business_type === "restaurant"
                ? t("restaurants")
                : t("turbo_mart"),
            imageUrl:
              r.cover_image_url ||
              r.banner_url ||
              "https://images.unsplash.com/photo-1513104890138-7c749659a591?w=600&auto=format&fit=crop&q=80",
            discountText:
              idx === 0
                ? t("free_delivery")
                : i18n.isBangla
                  ? "২৫% ছাড়"
                  : "25% OFF",
          };
        })
      : undefined,
  );

  // Build cuisine list from API (with hardcoded fallback)
  const fallbackCuisines = [
    {
      id: "ALL",
      name_bn: "সকল খাবার",
      name_en: "All Foods",
      filter: "",
      icon: UtensilsCrossed,
    },
    {
      id: "biryani",
      name_bn: "কাচ্চি ও বিরিয়ানি",
      name_en: "Kacchi & Biryani",
      filter: "কাচ্চি",
      icon: Flame,
    },
    {
      id: "burger",
      name_bn: "জুসি বার্গার",
      name_en: "Juicy Burgers",
      filter: "বার্গার",
      icon: Sandwich,
    },
    {
      id: "pizza",
      name_bn: "পিজ্জা ও পাস্তা",
      name_en: "Pizza & Pasta",
      filter: "পিজ্জা",
      icon: Pizza,
    },
    {
      id: "chicken",
      name_bn: "ফ্রাইড চিকেন ও রোস্ট",
      name_en: "Fried Chicken",
      filter: "মোরগ",
      icon: Drumstick,
    },
    {
      id: "rezala",
      name_bn: "শাহী রেজালা ও কারি",
      name_en: "Curry & Rezala",
      filter: "রেজালা",
      icon: UtensilsCrossed,
    },
    {
      id: "chinese",
      name_bn: "চাইনিজ ও স্যুপ",
      name_en: "Chinese & Soup",
      filter: "স্যুপ",
      icon: Soup,
    },
    {
      id: "dessert",
      name_bn: "মিষ্টি ও ডেজার্ট",
      name_en: "Sweets & Desserts",
      filter: "মিষ্টি",
      icon: Cake,
    },
    {
      id: "beverage",
      name_bn: "চা, কফি ও ড্রিংকস",
      name_en: "Coffee & Drinks",
      filter: "কফি",
      icon: Coffee,
    },
    {
      id: "rice",
      name_bn: "রাইস ডিশ ও পোলাও",
      name_en: "Rice & Polao",
      filter: "রাইস",
      icon: UtensilsCrossed,
    },
    {
      id: "shawarma",
      name_bn: "শর্মা ও রোলস",
      name_en: "Shawarma & Rolls",
      filter: "বার্গার",
      icon: Sandwich,
    },
    {
      id: "khichuri",
      name_bn: "খিচুড়ি ও ভুনা মাংস",
      name_en: "Khichuri & Meat",
      filter: "কাচ্চি",
      icon: Flame,
    },
    {
      id: "sweets",
      name_bn: "মিষ্টি ও দই",
      name_en: "Sweets & Curd",
      filter: "মিষ্টি",
      icon: Cake,
    },
    {
      id: "mart",
      name_bn: "১০-মি. এক্সপ্রেস মার্ট",
      name_en: "10-Min Turbo Mart",
      filter: "দুধ",
      icon: Zap,
    },
  ];

  let cuisines = $derived.by(() => {
    const isEn = i18n.locale === "en";
    if (apiCuisines.length > 0) {
      const items = [
        {
          id: "ALL",
          name: isEn ? "All Foods" : "সকল খাবার",
          filter: "",
          icon: UtensilsCrossed,
        },
      ];
      apiCuisines.forEach((c) => {
        items.push({
          id: c.slug,
          name: isEn ? c.name || c.name_bn : c.name_bn || c.name,
          filter: c.name_bn || c.name,
          icon: UtensilsCrossed,
        });
      });
      return items;
    }
    return fallbackCuisines.map((c) => ({
      id: c.id,
      name: isEn ? c.name_en : c.name_bn,
      filter: c.filter,
      icon: c.icon,
    }));
  });

  async function loadPlatformData() {
    try {
      loading = true;
      loadingDishes = true;
      const lat = userLocation.lat ?? 23.7461;
      const lng = userLocation.lng ?? 90.3742;
      const martParam = isMartMode ? "&business_type=GROCERY_MART" : "";

      const [restRes, bannerRes, cuisineRes, campaignRes] = await Promise.all([
        api
          .get<
            RestaurantNearby[]
          >(`/restaurants/nearby?lat=${lat}&lng=${lng}&radius_km=15${martParam}`)
          .catch(() => ({
            success: true,
            message: "",
            data: [] as RestaurantNearby[],
          })),
        api.get<ApiBanner[]>("/orders/banners").catch(() => null),
        api.get<ApiCuisineTag[]>("/restaurants/cuisines").catch(() => null),
        api.get<ApiCampaign[]>("/orders/campaigns").catch(() => null),
      ]);

      if (
        bannerRes?.success &&
        Array.isArray(bannerRes.data) &&
        bannerRes.data.length > 0
      ) {
        apiBanners = bannerRes.data;
      }
      if (
        cuisineRes?.success &&
        Array.isArray(cuisineRes.data) &&
        cuisineRes.data.length > 0
      ) {
        apiCuisines = cuisineRes.data;
      }
      if (
        campaignRes?.success &&
        Array.isArray(campaignRes.data) &&
        campaignRes.data.length > 0
      ) {
        apiCampaigns = campaignRes.data;
      }

      if (restRes?.success && Array.isArray(restRes.data)) {
        restaurants = restRes.data;
      }
      // Restaurants ready immediately without waiting for dish menus
      loading = false;

      // Fetch dish menus asynchronously in background
      const activeRestaurants =
        restaurants.length > 0 ? restaurants : fallbackRestaurants;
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
                      discountPrice: it.compare_at_price
                        ? Math.round(it.compare_at_price / 100)
                        : 0,
                      imageUrl:
                        it.image_urls?.[0] ||
                        "https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600&auto=format&fit=crop&q=80",
                      distanceKm: r.distance_km,
                      prepTime: r.prep_time_avg || 20,
                      merchantLat: r.location?.lat,
                      merchantLng: r.location?.lng,
                      merchantAddress: r.full_address,
                    });
                  }
                });
              });
            }
          })
          .catch(() => {}),
      );

      Promise.all(menuPromises).then(() => {
        if (dishList.length > 0) {
          trendingDishes = dishList;
        }
        loadingDishes = false;
      });

      // AI features (non-blocking)
      Promise.all([
        api
          .get<
            AIRecommendation[]
          >(`/ai/recommendations?lat=${lat}&lng=${lng}&limit=6`)
          .catch(() => null),
        api
          .get<AITrendingItem[]>(`/ai/trending?lat=${lat}&lng=${lng}&limit=8`)
          .catch(() => null),
      ]).then(([recRes, trendRes]) => {
        if (recRes?.success && recRes.data)
          aiRecommendations = Array.isArray(recRes.data) ? recRes.data : [];
        if (trendRes?.success && trendRes.data)
          aiTrending = Array.isArray(trendRes.data) ? trendRes.data : [];
      });
    } catch (err) {
      console.warn("loadPlatformData error:", err);
      if (restaurants.length === 0) {
        toast.error("রেস্তোরাঁ ও মেনু লোড করতে সমস্যা হয়েছে");
      }
    } finally {
      loading = false;
    }
  }

  function trackBannerClick(bannerId: number) {
    api.post(`/orders/banners/${bannerId}/click`, {}).catch(() => {});
  }

  function setLocation(hub: (typeof locationHubs)[0]) {
    const fullAddress =
      hub.name.includes("ঢাকা") ||
      hub.name.includes("নীলফামারী") ||
      hub.name.includes("রংপুর")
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
      toast.success("পছন্দের রেস্তোরাঁ তালিকায় যুক্ত হয়েছে!");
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
        price: price,
      },
      1,
      [],
    );

    if (added) {
      toast.success(`"${dish.name}" সফলভাবে কার্টে যোগ করা হয়েছে!`, {
        action: {
          label: "কার্ট দেখুন",
          onClick: () => {
            window.location.href = "/cart";
          },
        },
      });
    }
  }

  function filterByCuisine(cuisineId: string) {
    if (selectedCuisine === cuisineId) {
      selectedCuisine = "ALL";
      toast.info("সব খাবার প্রদর্শিত হচ্ছে");
    } else {
      selectedCuisine = cuisineId;
      const target = cuisines.find((c) => c.id === cuisineId);
      if (target) {
        toast.info(`ফিল্টার করা হচ্ছে: ${target.name}`);
      }
      const el = document.getElementById("restaurants");
      if (el) el.scrollIntoView({ behavior: "smooth" });
    }
  }

  // Filtered Restaurants based on search, cuisine, and mart mode
  let filteredRestaurants = $derived.by(() => {
    let list = restaurants;

    // In Turbo Mart mode: show only grocery/mart type merchants
    if (isMartMode) {
      const martTypes = [
        "grocery_mart",
        "GROCERY_MART",
        "grocery",
        "mart",
        "supermart",
        "pharmacy",
        "convenience",
      ];
      list = list.filter((r) =>
        martTypes.some((t) =>
          r.business_type?.toLowerCase().includes(t.toLowerCase()),
        ),
      );
    }

    if (selectedCuisine !== "ALL") {
      const target = cuisines.find((c) => c.id === selectedCuisine);
      if (target && target.filter) {
        const f = target.filter.toLowerCase();
        list = list.filter(
          (r) =>
            r.business_name.toLowerCase().includes(f) ||
            (r.description && r.description.toLowerCase().includes(f)),
        );
      }
    }

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (r) =>
          r.business_name.toLowerCase().includes(q) ||
          (r.description && r.description.toLowerCase().includes(q)),
      );
    }

    return list;
  });

  // Filtered Dishes based on search and cuisine
  let filteredDishes = $derived.by(() => {
    let list = trendingDishes;

    if (selectedCuisine !== "ALL") {
      const target = cuisines.find((c) => c.id === selectedCuisine);
      if (target && target.filter) {
        const f = target.filter.toLowerCase();
        list = list.filter(
          (d) =>
            d.name.toLowerCase().includes(f) ||
            (d.description && d.description.toLowerCase().includes(f)),
        );
      }
    }

    if (searchQuery.trim()) {
      const q = searchQuery.toLowerCase();
      list = list.filter(
        (d) =>
          d.name.toLowerCase().includes(q) ||
          (d.description && d.description.toLowerCase().includes(q)),
      );
    }

    return list;
  });

  let lastFetchedCoords = "";

  // Reactively re-load whenever GPS location or mart mode changes
  $effect(() => {
    const lat = userLocation.lat;
    const lng = userLocation.lng;
    const martFlag = isMartMode ? "_mart" : "";
    const coordKey = `${lat.toFixed(4)},${lng.toFixed(4)}${martFlag}`;
    if (coordKey !== lastFetchedCoords) {
      lastFetchedCoords = coordKey;
      loadPlatformData();
    }
  });

  // Careem-style Food Hero + Sticky Category + Premium/Trending helpers
  let isBn = $derived(i18n.locale === "bn");
  let premiumSliderRef = $state<HTMLDivElement | null>(null);
  let trendingSliderRef = $state<HTMLDivElement | null>(null);

  let premiumPicks = $derived.by(() => {
    const base = filteredRestaurants.length > 0 ? filteredRestaurants : restaurants;
    return [...base]
      .sort((a, b) => (b.rating_avg || 0) - (a.rating_avg || 0))
      .slice(0, 8);
  });

  let topTrendingRestaurants = $derived.by(() => {
    const base = filteredRestaurants.length > 0 ? filteredRestaurants : restaurants;
    return [...base]
      .sort((a, b) => (b.rating_count || 0) - (a.rating_count || 0))
      .slice(0, 8);
  });

  function scrollRow(ref: HTMLDivElement | null, dir: "left" | "right") {
    if (!ref) return;
    const step = Math.max(ref.clientWidth * 0.75, 320);
    ref.scrollBy({ left: dir === "right" ? step : -step, behavior: "smooth" });
  }

  function scrollToFoodDiscovery(id = "food-sticky-categories") {
    const el = document.getElementById(id);
    if (el) el.scrollIntoView({ behavior: "smooth", block: "start" });
  }

  function handleFoodHeroSearch(e?: Event) {
    e?.preventDefault();
    scrollToFoodDiscovery("food-discovery");
  }

  onMount(() => {
    loadPlatformData();

    brandAutoScrollInterval = setInterval(() => {
      if (isBrandSliderHovered || isBrandDragging || !brandSliderRef) return;
      if (
        brandSliderRef.scrollLeft + brandSliderRef.clientWidth >=
        brandSliderRef.scrollWidth - 15
      ) {
        brandSliderRef.scrollTo({ left: 0, behavior: "smooth" });
      } else {
        brandSliderRef.scrollBy({ left: 240, behavior: "smooth" });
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
  <title>KAZI SuperApp | {t("tagline_food_mart_parcel")}</title>
</svelte:head>

<div
  class="min-h-screen pb-20 bg-[#F8F9FD] dark:bg-[#04110D] text-slate-900 dark:text-[#F0FDF7] transition-colors duration-200 relative overflow-x-clip"
>
  <!-- ========================================================= -->
  <!-- 1. CAREEM-STYLE FULL-VIEWPORT FOOD HERO (Screenshot 1)    -->
  <!-- ========================================================= -->
  {#if !isMartMode}
    <section
      class="kazi-hero-always-dark relative w-full h-[calc(100vh-4rem)] min-h-[540px] max-h-[820px] bg-[#04110D] text-white overflow-hidden flex flex-col items-center justify-center"
    >
      <!-- Overhead Moody Editorial Food Table Photo -->
      <img
        src="/images/food/food-hero.jpg"
        alt="KAZI Food Delivery"
        class="absolute inset-0 w-full h-full object-cover object-center scale-[1.01] select-none pointer-events-none"
      />

      <!-- Cinematic Dark Vignette Overlay -->
      <div
        class="absolute inset-0 bg-gradient-to-b from-[#04110D]/72 via-[#04110D]/42 to-[#04110D]/86 pointer-events-none"
      ></div>
      <div
        class="absolute inset-0 pointer-events-none"
        style="background: radial-gradient(circle at 50% 48%, rgba(4, 17, 13, 0.56) 0%, rgba(4, 17, 13, 0.22) 55%, rgba(4, 17, 13, 0.78) 100%);"
      ></div>

      <!-- Centered Headline + Pill Search + Feature Badges -->
      <div
        class="relative z-10 w-full max-w-3xl mx-auto px-5 text-center flex flex-col items-center"
      >
        <!-- Eyebrow Badge -->
        <div
          class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-[#00EB79] tracking-wide mb-3 drop-shadow"
        >
          <UtensilsCrossed class="w-4 h-4" />
          <span>{isBn ? "কাজী ফুড" : "KAZI Food"}</span>
        </div>

        <!-- Big Centered Headline -->
        <h1
          class="text-4xl sm:text-6xl md:text-[64px] font-black tracking-tight leading-[1.08] mb-3.5 drop-shadow-[0_6px_24px_rgba(0,0,0,0.55)]"
        >
          {#if isBn}
            <span class="text-white">সময়মতো পাবেন</span>
            <span class="text-[#00EB79]"> পছন্দের খাবার</span><span class="text-white">,</span>
            <br />
            <span class="text-white">যেকোনো সময়</span>
          {:else}
            <span class="text-white">Get your </span>
            <span class="text-[#00EB79]">food</span>
            <span class="text-white"> on time,</span>
            <br />
            <span class="text-white">anytime</span>
          {/if}
        </h1>

        <p
          class="text-sm sm:text-base text-white/85 font-medium mb-7 max-w-xl drop-shadow"
        >
          {isBn
            ? "আপনার পছন্দের রেস্তোরাঁর গরম খাবার পৌঁছে যাবে কয়েক মিনিটেই।"
            : "Your favourite restaurants, delivered in minutes."}
        </p>

        <!-- Careem Signature White Pill Location + Search Bar -->
        <form
          onsubmit={handleFoodHeroSearch}
          data-keep-light
          class="w-full max-w-[600px] h-14 sm:h-[58px] rounded-full bg-white shadow-[0_18px_45px_rgba(0,0,0,0.48)] flex items-center pl-2 pr-2.5 border border-white/85 focus-within:ring-4 focus-within:ring-[#00EB79]/35 transition-all"
        >
          <!-- Location Selector Inside Pill -->
          <button
            type="button"
            onclick={() => (showLocationModal = true)}
            data-keep-light
            class="flex items-center gap-1.5 pl-3.5 pr-3 h-10 rounded-full hover:bg-slate-100 text-slate-900 text-xs sm:text-sm font-bold transition-colors shrink-0 cursor-pointer"
          >
            <MapPin class="w-4 h-4 text-[#00B860] shrink-0" />
            <span class="truncate max-w-[85px] sm:max-w-[125px]"
              >{userLocation.areaName || currentLocationName}</span
            >
            <ChevronDown class="w-3.5 h-3.5 text-slate-500 shrink-0" />
          </button>

          <span class="w-px h-6 bg-slate-200 shrink-0 mx-1"></span>

          <!-- Search Input -->
          <input
            type="text"
            bind:value={searchQuery}
            placeholder={isBn
              ? "রেস্তোরাঁ বা পছন্দের খাবার খুঁজুন..."
              : "Search for restaurants or dish"}
            data-keep-light
            class="flex-1 min-w-0 bg-transparent border-0 outline-none px-2.5 text-xs sm:text-sm font-medium text-slate-800 placeholder:text-slate-400"
          />

          {#if searchQuery}
            <button
              type="button"
              onclick={() => (searchQuery = "")}
              aria-label="Clear search"
              data-keep-light
              class="w-7 h-7 rounded-full hover:bg-slate-100 text-slate-500 flex items-center justify-center shrink-0 cursor-pointer mr-1"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          {/if}

          <button
            type="submit"
            aria-label="Search food"
            data-keep-light
            class="w-10 h-10 rounded-full hover:bg-emerald-50 text-slate-800 hover:text-emerald-700 flex items-center justify-center transition-colors shrink-0 cursor-pointer"
          >
            <Search class="w-5 h-5" />
          </button>
        </form>

        <!-- Two Translucent Dark Highlight Pills -->
        <div class="mt-4 flex items-center justify-center flex-wrap gap-2.5">
          <span
            class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-black/55 backdrop-blur-md border border-white/15 text-xs font-bold text-white"
          >
            <Zap class="w-3.5 h-3.5 text-[#00EB79]" />
            <span>{isBn ? "দ্রুত ডেলিভারি" : "Fast delivery"}</span>
          </span>
          <span
            class="inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full bg-black/55 backdrop-blur-md border border-white/15 text-xs font-bold text-white"
          >
            <span class="text-[#00EB79] font-black">৳0</span>
            <span>{isBn ? "ডেলিভারি ফি KAZI+ এ" : "delivery with KAZI+"}</span>
          </span>
        </div>
      </div>

      <!-- Bottom Browse Restaurants Scroll Indicator -->
      <button
        type="button"
        onclick={() => scrollToFoodDiscovery("food-sticky-categories")}
        class="absolute bottom-5 left-1/2 -translate-x-1/2 z-10 flex flex-col items-center gap-2 text-white/85 hover:text-[#00EB79] transition-colors cursor-pointer"
      >
        <span class="text-xs font-semibold tracking-wide"
          >{isBn ? "রেস্তোরাঁ দেখুন" : "Browse restaurants"}</span
        >
        <span class="w-[1.5px] h-7 bg-gradient-to-b from-[#00EB79] to-transparent"
        ></span>
      </button>
    </section>
  {/if}

  <!-- ========================================================= -->
  <!-- 2. STICKY CATEGORY & MINI-SEARCH DOCK (Screenshot 2)      -->
  <!--    Scrolls up after Hero and stays permanently sticky!    -->
  <!-- ========================================================= -->
  <section
    id="food-sticky-categories"
    class="sticky top-16 z-20 w-full bg-white/95 dark:bg-[#071913]/95 backdrop-blur-xl border-b border-slate-200/85 dark:border-white/10 shadow-[0_4px_20px_rgba(0,0,0,0.04)] dark:shadow-[0_6px_24px_rgba(0,0,0,0.35)] transition-colors"
  >
    <div class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 py-3">
      <div class="flex flex-col md:flex-row md:items-center gap-3 md:gap-6">
        <!-- Left Compact Location + Restaurant Search Column -->
        <div class="w-full md:w-64 lg:w-72 shrink-0 flex flex-col gap-1.5">
          <div class="flex items-center justify-between gap-2">
            <button
              type="button"
              onclick={() => (showLocationModal = true)}
              class="inline-flex items-center gap-1.5 text-xs font-extrabold text-slate-800 dark:text-white hover:text-[#00EB79] transition-colors cursor-pointer"
            >
              <MapPin class="w-3.5 h-3.5 text-[#00B860] dark:text-[#00EB79] shrink-0" />
              <span class="truncate max-w-[180px]"
                >{userLocation.areaName || currentLocationName}</span
              >
              <ChevronDown class="w-3.5 h-3.5 text-slate-400 shrink-0" />
            </button>

            <div class="flex items-center gap-1 md:hidden">
              <button
                type="button"
                onclick={() => searchModal.openWithVoice()}
                class="p-1.5 rounded-full bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 cursor-pointer"
                aria-label="ভয়েস সার্চ"
              >
                <Mic class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                onclick={() => searchModal.openWithImage()}
                class="p-1.5 rounded-full bg-slate-100 dark:bg-white/10 text-slate-600 dark:text-slate-300 cursor-pointer"
                aria-label="ছবি সার্চ"
              >
                <Camera class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <div
            class="flex items-center gap-1.5 h-10 px-3 rounded-xl bg-slate-50 dark:bg-[#0b221a] border border-slate-200/90 dark:border-white/12 focus-within:border-[#00EB79] focus-within:ring-2 focus-within:ring-[#00EB79]/20 transition-all"
          >
            <input
              type="text"
              bind:value={searchQuery}
              placeholder={isBn ? "রেস্তোরাঁ খুঁজুন..." : "Search for restaurants"}
              class="flex-1 min-w-0 bg-transparent border-0 outline-none text-xs font-medium text-slate-800 dark:text-white placeholder:text-slate-400"
            />
            {#if searchQuery}
              <button
                type="button"
                onclick={() => (searchQuery = "")}
                class="p-1 rounded-full hover:bg-slate-200 dark:hover:bg-white/10 text-slate-400 cursor-pointer"
                aria-label="Clear search"
              >
                <X class="w-3.5 h-3.5" />
              </button>
            {/if}
            <button
              type="button"
              onclick={() => searchModal.openWithVoice()}
              title="ভয়েসে বলুন"
              class="hidden md:inline-flex p-1 rounded-full hover:bg-slate-200/70 dark:hover:bg-white/10 text-slate-400 hover:text-[#00EB79] cursor-pointer"
              aria-label="ভয়েস সার্চ"
            >
              <Mic class="w-3.5 h-3.5" />
            </button>
            <button
              type="button"
              onclick={() => searchModal.open(searchQuery)}
              aria-label="Search"
              class="p-1 text-slate-500 dark:text-slate-300 hover:text-[#00EB79] cursor-pointer"
            >
              <Search class="w-4 h-4" />
            </button>
          </div>
        </div>

        <!-- Right Horizontal Scrollable Circular Categories Strip -->
        <div class="flex-1 min-w-0 relative group/slider">
          {#if canScrollLeft}
            <button
              type="button"
              onclick={() => slideCuisines("left")}
              aria-label="Previous categories"
              class="hidden sm:flex absolute -left-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
            >
              <ChevronLeft class="w-4 h-4" />
            </button>
          {/if}

          {#if canScrollRight}
            <button
              type="button"
              onclick={() => slideCuisines("right")}
              aria-label="Next categories"
              class="hidden sm:flex absolute -right-2 top-8 -translate-y-1/2 z-20 w-8 h-8 rounded-full bg-white dark:bg-[#0f2a21] border border-slate-200 dark:border-white/15 items-center justify-center text-slate-700 dark:text-white hover:border-[#00EB79] hover:text-[#00EB79] shadow-md cursor-pointer transition-all"
            >
              <ChevronRight class="w-4 h-4" />
            </button>
          {/if}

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
            class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-0.5 select-none {isDragging
              ? 'cursor-grabbing scroll-auto'
              : 'cursor-grab scroll-smooth'}"
            style="scroll-behavior: {isDragging
              ? 'auto'
              : 'smooth'}; -webkit-overflow-scrolling: touch;"
          >
            <!-- Careem "New Additions" Special Badge -->
            <button
              type="button"
              onclick={() => {
                selectedCuisine = "ALL";
                searchQuery = "";
                scrollToFoodDiscovery("food-discovery");
              }}
              class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
            >
              <div
                class="w-13 h-13 sm:w-14 sm:h-14 rounded-full flex items-center justify-center border transition-all {selectedCuisine ===
                'ALL'
                  ? 'bg-[#00EB79]/20 border-[#00EB79] ring-2 ring-[#00EB79]/40 shadow-sm'
                  : 'bg-emerald-50 dark:bg-[#00EB79]/10 border-emerald-200 dark:border-white/10 group-hover:border-[#00EB79]'}"
              >
                <div
                  class="w-10 h-10 rounded-full bg-[#00EB79] text-[#04110D] flex items-center justify-center font-black text-[10px] tracking-tight shadow-xs"
                >
                  {isBn ? "নতুন" : "New"}
                </div>
              </div>
              <span
                class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 {selectedCuisine ===
                'ALL'
                  ? 'text-emerald-700 dark:text-[#00EB79]'
                  : 'text-slate-700 dark:text-slate-300'}"
              >
                {isBn ? "নতুন ও জনপ্রিয়" : "New Additions"}
              </span>
            </button>

            <!-- Dynamic Circular Food Categories -->
            {#each activeSliderItems as cuisine}
              {@const isSel = selectedCuisine === cuisine.id}
              <button
                type="button"
                onclick={() => handleCuisineItemClick(cuisine.id)}
                class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
              >
                <div
                  class="w-13 h-13 sm:w-14 sm:h-14 rounded-full overflow-hidden border p-0.5 transition-all duration-200 group-hover:scale-105 {isSel
                    ? 'border-[#00EB79] ring-2 ring-[#00EB79]/45 shadow-sm'
                    : 'border-slate-200 dark:border-white/12 bg-slate-50 dark:bg-white/5 group-hover:border-[#00EB79]/60'}"
                >
                  <img
                    src={cuisine.imageUrl}
                    alt={cuisine.title}
                    loading="lazy"
                    class="w-full h-full object-cover rounded-full pointer-events-none"
                  />
                </div>
                <span
                  class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 transition-colors {isSel
                    ? 'text-emerald-700 dark:text-[#00EB79]'
                    : 'text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]'}"
                >
                  {cuisine.title}
                </span>
              </button>
            {/each}

            <!-- Careem "Exclusive Offers" Special Badge -->
            <button
              type="button"
              onclick={() => scrollToFoodDiscovery("food-offers-section")}
              class="flex flex-col items-center flex-shrink-0 w-[68px] sm:w-[76px] group text-center cursor-pointer transition-transform active:scale-95"
            >
              <div
                class="w-13 h-13 sm:w-14 sm:h-14 rounded-full bg-cyan-50 dark:bg-emerald-500/15 border border-cyan-200/80 dark:border-[#00EB79]/30 flex items-center justify-center group-hover:border-[#00EB79] group-hover:scale-105 transition-all"
              >
                <span
                  class="text-[11px] font-black text-emerald-700 dark:text-[#00EB79] tracking-tight"
                >
                  KAZI+
                </span>
              </div>
              <span
                class="mt-1.5 text-[11px] font-bold leading-tight text-center line-clamp-2 text-slate-700 dark:text-slate-300 group-hover:text-emerald-600 dark:group-hover:text-[#00EB79]"
              >
                {isBn ? "এক্সক্লুসিভ অফার" : "Exclusive Offers"}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </section>

  <!-- ========================================================= -->
  <!-- 3. MAIN FOOD DISCOVERY CONTENT BELOW STICKY BAR           -->
  <!-- ========================================================= -->
  <div
    id="food-discovery"
    class="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-7 space-y-8 sm:space-y-10 scroll-mt-36"
  >
    <!-- ========================================== -->
    <!-- TURBO MART HERO BANNER (mart mode only)   -->
    <!-- ========================================== -->
    {#if isMartMode}
      <section
        class="rounded-3xl overflow-hidden relative p-6 sm:p-8 bg-white dark:bg-white/[0.04] backdrop-blur-2xl border border-slate-200/90 dark:border-white/[0.08] shadow-sm dark:shadow-none transition-all"
      >
        <div
          class="relative z-10 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
        >
          <div class="space-y-2.5">
            <div
              class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-500/10 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 text-xs font-bold backdrop-blur-md border border-emerald-500/25"
            >
              <Zap class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
              <span>{t("turbo_mart_mode_active")}</span>
            </div>
            <div class="flex items-center gap-2.5 flex-wrap">
              <h2
                class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white leading-tight"
              >
                ⚡ {t("turbo_mart")}
              </h2>
              <span
                class="text-[11px] font-black px-2.5 py-0.5 rounded-full bg-[#00EB79]/10 text-[#00EB79] border border-[#00EB79]/20"
              >
                {t("ten_mins")}
              </span>
            </div>
            <p
              class="text-slate-600 dark:text-slate-300 text-xs sm:text-sm font-medium max-w-md leading-relaxed"
            >
              {t("turbo_mart_sub")} —
              <span class="text-[#00EB79] font-bold"
                >{userLocation.areaName ||
                  (i18n.locale === "bn"
                    ? "আপনার এলাকায়"
                    : "in your area")}</span
              >
            </p>
          </div>
          <div class="flex flex-col items-start sm:items-end gap-3 shrink-0">
            <div class="text-5xl font-black select-none">🛒</div>
            <a
              href="/food"
              class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200/80 dark:bg-white/[0.08] dark:hover:bg-white/[0.14] text-slate-800 dark:text-white font-bold text-xs transition-all border border-slate-200 dark:border-white/[0.1]"
            >
              <Store class="w-3.5 h-3.5 text-[#00EB79]" />
              {t("back_to_food")}
            </a>
          </div>
        </div>
      </section>
    {/if}

    <!-- ========================================== -->
    <!-- 3.1 PREMIUM PICKS ROW (Screenshot 2 Top)  -->
    <!-- ========================================== -->
    {#if !isMartMode && premiumPicks.length > 0}
      <section class="space-y-4">
        <div class="flex items-center justify-between gap-3">
          <h2
            class="text-xl sm:text-2xl font-black tracking-tight text-slate-900 dark:text-white"
          >
            {isBn ? "প্রিমিয়াম পিকস" : "Premium picks"}
          </h2>
          <div class="flex items-center gap-2">
            <button
              type="button"
              onclick={() => scrollRow(premiumSliderRef, "left")}
              aria-label="Previous premium picks"
              class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
            >
              <ChevronLeft class="w-4 h-4" />
            </button>
            <button
              type="button"
              onclick={() => scrollRow(premiumSliderRef, "right")}
              aria-label="Next premium picks"
              class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
            >
              <ChevronRight class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div
          bind:this={premiumSliderRef}
          class="flex gap-4 overflow-x-auto no-scrollbar scrollbar-none pb-2 scroll-smooth"
        >
          {#each premiumPicks as rest}
            {@const eta = getDeliveryEstimate({
              distanceKm: rest.distance_km,
              merchantLat: rest.location?.lat,
              merchantLng: rest.location?.lng,
              userLat: userLocation.lat,
              userLng: userLocation.lng,
              prepTimeMin: rest.prep_time_avg || 20,
            })}
            <a
              href="/restaurants/{rest.slug || rest.id}"
              class="group w-[265px] sm:w-[290px] flex-shrink-0 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md transition-all"
            >
              <div class="h-40 sm:h-44 w-full overflow-hidden bg-slate-100 dark:bg-[#04110D]">
                <img
                  src={rest.banner_url ||
                    rest.cover_image_url ||
                    "https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=800&auto=format&fit=crop&q=80"}
                  alt={rest.business_name}
                  loading="lazy"
                  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                />
              </div>
              <div class="p-3.5 space-y-1">
                <h3
                  class="text-sm sm:text-[15px] font-extrabold text-slate-900 dark:text-white truncate group-hover:text-emerald-600 dark:group-hover:text-[#00EB79] transition-colors"
                >
                  {rest.business_name}
                </h3>
                <div
                  class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-[#9dc2b5]"
                >
                  <span
                    class="inline-flex items-center gap-0.5 text-emerald-700 dark:text-[#00EB79] font-extrabold"
                  >
                    ★ {(rest.rating_avg || 4.7).toFixed(1)}
                  </span>
                  <span class="text-slate-400">({rest.rating_count || 120})</span>
                  <span>·</span>
                  <span class="font-bold text-slate-800 dark:text-white"
                    >{eta.minMinutes} min</span
                  >
                  <span>·</span>
                  <span>{(rest.distance_km || 1.2).toFixed(1)} km</span>
                </div>
                <p class="text-[11px] text-slate-500 dark:text-[#7ea89a] truncate">
                  {rest.description || rest.full_address || "Fast Food, Biryani, Grill"}
                </p>
              </div>
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <!-- ========================================== -->
    <!-- 3.2 TOP TRENDING RESTAURANTS (1, 2, 3, 4)  -->
    <!-- ========================================== -->
    {#if !isMartMode && topTrendingRestaurants.length > 0}
      <section class="space-y-4">
        <div class="flex items-center justify-between gap-3">
          <h2
            class="text-xl sm:text-2xl font-black tracking-tight text-slate-900 dark:text-white"
          >
            {isBn ? "শীর্ষ ট্রেন্ডিং রেস্তোরাঁ" : "Top trending restaurants"}
          </h2>
          <div class="flex items-center gap-2">
            <button
              type="button"
              onclick={() => scrollRow(trendingSliderRef, "left")}
              aria-label="Previous trending"
              class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
            >
              <ChevronLeft class="w-4 h-4" />
            </button>
            <button
              type="button"
              onclick={() => scrollRow(trendingSliderRef, "right")}
              aria-label="Next trending"
              class="w-8 h-8 rounded-lg bg-slate-100 hover:bg-slate-200 dark:bg-white/10 dark:hover:bg-white/20 text-slate-700 dark:text-white flex items-center justify-center cursor-pointer transition-colors"
            >
              <ChevronRight class="w-4 h-4" />
            </button>
          </div>
        </div>

        <div
          bind:this={trendingSliderRef}
          class="flex gap-4 overflow-x-auto no-scrollbar scrollbar-none pb-2 scroll-smooth"
        >
          {#each topTrendingRestaurants as rest, idx}
            {@const eta = getDeliveryEstimate({
              distanceKm: rest.distance_km,
              merchantLat: rest.location?.lat,
              merchantLng: rest.location?.lng,
              userLat: userLocation.lat,
              userLng: userLocation.lng,
              prepTimeMin: rest.prep_time_avg || 20,
            })}
            <a
              href="/restaurants/{rest.slug || rest.id}"
              class="group w-[265px] sm:w-[290px] flex-shrink-0 rounded-2xl bg-white dark:bg-[#091d16] border border-slate-200/80 dark:border-white/10 overflow-hidden shadow-2xs hover:shadow-md transition-all"
            >
              <div class="relative h-40 sm:h-44 w-full overflow-hidden bg-slate-100 dark:bg-[#04110D]">
                <img
                  src={rest.banner_url ||
                    rest.cover_image_url ||
                    "https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800&auto=format&fit=crop&q=80"}
                  alt={rest.business_name}
                  loading="lazy"
                  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                />
                <div
                  class="absolute inset-0 bg-gradient-to-br from-black/50 via-transparent to-transparent pointer-events-none"
                ></div>
                <!-- Iconic Careem Bold Rank Number (1, 2, 3, 4...) -->
                <span
                  class="absolute top-1.5 left-3 text-5xl sm:text-6xl font-black text-white leading-none select-none drop-shadow-[0_4px_12px_rgba(0,0,0,0.65)]"
                >
                  {idx + 1}
                </span>
              </div>
              <div class="p-3.5 space-y-1">
                <h3
                  class="text-sm sm:text-[15px] font-extrabold text-slate-900 dark:text-white truncate group-hover:text-emerald-600 dark:group-hover:text-[#00EB79] transition-colors"
                >
                  {rest.business_name}
                </h3>
                <div
                  class="flex items-center gap-1.5 text-xs font-semibold text-slate-600 dark:text-[#9dc2b5]"
                >
                  <span
                    class="inline-flex items-center gap-0.5 text-emerald-700 dark:text-[#00EB79] font-extrabold"
                  >
                    ★ {(rest.rating_avg || 4.8).toFixed(1)}
                  </span>
                  <span class="text-slate-400">({rest.rating_count || 250})</span>
                  <span>·</span>
                  <span class="font-bold text-slate-800 dark:text-white"
                    >{eta.minMinutes} min</span
                  >
                  <span>·</span>
                  <span>{(rest.distance_km || 1.5).toFixed(1)} km</span>
                </div>
                <p class="text-[11px] text-slate-500 dark:text-[#7ea89a] truncate">
                  {rest.description || rest.full_address || "Trending Local Favorite"}
                </p>
              </div>
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <div id="food-offers-section" class="scroll-mt-40"></div>

    <!-- ========================================== -->
    <!-- 2.3 PROMOTIONAL OFFER CAMPAIGN SLIDER     -->
    <!-- ========================================== -->
    {#if apiCampaigns.length > 0}
      {@const camp = apiCampaigns[0]}
      <OfferCampaignSlider
        title={camp.type === "percentage"
          ? `Get ${camp.value / 100}% off`
          : camp.type === "free_delivery"
            ? "Free Delivery!"
            : `৳${camp.value / 100} off`}
        subtitle="Use code {camp.code}{camp.max_discount
          ? `, Max Tk ${camp.max_discount / 100}`
          : ''}{camp.min_order_amount
          ? `, Min order Tk ${camp.min_order_amount / 100}`
          : ''}"
        discountPercent={camp.type === "percentage" ? camp.value / 100 : 0}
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
        <h2
          class="text-base sm:text-lg font-black tracking-tight text-slate-900 dark:text-white flex items-center gap-2"
        >
          <Sparkles class="w-4 h-4 text-amber-500 dark:text-amber-400" />
          {t("popular_brands_title")}
        </h2>
      </div>

      <!-- Slider Track Wrapper with Floating Navigation Buttons -->
      <div class="relative group/brand-slider">
        {#if canBrandScrollLeft}
          <button
            type="button"
            onclick={() => slideBrands("left")}
            aria-label="Previous brands"
            class="absolute -left-2 sm:-left-3 top-7 sm:top-8 -translate-y-1/2 z-20 w-7 h-7 sm:w-8 sm:h-8 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-xl border border-slate-200 dark:border-white/[0.12] flex items-center justify-center text-slate-700 dark:text-slate-300 hover:text-cyan-600 dark:hover:text-cyan-400 hover:bg-slate-100 dark:hover:bg-white/[0.15] hover:border-cyan-400/30 hover:scale-110 active:scale-95 transition-all cursor-pointer shadow-sm dark:shadow-none hover:shadow-[0_0_12px_rgba(34,211,238,0.2)]"
          >
            <ArrowLeft class="w-3.5 h-3.5 sm:w-4 sm:h-4 stroke-[2.2]" />
          </button>
        {/if}

        {#if canBrandScrollRight}
          <button
            type="button"
            onclick={() => slideBrands("right")}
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
          class="flex items-start gap-3 sm:gap-5 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none {isBrandDragging
            ? 'cursor-grabbing scroll-auto'
            : 'cursor-grab scroll-smooth'}"
          style="scroll-behavior: {isBrandDragging
            ? 'auto'
            : 'smooth'}; -webkit-overflow-scrolling: touch;"
        >
          {#each topBrands as brand}
            <button
              type="button"
              onclick={() => handleBrandClick(brand)}
              class="flex flex-col items-center flex-shrink-0 w-20 sm:w-24 group text-center cursor-pointer transition-transform duration-150 active:scale-95"
            >
              <div
                class="w-14 h-14 sm:w-16 sm:h-16 rounded-full overflow-hidden border transition-all duration-200 relative flex items-center justify-center shadow-2xs group-hover:scale-108 {selectedBrand ===
                brand.id
                  ? 'border-violet-500 ring-2 ring-violet-400/40 shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]'
                  : 'border-slate-200 dark:border-white/[0.1] bg-white dark:bg-slate-900 group-hover:border-violet-400/30 group-hover:shadow-[0_0_12px_rgba(139,92,246,0.15)]'}"
              >
                {#if brand.logoType === "mcdonalds"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#DA291C] p-2.5"
                  >
                    <path
                      d="M22 80V50c0-12 7-22 18-22 10 0 16 8 18 18 2-10 8-18 18-18 11 0 18 10 18 22v30h-7V50c0-9-5-16-13-16s-13 7-13 16v30h-6V50c0-9-5-16-13-16s-13 7-13 16v30h-7z"
                      fill="#FFC72C"
                    />
                  </svg>
                {:else if brand.logoType === "kfc"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#1a1a2e] border border-white/10 p-0.5"
                  >
                    <circle cx="50" cy="50" r="48" fill="#A3080C" />
                    <rect x="26" y="2" width="15" height="96" fill="white" />
                    <rect x="59" y="2" width="15" height="96" fill="white" />
                    <circle cx="50" cy="50" r="26" fill="white" />
                    <text
                      x="50"
                      y="57"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="18"
                      fill="#A3080C"
                      text-anchor="middle">KFC</text
                    >
                  </svg>
                {:else if brand.logoType === "kacchi"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#181510] p-1"
                  >
                    <circle
                      cx="50"
                      cy="50"
                      r="44"
                      fill="#241B10"
                      stroke="#D4AF37"
                      stroke-width="2"
                    />
                    <text
                      x="50"
                      y="44"
                      font-family="'Hind Siliguri', sans-serif"
                      font-weight="900"
                      font-size="12"
                      fill="#D4AF37"
                      text-anchor="middle">কাচ্চি ভাই</text
                    >
                    <text
                      x="50"
                      y="62"
                      font-family="Arial, sans-serif"
                      font-weight="800"
                      font-size="7.5"
                      fill="#F5DEB3"
                      text-anchor="middle">KACCHI BHAI</text
                    >
                  </svg>
                {:else if brand.logoType === "sultans"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#3D0A13] p-1"
                  >
                    <circle
                      cx="50"
                      cy="50"
                      r="44"
                      fill="#58081A"
                      stroke="#E6C280"
                      stroke-width="2"
                    />
                    <text
                      x="50"
                      y="44"
                      font-family="'Hind Siliguri', sans-serif"
                      font-weight="900"
                      font-size="10.5"
                      fill="#E6C280"
                      text-anchor="middle">সুলতান্স ডাইন</text
                    >
                    <text
                      x="50"
                      y="62"
                      font-family="Arial, sans-serif"
                      font-weight="800"
                      font-size="7"
                      fill="#FFF8E7"
                      text-anchor="middle">SULTAN'S DINE</text
                    >
                  </svg>
                {:else if brand.logoType === "chillox"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-black p-1"
                  >
                    <circle
                      cx="50"
                      cy="50"
                      r="44"
                      fill="#141414"
                      stroke="#FFD200"
                      stroke-width="2"
                    />
                    <text
                      x="50"
                      y="56"
                      font-family="Impact, Arial, sans-serif"
                      font-weight="900"
                      font-size="14"
                      fill="#FFD200"
                      text-anchor="middle">CHILLOX</text
                    >
                  </svg>
                {:else if brand.logoType === "pizzahut"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#EE3124] p-1"
                  >
                    <circle cx="50" cy="50" r="44" fill="#EE3124" />
                    <path
                      d="M20 50 Q50 34 80 50 L75 60 Q50 48 25 60 Z"
                      fill="#FFC836"
                    />
                    <text
                      x="50"
                      y="75"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="11"
                      fill="white"
                      text-anchor="middle">PIZZA HUT</text
                    >
                  </svg>
                {:else if brand.logoType === "burgerking"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#005A9C] p-1"
                  >
                    <circle cx="50" cy="50" r="44" fill="#D62300" />
                    <ellipse cx="50" cy="36" rx="30" ry="11" fill="#FBB034" />
                    <ellipse cx="50" cy="64" rx="30" ry="11" fill="#FBB034" />
                    <text
                      x="50"
                      y="53"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="10"
                      fill="white"
                      text-anchor="middle">BURGER KING</text
                    >
                  </svg>
                {:else if brand.logoType === "dominos"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#006491] p-1"
                  >
                    <g transform="translate(30, 24) rotate(45)">
                      <rect
                        x="0"
                        y="0"
                        width="22"
                        height="22"
                        rx="4"
                        fill="#E31837"
                      />
                      <circle cx="11" cy="11" r="3.5" fill="white" />
                      <rect
                        x="25"
                        y="0"
                        width="22"
                        height="22"
                        rx="4"
                        fill="#006491"
                      />
                      <circle cx="31" cy="6" r="3.5" fill="white" />
                      <circle cx="41" cy="16" r="3.5" fill="white" />
                    </g>
                  </svg>
                {:else if brand.logoType === "takeout"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#2B1B17] p-1"
                  >
                    <circle
                      cx="50"
                      cy="50"
                      r="44"
                      fill="#3D2B1F"
                      stroke="#E5A65E"
                      stroke-width="2"
                    />
                    <text
                      x="50"
                      y="55"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="13"
                      fill="#E5A65E"
                      text-anchor="middle">TAKEOUT</text
                    >
                  </svg>
                {:else if brand.logoType === "secretrecipe"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#C8102E] p-1"
                  >
                    <text
                      x="50"
                      y="44"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="10.5"
                      fill="white"
                      text-anchor="middle">Secret</text
                    >
                    <text
                      x="50"
                      y="60"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="10.5"
                      fill="white"
                      text-anchor="middle">Recipe</text
                    >
                  </svg>
                {:else if brand.logoType === "cp"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#E51B24] p-1"
                  >
                    <circle cx="50" cy="50" r="40" fill="#FEE300" />
                    <text
                      x="50"
                      y="58"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="22"
                      fill="#E51B24"
                      text-anchor="middle">CP</text
                    >
                  </svg>
                {:else if brand.logoType === "bfc"}
                  <svg
                    viewBox="0 0 100 100"
                    class="w-full h-full rounded-full bg-[#ED1C24] p-1"
                  >
                    <circle cx="50" cy="50" r="44" fill="#ED1C24" />
                    <text
                      x="50"
                      y="57"
                      font-family="Arial, sans-serif"
                      font-weight="900"
                      font-size="22"
                      fill="white"
                      text-anchor="middle">BFC</text
                    >
                  </svg>
                {/if}
              </div>

              <div
                class="mt-1.5 w-full px-1.5 py-0.5 rounded-lg bg-slate-100 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] group-hover:bg-violet-50 dark:group-hover:bg-violet-500/10 group-hover:border-violet-400/20 transition-all text-center"
              >
                <span
                  class="text-[11px] sm:text-xs font-bold text-violet-700 dark:text-violet-400 block truncate"
                >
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
      <div
        class="flex flex-col sm:flex-row sm:items-center justify-between gap-1"
      >
        <div class="flex items-center gap-2">
          <UtensilsCrossed
            class="w-4 h-4 text-violet-600 dark:text-violet-400"
          />
          <h2
            class="text-base font-black text-slate-900 dark:text-white tracking-tight"
          >
            {t("popular_cuisines_title")}
          </h2>
        </div>
        <span class="text-[11px] sm:text-xs text-slate-500 dark:text-slate-400"
          >{t("popular_categories")}</span
        >
      </div>

      <div
        class="flex items-center gap-2 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none"
      >
        {#each cuisines as c}
          {@const IconComp = c.icon}
          <button
            onclick={() => filterByCuisine(c.id)}
            class="flex items-center gap-1.5 px-3.5 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all border cursor-pointer shrink-0 active:scale-95 shadow-2xs dark:shadow-none {selectedCuisine ===
            c.id
              ? 'bg-gradient-to-r from-violet-600 to-cyan-500 text-white border-transparent shadow-sm dark:shadow-[0_0_15px_rgba(139,92,246,0.3)]'
              : 'bg-white dark:bg-white/[0.05] text-slate-700 dark:text-slate-300 border-slate-200 dark:border-white/[0.08] hover:border-violet-400/40 hover:bg-slate-50 dark:hover:bg-white/[0.08] hover:text-violet-600 dark:hover:text-violet-400'}"
          >
            <IconComp
              class="w-3.5 h-3.5 {selectedCuisine === c.id
                ? 'text-white'
                : 'text-violet-500 dark:text-violet-400'}"
            />
            <span>{c.name}</span>
          </button>
        {/each}
      </div>
    </section>

    <!-- ========================================== -->
    <!-- 7. RAPPI RESTAURANT CARDS GRID             -->
    <!-- ========================================== -->
    <section id="restaurants" class="space-y-4">
      <div
        class="flex flex-col sm:flex-row sm:items-center justify-between gap-1"
      >
        <div>
          <h2
            class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
          >
            <Store
              class="w-4 h-4 sm:w-5 sm:h-5 text-violet-600 dark:text-violet-400"
            />
            <span
              >{isMartMode
                ? t("top_marts_title")
                : t("featured_restaurants_title")}</span
            >
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            {#if loading && filteredRestaurants.length === 0}
              {t("loading")}
            {:else}
              {currentLocationName} — {formatNumber(filteredRestaurants.length)}
              {isMartMode
                ? t("mart_and_grocery")
                : t("restaurants_and_outlets")}
            {/if}
          </p>
        </div>
      </div>

      {#if loading && filteredRestaurants.length === 0}
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          {#each [1, 2, 3] as _}
            <div
              class="h-72 rounded-3xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"
            ></div>
          {/each}
        </div>
      {:else if filteredRestaurants.length === 0}
        <div
          class="bg-white dark:bg-white/[0.04] backdrop-blur-xl rounded-3xl border border-slate-200 dark:border-white/[0.08] p-12 text-center space-y-3 shadow-xs dark:shadow-none"
        >
          <Store class="w-12 h-12 text-slate-400 dark:text-slate-600 mx-auto" />
          <h3 class="font-bold text-slate-700 dark:text-slate-300">
            {isMartMode ? t("no_marts_found") : t("no_restaurants_found")}
          </h3>
          <Button
            onclick={() => {
              selectedCuisine = "ALL";
              searchQuery = "";
              searchModal.searchQuery = "";
            }}
            variant="outline"
            class="rounded-full text-xs font-bold border-slate-300 dark:border-white/20 text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-white/10"
          >
            {t("reset_all_filters")}
          </Button>
        </div>
      {:else}
        {#if (filteredRestaurants[0]?.distance_km ?? 0) > 30}
          <div
            class="p-3.5 sm:p-4 rounded-2xl bg-amber-500/10 backdrop-blur-sm border border-amber-500/20 flex items-start gap-3"
          >
            <MapPin
              class="w-5 h-5 text-rose-500 dark:text-rose-400 shrink-0 mt-0.5"
            />
            <div class="text-xs leading-relaxed space-y-0.5">
              <p class="font-bold text-slate-900 dark:text-white">
                বর্তমান লাইভ অবস্থান: <span
                  class="text-rose-600 dark:text-rose-400"
                  >{userLocation.address || currentLocationName}</span
                >
              </p>
              <p class="text-slate-600 dark:text-slate-400">
                {currentLocationName} এলাকায় এখনো সরাসরি স্থানীয় মার্চেন্ট অনবোর্ডিং
                চলছে। তবে আপনি প্ল্যাটফর্মের সকল রেস্তোরাঁ ও মেনু সরাসরি এক্সপ্লোর
                ও প্রিভিউ করতে পারছেন।
              </p>
            </div>
          </div>
        {/if}
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
          {#each filteredRestaurants as r}
            {@const restEta = getDeliveryEstimate({
              distanceKm: r.distance_km,
              merchantLat: r.location?.lat,
              merchantLng: r.location?.lng,
              userLat: userLocation.lat,
              userLng: userLocation.lng,
              prepTimeMin: r.prep_time_avg || 25,
            })}
            <Card
              class="rounded-3xl border border-slate-200 dark:border-white/[0.08] shadow-xs hover:shadow-lg dark:shadow-none dark:hover:shadow-[0_0_30px_rgba(139,92,246,0.1)] transition-all overflow-hidden flex flex-col justify-between group bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl hover:border-violet-400/40"
            >
              <div>
                <!-- Rappi Cover Image with tags & Logo Avatar (Clickable to Restaurant Menu) -->
                <a
                  href="/restaurants/{r.slug || r.id}"
                  class="block relative h-44 w-full bg-white/[0.02] overflow-hidden cursor-pointer group/img"
                  title="{r.business_name} - {isMartMode
                    ? 'পণ্য ও অর্ডার'
                    : 'মেনু ও অর্ডার'}"
                >
                  <img
                    src={r.cover_image_url ||
                      r.banner_url ||
                      (isMartMode
                        ? "https://images.unsplash.com/photo-1578916171728-46686eac8d58?w=800"
                        : "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=800")}
                    alt={r.business_name}
                    class="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105 pointer-events-none"
                  />
                  <div
                    class="absolute inset-0 bg-gradient-to-t from-[#0a0a1a]/80 via-transparent to-transparent pointer-events-none"
                  ></div>

                  <!-- Floating Promo Badges -->
                  <div
                    class="absolute top-3 left-3 flex items-center gap-1.5 pointer-events-none"
                  >
                    <Badge
                      class="bg-black/65 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                    >
                      <Clock class="w-3 h-3 text-emerald-400 mr-1" />
                      {restEta.etaText}
                    </Badge>
                    {#if restEta.distanceKm < 1.0}
                      <Badge
                        class="bg-emerald-500/80 backdrop-blur-md text-white border-0 text-[10px] font-bold"
                      >
                        {t("free_delivery")}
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
                    title={i18n.isBangla
                      ? "পছন্দের তালিকায় রাখুন"
                      : "Add to favorites"}
                  >
                    <Heart
                      class="w-4 h-4 {favoriteStoreIds[r.id]
                        ? 'fill-rose-500 text-rose-500'
                        : 'text-white/70'}"
                    />
                  </button>

                  <!-- Distance Chip -->
                  <div class="absolute bottom-3 right-3 pointer-events-none">
                    <span
                      class="px-2.5 py-0.5 rounded-full bg-black/65 text-white text-[10px] font-bold backdrop-blur-md flex items-center gap-1"
                    >
                      <MapPin class="w-3 h-3 text-cyan-400" />
                      {restEta.distanceText}
                      {i18n.isBangla ? "দূরে" : "away"}
                    </span>
                  </div>
                </a>

                <!-- Content & Metadata -->
                <CardContent class="p-5 space-y-3">
                  <div class="flex items-start justify-between gap-2">
                    <div>
                      <a
                        href="/restaurants/{r.slug || r.id}"
                        class="hover:underline block"
                      >
                        <h3
                          class="font-black text-slate-900 dark:text-white text-base leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
                        >
                          {r.business_name}
                        </h3>
                      </a>
                      <p
                        class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-1"
                      >
                        {r.description}
                      </p>
                    </div>
                    <div
                      class="flex items-center gap-1 px-2 py-1 rounded-xl bg-amber-500/10 text-amber-500 dark:text-amber-400 border border-amber-500/20 text-xs font-bold shrink-0"
                    >
                      <Star
                        class="w-3.5 h-3.5 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400"
                      />
                      <span>{formatNumber(r.rating_avg || "4.8")}</span>
                    </div>
                  </div>

                  <!-- Distance & ETA Info Row -->
                  <div class="flex flex-wrap items-center gap-2">
                    <span
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 border border-cyan-200/70 dark:border-cyan-800/40 text-[10px] font-bold"
                    >
                      <MapPin class="w-3 h-3 shrink-0" />
                      {restEta.distanceText}
                      {i18n.isBangla ? "দূরে" : "away"}
                    </span>
                    <span
                      class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-800/40 text-[10px] font-bold"
                    >
                      <Clock class="w-3 h-3 shrink-0" />
                      {restEta.etaText}
                    </span>
                  </div>

                  <p
                    class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1"
                  >
                    <MapPin
                      class="w-3 h-3 text-slate-400 dark:text-slate-600 shrink-0"
                    />
                    <span class="truncate">{r.full_address}</span>
                  </p>
                </CardContent>
              </div>

              <!-- Footer Action -->
              <div
                class="px-5 pb-5 pt-0 flex items-center justify-between border-t border-slate-100 dark:border-white/[0.06] pt-3"
              >
                <Badge
                  variant="outline"
                  class="border-emerald-500/20 text-emerald-600 dark:text-emerald-400 bg-emerald-500/10 text-[10px] font-bold"
                >
                  {t("halal_food")}
                </Badge>
                <a
                  href="/restaurants/{r.slug || r.id}"
                  class="inline-flex items-center gap-1.5 text-xs font-black text-violet-600 dark:text-violet-400 hover:text-cyan-600 dark:hover:text-cyan-400 transition-colors cursor-pointer"
                >
                  <span>{t("view_menu_and_order")}</span>
                  <ArrowRight
                    class="w-3.5 h-3.5 transition-transform group-hover:translate-x-1"
                  />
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
          <h2
            class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
          >
            <Flame class="w-5 h-5 text-amber-500 dark:text-amber-400" />
            <span>{t("trending_dishes_title")}</span>
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            {t("trending_dishes_sub")}
          </p>
        </div>
      </div>

      {#if loadingDishes && filteredDishes.length === 0}
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {#each [1, 2, 3, 4, 5, 6] as _}
            <div
              class="h-28 rounded-2xl bg-slate-200/70 dark:bg-white/[0.04] border border-slate-200 dark:border-white/[0.06] animate-pulse"
            ></div>
          {/each}
        </div>
      {:else}
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {#each filteredDishes.slice(0, 6) as dish}
            {@const finalPrice =
              dish.discountPrice > 0 ? dish.discountPrice : dish.basePrice}
            {@const dishEta = getDeliveryEstimate({
              distanceKm: dish.distanceKm,
              merchantLat: dish.merchantLat,
              merchantLng: dish.merchantLng,
              userLat: userLocation.lat,
              userLng: userLocation.lng,
              prepTimeMin: dish.prepTime,
            })}
            <div
              class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-3.5 flex items-center gap-3.5 shadow-xs hover:shadow-md dark:shadow-none hover:border-violet-400/30 dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.08)] transition-all group"
            >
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
                  <span
                    class="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-rose-500/90 text-white font-bold text-[8px]"
                  >
                    {t("offer_tag")}
                  </span>
                {/if}
              </a>

              <div class="flex-1 min-w-0">
                <a
                  href="/restaurants/{dish.restaurantId}"
                  class="hover:underline block"
                >
                  <p
                    class="text-[10px] font-bold text-slate-500 dark:text-slate-400 truncate"
                  >
                    {dish.restaurantName}
                  </p>
                  <h4
                    class="font-bold text-xs text-slate-900 dark:text-white truncate leading-snug group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
                  >
                    {dish.name}
                  </h4>
                </a>
                <p
                  class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5"
                >
                  {dish.description}
                </p>
                <!-- Distance & Delivery ETA Badges inside Product -->
                <div class="flex flex-wrap items-center gap-1.5 mt-1.5">
                  <span
                    class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-cyan-50 dark:bg-cyan-950/40 text-cyan-700 dark:text-cyan-300 text-[9px] font-bold"
                  >
                    <MapPin class="w-2.5 h-2.5 shrink-0" />
                    {dishEta.distanceText}
                  </span>
                  <span
                    class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300 text-[9px] font-bold"
                  >
                    <Clock class="w-2.5 h-2.5 shrink-0" />
                    {dishEta.etaShortText}
                  </span>
                </div>
                <div class="flex items-center justify-between mt-2">
                  <div class="flex items-baseline gap-1.5">
                    <span
                      class="text-xs font-black text-slate-900 dark:text-white"
                      >{formatPrice(finalPrice)}</span
                    >
                    {#if dish.discountPrice > 0}
                      <span
                        class="text-[10px] text-slate-400 dark:text-slate-500 line-through"
                        >{formatPrice(dish.basePrice)}</span
                      >
                    {/if}
                  </div>
                  <Button
                    onclick={() => handleAddToCart(dish)}
                    size="sm"
                    class="h-7 px-2.5 rounded-lg bg-gradient-to-r from-violet-600 to-cyan-500 hover:from-violet-500 hover:to-cyan-400 text-white text-[11px] font-bold shadow-[0_0_10px_rgba(139,92,246,0.3)] cursor-pointer border-0"
                  >
                    <Plus class="w-3.5 h-3.5 mr-0.5" />
                    <span>{t("add")}</span>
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
          <h2
            class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
          >
            <Sparkles class="w-5 h-5 text-violet-600 dark:text-violet-400" />
            <span>{t("recommended_for_you")}</span>
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            {t("recommended_for_you_sub")}
          </p>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3">
          {#each aiRecommendations as rec}
            {@const recEta = getDeliveryEstimate({
              distanceKm: rec.distance_km,
              prepTimeMin: rec.prep_time_avg || 25,
            })}
            <a
              href="/restaurants/{rec.restaurant_id}"
              class="rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] p-3.5 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_20px_rgba(139,92,246,0.1)] transition-all group text-center"
            >
              <div
                class="w-12 h-12 mx-auto rounded-xl bg-violet-500/10 text-violet-600 dark:text-violet-400 flex items-center justify-center mb-2 group-hover:scale-110 transition-transform"
              >
                <Store class="w-5 h-5" />
              </div>
              <h4
                class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-violet-600 dark:group-hover:text-violet-400 transition-colors"
              >
                {rec.restaurant_name}
              </h4>
              <div
                class="flex items-center justify-center gap-2 mt-1.5 text-[9px] font-bold"
              >
                <span
                  class="inline-flex items-center gap-0.5 text-cyan-600 dark:text-cyan-400"
                >
                  <MapPin class="w-2.5 h-2.5" />
                  {recEta.distanceText}
                </span>
                <span
                  class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400"
                >
                  <Clock class="w-2.5 h-2.5" />
                  {recEta.etaShortText}
                </span>
              </div>
              <Badge
                class="mt-1.5 bg-violet-500/10 text-violet-600 dark:text-violet-400 border-violet-500/20 text-[10px]"
              >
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
          <h2
            class="text-lg sm:text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2"
          >
            <Flame class="w-5 h-5 text-rose-500 dark:text-rose-400" />
            <span>{t("trending_now")}</span>
          </h2>
          <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
            {t("trending_now_sub")}
          </p>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
          {#each aiTrending as item, i}
            {@const trendEta = getDeliveryEstimate({
              distanceKm: item.distance_km,
              prepTimeMin: item.prep_time_avg || 25,
            })}
            <a
              href={item.merchant_id
                ? `/restaurants/${item.merchant_id}`
                : "/search?q=" + encodeURIComponent(item.name)}
              class="flex items-center gap-3 p-3 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] hover:border-rose-400/30 shadow-xs hover:shadow-md dark:shadow-none transition-all group"
            >
              <div
                class="w-9 h-9 rounded-xl bg-rose-500/10 text-rose-500 dark:text-rose-400 flex items-center justify-center shrink-0 font-black text-sm"
              >
                {formatNumber(i + 1)}
              </div>
              <div class="flex-1 min-w-0">
                <p
                  class="text-xs font-bold text-slate-900 dark:text-white truncate group-hover:text-rose-600 dark:group-hover:text-rose-400 transition-colors"
                >
                  {item.name}
                </p>
                <p
                  class="text-[10px] text-slate-500 dark:text-slate-400 truncate"
                >
                  {item.restaurant_name}
                </p>
                <div class="flex items-center gap-2 mt-1 text-[9px] font-bold">
                  <span
                    class="inline-flex items-center gap-0.5 text-cyan-600 dark:text-cyan-400"
                  >
                    <MapPin class="w-2.5 h-2.5" />
                    {trendEta.distanceText}
                  </span>
                  <span
                    class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400"
                  >
                    <Clock class="w-2.5 h-2.5" />
                    {trendEta.etaShortText}
                  </span>
                </div>
              </div>
              <Badge
                class="bg-rose-500/10 text-rose-500 dark:text-rose-400 border-rose-500/20 text-[10px] shrink-0"
              >
                {formatNumber(item.order_count)}+ {t("orders_count_badge")}
              </Badge>
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <!-- ========================================== -->
    <!-- 9. RAPPI 3-STEP ORDERING PROCESS GUIDE     -->
    <!-- ========================================== -->
    <section class="text-center space-y-6 sm:space-y-8">
      <div class="max-w-xl mx-auto space-y-2">
        <Badge
          variant="outline"
          class="border-violet-500/30 text-violet-600 dark:text-violet-400 bg-violet-500/10 text-xs font-bold"
        >
          {i18n.isBangla ? "সহজ ৩টি ধাপ" : "Easy 3 Steps"}
        </Badge>
        <h2
          class="text-2xl font-black text-slate-900 dark:text-white tracking-tight"
        >
          {t("how_it_works")}
        </h2>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          {i18n.isBangla
            ? "অর্ডার থেকে শুরু করে গরম খাবার পাওয়া পর্যন্ত নিখুঁত ও সুরক্ষিত প্রক্রিয়া"
            : "Seamless & secure process from ordering to hot delivery"}
        </p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-4 sm:gap-6 relative">
        <!-- Step 1 -->
        <div
          class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
        >
          <div
            class="w-10 h-10 rounded-xl bg-gradient-to-br from-violet-600 to-violet-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(139,92,246,0.3)]"
          >
            {formatNumber(1)}
          </div>
          <h3 class="font-black text-sm text-slate-900 dark:text-white">
            {t("step_1_title")}
          </h3>
          <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
            {t("step_1_desc")}
          </p>
        </div>

        <!-- Step 2 -->
        <div
          class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
        >
          <div
            class="w-10 h-10 rounded-xl bg-gradient-to-br from-cyan-600 to-cyan-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(34,211,238,0.3)]"
          >
            {formatNumber(2)}
          </div>
          <h3 class="font-black text-sm text-slate-900 dark:text-white">
            {t("step_2_title")}
          </h3>
          <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
            {t("step_2_desc")}
          </p>
        </div>

        <!-- Step 3 -->
        <div
          class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
        >
          <div
            class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-600 to-emerald-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(16,185,129,0.3)]"
          >
            {formatNumber(3)}
          </div>
          <h3 class="font-black text-sm text-slate-900 dark:text-white">
            {t("step_3_title")}
          </h3>
          <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
            {t("step_3_desc")}
          </p>
        </div>
      </div>
    </section>
  </div>

  <!-- ========================================== -->
  <!-- 10. RAPPI-STYLE FLOATING APP QR WIDGET     -->
  <!-- ========================================== -->
  <aside
    class="fixed bottom-5 right-24 z-40 hidden md:block"
    aria-label="Mobile app download"
  >
    <div class="relative">
      <button
        onclick={() => (showAppQrModal = !showAppQrModal)}
        class="flex items-center gap-2 px-4 py-2.5 rounded-full bg-white dark:bg-white/[0.08] backdrop-blur-2xl hover:bg-slate-50 dark:hover:bg-white/[0.12] text-slate-800 dark:text-white text-xs font-bold shadow-md dark:shadow-[0_0_20px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] transition-all cursor-pointer hover:scale-105"
      >
        <Smartphone class="w-4 h-4 text-cyan-500 dark:text-cyan-400" />
        <span>{t("mobile_app")}</span>
        <QrCode class="w-3.5 h-3.5 text-amber-500 dark:text-amber-400" />
      </button>

      {#if showAppQrModal}
        <div
          class="absolute bottom-12 right-0 w-64 bg-white dark:bg-[#0a0a1a]/95 backdrop-blur-2xl rounded-2xl shadow-xl dark:shadow-[0_0_30px_rgba(139,92,246,0.15)] border border-slate-200 dark:border-white/[0.1] p-4 text-center space-y-3 z-50"
        >
          <div
            class="flex items-center justify-between pb-2 border-b border-slate-100 dark:border-white/[0.06]"
          >
            <span class="text-xs font-black text-slate-900 dark:text-white"
              >{t("kazi_mobile_app")}</span
            >
            <button
              onclick={() => (showAppQrModal = false)}
              class="text-slate-400 hover:text-slate-700 dark:text-slate-500 dark:hover:text-white transition-colors cursor-pointer"
            >
              <X class="w-3.5 h-3.5" />
            </button>
          </div>
          <div
            class="w-36 h-36 mx-auto bg-slate-50 dark:bg-white/[0.06] rounded-xl flex items-center justify-center border border-slate-200 dark:border-white/[0.08] p-2"
          >
            <img
              src="https://api.qrserver.com/v1/create-qr-code/?size=140x140&data=http://localhost:5174/"
              alt="KAZI App QR"
              class="w-full h-full rounded"
            />
          </div>
          <p
            class="text-[11px] text-slate-600 dark:text-slate-400 leading-snug"
          >
            {t("scan_qr_desc")}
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
