<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { printContent } from '$lib/utils/print';
	import {
		Truck,
		RefreshCw,
		Copy,
		ExternalLink,
		Printer,
		CheckCircle2,
		Clock,
		Search,
		Sliders,
		PackageCheck,
		WalletCards
	} from 'lucide-svelte';

	interface Consignment {
		id: string;
		order_id: string;
		courier_name: string;
		consignment_id: string;
		tracking_code: string;
		courier_status: string;
		cod_amount: number;
		courier_charge: number;
		created_at: string;
	}

	interface ConsignmentsResponse {
		consignments: Consignment[];
		total: number;
	}

	let loading = $state(true);
	let syncing = $state(false);
	let consignments = $state<Consignment[]>([]);
	let total = $state(0);
	let searchQuery = $state('');

	async function loadConsignments() {
		try {
			loading = true;
			const res = await api.get<ConsignmentsResponse>('/admin/courier/consignments?page=1&limit=50');
			if (res.success && res.data) {
				consignments = res.data.consignments || [];
				total = res.data.total;
			} else {
				toast.error('কনসাইনমেন্ট তালিকা লোড করতে সমস্যা হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			loading = false;
		}
	}

	async function syncWith3PL() {
		try {
			syncing = true;
			const res = await api.post('/admin/courier/sync', {});
			if (res.success) {
				toast.success('Steadfast 3PL কুরিয়ার স্ট্যাটাস সফলভাবে সিঙ্ক হয়েছে!');
				await loadConsignments();
			} else {
				toast.error('সিঙ্ক ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সিঙ্ক করার সময় সমস্যা হয়েছে');
		} finally {
			syncing = false;
		}
	}

	function copyText(txt: string, label: string) {
		navigator.clipboard.writeText(txt);
		toast.success(`${label} কপি করা হয়েছে: ${txt}`);
	}

	let filteredConsignments = $derived.by(() => {
		if (!searchQuery.trim()) return consignments;
		const q = searchQuery.toLowerCase();
		return consignments.filter(
			(c) =>
				(c.tracking_code || '').toLowerCase().includes(q) ||
				(c.consignment_id || '').toLowerCase().includes(q) ||
				(c.order_id || '').toLowerCase().includes(q) ||
				(c.courier_status || '').toLowerCase().includes(q)
		);
	});

	// Dynamic stats from consignments
	let totalSettlementBalance = $derived.by(() => {
		const totalPaisa = consignments.reduce((sum, c) => sum + (c.cod_amount || 0), 0);
		return totalPaisa / 100;
	});

	let inTransitCount = $derived.by(() => {
		return consignments.filter((c) =>
			['in_transit', 'placed', 'picked_up'].includes((c.courier_status || '').toLowerCase())
		).length;
	});

	let deliveredCount = $derived.by(() => {
		return consignments.filter((c) => (c.courier_status || '').toLowerCase() === 'delivered').length;
	});

	onMount(() => {
		loadConsignments();
	});

	function getCourierBadge(status: string): { label: string; class: string } {
		const s = (status || '').toLowerCase();
		switch (s) {
			case 'placed':
				return {
					label: 'বুকড / প্রস্তুত',
					class: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/40 dark:text-blue-400'
				};
			case 'in_transit':
				return {
					label: 'ইন-ট্রানজিট',
					class: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-400'
				};
			case 'delivered':
				return {
					label: 'ডেলিভার্ড',
					class: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-400'
				};
			case 'cancelled':
				return {
					label: 'বাতিল',
					class: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-400'
				};
			default:
				return {
					label: status.toUpperCase(),
					class: 'bg-slate-50 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300'
				};
		}
	}

	function printChalan(c: Consignment) {
		const cod = ((c.cod_amount || 0) / 100).toLocaleString();
		const charge = ((c.courier_charge || 0) / 100).toLocaleString();
		const dateStr = new Date(c.created_at || Date.now()).toLocaleString('bn-BD', {
			dateStyle: 'medium',
			timeStyle: 'short'
		});
		const badge = getCourierBadge(c.courier_status);

		const html = `
			<div class="center">
				<div class="big">KAZI SuperApp</div>
				<div class="small">৩পিএল কুরিয়ার চালান ও ডেলিভারি স্লিপ</div>
			</div>
			<hr class="divider" />
			<div class="row">
				<span class="left">কুরিয়ার প্রোভাইডার:</span>
				<span class="right bold">${(c.courier_name || 'STEADFAST').toUpperCase()} 3PL</span>
			</div>
			<div class="row">
				<span class="left">কনসাইনমেন্ট ID:</span>
				<span class="right mono bold">${c.consignment_id}</span>
			</div>
			<div class="row">
				<span class="left">ট্র্যাকিং কোড:</span>
				<span class="right mono bold">${c.tracking_code}</span>
			</div>
			<div class="row">
				<span class="left">অর্ডার রেফারেন্স:</span>
				<span class="right mono">#${(c.order_id || '').slice(0, 8)}</span>
			</div>
			<div class="row">
				<span class="left">বুকিং তারিখ:</span>
				<span class="right">${dateStr}</span>
			</div>
			<hr class="divider" />
			<div class="total-row">
				<span>সংগ্রহযোগ্য COD:</span>
				<span>৳${cod}</span>
			</div>
			<div class="row small">
				<span class="left">কুরিয়ার সার্ভিস চার্জ:</span>
				<span class="right">৳${charge}</span>
			</div>
			<div class="row small">
				<span class="left">ডেলিভারি স্ট্যাটাস:</span>
				<span class="right bold">${badge.label}</span>
			</div>
			<hr class="divider" />
			<div class="center" style="margin: 8px 0;">
				<div class="pin-box">${c.tracking_code}</div>
			</div>
			<div class="footer">
				পার্সেল ডেলিভারি ও হ্যান্ডওভার কপি<br/>
				সারাদেশে দ্রুততম হোম ডেলিভারি | Kazi Logistics
			</div>
		`;

		printContent(html, `চালান #${c.consignment_id}`);
	}
</script>

<svelte:head>
	<title>কুরিয়ার কনসাইনমেন্ট হাব | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<Truck class="w-7 h-7 text-[#5B4DFF]" />
				<span>৩পিএল কুরিয়ার কনসাইনমেন্ট হাব (Steadfast Hub)</span>
			</h1>
			<p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
				স্টিডফাস্ট এপিআই ইন্টিগ্রেশন, ওয়ান-ক্লিক পার্সেল বুকিং, ট্র্যাকিং কোড ও চালান জেনারেশন
			</p>
		</div>

		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 shadow-xs h-10 px-4 flex items-center gap-2 text-xs font-medium"
				onclick={syncWith3PL}
				disabled={syncing}
			>
				<RefreshCw class="w-3.5 h-3.5 {syncing ? 'animate-spin' : ''}" />
				<span>৩পিএল লাইভ সিঙ্ক</span>
			</Button>

			<a href="/admin/settings/courier">
				<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-medium shadow-md shadow-[#5B4DFF]/25 flex items-center gap-2">
					<Sliders class="w-3.5 h-3.5" />
					<span>কুরিয়ার API সেটিংস</span>
				</Button>
			</a>
		</div>
	</div>

	<!-- Top Modern Light Banner -->
	<div class="bg-white dark:bg-slate-900 text-slate-900 dark:text-white rounded-2xl p-6 shadow-xs border border-slate-200/80 dark:border-slate-800">
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
					প্রোভাইডার
				</div>
				<div class="text-xl font-bold text-slate-900 dark:text-white mt-1">
					Steadfast 3PL
				</div>
				<div class="text-xs text-emerald-600 dark:text-emerald-400 mt-1 flex items-center gap-1 font-medium">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
					<span>API কানেক্টেড</span>
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
					মোট কনসাইনমেন্ট
				</div>
				<div class="text-xl font-bold text-blue-600 dark:text-blue-400 mt-1 font-mono">
					{total} টি
				</div>
				<div class="text-xs text-slate-400 mt-1">
					ইন-ট্রানজিট: {inTransitCount} | ডেলিভার্ড: {deliveredCount}
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
					প্রাপ্য COD ব্যালেন্স
				</div>
				<div class="text-xl font-bold text-emerald-600 dark:text-emerald-400 mt-1 font-mono">
					৳{totalSettlementBalance.toLocaleString()}
				</div>
				<div class="text-xs text-slate-400 mt-1">
					৩পিএল কালেকশন হিসেব
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/60 dark:border-slate-700">
				<div class="text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
					স্ট্যান্ডার্ড ডেলিভারি চার্জ
				</div>
				<div class="text-xl font-bold text-[#5B4DFF] mt-1 font-mono">
					৳৬০ / পার্সেল
				</div>
				<div class="text-xs text-slate-400 mt-1">
					ঢাকা ও সাব-আরবান রেট
				</div>
			</div>
		</div>
	</div>

	<!-- Search & Consignment Table Card -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
			<div>
				<CardTitle class="text-base font-bold text-slate-900 dark:text-white">
					সকল কনসাইনমেন্ট তালিকা
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					কুরিয়ার বুকিং, ট্র্যাকিং কোড ও ডেলিভারি স্ট্যাটাস
				</p>
			</div>

			<div class="relative w-full sm:w-80">
				<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
				<Input
					bind:value={searchQuery}
					placeholder="ট্র্যাকিং কোড বা অর্ডার দিয়ে খুঁজুন..."
					class="pl-10 h-10 bg-slate-50 dark:bg-slate-800 border-slate-200/80 dark:border-slate-700 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
				/>
			</div>
		</CardHeader>
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 dark:bg-slate-800/50 border-b border-slate-100 dark:border-slate-800">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">কনসাইনমেন্ট ID</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">ট্র্যাকিং কোড</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">অর্ডার লিঙ্ক</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">কুরিয়ার</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">COD অ্যামাউন্ট</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">কুরিয়ার চার্জ</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs">স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-700 dark:text-slate-300 text-xs text-right">অ্যাকশন</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={8} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>কনসাইনমেন্ট লোড হচ্ছে...</span>
							</Table.Cell>
						</Table.Row>
					{:else if filteredConsignments.length > 0}
						{#each filteredConsignments as c}
							{@const badge = getCourierBadge(c.courier_status)}
							<Table.Row class="hover:bg-slate-50/50 dark:hover:bg-slate-800/40">
								<!-- Consignment ID -->
								<Table.Cell class="font-mono text-xs font-bold text-slate-900 dark:text-white">
									{c.consignment_id}
								</Table.Cell>

								<!-- Tracking Code -->
								<Table.Cell class="text-xs">
									<button
										type="button"
										onclick={() => copyText(c.tracking_code, 'ট্র্যাকিং কোড')}
										class="font-mono font-bold text-[#5B4DFF] hover:underline flex items-center gap-1.5"
									>
										<span>{c.tracking_code}</span>
										<Copy class="w-3 h-3 text-slate-400" />
									</button>
								</Table.Cell>

								<!-- Order Link -->
								<Table.Cell class="text-xs font-medium">
									<a
										href="/admin/orders/{c.order_id}"
										class="font-mono text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] hover:underline flex items-center gap-1"
										title={c.order_id}
									>
										<span>#{c.order_id.slice(0, 8)}...</span>
										<ExternalLink class="w-3 h-3 text-slate-400" />
									</a>
								</Table.Cell>

								<!-- Courier -->
								<Table.Cell class="text-xs font-semibold text-slate-700 dark:text-slate-300 uppercase">
									{c.courier_name}
								</Table.Cell>

								<!-- COD Amount (divided by 100 from paisa) -->
								<Table.Cell class="font-bold text-slate-900 dark:text-white text-xs">
									৳{((c.cod_amount || 0) / 100).toLocaleString()}
								</Table.Cell>

								<!-- Courier Charge (divided by 100 from paisa) -->
								<Table.Cell class="text-xs text-slate-500 dark:text-slate-400">
									৳{((c.courier_charge || 0) / 100).toLocaleString()}
								</Table.Cell>

								<!-- Status Badge -->
								<Table.Cell>
									<span class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {badge.class}">
										{badge.label}
									</span>
								</Table.Cell>

								<!-- Actions (Chalan Print) -->
								<Table.Cell class="text-right">
									<Button
										variant="outline"
										size="sm"
										class="rounded-xl border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300 hover:border-[#5B4DFF] hover:text-[#5B4DFF] text-xs h-8 px-2.5"
										onclick={() => printChalan(c)}
									>
										<Printer class="w-3.5 h-3.5 mr-1" />
										<span>চালান প্রিন্ট</span>
									</Button>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={8} class="text-center py-12 text-slate-400 text-xs">
								কোনো কুরিয়ার কনসাইনমেন্ট পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
