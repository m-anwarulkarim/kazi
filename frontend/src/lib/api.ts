// Environment configuration from frontend/.env
// In Docker: relative "/api/v1" for browser, full URL for SSR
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
}

class ApiClient {
	private baseUrl: string;

	constructor(baseUrl: string) {
		this.baseUrl = baseUrl.replace(/\/+$/, '');
	}

	private getHeaders(customHeaders: Record<string, string> = {}): Record<string, string> {
		const headers: Record<string, string> = {
			'Content-Type': 'application/json',
			Accept: 'application/json',
			...customHeaders
		};

		if (typeof window !== 'undefined') {
			const token = localStorage.getItem('access_token');
			if (token) {
				headers['Authorization'] = `Bearer ${token}`;
			}
		}

		return headers;
	}

	async get<T>(endpoint: string, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		const url = `${this.baseUrl}/${endpoint.replace(/^\/+/, '')}`;
		const res = await fetch(url, {
			method: 'GET',
			headers: this.getHeaders(headers)
		});
		return res.json();
	}

	async post<T>(endpoint: string, body: unknown, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		const url = `${this.baseUrl}/${endpoint.replace(/^\/+/, '')}`;
		const res = await fetch(url, {
			method: 'POST',
			headers: this.getHeaders(headers),
			body: JSON.stringify(body)
		});
		return res.json();
	}

	async put<T>(endpoint: string, body: unknown, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		const url = `${this.baseUrl}/${endpoint.replace(/^\/+/, '')}`;
		const res = await fetch(url, {
			method: 'PUT',
			headers: this.getHeaders(headers),
			body: JSON.stringify(body)
		});
		return res.json();
	}

	async delete<T>(endpoint: string, headers: Record<string, string> = {}): Promise<ApiResponse<T>> {
		const url = `${this.baseUrl}/${endpoint.replace(/^\/+/, '')}`;
		const res = await fetch(url, {
			method: 'DELETE',
			headers: this.getHeaders(headers)
		});
		return res.json();
	}
}

export const api = new ApiClient(PUBLIC_API_URL);
