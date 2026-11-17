<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import { Avatar, AvatarFallback } from '$lib/components/ui/avatar/index.js';
	import { toast } from 'svelte-sonner';
	import {
		UtensilsCrossed,
		CookingPot,
		Menu as MenuIcon,
		Settings,
		Volume2,
		VolumeX,
		Store,
		LogOut,
		Clock,
		Flame,
		CheckCircle2,
		ExternalLink,
		X,
		Bell,
		ShieldCheck,
		Headphones,
		Globe,
		ShoppingBag
	} from 'lucide-svelte';
	import BottomLoader from '$lib/components/layout/bottom-loader.svelte';
	import type { LayoutProps } from './$types';

	import { auth } from '$lib/stores/auth.svelte';

	let { children }: LayoutProps = $props();

	let authChecked = $state(false);
	let merchantId = $state<string | null>(null);
	let isLoginPage = $derived(page.url.pathname === '/merchant/login');

	$effect(() => {
		if (typeof window === 'undefined') return;
		if (isLoginPage) {
			if (auth.isLoggedIn && auth.isMerchant) {
				goto('/merchant');
			}
			return;
		}
		if (!auth.isLoggedIn) {
			goto(`/merchant/login?redirect=${encodeURIComponent(page.url.pathname)}`);
		} else if (!auth.isMerchant) {
			toast.error('মার্চেন্ট অ্যাক্সেস নেই');
			goto('/merchant/login');
		} else {
			authChecked = true;
		}
	});
	let merchantName = $state('কাচ্চি ভাই - ধানমন্ডি');
	let isBusy = $state(false);
	let soundAlerts = $state(true);
	let isTogglingBusy = $state(false);
	let mobileMenuOpen = $state(false);

	const NAV_ITEMS = [
		{
			title: 'লাইভ কিচেন (Live KDS)',
			href: '/merchant',
			icon: CookingPot,
			badge: 'Live'
		},
		{
			title: 'অর্ডার হিস্টোরি (Orders)',
			href: '/merchant/orders',
			icon: ShoppingBag,
			badge: ''
		},
		{
			title: 'মেনু ও স্টক (Menu & Stock)',
			href: '/merchant/menu',
			icon: UtensilsCrossed,
			badge: 'Active'
		},
		{
			title: 'স্টোর সেটিংস (Store Settings)',
			href: '/merchant/settings',
			icon: Settings,
			badge: ''
		}
	];

	function isActive(href: string): boolean {
		if (href === '/merchant') {
			return page.url.pathname === '/merchant' || page.url.pathname === '/merchant/';
		}
		return page.url.pathname.startsWith(href);
	}

	async function loadRestaurantStatus() {
		try {
			const myRes = await api.get<{ id: string; business_name: string; is_busy: boolean }>('/restaurants/my');
			if (myRes.success && myRes.data) {
				merchantId = myRes.data.id;
				merchantName = myRes.data.business_name;
				isBusy = myRes.data.is_busy ?? false;
			}
		} catch (e) {
			console.warn('Failed to load merchant status', e);
		}
	}

	async function toggleBusyMode() {
		try {
			isTogglingBusy = true;
			const nextState = !isBusy;
			const res = await api.put<{ is_busy: boolean }>(`/restaurants/${merchantId}/busy`, { is_busy: nextState });
			if (res.success) {
				isBusy = nextState;
				if (isBusy) {
					toast.warning('কিচেন রাশ আওয়ার সক্রিয়! গ্রাহকের ডেলিভারি সময়ে অতিরিক্ত ১৫ মিনিট যোগ হবে');
				} else {
					toast.success('স্বাভাবিক অপারেশন মোড সক্রিয় করা হয়েছে');
				}
			}
		} catch (e) {
			toast.error('স্ট্যাটাস আপডেট করতে সমস্যা হয়েছে');
		} finally {
			isTogglingBusy = false;
		}
	}

	function handleLogout() {
		localStorage.removeItem('access_token');
		toast.success('সফলভাবে কিচেন পোর্টাল থেকে লগআউট হয়েছে');
		goto('/cart');
	}

	onMount(() => {
		loadRestaurantStatus();
	});
</script>

<svelte:head>
	<title>মার্চেন্ট কিচেন পোর্টাল (KDS) | KAZI</title>
	<link rel="icon" type="image/svg+xml" href="/favicon.svg" />
</svelte:head>

