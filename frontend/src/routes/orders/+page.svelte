<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { auth } from '$lib/stores/auth.svelte';
	import { cart } from '$lib/stores/cart.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
		User,
		Lock,
		Phone,
		Search,
		LogOut,
		Sparkles,
		PackageCheck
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

	type StatusTab = 'ALL' | 'ACTIVE' | 'DELIVERED' | 'CANCELLED';
	let selectedTab = $state<StatusTab>('ALL');

	let guestOrderInput = $state('');
	let loginPhone = $state('');
	let loginPassword = $state('');
	let isLoggingIn = $state(false);
	let reorderingId = $state<string | null>(null);

	async function handleReorder(ord: Order) {
		reorderingId = ord.id;
		try {
			const res = await api.post<{
				restaurant_id: string;
				merchant_name?: string;
				items?: Array<{ id: string; product_id?: string; item_name: string; quantity: number; unit_price: number }>;
			}>(`/orders/${ord.id}/reorder`, {});
			if (res.success && res.data && res.data.items && res.data.items.length > 0) {
				cart.clear();
				const restId = res.data.restaurant_id;
				const restName = res.data.merchant_name || (i18n.isBangla ? 'রেস্তোরাঁ' : 'Restaurant');
				for (const itm of res.data.items) {
					cart.addItem(
						restId,
						restName,
						{ id: itm.product_id || itm.id, name: itm.item_name, price: itm.unit_price },
						itm.quantity,
						[]
					);
				}
				toast.success(i18n.isBangla ? 'আগের অর্ডারের সব আইটেম কার্টে যোগ হয়েছে!' : 'All items from your previous order added to cart!');
				goto('/cart');
			} else {
				toast.error(i18n.isBangla ? 'এই অর্ডারের আইটেমগুলো কার্টে যোগ করা যায়নি' : 'Could not add items from this order to cart');
			}
		} catch {
			toast.error(i18n.isBangla ? 'রি-অর্ডার করতে সমস্যা হয়েছে' : 'Failed to reorder');
		} finally {
			reorderingId = null;
		}
	}

	function getStatusBadge(status: string) {
		const bn = i18n.isBangla;
		switch (status) {
			case 'PLACED':
				return { label: bn ? 'অর্ডার প্রাপ্ত' : 'Order Placed', class: 'bg-amber-100 dark:bg-amber-900/30 text-amber-800 dark:text-amber-300 border-amber-200 dark:border-amber-800' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: bn ? 'কিচেনে গৃহীত' : 'Accepted', class: 'bg-blue-100 dark:bg-blue-900/30 text-blue-800 dark:text-blue-300 border-blue-200 dark:border-blue-800' };
			case 'PREPARING':
				return { label: bn ? 'রান্না চলছে' : 'Preparing', class: 'bg-purple-100 dark:bg-purple-900/30 text-purple-800 dark:text-purple-300 border-purple-200 dark:border-purple-800 animate-pulse' };
			case 'READY_FOR_PICKUP':
				return { label: bn ? 'পিকআপের জন্য তৈরি' : 'Ready for Pickup', class: 'bg-indigo-100 dark:bg-indigo-900/30 text-indigo-800 dark:text-indigo-300 border-indigo-200 dark:border-indigo-800' };
			case 'RIDER_ASSIGNED':
				return { label: bn ? 'রাইডার প্রস্তুত' : 'Rider Assigned', class: 'bg-cyan-100 dark:bg-cyan-900/30 text-cyan-800 dark:text-cyan-300 border-cyan-200 dark:border-cyan-800' };
			case 'PICKED_UP':
				return { label: bn ? 'অন দ্য ওয়ে' : 'On the Way', class: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-800 dark:text-emerald-300 border-emerald-200 dark:border-emerald-800' };
			case 'DELIVERED':
				return { label: bn ? 'ডেলিভারি সম্পন্ন' : 'Delivered', class: 'bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 border-green-200 dark:border-green-800' };
			case 'CANCELLED':
				return { label: bn ? 'বাতিলকৃত' : 'Cancelled', class: 'bg-rose-100 dark:bg-rose-900/30 text-rose-800 dark:text-rose-300 border-rose-200 dark:border-rose-800' };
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
					toast.success(i18n.isBangla ? 'অর্ডার তালিকা রিফ্রেশ সম্পন্ন' : 'Orders refreshed');
				}
			} else {
				if (res.error?.toLowerCase().includes('unauthorized') || res.message?.toLowerCase().includes('authorization')) {
					auth.logout();
				} else {
					error = res.error || res.message || (i18n.isBangla ? 'অর্ডার হিস্ট্রি লোড করা সম্ভব হয়নি' : 'Failed to load order history');
				}
			}
		} catch {
			error = i18n.isBangla ? 'সার্ভার যোগাযোগে সমস্যা হয়েছে' : 'Server connection error';
		} finally {
			loading = false;
		}
	}

	async function handleLogin() {
		if (!loginPhone.trim() || !loginPassword.trim()) {
			toast.error(i18n.isBangla ? 'ফোন নম্বর ও পাসওয়ার্ড লিখুন' : 'Please enter your phone number and password');
			return;
		}

		isLoggingIn = true;
		try {
			const res = await auth.login(loginPhone.trim(), loginPassword.trim());
			if (res.success) {
				toast.success(i18n.isBangla ? 'সফলভাবে লগইন হয়েছে!' : 'Signed in successfully!');
				await fetchOrders();
			} else {
				toast.error(res.error || (i18n.isBangla ? 'লগইন ব্যর্থ হয়েছে' : 'Sign in failed'));
			}
		} catch (err: any) {
			toast.error(err.message || (i18n.isBangla ? 'লগইন সার্ভার এরর' : 'Sign in server error'));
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
		toast.info(i18n.isBangla ? 'লগআউট সফল হয়েছে' : 'Signed out successfully');
	}

	function handleTrackGuestOrder(e: SubmitEvent) {
		e.preventDefault();
		const trimmed = guestOrderInput.trim().replace(/^#/, '');
		if (!trimmed) {
			toast.error(i18n.isBangla ? 'দয়া করে অর্ডার নম্বর বা আইডি লিখুন' : 'Please enter an order number or ID');
			return;
		}
		goto(`/orders/track/${encodeURIComponent(trimmed)}`);
	}

	const activeStatuses = ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'READY_FOR_PICKUP', 'RIDER_ASSIGNED', 'PICKED_UP'];

	const filteredOrders = $derived.by(() => {
		if (selectedTab === 'ACTIVE') return orders.filter((o) => activeStatuses.includes(o.status));
		if (selectedTab === 'DELIVERED') return orders.filter((o) => o.status === 'DELIVERED');
		if (selectedTab === 'CANCELLED') return orders.filter((o) => o.status === 'CANCELLED');
		return orders;
	});

	const activeCount = $derived(orders.filter((o) => activeStatuses.includes(o.status)).length);
	const deliveredCount = $derived(orders.filter((o) => o.status === 'DELIVERED').length);
	const cancelledCount = $derived(orders.filter((o) => o.status === 'CANCELLED').length);

	onMount(() => {
		if (auth.isLoggedIn) {
			fetchOrders();
		} else {
			loading = false;
		}
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'আমার অর্ডারসমূহ' : 'My Orders'} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#04110D] dark:bg-slate-950 py-8 px-4 sm:px-6 lg:px-8">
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
						<ShoppingBag class="w-6 h-6 text-[#00EB79]" />
						<span>{i18n.isBangla ? 'আমার অর্ডারসমূহ' : 'My Orders'}</span>
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
						{i18n.isBangla ? 'আপনার সাম্প্রতিক এবং অতীতের সকল অর্ডারের তালিকা ও লাইভ ট্র্যাকিং' : 'View your active and past orders with live tracking'}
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
						<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#00EB79]' : ''}" />
						<span class="text-xs hidden sm:inline">{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}</span>
					</Button>
					<Button
						variant="outline"
						size="sm"
						class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 h-9 gap-1.5"
						onclick={handleLogout}
					>
						<LogOut class="w-3.5 h-3.5" />
						<span class="text-xs hidden sm:inline">{i18n.isBangla ? 'লগআউট' : 'Sign Out'}</span>
					</Button>
				</div>
			{/if}
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
				<div class="flex flex-col items-center justify-center space-y-3">
					<div class="w-10 h-10 border-4 border-[#00EB79] border-t-transparent rounded-full animate-spin"></div>
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300">
						{i18n.isBangla ? 'অর্ডার লোড হচ্ছে...' : 'Loading orders...'}
					</p>
				</div>
			</Card>
		{:else if !auth.isLoggedIn}
			<div class="grid grid-cols-1 md:grid-cols-12 gap-6">
				<div class="md:col-span-7 bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 shadow-xs space-y-5">
					<div class="flex items-center gap-3">
						<div class="w-12 h-12 rounded-2xl bg-violet-50 text-[#00EB79] flex items-center justify-center border border-violet-100 shadow-2xs shrink-0">
							<User class="w-6 h-6" />
						</div>
						<div>
							<h2 class="text-lg font-black text-slate-900 dark:text-white tracking-tight">
								{i18n.isBangla ? 'আপনার অর্ডার দেখতে লগইন করুন' : 'Sign in to view your orders'}
							</h2>
							<p class="text-xs text-slate-500 dark:text-slate-400">
								{i18n.isBangla ? 'মোবাইল নম্বর ও পাসওয়ার্ড দিয়ে আপনার অর্ডার হিস্টোরি দেখুন' : 'Enter your phone number and password to access order history'}
							</p>
						</div>
					</div>

					<form onsubmit={(e) => { e.preventDefault(); handleLogin(); }} class="space-y-4 pt-2">
						<div>
							<label for="order-phone" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								{i18n.isBangla ? 'ফোন নম্বর' : 'Phone Number'}
							</label>
							<div class="relative">
								<Phone class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-phone"
									type="text"
									bind:value={loginPhone}
									placeholder="+8801XXXXXXXXX"
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-1 focus:ring-[#00EB79]"
								/>
							</div>
						</div>

						<div>
							<label for="order-pass" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
								{i18n.isBangla ? 'পাসওয়ার্ড' : 'Password'}
							</label>
							<div class="relative">
								<Lock class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
								<input
									id="order-pass"
									type="password"
									bind:value={loginPassword}
									placeholder={i18n.isBangla ? 'পাসওয়ার্ড লিখুন' : 'Enter password'}
									class="w-full pl-9 pr-3 py-2.5 bg-slate-50 dark:bg-slate-800 border border-slate-200/80 rounded-xl text-xs sm:text-sm text-slate-800 dark:text-white focus:outline-none focus:ring-1 focus:ring-[#00EB79]"
								/>
							</div>
						</div>

						<Button
							type="submit"
							disabled={isLoggingIn}
							class="w-full bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl h-11 text-xs sm:text-sm font-bold shadow-md shadow-[#00EB79]/25 gap-2"
						>
							{#if isLoggingIn}
								<RotateCw class="w-4 h-4 animate-spin" />
								<span>{i18n.isBangla ? 'লগইন হচ্ছে...' : 'Signing in...'}</span>
							{:else}
								<span>{i18n.isBangla ? 'লগইন করে অর্ডার দেখুন' : 'Sign In & View Orders'}</span>
								<ArrowRight class="w-4 h-4" />
							{/if}
						</Button>
					</form>

					<div class="pt-2 border-t border-slate-100 dark:border-slate-800">
						<button
							type="button"
							onclick={handleQuickDemoLogin}
							disabled={isLoggingIn}
							class="w-full py-2.5 px-3 rounded-xl bg-violet-50 hover:bg-violet-100 border border-violet-200 text-[#00EB79] text-xs font-bold flex items-center justify-center gap-2 transition-colors cursor-pointer"
						>
							<Sparkles class="w-3.5 h-3.5" />
							<span>
								{i18n.isBangla
									? '⚡ আসিফ আহমেদ হিসেবে দ্রুত ১-ক্লিকে লগইন (+8801733333333)'
									: '⚡ 1-Click Demo Sign In as Asif Ahmed (+8801733333333)'}
							</span>
						</button>
					</div>
				</div>

				<div class="md:col-span-5 bg-gradient-to-br from-slate-900 to-indigo-950 text-white rounded-3xl p-6 sm:p-7 shadow-md flex flex-col justify-between space-y-6">
					<div class="space-y-3">
						<div class="w-10 h-10 rounded-xl bg-white/10 backdrop-blur-md flex items-center justify-center border border-white/10">
							<Search class="w-5 h-5 text-indigo-300" />
						</div>
						<div>
							<h3 class="text-base font-black tracking-tight">
								{i18n.isBangla ? 'লগইন ছাড়াই অর্ডার ট্র্যাক করুন' : 'Track Order Without Signing In'}
							</h3>
							<p class="text-xs text-slate-300 mt-1">
								{i18n.isBangla
									? 'আপনার এসএমএস বা নোটিফিকেশনে পাওয়া অর্ডার নম্বর দিয়ে সরাসরি ডেলিভারির লাইভ অবস্থান দেখুন।'
									: 'Enter your order number from SMS or notifications to track live delivery status.'}
							</p>
						</div>
					</div>

					<form onsubmit={handleTrackGuestOrder} class="space-y-3">
						<div>
							<label for="guest-order-no" class="block text-[11px] font-semibold text-slate-300 mb-1">
								{i18n.isBangla ? 'অর্ডার নম্বর বা আইডি' : 'Order Number or ID'}
							</label>
							<input
								id="guest-order-no"
								type="text"
								bind:value={guestOrderInput}
								placeholder={i18n.isBangla ? 'যেমন: ORD-20261115-001 বা 1' : 'e.g. ORD-20261115-001'}
								class="w-full px-3.5 py-2.5 bg-white/10 border border-white/20 rounded-xl text-xs text-white placeholder-slate-400 focus:outline-none focus:ring-1 focus:ring-violet-400"
							/>
						</div>

						<Button
							type="submit"
							class="w-full bg-white dark:bg-slate-900 hover:bg-slate-100 dark:bg-slate-800 text-slate-900 dark:text-white rounded-xl h-10 text-xs font-bold gap-1.5 shadow-sm"
						>
							<span>{i18n.isBangla ? 'অর্ডার ট্র্যাক করুন' : 'Track Order'}</span>
							<ArrowRight class="w-3.5 h-3.5" />
						</Button>
					</form>

					<div class="text-[11px] text-slate-400 flex items-center gap-1.5 pt-2 border-t border-white/10">
						<PackageCheck class="w-4 h-4 text-emerald-400 shrink-0" />
						<span>{i18n.isBangla ? 'রাইডারের লাইভ জিপিএস লোকেশন ও ডেলিভারি ওটিপি ট্র্যাক করুন' : 'Track live rider GPS location & delivery OTP'}</span>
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
						class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 gap-1.5"
					>
						<RotateCw class="w-3.5 h-3.5" />
						<span>{i18n.isBangla ? 'পুনরায় চেষ্টা করুন' : 'Try Again'}</span>
					</Button>
				</div>
			</Card>
		{:else}
			<div class="bg-white dark:bg-slate-900 rounded-2xl p-4 sm:p-5 border border-slate-200/80 shadow-xs flex flex-wrap items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-xl bg-gradient-to-br from-[#072B1F] to-[#0B3D2C] border border-[#00EB79]/20 text-white font-black text-lg flex items-center justify-center shadow-xs">
						<span>{auth.user?.full_name?.charAt(0) || 'A'}</span>
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-sm font-bold text-slate-900 dark:text-white">{auth.user?.full_name || 'Asif Ahmed'}</span>
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] px-1.5 py-0">
								{i18n.isBangla ? 'ভেরিফাইড কাস্টমার' : 'Verified Customer'}
							</Badge>
						</div>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-1">
							<Phone class="w-3 h-3 text-slate-400" />
							<span>{auth.user?.phone || '+8801733333333'}</span>
						</p>
					</div>
				</div>

				<div class="flex items-center gap-3">
					<div class="text-right">
						<span class="text-[11px] text-slate-400">{i18n.isBangla ? 'অর্ডারের সংখ্যা' : 'Total Orders'}</span>
						<p class="text-sm font-black text-[#00EB79]">
							{i18n.isBangla ? `${orders.length}টি অর্ডার` : `${orders.length} orders`}
						</p>
					</div>
				</div>
			</div>

			<div class="flex items-center gap-2 overflow-x-auto pb-1 text-xs font-semibold">
				<button
					type="button"
					onclick={() => (selectedTab = 'ALL')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ALL' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{i18n.isBangla ? `সকল অর্ডার (${orders.length})` : `All Orders (${orders.length})`}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'ACTIVE')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'ACTIVE' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{i18n.isBangla ? `চলমান অর্ডার (${activeCount})` : `Active (${activeCount})`}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'DELIVERED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'DELIVERED' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{i18n.isBangla ? `ডেলিভারি সম্পন্ন (${deliveredCount})` : `Delivered (${deliveredCount})`}
				</button>
				<button
					type="button"
					onclick={() => (selectedTab = 'CANCELLED')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer shrink-0 {selectedTab === 'CANCELLED' ? 'bg-[#00EB79] text-[#04110D] shadow-xs font-bold' : 'bg-white dark:bg-slate-900 border border-slate-200/80 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:bg-slate-800'}"
				>
					{i18n.isBangla ? `বাতিলকৃত (${cancelledCount})` : `Cancelled (${cancelledCount})`}
				</button>
			</div>

			{#if filteredOrders.length === 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
					<div class="flex flex-col items-center justify-center space-y-3">
						<ShoppingBag class="w-12 h-12 text-slate-300" />
						<p class="text-base font-bold text-slate-800 dark:text-white">
							{selectedTab === 'ALL'
								? (i18n.isBangla ? 'এখনো কোনো অর্ডার করেননি' : 'No orders yet')
								: (i18n.isBangla ? 'এই ক্যাটাগরিতে কোনো অর্ডার পাওয়া যায়নি' : 'No orders found in this category')}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400 max-w-sm">
							{i18n.isBangla
								? 'আপনার পছন্দের রেস্তোরাঁ থেকে সুস্বাদু খাবার অথবা টার্বো মার্ট থেকে গ্রোসারি অর্ডার করুন।'
								: 'Order delicious food from your favorite restaurants or groceries from Turbo Mart.'}
						</p>
						<a href="/">
							<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 mt-2">
								{i18n.isBangla ? 'মেনু ব্রাউজ করুন' : 'Browse Menu'}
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
										<p class="text-xs text-slate-400 mt-1 flex items-center gap-1">
											<Clock class="w-3 h-3" />
											<span>{new Date(ord.created_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}</span>
										</p>
									</div>

									<div class="flex items-center gap-3">
										<div class="text-right">
											<span class="text-xs text-slate-400">{i18n.isBangla ? 'সর্বমোট' : 'Total'}</span>
											<p class="text-base font-black text-[#00EB79] font-mono">৳{ord.grand_total}</p>
										</div>

										<Button
											variant="outline"
											size="sm"
											disabled={reorderingId === ord.id}
											onclick={() => handleReorder(ord)}
											class="rounded-xl text-xs h-9 border-violet-200 text-[#00EB79] hover:bg-violet-50 font-bold cursor-pointer"
										>
											<RotateCw class="w-3.5 h-3.5 mr-1 {reorderingId === ord.id ? 'animate-spin' : ''}" />
											{i18n.isBangla ? 'রি-অর্ডার' : 'Reorder'}
										</Button>

										<a href="/orders/track/{ord.id}">
											<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl text-xs h-9 gap-1.5 shadow-xs">
												<span>{i18n.isBangla ? 'ট্র্যাক করুন' : 'Track'}</span>
												<ArrowRight class="w-3.5 h-3.5" />
											</Button>
										</a>
									</div>
								</div>

								<div class="pt-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
									<div class="space-y-1">
										{#if ord.items && ord.items.length > 0}
											{#each ord.items.slice(0, 2) as itm}
												<p class="text-xs text-slate-700 dark:text-slate-300 flex items-center gap-1.5">
													<span class="w-1.5 h-1.5 rounded-full bg-violet-400"></span>
													<span class="font-medium">{itm.item_name}</span>
													<span class="text-slate-400">× {itm.quantity}</span>
												</p>
											{/each}
											{#if ord.items.length > 2}
												<p class="text-[11px] text-slate-400 italic">
													{i18n.isBangla ? `আরও ${ord.items.length - 2}টি আইটেম...` : `+${ord.items.length - 2} more items...`}
												</p>
											{/if}
										{:else}
											<p class="text-xs text-slate-500 italic">{i18n.isBangla ? 'অর্ডারের আইটেম বিস্তারিত' : 'Order item details'}</p>
										{/if}
									</div>

									<div class="text-xs text-slate-500 flex items-center gap-1">
										<MapPin class="w-3.5 h-3.5 text-[#00EB79] shrink-0" />
										<span class="truncate max-w-xs">{ord.delivery_address || 'Dhaka, Bangladesh'}</span>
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
