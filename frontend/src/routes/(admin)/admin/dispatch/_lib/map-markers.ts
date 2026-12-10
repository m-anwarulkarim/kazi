import { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
import {
	FLEET_TYPE_META,
	RIDER_STATUS_META,
	STALE_GPS_SEC,
	formatEtaFreeLabel,
	isRiderReturningHome,
	normalizeFleetType,
	resolveRiderLiveStatus
} from '$lib/components/map/rider-status';
import { i18n, t} from '$lib/i18n/index.svelte.js';
import type { DispatchDriver } from './types';
import { driverWorkload, escapeHtml, formatDigits, isOrderTerminal, isParcelTerminal, isRideTerminal, toValidCoord } from './helpers';
import { driverStatusText } from './booking';
const driverStatusLabel = (s?: string) => driverStatusText(s, i18n.isBangla);

/** A rider location older than this is treated as stale/offline and flagged "last seen ...". */
export const STALE_LOCATION_SEC = STALE_GPS_SEC;

export interface MapMarkerOptions {
	/** Hide offline riders (default false here; FleetMapPanel applies its own default-on toggle by filtering ids starting with "driver-off-"). */
	hideOffline?: boolean;
	/** Reference time for age computation when only last_location_update is known. */
	nowMs?: number;
}

type DriverLike = DispatchDriver & { last_location_update?: string | null; location_age_sec?: number | null };

/** Seconds since the driver's last GPS fix, or null when unknown. */
export function driverLocationAgeSec(d: DriverLike, nowMs = Date.now()): number | null {
	if (typeof d.location_age_sec === 'number' && Number.isFinite(d.location_age_sec)) return Math.max(0, d.location_age_sec);
	if (d.last_location_update) {
		const ts = Date.parse(d.last_location_update);
		if (Number.isFinite(ts)) return Math.max(0, Math.floor((nowMs - ts) / 1000));
	}
	return null;
}

export function isLocationStale(ageSec: number | null): boolean {
	return ageSec === null || ageSec > STALE_LOCATION_SEC;
}

export function formatLocationAge(ageSec: number | null): string {
	const bn = i18n.isBangla;
	if (ageSec === null) return t('unknown');
	if (ageSec < 60) return t('just_now');
	const m = Math.floor(ageSec / 60);
	if (m < 60) return `${m} min ago`;
	const h = Math.floor(m / 60);
	if (h < 24) return `${h} h ago`;
	const d = Math.floor(h / 24);
	return `${d} d ago`;
}

function statusLabel(status?: string): string {
	const map: Record<string, string> = {
		pending: 'Pending',
		confirmed: 'Confirmed',
		preparing: 'Preparing',
		ready: 'Ready',
		picked_up: 'Picked up',
		on_the_way: 'On the way',
		delivered: 'Delivered',
		requested: 'Requested',
		accepted: 'Accepted',
		driver_arriving: 'Rider arriving',
		in_progress: 'In progress',
		placed: 'Placed',
		rider_assigned: 'Rider assigned',
		in_transit: 'In transit'
	};
	const e = map[(status || '').toLowerCase()];
	return e ?? escapeHtml(status ?? '');
}

const AWAITING = '#6366F1';

function awaitingRow(awaiting: boolean): string {
	return awaiting
		? `<div style="color:#4F46E5;font-weight:800;">${t('awaiting_rider')}</div>`
		: '';
}

export function buildMapMarkers(drivers: DispatchDriver[], orders: any[], rides: any[], parcels: any[], opts: MapMarkerOptions = {}): MapMarker[] {
	const bn = i18n.isBangla;
	const hideOffline = opts.hideOffline ?? false;
	const nowMs = opts.nowMs ?? Date.now();
	const list: MapMarker[] = [];

	// 1. Riders with valid GPS
	for (const d of drivers as DriverLike[]) {
		const liveStatus = resolveRiderLiveStatus(d, nowMs);
		const offline = liveStatus === 'offline';
		if (offline && hideOffline) continue;
		const coord = toValidCoord(d.lat, d.lng);
		if (!coord) continue;
		const age = driverLocationAgeSec(d, nowMs);
		const stale = isLocationStale(age);
		const statusMeta = RIDER_STATUS_META[liveStatus];
		const fleetMeta = FLEET_TYPE_META[normalizeFleetType(d.fleet_type)];
		const returningHome = isRiderReturningHome(d);
		const etaFree = formatEtaFreeLabel(d.eta_free_at, nowMs);
		const color = statusMeta.hex;
		const load = driverWorkload(d);
		const maxCap = d.max_capacity ?? 3;
		const weightBadge =
			typeof d.max_weight_kg === 'number' && d.max_weight_kg > 0
				? ` · ${escapeHtml(d.max_weight_kg)}kg`
				: '';
		const phoneHtml = d.phone
			? `<div style="margin-top:4px;"><a href="tel:${escapeHtml(d.phone)}" style="color:#5B4DFF;font-weight:700;text-decoration:underline;">Tel: ${escapeHtml(d.phone)}</a></div>`
			: '';
		const plate = d.vehicle_number ? ` · ${escapeHtml(d.vehicle_number)}` : '';
		const seen = stale
			? `<div style="color:#B45309;font-weight:700;">${t('last_seen')}: ${escapeHtml(formatLocationAge(age))}</div>`
			: `<div style="color:#059669;">${t('location')}: ${escapeHtml(formatLocationAge(age))}</div>`;
		const smartBadges = [
			`<span style="font-size:10px;padding:1px 6px;border-radius:999px;background:#F1F5F9;color:#334155;border:1px solid #CBD5E1;font-weight:700;">${escapeHtml(fleetMeta.shortLabel)}</span>`,
			returningHome
				? `<span style="font-size:10px;padding:1px 6px;border-radius:999px;background:#EEF2FF;color:#4338CA;border:1px solid #C7D2FE;font-weight:700;">Returning Home</span>`
				: '',
			etaFree && liveStatus === 'engaged'
				? `<span style="font-size:10px;padding:1px 6px;border-radius:999px;background:#ECFDF5;color:#047857;border:1px solid #A7F3D0;font-weight:700;">${escapeHtml(etaFree)}</span>`
				: ''
		]
			.filter(Boolean)
			.join(' ');
		list.push({
			id: `driver-${offline ? 'off-' : ''}${d.id}`,
			lat: coord[0],
			lng: coord[1],
			kind: 'rider',
			color,
			ringColor: fleetMeta.ringHex,
			label: escapeHtml(d.full_name),
			popup: `<div style="font-size:12px;line-height:1.45;min-width:190px;">
				<div style="font-weight:800;color:#0f172a;display:flex;align-items:center;justify-content:space-between;gap:6px;">
					<span>${escapeHtml(d.full_name)}</span>
					<span style="font-size:10px;padding:1px 6px;border-radius:999px;background:${liveStatus === 'engaged' ? '#FEE2E2' : liveStatus === 'free' ? '#DCFCE7' : '#F1F5F9'};color:${liveStatus === 'engaged' ? '#B91C1C' : liveStatus === 'free' ? '#15803D' : '#475569'};">${escapeHtml(statusMeta.shortLabel)}</span>
				</div>
				<div style="margin-top:4px;display:flex;flex-wrap:wrap;gap:4px;">${smartBadges}</div>
				<div style="color:#475569;margin-top:4px;">${t('comm_col_status')}: <b>${escapeHtml(driverStatusLabel(d.status))}</b></div>
				${seen}
				<div style="color:#475569;">${t('vehicle_49')}: ${escapeHtml(d.vehicle_type)}${plate}${weightBadge}</div>
				<div style="color:#475569;">${t('active_tasks')}: <b>${escapeHtml(formatDigits(load))}/${escapeHtml(formatDigits(maxCap))}</b> (${t('admin_nav_orders')}: ${escapeHtml(formatDigits(d.active_orders ?? 0))}, ${t('rides')}: ${escapeHtml(formatDigits(d.active_rides ?? 0))}, ${t('parcels_38')}: ${escapeHtml(formatDigits(d.active_parcels ?? 0))})</div>
				${phoneHtml}
			</div>`
		});
	}

	// 2. Active orders
	for (const o of orders) {
		if (isOrderTerminal(o)) continue;
		const awaiting = o.awaiting_rider === true;
		const pickupCoord = toValidCoord(o.merchant_lat ?? o.pickup_lat, o.merchant_lng ?? o.pickup_lng);
		if (pickupCoord) {
			list.push({
				id: `order-p-${o.id}`,
				lat: pickupCoord[0],
				lng: pickupCoord[1],
				kind: 'restaurant',
				...(awaiting ? { color: AWAITING, pulse: true } : {}),
				label: `#${escapeHtml(o.order_number)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#5B4DFF;">${t('ref_col_order')} #${escapeHtml(o.order_number)} (${t('otype_pickup')})</div>
					<div>${t('comm_type_merchant')}: <b>${escapeHtml(o.merchant_name)}</b></div>
					<div>${t('comm_col_status')}: ${statusLabel(o.status)}</div>
					${awaitingRow(awaiting)}
				</div>`
			});
		}
		const dropCoord = toValidCoord(o.delivery_lat ?? o.dropoff_lat, o.delivery_lng ?? o.dropoff_lng);
		if (dropCoord) {
			list.push({
				id: `order-d-${o.id}`,
				lat: dropCoord[0],
				lng: dropCoord[1],
				kind: 'customer',
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#059669;">${t('ref_col_order')} #${escapeHtml(o.order_number)} (${t('co_step_delivery')})</div>
					<div>${t('ref_col_customer')}: <b>${escapeHtml(o.customer_name)}</b></div>
					<div>${escapeHtml(o.delivery_address)}</div>
				</div>`
			});
		}
	}

	// 3. Active rides
	for (const r of rides) {
		if (isRideTerminal(r)) continue;
		const awaiting = r.awaiting_rider === true;
		const pickupCoord = toValidCoord(r.pickup_lat, r.pickup_lng);
		if (pickupCoord) {
			list.push({
				id: `ride-p-${r.id}`,
				lat: pickupCoord[0],
				lng: pickupCoord[1],
				kind: 'restaurant',
				color: awaiting ? AWAITING : '#6366F1',
				pulse: awaiting,
				label: `${t('ride')} · ${escapeHtml(r.passenger_name)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#4F46E5;">${t('passenger_ride_pickup')}</div>
					<div>${t('passenger')}: <b>${escapeHtml(r.passenger_name)}</b></div>
					<div>${t('comm_col_status')}: ${statusLabel(r.status)}</div>
					<div>${escapeHtml(r.pickup_address)}</div>
					${awaitingRow(awaiting)}
				</div>`
			});
		}
		const dropCoord = toValidCoord(r.dropoff_lat, r.dropoff_lng);
		if (dropCoord) {
			list.push({
				id: `ride-d-${r.id}`,
				lat: dropCoord[0],
				lng: dropCoord[1],
				kind: 'customer',
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#059669;">${t('ride_destination')}</div>
					<div>${escapeHtml(r.dropoff_address)}</div>
				</div>`
			});
		}
	}

	// 4. Active parcels
	for (const p of parcels) {
		if (isParcelTerminal(p)) continue;
		const awaiting = p.awaiting_rider === true;
		const pickupCoord = toValidCoord(p.pickup_lat, p.pickup_lng);
		if (pickupCoord) {
			list.push({
				id: `parcel-p-${p.id}`,
				lat: pickupCoord[0],
				lng: pickupCoord[1],
				kind: 'restaurant',
				color: awaiting ? AWAITING : '#EC4899',
				pulse: awaiting,
				label: `#${escapeHtml(p.tracking_code)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#DB2777;">${t('parcel')} #${escapeHtml(p.tracking_code)} (${t('otype_pickup')})</div>
					<div>${t('sender_29')}: <b>${escapeHtml(p.sender_name)}</b></div>
					<div>${t('comm_col_status')}: ${statusLabel(p.status)}</div>
					<div>${escapeHtml(p.pickup_address)}</div>
					${awaitingRow(awaiting)}
				</div>`
			});
		}
		const dropCoord = toValidCoord(p.dropoff_lat, p.dropoff_lng);
		if (dropCoord) {
			list.push({
				id: `parcel-d-${p.id}`,
				lat: dropCoord[0],
				lng: dropCoord[1],
				kind: 'customer',
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#059669;">${t('parcel')} #${escapeHtml(p.tracking_code)} (${t('dropoff_155')})</div>
					<div>${t('receiver_15')}: <b>${escapeHtml(p.receiver_name)}</b></div>
					<div>${escapeHtml(p.dropoff_address)}</div>
				</div>`
			});
		}
	}

	return list;
}
