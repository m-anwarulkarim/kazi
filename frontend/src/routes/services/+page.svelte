<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { resolveServiceImage } from '$lib/data/service-images';
	import {
		Sparkles,
		Zap,
		ShoppingBasket,
		Pill,
		Package,
		Car,
		Wrench,
		Scissors,
		Shirt,
		Stethoscope,
		Plane,
		Bus,
		Film,
		HeartHandshake,
		Bot,
		ChefHat,
		Send,
		Receipt,
		Building2,
		Leaf,
		Gift,
		Store,
		UtensilsCrossed,
		HeartPulse,
		Wallet
	} from 'lucide-svelte';

	const ICON_MAP: Record<string, any> = {
		Sparkles, Zap, ShoppingBasket, Pill, Package, Car, Wrench, Scissors, Shirt,
		Stethoscope, Plane, Bus, Film, HeartHandshake, Bot, ChefHat, Send, Receipt,
		Building2, Leaf, Gift, Store, UtensilsCrossed, HeartPulse, Wallet
	};

	let isBn = $derived(i18n.isBangla);
	let summary = $state<Record<string, { active_offers?: number; min_price_bdt?: number; total_bookings?: number }>>({});
	let dynamicHubItems = $state<Array<{ slug?: string; href: string; title: string; titleBn: string; desc: string; descBn: string; icon: any; tag: string; tagBn: string; imageUrl?: string }>>([]);
	let lastServiceKey = '';

	const HUB_ITEMS = [
		{ href: '/turbo-mart', title: 'Turbo Mart (20 min)', titleBn: 'টার্বো মার্ট (২০ মি.)', desc: 'Dark store express grocery delivery', descBn: 'ডার্ক স্টোর এক্সপ্রেস গ্রোসারি', icon: Zap, tag: '20 min', tagBn: '২০ মি.' },
		{ href: '/grocery', title: 'Fresh Grocery', titleBn: 'কাঁচাবাজার ও গ্রোসারি', desc: 'Fresh vegetables, fish & meat', descBn: 'তাজা সবজি, মাছ ও মাংস', icon: ShoppingBasket, tag: 'Fresh', tagBn: 'ফ্রেশ' },
		{ href: '/pharmacy', title: 'KAZI Pharmacy', titleBn: 'কাজী ফার্মেসি', desc: 'Prescriptions & genuine medicine', descBn: 'প্রেসক্রিপশন ও আসল ওষুধ', icon: Pill, tag: '24/7', tagBn: '২৪/৭' },
		{ href: '/parcel', title: 'KAZI Parcel', titleBn: 'কাজী পার্সেল', desc: 'Same-day pickup & delivery', descBn: 'সেম-ডে পিকআপ ও ডেলিভারি', icon: Package, tag: '60 min', tagBn: '৬০ মি.' },
		{ href: '/rides', title: 'KAZI Rides', titleBn: 'কাজী রাইডস', desc: 'Bike, car & premium rides', descBn: 'বাইক, কার ও প্রিমিয়াম', icon: Car, tag: 'Live', tagBn: 'লাইভ' },
		{ slug: 'home', href: '/services/home', title: 'Home Services', titleBn: 'হোম সার্ভিস', desc: 'AC repair, electrician & cleaning', descBn: 'এসি, ইলেকট্রিশিয়ান ও ক্লিনিং', icon: Wrench, tag: 'Warranty', tagBn: 'ওয়ারেন্টি' },
		{ slug: 'beauty', href: '/services/beauty', title: 'Beauty & Wellness', titleBn: 'বিউটি ও ওয়েলনেস', desc: 'Salon & spa at your home', descBn: 'সেলুন ও স্পা এখন বাসায়', icon: Scissors, tag: 'Home', tagBn: 'হোম' },
		{ slug: 'laundry', href: '/services/laundry', title: 'Laundry & Dry Clean', titleBn: 'লন্ড্রি ও ড্রাই ক্লিন', desc: 'Free pickup, 24-hour delivery', descBn: 'ফ্রি পিকআপ, ২৪ ঘণ্টায় ডেলিভারি', icon: Shirt, tag: 'Express', tagBn: 'এক্সপ্রেস' },
		{ slug: 'telehealth', href: '/services/telehealth', title: 'Telehealth & Lab', titleBn: 'টেলিহেলথ ও ল্যাব', desc: 'Video doctor & home lab tests', descBn: 'ভিডিও ডাক্তার ও হোম টেস্ট', icon: Stethoscope, tag: 'BMDC', tagBn: 'BMDC' },
		{ slug: 'travel', href: '/services/travel', title: 'Travel & Hotels', titleBn: 'ট্রাভেল ও হোটেল', desc: 'Resorts, flights & tour deals', descBn: 'রিসোর্ট, ফ্লাইট ও ট্যুর', icon: Plane, tag: 'Deals', tagBn: 'ডিল' },
		{ slug: 'transport', href: '/services/transport', title: 'Bus & Metro Tickets', titleBn: 'বাস ও মেট্রো টিকেট', desc: 'Intercity bus & MRT passes', descBn: 'ইন্টারসিটি বাস ও MRT পাস', icon: Bus, tag: 'E-Ticket', tagBn: 'ই-টিকিট' },
		{ slug: 'events', href: '/services/events', title: 'Movies & Events', titleBn: 'মুভি ও ইভেন্ট', desc: 'Cineplex & concert passes', descBn: 'সিনেপ্লেক্স ও কনসার্ট পাস', icon: Film, tag: 'QR Pass', tagBn: 'QR পাস' },
		{ slug: 'charity', href: '/services/charity', title: 'Charity & Food Bank', titleBn: 'চ্যারিটি ও ফুড ব্যাংক', desc: 'Transparent micro-donations', descBn: 'স্বচ্ছ মাইক্রো-ডোনেশন', icon: HeartHandshake, tag: 'Impact', tagBn: 'ইমপ্যাক্ট' },
		{ href: '/ai/assistant', title: 'AI Shopping Assistant', titleBn: 'AI শপিং অ্যাসিস্ট্যান্ট', desc: 'Live streaming KAZI AI chat', descBn: 'লাইভ স্ট্রিমিং বাংলা AI', icon: Bot, tag: 'AI', tagBn: 'AI' },
		{ href: '/ai/meal-planner', title: 'AI Meal Planner', titleBn: 'AI মিল প্ল্যানার', desc: 'Budget-friendly recipe-to-cart', descBn: 'বাজেট অনুযায়ী রেসিপি-টু-কার্ট', icon: ChefHat, tag: 'AI', tagBn: 'AI' },
		{ href: '/wallet/transfer', title: 'P2P Send Money', titleBn: 'P2P সেন্ড মানি', desc: 'Zero-fee instant transfers', descBn: 'জিরো ফি ইনস্ট্যান্ট ট্রান্সফার', icon: Send, tag: 'Fintech', tagBn: 'ফিনটেক' },
		{ href: '/wallet/bills', title: 'Utility Bill Pay', titleBn: 'ইউটিলিটি বিল পে', desc: 'Electricity, gas, water & recharge', descBn: 'বিদ্যুৎ, গ্যাস, পানি ও রিচার্জ', icon: Receipt, tag: 'Fintech', tagBn: 'ফিনটেক' },
		{ href: '/corporate', title: 'KAZI Corporate (B2B)', titleBn: 'কাজী কর্পোরেট (B2B)', desc: 'Office lunches & bulk catering', descBn: 'অফিস লাঞ্চ ও বাল্ক ক্যাটারিং', icon: Building2, tag: 'B2B', tagBn: 'B2B' },
		{ href: '/sustainability', title: 'Food Rescue & Green', titleBn: 'ফুড রেসকিউ ও গ্রিন', desc: 'Up to 60% off surplus food rescue', descBn: '৬০% ছাড়ে সারপ্লাস ফুড রেসকিউ', icon: Leaf, tag: 'Eco', tagBn: 'ইকো' },
		{ href: '/rewards/games', title: 'Reward Games', titleBn: 'রিওয়ার্ড গেমস', desc: 'Spin wheel & daily streaks', descBn: 'স্পিন হুইল ও ডেইলি স্ট্রিক', icon: Gift, tag: 'Win', tagBn: 'জিতুন' }
	];

	let displayItems = $derived.by(() => {
		if (dynamicHubItems.length === 0) return HUB_ITEMS;
		const seenHrefs = new Set(dynamicHubItems.map((i) => i.href));
		return [...dynamicHubItems, ...HUB_ITEMS.filter((h) => !seenHrefs.has(h.href))];
	});

	async function loadDynamicServices(cc: string, city: string) {
		try {
			const params = new URLSearchParams();
			if (cc) params.set('country', cc);
			if (city) params.set('city', city);
			const res = await api.get<any[]>(`/services/items?${params.toString()}`);
			if (res.success && Array.isArray(res.data) && res.data.length > 0) {
				dynamicHubItems = res.data.map((s) => ({
					slug: s.slug,
					href: s.href || `/vertical/${s.slug}`,
					title: s.title,
					titleBn: s.title_bn || s.title,
					desc: s.subtitle || '',
					descBn: s.subtitle_bn || s.subtitle || '',
					icon: ICON_MAP[s.icon] || Store,
					tag: s.badge || 'Live',
					tagBn: s.badge_bn || s.badge || 'লাইভ',
					imageUrl: resolveServiceImage(s.slug, s.image_url)
				}));
			} else {
				dynamicHubItems = [];
			}
		} catch {
			// keep static HUB_ITEMS fallback
		}
	}

	$effect(() => {
		const cc = (country.code || 'BD').toUpperCase();
		const city = userLocation.areaName || '';
		const key = `${cc}_${city}`;
		if (key !== lastServiceKey) {
			lastServiceKey = key;
			void loadDynamicServices(cc, city);
		}
	});

	onMount(async () => {
		try {
			const res = await api.get<Record<string, any>>('/verticals/summary');
			if (res.success && res.data) summary = res.data;
		} catch {
			// keep graceful fallback labels
		}
	});
