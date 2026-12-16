// Canonical wildcard RBAC permission matcher — mirrors backend/internal/middleware/rbac.go

export type PermissionAction = 'view' | 'create' | 'edit' | 'delete' | 'approve' | 'manage_panel';

export const ALL_ACTIONS: PermissionAction[] = ['view', 'create', 'edit', 'delete', 'approve', 'manage_panel'];

export function normalizePermission(p: string): string {
	const clean = (p || '').trim().toLowerCase();
	if (!clean || clean === '*') return clean;
	const parts = clean.split('.');
	const last = parts[parts.length - 1];
	if (last === 'read') parts[parts.length - 1] = 'view';
	else if (last === 'write') parts[parts.length - 1] = 'edit';
	else if (last === 'manage') parts[parts.length - 1] = '*';
	return parts.join('.');
}

function matchSingle(granted: string, required: string): boolean {
	const g = normalizePermission(granted);
	const req = normalizePermission(required);
	if (!g || !req) return false;
	if (g === '*' || g === req) return true;
	if (g.endsWith('.*')) {
		const prefix = g.slice(0, -2);
		if (req === prefix || req.startsWith(prefix + '.')) return true;
	}
	return false;
}

export function hasPermission(
	granted: readonly string[] | undefined | null,
	required: string | undefined | null,
	denied?: readonly string[] | undefined | null
): boolean {
	if (!required) return true;
	if (denied && denied.length > 0) {
		for (const d of denied) {
			if (matchSingle(d, required)) return false;
		}
	}
	if (!granted || granted.length === 0) return false;
	for (const g of granted) {
		if (matchSingle(g, required)) return true;
	}
	return false;
}

export function hasAnyPermission(
	granted: readonly string[] | undefined | null,
	requiredList: readonly string[],
	denied?: readonly string[] | undefined | null
): boolean {
	if (!requiredList.length) return true;
	return requiredList.some((req) => hasPermission(granted, req, denied));
}

export function isPermissionSubset(
	actorPerms: readonly string[] | undefined | null,
	targetPerms: readonly string[] | undefined | null
): boolean {
	if (!targetPerms || targetPerms.length === 0) return true;
	if (!actorPerms || actorPerms.length === 0) return false;
	for (const t of targetPerms) {
		const tn = normalizePermission(t);
		if (!tn) continue;
		if (tn === '*') {
			if (!hasPermission(actorPerms, '*')) return false;
			continue;
		}
		if (tn.endsWith('.*')) {
			const tPrefix = tn.slice(0, -2);
			const covered = actorPerms.some((a) => {
				const an = normalizePermission(a);
				if (an === '*' || an === tn) return true;
				if (an.endsWith('.*')) {
					const aPrefix = an.slice(0, -2);
					return tPrefix.startsWith(aPrefix + '.');
				}
				return false;
			});
			if (!covered) return false;
			continue;
		}
		if (!hasPermission(actorPerms, tn)) return false;
	}
	return true;
}
