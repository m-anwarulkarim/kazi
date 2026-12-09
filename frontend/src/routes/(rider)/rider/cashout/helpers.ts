import { i18n, t} from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import { formatCurrency, formatDateTime as formatDateTimeShared } from '$lib/utils/formatters';
import type { MethodConfig, MethodKey } from './types';
import { METHODS, bnToEnMap } from './constants';

export function normalizeDigits(raw: string): string {
	return raw.replace(/[\u09E6-\u09EF]/g, (ch) => bnToEnMap[ch] ?? ch);
}

/**
 * Rider earnings/wallet/cashout amounts are stored in minor units (paisa/pence/cents), so this
 * always passes `isMinorUnits: true` into the shared, country-aware formatter — fixes amounts
 * showing a hardcoded ৳ for every country regardless of the rider's actual market.
 */
export function formatMoney(minorUnits: number | null | undefined): string {
	return formatCurrency(Number(minorUnits) || 0, country.current, { isMinorUnits: true });
}

export function formatDateTime(dateStr: string | null | undefined): string {
	if (!dateStr) return '—';
	const d = new Date(dateStr);
	if (Number.isNaN(d.getTime())) return '—';
	return formatDateTimeShared(d, country.current, {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		hour: '2-digit',
		minute: '2-digit'
	});
}

export function isValidMethod(val?: string): val is MethodKey {
	return (
		val === 'bkash' ||
		val === 'nagad' ||
		val === 'rocket' ||
		val === 'bank' ||
		val === 'wallet'
	);
}

export function getMethodConfig(method: string): MethodConfig {
	const norm = (method || '').trim().toLowerCase();
	return METHODS.find((m) => m.value === norm) ?? METHODS[0];
}

export function getMethodLabel(m: MethodConfig): string {
	return i18n.isBangla ? m.labelBn : m.labelEn;
}

export function getMethodBadge(m: MethodConfig): string {
	return i18n.isBangla ? m.badgeBn : m.badgeEn;
}

export function getStatusBadge(status: string): { label: string; cls: string } {
	switch (status) {
		case 'pending':
			return {
				label: t('awaiting_approval'),
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		case 'awaiting_second_approval':
			return {
				label: t('awaiting_2nd_approval'),
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		case 'processing':
			return {
				label: t('processing_105'),
				cls: 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30'
			};
		case 'completed':
			return {
				label: t('ref_tab_completed'),
				cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
			};
		case 'failed':
			return {
				label: t('failed'),
				cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
			};
		case 'cancelled':
			return {
				label: t('cancelled'),
				cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
			};
		default:
			return {
				label: status,
				cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
			};
	}
}