</script>

<svelte:head>
	<title>{t('kazi_superapp_service_hub_kazi')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto px-4 py-8 space-y-6">
	<div class="rounded-3xl bg-gradient-to-r from-[#072B1F] via-[#0B3D2C] to-[#062218] border border-[#00EB79]/20 text-white p-6 sm:p-8 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2"><Sparkles class="w-3.5 h-3.5 mr-1" /> ALL-IN-ONE SUPERAPP</Badge>
		<h1 class="text-2xl sm:text-3xl font-black">{t('kazi_superapp_service_hub')}</h1>
		<p class="text-xs sm:text-sm text-white/90 mt-1">
			{t('food_mart_pharmacy_parcel_rides_home_services_fint')}
		</p>
	</div>

	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3 sm:gap-4">
		{#each displayItems as item}
			{@const live = item.slug ? summary[item.slug] : undefined}
			{@const Icon = item.icon}
			{@const cardImg = 'imageUrl' in item && item.imageUrl ? item.imageUrl : resolveServiceImage(item.slug)}
			<a href={item.href} class="block group">
				<Card class="rounded-2xl overflow-hidden border-slate-200/80 dark:border-white/10 hover:border-[#00EB79] hover:shadow-md transition-all h-full">
					{#if cardImg}
						<div class="relative h-24 w-full overflow-hidden bg-slate-900">
							<img
								src={cardImg}
								alt={isBn ? item.titleBn : item.title}
								loading="lazy"
								decoding="async"
								class="h-full w-full object-cover transition-transform duration-500 group-hover:scale-105"
							/>
							<div class="absolute inset-0 bg-gradient-to-t from-black/70 via-black/20 to-transparent"></div>
							<div class="absolute top-2 right-2">
								{#if live && (live.active_offers || 0) > 0}
									<Badge class="bg-black/65 backdrop-blur-md text-[#00EB79] border border-[#00EB79]/35 text-[10px] font-bold">
										{live.active_offers} {isBn ? 'অফার' : 'Offers'}
									</Badge>
								{:else}
									<Badge class="bg-black/65 backdrop-blur-md text-[#00EB79] border border-[#00EB79]/35 text-[10px] font-bold">
										{isBn ? item.tagBn : item.tag}
									</Badge>
								{/if}
							</div>
							<span
								class="absolute bottom-2 left-2.5 inline-flex h-8 w-8 items-center justify-center rounded-lg bg-black/65 backdrop-blur-md border border-[#00EB79]/35 text-[#00EB79]"
							>
								<Icon class="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
							</span>
						</div>
					{/if}
					<CardContent class="p-4 space-y-2 flex flex-col justify-between h-full">
						<div class="space-y-2">
							{#if !cardImg}
								<div class="flex items-center justify-between gap-1">
									<span
										class="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#5B4DFF]/10 dark:bg-[#00EB79]/15 border border-[#5B4DFF]/20 dark:border-[#00EB79]/25 text-[#5B4DFF] dark:text-[#00EB79] group-hover:scale-110 transition-transform"
									>
										<Icon class="h-[22px] w-[22px]" strokeWidth={1.75} aria-hidden="true" />
									</span>
									{#if live && (live.active_offers || 0) > 0}
										<Badge class="bg-[#00EB79]/15 text-emerald-800 dark:text-[#00EB79] border border-[#00EB79]/25 text-[10px] font-bold">
											{live.active_offers} {isBn ? 'অফার' : 'Offers'}
										</Badge>
									{:else}
										<Badge class="bg-[#00EB79]/15 text-[#00EB79] border border-[#00EB79]/25 text-[10px] font-bold">
											{isBn ? item.tagBn : item.tag}
										</Badge>
									{/if}
								</div>
							{/if}
							<h2 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#00EB79]">{isBn ? item.titleBn : item.title}</h2>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 leading-snug">{isBn ? item.descBn : item.desc}</p>
						</div>
						{#if live && (live.min_price_bdt || 0) > 0}
							<p class="text-[10px] font-bold text-emerald-700 dark:text-[#00EB79] pt-1">
								{isBn ? `শুরু ৳${live.min_price_bdt} থেকে` : `From ৳${live.min_price_bdt}`}
							</p>
						{/if}
					</CardContent>
				</Card>
			</a>
		{/each}
	</div>
</div>
