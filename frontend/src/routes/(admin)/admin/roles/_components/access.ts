// Pure helpers for the Admin & Team screen. The backend permission model is unchanged:
// these only read/build the same `<module>.<action>` tokens the API already accepts.
import { ADMIN_PERMISSION_MODULES, type AdminPermissionModule } from '$lib/rbac/admin-permissions';
import { hasPermission } from '$lib/rbac/matcher';

export interface PermissionSource {
	role: string;
	role_id?: string | null;
	role_ids?: string[];
	direct_permissions?: string[];
	denied_permissions?: string[];
}

export interface RoleGrant {
	id: string;
	permissions: string[];
}

export function assignedRoleIds(admin: Pick<PermissionSource, 'role_id' | 'role_ids'>): string[] {
	if (admin.role_ids?.length) return [...admin.role_ids];
	return admin.role_id ? [admin.role_id] : [];
}

export function rolePermissions(roleIds: readonly string[], roles: readonly RoleGrant[]): string[] {
	return roles.filter((r) => roleIds.includes(r.id)).flatMap((r) => r.permissions ?? []);
}

/** What the admin can open in the sidebar: super admins everything, others direct + role grants minus denied. */
export function menuAccess(
	admin: PermissionSource,
	roles: readonly RoleGrant[]
): { full: boolean; modules: AdminPermissionModule[] } {
	const granted = [...(admin.direct_permissions ?? []), ...rolePermissions(assignedRoleIds(admin), roles)];
	const denied = admin.denied_permissions ?? [];
	const full = admin.role === 'super_admin' || (granted.includes('*') && denied.length === 0);
	const modules = full
		? [...ADMIN_PERMISSION_MODULES]
		: ADMIN_PERMISSION_MODULES.filter((m) => hasPermission(granted, `${m.key}.view`, denied));
	return { full, modules };
}

/** `*` and `<module>.*` written out, so a single menu can be removed cleanly. */
function expandWildcards(selected: readonly string[], mod: AdminPermissionModule): string[] {
	const modules = selected.includes('*') ? ADMIN_PERMISSION_MODULES : [mod];
	const wildcard = selected.includes('*') || selected.includes(`${mod.key}.*`);
	const expanded = wildcard ? modules.flatMap((m) => m.actions.map((a) => `${m.key}.${a}`)) : [];
	const rest = selected.filter((p) => p !== '*' && p !== `${mod.key}.*`);
	return [...new Set([...rest, ...expanded])];
}

/** Ticking a menu grants its view action; unticking removes every action of that menu. */
export function setMenuAccess(
	selected: readonly string[],
	mod: AdminPermissionModule,
	on: boolean
): string[] {
	if (on) {
		const token = `${mod.key}.view`;
		return hasPermission(selected, token) ? [...selected] : [...selected, token];
	}
	const own = new Set(mod.actions.map((a) => `${mod.key}.${a}`));
	return expandWildcards(selected, mod).filter((p) => !own.has(p));
}

/** Preset tokens limited to what the current admin is allowed to grant. */
export function presetPermissions(
	tokens: readonly string[],
	isSuperUser: boolean,
	actorHas: (permission: string) => boolean
): string[] {
	if (isSuperUser) return [...tokens];
	return ADMIN_PERMISSION_MODULES.filter((m) => m.key !== 'admin.roles')
		.flatMap((m) => m.actions.map((a) => `${m.key}.${a}`))
		.filter((k) => hasPermission(tokens, k) && actorHas(k));
}

const PASSWORD_SETS = ['ABCDEFGHJKLMNPQRSTUVWXYZ', 'abcdefghijkmnpqrstuvwxyz', '23456789', '!@#$%&*?'];

function randomIndex(max: number): number {
	const limit = Math.floor(0x100000000 / max) * max;
	const buf = new Uint32Array(1);
	do crypto.getRandomValues(buf);
	while (buf[0] >= limit);
	return buf[0] % max;
}

/** Cryptographically random, at least one of each character class. */
export function generatePassword(length = 14): string {
	const all = PASSWORD_SETS.join('');
	const chars = PASSWORD_SETS.map((set) => set[randomIndex(set.length)]);
	while (chars.length < length) chars.push(all[randomIndex(all.length)]);
	for (let i = chars.length - 1; i > 0; i--) {
		const j = randomIndex(i + 1);
		[chars[i], chars[j]] = [chars[j], chars[i]];
	}
	return chars.join('');
}
