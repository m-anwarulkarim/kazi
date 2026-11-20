<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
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
		Check
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';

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
		created_at: string;
		customer_name: string;
		customer_phone: string;
		driver_id: string | null;
		driver_name: string;
		driver_phone: string;
		cancel_reason?: string;
		timeline: TimelineEntry[];
		extra: Record<string, any>;
	}

	const isBn = $derived(i18n.locale === 'bn');
	const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

	const kind = $derived(page.params.kind ?? '');
	const id = $derived(page.params.id ?? '');
	const validParams = $derived((kind === 'ride' || kind === 'parcel') && UUID_RE.test(id));

	let loading = $state(true);
	let notFound = $state(false);
	let error = $state('');
	let booking = $state<BookingDetail | null>(null);
	let copied = $state(false);
	let reqId = 0;

	const STATUS_CLS: Record<string, string> = {
		placed: 'bg-slate-500/10 text-slate-700 border-slate-500/20',
		assigned: 'bg-cyan-500/10 text-cyan-700 border-cyan-500/20',
		picked_up: 'bg-sky-500/10 text-sky-700 border-sky-500/20',
		in_transit: 'bg-blue-500/10 text-blue-700 border-blue-500/20',
		delivered: 'bg-emerald-500/10 text-emerald-700 border-emerald-500/20',
		cancelled: 'bg-rose-500/10 text-rose-700 border-rose-500/20',
		refunded: 'bg-orange-500/10 text-orange-700 border-orange-500/20'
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
	const TIMELINE_LABEL: Record<string, [string, string]> = {
		requested: ['অনুরোধ করা হয়েছে', 'Requested'],
		placed: ['অর্ডার হয়েছে', 'Placed'],
		accepted: ['রাইডার গ্রহণ করেছে', 'Accepted by rider'],
		picked_up: ['পিকআপ হয়েছে', 'Picked up'],
		completed: ['সম্পন্ন হয়েছে', 'Completed'],
		delivered: ['ডেলিভার্ড', 'Delivered'],
		cancelled: ['বাতিল হয়েছে', 'Cancelled']
	};

	const taka = (paisa: number) => {
		const v = (paisa || 0) / 100;
		return formatPrice(Number.isInteger(v) ? v : v.toFixed(2));
	};

	function fmt(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (isNaN(d.getTime())) return '—';
		return d.toLocaleString(isBn ? 'bn-BD' : 'en-GB', {
			timeZone: 'Asia/Dhaka',
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit',
			hour12: true
		});
	}

	async function load() {
		if (!validParams) {
			loading = false;
			notFound = true;
			return;
		}
		const mine = ++reqId;
		loading = true;
		error = '';
		notFound = false;
		try {
			const res = await api.get<BookingDetail>(`/admin/bookings/${kind}/${id}`);
			if (mine !== reqId) return;
			if (res.success && res.data) {
				booking = res.data;
			} else if (/not found/i.test(res.error || res.message || '')) {
				notFound = true;
			} else {
				error = res.error || res.message || (isBn ? 'ডাটা লোড করা যায়নি' : 'Failed to load booking');
			}
		} catch (e) {
			if (mine !== reqId) return;
			error = e instanceof Error ? e.message : isBn ? 'ডাটা লোড করা যায়নি' : 'Failed to load booking';
		} finally {
			if (mine === reqId) loading = false;
		}
	}

	async function copyRef() {
		if (!booking) return;
		try {
			await navigator.clipboard.writeText(booking.ref);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Could not copy to clipboard');
		}
	}

	onMount(load);

	const extraRows = $derived.by(() => {
		if (!booking) return [] as { label: string; value: string }[];
		const x = booking.extra || {};
		const rows: { label: string; value: string }[] = [];
		const add = (bn: string, en: string, v: unknown) => {
			if (v === null || v === undefined || v === '') return;
			rows.push({ label: isBn ? bn : en, value: String(v) });
		};
		add('পেমেন্ট মেথড', 'Payment method', booking.payment_method?.toUpperCase());
		if (booking.kind === 'ride') {
			add('যানবাহন', 'Vehicle type', x.vehicle_type);
			if (x.distance_meters != null) add('দূরত্ব', 'Distance', `${(x.distance_meters / 1000).toFixed(1)} km`);
			if (x.duration_seconds != null) add('সময়', 'Duration', `${Math.round(x.duration_seconds / 60)} min`);
			if (x.base_fare != null) add('বেস ভাড়া', 'Base fare', taka(x.base_fare));
			if (x.surge_multiplier && Number(x.surge_multiplier) !== 1) add('সার্জ', 'Surge', `×${x.surge_multiplier}`);
			add('বাতিল করেছে', 'Cancelled by', x.cancelled_by);
		} else {
			add('প্রাপক', 'Receiver', x.receiver_name);
			add('প্রাপকের ফোন', 'Receiver phone', x.receiver_phone);
			add('ক্যাটাগরি', 'Category', x.parcel_category);
			if (x.weight_kg) add('ওজন', 'Weight', `${x.weight_kg} kg`);
			if (x.is_fragile) add('বিশেষ', 'Handling', isBn ? 'ভঙ্গুর' : 'Fragile');
			if (x.cod_amount) add('ক্যাশ অন ডেলিভারি', 'COD amount', taka(x.cod_amount));
			add('বুক করেছে', 'Booked by', x.booked_by_role);
			add('নোট', 'Notes', x.notes);
		}
		return rows;
	});
</script>

<svelte:head>
	<title>{booking?.ref || (isBn ? 'বুকিং' : 'Booking')} · KAZI Admin</title>
</svelte:head>

<div class="space-y-4 sm:space-y-5 p-3 sm:p-4 md:p-6 max-w-4xl mx-auto">
	<div class="flex items-center justify-between gap-3 flex-wrap">
		<a
			href="/admin/bookings"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-600 dark:text-slate-300 hover:text-[#5B4DFF]"
		>
			<ArrowLeft class="w-4 h-4" />
			<span>{isBn ? 'সব বুকিং' : 'All bookings'}</span>
		</a>
		<Button
			variant="outline"
			size="sm"
			onclick={load}
			disabled={loading}
			class="rounded-xl text-xs font-bold cursor-pointer gap-2"
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>{isBn ? 'রিফ্রেশ' : 'Refresh'}</span>
		</Button>
	</div>

	{#if loading && !booking}
		<div class="py-24 text-center text-slate-400" role="status">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto text-[#5B4DFF] mb-3" />
			<p class="text-sm">{isBn ? 'লোড হচ্ছে…' : 'Loading…'}</p>
		</div>
	{:else if notFound}
		<div class="py-20 text-center space-y-2">
			<AlertCircle class="w-10 h-10 mx-auto text-slate-300" />
			<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
				{isBn ? 'বুকিং পাওয়া যায়নি' : 'Booking not found'}
			</p>
		</div>
	{:else if error && !booking}
		<div role="alert" class="p-4 rounded-2xl border border-rose-200 bg-rose-50 text-rose-700 text-xs font-medium flex items-center gap-2">
			<AlertCircle class="w-4 h-4 shrink-0" />
			<span>{error}</span>
		</div>
	{:else if booking}
		{@const cls = STATUS_CLS[booking.unified_status] || 'bg-slate-500/10 text-slate-700 border-slate-500/20'}
		{@const lbl = STATUS_LABEL[booking.unified_status]}
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
			<CardContent class="p-4 sm:p-5 flex flex-wrap items-center justify-between gap-4">
				<div class="space-y-1.5 min-w-0">
					<div class="flex items-center gap-2 flex-wrap">
						<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-bold border {booking.kind === 'ride' ? 'bg-blue-500/10 text-blue-700 border-blue-500/20' : 'bg-purple-500/10 text-purple-700 border-purple-500/20'}">
							{#if booking.kind === 'ride'}<Car class="w-3.5 h-3.5" />{:else}<Package class="w-3.5 h-3.5" />{/if}
							<span>{booking.kind === 'ride' ? (isBn ? 'রাইড' : 'Ride') : isBn ? 'পার্সেল' : 'Parcel'}</span>
						</span>
						<Badge class="border font-bold text-xs px-2.5 py-1 {cls}">
							{lbl ? (isBn ? lbl[0] : lbl[1]) : booking.status}
						</Badge>
					</div>
					<div class="flex items-center gap-2">
						<h1 class="font-mono text-xl sm:text-2xl font-black text-slate-900 dark:text-white break-all">{booking.ref}</h1>
						<button
							type="button"
							onclick={copyRef}
							aria-label={isBn ? 'রেফারেন্স কপি করুন' : 'Copy reference'}
							class="p-1 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-500 cursor-pointer"
						>
							{#if copied}<Check class="w-4 h-4 text-emerald-600" />{:else}<Copy class="w-4 h-4" />{/if}
						</button>
					</div>
					<div class="text-[11px] text-slate-400 flex items-center gap-1">
						<Clock class="w-3 h-3" />
						<span>{fmt(booking.created_at)}</span>
						<span class="font-mono ml-1">· {booking.status}</span>
					</div>
				</div>
				<div class="text-right">
					<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{isBn ? 'মোট বিল' : 'TOTAL AMOUNT'}</div>
					<div class="font-mono text-2xl font-black text-emerald-600 dark:text-emerald-400">{taka(booking.amount)}</div>
				</div>
			</CardContent>
		</Card>

		{#if booking.cancel_reason}
			<div class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-rose-700 text-xs">
				<strong>{isBn ? 'বাতিলের কারণ:' : 'Cancel reason:'}</strong>
				{booking.cancel_reason}
			</div>
		{/if}

		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
				<CardContent class="p-4 space-y-3">
					<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
						<MapPin class="w-3.5 h-3.5 text-[#5B4DFF]" />
						<span>{isBn ? 'রুট' : 'Route'}</span>
					</div>
					<div class="flex items-start gap-2.5">
						<span class="w-2.5 h-2.5 rounded-full bg-emerald-500 mt-1 shrink-0"></span>
						<div class="min-w-0">
							<div class="text-[10px] font-bold text-slate-400 uppercase">{isBn ? 'পিকআপ' : 'Pickup'}</div>
							<div class="text-xs font-bold text-slate-900 dark:text-white break-words">{booking.pickup || '—'}</div>
						</div>
					</div>
					<div class="flex items-start gap-2.5">
						<span class="w-2.5 h-2.5 rounded-full bg-rose-500 mt-1 shrink-0"></span>
						<div class="min-w-0">
							<div class="text-[10px] font-bold text-slate-400 uppercase">{isBn ? 'ড্রপঅফ' : 'Dropoff'}</div>
							<div class="text-xs font-bold text-slate-900 dark:text-white break-words">{booking.dropoff || '—'}</div>
						</div>
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
				<CardContent class="p-4 space-y-3">
					<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
						<User class="w-3.5 h-3.5 text-blue-500" />
						<span>{booking.kind === 'parcel' ? (isBn ? 'প্রেরক' : 'Sender') : isBn ? 'যাত্রী' : 'Passenger'}</span>
					</div>
					<div class="flex items-center justify-between gap-3">
						<div class="min-w-0">
							<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{booking.customer_name || (isBn ? 'সাধারণ গ্রাহক' : 'Customer')}</div>
							<div class="text-[11px] font-mono text-slate-500">{booking.customer_phone || '—'}</div>
						</div>
						{#if booking.customer_phone}
							<a href="tel:{booking.customer_phone}" class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-blue-500/10 text-blue-600 text-xs font-bold shrink-0">
								<Phone class="w-3.5 h-3.5" /><span>{isBn ? 'কল' : 'Call'}</span>
							</a>
						{/if}
					</div>

					<div class="border-t border-slate-100 dark:border-slate-800 pt-3 text-[11px] font-bold text-slate-400 uppercase tracking-wider flex items-center gap-1.5">
						<Bike class="w-3.5 h-3.5 text-emerald-500" />
						<span>{isBn ? 'রাইডার' : 'Rider'}</span>
					</div>
					{#if booking.driver_id}
						<div class="flex items-center justify-between gap-3">
							<div class="min-w-0">
								<div class="text-xs font-bold text-slate-900 dark:text-white truncate">{booking.driver_name || '—'}</div>
								<div class="text-[11px] font-mono text-slate-500">{booking.driver_phone || '—'}</div>
							</div>
							{#if booking.driver_phone}
								<a href="tel:{booking.driver_phone}" class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-emerald-500/10 text-emerald-600 text-xs font-bold shrink-0">
									<Phone class="w-3.5 h-3.5" /><span>{isBn ? 'কল' : 'Call'}</span>
								</a>
							{/if}
						</div>
					{:else}
						<div class="text-xs text-slate-400 italic">{isBn ? 'কোনো রাইডার অ্যাসাইন হয়নি' : 'No rider assigned'}</div>
						{#if !['delivered', 'cancelled', 'refunded'].includes(booking.unified_status)}
							<a href="/admin/dispatch" class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-rose-300 text-rose-700 text-xs font-bold">
								<Bike class="w-3.5 h-3.5" /><span>{isBn ? 'ডিসপ্যাচ সেন্টারে অ্যাসাইন করুন' : 'Assign in Dispatch Center'}</span>
							</a>
						{/if}
					{/if}
				</CardContent>
			</Card>
		</div>

		<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
				<CardContent class="p-4 space-y-2">
					<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{isBn ? 'বিস্তারিত' : 'Details'}</div>
					{#each extraRows as row (row.label)}
						<div class="flex items-start justify-between gap-3 text-xs">
							<span class="text-slate-500">{row.label}</span>
							<span class="font-semibold text-slate-900 dark:text-white text-right break-words">{row.value}</span>
						</div>
					{:else}
						<div class="text-xs text-slate-400">—</div>
					{/each}
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xs">
				<CardContent class="p-4 space-y-2">
					<div class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{isBn ? 'সময়রেখা' : 'Timeline'}</div>
					<ol class="space-y-2">
						{#each booking.timeline as step (step.key)}
							{@const lab = TIMELINE_LABEL[step.key]}
							<li class="flex items-center justify-between gap-3 text-xs {step.at ? '' : 'opacity-40'}">
								<span class="flex items-center gap-2">
									<span class="w-2 h-2 rounded-full {step.at ? 'bg-emerald-500' : 'bg-slate-300'}"></span>
									<span class="font-semibold text-slate-800 dark:text-slate-200">{lab ? (isBn ? lab[0] : lab[1]) : step.key}</span>
								</span>
								<span class="text-slate-500 font-mono">{fmt(step.at)}</span>
							</li>
						{/each}
					</ol>
				</CardContent>
			</Card>
		</div>
	{/if}
</div>
