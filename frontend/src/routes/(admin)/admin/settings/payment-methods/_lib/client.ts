import { api } from '$lib/api';
import { BASE_PATH } from './constants';
import type { HealthEntry, HistoryEntry, TestResult, WebhookInfo } from './types';

export const fetchSettings = () => api.get<Record<string, any>>(BASE_PATH);

export const patchGateway = (gateway: string, body: Record<string, unknown>) =>
	api.patch<unknown>(`${BASE_PATH}/${gateway}`, body);

// Legacy whole-list save (custom methods, add, delete). Never carries stored secrets.
export const putMethods = (payload: Record<string, unknown>) => api.put<unknown>(BASE_PATH, payload);

export const testGateway = (gateway: string) => api.post<TestResult>(`${BASE_PATH}/${gateway}/test`);

export const fetchWebhookInfo = (gateway: string) => api.get<WebhookInfo>(`${BASE_PATH}/${gateway}/webhook-info`);

export const fetchHistory = (limit = 50) => api.get<HistoryEntry[]>(`${BASE_PATH}/history?limit=${limit}`);

export async function fetchHealth(): Promise<Record<string, HealthEntry>> {
	const res = await api.get<Record<string, HealthEntry> | HealthEntry[]>(`${BASE_PATH}/health`);
	const data = res.data;
	if (!data) return {};
	if (Array.isArray(data)) {
		const out: Record<string, HealthEntry> = {};
		for (const h of data) if (h.gateway) out[h.gateway] = h;
		return out;
	}
	return data;
}
