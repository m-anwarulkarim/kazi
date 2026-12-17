import { api, ApiError, formatApiError } from '$lib/api';
import { i18n, t} from '$lib/i18n/index.svelte.js';
import { cart } from '$lib/stores/cart.svelte';
import { riderDuty } from '$lib/stores/rider-duty.svelte';
import type { User, MerchantMembership } from '$lib/types';
import { hasPermission as matchPermission, hasAnyPermission as matchAnyPermission } from '$lib/rbac/matcher';
import {
	portalForPath,
	roleFitsPortal,
	readRoleFromUserJson,
	tabOwnsMirror,
	isPublicAuthRoute
} from '$lib/auth/tab-session';
import { emitSessionReset } from '$lib/utils/session-events';

export type UserRole = 'customer' | 'merchant' | 'driver' | 'admin' | 'super_admin' | 'rider';

export interface AuthResponse {
	user: User;
	access_token: string;
	refresh_token?: string;
	expires_in?: number;
}

export type LoginResponse = AuthResponse;

function normalizeRoleName(role: string): string {
	const r = (role || '').trim().toLowerCase();
	return r === 'rider' ? 'driver' : r;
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
			// Each tab keeps its own session in sessionStorage. A brand-new tab may adopt the mirrored
			// (persistent-role) login from localStorage, but only if it fits the portal being opened:
			// /merchant or /rider never silently inherit an admin/customer login.
			const pathname = window.location.pathname;
			const portal = portalForPath(pathname);
			const ssToken = sessionStorage.getItem('access_token');
			const lsToken = localStorage.getItem('access_token');
			const lsUser = localStorage.getItem('kazi_user');
			const adopt =
				!ssToken &&
				!!lsToken &&
				!isPublicAuthRoute(pathname) &&
				roleFitsPortal(readRoleFromUserJson(lsUser), portal);
			if (adopt && lsToken) {
				sessionStorage.setItem('access_token', lsToken);
				const lsRefresh = localStorage.getItem('refresh_token');
				if (lsRefresh) sessionStorage.setItem('refresh_token', lsRefresh);
				if (lsUser) sessionStorage.setItem('kazi_user', lsUser);
			}
			const savedToken = ssToken || (adopt ? lsToken : null);
			const savedUser = sessionStorage.getItem('kazi_user');
			if (savedToken) {
				this.token = savedToken;
				this.isLoggedIn = true;
				if (savedUser) {
					try {
						this.user = JSON.parse(savedUser);
					} catch {
						sessionStorage.removeItem('kazi_user');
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

	get canManageMerchantPanel(): boolean {
		if (this.user?.role === 'super_admin') return true;
		if (this.user?.role !== 'admin') return false;
		if (matchPermission(this.deniedPermissions, 'merchants.manage_panel')) return false;
		return (
			this.hasPermission('merchants.manage_panel') ||
			this.hasPermission('merchants.edit')
		);
	}

	get canManageRiderPanel(): boolean {
		if (this.user?.role === 'super_admin') return true;
		if (this.user?.role !== 'admin') return false;
		if (matchPermission(this.deniedPermissions, 'riders.manage_panel')) return false;
		return (
			this.hasPermission('riders.manage_panel') ||
			this.hasPermission('riders.edit') ||
			this.hasPermission('drivers.edit')
		);
	}

	get isMerchant(): boolean {
		return (
			this.user?.role === 'merchant' ||
			this.canManageMerchantPanel ||
			(Array.isArray(this.user?.merchant_memberships) &&
				this.user.merchant_memberships.some((m) => m.status === 'active'))
		);
	}

	get adminRoles(): string[] {
		return Array.isArray(this.user?.admin_roles) ? this.user.admin_roles : [];
	}

	get permissions(): string[] {
		if (this.user?.role === 'super_admin') return ['*'];
		return Array.isArray(this.user?.permissions) ? this.user.permissions : [];
	}

	get deniedPermissions(): string[] {
		if (this.user?.role === 'super_admin') return [];
		return Array.isArray(this.user?.denied_permissions) ? this.user.denied_permissions : [];
	}

	get scopedCountryIds(): string[] {
		return Array.isArray(this.user?.scoped_country_ids) ? this.user.scoped_country_ids : [];
	}

	get isGlobalScope(): boolean {
		if (this.user?.role === 'super_admin') return true;
		return Boolean(this.user?.is_global_scope) || this.scopedCountryIds.length === 0;
	}

	get merchantMemberships(): MerchantMembership[] {
		return Array.isArray(this.user?.merchant_memberships) ? this.user.merchant_memberships : [];
	}

	hasPermission(required: string | null | undefined): boolean {
		if (!required) return true;
		if (this.user?.role === 'super_admin') return true;
		if (this.user?.admin_status && this.user.admin_status !== 'active') return false;
		if (this.user?.role === 'admin' && this.user?.permissions === undefined) return true;
		return matchPermission(this.permissions, required, this.deniedPermissions);
	}

	hasAnyPermission(requiredList: readonly string[]): boolean {
		if (!requiredList.length) return true;
		if (this.user?.role === 'super_admin') return true;
		if (this.user?.admin_status && this.user.admin_status !== 'active') return false;
		if (this.user?.role === 'admin' && this.user?.permissions === undefined) return true;
		return matchAnyPermission(this.permissions, requiredList, this.deniedPermissions);
	}

	get isDriver(): boolean {
		return (
			this.user?.role === 'driver' ||
			this.user?.role === 'rider' ||
			this.user?.role === 'super_admin'
		);
	}

	get isRider(): boolean {
		return this.isDriver || this.canManageRiderPanel;
	}

	get availableRoles(): string[] {
		const list = this.user?.available_roles;
		if (Array.isArray(list) && list.length > 0) {
			return Array.from(new Set(list.map(normalizeRoleName)));
		}
		return this.user?.role ? [normalizeRoleName(this.user.role)] : [];
	}

	get pendingRoles(): string[] {
		const list = this.user?.pending_roles;
		if (Array.isArray(list) && list.length > 0) {
			return Array.from(new Set(list.map(normalizeRoleName)));
		}
		return [];
	}

	private clearUserScopedState(nextUserId?: string) {
		cart.clear();
		riderDuty.reset();
		emitSessionReset('switch');
		if (typeof window !== 'undefined') {
			window.dispatchEvent(
				new CustomEvent('kazi:account-switched', { detail: { userId: nextUserId } })
			);
		}
	}

	/** Applies a newly switched or created linked-account session after wiping user-scoped state. */
	applyAccountSession(data: AuthResponse) {
		this.clearUserScopedState(data.user?.id);
		this.setSession(data);
	}

	/** Syncs available/pending roles returned by `/auth/roles` into the cached user object. */
	syncRolesMetadata(availableRoles?: string[], pendingRoles?: string[], currentRole?: string) {
		if (!this.user) return;
		const nextUser: User = {
			...this.user,
			...(currentRole ? { role: normalizeRoleName(currentRole) } : {}),
			...(Array.isArray(availableRoles) ? { available_roles: availableRoles.map(normalizeRoleName) } : {}),
			...(Array.isArray(pendingRoles) ? { pending_roles: pendingRoles.map(normalizeRoleName) } : {})
		};
		this.user = nextUser;
		if (typeof window !== 'undefined') {
			const serialized = JSON.stringify(nextUser);
			sessionStorage.setItem('kazi_user', serialized);
			if (!this.shouldUseSessionStorage(nextUser.role)) {
				localStorage.setItem('kazi_user', serialized);
			}
			if (nextUser.role) {
				const maxAge = this.cookieMaxAge(nextUser.role);
				const sec = window.location.protocol === 'https:' ? ' Secure;' : '';
				document.cookie = `kazi_role=${encodeURIComponent(nextUser.role)}; Path=/; SameSite=Lax;${sec}${maxAge}`;
			}
		}
	}

	async switchRole(role: string): Promise<AuthResult> {
		this.loading = true;
		try {
			const normalized = normalizeRoleName(role);
			const res = await api.post<AuthResponse>('/auth/roles/switch', { role: normalized });
			if (res.success && res.data) {
				if (normalized !== 'driver') {
					riderDuty.reset();
				}
				this.setSession(res.data);
				if (typeof window !== 'undefined') {
					window.dispatchEvent(
						new CustomEvent('kazi:role-switched', {
							detail: { role: res.data.user?.role ?? normalized }
						})
					);
				}
				return { success: true };
			}
			return {
				success: false,
				error: res.error || res.message || (t('ui_failed_to_switch_role'))
			};
		} catch (err) {
			return authFailure(err, t('server_communication_error'));
		} finally {
			this.loading = false;
		}
	}

	async switchAccount(userId: string): Promise<AuthResult> {
		this.loading = true;
		try {
			const res = await api.post<AuthResponse>('/auth/accounts/switch', { user_id: userId });
			if (res.success && res.data) {
				this.applyAccountSession(res.data);
				return { success: true };
			}
			return {
				success: false,
				error: res.error || res.message || (t('ui_failed_to_switch_account'))
			};
		} catch (err) {
			return authFailure(err, t('server_communication_error'));
		} finally {
			this.loading = false;
		}
	}

	async registerAndLinkSub(payload: {
		full_name: string;
		phone: string;
		country_code?: string;
		password: string;
		email?: string;
		label?: string;
		link_type?: string;
	}): Promise<AuthResult> {
		this.loading = true;
		try {
			const res = await api.post<AuthResponse>('/auth/accounts/register-sub', payload);
			if (res.success && res.data) {
				this.applyAccountSession(res.data);
				return { success: true };
			}
			return {
				success: false,
				error: res.error || res.message || t('registration_failed')
			};
		} catch (err) {
			return authFailure(err, t('server_communication_error'));
		} finally {
			this.loading = false;
		}
	}

	setTokens(accessToken: string, refreshToken?: string) {
		this.token = accessToken;
		this.isLoggedIn = true;
		if (typeof window !== 'undefined') {
			sessionStorage.setItem('access_token', accessToken);
			if (refreshToken) sessionStorage.setItem('refresh_token', refreshToken);
			if (!this.shouldUseSessionStorage(this.user?.role) && tabOwnsMirror()) {
				localStorage.setItem('access_token', accessToken);
				if (refreshToken) localStorage.setItem('refresh_token', refreshToken);
			}
		}
	}

	setSession(data: LoginResponse) {
		this.persist(data);
	}

	private persist(data: LoginResponse) {
		// A different person signing in on this tab must not inherit the previous user's data.
		if (this.user?.id && data.user?.id && this.user.id !== data.user.id) emitSessionReset('login');
		this.token = data.access_token;
		this.user = data.user;
		this.isLoggedIn = true;

		if (typeof window !== 'undefined') {
			const role = data.user?.role;
			const serializedUser = JSON.stringify(data.user);

			// Always scope the active tab's session to sessionStorage so logging in
			// here does not overwrite another tab's active session.
			sessionStorage.setItem('access_token', data.access_token);
			if (data.refresh_token) {
				sessionStorage.setItem('refresh_token', data.refresh_token);
			} else {
				sessionStorage.removeItem('refresh_token');
			}
			sessionStorage.setItem('kazi_user', serializedUser);

			// Persistent roles also mirror to localStorage for new tabs / reloads
			if (!this.shouldUseSessionStorage(role)) {
				localStorage.setItem('access_token', data.access_token);
				if (data.refresh_token) localStorage.setItem('refresh_token', data.refresh_token);
				localStorage.setItem('kazi_user', serializedUser);
			}

			// Session-only roles (merchant/rider) must NOT overwrite shared SSR cookies
			// when a persistent mirror (e.g. an active Admin tab) already exists.
			if (!this.shouldUseSessionStorage(role) || !localStorage.getItem('access_token')) {
				const maxAge = this.cookieMaxAge(role);
				const sec = window.location.protocol === 'https:' ? ' Secure;' : '';
				document.cookie = `kazi_auth=1; Path=/; SameSite=Lax;${sec}${maxAge}`;
				if (role) {
					document.cookie = `kazi_role=${encodeURIComponent(role)}; Path=/; SameSite=Lax;${sec}${maxAge}`;
				}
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
			return { success: false, error: res.error || 'Failed to send OTP' };
		} catch (err) {
			return authFailure(err, 'Server connection error');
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
			return { success: false, error: res.error || 'Invalid OTP code' };
		} catch (err) {
			return authFailure(err, 'Server connection error');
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
			return { success: false, error: res.error || 'Google sign-in failed' };
		} catch (err) {
			return authFailure(err, 'Server connection error');
		} finally {
			this.loading = false;
		}
	}

	async refreshProfile(): Promise<void> {
		try {
			if (typeof window !== 'undefined') {
				const rt = sessionStorage.getItem('refresh_token') || localStorage.getItem('refresh_token');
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
					const serialized = JSON.stringify(res.data);
					sessionStorage.setItem('kazi_user', serialized);
					if (!this.shouldUseSessionStorage(res.data.role)) {
						localStorage.setItem('kazi_user', serialized);
					}
					if (res.data.role) {
						const maxAge = this.cookieMaxAge(res.data.role);
						const sec = window.location.protocol === 'https:' ? ' Secure;' : '';
						document.cookie = `kazi_role=${encodeURIComponent(res.data.role)}; Path=/; SameSite=Lax;${sec}${maxAge}`;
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
					const serialized = JSON.stringify(res.data);
					sessionStorage.setItem('kazi_user', serialized);
					if (!this.shouldUseSessionStorage(res.data.role)) {
						localStorage.setItem('kazi_user', serialized);
					}
				}
				return { success: true };
			}
			return { success: false, error: res.error || 'Update failed' };
		} catch (err) {
			return { success: false, error: err instanceof ApiError ? err.message : 'Server connection error' };
		}
	}

	logout() {
		this.token = null;
		this.user = null;
		this.isLoggedIn = false;
		this.stopOtpCountdown();
		riderDuty.reset();
		emitSessionReset('logout');
		if (typeof window !== 'undefined') {
			// Tab-scoped logout: always end this tab's session, but only remove the shared (mirrored)
			// copy and cookies when that copy is this tab's own login. Logging out of a merchant tab
			// must not sign an admin tab out, and vice versa.
			const ownToken = sessionStorage.getItem('access_token');
			const mirrored = localStorage.getItem('access_token');
			sessionStorage.removeItem('access_token');
			sessionStorage.removeItem('refresh_token');
			sessionStorage.removeItem('kazi_user');
			if (ownToken && ownToken === mirrored) {
				localStorage.removeItem('access_token');
				localStorage.removeItem('refresh_token');
				localStorage.removeItem('kazi_user');
				const sec = window.location.protocol === 'https:' ? ' Secure;' : '';
				document.cookie = `kazi_auth=; Path=/; SameSite=Lax;${sec} Max-Age=0`;
				document.cookie = `kazi_role=; Path=/; SameSite=Lax;${sec} Max-Age=0`;
			}
		}
	}

	hasRole(...roles: UserRole[]): boolean {
		return this.user != null && roles.includes(this.user.role as UserRole);
	}

	hasApprovedRole(...roles: UserRole[]): boolean {
		if (!this.user) return false;
		const active = normalizeRoleName(this.user.role);
		const avail = this.availableRoles;
		if (active === 'super_admin' || avail.includes('super_admin')) {
			return true;
		}
		return roles.some((role) => {
			const target = normalizeRoleName(role);
			return active === target || avail.includes(target);
		});
	}

	hasPendingRole(role: UserRole | string): boolean {
		const target = normalizeRoleName(role);
		return this.pendingRoles.includes(target);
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

	/** Roles that must re-login when browser closes (session-only storage). */
	private static SESSION_ONLY_ROLES: ReadonlySet<string> = new Set(['merchant', 'driver', 'rider']);

	/** Returns true if this role should use sessionStorage instead of localStorage. */
	private shouldUseSessionStorage(role?: string | null): boolean {
		const r = normalizeRoleName(role || '');
		return AuthStore.SESSION_ONLY_ROLES.has(r);
	}

	/** Returns the appropriate Storage for the given role. */
	private getStorage(role?: string | null): Storage {
		return this.shouldUseSessionStorage(role) ? sessionStorage : localStorage;
	}

	/** Cookie max-age: session-only roles get no Max-Age (session cookie). */
	private cookieMaxAge(role?: string | null): string {
		return this.shouldUseSessionStorage(role) ? '' : ' Max-Age=604800;';
	}

}

export const auth = new AuthStore();
