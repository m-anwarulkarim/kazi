<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		ArrowLeft,
		RefreshCw,
		Car,
		Package,
		Bike,
		MapPin,
		Phone,
		User,
		Clock,
		AlertCircle,
		Copy,
		Check,
		ExternalLink,
		Printer,
		ShieldCheck,
		KeyRound,
		Star,
		CreditCard,
		Navigation,
		CheckCircle2,
		XCircle,
		ArrowRight,
		FileText,
		Pause,
		Play,
		AlertTriangle,
		Pencil
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { DispatchActions } from '../../../dispatch/_lib/actions.svelte';
	import type { DispatchItem } from '../../../dispatch/_lib/types';
	import RiderControl from '../../../dispatch/_components/RiderControl.svelte';
	import ConfirmDialog from '../../../dispatch/_components/ConfirmDialog.svelte';
	import ArchiveAction from '$lib/components/admin/ArchiveAction.svelte';

	interface TimelineEntry {
		key: string;
		at: string | null;
	}

	interface BookingDetail {
		kind: 'ride' | 'parcel';
		id: string;
		ref: string;
		status: string;
		unified_status: string;
		amount: number; // paisa
		payment_method: string;
		pickup: string;
		dropoff: string;
		pickup_lat?: number | null;
		pickup_lng?: number | null;
		dropoff_lat?: number | null;
		dropoff_lng?: number | null;
		created_at: string;
		archived?: boolean;
		has_codes?: boolean;
		requires_rider?: boolean;
		awaiting_rider?: boolean;
		allowed_next_statuses?: string[];
		customer_id?: string | null;
		customer_name: string;
		customer_phone: string;
		driver_id: string | null;
		driver_name: string;
		driver_phone: string;
		driver_vehicle_type?: string;
		driver_vehicle_number?: string;
		driver_rating?: number;
		cancel_reason?: string;
		timeline: TimelineEntry[];
		extra: Record<string, any>;
	}

	const isBn = $derived(i18n.locale === 'bn');
	const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
	const TERMINAL = ['delivered', 'cancelled', 'refunded'];

	const kind = $derived(page.params.kind ?? '');
	const id = $derived(page.params.id ?? '');
	const validParams = $derived((kind === 'ride' || kind === 'parcel') && UUID_RE.test(id));

	let loading = $state(true);
	let notFound = $state(false);
	let error = $state('');
	let booking = $state<BookingDetail | null>(null);
	let copiedField = $state('');
	let reqId = 0;

	// Live auto-refresh for active bookings
	let autoRefresh = $state(true);
	let pollTimer: ReturnType<typeof setInterval> | undefined;

	// Operations controls
	const dispatchActions = new DispatchActions(() => load(true));
	let pickedDriverId = $state('');
	let statusUpdating = $state(false);
	let cancelDialogOpen = $state(false);
	let cancelReasonInput = $state('');

	// Audited OTP/PIN reveal
	let revealingCodes = $state(false);
	let revealedCodes = $state<Record<string, string> | null>(null);

	const STATUS_CLS: Record<string, string> = {
		placed: 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20',
		assigned: 'bg-cyan-500/10 text-cyan-700 dark:text-cyan-400 border-cyan-500/20',
		picked_up: 'bg-sky-500/10 text-sky-700 dark:text-sky-400 border-sky-500/20',
		in_transit: 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20',
		delivered: 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400 border-emerald-500/20',
		cancelled: 'bg-rose-500/10 text-rose-700 dark:text-rose-400 border-rose-500/20',
		refunded: 'bg-orange-500/10 text-orange-700 dark:text-orange-400 border-orange-500/20'
	};

	const STATUS_LABEL: Record<string, [string, string]> = {
		placed: ['নতুন', 'Placed'],
		assigned: ['রাইডার নিশ্চিত', 'Rider Assigned'],
		picked_up: ['পিকআপ হয়েছে', 'Picked Up'],
		in_transit: ['চলমান', 'In Transit'],
		delivered: ['সম্পন্ন', 'Delivered'],
		cancelled: ['বাতিল', 'Cancelled'],
		refunded: ['রিফান্ডেড', 'Refunded']
	};

	const RAW_ACTION_LABEL: Record<string, [string, string]> = {
		accepted: ['রাইডার কনফার্ম করুন', 'Mark Accepted'],
		driver_arriving: ['রাইডার পৌঁছাচ্ছেন', 'Driver Arriving'],
		in_progress: ['ট্রিপ শুরু করুন', 'Start Trip'],
		completed: ['ট্রিপ সম্পন্ন করুন', 'Complete Trip'],
		rider_assigned: ['রাইডার অ্যাসাইনড', 'Mark Rider Assigned'],
		picked_up: ['পিকআপ সম্পন্ন', 'Mark Picked Up'],
		in_transit: ['পথে আছে (In Transit)', 'Mark In Transit'],
		delivered: ['ডেলিভার্ড করুন', 'Mark Delivered'],
		cancelled: ['বুকিং বাতিল করুন', 'Cancel Booking']
	};

	const TIMELINE_LABEL: Record<string, [string, string]> = {
		requested: ['অনুরোধ করা হয়েছে', 'Requested'],
		placed: ['অর্ডার তৈরি হয়েছে', 'Placed'],
		accepted: ['রাইডার গ্রহণ করেছেন', 'Accepted by Rider'],
		picked_up: ['পিকআপ সম্পন্ন', 'Picked Up'],
		completed: ['ট্রিপ সম্পন্ন হয়েছে', 'Trip Completed'],
		delivered: ['ডেলিভারি সম্পন্ন', 'Delivered'],
		cancelled: ['বাতিল করা হয়েছে', 'Cancelled']
	};

	const isTerminal = $derived(Boolean(booking && TERMINAL.includes(booking.unified_status)));

	// Admin Edit Modal state
	let editModalOpen = $state(false);
	let savingBookingEdit = $state(false);
	let editForm = $state({
		pickup_address: '',
		dropoff_address: '',
		amount_bdt: '',
		cod_amount_bdt: '',
		payment_method: '',
		sender_name: '',
		sender_phone: '',
		receiver_name: '',
		receiver_phone: '',
		notes: ''
	});

	function openEditModal() {
		if (!booking) return;
		const x = booking.extra || {};
		editForm = {
			pickup_address: booking.pickup || '',
			dropoff_address: booking.dropoff || '',
			amount_bdt: ((booking.amount || 0) / 100).toFixed(2),
			cod_amount_bdt: ((Number(x.cod_amount || 0)) / 100).toFixed(2),
			payment_method: (booking.payment_method || 'cash').toLowerCase(),
			sender_name: booking.customer_name || '',
			sender_phone: booking.customer_phone || '',
			receiver_name: String(x.receiver_name || ''),
			receiver_phone: String(x.receiver_phone || ''),
			notes: String(booking.kind === 'ride' ? x.admin_notes || '' : x.notes || '')
		};
		editModalOpen = true;
	}

	async function saveBookingEdits() {
		if (!booking || savingBookingEdit) return;
		const x = booking.extra || {};
		const updates: { field: string; value: string }[] = [];

		if (!isTerminal) {
			if (editForm.pickup_address.trim() !== (booking.pickup || '').trim()) {
				updates.push({ field: 'pickup_address', value: editForm.pickup_address.trim() });
			}
			if (editForm.dropoff_address.trim() !== (booking.dropoff || '').trim()) {
				updates.push({ field: 'dropoff_address', value: editForm.dropoff_address.trim() });
			}
			const curAmt = ((booking.amount || 0) / 100).toFixed(2);
			if (editForm.amount_bdt.trim() !== curAmt) {
				updates.push({
					field: booking.kind === 'ride' ? 'total_fare' : 'delivery_fee',
					value: editForm.amount_bdt.trim()
				});
			}
			if (booking.kind === 'ride') {
				if (editForm.payment_method !== (booking.payment_method || 'cash').toLowerCase()) {
					updates.push({ field: 'payment_method', value: editForm.payment_method });
				}
			} else {
				const curCod = ((Number(x.cod_amount || 0)) / 100).toFixed(2);
				if (editForm.cod_amount_bdt.trim() !== curCod) {
					updates.push({ field: 'cod_amount', value: editForm.cod_amount_bdt.trim() });
				}
				if (editForm.sender_name.trim() !== (booking.customer_name || '').trim()) {
					updates.push({ field: 'sender_name', value: editForm.sender_name.trim() });
				}
				if (editForm.sender_phone.trim() !== (booking.customer_phone || '').trim()) {
					updates.push({ field: 'sender_phone', value: editForm.sender_phone.trim() });
				}
				if (editForm.receiver_name.trim() !== String(x.receiver_name || '').trim()) {
					updates.push({ field: 'receiver_name', value: editForm.receiver_name.trim() });
				}
				if (editForm.receiver_phone.trim() !== String(x.receiver_phone || '').trim()) {
					updates.push({ field: 'receiver_phone', value: editForm.receiver_phone.trim() });
				}
			}
		}

		const prevNotes = String(booking.kind === 'ride' ? x.admin_notes || '' : x.notes || '').trim();
		if (editForm.notes.trim() !== prevNotes) {
			updates.push({
				field: booking.kind === 'ride' ? 'admin_notes' : 'notes',
				value: editForm.notes.trim()
			});
		}

		if (updates.length === 0) {
			editModalOpen = false;
			return;
		}

		savingBookingEdit = true;
		try {
			for (const u of updates) {
				const res = await api.put(`/admin/bookings/${booking.kind}/${booking.id}/field`, u);
				if (!res.success) {
					toast.error(res.error || res.message || (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Update failed'));
					return;
				}
			}
			toast.success(isBn ? 'বুকিংয়ের তথ্য সফলভাবে আপডেট হয়েছে' : 'Booking details updated');
			editModalOpen = false;
			await load(true);
		} catch (e) {
			toast.error(e instanceof Error ? e.message : (isBn ? 'আপডেট ব্যর্থ হয়েছে' : 'Update failed'));
		} finally {
			savingBookingEdit = false;
		}
	}

	const forwardStatuses = $derived(
		(booking?.allowed_next_statuses ?? []).filter((s) => s !== 'cancelled')
	);
	const canCancel = $derived(
		Boolean(booking && !isTerminal && (booking.allowed_next_statuses ?? []).includes('cancelled'))
	);

	const taka = (paisa: number) => {
		const v = (paisa || 0) / 100;
		return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
	};

	function fmt(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (isNaN(d.getTime())) return '—';
		return d.toLocaleString(i18n.intlLocale, {
			timeZone: i18n.timezone,
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
	}

	function formatDelta(prevIso?: string | null, currIso?: string | null): string {
		if (!prevIso || !currIso) return '';
		const a = Date.parse(prevIso);
		const b = Date.parse(currIso);
		if (!Number.isFinite(a) || !Number.isFinite(b) || b <= a) return '';
		const sec = Math.round((b - a) / 1000);
		if (sec < 60) return isBn ? `+${formatNumber(sec)} সে.` : `+${sec}s`;
		const min = Math.round(sec / 60);
		if (min < 60) return isBn ? `+${formatNumber(min)} মি.` : `+${min}m`;
		const hr = Math.floor(min / 60);
		const rem = min % 60;
		return isBn
			? `+${formatNumber(hr)} ঘ. ${formatNumber(rem)} মি.`
			: `+${hr}h ${rem}m`;
	}

	function googleMapsRouteUrl(b: BookingDetail): string | null {
		if (b.pickup_lat != null && b.pickup_lng != null && b.dropoff_lat != null && b.dropoff_lng != null) {
			return `https://www.google.com/maps/dir/?api=1&origin=${b.pickup_lat},${b.pickup_lng}&destination=${b.dropoff_lat},${b.dropoff_lng}&travelmode=driving`;
		}
		if (b.pickup && b.dropoff) {
			return `https://www.google.com/maps/dir/?api=1&origin=${encodeURIComponent(b.pickup)}&destination=${encodeURIComponent(b.dropoff)}`;
		}
		return null;
	}

	function asDispatchItem(b: BookingDetail): DispatchItem {
		return {
			id: b.id,
			status: b.status,
			driver_id: b.driver_id,
			driver_name: b.driver_name,
			driver_phone: b.driver_phone,
			awaiting_rider: Boolean(b.awaiting_rider),
			requires_rider: b.requires_rider !== false,
			order_number: b.ref,
			tracking_code: b.ref
		} as DispatchItem;
	}

	async function load(silent = false) {
		if (kind === 'food' && UUID_RE.test(id)) {
			await goto(`/admin/orders/${id}`, { replaceState: true });
			return;
		}
		if (!validParams) {
			loading = false;
			notFound = true;
			return;
		}
		const mine = ++reqId;
		if (!silent) loading = true;
		error = '';
		notFound = false;
		try {
			const res = await api.get<BookingDetail>(`/admin/bookings/${kind}/${id}`);
			if (mine !== reqId) return;
			if (res.success && res.data) {
				booking = res.data;
			} else if (/not found/i.test(res.error || res.message || '')) {
				notFound = true;
			} else if (!silent || !booking) {
				error = res.error || res.message || t('failed_to_load_booking');
			}
		} catch (e) {
			if (mine !== reqId) return;
			if (!silent || !booking) {
				error = e instanceof Error ? e.message : t('failed_to_load_booking');
			}
		} finally {
			if (mine === reqId) loading = false;
		}
	}

	async function updateStatus(nextStatus: string, reason = '') {
		if (!booking || statusUpdating) return;
		statusUpdating = true;
		try {
			const res = await api.put('/admin/dispatch/status', {
				entity_type: booking.kind,
				entity_id: booking.id,
				status: nextStatus,
				cancel_reason: reason || undefined
			});
			if (res.success) {
				toast.success(
					nextStatus === 'cancelled'
						? isBn
							? 'বুকিং বাতিল করা হয়েছে'
							: 'Booking cancelled'
						: isBn
							? 'স্ট্যাটাস সফলভাবে আপডেট হয়েছে'
							: 'Status updated'
				);
				cancelDialogOpen = false;
				cancelReasonInput = '';
				await load(true);
			} else {
				toast.error(res.error || res.message || (isBn ? 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে' : 'Status update failed'));
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : isBn ? 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে' : 'Status update failed');
		} finally {
			statusUpdating = false;
		}
	}

	async function revealCodes() {
		if (!booking || revealingCodes) return;
		revealingCodes = true;
		try {
			const res = await api.post<Record<string, string>>('/admin/dispatch/reveal-codes', {
				entity_type: booking.kind,
				entity_id: booking.id
			});
			if (res.success && res.data) {
				revealedCodes = res.data;
				if (Object.keys(res.data).length === 0) {
					toast.info(isBn ? 'এই বুকিংয়ে কোনো PIN/OTP সেট করা নেই' : 'No PIN/OTP codes set on this booking');
				} else {
					toast.success(isBn ? 'সিকিউরিটি কোড প্রদর্শিত হয়েছে (অডিট লগড)' : 'Codes revealed (audit logged)');
				}
			} else {
				toast.error(res.error || res.message || (isBn ? 'কোড লোড করা যায়নি' : 'Could not reveal codes'));
			}
		} catch {
			toast.error(isBn ? 'কোড লোড করা যায়নি' : 'Could not reveal codes');
		} finally {
			revealingCodes = false;
		}
	}

	async function copyText(val: string, key: string) {
		if (!val) return;
		try {
			await navigator.clipboard.writeText(val);
			copiedField = key;
			toast.success(isBn ? `"${val}" কপি করা হয়েছে` : `Copied "${val}"`);
			setTimeout(() => {
				if (copiedField === key) copiedField = '';
			}, 2000);
		} catch {
			toast.error(t('could_not_copy_to_clipboard'));
		}
	}

	onMount(() => {
		load();
		pollTimer = setInterval(() => {
			if (!autoRefresh || document.hidden || loading || isTerminal) return;
			load(true);
		}, 15000);
	});

	onDestroy(() => {
		if (pollTimer) clearInterval(pollTimer);
	});

	const financialRows = $derived.by(() => {
		if (!booking) return [] as { label: string; value: string; accent?: boolean }[];
		const x = booking.extra || {};
		const rows: { label: string; value: string; accent?: boolean }[] = [];
		const pm = (booking.payment_method || '').toUpperCase();
		if (pm) rows.push({ label: isBn ? 'পেমেন্ট মেথড' : 'Payment Method', value: pm });

		if (booking.kind === 'ride') {
			if (x.base_fare != null && Number(x.base_fare) > 0) {
				rows.push({ label: isBn ? 'বেস ভাড়া' : 'Base Fare', value: taka(Number(x.base_fare)) });
			}
			if (x.surge_multiplier && Number(x.surge_multiplier) !== 1) {
				rows.push({
					label: isBn ? 'সার্জ মাল্টিপ্লায়ার' : 'Surge Multiplier',
					value: `x${Number(x.surge_multiplier).toFixed(2)}`,
					accent: true
				});
			}
		} else {
			rows.push({ label: isBn ? 'ডেলিভারি ফি' : 'Delivery Fee', value: taka(booking.amount) });
			if (x.cod_amount && Number(x.cod_amount) > 0) {
				rows.push({
					label: isBn ? 'ক্যাশ অন ডেলিভারি (COD)' : 'Cash on Delivery (COD)',
					value: taka(Number(x.cod_amount)),
					accent: true
				});
			}
		}
		return rows;
	});

	const specRows = $derived.by(() => {
		if (!booking) return [] as { label: string; value: string; phone?: string }[];
		const x = booking.extra || {};
		const rows: { label: string; value: string; phone?: string }[] = [];
		const add = (bn: string, en: string, v: unknown, phone?: string) => {
			if (v === null || v === undefined || v === '') return;
			rows.push({ label: isBn ? bn : en, value: String(v), phone });
		};

		if (booking.kind === 'ride') {
			add('যানবাহনের ধরন', 'Vehicle Type', x.vehicle_type);
			if (x.distance_meters != null) {
				add('মোট দূরত্ব', 'Distance', `${(Number(x.distance_meters) / 1000).toFixed(1)} km`);
			}
			if (x.duration_seconds != null) {
				add('আনুমানিক সময়', 'Duration', `${Math.round(Number(x.duration_seconds) / 60)} min`);
			}
			add('বাতিল করেছেন', 'Cancelled By', x.cancelled_by);
			add('অ্যাডমিন নোট', 'Admin Notes', x.admin_notes);
		} else {
			add('প্রাপকের নাম', 'Receiver Name', x.receiver_name);
			add('প্রাপকের ফোন', 'Receiver Phone', x.receiver_phone, x.receiver_phone || undefined);
			add('পার্সেল ক্যাটাগরি', 'Parcel Category', x.parcel_category);
			add('যানবাহন', 'Vehicle Type', x.vehicle_type);
			if (x.weight_kg) add('ওজন', 'Weight', `${x.weight_kg} kg`);
			if (x.is_fragile) add('হ্যান্ডলিং', 'Handling', t('fragile'));
			add('বুক করেছেন', 'Booked By', x.booked_by_role);
			if (x.scheduled_at) add('শিডিউল সময়', 'Scheduled At', fmt(x.scheduled_at));
			add('নোটস', 'Notes', x.notes);
		}
		return rows;
	});
</script>

<svelte:head>
	<title>{booking?.ref || t('booking')} · KAZI Admin</title>
</svelte:head>

<div class="space-y-4 sm:space-y-5 p-3 sm:p-4 md:p-6 max-w-6xl mx-auto">
	<!-- Top Navigation & Utility Bar -->
	<div class="flex items-center justify-between gap-3 flex-wrap print:hidden">
		<a
			href="/admin/bookings"
			class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-xs font-bold text-slate-700 dark:text-slate-200 hover:border-[#5B4DFF] hover:text-[#5B4DFF] transition-colors"
		>
			<ArrowLeft class="w-3.5 h-3.5" />
			<span>{t('all_bookings_28')}</span>
		</a>

		<div class="flex items-center gap-2 flex-wrap">
			{#if booking && !isTerminal}
				<button
					type="button"
					onclick={() => (autoRefresh = !autoRefresh)}
					class="h-8 px-2.5 rounded-xl border text-[11px] font-bold inline-flex items-center gap-1.5 cursor-pointer transition-colors {autoRefresh
						? 'border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
						: 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-500'}"
				>
					<span class="w-2 h-2 rounded-full {autoRefresh ? 'bg-emerald-500 animate-pulse' : 'bg-slate-400'}"></span>
					<span>{autoRefresh ? (isBn ? 'লাইভ • ১৫সে.' : 'Live • 15s') : isBn ? 'পজ' : 'Paused'}</span>
					{#if autoRefresh}<Pause class="w-3 h-3" />{:else}<Play class="w-3 h-3" />{/if}
				</button>
			{/if}

			{#if booking}
				<Button
					variant="outline"
					size="sm"
					onclick={openEditModal}
					class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1.5 border-[#5B4DFF]/30 text-[#5B4DFF] hover:bg-[#5B4DFF]/5"
				>
					<Pencil class="w-3.5 h-3.5" />
					<span>{isBn ? 'তথ্য এডিট করুন' : 'Edit Details'}</span>
				</Button>

				<Button
					variant="outline"
					size="sm"
					onclick={() => window.print()}
					class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1.5 border-slate-200 dark:border-slate-700"
				>
					<Printer class="w-3.5 h-3.5" />
					<span>{isBn ? 'প্রিন্ট' : 'Print'}</span>
				</Button>

				{#if isTerminal}
					<ArchiveAction
						entityType={booking.kind}
						id={booking.id}
						label={booking.ref}
						size="sm"
						onDone={() => goto('/admin/bookings')}
					/>
				{/if}
			{/if}

			<Button
				variant="outline"
				size="sm"
				onclick={() => load()}
				disabled={loading}
				class="h-8 rounded-xl text-xs font-bold cursor-pointer gap-1.5 border-slate-200 dark:border-slate-700"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span>{t('refresh')}</span>
			</Button>
		</div>
	</div>

	{#if loading && !booking}
		<div class="py-24 text-center text-slate-400 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800" role="status">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm font-semibold">{t('loading_1')}</p>
		</div>
	{:else if notFound}
		<div class="py-20 px-6 text-center space-y-3 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800">
			<AlertCircle class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-600" />
			<p class="text-base font-bold text-slate-800 dark:text-slate-200">{t('booking_not_found')}</p>
			<a href="/admin/bookings" class="inline-block">
				<Button size="sm" class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer">
					{t('all_bookings_28')}
				</Button>
			</a>
		</div>
	{:else if error && !booking}
		<div role="alert" class="p-4 rounded-2xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-950/30 text-rose-700 dark:text-rose-300 text-xs font-medium flex items-center gap-2">
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{error}</span>
		</div>
	{:else if booking}
		{@const cls = STATUS_CLS[booking.unified_status] || 'bg-slate-500/10 text-slate-700 dark:text-slate-300 border-slate-500/20'}
		{@const lbl = STATUS_LABEL[booking.unified_status]}
		{@const mapsUrl = googleMapsRouteUrl(booking)}

		<!-- Hero Summary Card -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs overflow-hidden">
			<CardContent class="p-5 sm:p-6 flex flex-wrap items-start justify-between gap-4">
				<div class="space-y-2 min-w-0">
					<div class="flex items-center gap-2 flex-wrap">
						<span
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-bold border {booking.kind === 'ride'
								? 'bg-blue-500/10 text-blue-700 dark:text-blue-400 border-blue-500/20'
								: 'bg-purple-500/10 text-purple-700 dark:text-purple-400 border-purple-500/20'}"
						>
							{#if booking.kind === 'ride'}<Car class="w-3.5 h-3.5" />{:else}<Package class="w-3.5 h-3.5" />{/if}
							<span>{booking.kind === 'ride' ? t('ride') : t('parcel')}</span>
						</span>
						<Badge class="border font-bold text-xs px-2.5 py-1 {cls}">
							{lbl ? (isBn ? lbl[0] : lbl[1]) : booking.status}
						</Badge>
						{#if booking.awaiting_rider}
							<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-rose-500/10 text-rose-600 dark:text-rose-400 border border-rose-500/20 text-[11px] font-bold">
								<span class="w-1.5 h-1.5 rounded-full bg-rose-500 animate-pulse"></span>
								<span>{isBn ? 'রাইডার অপেক্ষমাণ' : 'Awaiting Rider'}</span>
							</span>
						{/if}
						{#if booking.archived}
							<Badge variant="outline" class="text-[10px] font-bold border-slate-300 dark:border-slate-700 text-slate-500">
								{isBn ? 'আর্কাইভড' : 'Archived'}
							</Badge>
						{/if}
					</div>

					<div class="flex items-center gap-2 flex-wrap">
						<h1 class="font-mono text-2xl sm:text-3xl font-black text-slate-900 dark:text-white tracking-tight break-all">
							{booking.ref}
						</h1>
						<button
							type="button"
							onclick={() => copyText(booking!.ref, 'ref')}
							aria-label={t('copy_reference')}
							class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 hover:text-[#5B4DFF] cursor-pointer transition-colors print:hidden"
						>
							{#if copiedField === 'ref'}<Check class="w-4 h-4 text-emerald-600" />{:else}<Copy class="w-4 h-4" />{/if}
						</button>
					</div>

					<div class="text-xs text-slate-500 dark:text-slate-400 flex items-center gap-2 flex-wrap">
						<span class="inline-flex items-center gap-1">
							<Clock class="w-3.5 h-3.5" />
							<span>{fmt(booking.created_at)}</span>
						</span>
						<span>•</span>
						<span class="font-mono text-[11px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
							{booking.status}
						</span>
					</div>
				</div>

				<div class="text-left sm:text-right bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70 rounded-2xl px-4 py-3 min-w-[160px]">
					<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{t('total_amount')}</div>
					<div class="font-mono text-2xl sm:text-3xl font-black text-emerald-600 dark:text-emerald-400 mt-0.5">
						{taka(booking.amount)}
					</div>
					{#if booking.payment_method}
						<div class="inline-flex items-center gap-1 text-[11px] font-bold text-slate-500 dark:text-slate-400 mt-1">
							<CreditCard class="w-3 h-3" />
							<span>{booking.payment_method.toUpperCase()}</span>
						</div>
					{/if}
				</div>
			</CardContent>
		</Card>

		{#if booking.cancel_reason}
			<div class="p-4 rounded-2xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-500/30 text-rose-800 dark:text-rose-200 text-xs flex items-start gap-2.5">
				<AlertTriangle class="w-4 h-4 text-rose-600 dark:text-rose-400 shrink-0 mt-0.5" />
				<div>
					<strong class="font-bold">{t('cancel_reason')}</strong>
					<span class="ml-1">{booking.cancel_reason}</span>
				</div>
			</div>
		{/if}

		<!-- Admin Operations Control Bar (Active Bookings) -->
		{#if !isTerminal}
			<Card class="rounded-2xl border-indigo-200/80 dark:border-indigo-500/30 bg-gradient-to-r from-indigo-50/70 via-white to-violet-50/50 dark:from-indigo-950/30 dark:via-slate-900 dark:to-violet-950/20 shadow-xs print:hidden">
				<CardContent class="p-4 sm:p-5 space-y-4">
					<div class="flex items-center justify-between gap-2 flex-wrap">
						<div class="flex items-center gap-2">
							<ShieldCheck class="w-4 h-4 text-[#5B4DFF] dark:text-indigo-400" />
							<span class="text-xs font-extrabold text-slate-900 dark:text-white uppercase tracking-wider">
								{isBn ? 'অ্যাডমিন অপারেশন কন্ট্রোল' : 'Admin Operations Console'}
							</span>
						</div>
						{#if booking.has_codes}
							<Button
								type="button"
								variant="outline"
								size="sm"
								disabled={revealingCodes}
								onclick={revealCodes}
								class="h-8 rounded-xl text-xs font-bold gap-1.5 border-amber-300 dark:border-amber-500/40 bg-amber-50/70 dark:bg-amber-500/10 text-amber-800 dark:text-amber-300 hover:bg-amber-100 cursor-pointer"
							>
								<KeyRound class="w-3.5 h-3.5" />
								<span>{revealingCodes ? (isBn ? 'লোড হচ্ছে...' : 'Revealing...') : isBn ? 'PIN / OTP দেখুন (অডিট লগড)' : 'Reveal PIN / OTP (Audited)'}</span>
							</Button>
						{/if}
					</div>

					{#if revealedCodes && Object.keys(revealedCodes).length > 0}
						<div class="p-3 rounded-xl bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-500/30 flex items-center gap-4 flex-wrap">
							{#each Object.entries(revealedCodes) as [codeKey, codeVal] (codeKey)}
								<div class="flex items-center gap-2">
									<span class="text-[11px] font-bold uppercase text-amber-700 dark:text-amber-300">
										{codeKey.replace(/_/g, ' ')}:
									</span>
									<span class="font-mono text-sm font-black tracking-widest px-2.5 py-0.5 rounded-lg bg-white dark:bg-slate-900 border border-amber-300 dark:border-amber-500/40 text-slate-900 dark:text-white">
										{codeVal}
									</span>
									<button
										type="button"
										onclick={() => copyText(codeVal, codeKey)}
										class="p-1 rounded hover:bg-amber-200/50 text-amber-700 dark:text-amber-300 cursor-pointer"
										aria-label="Copy code"
									>
										{#if copiedField === codeKey}<Check class="w-3.5 h-3.5 text-emerald-600" />{:else}<Copy class="w-3.5 h-3.5" />{/if}
									</button>
								</div>
							{/each}
						</div>
					{/if}

					<!-- Direct Rider Management -->
					<div class="space-y-1.5">
						<div class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
							{isBn ? 'রাইডার অ্যাসাইন / পরিবর্তন / অটো-অ্যাসাইন' : 'Assign, Change or Auto-Assign Rider'}
						</div>
						<RiderControl
							kind={booking.kind}
							item={asDispatchItem(booking)}
							drivers={[]}
							actions={dispatchActions}
							bind:selectedDriverId={pickedDriverId}
						/>
					</div>

					<!-- Direct Status Progression & Cancel -->
					{#if forwardStatuses.length > 0 || canCancel}
						<div class="pt-3 border-t border-slate-200/70 dark:border-slate-800 flex items-center justify-between gap-2 flex-wrap">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-[11px] font-bold text-slate-500 dark:text-slate-400 mr-1">
									{isBn ? 'পরবর্তী ধাপ:' : 'Update Status:'}
								</span>
								{#each forwardStatuses as st (st)}
									{@const stLbl = RAW_ACTION_LABEL[st]}
									<Button
										type="button"
										size="sm"
										disabled={statusUpdating}
										onclick={() => updateStatus(st)}
										class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer {st === 'completed' || st === 'delivered'
											? 'bg-emerald-600 hover:bg-emerald-700 text-white'
											: 'bg-[#5B4DFF] hover:bg-[#4838F5] text-white'}"
									>
										<CheckCircle2 class="w-3.5 h-3.5" />
										<span>{stLbl ? (isBn ? stLbl[0] : stLbl[1]) : st}</span>
									</Button>
								{/each}
							</div>

							{#if canCancel}
								<Button
									type="button"
									variant="outline"
									size="sm"
									disabled={statusUpdating}
									onclick={() => (cancelDialogOpen = true)}
									class="h-8 rounded-xl text-xs font-bold gap-1.5 border-rose-300 dark:border-rose-500/40 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30 cursor-pointer"
								>
									<XCircle class="w-3.5 h-3.5" />
									<span>{isBn ? 'বুকিং বাতিল করুন' : 'Cancel Booking'}</span>
								</Button>
							{/if}
						</div>
					{/if}
				</CardContent>
			</Card>
		{/if}

		<!-- 2-Column Enterprise Layout -->
		<div class="grid grid-cols-1 lg:grid-cols-3 gap-5">
			<!-- Left 2 Columns: Route, Timeline & Specifications -->
			<div class="lg:col-span-2 space-y-5">
				<!-- Route & Map Card -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-4">
						<div class="flex items-center justify-between gap-2 flex-wrap">
							<div class="text-xs font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
								<MapPin class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('route')}</span>
							</div>
							{#if mapsUrl}
								<a
									href={mapsUrl}
									target="_blank"
									rel="noopener noreferrer"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-100 text-xs font-bold transition-colors print:hidden"
								>
									<Navigation class="w-3.5 h-3.5" />
									<span>{isBn ? 'Google Maps-এ রুট দেখুন' : 'Open Route in Maps'}</span>
									<ExternalLink class="w-3 h-3" />
								</a>
							{/if}
						</div>

						<div class="space-y-1">
							<div class="flex items-start gap-3">
								<div class="w-6 h-6 rounded-full bg-emerald-500/15 flex items-center justify-center shrink-0 mt-0.5">
									<span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>
								</div>
								<div class="min-w-0 flex-1">
									<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{t('otype_pickup')}</div>
									<div class="text-sm font-bold text-slate-900 dark:text-white break-words mt-0.5">
										{booking.pickup || '—'}
									</div>
									{#if booking.pickup_lat != null && booking.pickup_lng != null}
										<div class="text-[10px] font-mono text-slate-400 mt-0.5">
											{booking.pickup_lat.toFixed(5)}, {booking.pickup_lng.toFixed(5)}
										</div>
									{/if}
								</div>
							</div>

							<div class="border-l-2 border-dashed border-slate-200 dark:border-slate-700 ml-3 h-5"></div>

							<div class="flex items-start gap-3">
								<div class="w-6 h-6 rounded-full bg-rose-500/15 flex items-center justify-center shrink-0 mt-0.5">
									<span class="w-2.5 h-2.5 rounded-full bg-rose-500"></span>
								</div>
								<div class="min-w-0 flex-1">
									<div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{t('dropoff')}</div>
									<div class="text-sm font-bold text-slate-900 dark:text-white break-words mt-0.5">
										{booking.dropoff || '—'}
									</div>
									{#if booking.dropoff_lat != null && booking.dropoff_lng != null}
										<div class="text-[10px] font-mono text-slate-400 mt-0.5">
											{booking.dropoff_lat.toFixed(5)}, {booking.dropoff_lng.toFixed(5)}
										</div>
									{/if}
								</div>
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Vertical Stepper Timeline with Step Durations -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-4">
						<div class="text-xs font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
							<Clock class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('timeline')}</span>
						</div>

						<ol class="relative border-l-2 border-slate-200 dark:border-slate-800 ml-2.5 space-y-4">
							{#each booking.timeline as step, idx (step.key)}
								{@const lab = TIMELINE_LABEL[step.key]}
								{@const prevCompleted = idx > 0 ? booking.timeline.slice(0, idx).reverse().find((s) => s.at)?.at : null}
								{@const delta = step.at ? formatDelta(prevCompleted, step.at) : ''}
								{@const isCancelledStep = step.key === 'cancelled'}
								<li class="ml-5 {step.at ? '' : 'opacity-45'}">
									<span
										class="absolute -left-[9px] flex h-4 w-4 items-center justify-center rounded-full ring-4 ring-white dark:ring-slate-900 {step.at
											? isCancelledStep
												? 'bg-rose-500'
												: 'bg-emerald-500'
											: 'bg-slate-300 dark:bg-slate-700'}"
									></span>
									<div class="flex items-center justify-between gap-3 flex-wrap">
										<div class="flex items-center gap-2">
											<span class="text-xs font-bold text-slate-900 dark:text-white">
												{lab ? (isBn ? lab[0] : lab[1]) : step.key}
											</span>
											{#if delta}
												<span class="text-[10px] font-mono font-bold px-1.5 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400">
													{delta}
												</span>
											{/if}
										</div>
										<span class="text-[11px] font-mono text-slate-500 dark:text-slate-400">
											{fmt(step.at)}
										</span>
									</div>
								</li>
							{/each}
						</ol>
					</CardContent>
				</Card>

				<!-- Booking Specifications -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-3">
						<div class="text-xs font-extrabold text-slate-900 dark:text-white flex items-center gap-2">
							<FileText class="w-4 h-4 text-[#5B4DFF]" />
							<span>{booking.kind === 'ride' ? (isBn ? 'ট্রিপের বিবরণ' : 'Trip Specifications') : isBn ? 'পার্সেল ও প্রাপকের বিবরণ' : 'Parcel & Receiver Details'}</span>
						</div>

						<div class="divide-y divide-slate-100 dark:divide-slate-800">
							{#each specRows as row (row.label)}
								<div class="py-2.5 flex items-center justify-between gap-4 text-xs">
									<span class="text-slate-500 dark:text-slate-400">{row.label}</span>
									{#if row.phone}
										<a href="tel:{row.phone}" class="font-mono font-bold text-[#5B4DFF] hover:underline inline-flex items-center gap-1">
											<Phone class="w-3 h-3" />
											<span>{row.value}</span>
										</a>
									{:else}
										<span class="font-bold text-slate-900 dark:text-white text-right break-words">{row.value}</span>
									{/if}
								</div>
							{:else}
								<div class="py-4 text-xs text-slate-400 text-center">—</div>
							{/each}
						</div>
					</CardContent>
				</Card>
			</div>

			<!-- Right 1 Column: People & Financial Breakdown -->
			<div class="space-y-5">
				<!-- Customer Card -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-center justify-between">
							<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
								<User class="w-3.5 h-3.5 text-blue-500" />
								<span>{booking.kind === 'parcel' ? t('sender_29') : t('passenger')}</span>
							</div>
							{#if booking.customer_id}
								<a
									href="/admin/users/{booking.customer_id}"
									class="text-[11px] font-bold text-[#5B4DFF] hover:underline inline-flex items-center gap-1 print:hidden"
								>
									<span>{isBn ? 'প্রোফাইল' : 'Profile'}</span>
									<ArrowRight class="w-3 h-3" />
								</a>
							{/if}
						</div>

						<div class="flex items-center justify-between gap-3">
							<div class="min-w-0">
								<div class="text-sm font-bold text-slate-900 dark:text-white truncate">
									{booking.customer_name || t('admin_col_customer')}
								</div>
								<div class="text-xs font-mono text-slate-500 dark:text-slate-400 mt-0.5">
									{booking.customer_phone || '—'}
								</div>
							</div>
							{#if booking.customer_phone}
								<div class="flex items-center gap-1.5 shrink-0 print:hidden">
									<button
										type="button"
										onclick={() => copyText(booking!.customer_phone, 'cphone')}
										class="w-8 h-8 rounded-xl border border-slate-200 dark:border-slate-700 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center cursor-pointer"
										aria-label="Copy phone"
									>
										{#if copiedField === 'cphone'}<Check class="w-3.5 h-3.5 text-emerald-600" />{:else}<Copy class="w-3.5 h-3.5" />{/if}
									</button>
									<a
										href="tel:{booking.customer_phone}"
										class="inline-flex items-center gap-1.5 px-3 h-8 rounded-xl bg-blue-500/10 hover:bg-blue-500 text-blue-600 dark:text-blue-400 hover:text-white text-xs font-bold transition-colors"
									>
										<Phone class="w-3.5 h-3.5" />
										<span>{t('call')}</span>
									</a>
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>

				<!-- Rider / Driver Card -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-center justify-between">
							<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
								<Bike class="w-3.5 h-3.5 text-emerald-500" />
								<span>{t('ord_rider_assigned_label')}</span>
							</div>
							{#if booking.driver_id}
								<a
									href="/admin/riders/{booking.driver_id}"
									class="text-[11px] font-bold text-[#5B4DFF] hover:underline inline-flex items-center gap-1 print:hidden"
								>
									<span>{isBn ? 'প্রোফাইল' : 'Profile'}</span>
									<ArrowRight class="w-3 h-3" />
								</a>
							{/if}
						</div>

						{#if booking.driver_id}
							<div class="space-y-3">
								<div class="flex items-center justify-between gap-3">
									<div class="min-w-0">
										<div class="text-sm font-bold text-slate-900 dark:text-white truncate">
											{booking.driver_name || '—'}
										</div>
										<div class="text-xs font-mono text-slate-500 dark:text-slate-400 mt-0.5">
											{booking.driver_phone || '—'}
										</div>
									</div>
									{#if booking.driver_phone}
										<div class="flex items-center gap-1.5 shrink-0 print:hidden">
											<button
												type="button"
												onclick={() => copyText(booking!.driver_phone, 'dphone')}
												class="w-8 h-8 rounded-xl border border-slate-200 dark:border-slate-700 text-slate-500 hover:text-slate-900 dark:hover:text-white flex items-center justify-center cursor-pointer"
												aria-label="Copy rider phone"
											>
												{#if copiedField === 'dphone'}<Check class="w-3.5 h-3.5 text-emerald-600" />{:else}<Copy class="w-3.5 h-3.5" />{/if}
											</button>
											<a
												href="tel:{booking.driver_phone}"
												class="inline-flex items-center gap-1.5 px-3 h-8 rounded-xl bg-emerald-500/10 hover:bg-emerald-500 text-emerald-600 dark:text-emerald-400 hover:text-white text-xs font-bold transition-colors"
											>
												<Phone class="w-3.5 h-3.5" />
												<span>{t('call')}</span>
											</a>
										</div>
									{/if}
								</div>

								{#if booking.driver_vehicle_type || booking.driver_vehicle_number || (booking.driver_rating ?? 0) > 0}
									<div class="pt-2.5 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-2 flex-wrap text-xs">
										<div class="flex items-center gap-1.5 text-slate-600 dark:text-slate-300 font-semibold">
											{#if booking.driver_vehicle_type}
												<span class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 uppercase text-[10px] font-bold">
													{booking.driver_vehicle_type}
												</span>
											{/if}
											{#if booking.driver_vehicle_number}
												<span class="font-mono font-bold text-slate-800 dark:text-slate-200">
													{booking.driver_vehicle_number}
												</span>
											{/if}
										</div>
										{#if (booking.driver_rating ?? 0) > 0}
											<span class="inline-flex items-center gap-1 font-mono font-bold text-amber-600 dark:text-amber-400">
												<Star class="w-3.5 h-3.5 fill-amber-400 text-amber-500" />
												<span>{Number(booking.driver_rating).toFixed(1)}</span>
											</span>
										{/if}
									</div>
								{/if}
							</div>
						{:else}
							<div class="p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700/70 text-xs text-slate-500 dark:text-slate-400">
								{t('no_rider_assigned')}
							</div>
						{/if}
					</CardContent>
				</Card>

				<!-- Financial Breakdown Card -->
				<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
					<CardContent class="p-5 space-y-3">
						<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
							<CreditCard class="w-3.5 h-3.5 text-emerald-500" />
							<span>{isBn ? 'ভাড়া ও পেমেন্ট ব্রেকডাউন' : 'Fare & Payment Breakdown'}</span>
						</div>

						<div class="space-y-2.5 text-xs">
							{#each financialRows as row (row.label)}
								<div class="flex items-center justify-between gap-3">
									<span class="text-slate-500 dark:text-slate-400">{row.label}</span>
									<span class="font-mono font-bold {row.accent ? 'text-amber-600 dark:text-amber-400' : 'text-slate-900 dark:text-white'}">
										{row.value}
									</span>
								</div>
							{/each}

							<div class="pt-2.5 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
								<span class="font-extrabold text-slate-900 dark:text-white">{t('total_amount')}</span>
								<span class="font-mono text-base font-black text-emerald-600 dark:text-emerald-400">
									{taka(booking.amount)}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>
			</div>
		</div>
	{/if}
</div>

<!-- Rider Assign Confirmation Dialog -->
<ConfirmDialog
	open={dispatchActions.confirm !== null}
	title={dispatchActions.confirm?.title ?? ''}
	tone={dispatchActions.confirm?.tone ?? 'warn'}
	confirmLabel={dispatchActions.confirm?.confirmLabel ?? ''}
	onconfirm={() => dispatchActions.answerConfirm(true)}
	oncancel={() => dispatchActions.answerConfirm(false)}
>
	<p>{dispatchActions.confirm?.message}</p>
</ConfirmDialog>

<!-- Cancel Booking Confirmation Dialog -->
<ConfirmDialog
	open={cancelDialogOpen}
	title={isBn ? 'বুকিং বাতিল করবেন?' : 'Cancel this booking?'}
	tone="danger"
	confirmLabel={isBn ? 'হ্যাঁ, বাতিল করুন' : 'Confirm Cancel'}
	busy={statusUpdating}
	onconfirm={() => updateStatus('cancelled', cancelReasonInput)}
	oncancel={() => {
		if (!statusUpdating) cancelDialogOpen = false;
	}}
>
	<div class="space-y-3">
		<p class="text-xs text-slate-600 dark:text-slate-300">
			{isBn
				? `আপনি কি নিশ্চিতভাবে ${booking?.ref ?? ''} বাতিল করতে চান? এই কাজটি অডিট লগে সংরক্ষিত হবে।`
				: `Are you sure you want to cancel ${booking?.ref ?? ''}? This action will be recorded in the audit log.`}
		</p>
		<div>
			<label for="cancel-reason-input" class="text-[11px] font-bold text-slate-700 dark:text-slate-300 block mb-1">
				{isBn ? 'বাতিলের কারণ (ঐচ্ছিক)' : 'Cancellation Reason (Optional)'}
			</label>
			<textarea
				id="cancel-reason-input"
				bind:value={cancelReasonInput}
				rows="2"
				placeholder={isBn ? 'যেমন: কাস্টমার অনুরোধ করেছেন / রাইডার পাওয়া যায়নি' : 'e.g. Requested by customer / No rider available'}
				class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs text-slate-900 dark:text-white focus:border-[#5B4DFF] focus:outline-none"
			></textarea>
		</div>
	</div>
</ConfirmDialog>

{#if editModalOpen && booking}
	<div class="fixed inset-0 z-50 bg-slate-950/50 backdrop-blur-xs flex items-center justify-center p-4">
		<div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl shadow-2xl w-full max-w-lg max-h-[90vh] overflow-y-auto p-6 space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div>
					<h3 class="text-base font-black text-slate-900 dark:text-white">
						{isBn ? 'বুকিংয়ের তথ্য এডিট করুন' : 'Edit Booking Details'}
					</h3>
					<p class="text-xs text-slate-500 mt-0.5 font-mono">{booking.ref}</p>
				</div>
				<button type="button" onclick={() => (editModalOpen = false)} class="text-slate-400 hover:text-slate-600 cursor-pointer">✕</button>
			</div>

			{#if isTerminal}
				<div class="p-3 rounded-xl bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-500/30 text-xs text-amber-800 dark:text-amber-300">
					{isBn
						? 'এই বুকিংটি সম্পন্ন/বাতিল হয়ে গেছে, তাই শুধুমাত্র নোট এডিট করা যাবে।'
						: 'This booking is finalized; only notes can be updated.'}
				</div>
			{/if}

			<div class="space-y-3 text-xs">
				{#if !isTerminal}
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
							{isBn ? 'পিকআপ ঠিকানা' : 'Pickup Address'}
						</label>
						<input
							type="text"
							bind:value={editForm.pickup_address}
							class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
						/>
					</div>
					<div>
						<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
							{isBn ? 'ড্রপঅফ ঠিকানা' : 'Dropoff Address'}
						</label>
						<input
							type="text"
							bind:value={editForm.dropoff_address}
							class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
						/>
					</div>

					<div class="grid grid-cols-2 gap-3">
						<div>
							<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
								{booking.kind === 'ride' ? (isBn ? 'মোট ভাড়া (৳)' : 'Total Fare (BDT)') : (isBn ? 'ডেলিভারি ফি (৳)' : 'Delivery Fee (BDT)')}
							</label>
							<input
								type="number"
								step="0.01"
								min="0"
								bind:value={editForm.amount_bdt}
								class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs font-mono"
							/>
						</div>
						{#if booking.kind === 'ride'}
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'পেমেন্ট মেথড' : 'Payment Method'}
								</label>
								<select
									bind:value={editForm.payment_method}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
								>
									<option value="cash">Cash</option>
									<option value="cod">COD</option>
									<option value="bkash">bKash</option>
									<option value="nagad">Nagad</option>
									<option value="card">Card</option>
									<option value="wallet">Wallet</option>
								</select>
							</div>
						{:else}
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'COD অ্যামাউন্ট (৳)' : 'COD Amount (BDT)'}
								</label>
								<input
									type="number"
									step="0.01"
									min="0"
									bind:value={editForm.cod_amount_bdt}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs font-mono"
								/>
							</div>
						{/if}
					</div>

					{#if booking.kind === 'parcel'}
						<div class="grid grid-cols-2 gap-3">
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'প্রেরকের নাম' : 'Sender Name'}
								</label>
								<input
									type="text"
									bind:value={editForm.sender_name}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
								/>
							</div>
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'প্রেরকের ফোন' : 'Sender Phone'}
								</label>
								<input
									type="text"
									bind:value={editForm.sender_phone}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
								/>
							</div>
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'প্রাপকের নাম' : 'Receiver Name'}
								</label>
								<input
									type="text"
									bind:value={editForm.receiver_name}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
								/>
							</div>
							<div>
								<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
									{isBn ? 'প্রাপকের ফোন' : 'Receiver Phone'}
								</label>
								<input
									type="text"
									bind:value={editForm.receiver_phone}
									class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
								/>
							</div>
						</div>
					{/if}
				{/if}

				<div>
					<label class="block font-bold text-slate-700 dark:text-slate-300 mb-1">
						{isBn ? 'অ্যাডমিন / ডেলিভারি নোট' : 'Admin / Delivery Notes'}
					</label>
					<textarea
						rows="3"
						bind:value={editForm.notes}
						class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 px-3 py-2 text-xs"
					></textarea>
				</div>
			</div>

			<div class="flex justify-end gap-2 pt-2 border-t border-slate-100 dark:border-slate-800">
				<Button variant="outline" size="sm" onclick={() => (editModalOpen = false)} disabled={savingBookingEdit} class="rounded-xl text-xs">
					{isBn ? 'বাতিল' : 'Cancel'}
				</Button>
				<Button size="sm" onclick={saveBookingEdits} disabled={savingBookingEdit} class="rounded-xl text-xs bg-[#5B4DFF] hover:bg-[#4B3DE8] text-white">
					{savingBookingEdit ? (isBn ? 'সংরক্ষণ হচ্ছে...' : 'Saving...') : (isBn ? 'পরিবর্তন সংরক্ষণ করুন' : 'Save Changes')}
				</Button>
			</div>
		</div>
	</div>
{/if}
