<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import {
		MapPin,
		Bike,
		RefreshCw,
		Radio,
		Star,
		Activity,
		Users,
		CheckCircle2,
		Clock,
		AlertCircle,
		Sparkles,
		Power,
		PackageCheck
	} from 'lucide-svelte';

	interface DriverItem {
		id: string;
		user_id: string;
		vehicle_type?: string;
		vehicle_number?: string;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		total_deliveries: number;
		current_location?: { lat: number; lng: number } | null;
		last_location_update?: string;
		user?: { full_name?: string; phone?: string };
	}

	interface ActiveOrder {
		id: string;
		order_number: string;
		status: string;
		driver_id?: string | null;
		customer_name?: string;
		merchant_name?: string;
		driver_name?: string;
		delivery_address?: string;
		delivery_lat?: number | null;
		delivery_lng?: number | null;
		rider_lat?: number | null;
		rider_lng?: number | null;
		rider_location_updated_at?: string | null;
	}

	const isBn = $derived(i18n.isBangla);
	const TERMINAL_STATUSES = ['delivered', 'cancelled', 'refunded', 'completed'];
	const STALE_GPS_SEC = 5 * 60;
	const REFRESH_MS = 15000;

	let loading = $state(true); // first load + manual refresh only (silent refreshes never blank the page)
	let drivers = $state<DriverItem[]>([]);
	let activeOrders = $state<ActiveOrder[]>([]);
	let refreshError = $state('');
	let lastUpdatedMs = $state(0);
	let nowMs = $state(Date.now());
	let statusFilter = $state<'all' | 'online' | 'busy' | 'offline'>('all');
	let autoRefresh = $state(true);
	let timer: ReturnType<typeof setInterval> | null = null;
	let clockTimer: ReturnType<typeof setInterval> | null = null;
	let activeRequestId = 0;

	// ── safe HTML for map popups (rider names / plates are user supplied) ────────
	function esc(v: unknown): string {
		return String(v ?? '')
			.replace(/&/g, '&amp;')
			.replace(/</g, '&lt;')
			.replace(/>/g, '&gt;')
			.replace(/"/g, '&quot;')
			.replace(/'/g, '&#39;');
	}

	function gpsAgeSec(d: DriverItem): number | null {
		if (!d.last_location_update) return null;
		const ts = Date.parse(d.last_location_update);
		if (!Number.isFinite(ts)) return null;
		return Math.max(0, Math.floor((nowMs - ts) / 1000));
	}

	function ageLabel(sec: number | null): string {
		if (sec === null) return isBn ? 'অজানা' : 'unknown';
		if (sec < 60) return isBn ? 'এইমাত্র' : 'just now';
		const m = Math.floor(sec / 60);
		if (m < 60) return isBn ? `${m} মি. আগে` : `${m} min ago`;
		const h = Math.floor(m / 60);
		if (h < 24) return isBn ? `${h} ঘণ্টা আগে` : `${h}h ago`;
		const days = Math.floor(h / 24);
		return isBn ? `${days} দিন আগে` : `${days}d ago`;
	}

	const statusLabel = (s: string) =>
		s === 'online'
			? isBn ? 'অনলাইন' : 'Online'
			: s === 'busy'
				? isBn ? 'ব্যস্ত' : 'Busy'
				: isBn ? 'অফলাইন' : 'Offline';

	let orderEtas = $derived(
		activeOrders
			.filter((o) => o.driver_id && !TERMINAL_STATUSES.includes((o.status || '').toLowerCase()))
			.map((o) => ({
				order: o,
				eta: getRiderEta(
					o.rider_lat,
					o.rider_lng,
					o.delivery_lat,
					o.delivery_lng,
					o.rider_location_updated_at
				)
			}))
			.filter((x) => x.eta !== null)
	);
	let etaByDriver = $derived(new Map(orderEtas.map((x) => [x.order.driver_id as string, x])));

	let activeOrdersByDriver = $derived.by(() => {
		const map = new Map<string, number>();
		for (const o of activeOrders) {
			if (o.driver_id && !TERMINAL_STATUSES.includes((o.status || '').toLowerCase())) {
				map.set(o.driver_id, (map.get(o.driver_id) || 0) + 1);
			}
		}
		return map;
	});

	let filteredDrivers = $derived(
		statusFilter === 'all'
			? drivers
			: drivers.filter((d) => (d.status || '').toLowerCase() === statusFilter)
	);

	let onlineCount = $derived(drivers.filter((d) => d.status === 'online').length);
	let busyCount = $derived(drivers.filter((d) => d.status === 'busy').length);
	let offlineCount = $derived(drivers.filter((d) => d.status === 'offline').length);
	let staleCount = $derived(
		drivers.filter((d) => {
			if (d.status === 'offline') return false;
			const a = gpsAgeSec(d);
			return a === null || a > STALE_GPS_SEC;
		}).length
	);

	let actionInProgress = $state<string | null>(null);

	async function handleReleaseDriver(d: DriverItem) {
		const name = d.user?.full_name || (isBn ? `রাইডার #${d.id.slice(0, 6)}` : `Rider #${d.id.slice(0, 6)}`);
		const confirmed = window.confirm(
			isBn
				? `আপনি কি নিশ্চিত যে "${name}"-কে খালি (Release) করবেন?\nতার সাথে যুক্ত চলমান সব কাজ আন-অ্যাসাইন করে তাকে অবিলম্বে অনলাইনে সেট করা হবে যেন যে কেউ তাকে বুক করতে পারে।`
				: `Are you sure you want to release "${name}"?\nAll active deliveries will be unassigned and the rider will be set online for new bookings.`
		);
		if (!confirmed) return;

		actionInProgress = d.id;
		try {
			const res = await api.post<{ unassigned_orders?: number; unassigned_parcels?: number; unassigned_rides?: number }>(
				`/admin/fleet/drivers/${d.id}/release`
			);
			if (res.success) {
				const unassigned = (res.data?.unassigned_orders ?? 0) + (res.data?.unassigned_parcels ?? 0) + (res.data?.unassigned_rides ?? 0);
				toast.success(
					isBn
						? `রাইডার "${name}" খালি করা হয়েছে এবং অনলাইন সেট করা হয়েছে! ${unassigned > 0 ? `(${unassigned}টি কাজ আন-অ্যাসাইন হয়েছে)` : ''}`
						: `Rider "${name}" released & set online! ${unassigned > 0 ? `(${unassigned} tasks unassigned)` : ''}`
				);
				await loadFleet(true);
			} else {
				throw new Error(res.message || 'Release failed');
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'রাইডার খালি করা যায়নি' : 'Failed to release rider'));
		} finally {
			actionInProgress = null;
		}
	}

	async function handleToggleStatus(d: DriverItem) {
		const newStatus = d.status === 'offline' ? 'online' : 'offline';
		const name = d.user?.full_name || (isBn ? `রাইডার #${d.id.slice(0, 6)}` : `Rider #${d.id.slice(0, 6)}`);
		actionInProgress = d.id;
		try {
			const res = await api.put(`/admin/fleet/drivers/${d.id}/status`, { status: newStatus });
			if (res.success) {
				toast.success(
					isBn
						? `রাইডার "${name}" এখন ${newStatus === 'online' ? 'অনলাইন' : 'অফলাইন'}`
						: `Rider "${name}" status updated to ${newStatus}`
				);
				await loadFleet(true);
			} else {
				throw new Error(res.message || 'Status update failed');
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'স্ট্যাটাস আপডেট করা যায়নি' : 'Failed to update status'));
		} finally {
			actionInProgress = null;
		}
	}

	let mapMarkers = $derived<MapMarker[]>(
		filteredDrivers
			.filter((d) => d.current_location && (d.current_location.lat !== 0 || d.current_location.lng !== 0))
			.map((d) => {
				const lat = d.current_location!.lat;
				const lng = d.current_location!.lng;
				const name = d.user?.full_name || (isBn ? `রাইডার #${d.id.slice(0, 6)}` : `Rider #${d.id.slice(0, 6)}`);
				const etaInfo = etaByDriver.get(d.id);
				const etaLine = etaInfo?.eta
					? `<div style="margin-top:4px;color:#5B4DFF;font-weight:600;">${isBn ? 'অর্ডার' : 'Order'} #${esc(etaInfo.order.order_number)}: ${isBn ? 'কাস্টমার' : 'customer'} ${esc(etaInfo.eta.distanceText)} · ~${esc(etaInfo.eta.minutesText)}</div>`
					: '';
				const age = gpsAgeSec(d);
				const stale = d.status !== 'offline' && (age === null || age > STALE_GPS_SEC);
				const color =
					stale || d.status === 'offline'
						? '#94A3B8'
						: d.status === 'online'
							? '#10B981'
							: '#F59E0B';
				const st = statusLabel(d.status);
				const activeCount = activeOrdersByDriver.get(d.id) || 0;
				const vType = (d.vehicle_type || 'bike').toLowerCase();
				const maxCap = (vType === 'bicycle' || vType === 'cycle') ? 2 : (vType === 'car' ? 1 : 3);
				return {
					id: d.id,
					lat,
					lng,
					kind: 'rider',
					color,
					label: `${name} (${st})${stale ? ' ⚠' : ''}`,
					popup: `<div style="font-size:12px;min-width:180px;">
						<div style="font-weight:700;margin-bottom:4px;color:#0f172a;">${esc(name)}</div>
						<div>${isBn ? 'স্ট্যাটাস' : 'Status'}: <b>${esc(st)}</b></div>
						<div>${isBn ? 'গাড়ি' : 'Vehicle'}: ${esc(d.vehicle_type || 'bike')} ${d.vehicle_number ? `(${esc(d.vehicle_number)})` : ''}</div>
						<div>${isBn ? 'চলমান লোড' : 'Active Load'}: <b>${activeCount}/${maxCap} ${isBn ? 'অর্ডার' : 'orders'}</b></div>
						<div>${isBn ? 'ফোন' : 'Phone'}: ${esc(d.user?.phone || 'N/A')}</div>
						<div>${isBn ? 'রেটিং' : 'Rating'}: ⭐ ${esc((d.rating_avg || 5).toFixed(1))} | ${isBn ? 'ট্রিপ' : 'Trips'}: ${esc(d.total_deliveries || 0)}</div>
						${etaLine}
						<div style="margin-top:4px;font-size:10px;color:${stale ? '#d97706' : '#64748b'};">${isBn ? 'GPS সর্বশেষ' : 'GPS last seen'}: ${esc(ageLabel(age))}${stale ? (isBn ? ' — পুরনো লোকেশন হতে পারে' : ' — location may be outdated') : ''}</div>
						<div style="margin-top:8px;padding-top:6px;border-top:1px solid #e2e8f0;display:flex;gap:6px;">
							<button onclick="window.__adminReleaseDriver('${esc(d.id)}')" style="flex:1;background:#10B981;color:#fff;border:none;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:700;cursor:pointer;">
								${isBn ? '⚡ খালি করুন' : '⚡ Release'}
							</button>
							<button onclick="window.__adminToggleDriverStatus('${esc(d.id)}')" style="flex:1;background:#f8fafc;color:#334155;border:1px solid #cbd5e1;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:600;cursor:pointer;">
								${d.status === 'offline' ? (isBn ? 'অনলাইন' : 'Go Online') : (isBn ? 'অফলাইন' : 'Go Offline')}
							</button>
						</div>
					</div>`
				};
			})
	);

	async function loadFleet(silent = false) {
		const reqId = ++activeRequestId;
		if (!silent) loading = true;
		try {
			const [res, overview] = await Promise.all([
				api.get<DriverItem[]>('/admin/fleet/drivers'),
				api.get<{ orders?: ActiveOrder[] }>('/admin/dispatch/overview').catch(() => null)
			]);
			if (reqId !== activeRequestId) return;
			if (res.success && Array.isArray(res.data)) {
				drivers = res.data;
				refreshError = '';
				lastUpdatedMs = Date.now();
			} else {
				throw new Error(res.message || 'fleet request failed');
			}
			if (overview?.success && Array.isArray(overview.data?.orders)) {
				activeOrders = overview.data.orders;
			}
		} catch {
			if (reqId !== activeRequestId) return;
			refreshError = isBn
				? 'ফ্লিট ডাটা আপডেট করা যায়নি — দেখানো তথ্য পুরনো হতে পারে।'
				: 'Could not refresh fleet data — what you see may be outdated.';
			if (!silent) toast.error(refreshError);
		} finally {
			if (reqId === activeRequestId) loading = false;
		}
	}

	function tick() {
		if (autoRefresh && !document.hidden) loadFleet(true);
	}
	function onVisibility() {
		if (!document.hidden && autoRefresh) loadFleet(true);
	}

	onMount(() => {
		loadFleet();
		timer = setInterval(tick, REFRESH_MS);
		clockTimer = setInterval(() => (nowMs = Date.now()), 10000);
		document.addEventListener('visibilitychange', onVisibility);

		if (typeof window !== 'undefined') {
			(window as any).__adminReleaseDriver = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) handleReleaseDriver(d);
			};
			(window as any).__adminToggleDriverStatus = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) handleToggleStatus(d);
			};
		}
	});

	onDestroy(() => {
		if (timer) clearInterval(timer);
		if (clockTimer) clearInterval(clockTimer);
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', onVisibility);
		if (typeof window !== 'undefined') {
			delete (window as any).__adminReleaseDriver;
			delete (window as any).__adminToggleDriverStatus;
		}
	});

	const updatedLabel = $derived.by(() => {
		if (!lastUpdatedMs) return '';
		const s = Math.max(0, Math.floor((nowMs - lastUpdatedMs) / 1000));
		return isBn ? `আপডেট: ${s < 5 ? 'এইমাত্র' : `${s} সেকেন্ড আগে`}` : `Updated ${s < 5 ? 'just now' : `${s}s ago`}`;
	});
