export type RiderLiveStatus = 'engaged' | 'free' | 'offline';
export type FleetType = 'merchant_own' | 'kazi_system' | 'third_party';

export const STALE_GPS_SEC = 5 * 60;

export interface RiderStatusInput {
	status?: string | null;
	active_total?: number | null;
	current_active_orders?: number | null;
	active_orders?: number | null;
	active_rides?: number | null;
	active_parcels?: number | null;
	last_location_update?: string | null;
	location_age_sec?: number | null;
	fleet_type?: string | null;
	max_weight_kg?: number | null;
	home_zone_id?: string | null;
	current_dropoff_zone_id?: string | null;
	is_returning_home?: boolean | null;
	returning_home?: boolean | null;
	eta_free_at?: string | null;
}

export interface RiderStatusMeta {
	hex: string;
	dotClass: string;
	badgeClass: string;
	label: string;
	shortLabel: string;
}

export const RIDER_STATUS_META: Record<RiderLiveStatus, RiderStatusMeta> = {
	engaged: {
		hex: '#DC2626',
		dotClass: 'bg-red-600',
		badgeClass:
			'bg-red-100 text-red-700 border-red-200 dark:bg-red-950/60 dark:text-red-300 dark:border-red-800',
		label: 'Engaged / Busy',
		shortLabel: 'Busy'
	},
	free: {
		hex: '#16A34A',
		dotClass: 'bg-emerald-600',
		badgeClass:
			'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800',
		label: 'Free / Online',
		shortLabel: 'Free'
	},
	offline: {
		hex: '#94A3B8',
		dotClass: 'bg-slate-400',
		badgeClass:
			'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800/70 dark:text-slate-300 dark:border-slate-700',
		label: 'Signed Off / Offline',
		shortLabel: 'Offline'
	}
};

export interface FleetTypeMeta {
	label: string;
	shortLabel: string;
	ringHex: string;
	badgeClass: string;
}

export const FLEET_TYPE_META: Record<FleetType, FleetTypeMeta> = {
	merchant_own: {
		label: 'Merchant Own',
		shortLabel: 'Merchant Own',
		ringHex: '#6366F1',
		badgeClass:
			'bg-indigo-100 text-indigo-700 border-indigo-200 dark:bg-indigo-950/60 dark:text-indigo-300 dark:border-indigo-800'
	},
	kazi_system: {
		label: 'KAZI System',
		shortLabel: 'KAZI',
		ringHex: '#10B981',
		badgeClass:
			'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800'
	},
	third_party: {
		label: '3PL / Third Party',
		shortLabel: '3PL',
		ringHex: '#F59E0B',
		badgeClass:
			'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800'
	}
};

export function normalizeFleetType(fleetType?: string | null): FleetType {
	const v = (fleetType || '').toLowerCase().trim();
	if (v === 'merchant_own') return 'merchant_own';
	if (v === 'third_party') return 'third_party';
	return 'kazi_system';
}

export function getRiderActiveLoad(driver: RiderStatusInput): number {
	if (typeof driver.active_total === 'number' && Number.isFinite(driver.active_total)) {
		return Math.max(0, driver.active_total);
	}
	if (
		typeof driver.current_active_orders === 'number' &&
		Number.isFinite(driver.current_active_orders)
	) {
		return Math.max(0, driver.current_active_orders);
	}
	return (
		Math.max(0, Number(driver.active_orders || 0)) +
		Math.max(0, Number(driver.active_rides || 0)) +
		Math.max(0, Number(driver.active_parcels || 0))
	);
}

export function getRiderGpsAgeSec(driver: RiderStatusInput, nowMs = Date.now()): number | null {
	if (typeof driver.location_age_sec === 'number' && Number.isFinite(driver.location_age_sec)) {
		return Math.max(0, driver.location_age_sec);
	}
	if (driver.last_location_update) {
		const ts = Date.parse(driver.last_location_update);
		if (Number.isFinite(ts)) {
			return Math.max(0, Math.floor((nowMs - ts) / 1000));
		}
	}
	return null;
}

export function isRiderGpsStale(driver: RiderStatusInput, nowMs = Date.now()): boolean {
	const hasField =
		driver.location_age_sec !== undefined || driver.last_location_update !== undefined;
	if (!hasField) return false;
	const age = getRiderGpsAgeSec(driver, nowMs);
	if (age === null) return false;
	return age > STALE_GPS_SEC;
}

export function resolveRiderLiveStatus(
	driver: RiderStatusInput,
	nowMs = Date.now()
): RiderLiveStatus {
	const st = (driver.status || '').toLowerCase().trim();
	const active = getRiderActiveLoad(driver);

	// 1. Engaged / Busy -> Bold Red
	if (st === 'busy' || active > 0) {
		return 'engaged';
	}

	// 2. Signed Off / Offline / Inactive / Suspended -> Muted Grey
	if (st === 'offline' || st === 'inactive' || st === 'suspended' || st !== 'online') {
		return 'offline';
	}

	// 3. Stale GPS (> 5 min) -> Muted Grey
	if (isRiderGpsStale(driver, nowMs)) {
		return 'offline';
	}

	// 4. Free / Online -> Bold Green
	return 'free';
}

export function isRiderReturningHome(driver: RiderStatusInput): boolean {
	if (driver.is_returning_home === true || driver.returning_home === true) return true;
	return Boolean(
		driver.home_zone_id &&
			driver.current_dropoff_zone_id &&
			driver.home_zone_id !== driver.current_dropoff_zone_id
	);
}

export function formatEtaFreeLabel(etaFreeAt?: string | null, nowMs = Date.now()): string {
	if (!etaFreeAt) return '';
	const ts = Date.parse(etaFreeAt);
	if (!Number.isFinite(ts)) return '';
	const diffMin = Math.ceil((ts - nowMs) / 60000);
	if (diffMin <= 0) return 'Free now';
	if (diffMin < 60) return `Free in ${diffMin}m`;
	const hrs = Math.floor(diffMin / 60);
	const rem = diffMin % 60;
	return rem > 0 ? `Free in ${hrs}h ${rem}m` : `Free in ${hrs}h`;
}
