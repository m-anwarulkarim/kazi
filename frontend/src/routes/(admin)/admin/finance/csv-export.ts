import { toast } from 'svelte-sonner';
import { escapeCsvCell, getSettlementNet } from './helpers';
import type { TabKey, MerchantSettlement, DriverCashout, CommissionLedgerRow } from './types';

export function exportTabCsv(activeTab: TabKey, settlements: MerchantSettlement[], cashouts: DriverCashout[], filteredSettlements: MerchantSettlement[], filteredCashouts: DriverCashout[], filteredLedger: CommissionLedgerRow[]) {
	let headers: string[] = [];
	let rows: unknown[][] = [];
	let filename = `kazi-finance-${activeTab}-${new Date().toISOString().slice(0, 10)}.csv`;

	if (activeTab === 'settlements') {
		if (filteredSettlements.length === 0) {
			toast.error('এক্সপোর্ট করার মতো কোনো সেটেলমেন্ট ডেটা নেই');
			return;
		}
		headers = [
			'ID',
			'Merchant',
			'Gross Amount (BDT)',
			'Fee (BDT)',
			'Net Payable (BDT)',
			'Method',
			'Account Number',
			'Account Name',
			'Status',
			'Reference No',
			'Failure Reason',
			'Requested At',
			'Completed At'
		];
		rows = filteredSettlements.map((s) => [
			s.id,
			s.merchant_name,
			((s.amount || 0) / 100).toFixed(2),
			((s.fee || 0) / 100).toFixed(2),
			(getSettlementNet(s) / 100).toFixed(2),
			s.method,
			s.account_number || '',
			s.account_name || '',
			s.status,
			s.reference_no || '',
			s.failure_reason || '',
			s.requested_at || '',
			s.completed_at || ''
		]);
	} else if (activeTab === 'cashouts') {
		if (filteredCashouts.length === 0) {
			toast.error('এক্সপোর্ট করার মতো কোনো রাইডার ক্যাশআউট ডেটা নেই');
			return;
		}
		headers = [
			'ID',
			'Rider Name',
			'Rider Phone',
			'Amount (BDT)',
			'Method',
			'Account Number',
			'Account Name',
			'Status',
			'Reference ID',
			'Failure Reason',
			'Created At',
			'Processed At'
		];
		rows = filteredCashouts.map((c) => [
			c.id,
			c.driver_name,
			c.driver_phone || '',
			((c.amount || 0) / 100).toFixed(2),
			c.method,
			c.account_number || '',
			c.account_name || '',
			c.status,
			c.reference_id || '',
			c.failure_reason || '',
			c.created_at || '',
			c.processed_at || ''
		]);
	} else {
		if (filteredLedger.length === 0) {
			toast.error('এক্সপোর্ট করার মতো কোনো কমিশন লেজার ডেটা নেই');
			return;
		}
		headers = [
			'ID',
			'Order Number',
			'Merchant',
			'Order Total (BDT)',
			'Commission Rate (%)',
			'Commission Amount (BDT)',
			'Tax on Commission (BDT)',
			'Net to Merchant (BDT)',
			'Created At'
		];
		rows = filteredLedger.map((l) => [
			l.id,
			l.order_number,
			l.merchant_name,
			((l.order_total || 0) / 100).toFixed(2),
			l.commission_rate ?? 0,
			((l.commission_amt || 0) / 100).toFixed(2),
			((l.tax_on_commission || 0) / 100).toFixed(2),
			((l.net_to_merchant || 0) / 100).toFixed(2),
			l.created_at || ''
		]);
	}

	const csvContent =
		'\uFEFF' +
		[headers, ...rows].map((row) => row.map(escapeCsvCell).join(',')).join('\r\n');
	const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = filename;
	document.body.appendChild(a);
	a.click();
	a.remove();
	URL.revokeObjectURL(url);
	toast.success(`CSV ফাইল ডাউনলোড হয়েছে (${rows.length} সারি)`);
}
