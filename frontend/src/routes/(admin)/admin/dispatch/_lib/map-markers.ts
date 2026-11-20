import { type MapMarker } from '$lib/components/map/leaflet-map.svelte';
import { i18n } from '$lib/i18n/index.svelte.js';
import type { DispatchDriver } from './types';
import { driverWorkload, escapeHtml, formatDigits, isOrderTerminal, isParcelTerminal, isRideTerminal, toValidCoord } from './helpers';
import { driverStatusText } from './booking';
const driverStatusLabel = (s?: string) => driverStatusText(s, i18n.isBangla);

/** A rider location older than this is drawn faded and flagged "last seen ...". */
export const STALE_LOCATION_SEC = 5 * 60;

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
	if (ageSec === null) return bn ? 'অজানা' : 'unknown';
	if (ageSec < 60) return bn ? 'এইমাত্র' : 'just now';
	const m = Math.floor(ageSec / 60);
	if (m < 60) return bn ? `${formatDigits(m)} মিনিট আগে` : `${m} min ago`;
	const h = Math.floor(m / 60);
	if (h < 24) return bn ? `${formatDigits(h)} ঘণ্টা আগে` : `${h} h ago`;
	const d = Math.floor(h / 24);
	return bn ? `${formatDigits(d)} দিন আগে` : `${d} d ago`;
}

function statusLabel(status?: string): string {
	const bn = i18n.isBangla;
	const map: Record<string, [string, string]> = {
		pending: ['Pending', 'পেন্ডিং'],
		confirmed: ['Confirmed', 'কনফার্মড'],
		preparing: ['Preparing', 'প্রস্তুত হচ্ছে'],
		ready: ['Ready', 'প্রস্তুত'],
		picked_up: ['Picked up', 'পিকআপ হয়েছে'],
		on_the_way: ['On the way', 'পথে'],
		delivered: ['Delivered', 'ডেলিভারড'],
		requested: ['Requested', 'অনুরোধ'],
		accepted: ['Accepted', 'গৃহীত'],
		driver_arriving: ['Rider arriving', 'রাইডার আসছে'],
		in_progress: ['In progress', 'চলমান'],
		placed: ['Placed', 'প্লেসড'],
		rider_assigned: ['Rider assigned', 'রাইডার অ্যাসাইনড'],
		in_transit: ['In transit', 'ট্রানজিটে']
	};
	const e = map[(status || '').toLowerCase()];
	return e ? (bn ? e[1] : e[0]) : escapeHtml(status ?? '');
}

const AWAITING = '#EF4444';

function awaitingRow(awaiting: boolean): string {
	return awaiting
		? `<div style="color:#DC2626;font-weight:800;">${i18n.isBangla ? '⚠ রাইডার দরকার' : '⚠ Awaiting rider'}</div>`
		: '';
}

