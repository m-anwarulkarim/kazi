<script lang="ts">
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { notifications } from '$lib/stores/notification.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		ShoppingBag,
		MapPin,
		Search,
		ShieldCheck,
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
		Gift
	} from 'lucide-svelte';
	import { toggleMode, mode } from 'mode-watcher';

	const isDark = $derived(mode.current === 'dark');

	let showLocationModal = $state(false);
	let isMobileMenuOpen = $state(false);

	function closeMobileMenu() {
		isMobileMenuOpen = false;
	}
</script>

<header class="sticky top-0 z-40 w-full bg-white/95 dark:bg-slate-900/95 backdrop-blur-md border-b border-slate-200 dark:border-slate-700/80 shadow-2xs">
	<div class="max-w-7xl mx-auto px-3 sm:px-5 lg:px-8 h-16 sm:h-17 flex items-center justify-between gap-2 sm:gap-3">
		<!-- 1. Left: Brand & GPS Location -->
		<div class="flex items-center gap-2 sm:gap-3.5 shrink-0 min-w-0">
			<!-- Brand Logo -->
			<a href="/" class="flex items-center gap-2 sm:gap-2.5 group shrink-0" onclick={closeMobileMenu}>
				<div class="w-9 h-9 sm:w-10 sm:h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-black text-lg shadow-sm shadow-[#5B4DFF]/25 group-hover:scale-105 transition-transform shrink-0">
					<Flame class="w-4 h-4 sm:w-5 sm:h-5" />
				</div>
				<div class="flex flex-col">
					<span class="font-extrabold text-slate-900 dark:text-white tracking-tight text-xs sm:text-base leading-tight">
						KAZI <span class="text-[#5B4DFF]">SUPERAPP</span>
					</span>
					<span class="text-[9px] sm:text-[10px] text-slate-400 dark:text-slate-500 font-semibold uppercase tracking-wider hidden sm:block">
						ফুড, মার্ট ও পার্সেল
					</span>
				</div>
			</a>

			<!-- Location Selector Pill (Responsive size on all screens) -->
			<button
				type="button"
				onclick={() => (showLocationModal = true)}
				class="flex items-center gap-1 sm:gap-1.5 px-2 py-1.5 sm:px-3 sm:py-1.5 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 text-slate-700 dark:text-slate-300 text-xs font-bold transition-colors cursor-pointer border border-slate-200 dark:border-slate-700/70 shrink-0 max-w-[130px] xs:max-w-[160px] sm:max-w-[200px]"
				title="ডেলিভারি ঠিকানা পরিবর্তন করুন"
			>
				<MapPin class="w-3.5 h-3.5 text-[#E21A70] shrink-0" />
				<span class="truncate text-[11px] sm:text-xs">
					{userLocation.areaName || 'ধানমন্ডি'}<span class="hidden md:inline">, ঢাকা</span>
				</span>
				<ChevronDown class="w-3 h-3 text-slate-400 dark:text-slate-500 shrink-0" />
			</button>
		</div>

		<!-- 2. Center: Navigation Categories (Shown on xl+ with compact spacing so it never squeezes right items) -->
		<nav class="hidden xl:flex items-center gap-0.5 2xl:gap-1 text-xs font-semibold text-slate-600 shrink-0">
			<a
				href="/"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-[#5B4DFF] hover:bg-violet-50 dark:bg-violet-900/30 transition-colors flex items-center gap-1.5"
			>
				<Store class="w-4 h-4 text-[#5B4DFF] shrink-0" />
				<span class="whitespace-nowrap">রেস্তোরাঁ ও মার্ট</span>
			</a>
			<a
				href="/?type=GROCERY_MART"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-emerald-600 hover:bg-emerald-50 transition-colors flex items-center gap-1.5"
			>
				<Zap class="w-4 h-4 text-emerald-500 shrink-0" />
				<span class="whitespace-nowrap">টার্বো মার্ট <span class="hidden 2xl:inline">(১০ মি.)</span></span>
			</a>
			<a
				href="/cart"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-indigo-600 hover:bg-indigo-50 transition-colors flex items-center gap-1.5"
			>
				<Package class="w-4 h-4 text-indigo-500 shrink-0" />
				<span class="whitespace-nowrap">পার্সেল</span>
			</a>
			<a
				href="/prime"
				class="px-2.5 2xl:px-3 py-1.5 rounded-xl hover:text-amber-600 hover:bg-amber-50 transition-colors flex items-center gap-1.5"
			>
				<Sparkles class="w-4 h-4 text-amber-500 shrink-0" />
				<span class="whitespace-nowrap">কাজী প্রাইম</span>
			</a>
		</nav>

		<!-- 3. Right: Action Controls (Optimized button widths, labels only on wide screens) -->
		<div class="flex items-center gap-1 sm:gap-1.5 shrink-0">
			<!-- Support Link (Icon-only on laptop, text on 2xl) -->
			<a
				href="/support"
				title="সাপোর্ট ও সাহায্য"
				class="inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<Headphones class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">সাপোর্ট</span>
			</a>

			<!-- My Orders Link (Icon on laptop/tablet, text on 2xl) -->
			<a
				href="/orders"
				title="আমার অর্ডারসমূহ"
				class="inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<Receipt class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">আমার অর্ডার</span>
			</a>

			<!-- Profile Link -->
			<a
				href="/profile"
				title="কাস্টমার প্রোফাইল"
				class="inline-flex items-center justify-center h-9 w-9 2xl:w-auto 2xl:px-3 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors text-xs font-bold gap-1.5 shrink-0"
			>
				<User class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				<span class="hidden 2xl:inline">
					{auth.isLoggedIn ? (auth.user?.full_name?.split(' ')[0] || 'প্রোফাইল') : 'প্রোফাইল'}
				</span>
			</a>

			<!-- Notification Bell -->
			<a
				href="/notifications"
				title="নোটিফিকেশন"
				class="relative inline-flex items-center justify-center h-9 w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors shrink-0"
			>
				<Bell class="w-4 h-4 text-slate-500 dark:text-slate-400" />
				{#if notifications.unreadCount > 0}
					<span class="absolute -top-0.5 -right-0.5 w-4 h-4 rounded-full bg-rose-500 text-white text-[9px] font-bold flex items-center justify-center shadow-xs">
						{notifications.unreadCount > 9 ? '9+' : notifications.unreadCount}
					</span>
				{/if}
			</a>

			<!-- Theme Toggle -->
			<button
				type="button"
				onclick={() => toggleMode()}
				title="থিম পরিবর্তন"
				class="inline-flex items-center justify-center h-9 w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:bg-violet-50 dark:hover:bg-violet-900/30 transition-colors shrink-0 cursor-pointer"
			>
				{#if isDark}
					<Sun class="w-4 h-4 text-amber-400" />
				{:else}
					<Moon class="w-4 h-4 text-slate-500" />
				{/if}
			</button>

			<!-- Cart Button (Always visible, counter badge, text on sm+) -->
			<a
				href="/cart"
				title="শপিং কার্ট"
				class="relative inline-flex items-center justify-center h-9 px-2.5 sm:px-3 rounded-xl bg-slate-100 dark:bg-slate-800 hover:bg-violet-50 dark:bg-violet-900/30 hover:text-[#5B4DFF] text-slate-700 dark:text-slate-300 transition-colors gap-1.5 text-xs font-bold shrink-0 shadow-2xs"
			>
				<ShoppingBag class="w-4 h-4" />
				<span class="hidden sm:inline">কার্ট</span>
				{#if cart.totalCount > 0}
					<span class="w-4 h-4 sm:w-4.5 sm:h-4.5 rounded-full bg-[#5B4DFF] text-white text-[10px] sm:text-[11px] font-bold flex items-center justify-center shadow-xs">
						{cart.totalCount}
					</span>
				{/if}
			</a>

			<!-- Admin Portal Link (Hidden on smaller screens, sleek button on lg+) -->
			<a
				href="/admin"
				class="hidden lg:inline-flex text-xs font-bold px-2.5 py-2 rounded-xl bg-[#0F172A] text-white hover:bg-slate-800 transition-colors shadow-xs shrink-0"
			>
				এডমিন
			</a>

			<!-- Mobile / Tablet Hamburger Menu Toggle (< xl) -->
			<button
				type="button"
				onclick={() => (isMobileMenuOpen = !isMobileMenuOpen)}
				class="xl:hidden inline-flex items-center justify-center h-9 w-9 rounded-xl text-slate-700 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 dark:bg-slate-800 hover:text-[#5B4DFF] transition-colors cursor-pointer shrink-0 ml-0.5"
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

	<!-- 4. Mobile / Tablet Dropdown Menu (< xl) -->
	{#if isMobileMenuOpen}
		<div class="xl:hidden bg-white dark:bg-slate-900 border-b border-slate-200 dark:border-slate-700/90 shadow-xl px-4 py-4 space-y-3 animate-in fade-in slide-in-from-top-2 duration-200">
			<!-- User info & quick greeting -->
			{#if auth.isLoggedIn}
				<div class="p-3 bg-violet-50 dark:bg-violet-900/30 rounded-2xl border border-violet-100 dark:border-violet-800 flex items-center justify-between">
					<div class="flex items-center gap-2.5">
						<div class="w-9 h-9 rounded-xl bg-[#5B4DFF] text-white font-bold flex items-center justify-center text-sm shadow-xs">
							{auth.user?.full_name?.charAt(0) || 'আ'}
						</div>
						<div>
							<p class="text-xs font-bold text-slate-900 dark:text-white">{auth.user?.full_name || 'কাস্টমার'}</p>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500">{auth.user?.phone || ''}</p>
						</div>
					</div>
					<a href="/profile" onclick={closeMobileMenu} class="text-[11px] text-[#5B4DFF] font-bold hover:underline">
						প্রোফাইল
					</a>
				</div>
			{/if}

			<!-- Categories List -->
			<div class="space-y-1">
				<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-2">সার্ভিসসমূহ</span>
				<div class="grid grid-cols-2 gap-1.5 pt-1">
					<a
						href="/"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-violet-50 dark:bg-violet-900/30 hover:text-[#5B4DFF] text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Store class="w-4 h-4 text-[#5B4DFF]" />
						<span>রেস্তোরাঁ ও মার্ট</span>
					</a>
					<a
						href="/?type=GROCERY_MART"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-emerald-50 hover:text-emerald-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Zap class="w-4 h-4 text-emerald-500" />
						<span>টার্বো মার্ট</span>
					</a>
					<a
						href="/cart"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-indigo-50 hover:text-indigo-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Package class="w-4 h-4 text-indigo-500" />
						<span>পার্সেল কুরিয়ার</span>
					</a>
					<a
						href="/prime"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-amber-50 hover:text-amber-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Sparkles class="w-4 h-4 text-amber-500" />
						<span>কাজী প্রাইম</span>
					</a>
				</div>
			</div>

			<!-- Feature Links -->
			<div class="space-y-1">
				<span class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase tracking-wider px-2">আরও ফিচার</span>
				<div class="grid grid-cols-2 gap-1.5 pt-1">
					<a
						href="/wallet"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-emerald-50 hover:text-emerald-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Wallet class="w-4 h-4 text-emerald-500" />
						<span>ওয়ালেট</span>
					</a>
					<a
						href="/loyalty"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-amber-50 hover:text-amber-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Trophy class="w-4 h-4 text-amber-500" />
						<span>লয়ালটি পয়েন্ট</span>
					</a>
					<a
						href="/referrals"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-pink-50 hover:text-pink-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Gift class="w-4 h-4 text-pink-500" />
						<span>রেফারেল</span>
					</a>
					<a
						href="/groups"
						onclick={closeMobileMenu}
						class="flex items-center gap-2 p-2.5 rounded-xl bg-slate-50 hover:bg-violet-50 hover:text-violet-700 text-xs font-bold text-slate-700 dark:text-slate-300 transition-colors"
					>
						<Users2 class="w-4 h-4 text-violet-500" />
						<span>গ্রুপ অ্যাকাউন্ট</span>
					</a>
				</div>
			</div>

			<!-- Quick Links Divider -->
			<div class="pt-2 border-t border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2 text-xs">
				<a
					href="/orders"
					onclick={closeMobileMenu}
					class="flex items-center gap-1.5 text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] font-bold p-1.5"
				>
					<Receipt class="w-4 h-4 text-slate-500 dark:text-slate-400" />
					<span>আমার অর্ডারসমূহ</span>
				</a>
				<a
					href="/support"
					onclick={closeMobileMenu}
					class="flex items-center gap-1.5 text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] font-bold p-1.5"
				>
					<Headphones class="w-4 h-4 text-slate-500 dark:text-slate-400" />
					<span>সাপোর্ট সেন্টার</span>
				</a>
				<button
					type="button"
					onclick={() => toggleMode()}
					class="flex items-center gap-1.5 text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] font-bold p-1.5 cursor-pointer"
				>
					{#if isDark}
						<Sun class="w-4 h-4 text-amber-400" />
						<span>লাইট মোড</span>
					{:else}
						<Moon class="w-4 h-4 text-slate-500" />
						<span>ডার্ক মোড</span>
					{/if}
				</button>
				<a
					href="/admin"
					onclick={closeMobileMenu}
					class="flex items-center gap-1.5 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white font-bold p-1.5"
				>
					<ShieldCheck class="w-4 h-4 text-[#0F172A] dark:text-white" />
					<span>এডমিন প্যানেল</span>
				</a>
			</div>
		</div>
	{/if}
</header>

<LocationModal bind:isOpen={showLocationModal} />