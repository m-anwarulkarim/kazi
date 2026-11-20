import { t, i18n, formatPrice } from '$lib/i18n/index.svelte.js';
import type { TargetCategory } from './types';

export function toDateTimeLocal(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}


export function ruleTypeLabel(rt: string): string {
	const map: Record<string, string> = {
		global: t('comm_type_global'),
		zone: t('comm_type_zone'),
		merchant: t('comm_type_merchant'),
		category: t('comm_type_category')
	};
	return map[rt] ?? rt;
}

export function ruleTypeBadgeClass(rt: string): string {
	const map: Record<string, string> = {
		global: 'bg-slate-100 text-slate-700 border-slate-200',
		zone: 'bg-sky-50 text-sky-700 border-sky-200',
		merchant: 'bg-violet-50 text-[#5B4DFF] border-violet-200',
		category: 'bg-amber-50 text-amber-700 border-amber-200'
	};
	return map[rt] ?? 'bg-slate-100 text-slate-700 border-slate-200';
}

export function categoryDisplayName(c: TargetCategory): string {
	return i18n.isBangla ? c.name_bn || c.name : c.name;
}

export function formatShortDate(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	const loc = i18n.locale === 'bn' ? 'bn-BD' : 'en-US';
	return d.toLocaleDateString(loc, { day: '2-digit', month: 'short' });
}

export function formatPaisa(paisa?: number | null): string {
	const bdt = (paisa || 0) / 100;
	const formatted = Number.isInteger(bdt) ? String(bdt) : bdt.toFixed(2);
	return formatPrice(formatted);
}
