import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
import { Wallet } from 'lucide-svelte';
import type { CommissionEntry, MethodConfig, MethodKey } from './types';
import { METHODS, bnToEnMap } from './constants';

export function normalizeDigits(raw: string): string {
	return raw.replace(/[০-৯]/g, (ch) => bnToEnMap[ch] ?? ch);
}

export function formatMoney(paisa: number | null | undefined, forceDecimals = false): string {
	const taka = (Number(paisa) || 0) / 100;
	const hasDecimals = forceDecimals || Math.abs(taka % 1) > 0.001;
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

export function getMethodSubtitle(m: MethodConfig, mfsFeePercent: number): string {
	const feePct = m.isMfs ? mfsFeePercent : 0;
	const feeText = i18n.isBangla ? `${formatNumber(feePct)}% ফি` : `${feePct}% Fee`;
	const eta = i18n.isBangla ? m.etaBn : m.etaEn;
	return `${feeText} • ${eta}`;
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
		case 'rejected':
			return {
				label: i18n.isBangla ? 'রিজেক্টেড' : 'Rejected',
				cls: 'bg-red-50 text-red-700 border-red-200 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/30'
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

export function getPaymentMethodBadge(pm?: string): { label: string; cls: string } {
	const norm = (pm || '').trim().toLowerCase();
	if (norm === 'cod' || norm === 'cash') {
		return {
			label: i18n.isBangla ? 'ক্যাশ (COD)' : 'Cash (COD)',
			cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
		};
	}
	if (norm === 'bkash') {
		return {
			label: i18n.isBangla ? 'বিকাশ' : 'bKash',
			cls: 'bg-pink-50 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
		};
	}
	if (norm === 'nagad') {
		return {
			label: i18n.isBangla ? 'নগদ' : 'Nagad',
			cls: 'bg-orange-50 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
		};
	}
	if (norm === 'wallet') {
		return {
			label: i18n.isBangla ? 'ওয়ালেট' : 'Wallet',
			cls: 'bg-violet-50 text-[#5B4DFF] border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
		};
	}
	if (norm === 'card' || norm === 'sslcommerz' || norm === 'online') {
		return {
			label: i18n.isBangla ? 'অনলাইন / কার্ড' : 'Online / Card',
			cls: 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/30'
		};
	}
	return {
		label: pm || (i18n.isBangla ? 'অন্যান্য' : 'Other'),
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
