import { i18n, t} from '$lib/i18n/index.svelte.js';
import { localizeToastMessage } from '$lib/utils/toast-i18n';
import { sanitizeErrorMessage } from '$lib/utils/form-errors';
import { compressFormDataImage } from '$lib/utils/compress-image';
import {
	getAccessToken,
	getRefreshTokenValue,
	readUserIdFromUserJson,
	tabOwnsMirror,
	withRefreshLock
} from '$lib/auth/tab-session';

const envApiUrl =
	(typeof import.meta !== 'undefined' && import.meta.env && import.meta.env.PUBLIC_API_URL) ||
	'/api/v1';

const envBackendUrl = (typeof process !== 'undefined' && process.env?.BACKEND_INTERNAL_URL) || 'http://localhost:8000';

export const PUBLIC_API_URL =
	typeof window === 'undefined' && envApiUrl.startsWith('/')
		? `${envBackendUrl}${envApiUrl}`
		: envApiUrl;

export interface ApiResponse<T = unknown> {
	success: boolean;
	message: string;
	data?: T;
	error?: string;
	errors?: Record<string, string[]>;
}

export class ApiError extends Error {
	status: number;
	code?: string;
	errors?: Record<string, string[]>;
	/** Structured error detail when the server sends `error: { code, ...extra }` (e.g. dispatch 409 confirmations). */
	extra?: Record<string, unknown>;

	constructor(
		status: number,
		message: string,
		code?: string,
		errors?: Record<string, string[]>,
		extra?: Record<string, unknown>
	) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
		this.errors = errors;
		this.extra = extra;
	}
}

/**
 * Supplies the current country/location geo headers on every request. Registered once by
 * `location.svelte.ts` via `api.setGeoHeaderProvider(...)` — kept as a lightweight callback
 * (instead of importing the country/location stores here) to avoid a circular import between
 * `api.ts` and those stores, since they themselves import `api` to call the backend.
 */
type GeoHeaderProvider = () => Record<string, string>;

/** Public, read-only data behind the home page and storefront lists; never user-specific records. */
const CACHEABLE_GET =
	/^\/?(home\/|services\/items|offers\/strip|settings\/public|config\/(countries|country-detect)|localization\/currencies|geo\/resolve|restaurants\/(global-products|collection\/products|nearby|trending))/;
const CACHE_TTL_MS = 30_000;
const MAX_CACHED = 200;

class ApiClient {
	private cache = new Map<string, { at: number; value: ApiResponse<unknown> }>();
	private inflight = new Map<string, Promise<ApiResponse<unknown>>>();
	/** Counts writes; a read that began under an older count may be out of date and is never kept. */
	private writeEpoch = 0;
	private refreshing: Promise<boolean> | null = null;
	private geoHeaderProvider: GeoHeaderProvider | null = null;
	private merchantHeaderProvider: GeoHeaderProvider | null = null;
	private riderHeaderProvider: GeoHeaderProvider | null = null;

	constructor(_baseUrl?: string) {}

	/** Registers the callback that supplies `X-Country-ID`/`X-Country-Code`/`X-Zone-ID`/`X-Lat`/`X-Lng`. */
	setGeoHeaderProvider(fn: GeoHeaderProvider): void {
		this.geoHeaderProvider = fn;
	}

	/** Registers the callback that supplies `X-Manage-Merchant-ID` when an Admin operates inside /merchant/*. */
	setMerchantHeaderProvider(fn: GeoHeaderProvider): void {
		this.merchantHeaderProvider = fn;
	}

	/** Registers the callback that supplies `X-Manage-Rider-ID` when an Admin operates inside /rider/*. */
	setRiderHeaderProvider(fn: GeoHeaderProvider): void {
		this.riderHeaderProvider = fn;
	}

	private geoHeaders(): Record<string, string> {
		try {
			return this.geoHeaderProvider ? this.geoHeaderProvider() : {};
		} catch {
			return {};
		}
	}

	private merchantHeaders(): Record<string, string> {
		try {
			return this.merchantHeaderProvider ? this.merchantHeaderProvider() : {};
		} catch {
			return {};
		}
	}

	private riderHeaders(): Record<string, string> {
		try {
			return this.riderHeaderProvider ? this.riderHeaderProvider() : {};
		} catch {
			return {};
		}
	}

