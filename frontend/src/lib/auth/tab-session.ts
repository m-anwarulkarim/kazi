/**
 * Tab-scoped sessions.
 *
 * Every tab keeps its own login in sessionStorage, so one browser can hold an admin tab, a merchant
 * tab and a rider tab at the same time. localStorage only mirrors the *persistent* roles (customer,
 * admin) so a brand-new tab can pick them up. This module holds the rules that keep tabs from
 * stepping on each other:
 *   - a new tab only adopts the mirrored login when it fits the portal being opened;
 *   - logging out of one tab only removes the shared copy when it is that tab's own login;
 *   - tabs sharing one account coordinate token refresh instead of invalidating each other.
 */

export type Portal = 'admin' | 'merchant' | 'rider' | 'public';

export function portalForPath(pathname: string): Portal {
	if (pathname === '/admin' || pathname.startsWith('/admin/')) return 'admin';
	if (pathname === '/merchant' || pathname.startsWith('/merchant/')) return 'merchant';
	if (pathname === '/rider' || pathname.startsWith('/rider/')) return 'rider';
	return 'public';
}

const PUBLIC_AUTH_PREFIXES = [
	'/merchant/register',
	'/merchant/login',
	'/rider/register',
	'/rider/login',
	'/admin/login',
	'/login',
	'/register'
];

/** True on public login / onboarding routes that must never silently inherit another tab's mirrored session. */
export function isPublicAuthRoute(pathname: string): boolean {
	return PUBLIC_AUTH_PREFIXES.some((p) => pathname === p || pathname.startsWith(`${p}/`));
}

function normalizeRole(role: unknown): string {
	const r = String(role ?? '').trim().toLowerCase();
	return r === 'rider' ? 'driver' : r;
}

/** Whether a login with this role may be adopted by a tab that opened on `portal`. */
export function roleFitsPortal(role: unknown, portal: Portal): boolean {
	const r = normalizeRole(role);
	switch (portal) {
		case 'admin':
			return r === 'admin' || r === 'super_admin';
		case 'merchant':
			return r === 'merchant' || r === 'super_admin' || r === 'admin';
		case 'rider':
			return r === 'driver' || r === 'super_admin';
		default:
			return true; // public pages accept any mirrored (persistent) login
	}
}

export function readRoleFromUserJson(raw: string | null): string {
	if (!raw) return '';
	try {
		return normalizeRole(JSON.parse(raw)?.role);
	} catch {
		return '';
	}
}

export function readUserIdFromUserJson(raw: string | null): string {
	if (!raw) return '';
	try {
		return String(JSON.parse(raw)?.id ?? '');
	} catch {
		return '';
	}
}

/** Human label for the tab-title badge; null for roles that need no badge. */
export function roleBadge(role: unknown): string | null {
	switch (normalizeRole(role)) {
		case 'admin':
		case 'super_admin':
			return 'Admin';
		case 'merchant':
			return 'Merchant';
		case 'driver':
			return 'Rider';
		default:
			return null;
	}
}

/**
 * Keeps "[Admin] " / "[Merchant] " / "[Rider] " in front of document.title, whatever the page sets,
 * so several tabs of the same site are easy to tell apart. Returns a stop function.
 */
export function startTabTitleBadge(getRole: () => unknown): () => void {
	if (typeof document === 'undefined') return () => {};
	let applying = false;
	let observer: MutationObserver | null = null;

	const apply = () => {
		if (applying) return;
		const badge = roleBadge(getRole());
		const bare = document.title.trim().replace(/^\[(Admin|Merchant|Rider)\]\s*/, '').trim();
		const next = (badge ? (bare ? `[${badge}] ${bare}` : `[${badge}] KAZI`) : bare).trim();
		if (next !== document.title.trim()) {
			applying = true;
			document.title = next;
			observer?.takeRecords();
			applying = false;
		}
	};

	observer = new MutationObserver(apply);
	observer.observe(document.head, { childList: true, subtree: true, characterData: true });
	apply();
	return () => observer?.disconnect();
}

/**
 * Runs `fn` while holding a cross-tab lock (Web Locks API) so only one tab refreshes tokens at a
 * time. Falls back to running immediately where the API is unavailable.
 */
export async function withRefreshLock<T>(fn: () => Promise<T>): Promise<T> {
	const locks = typeof navigator !== 'undefined' ? (navigator as Navigator & { locks?: LockManager }).locks : undefined;
	if (!locks) return fn();
	return locks.request('kazi-token-refresh', fn) as Promise<T>;
}

function mirroredLoginFitsThisTab(): boolean {
	if (isPublicAuthRoute(window.location.pathname)) return false;
	return roleFitsPortal(
		readRoleFromUserJson(localStorage.getItem('kazi_user')),
		portalForPath(window.location.pathname)
	);
}

/** This tab's access token: its own session first, else the mirrored login if it fits this portal. */
export function getAccessToken(): string | null {
	if (typeof window === 'undefined') return null;
	return (
		sessionStorage.getItem('access_token') ||
		(mirroredLoginFitsThisTab() ? localStorage.getItem('access_token') : null)
	);
}

/** Same rule as {@link getAccessToken} for the refresh token. */
export function getRefreshTokenValue(): string | null {
	if (typeof window === 'undefined') return null;
	return (
		sessionStorage.getItem('refresh_token') ||
		(mirroredLoginFitsThisTab() ? localStorage.getItem('refresh_token') : null)
	);
}

/**
 * True when the mirrored (localStorage) login belongs to the same account as this tab, or no mirror
 * exists. Token refreshes only update the mirror in that case, so two tabs signed in as different
 * accounts never overwrite each other's shared copy.
 */
export function tabOwnsMirror(): boolean {
	if (typeof window === 'undefined') return false;
	const mirrorId = readUserIdFromUserJson(localStorage.getItem('kazi_user'));
	if (!mirrorId) return true;
	return mirrorId === readUserIdFromUserJson(sessionStorage.getItem('kazi_user'));
}
