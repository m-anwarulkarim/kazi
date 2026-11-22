<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Calendar,
		Clock,
		Zap,
		CheckCircle2,
		MapPin,
		ShieldCheck,
		RefreshCw,
		Loader2,
		History,
		AlertTriangle,
		X,
		Send
	} from 'lucide-svelte';

	interface ShiftSlot {
		id: string;
		zone_id?: string;
		zone_name: string;
		shift_date: string;
		day_key: 'today' | 'tomorrow';
		title: string;
		title_bn: string;
		start_time: string;
		end_time: string;
		bonus_amount: number; // paisa
		surge_multiplier: number;
		is_peak: boolean;
		max_capacity: number;
		booked_count: number;
		spots_left: number;
		is_booked: boolean;
		booking_id?: string;
		booking_status?: string;
		cancellation_reason?: string;
	}

	interface DriverShiftSession {
		id: string;
		started_at: string;
		ended_at?: string | null;
		total_online_mins?: number | null;
		total_deliveries: number;
		total_earned: number;
	}

	interface ShiftsOverviewResponse {
		slots: ShiftSlot[];
		booked_count: number;
		recent_sessions: DriverShiftSession[];
	}

	let loading = $state(true);
	let slots = $state<ShiftSlot[]>([]);
	let recentSessions = $state<DriverShiftSession[]>([]);
	let busySlotId = $state<string | null>(null);

	// Cancellation request modal state
	let requestCancelSlot = $state<ShiftSlot | null>(null);
	let cancellationReason = $state('');
	let cancellationReasonPreset = $state('');
	let submittingCancellation = $state(false);

	const reasonPresets = [
		{ label: 'অসুস্থতা', labelEn: 'Sudden Illness', value: 'হঠাৎ অসুস্থ বোধ করছি, ডিউটি করতে পারছি না' },
		{ label: 'পারিবারিক জরুরি', labelEn: 'Family Emergency', value: 'পারিবারিক জরুরি সমস্যার কারণে যেতে পারব না' },
		{ label: 'যানবাহন সমস্যা', labelEn: 'Vehicle Issue', value: 'বাইক বা সাইকেলে যান্ত্রিক ত্রুটি দেখা দিয়েছে' },
		{ label: 'প্রতিকূল আবহাওয়া', labelEn: 'Severe Weather', value: 'প্রতিকূল আবহাওয়ার কারণে ডিউটি করা সম্ভব নয়' },
		{ label: 'অন্যান্য', labelEn: 'Other Reason', value: '' }
	];

	// Default to 'today' as requested by user
	let filterDay = $state<'all' | 'today' | 'tomorrow'>('today');
	let filterZone = $state<string>('all');

	let zoneNames = $derived(
		Array.from(new Set(slots.map((s) => s.zone_name))).sort((a, b) => a.localeCompare(b))
	);

	let visibleShifts = $derived(
		slots.filter((s) => {
			if (filterDay !== 'all' && s.day_key !== filterDay) return false;
			if (filterZone !== 'all' && s.zone_name !== filterZone) return false;
			return true;
		})
	);

	let bookedCount = $derived(slots.filter((s) => s.is_booked).length);

	function dayLabel(key: 'all' | 'today' | 'tomorrow'): string {
		if (i18n.isBangla) {
			return key === 'all' ? 'সব' : key === 'today' ? 'আজ' : 'আগামীকাল';
		}
		return key === 'all' ? 'All' : key === 'today' ? 'Today' : 'Tomorrow';
	}

	// Fix: properly handle leading zero and avoid redundant AM/PM ternary
	function formatTime12h(hhmm: string): string {
		const [hStr, mStr] = (hhmm || '00:00').split(':');
		const h = parseInt(hStr || '0', 10);
		const mNum = parseInt(mStr || '0', 10);
		const suffix = h >= 12 ? 'PM' : 'AM';
		const h12 = h % 12 === 0 ? 12 : h % 12;
		// Preserve leading zero for minutes in both scripts
		const mFmt = String(formatNumber(mNum)).padStart(2, i18n.isBangla ? '০' : '0');
		return `${formatNumber(h12)}:${mFmt} ${suffix}`;
	}

	// Fix: normalize UTC timestamps that may lack the 'Z' suffix
	function toDate(dt: string): Date {
		if (!dt) return new Date(NaN);
		return new Date(dt.endsWith('Z') ? dt : dt + 'Z');
	}

	// Fix: derive duration from timestamps when total_online_mins is null
	function sessionDurationMins(sess: DriverShiftSession): number | null {
		if (sess.total_online_mins != null) return sess.total_online_mins;
		if (sess.ended_at) {
			const diff = toDate(sess.ended_at).getTime() - toDate(sess.started_at).getTime();
			return Math.round(diff / 60000);
		}
		return null;
	}

	async function loadShifts(silent = false) {
		if (!silent) loading = true;
		try {
			const res = await api.get<ShiftsOverviewResponse>('/logistics/drivers/shifts');
			if (res.success && res.data) {
				slots = Array.isArray(res.data.slots) ? res.data.slots : [];
				recentSessions = Array.isArray(res.data.recent_sessions) ? res.data.recent_sessions : [];
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'শিফট তালিকা লোড করা যায়নি' : 'Failed to load shift schedule'));
			}
		} catch (err: any) {
			toast.error(formatApiError(err, i18n.isBangla ? 'সার্ভারে সংযোগ করা যায়নি' : 'Failed to connect to server'));
		} finally {
			loading = false;
		}
	}

	function selectPreset(preset: (typeof reasonPresets)[0]) {
		cancellationReasonPreset = preset.label;
		if (preset.value) {
			cancellationReason = preset.value;
		}
	}

	async function bookShift(slot: ShiftSlot) {
		if (busySlotId) return;
		busySlotId = slot.id;
		const title = i18n.isBangla ? slot.title_bn : slot.title;
		try {
			const res = await api.post<ShiftSlot>(`/logistics/drivers/shifts/${slot.id}/book`, {});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `${title} (${slot.zone_name}) শিফট সফলভাবে বুক করা হয়েছে!`
						: `Booked ${title} (${slot.zone_name}) shift!`
				);
				await loadShifts(true);
			} else {
				toast.error(res.message || res.error || (i18n.isBangla ? 'শিফট বুক করা যায়নি' : 'Could not book shift'));
				await loadShifts(true);
			}
		} catch (err: any) {
			toast.error(formatApiError(err, i18n.isBangla ? 'শিফট বুকিং ব্যর্থ হয়েছে' : 'Shift booking failed'));
		} finally {
			busySlotId = null;
		}
	}

	async function submitShiftCancellation() {
		if (!requestCancelSlot || submittingCancellation) return;
		const reason = cancellationReason.trim();
		if (reason.length < 5) {
			toast.error(
				i18n.isBangla
					? 'বাতিলের কারণ কমপক্ষে ৫ অক্ষরের হতে হবে'
					: 'Cancellation reason must be at least 5 characters'
			);
			return;
		}
		submittingCancellation = true;
		const slotTitle = i18n.isBangla ? requestCancelSlot.title_bn : requestCancelSlot.title;
		try {
			const res = await api.post(`/logistics/drivers/shifts/${requestCancelSlot.id}/request-cancel`, {
				reason: reason
			});
			if (res.success) {
				toast.success(
					i18n.isBangla
						? `${slotTitle} শিফট বাতিলের অনুরোধ পাঠানো হয়েছে। অ্যাডমিন অনুমোদন করলে বাতিল হবে।`
						: `Cancellation request submitted for ${slotTitle}. Pending admin review.`
				);
				requestCancelSlot = null;
				cancellationReason = '';
				cancellationReasonPreset = '';
				await loadShifts(true);
			} else {
				toast.error(
					res.message ||
						res.error ||
						(i18n.isBangla ? 'অনুরোধ পাঠাতে সমস্যা হয়েছে' : 'Could not submit cancellation request')
				);
			}
		} catch (err: any) {
			toast.error(formatApiError(err, i18n.isBangla ? 'সার্ভারে সংযোগ ব্যর্থ হয়েছে' : 'Failed to connect to server'));
		} finally {
			submittingCancellation = false;
		}
	}

	onMount(() => {
		loadShifts();
	});
