<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		DollarSign,
		TrendingUp,
		CheckCircle2,
		Wallet,
		Download,
		MapPin
	} from 'lucide-svelte';

	interface EarningsSummary {
		today_earnings: number;
		today_deliveries: number;
		today_tips: number;
		week_earnings: number;
		week_deliveries: number;
		month_earnings: number;
		month_deliveries: number;
		pending_payout: number;
	}

	interface DeliveryOrder {
		id: string;
		order_number: string;
		delivery_address: string;
		grand_total?: number;
		total_amount?: number;
		updated_at: string;
	}

	let earnings = $state<EarningsSummary | null>(null);
	let deliveries = $state<DeliveryOrder[]>([]);
	let loading = $state(true);

	function paisa(amount: number): string {
		return (amount / 100).toFixed(0);
	}

	function downloadStatement() {
		if (!deliveries.length) {
			toast.info('ডাউনলোড করার মতো কোনো ট্রিপ হিস্ট্রি পাওয়া যায়নি');
			return;
		}
		const headers = ['Order Number', 'Delivery Address', 'Amount (BDT)', 'Date', 'Status'];
		const rows = deliveries.map(d => [
			`#${d.order_number}`,
			`"${(d.delivery_address || '').replace(/"/g, '""')}"`,
			(((d.total_amount ?? d.grand_total ?? 0) / 100)).toFixed(2),
			new Date(d.updated_at).toLocaleDateString('bn-BD'),
			'Completed'
		]);
		const csvContent = 'data:text/csv;charset=utf-8,' + [headers.join(','), ...rows.map(e => e.join(','))].join('\n');
		const encodedUri = encodeURI(csvContent);
		const link = document.createElement('a');
		link.setAttribute('href', encodedUri);
		link.setAttribute('download', `rider_earnings_statement_${new Date().toISOString().slice(0, 10)}.csv`);
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		toast.success('স্টেটমেন্ট সফলভাবে ডাউনলোড হয়েছে!');
	}

	async function loadEarnings() {
		try {
			const res = await api.get<EarningsSummary>('/logistics/drivers/earnings');
			if (res.success && res.data) {
				earnings = res.data;
			}
		} catch {
			toast.error('আয়ের তথ্য লোড করতে সমস্যা হয়েছে');
		}
	}

	async function loadDeliveries() {
		try {
			const res = await api.get<DeliveryOrder[]>('/logistics/drivers/deliveries?limit=20');
			if (res.success && Array.isArray(res.data)) {
				deliveries = res.data;
			}
		} catch {
			console.warn('Failed to load deliveries');
		}
	}

	onMount(async () => {
		await Promise.all([loadEarnings(), loadDeliveries()]);
		loading = false;
	});
</script>

