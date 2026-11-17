<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ShoppingBag,
		Trash2,
		Plus,
		Minus,
		ArrowLeft,
		MapPin,
		FileText,
		Tag,
		CheckCircle2,
		ShieldCheck,
		Lock,
		CreditCard,
		Banknote,
		User,
		Smartphone
	} from 'lucide-svelte';

	let placingOrder = $state(false);
	let validatingCoupon = $state(false);

	// Checkout fields
	let deliveryAddress = $state('বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা');
	let deliveryNotes = $state('দারোয়ান মামার কাছে দিয়ে কল দিন');
	let paymentMethod = $state('CASH_ON_DELIVERY');
	let couponInput = $state('KAZI50');

	// Auth — uses shared store
	let customerPhone = $state('');
	let customerPassword = $state('');
	let loggingIn = $state(false);

	async function loginCustomer() {
		try {
			loggingIn = true;
			const result = await auth.login(customerPhone.trim(), customerPassword.trim());
			if (result.success) {
				toast.success('সফলভাবে লগইন হয়েছে!');
			} else {
				toast.error(result.error || 'লগইন ব্যর্থ');
			}
		} catch {
			toast.error('লগইন করার সময় ত্রুটি হয়েছে');
		} finally {
			loggingIn = false;
		}
	}

	async function applyCoupon() {
		if (!couponInput.trim()) {
			toast.error('কুপন কোড লিখুন');
			return;
		}
		try {
			validatingCoupon = true;
			const res = await api.post<{
				code: string;
				discount_amount: number;
				is_valid: boolean;
			}>('/orders/coupons/validate', {
				code: couponInput.trim(),
				order_amount: cart.itemsTotal
			});

			if (res.success && res.data) {
				cart.applyCoupon(res.data.code, res.data.discount_amount);
				toast.success(`কুপন ${res.data.code} সফলভাবে যুক্ত হয়েছে! ৳${res.data.discount_amount} ছাড় পেয়েছেন`);
			} else {
				toast.error(res.error || 'এই কুপন কোডটি কার্যকর নয়');
			}
		} catch (err) {
			toast.error('কুপন যাচাই করতে সমস্যা হয়েছে');
		} finally {
			validatingCoupon = false;
		}
	}

	async function placeOrder() {
		if (cart.items.length === 0) {
			toast.error('আপনার কার্ট খালি');
			return;
		}
		if (!deliveryAddress.trim()) {
			toast.error('অনুগ্রহ করে ডেলিভারি ঠিকানা লিখুন');
			return;
		}
		if (!auth.isLoggedIn) {
			toast.error('অর্ডার করতে অনুগ্রহ করে লগইন করুন');
			return;
		}

		try {
			placingOrder = true;
			const itemsPayload = cart.items.map((i) => ({
				product_id: i.menuItemId,
				item_name: i.name,
				quantity: i.quantity,
				unit_price: i.price,
				notes: '',
				addons: (i.addons || []).map((a) => ({
					addon_id: a.id,
					addon_name: a.name,
					price: a.price
				}))
			}));

			const paymentMethodMap: Record<string, string> = {
				CASH_ON_DELIVERY: 'cod',
				BKASH: 'bkash',
				NAGAD: 'nagad',
				CARD: 'card',
				WALLET: 'wallet'
			};

			const payload = {
				merchant_id: cart.restaurantId,
				items: itemsPayload,
				delivery_address: deliveryAddress.trim(),
				delivery_lat: 23.7461,
				delivery_lng: 90.3742,
				special_instructions: deliveryNotes.trim(),
				payment_method: paymentMethodMap[paymentMethod] || paymentMethod.toLowerCase(),
				coupon_code: cart.couponCode || '',
				is_priority: false,
				tip: 0
			};

			const res = await api.post<{
				id: string;
				order_number: string;
				status: string;
			}>('/orders', payload);

			if (res.success && res.data) {
				toast.success(`অর্ডার #${res.data.order_number} সফলভাবে প্লেস হয়েছে!`);
				cart.clear();
				goto(`/orders/track/${res.data.id}`);
			} else {
				toast.error(res.error || 'অর্ডার প্লেস করা সম্ভব হয়নি');
			}
		} catch (err) {
			toast.error('অর্ডার করার সময় ত্রুটি ঘটেছে');
		} finally {
			placingOrder = false;
		}
	}

	onMount(() => {
		
	});
