<script lang="ts">
	import { onMount } from 'svelte';
	import { api, type ApiResponse } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		TrendingUp,
		Wallet,
		Store,
		Bike,
		Truck,
		RefreshCw,
		ArrowUpRight,
		Eye,
		Clock,
		CheckCircle2,
		AlertCircle,
		ShieldCheck
	} from 'lucide-svelte';

	interface OverviewData {
		total_revenue?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		platform_commission?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		active_stores?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		online_riders?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		online_drivers?: { value: string; label: string; change_text: string; is_positive: boolean; raw_number: number };
		courier_banner?: {
			provider: string;
			available_bal: number;
			today_bookings: number;
			in_transit: number;
			delivered_today: number;
			net_cod_amount: number;
			last_synced_at: string;
		};
		sales_trend?: Array<{ date: string; day: string; sales: number; orders: number }>;
		status_breakdown?: Array<{ status: string; count: number; color: string }>;
		recent_orders?: Array<{
			id: number | string;
			order_number: string;
			customer_name: string;
			customer_phone: string;
			restaurant_name?: string;
			merchant_name?: string;
			grand_total?: number;
			total_amount?: number;
			payment_method: string;
			payment_status: string;
			status: string;
			call_status?: string;
			order_type: string;
			created_at: string;
		}>;
	}

	let loading = $state(true);
	let syncingCourier = $state(false);
	let data = $state<OverviewData | null>(null);

	async function loadOverview() {
		try {
			loading = true;
			const res = await api.get<OverviewData>('/admin/overview');
			if (res.success && res.data) {
				data = res.data;
			} else {
				toast.error('ওভারভিউ ডাটা লোড করতে সমস্যা হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			loading = false;
		}
	}

	async function syncCourier() {
		try {
			syncingCourier = true;
			const res = await api.post('/admin/courier/sync', {});
			if (res.success) {
				toast.success('Steadfast 3PL কুরিয়ার স্ট্যাটাস সফলভাবে সিঙ্ক হয়েছে!');
				await loadOverview();
			} else {
				toast.error('সিঙ্ক ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সিঙ্ক করার সময় ত্রুটি ঘটেছে');
		} finally {
			syncingCourier = false;
		}
	}

	onMount(() => {
		loadOverview();
	});

	function getStatusBadgeClass(status?: string): string {
		switch ((status || '').toUpperCase()) {
			case 'PENDING':
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'PREPARING':
				return 'bg-purple-50 text-purple-700 border-purple-200';
			case 'CONFIRMED':
			case 'READY_FOR_PICKUP':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'ASSIGNED':
			case 'RIDER_ASSIGNED':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'ON_THE_WAY':
			case 'PICKED_UP':
				return 'bg-cyan-50 text-cyan-700 border-cyan-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}

	function getStatusBangla(status?: string): string {
		switch ((status || '').toUpperCase()) {
			case 'PENDING':
			case 'PLACED':
				return 'নতুন অর্ডার';
			case 'PREPARING':
				return 'প্রস্তুত হচ্ছে';
			case 'CONFIRMED':
			case 'READY_FOR_PICKUP':
				return 'পিকআপের জন্য প্রস্তুত';
			case 'ASSIGNED':
			case 'RIDER_ASSIGNED':
				return 'রাইডার নির্ধারিত';
			case 'ON_THE_WAY':
			case 'PICKED_UP':
				return 'ডেলিভারিতে আছে';
			case 'DELIVERED':
				return 'ডেলিভার্ড';
			case 'CANCELLED':
				return 'বাতিল';
			default:
				return status || '';
		}
	}

	// Calculate max sales for chart scaling
	let maxSales = $derived.by(() => {
		if (!data?.sales_trend || !Array.isArray(data.sales_trend) || data.sales_trend.length === 0) return 1000;
		const max = Math.max(...data.sales_trend.map((p) => p.sales || 0));
		return max > 0 ? max * 1.25 : 1000;
	});

	let totalStatusOrders = $derived.by(() => {
		if (!data?.status_breakdown || !Array.isArray(data.status_breakdown)) return 1;
		const sum = data.status_breakdown.reduce((acc, curr) => acc + (curr.count || 0), 0);
		return sum > 0 ? sum : 1;
	});
</script>

<svelte:head>
	<title>এডমিন ড্যাশবোর্ড | KAZI SuperApp</title>
</svelte:head>

<div class="space-y-8 max-w-7xl mx-auto">
	<!-- Top Bar Greeting & Refresh -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight">
				ড্যাশবোর্ড ওভারভিউ
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				রিয়েলটাইম সেলস মেট্রিক্স, কুরিয়ার ব্যালেন্স ও ডেলিভারি পারফরম্যান্স
			</p>
		</div>
		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200/80 bg-white hover:bg-slate-50 text-slate-700 shadow-xs h-10 px-4 flex items-center gap-2 text-xs font-medium"
				onclick={loadOverview}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>রিফ্রেশ ডাটা</span>
			</Button>
			<a href="/admin/orders">
				<Button class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white shadow-md shadow-[#5B4DFF]/25 h-10 px-4 flex items-center gap-2 text-xs font-medium">
					<span>সব অর্ডার দেখুন</span>
					<ArrowUpRight class="w-3.5 h-3.5" />
				</Button>
			</a>
		</div>
	</div>

	<!-- 4 Metric Top Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
		<!-- Card 1: Total Revenue -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{data?.total_revenue?.label || 'মোট বিক্রয় (GMV)'}
					</span>
					<div class="w-10 h-10 rounded-xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
						<TrendingUp class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.total_revenue?.value || '৳০'}
					</div>
					<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200/60 font-semibold text-[11px] px-2 py-0.5">
						{data?.total_revenue?.change_text || '+14.8%'}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					লাইভ সকল ডেলিভার্ড ও পেইড অর্ডার সমূহের যোগফল
				</div>
			</CardContent>
		</Card>

		<!-- Card 2: Platform Commission -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{data?.platform_commission?.label || 'প্ল্যাটফর্ম কমিশন'}
					</span>
					<div class="w-10 h-10 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<Wallet class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.platform_commission?.value || '৳০'}
					</div>
					<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200/60 font-semibold text-[11px] px-2 py-0.5">
						{data?.platform_commission?.change_text || '+8.2%'}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					মার্চেন্ট কমিশন (১৫%) + প্ল্যাটফর্ম সার্ভিস ফি
				</div>
			</CardContent>
		</Card>

		<!-- Card 3: Active Stores -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{data?.active_stores?.label || 'সক্রিয় রেস্তোরাঁ'}
					</span>
					<div class="w-10 h-10 rounded-xl bg-blue-50 text-blue-600 flex items-center justify-center">
						<Store class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{data?.active_stores?.value || '০'}
					</div>
					<Badge class="bg-blue-50 text-blue-700 border-blue-200/60 font-semibold text-[11px] px-2 py-0.5">
						{data?.active_stores?.change_text || 'অনবোর্ডেড'}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					ধানমন্ডি, বনানী ও গুলশান ডেলিভারি জোনে লাইভ
				</div>
			</CardContent>
		</Card>

		<!-- Card 4: Online Riders -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white hover:shadow-md transition-shadow">
			<CardContent class="p-6">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">
						{(data?.online_riders || data?.online_drivers)?.label || 'অনলাইন রাইডার্স'}
					</span>
					<div class="w-10 h-10 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<Bike class="w-5 h-5" />
					</div>
				</div>
				<div class="mt-4 flex items-baseline justify-between">
					<div class="text-2xl lg:text-3xl font-extrabold text-slate-900">
						{(data?.online_riders || data?.online_drivers)?.value || '০'}
					</div>
					<Badge class="bg-amber-50 text-amber-700 border-amber-200/60 font-semibold text-[11px] px-2 py-0.5">
						{(data?.online_riders || data?.online_drivers)?.change_text || 'সক্রিয়'}
					</Badge>
				</div>
				<div class="mt-3 text-xs text-slate-400">
					Redis GEO ট্র্যাকিংয়ে সংযুক্ত অন-ডিউটি ফ্লিট
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Modern Light 3PL Logistics Hub Banner -->
	<div class="bg-white text-slate-900 rounded-2xl p-6 lg:p-8 shadow-xs relative overflow-hidden border border-slate-200/80">
		<div class="relative z-10">
			<!-- Header of Courier Banner -->
			<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-6 border-b border-slate-100">
				<div class="flex items-center gap-3">
					<div class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 border border-[#5B4DFF]/20 flex items-center justify-center text-[#5B4DFF]">
						<Truck class="w-6 h-6" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<span class="text-lg font-bold text-slate-900 tracking-wide">
								{data?.courier_banner?.provider || 'Steadfast 3PL Logistics'}
							</span>
							<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[10px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200">
								<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
								API সক্রিয়
							</span>
						</div>
						<p class="text-xs text-slate-400 mt-0.5">
							শেষ সিঙ্ক: {data?.courier_banner?.last_synced_at || 'কিছুক্ষণ আগে'}
						</p>
					</div>
				</div>

				<div class="flex items-center gap-3">
					<Button
						variant="outline"
						class="bg-white hover:bg-slate-50 text-slate-700 border-slate-200 rounded-xl h-10 px-4 text-xs font-medium flex items-center gap-2"
						onclick={syncCourier}
						disabled={syncingCourier}
					>
						<RefreshCw class="w-3.5 h-3.5 {syncingCourier ? 'animate-spin' : ''}" />
						<span>স্ট্যাটাস সিঙ্ক করুন</span>
					</Button>
					<a href="/admin/courier-hub">
						<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-medium shadow-md shadow-[#5B4DFF]/25">
							<span>কুরিয়ার হাব দেখুন</span>
						</Button>
					</a>
				</div>
			</div>

			<!-- Metrics Grid Inside Courier Banner -->
			<div class="grid grid-cols-2 lg:grid-cols-5 gap-4 mt-6">
				<!-- Available Balance -->
				<div class="col-span-2 lg:col-span-1 bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						প্রাপ্য ব্যালেন্স
					</div>
					<div class="text-2xl font-black text-slate-900 mt-2 font-mono">
						৳{data?.courier_banner?.available_bal != null ? Number(data.courier_banner.available_bal).toLocaleString('bn-BD') : '২৪,৫৮০'}
					</div>
					<div class="text-[11px] text-emerald-600 mt-1 flex items-center gap-1 font-medium">
						<CheckCircle2 class="w-3 h-3" />
						<span>পরবর্তী সেটেলমেন্টে জমা</span>
					</div>
				</div>

				<!-- Today Bookings -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						আজকের বুকিং
					</div>
					<div class="text-2xl font-black text-blue-600 mt-2 font-mono">
						{data?.courier_banner?.today_bookings ?? '০'}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						নতুন কনসাইনমেন্ট
					</div>
				</div>

				<!-- In-Transit -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						ট্রানজিটে আছে
					</div>
					<div class="text-2xl font-black text-amber-600 mt-2 font-mono">
						{data?.courier_banner?.in_transit ?? '০'}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						ডেলিভারির পথে
					</div>
				</div>

				<!-- Delivered Today -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						সফল ডেলিভারি
					</div>
					<div class="text-2xl font-black text-emerald-600 mt-2 font-mono">
						{data?.courier_banner?.delivered_today ?? '০'}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						আজকের ক্লোজড
					</div>
				</div>

				<!-- Net COD Amount -->
				<div class="bg-slate-50 rounded-2xl p-4 border border-slate-200/60">
					<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						নেট COD কালেকশন
					</div>
					<div class="text-2xl font-black text-[#5B4DFF] mt-2 font-mono">
						৳{data?.courier_banner?.net_cod_amount != null ? Number(data.courier_banner.net_cod_amount).toLocaleString('bn-BD') : '০'}
					</div>
					<div class="text-[11px] text-slate-400 mt-1">
						ক্যাশ অন ডেলিভারি
					</div>
				</div>
			</div>
		</div>
	</div>

	<!-- Analytics Grid (Sales Trend Spline + Status Breakdown) -->
	<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- 7-Day Sales Trend (2 Columns) -->
		<Card class="lg:col-span-2 rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-base font-bold text-slate-900">
						৭ দিনের বিক্রয় চিত্র (7-Day Sales Trend)
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">
						প্রতিদিনের মোট জিএমভি ও অর্ডার সংখ্যা
					</p>
				</div>
				<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-semibold">
					সরাসরি ডাটাবেস
				</Badge>
			</CardHeader>
			<CardContent class="p-6">
				<!-- SVG Responsive Bar & Trend Chart -->
				<div class="h-64 w-full flex items-end gap-3 pt-6 pb-2">
					{#if data?.sales_trend}
						{#each data.sales_trend as point}
							{@const heightPercent = Math.max(8, Math.min(100, (point.sales / maxSales) * 100))}
							<div class="flex-1 flex flex-col items-center gap-2 h-full justify-end group">
								<!-- Tooltip on Hover -->
								<div class="opacity-0 group-hover:opacity-100 transition-opacity bg-slate-900 text-white text-[10px] rounded-lg py-1 px-2 pointer-events-none whitespace-nowrap shadow-md mb-1">
									৳{point.sales} ({point.orders} অর্ডার)
								</div>
								<!-- Animated Bar -->
								<div
									style="height: {heightPercent}%;"
									class="w-full max-w-[42px] bg-gradient-to-t from-[#5B4DFF] to-indigo-400 rounded-t-xl transition-all duration-500 group-hover:from-indigo-600 group-hover:to-[#5B4DFF] shadow-xs"
								></div>
								<!-- Day Label -->
								<div class="text-center">
									<div class="text-[11px] font-semibold text-slate-700">{point.day}</div>
									<div class="text-[9px] text-slate-400">{point.date}</div>
								</div>
							</div>
						{/each}
					{/if}
				</div>
			</CardContent>
		</Card>

		<!-- Order Status Breakdown (1 Column) -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="p-6 border-b border-slate-100">
				<CardTitle class="text-base font-bold text-slate-900">
					অর্ডার অবস্থা বিভাজন
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					চলতি সকল অর্ডারের অনুপাত
				</p>
			</CardHeader>
			<CardContent class="p-6 space-y-4">
				{#if data?.status_breakdown}
					{#each data.status_breakdown as sb}
						{@const pct = Math.round((sb.count / totalStatusOrders) * 100)}
						<div>
							<div class="flex items-center justify-between text-xs mb-1.5">
								<div class="flex items-center gap-2 font-medium text-slate-700">
									<span class="w-2.5 h-2.5 rounded-full" style="background-color: {sb.color}"></span>
									<span>{getStatusBangla(sb.status)}</span>
								</div>
								<div class="font-bold text-slate-900">
									{sb.count} ({pct}%)
								</div>
							</div>
							<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
								<div
									class="h-full rounded-full transition-all duration-500"
									style="width: {pct}%; background-color: {sb.color}"
								></div>
							</div>
						</div>
					{/each}
				{/if}
			</CardContent>
		</Card>
	</div>

	<!-- Recent Orders Live Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
			<div>
				<CardTitle class="text-base font-bold text-slate-900">
					সাম্প্রতিক অর্ডারসমূহ (Live Orders)
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					কাস্টমার ও রেস্তোরাঁ থেকে আসা নতুন অর্ডার
				</p>
			</div>
			<a href="/admin/orders">
				<Button variant="ghost" class="text-[#5B4DFF] hover:bg-violet-50 text-xs font-semibold gap-1.5 h-9 rounded-xl">
					<span>সম্পূর্ণ পাইপলাইন ওপেন করুন</span>
					<ArrowUpRight class="w-4 h-4" />
				</Button>
			</a>
		</CardHeader>
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-600 text-xs">অর্ডার নম্বর</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">কাস্টমার</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">রেস্তোরাঁ / টাইপ</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">মোট টাকা</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">পেমেন্ট</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs">অর্ডার স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-600 text-xs text-right">অ্যাকশন</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if data?.recent_orders && data.recent_orders.length > 0}
						{#each data.recent_orders as order}
							<Table.Row class="hover:bg-slate-50/50 transition-colors">
								<!-- Order Number -->
								<Table.Cell class="font-bold text-slate-900 text-xs">
									<a href="/admin/orders/{order.id}" class="text-[#5B4DFF] hover:underline flex items-center gap-1">
										<span>{order.order_number}</span>
									</a>
									<span class="text-[10px] text-slate-400 block font-normal">
										{order.created_at ? new Date(order.created_at).toLocaleTimeString('bn-BD', { hour: '2-digit', minute: '2-digit' }) : ''}
									</span>
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="text-xs">
									<div class="font-semibold text-slate-800">{order.customer_name}</div>
									<div class="text-[10px] text-slate-400">{order.customer_phone}</div>
								</Table.Cell>

								<!-- Restaurant -->
								<Table.Cell class="text-xs text-slate-700">
									<div class="font-medium">{order.restaurant_name || order.merchant_name || 'রেস্তোরাঁ'}</div>
									<Badge variant="outline" class="text-[9px] px-1.5 py-0 mt-0.5 border-slate-200 text-slate-500">
										{order.order_type}
									</Badge>
								</Table.Cell>

								<!-- Total -->
								<Table.Cell class="font-extrabold text-slate-900 text-xs">
									৳{order.grand_total ?? order.total_amount ?? 0}
								</Table.Cell>

								<!-- Payment -->
								<Table.Cell class="text-xs">
									<span class="inline-flex items-center gap-1 font-medium text-slate-700">
										{order.payment_method === 'BKASH' ? 'বিকাশ' : 'ক্যাশ অন ডেলিভারি'}
									</span>
									<span class="text-[10px] block font-semibold {order.payment_status === 'PAID' ? 'text-emerald-600' : 'text-amber-600'}">
										{order.payment_status === 'PAID' ? 'পরিশোধিত' : 'অপরিশোধিত'}
									</span>
								</Table.Cell>

								<!-- Status -->
								<Table.Cell>
									<span class="inline-block px-2.5 py-1 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(order.status)}">
										{getStatusBangla(order.status)}
									</span>
								</Table.Cell>

								<!-- Action (100% No-Popup full page link) -->
								<Table.Cell class="text-right">
									<Button
										href="/admin/orders/{order.id}"
										variant="outline"
										size="sm"
										class="rounded-xl border-slate-200 text-slate-700 hover:text-[#5B4DFF] hover:border-[#5B4DFF] h-8 px-2.5 text-xs font-medium"
									>
										<Eye class="w-3.5 h-3.5 mr-1" />
										<span>বিস্তারিত</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={7} class="text-center py-8 text-slate-400 text-xs">
								কোনো সাম্প্রতিক অর্ডার পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
