<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import LeafletMap, { type MapMarker, type MapPolygon, type MapRouteLeg } from '$lib/components/map/leaflet-map.svelte';
	import {
		FLEET_TYPE_META,
		RIDER_STATUS_META,
		STALE_GPS_SEC,
		formatEtaFreeLabel,
		isRiderReturningHome,
		normalizeFleetType,
		resolveRiderLiveStatus
	} from '$lib/components/map/rider-status';
	import { callStore } from '$lib/stores/call.svelte';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import { getRiderEta } from '$lib/utils/rider-eta';
	import { mediaUrl } from '$lib/utils/media-url';
	import DeleteRiderModal from './_components/DeleteRiderModal.svelte';
	import PlaceOnMapBanner from '$lib/components/admin/fleet/PlaceOnMapBanner.svelte';
	import ChainModeBanner from '$lib/components/admin/fleet/ChainModeBanner.svelte';
	import {
		buildRiderRouteStops,
		createRouteAnimator,
		type RouteAnimator
	} from '$lib/components/admin/fleet/route-animator';
	import RiderOrderChainPopover, {
		type ChainableRiderTarget
	} from '$lib/components/admin/fleet/RiderOrderChainPopover.svelte';
	import RiderInspectorDrawer from '$lib/components/admin/fleet/RiderInspectorDrawer.svelte';
	import type {
		InspectorActiveJob,
		InspectorRiderData,
		PendingMapJob,
		RiderPlannedWaypoint,
		RiderWorkingZone,
		ZoneOptionItem
	} from '$lib/components/admin/fleet/rider-inspector-types';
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
		Package,
		PackageCheck,
		PackagePlus,
		Crosshair,
		Trash2,
		Map as MapIcon,
		EyeOff,
		Weight,
		CornerDownLeft,
		Route as RouteIcon,
		X
	} from 'lucide-svelte';

	type DriverActiveJob = InspectorActiveJob;
	type UnassignedOrderPin = PendingMapJob;

	interface DriverItem {
		id: string;
		user_id: string;
		avatar_url?: string;
		vehicle_type?: string;
		vehicle_number?: string;
		status: string;
		is_verified: boolean;
		rating_avg: number;
		total_deliveries: number;
		current_location?: { lat: number; lng: number } | null;
		last_location_update?: string;
		zone_id?: string | null;
		zone_name?: string;
		working_zones?: RiderWorkingZone[];
		assigned_lat?: number | null;
		assigned_lng?: number | null;
		assigned_label?: string | null;
		assigned_at?: string | null;
		base_lat?: number | null;
		base_lng?: number | null;
		max_capacity?: number;
		max_concurrent_orders?: number;
		active_total?: number;
		current_active_orders?: number;
		fleet_type?: string;
		merchant_id?: string | null;
		max_weight_kg?: number;
		home_zone_id?: string | null;
		current_dropoff_zone_id?: string | null;
		eta_free_at?: string | null;
		is_returning_home?: boolean;
		returning_home?: boolean;
		active_jobs?: DriverActiveJob[];
		planned_waypoints?: RiderPlannedWaypoint[];
		user?: { full_name?: string; phone?: string; avatar_url?: string };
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
	const REFRESH_MS = 15000;

	let loading = $state(true); // first load + manual refresh only (silent refreshes never blank the page)
	let drivers = $state<DriverItem[]>([]);
	let activeOrders = $state<ActiveOrder[]>([]);
	let refreshError = $state('');
	let lastUpdatedMs = $state(0);
	let nowMs = $state(Date.now());
	let statusFilter = $state<'all' | 'online' | 'busy' | 'offline'>('all');
	let autoRefresh = $state(true);
	let showMap = $state(true);
	let showPendingJobs = $state(true);
	let placingDriver = $state<{ id: string; name: string; currentZoneLabel?: string } | null>(null);
	let chainingRiderId = $state<string | null>(null);
	let chainOrderRider = $state<ChainableRiderTarget | null>(null);
	let inspectedDriverId = $state<string | null>(null);
	let mapInstance: any = null;
	let routeAnimator: RouteAnimator | null = null;
	let routeAnimatorLayer: any = null;
	let animatedRouteActive = $state(false);
	let allZones = $state<ZoneOptionItem[]>([]);
	let zonePolygons = $state<MapPolygon[]>([]);
	let activeRouteDriverId = $state<string | null>(null);
	let activeRoutePoints = $state<[number, number][]>([]);
	let activeRouteLegs = $state<MapRouteLeg[]>([]);
	let activeRouteDriverName = $state('');
	let activeRouteStopMarkers = $state<MapMarker[]>([]);
	let activeRouteStopCount = $state(0);
	let unassignedOrders = $state<UnassignedOrderPin[]>([]);
	let selectedUnassignedOrder = $state<UnassignedOrderPin | null>(null);
	let assigningOrderId = $state<string | null>(null);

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

	async function loadAllZones() {
		try {
			const res = await api.get<Array<{ id: string; name: string; city_name?: string }>>('/admin/zones');
			if (res.success && Array.isArray(res.data)) {
				allZones = res.data.map((z) => ({ id: z.id, name: z.name, city_name: z.city_name }));
			}
		} catch {
			// Non-blocking
		}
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
		if (driverId.startsWith('route-') || driverId.startsWith('unassigned-')) return;
		const target = zonePolygons.find((z) => pointInPolygon(lat, lng, z.points));
		try {
			const res = await api.put<{ zone_name?: string; out_of_zone?: boolean }>(`/admin/fleet/drivers/${driverId}/position`, {
				lat,
				lng,
				...(target ? { zone_id: target.id } : {})
			});
			if (res.success) {
				const zName = res.data?.zone_name || target?.popup || '';
				if (zName) {
					toast.success(`Pinned rider in ${zName}`);
				} else {
					toast.success(`Pinned rider Out-of-Zone (${lat.toFixed(4)}, ${lng.toFixed(4)})`);
				}
				await loadFleet(true);
			} else {
				toast.error(res.error || 'Failed to update rider position');
			}
		} catch {
			toast.error('Failed to update rider position');
		}
	}

	function haversineKm(lat1: number, lng1: number, lat2: number, lng2: number): number {
		const R = 6371;
		const dLat = ((lat2 - lat1) * Math.PI) / 180;
		const dLng = ((lng2 - lng1) * Math.PI) / 180;
		const a =
			Math.sin(dLat / 2) * Math.sin(dLat / 2) +
			Math.cos((lat1 * Math.PI) / 180) *
				Math.cos((lat2 * Math.PI) / 180) *
				Math.sin(dLng / 2) *
				Math.sin(dLng / 2);
		return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
	}

	function startPlaceRiderOnMap(d: DriverItem) {
		showMap = true;
		chainingRiderId = null;
		selectedUnassignedOrder = null;
		const name = d.user?.full_name || `Rider #${d.id.slice(0, 6)}`;
		placingDriver = {
			id: d.id,
			name,
			currentZoneLabel: d.assigned_label || ''
		};
		if (typeof window !== 'undefined') {
			document.getElementById('live-fleet-map-card')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
		}
	}

	function toggleChainOnMap(driverId: string) {
		if (chainingRiderId === driverId) {
			chainingRiderId = null;
			return;
		}
		placingDriver = null;
		selectedUnassignedOrder = null;
		showMap = true;
		showPendingJobs = true;
		chainingRiderId = driverId;
		if (typeof window !== 'undefined') {
			document.getElementById('live-fleet-map-card')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
		}
	}

	const chainingDriver = $derived(
		chainingRiderId ? drivers.find((d) => d.id === chainingRiderId) ?? null : null
	);

	function resolveDriverMapCoords(d: DriverItem): { lat: number; lng: number } | null {
		const hasCur =
			d.current_location &&
			Number.isFinite(d.current_location.lat) &&
			Number.isFinite(d.current_location.lng) &&
			(d.current_location.lat !== 0 || d.current_location.lng !== 0);
		const age = gpsAgeSec(d);
		const curTs = d.last_location_update ? Date.parse(d.last_location_update) : NaN;
		const pinTs = d.assigned_at ? Date.parse(d.assigned_at) : NaN;
		const isFreshLiveGps =
			hasCur &&
			(d.status === 'online' || d.status === 'busy') &&
			age !== null &&
			age <= 1800 &&
			(!Number.isFinite(pinTs) || (Number.isFinite(curTs) && curTs > pinTs));

		if (isFreshLiveGps) {
			return { lat: d.current_location!.lat, lng: d.current_location!.lng };
		}
		if (
			typeof d.assigned_lat === 'number' &&
			typeof d.assigned_lng === 'number' &&
			Number.isFinite(d.assigned_lat) &&
			Number.isFinite(d.assigned_lng) &&
			(d.assigned_lat !== 0 || d.assigned_lng !== 0)
		) {
			return { lat: d.assigned_lat, lng: d.assigned_lng };
		}
		if (d.zone_id) {
			const zp = zonePolygons.find((z) => z.id === d.zone_id);
			if (zp && zp.points.length >= 3) {
				let sumLat = 0;
				let sumLng = 0;
				for (const pt of zp.points) {
					sumLat += pt[0];
					sumLng += pt[1];
				}
				return { lat: sumLat / zp.points.length, lng: sumLng / zp.points.length };
			}
		}
		if (
			typeof d.base_lat === 'number' &&
			typeof d.base_lng === 'number' &&
			Number.isFinite(d.base_lat) &&
			Number.isFinite(d.base_lng) &&
			(d.base_lat !== 0 || d.base_lng !== 0)
		) {
			return { lat: d.base_lat, lng: d.base_lng };
		}
		if (hasCur && !d.zone_id) {
			return { lat: d.current_location!.lat, lng: d.current_location!.lng };
		}
		return null;
	}

	function openChainOrderForDriver(d: DriverItem) {
		const name = d.user?.full_name || `Rider #${d.id.slice(0, 6)}`;
		const resolved = resolveDriverMapCoords(d);
		const rLat = resolved?.lat ?? null;
		const rLng = resolved?.lng ?? null;
		chainOrderRider = {
			id: d.id,
			name,
			status: d.status,
			is_online: d.status !== 'offline',
			lat: rLat,
			lng: rLng,
			zone_name: d.assigned_label || '',
			activeCount: getDriverActiveTotal(d),
			maxCapacity: getDriverMaxCapacity(d)
		};
	}

	async function addWaypointForDriver(driverId: string, lat: number, lng: number) {
		const targetZone = zonePolygons.find((z) => pointInPolygon(lat, lng, z.points));
		const d = drivers.find((x) => x.id === driverId);
		const existingCount = (d?.planned_waypoints ?? []).filter((w) => (w.status || 'pending') !== 'completed').length;
		const label = `Stop #${existingCount + 1} — ${targetZone?.popup || 'Area'}`;
		try {
			const res = await api.post<{ planned_waypoints?: RiderPlannedWaypoint[] }>(
				`/admin/fleet/drivers/${driverId}/waypoints`,
				{ lat, lng, label, zone_id: targetZone?.id ?? null }
			);
			if (res.success) {
				toast.success(`Added Go-To pin "${label}"`);
				await loadFleet(true);
				const refreshed = drivers.find((x) => x.id === driverId);
				if (refreshed) void playAnimatedRouteForDriver(refreshed, true);
			} else {
				toast.error(res.error || res.message || 'Failed to add Go-To waypoint');
			}
		} catch {
			toast.error('Failed to add Go-To waypoint');
		}
	}

	async function playAnimatedRouteForDriver(d: DriverItem, autoPlay = true) {
		showMap = true;
		const coords = resolveDriverMapCoords(d);
		const stops = buildRiderRouteStops(getDriverJobs(d), d.planned_waypoints ?? []);
		if (!coords || stops.length === 0) {
			toast.info('No active orders or Go-To pins to animate for this rider');
			clearActiveRoute();
			return;
		}
		activeRouteDriverId = d.id;
		activeRouteDriverName = d.user?.full_name || `Rider #${d.id.slice(0, 6)}`;
		activeRouteStopCount = stops.length;
		if (routeAnimator) {
			activeRoutePoints = [];
			activeRouteLegs = [];
			activeRouteStopMarkers = [];
			animatedRouteActive = true;
			await routeAnimator.renderAndAnimate(coords.lat, coords.lng, stops, { autoPlay });
		} else {
			showDriverRoute(d, false);
		}
	}

	async function handleMapClickForPlacement(lat: number, lng: number) {
		if (placingDriver) {
			const targetDriver = placingDriver;
			placingDriver = null;
			await handleMarkerDragEnd(targetDriver.id, lat, lng);
			return;
		}
		if (chainingRiderId) {
			await addWaypointForDriver(chainingRiderId, lat, lng);
		}
	}

	function handleMapMarkerClick(markerId: string) {
		if (markerId.startsWith('unassigned-')) {
			const orderId = markerId.slice('unassigned-'.length);
			const found = unassignedOrders.find((o) => o.id === orderId) || null;
			if (found && chainingRiderId) {
				const targetDriver = drivers.find((d) => d.id === chainingRiderId);
				if (targetDriver) {
					void assignOrChainOrder(found, targetDriver);
					return;
				}
			}
			selectedUnassignedOrder = found;
			return;
		}
		if (!markerId.startsWith('route-') && drivers.some((d) => d.id === markerId)) {
			inspectedDriverId = markerId;
		}
	}

	const inspectedRider = $derived.by<InspectorRiderData | null>(() => {
		if (!inspectedDriverId) return null;
		const d = drivers.find((x) => x.id === inspectedDriverId);
		if (!d) return null;
		const coords = resolveDriverMapCoords(d);
		const zoneMatch = d.zone_id ? allZones.find((z) => z.id === d.zone_id) : undefined;
		return {
			id: d.id,
			user_id: d.user_id,
			name: d.user?.full_name || `Rider #${d.id.slice(0, 6)}`,
			phone: d.user?.phone || '',
			vehicle_type: d.vehicle_type,
			status: d.status,
			is_online: d.status === 'online' || d.status === 'busy',
			zone_id: d.zone_id,
			zone_name: d.zone_name || zoneMatch?.name || '',
			assigned_label: d.assigned_label,
			lat: coords?.lat ?? null,
			lng: coords?.lng ?? null,
			max_concurrent_orders: getDriverMaxCapacity(d),
			max_capacity: getDriverMaxCapacity(d),
			working_zones: d.working_zones,
			active_jobs: getDriverJobs(d),
			planned_waypoints: d.planned_waypoints ?? []
		};
	});

	async function assignOrChainOrder(order: UnassignedOrderPin, driver: DriverItem) {
		assigningOrderId = order.id;
		try {
			const res = await api.post<{ chained?: boolean; route_sequence?: number }>('/admin/dispatch/assign', {
				entity_type: order.kind === 'ride' ? 'ride' : 'order',
				entity_id: order.id,
				driver_id: driver.id,
				force_offline: driver.status === 'offline'
			});
			if (res.success) {
				const dName = driver.user?.full_name || `Rider #${driver.id.slice(0, 6)}`;
				const wasChained = Boolean(res.data?.chained) || (driver.active_total ?? 0) > 0;
				toast.success(
					wasChained
						? `Chained ${order.order_number} onto ${dName}'s active route (Stop #${res.data?.route_sequence || (driver.active_total ?? 0) + 1})`
						: `Assigned ${order.order_number} to ${dName}`
				);
				selectedUnassignedOrder = null;
				activeRouteDriverId = driver.id;
				await loadFleet(true);
				const refreshed = drivers.find((x) => x.id === driver.id);
				if (refreshed) void playAnimatedRouteForDriver(refreshed, true);
			} else {
				toast.error(res.error || 'Failed to assign order');
			}
		} catch {
			toast.error('Failed to assign order');
		} finally {
			assigningOrderId = null;
		}
	}

	function getDriverJobs(d: DriverItem): DriverActiveJob[] {
		if (Array.isArray(d.active_jobs) && d.active_jobs.length > 0) {
			return d.active_jobs;
		}
		// Fallback to orders from /admin/dispatch/overview if active_jobs is absent
		return activeOrders
			.filter((o) => o.driver_id === d.id && !TERMINAL_STATUSES.includes((o.status || '').toLowerCase()))
			.map((o, idx) => ({
				id: o.id,
				kind: 'order',
				ref: o.order_number || `ORD-${o.id.slice(0, 6).toUpperCase()}`,
				order_number: o.order_number,
				status: o.status,
				route_sequence: idx + 1,
				merchant_name: o.merchant_name || 'Store',
				pickup_label: o.merchant_name || 'Store',
				customer_name: o.customer_name,
				dropoff_label: o.delivery_address || o.customer_name || 'Customer',
				dropoff_address: o.delivery_address,
				pickup_lat: o.pickup_lat,
				pickup_lng: o.pickup_lng,
				dropoff_lat: o.delivery_lat,
				dropoff_lng: o.delivery_lng,
				href: `/admin/orders/${o.id}`
			}));
	}

	function clearActiveRoute() {
		activeRouteDriverId = null;
		activeRoutePoints = [];
		activeRouteLegs = [];
		activeRouteDriverName = '';
		activeRouteStopMarkers = [];
		activeRouteStopCount = 0;
		animatedRouteActive = false;
		routeAnimator?.clear();
	}

	function buildRouteForDriver(d: DriverItem): { points: [number, number][]; legs: MapRouteLeg[]; stops: MapMarker[] } {
		const pts: [number, number][] = [];
		const legs: MapRouteLeg[] = [];
		const stops: MapMarker[] = [];

		const resolvedStart = resolveDriverMapCoords(d);
		let startPt: [number, number] | null = resolvedStart ? [resolvedStart.lat, resolvedStart.lng] : null;
		if (startPt) pts.push(startPt);

		const jobs = [...getDriverJobs(d)].sort((a, b) => (a.route_sequence || 0) - (b.route_sequence || 0));
		const stopCoords: Array<{ pt: [number, number]; label: string }> = [];

		jobs.forEach((job, idx) => {
			const n = idx + 1;
			const kindLabel = job.kind === 'ride' ? 'Ride' : job.kind === 'parcel' ? 'Parcel' : 'Order';
			const st = (job.status || '').toLowerCase();
			const alreadyPickedUp = st === 'picked_up' || st === 'on_the_way';

			if (!alreadyPickedUp && typeof job.pickup_lat === 'number' && typeof job.pickup_lng === 'number' && (job.pickup_lat !== 0 || job.pickup_lng !== 0)) {
				const pPt: [number, number] = [job.pickup_lat, job.pickup_lng];
				pts.push(pPt);
				stopCoords.push({ pt: pPt, label: `P${n} · ${job.pickup_label}` });
				stops.push({
					id: `route-p-${job.id}`,
					lat: job.pickup_lat,
					lng: job.pickup_lng,
					kind: 'restaurant',
					color: '#4F46E5',
					ringColor: '#ffffff',
					badgeText: `P${n}`,
					pulse: idx === 0,
					tooltip: `Pickup #${n} (${kindLabel} ${job.ref}): ${job.pickup_label}`,
					popup: `<div class="kazi-fleet-popup" style="min-width:180px;">
						<div class="kfp-stop-tag kfp-stop-pickup">Pickup #${n} · ${esc(kindLabel)}</div>
						<div class="kfp-stop-ref">${esc(job.ref)}</div>
						<div class="kfp-stop-addr">${esc(job.pickup_label)}</div>
						<a href="${esc(job.href)}" class="kfp-link-inline">Open ${esc(kindLabel)} →</a>
					</div>`
				});
			}
			if (typeof job.dropoff_lat === 'number' && typeof job.dropoff_lng === 'number' && (job.dropoff_lat !== 0 || job.dropoff_lng !== 0)) {
				const dPt: [number, number] = [job.dropoff_lat, job.dropoff_lng];
				pts.push(dPt);
				stopCoords.push({ pt: dPt, label: `D${n} · ${job.dropoff_label}` });
				stops.push({
					id: `route-d-${job.id}`,
					lat: job.dropoff_lat,
					lng: job.dropoff_lng,
					kind: 'customer',
					color: '#059669',
					ringColor: '#ffffff',
					badgeText: `D${n}`,
					pulse: idx === 0 && alreadyPickedUp,
					tooltip: `Dropoff #${n} (${kindLabel} ${job.ref}): ${job.dropoff_label}`,
					popup: `<div class="kazi-fleet-popup" style="min-width:180px;">
						<div class="kfp-stop-tag kfp-stop-drop">Dropoff #${n} · ${esc(kindLabel)}</div>
						<div class="kfp-stop-ref">${esc(job.ref)}</div>
						<div class="kfp-stop-addr">${esc(job.dropoff_label)}</div>
						<a href="${esc(job.href)}" class="kfp-link-inline">Open ${esc(kindLabel)} →</a>
					</div>`
				});
			}
		});

		// Build colored multi-leg route: active immediate leg (#00EB79) + queued chained legs (#6366F1)
		if (startPt && stopCoords.length > 0) {
			legs.push({
				id: 'leg-current',
				points: [startPt, stopCoords[0].pt],
				color: '#00EB79',
				label: `Current Leg → ${stopCoords[0].label}`,
				animated: true
			});
			if (stopCoords.length > 1) {
				legs.push({
					id: 'leg-queued',
					points: stopCoords.map((s) => s.pt),
					color: '#6366F1',
					label: `Queued Chained Stops (${stopCoords.length - 1} more)`,
					animated: true
				});
			}
		} else if (
			startPt &&
			jobs.length === 0 &&
			typeof d.assigned_lat === 'number' &&
			typeof d.assigned_lng === 'number' &&
			(Math.abs(startPt[0] - d.assigned_lat) > 0.0002 || Math.abs(startPt[1] - d.assigned_lng) > 0.0002)
		) {
			const pinPt: [number, number] = [d.assigned_lat, d.assigned_lng];
			pts.push(pinPt);
			legs.push({
				id: 'leg-standby',
				points: [startPt, pinPt],
				color: '#6366F1',
				label: d.assigned_label || 'Standby Pin',
				animated: true,
				dashed: true
			});
		}

		return { points: pts, legs, stops };
	}

	function showDriverRoute(d: DriverItem, toggle = true) {
		if (toggle && activeRouteDriverId === d.id) {
			clearActiveRoute();
			return;
		}
		const { points, legs, stops } = buildRouteForDriver(d);
		if (points.length < 2) {
			toast.info(t('ui_no_active_delivery_route_points_for_this_r'));
			clearActiveRoute();
			return;
		}
		activeRouteDriverId = d.id;
		activeRoutePoints = points;
		activeRouteLegs = legs;
		activeRouteStopMarkers = stops;
		activeRouteStopCount = stops.length;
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
		if (m < 60) return t('ui_min_ago', { p0: m });
		const h = Math.floor(m / 60);
		if (h < 24) return t('ui_h_ago_2', { p0: h });
		const days = Math.floor(h / 24);
		return t('ui_d_ago', { p0: days });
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

	function getDriverActiveTotal(d: DriverItem): number {
		if (typeof d.active_total === 'number' && Number.isFinite(d.active_total)) return d.active_total;
		if (typeof d.current_active_orders === 'number' && Number.isFinite(d.current_active_orders) && d.current_active_orders > 0) {
			return d.current_active_orders;
		}
		return activeOrdersByDriver.get(d.id) || 0;
	}

	function getDriverMaxCapacity(d: DriverItem): number {
		if (typeof d.max_capacity === 'number' && d.max_capacity > 0) return d.max_capacity;
		if (typeof d.max_concurrent_orders === 'number' && d.max_concurrent_orders > 0) return d.max_concurrent_orders;
		const vType = (d.vehicle_type || 'bike').toLowerCase();
		return vType === 'bicycle' || vType === 'cycle' ? 2 : vType === 'car' ? 1 : 3;
	}

	function resolveDriverStatus(d: DriverItem) {
		return resolveRiderLiveStatus(
			{
				...d,
				active_total: getDriverActiveTotal(d)
			},
			nowMs
		);
	}

	let filteredDrivers = $derived(
		statusFilter === 'all'
			? drivers
			: drivers.filter((d) => {
					const live = resolveDriverStatus(d);
					if (statusFilter === 'online') return live === 'free';
					if (statusFilter === 'busy') return live === 'engaged';
					return live === 'offline';
				})
	);

	let onlineCount = $derived(drivers.filter((d) => resolveDriverStatus(d) === 'free').length);
	let busyCount = $derived(drivers.filter((d) => resolveDriverStatus(d) === 'engaged').length);
	let offlineCount = $derived(drivers.filter((d) => resolveDriverStatus(d) === 'offline').length);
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
				toast.success(t('ui_deleted_successfully_2', { p0: name }));
				deleteTarget = null;
				await loadFleet(true);
			} else {
				toast.error(res.error || (t('ui_failed_to_delete_rider')));
			}
		} catch (err: any) {
			toast.error(err?.message || (t('ui_error_deleting_rider')));
		} finally {
			deletingRider = false;
		}
	}

	async function handleReleaseDriver(d: DriverItem) {
		const name = d.user?.full_name || (t('ui_rider', { p0: d.id.slice(0, 6) }));
		const confirmed = window.confirm(
			t('ui_are_you_sure_you_want_to_release_nall_acti', { p0: name })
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
					`Rider "${name}" released & set online! ${unassigned > 0 ? `(${unassigned} tasks unassigned)` : ''}`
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
		const name = d.user?.full_name || (t('ui_rider', { p0: d.id.slice(0, 6) }));
		actionInProgress = d.id;
		try {
			const res = await api.put(`/admin/fleet/drivers/${d.id}/status`, { status: newStatus });
			if (res.success) {
				toast.success(
					`Rider "${name}" status updated to ${newStatus}`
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

	function initialsOf(name: string): string {
		const parts = (name || 'R').trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return 'R';
		if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
		return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
	}

	function sanitizeTel(phone: string): string {
		return phone.replace(/[^+\d]/g, '');
	}

	let mapMarkers = $derived<MapMarker[]>([
		...filteredDrivers
			.map((d) => ({ d, coords: resolveDriverMapCoords(d) }))
			.filter((x): x is { d: DriverItem; coords: { lat: number; lng: number } } => x.coords !== null)
			.map(({ d, coords }): MapMarker => {
				const lat = coords.lat;
				const lng = coords.lng;
				const name = d.user?.full_name || (t('ui_rider', { p0: d.id.slice(0, 6) }));
				const phone = (d.user?.phone || '').trim();
				const safeTel = phone ? sanitizeTel(phone) : '';
				const rawAvatar = d.avatar_url || d.user?.avatar_url || '';
				const resolvedAvatar = rawAvatar ? mediaUrl(rawAvatar) : '';
				const initials = esc(initialsOf(name));
				const avatarHtml = resolvedAvatar
					? `<img src="${esc(resolvedAvatar)}" alt="${esc(name)}" class="kfp-avatar-img" onerror="this.style.display='none';this.nextElementSibling.style.display='flex';" /><span class="kfp-avatar-fallback" style="display:none;">${initials}</span>`
					: `<span class="kfp-avatar-fallback">${initials}</span>`;

				const age = gpsAgeSec(d);
				const stale = d.status !== 'offline' && (age === null || age > STALE_GPS_SEC);
				const jobs = getDriverJobs(d);
				const activeCount = Math.max(getDriverActiveTotal(d), jobs.length);
				const maxCap = getDriverMaxCapacity(d);
				const liveStatus = resolveDriverStatus(d);
				const statusMeta = RIDER_STATUS_META[liveStatus];
				const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)];
				const returningHome = isRiderReturningHome(d);
				const etaFree = formatEtaFreeLabel(d.eta_free_at, nowMs);
				const color = statusMeta.hex;
				const weightLine =
					typeof d.max_weight_kg === 'number' && d.max_weight_kg > 0
						? ` · ${esc(d.max_weight_kg)}kg`
						: '';

				const statusPillClass =
					liveStatus === 'engaged'
						? 'kfp-pill-engaged'
						: liveStatus === 'free'
							? 'kfp-pill-free'
							: 'kfp-pill-offline';

				const smartPills = [
					`<span class="kfp-pill kfp-pill-neutral">${esc(fleetMeta.shortLabel)}</span>`,
					returningHome ? `<span class="kfp-pill kfp-pill-indigo">Returning Home</span>` : '',
					etaFree && liveStatus === 'engaged' ? `<span class="kfp-pill kfp-pill-emerald">${esc(etaFree)}</span>` : ''
				]
					.filter(Boolean)
					.join('');

				const hasRouteCoords = jobs.some(
					(j) =>
						(typeof j.pickup_lat === 'number' && typeof j.pickup_lng === 'number' && (j.pickup_lat !== 0 || j.pickup_lng !== 0)) ||
						(typeof j.dropoff_lat === 'number' && typeof j.dropoff_lng === 'number' && (j.dropoff_lat !== 0 || j.dropoff_lng !== 0))
				);
				const isRouteShown = activeRouteDriverId === d.id;

				const jobsHtml =
					jobs.length > 0
						? `<div class="kfp-jobs">
								<div class="kfp-jobs-title">Assigned Jobs (${jobs.length}/${maxCap})</div>
								<div class="kfp-jobs-list">
									${jobs
										.slice(0, 4)
										.map((j) => {
											const kindTag = j.kind === 'ride' ? 'RIDE' : j.kind === 'parcel' ? 'PARCEL' : 'ORDER';
											const statusText = (j.status || '').replace(/_/g, ' ');
											return `<a href="${esc(j.href)}" class="kfp-job-row">
												<div class="kfp-job-top">
													<span class="kfp-job-kind">${esc(kindTag)}</span>
													<span class="kfp-job-ref">${esc(j.ref)}</span>
													<span class="kfp-job-status">${esc(statusText)}</span>
												</div>
												<div class="kfp-job-route">${esc(j.pickup_label)} → ${esc(j.dropoff_label)}</div>
											</a>`;
										})
										.join('')}
									${jobs.length > 4 ? `<div class="kfp-jobs-more">+${jobs.length - 4} more active jobs</div>` : ''}
								</div>
							</div>`
						: `<div class="kfp-empty-jobs">No active assigned jobs (${activeCount}/${maxCap})</div>`;

				const telBtnHtml = safeTel
					? `<a href="tel:${esc(safeTel)}" class="kfp-btn kfp-btn-tel" title="Dial ${esc(phone)}">
							<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"/></svg>
							<span>Dial</span>
						</a>`
					: '';

				const routeBtnHtml = `<button type="button" onclick="window.__adminShowDriverRoute('${esc(d.id)}')" class="kfp-btn ${isRouteShown ? 'kfp-btn-route-active' : 'kfp-btn-route'}" ${!hasRouteCoords && !isRouteShown ? 'disabled title="No pickup/dropoff coordinates on assigned jobs"' : ''}>
						<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="19" r="3"/><path d="M9 19h8.5a3.5 3.5 0 0 0 0-7h-11a3.5 3.5 0 0 1 0-7H15"/><circle cx="18" cy="5" r="3"/></svg>
						<span>${isRouteShown ? 'Hide Route' : esc(t('ui_show_route'))}</span>
					</button>`;

				return {
					id: d.id,
					lat,
					lng,
					kind: 'rider',
					color,
					ringColor: fleetMeta.ringHex,
					pulse: liveStatus === 'engaged' || isRouteShown,
					draggable: true,
					hoverPopup: true,
					label: `${esc(name)} (${activeCount > 0 ? `${activeCount} job${activeCount > 1 ? 's' : ''}` : esc(statusMeta.shortLabel)})${stale ? ' [Stale]' : ''}`,
					popup: `<div class="kazi-fleet-popup">
						<div class="kfp-header">
							<div class="kfp-avatar">${avatarHtml}</div>
							<div class="kfp-identity">
								<div class="kfp-name-row">
									<span class="kfp-name">${esc(name)}</span>
									<span class="kfp-pill ${statusPillClass}">${esc(statusMeta.shortLabel)}</span>
								</div>
								<div class="kfp-sub">
									<span>${esc(d.vehicle_type || 'bike')}${d.vehicle_number ? ` · ${esc(d.vehicle_number)}` : ''}${weightLine}</span>
								</div>
								<div class="kfp-rating">
									<svg xmlns="http://www.w3.org/2000/svg" width="11" height="11" viewBox="0 0 24 24" fill="#f59e0b" stroke="#f59e0b" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
									<b>${esc((d.rating_avg || 5).toFixed(1))}</b>
									<span>· ${esc(d.total_deliveries || 0)} ${esc(t('trips'))}</span>
									${phone ? `<span>· ${esc(phone)}</span>` : ''}
								</div>
							</div>
						</div>
						<div class="kfp-pills">${smartPills}</div>
						${jobsHtml}
						<div class="kfp-gps ${stale ? 'kfp-gps-stale' : ''}">${esc(t('gps_last_seen'))}: ${esc(ageLabel(age))}${stale ? esc(t('location_may_be_outdated')) : ''}</div>
						<div class="kfp-actions-primary">
							<button type="button" onclick="window.__adminPlaceRiderOnMap('${esc(d.id)}')" class="kfp-btn kfp-btn-route">
								<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="22" y1="12" x2="18" y2="12"/><line x1="6" y1="12" x2="2" y2="12"/><line x1="12" y1="6" x2="12" y2="2"/><line x1="12" y1="22" x2="12" y2="18"/></svg>
								<span>Place on Map</span>
							</button>
							<button type="button" onclick="window.__adminChainOrderForRider('${esc(d.id)}')" class="kfp-btn kfp-btn-call">
								<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14"/><path d="M5 12h14"/></svg>
								<span>${activeCount > 0 ? '+ Chain Order' : '+ Assign Order'}</span>
							</button>
							<button type="button" onclick="window.__adminInspectRider('${esc(d.id)}')" class="kfp-btn kfp-btn-route">
								<span>Inspect &amp; Cargo</span>
							</button>
						</div>
						<div class="kfp-actions-primary" style="margin-top:5px;">
							<button type="button" onclick="window.__adminCallDriver('${esc(d.id)}')" class="kfp-btn kfp-btn-muted">
								<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2a9 9 0 0 1 9 9"/><path d="M13 6a5 5 0 0 1 5 5"/><path d="M13.832 16.568a1 1 0 0 0 1.213-.303l.355-.465A2 2 0 0 1 17 15h3a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2A18 18 0 0 1 2 4a2 2 0 0 1 2-2h3a2 2 0 0 1 2 2v3a2 2 0 0 1-.8 1.6l-.468.351a1 1 0 0 0-.292 1.233 14 14 0 0 0 6.392 6.384"/></svg>
								<span>${esc(t('ui_call_rider'))}</span>
							</button>
							${telBtnHtml}
							${routeBtnHtml}
						</div>
						<div class="kfp-actions-secondary">
							<button type="button" onclick="window.__adminReleaseDriver('${esc(d.id)}')" class="kfp-btn kfp-btn-release">${esc(t('release_52'))}</button>
							<button type="button" onclick="window.__adminToggleDriverStatus('${esc(d.id)}')" class="kfp-btn kfp-btn-muted">${d.status === 'offline' ? esc(t('go_online')) : esc(t('go_offline'))}</button>
							<a href="/admin/riders/${encodeURIComponent(d.id)}" class="kfp-btn kfp-btn-profile">Open Profile →</a>
						</div>
					</div>`
				};
			}),
		...activeRouteStopMarkers,
		...(showPendingJobs ? unassignedOrders : [])
			.filter(
				(o) =>
					(typeof o.pickup_lat === 'number' && typeof o.pickup_lng === 'number' && (o.pickup_lat !== 0 || o.pickup_lng !== 0)) ||
					(typeof o.dropoff_lat === 'number' && typeof o.dropoff_lng === 'number' && (o.dropoff_lat !== 0 || o.dropoff_lng !== 0))
			)
			.map((o): MapMarker => {
				const lat = o.pickup_lat || o.dropoff_lat || 0;
				const lng = o.pickup_lng || o.dropoff_lng || 0;
				const isRide = o.kind === 'ride';
				return {
					id: `unassigned-${o.id}`,
					lat,
					lng,
					kind: 'hot',
					color: isRide ? '#ea580c' : '#f59e0b',
					ringColor: '#ffffff',
					pulse: true,
					badgeText: isRide ? 'RIDE' : 'NEW',
					tooltip: chainingDriver
						? `Click to chain ${o.order_number} onto ${chainingDriver.user?.full_name || 'Rider'}`
						: `Pending ${isRide ? 'Ride' : 'Order'} ${o.order_number} · ${o.merchant_name} — Click to Assign / Chain`
				};
			})
	]);

	let candidateRidersForOrder = $derived.by(() => {
		const order = selectedUnassignedOrder;
		if (!order) return [];
		const targetLat = order.pickup_lat ?? order.dropoff_lat ?? null;
		const targetLng = order.pickup_lng ?? order.dropoff_lng ?? null;
		return [...drivers]
			.filter((d) => d.status !== 'suspended')
			.map((d) => {
				const rCoords = resolveDriverMapCoords(d);
				const rLat = rCoords?.lat ?? null;
				const rLng = rCoords?.lng ?? null;
				const distKm =
					targetLat !== null && targetLng !== null && rLat !== null && rLng !== null
						? haversineKm(rLat, rLng, targetLat, targetLng)
						: null;
				return { driver: d, distKm };
			})
			.sort((a, b) => {
				const aOnline = a.driver.status !== 'offline' ? 0 : 1;
				const bOnline = b.driver.status !== 'offline' ? 0 : 1;
				if (aOnline !== bOnline) return aOnline - bOnline;
				return (a.distKm ?? 9999) - (b.distKm ?? 9999);
			});
	});

	async function loadFleet(silent = false) {
		const reqId = ++activeRequestId;
		if (!silent) loading = true;
		try {
			const [res, overview, unassignedRes] = await Promise.all([
				api.get<DriverItem[]>('/admin/fleet/drivers'),
				api.get<{ orders?: ActiveOrder[] }>('/admin/dispatch/overview').catch(() => null),
				api.get<UnassignedOrderPin[]>('/admin/fleet/unassigned-orders').catch(() => null)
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
			if (unassignedRes?.success && Array.isArray(unassignedRes.data)) {
				unassignedOrders = unassignedRes.data;
			}
			// Keep active route live as rider GPS, assigned jobs & planned waypoints refresh
			if (activeRouteDriverId) {
				const tracked = drivers.find((x) => x.id === activeRouteDriverId);
				if (tracked) {
					if (animatedRouteActive && routeAnimator) {
						const stops = buildRiderRouteStops(getDriverJobs(tracked), tracked.planned_waypoints ?? []);
						const coords = resolveDriverMapCoords(tracked);
						if (coords && stops.length > 0) {
							activeRouteStopCount = stops.length;
							activeRouteDriverName = tracked.user?.full_name || `Rider #${tracked.id.slice(0, 6)}`;
							void routeAnimator.renderAndAnimate(coords.lat, coords.lng, stops, { autoPlay: false });
						} else {
							clearActiveRoute();
						}
					} else {
						const { points, legs, stops } = buildRouteForDriver(tracked);
						if (points.length >= 2) {
							activeRoutePoints = points;
							activeRouteLegs = legs;
							activeRouteStopMarkers = stops;
							activeRouteStopCount = stops.length;
							activeRouteDriverName = tracked.user?.full_name || `Rider #${tracked.id.slice(0, 6)}`;
						} else {
							clearActiveRoute();
						}
					}
				} else {
					clearActiveRoute();
				}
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

	let lastCountryKey = '';
	$effect(() => {
		const key = `${country.code}|${country.isGlobalView}`;
		if (key === lastCountryKey) return;
		lastCountryKey = key;
		void loadZoneOverlays();
		void loadFleet(true);
	});

	onMount(() => {
		loadFleet();
		timer = setInterval(tick, REFRESH_MS);
		clockTimer = setInterval(() => (nowMs = Date.now()), 10000);
		document.addEventListener('visibilitychange', onVisibility);

		loadZoneOverlays();
		loadAllZones();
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
			(window as any).__adminPlaceRiderOnMap = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) startPlaceRiderOnMap(d);
			};
			(window as any).__adminChainOrderForRider = (id: string) => {
				const d = drivers.find((x) => x.id === id);
				if (d) openChainOrderForDriver(d);
			};
			(window as any).__adminInspectRider = (id: string) => {
				if (drivers.some((x) => x.id === id)) inspectedDriverId = id;
			};
		}
	});

	onDestroy(() => {
		routeAnimator?.clear();
		routeAnimator = null;
		routeAnimatorLayer = null;
		mapInstance = null;
		if (timer) clearInterval(timer);
		if (clockTimer) clearInterval(clockTimer);
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', onVisibility);
		if (typeof window !== 'undefined') {
			delete (window as any).__adminReleaseDriver;
			delete (window as any).__adminToggleDriverStatus;
			delete (window as any).__adminCallDriver;
			delete (window as any).__adminShowDriverRoute;
			delete (window as any).__adminPlaceRiderOnMap;
			delete (window as any).__adminChainOrderForRider;
			delete (window as any).__adminInspectRider;
		}
	});

	const updatedLabel = $derived.by(() => {
		if (!lastUpdatedMs) return '';
		const s = Math.max(0, Math.floor((nowMs - lastUpdatedMs) / 1000));
		return `Updated ${s < 5 ? 'just now' : `${s}s ago`}`;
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
				variant="outline"
				size="sm"
				href="/admin/zones"
				class="rounded-xl text-xs font-semibold"
				title="Open Visual Zone Studio (Draw polygons & inspect zones)"
			>
				<MapIcon class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
				Zone Studio
			</Button>
			<Button
				variant="outline"
				size="sm"
				href="/admin/dispatch"
				class="rounded-xl text-xs font-semibold"
				title="Open Dispatch Control Center"
			>
				<Bike class="w-3.5 h-3.5 mr-1.5 text-[#5B4DFF]" />
				Dispatch Center
			</Button>
			<Button
				variant={showMap ? 'default' : 'outline'}
				size="sm"
				class="rounded-xl text-xs"
				aria-pressed={showMap}
				onclick={() => (showMap = !showMap)}
			>
				{#if showMap}
					<EyeOff class="w-3.5 h-3.5 mr-1.5" />
					{t('ui_live_map_on')}
				{:else}
					<MapIcon class="w-3.5 h-3.5 mr-1.5" />
					{t('ui_live_map_off')}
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
		<Card class="rounded-2xl border-red-200/80 bg-red-50/30">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs text-red-700 font-medium">{t('busy_on_a_job')}</p>
					<p class="text-2xl font-black text-red-700">{busyCount}</p>
				</div>
				<Bike class="w-7 h-7 text-red-600" />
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
							<span>{t('ui_with_outdated_gps', { p0: staleCount })}</span>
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
			{ id: 'all', label: t('ui_all_2', { p0: drivers.length }) },
			{ id: 'online', label: t('ui_online', { p0: onlineCount }) },
			{ id: 'busy', label: t('ui_busy_2', { p0: busyCount }) },
			{ id: 'offline', label: t('ui_offline', { p0: offlineCount }) }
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

	<!-- Real Leaflet Live Fleet Map (ON by default, toggleable by Admin) -->
	<Card id="live-fleet-map-card" class="rounded-3xl border-slate-200/80 dark:border-slate-800 overflow-hidden shadow-xs">
		{#if showMap}
			<CardContent class="p-3">
				<div class="flex flex-wrap items-center justify-between gap-2 mb-2 px-1">
					<span class="text-xs font-semibold text-slate-600 dark:text-slate-300 flex items-center gap-1.5">
						<MapIcon class="w-3.5 h-3.5 text-[#5B4DFF]" />
						{t('ui_live_fleet_map_active')}
					</span>
					<div class="flex items-center gap-1.5">
						<button
							type="button"
							onclick={() => (showPendingJobs = !showPendingJobs)}
							class="inline-flex h-7 items-center gap-1 rounded-lg px-2.5 text-xs font-bold transition cursor-pointer {showPendingJobs
								? 'bg-amber-500 text-white shadow-2xs'
								: 'border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300'}"
						>
							<Package class="w-3.5 h-3.5" />
							<span>Pending ({unassignedOrders.length})</span>
						</button>
						<Button variant="outline" size="sm" class="h-7 rounded-lg text-xs" onclick={() => (showMap = false)}>
							<EyeOff class="w-3.5 h-3.5 mr-1" />
							{t('ui_turn_off_map')}
						</Button>
					</div>
				</div>
				{#if placingDriver}
					<div class="mb-2.5">
						<PlaceOnMapBanner
							riderName={placingDriver.name}
							currentZoneLabel={placingDriver.currentZoneLabel}
							onCancel={() => (placingDriver = null)}
						/>
					</div>
				{:else if chainingDriver}
					<div class="mb-2.5">
						<ChainModeBanner
							riderName={chainingDriver.user?.full_name || `Rider #${chainingDriver.id.slice(0, 6)}`}
							onDone={() => (chainingRiderId = null)}
						/>
					</div>
				{/if}
				{#if activeRoutePoints.length >= 2 || animatedRouteActive}
					<div class="mb-2.5 flex flex-wrap items-center justify-between gap-2 rounded-2xl bg-indigo-50/90 dark:bg-indigo-950/60 border border-indigo-200 dark:border-indigo-800/80 px-3.5 py-2 text-xs shadow-2xs">
						<div class="flex items-center gap-2 min-w-0">
							<span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-indigo-600 text-white">
								<RouteIcon class="w-3.5 h-3.5" />
							</span>
							<div class="min-w-0">
								<div class="font-bold text-indigo-950 dark:text-indigo-100 truncate">
									Active Route — {activeRouteDriverName}
								</div>
								<div class="text-[11px] text-indigo-700/80 dark:text-indigo-300/80">
									{activeRouteStopCount} stop{activeRouteStopCount === 1 ? '' : 's'} mapped (P = Pickup · D = Dropoff)
								</div>
							</div>
						</div>
						<button
							type="button"
							onclick={clearActiveRoute}
							class="inline-flex items-center gap-1 rounded-lg bg-white dark:bg-slate-900 border border-indigo-200 dark:border-indigo-700 px-2.5 py-1 text-[11px] font-bold text-indigo-700 dark:text-indigo-300 hover:bg-indigo-100 dark:hover:bg-indigo-900/60 transition-colors cursor-pointer"
						>
							<X class="w-3 h-3" />
							{t('ui_clear_route')}
						</button>
					</div>
				{/if}
				{#if selectedUnassignedOrder}
					<div class="mb-2.5 rounded-2xl bg-amber-50/95 dark:bg-amber-950/50 border border-amber-300/80 dark:border-amber-800/80 p-3 text-xs shadow-sm">
						<div class="flex items-start justify-between gap-2 mb-2">
							<div class="min-w-0">
								<div class="flex items-center gap-1.5 font-extrabold text-amber-950 dark:text-amber-100">
									<span class="px-1.5 py-0.5 rounded-md bg-amber-500 text-white text-[10px]">PENDING</span>
									<span>{selectedUnassignedOrder.order_number}</span>
									<span class="font-medium text-amber-700 dark:text-amber-300 truncate">· {selectedUnassignedOrder.merchant_name}</span>
								</div>
								<div class="text-[11px] text-amber-800/90 dark:text-amber-200/80 truncate mt-0.5">
									Dropoff: {selectedUnassignedOrder.delivery_address || selectedUnassignedOrder.customer_name}
								</div>
							</div>
							<button
								type="button"
								onclick={() => (selectedUnassignedOrder = null)}
								class="p-1 rounded-lg hover:bg-amber-200/60 dark:hover:bg-amber-900/60 text-amber-800 dark:text-amber-200 cursor-pointer"
								aria-label="Close assign panel"
							>
								<X class="w-3.5 h-3.5" />
							</button>
						</div>
						<div class="text-[10.5px] font-bold uppercase tracking-wider text-amber-700 dark:text-amber-300 mb-1.5">
							Assign or Chain onto Rider (active riders can stack multiple stops):
						</div>
						<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-1.5 max-h-40 overflow-y-auto pr-0.5">
							{#each candidateRidersForOrder as { driver: cand, distKm } (cand.id)}
								{@const candLoad = cand.active_total ?? cand.active_jobs?.length ?? 0}
								{@const candMax = cand.max_capacity ?? cand.max_concurrent_orders ?? 3}
								<button
									type="button"
									disabled={assigningOrderId === selectedUnassignedOrder.id}
									onclick={() => selectedUnassignedOrder && assignOrChainOrder(selectedUnassignedOrder, cand)}
									class="flex items-center justify-between gap-2 rounded-xl bg-white dark:bg-slate-900 border border-amber-200 dark:border-slate-700 hover:border-indigo-500 px-2.5 py-1.5 text-left transition-all cursor-pointer disabled:opacity-50"
								>
									<div class="min-w-0">
										<div class="font-bold text-slate-900 dark:text-white truncate flex items-center gap-1.5">
											<span class="w-2 h-2 rounded-full shrink-0 {cand.status === 'busy' ? 'bg-amber-500' : cand.status === 'online' ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
											<span class="truncate">{cand.user?.full_name || `Rider #${cand.id.slice(0, 6)}`}</span>
										</div>
										<div class="text-[10px] text-slate-500 dark:text-slate-400">
											{candLoad}/{candMax} orders{distKm !== null ? ` · ~${distKm.toFixed(1)} km` : ''}
										</div>
									</div>
									<span class="shrink-0 px-2 py-0.5 rounded-lg text-[10px] font-bold {candLoad > 0 ? 'bg-indigo-600 text-white' : 'bg-emerald-600 text-white'}">
										{candLoad > 0 ? 'Chain +1' : 'Assign'}
									</span>
								</button>
							{/each}
						</div>
					</div>
				{/if}
				<LeafletMap
					center={[
						Number((country.current as { default_lat?: number } | null)?.default_lat) || 23.7771,
						Number((country.current as { default_lng?: number } | null)?.default_lng) || 90.3994
					]}
					zoom={12}
					live={true}
					markers={mapMarkers}
					polygons={zonePolygons}
					polyline={activeRoutePoints}
					routeLegs={activeRouteLegs}
					animatedRoute={true}
					height="h-[460px]"
					fitBounds={!placingDriver && !chainingRiderId && mapMarkers.length > 1}
					crosshairMode={placingDriver !== null || chainingRiderId !== null}
					onMapClick={handleMapClickForPlacement}
					onMarkerClick={handleMapMarkerClick}
					onMarkerDragEnd={handleMarkerDragEnd}
					onMapReady={({ L, map }) => {
						mapInstance = map;
						routeAnimatorLayer = L.layerGroup().addTo(map);
						routeAnimator = createRouteAnimator(L, map, routeAnimatorLayer);
					}}
				/>
				<div class="mt-2.5 px-1 flex flex-wrap items-center justify-between gap-2 text-[11px] text-slate-500">
					<div class="flex flex-wrap items-center gap-3">
						<span class="inline-flex items-center gap-1.5 font-semibold"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.free.dotClass}"></span>Free / Online</span>
						<span class="inline-flex items-center gap-1.5 font-semibold"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.engaged.dotClass}"></span>Engaged / Busy</span>
						<span class="inline-flex items-center gap-1.5 font-semibold"><span class="w-2.5 h-2.5 rounded-full {RIDER_STATUS_META.offline.dotClass}"></span>Signed Off / Offline</span>
						{#if unassignedOrders.length > 0}
							<span class="inline-flex items-center gap-1.5 font-semibold text-amber-600 dark:text-amber-400">
								<span class="w-2.5 h-2.5 rounded-full bg-amber-500 animate-pulse"></span>
								{unassignedOrders.length} Pending Order{unassignedOrders.length === 1 ? '' : 's'} (click pin to Assign / Chain)
							</span>
						{/if}
					</div>
					<span class="text-[10px] text-slate-400">Drag any rider pin anywhere (in-zone or out-of-zone) to pinpoint standby location.</span>
				</div>
			</CardContent>
		{:else}
			<CardContent class="py-6 px-5 flex flex-col sm:flex-row items-center justify-between gap-4 bg-slate-50/70 dark:bg-slate-900/60">
				<div class="flex items-center gap-3">
					<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-200/70 text-slate-500 dark:bg-slate-800 dark:text-slate-400">
						<EyeOff class="w-5 h-5" />
					</div>
					<div>
						<p class="text-sm font-bold text-slate-900 dark:text-white">
							{t('ui_live_fleet_map_is_currently_off')}
						</p>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{t('ui_turn_on_the_map_whenever_you_want_to_view_')}
						</p>
					</div>
				</div>
				<Button size="sm" class="rounded-xl bg-[#5B4DFF] text-white hover:bg-[#4b3df0] text-xs shrink-0" onclick={() => (showMap = true)}>
					<MapIcon class="w-3.5 h-3.5 mr-1.5" />
					{t('ui_turn_on_live_map')}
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
							{@const activeCount = getDriverActiveTotal(d)}
							{@const maxCap = getDriverMaxCapacity(d)}
							{@const liveStatus = resolveDriverStatus(d)}
							{@const statusMeta = RIDER_STATUS_META[liveStatus]}
							{@const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)]}
							{@const returningHome = isRiderReturningHome(d)}
							{@const etaFree = formatEtaFreeLabel(d.eta_free_at, nowMs)}
							<Table.TableRow>
								<Table.TableCell>
									<div class="flex items-center gap-1.5 flex-wrap">
										<span class="w-2 h-2 rounded-full shrink-0 {statusMeta.dotClass}"></span>
										<a
											href="/admin/riders/{d.id}"
											class="font-bold text-xs text-slate-900 dark:text-white hover:text-[#5B4DFF] dark:hover:text-violet-300 hover:underline transition-colors"
										>
											{d.user?.full_name || (t('ui_rider', { p0: d.id.slice(0, 6) }))}
										</a>
										<span class="px-1.5 py-0.5 rounded-md border text-[9px] font-bold {fleetMeta.badgeClass}">{fleetMeta.shortLabel}</span>
									</div>
									<div class="text-[11px] text-slate-500 mt-0.5 flex items-center gap-1.5 flex-wrap">
										{#if d.user?.phone}
											<a href="tel:{d.user.phone}" class="hover:underline">{d.user.phone}</a>
										{:else}-{/if}
										{#if returningHome}
											<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-full border text-[9px] font-bold bg-indigo-50 text-indigo-700 border-indigo-200">
												<CornerDownLeft class="w-2.5 h-2.5" />
												Returning Home
											</span>
										{/if}
									</div>
								</Table.TableCell>
								<Table.TableCell class="text-xs">
									<div class="flex items-center gap-1 flex-wrap">
										<span class="capitalize font-semibold">{d.vehicle_type || 'bike'}</span>
										{#if d.vehicle_number}
											<span class="text-slate-400">({d.vehicle_number})</span>
										{/if}
									</div>
									{#if typeof d.max_weight_kg === 'number' && d.max_weight_kg > 0}
										<div class="text-[10px] text-slate-500 inline-flex items-center gap-0.5 mt-0.5">
											<Weight class="w-3 h-3" />
											<span>Max {d.max_weight_kg}kg</span>
										</div>
									{/if}
								</Table.TableCell>
								<Table.TableCell>
									<div class="flex flex-col items-start gap-1">
										<Badge class="border {statusMeta.badgeClass}">
											{statusMeta.shortLabel}
										</Badge>
										{#if etaFree && liveStatus === 'engaged'}
											<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md border text-[10px] font-bold bg-emerald-50 text-emerald-700 border-emerald-200">
												<Clock class="w-2.5 h-2.5" />
												{etaFree}
											</span>
										{/if}
									</div>
								</Table.TableCell>
								<Table.TableCell>
									<div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-mono font-bold {activeCount > 0 ? 'bg-red-50 text-red-700 border border-red-200' : 'bg-emerald-50 text-emerald-700 border border-emerald-200'}">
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
									<div class="flex items-center justify-end gap-1.5 flex-wrap">
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold cursor-pointer shadow-2xs {inspectedDriverId === d.id
												? 'border-indigo-600 bg-indigo-600 text-white hover:bg-indigo-700'
												: 'border-indigo-200 text-indigo-700 bg-indigo-50/40 hover:bg-indigo-100 dark:border-indigo-800 dark:bg-indigo-950/40 dark:text-indigo-300'}"
											onclick={() => (inspectedDriverId = d.id)}
											title="Inspect working zones, bag capacity & live cargo manifest"
										>
											<PackageCheck class="w-3.5 h-3.5 mr-1" />
											Inspect
										</Button>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold cursor-pointer shadow-2xs {placingDriver?.id === d.id
												? 'border-emerald-600 bg-emerald-600 text-white hover:bg-emerald-700'
												: 'border-slate-200 text-slate-700 hover:border-emerald-400 hover:bg-emerald-50 hover:text-emerald-700 dark:border-slate-700 dark:text-slate-200'}"
											onclick={() => startPlaceRiderOnMap(d)}
											title="Click anywhere on the map to pin this rider (in-zone or out-of-zone)"
										>
											<Crosshair class="w-3.5 h-3.5 mr-1" />
											{placingDriver?.id === d.id ? 'Click Map...' : 'Place on Map'}
										</Button>
										<Button
											variant="outline"
											size="sm"
											class="h-8 px-2.5 rounded-xl text-xs font-bold border-indigo-300 text-indigo-700 bg-indigo-50/60 hover:bg-indigo-100 hover:border-indigo-400 dark:border-indigo-700 dark:bg-indigo-950/50 dark:text-indigo-300 cursor-pointer shadow-2xs"
											onclick={() => openChainOrderForDriver(d)}
											title="Assign or chain an unassigned order onto this rider's route"
										>
											<PackagePlus class="w-3.5 h-3.5 mr-1" />
											{activeCount > 0 ? '+ Chain Order' : '+ Assign Order'}
										</Button>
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
											title={t('ui_delete_rider')}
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

<RiderInspectorDrawer
	open={inspectedRider !== null}
	rider={inspectedRider}
	{allZones}
	placingRiderId={placingDriver?.id ?? null}
	{chainingRiderId}
	onClose={() => (inspectedDriverId = null)}
	onChainOrder={(r) => {
		const d = drivers.find((x) => x.id === r.id);
		if (d) openChainOrderForDriver(d);
	}}
	onToggleChainOnMap={(r) => toggleChainOnMap(r.id)}
	onPlayRoute={(r) => {
		const d = drivers.find((x) => x.id === r.id);
		if (d) {
			void playAnimatedRouteForDriver(d, true);
			if (typeof window !== 'undefined') {
				document.getElementById('live-fleet-map-card')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
			}
		}
	}}
	onPlaceOnMap={(r) => {
		const d = drivers.find((x) => x.id === r.id);
		if (d) startPlaceRiderOnMap(d);
	}}
	onCenterRider={(r) => {
		const d = drivers.find((x) => x.id === r.id);
		if (d) {
			showMap = true;
			void playAnimatedRouteForDriver(d, false);
			if (typeof window !== 'undefined') {
				document.getElementById('live-fleet-map-card')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
			}
		}
	}}
	onCenterPoint={(lat, lng) => {
		showMap = true;
		mapInstance?.flyTo?.([lat, lng], 16, { duration: 0.65 });
	}}
	onRefresh={async () => {
		await loadFleet(true);
	}}
	onUpdated={async () => {
		await loadFleet(true);
	}}
/>

<RiderOrderChainPopover
	open={chainOrderRider !== null}
	rider={chainOrderRider}
	onClose={() => (chainOrderRider = null)}
	onAssigned={async (riderId) => {
		showMap = true;
		activeRouteDriverId = riderId;
		await loadFleet(true);
		const refreshed = drivers.find((x) => x.id === riderId);
		if (refreshed) {
			void playAnimatedRouteForDriver(refreshed, true);
			if (chainOrderRider?.id === riderId) {
				openChainOrderForDriver(refreshed);
			}
		}
	}}
/>

<style>
	:global(.kazi-fleet-popup) {
		font-size: 12px;
		min-width: 268px;
		max-width: 316px;
		color: #0f172a;
		line-height: 1.35;
	}
	:global(.dark .kazi-fleet-popup) {
		color: #f1f5f9;
	}
	:global(.kfp-header) {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-bottom: 8px;
		padding-right: 16px;
	}
	:global(.kfp-avatar) {
		width: 42px;
		height: 42px;
		border-radius: 9999px;
		overflow: hidden;
		flex-shrink: 0;
		border: 2px solid #e2e8f0;
		background: #eef2ff;
		position: relative;
	}
	:global(.dark .kfp-avatar) {
		border-color: #334155;
		background: #1e293b;
	}
	:global(.kfp-avatar-img) {
		width: 100%;
		height: 100%;
		object-fit: cover;
		display: block;
	}
	:global(.kfp-avatar-fallback) {
		width: 100%;
		height: 100%;
		display: flex;
		align-items: center;
		justify-content: center;
		font-weight: 800;
		font-size: 13px;
		color: #4f46e5;
	}
	:global(.dark .kfp-avatar-fallback) {
		color: #a5b4fc;
	}
	:global(.kfp-identity) {
		min-width: 0;
		flex: 1;
	}
	:global(.kfp-name-row) {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 6px;
	}
	:global(.kfp-name) {
		font-weight: 800;
		font-size: 13px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	:global(.kfp-sub) {
		font-size: 11px;
		color: #64748b;
		text-transform: capitalize;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		margin-top: 1px;
	}
	:global(.dark .kfp-sub) {
		color: #94a3b8;
	}
	:global(.kfp-rating) {
		display: flex;
		align-items: center;
		gap: 4px;
		flex-wrap: wrap;
		font-size: 11px;
		color: #475569;
		margin-top: 2px;
	}
	:global(.dark .kfp-rating) {
		color: #cbd5e1;
	}
	:global(.kfp-pills) {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		margin-bottom: 8px;
	}
	:global(.kfp-pill) {
		font-size: 10px;
		padding: 1px 7px;
		border-radius: 999px;
		font-weight: 700;
		border: 1px solid transparent;
		white-space: nowrap;
	}
	:global(.kfp-pill-free) {
		background: #dcfce7;
		color: #15803d;
		border-color: #bbf7d0;
	}
	:global(.dark .kfp-pill-free) {
		background: rgba(16, 185, 129, 0.18);
		color: #6ee7b7;
		border-color: rgba(16, 185, 129, 0.35);
	}
	:global(.kfp-pill-engaged) {
		background: #fee2e2;
		color: #b91c1c;
		border-color: #fecaca;
	}
	:global(.dark .kfp-pill-engaged) {
		background: rgba(239, 68, 68, 0.2);
		color: #fca5a5;
		border-color: rgba(239, 68, 68, 0.35);
	}
	:global(.kfp-pill-offline) {
		background: #f1f5f9;
		color: #475569;
		border-color: #cbd5e1;
	}
	:global(.dark .kfp-pill-offline) {
		background: #1e293b;
		color: #94a3b8;
		border-color: #334155;
	}
	:global(.kfp-pill-neutral) {
		background: #f1f5f9;
		color: #334155;
		border-color: #cbd5e1;
	}
	:global(.dark .kfp-pill-neutral) {
		background: #1e293b;
		color: #cbd5e1;
		border-color: #334155;
	}
	:global(.kfp-pill-indigo) {
		background: #eef2ff;
		color: #4338ca;
		border-color: #c7d2fe;
	}
	:global(.dark .kfp-pill-indigo) {
		background: rgba(99, 102, 241, 0.2);
		color: #a5b4fc;
		border-color: rgba(99, 102, 241, 0.35);
	}
	:global(.kfp-pill-emerald) {
		background: #ecfdf5;
		color: #047857;
		border-color: #a7f3d0;
	}
	:global(.dark .kfp-pill-emerald) {
		background: rgba(16, 185, 129, 0.2);
		color: #6ee7b7;
		border-color: rgba(16, 185, 129, 0.35);
	}
	:global(.kfp-jobs) {
		border-top: 1px solid #e2e8f0;
		padding-top: 7px;
		margin-bottom: 6px;
	}
	:global(.dark .kfp-jobs) {
		border-top-color: #1e293b;
	}
	:global(.kfp-jobs-title) {
		font-size: 10px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: #64748b;
		margin-bottom: 5px;
	}
	:global(.dark .kfp-jobs-title) {
		color: #94a3b8;
	}
	:global(.kfp-jobs-list) {
		display: flex;
		flex-direction: column;
		gap: 4px;
		max-height: 132px;
		overflow-y: auto;
	}
	:global(.kfp-job-row) {
		display: block;
		text-decoration: none !important;
		background: #f8fafc;
		border: 1px solid #e2e8f0;
		border-radius: 8px;
		padding: 5px 7px;
		color: inherit !important;
		transition: background 120ms ease, border-color 120ms ease;
	}
	:global(.kfp-job-row:hover) {
		background: #eef2ff;
		border-color: #c7d2fe;
	}
	:global(.dark .kfp-job-row) {
		background: #1e293b;
		border-color: #334155;
	}
	:global(.dark .kfp-job-row:hover) {
		background: #273549;
		border-color: #4f46e5;
	}
	:global(.kfp-job-top) {
		display: flex;
		align-items: center;
		gap: 5px;
		font-size: 10px;
	}
	:global(.kfp-job-kind) {
		font-weight: 800;
		padding: 0 5px;
		border-radius: 4px;
		background: #e0e7ff;
		color: #3730a3;
	}
	:global(.dark .kfp-job-kind) {
		background: rgba(99, 102, 241, 0.25);
		color: #c7d2fe;
	}
	:global(.kfp-job-ref) {
		font-weight: 800;
		color: #0f172a;
	}
	:global(.dark .kfp-job-ref) {
		color: #f8fafc;
	}
	:global(.kfp-job-status) {
		margin-left: auto;
		text-transform: capitalize;
		font-weight: 700;
		color: #059669;
	}
	:global(.dark .kfp-job-status) {
		color: #34d399;
	}
	:global(.kfp-job-route) {
		font-size: 10.5px;
		color: #475569;
		margin-top: 2px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	:global(.dark .kfp-job-route) {
		color: #94a3b8;
	}
	:global(.kfp-jobs-more) {
		font-size: 10px;
		color: #64748b;
		text-align: center;
		padding-top: 2px;
	}
	:global(.kfp-empty-jobs) {
		font-size: 11px;
		color: #64748b;
		background: #f8fafc;
		border: 1px dashed #cbd5e1;
		border-radius: 8px;
		padding: 5px 8px;
		margin-bottom: 6px;
		text-align: center;
	}
	:global(.dark .kfp-empty-jobs) {
		color: #94a3b8;
		background: #1e293b;
		border-color: #334155;
	}
	:global(.kfp-gps) {
		font-size: 10px;
		color: #64748b;
		margin-bottom: 8px;
	}
	:global(.dark .kfp-gps) {
		color: #94a3b8;
	}
	:global(.kfp-gps-stale) {
		color: #d97706 !important;
		font-weight: 700;
	}
	:global(.kfp-actions-primary) {
		display: flex;
		gap: 5px;
		padding-top: 7px;
		border-top: 1px solid #e2e8f0;
	}
	:global(.dark .kfp-actions-primary) {
		border-top-color: #1e293b;
	}
	:global(.kfp-actions-secondary) {
		display: grid;
		grid-template-columns: 1fr 1fr 1.25fr;
		gap: 5px;
		margin-top: 5px;
	}
	:global(.kfp-btn) {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 4px;
		border-radius: 8px;
		padding: 6px 8px;
		font-size: 11px;
		font-weight: 700;
		cursor: pointer;
		border: 1px solid transparent;
		text-decoration: none !important;
		white-space: nowrap;
		transition: opacity 120ms ease, filter 120ms ease;
	}
	:global(.kfp-btn:hover:not(:disabled)) {
		filter: brightness(0.95);
	}
	:global(.kfp-btn:disabled) {
		opacity: 0.45;
		cursor: not-allowed;
	}
	:global(.kfp-btn-call) {
		flex: 1;
		background: #00eb79;
		color: #04110d !important;
		font-weight: 800;
	}
	:global(.kfp-btn-tel) {
		background: #f1f5f9;
		color: #0f172a !important;
		border-color: #cbd5e1;
		padding: 6px 9px;
	}
	:global(.dark .kfp-btn-tel) {
		background: #1e293b;
		color: #f8fafc !important;
		border-color: #334155;
	}
	:global(.kfp-btn-route) {
		flex: 1;
		background: #4f46e5;
		color: #ffffff !important;
	}
	:global(.kfp-btn-route-active) {
		flex: 1;
		background: #dc2626;
		color: #ffffff !important;
	}
	:global(.kfp-btn-release) {
		background: #10b981;
		color: #ffffff !important;
	}
	:global(.kfp-btn-muted) {
		background: #f8fafc;
		color: #334155 !important;
		border-color: #cbd5e1;
	}
	:global(.dark .kfp-btn-muted) {
		background: #1e293b;
		color: #e2e8f0 !important;
		border-color: #334155;
	}
	:global(.kfp-btn-profile) {
		background: #eef2ff;
		color: #4f46e5 !important;
		border-color: #c7d2fe;
	}
	:global(.dark .kfp-btn-profile) {
		background: rgba(99, 102, 241, 0.22);
		color: #c7d2fe !important;
		border-color: rgba(99, 102, 241, 0.4);
	}
	:global(.kfp-stop-tag) {
		display: inline-block;
		font-size: 10px;
		font-weight: 800;
		padding: 1px 7px;
		border-radius: 999px;
		margin-bottom: 4px;
	}
	:global(.kfp-stop-pickup) {
		background: #e0e7ff;
		color: #3730a3;
	}
	:global(.dark .kfp-stop-pickup) {
		background: rgba(99, 102, 241, 0.25);
		color: #c7d2fe;
	}
	:global(.kfp-stop-drop) {
		background: #d1fae5;
		color: #065f46;
	}
	:global(.dark .kfp-stop-drop) {
		background: rgba(16, 185, 129, 0.25);
		color: #6ee7b7;
	}
	:global(.kfp-stop-ref) {
		font-weight: 800;
		font-size: 12px;
	}
	:global(.kfp-stop-addr) {
		font-size: 11px;
		color: #64748b;
		margin: 2px 0 6px;
	}
	:global(.dark .kfp-stop-addr) {
		color: #94a3b8;
	}
	:global(.kfp-link-inline) {
		font-size: 11px;
		font-weight: 800;
		color: #4f46e5 !important;
		text-decoration: none;
	}
	:global(.dark .kfp-link-inline) {
		color: #a5b4fc !important;
	}
	:global(.kazi-route-stop-pin),
	:global(.kazi-route-anim-bike) {
		background: none !important;
		border: none !important;
	}
	:global(.kazi-route-flow) {
		animation: kazi-dash-flow 0.9s linear infinite;
	}
	@keyframes -global-kazi-target-ping {
		0% { transform: scale(0.75); opacity: 0.95; }
		100% { transform: scale(2.1); opacity: 0; }
	}
	@keyframes -global-kazi-dash-flow {
		to { stroke-dashoffset: -32; }
	}
</style>
