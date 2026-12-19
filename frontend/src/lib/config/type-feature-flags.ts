export type FeatureFlags = Record<string, boolean>;

/** Flags are only reachable in the `ready` state, so another type's values can never be shown. */
export type TypeFlagsState =
	| { status: 'loading'; typeId: string }
	| { status: 'ready'; typeId: string; flags: FeatureFlags }
	| { status: 'error'; typeId: string };

/** Saved rows override the built-in defaults; a failed response must not pass as "no saved rows". */
export function mergeTypeFlagRows(
	defaults: FeatureFlags,
	res: { success: boolean; data?: unknown }
): FeatureFlags {
	if (!res.success || !Array.isArray(res.data)) {
		throw new Error('Feature flags response was not usable');
	}
	const rows = res.data as Array<{ feature_key: string; enabled: boolean }>;
	return {
		...defaults,
		...Object.fromEntries(rows.map((row) => [row.feature_key, Boolean(row.enabled)]))
	};
}

/** Returns a `load(typeId)` whose results are dropped once a newer load has started. */
export function createTypeFlagsLoader(
	fetchFlags: (typeId: string) => Promise<FeatureFlags>,
	onState: (state: TypeFlagsState) => void
): (typeId: string) => Promise<void> {
	let latest = 0;
	return async (typeId) => {
		const request = ++latest;
		onState({ status: 'loading', typeId });
		try {
			const flags = await fetchFlags(typeId);
			if (request === latest) onState({ status: 'ready', typeId, flags });
		} catch {
			if (request === latest) onState({ status: 'error', typeId });
		}
	};
}
