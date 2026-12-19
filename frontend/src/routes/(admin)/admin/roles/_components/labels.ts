import { t } from '$lib/i18n/index.svelte.js';
import type { AdminPermissionModule } from '$lib/rbac/admin-permissions';

/** Translated menu name, falling back to the permission model's own English label. */
export function moduleLabel(mod: AdminPermissionModule): string {
	const key = `adm_team_mod_${mod.key.replace(/\./g, '_')}`;
	const text = t(key);
	return text === key ? mod.label : text;
}

export function relTime(iso?: string | null): string {
	if (!iso) return t('adm_team_never');
	const seconds = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
	if (seconds < 60) return t('adm_team_just_now');
	if (seconds < 3600) return t('adm_team_minutes_ago', { n: Math.floor(seconds / 60) });
	if (seconds < 86400) return t('adm_team_hours_ago', { n: Math.floor(seconds / 3600) });
	if (seconds < 2592000) return t('adm_team_days_ago', { n: Math.floor(seconds / 86400) });
	return new Date(iso).toLocaleDateString();
}
