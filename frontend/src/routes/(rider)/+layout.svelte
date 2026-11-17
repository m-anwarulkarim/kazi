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
		Bike,
		MapPin,
		Power,
		DollarSign,
		User,
		LogOut,
		ShieldCheck,
		Compass,
		Star,
		Menu as MenuIcon,
		X,
		Bell,
		Navigation,
		CheckCircle2,
		Radio,
		Headphones,
		Globe,
		Flame
	} from 'lucide-svelte';
	import BottomLoader from '$lib/components/layout/bottom-loader.svelte';
	import type { LayoutProps } from './$types';

	import { auth } from '$lib/stores/auth.svelte';

	let { children }: LayoutProps = $props();

	let authChecked = $state(false);
	let isLoginPage = $derived(page.url.pathname === '/rider/login');

	$effect(() => {
		if (typeof window === 'undefined') return;
		if (isLoginPage) {
			if (auth.isLoggedIn && auth.isRider) {
				goto('/rider');
			}
			return;
		}
		if (!auth.isLoggedIn) {
			goto(`/rider/login?redirect=${encodeURIComponent(page.url.pathname)}`);
		} else if (!auth.isRider) {
			toast.error('রাইডার অ্যাক্সেস নেই');
			goto('/rider/login');
		} else {
			authChecked = true;
		}
	});

	interface RiderProfile {
		id: number;
		user_id: number;
		is_online: boolean;
		is_busy: boolean;
		vehicle_type: string;
		rating: number;
		total_deliveries: number;
	}

	let rider = $state<RiderProfile | null>(null);
	let isOnline = $state(true);
	let isTogglingDuty = $state(false);
	let mobileMenuOpen = $state(false);

	const NAV_ITEMS = [
		{
			title: 'চলমান ডেলিভারি (Active Runs)',
			href: '/rider',
			icon: Bike,
			badge: 'Live'
		},
		{
			title: 'উপার্জন ও হিসাব (Earnings)',
			href: '/rider/earnings',
			icon: DollarSign,
			badge: '৳৩২০'
		},
		{
			title: 'রাইডার প্রোফাইল (Profile)',
			href: '/rider/profile',
			icon: User,
			badge: '৪.৯'
		}
	];

	function isActive(href: string): boolean {
		if (href === '/rider') {
			return page.url.pathname === '/rider' || page.url.pathname === '/rider/';
		}
		return page.url.pathname.startsWith(href);
	}

	async function loadRiderProfile() {
		try {
			const res = await api.get<RiderProfile>('/logistics/riders/profile');
			if (res.success && res.data) {
				rider = res.data;
				isOnline = res.data.is_online;
			}
		} catch (e) {
			console.warn('Failed to load rider profile', e);
		}
	}

	async function toggleDutyShift() {
		try {
			isTogglingDuty = true;
			const nextState = !isOnline;
			const res = await api.post<{ is_online: boolean }>('/logistics/riders/duty', {
				is_online: nextState
			});

			if (res.success) {
				isOnline = nextState;
				if (isOnline) {
					toast.success('আপনি এখন অন-ডিউটি! নতুন অর্ডারের নোটিফিকেশন পাবেন');
				} else {
					toast.warning('আপনি এখন অফ-ডিউটি। নতুন ডেলিভারি পাওয়া স্থগিত রয়েছে');
				}
			} else {
				toast.error(res.error || 'শিফট স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে');
			}
		} catch (e) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			isTogglingDuty = false;
		}
	}

	function handleLogout() {
		localStorage.removeItem('access_token');
		toast.success('রাইডার পোর্টাল থেকে লগআউট সম্পন্ন হয়েছে');
		goto('/cart');
	}

	onMount(() => {
		loadRiderProfile();
	});
</script>

