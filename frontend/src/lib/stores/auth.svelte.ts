import { api, ApiError, formatApiError } from '$lib/api';
import { i18n, t} from '$lib/i18n/index.svelte.js';
import type { User } from '$lib/types';

export type UserRole = 'customer' | 'merchant' | 'driver' | 'admin' | 'super_admin' | 'rider';

interface LoginResponse {
	user: User;
	access_token: string;
	refresh_token?: string;
}

interface OtpResponse {
	otp_id: string;
	expires_in: number;
}

/** Result of a sign-in style call. `code`/`status` let the UI show a precise, friendly message. */
export interface AuthResult {
	success: boolean;
	error?: string;
	code?: string;
	status?: number;
}

/** Turns a thrown error into an AuthResult that keeps the machine code and HTTP status. */
function authFailure(err: unknown, fallback: string): AuthResult {
	if (err instanceof ApiError) {
		return { success: false, error: err.message, code: err.code, status: err.status };
	}
	return { success: false, error: formatApiError(err, fallback), status: 0 };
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
			window.addEventListener('auth:refreshed', ((e: CustomEvent<{ accessToken?: string }>) => {
				if (e.detail?.accessToken) {
					this.token = e.detail.accessToken;
					this.isLoggedIn = true;
				}
			}) as EventListener);
		}
	}

	get role(): UserRole | null {
		return (this.user?.role as UserRole) ?? null;
	}

	get isSuperUser(): boolean {
		return this.user?.role === 'super_admin';
	}

	get isAdmin(): boolean {
		return (
			this.user?.role === 'admin' ||
			this.user?.role === 'super_admin'
		);
	}

	get isMerchant(): boolean {
		return (
			this.user?.role === 'merchant' ||
			this.user?.role === 'super_admin'
		);
	}

	get isDriver(): boolean {
		return (
			this.user?.role === 'driver' ||
			this.user?.role === 'rider' ||
			this.user?.role === 'super_admin'
		);
	}

	get isRider(): boolean {
		return this.isDriver;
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

	async login(phoneOrEmail: string, password: string): Promise<AuthResult> {
		this.loading = true;
		try {
			const trimmed = phoneOrEmail.trim();
			const payload: { phone?: string; email?: string; password: string } = {
				password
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
			return { success: false, error: res.error || (t('login_failed')) };
		} catch (err) {
			return authFailure(err, t('server_communication_error'));
		} finally {
			this.loading = false;
		}
	}

	async register(payload: {
		full_name: string;
		phone: string;
		password: string;
		email?: string;
		country_code?: string;
		referral_code?: string;
	}): Promise<AuthResult> {
		this.loading = true;
		try {
			const res = await api.post<LoginResponse>('/auth/register', payload);
			if (res.success && res.data) {
				this.persist(res.data);
				return { success: true };
			}
			return { success: false, error: res.error || (t('registration_failed')) };
		} catch (err) {
			return authFailure(err, t('server_communication_error'));
		} finally {
			this.loading = false;
		}
	}

	async sendOtp(phone: string): Promise<AuthResult & { otpId?: string }> {
		this.loading = true;
		try {
			const res = await api.post<OtpResponse>('/auth/otp/send', { phone: phone.trim() });
			if (res.success && res.data) {
				this.startOtpCountdown(res.data.expires_in || 120);
				return { success: true, otpId: res.data.otp_id };
			}
			return { success: false, error: res.error || 'OTP পাঠানো যায়নি' };
		} catch (err) {
			return authFailure(err, 'সার্ভার যোগাযোগে ত্রুটি');
		} finally {
			this.loading = false;
		}
	}

	async verifyOtp(phone: string, code: string): Promise<AuthResult> {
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
			return authFailure(err, 'সার্ভার যোগাযোগে ত্রুটি');
		} finally {
			this.loading = false;
		}
	}

	async googleLogin(
		payload: string | { id_token?: string; email?: string; full_name?: string; avatar_url?: string }
	): Promise<AuthResult> {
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
			return authFailure(err, 'সার্ভার যোগাযোগে ত্রুটি');
		} finally {
			this.loading = false;
		}
	}

	async refreshProfile(): Promise<void> {
		try {
			if (typeof window !== 'undefined') {
				const rt = localStorage.getItem('refresh_token');
				if (rt) {
					try {
						const refreshRes = await api.post<LoginResponse>('/auth/refresh', { refresh_token: rt });
						if (refreshRes.success && refreshRes.data) {
							this.setSession(refreshRes.data);
							return;
						}
					} catch {
						// fallback to fetching me directly
					}
				}
			}
			const res = await api.get<User>('/auth/me');
			if (res.success && res.data) {
				this.user = res.data;
				if (typeof window !== 'undefined') {
					localStorage.setItem('kazi_user', JSON.stringify(res.data));
					if (res.data.role) {
						document.cookie = `kazi_role=${encodeURIComponent(res.data.role)}; Path=/; SameSite=Lax; Max-Age=604800`;
					}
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
