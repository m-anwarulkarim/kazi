<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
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
		Palette,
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
		HelpCircle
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
		stats: { label: string; value: string }[];
	}

	let selectedApp = $state<AppItem | null>(null);

	// App list representing the full Admin Panel with the exact homepage brand colors:
	// #5B4DFF (KAZI Indigo), #E21A70 (Food Pink), emerald-500 (Turbo Mart), amber-500 (Prime)
	const appItems: AppItem[] = [
		{
			id: 'dashboard',
			name: 'ড্যাশবোর্ড',
			enName: 'Dashboard Home',
			desc: 'কোর সেলস ওভারভিউ, রিয়েল-টাইম গ্রোথ এবং সার্বিক অপারেশনাল ইনসাইট',
			icon: Home,
			badge: 'লাইভ',
			badgeColor: 'bg-[#5B4DFF] text-white',
			gradient: 'from-[#5B4DFF] via-indigo-600 to-violet-700',
			iconColor: 'text-white',
			href: '/admin',
			stats: [
				{ label: 'মোট বিক্রয় (GMV)', value: '৳৩৯,৯৮৫' },
				{ label: 'প্ল্যাটফর্ম কমিশন', value: '৳৬৩৮.৫' },
				{ label: 'সফল ডেলিভারি', value: '৯৮.২%' }
			]
		},
		{
			id: 'orders',
			name: 'অর্ডার ও পার্সেল',
			enName: 'Orders & Delivery',
			desc: 'লাইভ কাস্টমার অর্ডার, ডেলিভারি ট্র্যাকিং ও কিচেন প্রিপারেশন',
			icon: ShoppingBag,
			badge: '২৪ নতুন',
			badgeColor: 'bg-[#E21A70] text-white',
			gradient: 'from-[#E21A70] via-rose-500 to-pink-600',
			iconColor: 'text-white',
			href: '/admin/orders',
			stats: [
				{ label: 'পেন্ডিং অর্ডার', value: '১৪ টি' },
				{ label: 'প্রসেসিং হচ্ছে', value: '১০ টি' },
				{ label: 'গড় ডেলিভারি টাইম', value: '২৮ মিনিট' }
			]
		},
		{
			id: 'mart',
			name: 'টার্বো মার্ট (১০ মি.)',
			enName: 'Turbo Grocery Mart',
			desc: '১০-মিনিটের গ্রোসারি হাব, ফার্মেসি স্টক ও দ্রুততম ডেলিভারি',
			icon: Zap,
			badge: '১০ মিনিট',
			badgeColor: 'bg-emerald-600 text-white',
			gradient: 'from-emerald-500 via-teal-500 to-cyan-600',
			iconColor: 'text-white',
			href: '/admin/stores',
			stats: [
				{ label: 'অ্যাক্টিভ ডার্ক স্টোর', value: '৪ টি' },
				{ label: 'টার্বো ডেলিভারি রেট', value: '৯৯.১%' },
				{ label: 'ইন-স্টক পণ্য', value: '২,৮৫০ টি' }
			]
		},
		{
			id: 'stores',
			name: 'রেস্তোরাঁ ও মার্চেন্ট',
			enName: 'Stores & Merchants',
			desc: 'রেস্টোরেন্ট অনবোর্ডিং, কমিশন রেট ও মার্চেন্ট প্রোফাইল',
			icon: Store,
			badge: '১০ সক্রিয়',
			badgeColor: 'bg-indigo-600 text-white',
			gradient: 'from-indigo-600 via-[#5B4DFF] to-blue-600',
			iconColor: 'text-white',
			href: '/admin/stores',
			stats: [
				{ label: 'অনলাইন শপ', value: '১০ টি' },
				{ label: 'অনবোর্ডিং পেন্ডিং', value: '৩ টি' },
				{ label: 'টপ রেটেড ভেন্ডর', value: 'কাচ্চি ভাই' }
			]
		},
		{
			id: 'catalog',
			name: 'ফুড ও মেনু ক্যাটালগ',
			enName: 'Food & Menu Catalog',
			desc: 'খাবারের ক্যাটাগরি, আইটেম ছবি, ভ্যারিয়েন্ট ও মূল্য নির্ধারণ',
			icon: UtensilsCrossed,
			badge: '১২৮ পদ',
			badgeColor: 'bg-amber-600 text-white',
			gradient: 'from-amber-500 via-orange-500 to-rose-500',
			iconColor: 'text-white',
			href: '/admin/catalog',
			stats: [
				{ label: 'মোট ফুড আইটেম', value: '১২৮ টি' },
				{ label: '১০০% হালাল ভেরিফাইড', value: 'হ্যাঁ' },
				{ label: 'টপ সেলার', value: 'হায়দ্রাবাদি বিরিয়ানি' }
			]
		},
		{
			id: 'riders',
			name: 'রাইডার ও ফ্লিট',
			enName: 'Riders & Dispatch',
			desc: 'লাইভ জিপিএস লোকেশন ট্র্যাকিং, ব্যাচিং ও রাইডার অ্যাসাইনমেন্ট',
			icon: Bike,
			badge: '২ অন-ডিউটি',
			badgeColor: 'bg-cyan-600 text-white',
			gradient: 'from-cyan-500 via-sky-600 to-blue-600',
			iconColor: 'text-white',
			href: '/admin/riders',
			stats: [
				{ label: 'লাইভ অন-ডিউটি', value: '২ জন' },
				{ label: 'গড় পিকআপ টাইম', value: '৬.৫ মিনিট' },
				{ label: '৩PL পার্টনার', value: 'Steadfast' }
			]
		},
		{
			id: 'finance',
			name: 'ফিনটেক ও লেজার',
			enName: 'Finance & Payouts',
			desc: 'সিওডি ট্র্যাকিং, মার্চেন্ট পে-আউট এবং ব্যাংক ট্রান্সফার',
			icon: Wallet,
			badge: '৳৩৯,৯৮৫',
			badgeColor: 'bg-emerald-600 text-white',
			gradient: 'from-teal-600 via-emerald-600 to-emerald-700',
			iconColor: 'text-white',
			href: '/admin/finance',
			stats: [
				{ label: 'উত্তোলনযোগ্য তহবিল', value: '৳২৯,৪৫০' },
				{ label: 'সংগৃহীত সিওডি', value: '৳১০,৫৩৫' },
				{ label: 'অটো সেটেলমেন্ট', value: 'সক্রিয়' }
			]
		},
		{
			id: 'customization',
			name: 'থিম কাস্টমাইজেশন',
			enName: 'Homepage Customization',
			desc: 'হোমপেজ ব্যানার, ব্র্যান্ড কালার ও ভিজ্যুয়াল স্টাইলিং',
			icon: Palette,
			badge: 'STUDIO',
			badgeColor: 'bg-fuchsia-600 text-white',
			gradient: 'from-fuchsia-600 via-pink-600 to-[#E21A70]',
			iconColor: 'text-white',
			href: '/admin/customization',
			stats: [
				{ label: 'কোর ব্র্যান্ড কালার', value: '#5B4DFF' },
				{ label: 'একসেন্ট কালার', value: '#E21A70' },
				{ label: 'হোম ব্যানার স্লট', value: '৩টি সক্রিয়' }
			]
		},
		{
			id: 'customers',
			name: 'কাস্টমার ও লয়্যালটি',
			enName: 'Customers & CRM',
			desc: 'নিবন্ধিত গ্রাহক প্রোফাইল, লয়্যালটি কয়েন ও ইউজার হিস্টোরি',
			icon: Users,
			badge: '১,৪২০ জন',
			badgeColor: 'bg-sky-600 text-white',
			gradient: 'from-sky-500 via-blue-600 to-indigo-600',
			iconColor: 'text-white',
			href: '/admin/customers',
			stats: [
				{ label: 'মোট নিবন্ধিত গ্রাহক', value: '১,৪২০ জন' },
				{ label: 'রিপিট পারচেজ রেট', value: '৬৮.৪%' },
				{ label: 'গড় কাস্টমার রেটিং', value: '৪.৯ ★' }
			]
		},
		{
			id: 'coupons',
			name: 'অফার ও কুপন',
			enName: 'Campaigns & Deals',
			desc: 'কাজী প্রাইম ডিসকাউন্ট, ফ্ল্যাশ ডিল এবং প্রোমোকোড তৈরি',
			icon: Tag,
			badge: '৩টি ডিল',
			badgeColor: 'bg-[#E21A70] text-white',
			gradient: 'from-[#E21A70] via-rose-600 to-red-600',
			iconColor: 'text-white',
			href: '/admin/coupons',
			stats: [
				{ label: 'অ্যাক্টিভ কুপন', value: 'FREE50, PRIME20' },
				{ label: 'মোট কুপন সেভ', value: '৳১৫,২০০' },
				{ label: 'রিডিম কাউন্ট', value: '৩১২ বার' }
			]
		},
		{
			id: 'analytics',
			name: 'বিজনেস ইন্টেলিজেন্স',
			enName: 'BI Analytics & KPIs',
			desc: 'লাইভ সেলস চার্ট, ডিমান্ড হিটম্যাপ এবং পারফরম্যান্স গ্রাফ',
			icon: BarChart3,
			badge: '+১৪.৮%',
			badgeColor: 'bg-violet-600 text-white',
			gradient: 'from-violet-600 via-[#5B4DFF] to-indigo-700',
			iconColor: 'text-white',
			href: '/admin/analytics',
			stats: [
				{ label: 'সাপ্তাহিক গ্রোথ', value: '+১৪.৮%' },
				{ label: 'কনভার্শন রেট', value: '৪.২%' },
				{ label: 'পিক ডিমান্ড আওয়ার', value: 'রাত ৮:৩০' }
			]
		},
		{
			id: 'ai_core',
			name: 'KAZI AI Co-pilot',
			enName: 'Autonomous Intelligence',
			desc: 'স্মার্ট অর্ডার প্রেডিকশন, স্পিড অপটিমাইজেশন ও অটোমেটেড সাপোর্ট',
			icon: Bot,
			badge: 'ONLINE',
			badgeColor: 'bg-[#5B4DFF] text-white animate-pulse',
			gradient: 'from-[#5B4DFF] via-cyan-500 to-[#E21A70]',
			iconColor: 'text-white',
			href: '/admin/ai',
			stats: [
				{ label: 'কোর ইঞ্জিন', value: 'Gemini Flash 2.0' },
				{ label: 'অটো ডিসপ্যাচ একুরেসি', value: '৯৯.৪%' },
				{ label: 'লেটেন্সি', value: '১২০ms' }
			]
		}
	];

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

	onMount(() => {
		updateClock();
		timerInterval = setInterval(updateClock, 1000);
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
		toast.success(`ন্যাভিগেট করা হচ্ছে: ${href}`);
		goto(href);
	}
</script>

<svelte:head>
	<title>KAZI SuperApp | গ্লাস ওএস ডেমো</title>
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
						গ্লাস ওএস ডেমো স্পেস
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
				<span>সাধারণ প্যানেলে ফিরুন</span>
			</button>
		</div>

		<!-- Center: Location Selector Pill (Identical to Public Homepage) -->
		<div class="hidden md:flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-slate-100 text-slate-800 text-xs font-bold border border-slate-200 shadow-2xs">
			<MapPin class="w-3.5 h-3.5 text-[#E21A70] shrink-0" />
			<span class="text-slate-700">ধানমন্ডি, ঢাকা</span>
			<span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
			<span class="text-[11px] text-emerald-700 font-semibold">১০ মি. মার্ট সক্রিয়</span>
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
					<span>মোবাইল ভিউ</span>
				</button>
				<button
					onclick={() => (viewMode = 'spatial')}
					class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-bold transition-all {viewMode ===
					'spatial'
						? 'bg-white text-[#5B4DFF] shadow-xs'
						: 'text-slate-500 hover:text-slate-900'}"
				>
					<Monitor class="w-3.5 h-3.5" />
					<span>স্পেশিয়াল ওএস</span>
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
									<MapPin class="w-3 h-3 text-[#E21A70]" /> ধানমন্ডি, ঢাকা
								</p>
								<p class="text-xs font-black text-slate-800">২৬°C স্নিগ্ধ রোদ</p>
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
								<p class="text-[9px] uppercase tracking-wider text-slate-500 font-bold">ডেলিভারি SLA</p>
								<p class="text-[11px] font-bold text-slate-800">৯৮.২% সাকসেস</p>
							</div>
						</div>

						<!-- Mini Sparkline GMV -->
						<div class="text-right">
							<p class="text-[9px] uppercase tracking-wider text-slate-500 font-bold">আজকের GMV</p>
							<p class="text-[11px] font-black text-emerald-600 font-mono">৳৩৯,৯৮৫</p>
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
							placeholder="অ্যাডমিন মেনু বা অ্যাপ খুঁজুন..."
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
							কোর সিস্টেম মেনুসমূহ ({filteredApps.length})
						</span>
						<span class="text-[10px] text-slate-400 font-medium">ক্লিক করে খুলুন</span>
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
									toast.error('কোনো অ্যাপ খুঁজে পাওয়া যায়নি');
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
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">মোট বিক্রয় (GMV)</p>
						<p class="text-xl font-black text-slate-900">৳৩৯,৯৮৫</p>
						<p class="text-[10px] font-bold text-emerald-600 flex items-center gap-1">
							<TrendingUp class="w-3 h-3" /> +১৪.৮% গত সপ্তাহ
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
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">চলমান অর্ডার</p>
						<p class="text-xl font-black text-slate-900">২৪ টি</p>
						<p class="text-[10px] font-bold text-[#E21A70]">১০টি কিচেনে প্রস্তুত হচ্ছে</p>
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
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">টার্বো এক্সপ্রেস হাব</p>
						<p class="text-xl font-black text-slate-900">১০ মিনিট</p>
						<p class="text-[10px] font-bold text-emerald-600">৪টি হাব সম্পূর্ণ সক্রিয়</p>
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
						<p class="text-[11px] uppercase font-bold tracking-wider text-slate-500">AI ডিসপ্যাচ কোর</p>
						<p class="text-xl font-black text-slate-900">সক্রিয়</p>
						<p class="text-[10px] font-bold text-cyan-600">১২০ms আল্ট্রা ফাস্ট রেসপন্স</p>
					</div>
				</div>
			</div>

			<!-- Main Floating Spatial Grid (All Admin Menus as Large Floating Glass Cards) -->
			<div class="mb-6 flex flex-wrap items-center justify-between gap-3">
				<div>
					<h2 class="text-xl font-black text-slate-900 tracking-tight flex items-center gap-2">
						<Store class="w-5 h-5 text-[#5B4DFF]" />
						অ্যাডমিন সিস্টেম মডিউলসমূহ
					</h2>
					<p class="text-xs text-slate-500 font-medium">যেকোনো মডিউলে ক্লিক করে সরাসরি তার মূল ড্যাশবোর্ডে প্রবেশ করুন</p>
				</div>

				<!-- Search bar in Spatial view -->
				<div class="relative w-full sm:w-72">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
					<input
						type="text"
						bind:value={searchQuery}
						placeholder="মডিউল খুঁজুন..."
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
										<p class="text-xs font-bold text-slate-800 truncate">{stat.value}</p>
									</div>
								{/each}
							</div>

							<button
								onclick={() => launchAppRoute(app.href)}
								class="w-full flex items-center justify-center gap-2 py-2 px-3 rounded-xl bg-slate-900 hover:bg-[#5B4DFF] text-white text-xs font-bold transition-colors shadow-2xs cursor-pointer"
							>
								<span>মডিউলে প্রবেশ করুন</span>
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
					<h4 class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">রিয়েল-টাইম মেট্রিক্স</h4>
					<div class="grid grid-cols-1 gap-2">
						{#each selectedApp.stats as stat}
							<div
								class="flex items-center justify-between p-2.5 rounded-xl bg-white border border-slate-200 shadow-2xs"
							>
								<span class="text-xs font-medium text-slate-600">{stat.label}</span>
								<span class="text-xs font-black text-slate-900 font-mono">{stat.value}</span>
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
						বন্ধ করুন
					</button>
					<button
						onclick={() => launchAppRoute(selectedApp!.href)}
						class="flex-1 py-2.5 rounded-xl bg-[#5B4DFF] hover:bg-indigo-600 text-xs font-bold text-white transition-all text-center shadow-sm flex items-center justify-center gap-1.5 cursor-pointer"
					>
						<span>সরাসরি প্রবেশ করুন</span>
						<ExternalLink class="w-3.5 h-3.5" />
					</button>
				</div>
			</div>
		</div>
	{/if}
</div>
