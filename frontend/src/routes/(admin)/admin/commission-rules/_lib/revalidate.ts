/**
 * Quietly re-reads data when the admin returns to the tab, so a result calculated from rules that were
 * changed elsewhere (another tab, another admin) is not left looking current.
 * It never shows a loading state and never reports a failed read: the data on screen simply stays.
 */
export interface Snapshot {
	/** Same text for same data; compared with what the page already shows. */
	signature: string;
	apply: () => void;
}

export function createRevalidator(options: {
	minGapMs: number;
	now?: () => number;
	/** false while the page is busy loading or saving: a check then would race that work */
	canRun: () => boolean;
	read: () => Promise<Snapshot | null>;
	knownSignature: () => string;
}) {
	const now = options.now ?? Date.now;
	let running = false;
	let lastCheck = Number.NEGATIVE_INFINITY;

	return async function check(): Promise<boolean> {
		if (running || !options.canRun() || now() - lastCheck < options.minGapMs) return false;
		running = true;
		try {
			const snapshot = await options.read();
			lastCheck = now();
			// The page may have started its own load while this read was in the air; that load wins.
			if (!snapshot || !options.canRun() || snapshot.signature === options.knownSignature()) return false;
			snapshot.apply();
			return true;
		} catch {
			return false;
		} finally {
			running = false;
		}
	};
}
