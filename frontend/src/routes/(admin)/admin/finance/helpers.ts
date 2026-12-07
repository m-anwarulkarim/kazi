import { Wallet } from 'lucide-svelte';
import { i18n, t } from '$lib/i18n/index.svelte.js';
import type { MerchantSettlement, StatusFilter } from './types';

export function formatTaka(paisa: number | null | undefined): string {
	const amount = (Number(paisa) || 0) / 100;
	const hasDecimals = Math.abs(amount % 1) > 0.001;
	return `৳${amount.toLocaleString('en-US', {
		minimumFractionDigits: hasDecimals ? 2 : 0,
		maximumFractionDigits: 2
	})}`;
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

export function getSettlementNet(st: MerchantSettlement): number {
	if (typeof st.net_amount === 'number' && st.net_amount >= 0) return st.net_amount;
	return Math.max(0, (st.amount || 0) - (st.fee || 0));
}

export function getMethodBadgeStyle(method: string | undefined): { label: string; cls: string } {
	const m = (method || '').trim().toLowerCase();
	if (m.includes('bkash')) {
		return {
			label: 'bKash',
			cls: 'bg-pink-100 text-pink-700 border-pink-200 dark:bg-pink-500/15 dark:text-pink-300 dark:border-pink-500/30'
		};
	}
	if (m.includes('nagad')) {
		return {
			label: 'Nagad',
			cls: 'bg-orange-100 text-orange-700 border-orange-200 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/30'
		};
	}
	if (m.includes('rocket')) {
		return {
			label: 'Rocket',
			cls: 'bg-purple-100 text-purple-700 border-purple-200 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/30'
		};
	}
	if (m.includes('bank')) {
		return {
			label: 'Bank Transfer',
			cls: 'bg-indigo-100 text-indigo-700 border-indigo-200 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/30'
		};
	}
	if (m.includes('wallet')) {
		return {
			label: 'KAZI Wallet',
			cls: 'bg-violet-100 text-violet-700 border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
		};
	}
	return {
		label: method || (t('other')),
		cls: 'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
	};
}

export function getStatusBadge(status: string): { label: string; cls: string } {
	switch (status) {
		case 'completed':
			return {
				label: t('mads_status_completed'),
				cls: 'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
			};
		case 'processing':
			return {
				label: t('processing_105'),
				cls: 'bg-sky-100 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30'
			};
		case 'awaiting_second_approval':
			return {
				label: t('ui_awaiting_2nd_approval'),
				cls: 'bg-violet-100 text-violet-700 border-violet-200 dark:bg-violet-500/15 dark:text-violet-300 dark:border-violet-500/30'
			};
		case 'pending':
			return {
				label: t('ui_pending_2'),
				cls: 'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
			};
		case 'rejected':
			return {
				label: t('ui_rejected'),
				cls: 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
			};
		case 'failed':
			return {
				label: t('failed'),
				cls: 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
			};
		case 'cancelled':
			return {
				label: t('ui_cancelled'),
				cls: 'bg-slate-100 text-slate-700 border-slate-300 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-600'
			};
		default:
			return {
				label: status || (t('ui_unknown')),
				cls: 'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
			};
	}
}

export function matchesStatusFilter(status: string, filter: StatusFilter): boolean {
	if (filter === 'all') return true;
	if (filter === 'processing') return status === 'processing' || status === 'awaiting_second_approval';
	if (filter === 'failed_rejected') return status === 'failed' || status === 'rejected';
	return status === filter;
}

export function generateSuggestedReference(method: string): string {
	const m = (method || '').trim().toUpperCase();
	const prefix = m.includes('BKASH')
		? 'BKASH'
		: m.includes('NAGAD')
			? 'NAGAD'
			: m.includes('ROCKET')
				? 'ROCKET'
				: m.includes('BANK')
					? 'BANK'
					: 'TXN';
	const now = new Date();
	const ymd = `${now.getFullYear().toString().slice(-2)}${String(now.getMonth() + 1).padStart(2, '0')}${String(now.getDate()).padStart(2, '0')}`;
	const rand = Math.random().toString(36).substring(2, 6).toUpperCase();
	return `${prefix}-${ymd}-${rand}`;
}

export function escapeCsvCell(val: unknown): string {
	const str = String(val ?? '');
	if (str.includes(',') || str.includes('"') || str.includes('\n')) {
		return `"${str.replace(/"/g, '""')}"`;
	}
	return str;
}
