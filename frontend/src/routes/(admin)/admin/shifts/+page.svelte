<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Calendar,
		Clock,
		MapPin,
		Search,
		CheckCircle2,
		XCircle,
		AlertTriangle,
		RefreshCw,
		Loader2,
		User,
		Phone,
		Bike,
		ShieldCheck,
		Filter,
		Check,
		X,
		FileText,
		Layers
	} from 'lucide-svelte';

	interface ShiftCancellationItem {
		booking_id: string;
		shift_slot_id: string;
		driver_id: string;
		driver_name: string;
		driver_phone: string;
		vehicle_type: string;
		shift_title: string;
		shift_title_bn: string;
		shift_date: string;
		start_time: string;
		end_time: string;
		zone_name: string;
		bonus_amount: number;
		cancellation_reason: string;
		cancellation_requested_at: string;
		status: 'cancellation_requested' | 'cancelled' | 'cancellation_rejected';
		reviewed_at?: string | null;
		reviewed_by_name?: string | null;
		admin_notes?: string | null;
	}

	interface ShiftSlotItem {
		id: string;
		zone_id?: string;
		zone_name: string;
		shift_date: string;
		day_key: 'today' | 'tomorrow';
		title: string;
		title_bn: string;
		start_time: string;
		end_time: string;
		bonus_amount: number;
		surge_multiplier: number;
		is_peak: boolean;
		max_capacity: number;
		booked_count: number;
		spots_left: number;
	}

	interface AdminOverviewResponse {
		total_slots: number;
		active_bookings: number;
		pending_cancellations: number;
		slots: ShiftSlotItem[];
		pending_requests: ShiftCancellationItem[];
	}

	let loading = $state(true);
	let activeTab = $state<'cancellations' | 'slots'>('cancellations');
	let statusFilter = $state<'all' | 'pending' | 'approved' | 'rejected'>('pending');
	let searchQuery = $state('');

	let totalSlots = $state(0);
	let activeBookings = $state(0);
	let pendingCount = $state(0);
	let slots = $state<ShiftSlotItem[]>([]);
	let cancellations = $state<ShiftCancellationItem[]>([]);

	// Action in-flight state
	let processingBookingId = $state<string | null>(null);

	// Reject Modal state
	let rejectTargetItem = $state<ShiftCancellationItem | null>(null);
	let rejectNotes = $state('');
	let rejecting = $state(false);

	// Format 12-hour time helper
	function formatTime12h(hhmm: string): string {
		const [hStr, mStr] = (hhmm || '00:00').split(':');
		const h = parseInt(hStr || '0', 10);
		const mNum = parseInt(mStr || '0', 10);
		const suffix = h >= 12 ? 'PM' : 'AM';
		const h12 = h % 12 === 0 ? 12 : h % 12;
		const mFmt = String(formatNumber(mNum)).padStart(2, i18n.isBangla ? '০' : '0');
		return `${formatNumber(h12)}:${mFmt} ${suffix}`;
	}

	function formatDateTime(dtStr: string): string {
		if (!dtStr) return '-';
		const d = new Date(dtStr.endsWith('Z') ? dtStr : dtStr + 'Z');
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	async function loadData(silent = false) {
		if (!silent) loading = true;
		try {
			const [overviewRes, cancelRes] = await Promise.allSettled([
				api.get<AdminOverviewResponse>('/admin/rider-shifts/overview'),
				api.get<ShiftCancellationItem[]>('/admin/rider-shifts/cancellations')
			]);

			if (overviewRes.status === 'fulfilled' && overviewRes.value.success && overviewRes.value.data) {
				totalSlots = overviewRes.value.data.total_slots || 0;
				activeBookings = overviewRes.value.data.active_bookings || 0;
				pendingCount = overviewRes.value.data.pending_cancellations || 0;
				slots = Array.isArray(overviewRes.value.data.slots) ? overviewRes.value.data.slots : [];
			}

			if (cancelRes.status === 'fulfilled' && cancelRes.value.success && Array.isArray(cancelRes.value.data)) {
				cancellations = cancelRes.value.data;
			}

			if (overviewRes.status === 'rejected' && cancelRes.status === 'rejected') {
				toast.error(i18n.isBangla ? 'ডেটা লোড করতে ব্যর্থ হয়েছে' : 'Failed to load shifts data');
			}
		} catch {
			toast.error(i18n.isBangla ? 'ডেটা লোড করতে ব্যর্থ হয়েছে' : 'Failed to load shifts data');
		} finally {
			loading = false;
		}
	}

	async function approveCancellation(item: ShiftCancellationItem) {
		if (processingBookingId) return;
		processingBookingId = item.booking_id;
		try {
			const res = await api.post(`/admin/rider-shifts/cancellations/${item.booking_id}/approve`, {});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `${item.driver_name}-এর শিফট বাতিলের অনুরোধ অনুমোদন করা হয়েছে। স্লট পুনরায় উন্মুক্ত করা হয়েছে।`
						: `Approved cancellation for ${item.driver_name}. Spot released.`
				);
				await loadData(true);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'অনুমোদন ব্যর্থ হয়েছে' : 'Approval failed'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে সংযোগ ব্যর্থ হয়েছে' : 'Connection error');
		} finally {
			processingBookingId = null;
		}
	}

	function openRejectModal(item: ShiftCancellationItem) {
		rejectTargetItem = item;
		rejectNotes = '';
	}

	async function confirmRejectCancellation() {
		if (!rejectTargetItem || rejecting) return;
		rejecting = true;
		try {
			const res = await api.post(
				`/admin/rider-shifts/cancellations/${rejectTargetItem.booking_id}/reject`,
				{ notes: rejectNotes.trim() }
			);
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `${rejectTargetItem.driver_name}-এর শিফট বাতিলের অনুরোধ প্রত্যাখ্যান করা হয়েছে।`
						: `Rejected cancellation request for ${rejectTargetItem.driver_name}.`
				);
				rejectTargetItem = null;
				rejectNotes = '';
				await loadData(true);
			} else {
				toast.error(
					res.message || res.error || (i18n.isBangla ? 'প্রত্যাখ্যান ব্যর্থ হয়েছে' : 'Rejection failed')
				);
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভারে সংযোগ ব্যর্থ হয়েছে' : 'Connection error');
		} finally {
			rejecting = false;
		}
	}

	// Filtered cancellations
	let filteredCancellations = $derived(
		cancellations.filter((c) => {
			if (statusFilter === 'pending' && c.status !== 'cancellation_requested') return false;
			if (statusFilter === 'approved' && c.status !== 'cancelled') return false;
			if (statusFilter === 'rejected' && c.status !== 'cancellation_rejected') return false;

			if (searchQuery.trim()) {
				const q = searchQuery.toLowerCase().trim();
				const matchName = (c.driver_name || '').toLowerCase().includes(q);
				const matchPhone = (c.driver_phone || '').includes(q);
				const matchTitle = (c.shift_title || '').toLowerCase().includes(q) || (c.shift_title_bn || '').includes(q);
				const matchZone = (c.zone_name || '').toLowerCase().includes(q);
				const matchReason = (c.cancellation_reason || '').toLowerCase().includes(q);
				return matchName || matchPhone || matchTitle || matchZone || matchReason;
			}
			return true;
		})
	);

	onMount(() => {
		loadData();
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'রাইডার শিফট ও বাতিল অনুমোদন' : 'Rider Shifts & Cancellation Approval'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto p-4 md:p-6">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<Calendar class="w-7 h-7 text-[#5B4DFF]" />
				<span>{i18n.isBangla ? 'শিফট বুকিং ও বাতিল অনুমোদন' : 'Shifts & Cancellation Management'}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'রাইডারদের শিফট শিডিউল মনিটরিং এবং বাতিলের কারণ পর্যালোচনা করে অনুমোদন বা প্রত্যাখ্যান করুন'
					: 'Monitor rider shifts and review cancellation requests submitted by riders'}
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadData(false)}
				disabled={loading}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	<!-- Top Metric Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
		<!-- Total Slots -->
		<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
			<CardContent class="p-4 flex items-center gap-3.5">
				<div class="w-11 h-11 rounded-2xl bg-indigo-50 text-[#5B4DFF] flex items-center justify-center shrink-0">
					<Calendar class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{i18n.isBangla ? 'মোট শিফট স্লট' : 'Total Shift Slots'}
					</p>
					<p class="text-xl font-black text-slate-900 mt-0.5">
						{formatNumber(totalSlots)}
					</p>
				</div>
			</CardContent>
		</Card>

		<!-- Active Bookings -->
		<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
			<CardContent class="p-4 flex items-center gap-3.5">
				<div class="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
					<ShieldCheck class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
						{i18n.isBangla ? 'সক্রিয় শিফট বুকিং' : 'Active Shift Bookings'}
					</p>
					<p class="text-xl font-black text-slate-900 mt-0.5">
						{formatNumber(activeBookings)}
					</p>
				</div>
			</CardContent>
		</Card>

		<!-- Pending Cancellations -->
		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/40 shadow-xs">
			<CardContent class="p-4 flex items-center gap-3.5">
				<div class="w-11 h-11 rounded-2xl bg-amber-100 text-amber-700 flex items-center justify-center shrink-0">
					<AlertTriangle class="w-5 h-5" />
				</div>
				<div>
					<p class="text-[11px] font-semibold text-amber-800 uppercase tracking-wider">
						{i18n.isBangla ? 'অপেক্ষমাণ বাতিলের অনুরোধ' : 'Pending Cancellations'}
					</p>
					<div class="flex items-center gap-2 mt-0.5">
						<p class="text-xl font-black text-amber-900">
							{formatNumber(pendingCount)}
						</p>
						{#if pendingCount > 0}
							<Badge class="bg-amber-200/80 text-amber-900 border-amber-300 text-[10px] font-bold">
								{i18n.isBangla ? 'রিভিউ প্রয়োজন' : 'Action Required'}
							</Badge>
						{/if}
					</div>
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Main Navigation Tabs -->
	<div class="flex items-center gap-2 border-b border-slate-200">
		<button
			type="button"
			onclick={() => (activeTab = 'cancellations')}
			class="pb-3 px-4 text-xs font-bold transition-all relative cursor-pointer {activeTab === 'cancellations'
				? 'text-[#5B4DFF] border-b-2 border-[#5B4DFF]'
				: 'text-slate-500 hover:text-slate-800'}"
		>
			<span class="flex items-center gap-2">
				<AlertTriangle class="w-4 h-4" />
				<span>{i18n.isBangla ? 'শিফট বাতিলের অনুরোধ' : 'Cancellation Requests'}</span>
				{#if pendingCount > 0}
					<span class="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-500 text-white">
						{formatNumber(pendingCount)}
					</span>
				{/if}
			</span>
		</button>

		<button
			type="button"
			onclick={() => (activeTab = 'slots')}
			class="pb-3 px-4 text-xs font-bold transition-all relative cursor-pointer {activeTab === 'slots'
				? 'text-[#5B4DFF] border-b-2 border-[#5B4DFF]'
				: 'text-slate-500 hover:text-slate-800'}"
		>
			<span class="flex items-center gap-2">
				<Layers class="w-4 h-4" />
				<span>{i18n.isBangla ? 'শিফট স্লট ও ক্যাপাসিটি মনিটরিং' : 'Shift Slots & Capacity'}</span>
				<span class="text-[10px] text-slate-400 font-mono">({formatNumber(slots.length)})</span>
			</span>
		</button>
	</div>

	<!-- Tab 1: Cancellation Requests -->
	{#if activeTab === 'cancellations'}
		<div class="space-y-4">
			<!-- Filters & Search Bar -->
			<div class="flex flex-col md:flex-row md:items-center justify-between gap-3 bg-white p-3.5 rounded-2xl border border-slate-200/80 shadow-xs">
				<!-- Status Filter Pills -->
				<div class="flex items-center gap-1.5 flex-wrap">
					{#each [
						{ key: 'pending', bn: 'অপেক্ষমাণ', en: 'Pending' },
						{ key: 'approved', bn: 'অনুমোদিত', en: 'Approved' },
						{ key: 'rejected', bn: 'প্রত্যাখ্যাত', en: 'Rejected' },
						{ key: 'all', bn: 'সবগুলো', en: 'All' }
					] as tab}
						<button
							type="button"
							onclick={() => (statusFilter = tab.key as typeof statusFilter)}
							class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer {statusFilter === tab.key
								? 'bg-[#5B4DFF] text-white shadow-xs'
								: 'bg-slate-50 text-slate-600 hover:bg-slate-100'}"
						>
							{i18n.isBangla ? tab.bn : tab.en}
						</button>
					{/each}
				</div>

				<!-- Search Input -->
				<div class="relative w-full md:w-72">
					<Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
					<Input
						type="text"
						bind:value={searchQuery}
						placeholder={i18n.isBangla ? 'রাইডার, ফোন, শিফট বা জোন খুঁজুন...' : 'Search rider, phone, shift, zone...'}
						class="pl-9 h-9 text-xs rounded-xl border-slate-200"
					/>
				</div>
			</div>

			<!-- Cancellations List -->
			{#if loading}
				<div class="space-y-3">
					{#each [1, 2, 3] as _}
						<div class="h-28 rounded-2xl bg-white border border-slate-200/80 animate-pulse"></div>
					{/each}
				</div>
			{:else if filteredCancellations.length === 0}
				<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
					<CardContent class="p-12 text-center space-y-2">
						<CheckCircle2 class="w-10 h-10 text-emerald-500 mx-auto" />
						<p class="text-sm font-bold text-slate-800">
							{i18n.isBangla ? 'কোনো বাতিলের অনুরোধ পাওয়া যায়নি' : 'No cancellation requests found'}
						</p>
						<p class="text-xs text-slate-500">
							{statusFilter === 'pending'
								? (i18n.isBangla ? 'বর্তমানে কোনো অপেক্ষমাণ বাতিলের অনুরোধ নেই।' : 'No pending shift cancellations right now.')
								: (i18n.isBangla ? 'অন্য কোনো ফিল্টার নির্বাচন করে দেখুন।' : 'Try selecting another status filter.')}
						</p>
					</CardContent>
				</Card>
			{:else}
				<div class="space-y-3">
					{#each filteredCancellations as item (item.booking_id)}
						{@const isBusy = processingBookingId === item.booking_id}
						{@const isPending = item.status === 'cancellation_requested'}
						<Card class="rounded-2xl border transition-all {isPending ? 'border-amber-200 bg-white shadow-xs' : 'border-slate-200/80 bg-slate-50/50'}">
							<CardContent class="p-5">
								<div class="flex flex-col lg:flex-row lg:items-start justify-between gap-4">
									<!-- Left: Rider & Shift Info -->
									<div class="space-y-3 flex-1">
										<!-- Status and Time -->
										<div class="flex items-center gap-2 flex-wrap">
											{#if item.status === 'cancellation_requested'}
												<Badge class="bg-amber-100 text-amber-800 border-amber-300 text-[10px] font-bold">
													<AlertTriangle class="w-3 h-3 mr-1" />
													{i18n.isBangla ? 'অনুমোদনের অপেক্ষায়' : 'Pending Approval'}
												</Badge>
											{:else if item.status === 'cancelled'}
												<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 text-[10px] font-bold">
													<CheckCircle2 class="w-3 h-3 mr-1" />
													{i18n.isBangla ? 'অনুমোদিত (বাতিল সম্পন্ন)' : 'Approved (Cancelled)'}
												</Badge>
											{:else if item.status === 'cancellation_rejected'}
												<Badge class="bg-rose-100 text-rose-800 border-rose-200 text-[10px] font-bold">
													<XCircle class="w-3 h-3 mr-1" />
													{i18n.isBangla ? 'প্রত্যাখ্যাত' : 'Rejected'}
												</Badge>
											{/if}

											<span class="text-[11px] text-slate-400 font-mono">
												{i18n.isBangla ? 'অনুরোধের সময়: ' : 'Requested: '}
												{formatDateTime(item.cancellation_requested_at)}
											</span>
										</div>

										<!-- Rider Details -->
										<div class="flex items-center gap-3">
											<div class="w-10 h-10 rounded-2xl bg-indigo-50 text-[#5B4DFF] flex items-center justify-center font-bold text-sm shrink-0">
												<User class="w-5 h-5" />
											</div>
											<div>
												<div class="flex items-center gap-2">
													<span class="text-sm font-black text-slate-900">{item.driver_name}</span>
													{#if item.vehicle_type}
														<Badge variant="outline" class="text-[10px] uppercase font-bold text-slate-600 border-slate-200">
															<Bike class="w-3 h-3 mr-1 text-slate-400" />
															{item.vehicle_type}
														</Badge>
													{/if}
												</div>
												<div class="flex items-center gap-1.5 text-xs text-slate-500 font-mono mt-0.5">
													<Phone class="w-3 h-3 text-slate-400" />
													<span>{item.driver_phone}</span>
												</div>
											</div>
										</div>

										<!-- Shift Information Strip -->
										<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 flex flex-wrap items-center gap-4 text-xs">
											<div>
												<span class="text-[10px] font-semibold text-slate-400 block uppercase">
													{i18n.isBangla ? 'শিফট' : 'Shift'}
												</span>
												<span class="font-bold text-slate-800">
													{i18n.isBangla ? item.shift_title_bn : item.shift_title}
												</span>
											</div>

											<div>
												<span class="text-[10px] font-semibold text-slate-400 block uppercase">
													{i18n.isBangla ? 'তারিখ ও সময়' : 'Date & Time'}
												</span>
												<span class="font-semibold text-slate-700">
													{item.shift_date} ({formatTime12h(item.start_time)} – {formatTime12h(item.end_time)})
												</span>
											</div>

											<div>
												<span class="text-[10px] font-semibold text-slate-400 block uppercase">
													{i18n.isBangla ? 'জোন' : 'Zone'}
												</span>
												<span class="font-semibold text-slate-700 flex items-center gap-1">
													<MapPin class="w-3 h-3 text-slate-400" />
													{item.zone_name}
												</span>
											</div>

											{#if item.bonus_amount > 0}
												<div>
													<span class="text-[10px] font-semibold text-slate-400 block uppercase">
														{i18n.isBangla ? 'শিফট বোনাস' : 'Bonus'}
													</span>
													<span class="font-bold text-emerald-600 font-mono">
														+{formatPrice(Math.round(item.bonus_amount / 100))}
													</span>
												</div>
											{/if}
										</div>

										<!-- Cancellation Reason Block -->
										<div class="p-3 rounded-xl bg-amber-50/50 border border-amber-200/80 space-y-1">
											<div class="flex items-center gap-1.5 text-[11px] font-bold text-amber-900">
												<FileText class="w-3.5 h-3.5 text-amber-700" />
												<span>{i18n.isBangla ? 'রাইডারের প্রদত্ত কারণ:' : 'Reason from Rider:'}</span>
											</div>
											<p class="text-xs text-amber-950 font-medium leading-relaxed pl-5">
												"{item.cancellation_reason || (i18n.isBangla ? 'কোনো কারণ উল্লেখ করা হয়নি' : 'No reason provided')}"
											</p>
										</div>

										<!-- Admin Notes if already reviewed -->
										{#if item.admin_notes || item.reviewed_at}
											<div class="text-[11px] text-slate-500 pl-1 space-y-0.5 border-l-2 border-slate-200 ml-1">
												{#if item.reviewed_at}
													<p>
														{i18n.isBangla ? 'পর্যালোচনা সম্পন্ন: ' : 'Reviewed on: '}
														<span class="font-semibold">{formatDateTime(item.reviewed_at)}</span>
													</p>
												{/if}
												{#if item.admin_notes}
													<p>
														{i18n.isBangla ? 'অ্যাডমিন মন্তব্য: ' : 'Admin note: '}
														<span class="font-medium text-slate-700">{item.admin_notes}</span>
													</p>
												{/if}
											</div>
										{/if}
									</div>

									<!-- Right: Actions for pending requests -->
									{#if isPending}
										<div class="flex lg:flex-col items-center justify-end gap-2 shrink-0 border-t lg:border-t-0 pt-3 lg:pt-0">
											<Button
												size="sm"
												disabled={isBusy}
												onclick={() => approveCancellation(item)}
												class="w-full sm:w-auto rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer"
											>
												{#if isBusy}
													<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
													{i18n.isBangla ? 'অপেক্ষা...' : 'Processing...'}
												{:else}
													<Check class="w-3.5 h-3.5 mr-1.5" />
													{i18n.isBangla ? 'অনুমোদন করুন' : 'Approve'}
												{/if}
											</Button>

											<Button
												size="sm"
												variant="outline"
												disabled={isBusy}
												onclick={() => openRejectModal(item)}
												class="w-full sm:w-auto rounded-xl text-xs font-bold border-rose-200 text-rose-600 hover:bg-rose-50 cursor-pointer"
											>
												<X class="w-3.5 h-3.5 mr-1.5" />
												{i18n.isBangla ? 'প্রত্যাখ্যান করুন' : 'Reject'}
											</Button>
										</div>
									{/if}
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<!-- Tab 2: Shift Slots & Capacity -->
	{#if activeTab === 'slots'}
		<div class="space-y-4">
			{#if loading}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each [1, 2, 3] as _}
						<div class="h-40 rounded-2xl bg-white border border-slate-200/80 animate-pulse"></div>
					{/each}
				</div>
			{:else if slots.length === 0}
				<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
					<CardContent class="p-12 text-center space-y-2">
						<Calendar class="w-10 h-10 text-slate-300 mx-auto" />
						<p class="text-sm font-bold text-slate-800">
							{i18n.isBangla ? 'কোনো শিফট স্লট পাওয়া যায়নি' : 'No shift slots found'}
						</p>
					</CardContent>
				</Card>
			{:else}
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
					{#each slots as slot (slot.id)}
						{@const filledPct = slot.max_capacity > 0 ? Math.round((slot.booked_count / slot.max_capacity) * 100) : 0}
						{@const isFull = slot.spots_left <= 0}
						<Card class="rounded-2xl border border-slate-200/80 bg-white shadow-xs">
							<CardContent class="p-4 space-y-3">
								<div class="flex items-start justify-between gap-2">
									<div>
										<div class="flex items-center gap-1.5 flex-wrap">
											<Badge variant="outline" class="text-[10px] font-bold border-slate-200/80">
												{slot.day_key === 'today' ? (i18n.isBangla ? 'আজ' : 'Today') : (i18n.isBangla ? 'আগামীকাল' : 'Tomorrow')} · {slot.shift_date}
											</Badge>
											{#if slot.is_peak}
												<Badge class="bg-rose-100 text-rose-700 border-rose-200 text-[10px] font-bold">
													{i18n.isBangla ? 'পিক' : 'Peak'}
												</Badge>
											{/if}
										</div>
										<h3 class="text-sm font-black text-slate-900 mt-1">
											{i18n.isBangla ? slot.title_bn : slot.title}
										</h3>
									</div>
									<div class="text-right">
										<span class="text-xs font-black text-emerald-600 font-mono">
											+{formatPrice(Math.round(slot.bonus_amount / 100))}
										</span>
									</div>
								</div>

								<div class="text-xs text-slate-600 space-y-1">
									<div class="flex items-center gap-1.5">
										<Clock class="w-3.5 h-3.5 text-slate-400" />
										<span class="font-medium">
											{formatTime12h(slot.start_time)} – {formatTime12h(slot.end_time)}
										</span>
									</div>
									<div class="flex items-center gap-1.5">
										<MapPin class="w-3.5 h-3.5 text-slate-400" />
										<span>{slot.zone_name}</span>
									</div>
								</div>

								<!-- Progress Bar -->
								<div class="space-y-1 pt-1">
									<div class="flex items-center justify-between text-[10px] font-semibold">
										<span class="text-slate-500">{i18n.isBangla ? 'বুকিং স্ট্যাটাস' : 'Booking Status'}</span>
										<span class="{isFull ? 'text-rose-600' : 'text-slate-700'}">
											{formatNumber(slot.booked_count)} / {formatNumber(slot.max_capacity)}
											({formatNumber(slot.spots_left)} {i18n.isBangla ? 'খালি' : 'left'})
										</span>
									</div>
									<div class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
										<div
											class="h-full rounded-full transition-all duration-500 {isFull
												? 'bg-rose-500'
												: filledPct >= 75
												? 'bg-amber-400'
												: 'bg-emerald-500'}"
											style="width: {Math.min(filledPct, 100)}%"
										></div>
									</div>
								</div>
							</CardContent>
						</Card>
					{/each}
				</div>
			{/if}
		</div>
	{/if}
</div>

<!-- Rejection Modal -->
{#if rejectTargetItem}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div
			class="bg-white rounded-3xl shadow-2xl max-w-md w-full border border-slate-100 p-6 space-y-4 animate-in fade-in zoom-in-95 duration-150"
			role="dialog"
			aria-modal="true"
		>
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-center gap-2.5">
					<div class="w-10 h-10 rounded-2xl bg-rose-50 text-rose-600 flex items-center justify-center shrink-0">
						<XCircle class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900">
							{i18n.isBangla ? 'বাতিলের অনুরোধ প্রত্যাখ্যান' : 'Reject Shift Cancellation'}
						</h2>
						<p class="text-[11px] text-slate-500">
							{i18n.isBangla ? 'প্রত্যাখ্যান করলে রাইডারের শিফটটি বলবৎ থাকবে' : 'The shift booking will remain active for this rider'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (rejectTargetItem = null)}
					disabled={rejecting}
					class="text-slate-400 hover:text-slate-600 p-1.5 rounded-xl hover:bg-slate-100 transition-colors cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<div class="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs space-y-1">
				<p class="font-bold text-slate-800">{rejectTargetItem.driver_name} ({rejectTargetItem.driver_phone})</p>
				<p class="text-slate-600">
					{i18n.isBangla ? rejectTargetItem.shift_title_bn : rejectTargetItem.shift_title} · {rejectTargetItem.shift_date}
				</p>
				<p class="text-amber-900 font-medium text-[11px]">
					{i18n.isBangla ? 'কারণ: ' : 'Reason: '} "{rejectTargetItem.cancellation_reason}"
				</p>
			</div>

			<div class="space-y-1.5">
				<label for="reject-admin-notes" class="text-xs font-bold text-slate-700 block">
					{i18n.isBangla ? 'প্রত্যাখ্যানের মন্তব্য (রাইডার নোটিফিকেশনে দেখতে পাবে)' : 'Rejection note (rider will see this in notification)'}
				</label>
				<textarea
					id="reject-admin-notes"
					bind:value={rejectNotes}
					rows="3"
					placeholder={i18n.isBangla ? 'প্রত্যাখ্যানের সুনির্দিষ্ট কারণ লিখুন...' : 'Explain why the cancellation request is rejected...'}
					class="w-full text-xs rounded-xl border border-slate-200 p-3 focus:outline-none focus:ring-2 focus:ring-rose-500/20 focus:border-rose-400 text-slate-800 placeholder:text-slate-400 resize-none"
				></textarea>
			</div>

			<div class="flex items-center justify-end gap-2 pt-2">
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={rejecting}
					onclick={() => (rejectTargetItem = null)}
					class="rounded-xl text-xs font-semibold cursor-pointer"
				>
					{i18n.isBangla ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button
					type="button"
					size="sm"
					disabled={rejecting}
					onclick={confirmRejectCancellation}
					class="rounded-xl text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white cursor-pointer"
				>
					{#if rejecting}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{i18n.isBangla ? 'প্রত্যাখ্যান করা হচ্ছে...' : 'Rejecting...'}
					{:else}
						<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'প্রত্যাখ্যান নিশ্চিত করুন' : 'Confirm Rejection'}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}
