import { onNavigate } from '$app/navigation';

/**
 * Enables crisp, non-blocking 150ms View Transitions scoped strictly to the
 * portal `<main style="view-transition-name: portal-main;">` region so the
 * sidebar and topbar stay rock-solid and never flicker during menu clicks.
 */
export function setupPortalViewTransition() {
	onNavigate((navigation) => {
		if (typeof document === 'undefined' || !('startViewTransition' in document)) return;
		if (
			typeof window !== 'undefined' &&
			window.matchMedia('(prefers-reduced-motion: reduce)').matches
		) {
			return;
		}
		// Skip transition for query-only / hash-only updates on the same pathname
		if (
			navigation.from?.url.pathname &&
			navigation.to?.url.pathname &&
			navigation.from.url.pathname === navigation.to.url.pathname
		) {
			return;
		}

		return new Promise<void>((resolve) => {
			(document as Document & { startViewTransition: (cb: () => Promise<void>) => void }).startViewTransition(
				async () => {
					resolve();
					await navigation.complete;
				}
			);
		});
	});
}
