import { api } from '$lib/api';
import { country } from '$lib/stores/country.svelte';
import { userLocation } from '$lib/stores/location.svelte';

interface DriverProfileLite {
	id?: string;
	user_id?: string;
	status?: string;
	is_online?: boolean;
	is_busy?: boolean;
	vehicle_type?: string;
	vehicle_number?: string;
	rating_avg?: number;
	rating?: number;
	rating_count?: number;
	total_deliveries?: number;
	total_earnings?: number;
	name?: string;
	// Country & zone binding (see `load()`): every API call made from the Rider Panel after a
	// successful load carries this rider's exact X-Country-ID/X-Zone-ID geo headers, via the
	// shared `country`/`userLocation` stores — never a hardcoded Bangladesh assumption.
	country_id?: string;
	country_code?: string;
	zone_id?: string | null;
	zone?: { id?: string; name?: string } | null;
	zone_name?: string;
	assigned_zone_ids?: string[];
	[key: string]: unknown;
}

/**
 * Single source of truth for the rider's online/offline (duty) status.
 * Both the rider layout header and dashboard page read/write this so they
 * can never disagree with each other the way two independently-fetched
 * local states could.
 */
class RiderDutyStore {
	profile = $state<DriverProfileLite | null>(null);
	loading = $state(false);
	toggling = $state(false);
	private wentOnlineThisSession = false;

	get isOnline(): boolean {
		return this.profile?.status === 'online' || this.profile?.status === 'busy';
	}

	async load(): Promise<void> {
		this.loading = true;
		try {
			const res = await api.get<DriverProfileLite>('/logistics/drivers/profile');
			if (res.success && res.data) {
				const p = res.data;
				// The API may return the related user as `user` rather than flattening
				// identity fields. Normalize it here so every rider-panel surface uses the
				// managed rider identity consistently.
				const relatedUser = p.user as { full_name?: string; phone?: string } | undefined;
				p.name = p.name || relatedUser?.full_name || '';
				p.phone = p.phone || relatedUser?.phone || '';
				// Flatten the preloaded `zone` relation into zone_name/assigned_zone_ids so call
				// sites don't need to know the nested API shape.
				p.zone_name = p.zone?.name || p.zone_name;
				p.assigned_zone_ids = p.zone_id ? [p.zone_id] : [];
				this.profile = p;
				// Lock the whole app (every store/panel reads geo state from these two shared
				// stores) to this rider's own country/zone, so every subsequent API call -
				// available orders, cashout, navigation - carries the right X-Country-ID/X-Zone-ID
				// automatically, with no per-call wiring needed.
				if (p.country_code) {
					await country.init();
					country.select(p.country_code);
				}
				userLocation.zoneId = p.zone_id ?? null;
			}
		} catch (err) {
			console.error('Failed to load driver profile:', err);
		} finally {
			this.loading = false;
		}
	}

	/**
	 * Marks the rider online once per app session — there is no manual
	 * on/off switch any more: the rider is online for as long as the
	 * app/site stays open, and the backend auto-offlines them once the GPS
	 * heartbeat (POST /drivers/location, sent every 10s while the app is
	 * open) goes stale (see AutoOfflineStaleDrivers). Call this once from
	 * the rider layout on mount.
	 */
	async ensureOnline(): Promise<boolean> {
		if (this.isOnline) return true;
		if (this.toggling) return this.isOnline;
		this.toggling = true;
		try {
			const res = await api.post<{ is_online: boolean }>('/logistics/drivers/duty', { is_online: true });
			if (res.success) {
				const nextStatus = 'online';
				this.profile = this.profile ? { ...this.profile, status: nextStatus, is_online: true } : { status: nextStatus, is_online: true };
				return true;
			}
			return false;
		} catch (err) {
			console.error('Failed to ensure online:', err);
			return false;
		} finally {
			this.toggling = false;
		}
	}

	async toggle(): Promise<boolean> {
		if (this.toggling) return this.isOnline;
		this.toggling = true;
		const nextState = !this.isOnline;
		try {
			const res = await api.post<{ is_online: boolean }>('/logistics/drivers/duty', { is_online: nextState });
			if (res.success) {
				const nextStatus = nextState ? 'online' : 'offline';
				this.profile = this.profile ? { ...this.profile, status: nextStatus, is_online: nextState } : { status: nextStatus, is_online: nextState };
				return true;
			}
			return false;
		} catch (err) {
			console.error('Failed to toggle duty:', err);
			return false;
		} finally {
			this.toggling = false;
		}
	}

	reset() {
		this.profile = null;
		this.loading = false;
		this.toggling = false;
		this.wentOnlineThisSession = false;
	}
}

export const riderDuty = new RiderDutyStore();
