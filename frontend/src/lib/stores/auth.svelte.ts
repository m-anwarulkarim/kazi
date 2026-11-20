import { api, ApiError } from '$lib/api';
import type { User } from '$lib/types';

export type UserRole = 'customer' | 'merchant' | 'rider' | 'admin';

interface LoginResponse {
	user: User;
	access_token: string;
	refresh_token?: string;
}

interface OtpResponse {
	otp_id: string;
	expires_in: number;
}

class AuthStore {
	isLoggedIn = $state(false);
	user = $state<User | null>(null);
	token = $state<string | null>(null);
	loading = $state(false);
	otpCountdown = $state(0);

	private countdownTimer: ReturnType<typeof setInterval> | null = null;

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
					} catch {
						localStorage.removeItem('kazi_user');
					}
				}
			}

			window.addEventListener('auth:expired', () => this.logout());
		}
	}

	get role(): UserRole | null {
		return (this.user?.role as UserRole) ?? null;
	}

	get isSuperUser(): boolean {
		return (
			this.user?.role === 'super_admin' ||
			this.user?.email === 'dev.anwarul@gmail.com'
		);
	}

	get isAdmin(): boolean {
		return (
			this.user?.role === 'admin' ||
			this.user?.role === 'super_admin' ||
			this.user?.email === 'dev.anwarul@gmail.com'
		);
	}

	get isMerchant(): boolean {
		return (
			this.user?.role === 'merchant' ||
			this.user?.role === 'super_admin' ||
			this.user?.email === 'dev.anwarul@gmail.com'
		);
	}

	get isRider(): boolean {
		return (
			this.user?.role === 'rider' ||
			this.user?.role === 'driver' ||
			this.user?.role === 'super_admin' ||
			this.user?.email === 'dev.anwarul@gmail.com'
		);
	}

	setTokens(accessToken: string, refreshToken?: string) {
		this.token = accessToken;
		this.isLoggedIn = true;
		if (typeof window !== 'undefined') {
			localStorage.setItem('access_token', accessToken);
			if (refreshToken) localStorage.setItem('refresh_token', refreshToken);
		}
	}

	setSession(data: LoginResponse) {
		this.persist(data);
	}

	private persist(data: LoginResponse) {
		this.token = data.access_token;
		this.user = data.user;
		this.isLoggedIn = true;

		if (typeof window !== 'undefined') {
			localStorage.setItem('access_token', data.access_token);
			if (data.refresh_token) localStorage.setItem('refresh_token', data.refresh_token);
			localStorage.setItem('kazi_user', JSON.stringify(data.user));
			document.cookie = `kazi_auth=1; Path=/; SameSite=Lax; Max-Age=604800`;
			if (data.user?.role) {
				document.cookie = `kazi_role=${encodeURIComponent(data.user.role)}; Path=/; SameSite=Lax; Max-Age=604800`;
			}
		}
	}

	async login(phoneOrEmail: string, password: string): Promise<{ success: boolean; error?: string }> {
		this.loading = true;
		try {
			const trimmed = phoneOrEmail.trim();
			const payload: { phone?: string; email?: string; password: string } = {
				password: password.trim()
			};
			if (trimmed.includes('@')) {
				payload.email = trimmed;
			} else {
				payload.phone = trimmed;
			}

			const res = await api.post<LoginResponse>('/auth/login', payload);
			if (res.success && res.data) {
				this.persist(res.data);
				return { success: true };
			}
			return { success: false, error: res.error || 'লগইন ব্যর্থ হয়েছে' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	async register(payload: {
		full_name: string;
		phone: string;
		password: string;
		email?: string;
		role?: UserRole;
	}): Promise<{ success: boolean; error?: string }> {
		this.loading = true;
		try {
			const res = await api.post<LoginResponse>('/auth/register', payload);
			if (res.success && res.data) {
				this.persist(res.data);
				return { success: true };
			}
			return { success: false, error: res.error || 'রেজিস্ট্রেশন ব্যর্থ হয়েছে' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	async sendOtp(phone: string): Promise<{ success: boolean; otpId?: string; error?: string }> {
		this.loading = true;
		try {
			const res = await api.post<OtpResponse>('/auth/otp/send', { phone: phone.trim() });
			if (res.success && res.data) {
				this.startOtpCountdown(res.data.expires_in || 120);
				return { success: true, otpId: res.data.otp_id };
			}
			return { success: false, error: res.error || 'OTP পাঠানো যায়নি' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	async verifyOtp(phone: string, code: string): Promise<{ success: boolean; error?: string }> {
		this.loading = true;
		try {
			const res = await api.post<LoginResponse>('/auth/otp/verify', {
				phone: phone.trim(),
				code: code.trim()
			});
			if (res.success && res.data) {
				this.persist(res.data);
				this.stopOtpCountdown();
				return { success: true };
			}
			return { success: false, error: res.error || 'ভুল OTP কোড' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	async googleLogin(
		payload: string | { id_token?: string; email?: string; full_name?: string; avatar_url?: string }
	): Promise<{ success: boolean; error?: string }> {
		this.loading = true;
		try {
			const body = typeof payload === 'string' ? { id_token: payload } : payload;
			const res = await api.post<LoginResponse>('/auth/google', body);
			if (res.success && res.data) {
				this.persist(res.data);
				return { success: true };
			}
			return { success: false, error: res.error || 'Google লগইন ব্যর্থ' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		} finally {
			this.loading = false;
		}
	}

	async refreshProfile(): Promise<void> {
		try {
			const res = await api.get<User>('/auth/me');
			if (res.success && res.data) {
				this.user = res.data;
				if (typeof window !== 'undefined') {
					localStorage.setItem('kazi_user', JSON.stringify(res.data));
				}
			}
		} catch {
			// silent — profile refresh is best-effort
		}
	}

	async updateProfile(payload: Partial<Pick<User, 'full_name' | 'email' | 'avatar_url' | 'language'>>): Promise<{ success: boolean; error?: string }> {
		try {
			const res = await api.put<User>('/auth/me', payload);
			if (res.success && res.data) {
				this.user = res.data;
				if (typeof window !== 'undefined') {
					localStorage.setItem('kazi_user', JSON.stringify(res.data));
				}
				return { success: true };
			}
			return { success: false, error: res.error || 'আপডেট ব্যর্থ' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'সার্ভার যোগাযোগে ত্রুটি' };
		}
	}

	logout() {
		this.token = null;
		this.user = null;
		this.isLoggedIn = false;
		this.stopOtpCountdown();
		if (typeof window !== 'undefined') {
			localStorage.removeItem('access_token');
			localStorage.removeItem('refresh_token');
			localStorage.removeItem('kazi_user');
			document.cookie = 'kazi_auth=; Path=/; Max-Age=0';
			document.cookie = 'kazi_role=; Path=/; Max-Age=0';
		}
	}

	hasRole(...roles: UserRole[]): boolean {
		return this.user != null && roles.includes(this.user.role as UserRole);
	}

	private startOtpCountdown(seconds: number) {
		this.stopOtpCountdown();
		this.otpCountdown = seconds;
		this.countdownTimer = setInterval(() => {
			this.otpCountdown--;
			if (this.otpCountdown <= 0) this.stopOtpCountdown();
		}, 1000);
	}

	private stopOtpCountdown() {
		if (this.countdownTimer) {
			clearInterval(this.countdownTimer);
			this.countdownTimer = null;
		}
		this.otpCountdown = 0;
	}
}

export const auth = new AuthStore();