<svelte:head>
	<title>উপার্জন ও হিসাব | রাইডার এক্সপ্রেস</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
					<DollarSign class="w-5 h-5" />
				</div>
				<span>উপার্জন ও পেমেন্ট হিস্ট্রি</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				ডেলিভারি ট্রিপ ফি, গ্রাহক বকশিশ (টিপ) এবং উইকলি ইনসেন্টিভ বোনাস হিসেব
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				class="h-10 rounded-xl border-slate-200 text-xs font-bold gap-2 text-slate-700 bg-white hover:bg-slate-50 cursor-pointer"
				onclick={downloadStatement}
			>
				<Download class="w-4 h-4 text-slate-500" />
				<span>স্টেটমেন্ট ডাউনলোড</span>
			</Button>
		</div>
	</div>

	{#if loading}
		<div class="py-24 text-center">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">আয়ের তথ্য লোড হচ্ছে...</p>
		</div>
	{:else}
		<!-- Top Metrics Grid -->
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
				<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">আজকের মোট আয়</span>
				<div class="text-3xl font-black text-slate-900 font-mono">৳{paisa(earnings?.today_earnings ?? 0)}</div>
				<div class="text-xs text-emerald-600 font-semibold flex items-center gap-1 pt-1">
					<CheckCircle2 class="w-3.5 h-3.5" />
					<span>{earnings?.today_deliveries ?? 0}টি ট্রিপ সম্পন্ন</span>
				</div>
			</div>

			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
				<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">এই সপ্তাহের আয়</span>
				<div class="text-3xl font-black text-[#5B4DFF] font-mono">৳{paisa(earnings?.week_earnings ?? 0)}</div>
				<div class="text-xs text-slate-500 font-medium pt-1">
					{earnings?.week_deliveries ?? 0}টি ডেলিভারি
				</div>
			</div>

			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
				<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">মাসিক মোট উপার্জন</span>
				<div class="text-3xl font-black text-slate-900 font-mono">৳{paisa(earnings?.month_earnings ?? 0)}</div>
				<div class="text-xs text-emerald-600 font-semibold flex items-center gap-1 pt-1">
					<TrendingUp class="w-3.5 h-3.5" />
					<span>{earnings?.month_deliveries ?? 0}টি ডেলিভারি এই মাসে</span>
				</div>
			</div>

			<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs space-y-1">
				<span class="text-xs font-bold text-slate-400 uppercase tracking-wider block">উত্তোলনযোগ্য ব্যালেন্স</span>
				<div class="text-3xl font-black text-amber-600 font-mono">৳{paisa(earnings?.pending_payout ?? 0)}</div>
				<div class="text-xs text-slate-500 font-medium pt-1">
					পরবর্তী পে-আউট: আগামী রবিবার
				</div>
			</div>
		</div>

		<!-- Payout Account Info Card -->
		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs flex flex-col sm:flex-row sm:items-center justify-between gap-4">
			<div class="flex items-center gap-3.5">
				<div class="w-12 h-12 rounded-xl bg-pink-50 border border-pink-100 text-pink-600 flex items-center justify-center shrink-0">
					<Wallet class="w-6 h-6" />
				</div>
				<div>
					<h3 class="text-sm font-bold text-slate-900">পে-আউট ওয়ালেট: বিকাশ পার্সোনাল</h3>
					<p class="text-xs text-slate-500 mt-0.5">প্রোফাইল সেটিংস থেকে ব্যাংক অ্যাকাউন্ট কনফিগার করুন</p>
				</div>
			</div>
			<div class="flex items-center gap-2.5 self-start sm:self-auto">
				<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 font-bold text-xs px-3 py-1">
					স্বয়ংক্রিয় উইকলি ট্রান্সফার সক্রিয়
				</Badge>
				<a href="/rider/cashout">
					<Button size="sm" class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs font-bold h-9 px-4 cursor-pointer">
						ক্যাশআউট করুন
					</Button>
				</a>
			</div>
		</div>

		<!-- Completed Deliveries Table -->
		<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs overflow-hidden">
			<div class="p-5 border-b border-slate-100 flex items-center justify-between">
				<div>
					<h2 class="text-base font-bold text-slate-900">সম্পন্ন ডেলিভারি</h2>
					<p class="text-xs text-slate-500 mt-0.5">সাম্প্রতিক সফল ডেলিভারির তালিকা</p>
				</div>
				<Badge class="bg-slate-100 text-slate-700 font-mono text-xs font-bold">
					মোট {deliveries.length}টি
				</Badge>
			</div>

			{#if deliveries.length === 0}
				<div class="p-12 text-center">
					<p class="text-sm text-slate-500">এখনো কোনো ডেলিভারি সম্পন্ন হয়নি</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left text-xs">
						<thead class="bg-slate-50 text-slate-500 uppercase tracking-wider text-[11px] font-bold border-b border-slate-100">
							<tr>
								<th class="py-3 px-5">অর্ডার নম্বর</th>
								<th class="py-3 px-5">ডেলিভারি ঠিকানা</th>
								<th class="py-3 px-5">অর্ডার মূল্য</th>
								<th class="py-3 px-5">তারিখ</th>
								<th class="py-3 px-5 text-right">স্ট্যাটাস</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#each deliveries as delivery}
								<tr class="hover:bg-slate-50/80 transition-colors">
									<td class="py-3.5 px-5 font-mono font-bold text-slate-900">#{delivery.order_number}</td>
									<td class="py-3.5 px-5 text-slate-600 max-w-[200px] truncate">
										<span class="inline-flex items-center gap-1">
											<MapPin class="w-3 h-3 text-slate-400 shrink-0" />
											{delivery.delivery_address ?? 'N/A'}
										</span>
									</td>
									<td class="py-3.5 px-5 font-mono font-bold text-[#5B4DFF]">
										৳{(((delivery.total_amount ?? delivery.grand_total ?? 0) / 100)).toFixed(0)}
									</td>
									<td class="py-3.5 px-5 text-slate-500 font-medium">
										{new Date(delivery.updated_at).toLocaleDateString('bn-BD')}
									</td>
									<td class="py-3.5 px-5 text-right">
										<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
											সম্পন্ন
										</Badge>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>
	{/if}
</div>
