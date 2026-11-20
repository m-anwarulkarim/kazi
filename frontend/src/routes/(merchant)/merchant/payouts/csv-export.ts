import { toast } from 'svelte-sonner';
import { i18n } from '$lib/i18n/index.svelte.js';
import { csvCell } from './helpers';
import type { MerchantPayout, CommissionEntry } from './types';

export function exportPayoutsCsv(activeTab: string, filteredPayouts: MerchantPayout[], commissions: CommissionEntry[]) {
	if (activeTab === 'statement') return;
	const dateStamp = new Date().toISOString().slice(0, 10);
	let filename = '';
	let rows: string[][] = [];

	if (activeTab === 'history') {
		if (filteredPayouts.length === 0) {
			toast.error(
				i18n.isBangla
					? 'এক্সপোর্ট করার মতো কোনো পেআউট রেকর্ড নেই'
					: 'No payout records available to export'
			);
			return;
		}
		filename = `kazi-merchant-payouts-${dateStamp}.csv`;
		rows.push([
			'ID',
			'Date',
			'Settled At',
			'Method',
			'Status',
			'Gross (BDT)',
			'Fee (BDT)',
			'Net (BDT)',
			'Account Number',
			'Account Name',
			'Reference ID',
			'Failure Reason'
		]);
		for (const p of filteredPayouts) {
			rows.push([
				p.id,
				p.created_at,
				p.settled_at || '',
				p.method,
				p.status,
				((Number(p.amount) || 0) / 100).toFixed(2),
				((Number(p.fee) || 0) / 100).toFixed(2),
				((Number(p.net_amount) || 0) / 100).toFixed(2),
				p.account_number || '',
				p.account_name || '',
				p.reference_id || '',
				p.failure_reason || ''
			]);
		}
	} else {
		if (commissions.length === 0) {
			toast.error(
				i18n.isBangla
					? 'এক্সপোর্ট করার মতো কোনো কমিশন রেকর্ড নেই'
					: 'No commission records available to export'
			);
			return;
		}
		filename = `kazi-merchant-commissions-${dateStamp}.csv`;
		rows.push([
			'Entry ID',
			'Order Number',
			'Order ID',
			'Date',
			'Order Status',
			'Payment Method',
			'Order Total (BDT)',
			'Commission Rate (%)',
			'Commission (BDT)',
			'Tax on Commission (BDT)',
			'Net to Merchant (BDT)'
		]);
		for (const c of commissions) {
			rows.push([
				c.id,
				c.order_number || '',
				c.order_id,
				c.created_at,
				c.order_status || '',
				c.payment_method || '',
				((Number(c.order_total) || 0) / 100).toFixed(2),
				String(c.commission_rate ?? 0),
				((Number(c.commission_amt) || 0) / 100).toFixed(2),
				((Number(c.tax_on_commission) || 0) / 100).toFixed(2),
				((Number(c.net_to_merchant) || 0) / 100).toFixed(2)
			]);
		}
	}

	const csvContent = '\uFEFF' + rows.map((r) => r.map(csvCell).join(',')).join('\r\n');
	const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
	const url = URL.createObjectURL(blob);
	const link = document.createElement('a');
	link.href = url;
	link.download = filename;
	document.body.appendChild(link);
	link.click();
	document.body.removeChild(link);
	URL.revokeObjectURL(url);

	toast.success(
		i18n.isBangla ? `CSV এক্সপোর্ট সম্পন্ন: ${filename}` : `Exported CSV: ${filename}`
	);
}
