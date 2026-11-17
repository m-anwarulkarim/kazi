<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBag,
		ArrowRight,
		Clock,
		MapPin,
		RotateCw,
		ArrowLeft,
		AlertCircle,
		UtensilsCrossed,
		User,
		Lock,
		Phone,
		Search,
		LogOut,
		CheckCircle2,
		Sparkles,
		Zap,
		PackageCheck,
		ExternalLink
	} from 'lucide-svelte';

	interface OrderItemAddon {
		id: string;
		addon_name: string;
		price: number;
	}

	interface OrderItem {
		id: string;
		item_name: string;
		quantity: number;
		unit_price: number;
		total_price: number;
		addons?: OrderItemAddon[];
	}

	interface Order {
		id: string;
		order_number: string;
		status: string;
		items_total: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		delivery_address: string;
		created_at: string;
		items?: OrderItem[];
	}

	let orders = $state<Order[]>([]);
	let loading = $state(false);
	let error = $state<string | null>(null);

	// Status Filter
	type StatusTab = 'ALL' | 'ACTIVE' | 'DELIVERED' | 'CANCELLED';
	let selectedTab = $state<StatusTab>('ALL');

	// Guest order track input
	let guestOrderInput = $state('');

	// Inline Login Form
	let loginPhone = $state('+8801733333333');
	let loginPassword = $state('Password@123');
	let isLoggingIn = $state(false);

	function getStatusBadge(status: string) {
		switch (status) {
			case 'PLACED':
				return { label: 'অর্ডার প্রাপ্ত', class: 'bg-amber-100 dark:bg-amber-900/30 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: 'কিচেনে গৃহীত', class: 'bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300 border-blue-200 dark:border-blue-800' };
			case 'PREPARING':
				return { label: 'রান্না চলছে', class: 'bg-purple-100 dark:bg-purple-900/30 text-purple-800 dark:text-purple-300 border-purple-200 dark:border-purple-800 animate-pulse' };
			case 'READY_FOR_PICKUP':
				return { label: 'পিকআপের জন্য তৈরি', class: 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-800 dark:text-indigo-300 border-indigo-200 dark:border-indigo-800' };
			case 'RIDER_ASSIGNED':
				return { label: 'রাইডার প্রস্তুত', class: 'bg-cyan-100 dark:bg-cyan-900/30 text-cyan-800 dark:text-cyan-300 border-cyan-200 dark:border-cyan-800' };
			case 'PICKED_UP':
				return { label: 'অন দ্য ওয়ে', class: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-800 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'DELIVERED':
				return { label: 'ডেলিভারি সম্পন্ন', class: 'bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 border-green-200 dark:border-green-800' };
			case 'CANCELLED':
				return { label: 'বাতিলকৃত', class: 'bg-rose-100 dark:bg-rose-900/30 text-rose-800 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
			default:
				return { label: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-800 border-slate-200 dark:border-slate-700' };
		}
	}

	async function fetchOrders(showToast = false) {
		if (!auth.isLoggedIn) {
			loading = false;
			return;
		}

		loading = true;
		error = null;
		try {
			const res = await api.get<Order[]>('/orders/customer');
			if (res.success && Array.isArray(res.data)) {
				orders = res.data.map((o) => ({ ...o, status: normalizeStatus(o.status) }));
				if (showToast) {
					toast.success('অর্ডার তালিকা রিফ্রেশ সম্পন্ন');
				}
			} else {
				// If 401 or unauthorized, clear session so login card displays nicely
				if (res.error?.toLowerCase().includes('unauthorized') || res.message?.toLowerCase().includes('authorization')) {
					auth.logout();
				} else {
					error = res.error || res.message || 'অর্ডার হিস্ট্রি লোড করা সম্ভব হয়নি';
				}
			}
		} catch (e) {
			error = 'সার্ভার যোগাযোগে সমস্যা হয়েছে';
		} finally {
			loading = false;
		}
	}

	async function handleLogin() {
		if (!loginPhone.trim() || !loginPassword.trim()) {
			toast.error('ফোন নম্বর ও পাসওয়ার্ড লিখুন');
			return;
		}

		isLoggingIn = true;
		try {
			const res = await auth.login(loginPhone.trim(), loginPassword.trim());
			if (res.success) {
				toast.success('সফলভাবে লগইন হয়েছে!');
				await fetchOrders();
			} else {
				toast.error(res.error || 'লগইন ব্যর্থ হয়েছে');
			}
		} catch (err: any) {
			toast.error(err.message || 'লগইন সার্ভার এরর');
		} finally {
			isLoggingIn = false;
		}
	}

	async function handleQuickDemoLogin() {
		loginPhone = '+8801733333333';
		loginPassword = 'Password@123';
		await handleLogin();
	}

	function handleLogout() {
		auth.logout();
		orders = [];
		toast.info('লগআউট সফল হয়েছে');
	}

	function handleTrackGuestOrder(e: SubmitEvent) {
		e.preventDefault();
		const trimmed = guestOrderInput.trim().replace(/^#/, '');
		if (!trimmed) {
			toast.error('দয়া করে অর্ডার নম্বর বা আইডি লিখুন');
			return;
		}
		goto(`/orders/track/${encodeURIComponent(trimmed)}`);
	}

	// Filtered orders list based on selectedTab
	const activeStatuses = ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'READY_FOR_PICKUP', 'RIDER_ASSIGNED', 'PICKED_UP'];
	
	const filteredOrders = $derived.by(() => {
		if (selectedTab === 'ACTIVE') {
			return orders.filter(o => activeStatuses.includes(o.status));
		}
		if (selectedTab === 'DELIVERED') {
			return orders.filter(o => o.status === 'DELIVERED');
		}
		if (selectedTab === 'CANCELLED') {
			return orders.filter(o => o.status === 'CANCELLED');
		}
		return orders;
	});

	const activeCount = $derived(orders.filter(o => activeStatuses.includes(o.status)).length);
	const deliveredCount = $derived(orders.filter(o => o.status === 'DELIVERED').length);
	const cancelledCount = $derived(orders.filter(o => o.status === 'CANCELLED').length);

	onMount(() => {
		if (auth.isLoggedIn) {
			fetchOrders();
		} else {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>আমার অর্ডারসমূহ | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-8 px-4 sm:px-6 lg:px-8">
	<div class="max-w-4xl mx-auto space-y-6">
		<!-- Header -->
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<ShoppingBag class="w-6 h-6 text-[#5B4DFF]" />
						<span>আমার অর্ডারসমূহ</span>
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">
						আপনার সাম্প্রতিক এবং অতীতের সকল অর্ডারের তালিকা ও লাইভ ট্র্যাকিং
					</p>
				</div>
			</div>

			{#if auth.isLoggedIn}
				<div class="flex items-center gap-2">
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5"
						onclick={() => fetchOrders(true)}
						disabled={loading}
					>
						<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
						<span class="text-xs hidden sm:inline">রিফ্রেশ</span>
					</Button>
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-9 gap-1.5"
						onclick={handleLogout}
					>
						<LogOut class="w-3.5 h-3.5" />
						<span class="text-xs hidden sm:inline">লগআউট</span>
					</Button>
				</div>
			{/if}
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
				<div class="flex flex-col items-center justify-center space-y-3">
					<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300">অর্ডার লোড হচ্ছে...</p>
				</div>
			</Card>
		{:else if !auth.isLoggedIn}
			<!-- UN-AUTHENTICATED STATE: Clean Customer Login & Guest Tracking -->
			<div class="grid grid-cols-1 md:grid-cols-12 gap-6">
				<!-- Customer Login Card (7 cols) -->
				<div class="md:col-span-7 bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 shadow-xs space-y-5">
					<div class="flex items-center gap-3">
						<div class="w-12 h-12 rounded-2xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center border border-violet-100 shadow-2xs shrink-0">
							<User class="w-6 h-6" />
						</div>
						<div>
							<h2 class="text-lg font-black text-slate-900 dark:text-white tracking-tight">আপনার অর্ডার দেখতে লগইন করুন</h2>
							<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500">মোবাইল নম্বর ও পাসওয়ার্ড দিয়ে আপনার অর্ডার হিস্টোরি দেখুন</p>
						</div>
					</div>

					<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4 pt-2">
						<div>
							<label for="order-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">ফোন নম্বর</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-phone"
									type="text"
									bind:value={loginPhone}
									placeholder="+8801XXXXXXXXX"
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
								/>
							</div>
						</div>

						<div>
							<label for="order-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">পাসওয়ার্ড</label>
							<div class="relative">
								<Lock class="w-4 h-4 text-slate-400 dark:text-slate-500 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-pass"
									type="password"
									bind:value={loginPassword}
									placeholder="পাসওয়ার্ড লিখুন"
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 focus:outline-none focus:ring-1 focus:ring-[#5B4DFF]"
								/>
							</div>
						</div>

						<Button
							type="submit"
							disabled={isLoggingIn}
							class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#5B4DFF]/25 gap-2"
						>
							{#if isLoggingIn}
								<RotateCw class="w-4 h-4 animate-spin" />
								<span>লগইন হচ্ছে...</span>
							{:else}
								<span>লগইন করে অর্ডার দেখুন</span>
								<ArrowRight class="w-4 h-4" />
							{/if}
						</Button>
					</form>

					<!-- Quick 1-Click Demo Login -->
					<div class="pt-2 border-t border-slate-100 dark:border-slate-800">
						<button
							type="button"
							onclick={handleQuickDemoLogin}
							disabled={isLoggingIn}
							class="w-full py-2.5 px-3 rounded-xl bg-violet-50 hover:bg-violet-100 border border-violet-200 text-[#5B4DFF] text-xs font-bold flex items-center justify-center gap-2 transition-colors cursor-pointer"
						>
							<Sparkles class="w-3.5 h-3.5" />
							<span>⚡ আসিফ আহমেদ হিসেবে দ্রুত ১-ক্লিকে লগইন (+8801733333333)</span>
						</button>
					</div>
				</div>

				<!-- Guest Order Tracker Card (5 cols) -->
				<div class="md:col-span-5 bg-gradient-to-br from-slate-900 to-indigo-950 text-white rounded-3xl p-6 sm:p-7 shadow-md flex flex-col justify-between space-y-6">
					<div class="space-y-3">
						<div class="w-10 h-10 rounded-xl bg-white/10 backdrop-blur-md flex items-center justify-center border border-white/10">
							<Search class="w-5 h-5 text-indigo-300" />
						</div>
						<div>
							<h3 class="text-base font-black tracking-tight">লগইন ছাড়াই অর্ডার ট্র্যাক করুন</h3>
							<p class="text-xs text-slate-300 mt-1">
								আপনার এসএমএস বা নোটিফিকেশনে পাওয়া অর্ডার নম্বর দিয়ে সরাসরি ডেলিভারির লাইভ অবস্থান দেখুন।
							</p>
						</div>
					</div>

					<form onsubmit={handleTrackGuestOrder} class="space-y-3">
						<div>
							<label for="guest-order-no" class="block text-[11px] font-semibold text-slate-300 mb-1">অর্ডার নম্বর বা আইডি</label>
							<input
								id="guest-order-no"
								type="text"
								bind:value={guestOrderInput}
								placeholder="যেমন: ORD-20261115-001 বা 1"
								class="w-full px-3.5 py-2.5 bg-white/10 border border-white/20 rounded-xl text-xs text-white placeholder-slate-400 focus:outline-none focus:ring-1 focus:ring-violet-400"
							/>
						</div>

						<Button
							type="submit"
							class="w-full bg-white dark:bg-slate-900 hover:bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white rounded-xl h-10 text-xs font-bold gap-1.5 shadow-sm"
						>
							<span>অর্ডার ট্র্যাক করুন</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</Button>
					</form>

					<div class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center gap-1.5 pt-2 border-t border-white/10">
						<PackageCheck class="w-4 h-4 text-emerald-400 shrink-0" />
						<span>রাইডারের লাইভ জিপিএস লোকেশন ও ডেলিভারি ওটিপি ট্র্যাক করুন</span>
					</div>
				</div>
			</div>
		{:else if error}
			<Card class="rounded-2xl border-rose-200 shadow-sm p-8 text-center bg-rose-50/50">
				<div class="flex flex-col items-center justify-center space-y-3">
					<AlertCircle class="w-10 h-10 text-rose-500" />
					<p class="text-base font-bold text-rose-800">{error}</p>
					<Button
						onclick={() => fetchOrders()}
						class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9 gap-1.5"
					>
						<RotateCw class="w-3.5 h-3.5" />
						<span>পুনরায় চেষ্টা করুন</span>
					</Button>
				</div>
			</Card>
		{:else}
			<!-- LOGGED IN USER EXPERIENCE -->

			<!-- Top Customer Info Strip -->
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex flex-wrap items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white font-black text-lg flex items-center justify-center shadow-xs">
						<span>{auth.user?.full_name?.charAt(0) || 'আ'}</span>
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-sm font-bold text-slate-900 dark:text-white">{auth.user?.full_name || 'আসিফ আহমেদ'}</span>
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] px-1.5 py-0">ভেরিফাইড কাস্টমার</Badge>
						</div>
						<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5 flex items-center gap-1">
							<Phone class="w-3 h-3 text-slate-400 dark:text-slate-500" />
							<span>{auth.user?.phone || '+8801733333333'}</span>
						</p>
					</div>
				</div>

				<div class="flex items-center gap-3">
					<div class="text-right">
						<span class="text-[11px] text-slate-400 dark:text-slate-500">অর্ডারের সংখ্যা</span>
						<p class="text-sm font-black text-[#5B4DFF]">{orders.length}টি অর্ডার</p>
					</div>
				</div>
			</div>

			<!-- Status Filter Tabs -->
			<div class="flex items-center gap-2 overflow-x-auto pb-1 text-xs font-semibold">
				<button
					type="button"
					onclick={() => (selectedTab = 'ALL')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ALL' ? 'bg-[#5B4DFF] text-white shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 dark:text-slate-500 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					সকল অর্ডার ({orders.length})
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'ACTIVE')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ACTIVE' ? 'bg-[#5B4DFF] text-white shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 dark:text-slate-500 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					চলমান অর্ডার ({activeCount})
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'DELIVERED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'DELIVERED' ? 'bg-[#5B4DFF] text-white shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 dark:text-slate-500 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					ডেলিভারি সম্পন্ন ({deliveredCount})
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'CANCELLED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'CANCELLED' ? 'bg-[#5B4DFF] text-white shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 dark:text-slate-500 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					বাতিলকৃত ({cancelledCount})
				</button>
			</div>

			{#if filteredOrders.length === 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
					<div class="flex flex-col items-center justify-center space-y-3">
						<ShoppingBag class="w-12 h-12 text-slate-300" />
						<p class="text-base font-bold text-slate-800">
							{selectedTab === 'ALL' ? 'এখনো কোনো অর্ডার করেননি' : 'এই ক্যাটাগরিতে কোনো অর্ডার পাওয়া যায়নি'}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 max-w-sm">
							আপনার পছন্দের রেস্তোরাঁ থেকে সুস্বাদু খাবার অথবা টার্বো মার্ট থেকে গ্রোসারি অর্ডার করুন।
						</p>
						<a href="/">
							<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9 mt-2">
								মেনু ব্রাউজ করুন
							</Button>
						</a>
					</div>
				</Card>
			{:else}
				<div class="space-y-4">
					{#each filteredOrders as ord}
						<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden hover:border-violet-300 transition-all">
							<div class="p-5 sm:p-6">
								<div class="flex flex-wrap items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
									<div>
										<div class="flex items-center gap-2">
											<span class="text-sm font-black text-slate-900 dark:text-white font-mono">#{ord.order_number}</span>
											<Badge class="{getStatusBadge(ord.status).class} text-[10px] px-2 py-0.5 font-bold">
												{getStatusBadge(ord.status).label}
											</Badge>
										</div>
										<p class="text-xs text-slate-400 dark:text-slate-500 mt-1 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{new Date(ord.created_at).toLocaleString('bn-BD')}</span>
										</p>
									</div>

									<div class="flex items-center gap-3">
										<div class="text-right">
											<span class="text-xs text-slate-400 dark:text-slate-500">সর্বমোট</span>
											<p class="text-base font-black text-[#5B4DFF] font-mono">৳{ord.grand_total}</p>
										</div>

										<a href="/orders/track/{ord.id}">
											<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9 gap-1.5 shadow-xs">
												<span>ট্র্যাক করুন</span>
												<ArrowRight class="w-3.5 h-3.5" />
											</Button>
										</a>
									</div>
								</div>

								<!-- Items snippet & Delivery Address -->
								<div class="pt-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
									<div class="space-y-1">
										{#if ord.items && ord.items.length > 0}
											{#each ord.items.slice(0, 2) as itm}
												<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
													<span class="w-1.5 h-1.5 rounded-full bg-violet-400"></span>
													<span class="font-medium">{itm.item_name}</span>
													<span class="text-slate-400 dark:text-slate-500">× {itm.quantity}</span>
												</p>
											{/each}
											{#if ord.items.length > 2}
												<p class="text-[11px] text-slate-400 dark:text-slate-500 italic">
													আরও {ord.items.length - 2}টি আইটেম...
												</p>
											{/if}
										{:else}
											<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 italic">অর্ডারের আইটেম বিস্তারিত</p>
										{/if}
									</div>

									<div class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 flex items-center gap-1">
										<MapPin class="w-3.5 h-3.5 text-[#E21A70] shrink-0" />
										<span class="truncate max-w-xs">{ord.delivery_address || 'ঢাকা, বাংলাদেশ'}</span>
									</div>
								</div>
							</div>
						</Card>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
</div>