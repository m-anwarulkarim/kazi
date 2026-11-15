<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Separator } from '$lib/components/ui/separator/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		MapPin,
		Clock,
		KeyRound,
		ShieldCheck,
		PhoneCall,
		CheckCircle2,
		AlertCircle,
		RotateCw,
		UtensilsCrossed,
		DollarSign,
		ArrowRight,
		Package,
		Navigation,
		Store,
		Building2,
		Check,
		Star
	} from 'lucide-svelte';

	interface OrderItemAddon {
		id: number;
		addon_name: string;
		price: number;
	}

	interface OrderItem {
		id: number;
		item_name: string;
		quantity: number;
		unit_price: number;
		total_price: number;
		addons?: OrderItemAddon[];
	}

	interface Order {
		id: number;
		order_number: string;
		customer_id: number;
		restaurant_id: number;
		rider_id?: number;
		status: string;
		items_total: number;
		grand_total: number;
		payment_method: string;
		payment_status: string;
		handover_pin: string;
		delivery_otp: string;
		delivery_address: string;
		delivery_notes?: string;
		created_at: string;
		items?: OrderItem[];
	}

	let orders = $state<Order[]>([]);
	let loading = $state(true);
	let refreshing = $state(false);
	let pollInterval: ReturnType<typeof setInterval> | null = null;

	// Verification inputs
	let currentPin = $state('');
	let currentOtp = $state('');
	let verifyingHandover = $state(false);
	let verifyingDelivery = $state(false);

	// Active delivery is any order that is picked up, ready for pickup, or assigned TO THIS RIDER
	let activeOrder = $derived(
		orders.find((o) =>
			o.rider_id && ['RIDER_ASSIGNED', 'PICKED_UP', 'READY_FOR_PICKUP'].includes(o.status)
		)
	);

	let unassignedOrders = $derived(
		orders.filter((o) => !o.rider_id && ['READY_FOR_PICKUP', 'PREPARING'].includes(o.status))
	);

	async function fetchRiderOrders(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<Order[]>('/logistics/riders/orders');
			if (res.success && Array.isArray(res.data)) {
				orders = res.data;
			}
		} catch (e) {
			console.warn('Failed to load rider orders', e);
		} finally {
			if (!silent) loading = false;
			refreshing = false;
		}
	}

	async function acceptOrder(orderId: number) {
		try {
			const res = await api.post(`/logistics/riders/orders/${orderId}/accept`, {});
			if (res.success) {
				toast.success('ডেলিভারি টাস্ক সফলভাবে গ্রহণ করা হয়েছে!');
				await fetchRiderOrders(true);
			} else {
				toast.error(res.error || 'অর্ডার গ্রহণ ব্যর্থ হয়েছে');
			}
		} catch (e) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		}
	}

	async function submitHandoverVerification(orderId: number) {
		const pin = currentPin.trim();
		if (!pin || pin.length < 4) {
			toast.error('সঠিক ৪-ডিজিট হ্যান্ডওভার পিন লিখুন');
			return;
		}

		try {
			verifyingHandover = true;
			const res = await api.post('/logistics/orders/verify-handover', {
				order_id: orderId,
				pin: pin
			});

			if (res.success) {
				toast.success('কিচেন হ্যান্ডওভার সম্পন্ন! খাবার নিয়ে গ্রাহকের ঠিকানায় রওনা দিন');
				currentPin = '';
				await fetchRiderOrders(true);
			} else {
				toast.error(res.error || 'ভুল হ্যান্ডওভার পিন! কিচেন কর্মীদের পিন চেক করুন');
			}
		} catch (e) {
			toast.error('ভেরিফিকেশন সম্পন্ন করা সম্ভব হয়নি');
		} finally {
			verifyingHandover = false;
		}
	}

	async function submitDeliveryVerification(orderId: number) {
		const otp = currentOtp.trim();
		if (!otp || otp.length < 4) {
			toast.error('গ্রাহকের দেওয়া ৪-ডিজিট ওটিপি কোড লিখুন');
			return;
		}

		try {
			verifyingDelivery = true;
			const res = await api.post('/logistics/orders/verify-delivery', {
				order_id: orderId,
				otp: otp
			});

			if (res.success) {
				toast.success('অভিনন্দন! অর্ডার ডেলিভারি সফলভাবে সম্পন্ন হয়েছে');
				currentOtp = '';
				await fetchRiderOrders(true);
			} else {
				toast.error(res.error || 'ভুল ওটিপি কোড! গ্রাহকের স্ক্রিন থেকে ওটিপি চেক করুন');
			}
		} catch (e) {
			toast.error('ডেলিভারি কনফার্মেশন ব্যর্থ হয়েছে');
		} finally {
			verifyingDelivery = false;
		}
	}

	onMount(() => {
		fetchRiderOrders();
		pollInterval = setInterval(() => {
			fetchRiderOrders(true);
		}, 3000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

<div class="space-y-6 max-w-5xl">
	<!-- Daily Quick Stats Bar -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">আজকের ট্রিপ আয়</span>
			<div class="text-xl sm:text-2xl font-black text-slate-900 font-mono mt-1">৳৩২০.০০</div>
			<div class="text-[11px] font-medium text-emerald-600 mt-0.5 flex items-center gap-1">
				<CheckCircle2 class="w-3 h-3" />
				<span>৪টি সফল ডেলিভারি</span>
			</div>
		</div>

		<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">কাস্টমার বকশিশ (Tip)</span>
			<div class="text-xl sm:text-2xl font-black text-[#5B4DFF] font-mono mt-1">৳৫০.০০</div>
			<div class="text-[11px] text-slate-500 mt-0.5">১০০% রাইডারের অ্যাকাউন্টে</div>
		</div>

		<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">সার্ভিস রেটিং</span>
			<div class="text-xl sm:text-2xl font-black text-amber-500 font-mono mt-1 flex items-center gap-1">
				<span>৪.৯</span>
				<Star class="w-4 h-4 fill-amber-500" />
			</div>
			<div class="text-[11px] text-slate-500 mt-0.5">টপ পারফর্মার ব্যাজ</div>
		</div>

		<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col justify-between">
			<div>
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider block">লাইভ সিঙ্ক</span>
				<div class="text-xs font-semibold text-slate-700 mt-1">প্রতি ৩ সেকেন্ডে আপডেট</div>
			</div>
			<Button
				variant="outline"
				size="sm"
				class="h-8 rounded-xl border-slate-200 bg-slate-50 hover:bg-slate-100 text-slate-700 text-xs gap-1.5 mt-2"
				onclick={() => {
					refreshing = true;
					fetchRiderOrders(true);
				}}
				disabled={refreshing}
			>
				<RotateCw class="w-3.5 h-3.5 {refreshing ? 'animate-spin text-[#5B4DFF]' : 'text-slate-500'}" />
				<span>এখনই রিফ্রেশ করুন</span>
			</Button>
		</div>
	</div>

	<!-- ACTIVE DELIVERY TASK HERO CARD -->
	{#if activeOrder}
		{@const isPickedUp = activeOrder.status === 'PICKED_UP'}
		<div class="rounded-3xl border {isPickedUp ? 'border-emerald-300 bg-emerald-50/30' : 'border-amber-300 bg-amber-50/30'} p-6 space-y-5 shadow-sm transition-all">
			<!-- Task Status Bar -->
			<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b {isPickedUp ? 'border-emerald-200/80' : 'border-amber-200/80'}">
				<div class="flex items-center gap-2.5">
					<div class="w-3 h-3 rounded-full {isPickedUp ? 'bg-emerald-500' : 'bg-amber-500'} animate-ping"></div>
					<div>
						<h2 class="font-extrabold text-base text-slate-900">
							{isPickedUp ? 'অর্ডার অন দ্য ওয়ে (ডেলিভারি পর্যায়)' : 'খাবার সংগ্রহের পর্যায় (পিকআপ)'}
						</h2>
						<span class="text-xs text-slate-500">
							{isPickedUp ? 'খাবার পিকআপ সম্পন্ন। কাস্টমারের গন্তব্যে পৌঁছান' : 'রেস্তোরাঁর কিচেন কাউন্টার থেকে পার্সেল সংগ্রহ করুন'}
						</span>
					</div>
				</div>
				<Badge class="font-mono text-xs font-bold bg-white text-slate-800 border-slate-200 px-3 py-1 shadow-2xs self-start sm:self-auto">
					অর্ডার #{activeOrder.order_number}
				</Badge>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<!-- Step A: Restaurant Pickup Location -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 font-bold text-slate-900 text-xs">
							<div class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
								<UtensilsCrossed class="w-4 h-4" />
							</div>
							<span>পিকআপ: কাচ্চি ভাই - ধানমন্ডি</span>
						</div>
						{#if !isPickedUp}
							<Badge class="bg-amber-100 text-amber-800 border-amber-200 text-[10px] font-bold">পিকআপ প্রস্তুত</Badge>
						{:else}
							<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold inline-flex items-center gap-1">
								<Check class="w-3 h-3" />
								<span>সংগৃহীত</span>
							</Badge>
						{/if}
					</div>

					<p class="text-xs text-slate-600 flex items-center gap-1.5 font-medium">
						<MapPin class="w-3.5 h-3.5 text-slate-400 shrink-0" />
						<span>রোড ৭, বাড়ি ১২, ধানমন্ডি, ঢাকা</span>
					</p>

					{#if activeOrder.items && activeOrder.items.length > 0}
						<div class="pt-3 border-t border-slate-100 text-xs text-slate-700 space-y-1">
							<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider block">আইটেম তালিকা</span>
							{#each activeOrder.items as itm}
								<div class="flex items-center justify-between font-medium">
									<span>• {itm.item_name}</span>
									<span class="font-mono font-bold text-slate-500">× {itm.quantity}</span>
								</div>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Step B: Delivery Destination (Customer) -->
				<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-2xs space-y-3">
					<div class="flex items-center justify-between">
						<div class="flex items-center gap-2 font-bold text-slate-900 text-xs">
							<div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
								<MapPin class="w-4 h-4" />
							</div>
							<span>ডেলিভারি ঠিকানা (গ্রাহক)</span>
						</div>
						<span class="text-xs font-mono font-bold text-slate-900 bg-slate-50 px-2 py-0.5 rounded-lg border border-slate-200/60">
							৳{activeOrder.grand_total} ({activeOrder.payment_method === 'CASH_ON_DELIVERY' ? 'COD' : 'পরিশোধিত'})
						</span>
					</div>

					<p class="text-xs font-bold text-slate-800 leading-snug">{activeOrder.delivery_address}</p>
					
					{#if activeOrder.delivery_notes}
						<div class="p-2.5 rounded-xl bg-amber-50/80 border border-amber-100 text-[11px] text-amber-900 font-medium">
							<span class="font-bold">কাস্টমার নোট:</span> "{activeOrder.delivery_notes}"
						</div>
					{/if}
				</div>
			</div>

			<!-- STEP 1: KITCHEN HANDOVER PIN VERIFICATION (If not yet picked up) -->
			{#if !isPickedUp}
				<div class="p-5 rounded-2xl bg-white border-2 border-amber-400/80 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-amber-900">
						<KeyRound class="w-4 h-4 text-amber-600" />
						<span>ধাপ ১: কিচেন হ্যান্ডওভার পিন (Handover PIN) ভেরিফিকেশন</span>
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						কাচ্চি ভাই কিচেন কর্মীদের কাছে পার্সেল বুঝে নেওয়ার সময় তাদের স্ক্রিনে প্রদর্শিত ৪-ডিজিট হ্যান্ডওভার পিনটি সংগ্রহ করে নিচে এন্টার করুন:
					</p>

					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentPin}
							placeholder="e.g. 4821"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-amber-300 font-mono text-center text-xl tracking-widest font-black text-amber-900 placeholder:text-slate-400 focus-visible:ring-amber-500 focus:bg-white"
							data-testid="handover-pin-input"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-amber-500 hover:bg-amber-600 text-slate-950 font-black text-xs shadow-sm shadow-amber-500/20"
							onclick={() => submitHandoverVerification(activeOrder.id)}
							disabled={verifyingHandover}
							data-testid="verify-handover-btn"
						>
							{verifyingHandover ? 'যাচাই হচ্ছে...' : 'হ্যান্ডওভার কনফার্ম করুন'}
						</Button>
					</div>
				</div>
			{/if}

			<!-- STEP 2: CUSTOMER DELIVERY OTP VERIFICATION (When picked up) -->
			{#if isPickedUp}
				<div class="p-5 rounded-2xl bg-white border-2 border-emerald-400/80 shadow-xs space-y-3">
					<div class="flex items-center gap-2 text-xs font-bold text-emerald-900">
						<ShieldCheck class="w-4 h-4 text-emerald-600" />
						<span>ধাপ ২: কাস্টমার ডেলিভারি ওটিপি (OTP) ভেরিফিকেশন</span>
					</div>
					<p class="text-xs text-slate-600 leading-relaxed">
						গ্রাহকের ঠিকানায় পৌঁছে খাবার হস্তান্তরের সময় গ্রাহকের অ্যাপ স্ক্রিন থেকে ৪-ডিজিট ওটিপি কোডটি জেনে নিচে লিখুন:
					</p>

					<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-3 pt-1">
						<Input
							bind:value={currentOtp}
							placeholder="e.g. 9104"
							maxlength={4}
							class="h-12 max-w-xs rounded-xl bg-slate-50 border-emerald-300 font-mono text-center text-xl tracking-widest font-black text-emerald-900 placeholder:text-slate-400 focus-visible:ring-emerald-500 focus:bg-white"
							data-testid="delivery-otp-input"
						/>
						<Button
							class="h-12 px-6 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-black text-xs shadow-sm shadow-emerald-600/20"
							onclick={() => submitDeliveryVerification(activeOrder.id)}
							disabled={verifyingDelivery}
							data-testid="verify-delivery-btn"
						>
							{verifyingDelivery ? 'যাচাই হচ্ছে...' : 'ডেলিভারি সম্পন্ন করুন'}
						</Button>
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<!-- No active order banner -->
		<div class="p-10 rounded-3xl bg-white border border-slate-200/80 text-center space-y-3 shadow-xs">
			<div class="w-14 h-14 rounded-2xl bg-slate-100 text-slate-400 flex items-center justify-center mx-auto">
				<Bike class="w-7 h-7" />
			</div>
			<h3 class="text-base font-bold text-slate-900">বর্তমানে কোনো চলমান ডেলিভারি অ্যাসাইন করা নেই</h3>
			<p class="text-xs text-slate-500 max-w-md mx-auto">
				রেস্তোরাঁ থেকে নতুন অর্ডার প্রস্তুত হলে তাৎক্ষণিকভাবে নিচের তালিকায় আসবে অথবা স্বয়ংক্রিয়ভাবে নোটিফিকেশন পাবেন।
			</p>
		</div>
	{/if}

	<!-- UNASSIGNED AVAILABLE JOBS LIST -->
	{#if unassignedOrders.length > 0}
		<div class="space-y-4 pt-2">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-bold text-slate-900 uppercase tracking-wider flex items-center gap-2">
					<Package class="w-4 h-4 text-[#5B4DFF]" />
					<span>নতুন ডেলিভারি সুযোগ ({unassignedOrders.length}টি পেন্ডিং)</span>
				</h2>
			</div>

			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				{#each unassignedOrders as unassigned (unassigned.id)}
					<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col justify-between hover:border-slate-300 transition-all">
						<div class="space-y-2">
							<div class="flex items-center justify-between">
								<span class="font-mono text-xs font-bold text-slate-900">#{unassigned.order_number}</span>
								<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">
									{unassigned.status === 'READY_FOR_PICKUP' ? 'প্রস্তুত' : 'রান্না হচ্ছে'}
								</Badge>
							</div>

							<div class="text-xs text-slate-600 flex items-start gap-1.5">
								<MapPin class="w-3.5 h-3.5 text-slate-400 shrink-0 mt-0.5" />
								<span class="line-clamp-2">{unassigned.delivery_address}</span>
							</div>

							<div class="flex items-center gap-3 pt-1 text-xs">
								<span class="font-mono font-bold text-emerald-600">ডেলিভারি ফি: ৳৩০</span>
								<span class="text-slate-400">•</span>
								<span class="font-mono text-slate-500">বিল: ৳{unassigned.grand_total}</span>
							</div>
						</div>

						<div class="pt-4 mt-3 border-t border-slate-100 flex items-center justify-end">
							<Button
								class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-bold rounded-xl text-xs h-9 px-4 gap-1.5 shadow-sm shadow-[#5B4DFF]/20"
								onclick={() => acceptOrder(unassigned.id)}
							>
								<span>গ্রহণ করুন</span>
								<ArrowRight class="w-3.5 h-3.5" />
							</Button>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
