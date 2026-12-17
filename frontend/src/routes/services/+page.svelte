<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import VerticalAiHero, { type VerticalPromptPill } from '$lib/components/shared/VerticalAiHero.svelte';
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
	let serviceQuery = $state('');
	let summary = $state<Record<string, { active_offers?: number; min_price_bdt?: number; total_bookings?: number }>>({});
	let dynamicHubItems = $state<Array<{ slug?: string; href: string; title: string; titleBn: string; desc: string; descBn: string; icon: any; tag: string; tagBn: string; imageUrl?: string }>>([]);
	let lastServiceKey = '';

	const HUB_ITEMS = [
		{ href: '/turbo-mart', title: 'Turbo Mart (20 min)', titleBn: 'Turbo Mart (20 min)', desc: 'Dark store express grocery delivery', descBn: 'Dark store express grocery delivery', icon: Zap, tag: '20 min', tagBn: '20 min' },
		{ href: '/grocery', title: 'Fresh Grocery', titleBn: 'Fresh Grocery', desc: 'Fresh vegetables, fish & meat', descBn: 'Fresh vegetables, fish & meat', icon: ShoppingBasket, tag: 'Fresh', tagBn: 'Fresh' },
		{ href: '/pharmacy', title: 'KAZI Pharmacy', titleBn: 'KAZI Pharmacy', desc: 'Prescriptions & genuine medicine', descBn: 'Prescriptions & genuine medicine', icon: Pill, tag: '24/7', tagBn: '24/7' },
		{ href: '/parcel', title: 'KAZI Parcel', titleBn: 'KAZI Parcel', desc: 'Same-day pickup & delivery', descBn: 'Same-day pickup & delivery', icon: Package, tag: '60 min', tagBn: '60 min' },
		{ href: '/rides', title: 'KAZI Rides', titleBn: 'KAZI Rides', desc: 'Bike, car & premium rides', descBn: 'Bike, car & premium rides', icon: Car, tag: 'Live', tagBn: 'Live' },
		{ slug: 'home', href: '/services/home', title: 'Home Services', titleBn: 'Home Services', desc: 'AC repair, electrician & cleaning', descBn: 'AC repair, electrician & cleaning', icon: Wrench, tag: 'Warranty', tagBn: 'Warranty' },
		{ slug: 'beauty', href: '/services/beauty', title: 'Beauty & Wellness', titleBn: 'Beauty & Wellness', desc: 'Salon & spa at your home', descBn: 'Salon & spa at your home', icon: Scissors, tag: 'Home', tagBn: 'Home' },
		{ slug: 'laundry', href: '/services/laundry', title: 'Laundry & Dry Clean', titleBn: 'Laundry & Dry Clean', desc: 'Free pickup, 24-hour delivery', descBn: 'Free pickup, 24-hour delivery', icon: Shirt, tag: 'Express', tagBn: 'Express' },
		{ slug: 'telehealth', href: '/services/telehealth', title: 'Telehealth & Lab', titleBn: 'Telehealth & Lab', desc: 'Video doctor & home lab tests', descBn: 'Video doctor & home lab tests', icon: Stethoscope, tag: 'BMDC', tagBn: 'BMDC' },
		{ slug: 'travel', href: '/services/travel', title: 'Travel & Hotels', titleBn: 'Travel & Hotels', desc: 'Resorts, flights & tour deals', descBn: 'Resorts, flights & tour deals', icon: Plane, tag: 'Deals', tagBn: 'Deals' },
		{ slug: 'transport', href: '/services/transport', title: 'Bus & Metro Tickets', titleBn: 'Bus & Metro Tickets', desc: 'Intercity bus & MRT passes', descBn: 'Intercity bus & MRT passes', icon: Bus, tag: 'E-Ticket', tagBn: 'E-Ticket' },
		{ slug: 'events', href: '/services/events', title: 'Movies & Events', titleBn: 'Movies & Events', desc: 'Cineplex & concert passes', descBn: 'Cineplex & concert passes', icon: Film, tag: 'QR Pass', tagBn: 'QR Pass' },
		{ slug: 'charity', href: '/services/charity', title: 'Charity & Food Bank', titleBn: 'Charity & Food Bank', desc: 'Transparent micro-donations', descBn: 'Transparent micro-donations', icon: HeartHandshake, tag: 'Impact', tagBn: 'Impact' },
		{ href: '/ai/assistant', title: 'AI Shopping Assistant', titleBn: 'AI Shopping Assistant', desc: 'Live streaming KAZI AI chat', descBn: 'Live streaming KAZI AI chat', icon: Bot, tag: 'AI', tagBn: 'AI' },
		{ href: '/ai/meal-planner', title: 'AI Meal Planner', titleBn: 'AI Meal Planner', desc: 'Budget-friendly recipe-to-cart', descBn: 'Budget-friendly recipe-to-cart', icon: ChefHat, tag: 'AI', tagBn: 'AI' },
		{ href: '/wallet/transfer', title: 'P2P Send Money', titleBn: 'P2P Send Money', desc: 'Zero-fee instant transfers', descBn: 'Zero-fee instant transfers', icon: Send, tag: 'Fintech', tagBn: 'Fintech' },
		{ href: '/wallet/bills', title: 'Utility Bill Pay', titleBn: 'Utility Bill Pay', desc: 'Electricity, gas, water & recharge', descBn: 'Electricity, gas, water & recharge', icon: Receipt, tag: 'Fintech', tagBn: 'Fintech' },
		{ href: '/corporate', title: 'KAZI Corporate (B2B)', titleBn: 'KAZI Corporate (B2B)', desc: 'Office lunches & bulk catering', descBn: 'Office lunches & bulk catering', icon: Building2, tag: 'B2B', tagBn: 'B2B' },
		{ href: '/sustainability', title: 'Food Rescue & Green', titleBn: 'Food Rescue & Green', desc: 'Up to 60% off surplus food rescue', descBn: 'Up to 60% off surplus food rescue', icon: Leaf, tag: 'Eco', tagBn: 'Eco' },
		{ href: '/rewards/games', title: 'Reward Games', titleBn: 'Reward Games', desc: 'Spin wheel & daily streaks', descBn: 'Spin wheel & daily streaks', icon: Gift, tag: 'Win', tagBn: 'Win' }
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
					tagBn: s.badge || 'Live',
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

	let filteredDisplayItems = $derived.by(() => {
		const q = serviceQuery.trim().toLowerCase();
		if (!q) return displayItems;
		return displayItems.filter((item) => {
			const hay = `${item.title} ${item.titleBn} ${item.desc} ${item.descBn} ${item.tag} ${item.slug}`.toLowerCase();
			return hay.includes(q);
		});
	});

	let servicePrompts = $derived<VerticalPromptPill[]>([
		{
			emoji: '🍔',
			mobileLabel: isBn ? 'ফুড' : 'Food',
			label: isBn ? 'ফুড ডেলিভারি' : 'Order Food Delivery',
			onClick: () => void goto('/food')
		},
		{
			emoji: '🚘',
			mobileLabel: isBn ? 'রাইড' : 'Rides',
			label: isBn ? 'রাইড বুক করুন' : 'Book Rides & Taxis',
			onClick: () => void goto('/rides')
		},
		{
			emoji: '💊',
			mobileLabel: isBn ? 'ফার্মেসি' : 'Pharmacy',
			label: isBn ? '২৪/৭ ফার্মেসি' : '24/7 Pharmacy',
			highlight: true,
			onClick: () => void goto('/pharmacy')
		}
	]);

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

<VerticalAiHero
	badgeTitle="ALL-IN-ONE SUPERAPP"
	badgeDetail={`${displayItems.length} ${isBn ? 'টি সার্ভিস' : 'services live'} · ${userLocation.areaName || country.current?.name || 'Your area'}`}
	title={t('kazi_superapp_service_hub')}
	subtitle={t('food_mart_pharmacy_parcel_rides_home_services_fint')}
	accent="indigo"
	compact
	bind:query={serviceQuery}
	placeholder={isBn ? 'যেকোনো সার্ভিস খুঁজুন (ফুড, রাইড, ফার্মেসি, পার্সেল)...' : 'Filter services (Food, Rides, Pharmacy, Parcel, Salon)...'}
	ctaLabel={isBn ? 'খুঁজুন' : 'Filter'}
	onSearchSubmit={() => {
		const el = document.getElementById('services-hub-grid');
		if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
	}}
	prompts={servicePrompts}
/>

<div id="services-hub-grid" class="max-w-7xl mx-auto px-4 py-8 space-y-6">

	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3 sm:gap-4">
		{#each filteredDisplayItems as item}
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
										{live.active_offers} {t('offers')}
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
											{live.active_offers} {t('offers')}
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
								{t('ui_from', { p0: live.min_price_bdt })}
							</p>
						{/if}
					</CardContent>
				</Card>
			</a>
		{/each}
	</div>
</div>
