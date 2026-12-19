export interface RidePenaltySettings {
	auto_assign_enabled: boolean;
	rides_auto_assign: boolean;
	food_auto_assign: boolean;
	offer_timeout_seconds: number;
	max_offer_attempts: number;
	timeout_warning_limit: number;
	timeout_fine_bdt: number;
	cancel_fine_bdt: number;
	decline_fine_bdt: number;
	daily_reset: boolean;
}

interface SettingsResponse {
	success?: boolean;
	data?: unknown;
}

/** Returns the saved settings, or throws: the page must never show made-up values as saved ones. */
export async function fetchRidePenaltySettings(
	get: (endpoint: string) => Promise<SettingsResponse | undefined>
): Promise<RidePenaltySettings> {
	const res = await get('/admin/ride-penalty/settings');
	const data = res?.data as Partial<RidePenaltySettings> | undefined;
	if (res?.success === false || typeof data?.auto_assign_enabled !== 'boolean') {
		throw new Error('Ride penalty settings unavailable');
	}
	return data as RidePenaltySettings;
}
