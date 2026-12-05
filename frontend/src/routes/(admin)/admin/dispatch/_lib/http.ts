/**
 * Thin HTTP layer for the dispatch API.
 *
 * The shared `api` client flattens `{ success:false, message, error:{code,...} }` into a string and drops
 * `error.code`, which the dispatch confirm-dialogs rely on (409 driver_offline, entity_in_progress ...).
 * This wrapper keeps the code + extra details and reuses the same token storage / refresh endpoint.
 */
import { PUBLIC_API_URL } from '$lib/api';
import { getAccessToken, getRefreshTokenValue, tabOwnsMirror } from '$lib/auth/tab-session';

export interface DispatchResponse<T = unknown> {
	success: boolean;
	message?: string;
	data?: T;
}

export class DispatchHttpError extends Error {
	status: number;
	code?: string;
	details: Record<string, unknown>;
	aborted: boolean;

	constructor(status: number, message: string, code?: string, details: Record<string, unknown> = {}, aborted = false) {
		super(message);
		this.name = 'DispatchHttpError';
		this.status = status;
		this.code = code;
		this.details = details;
		this.aborted = aborted;
	}
}

function url(path: string): string {
	return `${PUBLIC_API_URL.replace(/\/+$/, '')}/${path.replace(/^\/+/, '')}`;
}

function authHeaders(): Record<string, string> {
	const headers: Record<string, string> = { 'Content-Type': 'application/json', Accept: 'application/json' };
	const token = getAccessToken();
	if (token) headers['Authorization'] = `Bearer ${token}`;
	return headers;
}

let refreshing: Promise<boolean> | null = null;

async function refreshAccessToken(): Promise<boolean> {
	const refresh = getRefreshTokenValue();
	if (!refresh) return false;
	try {
		const res = await fetch(url('/auth/refresh'), {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ refresh_token: refresh })
		});
		if (!res.ok) return false;
		const body = (await res.json()) as DispatchResponse<{ access_token: string; refresh_token?: string }>;
		if (body.success && body.data?.access_token) {
			sessionStorage.setItem('access_token', body.data.access_token);
			if (body.data.refresh_token) sessionStorage.setItem('refresh_token', body.data.refresh_token);
			if (tabOwnsMirror()) {
				localStorage.setItem('access_token', body.data.access_token);
				if (body.data.refresh_token) localStorage.setItem('refresh_token', body.data.refresh_token);
			}
			return true;
		}
	} catch {
		// fall through
	}
	return false;
}

async function send<T>(method: string, path: string, body: unknown, signal: AbortSignal | undefined, retry: boolean): Promise<DispatchResponse<T>> {
	let res: Response;
	try {
		res = await fetch(url(path), {
			method,
			headers: authHeaders(),
			body: body === undefined ? undefined : JSON.stringify(body),
			signal
		});
	} catch (err) {
		if (err instanceof DOMException && err.name === 'AbortError') {
			throw new DispatchHttpError(0, 'aborted', 'aborted', {}, true);
		}
		throw new DispatchHttpError(0, 'Network error — could not reach server | নেটওয়ার্ক ত্রুটি — সার্ভারে পৌঁছানো যায়নি', 'network');
	}

	if (res.status === 401 && retry) {
		refreshing ??= refreshAccessToken().finally(() => {
			refreshing = null;
		});
		if (await refreshing) return send<T>(method, path, body, signal, false);
		if (typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('auth:expired'));
	}

	let json: { success?: boolean; message?: string; data?: T; error?: unknown } | undefined;
	try {
		json = await res.json();
	} catch {
		json = undefined;
	}

	if (!res.ok || json?.success === false) {
		const err = json?.error;
		const details = err && typeof err === 'object' ? (err as Record<string, unknown>) : {};
		const code = typeof details.code === 'string' ? details.code : undefined;
		const message =
			(typeof json?.message === 'string' && json.message) ||
			(typeof err === 'string' && err) ||
			`Request failed (${res.status}) | অনুরোধ ব্যর্থ হয়েছে (${res.status})`;
		throw new DispatchHttpError(res.status, message, code, details);
	}
	return (json ?? { success: true }) as DispatchResponse<T>;
}

export const dispatchApi = {
	get: <T>(path: string, signal?: AbortSignal) => send<T>('GET', path, undefined, signal, true),
	post: <T>(path: string, body?: unknown, signal?: AbortSignal) => send<T>('POST', path, body ?? {}, signal, true),
	put: <T>(path: string, body?: unknown, signal?: AbortSignal) => send<T>('PUT', path, body ?? {}, signal, true),
	delete: <T>(path: string, body?: unknown, signal?: AbortSignal) => send<T>('DELETE', path, body, signal, true)
};
