import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
import { country } from '$lib/stores/country.svelte';
import { merchantStore } from '../_lib/merchant.svelte';
import { Wallet } from 'lucide-svelte';
import type { CommissionEntry, MethodConfig, MethodKey } from './types';
import { METHODS, bnToEnMap } from './constants';

export function normalizeDigits(raw: string): string {
	return raw.replace(/[\u09E6-\u09EF]/g, (ch) => bnToEnMap[ch] ?? ch);
}

export function formatMoney(paisa: number | null | undefined, forceDecimals = false, currency?: string): string {
	const activeCountry = merchantStore.storeCountry;
	const minorFactor = activeCountry?.config?.minor_units_per_major ?? 100;
	const val = (Number(paisa) || 0) / minorFactor;
	const cur = (currency || merchantStore.currencyCode || country.currencyCode || i18n.currency).toUpperCase();
	if (!forceDecimals) {
		return formatPrice(val, cur);
	}
	const sym =
		(cur === merchantStore.currencyCode ? merchantStore.currencySymbol : '') ||
		(cur === country.currencyCode ? country.currencySymbol : '') ||
		i18n.fxRates[cur]?.symbol ||
		cur;
	const formatted = val.toLocaleString(i18n.intlLocale, {
		minimumFractionDigits: 2,
		maximumFractionDigits: 2
	});
	return `${sym}${formatNumber(formatted)}`;
}

export function formatDateTime(dateStr: string | null | undefined): string {
	if (!dateStr) return '—';
	const d = new Date(dateStr);
	if (Number.isNaN(d.getTime())) return '—';
	return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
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

export function getMethodSubtitle(m: MethodConfig, mfsFeePercent: number): string {
	const feePct = m.isMfs ? mfsFeePercent : 0;
	const feeText = t('ui_fee_2', { p0: feePct });
	const eta = i18n.isBangla ? m.etaBn : m.etaEn;
	return `${feeText} • ${eta}`;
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
		case 'rejected':
			return {
				label: t('ref_tab_rejected'),
				cls: 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/30'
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

export function getPaymentMethodBadge(pm?: string): { label: string; cls: string } {
	const norm = (pm || '').trim().toLowerCase();
	if (norm === 'cod' || norm === 'cash') {
		return {
			label: t('cash_cod'),
			cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
		};
	}
	if (norm === 'bkash') {
		return {
			label: t('pm_bkash'),
			cls: 'bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
		};
	}
	if (norm === 'nagad') {
		return {
			label: t('pm_nagad'),
			cls: 'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
		};
	}
	if (norm === 'wallet') {
		return {
			label: t('wallet'),
			cls: 'bg-violet-50 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
		};
	}
	if (norm === 'card' || norm === 'sslcommerz' || norm === 'online') {
		return {
			label: t('online_card'),
			cls: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
		};
	}
	return {
		label: pm || (t('other')),
		cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
	};
}

export function formatOrderRef(c: CommissionEntry): string {
	if (c.order_number && c.order_number.trim()) {
		return c.order_number.startsWith('#') ? c.order_number : `#${c.order_number}`;
	}
	const shortId = (c.order_id || '').slice(0, 8).toUpperCase();
	return shortId ? `#${shortId}` : '#—';
}

export function csvCell(val: unknown): string {
	const str = val === null || val === undefined ? '' : String(val);
	if (/[",\r\n]/.test(str)) {
		return `"${str.replace(/"/g, '""')}"`;
	}
	return str;
}
