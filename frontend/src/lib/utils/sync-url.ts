import { goto } from '$app/navigation';

/**
 * Writes filters into the address without loading anything. It does nothing when the address
 * already matches, so calling it from an effect cannot loop.
 */
export function syncUrl(url: string): void {
	if (url === location.pathname + location.search) return;
	void goto(url, { replace: true, shallow: true });
}
