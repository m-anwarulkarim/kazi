import { i18n } from '$lib/i18n/index.svelte.js';
import type { MethodConfig, MethodKey } from './types';
import { METHODS, bnToEnMap } from './constants';

export function normalizeDigits(raw: string): string {
	return raw.replace(/[০-৯]/g, (ch) => bnToEnMap[ch] ?? ch);
}

export function formatMoney(paisa: number | null | undefined): string {
	const taka = (Number(paisa) || 0) / 100;
	const hasDecimals = Math.abs(taka % 1) > 0.001;
	return (
		'৳' +
		taka.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			minimumFractionDigits: hasDecimals ? 2 : 0,
			maximumFractionDigits: 2
		})
	);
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

export function getMethodBadge(m: MethodConfig): string {
	return i18n.isBangla ? m.badgeBn : m.badgeEn;
}

export function getStatusBadge(status: string): { label: string; cls: string } {
	switch (status) {
		case 'pending':
			return {
				label: i18n.isBangla ? 'অনুমোদনের অপেক্ষায়' : 'Awaiting approval',
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		case 'awaiting_second_approval':
			return {
				label: i18n.isBangla ? 'দ্বিতীয় অনুমোদনের অপেক্ষায়' : 'Awaiting 2nd approval',
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		case 'processing':
			return {
				label: i18n.isBangla ? 'প্রসেসিং' : 'Processing',
				cls: 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30'
			};
		case 'completed':
			return {
				label: i18n.isBangla ? 'সম্পন্ন' : 'Completed',
				cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
			};
		case 'failed':
			return {
				label: i18n.isBangla ? 'ব্যর্থ' : 'Failed',
				cls: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
			};
		case 'cancelled':
			return {
				label: i18n.isBangla ? 'বাতিল' : 'Cancelled',
				cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
			};
		default:
			return {
				label: status,
				cls: 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
			};
	}
}