</script>

<svelte:head>
	<title>{isBn ? 'লাইভ ফ্লিট ম্যাপ' : 'Live Fleet Map'} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<MapPin class="w-7 h-7 text-[#5B4DFF]" />
				<span>{isBn ? 'লাইভ ফ্লিট জিপিএস ট্র্যাকিং (Fleet Live Map)' : 'Live Fleet GPS Tracking'}</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{isBn
					? 'PostGIS ও Leaflet সমন্বিত রিয়েল-টাইম রাইডার অবস্থান ও ডেলিভারি ফ্লিট মনিটরিং'
					: 'Real-time rider locations and delivery fleet monitoring (PostGIS + Leaflet)'}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-semibold px-3 py-1">
				<Radio class="w-3.5 h-3.5 mr-1 animate-pulse" />
				{onlineCount} {isBn ? 'অনলাইন' : 'online'} · {busyCount} {isBn ? 'ব্যস্ত' : 'busy'}
			</Badge>
			{#if updatedLabel}
				<span class="text-[11px] text-slate-400" aria-live="polite">{updatedLabel}</span>
			{/if}
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl text-xs"
				aria-pressed={autoRefresh}
				onclick={() => (autoRefresh = !autoRefresh)}
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" />
				{isBn ? 'অটো-রিফ্রেশ' : 'Auto-refresh'}: {autoRefresh ? (isBn ? 'চালু' : 'On') : isBn ? 'বন্ধ' : 'Off'}
			</Button>
			<Button
				variant="outline"
				size="icon"
				class="h-9 w-9 rounded-xl border-slate-200"
				onclick={() => loadFleet()}
				disabled={loading}
				aria-label={isBn ? 'রিফ্রেশ' : 'Refresh'}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	{#if refreshError}
		<div role="alert" class="p-3 rounded-2xl border border-amber-200 bg-amber-50 text-amber-800 text-xs font-medium flex items-center justify-between gap-2">
			<span class="flex items-center gap-2"><AlertCircle class="w-4 h-4 shrink-0" />{refreshError}</span>
			<button type="button" onclick={() => loadFleet()} class="font-bold underline cursor-pointer">{isBn ? 'আবার চেষ্টা' : 'Retry'}</button>
		</div>
	{/if}

	<!-- KPI Row -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'মোট রাইডার' : 'Total riders'}</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white">{drivers.length}</p>
				</div>
				<Users class="w-7 h-7 text-[#5B4DFF]" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-emerald-200/80 bg-emerald-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-emerald-700 font-medium">{isBn ? 'অনলাইন ফ্রি' : 'Online & free'}</p>
					<p class="text-2xl font-black text-emerald-700">{onlineCount}</p>
				</div>
				<CheckCircle2 class="w-7 h-7 text-emerald-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-amber-700 font-medium">{isBn ? 'ডেলিভারিতে ব্যস্ত' : 'Busy on a job'}</p>
					<p class="text-2xl font-black text-amber-700">{busyCount}</p>
				</div>
				<Bike class="w-7 h-7 text-amber-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">{isBn ? 'অফলাইন' : 'Offline'}</p>
					<p class="text-2xl font-black text-slate-700 dark:text-slate-300">{offlineCount}</p>
					{#if staleCount > 0}
						<p class="text-[10px] text-amber-600 font-semibold mt-0.5">
							{isBn ? `${staleCount}জনের GPS পুরনো` : `${staleCount} with outdated GPS`}
						</p>
					{/if}
				</div>
				<Activity class="w-7 h-7 text-slate-400" />
			</CardContent>
		</Card>
	</div>

	<!-- Filter Pills -->
	<div class="flex items-center gap-2 flex-wrap" role="group" aria-label={isBn ? 'রাইডার ফিল্টার' : 'Rider filter'}>
		{#each [
			{ id: 'all', label: isBn ? `সব (${drivers.length})` : `All (${drivers.length})` },
			{ id: 'online', label: isBn ? `অনলাইন (${onlineCount})` : `Online (${onlineCount})` },
			{ id: 'busy', label: isBn ? `ব্যস্ত (${busyCount})` : `Busy (${busyCount})` },
			{ id: 'offline', label: isBn ? `অফলাইন (${offlineCount})` : `Offline (${offlineCount})` }
		] as tab (tab.id)}
			<button
				type="button"
				onclick={() => (statusFilter = tab.id as typeof statusFilter)}
				aria-pressed={statusFilter === tab.id}
				class="px-3.5 py-1.5 rounded-full text-xs font-bold transition-all cursor-pointer {statusFilter === tab.id
					? 'bg-[#5B4DFF] text-white shadow-sm'
					: 'bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700 hover:bg-slate-50'}"
			>
				{tab.label}
			</button>
		{/each}
	</div>

	<!-- Real Leaflet Live Fleet Map -->
	<Card class="rounded-3xl border-slate-200/80 overflow-hidden shadow-xs">
		<CardContent class="p-3">
			<LeafletMap
				center={[23.7771, 90.3994]}
				zoom={12}
				markers={mapMarkers}
				height="h-[460px]"
				fitBounds={mapMarkers.length > 1}
			/>
			<p class="text-[10px] text-slate-400 mt-2 px-1">
				{isBn
					? 'ধূসর মার্কার = অফলাইন অথবা ৫ মিনিটের বেশি পুরনো GPS।'
					: 'Grey marker = offline or GPS older than 5 minutes.'}
			</p>
		</CardContent>
	</Card>

	<!-- Active Delivery ETAs -->
	{#if orderEtas.length > 0}
		<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
			<CardHeader class="border-b border-slate-100 pb-4">
				<CardTitle class="text-base font-bold">
					{isBn ? 'চলমান ডেলিভারি ETA' : 'Active delivery ETAs'} ({orderEtas.length})
				</CardTitle>
			</CardHeader>
			<CardContent class="p-0 divide-y divide-slate-100">
				{#each orderEtas as x (x.order.id)}
					<div class="px-4 py-3 flex items-center justify-between gap-3 text-xs {x.eta?.stale ? 'opacity-60' : ''}">
						<div class="min-w-0">
							<div class="font-bold text-slate-900 dark:text-white">#{x.order.order_number}</div>
							<div class="text-slate-500 truncate">
								{x.order.driver_name || (isBn ? 'রাইডার' : 'Rider')} → {x.order.customer_name || (isBn ? 'কাস্টমার' : 'Customer')}
							</div>
						</div>
						<div class="text-right shrink-0 font-semibold text-[#5B4DFF]">
							{x.eta?.distanceText} · ~{x.eta?.minutesText}
							{#if x.eta?.stale}
								<div class="text-[10px] text-amber-600 font-medium">{isBn ? 'পুরনো লোকেশন' : 'Outdated location'}</div>
							{/if}
						</div>
					</div>
				{/each}
			</CardContent>
		</Card>
	{/if}

	<!-- Fleet Table -->
	<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
		<CardHeader class="border-b border-slate-100 pb-4">
			<CardTitle class="text-base font-bold">
				{isBn ? 'ফ্লিট রাইডার তালিকা' : 'Fleet riders'} ({filteredDrivers.length})
			</CardTitle>
		</CardHeader>
		<CardContent class="p-0 overflow-x-auto">
			<Table.Root>
				<Table.TableHeader>
					<Table.TableRow class="bg-slate-50/70">
						<Table.TableHead class="text-xs font-bold">{isBn ? 'রাইডার' : 'Rider'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'বাহন ও নম্বর' : 'Vehicle'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'স্ট্যাটাস' : 'Status'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'চলমান লোড' : 'Active Load'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'রেটিং' : 'Rating'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'ট্রিপ' : 'Trips'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{isBn ? 'GPS অবস্থান' : 'GPS location'}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold text-right">{isBn ? 'অ্যাকশন' : 'Actions'}</Table.TableHead>
					</Table.TableRow>
				</Table.TableHeader>
				<Table.TableBody>
					{#if filteredDrivers.length === 0}
						<Table.TableRow>
							<Table.TableCell colspan={8} class="text-center py-8 text-sm text-slate-400">
								{isBn ? 'কোনো রাইডার পাওয়া যায়নি' : 'No riders found'}
							</Table.TableCell>
						</Table.TableRow>
					{:else}
						{#each filteredDrivers as d (d.id)}
							{@const age = gpsAgeSec(d)}
							{@const stale = d.status !== 'offline' && (age === null || age > STALE_GPS_SEC)}
							{@const activeCount = activeOrdersByDriver.get(d.id) || 0}
							{@const vType = (d.vehicle_type || 'bike').toLowerCase()}
							{@const maxCap = (vType === 'bicycle' || vType === 'cycle') ? 2 : (vType === 'car' ? 1 : 3)}
							<Table.TableRow>
								<Table.TableCell>
									<div class="font-bold text-xs text-slate-900 dark:text-white">{d.user?.full_name || (isBn ? `রাইডার #${d.id.slice(0, 6)}` : `Rider #${d.id.slice(0, 6)}`)}</div>
									<div class="text-[11px] text-slate-500">
										{#if d.user?.phone}
											<a href="tel:{d.user.phone}" class="hover:underline">{d.user.phone}</a>
										{:else}-{/if}
									</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs">
									<span class="capitalize font-semibold">{d.vehicle_type || 'bike'}</span>
									{#if d.vehicle_number}
										<span class="text-slate-400 ml-1">({d.vehicle_number})</span>
									{/if}
								</Table.TableCell>
								<Table.TableCell>
									<Badge class={d.status === 'online'
										? 'bg-emerald-100 text-emerald-700'
										: d.status === 'busy'
											? 'bg-amber-100 text-amber-700'
											: 'bg-slate-100 text-slate-600'}>
										{statusLabel(d.status)}
									</Badge>
								</Table.TableCell>
								<Table.TableCell>
									<div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-mono font-bold {activeCount > 0 ? 'bg-indigo-50 text-indigo-700 border border-indigo-200' : 'bg-slate-100 text-slate-500 border border-slate-200'}">
										<PackageCheck class="w-3.5 h-3.5" />
										{activeCount}/{maxCap} {isBn ? 'অর্ডার' : 'cap'}
									</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-semibold">
									<span class="inline-flex items-center gap-1">
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
										{(d.rating_avg || 5).toFixed(1)}
									</span>
								</Table.TableCell>
								<Table.TableCell class="text-xs font-bold">{d.total_deliveries || 0}</Table.TableCell>
								<Table.TableCell class="text-[11px] font-mono text-slate-500">
									{#if d.current_location && (d.current_location.lat !== 0 || d.current_location.lng !== 0)}
										{d.current_location.lat.toFixed(4)}, {d.current_location.lng.toFixed(4)}
										<div class="font-sans text-[10px] {stale ? 'text-amber-600 font-semibold' : 'text-slate-400'}">
											{ageLabel(age)}{stale ? (isBn ? ' · পুরনো' : ' · outdated') : ''}
										</div>
									{:else}
										<span class="text-slate-400 italic font-sans">{isBn ? 'GPS সিগন্যাল নেই' : 'No GPS signal'}</span>
									{/if}
								</Table.TableCell>
								<Table.TableCell class="text-right">
									<div class="flex items-center justify-end gap-1.5">
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold border-emerald-300 text-emerald-700 bg-emerald-50/50 hover:bg-emerald-100 hover:border-emerald-400 cursor-pointer shadow-2xs"
											onclick={() => handleReleaseDriver(d)}
											disabled={actionInProgress === d.id}
											title={isBn ? 'রাইডারকে খালি করে অনলাইন করুন' : 'Release rider & set online'}
										>
											<Sparkles class="w-3.5 h-3.5 mr-1 text-emerald-600 {actionInProgress === d.id ? 'animate-spin' : ''}" />
											{isBn ? 'খালি করুন' : 'Release'}
										</Button>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold border-slate-200 text-slate-700 hover:bg-slate-100 cursor-pointer shadow-2xs"
											onclick={() => handleToggleStatus(d)}
											disabled={actionInProgress === d.id}
											title={d.status === 'offline' ? (isBn ? 'অনলাইন করুন' : 'Set online') : (isBn ? 'অফলাইন করুন' : 'Set offline')}
										>
											{#if d.status === 'offline'}
												<Radio class="w-3.5 h-3.5 mr-1 text-emerald-500" />
												{isBn ? 'অনলাইন' : 'Online'}
											{:else}
												<Power class="w-3.5 h-3.5 mr-1 text-slate-400" />
												{isBn ? 'অফলাইন' : 'Offline'}
											{/if}
										</Button>
									</div>
								</Table.TableCell>
							</Table.TableRow>
						{/each}
					{/if}
				</Table.TableBody>
			</Table.Root>
		</CardContent>
	</Card>
</div>
