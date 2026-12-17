export interface CallCenterRiderPermissions {
	customerToRider: boolean;
	riderToCustomer: boolean;
	riderBlockedNotice: string;
	fetchedAt: number;
}

const DEFAULT_PERMISSIONS_URL = 'https://call.kaziai.tech/api/v1/calls/permissions';
const CACHE_TTL_MS = 60_000;

export const DEFAULT_RIDER_BLOCKED_NOTICE =
	'For rider road safety, customer-to-rider calls are currently paused. Your rider can still call you on arrival.';

let cachedPerms: CallCenterRiderPermissions | null = null;
let inflight: Promise<CallCenterRiderPermissions | null> | null = null;

function parsePermissionsPayload(raw: any): CallCenterRiderPermissions | null {
	if (!raw || typeof raw !== 'object') return null;
	const root =
		raw.permissions && typeof raw.permissions === 'object'
			? raw.permissions
			: raw.data && typeof raw.data === 'object'
				? raw.data.permissions && typeof raw.data.permissions === 'object'
					? raw.data.permissions
					: raw.data
				: raw;
	const dr = root.delivery_rider || root.deliveryRider || root.rider || root;
	if (!dr || typeof dr !== 'object') return null;

	const c2r =
		typeof dr.customerToRider === 'boolean'
			? dr.customerToRider
			: typeof dr.customer_to_rider === 'boolean'
				? dr.customer_to_rider
				: false;
	const r2c =
		typeof dr.riderToCustomer === 'boolean'
			? dr.riderToCustomer
			: typeof dr.rider_to_customer === 'boolean'
				? dr.rider_to_customer
				: true;
	const notice =
		typeof dr.riderBlockedNotice === 'string' && dr.riderBlockedNotice.trim()
			? dr.riderBlockedNotice.trim()
			: typeof dr.rider_blocked_notice === 'string' && dr.rider_blocked_notice.trim()
				? dr.rider_blocked_notice.trim()
				: DEFAULT_RIDER_BLOCKED_NOTICE;

	return {
		customerToRider: c2r,
		riderToCustomer: r2c,
		riderBlockedNotice: notice,
		fetchedAt: Date.now()
	};
}

/**
 * Fetches live Admin call permissions from call.kaziai.tech (cached 60s).
 * Returns null on network/CORS error so callers can gracefully fall back to local policy.
 */
export async function fetchCallCenterPermissions(
	url = DEFAULT_PERMISSIONS_URL,
	force = false
): Promise<CallCenterRiderPermissions | null> {
	if (typeof window === 'undefined') return null;
	if (!force && cachedPerms && Date.now() - cachedPerms.fetchedAt < CACHE_TTL_MS) {
		return cachedPerms;
	}
	if (inflight && !force) return inflight;

	inflight = (async () => {
		const ctrl = new AbortController();
		const timer = setTimeout(() => ctrl.abort(), 3500);
		try {
			const res = await fetch(url, {
				method: 'GET',
				headers: { Accept: 'application/json' },
				signal: ctrl.signal
			});
			if (!res.ok) return cachedPerms;
			const json = await res.json();
			const parsed = parsePermissionsPayload(json);
			if (parsed) {
				cachedPerms = parsed;
				return parsed;
			}
			return cachedPerms;
		} catch {
			return cachedPerms;
		} finally {
			clearTimeout(timer);
			inflight = null;
		}
	})();

	return inflight;
}

export function getCachedCallCenterPermissions(): CallCenterRiderPermissions | null {
	return cachedPerms;
}
