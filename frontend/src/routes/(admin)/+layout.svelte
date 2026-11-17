<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Avatar, AvatarFallback, AvatarImage } from '$lib/components/ui/avatar/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import BottomLoader from '$lib/components/layout/bottom-loader.svelte';
	import { toast, Toaster } from 'svelte-sonner';
	import {
		LayoutDashboard,
		ShoppingBag,
		Truck,
		Package,
		Layers,
		MapPin,
		Store,
		Users,
		ShieldAlert,
		Sliders,
		Palette,
		Settings,
		Search,
		Bell,
		Plus,
		ExternalLink,
		LogOut,
		Menu,
		X,
		Activity,
		Database,
		ChevronDown,
		ChevronUp,
		Radio,
		Eye,
		PlayCircle,
		Headphones,
		Globe,
		Code2,
		Flame,
		Crown,
		Image as ImageIcon,
		Megaphone,
		Ticket,
		BadgeDollarSign,
		Sparkles
	} from 'lucide-svelte';

	import { auth } from '$lib/stores/auth.svelte';
	import { customization } from '$lib/stores/customization.svelte';
	import { goto } from '$app/navigation';

	let { children }: LayoutProps = $props();

	let mobileMenuOpen = $state(false);
	let authChecked = $state(false);
	let isLoginPage = $derived(page.url.pathname === '/admin/login');
	let isDemoPage = $derived(page.url.pathname === '/admin/demo' || page.url.pathname.startsWith('/admin/demo/'));

	onMount(() => {
		customization.init();
	});

	$effect(() => {
		if (typeof window === 'undefined') return;
		if (isLoginPage) {
			if (auth.isLoggedIn && auth.isAdmin) {
				goto('/admin');
			}
			return;
		}
		if (!auth.isLoggedIn) {
			goto(`/admin/login?redirect=${encodeURIComponent(page.url.pathname)}`);
		} else if (!auth.isAdmin) {
			toast.error('অ্যাডমিন অ্যাক্সেস নেই');
			goto('/admin/login');
		} else {
			authChecked = true;
		}
	});
	let dashboardSubmenuOpen = $state(true); // Default open for easy navigation
	let ordersSubmenuOpen = $state(false);
	let customizationSubmenuOpen = $state(true);

	// Submenu definition under Dashboard
	const dashboardSubItems = [
		{
			title: 'Overview',
			href: '/admin',
			badge: ''
		},
		{
			title: 'My Activity',
			href: '/admin/my-activity',
			badge: ''
		},
		{
			title: 'Visitor Analytics',
			href: '/admin/visitors',
			badge: 'Live',
			isLive: true
		},
		{
			title: 'Bot Activity',
			href: '/admin/bot-activity',
			badge: ''
		}
	];

	// Primary menu list matching image layout
	const mainNavItems = [
		{
			title: 'Orders',
			href: '/admin/orders',
			icon: ShoppingBag,
			badge: '1',
			hasSubmenu: true
		},
		{
			title: 'কুরিয়ার হাব',
			href: '/admin/courier-hub',
			icon: Truck,
			badge: 'Hub',
			badgeType: 'hub'
		},
		{
			title: 'Products',
			href: '/admin/catalog/products',
			icon: Package,
			badge: '1'
		},
		{
			title: 'মার্চেন্ট স্টোরস',
			href: '/admin/stores',
			icon: Store,
			badge: ''
		},
		{
			title: 'Customization',
			href: '/admin/customization',
			icon: Palette,
			hasSubmenu: true,
			submenu: [
				{ title: 'Carousel', href: '/admin/banners?tab=carousel' },
				{ title: 'Banner', href: '/admin/banners' },
				{ title: 'PopUp', href: '/admin/campaigns?tab=popup' },
				{ title: 'Website Information', href: '/admin/settings' },
				{ title: 'Theme View', href: '/admin/customization' }
			]
		},
		{
			title: 'স্পেশাল ডেমো (Holo OS)',
			href: '/admin/demo',
			icon: Sparkles,
			badge: 'DEMO',
			badgeType: 'hub'
		},
		{
			title: 'Settings',
			href: '/admin/settings',
			icon: Settings
		},
		{
			title: 'Catalog',
			href: '/admin/catalog/categories',
			icon: Layers,
			hasSubmenu: true
		},
		{
			title: 'IP Block',
			href: '/admin/security/ip-block',
			icon: ShieldAlert,
			badge: '0'
		},
		{
			title: 'Gallery',
			href: '/admin/gallery',
			icon: ImageIcon,
			badge: '26'
		},
		{
			title: 'Customer',
			href: '/admin/customers',
			icon: Users,
			badge: '1'
		},
		{
			title: 'প্রোমো ব্যানার',
			href: '/admin/banners',
			icon: Megaphone,
			badge: ''
		},
		{
			title: 'ক্যাম্পেইন',
			href: '/admin/campaigns',
			icon: BadgeDollarSign,
			badge: ''
		},
		{
			title: 'সাপোর্ট টিকেট',
			href: '/admin/support-tickets',
			icon: Headphones,
			badge: ''
		},
		{
			title: 'রিফান্ড ক্লেইম',
			href: '/admin/refund-claims',
			icon: Ticket,
			badge: ''
		}
	];

	// Active route checkers
	function isSubItemActive(href: string): boolean {
		if (href === '/admin') {
			return page.url.pathname === '/admin' || page.url.pathname === '/admin/';
		}
		return page.url.pathname === href || page.url.pathname.startsWith(`${href}/`);
	}

	function isDashboardActive(): boolean {
		return (
			page.url.pathname === '/admin' ||
			page.url.pathname === '/admin/' ||
			page.url.pathname.startsWith('/admin/visitors') ||
			page.url.pathname.startsWith('/admin/my-activity') ||
			page.url.pathname.startsWith('/admin/activity') ||
			page.url.pathname.startsWith('/admin/bot-activity')
		);
	}

	function isItemActive(href: string): boolean {
		return page.url.pathname === href || page.url.pathname.startsWith(`${href}/`);
	}

	// Dynamic Page Title
	const currentTitle = $derived.by(() => {
		if (page.url.pathname.includes('/ip-block')) return 'IP Block';
		if (page.url.pathname.includes('/visitors')) return 'Visitor Analytics';
		if (page.url.pathname.includes('/my-activity') || page.url.pathname.includes('/activity')) return 'My Activity';
		if (page.url.pathname.includes('/bot-activity')) return 'Bot Activity';
		if (page.url.pathname.includes('/gallery')) return 'My Gallery';
		if (page.url.pathname.includes('/orders')) return 'Orders Management';
		if (page.url.pathname.includes('/courier-hub')) return 'Courier Hub (3PL)';
		if (page.url.pathname.includes('/products')) return 'Product Catalog';
		if (page.url.pathname.includes('/stores')) return 'Merchant Stores (মার্চেন্ট স্টোরস)';
		if (page.url.pathname.includes('/customization')) return 'Theme Customization (থিম ও ডিজাইন স্টুডিও)';
		if (page.url.pathname.includes('/banners')) return 'প্রোমো ব্যানার ম্যানেজমেন্ট';
		if (page.url.pathname.includes('/campaigns')) return 'ক্যাম্পেইন ম্যানেজমেন্ট';
		if (page.url.pathname.includes('/support-tickets')) return 'সাপোর্ট টিকেট ম্যানেজমেন্ট';
		if (page.url.pathname.includes('/refund-claims')) return 'রিফান্ড ক্লেইম ম্যানেজমেন্ট';
		if (page.url.pathname.includes('/settings')) return 'System Settings';
		return 'Dashboard Overview';
	});
