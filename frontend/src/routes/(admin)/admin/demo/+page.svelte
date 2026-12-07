<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { formatPrice, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import HolographicBg from '$lib/components/ui/holographic-bg.svelte';
	import {
		Home,
		ArrowLeft,
		Sun,
		CloudSun,
		Sparkles,
		ShoppingBag,
		Store,
		UtensilsCrossed,
		Bike,
		Wallet,
		Users,
		Tag,
		BarChart3,
		Settings,
		Bot,
		Bell,
		Search,
		Maximize2,
		Minimize2,
		Smartphone,
		Monitor,
		Check,
		X,
		ChevronRight,
		ChevronDown,
		TrendingUp,
		Flame,
		ShieldCheck,
		ExternalLink,
		Zap,
		Package,
		MapPin,
		Clock,
		Heart,
		HelpCircle,
		Star
	} from 'lucide-svelte';

	// Real-time ticking clock & date
	let timeStr = $state('04:53 PM');
	let dateStr = $state('Nov 17, 2026');
	let isFullscreen = $state(false);

	// Display Modes: 'phone' (Transparent handheld glass slate) or 'spatial' (Full floating canvas)
	let viewMode = $state<'phone' | 'spatial'>('phone');

	// Search filter
	let searchQuery = $state('');

	// Active App preview modal
	interface AppItem {
		id: string;
		name: string;
		enName: string;
		desc: string;
		icon: any;
		badge?: string;
		badgeColor?: string;
		gradient: string;
		iconColor: string;
		href: string;
		stats: { label: string; value: string; showStar?: boolean }[];
	}

	let selectedApp = $state<AppItem | null>(null);

	// App list representing the full Admin Panel with the exact homepage brand colors:
	// #5B4DFF (KAZI Indigo), #E21A70 (Food Pink), emerald-500 (Turbo Mart), amber-500 (Prime)
	const appItems: AppItem[] = $derived([
		{
			id: 'dashboard',
			name: 'Dashboard',
			enName: 'Dashboard Home',
			desc: 'Core sales overview, real-time growth and overall operational insight',
			icon: Home,
			badge: 'Live',
			badgeColor: 'bg-[#5B4DFF] text-white',
			gradient: 'from-[#5B4DFF] via-indigo-600 to-violet-700',
			iconColor: 'text-white',
			href: '/admin',
			stats: [
				{ label: 'Total Sales (GMV)', get value() { return liveGmvText; } },
				{ label: 'Platform Commission', value: '$638.5' },
				{ label: 'Successful Deliveries', value: '98.2%' }
			]
		},
		{
			id: 'orders',
			name: 'Orders & Parcels',
			enName: 'Orders & Delivery',
			desc: 'Live customer orders, delivery tracking & kitchen preparation',
			icon: ShoppingBag,
			badge: '24 new',
			badgeColor: 'bg-[#E21A70] text-white',
			gradient: 'from-[#E21A70] via-rose-500 to-pink-600',
			iconColor: 'text-white',
			href: '/admin/orders',
			stats: [
				{ label: 'Pending Orders', value: '14 ' },
				{ label: 'Processing', value: '10 ' },
				{ label: 'Average delivery time', value: '28 minutes' }
			]
		},
		{
			id: 'mart',
			name: 'Turbo Mart (10-min)',
			enName: 'Turbo Grocery Mart',
			desc: '10-minute grocery hub, pharmacy stock and fastest delivery',
			icon: Zap,
			badge: '10 minutes',
			badgeColor: 'bg-emerald-600 text-white',
			gradient: 'from-emerald-500 via-teal-500 to-cyan-600',
			iconColor: 'text-white',
			href: '/admin/stores',
			stats: [
				{ label: 'Active dark stores', value: '4 ' },
				{ label: 'Turbo delivery rate', value: '99.1%' },
				{ label: 'In-stock items', value: '2,850 ' }
			]
		},
		{
			id: 'stores',
			name: 'Restaurants & Merchants',
			enName: 'Stores & Merchants',
			desc: 'Restaurant onboarding, commission rates and merchant profile',
			icon: Store,
			badge: '10 active',
			badgeColor: 'bg-indigo-600 text-white',
			gradient: 'from-indigo-600 via-[#5B4DFF] to-blue-600',
			iconColor: 'text-white',
			href: '/admin/stores',
			stats: [
				{ label: 'Online shops', value: '10 ' },
				{ label: 'Onboarding pending', value: '3 ' },
				{ label: 'Top rated vendor', value: 'Kacchi Bhai' }
			]
		},
		{
			id: 'catalog',
			name: 'Food & Menu Catalog',
			enName: 'Food & Menu Catalog',
			desc: 'Food categories, item images, variants and pricing',
			icon: UtensilsCrossed,
			badge: '128 dishes',
			badgeColor: 'bg-amber-600 text-white',
			gradient: 'from-amber-500 via-orange-500 to-rose-500',
			iconColor: 'text-white',
			href: '/admin/catalog',
			stats: [
				{ label: 'Total food items', value: '128 ' },
				{ label: '100% Halal verified', value: 'Yes' },
				{ label: 'Top seller', value: 'Hyderabadi Biryani' }
			]
		},
		{
			id: 'riders',
			name: 'Riders & Fleet',
			enName: 'Riders & Dispatch',
			desc: 'Live GPS location tracking, batching and rider assignment',
			icon: Bike,
			badge: '2 on-duty',
			badgeColor: 'bg-cyan-600 text-white',
			gradient: 'from-cyan-500 via-sky-600 to-blue-600',
			iconColor: 'text-white',
			href: '/admin/fleet/live-map',
			stats: [
				{ label: 'Live on-duty', value: '2 people' },
				{ label: 'Average pickup time', value: '6.5 minutes' },
				{ label: '3PL partner', value: 'Steadfast' }
			]
		},
		{
			id: 'finance',
			name: 'Fintech & Ledger',
			enName: 'Finance & Payouts',
			desc: 'COD tracking, merchant payout and bank transfer',
			icon: Wallet,
			get badge() { return liveGmvText; },
			badgeColor: 'bg-emerald-600 text-white',
			gradient: 'from-teal-600 via-emerald-600 to-emerald-700',
			iconColor: 'text-white',
			href: '/admin/finance',
			stats: [
				{ label: 'Withdrawable balance', value: '$29,450' },
				{ label: 'COD collected', value: '$10,535' },
				{ label: 'Auto settlement', value: 'Active' }
			]
		},
		{
			id: 'customers',
			name: 'Customers & Loyalty',
			enName: 'Customers & CRM',
			desc: 'Registered customer profiles, loyalty coins and user history',
			icon: Users,
			badge: '1,420 people',
			badgeColor: 'bg-sky-600 text-white',
			gradient: 'from-sky-500 via-blue-600 to-indigo-600',
			iconColor: 'text-white',
			href: '/admin/customers',
			stats: [
				{ label: 'Total registered customers', value: '1,420 people' },
				{ label: 'Repeat purchase rate', value: '68.4%' },
				{ label: 'Average customer rating', value: '4.9', showStar: true }
			]
		},
		{
			id: 'coupons',
			name: 'Offers & Coupons',
			enName: 'Campaigns & Deals',
			desc: 'KAZI Prime discounts, flash deals and promo code creation',
			icon: Tag,
			badge: '3 deals',
			badgeColor: 'bg-[#E21A70] text-white',
			gradient: 'from-[#E21A70] via-rose-600 to-red-600',
			iconColor: 'text-white',
			href: '/admin/coupons',
			stats: [
				{ label: 'Active coupons', value: 'FREE50, PRIME20' },
				{ label: 'Total coupon savings', value: '$15,200' },
				{ label: 'Redeem count', value: '312 times' }
			]
		},
		{
			id: 'analytics',
			name: 'Business Intelligence',
			enName: 'BI Analytics & KPIs',
			desc: 'Live sales charts, demand heatmap and performance graphs',
			icon: BarChart3,
			badge: '+14.8%',
			badgeColor: 'bg-violet-600 text-white',
			gradient: 'from-violet-600 via-[#5B4DFF] to-indigo-700',
			iconColor: 'text-white',
			href: '/admin/analytics',
			stats: [
				{ label: 'Weekly growth', value: '+14.8%' },
				{ label: 'Conversion rate', value: '4.2%' },
				{ label: 'Peak demand hour', value: '8:30 PM' }
			]
		},
		{
			id: 'ai_core',
			name: 'KAZI AI Co-pilot',
			enName: 'Autonomous Intelligence',
			desc: 'Smart order prediction, speed optimisation and automated support',
			icon: Bot,
			badge: 'ONLINE',
			badgeColor: 'bg-[#5B4DFF] text-white animate-pulse',
			gradient: 'from-[#5B4DFF] via-cyan-500 to-[#E21A70]',
			iconColor: 'text-white',
			href: '/admin/ai',
			stats: [
				{ label: 'Core engine', value: 'Gemini Flash 2.0' },
				{ label: 'Auto dispatch accuracy', value: '99.4%' },
				{ label: 'Latency', value: '120ms' }
			]
		}
	]);

	// Filtered apps based on search
	let filteredApps = $derived(
		appItems.filter(
			(app) =>
				app.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
				app.enName.toLowerCase().includes(searchQuery.toLowerCase()) ||
				app.desc.toLowerCase().includes(searchQuery.toLowerCase())
		)
	);

	// Virtual Glass Keyboard Keys (Matching Image 2)
	const keyboardRows = [
		['Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P'],
		['A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L'],
		['Z', 'X', 'C', 'V', 'B', 'N', 'M']
	];

	function handleKeyPress(key: string) {
		searchQuery += key;
	}

	function handleKeyDelete() {
		searchQuery = searchQuery.slice(0, -1);
	}

	function handleKeyClear() {
		searchQuery = '';
	}

	function updateClock() {
		const now = new Date();
		timeStr = now.toLocaleTimeString('en-US', {
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
		dateStr = now.toLocaleDateString('en-US', {
			month: 'short',
			day: 'numeric',
			year: 'numeric'
		});
	}

	let timerInterval: ReturnType<typeof setInterval>;
	let liveOverview = $state<any>(null);
	let liveGmvText = $derived(liveOverview ? formatPrice(Math.round((liveOverview.total_gmv || 0) / 100)) : '$0');

	onMount(() => {
		updateClock();
		timerInterval = setInterval(updateClock, 1000);
		void api.get<any>('/admin/demo/live-overview').then((res) => {
			if (res.success && res.data) liveOverview = res.data;
		});
		return () => clearInterval(timerInterval);
	});

	function toggleFullscreen() {
		if (!document.fullscreenElement) {
			document.documentElement.requestFullscreen().then(() => {
				isFullscreen = true;
			}).catch(() => {});
		} else {
			if (document.exitFullscreen) {
				document.exitFullscreen().then(() => {
					isFullscreen = false;
				}).catch(() => {});
			}
		}
	}

	function openApp(app: AppItem) {
		selectedApp = app;
	}

	function launchAppRoute(href: string) {
		toast.success(`Navigating to: ${href}`);
		goto(href);
	}
</script>

<svelte:head>
	<title>KAZI SuperApp | Glass OS Demo</title>
</svelte:head>

<!-- Public Homepage Exact Aesthetic Container: bg-slate-50/50 with Homepage Floating Holographic BG -->
<div class="relative min-h-screen w-full overflow-x-hidden font-sans select-none flex flex-col items-center justify-start p-3 sm:p-5 lg:p-7 bg-slate-50/70 text-slate-900 transition-colors duration-200">
	<!-- 1. Real Homepage Floating Holographic AI Layer -->
	<HolographicBg />

	<!-- 2. Homepage Subtle Ambient Glows (Electric Indigo #5B4DFF, Food Pink #E21A70, Emerald #10B981) -->
	<div class="fixed inset-0 pointer-events-none overflow-hidden z-0">
		<!-- Signature Kazi Indigo Aura at Top-Left -->
		<div class="absolute -top-32 -left-20 w-[480px] h-[480px] rounded-full bg-[#5B4DFF]/10 blur-[100px]"></div>
		<!-- Food Hot Pink Aura at Top-Right -->
		<div class="absolute -top-20 -right-24 w-[450px] h-[450px] rounded-full bg-[#E21A70]/10 blur-[100px]"></div>
		<!-- Turbo Mart Emerald Aura at Bottom-Left -->
		<div class="absolute bottom-10 left-1/4 w-[500px] h-[500px] rounded-full bg-emerald-500/8 blur-[110px]"></div>
		<!-- Subtle dot pattern from homepage -->
		<div class="absolute inset-0 opacity-[0.035] bg-[radial-gradient(#5B4DFF_1.2px,transparent_1.2px)] [background-size:28px_28px]"></div>
	</div>

	<!-- 3. Top Navbar Header (Styled exactly like the Public Homepage Header) -->
	<header
		class="relative z-30 w-full max-w-6xl mb-6 flex flex-wrap items-center justify-between gap-3 px-4 sm:px-6 py-3 rounded-2xl bg-white/90 backdrop-blur-2xl border border-slate-200/90 shadow-2xs"
	>
		<!-- Left: Brand Logo & Back to Standard Admin Button -->
		<div class="flex items-center gap-3">
			<a
				href="/"
				class="flex items-center gap-2 group shrink-0"
			>
				<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black shadow-sm shadow-[#5B4DFF]/30 group-hover:scale-105 transition-transform">
					<Flame class="w-4.5 h-4.5" />
				</div>
				<div class="flex flex-col">
					<span class="font-black text-slate-900 tracking-tight text-sm sm:text-base leading-tight">
						KAZI <span class="text-[#5B4DFF]">SUPERAPP</span>
					</span>
					<span class="text-[9px] text-slate-400 font-bold uppercase tracking-wider hidden sm:block">
						Glass OS Demo Space
					</span>
				</div>
			</a>

			<div class="h-4 w-px bg-slate-200 hidden sm:block"></div>

			<!-- Back to Regular Admin Panel -->
			<button
				onclick={() => goto('/admin')}
				class="group flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 hover:bg-slate-200/90 text-slate-800 text-xs font-bold transition-all border border-slate-200 shadow-2xs hover:border-[#5B4DFF]/40 active:scale-95"
			>
				<ArrowLeft class="w-3.5 h-3.5 text-slate-500 group-hover:-translate-x-0.5 group-hover:text-[#5B4DFF] transition-all" />
				<span>Return to standard panel</span>
			</button>
		</div>

		<!-- Center: Location Selector Pill (Identical to Public Homepage) -->
		<div class="hidden md:flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 text-slate-800 text-xs font-bold border border-slate-200 shadow-2xs">
			<MapPin class="w-3.5 h-3.5 text-[#E21A70] shrink-0" />
			<span class="text-slate-700">Dhanmondi, Dhaka</span>
			<span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
			<span class="text-[11px] text-emerald-700 font-semibold">10 min Mart active</span>
		</div>

		<!-- Right: View Switcher (Phone vs Spatial) & Fullscreen -->
		<div class="flex items-center gap-2">
			<!-- Mode Toggle -->
			<div class="flex items-center p-1 rounded-xl bg-slate-100 border border-slate-200 text-xs">
				<button
					onclick={() => (viewMode = 'phone')}
					class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-bold transition-all {viewMode ===
					'phone'
						? 'bg-white text-[#5B4DFF] shadow-xs'
						: 'text-slate-500 hover:text-slate-900'}"
				>
					<Smartphone class="w-3.5 h-3.5" />
					<span>Mobile view</span>
				</button>
				<button
					onclick={() => (viewMode = 'spatial')}
					class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-bold transition-all {viewMode ===
					'spatial'
						? 'bg-white text-[#5B4DFF] shadow-xs'
						: 'text-slate-500 hover:text-slate-900'}"
				>
					<Monitor class="w-3.5 h-3.5" />
					<span>Special OS</span>
				</button>
			</div>

			<!-- Fullscreen Button -->
			<button
				onclick={toggleFullscreen}
				title="Toggle Fullscreen"
				class="p-2 rounded-xl bg-slate-100 hover:bg-slate-200 text-slate-700 transition-all border border-slate-200"
			>
				{#if isFullscreen}
					<Minimize2 class="w-4 h-4" />
				{:else}
					<Maximize2 class="w-4 h-4" />
				{/if}
			</button>
		</div>
	</header>

	<!-- ========================================================================= -->
	<!-- MODE 1: TRANSPARENT GLASS SMARTPHONE / SLATE (Matching User Photos 2 & 3) -->
	<!-- ========================================================================= -->
	{#if viewMode === 'phone'}
		<div class="relative z-20 w-full flex flex-col items-center justify-center my-auto pb-10">
			<!-- Glass Device Container (Crystal Clear Glass with Homepage Accents) -->
			<div
				class="relative w-[360px] sm:w-[410px] md:w-[440px] rounded-[44px] p-5 sm:p-6 transition-all duration-500
				bg-white/60 backdrop-blur-2xl
				border-2 border-white/90
				shadow-[0_25px_60px_-15px_rgba(91,77,255,0.12),0_1px_3px_rgba(0,0,0,0.06),0_0_35px_rgba(255,255,255,0.8)_inset]
				ring-1 ring-slate-200/80"
			>
				<!-- Prismatic Edge Reflection & Light Refraction Effect -->
				<div
					class="absolute inset-0 rounded-[44px] pointer-events-none border border-white/90 shadow-[inset_0_1px_2px_rgba(255,255,255,1)]"
				></div>

				<!-- Device Top Notch Speaker Slit -->
				<div class="w-20 h-1.5 mx-auto mb-4 rounded-full bg-slate-300/80 backdrop-blur-md"></div>

				<!-- 1. Top Telemetry & Weather Section (Homepage Style) -->
				<div
					class="mb-4 p-3.5 rounded-2xl bg-white/70 backdrop-blur-md border border-slate-200/90 shadow-2xs"
				>
					<div class="flex items-center justify-between text-slate-800">
						<!-- Weather & Location Details -->
						<div class="flex items-center gap-2">
							<div class="p-1.5 rounded-xl bg-amber-100 text-amber-600 shadow-2xs">
								<Sun class="w-4 h-4 animate-spin [animation-duration:14s]" />
							</div>
							<div class="p-1.5 rounded-xl bg-sky-100 text-sky-600 shadow-2xs">
								<CloudSun class="w-4 h-4" />
							</div>
							<div>
								<p class="text-[10px] uppercase font-bold tracking-wider text-slate-500 flex items-center gap-1">
									<MapPin class="w-3 h-3 text-[#E21A70]" /> Dhanmondi, Dhaka
								</p>
								<p class="text-xs font-black text-slate-800">26°C mild sunshine</p>
							</div>
						</div>

						<!-- Realtime Clock & Date -->
						<div class="text-right">
							<p class="text-sm font-black tracking-tight text-slate-900 font-mono">{timeStr}</p>
							<p class="text-[10px] font-semibold text-slate-500">{dateStr}</p>
						</div>
					</div>

					<!-- Mini Telemetry: Circular KPI & GMV (Homepage colors: #5B4DFF, #E21A70, emerald) -->
					<div class="mt-3 pt-2.5 border-t border-slate-200/70 flex items-center justify-between gap-3">
						<!-- Donut Progress Ring -->
						<div class="flex items-center gap-2">
							<div class="relative w-8 h-8 flex items-center justify-center">
								<svg class="w-8 h-8 -rotate-90" viewBox="0 0 36 36">
									<circle
										cx="18"
										cy="18"
										r="14"
										fill="none"
										class="stroke-slate-200"
										stroke-width="3"
									/>
									<circle
										cx="18"
										cy="18"
										r="14"
										fill="none"
										class="stroke-[#5B4DFF]"
										stroke-width="3.2"
										stroke-dasharray="88, 100"
										stroke-linecap="round"
									/>
									<circle
										cx="18"
										cy="18"
										r="14"
										fill="none"
										class="stroke-[#E21A70]"
										stroke-width="3.2"
										stroke-dasharray="28, 100"
										stroke-linecap="round"
									/>
								</svg>
								<span class="absolute text-[8px] font-black text-slate-700">88%</span>
							</div>
							<div class="text-left">
								<p class="text-[9px] uppercase tracking-wider text-slate-500 font-bold">Delivery SLA</p>
								<p class="text-[11px] font-bold text-slate-800">98.2% success</p>
							</div>
						</div>

						<!-- Mini Sparkline GMV -->
						<div class="text-right">
							<p class="text-[9px] uppercase tracking-wider text-slate-500 font-bold">Today's GMV</p>
							<p class="text-[11px] font-black text-emerald-600 font-mono">{liveGmvText}</p>
						</div>
					</div>
				</div>

				<!-- 2. Search Capsule (Exact copy of Public Homepage Search Bar) -->
				<div
					class="mb-4 relative flex items-center justify-between gap-2 px-3.5 py-2 rounded-2xl bg-white/80 backdrop-blur-md border border-slate-200/90 shadow-2xs hover:border-[#5B4DFF]/40 transition-colors"
				>
					<div class="flex items-center gap-2 w-full">
						<Search class="w-4 h-4 text-slate-400 shrink-0" />
						<input
							type="text"
							bind:value={searchQuery}
							placeholder="Search admin menu or app…"
							class="w-full bg-transparent text-xs font-semibold text-slate-800 placeholder-slate-400 focus:outline-none"
						/>
					</div>

					{#if searchQuery}
						<button
							onclick={handleKeyClear}
							class="p-1 rounded-full hover:bg-slate-200 text-slate-400 hover:text-slate-700 shrink-0"
						>
							<X class="w-3.5 h-3.5" />
						</button>
					{:else}
						<span class="px-1.5 py-0.5 rounded-md bg-slate-100 text-[10px] font-bold text-slate-400 border border-slate-200 shrink-0">
							Ctrl K
						</span>
					{/if}
				</div>

				<!-- 3. Colorful Glass Mobile Apps Grid (Styled with Homepage Brand Colors) -->
				<div class="mb-5">
					<div class="flex items-center justify-between mb-2.5 px-1">
						<span class="text-[11px] font-bold tracking-wider text-slate-700 uppercase flex items-center gap-1.5">
							<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
							Core system menus ({filteredApps.length})
						</span>
						<span class="text-[10px] text-slate-400 font-medium">Click to open</span>
					</div>

					<div class="grid grid-cols-4 gap-2.5 sm:gap-3">
						{#each filteredApps as app}
							<button
								onclick={() => openApp(app)}
								class="group flex flex-col items-center text-center p-1.5 sm:p-2 rounded-2xl transition-all duration-300
								hover:scale-105 active:scale-95 focus:outline-none"
							>
								<!-- Glossy App Icon Tile -->
								<div
									class="relative w-14 h-14 sm:w-16 sm:h-16 rounded-2xl bg-gradient-to-br {app.gradient}
									flex items-center justify-center shadow-[0_8px_18px_rgba(91,77,255,0.18)]
									group-hover:shadow-[0_12px_22px_rgba(91,77,255,0.28)]
									border border-white/60 transition-all duration-300 overflow-hidden"
								>
									<!-- Glass Prismatic Highlight on Top Half -->
									<div
										class="absolute top-0 inset-x-0 h-1/2 bg-gradient-to-b from-white/45 to-transparent pointer-events-none"
									></div>

									<!-- Icon Component -->
									<app.icon class="w-6 h-6 sm:w-7 sm:h-7 {app.iconColor} drop-shadow-md" />

									<!-- Badge if any -->
									{#if app.badge}
										<span
											class="absolute bottom-1 right-1 text-[8px] font-black px-1 py-0.2 rounded-md {app.badgeColor} shadow-2xs uppercase tracking-tighter"
										>
											{app.badge}
										</span>
									{/if}
								</div>

								<!-- App Name Label -->
								<span
									class="mt-1.5 text-[10.5px] sm:text-[11px] font-bold text-slate-800 line-clamp-1 group-hover:text-[#5B4DFF] transition-colors"
								>
									{app.name}
								</span>
								<span class="text-[9px] font-medium text-slate-500 line-clamp-1 -mt-0.5">
									{app.enName}
								</span>
							</button>
						{/each}
					</div>
				</div>

				<!-- 4. Transparent Haptic Glass Keyboard (Matching User Photo 2) -->
				<div
					class="p-3 rounded-3xl bg-white/60 backdrop-blur-xl border border-slate-200/90 shadow-2xs"
				>
					<div class="flex items-center justify-between mb-2 px-1">
						<span class="text-[9px] uppercase font-bold tracking-widest text-slate-500 font-mono"
							>VIRTUAL GLASS KEYBOARD</span
						>
						<span class="text-[9px] font-mono text-emerald-600 font-bold">TOUCH ACTIVE</span>
					</div>

					<!-- Key Rows -->
					<div class="space-y-1.5">
						{#each keyboardRows as row}
							<div class="flex justify-center gap-1">
								{#each row as key}
									<button
										onclick={() => handleKeyPress(key)}
										class="h-7 w-7 sm:h-8 sm:w-8 rounded-lg bg-white/80 hover:bg-white text-slate-800 text-xs font-bold font-mono
										border border-slate-200/90 shadow-2xs hover:border-[#5B4DFF]/40 hover:text-[#5B4DFF] active:scale-90 transition-all flex items-center justify-center cursor-pointer"
									>
										{key}
									</button>
								{/each}
							</div>
						{/each}
					</div>

					<!-- Action Buttons Row (CLEAR / DELETE / OPEN) -->
					<div class="mt-2.5 pt-2 border-t border-slate-200/60 flex items-center justify-between gap-2">
						<button
							onclick={handleKeyClear}
							class="flex-1 py-1 px-2 rounded-xl bg-slate-100 hover:bg-slate-200 text-[10px] font-bold text-slate-700 transition-all active:scale-95 text-center cursor-pointer border border-slate-200"
						>
							CLEAR
						</button>
						<button
							onclick={handleKeyDelete}
							class="flex-1 py-1 px-2 rounded-xl bg-rose-50 hover:bg-rose-100 text-[10px] font-bold text-[#E21A70] transition-all active:scale-95 text-center cursor-pointer border border-rose-200"
						>
							DELETE
						</button>
						<button
							onclick={() => {
								if (filteredApps.length > 0) {
									openApp(filteredApps[0]);
								} else {
									toast.error(t('p4_toast_75f3dada'));
								}
							}}
							class="flex-1 py-1 px-2 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 text-[10px] font-bold text-white transition-all active:scale-95 text-center flex items-center justify-center gap-1 shadow-xs cursor-pointer"
						>
							<span>OPEN</span>
							<ChevronRight class="w-3 h-3" />
						</button>
					</div>
				</div>

				<!-- Subtle Phone Glass Base Accent -->
				<div class="w-28 h-1 mx-auto mt-4 rounded-full bg-slate-300/80 backdrop-blur-md"></div>
			</div>
		</div>

	<!-- ========================================================================= -->
	<!-- MODE 2: SPATIAL FULLSCREEN FLOATING OS (Matching User Photos 1 & 4)        -->
	<!-- ========================================================================= -->
	{:else}
		<div class="relative z-20 w-full max-w-7xl pb-16">
			<!-- Top KPI Cards with Homepage Styling & Colors -->
			<div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
				<!-- KPI 1: Live Revenue (Homepage Indigo #5B4DFF) -->
				<div
					class="p-4 rounded-3xl bg-white/80 backdrop-blur-xl border border-slate-200/90 shadow-2xs flex items-center gap-4 hover:border-[#5B4DFF]/40 transition-all"
				>
					<div
						class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30"
					>
						<Wallet class="w-6 h-6" />
					</div>
					<div>
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">Total sales (GMV)</p>
						<p class="text-xl font-black text-slate-900">{liveGmvText}</p>
						<p class="text-[10px] font-bold text-emerald-600 flex items-center gap-1">
							<TrendingUp class="w-3 h-3" /> +14.8% last week
						</p>
					</div>
				</div>

				<!-- KPI 2: Active Orders (Homepage Food Pink #E21A70) -->
				<div
					class="p-4 rounded-3xl bg-white/80 backdrop-blur-xl border border-slate-200/90 shadow-2xs flex items-center gap-4 hover:border-[#E21A70]/40 transition-all"
				>
					<div
						class="w-12 h-12 rounded-2xl bg-gradient-to-br from-[#E21A70] to-rose-600 flex items-center justify-center text-white shadow-sm shadow-[#E21A70]/30"
					>
						<ShoppingBag class="w-6 h-6" />
					</div>
					<div>
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">Active orders</p>
						<p class="text-xl font-black text-slate-900">24 </p>
						<p class="text-[10px] font-bold text-[#E21A70]">10 kitchens preparing</p>
					</div>
				</div>

				<!-- KPI 3: Turbo Mart Active (Homepage Emerald #10B981) -->
				<div
					class="p-4 rounded-3xl bg-white/80 backdrop-blur-xl border border-slate-200/90 shadow-2xs flex items-center gap-4 hover:border-emerald-400/40 transition-all"
				>
					<div
						class="w-12 h-12 rounded-2xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center text-white shadow-sm shadow-emerald-500/30"
					>
						<Zap class="w-6 h-6" />
					</div>
					<div>
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">Turbo Express Hub</p>
						<p class="text-xl font-black text-slate-900">10 minutes</p>
						<p class="text-[10px] font-bold text-emerald-600">4 hubs fully active</p>
					</div>
				</div>

				<!-- KPI 4: AI Co-pilot (Homepage Cyan & Indigo) -->
				<div
					class="p-4 rounded-3xl bg-white/80 backdrop-blur-xl border border-slate-200/90 shadow-2xs flex items-center gap-4 hover:border-cyan-400/40 transition-all"
				>
					<div
						class="w-12 h-12 rounded-2xl bg-gradient-to-br from-cyan-500 via-[#5B4DFF] to-[#E21A70] flex items-center justify-center text-white shadow-sm"
					>
						<Bot class="w-6 h-6" />
					</div>
					<div>
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">AI dispatch core</p>
						<p class="text-xl font-black text-slate-900">Active</p>
						<p class="text-[10px] font-bold text-cyan-600">120ms ultra-fast response</p>
					</div>
				</div>
			</div>

			<!-- Main Floating Spatial Grid (All Admin Menus as Large Floating Glass Cards) -->
			<div class="mb-6 flex flex-wrap items-center justify-between gap-3">
				<div>
					<h2 class="text-xl font-black text-slate-900 tracking-tight flex items-center gap-2">
						<Store class="w-5 h-5 text-[#5B4DFF]" />
						Admin system modules
					</h2>
					<p class="text-xs text-slate-500 font-medium">Click any module to go straight to its main dashboard</p>
				</div>

				<!-- Search bar in Spatial view -->
				<div class="relative w-full sm:w-72">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
					<input
						type="text"
						bind:value={searchQuery}
						placeholder="Search modules…"
						class="w-full pl-9 pr-4 py-2 rounded-xl bg-white border border-slate-200 text-xs font-semibold text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 shadow-2xs"
					/>
				</div>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
				{#each filteredApps as app}
					<div
						class="group relative rounded-3xl p-5 transition-all duration-300
						bg-white/80 hover:bg-white backdrop-blur-xl
						border border-slate-200/90 hover:border-[#5B4DFF]/50
						shadow-2xs hover:shadow-md hover:-translate-y-1 flex flex-col justify-between"
					>
						<!-- Card Top -->
						<div>
							<div class="flex items-center justify-between mb-4">
								<!-- Glossy App Icon -->
								<div
									class="w-13 h-13 rounded-2xl bg-gradient-to-br {app.gradient} flex items-center justify-center text-white shadow-sm border border-white/60"
								>
									<app.icon class="w-6.5 h-6.5 drop-shadow-md" />
								</div>

								{#if app.badge}
									<span
										class="text-[10px] font-black px-2.5 py-0.5 rounded-full {app.badgeColor} shadow-2xs uppercase tracking-tight"
									>
										{app.badge}
									</span>
								{/if}
							</div>

							<h3 class="text-base font-bold text-slate-900 group-hover:text-[#5B4DFF] transition-colors">
								{app.name}
							</h3>
							<p class="text-xs font-medium text-slate-400 mb-2">{app.enName}</p>
							<p class="text-xs text-slate-600 leading-relaxed mb-4">{app.desc}</p>
						</div>

						<!-- Card Bottom: Quick Stats & Navigation Button -->
						<div class="pt-3 border-t border-slate-100">
							<div class="grid grid-cols-2 gap-2 mb-3">
								{#each app.stats.slice(0, 2) as stat}
									<div class="bg-slate-50 p-2 rounded-xl border border-slate-200/60">
										<p class="text-[9px] text-slate-500 font-semibold truncate">{stat.label}</p>
										<p class="text-xs font-bold text-slate-800 truncate inline-flex items-center gap-1">
											<span>{stat.value}</span>
											{#if stat.showStar}<Star class="w-3 h-3 text-amber-500 fill-amber-500 shrink-0" />{/if}
										</p>
									</div>
								{/each}
							</div>

							<button
								onclick={() => launchAppRoute(app.href)}
								class="w-full flex items-center justify-center gap-2 py-2 px-3 rounded-xl bg-slate-900 hover:bg-[#5B4DFF] text-white text-xs font-bold transition-colors shadow-2xs cursor-pointer"
							>
								<span>Open module</span>
								<ExternalLink class="w-3.5 h-3.5" />
							</button>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}

	<!-- ========================================================================= -->
	<!-- INTERACTIVE APP INSPECTOR MODAL (Opens when clicking any app in Phone mode)-->
	<!-- ========================================================================= -->
	{#if selectedApp}
		<div
			class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/30 backdrop-blur-md transition-all"
		>
			<div
				class="relative w-full max-w-md rounded-3xl p-6 bg-white/95 backdrop-blur-2xl border border-white shadow-[0_25px_60px_-15px_rgba(91,77,255,0.2)] animate-in fade-in zoom-in-95 duration-200"
			>
				<!-- Close Button -->
				<button
					onclick={() => (selectedApp = null)}
					class="absolute top-4 right-4 p-2 rounded-full hover:bg-slate-100 text-slate-400 hover:text-slate-700 transition-colors cursor-pointer"
				>
					<X class="w-5 h-5" />
				</button>

				<!-- App Header -->
				<div class="flex items-center gap-4 mb-5">
					<div
						class="w-16 h-16 rounded-2xl bg-gradient-to-br {selectedApp.gradient} flex items-center justify-center text-white shadow-md border border-white/60"
					>
						<selectedApp.icon class="w-8 h-8 drop-shadow-md" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<h3 class="text-lg font-black text-slate-900">{selectedApp.name}</h3>
							{#if selectedApp.badge}
								<span
									class="text-[9px] font-black px-2 py-0.5 rounded-full {selectedApp.badgeColor} uppercase shadow-2xs"
								>
									{selectedApp.badge}
								</span>
							{/if}
						</div>
						<p class="text-xs font-semibold text-slate-500">{selectedApp.enName}</p>
					</div>
				</div>

				<!-- App Description -->
				<p class="text-xs text-slate-600 leading-relaxed mb-5 bg-slate-50 p-3 rounded-2xl border border-slate-200/80">
					{selectedApp.desc}
				</p>

				<!-- Live Telemetry Stats -->
				<div class="space-y-2 mb-6">
					<h4 class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">Real-time metrics</h4>
					<div class="grid grid-cols-1 gap-2">
						{#each selectedApp.stats as stat}
							<div
								class="flex items-center justify-between p-2.5 rounded-xl bg-white border border-slate-200 shadow-2xs"
							>
								<span class="text-xs font-medium text-slate-600">{stat.label}</span>
								<span class="text-xs font-black text-slate-900 font-mono inline-flex items-center gap-1">
									<span>{stat.value}</span>
									{#if stat.showStar}<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500 shrink-0" />{/if}
								</span>
							</div>
						{/each}
					</div>
				</div>

				<!-- Action Buttons -->
				<div class="flex items-center gap-3">
					<button
						onclick={() => (selectedApp = null)}
						class="flex-1 py-2.5 rounded-xl border border-slate-200 text-xs font-bold text-slate-700 hover:bg-slate-100 transition-all text-center cursor-pointer"
					>
						Close
					</button>
					<button
						onclick={() => launchAppRoute(selectedApp!.href)}
						class="flex-1 py-2.5 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 text-xs font-bold text-white transition-all text-center shadow-sm flex items-center justify-center gap-1.5 cursor-pointer"
					>
						<span>Enter directly</span>
						<ExternalLink class="w-3.5 h-3.5" />
					</button>
				</div>
			</div>
		</div>
	{/if}
</div>