{#if isLoginPage}
	{@render children()}
{:else if !authChecked}
	<div class="min-h-screen bg-slate-950 flex items-center justify-center">
		<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
	</div>
{:else}
<div class="min-h-screen bg-[#F8F9FD] flex font-sans">
	<!-- Desktop Sidebar (Same dimensions & style as Admin) -->
	<aside class="hidden lg:flex flex-col w-72 bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-sm">
		<!-- Brand Header -->
		<div class="h-20 flex items-center justify-between px-6 border-b border-slate-100">
			<a href="/merchant" class="flex items-center gap-3">
				<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25">
					<UtensilsCrossed class="w-5 h-5" />
				</div>
				<div class="flex flex-col">
					<span class="font-extrabold text-slate-900 tracking-tight text-base leading-tight">
						মার্চেন্ট <span class="text-[#5B4DFF]">KDS</span>
					</span>
					<span class="text-[10px] text-slate-400 font-semibold tracking-wider truncate max-w-[140px]">
						Kitchen Display System
					</span>
				</div>
			</a>
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold px-2 py-0.5">
				<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 mr-1 animate-pulse"></span>
				অনলাইন
			</Badge>
		</div>

		<!-- Navigation Items -->
		<div class="flex-1 overflow-y-auto px-4 py-6 space-y-1.5">
			<div class="px-3 pb-2 text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				কিচেন অপারেশন
			</div>
			{#each NAV_ITEMS as item}
				{@const active = isActive(item.href)}
				<a
					href={item.href}
					class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs transition-all {active
						? 'bg-[#5B4DFF] text-white shadow-md shadow-[#5B4DFF]/25 font-bold'
						: 'text-slate-600 hover:text-slate-900 hover:bg-slate-50 font-medium'}"
				>
					<div class="flex items-center gap-3">
						<item.icon class="w-4 h-4 {active ? 'text-white' : 'text-slate-500'}" />
						<span>{item.title}</span>
					</div>
					{#if item.badge}
						<Badge
							class="text-[10px] px-1.5 py-0 font-semibold {active
								? 'bg-white/20 text-white'
								: 'bg-violet-50 text-[#5B4DFF] border-violet-100'}"
						>
							{item.badge}
						</Badge>
					{/if}
				</a>
			{/each}

			<div class="pt-6 px-3 pb-2 text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				পাবলিক ভিউ
			</div>
			<a
				href="/restaurants/{merchantId}"
				target="_blank"
				class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs text-slate-600 hover:text-slate-900 hover:bg-slate-50 font-medium transition-all"
			>
				<div class="flex items-center gap-3">
					<ExternalLink class="w-4 h-4 text-slate-500" />
					<span>গ্রাহকের মেনু ভিউ</span>
				</div>
				<Badge variant="outline" class="text-[10px] text-slate-400 border-slate-200">Live</Badge>
			</a>
		</div>

		<!-- Bottom Merchant User Profile Card -->
		<div class="p-4 border-t border-slate-100 bg-slate-50/50">
			<div class="flex items-center justify-between">
				<div class="flex items-center gap-3">
					<Avatar class="w-9 h-9 border border-violet-100">
						<AvatarFallback class="bg-violet-100 text-[#5B4DFF] font-bold text-xs">
							KB
						</AvatarFallback>
					</Avatar>
					<div class="flex flex-col">
						<span class="text-xs font-bold text-slate-800 truncate max-w-[120px]">
							কাচ্চি ভাই ম্যানেজার
						</span>
						<span class="text-[10px] text-slate-400 font-mono">+৮৮০১৭১১...</span>
					</div>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="w-8 h-8 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50"
					onclick={handleLogout}
					title="লগআউট"
				>
					<LogOut class="w-4 h-4" />
				</Button>
			</div>
		</div>
	</aside>

	<!-- Mobile Drawer Overlay -->
	{#if mobileMenuOpen}
		<div class="fixed inset-0 z-50 lg:hidden">
			<!-- Backdrop -->
			<div
				class="fixed inset-0 bg-slate-900/60 backdrop-blur-xs transition-opacity"
				onclick={() => (mobileMenuOpen = false)}
			></div>

			<!-- Drawer Panel -->
			<div class="fixed inset-y-0 left-0 w-72 bg-white shadow-2xl flex flex-col z-50">
				<div class="h-20 flex items-center justify-between px-6 border-b border-slate-100">
					<div class="flex items-center gap-3">
						<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/25 font-bold">
							<UtensilsCrossed class="w-4 h-4" />
						</div>
						<span class="font-extrabold text-slate-900 text-sm">মার্চেন্ট KDS</span>
					</div>
					<Button
						variant="ghost"
						size="icon"
						class="w-8 h-8 rounded-lg text-slate-500 hover:bg-slate-100"
						onclick={() => (mobileMenuOpen = false)}
					>
						<X class="w-4 h-4" />
					</Button>
				</div>

				<div class="flex-1 overflow-y-auto px-4 py-6 space-y-1.5">
					{#each NAV_ITEMS as item}
						{@const active = isActive(item.href)}
						<a
							href={item.href}
							onclick={() => (mobileMenuOpen = false)}
							class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs {active
								? 'bg-[#5B4DFF] text-white font-bold shadow-md shadow-[#5B4DFF]/25'
								: 'text-slate-600 hover:bg-slate-50 font-medium'}"
						>
							<div class="flex items-center gap-3">
								<item.icon class="w-4 h-4" />
								<span>{item.title}</span>
							</div>
							{#if item.badge}
								<Badge class="text-[10px] px-1.5 py-0 {active ? 'bg-white/20 text-white' : 'bg-violet-50 text-[#5B4DFF]'}">
									{item.badge}
								</Badge>
							{/if}
						</a>
					{/each}
				</div>

				<div class="p-4 border-t border-slate-100">
					<Button
						variant="outline"
						class="w-full text-xs text-rose-600 border-rose-200 hover:bg-rose-50 h-9 justify-center gap-2"
						onclick={handleLogout}
					>
						<LogOut class="w-4 h-4" />
						<span>লগআউট</span>
					</Button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Main Content Area -->
	<div class="flex-1 lg:pl-72 flex flex-col min-h-screen">
		<!-- Mobile Top Header (Matching user mobile screenshot) -->
		<header class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-4 shadow-2xs select-none">
			<!-- Left: Home Brand Logo with "KDS" underneath -->
			<a href="/merchant" class="flex flex-col items-center justify-center shrink-0 group">
				<div class="w-7 h-7 flex items-center justify-center text-slate-800 group-hover:text-[#5B4DFF] transition-colors">
					<svg class="w-6 h-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
						<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>
						<polyline points="9 22 9 12 15 12 15 22"/>
					</svg>
				</div>
				<span class="text-[7.5px] font-black tracking-widest text-[#5B4DFF] uppercase -mt-0.5">
					KDS
				</span>
			</a>

			<!-- Right: Circular Quick Action Buttons for Merchant -->
			<div class="flex items-center gap-2">
				<!-- Support button (purple circle) -->
				<button
					type="button"
					onclick={() => toast.info('মার্চেন্ট হেল্পলাইন: ১৬২১৬')}
					class="w-8 h-8 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all"
					title="Support"
				>
					<Headphones class="w-4 h-4" />
				</button>

				<!-- Sound Alert Quick Toggle button -->
				<button
					type="button"
					onclick={() => {
						soundAlerts = !soundAlerts;
						toast.info(soundAlerts ? 'অর্ডার সাউন্ড চালু' : 'অর্ডার সাউন্ড বন্ধ');
					}}
					class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-700 flex items-center justify-center hover:bg-slate-200 active:scale-95 transition-all"
					title="Sound"
				>
					{#if soundAlerts}
						<Volume2 class="w-4 h-4 text-emerald-600" />
					{:else}
						<VolumeX class="w-4 h-4 text-slate-400" />
					{/if}
				</button>

				<!-- Rush Hour Quick Toggle button -->
				<button
					type="button"
					onclick={toggleBusyMode}
					class="w-8 h-8 rounded-full {isBusy ? 'bg-amber-500 text-white shadow-xs shadow-amber-500/30' : 'bg-slate-100/90 text-slate-600'} flex items-center justify-center active:scale-95 transition-all"
					title="Rush Hour Mode"
				>
					<Flame class="w-4 h-4 {isBusy ? 'animate-pulse' : ''}" />
				</button>

				<!-- Merchant Avatar -->
				<div class="w-8 h-8 rounded-full bg-violet-100 text-[#5B4DFF] font-black text-xs ring-2 ring-slate-100 flex items-center justify-center overflow-hidden cursor-pointer active:scale-95 transition-all">
					KB
				</div>
			</div>
		</header>

		<!-- Desktop Top Sticky Navigation Bar -->
		<header class="hidden lg:flex h-20 bg-white/95 backdrop-blur-md border-b border-slate-200/80 sticky top-0 z-20 px-6 sm:px-8 items-center justify-between shadow-2xs">
			<div>
				<h1 class="text-lg font-black text-slate-900 tracking-tight flex items-center gap-2">
					<span>কিচেন ডিসপ্লে সিস্টেম (KDS)</span>
				</h1>
				<p class="text-xs text-slate-500">
					রিয়েল-টাইম কিচেন অর্ডার কিউ, হ্যান্ডওভার পিন ও মেনু পরিচালনা
				</p>
			</div>

			<!-- Right Action Controls -->
			<div class="flex items-center gap-3">
				<!-- Rush Hour Toggle Pill -->
				<div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80">
					<Flame class="w-4 h-4 {isBusy ? 'text-amber-500 animate-pulse' : 'text-slate-400'}" />
					<div class="flex flex-col text-left">
						<span class="text-[11px] font-bold text-slate-800 leading-tight">রাশ আওয়ার মোড</span>
						<span class="text-[9px] text-slate-400">{isBusy ? 'অতিরিক্ত চাপ (+১৫ মি.)' : 'স্বাভাবিক গতি'}</span>
					</div>
					<Switch
						checked={isBusy}
						onCheckedChange={toggleBusyMode}
						disabled={isTogglingBusy}
					/>
				</div>

				<!-- Sound Alert Toggle -->
				<Button
					variant="outline"
					size="icon"
					class="w-10 h-10 rounded-xl border-slate-200/80 text-slate-600 hover:text-slate-900 hover:bg-slate-50"
					onclick={() => {
						soundAlerts = !soundAlerts;
						toast.info(soundAlerts ? 'অর্ডার সাউন্ড অ্যালার্ট চালু' : 'অর্ডার সাউন্ড অ্যালার্ট বন্ধ');
					}}
					title="সাউন্ড অ্যালার্ট"
				>
					{#if soundAlerts}
						<Volume2 class="w-4 h-4 text-emerald-600" />
					{:else}
						<VolumeX class="w-4 h-4 text-slate-400" />
					{/if}
				</Button>

				<Separator orientation="vertical" class="h-6 mx-1 bg-slate-200" />

				<!-- Profile Snippet -->
				<div class="flex items-center gap-2.5 pl-1">
					<Avatar class="w-9 h-9 border border-violet-100 shadow-xs">
						<AvatarFallback class="bg-violet-100 text-[#5B4DFF] font-bold text-xs">
							KB
						</AvatarFallback>
					</Avatar>
					<div class="flex flex-col text-left">
						<span class="text-xs font-bold text-slate-900 leading-none">কাচ্চি ভাই</span>
						<span class="text-[10px] text-emerald-600 font-semibold mt-0.5">ম্যানেজার</span>
					</div>
				</div>
			</div>
		</header>

		<!-- Main Page Canvas with padding bottom on mobile -->
		<main class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto space-y-6 pb-24 lg:pb-8">
			{@render children()}
		</main>

		<!-- Mobile Sticky Bottom Navigation Bar with Real-time Load Indicator -->
		<nav class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/90 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none">
			<!-- 4 Main Navigation Items for Merchant -->
			<div class="flex items-center justify-around">
				<!-- Item 1: Live KDS -->
				<a
					href="/merchant"
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/merchant')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<CookingPot class="w-5 h-5 {isActive('/merchant') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Live KDS</span>
				</a>

				<!-- Item 2: Orders -->
				<a
					href="/merchant/orders"
					class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/merchant/orders')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<ShoppingBag class="w-5 h-5 {isActive('/merchant/orders') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">অর্ডার</span>
				</a>

				<!-- Item 3: Menu & Stock -->
				<a
					href="/merchant/menu"
					class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/merchant/menu')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<UtensilsCrossed class="w-5 h-5 {isActive('/merchant/menu') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Menu</span>
				</a>

				<!-- Item 4: Menu Drawer -->
				<button
					type="button"
					onclick={() => (mobileMenuOpen = true)}
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {mobileMenuOpen
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<MenuIcon class="w-5 h-5 stroke-[1.75]" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">More</span>
				</button>
			</div>

			<!-- Real-time Page Loading Capsule Progress Bar -->
			<BottomLoader />
		</nav>
	</div>
</div>
{/if}