</script>

<svelte:head>
	<link rel="icon" type="image/svg+xml" href="/favicon.svg" />
	<link rel="preconnect" href="https://fonts.googleapis.com">
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous">
	<link href="https://fonts.googleapis.com/css2?family=Hind+Siliguri:wght@400;500;600;700&family=Inter:wght@400;500;600;700;800&display=swap" rel="stylesheet">
</svelte:head>

<Toaster richColors position="top-right" />

{#if isLoginPage}
	{@render children()}
{:else if !authChecked}
	<div class="min-h-screen bg-slate-950 flex items-center justify-center">
		<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
	</div>
{:else if isDemoPage}
	{@render children()}
{:else}
<div class="min-h-screen bg-[#F8F9FD] flex text-slate-800">
	<!-- Desktop Sidebar (Matching Image 1 & 2 Sidebar Structure) -->
	<aside class="hidden lg:flex flex-col w-72 bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-xs select-none">
		<!-- Brand Header -->
		<div class="h-18 flex items-center justify-between px-5 border-b border-slate-100 shrink-0">
			<a href="/admin" class="flex items-center gap-3.5 group">
				<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black text-lg shadow-sm shadow-[#5B4DFF]/25">
					<Flame class="w-5 h-5" />
				</div>
				<div>
					<div class="font-extrabold text-slate-900 leading-tight flex items-center gap-1.5 text-[15px] tracking-tight">
						<span>KAZI SUPERAPP</span>
						<span class="text-[9px] uppercase px-1.5 py-0.5 rounded-sm bg-violet-100 text-[#5B4DFF] font-black">PRO</span>
					</div>
					<div class="text-[11px] text-slate-400 font-medium mt-0.5">
						এডমিন ড্যাশবোর্ড
					</div>
				</div>
			</a>
			<button
				type="button"
				class="text-slate-400 hover:text-slate-700 p-2 rounded-xl hover:bg-slate-100 transition-colors"
				title="Collapse Sidebar"
			>
				<Code2 class="w-4 h-4" />
			</button>
		</div>

		<!-- Search Input Box with Ctrl K -->
		<div class="px-4 pt-4 pb-2.5">
			<div class="relative">
				<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
				<input
					type="text"
					placeholder="অর্ডার বা কাস্টমার খুঁজুন..."
					class="w-full pl-10 pr-14 py-2.5 bg-slate-50 border border-slate-200/90 rounded-2xl text-sm text-slate-800 placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF] focus:bg-white transition-all shadow-2xs"
				/>
				<span class="absolute right-2.5 top-1/2 -translate-y-1/2 text-[11px] font-mono text-slate-400 bg-slate-200/70 px-2 py-0.5 rounded-md font-semibold">
					Ctrl K
				</span>
			</div>
		</div>

		<!-- Navigation Menu -->
		<nav class="flex-1 px-4 py-3 space-y-2 overflow-y-auto custom-scrollbar">
			<!-- 1. Dashboard with Accordion Submenu (Exact Replica of Image) -->
			<div>
				<!-- Parent Dashboard Button -->
				<button
					type="button"
					onclick={() => (dashboardSubmenuOpen = !dashboardSubmenuOpen)}
					class="w-full flex items-center justify-between px-4 py-3.5 rounded-2xl text-[15px] font-bold transition-all {isDashboardActive()
						? 'bg-slate-100/90 text-slate-900 shadow-2xs'
						: 'text-slate-800 hover:text-slate-900 hover:bg-slate-100/70'}"
				>
					<div class="flex items-center gap-3.5">
						<LayoutDashboard class="w-5 h-5 {isDashboardActive() ? 'text-[#5B4DFF]' : 'text-slate-800'} stroke-[2.2]" />
						<span class="tracking-tight">Dashboard</span>
					</div>
					<div class="transition-transform duration-200">
						{#if dashboardSubmenuOpen}
							<ChevronUp class="w-4 h-4 text-slate-400 stroke-[2]" />
						{:else}
							<ChevronDown class="w-4 h-4 text-slate-400 stroke-[2]" />
						{/if}
					</div>
				</button>

				<!-- Submenu Items -->
				{#if dashboardSubmenuOpen}
					<div class="mt-1.5 ml-4 pl-3.5 border-l-2 border-slate-200/80 space-y-1 py-1 animate-in fade-in slide-in-from-top-1 duration-150">
						{#each dashboardSubItems as sub}
							{@const active = isSubItemActive(sub.href)}
							<a
								href={sub.href}
								class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-[14px] font-semibold transition-all group {active
									? 'text-[#5B4DFF] font-bold bg-violet-50/90'
									: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/60'}"
							>
								<div class="flex items-center gap-2.5">
									<span class="w-2 h-2 rounded-full {active ? 'bg-[#5B4DFF]' : 'bg-slate-300 group-hover:bg-slate-400'}"></span>
									<span>{sub.title}</span>
								</div>

								{#if sub.isLive}
									<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[11px] font-bold">
										<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
										Live
									</span>
								{:else if sub.badge}
									<span class="min-w-[20px] h-[20px] px-1.5 rounded-full text-[11px] font-bold bg-slate-100 text-slate-600 flex items-center justify-center">
										{sub.badge}
									</span>
								{/if}
							</a>
						{/each}
					</div>
				{/if}
			</div>

			<!-- 2. Other Menu Items Matching Image -->
			{#each mainNavItems as item}
				{@const active = isItemActive(item.href)}
				{#if item.submenu}
					<div>
						<button
							type="button"
							onclick={() => (customizationSubmenuOpen = !customizationSubmenuOpen)}
							class="w-full flex items-center justify-between px-4 py-3.5 rounded-2xl text-[15px] font-bold transition-all cursor-pointer {active
								? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
								: 'text-slate-800 hover:text-slate-900 hover:bg-slate-100/70'}"
						>
							<div class="flex items-center gap-3.5">
								<item.icon class="w-5 h-5 {active ? 'text-white' : 'text-slate-800'} shrink-0 stroke-[2.2]" />
								<span class="tracking-tight">{item.title}</span>
							</div>

							<div class="flex items-center gap-2">
								{#if customizationSubmenuOpen}
									<ChevronUp class="w-4 h-4 {active ? 'text-white' : 'text-slate-400'} stroke-[2]" />
								{:else}
									<ChevronDown class="w-4 h-4 {active ? 'text-white' : 'text-slate-400'} stroke-[2]" />
								{/if}
							</div>
						</button>

						{#if customizationSubmenuOpen}
							<div class="mt-1.5 ml-4 pl-3.5 border-l-2 border-slate-200/80 space-y-1 py-1 animate-in fade-in slide-in-from-top-1 duration-150">
								{#each item.submenu as sub}
									{@const isSubActive = page.url.pathname === sub.href || (sub.href === '/admin/customization' && page.url.pathname.startsWith('/admin/customization'))}
									<a
										href={sub.href}
										class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-[14px] font-semibold transition-all group {isSubActive
											? 'text-[#5B4DFF] font-bold bg-violet-50/90'
											: 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/60'}"
									>
										<div class="flex items-center gap-2.5">
											<span class="w-2 h-2 rounded-full {isSubActive ? 'bg-[#5B4DFF]' : 'bg-slate-300 group-hover:bg-slate-400'}"></span>
											<span>{sub.title}</span>
										</div>
									</a>
								{/each}
							</div>
						{/if}
					</div>
				{:else}
					<a
						href={item.href}
						class="flex items-center justify-between px-4 py-3.5 rounded-2xl text-[15px] font-bold transition-all group {active
							? 'bg-[#5B4DFF] text-white shadow-sm shadow-[#5B4DFF]/25'
							: 'text-slate-800 hover:text-slate-900 hover:bg-slate-100/70'}"
					>
						<div class="flex items-center gap-3.5">
							<item.icon class="w-5 h-5 {active ? 'text-white' : 'text-slate-800 group-hover:text-slate-900'} shrink-0 stroke-[2.2]" />
							<span class="tracking-tight">{item.title}</span>
						</div>

						<div class="flex items-center gap-2">
							{#if item.badge}
								<span
									class="min-w-[24px] h-[22px] px-2 rounded-full text-xs font-bold flex items-center justify-center {active
										? 'bg-white/20 text-white'
										: item.badgeType === 'hub'
										? 'bg-[#ECEAFE] text-[#5B4DFF]'
										: 'bg-slate-100 text-slate-700 group-hover:bg-slate-200'}"
								>
									{item.badge}
								</span>
							{/if}
							{#if item.hasSubmenu}
								<ChevronDown class="w-4 h-4 {active ? 'text-white/80' : 'text-slate-400'} stroke-[2]" />
							{/if}
						</div>
					</a>
				{/if}
			{/each}
		</nav>

		<!-- Bottom Website View & Logout -->
		<div class="p-3.5 border-t border-slate-100 flex items-center justify-between text-sm shrink-0">
			<a
				href="/"
				target="_blank"
				class="flex items-center gap-2 text-slate-700 hover:text-[#5B4DFF] px-3 py-2 rounded-xl hover:bg-slate-100 transition-colors font-semibold"
			>
				<Eye class="w-4 h-4" />
				<span>ওয়েবসাইট</span>
			</a>

			<a
				href="/auth/logout"
				class="flex items-center gap-2 text-rose-600 hover:text-rose-700 px-3 py-2 rounded-xl hover:bg-rose-50 transition-colors font-bold"
			>
				<LogOut class="w-4 h-4" />
				<span>লগআউট</span>
			</a>
		</div>
	</aside>

	<!-- Main Content Wrapper -->
	<div class="flex-1 lg:pl-72 flex flex-col min-w-0">
		<!-- Mobile Top Header (Matching user screenshot red box 1) -->
		<header class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-4 shadow-2xs select-none">
			<!-- Left: Home Brand Logo with KAZI Flame Logo -->
			<a href="/admin" class="flex items-center gap-2.5 shrink-0 group">
				<div class="w-8 h-8 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25">
					<Flame class="w-4 h-4" />
				</div>
				<span class="text-xs font-black tracking-tight text-slate-900 uppercase">
					KAZI
				</span>
			</a>

			<!-- Right: 5 circular action buttons matching user screenshot red box 1 -->
			<div class="flex items-center gap-2">
				<!-- Support button (purple circle with headphones) -->
				<button
					type="button"
					onclick={() => toast.info('২৪/৭ লাইভ সাপোর্ট হেল্পলাইন: ১৬২১৬')}
					class="w-8 h-8 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all"
					title="Support"
				>
					<Headphones class="w-4 h-4" />
				</button>

				<!-- Globe button -->
				<button
					type="button"
					onclick={() => toast.info('গ্লোবাল রিজিয়ন: বাংলাদেশ (ap-southeast-1)')}
					class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all"
					title="Region"
				>
					<Globe class="w-4 h-4" />
				</button>

				<!-- Language button -->
				<button
					type="button"
					onclick={() => toast.info('ভাষা পরিবর্তন: বাংলা (ডিফল্ট)')}
					class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-700 flex items-center justify-center text-[11px] font-black active:scale-95 transition-all"
					title="Language"
				>
					অ/A
				</button>

				<!-- Quick Search button -->
				<button
					type="button"
					onclick={() => toast.info('অনুসন্ধান বার সক্রিয় করা হয়েছে')}
					class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all"
					title="Search"
				>
					<Search class="w-4 h-4" />
				</button>

				<!-- User Profile Avatar -->
				<div class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all">
					SA
				</div>
			</div>
		</header>

		<!-- Desktop Top Navbar Header -->
		<header class="hidden lg:flex h-16 bg-white border-b border-slate-200/80 sticky top-0 z-20 items-center justify-between px-8 shadow-2xs">
			<div class="flex items-center gap-3">
				<h2 class="text-base font-extrabold text-slate-900 tracking-tight">
					{currentTitle}
				</h2>

				<!-- Tutorial Button with Play Icon -->
				<a
					href="#tutorial"
					class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-rose-50 text-rose-600 border border-rose-200/70 text-xs font-semibold hover:bg-rose-100 transition-colors shadow-2xs"
				>
					<PlayCircle class="w-3.5 h-3.5 fill-rose-600 text-white" />
					<span>Tutorial</span>
				</a>

				<!-- Support Button with Headset Icon -->
				<a
					href="#support"
					class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-[#5B4DFF] text-white text-xs font-semibold hover:bg-[#4838F5] transition-colors shadow-sm shadow-[#5B4DFF]/20"
				>
					<Headphones class="w-3.5 h-3.5" />
					<span>Support</span>
				</a>
			</div>

			<!-- Right: Language, Search, Notification, Profile & Gold Pro Badge -->
			<div class="flex items-center gap-2.5">
				<!-- Language Globe -->
				<button
					type="button"
					class="w-8 h-8 rounded-full flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors"
					title="Language"
				>
					<Globe class="w-4 h-4" />
				</button>

				<!-- Translate / Script icon -->
				<button
					type="button"
					class="w-8 h-8 rounded-full flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors text-xs font-bold"
					title="বাংলা / English"
				>
					অ/A
				</button>

				<!-- Quick Search Icon -->
				<button
					type="button"
					class="w-8 h-8 rounded-full flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors"
					title="Search"
				>
					<Search class="w-4 h-4" />
				</button>

				<!-- Bell with unread dot -->
				<button
					type="button"
					class="relative w-8 h-8 rounded-full flex items-center justify-center text-slate-500 hover:text-slate-800 hover:bg-slate-100 transition-colors"
					title="Notifications"
				>
					<Bell class="w-4 h-4" />
					<span class="absolute top-1.5 right-1.5 w-2 h-2 rounded-full bg-rose-500 ring-2 ring-white"></span>
				</button>

				<!-- User Avatar -->
				<div class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-bold text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer">
					SA
				</div>

				<!-- Premium Package Gold Badge -->
				<div class="flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-amber-500 text-white text-xs font-bold shadow-xs">
					<Crown class="w-3.5 h-3.5" />
					<div class="leading-tight text-left">
						<div class="text-[11px] font-black">Premium Package</div>
						<div class="text-[9px] font-normal opacity-90">5 days left</div>
					</div>
				</div>
			</div>
		</header>

		<!-- Mobile Navigation Drawer -->
		{#if mobileMenuOpen}
			<div class="lg:hidden fixed inset-0 z-40 bg-slate-900/40 backdrop-blur-xs flex">
				<div class="w-72 bg-white h-full flex flex-col p-4 shadow-xl">
					<div class="flex items-center justify-between pb-4 border-b border-slate-100">
						<span class="font-bold text-slate-900 text-sm">মেনু নির্বাচন করুন</span>
						<Button variant="ghost" size="icon" onclick={() => (mobileMenuOpen = false)}>
							<X class="w-5 h-5" />
						</Button>
					</div>

					<nav class="flex-1 py-4 space-y-2 overflow-y-auto custom-scrollbar">
						<!-- Dashboard Parent in Mobile -->
						<div class="space-y-1.5 mb-2">
							<div class="px-4 py-3 rounded-2xl bg-slate-100/90 text-slate-900 text-[15px] font-bold flex items-center justify-between">
								<div class="flex items-center gap-3">
									<LayoutDashboard class="w-5 h-5 text-[#5B4DFF] stroke-[2.2]" />
									<span>Dashboard</span>
								</div>
							</div>
							<div class="ml-4 pl-3.5 border-l-2 border-slate-200/80 space-y-1">
								{#each dashboardSubItems as sub}
									<a
										href={sub.href}
										onclick={() => (mobileMenuOpen = false)}
										class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-[14px] font-semibold {isSubItemActive(sub.href)
											? 'text-[#5B4DFF] font-bold bg-violet-50/90'
											: 'text-slate-700'}"
									>
										<span>{sub.title}</span>
										{#if sub.isLive}
											<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 text-[11px] font-bold">
												<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
												Live
											</span>
										{/if}
									</a>
								{/each}
							</div>
						</div>

						<!-- Rest of Mobile Items -->
						{#each mainNavItems as item}
							{#if item.submenu}
								<div>
									<button
										type="button"
										onclick={() => (customizationSubmenuOpen = !customizationSubmenuOpen)}
										class="w-full flex items-center justify-between px-4 py-3.5 rounded-2xl text-[15px] font-bold {isItemActive(item.href)
											? 'bg-slate-100/90 text-slate-900 shadow-2xs'
											: 'text-slate-800 hover:bg-slate-100/70'}"
									>
										<div class="flex items-center gap-3.5">
											<item.icon class="w-5 h-5 {isItemActive(item.href) ? 'text-[#5B4DFF]' : 'text-slate-800'} stroke-[2.2]" />
											<span>{item.title}</span>
										</div>
										<ChevronDown class="w-4 h-4 text-slate-400 stroke-[2]" />
									</button>

									{#if customizationSubmenuOpen}
										<div class="mt-1 ml-4 pl-3.5 border-l-2 border-slate-200/80 space-y-1 py-1">
											{#each item.submenu as sub}
												{@const isSubActive = page.url.pathname === sub.href || (sub.href === '/admin/customization' && page.url.pathname.startsWith('/admin/customization'))}
												<a
													href={sub.href}
													onclick={() => (mobileMenuOpen = false)}
													class="flex items-center gap-2.5 px-3 py-2 rounded-xl text-[13px] font-semibold {isSubActive ? 'text-[#5B4DFF] font-bold bg-violet-50' : 'text-slate-600 hover:text-slate-900'}"
												>
													<span class="w-1.5 h-1.5 rounded-full {isSubActive ? 'bg-[#5B4DFF]' : 'bg-slate-300'}"></span>
													<span>{sub.title}</span>
												</a>
											{/each}
										</div>
									{/if}
								</div>
							{:else}
								<a
									href={item.href}
									onclick={() => (mobileMenuOpen = false)}
									class="flex items-center justify-between px-4 py-3.5 rounded-2xl text-[15px] font-bold {isItemActive(item.href)
										? 'bg-slate-100/90 text-slate-900 shadow-2xs'
										: 'text-slate-800 hover:bg-slate-100/70'}"
								>
									<div class="flex items-center gap-3.5">
										<item.icon class="w-5 h-5 {isItemActive(item.href) ? 'text-[#5B4DFF]' : 'text-slate-800'} stroke-[2.2]" />
										<span>{item.title}</span>
									</div>
									<div class="flex items-center gap-2">
										{#if item.badge}
											<span
												class="min-w-[24px] h-[22px] px-2 rounded-full text-xs font-bold flex items-center justify-center {item.badgeType === 'hub'
													? 'bg-[#ECEAFE] text-[#5B4DFF]'
													: 'bg-slate-100 text-slate-700'}"
											>
												{item.badge}
											</span>
										{/if}
										{#if item.hasSubmenu}
											<ChevronDown class="w-4 h-4 text-slate-400 stroke-[2]" />
										{/if}
									</div>
								</a>
							{/if}
						{/each}
					</nav>
				</div>
				<button
					type="button"
					aria-label="Close menu"
					class="flex-1 cursor-default bg-transparent border-0"
					onclick={() => (mobileMenuOpen = false)}
				></button>
			</div>
		{/if}

		<!-- Page View Slot with padding at bottom on mobile to accommodate Bottom Navigation -->
		<main class="flex-1 p-4 sm:p-5 lg:p-7 pb-24 lg:pb-7">
			{@render children()}
		</main>

		<!-- Mobile Sticky Bottom Navigation Bar (Matching user screenshot red box 2) -->
		<nav class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/90 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none">
			<!-- 4 Main Navigation Items Row -->
			<div class="flex items-center justify-around">
				<!-- Item 1: Dashboard -->
				<a
					href="/admin"
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isDashboardActive()
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<LayoutDashboard class="w-5 h-5 {isDashboardActive() ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Dashboard</span>
				</a>

				<!-- Item 2: Order List -->
				<a
					href="/admin/orders"
					class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isItemActive('/admin/orders')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<div class="relative">
						<ShoppingBag class="w-5 h-5 {isItemActive('/admin/orders') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
						<span class="absolute -top-1 -right-2 px-1 py-0.2 rounded-full text-[9px] font-extrabold bg-[#5B4DFF] text-white ring-2 ring-white">
							2
						</span>
					</div>
					<span class="text-[10px] font-bold mt-1 tracking-tight">Order List</span>
				</a>

				<!-- Item 3: Notification -->
				<button
					type="button"
					onclick={() => toast.info('কোনো নতুন আনরিড নোটিফিকেশন নেই')}
					class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl text-slate-500 hover:text-slate-800 transition-all"
				>
					<div class="relative">
						<Bell class="w-5 h-5 stroke-[1.75]" />
						<span class="absolute -top-0.5 -right-0.5 w-2 h-2 rounded-full bg-rose-500 ring-2 ring-white"></span>
					</div>
					<span class="text-[10px] font-bold mt-1 tracking-tight">Notification</span>
				</button>

				<!-- Item 4: Menu -->
				<button
					type="button"
					onclick={() => (mobileMenuOpen = true)}
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {mobileMenuOpen
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<Menu class="w-5 h-5 stroke-[1.75]" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Menu</span>
				</button>
			</div>

			<!-- Real-time Page Loading Capsule Progress Bar (Tied directly to load & navigation time) -->
			<BottomLoader />
		</nav>
	</div>
</div>
{/if}