<svelte:head>
	<title>রাইডার এক্সপ্রেস অ্যাপ | KAZI SuperApp</title>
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
	<!-- Desktop Sidebar (Same dimensions & style as Admin Dashboard) -->
	<aside class="hidden lg:flex flex-col w-72 bg-white border-r border-slate-200/80 fixed inset-y-0 left-0 z-30 shadow-sm">
		<!-- Brand Header -->
		<div class="h-20 flex items-center justify-between px-6 border-b border-slate-100">
			<a href="/rider" class="flex items-center gap-3">
				<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25">
					<Bike class="w-5 h-5" />
				</div>
				<div class="flex flex-col">
					<span class="font-extrabold text-slate-900 tracking-tight text-base leading-tight">
						রাইডার <span class="text-[#5B4DFF]">এক্সপ্রেস</span>
					</span>
					<span class="text-[10px] text-slate-400 font-semibold uppercase tracking-wider">
						লজিস্টিকস পোর্টাল
					</span>
				</div>
			</a>
			<Badge class="{isOnline ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'} text-[10px] font-bold px-2 py-0.5">
				<span class="w-1.5 h-1.5 rounded-full {isOnline ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'} mr-1"></span>
				{isOnline ? 'অন-ডিউটি' : 'অফ-ডিউটি'}
			</Badge>
		</div>

		<!-- Navigation Items -->
		<div class="flex-1 overflow-y-auto px-4 py-6 space-y-1.5">
			<div class="px-3 pb-2 text-[11px] font-bold text-slate-400 uppercase tracking-wider">
				রাইডার অপারেশন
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
						<item.icon class="w-4 h-4 {active ? 'text-white' : 'text-slate-400'}" />
						<span>{item.title}</span>
					</div>
					{#if item.badge}
						<span
							class="text-[10px] px-2 py-0.5 rounded-full font-bold {active
								? 'bg-white/20 text-white'
								: 'bg-slate-100 text-slate-600'}"
						>
							{item.badge}
						</span>
					{/if}
				</a>
			{/each}

			<Separator class="my-4 bg-slate-100" />

			<!-- Shift Toggle Section in Sidebar -->
			<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2">
						<Power class="w-4 h-4 {isOnline ? 'text-emerald-500' : 'text-slate-400'}" />
						<span class="text-xs font-bold text-slate-800">শিফট ডিউটি মোড</span>
					</div>
					<Switch
						checked={isOnline}
						onCheckedChange={toggleDutyShift}
						disabled={isTogglingDuty}
					/>
				</div>
				<p class="text-[11px] text-slate-500 leading-snug">
					{isOnline ? 'আপনি নতুন ডেলিভারি অ্যাসাইনমেন্ট পাচ্ছেন।' : 'ডিউটি বন্ধ আছে। অর্ডার আসবে না।'}
				</p>
			</div>
		</div>

		<!-- Rider Profile Footer Card -->
		<div class="p-4 border-t border-slate-100 bg-white">
			<div class="flex items-center justify-between p-2 rounded-xl hover:bg-slate-50 transition-colors">
				<div class="flex items-center gap-2.5">
					<Avatar class="w-9 h-9 border border-slate-200">
						<AvatarFallback class="bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold text-xs">
							RK
						</AvatarFallback>
					</Avatar>
					<div class="flex flex-col text-left">
						<span class="text-xs font-bold text-slate-900 truncate max-w-[110px]">
							রাকিবুল হাসান
						</span>
						<div class="flex items-center gap-1 text-[10px] text-slate-500 font-medium">
							<span>মোটরসাইকেল</span>
							<span>•</span>
							<span class="text-amber-500 flex items-center font-bold">
								৪.৯ <Star class="w-2.5 h-2.5 fill-amber-500 ml-0.5 inline" />
							</span>
						</div>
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

	<!-- Mobile Sidebar Drawer -->
	{#if mobileMenuOpen}
		<div
			class="fixed inset-0 bg-slate-900/40 backdrop-blur-xs z-40 lg:hidden"
			onclick={() => (mobileMenuOpen = false)}
			role="button"
			tabindex="0"
			onkeydown={(e) => e.key === 'Escape' && (mobileMenuOpen = false)}
		></div>
		<div class="fixed inset-y-0 left-0 w-72 bg-white z-50 lg:hidden flex flex-col shadow-2xl animate-in slide-in-from-left duration-200">
			<!-- Mobile Brand Header -->
			<div class="h-20 flex items-center justify-between px-6 border-b border-slate-100">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white font-bold text-lg shadow-sm shadow-[#5B4DFF]/25">
						<Bike class="w-5 h-5" />
					</div>
					<div class="flex flex-col">
						<span class="font-extrabold text-slate-900 text-base leading-tight">
							রাইডার <span class="text-[#5B4DFF]">এক্সপ্রেস</span>
						</span>
						<span class="text-[10px] text-slate-400 font-semibold uppercase">লজিস্টিকস পোর্টাল</span>
					</div>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="w-8 h-8 rounded-lg text-slate-400"
					onclick={() => (mobileMenuOpen = false)}
				>
					<X class="w-4 h-4" />
				</Button>
			</div>

			<!-- Mobile Nav Items -->
			<div class="flex-1 overflow-y-auto px-4 py-6 space-y-1.5">
				{#each NAV_ITEMS as item}
					{@const active = isActive(item.href)}
					<a
						href={item.href}
						class="flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs transition-all {active
							? 'bg-[#5B4DFF] text-white font-bold shadow-md shadow-[#5B4DFF]/25'
							: 'text-slate-600 hover:text-slate-900 hover:bg-slate-50 font-medium'}"
						onclick={() => (mobileMenuOpen = false)}
					>
						<div class="flex items-center gap-3">
							<item.icon class="w-4 h-4 {active ? 'text-white' : 'text-slate-400'}" />
							<span>{item.title}</span>
						</div>
						{#if item.badge}
							<span
								class="text-[10px] px-2 py-0.5 rounded-full font-bold {active
									? 'bg-white/20 text-white'
									: 'bg-slate-100 text-slate-600'}"
							>
								{item.badge}
							</span>
						{/if}
					</a>
				{/each}

				<Separator class="my-4 bg-slate-100" />

				<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2">
							<Power class="w-4 h-4 {isOnline ? 'text-emerald-500' : 'text-slate-400'}" />
							<span class="text-xs font-bold text-slate-800">শিফট ডিউটি মোড</span>
						</div>
						<Switch
							checked={isOnline}
							onCheckedChange={toggleDutyShift}
							disabled={isTogglingDuty}
						/>
					</div>
				</div>
			</div>

			<!-- Mobile Profile Footer -->
			<div class="p-4 border-t border-slate-100 bg-white">
				<div class="flex items-center justify-between">
					<div class="flex items-center gap-2.5">
						<Avatar class="w-8 h-8 border border-slate-200">
							<AvatarFallback class="bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold text-xs">
								RK
							</AvatarFallback>
						</Avatar>
						<div class="flex flex-col text-left">
							<span class="text-xs font-bold text-slate-900">রাকিবুল হাসান</span>
							<span class="text-[10px] text-slate-500">মোটরসাইকেল • ৪.৯ রেটিং</span>
						</div>
					</div>
					<Button
						variant="ghost"
						size="icon"
						class="w-8 h-8 rounded-lg text-slate-400 hover:text-rose-600"
						onclick={handleLogout}
					>
						<LogOut class="w-4 h-4" />
					</Button>
				</div>
			</div>
		</div>
	{/if}

	<!-- Canvas Wrapper -->
	<div class="flex-1 lg:pl-72 flex flex-col min-h-screen">
		<!-- Mobile Top Header (Matching user mobile screenshot) -->
		<header class="lg:hidden h-14 bg-white border-b border-slate-200/80 sticky top-0 z-20 flex items-center justify-between px-4 shadow-2xs select-none">
			<!-- Left: Home Brand Logo with "RIDER" underneath -->
			<a href="/rider" class="flex flex-col items-center justify-center shrink-0 group">
				<div class="w-7 h-7 flex items-center justify-center text-slate-800 group-hover:text-[#5B4DFF] transition-colors">
					<svg class="w-6 h-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
						<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>
						<polyline points="9 22 9 12 15 12 15 22"/>
					</svg>
				</div>
				<span class="text-[7.5px] font-black tracking-widest text-[#5B4DFF] uppercase -mt-0.5">
					RIDER
				</span>
			</a>

			<!-- Right: Circular Quick Action Buttons for Rider -->
			<div class="flex items-center gap-2">
				<!-- Support button (purple circle) -->
				<button
					type="button"
					onclick={() => toast.info('রাইডার হেল্পলাইন ও সাপোর্ট: ১৬২১৬')}
					class="w-8 h-8 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-sm shadow-[#5B4DFF]/30 active:scale-95 transition-all"
					title="Support"
				>
					<Headphones class="w-4 h-4" />
				</button>

				<!-- Shift Duty Toggle Circle -->
				<button
					type="button"
					onclick={toggleDutyShift}
					class="w-8 h-8 rounded-full {isOnline ? 'bg-emerald-500 text-white shadow-xs shadow-emerald-500/30' : 'bg-slate-100/90 text-slate-500'} flex items-center justify-center active:scale-95 transition-all"
					title="Shift Duty"
				>
					<Power class="w-4 h-4 {isOnline ? 'animate-pulse' : ''}" />
				</button>

				<!-- GPS Status Circle -->
				<button
					type="button"
					onclick={() => toast.info('GPS রাডার সংকেত সক্রিয় (হাই প্রিসিশন ৩ মিটার)')}
					class="w-8 h-8 rounded-full bg-slate-100/90 text-slate-600 flex items-center justify-center active:scale-95 transition-all"
					title="GPS"
				>
					<Compass class="w-4 h-4 text-[#5B4DFF]" />
				</button>

				<!-- Rider Avatar -->
				<div class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-500 to-violet-600 flex items-center justify-center text-white font-black text-xs ring-2 ring-slate-100 overflow-hidden cursor-pointer active:scale-95 transition-all">
					RK
				</div>
			</div>
		</header>

		<!-- Desktop Top Sticky Navigation Bar -->
		<header class="hidden lg:flex h-20 bg-white/95 backdrop-blur-md border-b border-slate-200/80 sticky top-0 z-20 px-4 sm:px-8 items-center justify-between shadow-xs">
			<div class="flex items-center gap-3">
				<div class="flex flex-col">
					<div class="flex items-center gap-2">
						<h1 class="text-base sm:text-lg font-bold text-slate-900 tracking-tight">
							রাইডার এক্সপ্রেস
						</h1>
						<Badge class="{isOnline ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'} text-[11px] font-bold px-2 py-0.5">
							<span class="w-1.5 h-1.5 rounded-full {isOnline ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'} mr-1.5"></span>
							{isOnline ? 'অন-ডিউটি' : 'অফ-ডিউটি'}
						</Badge>
					</div>
					<span class="text-xs text-slate-400 hidden sm:block">
						রিয়েলটাইম জিপিএস ট্র্যাকিং ও এক্সপ্রেস ডেলিভারি হাব
					</span>
				</div>
			</div>

			<!-- Top Actions (Duty switch, GPS indicator, Refresh) -->
			<div class="flex items-center gap-3">
				<!-- GPS Signal Badge -->
				<div class="hidden sm:flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80 text-[11px] font-medium text-slate-600">
					<Compass class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>GPS সিগন্যাল: সক্রিয়</span>
				</div>

				<!-- Quick Shift Duty Toggle -->
				<div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-slate-50 border border-slate-200/80">
					<Power class="w-3.5 h-3.5 {isOnline ? 'text-emerald-500' : 'text-slate-400'}" />
					<span class="text-xs font-semibold text-slate-700 hidden sm:inline">ডিউটি</span>
					<Switch
						checked={isOnline}
						onCheckedChange={toggleDutyShift}
						disabled={isTogglingDuty}
					/>
				</div>

				<Button
					variant="ghost"
					size="icon"
					class="w-9 h-9 rounded-xl text-slate-500 hover:text-rose-600 hover:bg-rose-50"
					onclick={handleLogout}
					title="লগআউট"
				>
					<LogOut class="w-4 h-4" />
				</Button>
			</div>
		</header>

		<!-- Main Workspace Canvas with padding bottom on mobile -->
		<main class="flex-1 p-4 sm:p-6 lg:p-8 max-w-7xl w-full mx-auto pb-24 lg:pb-8">
			{@render children()}
		</main>

		<!-- Mobile Sticky Bottom Navigation Bar with Real-time Load Indicator -->
		<nav class="lg:hidden fixed bottom-0 inset-x-0 bg-white/98 backdrop-blur-md border-t border-slate-200/90 z-30 shadow-[0_-4px_20px_rgba(0,0,0,0.06)] px-2 pt-1.5 pb-0.5 flex flex-col select-none">
			<!-- 4 Main Navigation Items for Rider -->
			<div class="flex items-center justify-around">
				<!-- Item 1: Active Runs -->
				<a
					href="/rider"
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/rider')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<Bike class="w-5 h-5 {isActive('/rider') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Active Runs</span>
				</a>

				<!-- Item 2: Earnings -->
				<a
					href="/rider/earnings"
					class="relative flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/rider/earnings')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<DollarSign class="w-5 h-5 {isActive('/rider/earnings') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Earnings</span>
				</a>

				<!-- Item 3: Profile -->
				<a
					href="/rider/profile"
					class="flex flex-col items-center justify-center py-1 px-3 rounded-xl transition-all {isActive('/rider/profile')
						? 'text-[#5B4DFF]'
						: 'text-slate-500 hover:text-slate-800'}"
				>
					<User class="w-5 h-5 {isActive('/rider/profile') ? 'stroke-[2.5]' : 'stroke-[1.75]'}" />
					<span class="text-[10px] font-bold mt-1 tracking-tight">Profile</span>
				</a>

				<!-- Item 4: Menu / More -->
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
