<script lang="ts">
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { notifications } from '$lib/stores/notification.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import SearchModal from '$lib/components/layout/search-modal.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { page } from '$app/state';
	import {
		ShoppingBag,
		MapPin,
		Search,
		User,
		ChevronDown,
		Store,
		Zap,
		Package,
		Flame,
		Sparkles,
		Headphones,
		Receipt,
		Menu,
		X,
		ArrowRight,
		Bell,
		Sun,
		Moon,
		Trophy,
		Users2,
		Wallet,
		Gift,
		ShieldCheck
	} from 'lucide-svelte';
	import { toggleMode, mode } from 'mode-watcher';
	import { theme } from '$lib/stores/theme.svelte';

	const isDark = $derived(mode.current === 'dark');

	let showLocationModal = $state(false);
	let isMobileMenuOpen = $state(false);

	function closeMobileMenu() {
		isMobileMenuOpen = false;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && isMobileMenuOpen) {
			closeMobileMenu();
		}
		if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			searchModal.toggle();
		}
	}

	// Lock body scroll when mobile sidebar drawer is open
	$effect(() => {
		if (typeof document !== 'undefined') {
			if (isMobileMenuOpen) {
				document.body.style.overflow = 'hidden';
			} else {
				document.body.style.overflow = '';
			}
		}
		return () => {
			if (typeof document !== 'undefined') {
				document.body.style.overflow = '';
			}
		};
	});

	// Active route checkers for navigation & bottom bar
	const isHomeActive = $derived(page.url.pathname === '/' && !page.url.searchParams.get('type'));
	const isMartActive = $derived(page.url.searchParams.get('type') === 'GROCERY_MART');
	const isCartActive = $derived(page.url.pathname.startsWith('/cart'));
	const isOrdersActive = $derived(page.url.pathname.startsWith('/orders'));
	const isPrimeActive = $derived(page.url.pathname.startsWith('/prime'));
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- 1. Top Navbar Header (Sticky) -->
<header class="sticky top-0 z-30 w-full bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-b border-slate-200/90 dark:border-slate-800 shadow-2xs">
	<div class="max-w-7xl mx-auto px-3 sm:px-5 lg:px-8 h-15 sm:h-16 flex items-center justify-between gap-2 sm:gap-3">
		<!-- 1. Left: Brand Logo & GPS Location Selector -->
		<div class="flex items-center gap-2 sm:gap-3.5 shrink-0 min-w-0">
			<!-- Brand Logo -->
			<a href="/" class="flex items-center gap-2 sm:gap-2.5 group shrink-0" onclick={closeMobileMenu}>
				<div class="w-8.5 h-8.5 sm:w-10 sm:h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black text-base sm:text-lg shadow-sm shadow-[#5B4DFF]/25 group-hover:scale-105 transition-transform shrink-0">
					<Flame class="w-4 h-4 sm:w-5 sm:h-5" />
				</div>
				<div class="flex flex-col">
					<span class="font-black text-slate-900 dark:text-white tracking-tight text-xs sm:text-base leading-tight">
						KAZI <span class="text-[#5B4DFF]">SUPERAPP</span>
					</span>
					<span class="text-[9px] sm:text-[10px] text-slate-400 dark:text-slate-500 font-semibold uppercase tracking-wider hidden sm:block">
						ফুড, মার্ট ও পার্সেল
					</span>
				</div>
			</a>

			<!-- Location Selector Pill (Responsive size on all screens, never squished) -->
			<button
				type="button"
				onclick={() => (showLocationModal = true)}
				class="flex items-center gap-1 sm:gap-1.5 px-2 py-1.5 sm:px-3 sm:py-1.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 text-slate-700 dark:text-slate-300 text-[11px] sm:text-xs font-bold transition-colors cursor-pointer border border-slate-200 dark:border-slate-700/70 shrink-0 max-w-[120px] xs:max-w-[155px] sm:max-w-[210px]"
				title="ডেলিভারি ঠিকানা পরিবর্তন করুন"
			>
				<MapPin class="w-3.5 h-3.5 text-[#E21A70] shrink-0" />
				<span class="truncate">
					{userLocation.areaName || 'ধানমন্ডি'}
				</span>
				<ChevronDown class="w-3 h-3 text-slate-400 dark:text-slate-500 shrink-0" />
			</button>
		</div>

		<!-- 2. Center: Desktop Navigation Categories (Visible on xl+) -->
		<nav class="hidden xl:flex items-center gap-0.5 2xl:gap-1 text-xs font-semibold text-slate-600 dark:text-slate-300 shrink-0">
			<a
				href="/"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors flex items-center gap-1.5 {isHomeActive ? 'text-[#5B4DFF] bg-violet-50/90 dark:bg-violet-900/25 font-bold' : ''}"
			>
				<Store class="w-4 h-4 text-[#5B4DFF] shrink-0" />
				<span class="whitespace-nowrap">রেস্তোরাঁ ও মার্ট</span>
			</a>
			<a
				href="/?type=GROCERY_MART"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-emerald-600 hover:bg-emerald-50 dark:hover:bg-emerald-950/30 transition-colors flex items-center gap-1.5 {isMartActive ? 'text-emerald-600 font-bold bg-emerald-50/90 dark:bg-emerald-950/25' : ''}"
			>
				<Zap class="w-4 h-4 text-emerald-500 shrink-0" />
				<span class="whitespace-nowrap">টার্বো মার্ট <span class="hidden 2xl:inline">(১০ মি.)</span></span>
			</a>
			<a
				href="/cart"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-indigo-600 hover:bg-indigo-50 dark:hover:bg-indigo-950/30 transition-colors flex items-center gap-1.5"
			>
				<Package class="w-4 h-4 text-indigo-500 shrink-0" />
				<span class="whitespace-nowrap">পার্সেল</span>
			</a>
			<a
				href="/prime"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-amber-600 hover:bg-amber-50 dark:hover:bg-amber-950/30 transition-colors flex items-center gap-1.5 {isPrimeActive ? 'text-amber-600 font-bold bg-amber-50/90 dark:bg-amber-950/25' : ''}"
			>
				<Sparkles class="w-4 h-4 text-amber-500 shrink-0" />
				<span class="whitespace-nowrap">কাজী প্রাইম</span>
			</a>
		</nav>

		<!-- 3. Right: Action Controls (Responsive & uncluttered) -->
		<div class="flex items-center gap-1 sm:gap-1.5 shrink-0">
			<!-- Quick Search Button (Opens Search Modal Popup) -->
			<button
				type="button"
				onclick={() => searchModal.open()}
				title="অনুসন্ধান করুন"
				class="inline-flex items-center justify-center h-8.5 w-8.5 sm:h-9 sm:w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors shrink-0 cursor-pointer"
				aria-label="অনুসন্ধান করুন"
			>
				<Search class="w-4 h-4 text-slate-500 dark:text-slate-400" />
			</button>

			<!-- Support Link (Desktop: lg+) -->
			<a
				href="/support"
				title="সাপোর্ট ও সাহায্য"
				class="hidden lg:inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<Headphones class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">সাপোর্ট</span>
			</a>

			<!-- My Orders Link (Desktop: lg+) -->
			<a
				href="/orders"
				title="আমার অর্ডারসমূহ"
				class="hidden lg:inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<Receipt class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">আমার অর্ডার</span>
			</a>

			<!-- Profile Link (Desktop: lg+) -->
			<a
				href="/profile"
				title="কাস্টমার প্রোফাইল"
				class="hidden lg:inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<User class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">
					{auth.isLoggedIn ? (auth.user?.full_name?.split(' ')[0] || 'প্রোফাইল') : 'প্রোফাইল'}
				</span>
			</a>

			<!-- Super / Universal Access Quick Switcher (Desktop) -->
			{#if auth.isSuperUser}
				<div class="hidden xl:inline-flex items-center gap-1 px-2 py-1 rounded-xl bg-violet-50 dark:bg-violet-950/40 border border-violet-200 dark:border-violet-800/60 shadow-2xs">
					<span class="text-[10px] font-black text-violet-700 dark:text-violet-300">অ্যাক্সেস:</span>
					<a href="/admin" class="px-2 py-0.5 rounded-lg text-[11px] font-bold text-violet-700 dark:text-violet-300 hover:bg-violet-200/60 dark:hover:bg-violet-900/60 transition-colors">🛡️ অ্যাডমিন</a>
					<a href="/merchant" class="px-2 py-0.5 rounded-lg text-[11px] font-bold text-amber-700 dark:text-amber-300 hover:bg-amber-100 dark:hover:bg-amber-950/60 transition-colors">🍽️ মার্চেন্ট</a>
					<a href="/rider" class="px-2 py-0.5 rounded-lg text-[11px] font-bold text-emerald-700 dark:text-emerald-300 hover:bg-emerald-100 dark:hover:bg-emerald-950/60 transition-colors">🏍️ রাইডার</a>
				</div>
			{/if}

			<!-- Notification Bell (Always visible) -->
			<a
				href="/notifications"
				title="নোটিফিকেশন"
				class="relative inline-flex items-center justify-center h-8.5 w-8.5 sm:h-9 sm:w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors shrink-0"
			>
				<Bell class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				{#if notifications.unreadCount > 0}
					<span class="absolute -top-0.5 -right-0.5 w-4 h-4 rounded-full bg-rose-500 text-white text-[9px] font-bold flex items-center justify-center shadow-xs">
						{notifications.unreadCount > 9 ? '9+' : notifications.unreadCount}
					</span>
				{/if}
			</a>

			<!-- Theme Toggle (Always visible) -->
			<button
				type="button"
				onclick={() => theme.toggle()}
				title="থিম পরিবর্তন"
				class="inline-flex items-center justify-center h-8.5 w-8.5 sm:h-9 sm:w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors shrink-0 cursor-pointer"
			>
				{#if isDark}
					<Sun class="w-4 h-4 text-amber-400" />
				{:else}
					<Moon class="w-4 h-4 text-slate-500" />
				{/if}
			</button>

			<!-- Cart Button (Desktop: lg+ with counter badge) -->
			<a
				href="/cart"
				title="শপিং কার্ট"
				class="hidden lg:inline-flex relative items-center justify-center h-9 px-3 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-violet-50 dark:hover:bg-violet-900/30 hover:text-[#5B4DFF] text-slate-700 dark:text-slate-300 transition-colors gap-1.5 text-xs font-bold shrink-0 shadow-2xs"
			>
				<ShoppingBag class="w-4 h-4" />
				<span>কার্ট</span>
				{#if cart.totalCount > 0}
					<span class="w-4.5 h-4.5 rounded-full bg-[#5B4DFF] text-white text-[11px] font-bold flex items-center justify-center shadow-xs">
						{cart.totalCount}
					</span>
				{/if}
			</a>

			<!-- Mobile / Tablet Hamburger Menu Trigger (< lg) -->
			<button
				type="button"
				onclick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
				class="lg:hidden inline-flex items-center justify-center h-8.5 w-8.5 sm:h-9 sm:w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 hover:text-[#5B4DFF] transition-colors cursor-pointer shrink-0 ml-0.5"
				aria-label="Toggle navigation menu"
			>
				{#if isMobileMenuOpen}
					<X class="w-5 h-5" />
				{:else}
					<Menu class="w-5 h-5" />
				{/if}
			</button>
		</div>
	</div>
</header>

<!-- 2. Smooth Slide-Over Sidebar Drawer (< lg) -->
{#if isMobileMenuOpen}
	<!-- Backdrop with smooth fade -->
	<div
		class="lg:hidden fixed inset-0 z-50 bg-slate-950/60 backdrop-blur-xs transition-opacity duration-300 animate-in fade-in"
		onclick={closeMobileMenu}
		aria-hidden="true"
	></div>

	<!-- Drawer panel sliding in from right -->
	<aside
		class="lg:hidden fixed top-0 bottom-0 right-0 z-50 w-80 max-w-[85vw] bg-white dark:bg-slate-900 shadow-2xl flex flex-col transition-transform duration-300 ease-out border-l border-slate-200/90 dark:border-slate-800 animate-in slide-in-from-right duration-300"
		aria-label="Mobile Navigation Drawer"
	>
		<!-- Drawer Header -->
		<div class="p-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3 shrink-0">
			<div class="flex items-center gap-2.5">
				<div class="w-9 h-9 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-xs">
					<Flame class="w-4 h-4" />
				</div>
				<div>
					<h3 class="text-sm font-extrabold text-slate-900 dark:text-white leading-tight">
						KAZI <span class="text-[#5B4DFF]">SUPERAPP</span>
					</h3>
					<p class="text-[10px] text-slate-400 dark:text-slate-500 font-semibold uppercase tracking-wider">
						ফুড, মার্ট ও পার্সেল
					</p>
				</div>
			</div>

			<button
				type="button"
				onclick={closeMobileMenu}
				class="w-8.5 h-8.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center transition-colors cursor-pointer"
				aria-label="Close menu"
			>
				<X class="w-5 h-5" />
			</button>
		</div>

		<!-- User Greeting / Profile Card -->
		<div class="p-4 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 shrink-0">
			{#if auth.isLoggedIn}
				<div class="flex items-center justify-between gap-3">
					<div class="flex items-center gap-3 min-w-0">
						<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white font-extrabold flex items-center justify-center text-sm shadow-xs shrink-0">
							{auth.user?.full_name?.charAt(0) || 'ক'}
						</div>
						<div class="min-w-0">
							<p class="text-sm font-bold text-slate-900 dark:text-white truncate">
								{auth.user?.full_name || 'সম্মানিত কাস্টমার'}
							</p>
							<p class="text-xs text-slate-500 dark:text-slate-400 truncate">
								{auth.user?.phone || ''}
							</p>
						</div>
					</div>
					<a
						href="/profile"
						onclick={closeMobileMenu}
						class="text-xs text-[#5B4DFF] dark:text-indigo-400 font-bold hover:underline shrink-0 px-2 py-1 rounded-lg bg-violet-50 dark:bg-violet-950/50"
					>
						প্রোফাইল
					</a>
				</div>

				{#if auth.isSuperUser}
					<div class="mt-3 pt-3 border-t border-slate-200/80 dark:border-slate-700/80">
						<p class="text-[10px] font-black uppercase tracking-wider text-violet-600 dark:text-violet-400 mb-2 flex items-center gap-1">
							<ShieldCheck class="w-3.5 h-3.5" /> ইউনিভার্সাল মাস্টার অ্যাক্সেস
						</p>
						<div class="grid grid-cols-3 gap-1.5">
							<a
								href="/admin"
								onclick={closeMobileMenu}
								class="px-2 py-1.5 rounded-xl bg-violet-100/80 dark:bg-violet-950/60 hover:bg-violet-200 text-violet-900 dark:text-violet-200 text-center text-[11px] font-bold transition-all border border-violet-200 dark:border-violet-800"
							>
								🛡️ অ্যাডমিন
							</a>
							<a
								href="/merchant"
								onclick={closeMobileMenu}
								class="px-2 py-1.5 rounded-xl bg-amber-100/80 dark:bg-amber-950/60 hover:bg-amber-200 text-amber-900 dark:text-amber-200 text-center text-[11px] font-bold transition-all border border-amber-200 dark:border-amber-800"
							>
								🍽️ মার্চেন্ট
							</a>
							<a
								href="/rider"
								onclick={closeMobileMenu}
								class="px-2 py-1.5 rounded-xl bg-emerald-100/80 dark:bg-emerald-950/60 hover:bg-emerald-200 text-emerald-900 dark:text-emerald-200 text-center text-[11px] font-bold transition-all border border-emerald-200 dark:border-emerald-800"
							>
								🏍️ রাইডার
							</a>
						</div>
					</div>
				{/if}
			{:else}
				<div class="flex items-center justify-between gap-3">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">স্বাগতম কাজী সুপারঅ্যাপে!</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">অর্ডার করতে লগইন করুন</p>
					</div>
					<a
						href="/auth/login"
						onclick={closeMobileMenu}
						class="text-xs font-bold px-3 py-1.5 rounded-xl bg-[#5B4DFF] text-white hover:bg-[#4838F5] transition-colors shadow-xs"
					>
						লগইন
					</a>
				</div>
			{/if}
		</div>

		<!-- Scrollable Menu Content -->
		<div class="flex-1 overflow-y-auto px-4 py-3 space-y-4 custom-scrollbar">
			<!-- Delivery Location Selector Card in Drawer -->
			<button
				type="button"
				onclick={() => {
					closeMobileMenu();
					showLocationModal = true;
				}}
				class="w-full p-2.5 rounded-2xl bg-slate-100/80 dark:bg-slate-800/60 hover:bg-slate-200/60 dark:hover:bg-slate-700/60 border border-slate-200/80 dark:border-slate-700/60 flex items-center justify-between gap-2.5 transition-colors text-left cursor-pointer"
			>
				<div class="flex items-center gap-2.5 min-w-0">
					<div class="w-7 h-7 rounded-lg bg-rose-100 dark:bg-rose-950/40 text-[#E21A70] flex items-center justify-center shrink-0">
						<MapPin class="w-4 h-4" />
					</div>
					<div class="min-w-0">
						<p class="text-[10px] text-slate-400 dark:text-slate-500 font-medium">ডেলিভারি ঠিকানা</p>
						<p class="text-xs font-bold text-slate-800 dark:text-slate-200 truncate">
							{userLocation.areaName || 'ধানমন্ডি'}
						</p>
					</div>
				</div>
				<span class="text-[10px] text-[#5B4DFF] font-bold shrink-0">পরিবর্তন</span>
			</button>

			<!-- 1. মূল সার্ভিসসমূহ -->
			<div class="space-y-1.5">
				<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
					সার্ভিসসমূহ
				</span>
				<div class="grid grid-cols-2 gap-1.5">
					<a
						href="/"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-violet-50 dark:hover:bg-violet-950/40 hover:text-[#5B4DFF] text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Store class="w-4 h-4 text-[#5B4DFF] shrink-0" />
						<span class="truncate">রেস্তোরাঁ ও মার্ট</span>
					</a>

					<a
						href="/?type=GROCERY_MART"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-emerald-50 dark:hover:bg-emerald-950/40 hover:text-emerald-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Zap class="w-4 h-4 text-emerald-500 shrink-0" />
						<span class="truncate">টার্বো মার্ট</span>
					</a>

					<a
						href="/cart"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-indigo-50 dark:hover:bg-indigo-950/40 hover:text-indigo-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Package class="w-4 h-4 text-indigo-500 shrink-0" />
						<span class="truncate">পার্সেল কুরিয়ার</span>
					</a>

					<a
						href="/prime"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-amber-50 dark:hover:bg-amber-950/40 hover:text-amber-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Sparkles class="w-4 h-4 text-amber-500 shrink-0" />
						<span class="truncate">কাজী প্রাইম</span>
					</a>
				</div>
			</div>

			<!-- 2. অন্যান্য ফিচারসমূহ -->
			<div class="space-y-1.5">
				<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
					অন্যান্য ফিচার
				</span>
				<div class="grid grid-cols-2 gap-1.5">
					<a
						href="/wallet"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-emerald-50 dark:hover:bg-emerald-950/40 hover:text-emerald-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Wallet class="w-4 h-4 text-emerald-500 shrink-0" />
						<span class="truncate">ওয়ালেট</span>
					</a>

					<a
						href="/loyalty"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-amber-50 dark:hover:bg-amber-950/40 hover:text-amber-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Trophy class="w-4 h-4 text-amber-500 shrink-0" />
						<span class="truncate">লয়ালটি পয়েন্ট</span>
					</a>

					<a
						href="/referrals"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-pink-50 dark:hover:bg-pink-950/40 hover:text-pink-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Gift class="w-4 h-4 text-pink-500 shrink-0" />
						<span class="truncate">রেফারেল বোনাস</span>
					</a>

					<a
						href="/groups"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/40 hover:bg-violet-50 dark:hover:bg-violet-950/40 hover:text-violet-600 text-xs font-bold text-slate-700 dark:text-slate-200 transition-colors"
					>
						<Users2 class="w-4 h-4 text-violet-500 shrink-0" />
						<span class="truncate">গ্রুপ অ্যাকাউন্ট</span>
					</a>
				</div>
			</div>

			<!-- 3. অ্যাকাউন্ট ও সহায়তা -->
			<div class="space-y-1">
				<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-1">
					সহায়তা ও তথ্য
				</span>
				<div class="space-y-1 pt-0.5">
					<a
						href="/orders"
						onclick={closeMobileMenu}
						class="flex items-center justify-between p-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800/60 text-xs font-semibold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<div class="flex items-center gap-2.5">
							<Receipt class="w-4 h-4 text-slate-400" />
							<span>আমার অর্ডারসমূহ</span>
						</div>
						<ArrowRight class="w-3.5 h-3.5 text-slate-400" />
					</a>

					<a
						href="/support"
						onclick={closeMobileMenu}
						class="flex items-center justify-between p-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800/60 text-xs font-semibold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<div class="flex items-center gap-2.5">
							<Headphones class="w-4 h-4 text-slate-400" />
							<span>২৪/৭ হেল্পলাইন ও সাপোর্ট</span>
						</div>
						<span class="text-[11px] font-bold text-[#5B4DFF]">১৬২১৬</span>
					</a>

					<a
						href="/notifications"
						onclick={closeMobileMenu}
						class="flex items-center justify-between p-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800/60 text-xs font-semibold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<div class="flex items-center gap-2.5">
							<Bell class="w-4 h-4 text-slate-400" />
							<span>নোটিফিকেশন সেন্টার</span>
						</div>
						{#if notifications.unreadCount > 0}
							<span class="px-1.5 py-0.5 rounded-full bg-rose-500 text-white text-[10px] font-bold">
								{notifications.unreadCount} টি নতুন
							</span>
						{/if}
					</a>
				</div>
			</div>
		</div>

		<!-- Drawer Footer: Theme Switcher & Actions -->
		<div class="p-3.5 border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 space-y-2 shrink-0">
			<!-- Theme Switcher Pill -->
			<button
				type="button"
				onclick={() => theme.toggle()}
				class="w-full flex items-center justify-between p-2 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700/80 text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer transition-colors shadow-2xs"
			>
				<div class="flex items-center gap-2">
					{#if isDark}
						<Sun class="w-4 h-4 text-amber-400" />
						<span>লাইট মোডে পরিবর্তন করুন</span>
					{:else}
						<Moon class="w-4 h-4 text-slate-500" />
						<span>ডার্ক মোডে পরিবর্তন করুন</span>
					{/if}
				</div>
				<span class="text-[10px] px-2 py-0.5 rounded-full {isDark ? 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300' : 'bg-slate-100 text-slate-600'}">
					{isDark ? 'ডার্ক মোড সক্রিয়' : 'লাইট মোড সক্রিয়'}
				</span>
			</button>

			{#if auth.isLoggedIn}
				<a
					href="/auth/logout"
					onclick={closeMobileMenu}
					class="w-full flex items-center justify-center gap-2 py-2 rounded-xl text-rose-600 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/30 text-xs font-bold transition-colors"
				>
					<span>অ্যাকাউন্ট থেকে লগআউট</span>
				</a>
			{/if}
		</div>
	</aside>
{/if}

<!-- 3. Mobile Sticky Bottom Navigation Bar (Foodpanda/Superapp style, < lg) -->
<nav
	class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-t border-slate-200/90 dark:border-slate-800 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-[max(0.4rem,env(safe-area-inset-bottom))] flex items-center justify-around select-none"
	aria-label="Mobile Navigation"
>
	<!-- Item 1: Home -->
	<a
		href="/"
		onclick={closeMobileMenu}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isHomeActive
			? 'text-[#5B4DFF]'
			: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
	>
		<Store class="w-5 h-5 {isHomeActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">হোম</span>
	</a>

	<!-- Item 2: Turbo Mart -->
	<a
		href="/?type=GROCERY_MART"
		onclick={closeMobileMenu}
		class="relative flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isMartActive
			? 'text-emerald-600 dark:text-emerald-400'
			: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
	>
		<Zap class="w-5 h-5 {isMartActive ? 'stroke-[2.5] text-emerald-500' : 'stroke-[1.8] text-emerald-500/80'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">টার্বো মার্ট</span>
	</a>

	<!-- Item 3: Cart with Live Count Badge -->
	<a
		href="/cart"
		onclick={closeMobileMenu}
		class="relative flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isCartActive
			? 'text-[#5B4DFF]'
			: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
	>
		<div class="relative">
			<ShoppingBag class="w-5 h-5 {isCartActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
			{#if cart.totalCount > 0}
				<span class="absolute -top-1.5 -right-2 min-w-[17px] h-[17px] px-1 rounded-full bg-[#5B4DFF] text-white text-[9px] font-black flex items-center justify-center ring-2 ring-white dark:ring-slate-900 shadow-xs animate-in zoom-in-50 duration-150">
					{cart.totalCount > 99 ? '99+' : cart.totalCount}
				</span>
			{/if}
		</div>
		<span class="text-[10px] font-bold mt-1 tracking-tight">কার্ট</span>
	</a>

	<!-- Item 4: Orders -->
	<a
		href="/orders"
		onclick={closeMobileMenu}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] {isOrdersActive
			? 'text-[#5B4DFF]'
			: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
	>
		<Receipt class="w-5 h-5 {isOrdersActive ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">অর্ডার</span>
	</a>

	<!-- Item 5: Menu (Triggers Sidebar Drawer) -->
	<button
		type="button"
		onclick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
		class="flex flex-col items-center justify-center py-1 px-2.5 rounded-xl transition-colors min-w-[56px] cursor-pointer {isMobileMenuOpen
			? 'text-[#5B4DFF]'
			: 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'}"
		aria-label="মেনু খুলুন"
	>
		<Menu class="w-5 h-5 {isMobileMenuOpen ? 'stroke-[2.5]' : 'stroke-[1.8]'}" />
		<span class="text-[10px] font-bold mt-1 tracking-tight">মেনু</span>
	</button>
</nav>

<!-- Location Modal Dialog -->
<LocationModal bind:isOpen={showLocationModal} />

<!-- Search Modal Dialog (Opens when top or bottom search is clicked) -->
<SearchModal
	bind:isOpen={searchModal.isOpen}
	bind:searchQuery={searchModal.searchQuery}
	restaurants={searchModal.restaurants}
	dishes={searchModal.dishes}
	onSelectKeyword={(kw) => searchModal.selectKeyword(kw)}
/>
