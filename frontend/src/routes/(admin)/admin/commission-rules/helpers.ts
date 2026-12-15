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
		city: 'City',
		country: 'Country',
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
		city: 'bg-cyan-50 text-cyan-700 border-cyan-200',
		country: 'bg-indigo-50 text-indigo-700 border-indigo-200',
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

const CURRENCY_SYMBOLS: Record<string, string> = {
	BDT: '৳',
	GBP: '£',
	USD: '$',
	EUR: '€',
	AED: 'د.إ',
	SAR: '﷼'
};

export function cleanRuleText(s?: string | null): string {
	if (!s) return '';
	return s
		.replace(/â€”/g, '—')
		.replace(/â€“/g, '–')
		.replace(/â€™/g, '’');
}

export function formatBusinessTypeBadge(bt?: string | null): string | undefined {
	if (!bt) return undefined;
	const clean = bt.trim().toLowerCase();
	if (clean === 'grocery_mart' || clean === 'grocery') return 'Grocery';
	if (clean === 'cloud_kitchen') return 'Cloud Kitchen';
	return clean.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}

export function formatPaisa(minorUnits?: number | null, currencyOverride?: string | null): string {
	const cur = (currencyOverride || '').trim().toUpperCase();
	if (cur && cur !== (country.current?.currency_code || 'BDT').toUpperCase()) {
		const sym = CURRENCY_SYMBOLS[cur] || `${cur} `;
		const major = (Number(minorUnits || 0) / 100).toFixed(2);
		return `${sym}${major}`;
	}
	return formatCurrency(minorUnits || 0, country.current, { isMinorUnits: true });
}

export function formatRuleCalcSummary(rule: CommissionRule): string {
	const ct = (rule.calc_type || 'percentage').toLowerCase();
	if (ct === 'flat_amount') {
		const unit = rule.apply_per === 'item' ? 'item' : 'order';
		return `${formatPaisa(rule.flat_amount, rule.currency)} / ${unit}`;
	}
	if (ct === 'tiered') {
		const count = Array.isArray(rule.tiers) ? rule.tiers.length : 0;
		const basis = rule.tier_basis === 'quantity' ? 'qty' : 'amount';
		return `${count} tier${count === 1 ? '' : 's'} (${basis})`;
	}
	return `${Number(rule.commission_pct || 0).toFixed(2).replace(/\.00$/, '')}%`;
}
