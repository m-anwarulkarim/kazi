<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker, type MapPolygon } from '$lib/components/map/leaflet-map.svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import DeleteRiderModal from './_components/DeleteRiderModal.svelte';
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
		AlertTriangle,
		Sparkles,
		Power,
		PackageCheck,
		Trash2,
		Map as MapIcon,
		EyeOff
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
		pickup_lat?: number | null;
		pickup_lng?: number | null;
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
	let showMap = $state(false);
	let zonePolygons = $state<MapPolygon[]>([]);
	let activeRoutePoints = $state<[number, number][]>([]);
	let activeRouteDriverName = $state('');

	function pointInPolygon(lat: number, lng: number, pts: [number, number][]): boolean {
		let inside = false;
		for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
			const xi = pts[i][0], yi = pts[i][1];
			const xj = pts[j][0], yj = pts[j][1];
			const intersect = yi > lng !== yj > lng && lat < ((xj - xi) * (lng - yi)) / (yj - yi + 1e-12) + xi;
			if (intersect) inside = !inside;
		}
		return inside;
	}

	async function loadZoneOverlays() {
		try {
			const res = await api.get<Array<{ id: string; name: string; geojson: { type: string; coordinates: any } }>>('/admin/fleet/zones-overlay');
			if (res.success && Array.isArray(res.data)) {
				const polys: MapPolygon[] = [];
				for (const z of res.data) {
					const ring = z.geojson?.type === 'Polygon' ? z.geojson.coordinates?.[0] : null;
					if (Array.isArray(ring) && ring.length >= 3) {
						polys.push({
							id: z.id,
							points: ring.map((pt: [number, number]) => [pt[1], pt[0]] as [number, number]),
							color: '#3B82F6',
							fillColor: '#3B82F6',
							fillOpacity: 0.08,
							dashArray: '4 4',
							popup: z.name
						});
					}
				}
				zonePolygons = polys;
			}
		} catch {
			// Non-blocking
		}
	}

	async function handleMarkerDragEnd(driverId: string, lat: number, lng: number) {
		const target = zonePolygons.find((z) => pointInPolygon(lat, lng, z.points));
		if (!target) {
			toast.info(isBn ? 'কোনো সক্রিয় জোনের ভেতরে রাইডারকে ছাড়ুন' : 'Drop the rider inside an active zone boundary to reassign');
			return;
		}
		try {
			const res = await api.put(`/admin/fleet/drivers/${driverId}/zone`, { zone_id: target.id });
			if (res.success) {
				toast.success(
					isBn
						? `রাইডারকে "${target.popup}" জোনে অ্যাসাইন করা হয়েছে`
						: `Rider reassigned to zone "${target.popup}"`
				);
				await loadFleet(true);
			} else {
				toast.error(res.error || 'Failed to reassign rider zone');
			}
		} catch {
			toast.error('Failed to reassign rider zone');
		}
	}

	function showDriverRoute(d: DriverItem) {
		const pts: [number, number][] = [];
		if (d.current_location) pts.push([d.current_location.lat, d.current_location.lng]);
		const driverOrders = activeOrders.filter((o) => o.driver_id === d.id);
		for (const o of driverOrders) {
			if (o.pickup_lat && o.pickup_lng) pts.push([o.pickup_lat, o.pickup_lng]);
			if (o.delivery_lat && o.delivery_lng) pts.push([o.delivery_lat, o.delivery_lng]);
		}
		if (pts.length < 2) {
			toast.info(isBn ? 'এই রাইডারের কোনো অ্যাক্টিভ ডেলিভারি রুট নেই' : 'No active delivery route points for this rider');
			activeRoutePoints = [];
			activeRouteDriverName = '';
			return;
		}
		activeRoutePoints = pts;
		activeRouteDriverName = d.user?.full_name || `Rider #${d.id.slice(0, 6)}`;
	}

	function callDriver(d: DriverItem) {
		callStore.startCall({
			caller_name: 'KAZI Control Tower',
			caller_role: 'admin',
			target_type: 'rider',
			target_user_id: d.user_id,
			target_name: d.user?.full_name || `Rider #${d.id.slice(0, 6)}`,
			topic: `Dispatch Call — ${d.user?.full_name || 'Rider'}`
		});
	}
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
		if (sec === null) return t('unknown');
		if (sec < 60) return t('just_now');
		const m = Math.floor(sec / 60);
		if (m < 60) return isBn ? `${m} মি. আগে` : `${m} min ago`;
		const h = Math.floor(m / 60);
		if (h < 24) return isBn ? `${h} ঘণ্টা আগে` : `${h}h ago`;
		const days = Math.floor(h / 24);
		return isBn ? `${days} দিন আগে` : `${days}d ago`;
	}

	const statusLabel = (s: string) =>
		s === 'online'
			? t('online')
			: s === 'busy'
				? t('admin_call_busy')
				: t('offline');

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
	let deleteTarget = $state<DriverItem | null>(null);
	let deletingRider = $state(false);

	function openDeleteModal(d: DriverItem) {
		deleteTarget = d;
	}

	function closeDeleteModal() {
		deleteTarget = null;
	}

	async function confirmDeleteRider() {
		if (!deleteTarget) return;
		const target = deleteTarget;
		const name = target.user?.full_name || `Rider #${target.id.slice(0, 6)}`;
		deletingRider = true;
		try {
			const res = await api.delete(`/admin/fleet/drivers/${target.id}`);
			if (res.success) {
				toast.success(isBn ? `"${name}" সফলভাবে ডিলিট করা হয়েছে` : `"${name}" deleted successfully`);
				deleteTarget = null;
				await loadFleet(true);
			} else {
				toast.error(res.error || (isBn ? 'রাইডার ডিলিট করা যায়নি' : 'Failed to delete rider'));
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'রাইডার ডিলিট করার সময় ত্রুটি হয়েছে' : 'Error deleting rider'));
		} finally {
			deletingRider = false;
		}
	}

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
			toast.error(err?.message || (t('failed_to_release_rider')));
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
			toast.error(err?.message || (t('failed_to_update_status')));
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
					? `<div style="margin-top:4px;color:#5B4DFF;font-weight:600;">${t('ref_col_order')} #${esc(etaInfo.order.order_number)}: ${t('customer_50')} ${esc(etaInfo.eta.distanceText)} · ~${esc(etaInfo.eta.minutesText)}</div>`
					: '';
				const age = gpsAgeSec(d);
				const stale = d.status !== 'offline' && (age === null || age > STALE_GPS_SEC);
				const activeCount = activeOrdersByDriver.get(d.id) || 0;
				const isOccupied = d.status === 'busy' || activeCount > 0;
				const color =
					stale || d.status === 'offline'
						? '#94A3B8'
						: isOccupied
							? '#EF4444'
							: '#10B981';
				const st = statusLabel(d.status);
				const vType = (d.vehicle_type || 'bike').toLowerCase();
				const maxCap = (vType === 'bicycle' || vType === 'cycle') ? 2 : (vType === 'car' ? 1 : 3);
				return {
					id: d.id,
					lat,
					lng,
					kind: 'rider',
					color,
					draggable: true,
					label: `${name} (${activeCount > 0 ? `${activeCount} ord` : st})${stale ? ' [Stale]' : ''}`,
					popup: `<div style="font-size:12px;min-width:210px;">
						<div style="font-weight:800;margin-bottom:4px;color:#0f172a;display:flex;align-items:center;justify-content:space-between;gap:6px;">
							<span>${esc(name)}</span>
							<span style="font-size:10px;padding:1px 6px;border-radius:999px;background:${isOccupied ? '#FEE2E2' : '#D1FAE5'};color:${isOccupied ? '#B91C1C' : '#047857'};">${isOccupied ? 'Occupied' : 'Free'}</span>
						</div>
						<div>${t('admin_col_status')}: <b>${esc(st)}</b></div>
						<div>${t('vehicle_49')}: ${esc(d.vehicle_type || 'bike')} ${d.vehicle_number ? `(${esc(d.vehicle_number)})` : ''}</div>
						<div>${t('active_load')}: <b>${activeCount}/${maxCap} ${t('orders_count_badge')}</b></div>
						<div>${t('phone_51')}: ${esc(d.user?.phone || 'N/A')}</div>
						<div>${t('rating')}: <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="#f59e0b" stroke="#f59e0b" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="display:inline-block;vertical-align:-1px;"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg> <b>${esc((d.rating_avg || 5).toFixed(1))}</b> | ${t('trips')}: ${esc(d.total_deliveries || 0)}</div>
						${etaLine}
						<div style="margin-top:4px;font-size:10px;color:${stale ? '#d97706' : '#64748b'};">${t('gps_last_seen')}: ${esc(ageLabel(age))}${stale ? (t('location_may_be_outdated')) : ''}</div>
						<div style="margin-top:8px;padding-top:6px;border-top:1px solid #e2e8f0;display:grid;grid-template-columns:1fr 1fr;gap:5px;">
							<button onclick="window.__adminCallDriver('${esc(d.id)}')" style="background:#00EB79;color:#04110D;border:none;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:800;cursor:pointer;">
								${isBn ? 'কল করুন' : 'Call Rider'}
							</button>
							<button onclick="window.__adminShowDriverRoute('${esc(d.id)}')" style="background:#4F46E5;color:#fff;border:none;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:700;cursor:pointer;">
								${isBn ? 'রুট দেখুন' : 'Show Route'}
							</button>
							<button onclick="window.__adminReleaseDriver('${esc(d.id)}')" style="background:#10B981;color:#fff;border:none;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:700;cursor:pointer;">
								${t('release_52')}
							</button>
							<button onclick="window.__adminToggleDriverStatus('${esc(d.id)}')" style="background:#f8fafc;color:#334155;border:1px solid #cbd5e1;border-radius:6px;padding:5px 8px;font-size:11px;font-weight:600;cursor:pointer;">
								${d.status === 'offline' ? (t('go_online')) : (t('go_offline'))}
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
			refreshError = t('could_not_refresh_fleet_data_what_you_see_may_be_o');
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

		loadZoneOverlays();
		if (typeof window !== 'undefined') {
			(window as any).__adminReleaseDriver = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) handleReleaseDriver(d);
			};
			(window as any).__adminToggleDriverStatus = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) handleToggleStatus(d);
			};
			(window as any).__adminCallDriver = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) callDriver(d);
			};
			(window as any).__adminShowDriverRoute = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) showDriverRoute(d);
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
			delete (window as any).__adminCallDriver;
			delete (window as any).__adminShowDriverRoute;
		}
	});

	const updatedLabel = $derived.by(() => {
		if (!lastUpdatedMs) return '';
		const s = Math.max(0, Math.floor((nowMs - lastUpdatedMs) / 1000));
		return isBn ? `আপডেট: ${s < 5 ? 'এইমাত্র' : `${s} সেকেন্ড আগে`}` : `Updated ${s < 5 ? 'just now' : `${s}s ago`}`;
	});
</script>

<svelte:head>
	<title>{t('live_fleet_map')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<MapPin class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('live_fleet_gps_tracking')}</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				{t('realtime_rider_locations_and_delivery_fleet_monito')}
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-semibold px-3 py-1">
				<Radio class="w-3.5 h-3.5 mr-1 animate-pulse" />
				{onlineCount} {t('online_53')} · {busyCount} {t('busy_54')}
			</Badge>
			{#if updatedLabel}
				<span class="text-[11px] text-slate-400" aria-live="polite">{updatedLabel}</span>
			{/if}
			<Button
				variant={showMap ? 'default' : 'outline'}
				size="sm"
				class="rounded-xl text-xs"
				aria-pressed={showMap}
				onclick={() => (showMap = !showMap)}
			>
				{#if showMap}
					<EyeOff class="w-3.5 h-3.5 mr-1.5" />
					{isBn ? 'লাইভ ম্যাপ: চালু' : 'Live Map: ON'}
				{:else}
					<MapIcon class="w-3.5 h-3.5 mr-1.5" />
					{isBn ? 'লাইভ ম্যাপ: বন্ধ' : 'Live Map: OFF'}
				{/if}
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl text-xs"
				aria-pressed={autoRefresh}
				onclick={() => (autoRefresh = !autoRefresh)}
			>
				<Clock class="w-3.5 h-3.5 mr-1.5" />
				{t('autorefresh')}: {autoRefresh ? (t('co_on')) : t('admin_status_inactive')}
			</Button>
			<Button
				variant="outline"
				size="icon"
				class="h-9 w-9 rounded-xl border-slate-200"
				onclick={() => loadFleet()}
				disabled={loading}
				aria-label={t('refresh')}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	{#if refreshError}
		<div role="alert" class="p-3 rounded-2xl border border-amber-200 bg-amber-50 text-amber-800 text-xs font-medium flex items-center justify-between gap-2">
			<span class="flex items-center gap-2"><AlertCircle class="w-4 h-4 shrink-0" />{refreshError}</span>
			<button type="button" onclick={() => loadFleet()} class="font-bold underline cursor-pointer">{t('pm_retry')}</button>
		</div>
	{/if}

	<!-- KPI Row -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">{t('total_riders')}</p>
					<p class="text-2xl font-black text-slate-900 dark:text-white">{drivers.length}</p>
				</div>
				<Users class="w-7 h-7 text-[#5B4DFF]" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-emerald-200/80 bg-emerald-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-emerald-700 font-medium">{t('online_free')}</p>
					<p class="text-2xl font-black text-emerald-700">{onlineCount}</p>
				</div>
				<CheckCircle2 class="w-7 h-7 text-emerald-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-amber-200/80 bg-amber-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-amber-700 font-medium">{t('busy_on_a_job')}</p>
					<p class="text-2xl font-black text-amber-700">{busyCount}</p>
				</div>
				<Bike class="w-7 h-7 text-amber-600" />
			</CardContent>
		</Card>
		<Card class="rounded-2xl border-slate-200/80">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-slate-500 font-medium">{t('offline')}</p>
					<p class="text-2xl font-black text-slate-700 dark:text-slate-300">{offlineCount}</p>
					{#if staleCount > 0}
						<p class="text-[10px] text-amber-600 font-semibold mt-0.5 inline-flex items-center gap-1">
							<AlertTriangle class="w-3 h-3 shrink-0" />
							<span>{isBn ? `${staleCount}জনের GPS পুরনো` : `${staleCount} with outdated GPS`}</span>
						</p>
					{/if}
				</div>
				<Activity class="w-7 h-7 text-slate-400" />
			</CardContent>
		</Card>
	</div>

	<!-- Filter Pills -->
	<div class="flex items-center gap-2 flex-wrap" role="group" aria-label={t('rider_filter')}>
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

	<!-- Real Leaflet Live Fleet Map (OFF by default, toggleable by Admin) -->
	<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800 overflow-hidden shadow-xs">
		{#if showMap}
			<CardContent class="p-3">
				<div class="flex items-center justify-between gap-2 mb-2 px-1">
					<span class="text-xs font-semibold text-slate-600 dark:text-slate-300 flex items-center gap-1.5">
						<MapIcon class="w-3.5 h-3.5 text-[#5B4DFF]" />
						{isBn ? 'লাইভ রাইডার ম্যাপ চালু আছে' : 'Live Fleet Map Active'}
					</span>
					<Button variant="outline" size="sm" class="h-7 rounded-lg text-xs" onclick={() => (showMap = false)}>
						<EyeOff class="w-3.5 h-3.5 mr-1" />
						{isBn ? 'ম্যাপ বন্ধ করুন' : 'Turn Off Map'}
					</Button>
				</div>
				{#if activeRoutePoints.length >= 2}
					<div class="mb-2 flex items-center justify-between rounded-xl bg-indigo-50 dark:bg-indigo-950/50 border border-indigo-200 dark:border-indigo-800 px-3 py-1.5 text-xs">
						<span class="font-bold text-indigo-800 dark:text-indigo-200">
							{isBn ? `লাইভ রুট দেখানো হচ্ছে: ${activeRouteDriverName}` : `Showing Multi-Point Route: ${activeRouteDriverName}`}
						</span>
						<button type="button" onclick={() => { activeRoutePoints = []; activeRouteDriverName = ''; }} class="text-[11px] font-bold text-indigo-600 hover:underline cursor-pointer">
							{isBn ? 'রুট মুছুন' : 'Clear Route'}
						</button>
					</div>
				{/if}
				<LeafletMap
					center={[23.7771, 90.3994]}
					zoom={12}
					markers={mapMarkers}
					polygons={zonePolygons}
					polyline={activeRoutePoints}
					height="h-[460px]"
					fitBounds={mapMarkers.length > 1}
					onMarkerDragEnd={handleMarkerDragEnd}
				/>
				<p class="text-[10px] text-slate-400 mt-2 px-1">
					{isBn
						? 'লাল = ব্যস্ত (Occupied), সবুজ = ফ্রি (Available), ধূসর = অফলাইন। রাইডার মার্কার টেনে যেকোনো জোনের ভেতরে ছাড়লে নতুন জোনে অ্যাসাইন হবে।'
						: 'Red = Occupied, Green = Free, Grey = Offline. Drag & drop any rider marker into a zone boundary to reassign their zone.'}
				</p>
			</CardContent>
		{:else}
			<CardContent class="py-6 px-5 flex flex-col sm:flex-row items-center justify-between gap-4 bg-slate-50/70 dark:bg-slate-900/60">
				<div class="flex items-center gap-3">
					<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-200/70 text-slate-500 dark:bg-slate-800 dark:text-slate-400">
						<EyeOff class="w-5 h-5" />
					</div>
					<div>
						<p class="text-sm font-bold text-slate-900 dark:text-white">
							{isBn ? 'লাইভ ম্যাপ বর্তমানে বন্ধ আছে' : 'Live Fleet Map is currently OFF'}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{isBn
								? 'রাইডারদের লাইভ লোকেশন ম্যাপে দেখতে চাইলে ম্যাপ চালু করুন।'
								: 'Turn on the map whenever you want to view real-time rider GPS pins.'}
						</p>
					</div>
				</div>
				<Button size="sm" class="rounded-xl bg-[#5B4DFF] text-white hover:bg-[#4b3df0] text-xs shrink-0" onclick={() => (showMap = true)}>
					<MapIcon class="w-3.5 h-3.5 mr-1.5" />
					{isBn ? 'ম্যাপ চালু করুন' : 'Turn On Live Map'}
				</Button>
			</CardContent>
		{/if}
	</Card>

	<!-- Active Delivery ETAs -->
	{#if orderEtas.length > 0}
		<Card class="rounded-3xl border-slate-200/80 overflow-hidden">
			<CardHeader class="border-b border-slate-100 pb-4">
				<CardTitle class="text-base font-bold">
					{t('active_delivery_etas')} ({orderEtas.length})
				</CardTitle>
			</CardHeader>
			<CardContent class="p-0 divide-y divide-slate-100">
				{#each orderEtas as x (x.order.id)}
					<div class="px-4 py-3 flex items-center justify-between gap-3 text-xs {x.eta?.stale ? 'opacity-60' : ''}">
						<div class="min-w-0">
							<div class="font-bold text-slate-900 dark:text-white">#{x.order.order_number}</div>
							<div class="text-slate-500 truncate">
								{x.order.driver_name || (t('ord_rider_assigned_label'))} → {x.order.customer_name || (t('admin_col_customer'))}
							</div>
						</div>
						<div class="text-right shrink-0 font-semibold text-[#5B4DFF]">
							{x.eta?.distanceText} · ~{x.eta?.minutesText}
							{#if x.eta?.stale}
								<div class="text-[10px] text-amber-600 font-medium">{t('outdated_location')}</div>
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
				{t('fleet_riders')} ({filteredDrivers.length})
			</CardTitle>
		</CardHeader>
		<CardContent class="p-0 overflow-x-auto">
			<Table.Root>
				<Table.TableHeader>
					<Table.TableRow class="bg-slate-50/70">
						<Table.TableHead class="text-xs font-bold">{t('ord_rider_assigned_label')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('vehicle_49')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('admin_col_status')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('active_load')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('rating')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('trips')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold">{t('gps_location')}</Table.TableHead>
						<Table.TableHead class="text-xs font-bold text-right">{t('actions')}</Table.TableHead>
					</Table.TableRow>
				</Table.TableHeader>
				<Table.TableBody>
					{#if filteredDrivers.length === 0}
						<Table.TableRow>
							<Table.TableCell colspan={8} class="text-center py-8 text-sm text-slate-400">
								{t('no_riders_found_55')}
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
										{activeCount}/{maxCap} {t('cap_56')}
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
										<div class="font-sans text-[10px] {stale ? 'text-amber-600 font-semibold inline-flex items-center gap-1' : 'text-slate-400'}">
											{#if stale}<AlertTriangle class="w-3 h-3 shrink-0" />{/if}
											<span>{ageLabel(age)}{stale ? (t('outdated')) : ''}</span>
										</div>
									{:else}
										<span class="text-slate-400 italic font-sans">{t('no_gps_signal')}</span>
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
											title={t('release_rider_set_online')}
										>
											<Sparkles class="w-3.5 h-3.5 mr-1 text-emerald-600 {actionInProgress === d.id ? 'animate-spin' : ''}" />
											{t('release')}
										</Button>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold border-slate-200 text-slate-700 hover:bg-slate-100 cursor-pointer shadow-2xs"
											onclick={() => handleToggleStatus(d)}
											disabled={actionInProgress === d.id}
											title={d.status === 'offline' ? (t('set_online')) : (t('set_offline'))}
										>
											{#if d.status === 'offline'}
												<Radio class="w-3.5 h-3.5 mr-1 text-emerald-500" />
												{t('online')}
											{:else}
												<Power class="w-3.5 h-3.5 mr-1 text-slate-400" />
												{t('offline')}
											{/if}
										</Button>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold border-rose-200 text-rose-700 bg-rose-50/50 hover:bg-rose-100 hover:border-rose-400 cursor-pointer shadow-2xs"
											onclick={() => openDeleteModal(d)}
											disabled={actionInProgress === d.id || deletingRider}
											title={isBn ? 'রাইডার ডিলিট করুন' : 'Delete rider'}
										>
											<Trash2 class="w-3.5 h-3.5" />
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

<DeleteRiderModal {deleteTarget} {deletingRider} {closeDeleteModal} {confirmDeleteRider} />
