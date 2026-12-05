/** Dependency-free session event, so the auth store can announce a reset without importing every store. */
export const SESSION_RESET_EVENT = 'kazi:session-reset';

export type SessionResetReason = 'logout' | 'login' | 'switch';

export function emitSessionReset(reason: SessionResetReason): void {
	if (typeof window === 'undefined') return;
	window.dispatchEvent(new CustomEvent(SESSION_RESET_EVENT, { detail: { reason } }));
}
