import { i18n } from '$lib/i18n/index.svelte.js';
import { localizeToastMessage } from '$lib/utils/toast-i18n';

const envApiUrl =
	(typeof import.meta !== 'undefined' && import.meta.env && import.meta.env.PUBLIC_API_URL) ||
	'/api/v1';

export const PUBLIC_API_URL =
	typeof window === 'undefined' && envApiUrl.startsWith('/')
		? `http://backend:8000${envApiUrl}`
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

class ApiClient {
	private baseUrl: string;
	private refreshing: Promise<boolean> | null = null;

	constructor(baseUrl: string) {
		this.baseUrl = baseUrl.replace(/\/+$/, '');
	}

	private getToken(): string | null {
		if (typeof window === 'undefined') return null;
		return localStorage.getItem('access_token');
	}

	private getRefreshToken(): string | null {
		if (typeof window === 'undefined') return null;
		return localStorage.getItem('refresh_token');
	}

	private setTokens(access: string, refresh?: string) {
		if (typeof window === 'undefined') return;
		localStorage.setItem('access_token', access);
		if (refresh) localStorage.setItem('refresh_token', refresh);
	}

	private clearTokens() {
		if (typeof window === 'undefined') return;
		localStorage.removeItem('access_token');
		localStorage.removeItem('refresh_token');
		localStorage.removeItem('kazi_user');
	}

	private buildHeaders(custom: Record<string, string> = {}, skipAuth = false): Record<string, string> {
		const headers: Record<string, string> = {
			'Content-Type': 'application/json',
			Accept: 'application/json',
			...custom
		};
		if (!skipAuth) {
			const token = this.getToken();
			if (token) headers['Authorization'] = `Bearer ${token}`;
		}
		return headers;
	}

	private buildUrl(endpoint: string): string {
		return `${this.baseUrl}/${endpoint.replace(/^\/+/, '')}`;
	}

	private async refreshAccessToken(): Promise<boolean> {
		const refreshToken = this.getRefreshToken();
		if (!refreshToken) return false;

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
			const message =
				(typeof rawError === 'string' && rawError) ||
				(typeof body?.message === 'string' && body.message) ||
				`Request failed (${res.status})`;
			throw new ApiError(res.status, message, code, body?.errors, extra);
		}
		return res.json();
	}

	private async request<T>(
		method: string,
		endpoint: string,
		body?: unknown,
		headers: Record<string, string> = {},
		retry = true
	): Promise<ApiResponse<T>> {
		const url = this.buildUrl(endpoint);
		const opts: RequestInit = {
			method,
			headers: this.buildHeaders(headers)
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
					: i18n.isBangla
						? 'সার্ভার যোগাযোগে ত্রুটি'
						: 'Network error — could not reach server'
			);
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
				i18n.isBangla
					? 'সেশন শেষ হয়েছে — পুনরায় লগইন করুন'
					: 'Session expired — please sign in again'
			);
		}

		return this.handleResponse<T>(res);
	}

	get<T>(endpoint: string, headers: Record<string, string> = {}) {
		return this.request<T>('GET', endpoint, undefined, headers);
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

	async upload<T>(endpoint: string, formData: FormData, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		const url = this.buildUrl(endpoint);
		const token = this.getToken();
		const h: Record<string, string> = { ...headers };
		if (token) h['Authorization'] = `Bearer ${token}`;

		const res = await fetch(url, { method: 'POST', headers: h, body: formData });
		return this.handleResponse<T>(res);
	}
}

export const api = new ApiClient(PUBLIC_API_URL);

/**
 * Formats API errors and responses into localized user-friendly strings.
 * Respects backend bilingual format "English | বাংলা".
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
	return fallback || (i18n.isBangla ? 'সার্ভার যোগাযোগে সমস্যা হয়েছে' : 'Server connection error');
}
