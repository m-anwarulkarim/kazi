/**
 * What the board offers the current user. Admin pages keep the full default; the dispatcher
 * layout narrows it. This only hides controls: the server enforces the same rules.
 */
import { page } from '$app/state';

export const dispatchAccess = $state({ admin: true, write: true });

/** The board lives at /admin/dispatch for admins and /dispatcher for dispatchers. */
export function dispatchBase(): string {
	return page.url.pathname.startsWith('/dispatcher') ? '/dispatcher' : '/admin/dispatch';
}
