import { i18n, t } from "$lib/i18n/index.svelte.js";

export function formatDateTime(iso: string): string {
	if (!iso) return '';
	try {
		return new Date(iso).toLocaleString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	} catch {
		return iso;
	}
}

export function getStatusBadgeClass(status: string): string {
	const s = (status || '').toUpperCase();
	switch (s) {
		case 'PENDING':
		case 'PLACED':
			return 'bg-blue-50 text-blue-700 border-blue-200';
		case 'CONFIRMED':
		case 'ACCEPTED_BY_RESTAURANT':
			return 'bg-indigo-50 text-indigo-700 border-indigo-200';
		case 'PREPARING':
			return 'bg-purple-50 text-purple-700 border-purple-200';
		case 'READY':
		case 'READY_FOR_PICKUP':
			return 'bg-amber-50 text-amber-700 border-amber-200';
		case 'RIDER_ASSIGNED':
		case 'ASSIGNED':
			return 'bg-indigo-50 text-indigo-700 border-indigo-200';
		case 'PICKED_UP':
		case 'ON_THE_WAY':
			return 'bg-cyan-50 text-cyan-700 border-cyan-200';
		case 'DELIVERED':
			return 'bg-emerald-50 text-emerald-700 border-emerald-200';
		case 'CANCELLED':
		case 'REFUNDED':
			return 'bg-rose-50 text-rose-700 border-rose-200';
		default:
			return 'bg-slate-50 text-slate-700 border-slate-200';
	}
}

export function getTimelineDotClass(status: string): string {
	const s = (status || '').toUpperCase();
	switch (s) {
		case 'DELIVERED':
			return 'bg-emerald-500 ring-emerald-100';
		case 'CANCELLED':
		case 'REFUNDED':
			return 'bg-rose-500 ring-rose-100';
		case 'PICKED_UP':
		case 'ON_THE_WAY':
			return 'bg-cyan-500 ring-cyan-100';
		case 'READY':
		case 'READY_FOR_PICKUP':
			return 'bg-amber-500 ring-amber-100';
		case 'PREPARING':
			return 'bg-purple-500 ring-purple-100';
		default:
			return 'bg-[#5B4DFF] ring-[#5B4DFF]/20';
	}
}

export function getStatusLabel(status: string): string {
	const s = (status || '').toUpperCase();
	switch (s) {
		case 'PENDING':
		case 'PLACED':
			return t('status_placed');
		case 'CONFIRMED':
		case 'ACCEPTED_BY_RESTAURANT':
			return t('status_confirmed');
		case 'PREPARING':
			return t('status_preparing');
		case 'READY':
		case 'READY_FOR_PICKUP':
			return t('status_ready');
		case 'RIDER_ASSIGNED':
		case 'ASSIGNED':
			return t('status_rider_assigned');
		case 'PICKED_UP':
			return t('status_picked_up');
		case 'ON_THE_WAY':
			return t('status_on_the_way');
		case 'DELIVERED':
			return t('status_delivered');
		case 'CANCELLED':
			return t('status_cancelled');
		case 'REFUNDED':
			return t('status_refunded');
		default:
			return status;
	}
}

export function getPaymentMethodLabel(pm: string): string {
	const m = (pm || '').toLowerCase();
	switch (m) {
		case 'bkash':
			return t('pm_bkash');
		case 'nagad':
			return t('pm_nagad');
		case 'rocket':
			return t('pm_rocket');
		case 'card':
			return t('pm_card');
		case 'wallet':
			return t('pm_wallet');
		case 'cod':
		case 'cash':
			return t('pm_cod');
		default:
			return pm ? pm.toUpperCase() : t('pm_cod');
	}
}

export function getOrderTypeLabel(orderType?: string): string {
	const ot = (orderType || '').toLowerCase();
	switch (ot) {
		case 'delivery':
			return t('otype_delivery');
		case 'pickup':
			return t('otype_pickup');
		case 'dine_in':
			return t('otype_dine_in');
		case 'mart':
		case 'grocery':
			return t('otype_mart');
		default:
			return orderType || t('otype_delivery');
	}
}
