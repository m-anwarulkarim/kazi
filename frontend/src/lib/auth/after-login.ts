import { goto } from '$app/navigation';
import { auth } from '$lib/stores/auth.svelte';

/** Only same-site paths are accepted as a post-login target (blocks `?redirect=https://evil…`). */
export function safeRedirect(raw: string | null | undefined): string | null {
	if (!raw) return null;
	const v = raw.trim();
	if (!v.startsWith('/') || v.startsWith('//') || v.startsWith('/\\')) return null;
	return v;
}

/** Where a person goes right after signing in. */
export function afterLogin(redirect: string | null | undefined): void {
	const target = safeRedirect(redirect);
	if (target) {
		goto(target);
		return;
	}
	if (auth.isAdmin) goto('/admin');
	else if (auth.isMerchant) goto('/merchant');
	else if (auth.isRider) goto('/rider');
	else goto('/');
}