	private getBaseUrl(): string {
		if (typeof window === 'undefined') {
			const envBackend = (typeof process !== 'undefined' && process.env?.BACKEND_INTERNAL_URL) || 'http://localhost:8000';
			return `${envBackend}/api/v1`;
		}
		return '/api/v1';
	}

	private getToken(): string | null {
		return getAccessToken();
	}

	private getRefreshToken(): string | null {
		return getRefreshTokenValue();
	}

	private isSessionOnlyUser(): boolean {
		try {
			const raw = sessionStorage.getItem('kazi_user');
			if (!raw) return false;
			const role = String(JSON.parse(raw)?.role || '').trim().toLowerCase();
			return role === 'merchant' || role === 'driver' || role === 'rider';
		} catch {
			return false;
		}
	}

	private setTokens(access: string, refresh?: string) {
		if (typeof window === 'undefined') return;
		sessionStorage.setItem('access_token', access);
		if (refresh) sessionStorage.setItem('refresh_token', refresh);
		if (!this.isSessionOnlyUser() && tabOwnsMirror()) {
			localStorage.setItem('access_token', access);
			if (refresh) localStorage.setItem('refresh_token', refresh);
		}
		window.dispatchEvent(new CustomEvent('auth:refreshed', { detail: { accessToken: access } }));
	}

	private clearTokens() {
		if (typeof window === 'undefined') return;
		const ssToken = sessionStorage.getItem('access_token');
		const lsToken = localStorage.getItem('access_token');
		sessionStorage.removeItem('access_token');
		sessionStorage.removeItem('refresh_token');
		sessionStorage.removeItem('kazi_user');
		if (ssToken && ssToken === lsToken) {
			localStorage.removeItem('access_token');
			localStorage.removeItem('refresh_token');
			localStorage.removeItem('kazi_user');
		}
	}

	private buildHeaders(custom: Record<string, string> = {}, skipAuth = false): Record<string, string> {
		const headers: Record<string, string> = {
			'Content-Type': 'application/json',
			Accept: 'application/json',
			// Geo headers come from the active country/location store; `custom` (an explicit
			// per-request header, e.g. a Super Admin's 'X-Country-ID': 'all' global view) always wins.
			...this.geoHeaders(),
			...this.merchantHeaders(),
			...this.riderHeaders(),
			...custom
		};
		if (!skipAuth) {
			const token = this.getToken();
			if (token) headers['Authorization'] = `Bearer ${token}`;
		}
		return headers;
	}

	private buildUrl(endpoint: string): string {
		const base = this.getBaseUrl().replace(/\/+$/, '');
		return `${base}/${endpoint.replace(/^\/+/, '')}`;
	}

