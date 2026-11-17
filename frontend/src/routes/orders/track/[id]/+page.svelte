<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { normalizeStatus } from '$lib/utils';
	import { ws } from '$lib/stores/ws.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		CheckCircle2,
		Clock,
		CookingPot,
		Bike,
		Home,
		ShieldCheck,
		KeyRound,
		PhoneCall,
		MapPin,
		RotateCw,
		ArrowLeft,
		Sparkles,
		AlertCircle,
		UtensilsCrossed,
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
		notes?: string;
		addons?: OrderItemAddon[];
	}

	interface StatusLog {
		id: string;
		new_status: string;
		notes: string;
		created_at: string;
	}

	interface OrderData {
		id: string;
		order_number: string;
		customer_id: string;
		restaurant_id?: string;
		rider_id?: string;
		zone_id: string;
		order_type: string;
		status: string;
		items_total: number;
		delivery_fee: number;
		platform_fee: number;
		coupon_code?: string;
		discount_amount: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		transaction_id?: string;
		delivery_otp: string;
		handover_pin?: string;
		delivery_address: string;
		delivery_notes?: string;
		prep_time_minutes: number;
		is_priority_delivery: boolean;
		created_at: string;
		items?: OrderItem[];
		status_logs?: StatusLog[];
	}

	interface RestaurantInfo {
		id: string;
		name: string;
		address_line?: string;
		avg_prep_time?: number;
	}

	let orderId = $derived(page.params.id);
	let order = $state<OrderData | null>(null);
	let restaurant = $state<RestaurantInfo | null>(null);
	let loading = $state(true);
	let refreshing = $state(false);
	let error = $state<string | null>(null);

	// Real-time tracking
	let pollInterval: ReturnType<typeof setInterval> | null = null;
	let riderLocation = $state<{ lat: number; lng: number } | null>(null);
	let unsubStatus: (() => void) | null = null;
	let unsubLocation: (() => void) | null = null;

	// Status progression logic
	const STATUS_STEPS = [
		{ key: 'PLACED', title: 'অর্ডার প্লেসড', desc: 'অর্ডার সফলভাবে সিস্টেমে রেকর্ড হয়েছে', icon: Clock },
		{ key: 'ACCEPTED_BY_RESTAURANT', title: 'অর্ডার গৃহীত', desc: 'রেস্তোরাঁ কিচেন অর্ডার গ্রহণ করেছে', icon: CookingPot },
		{ key: 'PREPARING', title: 'রান্না চলছে', desc: 'খাবার রান্না ও প্যাকেজিং হচ্ছে', icon: UtensilsCrossed },
		{ key: 'RIDER_ASSIGNED', title: 'রাইডার প্রস্তুত', desc: 'ডেলিভারি পার্টনার প্রস্তুত', icon: Bike },
		{ key: 'PICKED_UP', title: 'অন দ্য ওয়ে', desc: 'রাইডার আপনার ঠিকানার পথে', icon: Bike },
		{ key: 'DELIVERED', title: 'ডেলিভারি সম্পন্ন', desc: 'অর্ডার সফলভাবে পৌঁছে দেওয়া হয়েছে', icon: CheckCircle2 }
	];

	function getStepStatus(stepKey: string, currentStatus: string) {
		const orderFlow = ['PLACED', 'ACCEPTED_BY_RESTAURANT', 'PREPARING', 'RIDER_ASSIGNED', 'PICKED_UP', 'DELIVERED'];
		let currentIndex = orderFlow.indexOf(currentStatus);
		if (currentStatus === 'READY_FOR_PICKUP') currentIndex = 3;
		const stepIndex = orderFlow.indexOf(stepKey);

		if (currentStatus === 'CANCELLED') return 'cancelled';
		if (stepIndex < currentIndex) return 'completed';
		if (stepIndex === currentIndex) return 'current';
		return 'pending';
	}

	function getStatusBadge(status: string) {
		switch (status) {
			case 'PLACED':
				return { label: 'অর্ডার প্রাপ্ত', class: 'bg-amber-100 text-amber-800 border-amber-200' };
			case 'ACCEPTED_BY_RESTAURANT':
				return { label: 'কিচেনে গৃহীত', class: 'bg-blue-100 text-blue-800 border-blue-200' };
			case 'PREPARING':
				return { label: 'রান্না চলছে', class: 'bg-purple-100 text-purple-800 border-purple-200 animate-pulse' };
			case 'READY_FOR_PICKUP':
				return { label: 'পিকআপের জন্য তৈরি', class: 'bg-indigo-100 text-indigo-800 border-indigo-200' };
			case 'RIDER_ASSIGNED':
				return { label: 'রাইডার অ্যাসাইনড', class: 'bg-cyan-100 text-cyan-800 border-cyan-200' };
			case 'PICKED_UP':
				return { label: 'রাইডার রওনা দিয়েছে', class: 'bg-emerald-100 text-emerald-800 border-emerald-200 animate-bounce' };
			case 'DELIVERED':
				return { label: 'ডেলিভারি সম্পন্ন', class: 'bg-green-100 text-green-800 border-green-200' };
			case 'CANCELLED':
				return { label: 'বাতিলকৃত', class: 'bg-rose-100 text-rose-800 border-rose-200' };
			default:
				return { label: status, class: 'bg-slate-100 dark:bg-slate-800 text-slate-800 border-slate-200 dark:border-slate-700' };
		}
	}

	async function fetchOrderDetails(silent = false) {
		if (!silent) loading = true;
		error = null;
		try {
			const res = await api.get<OrderData>(`/orders/${orderId}`);
			if (res.success && res.data) {
				res.data.status = normalizeStatus(res.data.status);
				order = res.data;
				if (order.restaurant_id && !restaurant) {
					fetchRestaurant(order.restaurant_id);
				}
			} else {
				error = res.error || 'অর্ডারের বিবরণ লোড করা যায়নি';
			}
		} catch (e) {
			error = 'সার্ভার যোগাযোগে সমস্যা হয়েছে';
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	async function fetchRestaurant(restId: string) {
		try {
			const res = await api.get<RestaurantInfo>(`/restaurants/${restId}`);
			if (res.success && res.data) {
				restaurant = res.data;
			}
		} catch (e) {
			console.warn('Restaurant load error', e);
		}
	}

	function initWebSocket() {
		ws.connect(orderId);
		unsubStatus = ws.on('STATUS_CHANGE', (msg) => {
			const newStatus = msg.status ? normalizeStatus(msg.status) : '';
			if (order && newStatus) order.status = newStatus;
			fetchOrderDetails(true);
			if (newStatus) toast.info(`অর্ডার স্ট্যাটাস আপডেট: ${newStatus}`);
		});
		unsubLocation = ws.on('LOCATION_UPDATE', (msg) => {
			if (msg.driver_lat != null && msg.driver_lng != null) {
				riderLocation = { lat: msg.driver_lat, lng: msg.driver_lng };
			}
		});
	}

	onMount(() => {
		fetchOrderDetails();
		initWebSocket();
		pollInterval = setInterval(() => {
			if (!ws.connected) fetchOrderDetails(true);
		}, 30000);
	});

	onDestroy(() => {
		ws.disconnect();
		unsubStatus?.();
		unsubLocation?.();
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<svelte:head>
	<title>লাইভ অর্ডার ট্র্যাকিং | #{order?.order_number || orderId} | KAZI</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-8 px-4 sm:px-6 lg:px-8">
	<div class="max-w-4xl mx-auto space-y-6">
		<!-- Header Navigation -->
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<span>অর্ডার লাইভ ট্র্যাকিং</span>
						{#if order?.is_priority_delivery}
							<Badge class="bg-amber-500 text-white font-bold text-[10px] px-2 py-0.5 rounded-full flex items-center gap-1">
								<Sparkles class="w-3 h-3" />
								<span>টার্বো ডেলিভারি</span>
							</Badge>
						{/if}
					</h1>
					<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">
						রিয়েল-টাইম কিচেন আপডেট ও জিপিএস ট্র্যাকিং
					</p>
				</div>
			</div>

			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800 h-9 gap-1.5"
				onclick={() => {
					refreshing = true;
					fetchOrderDetails(true);
				}}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">রিফ্রেশ</span>
			</Button>
		</div>

		{#if loading}
			<Card class="rounded-2xl border-slate-200/80 shadow-sm p-12 text-center bg-white dark:bg-slate-900">
				<div class="flex flex-col items-center justify-center space-y-3">
					<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
					<p class="text-sm font-semibold text-slate-700 dark:text-slate-300">অর্ডারের লাইভ তথ্য সংগ্রহ করা হচ্ছে...</p>
					<p class="text-xs text-slate-400 dark:text-slate-500">অনুগ্রহ করে কিছুক্ষণ অপেক্ষা করুন</p>
				</div>
			</Card>
		{:else if error}
			<Card class="rounded-2xl border-rose-200 shadow-sm p-8 text-center bg-rose-50/50">
				<div class="flex flex-col items-center justify-center space-y-3">
					<AlertCircle class="w-10 h-10 text-rose-500" />
					<p class="text-base font-bold text-rose-800">{error}</p>
					<p class="text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500 max-w-md">
						অর্ডারের তথ্য পাওয়া যায়নি অথবা আপনি লগইন করেননি। কার্ট থেকে পুনরায় চেষ্টা করুন।
					</p>
					<div class="flex items-center gap-3 pt-2">
						<a href="/cart">
							<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9">
								কার্টে ফিরে যান
							</Button>
						</a>
						<a href="/">
							<Button variant="outline" class="rounded-xl text-xs h-9">
								হোম পেজ
							</Button>
						</a>
					</div>
				</div>
			</Card>
		{:else if order}
			<!-- Top Hero Order Status Card -->
			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<div class="bg-gradient-to-r from-violet-600 to-indigo-700 px-6 py-5 text-white">
					<div class="flex flex-wrap items-center justify-between gap-4">
						<div>
							<div class="flex items-center gap-2">
								<span class="text-xs font-semibold text-violet-200 uppercase tracking-wider">অর্ডার নাম্বার</span>
								<Badge class="bg-white/20 hover:bg-white/30 text-white font-mono text-xs border-0">
									#{order.order_number}
								</Badge>
							</div>
							<h2 class="text-xl sm:text-2xl font-black mt-1">
								{restaurant?.name || 'রেস্তোরাঁ খাবার প্রস্তুত করছে'}
							</h2>
							<p class="text-xs text-violet-100 flex items-center gap-1.5 mt-1">
								<MapPin class="w-3.5 h-3.5" />
								<span>{order.delivery_address}</span>
							</p>
						</div>

						<div class="text-right">
							<Badge class="{getStatusBadge(order.status).class} text-xs px-3 py-1 font-bold">
								{getStatusBadge(order.status).label}
							</Badge>
							<p class="text-xs text-violet-200 mt-2">
								আনুমানিক প্রস্তুতি: ~{order.prep_time_minutes || 25} মিনিট
							</p>
						</div>
					</div>
				</div>

				<!-- CUSTOMER DELIVERY OTP BANNER (CRITICAL SECURITY) -->
				<div class="p-6 bg-amber-50/70 border-b border-amber-200/80">
					<div class="flex flex-col sm:flex-row items-center justify-between gap-4">
						<div class="flex items-start gap-3.5">
							<div class="w-12 h-12 rounded-2xl bg-amber-500 text-white flex items-center justify-center shrink-0 shadow-md">
								<KeyRound class="w-6 h-6" />
							</div>
							<div>
								<div class="flex items-center gap-2">
									<h3 class="text-sm font-bold text-amber-950 uppercase tracking-wide">
										কাস্টমার ডেলিভারি সিকিউরিটি ওটিপি (OTP)
									</h3>
									<span class="px-2 py-0.5 text-[10px] font-bold bg-amber-200 text-amber-900 rounded-full">
										জরুরি
									</span>
								</div>
								<p class="text-xs text-amber-800 mt-1 max-w-lg">
									রাইডার মামা ডেলিভারি দিতে আপনার কাছে এলে এই ৪ ডিজিটের কোডটি জানাবেন। এটি যাচাই ছাড়া ডেলিভারি নিশ্চিত হবে না।
								</p>
							</div>
						</div>

						<!-- Big Glowing OTP Display -->
						<div class="flex items-center gap-2 bg-white dark:bg-slate-900 px-5 py-3 rounded-2xl border-2 border-amber-400 shadow-sm">
							<span class="text-xs font-semibold text-slate-500 dark:text-slate-400 dark:text-slate-500 uppercase">ওটিপি:</span>
							<span class="text-2xl sm:text-3xl font-black font-mono tracking-widest text-amber-600" data-testid="delivery-otp-display">
								{order.delivery_otp || '----'}
							</span>
						</div>
					</div>
				</div>

				<!-- Live Interactive Status Stepper -->
				<div class="p-6">
					<h3 class="text-xs font-bold text-slate-500 dark:text-slate-400 dark:text-slate-500 uppercase tracking-wider mb-6">
						ডেলিভারির লাইভ অগ্রগতি
					</h3>

					<div class="relative">
						<div class="grid grid-cols-2 md:grid-cols-6 gap-4">
							{#each STATUS_STEPS as step, index}
								{@const stepState = getStepStatus(step.key, order.status)}
								<div class="flex flex-col items-center text-center space-y-2 relative">
									<!-- Step Icon Circle -->
									<div
										class="w-12 h-12 rounded-2xl flex items-center justify-center transition-all duration-300 {
											stepState === 'completed'
												? 'bg-emerald-500 text-white shadow-md shadow-emerald-500/20'
												: stepState === 'current'
													? 'bg-[#5B4DFF] text-white shadow-lg shadow-violet-500/30 scale-105 ring-4 ring-violet-100'
													: 'bg-slate-100 dark:bg-slate-800 text-slate-400 dark:text-slate-500 border border-slate-200 dark:border-slate-700'
										}"
									>
										{#if stepState === 'completed'}
											<CheckCircle2 class="w-6 h-6" />
										{:else}
											<step.icon class="w-5 h-5 {stepState === 'current' ? 'animate-pulse' : ''}" />
										{/if}
									</div>

									<!-- Step Labels -->
									<div>
										<p
											class="text-xs font-bold {
												stepState === 'current'
													? 'text-[#5B4DFF]'
													: stepState === 'completed'
														? 'text-emerald-700'
														: 'text-slate-500 dark:text-slate-400 dark:text-slate-500'
											}"
										>
											{step.title}
										</p>
										<p class="text-[10px] text-slate-400 dark:text-slate-500 mt-0.5 leading-tight line-clamp-2">
											{step.desc}
										</p>
									</div>
								</div>
							{/each}
						</div>
					</div>
				</div>
			</Card>

			<!-- Live Map & Rider Visualizer Card -->
			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between">
						<div class="flex items-center gap-2">
							<MapPin class="w-4 h-4 text-[#5B4DFF]" />
							<span>ডেলিভারি রুট ও লাইভ ট্র্যাকিং</span>
						</div>
						<Badge variant="outline" class="text-xs text-emerald-700 border-emerald-300 bg-emerald-50">
							<span class="w-2 h-2 rounded-full bg-emerald-500 mr-1.5 animate-ping"></span>
							জিপিএস কানেক্টেড
						</Badge>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6">
					<!-- Simulated Interactive Visual Route -->
					<div class="relative w-full h-48 bg-slate-900 rounded-xl overflow-hidden flex items-center justify-between px-8 text-white">
						<!-- Background Grid Lines -->
						<div class="absolute inset-0 opacity-10 bg-[radial-gradient(#fff_1px,transparent_1px)] [background-size:16px_16px]"></div>

						<!-- Restaurant Point -->
						<div class="relative z-10 flex flex-col items-center">
							<div class="w-10 h-10 rounded-full bg-violet-600 border-2 border-white flex items-center justify-center shadow-lg">
								<UtensilsCrossed class="w-5 h-5 text-white" />
							</div>
							<span class="text-xs font-bold mt-2">{restaurant?.name || 'কাচ্চি ভাই'}</span>
							<span class="text-[10px] text-slate-400 dark:text-slate-500">পিকআপ পয়েন্ট</span>
						</div>

						<!-- Connecting Animated Route Line -->
						<div class="flex-1 mx-4 relative h-1 bg-slate-700 rounded-full overflow-hidden">
							<div class="absolute inset-0 bg-gradient-to-r from-violet-500 via-indigo-400 to-emerald-400 animate-pulse"></div>
							<!-- Moving Rider Marker -->
							<div
								class="absolute top-1/2 -translate-y-1/2 w-6 h-6 rounded-full bg-amber-400 border-2 border-slate-900 flex items-center justify-center shadow-md animate-[bounce_2s_infinite]"
								style="left: {order.status === 'DELIVERED' ? '95%' : order.status === 'PICKED_UP' ? '65%' : order.status === 'PREPARING' ? '30%' : '10%'}; transition: left 1s ease-in-out;"
							>
								<Bike class="w-3.5 h-3.5 text-slate-900 dark:text-white" />
							</div>
						</div>

						<!-- Customer Destination Point -->
						<div class="relative z-10 flex flex-col items-center">
							<div class="w-10 h-10 rounded-full bg-emerald-600 border-2 border-white flex items-center justify-center shadow-lg">
								<Home class="w-5 h-5 text-white" />
							</div>
							<span class="text-xs font-bold mt-2">আপনার ঠিকানা</span>
							<span class="text-[10px] text-slate-400 dark:text-slate-500">ধানমন্ডি, ঢাকা</span>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-4 pt-4 border-t border-slate-100 dark:border-slate-800">
						<div class="flex items-start gap-3">
							<div class="w-8 h-8 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center shrink-0">
								<MapPin class="w-4 h-4" />
							</div>
							<div>
								<p class="text-xs font-bold text-slate-800">ডেলিভারি ঠিকানা</p>
								<p class="text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500 mt-0.5">{order.delivery_address}</p>
								{#if order.delivery_notes}
									<p class="text-[11px] text-amber-700 italic mt-0.5">নির্দেশনা: "{order.delivery_notes}"</p>
								{/if}
							</div>
						</div>

						<div class="flex items-start gap-3">
							<div class="w-8 h-8 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
								<Bike class="w-4 h-4" />
							</div>
							<div>
								<p class="text-xs font-bold text-slate-800">ডেলিভারি পার্টনার</p>
								<p class="text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500 mt-0.5">
									{order.rider_id ? 'কাজী এক্সপ্রেস রাইডার (অ্যাসাইন করা হয়েছে)' : 'রাইডার খোঁজা হচ্ছে...'}
								</p>
								<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-0.5">যোগাযোগ: ০১৭২২২২২২২২</p>
							</div>
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Order Items & Invoice Breakdown Card -->
			<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
				<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
					<CardTitle class="text-base font-bold text-slate-900 dark:text-white flex items-center justify-between">
						<span>অর্ডার আইটেম ও বিল বিবরণ</span>
						<Badge variant="outline" class="text-xs font-mono">
							পেমেন্ট: {order.payment_method} ({order.payment_status})
						</Badge>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-0">
					<Table.Root>
						<Table.TableHeader>
							<Table.TableRow class="bg-slate-50/70 hover:bg-slate-50/70">
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300">আইটেম</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-center">পরিমাণ</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-right">মূল্য</Table.TableHead>
								<Table.TableHead class="text-xs font-bold text-slate-700 dark:text-slate-300 text-right">মোট</Table.TableHead>
							</Table.TableRow>
						</Table.TableHeader>
						<Table.TableBody>
							{#if order.items && order.items.length > 0}
								{#each order.items as item}
									<Table.TableRow>
										<Table.TableCell class="py-3.5">
											<p class="text-xs font-bold text-slate-900 dark:text-white">{item.item_name}</p>
											{#if item.notes}
												<p class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500 italic mt-0.5">"{item.notes}"</p>
											{/if}
											{#if item.addons && item.addons.length > 0}
												<div class="flex flex-wrap gap-1 mt-1">
													{#each item.addons as addon}
														<span class="text-[10px] bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 dark:text-slate-500 px-1.5 py-0.5 rounded">
															+ {addon.addon_name} (৳{addon.price})
														</span>
													{/each}
												</div>
											{/if}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-center font-mono py-3.5">
											{item.quantity}টি
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-mono py-3.5">
											৳{item.unit_price}
										</Table.TableCell>
										<Table.TableCell class="text-xs text-right font-bold font-mono py-3.5 text-slate-900 dark:text-white">
											৳{item.total_price}
										</Table.TableCell>
									</Table.TableRow>
								{/each}
							{:else}
								<Table.TableRow>
									<Table.TableCell colspan={4} class="text-center py-6 text-xs text-slate-400 dark:text-slate-500">
										কোনো আইটেমের তথ্য পাওয়া যায়নি
									</Table.TableCell>
								</Table.TableRow>
							{/if}
						</Table.TableBody>
					</Table.Root>

					<!-- Bill Summary Footer -->
					<div class="p-6 bg-slate-50/70 border-t border-slate-100 dark:border-slate-800 space-y-2">
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>আইটেম সাবটোটাল:</span>
							<span class="font-mono">৳{order.items_total}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>ডেলিভারি ফি:</span>
							<span class="font-mono">{order.delivery_fee === 0 ? 'ফ্রি' : `৳${order.delivery_fee}`}</span>
						</div>
						<div class="flex justify-between text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>প্ল্যাটফর্ম ফি:</span>
							<span class="font-mono">৳{order.platform_fee}</span>
						</div>
						{#if order.discount_amount > 0}
							<div class="flex justify-between text-xs text-emerald-600 font-bold">
								<span>কুপন ডিসকাউন্ট ({order.coupon_code}):</span>
								<span class="font-mono">-৳{order.discount_amount}</span>
							</div>
						{/if}
						<Separator class="my-2 bg-slate-200" />
						<div class="flex justify-between text-sm font-black text-slate-900 dark:text-white">
							<span>সর্বমোট বিল:</span>
							<span class="font-mono text-base text-[#5B4DFF]">৳{order.grand_total}</span>
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Status Audit Log Timeline Card -->
			{#if order.status_logs && order.status_logs.length > 0}
				<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white dark:bg-slate-900 overflow-hidden">
					<CardHeader class="pb-3 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<Clock class="w-4 h-4 text-slate-500 dark:text-slate-400 dark:text-slate-500" />
							<span>অর্ডার অ্যাক্টিভিটি টাইমলাইন</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6">
						<div class="space-y-4">
							{#each order.status_logs as log}
								<div class="flex items-start gap-3">
									<div class="w-2 h-2 rounded-full bg-[#5B4DFF] mt-1.5 shrink-0"></div>
									<div class="flex-1">
										<div class="flex items-center justify-between">
											<span class="text-xs font-bold text-slate-800">{log.new_status}</span>
											<span class="text-[10px] text-slate-400 dark:text-slate-500 font-mono">
												{new Date(log.created_at).toLocaleTimeString('bn-BD')}
											</span>
										</div>
										<p class="text-xs text-slate-600 dark:text-slate-400 dark:text-slate-500 mt-0.5">{log.notes}</p>
									</div>
								</div>
							{/each}
						</div>
					</CardContent>
				</Card>
			{/if}
		{/if}
	</div>
</div>
