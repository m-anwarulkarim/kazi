import { t, i18n } from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import { formatCurrency } from '$lib/utils/formatters';
import type { CommissionRule, TargetCategory } from './types';

export function toDateTimeLocal(iso?: string | null): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	const pad = (n: number) => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function ruleTypeLabel(rt: string): string {
	const map: Record<string, string> = {
		product: 'Product',
		category: t('comm_type_category'),
		merchant: t('comm_type_merchant'),
		zone: t('comm_type_zone'),
		global: t('comm_type_global'),
		hybrid: 'Hybrid',
		merchant_default: 'Store Default',
		platform_default: 'Platform Default'
	};
	return map[rt] ?? rt;
}

export function ruleTypeBadgeClass(rt: string): string {
	const map: Record<string, string> = {
		product: 'bg-emerald-50 text-emerald-700 border-emerald-200',
		category: 'bg-amber-50 text-amber-700 border-amber-200',
		merchant: 'bg-violet-50 text-[#5B4DFF] border-violet-200',
		zone: 'bg-sky-50 text-sky-700 border-sky-200',
		global: 'bg-slate-100 text-slate-700 border-slate-200',
		hybrid: 'bg-indigo-50 text-indigo-700 border-indigo-200'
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

export function formatPaisa(minorUnits?: number | null): string {
	return formatCurrency(minorUnits || 0, country.current, { isMinorUnits: true });
}

export function formatRuleCalcSummary(rule: CommissionRule): string {
	const ct = (rule.calc_type || 'percentage').toLowerCase();
	if (ct === 'flat_amount') {
		const unit = rule.apply_per === 'item' ? 'item' : 'order';
		return `${formatPaisa(rule.flat_amount)} / ${unit}`;
	}
	if (ct === 'tiered') {
		const count = Array.isArray(rule.tiers) ? rule.tiers.length : 0;
		return `${count} tier${count === 1 ? '' : 's'} (range)`;
	}
	return `${Number(rule.commission_pct || 0).toFixed(2).replace(/\.00$/, '')}%`;
}