	/**
	 * Refreshes this tab's tokens. A cross-tab lock serialises refreshes, and when another tab on the
	 * same account already refreshed (rotating the refresh token), this tab adopts those tokens instead
	 * of replaying its now-invalid one, which would sign the user out.
	 */
	private refreshAccessToken(): Promise<boolean> {
		return withRefreshLock(async () => {
			const refreshToken = this.getRefreshToken();
			if (!refreshToken) return false;

			if (typeof window !== 'undefined' && !this.isSessionOnlyUser()) {
				const sharedRefresh = localStorage.getItem('refresh_token');
				const sharedAccess = localStorage.getItem('access_token');
				const myId = readUserIdFromUserJson(sessionStorage.getItem('kazi_user'));
				const sharedId = readUserIdFromUserJson(localStorage.getItem('kazi_user'));
				if (myId && myId === sharedId && sharedRefresh && sharedAccess && sharedRefresh !== refreshToken) {
					this.setTokens(sharedAccess, sharedRefresh);
					return true;
				}
			}

			try {
				const res = await fetch(this.buildUrl('/auth/refresh'), {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ refresh_token: refreshToken })
				});

				if (!res.ok) return false;

				const data: ApiResponse<{ access_token: string; refresh_token?: string }> = await res.json();
				if (data.success && data.data?.access_token) {
					this.setTokens(data.data.access_token, data.data.refresh_token);
					return true;
				}
				return false;
			} catch {
				return false;
			}
		});
	}

	private async handleResponse<T>(res: Response): Promise<ApiResponse<T>> {
		if (!res.ok) {
			let body: ApiResponse<T> | undefined;
			try {
				body = await res.json();
			} catch {
				// non-JSON response
			}
			// `error` is usually a string, but some endpoints send a structured object ({ code, ... }).
			const rawError = body?.error as unknown;
			const extra =
				rawError && typeof rawError === 'object' ? (rawError as Record<string, unknown>) : undefined;
			const code = extra && typeof extra.code === 'string' ? extra.code : undefined;
			const rawMessage =
				(typeof rawError === 'string' && rawError) ||
				(typeof body?.message === 'string' && body.message) ||
				`Request failed (${res.status})`;
			const message = sanitizeErrorMessage(rawMessage, `Request failed (${res.status})`);
			throw new ApiError(res.status, message, code, body?.errors, extra);
		}
		const payload: ApiResponse<T> = await res.json();
		if (payload && payload.success === false) {
			if (typeof payload.error === 'string' && payload.error) {
				payload.error = sanitizeErrorMessage(payload.error);
			}
			if (typeof payload.message === 'string' && payload.message) {
				payload.message = sanitizeErrorMessage(payload.message);
			}
		}
		return payload;
	}

	/**
	 * A write may change anything the lists show, so everything kept is dropped and reads still in the air
	 * are detached: a read made after the write must not join one that began before it. This runs again
	 * once the write is done, because a read made while it was in flight may have seen either side.
	 */
	private invalidateReads(): void {
		this.cache.clear();
		this.inflight.clear();
		this.writeEpoch++;
	}

	private async request<T>(
		method: string,
		endpoint: string,
		body?: unknown,
		headers: Record<string, string> = {},
		retry = true
	): Promise<ApiResponse<T>> {
		if (method === 'GET') return this.dispatch<T>(method, endpoint, body, headers, retry);
		this.invalidateReads();
		try {
			return await this.dispatch<T>(method, endpoint, body, headers, retry);
		} finally {
			this.invalidateReads();
		}
	}

	private async dispatch<T>(
		method: string,
		endpoint: string,
		body?: unknown,
		headers: Record<string, string> = {},
		retry = true
	): Promise<ApiResponse<T>> {
		const url = this.buildUrl(endpoint);
		const controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
		const isLongRunningSourcing =
			endpoint.startsWith('/admin/sourcing/test-search') ||
			endpoint.startsWith('/sourcing/search') ||
			endpoint.startsWith('/merchant/sourcing/search');
		const timeoutMs = isLongRunningSourcing ? 60000 : endpoint.startsWith('/ai/') ? 45000 : 15000;
		const timeoutId = controller ? setTimeout(() => controller.abort(), timeoutMs) : null;
		const opts: RequestInit = {
			method,
			headers: this.buildHeaders(headers),
			...(controller ? { signal: controller.signal } : {})
		};
		if (body !== undefined) {
			opts.body = JSON.stringify(body);
		}

		let res: Response;
		try {
			res = await fetch(url, opts);
		} catch (err: unknown) {
			throw new ApiError(
				0,
				err instanceof Error
					? err.message
					: t('network_error_could_not_reach_server')
			);
		} finally {
			if (timeoutId) clearTimeout(timeoutId);
		}

		if (res.status === 401 && retry && this.getRefreshToken()) {
			if (!this.refreshing) {
				this.refreshing = this.refreshAccessToken().finally(() => {
					this.refreshing = null;
				});
			}
			const refreshed = await this.refreshing;
			if (refreshed) {
				return this.request<T>(method, endpoint, body, headers, false);
			}
			this.clearTokens();
			if (typeof window !== 'undefined') {
				window.dispatchEvent(new CustomEvent('auth:expired'));
			}
			throw new ApiError(
				401,
				t('session_expired_please_sign_in_again')
			);
		}

		return this.handleResponse<T>(res);
	}

	/**
	 * Identical GETs made at the same time share one network call (the home page asks for the same
	 * lists from several components), and public read-only pages data is kept for a few seconds so
	 * revisiting a view is instant. Every caller gets its own copy, so mutating a result is safe.
	 * Browser only: on the server this module is shared between visitors.
	 */
	get<T>(endpoint: string, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		if (typeof window === 'undefined') return this.request<T>('GET', endpoint, undefined, headers);

		// The key carries the auth and geo headers, so one user's or area's answer never serves another's.
		const key = `${endpoint}\n${JSON.stringify(this.buildHeaders(headers))}`;
		const cached = this.cache.get(key);
		if (cached && Date.now() - cached.at < CACHE_TTL_MS) {
			return Promise.resolve(structuredClone(cached.value) as ApiResponse<T>);
		}

		let pending = this.inflight.get(key);
		if (!pending) {
			const epoch = this.writeEpoch;
			const request: Promise<ApiResponse<unknown>> = this.request<T>('GET', endpoint, undefined, headers)
				.then((value) => {
					if (CACHEABLE_GET.test(endpoint) && epoch === this.writeEpoch) {
						if (this.cache.size >= MAX_CACHED) this.cache.clear();
						this.cache.set(key, { at: Date.now(), value });
					}
					return value;
				})
				.finally(() => {
					// A write may have detached this entry and a newer read may own the key by now.
					if (this.inflight.get(key) === request) this.inflight.delete(key);
				});
			pending = request;
			this.inflight.set(key, request);
		}
		return pending.then((value) => structuredClone(value) as ApiResponse<T>);
	}

	post<T>(endpoint: string, body?: unknown, headers: Record<string, string> = {}) {
		return this.request<T>('POST', endpoint, body, headers);
	}

	put<T>(endpoint: string, body?: unknown, headers: Record<string, string> = {}) {
		return this.request<T>('PUT', endpoint, body, headers);
	}

	patch<T>(endpoint: string, body?: unknown, headers: Record<string, string> = {}) {
		return this.request<T>('PATCH', endpoint, body, headers);
	}

	delete<T>(endpoint: string, body?: unknown, headers: Record<string, string> = {}) {
		return this.request<T>('DELETE', endpoint, body, headers);
	}

	async upload<T>(endpoint: string, formData: FormData, headers: Record<string, string> = {}, retry = true): Promise<ApiResponse<T>> {
		this.invalidateReads();
		try {
			return await this.performUpload<T>(endpoint, formData, headers, retry);
		} finally {
			this.invalidateReads();
		}
	}

	private async performUpload<T>(endpoint: string, formData: FormData, headers: Record<string, string>, retry: boolean): Promise<ApiResponse<T>> {
		// Pre-compress images in the browser before uploading (saves bandwidth & time)
		await compressFormDataImage(formData);

		const url = this.buildUrl(endpoint);
		const token = this.getToken();
		const h: Record<string, string> = { ...this.geoHeaders(), ...headers };
		if (token) h['Authorization'] = `Bearer ${token}`;

		const res = await fetch(url, { method: 'POST', headers: h, body: formData });

		if (res.status === 401 && retry && this.getRefreshToken()) {
			if (!this.refreshing) {
				this.refreshing = this.refreshAccessToken().finally(() => {
					this.refreshing = null;
				});
			}
			const refreshed = await this.refreshing;
			if (refreshed) {
				return this.upload<T>(endpoint, formData, headers, false);
			}
			this.clearTokens();
			if (typeof window !== 'undefined') {
				window.dispatchEvent(new CustomEvent('auth:expired'));
			}
			throw new ApiError(401, t('session_expired_please_sign_in_again'));
		}

		return this.handleResponse<T>(res);
	}

	/** Fetches a file (CSV and the like) with the signed-in user's token; a plain link cannot send it. */
	async download(endpoint: string, retry = true): Promise<Blob> {
		const token = this.getToken();
		const headers: Record<string, string> = { ...this.geoHeaders() };
		if (token) headers['Authorization'] = `Bearer ${token}`;
		const res = await fetch(this.buildUrl(endpoint), { headers });
		if (res.status === 401 && retry && this.getRefreshToken()) {
			if (!this.refreshing) {
				this.refreshing = this.refreshAccessToken().finally(() => {
					this.refreshing = null;
				});
			}
			if (await this.refreshing) return this.download(endpoint, false);
		}
		if (!res.ok) throw new ApiError(res.status, res.statusText);
		return res.blob();
	}
}

export const api = new ApiClient(PUBLIC_API_URL);

/**
 * Formats API errors and responses into localized user-friendly strings.
 * Respects backend bilingual format "English | Bangla".
 */
export function formatApiError(err: unknown, fallback?: string): string {
	let msg = '';
	if (err instanceof ApiError) {
		msg = err.message;
	} else if (err instanceof Error) {
		msg = err.message;
	} else if (typeof err === 'string') {
		msg = err;
	} else if (err && typeof err === 'object') {
		if ('message' in err && typeof (err as any).message === 'string') {
			msg = (err as any).message;
		} else if ('error' in err && typeof (err as any).error === 'string') {
			msg = (err as any).error;
		}
	}

	if (msg) {
		const localized = localizeToastMessage(msg);
		if (typeof localized === 'string' && localized.trim()) {
			return localized;
		}
		return msg;
	}
	return fallback || (t('server_connection_error'));
}
