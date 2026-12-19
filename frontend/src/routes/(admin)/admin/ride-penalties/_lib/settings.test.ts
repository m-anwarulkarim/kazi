import { describe, expect, it, vi } from 'vitest';
import { fetchRidePenaltySettings } from './settings';

describe('fetchRidePenaltySettings', () => {
	it('returns the saved values', async () => {
		const get = vi.fn(async () => ({ success: true, data: { auto_assign_enabled: true } }));

		const settings = await fetchRidePenaltySettings(get);

		expect(settings.auto_assign_enabled).toBe(true);
		expect(get).toHaveBeenCalledWith('/admin/ride-penalty/settings');
	});

	it.each([
		['no response', undefined],
		['no data', { success: true }],
		['a failed envelope', { success: false, data: { auto_assign_enabled: false } }],
		['data without the master switch', { success: true, data: {} }]
	])('rejects %s instead of falling back to OFF', async (_name, response) => {
		await expect(fetchRidePenaltySettings(async () => response)).rejects.toThrow();
	});

	it('passes a request error through', async () => {
		const get = async () => {
			throw new Error('502');
		};

		await expect(fetchRidePenaltySettings(get)).rejects.toThrow('502');
	});
});
