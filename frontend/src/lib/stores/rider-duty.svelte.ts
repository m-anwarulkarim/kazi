import { api } from '$lib/api';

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

	get isOnline(): boolean {
		return this.profile?.status === 'online' || this.profile?.status === 'busy';
	}

	async load(): Promise<void> {
		this.loading = true;
		try {
			const res = await api.get<DriverProfileLite>('/logistics/drivers/profile');
			if (res.success && res.data) {
				this.profile = res.data;
			}
		} catch (err) {
			console.error('Failed to load driver profile:', err);
		} finally {
			this.loading = false;
		}
	}

	/** Returns the new online state on success, or null if the request failed. */
	async toggle(): Promise<boolean | null> {
		if (this.toggling) return null;
		const nextState = !this.isOnline;
		this.toggling = true;
		try {
			const res = await api.post<{ is_online: boolean }>('/logistics/drivers/duty', {
				is_online: nextState
			});
			if (res.success) {
				this.profile = this.profile
					? { ...this.profile, status: nextState ? 'online' : 'offline', is_online: nextState }
					: this.profile;
				return nextState;
			}
			return null;
		} catch {
			return null;
		} finally {
			this.toggling = false;
		}
	}
}

export const riderDuty = new RiderDutyStore();