</script>

<svelte:head>
	<title>{i18n.isBangla ? 'শিফট বুকিং ও ক্যালেন্ডার' : 'Shift Booking & Calendar'} | KAZI Rider</title>
</svelte:head>

<!-- Cancellation Request Modal -->
{#if requestCancelSlot}
	<div class="fixed inset-0 z-50 bg-slate-900/60 backdrop-blur-xs flex items-center justify-center p-4">
		<div
			class="bg-white rounded-3xl shadow-2xl max-w-md w-full border border-slate-100 p-6 space-y-4 animate-in fade-in zoom-in-95 duration-150"
			role="dialog"
			aria-modal="true"
		>
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-center gap-2.5">
					<div class="w-10 h-10 rounded-2xl bg-rose-50 text-rose-600 flex items-center justify-center shrink-0">
						<AlertTriangle class="w-5 h-5" />
					</div>
					<div>
						<h2 class="text-base font-black text-slate-900">
							{i18n.isBangla ? 'শিফট বাতিলের অনুরোধ' : 'Request Shift Cancellation'}
						</h2>
						<p class="text-[11px] text-slate-500">
							{i18n.isBangla ? 'সরাসরি বাতিল করা যাবে না, কারণ উল্লেখ করে অনুরোধ পাঠান' : 'Direct cancel not permitted. Submit reason for review.'}
						</p>
					</div>
				</div>
				<button
					type="button"
					onclick={() => (requestCancelSlot = null)}
					disabled={submittingCancellation}
					class="text-slate-400 hover:text-slate-600 p-1.5 rounded-xl hover:bg-slate-100 transition-colors cursor-pointer"
					aria-label="Close"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Slot Details preview -->
			<div class="p-3.5 rounded-2xl bg-slate-50 border border-slate-100 space-y-1.5 text-xs">
				<div class="font-bold text-slate-800">
					{i18n.isBangla ? requestCancelSlot.title_bn : requestCancelSlot.title}
				</div>
				<div class="text-[11px] text-slate-500 flex items-center gap-3">
					<span class="flex items-center gap-1">
						<Calendar class="w-3 h-3 text-slate-400" />
						{requestCancelSlot.shift_date}
					</span>
					<span class="flex items-center gap-1">
						<Clock class="w-3 h-3 text-slate-400" />
						{formatTime12h(requestCancelSlot.start_time)} – {formatTime12h(requestCancelSlot.end_time)}
					</span>
					<span class="flex items-center gap-1">
						<MapPin class="w-3 h-3 text-slate-400" />
						{requestCancelSlot.zone_name}
					</span>
				</div>
			</div>

			<!-- Quick Presets -->
			<div class="space-y-1.5">
				<label class="text-[11px] font-bold text-slate-700 block">
					{i18n.isBangla ? 'বাতিলের কারণ নির্বাচন করুন:' : 'Select quick reason:'}
				</label>
				<div class="flex flex-wrap gap-1.5">
					{#each reasonPresets as preset}
						<button
							type="button"
							onclick={() => selectPreset(preset)}
							class="px-2.5 py-1 rounded-lg text-[11px] font-medium transition-all cursor-pointer {cancellationReasonPreset === preset.label
								? 'bg-rose-50 text-rose-700 border border-rose-300 font-bold'
								: 'bg-white border border-slate-200 text-slate-600 hover:bg-slate-50'}"
						>
							{i18n.isBangla ? preset.label : preset.labelEn}
						</button>
					{/each}
				</div>
			</div>

			<!-- Detailed Textarea -->
			<div class="space-y-1.5">
				<label for="cancellation-reason" class="text-[11px] font-bold text-slate-700 block">
					{i18n.isBangla ? 'সুনির্দিষ্ট কারণ লিখুন (অ্যাডমিনের পর্যালোচনার জন্য) *' : 'Explain specific reason (for admin review) *'}
				</label>
				<textarea
					id="cancellation-reason"
					bind:value={cancellationReason}
					rows="3"
					placeholder={i18n.isBangla ? 'কেন শিফটটি করতে পারছেন না বিস্তারিত লিখুন...' : 'Please explain why you cannot attend this shift...'}
					class="w-full text-xs rounded-xl border border-slate-200 p-3 focus:outline-none focus:ring-2 focus:ring-rose-500/20 focus:border-rose-400 text-slate-800 placeholder:text-slate-400 resize-none"
				></textarea>
				<div class="flex items-center justify-between text-[10px] text-slate-400">
					<span>{i18n.isBangla ? 'কমপক্ষে ৫ অক্ষর প্রয়োজনীয়' : 'Minimum 5 characters required'}</span>
					<span>{cancellationReason.length}/250</span>
				</div>
			</div>

			<!-- Notice -->
			<div class="p-2.5 rounded-xl bg-amber-50 border border-amber-200/80 text-[11px] text-amber-800 leading-relaxed flex items-start gap-2">
				<Clock class="w-3.5 h-3.5 text-amber-600 shrink-0 mt-0.5" />
				<span>
					{i18n.isBangla
						? 'অনুরোধটি জমা দিলে অ্যাডমিন অনুমোদন দেওয়া পর্যন্ত আপনার শিফটটি বহাল থাকবে এবং স্লট ফ্রি হবে না।'
						: 'Once submitted, your shift remains assigned until an administrator approves the cancellation.'}
				</span>
			</div>

			<!-- Action buttons -->
			<div class="flex items-center justify-end gap-2 pt-2">
				<Button
					type="button"
					variant="outline"
					size="sm"
					disabled={submittingCancellation}
					onclick={() => (requestCancelSlot = null)}
					class="rounded-xl text-xs font-semibold cursor-pointer"
				>
					{i18n.isBangla ? 'ফিরে যান' : 'Go Back'}
				</Button>
				<Button
					type="button"
					size="sm"
					disabled={submittingCancellation || cancellationReason.trim().length < 5}
					onclick={submitShiftCancellation}
					class="rounded-xl text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white cursor-pointer"
				>
					{#if submittingCancellation}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{i18n.isBangla ? 'অনুরোধ পাঠানো হচ্ছে...' : 'Submitting...'}
					{:else}
						<Send class="w-3.5 h-3.5 mr-1.5" />
						{i18n.isBangla ? 'অনুরোধ পাঠান' : 'Submit Request'}
					{/if}
				</Button>
			</div>
		</div>
	</div>
{/if}

<div class="space-y-6 max-w-5xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<Calendar class="w-6 h-6 text-emerald-600" />
				<span>
					{i18n.isBangla
						? 'শিফট বুকিং ও পিক-আওয়ার ক্যালেন্ডার'
						: 'Shift Booking & Peak-Hour Calendar'}
				</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{i18n.isBangla
					? 'পিক-আওয়ার শিফট আগে থেকে বুক করে নিশ্চিত বোনাস ও অগ্রাধিকার ডিসপ্যাচ পান'
					: 'Pre-book peak-hour shifts across active delivery zones for guaranteed bonuses & priority dispatch'}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Badge class="bg-emerald-100 text-emerald-800 border-emerald-200 px-3 py-1.5 text-xs font-bold">
				<ShieldCheck class="w-4 h-4 mr-1.5" />
				{i18n.isBangla
					? `বুকড শিফট: ${formatNumber(bookedCount)} টি`
					: `Booked Shifts: ${bookedCount}`}
			</Badge>
			<Button
				variant="outline"
				size="sm"
				onclick={() => loadShifts(false)}
				disabled={loading}
				class="rounded-xl text-xs font-bold border-slate-200/80 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{i18n.isBangla ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
		</div>
	</div>

	<!-- Filters -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-2">
			{#each ['all', 'today', 'tomorrow'] as d}
				<button
					type="button"
					onclick={() => (filterDay = d as 'all' | 'today' | 'tomorrow')}
					class="px-4 py-1.5 rounded-full text-xs font-bold cursor-pointer transition-all {filterDay === d
						? 'bg-emerald-600 text-white shadow-xs'
						: 'bg-white border border-slate-200/80 text-slate-600 hover:bg-slate-50'}"
				>
					{dayLabel(d as 'all' | 'today' | 'tomorrow')}
				</button>
			{/each}
		</div>

		{#if zoneNames.length > 0}
			<select
				bind:value={filterZone}
				aria-label={i18n.isBangla ? 'জোন ফিল্টার' : 'Filter by zone'}
				class="h-9 px-3 rounded-xl bg-white border border-slate-200/80 text-xs font-semibold text-slate-700 focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
			>
				<option value="all">{i18n.isBangla ? 'সব জোন' : 'All Zones'}</option>
				{#each zoneNames as zName}
					<option value={zName}>{zName}</option>
				{/each}
			</select>
		{/if}
	</div>

	<!-- Shift Slots Grid -->
	{#if loading}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			{#each [1, 2, 3, 4] as _}
				<div class="h-44 rounded-2xl bg-white border border-slate-200/80 animate-pulse p-5"></div>
			{/each}
		</div>
	{:else if visibleShifts.length === 0}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs">
			<CardContent class="p-10 text-center space-y-2">
				<Calendar class="w-9 h-9 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-800">
					{i18n.isBangla ? 'এই ফিল্টারে কোনো শিফট স্লট নেই' : 'No shift slots available for this filter'}
				</p>
				<p class="text-xs text-slate-500">
					{i18n.isBangla ? 'অন্য দিন বা জোন নির্বাচন করে দেখুন।' : 'Try selecting another day or delivery zone.'}
				</p>
			</CardContent>
		</Card>
	{:else}
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			{#each visibleShifts as shift (shift.id)}
				{@const isBusy = busySlotId === shift.id}
				{@const isFull = !shift.is_booked && shift.spots_left <= 0}
				{@const filledPct = shift.max_capacity > 0
					? Math.round(((shift.max_capacity - shift.spots_left) / shift.max_capacity) * 100)
					: 0}
				<Card
					class="rounded-2xl border transition-all {shift.is_booked
						? shift.booking_status === 'cancellation_requested'
							? 'border-amber-300 bg-amber-50/20 shadow-xs'
							: 'border-emerald-300 bg-emerald-50/30 shadow-xs'
						: isFull
						? 'border-slate-200/80 bg-slate-50/60 shadow-xs opacity-75'
						: 'border-slate-200/80 bg-white shadow-xs'}"
				>
					<CardContent class="p-5 space-y-3">
						<div class="flex items-start justify-between gap-2">
							<div class="min-w-0">
								<div class="flex items-center gap-2 flex-wrap">
									<Badge variant="outline" class="text-[10px] font-bold border-slate-200/80">
										{dayLabel(shift.day_key)} · {shift.shift_date}
									</Badge>
									{#if shift.is_peak}
										<Badge class="bg-rose-100 text-rose-700 border-rose-200 text-[10px] font-bold">
											<Zap class="w-3 h-3 mr-0.5" />
											{i18n.isBangla ? 'পিক আওয়ার' : 'Peak Hour'}
										</Badge>
									{/if}
									{#if isFull}
										<Badge class="bg-slate-100 text-slate-500 border-slate-200 text-[10px] font-bold">
											{i18n.isBangla ? 'পূর্ণ' : 'Full'}
										</Badge>
									{/if}
									{#if shift.is_booked}
										{#if shift.booking_status === 'cancellation_requested'}
											<Badge class="bg-amber-100 text-amber-800 border-amber-300 text-[10px] font-bold">
												<Clock class="w-3 h-3 mr-0.5" />
												{i18n.isBangla ? 'বাতিলের অনুরোধ অপেক্ষমাণ' : 'Cancellation Pending'}
											</Badge>
										{:else if shift.booking_status === 'cancellation_rejected'}
											<Badge class="bg-rose-100 text-rose-800 border-rose-300 text-[10px] font-bold">
												<AlertTriangle class="w-3 h-3 mr-0.5" />
												{i18n.isBangla ? 'বাতিল প্রত্যাখ্যাত (বুকড)' : 'Cancel Rejected (Booked)'}
											</Badge>
										{:else}
											<Badge class="bg-emerald-100 text-emerald-700 border-emerald-200 text-[10px] font-bold">
												<CheckCircle2 class="w-3 h-3 mr-0.5" />
												{i18n.isBangla ? 'বুকড' : 'Booked'}
											</Badge>
										{/if}
									{/if}
								</div>
								<h3 class="text-base font-black text-slate-900 mt-1.5">
									{i18n.isBangla ? shift.title_bn : shift.title}
								</h3>
							</div>
							<div class="text-right shrink-0">
								<div class="text-xs font-black text-emerald-600 font-mono">
									+{formatPrice(Math.round(shift.bonus_amount / 100))}
									{#if shift.surge_multiplier > 1.0}
										<span class="text-rose-600">({shift.surge_multiplier.toFixed(2)}x)</span>
									{/if}
								</div>
								<div class="text-[10px] text-slate-400">
									{i18n.isBangla ? 'শিফট বোনাস' : 'Shift Bonus'}
								</div>
							</div>
						</div>

						<div class="space-y-1 text-xs text-slate-600">
							<div class="flex items-center gap-1.5">
								<Clock class="w-3.5 h-3.5 text-slate-400" />
								<span class="font-semibold">
									{formatTime12h(shift.start_time)} – {formatTime12h(shift.end_time)}
								</span>
							</div>
							<div class="flex items-center gap-1.5">
								<MapPin class="w-3.5 h-3.5 text-slate-400" />
								<span>{shift.zone_name}</span>
							</div>
						</div>

						<!-- Capacity progress bar -->
						<div class="space-y-1">
							<div class="flex items-center justify-between text-[10px] font-semibold">
								<span class="text-slate-500">
									{i18n.isBangla ? 'ক্যাপাসিটি' : 'Capacity'}
								</span>
								<span class="{isFull ? 'text-rose-600' : 'text-slate-500'}">
									{#if isFull}
										{i18n.isBangla ? 'স্লট পূর্ণ' : 'Slot Full'}
									{:else}
										{i18n.isBangla
											? `বাকি: ${formatNumber(shift.spots_left)} / ${formatNumber(shift.max_capacity)}`
											: `${shift.spots_left} of ${shift.max_capacity} left`}
									{/if}
								</span>
							</div>
							<div
								class="h-1.5 w-full overflow-hidden rounded-full bg-slate-100"
								role="progressbar"
								aria-valuemin={0}
								aria-valuemax={100}
								aria-valuenow={filledPct}
							>
								<div
									class="h-full rounded-full transition-all duration-500 {isFull
										? 'bg-rose-400'
										: filledPct >= 75
										? 'bg-amber-400'
										: 'bg-emerald-500'}"
									style="width: {filledPct}%"
								></div>
							</div>
						</div>

						<div class="flex items-center justify-between pt-2 border-t border-slate-100">
							{#if shift.is_booked && shift.booking_status === 'cancellation_requested'}
								<span class="text-[11px] font-medium text-amber-700 flex items-center gap-1">
									<Clock class="w-3.5 h-3.5" />
									{i18n.isBangla ? 'পর্যালোচনা চলছে...' : 'Review pending...'}
								</span>
								<Button
									size="sm"
									variant="outline"
									disabled={true}
									class="rounded-xl text-xs font-bold border-amber-200 bg-amber-50 text-amber-800 opacity-90 cursor-not-allowed"
								>
									{i18n.isBangla ? 'বাতিলের অনুরোধ জমা আছে' : 'Cancellation Under Review'}
								</Button>
							{:else if shift.is_booked}
								<span class="text-[11px] font-semibold text-emerald-700">
									{i18n.isBangla ? 'শিফট নিশ্চিত রয়েছে' : 'Shift confirmed'}
								</span>
								<Button
									size="sm"
									variant="outline"
									disabled={isBusy}
									onclick={() => {
										requestCancelSlot = shift;
										cancellationReason = '';
										cancellationReasonPreset = '';
									}}
									class="rounded-xl text-xs font-bold cursor-pointer border-rose-200 text-rose-600 hover:bg-rose-50"
								>
									{#if isBusy}
										<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
										{i18n.isBangla ? 'অপেক্ষা করুন...' : 'Updating...'}
									{:else}
										<AlertTriangle class="w-3.5 h-3.5 mr-1.5" />
										{i18n.isBangla ? 'বাতিলের অনুরোধ' : 'Request Cancel'}
									{/if}
								</Button>
							{:else}
								<div></div>
								<Button
									size="sm"
									variant="default"
									disabled={isBusy || isFull}
									onclick={() => bookShift(shift)}
									class="rounded-xl text-xs font-bold cursor-pointer bg-emerald-600 hover:bg-emerald-700 text-white"
								>
									{#if isBusy}
										<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
										{i18n.isBangla ? 'অপেক্ষা করুন...' : 'Updating...'}
									{:else}
										{i18n.isBangla ? 'শিফট বুক করুন' : 'Book Shift'}
									{/if}
								</Button>
							{/if}
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}

	<!-- Recent Duty Sessions Log -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs">
		<CardContent class="p-5 space-y-3">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<History class="w-4 h-4 text-[#5B4DFF]" />
					<span>{i18n.isBangla ? 'সাম্প্রতিক ডিউটি সেশন লগ' : 'Recent Duty Sessions'}</span>
				</h2>
				<span class="text-[11px] font-semibold text-slate-400">
					{formatNumber(recentSessions.length)} {i18n.isBangla ? 'টি সেশন' : 'sessions'}
				</span>
			</div>

			{#if loading}
				<!-- Skeleton rows while initial data loads -->
				<div class="divide-y divide-slate-100">
					{#each [1, 2, 3] as _}
						<div class="py-2.5 flex items-center justify-between gap-3">
							<div class="h-3.5 w-36 rounded-full bg-slate-100 animate-pulse"></div>
							<div class="h-3.5 w-20 rounded-full bg-slate-100 animate-pulse"></div>
						</div>
					{/each}
				</div>
			{:else if recentSessions.length === 0}
				<p class="text-xs text-slate-500 py-4 text-center">
					{i18n.isBangla ? 'এখনও কোনো ডিউটি সেশন রেকর্ড নেই।' : 'No duty sessions recorded yet.'}
				</p>
			{:else}
				<div class="divide-y divide-slate-100">
					{#each recentSessions as sess (sess.id)}
						{@const dur = sessionDurationMins(sess)}
						<div class="py-2.5 flex items-center justify-between gap-3 text-xs">
							<div class="min-w-0">
								<div class="flex items-center gap-2">
									<span class="font-bold text-slate-800">
										{toDate(sess.started_at).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
											month: 'short',
											day: 'numeric',
											hour: '2-digit',
											minute: '2-digit'
										})}
									</span>
									{#if !sess.ended_at}
										<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px] font-bold">
											{i18n.isBangla ? 'চলমান' : 'Active'}
										</Badge>
									{:else if dur != null}
										<span class="text-[11px] text-slate-400 font-mono">
											{formatNumber(dur)} {i18n.isBangla ? 'মি.' : 'min'}
										</span>
									{/if}
								</div>
							</div>
							<div class="text-right font-mono shrink-0">
								<span class="font-bold text-emerald-600">{formatPrice(Math.round((sess.total_earned || 0) / 100))}</span>
								<span class="text-[11px] text-slate-400 ml-2">
									({formatNumber(sess.total_deliveries || 0)} {i18n.isBangla ? 'অর্ডার' : 'trips'})
								</span>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</CardContent>
	</Card>
</div>
