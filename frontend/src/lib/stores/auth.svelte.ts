import { api } from '$lib/api';

export interface AuthUser {
	id: number;
	full_name: string;
	phone: string;
	email?: string;
	role: string;
	avatar_url?: string;
}

class AuthStore {
	isLoggedIn = $state<boolean>(false);
	user = $state<AuthUser | null>(null);
	token = $state<string | null>(null);
	loading = $state<boolean>(false);

	constructor() {
		if (typeof window !== 'undefined') {
			const savedToken = localStorage.getItem('access_token');
			const savedUser = localStorage.getItem('kazi_user');
			if (savedToken) {
				this.token = savedToken;
				this.isLoggedIn = true;
				if (savedUser) {
					try {
						this.user = JSON.parse(savedUser);
					} catch (e) {
						console.error('Failed to parse saved user', e);
					}
				}
			}
		}
	}

	async login(phone: string, password: string = 'Password@123'): Promise<{ success: boolean; error?: string }> {
		this.loading = true;
		try {
			const res = await api.post<{ user: AuthUser; access_token: string }>('/auth/login', {
				phone: phone.trim(),
				password: password.trim()
			});

			if (res.success && res.data?.access_token) {
				this.token = res.data.access_token;
				this.user = res.data.user || null;
				this.isLoggedIn = true;

				if (typeof window !== 'undefined') {
					localStorage.setItem('access_token', res.data.access_token);
					if (res.data.user) {
						localStorage.setItem('kazi_user', JSON.stringify(res.data.user));
					}
				}
				return { success: true };
			}
			return { success: false, error: res.error || 'লগইন ব্যর্থ হয়েছে' };
		} catch (err: any) {
			return { success: false, error: err.message || 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	logout() {
		this.token = null;
		this.user = null;
		this.isLoggedIn = false;
		if (typeof window !== 'undefined') {
			localStorage.removeItem('access_token');
			localStorage.removeItem('kazi_user');
		}
	}
}

export const auth = new AuthStore();