export function buildMapMarkers(drivers: DispatchDriver[], orders: any[], rides: any[], parcels: any[], opts: MapMarkerOptions = {}): MapMarker[] {
	const bn = i18n.isBangla;
	const hideOffline = opts.hideOffline ?? false;
	const nowMs = opts.nowMs ?? Date.now();
	const list: MapMarker[] = [];

	// 1. Riders with valid GPS
	for (const d of drivers as DriverLike[]) {
		const st = (d.status || '').toLowerCase();
		const offline = st !== 'online' && st !== 'busy';
		if (offline && hideOffline) continue;
		const coord = toValidCoord(d.lat, d.lng);
		if (!coord) continue;
		const age = driverLocationAgeSec(d, nowMs);
		const stale = isLocationStale(age);
		const base = st === 'online' ? '#10B981' : st === 'busy' ? '#F59E0B' : '#94A3B8';
		const color = stale ? `${base}66` : base;
		const load = driverWorkload(d);
		const phoneHtml = d.phone
			? `<div style="margin-top:4px;"><a href="tel:${escapeHtml(d.phone)}" style="color:#5B4DFF;font-weight:700;text-decoration:underline;">📞 ${escapeHtml(d.phone)}</a></div>`
			: '';
		const plate = d.vehicle_number ? ` · ${escapeHtml(d.vehicle_number)}` : '';
		const seen = stale
			? `<div style="color:#B45309;font-weight:700;">${bn ? 'সর্বশেষ লোকেশন' : 'Last seen'}: ${escapeHtml(formatLocationAge(age))}</div>`
			: `<div style="color:#059669;">${bn ? 'লোকেশন' : 'Location'}: ${escapeHtml(formatLocationAge(age))}</div>`;
		list.push({
			id: `driver-${offline ? 'off-' : ''}${d.id}`,
			lat: coord[0],
			lng: coord[1],
			kind: 'rider',
			color,
			label: escapeHtml(d.full_name),
			popup: `<div style="font-size:12px;line-height:1.45;min-width:160px;">
				<div style="font-weight:800;color:#0f172a;">${escapeHtml(d.full_name)}</div>
				<div style="color:#475569;margin-top:2px;">${bn ? 'স্ট্যাটাস' : 'Status'}: <b>${escapeHtml(driverStatusLabel(d.status))}</b></div>
				${seen}
				<div style="color:#475569;">${bn ? 'যানবাহন' : 'Vehicle'}: ${escapeHtml(d.vehicle_type)}${plate}</div>
				<div style="color:#475569;">${bn ? 'অ্যাক্টিভ কাজ' : 'Active Tasks'}: <b>${escapeHtml(formatDigits(load))}</b> (${bn ? 'অর্ডার' : 'Orders'}: ${escapeHtml(formatDigits(d.active_orders ?? 0))}, ${bn ? 'রাইড' : 'Rides'}: ${escapeHtml(formatDigits(d.active_rides ?? 0))}, ${bn ? 'পার্সেল' : 'Parcels'}: ${escapeHtml(formatDigits(d.active_parcels ?? 0))})</div>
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
				...(awaiting ? { color: AWAITING } : {}),
				label: `#${escapeHtml(o.order_number)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#5B4DFF;">${bn ? 'অর্ডার' : 'Order'} #${escapeHtml(o.order_number)} (${bn ? 'পিকআপ' : 'Pickup'})</div>
					<div>${bn ? 'মার্চেন্ট' : 'Merchant'}: <b>${escapeHtml(o.merchant_name)}</b></div>
					<div>${bn ? 'স্ট্যাটাস' : 'Status'}: ${statusLabel(o.status)}</div>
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
					<div style="font-weight:800;color:#059669;">${bn ? 'অর্ডার' : 'Order'} #${escapeHtml(o.order_number)} (${bn ? 'ডেলিভারি' : 'Delivery'})</div>
					<div>${bn ? 'কাস্টমার' : 'Customer'}: <b>${escapeHtml(o.customer_name)}</b></div>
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
				label: `${bn ? 'রাইড' : 'Ride'} · ${escapeHtml(r.passenger_name)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#4F46E5;">${bn ? 'প্যাসেঞ্জার রাইড পিকআপ' : 'Passenger Ride Pickup'}</div>
					<div>${bn ? 'প্যাসেঞ্জার' : 'Passenger'}: <b>${escapeHtml(r.passenger_name)}</b></div>
					<div>${bn ? 'স্ট্যাটাস' : 'Status'}: ${statusLabel(r.status)}</div>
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
					<div style="font-weight:800;color:#059669;">${bn ? 'রাইড গন্তব্য' : 'Ride Destination'}</div>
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
				label: `#${escapeHtml(p.tracking_code)}`,
				popup: `<div style="font-size:12px;line-height:1.45;">
					<div style="font-weight:800;color:#DB2777;">${bn ? 'পার্সেল' : 'Parcel'} #${escapeHtml(p.tracking_code)} (${bn ? 'পিকআপ' : 'Pickup'})</div>
					<div>${bn ? 'প্রেরক' : 'Sender'}: <b>${escapeHtml(p.sender_name)}</b></div>
					<div>${bn ? 'স্ট্যাটাস' : 'Status'}: ${statusLabel(p.status)}</div>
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
					<div style="font-weight:800;color:#059669;">${bn ? 'পার্সেল' : 'Parcel'} #${escapeHtml(p.tracking_code)} (${bn ? 'ড্রপ-অফ' : 'Drop-off'})</div>
					<div>${bn ? 'প্রাপক' : 'Receiver'}: <b>${escapeHtml(p.receiver_name)}</b></div>
					<div>${escapeHtml(p.dropoff_address)}</div>
				</div>`
			});
		}
	}

	return list;
}
