<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		ShoppingBag,
		User,
		Phone,
		Mail,
		MapPin,
		Clock,
		KeyRound,
		ShieldCheck,
		AlertTriangle,
		CheckCircle2,
		XCircle,
		PhoneCall,
		Truck,
		Printer,
		FileText,
		RefreshCw,
		Copy,
		ExternalLink,
		Star,
		Receipt,
		Bike,
		UserCheck
	} from 'lucide-svelte';
	import { printContent } from '$lib/utils/print';
	import { generateKOT } from '$lib/components/print/kot-template';
	import { generateReceipt } from '$lib/components/print/receipt-template';

	interface OrderDetail {
		id: string | number;
		order_number: string;
		status: string;
		call_status?: string;
		staff_notes?: string;
		handover_pin?: string;
		delivery_otp?: string;
		items_total: number;
		subtotal?: number;
		delivery_fee?: number;
		platform_fee?: number;
		service_fee?: number;
		discount_amount?: number;
		discount?: number;
		rider_tip?: number;
		tip?: number;
		grand_total: number;
		total_amount?: number;
		payment_method: string;
		payment_status: string;
		delivery_address?: string;
		delivery_notes?: string;
		created_at: string;
		customer?: {
			total_orders?: number;
			return_count?: number;
			return_rate?: number;
			risk_level?: string;
			risk_color?: string;
			is_vip?: boolean;
			visitor_ip?: string;
			user_agent?: string;
		};
		customer_name?: string;
		customer_phone?: string;
		customer_email?: string;
		restaurant_name?: string;
		merchant_name?: string;
		restaurant_phone?: string;
		merchant_phone?: string;
		restaurant_address?: string;
		merchant_address?: string;
		items: Array<{
			id: string | number;
			item_name: string;
			quantity: number;
			unit_price: number;
			subtotal: number;
			addons_text?: string;
		}>;
		consignment?: {
			id: string | number;
			order_id: string | number;
			courier_name: string;
			consignment_id: string;
			tracking_code: string;
			courier_status: string;
			cod_amount: number;
			courier_charge: number;
			created_at: string;
		};
	}

	let loading = $state(true);
	let updatingStatus = $state(false);
	let savingNotes = $state(false);
	let bookingCourier = $state(false);
	let order = $state<OrderDetail | null>(null);
	let fleetDrivers = $state<Array<{ id: string; status: string; full_name?: string; phone?: string; vehicle_type?: string; vehicle_number?: string; rating_avg?: number; user?: { full_name?: string; phone?: string } }>>([]);
	let selectedRiderId = $state('');
	let assigningRider = $state(false);

	// Editable forms
	let callStatus = $state('PENDING');
	let staffNotes = $state('');
	let courierCOD = $state(0);

	let orderId = $derived(page.params.id);

	async function loadOrderDetail() {
		try {
			loading = true;
			const res = await api.get<OrderDetail>(`/admin/orders/${orderId}`);
			if (res.success && res.data) {
				const d = res.data;
				order = {
					...d,
					items_total: d.items_total ?? d.subtotal ?? 0,
					grand_total: d.grand_total ?? d.total_amount ?? 0,
					payment_method: d.payment_method || 'cod',
					payment_status: d.payment_status || 'pending'
				};
				callStatus = d.call_status || 'PENDING';
				staffNotes = d.staff_notes || '';
				courierCOD = order.grand_total;
				if ((d as any).driver_id) selectedRiderId = (d as any).driver_id;
			} else {
				toast.error('অর্ডার তথ্য লোড করা যায়নি');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function loadFleetDrivers() {
		try {
			const res = await api.get<{ drivers?: any[] }>('/admin/dispatch/overview');
			if (res.success && Array.isArray(res.data?.drivers)) {
				fleetDrivers = res.data.drivers;
				if (!selectedRiderId) {
					const online = fleetDrivers.find((d) => d.status === 'online');
					selectedRiderId = online?.id || fleetDrivers[0]?.id || '';
				}
			}
		} catch {
			// ignore
		}
	}

	async function assignKaziRider() {
		if (!selectedRiderId) {
			toast.error('অনুগ্রহ করে একজন রাইডার নির্বাচন করুন');
			return;
		}
		assigningRider = true;
		try {
			const res = await api.post('/admin/dispatch/assign', {
				entity_type: 'order',
				entity_id: orderId,
				driver_id: selectedRiderId
			});
			if (res.success) {
				toast.success(res.message || 'নিজস্ব KAZI রাইডার অ্যাসাইন হয়েছে!');
				await loadOrderDetail();
			} else {
				toast.error(res.error || 'রাইডার অ্যাসাইন ব্যর্থ');
			}
		} finally {
			assigningRider = false;
		}
	}

	async function updateOrderStatus(newStatus: string) {
		try {
			updatingStatus = true;
			const res = await api.put(`/admin/orders/${orderId}/status`, { status: newStatus });
			if (res.success) {
				toast.success(`অর্ডার স্ট্যাটাস পরিবর্তিত হয়েছে: ${newStatus}`);
				await loadOrderDetail();
			} else {
				toast.error(res.error || 'স্ট্যাটাস পরিবর্তন ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('স্ট্যাটাস আপডেট করার সময় ত্রুটি হয়েছে');
		} finally {
			updatingStatus = false;
		}
	}

	async function saveCallVerification() {
		try {
			savingNotes = true;
			const res = await api.put(`/admin/orders/${orderId}/call-status`, {
				call_status: callStatus,
				staff_notes: staffNotes
			});
			if (res.success) {
				toast.success('কল স্ট্যাটাস ও নোট সংরক্ষিত হয়েছে!');
				await loadOrderDetail();
			} else {
				toast.error(res.error || 'সংরক্ষণ ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সংরক্ষণের সময় সমস্যা হয়েছে');
		} finally {
			savingNotes = false;
		}
	}

	async function bookSteadfast() {
		try {
			bookingCourier = true;
			const res = await api.post(`/admin/orders/${orderId}/book-courier`, {
				courier_provider: 'STEADFAST',
				cod_amount: courierCOD,
				delivery_notes: order?.delivery_notes || ''
			});
			if (res.success) {
				toast.success('Steadfast 3PL কুরিয়ার সফলভাবে বুক করা হয়েছে!');
				await loadOrderDetail();
			} else {
				toast.error(res.error || 'কুরিয়ার বুকিং ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('কুরিয়ার বুকিং করতে সমস্যা হয়েছে');
		} finally {
			bookingCourier = false;
		}
	}

	function copyToClipboard(text: string, label: string) {
		navigator.clipboard.writeText(text);
		toast.success(`${label} কপি করা হয়েছে: ${text}`);
	}

	onMount(() => {
		loadOrderDetail();
		loadFleetDrivers();
	});

	function getStatusBadgeClass(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PREPARING':
				return 'bg-purple-50 text-purple-700 border-purple-200';
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'PICKED_UP':
			case 'ON_THE_WAY':
				return 'bg-cyan-50 text-cyan-700 border-cyan-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
			case 'REFUNDED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}

	function getStatusBangla(status: string): string {
		const s = (status || '').toUpperCase();
		switch (s) {
			case 'PENDING':
			case 'PLACED':
				return 'নতুন অর্ডার';
			case 'CONFIRMED':
			case 'ACCEPTED_BY_RESTAURANT':
				return 'অর্ডার গৃহীত';
			case 'PREPARING':
				return 'রান্না হচ্ছে';
			case 'READY':
			case 'READY_FOR_PICKUP':
				return 'পিকআপ প্রস্তুত';
			case 'RIDER_ASSIGNED':
			case 'ASSIGNED':
				return 'রাইডার নির্ধারিত';
			case 'PICKED_UP':
				return 'রাইডার নিয়েছে';
			case 'ON_THE_WAY':
				return 'ডেলিভারিতে আছে';
			case 'DELIVERED':
				return 'ডেলিভার্ড';
			case 'CANCELLED':
				return 'বাতিল';
			case 'REFUNDED':
				return 'রিফান্ড করা হয়েছে';
			default:
				return status;
		}
	}
</script>

<svelte:head>
	<title>অর্ডার #{order?.order_number || orderId} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Top Navigation & Action Controls -->
	<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a href="/admin/orders">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex items-center gap-2.5">
					<h1 class="text-xl lg:text-2xl font-bold text-slate-900 tracking-tight">
						{order?.order_number || 'অর্ডার লোড হচ্ছে...'}
					</h1>
					{#if order}
						<span class="inline-block px-3 py-0.5 rounded-full text-xs font-semibold border {getStatusBadgeClass(order.status)}">
							{getStatusBangla(order.status)}
						</span>
					{/if}
				</div>
				<p class="text-xs text-slate-400 mt-0.5 flex items-center gap-1.5">
					<Clock class="w-3.5 h-3.5" />
					<span>{order ? new Date(order.created_at).toLocaleString('bn-BD') : ''}</span>
				</p>
			</div>
		</div>

		<!-- Status Quick Action Buttons -->
		{#if order}
			{@const ordStatus = (order.status || '').toUpperCase()}
			<div class="flex flex-wrap items-center gap-2">
				{#if ordStatus === 'PENDING' || ordStatus === 'PLACED'}
					<Button
						class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('ACCEPTED_BY_RESTAURANT')}
						disabled={updatingStatus}
					>
						অর্ডার একসেপ্ট করুন
					</Button>
				{:else if ordStatus === 'CONFIRMED' || ordStatus === 'ACCEPTED_BY_RESTAURANT'}
					<Button
						class="bg-purple-600 hover:bg-purple-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('PREPARING')}
						disabled={updatingStatus}
					>
						রান্না শুরু করুন
					</Button>
				{:else if ordStatus === 'PREPARING'}
					<Button
						class="bg-amber-600 hover:bg-amber-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('READY_FOR_PICKUP')}
						disabled={updatingStatus}
					>
						পিকআপ প্রস্তুত মার্ক করুন
					</Button>
				{:else if ordStatus === 'READY' || ordStatus === 'READY_FOR_PICKUP'}
					<Button
						class="bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('PICKED_UP')}
						disabled={updatingStatus}
					>
						রাইডার হ্যান্ডওভার সম্পন্ন
					</Button>
				{:else if ordStatus === 'PICKED_UP' || ordStatus === 'ON_THE_WAY'}
					<Button
						class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => updateOrderStatus('DELIVERED')}
						disabled={updatingStatus}
					>
						সফল ডেলিভারি মার্ক করুন
					</Button>
				{/if}

				{#if ordStatus !== 'CANCELLED' && ordStatus !== 'DELIVERED'}
					<Button
						variant="outline"
						class="border-rose-200 text-rose-600 hover:bg-rose-50 rounded-xl text-xs h-9 px-3.5"
						onclick={() => updateOrderStatus('CANCELLED')}
						disabled={updatingStatus}
					>
						অর্ডার বাতিল
					</Button>
				{/if}

				<Button
					variant="outline"
					class="border-amber-200 text-amber-700 hover:bg-amber-50 rounded-xl text-xs h-9 px-3"
					onclick={() => order && printContent(generateKOT(order), `KOT #${order.order_number}`)}
				>
					<Printer class="w-3.5 h-3.5 mr-1.5" />
					<span>KOT প্রিন্ট</span>
				</Button>
				<Button
					variant="outline"
					class="border-emerald-200 text-emerald-700 hover:bg-emerald-50 rounded-xl text-xs h-9 px-3"
					onclick={() => order && printContent(generateReceipt({ ...order, items_total: order.items_total ?? 0 }, { name: order.restaurant_name || order.merchant_name || 'KAZI', phone: order.restaurant_phone || order.merchant_phone || '', address: order.restaurant_address || order.merchant_address || '' }), `রিসিট #${order.order_number}`)}
				>
					<Receipt class="w-3.5 h-3.5 mr-1.5" />
					<span>রিসিট প্রিন্ট</span>
				</Button>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-24 text-center text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">অর্ডার বিবরণ লোড হচ্ছে...</p>
		</div>
	{:else if order}
		<!-- Main 2-Column Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
			<!-- LEFT COLUMN (65%): Customer Info, Items, Billing, Security PINs -->
			<div class="lg:col-span-2 space-y-6">
				<!-- 1. Customer & Delivery Information Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<User class="w-4 h-4 text-[#5B4DFF]" />
							<span>কাস্টমার ও ডেলিভারি বিবরণ</span>
						</CardTitle>
						{#if order.customer?.is_vip}
							<Badge class="bg-amber-500 text-white border-0 text-[10px] font-bold px-2 py-0.5 inline-flex items-center gap-1">
								<Star class="w-3 h-3 fill-white" />
								<span>VIP গ্রাহক</span>
							</Badge>
						{/if}
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 md:grid-cols-2 gap-6">
						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								গ্রাহকের নাম ও যোগাযোগ
							</div>
							<div class="mt-2 text-base font-bold text-slate-900">
								{order.customer_name}
							</div>
							<div class="mt-1 text-xs text-slate-600 flex items-center gap-1.5">
								<Phone class="w-3.5 h-3.5 text-slate-400" />
								<span>{order.customer_phone}</span>
								<button
									type="button"
									onclick={() => copyToClipboard(order?.customer_phone || '', 'ফোন নম্বর')}
									class="text-[#5B4DFF] hover:underline text-[11px] ml-1"
								>
									কপি
								</button>
							</div>
							{#if order.customer_email}
								<div class="mt-1 text-xs text-slate-500 flex items-center gap-1.5">
									<Mail class="w-3.5 h-3.5 text-slate-400" />
									<span>{order.customer_email}</span>
								</div>
							{/if}
						</div>

						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								ডেলিভারি ঠিকানা
							</div>
							<div class="mt-2 text-xs font-semibold text-slate-800 flex items-start gap-1.5">
								<MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
								<span>{order.delivery_address}</span>
							</div>
							{#if order.delivery_notes}
								<div class="mt-2 p-2.5 rounded-xl bg-amber-50 border border-amber-200/60 text-amber-800 text-xs">
									<span class="font-bold">ডেলিভারি নোট:</span> {order.delivery_notes}
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- 2. Ordered Items Table Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
					<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
						<div>
							<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
								<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
								<span>অর্ডারকৃত খাবার ও আইটেম সমূহ</span>
							</CardTitle>
							<p class="text-xs text-slate-400 mt-0.5">রেস্তোরাঁ / মার্চেন্ট: {order.restaurant_name || order.merchant_name || 'KAZI'}</p>
						</div>
						<Badge variant="outline" class="border-slate-200 text-slate-600 text-xs font-semibold">
							{order.items?.length || 0} টি আইটেম
						</Badge>
					</CardHeader>
					<div class="overflow-x-auto">
						<Table.Root>
							<Table.Header class="bg-slate-50/70 border-b border-slate-100">
								<Table.Row>
									<Table.Head class="font-bold text-slate-700 text-xs">আইটেম বিবরণ</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-center">পরিমাণ</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">একক মূল্য</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">মোট (৳)</Table.Head>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each order.items as item}
									<Table.Row class="hover:bg-slate-50/50">
										<Table.Cell class="text-xs">
											<div class="font-bold text-slate-900">{item.item_name}</div>
											{#if item.addons_text}
												<div class="text-[11px] text-[#5B4DFF] mt-0.5">
													+ {item.addons_text}
												</div>
											{/if}
										</Table.Cell>
										<Table.Cell class="text-xs text-center font-bold text-slate-800">
											{item.quantity}x
										</Table.Cell>
										<Table.Cell class="text-xs text-right text-slate-600">
											৳{item.unit_price}
										</Table.Cell>
										<Table.Cell class="text-xs text-right font-extrabold text-slate-900">
											৳{item.subtotal}
										</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				</Card>

				<!-- 3. Billing & Pricing Breakdown Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<FileText class="w-4 h-4 text-[#5B4DFF]" />
							<span>বিলিং ও পেমেন্ট হিসাব</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-3">
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>আইটেম মোট মূল্য:</span>
							<span class="font-semibold text-slate-800">৳{order.items_total}</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>ডেলিভারি ফি:</span>
							<span class="font-semibold text-slate-800">৳{order.delivery_fee}</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>প্ল্যাটফর্ম সার্ভিস ফি:</span>
							<span class="font-semibold text-slate-800">৳{order.platform_fee}</span>
						</div>
						{#if (order.discount_amount || 0) > 0}
							<div class="flex items-center justify-between text-xs text-emerald-600">
								<span>কুপন ডিসকাউন্ট:</span>
								<span class="font-bold">- ৳{order.discount_amount}</span>
							</div>
						{/if}
						{#if (order.rider_tip || 0) > 0}
							<div class="flex items-center justify-between text-xs text-slate-600">
								<span>রাইডার বকশিশ (Tip):</span>
								<span class="font-semibold text-slate-800">৳{order.rider_tip}</span>
							</div>
						{/if}

						<div class="pt-3 border-t border-slate-200 flex items-center justify-between">
							<div>
								<div class="text-base font-extrabold text-slate-900">সর্বমোট প্রদেয় টাকা</div>
								<div class="text-[11px] text-slate-400">
									পেমেন্ট মোড: {order.payment_method === 'BKASH' ? 'বিকাশ অনলাইন' : 'ক্যাশ অন ডেলিভারি (COD)'}
								</div>
							</div>
							<div class="text-right">
								<div class="text-2xl font-black text-[#5B4DFF]">
									৳{order.grand_total}
								</div>
								<span class="text-xs font-bold {order.payment_status === 'PAID' ? 'text-emerald-600' : 'text-amber-600'}">
									{order.payment_status === 'PAID' ? 'পরিশোধিত (PAID)' : 'অপরিশোধিত (UNPAID)'}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- 4. Security Verification PINs Card (Handover PIN & Delivery OTP) -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-gradient-to-r from-violet-50 to-indigo-50 border-violet-100">
					<CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-6">
						<!-- Handover PIN -->
						<div class="bg-white p-4 rounded-xl border border-violet-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<KeyRound class="w-4 h-4 text-[#5B4DFF]" />
								<span>কিচেন হ্যান্ডওভার পিন (Handover PIN)</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-[#5B4DFF]">
								{order.handover_pin}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								রেস্তোরাঁ থেকে খাবার নেয়ার সময় রাইডার এই পিন ভেরিফাই করবে
							</p>
						</div>

						<!-- Delivery OTP -->
						<div class="bg-white p-4 rounded-xl border border-emerald-200/60 shadow-2xs">
							<div class="flex items-center gap-2 text-xs font-semibold text-slate-500">
								<ShieldCheck class="w-4 h-4 text-emerald-600" />
								<span>কাস্টমার ডেলিভারি ওটিপি (Delivery OTP)</span>
							</div>
							<div class="mt-2 text-3xl font-black tracking-widest text-emerald-600">
								{order.delivery_otp}
							</div>
							<p class="text-[10px] text-slate-400 mt-1">
								কাস্টমারের হাতে খাবার বুঝিয়ে দিয়ে রাইডার অ্যাপে এই OTP প্রবেশ করাবে
							</p>
						</div>
					</CardContent>
				</Card>
			</div>

			<!-- RIGHT COLUMN (35%): Fraud Risk Score, Staff Call Center, Steadfast 3PL Booking -->
			<div class="space-y-6">
				<!-- 1. SmartPOS Fraud Risk Assessment -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<AlertTriangle class="w-4 h-4 text-amber-500" />
							<span>কাস্টমার ফ্রড স্কোর অ্যানালাইসিস</span>
						</CardTitle>
						<Badge
							class="text-[11px] font-bold px-2 py-0.5 border"
							style="background-color: {order.customer?.risk_color || '#10B981'}15; color: {order.customer?.risk_color || '#10B981'}; border-color: {order.customer?.risk_color || '#10B981'}40;"
						>
							{order.customer?.risk_level || 'LOW'} RISK
						</Badge>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div class="grid grid-cols-2 gap-3 text-center">
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">মোট অর্ডার</div>
								<div class="text-lg font-bold text-slate-900 mt-1">{order.customer?.total_orders ?? 0}</div>
							</div>
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">রিটার্ন / বাতিল</div>
								<div class="text-lg font-bold text-rose-600 mt-1">{order.customer?.return_count ?? 0}</div>
							</div>
						</div>

						<div class="space-y-1.5 text-xs text-slate-600">
							<div class="flex items-center justify-between">
								<span>রিটার্ন রেট:</span>
								<span class="font-bold {(order.customer?.return_rate ?? 0) > 20 ? 'text-rose-600' : 'text-emerald-600'}">
									{(order.customer?.return_rate ?? 0).toFixed(1)}%
								</span>
							</div>
							{#if order.customer?.visitor_ip}
								<div class="flex items-center justify-between">
									<span>ভিজিটর আইপি:</span>
									<span class="font-mono text-[11px] text-slate-700">{order.customer.visitor_ip}</span>
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- 2. Staff Call Verification Desk -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<PhoneCall class="w-4 h-4 text-[#5B4DFF]" />
							<span>স্টাফ কল ভেরিফিকেশন ও নোট</span>
						</CardTitle>
						<p class="text-xs text-slate-400 mt-0.5">
							কাস্টমারকে ফোনে কল দিয়ে ঠিকানা ও অর্ডার নিশ্চিত করুন
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="call-status-select" class="text-xs font-semibold text-slate-700 block mb-1.5">
								কল স্ট্যাটাস নির্বাচন করুন
							</label>
							<select
								id="call-status-select"
								bind:value={callStatus}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="PENDING">কল বাকি (Pending)</option>
								<option value="CONFIRMED_BY_PHONE">ফোনে নিশ্চিত (Confirmed by Phone)</option>
								<option value="BUSY">ফোন ব্যস্ত ছিল (Busy)</option>
								<option value="NO_RESPONSE">ফোন ধরেনি (No Response)</option>
								<option value="CANCELLED_BY_CUSTOMER">কাস্টমার নিজেই বাতিল করতে বলেছে</option>
							</select>
						</div>

						<div>
							<label for="staff-notes-input" class="text-xs font-semibold text-slate-700 block mb-1.5">
								অভ্যন্তরীণ স্টাফ নোট
							</label>
							<Textarea
								id="staff-notes-input"
								bind:value={staffNotes}
								placeholder="কাস্টমারের কোনো বিশেষ অনুরোধ থাকলে এখানে লিখে রাখুন..."
								class="min-h-24 text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-[#5B4DFF]"
							/>
						</div>

						<Button
							class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-sm"
							onclick={saveCallVerification}
							disabled={savingNotes}
						>
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
							<span>নোট ও স্ট্যাটাস সংরক্ষণ করুন</span>
						</Button>
					</CardContent>
				</Card>

				<!-- 2.5 In-House KAZI Rider Assignment Card -->
				<Card class="rounded-2xl border-emerald-200/80 shadow-xs bg-white text-slate-900">
					<CardHeader class="p-5 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center justify-between gap-2">
							<span class="flex items-center gap-2">
								<Bike class="w-4 h-4 text-emerald-600" />
								<span>নিজস্ব KAZI রাইডার অ্যাসাইন</span>
							</span>
							<a href="/admin/dispatch" class="text-[11px] font-bold text-[#5B4DFF] hover:underline">ডিসপ্যাচ বোর্ড →</a>
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">
							যেকোনো অনলাইন বা ভেরিফায়েড KAZI রাইডারকে সরাসরি এই অর্ডারে অ্যাসাইন করুন
						</p>
					</CardHeader>
					<CardContent class="p-5 space-y-3">
						<select
							bind:value={selectedRiderId}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800"
						>
							<option value="">রাইডার নির্বাচন করুন...</option>
							{#each fleetDrivers as drv}
								<option value={drv.id}>
									{drv.status === 'online' ? '🟢' : drv.status === 'busy' ? '🟡' : '⚪'} {drv.full_name || drv.user?.full_name || 'KAZI Rider'} ({drv.vehicle_type || 'bike'}{drv.vehicle_number ? ' · ' + drv.vehicle_number : ''}) ★{Number(drv.rating_avg || 5).toFixed(1)}
								</option>
							{/each}
						</select>
						<Button
							class="w-full bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-10 font-bold cursor-pointer"
							onclick={assignKaziRider}
							disabled={assigningRider || !selectedRiderId}
						>
							<UserCheck class="w-4 h-4 mr-1.5" />
							<span>{assigningRider ? 'অ্যাসাইন হচ্ছে...' : 'নিজস্ব রাইডার অ্যাসাইন / পরিবর্তন করুন'}</span>
						</Button>
					</CardContent>
				</Card>

				<!-- 3. Steadfast 3PL Logistics Booking Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white text-slate-900">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Truck class="w-4 h-4 text-[#5B4DFF]" />
							<span>Steadfast 3PL কুরিয়ার বুকিং</span>
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">
							১-ক্লিকে স্টিডফাস্ট এপিআই-এর মাধ্যমে পার্সেল বুকিং
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						{#if order.consignment}
							<!-- Consignment Booked Status -->
							<div class="p-4 rounded-xl bg-slate-50 border border-slate-200/60 space-y-3">
								<div class="flex items-center justify-between">
									<span class="text-xs font-semibold text-emerald-700 flex items-center gap-1.5">
										<CheckCircle2 class="w-4 h-4 text-emerald-600" />
										<span>কুরিয়ার বুকিং সক্রিয়</span>
									</span>
									<Badge class="bg-[#5B4DFF] text-white text-[10px]">
										{order.consignment.courier_status}
									</Badge>
								</div>
								<div class="space-y-1 text-xs">
									<div class="flex items-center justify-between">
										<span class="text-slate-500">ট্র্যাকিং কোড:</span>
										<button
											type="button"
											onclick={() => copyToClipboard(order?.consignment?.tracking_code || '', 'ট্র্যাকিং কোড')}
											class="font-mono font-bold text-slate-900 hover:text-[#5B4DFF] flex items-center gap-1"
										>
											<span>{order.consignment.tracking_code}</span>
											<Copy class="w-3 h-3 text-slate-400" />
										</button>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">কনসাইনমেন্ট ID:</span>
										<span class="font-mono text-slate-700">{order.consignment.consignment_id}</span>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">COD অ্যামাউন্ট:</span>
										<span class="font-bold text-emerald-700">৳{((order.consignment.cod_amount || 0) / 100).toLocaleString()}</span>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-200/60 flex items-center justify-between">
									<a href="/admin/courier-hub" class="text-[11px] text-[#5B4DFF] hover:underline font-semibold flex items-center gap-1">
										<span>কুরিয়ার হাবে দেখুন</span>
										<ExternalLink class="w-3 h-3" />
									</a>
									<span class="text-[10px] text-slate-400">Steadfast 3PL</span>
								</div>
							</div>
						{:else}
							<!-- Booking Form -->
							<div>
								<label for="courier-cod-input" class="text-xs text-slate-700 block mb-1 font-medium">ক্যাশ অন ডেলিভারি (COD) টাকা</label>
								<Input
									id="courier-cod-input"
									type="number"
									bind:value={courierCOD}
									class="bg-slate-50 border-slate-200 text-slate-900 rounded-xl text-xs h-10"
								/>
							</div>

							<Button
								class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-md shadow-[#5B4DFF]/25"
								onclick={bookSteadfast}
								disabled={bookingCourier}
							>
								<Truck class="w-3.5 h-3.5 mr-1.5 {bookingCourier ? 'animate-bounce' : ''}" />
								<span>১-ক্লিকে স্টিডফাস্টে বুক করুন</span>
							</Button>
						{/if}
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>