</script>

<svelte:head>
	<title>কার্ট ও চেকআউট | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-8 max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 pt-6 pb-20">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:text-slate-900 dark:text-white h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
					<ShoppingBag class="w-6 h-6 text-[#5B4DFF]" />
					<span>আপনার শপিং কার্ট ও চেকআউট</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">
					{cart.restaurantName ? `রেস্তোরাঁ: ${cart.restaurantName}` : 'অর্ডার রিভিউ ও ডেলিভারি বিবরণ'}
				</p>
			</div>
		</div>

		{#if cart.items.length > 0}
			<Button
				variant="outline"
				class="text-xs text-rose-600 border-rose-200 hover:bg-rose-50 rounded-xl h-9"
				onclick={() => cart.clear()}
			>
				<Trash2 class="w-3.5 h-3.5 mr-1" />
				<span>কার্ট খালি করুন</span>
			</Button>
		{/if}
	</div>

	{#if cart.items.length === 0}
		<div class="py-24 text-center bg-white dark:bg-slate-900 rounded-3xl border border-slate-200/80 p-8 space-y-4">
			<div class="w-16 h-16 rounded-full bg-violet-50 text-[#5B4DFF] flex items-center justify-center mx-auto">
				<ShoppingBag class="w-8 h-8 text-[#5B4DFF]" />
			</div>
			<h2 class="text-xl font-bold text-slate-900 dark:text-white">আপনার কার্ট খালি</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 max-w-sm mx-auto">
				রেস্তোরাঁ বা টার্বো মার্ট থেকে পছন্দের খাবার ও নিত্যপণ্য কার্টে যুক্ত করুন।
			</p>
			<a href="/">
				<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl px-6 text-xs font-bold h-11 mt-2">
					মেনু ব্রাউজ করুন
				</Button>
			</a>
		</div>
	{:else}
		<!-- 2-Column Checkout Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- Left Column (Items & Delivery Info - 2 Cols) -->
			<div class="lg:col-span-2 space-y-6">
				<!-- 1. Ordered Items Table Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
							<span>অর্ডারকৃত খাবার ও আইটেম</span>
						</CardTitle>
						<Badge variant="outline" class="border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 dark:text-slate-500 text-xs font-bold">
							{cart.totalCount} টি আইটেম
						</Badge>
					</CardHeader>
					<div class="divide-y divide-slate-100 p-6 space-y-4">
						{#each cart.items as item}
							{@const addonTotal = item.addons.reduce((a, b) => a + b.price, 0)}
							{@const itemSubtotal = (item.price + addonTotal) * item.quantity}
							<div class="flex items-start justify-between gap-4 pt-4 first:pt-0">
								<div class="flex-1">
									<div class="font-bold text-slate-900 dark:text-white text-sm">{item.name}</div>
									<div class="text-xs text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">একক মূল্য: ৳{item.price}</div>
									{#if item.addons.length > 0}
										<div class="text-[11px] text-[#5B4DFF] mt-1 flex flex-wrap gap-1">
											{#each item.addons as ad}
												<span class="bg-violet-50 px-2 py-0.5 rounded-md font-semibold">
													+ {ad.name} (৳{ad.price})
												</span>
											{/each}
										</div>
									{/if}
								</div>

								<!-- Quantity & Subtotal Controls -->
								<div class="flex items-center gap-4">
									<div class="flex items-center gap-1.5 bg-slate-100 dark:bg-slate-800 p-1 rounded-xl">
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, -1)}
											class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 shadow-2xs font-bold"
										>
											<Minus class="w-3 h-3" />
										</button>
										<span class="w-5 text-center text-xs font-bold text-slate-900 dark:text-white">{item.quantity}</span>
										<button
											type="button"
											onclick={() => cart.updateQuantity(item.id, 1)}
											class="w-6 h-6 rounded-lg bg-white dark:bg-slate-900 flex items-center justify-center text-slate-700 dark:text-slate-300 hover:bg-slate-200 shadow-2xs font-bold"
										>
											<Plus class="w-3 h-3" />
										</button>
									</div>

									<div class="text-right min-w-[65px]">
										<div class="font-black text-slate-900 dark:text-white text-sm">৳{itemSubtotal}</div>
									</div>

									<button
										type="button"
										onclick={() => cart.removeItem(item.id)}
										class="text-slate-400 dark:text-slate-500 hover:text-rose-600 transition-colors"
									>
										<Trash2 class="w-4 h-4" />
									</button>
								</div>
							</div>
						{/each}
					</div>
				</Card>

				<!-- 2. Delivery Address & Instructions Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<MapPin class="w-4 h-4 text-[#5B4DFF]" />
							<span>ডেলিভারি ঠিকানা ও দিকনির্দেশনা</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="del-addr" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
								সম্পূর্ণ ঠিকানা *
							</label>
							<Input
								id="del-addr"
								bind:value={deliveryAddress}
								placeholder="বাড়ি নম্বর, রোড নম্বর, এলাকা, ঢাকা"
								class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div>
							<label for="del-notes" class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5">
								রাইডারের জন্য বিশেষ নির্দেশনা (Optional)
							</label>
							<Input
								id="del-notes"
								bind:value={deliveryNotes}
								placeholder="e.g. দারোয়ান মামার কাছে দিয়ে কল দিন"
								class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</CardContent>
				</Card>

				<!-- 3. Payment Method Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
							<Banknote class="w-4 h-4 text-[#5B4DFF]" />
							<span>পেমেন্ট পদ্ধতি নির্বাচন করুন</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-4">
						<button
							type="button"
							onclick={() => (paymentMethod = 'CASH_ON_DELIVERY')}
							class="p-4 rounded-2xl border text-left transition-all flex items-center gap-3 {paymentMethod === 'CASH_ON_DELIVERY'
								? 'bg-violet-50 border-[#5B4DFF] text-[#5B4DFF] shadow-xs'
								: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800'}"
						>
							<div class="w-10 h-10 rounded-xl bg-violet-100/70 text-[#5B4DFF] flex items-center justify-center shrink-0">
								<Banknote class="w-5 h-5" />
							</div>
							<div>
								<div class="font-bold text-xs">ক্যাশ অন ডেলিভারি (COD)</div>
								<div class="text-[10px] text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">খাবার হাতে পেয়ে টাকা পরিশোধ করুন</div>
							</div>
						</button>

						<button
							type="button"
							onclick={() => (paymentMethod = 'BKASH')}
							class="p-4 rounded-2xl border text-left transition-all flex items-center gap-3 {paymentMethod === 'BKASH'
								? 'bg-violet-50 border-[#5B4DFF] text-[#5B4DFF] shadow-xs'
								: 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:bg-slate-50 dark:bg-slate-800'}"
						>
							<div class="w-10 h-10 rounded-xl bg-violet-100/70 text-[#5B4DFF] flex items-center justify-center shrink-0">
								<Smartphone class="w-5 h-5" />
							</div>
							<div>
								<div class="font-bold text-xs">বিকাশ অনলাইন পেমেন্ট</div>
								<div class="text-[10px] text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">টোকেনাইজড ইনস্ট্যান্ট পেমেন্ট গেটওয়ে</div>
							</div>
						</button>
					</CardContent>
				</Card>
			</div>

			<!-- Right Column (Customer Auth, Coupon, Billing Summary - 1 Col) -->
			<div class="space-y-6">
				<!-- Customer Auth Card if Not Logged In -->
				{#if !auth.isLoggedIn}
					<Card class="rounded-3xl border-violet-200 shadow-md bg-gradient-to-br from-violet-50 to-white">
						<CardHeader class="p-6 border-b border-violet-100">
							<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
								<User class="w-4 h-4 text-[#5B4DFF]" />
								<span>কাস্টমার লগইন</span>
							</CardTitle>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 dark:text-slate-500 mt-0.5">অর্ডার সম্পন্ন করার জন্য একাউন্টে লগইন করুন</p>
						</CardHeader>
						<CardContent class="p-6 space-y-3">
							<div>
								<label for="cust-phone" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1">মোবাইল নম্বর</label>
								<Input
									id="cust-phone"
									bind:value={customerPhone}
									class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs"
								/>
							</div>
							<div>
								<label for="cust-pwd" class="text-xs font-semibold text-slate-700 dark:text-slate-300 block mb-1">পাসওয়ার্ড</label>
								<Input
									id="cust-pwd"
									type="password"
									bind:value={customerPassword}
									class="h-10 rounded-xl bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 text-xs"
								/>
							</div>
							<Button
								class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-10 mt-1 shadow-sm"
								onclick={loginCustomer}
								disabled={loggingIn}
							>
								{loggingIn ? 'লগইন হচ্ছে...' : 'লগইন করুন ও এগিয়ে যান'}
							</Button>
						</CardContent>
					</Card>
				{:else}
					<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs flex items-center justify-between">
						<div class="flex items-center gap-2">
							<CheckCircle2 class="w-4 h-4 text-emerald-600" />
							<span>কাস্টমার ভেরিফায়েড (+৮৮০১৭৩৩৩৩৩৩৩৩)</span>
						</div>
						<button
							type="button"
							onclick={() => {
								
								auth.logout();
							}}
							class="text-[11px] font-bold text-rose-600 hover:underline"
						>
							লগআউট
						</button>
					</div>
				{/if}

				<!-- Coupon Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardContent class="p-6 space-y-3">
						<div class="flex items-center gap-2 text-xs font-bold text-slate-800">
							<Tag class="w-4 h-4 text-[#5B4DFF]" />
							<span>প্রোমো কোড বা কুপন</span>
						</div>
						{#if cart.couponCode}
							<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 flex items-center justify-between text-xs text-emerald-700 font-bold">
								<span>কুপন কোড: {cart.couponCode} (-৳{cart.discountAmount})</span>
								<button
									type="button"
									onclick={() => cart.removeCoupon()}
									class="text-rose-600 hover:underline text-[11px]"
								>
									মুছুন
								</button>
							</div>
						{:else}
							<div class="flex items-center gap-2">
								<Input
									bind:value={couponInput}
									placeholder="KAZI50"
									class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800 border-slate-200 dark:border-slate-700 font-mono text-xs uppercase"
								/>
								<Button
									variant="outline"
									class="h-10 px-4 rounded-xl text-xs font-bold border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF]"
									onclick={applyCoupon}
									disabled={validatingCoupon}
								>
									প্রয়োগ
								</Button>
							</div>
						{/if}
					</CardContent>
				</Card>

				<!-- Bill Summary Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900">
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-sm font-bold text-slate-900 dark:text-white">
							বিলিং ও ইনভয়েস হিসাব
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-3 text-xs">
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>খাবারের মোট মূল্য:</span>
							<span class="font-bold text-slate-800">৳{cart.itemsTotal}</span>
						</div>
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>ডেলিভারি ফি:</span>
							<span class="font-bold text-slate-800">৳{cart.deliveryFee}</span>
						</div>
						<div class="flex items-center justify-between text-slate-600 dark:text-slate-400 dark:text-slate-500">
							<span>প্ল্যাটফর্ম সার্ভিস ফি:</span>
							<span class="font-bold text-slate-800">৳{cart.platformFee}</span>
						</div>
						{#if cart.discountAmount > 0}
							<div class="flex items-center justify-between text-emerald-600 font-bold">
								<span>কুপন ডিসকাউন্ট:</span>
								<span>- ৳{cart.discountAmount}</span>
							</div>
						{/if}

						<div class="pt-3 border-t border-slate-200 dark:border-slate-700 flex items-center justify-between">
							<span class="text-base font-extrabold text-slate-900 dark:text-white">সর্বমোট প্রদেয় টাকা:</span>
							<span class="text-2xl font-black text-[#5B4DFF]">৳{cart.grandTotal}</span>
						</div>

						<!-- Place Order Button -->
						<Button
							class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-bold shadow-lg shadow-[#5B4DFF]/30 flex items-center justify-center gap-2 mt-4"
							onclick={placeOrder}
							disabled={placingOrder}
						>
							<CheckCircle2 class="w-4 h-4" />
							<span>{placingOrder ? 'অর্ডার প্রক্রিয়াধীন...' : 'অর্ডার নিশ্চিত করুন'}</span>
						</Button>
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>
