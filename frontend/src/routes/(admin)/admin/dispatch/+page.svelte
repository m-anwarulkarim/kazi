<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Bike,
		Car,
		Package,
		ShoppingBag,
		Radio,
		RefreshCw,
		Plus,
		Phone,
		MapPin,
		Star,
		CheckCircle2,
		UserCheck,
		Search,
		X,
		KeyRound,
		Clock,
		Loader2
	} from 'lucide-svelte';

	interface DispatchDriver {
		id: string;
		full_name: string;
		phone: string;
		status: string;
		vehicle_type: string;
		vehicle_number: string;
		rating_avg: number;
		total_deliveries: number;
	}

	let loading = $state(true);
	let refreshing = $state(false);
	let autoRefresh = $state(true);
	let activeTab = $state<'orders' | 'rides' | 'parcels'>('orders');
	let onlyUnassigned = $state(false);
	let searchQuery = $state('');

	let stats = $state({
		online_drivers: 0,
		busy_drivers: 0,
		total_drivers: 0,
		unassigned_orders: 0,
		unassigned_rides: 0,
		unassigned_parcels: 0
	});
	let drivers = $state<DispatchDriver[]>([]);
	let orders = $state<any[]>([]);
	let rides = $state<any[]>([]);
	let parcels = $state<any[]>([]);

	// Selected driver per entity ID for 1-click assignment
	let selectedDriverMap = $state<Record<string, string>>({});
	let assigningId = $state<string | null>(null);

	// Manual Booking Modal
	let showBookModal = $state(false);
	let bookMode = $state<'ride' | 'parcel'>('ride');
	let bookingSubmitting = $state(false);

	let rideForm = $state({
		customer_phone: '',
		vehicle_type: 'bike',
		pickup_address: 'ধানমন্ডি ২৭, ঢাকা',
		dropoff_address: 'বনানী ১১, ঢাকা',
		payment_method: 'cash',
		driver_id: ''
	});

	let parcelForm = $state({
		sender_name: '',
		sender_phone: '',
		pickup_address: 'ধানমন্ডি ২৭, ঢাকা',
		receiver_name: '',
		receiver_phone: '',
		dropoff_address: 'গুলশান ২, ঢাকা',
		parcel_category: 'document',
		weight_kg: 1.0,
		cod_amount_bdt: 0,
		is_fragile: false,
		driver_id: '',
		notes: ''
	});

	let pollTimer: ReturnType<typeof setInterval> | null = null;

	function formatBDT(paisa?: number): string {
		return '৳' + Math.round(Number(paisa || 0) / 100).toLocaleString('bn-BD');
	}

	function driverOptionLabel(d: DispatchDriver): string {
		const icon = d.status === 'online' ? '🟢' : d.status === 'busy' ? '🟡' : '⚪';
		return `${icon} ${d.full_name} (${d.vehicle_type}${d.vehicle_number ? ' · ' + d.vehicle_number : ''}) ★${Number(d.rating_avg || 5).toFixed(1)}`;
	}

	let filteredOrders = $derived.by(() => {
		return orders.filter((o) => {
			if (onlyUnassigned && (o.driver_id || ['delivered', 'cancelled'].includes((o.status || '').toLowerCase()))) {
				return false;
			}
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					String(o.order_number || '').toLowerCase().includes(q) ||
					String(o.customer_name || '').toLowerCase().includes(q) ||
					String(o.merchant_name || '').toLowerCase().includes(q) ||
					String(o.driver_name || '').toLowerCase().includes(q)
				);
			}
			return true;
		});
	});

	let filteredRides = $derived.by(() => {
		return rides.filter((r) => {
			if (onlyUnassigned && (r.driver_id || r.status !== 'requested')) return false;
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					String(r.passenger_name || '').toLowerCase().includes(q) ||
					String(r.pickup_address || '').toLowerCase().includes(q) ||
					String(r.dropoff_address || '').toLowerCase().includes(q) ||
					String(r.driver_name || '').toLowerCase().includes(q)
				);
			}
			return true;
		});
	});

	let filteredParcels = $derived.by(() => {
		return parcels.filter((p) => {
			if (onlyUnassigned && (p.driver_id || p.status !== 'placed')) return false;
			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase();
				return (
					String(p.tracking_code || '').toLowerCase().includes(q) ||
					String(p.sender_name || '').toLowerCase().includes(q) ||
					String(p.receiver_name || '').toLowerCase().includes(q) ||
					String(p.driver_name || '').toLowerCase().includes(q)
				);
			}
			return true;
		});
	});

	async function loadOverview(silent = false) {
		if (!silent) refreshing = true;
		try {
			const res = await api.get<any>('/admin/dispatch/overview');
			if (res.success && res.data) {
				stats = res.data.stats || stats;
				drivers = res.data.drivers || [];
				orders = res.data.orders || [];
				rides = res.data.rides || [];
				parcels = res.data.parcels || [];

				// Pre-select best online driver as default for unassigned items
				const defaultDriverId = drivers.find((d) => d.status === 'online')?.id || drivers[0]?.id || '';
				if (defaultDriverId) {
					for (const o of orders) {
						if (!selectedDriverMap[o.id]) selectedDriverMap[o.id] = o.driver_id || defaultDriverId;
					}
					for (const r of rides) {
						if (!selectedDriverMap[r.id]) selectedDriverMap[r.id] = r.driver_id || defaultDriverId;
					}
					for (const p of parcels) {
						if (!selectedDriverMap[p.id]) selectedDriverMap[p.id] = p.driver_id || defaultDriverId;
					}
				}
			}
		} catch {
			if (!silent) toast.error('ডিসপ্যাচ ডাটা লোড করা যায়নি');
		} finally {
			loading = false;
			refreshing = false;
		}
	}

	async function assignRider(entityType: 'order' | 'ride' | 'parcel', entityId: string) {
		const driverId = selectedDriverMap[entityId];
		if (!driverId) {
			toast.error('অনুগ্রহ করে একজন রাইডার নির্বাচন করুন');
			return;
		}
		assigningId = entityId;
		try {
			const res = await api.post('/admin/dispatch/assign', {
				entity_type: entityType,
				entity_id: entityId,
				driver_id: driverId
			});
			if (res.success) {
				toast.success(res.message || 'রাইডার সফলভাবে অ্যাসাইন হয়েছে!');
				await loadOverview(true);
			} else {
				toast.error(res.error || 'অ্যাসাইন করা যায়নি');
			}
		} finally {
			assigningId = null;
		}
	}

	async function submitManualBooking() {
		bookingSubmitting = true;
		try {
			if (bookMode === 'ride') {
				if (!rideForm.pickup_address.trim() || !rideForm.dropoff_address.trim()) {
					toast.error('পিকআপ ও গন্তব্যের ঠিকানা দিন');
					return;
				}
				const res = await api.post<any>('/admin/dispatch/book-ride', rideForm);
				if (res.success && res.data) {
					toast.success(`রাইড বুকিং সফল! স্টার্ট PIN: ${res.data.start_pin}`);
					showBookModal = false;
					activeTab = 'rides';
					await loadOverview(true);
				} else {
					toast.error(res.error || 'রাইড বুক করা যায়নি');
				}
			} else {
				if (!parcelForm.receiver_name.trim() || !parcelForm.receiver_phone.trim() || !parcelForm.dropoff_address.trim()) {
					toast.error('প্রাপকের নাম, ফোন ও ঠিকানা দিন');
					return;
				}
				const res = await api.post<any>('/admin/dispatch/book-parcel', parcelForm);
				if (res.success && res.data) {
					toast.success(`পার্সেল বুকিং সফল (#${res.data.tracking_code})! পিকআপ PIN: ${res.data.pickup_pin}`);
					showBookModal = false;
					activeTab = 'parcels';
					await loadOverview(true);
				} else {
					toast.error(res.error || 'পার্সেল বুক করা যায়নি');
				}
			}
		} finally {
			bookingSubmitting = false;
		}
	}

	onMount(async () => {
		await loadOverview(false);
		pollTimer = setInterval(() => {
			if (autoRefresh) loadOverview(true);
		}, 8000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

<svelte:head>
	<title>অ্যাডমিন ডিসপ্যাচ কন্ট্রোল সেন্টার | KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Top Command Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
				<Bike class="w-7 h-7 text-[#5B4DFF]" />
				<span>অ্যাডমিন ডিসপ্যাচ কন্ট্রোল সেন্টার</span>
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				ফুড অর্ডার, প্যাসেঞ্জার রাইড ও পার্সেল — সব ভার্টিক্যালে ১-ক্লিক ম্যানুয়াল রাইডার অ্যাসাইন ও ফোন বুকিং
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button
				onclick={() => (showBookModal = true)}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black h-9 px-4 cursor-pointer shadow-sm"
			>
				<Plus class="w-4 h-4 mr-1.5" /> নতুন রাইডার বুক করুন
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={() => (autoRefresh = !autoRefresh)}
				class="rounded-xl text-xs h-9 cursor-pointer"
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" /> অটো: {autoRefresh ? 'চালু' : 'বন্ধ'}
			</Button>
			<Button
				variant="outline"
				size="icon"
				onclick={() => loadOverview(false)}
				disabled={refreshing}
				class="h-9 w-9 rounded-xl cursor-pointer"
			>
				<RefreshCw class="w-4 h-4 {refreshing ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- 5 Live KPI Cards -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-3.5">
		<Card class="rounded-2xl border-emerald-200/80 bg-emerald-50/40">
			<CardContent class="p-4">
				<p class="text-[11px] font-bold text-emerald-700 flex items-center gap-1">
					<Radio class="w-3.5 h-3.5 animate-pulse" /> অনলাইন রাইডার
				</p>
				<p class="text-2xl font-black text-emerald-700 font-mono mt-1">{stats.online_drivers}</p>
				<p class="text-[10px] text-slate-500">মোট ফ্লিট: {stats.total_drivers}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/40">
			<CardContent class="p-4">
				<p class="text-[11px] font-bold text-amber-700">ব্যস্ত রাইডার</p>
				<p class="text-2xl font-black text-amber-700 font-mono mt-1">{stats.busy_drivers}</p>
				<p class="text-[10px] text-slate-500">ট্রিপ/ডেলিভারিতে আছে</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200">
			<CardContent class="p-4">
				<p class="text-[11px] font-bold text-slate-600">অ্যাসাইন বাকি অর্ডার</p>
				<p class="text-2xl font-black text-[#5B4DFF] font-mono mt-1">{stats.unassigned_orders}</p>
				<p class="text-[10px] text-slate-500">মোট: {orders.length}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200">
			<CardContent class="p-4">
				<p class="text-[11px] font-bold text-slate-600">অ্যাসাইন বাকি রাইড</p>
				<p class="text-2xl font-black text-indigo-600 font-mono mt-1">{stats.unassigned_rides}</p>
				<p class="text-[10px] text-slate-500">মোট: {rides.length}</p>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200">
			<CardContent class="p-4">
				<p class="text-[11px] font-bold text-slate-600">অ্যাসাইন বাকি পার্সেল</p>
				<p class="text-2xl font-black text-rose-600 font-mono mt-1">{stats.unassigned_parcels}</p>
				<p class="text-[10px] text-slate-500">মোট: {parcels.length}</p>
			</CardContent>
		</Card>
	</div>

	<!-- Tabs + Search + Filter -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-3">
		<div class="flex items-center gap-2 flex-wrap">
			<button
				type="button"
				onclick={() => (activeTab = 'orders')}
				class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'orders'
					? 'bg-[#5B4DFF] text-white shadow-sm'
					: 'bg-white text-slate-700 border border-slate-200'}"
			>
				<ShoppingBag class="w-3.5 h-3.5" /> ফুড অর্ডার ({orders.length})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'rides')}
				class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'rides'
					? 'bg-[#5B4DFF] text-white shadow-sm'
					: 'bg-white text-slate-700 border border-slate-200'}"
			>
				<Car class="w-3.5 h-3.5" /> প্যাসেঞ্জার রাইডস ({rides.length})
			</button>
			<button
				type="button"
				onclick={() => (activeTab = 'parcels')}
				class="px-4 py-2 rounded-xl text-xs font-black flex items-center gap-1.5 cursor-pointer transition-all {activeTab === 'parcels'
					? 'bg-[#5B4DFF] text-white shadow-sm'
					: 'bg-white text-slate-700 border border-slate-200'}"
			>
				<Package class="w-3.5 h-3.5" /> পার্সেল ও মার্চেন্ট ({parcels.length})
			</button>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<div class="relative">
				<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
				<input
					bind:value={searchQuery}
					placeholder="সার্চ করুন (নম্বর, নাম, ঠিকানা)..."
					class="h-9 pl-8 pr-3 rounded-xl border border-slate-200 bg-white text-xs w-56"
				/>
			</div>
			<label class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-700 px-3 py-2 rounded-xl bg-white border border-slate-200 cursor-pointer">
				<input type="checkbox" bind:checked={onlyUnassigned} />
				<span>শুধু অ্যাসাইন বাকি</span>
			</label>
		</div>
	</div>

	<!-- Operations Lists -->
	{#if loading}
		<div class="py-16 text-center bg-white rounded-3xl border border-slate-200">
			<Loader2 class="w-8 h-8 animate-spin text-[#5B4DFF] mx-auto" />
			<p class="text-xs text-slate-500 mt-2">ডিসপ্যাচ বোর্ড লোড হচ্ছে...</p>
		</div>
	{:else if activeTab === 'orders'}
		<div class="space-y-3">
			{#if filteredOrders.length === 0}
				<div class="py-12 text-center bg-white rounded-3xl border border-slate-200 text-xs text-slate-500">
					কোনো অর্ডার পাওয়া যায়নি।
				</div>
			{:else}
				{#each filteredOrders as o}
					{@const isDone = ['delivered', 'cancelled'].includes((o.status || '').toLowerCase())}
					<Card class="rounded-2xl border-slate-200/80 shadow-xs">
						<CardContent class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
							<div class="space-y-1.5 min-w-0 flex-1">
								<div class="flex items-center gap-2 flex-wrap">
									<a href="/admin/orders/{o.id}" class="font-mono text-sm font-black text-[#5B4DFF] hover:underline">
										#{o.order_number}
									</a>
									<Badge variant="outline" class="text-[10px] uppercase font-bold">{o.status}</Badge>
									<span class="text-xs font-black font-mono text-slate-800">{formatBDT(o.total_amount)}</span>
									{#if o.handover_pin}
										<span class="text-[10px] font-mono bg-amber-50 text-amber-800 px-2 py-0.5 rounded-md font-bold">PIN: {o.handover_pin}</span>
									{/if}
								</div>
								<p class="text-xs text-slate-700">
									<b>{o.merchant_name}</b> → <b>{o.customer_name}</b> ({o.customer_phone})
								</p>
								<p class="text-[11px] text-slate-500 truncate flex items-center gap-1">
									<MapPin class="w-3 h-3 text-slate-400 shrink-0" /> {o.delivery_address}
								</p>
							</div>

							<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2 shrink-0">
								{#if o.driver_id}
									<div class="px-3 py-1.5 rounded-xl bg-emerald-50 border border-emerald-200 text-[11px] font-bold text-emerald-800 flex items-center gap-1.5">
										<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
										<span>{o.driver_name || 'Assigned'}</span>
										{#if o.driver_phone}
											<a href="tel:{o.driver_phone}" class="text-emerald-700 underline ml-1"><Phone class="w-3 h-3 inline" /></a>
										{/if}
									</div>
								{:else}
									<Badge class="bg-rose-50 text-rose-600 border-rose-200 text-[10px] font-bold">রাইডার নেই</Badge>
								{/if}

								{#if !isDone}
									<select
										bind:value={selectedDriverMap[o.id]}
										class="h-9 px-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs max-w-[230px]"
									>
										<option value="">রাইডার নির্বাচন করুন</option>
										{#each drivers as d}
											<option value={d.id}>{driverOptionLabel(d)}</option>
										{/each}
									</select>
									<Button
										size="sm"
										onclick={() => assignRider('order', o.id)}
										disabled={assigningId === o.id}
										class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
									>
										<UserCheck class="w-3.5 h-3.5 mr-1" />
										{o.driver_id ? 'পরিবর্তন' : 'অ্যাসাইন'}
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			{/if}
		</div>
	{:else if activeTab === 'rides'}
		<div class="space-y-3">
			{#if filteredRides.length === 0}
				<div class="py-12 text-center bg-white rounded-3xl border border-slate-200 text-xs text-slate-500">
					কোনো প্যাসেঞ্জার রাইড পাওয়া যায়নি।
				</div>
			{:else}
				{#each filteredRides as r}
					{@const isDone = ['completed', 'cancelled'].includes((r.status || '').toLowerCase())}
					<Card class="rounded-2xl border-slate-200/80 shadow-xs">
						<CardContent class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
							<div class="space-y-1.5 min-w-0 flex-1">
								<div class="flex items-center gap-2 flex-wrap">
									<Badge class="bg-indigo-50 text-indigo-700 border-indigo-200 text-[10px] uppercase font-black">{r.vehicle_type}</Badge>
									<Badge variant="outline" class="text-[10px] uppercase font-bold">{r.status}</Badge>
									<span class="text-xs font-black font-mono text-emerald-700">{formatBDT(r.total_fare)}</span>
									{#if r.start_pin}
										<span class="text-[10px] font-mono bg-amber-50 text-amber-800 px-2 py-0.5 rounded-md font-bold">
											<KeyRound class="w-3 h-3 inline mr-0.5" />PIN: {r.start_pin}
										</span>
									{/if}
								</div>
								<p class="text-xs text-slate-700">
									প্যাসেঞ্জার: <b>{r.passenger_name}</b> ({r.passenger_phone || 'N/A'})
								</p>
								<p class="text-[11px] text-slate-500 truncate">
									{r.pickup_address} → {r.dropoff_address}
								</p>
							</div>

							<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2 shrink-0">
								{#if r.driver_id}
									<div class="px-3 py-1.5 rounded-xl bg-emerald-50 border border-emerald-200 text-[11px] font-bold text-emerald-800 flex items-center gap-1.5">
										<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
										<span>{r.driver_name || 'Assigned'}</span>
									</div>
								{:else}
									<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] font-bold">ড্রাইভার অপেক্ষমাণ</Badge>
								{/if}

								{#if !isDone}
									<select
										bind:value={selectedDriverMap[r.id]}
										class="h-9 px-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs max-w-[230px]"
									>
										<option value="">ড্রাইভার নির্বাচন করুন</option>
										{#each drivers as d}
											<option value={d.id}>{driverOptionLabel(d)}</option>
										{/each}
									</select>
									<Button
										size="sm"
										onclick={() => assignRider('ride', r.id)}
										disabled={assigningId === r.id}
										class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
									>
										<UserCheck class="w-3.5 h-3.5 mr-1" />
										{r.driver_id ? 'পরিবর্তন' : 'অ্যাসাইন'}
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			{/if}
		</div>
	{:else}
		<div class="space-y-3">
			{#if filteredParcels.length === 0}
				<div class="py-12 text-center bg-white rounded-3xl border border-slate-200 text-xs text-slate-500">
					কোনো পার্সেল পাওয়া যায়নি।
				</div>
			{:else}
				{#each filteredParcels as p}
					{@const isDone = ['delivered', 'cancelled'].includes((p.status || '').toLowerCase())}
					<Card class="rounded-2xl border-slate-200/80 shadow-xs">
						<CardContent class="p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
							<div class="space-y-1.5 min-w-0 flex-1">
								<div class="flex items-center gap-2 flex-wrap">
									<span class="font-mono text-sm font-black text-[#5B4DFF]">#{p.tracking_code}</span>
									<Badge variant="outline" class="text-[10px] uppercase font-bold">{p.booked_by_role || 'customer'}</Badge>
									<Badge variant="outline" class="text-[10px] uppercase font-bold">{p.status}</Badge>
									<span class="text-xs font-black font-mono text-emerald-700">ফি: {formatBDT(p.delivery_fee)}</span>
									{#if Number(p.cod_amount) > 0}
										<span class="text-[10px] font-mono bg-amber-50 text-amber-800 px-2 py-0.5 rounded-md font-bold">COD: {formatBDT(p.cod_amount)}</span>
									{/if}
								</div>
								<p class="text-xs text-slate-700">
									<b>{p.sender_name}</b> → <b>{p.receiver_name}</b> ({p.receiver_phone})
								</p>
								<p class="text-[11px] text-slate-500 truncate">
									{p.pickup_address} → {p.dropoff_address}
								</p>
							</div>

							<div class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2 shrink-0">
								{#if p.driver_id}
									<div class="px-3 py-1.5 rounded-xl bg-emerald-50 border border-emerald-200 text-[11px] font-bold text-emerald-800 flex items-center gap-1.5">
										<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
										<span>{p.driver_name || 'Assigned'}</span>
									</div>
								{:else}
									<Badge class="bg-rose-50 text-rose-600 border-rose-200 text-[10px] font-bold">রাইডার নেই</Badge>
								{/if}

								{#if !isDone}
									<select
										bind:value={selectedDriverMap[p.id]}
										class="h-9 px-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs max-w-[230px]"
									>
										<option value="">রাইডার নির্বাচন করুন</option>
										{#each drivers as d}
											<option value={d.id}>{driverOptionLabel(d)}</option>
										{/each}
									</select>
									<Button
										size="sm"
										onclick={() => assignRider('parcel', p.id)}
										disabled={assigningId === p.id}
										class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
									>
										<UserCheck class="w-3.5 h-3.5 mr-1" />
										{p.driver_id ? 'পরিবর্তন' : 'অ্যাসাইন'}
									</Button>
								{/if}
							</div>
						</CardContent>
					</Card>
				{/each}
			{/if}
		</div>
	{/if}
</div>

<!-- ADMIN MANUAL BOOKING MODAL -->
{#if showBookModal}
	<div class="fixed inset-0 z-50 bg-black/50 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white rounded-3xl border border-slate-200 shadow-2xl w-full max-w-lg overflow-hidden">
			<div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
				<h2 class="text-base font-black text-slate-900">অ্যাডমিন ম্যানুয়াল রাইডার বুকিং</h2>
				<button type="button" onclick={() => (showBookModal = false)} class="w-8 h-8 rounded-xl hover:bg-slate-100 flex items-center justify-center cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-6 space-y-4 text-xs">
				<div class="grid grid-cols-2 gap-2">
					<button
						type="button"
						onclick={() => (bookMode = 'ride')}
						class="py-2.5 rounded-xl font-black cursor-pointer {bookMode === 'ride'
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-700'}"
					>
						<Car class="w-4 h-4 inline mr-1" /> প্যাসেঞ্জার রাইড
					</button>
					<button
						type="button"
						onclick={() => (bookMode = 'parcel')}
						class="py-2.5 rounded-xl font-black cursor-pointer {bookMode === 'parcel'
							? 'bg-[#5B4DFF] text-white'
							: 'bg-slate-100 text-slate-700'}"
					>
						<Package class="w-4 h-4 inline mr-1" /> পার্সেল রাইডার
					</button>
				</div>

				{#if bookMode === 'ride'}
					<div class="space-y-3">
						<div class="grid grid-cols-2 gap-2">
							<input bind:value={rideForm.customer_phone} placeholder="কাস্টমারের ফোন (ঐচ্ছিক)" class="h-10 px-3 rounded-xl border bg-slate-50" />
							<select bind:value={rideForm.vehicle_type} class="h-10 px-3 rounded-xl border bg-white">
								<option value="bike">বাইক</option>
								<option value="car">কার</option>
								<option value="premium">প্রিমিয়াম</option>
								<option value="shuttle">শাটল</option>
							</select>
						</div>
						<input bind:value={rideForm.pickup_address} placeholder="পিকআপ ঠিকানা *" class="w-full h-10 px-3 rounded-xl border bg-slate-50" />
						<input bind:value={rideForm.dropoff_address} placeholder="গন্তব্য ঠিকানা *" class="w-full h-10 px-3 rounded-xl border bg-slate-50" />
						<div>
							<label for="adm-ride-drv" class="text-[11px] font-bold text-slate-600 block mb-1">সরাসরি ড্রাইভার অ্যাসাইন করুন (ঐচ্ছিক)</label>
							<select id="adm-ride-drv" bind:value={rideForm.driver_id} class="w-full h-10 px-3 rounded-xl border bg-white">
								<option value="">অটো কিউ (সব অনলাইন ড্রাইভার দেখতে পাবে)</option>
								{#each drivers as d}
									<option value={d.id}>{driverOptionLabel(d)}</option>
								{/each}
							</select>
						</div>
					</div>
				{:else}
					<div class="space-y-2.5">
						<div class="grid grid-cols-2 gap-2">
							<input bind:value={parcelForm.sender_name} placeholder="প্রেরকের নাম" class="h-10 px-3 rounded-xl border bg-slate-50" />
							<input bind:value={parcelForm.sender_phone} placeholder="প্রেরকের ফোন" class="h-10 px-3 rounded-xl border bg-slate-50" />
						</div>
						<input bind:value={parcelForm.pickup_address} placeholder="পিকআপ ঠিকানা *" class="w-full h-10 px-3 rounded-xl border bg-slate-50" />
						<div class="grid grid-cols-2 gap-2">
							<input bind:value={parcelForm.receiver_name} placeholder="প্রাপকের নাম *" class="h-10 px-3 rounded-xl border bg-slate-50" />
							<input bind:value={parcelForm.receiver_phone} placeholder="প্রাপকের ফোন *" class="h-10 px-3 rounded-xl border bg-slate-50" />
						</div>
						<input bind:value={parcelForm.dropoff_address} placeholder="ড্রপ-অফ ঠিকানা *" class="w-full h-10 px-3 rounded-xl border bg-slate-50" />
						<div class="grid grid-cols-2 gap-2">
							<input type="number" min="0" step="10" bind:value={parcelForm.cod_amount_bdt} placeholder="COD টাকা (৳)" class="h-10 px-3 rounded-xl border bg-slate-50" />
							<input type="number" min="0.5" step="0.5" bind:value={parcelForm.weight_kg} placeholder="ওজন (কেজি)" class="h-10 px-3 rounded-xl border bg-slate-50" />
						</div>
						<div>
							<label for="adm-par-drv" class="text-[11px] font-bold text-slate-600 block mb-1">সরাসরি রাইডার অ্যাসাইন করুন (ঐচ্ছিক)</label>
							<select id="adm-par-drv" bind:value={parcelForm.driver_id} class="w-full h-10 px-3 rounded-xl border bg-white">
								<option value="">অটো কিউ (সব অনলাইন রাইডার দেখতে পাবে)</option>
								{#each drivers as d}
									<option value={d.id}>{driverOptionLabel(d)}</option>
								{/each}
							</select>
						</div>
					</div>
				{/if}

				<div class="flex gap-2 pt-2">
					<Button variant="outline" onclick={() => (showBookModal = false)} class="flex-1 h-10 rounded-xl text-xs font-bold cursor-pointer">
						বাতিল
					</Button>
					<Button
						onclick={submitManualBooking}
						disabled={bookingSubmitting}
						class="flex-1 h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black cursor-pointer"
					>
						{bookingSubmitting ? 'বুকিং হচ্ছে...' : 'কনফার্ম বুকিং'}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
