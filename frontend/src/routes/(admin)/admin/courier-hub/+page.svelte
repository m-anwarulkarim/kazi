<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Truck,
		RefreshCw,
		Copy,
		ExternalLink,
		Printer,
		CheckCircle2,
		Clock,
		Search,
		Sliders
	} from 'lucide-svelte';

	interface Consignment {
		id: number;
		order_id: number;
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
				c.tracking_code.toLowerCase().includes(q) ||
				c.consignment_id.toLowerCase().includes(q) ||
				c.order_id.toString().includes(q)
		);
	});

	onMount(() => {
		loadConsignments();
	});

	function getCourierBadgeClass(status: string): string {
		switch (status) {
			case 'PLACED':
				return 'bg-blue-50 text-blue-700 border-blue-200';
			case 'IN_TRANSIT':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'DELIVERED':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'CANCELLED':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-50 text-slate-700 border-slate-200';
		}
	}
</script>

<svelte:head>
	<title>কুরিয়ার কনসাইনমেন্ট হাব | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<Truck class="w-7 h-7 text-[#5B4DFF]" />
				<span>৩পিএল কুরিয়ার কনসাইনমেন্ট হাব (Steadfast Hub)</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				স্টিডফাস্ট এপিআই ইন্টিগ্রেশন, বুকিং কনসাইনমেন্ট ট্র্যাকিং ও চালান জেনারেশন
			</p>
		</div>

		<div class="flex items-center gap-3">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 shadow-xs h-10 px-4 flex items-center gap-2 text-xs font-medium"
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
	<div class="bg-white text-slate-900 rounded-2xl p-6 shadow-xs border border-slate-200/80">
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/60">
				<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
					প্রোভাইডার
				</div>
				<div class="text-xl font-bold text-slate-900 mt-1">
					Steadfast 3PL
				</div>
				<div class="text-xs text-emerald-600 mt-1 flex items-center gap-1 font-medium">
					<span class="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse"></span>
					<span>API কানেক্টেড</span>
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/60">
				<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
					মোট কনসাইনমেন্ট
				</div>
				<div class="text-xl font-bold text-blue-600 mt-1 font-mono">
					{total} টি
				</div>
				<div class="text-xs text-slate-400 mt-1">
					সকল ট্র্যাকড পার্সেল
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/60">
				<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
					প্রাপ্য সেটেলমেন্ট ব্যালেন্স
				</div>
				<div class="text-xl font-bold text-emerald-600 mt-1 font-mono">
					৳২৪,৫৮০
				</div>
				<div class="text-xs text-slate-400 mt-1">
					উইকলি ট্রান্সফার
				</div>
			</div>

			<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/60">
				<div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
					স্ট্যান্ডার্ড ডেলিভারি চার্জ
				</div>
				<div class="text-xl font-bold text-[#5B4DFF] mt-1 font-mono">
					৳৬০ / পার্সেল
				</div>
				<div class="text-xs text-slate-400 mt-1">
					ঢাকা সিটি রেট
				</div>
			</div>
		</div>
	</div>

	<!-- Search & Consignment Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
			<div>
				<CardTitle class="text-base font-bold text-slate-900">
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
					placeholder="ট্র্যাকিং কোড বা অর্ডার আইডি দিয়ে খুঁজুন..."
					class="pl-10 h-10 bg-slate-50 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
				/>
			</div>
		</CardHeader>
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">কনসাইনমেন্ট ID</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ট্র্যাকিং কোড</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">অর্ডার লিঙ্ক</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">কুরিয়ার</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">COD অ্যামাউন্ট</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">কুরিয়ার চার্জ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">অ্যাকশন</Table.Head>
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
							<Table.Row class="hover:bg-slate-50/50">
								<!-- Consignment ID -->
								<Table.Cell class="font-mono text-xs font-bold text-slate-900">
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
									<a href="/admin/orders/{c.order_id}" class="text-slate-700 hover:text-[#5B4DFF] hover:underline flex items-center gap-1">
										<span>অর্ডার #{c.order_id}</span>
										<ExternalLink class="w-3 h-3 text-slate-400" />
									</a>
								</Table.Cell>

								<!-- Courier -->
								<Table.Cell class="text-xs font-semibold text-slate-700">
									{c.courier_name}
								</Table.Cell>

								<!-- COD Amount -->
								<Table.Cell class="font-bold text-slate-900 text-xs">
									৳{c.cod_amount}
								</Table.Cell>

								<!-- Courier Charge -->
								<Table.Cell class="text-xs text-slate-500">
									৳{c.courier_charge}
								</Table.Cell>

								<!-- Status -->
								<Table.Cell>
									<span class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {getCourierBadgeClass(c.courier_status)}">
										{c.courier_status}
									</span>
								</Table.Cell>

								<!-- Actions (Chalan Print) -->
								<Table.Cell class="text-right">
									<Button
										variant="outline"
										size="sm"
										class="rounded-xl border-slate-200 text-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF] text-xs h-8 px-2.5"
										onclick={() => window.print()}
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
