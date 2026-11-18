<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Landmark,
		CheckCircle2,
		Clock,
		Wallet,
		TrendingUp,
		RefreshCw,
		Download,
		Search,
		X,
		Copy,
		Check,
		Phone,
		AlertTriangle,
		XCircle,
		Banknote,
		Bike,
		Store,
		Receipt,
		ExternalLink,
		Loader2,
		Sparkles,
		CreditCard,
		PlayCircle
	} from 'lucide-svelte';

	interface FinanceSummary {
		total_gmv: number;
		total_commission: number;
		total_paid_out: number;
		pending_settlements: number;
		pending_settlement_count?: number;
		completed_orders: number;
		wallet_float: number;
		pending_driver_cashouts?: number;
		pending_cashout_count?: number;
		total_driver_paid_out?: number;
	}

	interface MerchantSettlement {
		id: string;
		merchant_id: string;
		merchant_name: string;
		amount: number;
		fee?: number;
		net_amount?: number;
		method: string;
		account_number?: string;
		account_name?: string;
		status: 'pending' | 'processing' | 'completed' | 'failed' | 'rejected' | 'cancelled' | string;
		reference_no?: string | null;
		failure_reason?: string | null;
		requested_at: string;
		completed_at?: string | null;
	}

	interface DriverCashout {
		id: string;
		driver_id: string;
		driver_name: string;
		driver_phone?: string;
		amount: number;
		method: string;
		account_number?: string;
		account_name?: string;
		status: 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled' | string;
		reference_id?: string | null;
		failure_reason?: string | null;
		processed_at?: string | null;
		created_at: string;
	}

	interface CommissionLedgerRow {
		id: string;
		merchant_id: string;
		merchant_name: string;
		order_id?: string;
		order_number: string;
		order_total: number;
		commission_rate: number;
		commission_amt: number;
		tax_on_commission?: number;
		net_to_merchant: number;
		created_at: string;
	}

	type TabKey = 'settlements' | 'cashouts' | 'ledger';
	type StatusFilter = 'all' | 'pending' | 'processing' | 'completed' | 'failed_rejected' | 'cancelled';

	let summary = $state<FinanceSummary | null>(null);
	let settlements = $state<MerchantSettlement[]>([]);
	let cashouts = $state<DriverCashout[]>([]);
	let ledger = $state<CommissionLedgerRow[]>([]);

	let loading = $state(true);
	let loadError = $state<string | null>(null);
	let activeTab = $state<TabKey>('settlements');
	let statusFilter = $state<StatusFilter>('all');
	let searchQuery = $state('');
	let copiedKey = $state<string | null>(null);
	let actionBusyId = $state<string | null>(null);

	// Payout Confirmation Modal state (for both Merchant Settlement & Rider Cashout)
	let payoutModal = $state<{
		kind: 'settlement' | 'cashout';
		id: string;
		recipientName: string;
		method: string;
		accountNumber: string;
		accountName: string;
		payablePaisa: number;
	} | null>(null);
	let referenceInput = $state('');
	let modalSubmitting = $state(false);

	// Reject / Fail Confirmation Modal state
	let rejectModal = $state<{
		kind: 'settlement' | 'cashout';
		id: string;
		recipientName: string;
		method: string;
		payablePaisa: number;
	} | null>(null);
	let failureReasonInput = $state('');

	const settlementRejectPresets = [
		'ভুল অ্যাকাউন্ট নম্বর',
		'অ্যাকাউন্ট লিমিট অতিক্রম',
		'ভেরিফিকেশন প্রয়োজন',
		'ডুপ্লিকেট রিকোয়েস্ট'
	];

	const cashoutFailPresets = [
		'ভুল অ্যাকাউন্ট নম্বর',
		'অ্যাকাউন্ট সীমা অতিক্রম করেছে',
		'অ্যাকাউন্ট নিষ্ক্রিয় বা যাচাইকৃত নয়',
		'রাইডারের অনুরোধে বাতিল'
	];

	function formatTaka(paisa: number | null | undefined): string {
		const amount = (Number(paisa) || 0) / 100;
		const hasDecimals = Math.abs(amount % 1) > 0.001;
		return `৳${amount.toLocaleString('en-US', {
			minimumFractionDigits: hasDecimals ? 2 : 0,
			maximumFractionDigits: 2
		})}`;
	}

	function formatDateTime(dateStr: string | null | undefined): string {
		if (!dateStr) return '—';
		const d = new Date(dateStr);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString('bn-BD', {
			day: '2-digit',
			month: 'short',
			year: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function getSettlementNet(st: MerchantSettlement): number {
		if (typeof st.net_amount === 'number' && st.net_amount >= 0) return st.net_amount;
		return Math.max(0, (st.amount || 0) - (st.fee || 0));
	}

	function getMethodBadgeStyle(method: string | undefined): { label: string; cls: string } {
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
			label: method || 'অন্যান্য',
			cls: 'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
		};
	}

	function getStatusBadge(status: string): { label: string; cls: string } {
		switch (status) {
			case 'completed':
				return {
					label: 'সম্পন্ন',
					cls: 'bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/30'
				};
			case 'processing':
				return {
					label: 'প্রসেসিং',
					cls: 'bg-sky-100 text-sky-700 border-sky-200 dark:bg-sky-500/15 dark:text-sky-300 dark:border-sky-500/30'
				};
			case 'pending':
				return {
					label: 'পেন্ডিং',
					cls: 'bg-amber-100 text-amber-700 border-amber-200 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/30'
				};
			case 'rejected':
				return {
					label: 'রিজেক্টেড',
					cls: 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
				};
			case 'failed':
				return {
					label: 'ব্যর্থ',
					cls: 'bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-500/15 dark:text-rose-300 dark:border-rose-500/30'
				};
			case 'cancelled':
				return {
					label: 'বাতিলকৃত',
					cls: 'bg-slate-100 text-slate-700 border-slate-300 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-600'
				};
			default:
				return {
					label: status || 'অজানা',
					cls: 'bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'
				};
		}
	}

	function matchesStatusFilter(status: string, filter: StatusFilter): boolean {
		if (filter === 'all') return true;
		if (filter === 'failed_rejected') return status === 'failed' || status === 'rejected';
		return status === filter;
	}

	async function loadFinance() {
		loading = true;
		loadError = null;
		try {
			const [sRes, pRes, cRes, lRes] = await Promise.allSettled([
				api.get<FinanceSummary>('/admin/finance/summary'),
				api.get<MerchantSettlement[]>('/admin/finance/settlements'),
				api.get<DriverCashout[]>('/admin/finance/driver-cashouts'),
				api.get<CommissionLedgerRow[]>('/admin/finance/ledger')
			]);

			const errors: string[] = [];

			if (sRes.status === 'fulfilled' && sRes.value.success && sRes.value.data) {
				summary = sRes.value.data;
			} else if (sRes.status === 'rejected') {
				errors.push('সারাংশ');
			}

			if (pRes.status === 'fulfilled' && pRes.value.success && Array.isArray(pRes.value.data)) {
				settlements = pRes.value.data;
			} else if (pRes.status === 'rejected') {
				errors.push('মার্চেন্ট সেটেলমেন্ট');
			}

			if (cRes.status === 'fulfilled' && cRes.value.success && Array.isArray(cRes.value.data)) {
				cashouts = cRes.value.data;
			} else if (cRes.status === 'rejected') {
				errors.push('রাইডার ক্যাশআউট');
			}

			if (lRes.status === 'fulfilled' && lRes.value.success && Array.isArray(lRes.value.data)) {
				ledger = lRes.value.data;
			} else if (lRes.status === 'rejected') {
				errors.push('কমিশন লেজার');
			}

			if (errors.length > 0) {
				loadError = `কিছু তথ্য লোড করা যায়নি (${errors.join(', ')})। আবার চেষ্টা করুন।`;
				toast.error(loadError);
			}
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'ফিন্যান্স ডেটা লোড করা যায়নি';
			toast.error(loadError);
		} finally {
			loading = false;
		}
	}

	const pendingSettlementCount = $derived(
		summary?.pending_settlement_count ??
			settlements.filter((s) => s.status === 'pending' || s.status === 'processing').length
	);

	const pendingCashoutCount = $derived(
		summary?.pending_cashout_count ??
			cashouts.filter((c) => c.status === 'pending' || c.status === 'processing').length
	);

	const totalPaidOutCombined = $derived(
		(summary?.total_paid_out || 0) + (summary?.total_driver_paid_out || 0)
	);

	const settlementCounts = $derived({
		all: settlements.length,
		pending: settlements.filter((s) => s.status === 'pending').length,
		processing: settlements.filter((s) => s.status === 'processing').length,
		completed: settlements.filter((s) => s.status === 'completed').length,
		failed_rejected: settlements.filter((s) => s.status === 'failed' || s.status === 'rejected')
			.length,
		cancelled: settlements.filter((s) => s.status === 'cancelled').length
	});

	const cashoutCounts = $derived({
		all: cashouts.length,
		pending: cashouts.filter((c) => c.status === 'pending').length,
		processing: cashouts.filter((c) => c.status === 'processing').length,
		completed: cashouts.filter((c) => c.status === 'completed').length,
		failed_rejected: cashouts.filter((c) => c.status === 'failed' || c.status === 'rejected').length,
		cancelled: cashouts.filter((c) => c.status === 'cancelled').length
	});

	const currentStatusCounts = $derived(
		activeTab === 'settlements' ? settlementCounts : cashoutCounts
	);

	const filteredSettlements = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return settlements.filter((st) => {
			if (!matchesStatusFilter(st.status, statusFilter)) return false;
			if (!q) return true;
			return (
				(st.merchant_name || '').toLowerCase().includes(q) ||
				(st.account_number || '').toLowerCase().includes(q) ||
				(st.account_name || '').toLowerCase().includes(q) ||
				(st.reference_no || '').toLowerCase().includes(q) ||
				(st.failure_reason || '').toLowerCase().includes(q) ||
				(st.method || '').toLowerCase().includes(q)
			);
		});
	});

	const filteredCashouts = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return cashouts.filter((co) => {
			if (!matchesStatusFilter(co.status, statusFilter)) return false;
			if (!q) return true;
			return (
				(co.driver_name || '').toLowerCase().includes(q) ||
				(co.driver_phone || '').toLowerCase().includes(q) ||
				(co.account_number || '').toLowerCase().includes(q) ||
				(co.account_name || '').toLowerCase().includes(q) ||
				(co.reference_id || '').toLowerCase().includes(q) ||
				(co.method || '').toLowerCase().includes(q)
			);
		});
	});

	const filteredLedger = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return ledger;
		return ledger.filter(
			(row) =>
				(row.order_number || '').toLowerCase().includes(q) ||
				(row.merchant_name || '').toLowerCase().includes(q)
		);
	});

	const ledgerTotals = $derived.by(() => {
		let orderTotal = 0;
		let commissionTotal = 0;
		let merchantNetTotal = 0;
		for (const row of filteredLedger) {
			orderTotal += row.order_total || 0;
			commissionTotal += row.commission_amt || 0;
			merchantNetTotal += row.net_to_merchant || 0;
		}
		return { orderTotal, commissionTotal, merchantNetTotal };
	});

	async function copyText(text: string | null | undefined, key: string, label = 'নম্বর') {
		if (!text) return;
		try {
			await navigator.clipboard.writeText(text);
			copiedKey = key;
			toast.success(`${label} কপি করা হয়েছে: ${text}`);
			setTimeout(() => {
				if (copiedKey === key) copiedKey = null;
			}, 1800);
		} catch {
			toast.error('ক্লিপবোর্ডে কপি করা যায়নি');
		}
	}

	function generateSuggestedReference(method: string): string {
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

	function openPayoutModalForSettlement(st: MerchantSettlement) {
		payoutModal = {
			kind: 'settlement',
			id: st.id,
			recipientName: st.merchant_name,
			method: st.method,
			accountNumber: st.account_number || '',
			accountName: st.account_name || '',
			payablePaisa: getSettlementNet(st)
		};
		referenceInput = st.reference_no || '';
	}

	function openPayoutModalForCashout(co: DriverCashout) {
		payoutModal = {
			kind: 'cashout',
			id: co.id,
			recipientName: co.driver_name,
			method: co.method,
			accountNumber: co.account_number || '',
			accountName: co.account_name || '',
			payablePaisa: co.amount || 0
		};
		referenceInput = co.reference_id || '';
	}

	function openRejectModalForSettlement(st: MerchantSettlement) {
		rejectModal = {
			kind: 'settlement',
			id: st.id,
			recipientName: st.merchant_name,
			method: st.method,
			payablePaisa: getSettlementNet(st)
		};
		failureReasonInput = '';
	}

	function openRejectModalForCashout(co: DriverCashout) {
		rejectModal = {
			kind: 'cashout',
			id: co.id,
			recipientName: co.driver_name,
			method: co.method,
			payablePaisa: co.amount || 0
		};
		failureReasonInput = '';
	}

	function closeModals() {
		if (modalSubmitting) return;
		payoutModal = null;
		rejectModal = null;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && (payoutModal || rejectModal)) {
			closeModals();
		}
	}

	async function markProcessing(kind: 'settlement' | 'cashout', id: string) {
		actionBusyId = id;
		try {
			const endpoint =
				kind === 'settlement'
					? `/admin/finance/settlements/${id}`
					: `/admin/finance/driver-cashouts/${id}`;
			const res = await api.put(endpoint, { status: 'processing' });
			if (res.success) {
				toast.success(
					kind === 'settlement'
						? 'সেটেলমেন্ট প্রসেসিং হিসেবে আপডেট হয়েছে'
						: 'ক্যাশআউট প্রসেসিং হিসেবে আপডেট হয়েছে'
				);
				await loadFinance();
			} else {
				toast.error(res.error || res.message || 'স্ট্যাটাস আপডেট করা যায়নি');
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে');
		} finally {
			actionBusyId = null;
		}
	}

	async function confirmMarkPaid(e: SubmitEvent) {
		e.preventDefault();
		if (!payoutModal) return;
		const ref = referenceInput.trim();
		if (!ref) {
			toast.error('অনুগ্রহ করে ট্রানজেকশন রেফারেন্স / TrxID লিখুন');
			return;
		}
		modalSubmitting = true;
		try {
			if (payoutModal.kind === 'settlement') {
				const res = await api.put(`/admin/finance/settlements/${payoutModal.id}`, {
					status: 'completed',
					reference_no: ref
				});
				if (!res.success) {
					toast.error(res.error || res.message || 'সেটেলমেন্ট পেইড করা যায়নি');
					return;
				}
				toast.success(`${payoutModal.recipientName} — পে-আউট সম্পন্ন (TrxID: ${ref})`);
			} else {
				const res = await api.put(`/admin/finance/driver-cashouts/${payoutModal.id}`, {
					status: 'completed',
					reference_id: ref
				});
				if (!res.success) {
					toast.error(res.error || res.message || 'ক্যাশআউট পেইড করা যায়নি');
					return;
				}
				toast.success(`${payoutModal.recipientName} — ক্যাশআউট সম্পন্ন (TrxID: ${ref})`);
			}
			payoutModal = null;
			referenceInput = '';
			await loadFinance();
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'পে-আউট নিশ্চিত করতে সমস্যা হয়েছে');
		} finally {
			modalSubmitting = false;
		}
	}

	async function confirmRejectOrFail(e: SubmitEvent) {
		e.preventDefault();
		if (!rejectModal) return;
		const reason = failureReasonInput.trim();
		if (rejectModal.kind === 'cashout' && !reason) {
			toast.error('অনুগ্রহ করে ব্যর্থতার কারণ উল্লেখ করুন');
			return;
		}
		modalSubmitting = true;
		try {
			if (rejectModal.kind === 'settlement') {
				const res = await api.put(`/admin/finance/settlements/${rejectModal.id}`, {
					status: 'rejected',
					...(reason ? { failure_reason: reason } : {})
				});
				if (!res.success) {
					toast.error(res.error || res.message || 'সেটেলমেন্ট বাতিল করা যায়নি');
					return;
				}
				toast.success(`${rejectModal.recipientName} — সেটেলমেন্ট রিজেক্ট করা হয়েছে`);
			} else {
				const res = await api.put(`/admin/finance/driver-cashouts/${rejectModal.id}`, {
					status: 'failed',
					failure_reason: reason
				});
				if (!res.success) {
					toast.error(res.error || res.message || 'ক্যাশআউট ব্যর্থ মার্ক করা যায়নি');
					return;
				}
				toast.success(`${rejectModal.recipientName} — ক্যাশআউট ব্যর্থ হিসেবে মার্ক হয়েছে`);
			}
			rejectModal = null;
			failureReasonInput = '';
			await loadFinance();
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'অপারেশনটি ব্যর্থ হয়েছে');
		} finally {
			modalSubmitting = false;
		}
	}

	function escapeCsvCell(val: unknown): string {
		const str = String(val ?? '');
		if (str.includes(',') || str.includes('"') || str.includes('\n')) {
			return `"${str.replace(/"/g, '""')}"`;
		}
		return str;
	}

	function exportCurrentTabCsv() {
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

	function jumpTo(tab: TabKey, status: StatusFilter = 'all') {
		activeTab = tab;
		statusFilter = status;
	}

	const statusChips: { key: StatusFilter; label: string }[] = [
		{ key: 'all', label: 'সব' },
		{ key: 'pending', label: 'পেন্ডিং' },
		{ key: 'processing', label: 'প্রসেসিং' },
		{ key: 'completed', label: 'সম্পন্ন' },
		{ key: 'failed_rejected', label: 'রিজেক্ট/ব্যর্থ' },
		{ key: 'cancelled', label: 'বাতিলকৃত' }
	];

	onMount(loadFinance);
</script>

<svelte:head><title>ফিন্যান্স ও সেটেলমেন্ট | KAZI Admin</title></svelte:head>
<svelte:window onkeydown={handleKeydown} />

<div class="max-w-7xl mx-auto space-y-6 pb-10">
	<!-- Header -->
	<div class="flex items-start sm:items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2.5">
				<span
					class="w-10 h-10 rounded-2xl bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-violet-400 flex items-center justify-center shrink-0"
				>
					<Landmark class="w-5 h-5" />
				</span>
				ফিন্যান্স, লেজার ও পে-আউট সেন্টার
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				প্ল্যাটফর্ম GMV, কমিশন লেজার, মার্চেন্ট সেটেলমেন্ট এবং রাইডার ক্যাশআউট অনুমোদন
			</p>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={exportCurrentTabCsv}
				disabled={loading}
				class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
			>
				<Download class="w-3.5 h-3.5 mr-1.5" /> CSV এক্সপোর্ট
			</Button>
			<Button
				variant="outline"
				size="sm"
				onclick={loadFinance}
				disabled={loading}
				class="rounded-xl text-xs font-semibold cursor-pointer border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ
			</Button>
		</div>
	</div>

	{#if loadError}
		<div
			class="rounded-2xl border border-rose-200 dark:border-rose-500/30 bg-rose-50 dark:bg-rose-500/10 px-4 py-3 flex items-center justify-between gap-3 text-xs text-rose-700 dark:text-rose-300"
		>
			<div class="flex items-center gap-2">
				<AlertTriangle class="w-4 h-4 shrink-0" />
				<span>{loadError}</span>
			</div>
			<button
				type="button"
				onclick={loadFinance}
				class="font-bold underline hover:no-underline cursor-pointer shrink-0"
			>
				পুনরায় চেষ্টা
			</button>
		</div>
	{/if}

	<!-- 6 Clickable KPI Summary Cards -->
	{#if loading && !summary}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-3.5">
			{#each [1, 2, 3, 4, 5, 6] as i (i)}
				<div
					class="h-28 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 animate-pulse"
				>
					<div class="h-3 w-24 bg-slate-200 dark:bg-slate-800 rounded mb-3"></div>
					<div class="h-7 w-28 bg-slate-200 dark:bg-slate-800 rounded mb-2"></div>
					<div class="h-2.5 w-20 bg-slate-100 dark:bg-slate-800/70 rounded"></div>
				</div>
			{/each}
		</div>
	{:else}
		<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-3.5">
			<!-- 1. Total Delivered GMV -->
			<button
				type="button"
				onclick={() => jumpTo('ledger', 'all')}
				class="text-left group rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs hover:shadow-md hover:border-slate-300 dark:hover:border-slate-700 transition-all cursor-pointer"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">
						মোট ডেলিভার্ড GMV
					</span>
					<TrendingUp class="w-4 h-4 text-slate-400 dark:text-slate-500 group-hover:text-[#5B4DFF] transition-colors" />
				</div>
				<p class="text-xl font-black text-slate-900 dark:text-white mt-2 tracking-tight">
					{formatTaka(summary?.total_gmv)}
				</p>
				<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
					{(summary?.completed_orders || 0).toLocaleString('en-US')}টি সম্পন্ন অর্ডার
				</p>
			</button>

			<!-- 2. Total Commission -->
			<button
				type="button"
				onclick={() => jumpTo('ledger', 'all')}
				class="text-left group rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 shadow-xs hover:shadow-md hover:border-emerald-300 dark:hover:border-emerald-500/40 transition-all cursor-pointer {activeTab ===
				'ledger'
					? 'ring-2 ring-emerald-500/40'
					: ''}"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-emerald-700 dark:text-emerald-300">
						মোট কমিশন আয়
					</span>
					<Receipt class="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
				</div>
				<p class="text-xl font-black text-emerald-700 dark:text-emerald-300 mt-2 tracking-tight">
					{formatTaka(summary?.total_commission)}
				</p>
				<p class="text-[11px] text-emerald-600/90 dark:text-emerald-400/80 mt-1">
					কমিশন লেজার দেখুন →
				</p>
			</button>

			<!-- 3. Pending Merchant Settlements -->
			<button
				type="button"
				onclick={() => jumpTo('settlements', 'pending')}
				class="text-left group rounded-2xl border border-amber-200/80 dark:border-amber-500/25 bg-amber-50/50 dark:bg-amber-500/10 p-4 shadow-xs hover:shadow-md hover:border-amber-300 dark:hover:border-amber-500/40 transition-all cursor-pointer {activeTab ===
					'settlements' && statusFilter === 'pending'
					? 'ring-2 ring-amber-500/40'
					: ''}"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-amber-800 dark:text-amber-300">
						পেন্ডিং মার্চেন্ট সেটেলমেন্ট
					</span>
					<Store class="w-4 h-4 text-amber-600 dark:text-amber-400" />
				</div>
				<p class="text-xl font-black text-amber-700 dark:text-amber-300 mt-2 tracking-tight">
					{formatTaka(summary?.pending_settlements)}
				</p>
				<p class="text-[11px] font-semibold text-amber-700/90 dark:text-amber-400/80 mt-1">
					{pendingSettlementCount}টি রিকোয়েস্ট অপেক্ষমাণ
				</p>
			</button>

			<!-- 4. Pending Driver Cashouts -->
			<button
				type="button"
				onclick={() => jumpTo('cashouts', 'pending')}
				class="text-left group rounded-2xl border border-orange-200/80 dark:border-orange-500/25 bg-orange-50/50 dark:bg-orange-500/10 p-4 shadow-xs hover:shadow-md hover:border-orange-300 dark:hover:border-orange-500/40 transition-all cursor-pointer {activeTab ===
					'cashouts' && statusFilter === 'pending'
					? 'ring-2 ring-orange-500/40'
					: ''}"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-orange-800 dark:text-orange-300">
						পেন্ডিং রাইডার ক্যাশআউট
					</span>
					<Bike class="w-4 h-4 text-orange-600 dark:text-orange-400" />
				</div>
				<p class="text-xl font-black text-orange-700 dark:text-orange-300 mt-2 tracking-tight">
					{formatTaka(summary?.pending_driver_cashouts)}
				</p>
				<p class="text-[11px] font-semibold text-orange-700/90 dark:text-orange-400/80 mt-1">
					{pendingCashoutCount}টি ক্যাশআউট অপেক্ষমাণ
				</p>
			</button>

			<!-- 5. Total Paid Out (Merchant + Rider) -->
			<button
				type="button"
				onclick={() => jumpTo('settlements', 'completed')}
				class="text-left group rounded-2xl border border-sky-200/80 dark:border-sky-500/25 bg-sky-50/40 dark:bg-sky-500/10 p-4 shadow-xs hover:shadow-md hover:border-sky-300 dark:hover:border-sky-500/40 transition-all cursor-pointer"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-sky-800 dark:text-sky-300">
						মোট পরিশোধিত
					</span>
					<Banknote class="w-4 h-4 text-sky-600 dark:text-sky-400" />
				</div>
				<p class="text-xl font-black text-sky-700 dark:text-sky-300 mt-2 tracking-tight">
					{formatTaka(totalPaidOutCombined)}
				</p>
				<p class="text-[10px] text-sky-700/80 dark:text-sky-400/80 mt-1 truncate">
					মার্চেন্ট {formatTaka(summary?.total_paid_out)} · রাইডার {formatTaka(summary?.total_driver_paid_out)}
				</p>
			</button>

			<!-- 6. Customer Wallet Float -->
			<button
				type="button"
				onclick={() => loadFinance()}
				class="text-left group rounded-2xl border border-violet-200/80 dark:border-violet-500/25 bg-violet-50/40 dark:bg-violet-500/10 p-4 shadow-xs hover:shadow-md hover:border-violet-300 dark:hover:border-violet-500/40 transition-all cursor-pointer"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-[11px] font-semibold text-violet-800 dark:text-violet-300">
						কাস্টমার ওয়ালেট ফ্লোট
					</span>
					<Wallet class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
				</div>
				<p class="text-xl font-black text-[#5B4DFF] dark:text-violet-300 mt-2 tracking-tight">
					{formatTaka(summary?.wallet_float)}
				</p>
				<p class="text-[11px] text-violet-700/80 dark:text-violet-400/80 mt-1">
					প্ল্যাটফর্ম ওয়ালেট ব্যালেন্স
				</p>
			</button>
		</div>
	{/if}

	<!-- Main Workspace Card -->
	<Card
		class="rounded-3xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs"
	>
		<!-- 3 Clean Tabs -->
		<div
			class="border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50 px-4 pt-3 flex items-center gap-1.5 overflow-x-auto"
		>
			<button
				type="button"
				onclick={() => {
					activeTab = 'settlements';
				}}
				class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
				'settlements'
					? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
					: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
			>
				<Store class="w-4 h-4" />
				মার্চেন্ট সেটেলমেন্ট
				<span
					class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'settlements'
						? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
						: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
				>
					{settlements.length}
				</span>
				{#if settlementCounts.pending > 0}
					<span
						class="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300"
					>
						{settlementCounts.pending} পেন্ডিং
					</span>
				{/if}
			</button>

			<button
				type="button"
				onclick={() => {
					activeTab = 'cashouts';
				}}
				class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
				'cashouts'
					? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
					: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
			>
				<Bike class="w-4 h-4" />
				রাইডার ক্যাশআউট
				<span
					class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'cashouts'
						? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
						: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
				>
					{cashouts.length}
				</span>
				{#if cashoutCounts.pending > 0}
					<span
						class="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-orange-100 text-orange-700 dark:bg-orange-500/20 dark:text-orange-300"
					>
						{cashoutCounts.pending} পেন্ডিং
					</span>
				{/if}
			</button>

			<button
				type="button"
				onclick={() => {
					activeTab = 'ledger';
				}}
				class="inline-flex items-center gap-2 px-4 py-2.5 text-xs font-bold rounded-t-xl border-b-2 transition-colors whitespace-nowrap cursor-pointer {activeTab ===
				'ledger'
					? 'border-[#5B4DFF] text-[#5B4DFF] dark:text-violet-400 bg-white dark:bg-slate-900'
					: 'border-transparent text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'}"
			>
				<Receipt class="w-4 h-4" />
				কমিশন লেজার
				<span
					class="px-2 py-0.5 rounded-full text-[10px] font-bold {activeTab === 'ledger'
						? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300'
						: 'bg-slate-200/80 text-slate-600 dark:bg-slate-800 dark:text-slate-400'}"
				>
					{ledger.length}
				</span>
			</button>
		</div>

		<!-- Search & Status Filter Toolbar -->
		<div
			class="p-4 border-b border-slate-100 dark:border-slate-800 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
		>
			<div class="relative flex-1 max-w-md">
				<Search
					class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
				/>
				<input
					type="text"
					bind:value={searchQuery}
					placeholder={activeTab === 'settlements'
						? 'মার্চেন্ট, অ্যাকাউন্ট নম্বর, রেফারেন্স খুঁজুন...'
						: activeTab === 'cashouts'
							? 'রাইডার নাম, ফোন, অ্যাকাউন্ট বা TrxID খুঁজুন...'
							: 'অর্ডার নম্বর বা মার্চেন্ট নাম খুঁজুন...'}
					class="w-full h-10 pl-9 pr-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF]"
				/>
				{#if searchQuery.trim()}
					<button
						type="button"
						onclick={() => (searchQuery = '')}
						aria-label="সার্চ মুছুন"
						class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-800 cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>

			{#if activeTab !== 'ledger'}
				<div class="flex items-center flex-wrap gap-1.5">
					{#each statusChips as chip (chip.key)}
						{@const count = currentStatusCounts[chip.key]}
						<button
							type="button"
							onclick={() => (statusFilter = chip.key)}
							class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold transition-all cursor-pointer border {statusFilter ===
							chip.key
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
								: 'bg-white dark:bg-slate-950 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							{chip.label}
							<span
								class="text-[10px] px-1.5 py-0.5 rounded-full {statusFilter === chip.key
									? 'bg-white/20 text-white'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400'}"
							>
								{count}
							</span>
						</button>
					{/each}
				</div>
			{:else}
				<div class="flex items-center flex-wrap gap-2 text-xs">
					<span
						class="px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 font-semibold"
					>
						অর্ডার: {filteredLedger.length}টি
					</span>
					<span
						class="px-3 py-1.5 rounded-xl bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 font-bold"
					>
						মোট কমিশন: {formatTaka(ledgerTotals.commissionTotal)}
					</span>
				</div>
			{/if}
		</div>

		<!-- Tab Content -->
		<CardContent class="p-0">
			{#if loading && settlements.length === 0 && cashouts.length === 0 && ledger.length === 0}
				<div class="py-16 flex flex-col items-center justify-center gap-3 text-slate-400">
					<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
					<p class="text-xs font-semibold">ফিন্যান্স ডেটা লোড হচ্ছে...</p>
				</div>
			{:else if activeTab === 'settlements'}
				<!-- TAB 1: MERCHANT SETTLEMENTS -->
				{#if filteredSettlements.length === 0}
					<div class="py-16 px-6 text-center space-y-2">
						<Store class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
							কোনো মার্চেন্ট সেটেলমেন্ট পাওয়া যায়নি
						</p>
						<p class="text-xs text-slate-400 dark:text-slate-500">
							ফিল্টার পরিবর্তন করুন অথবা রিফ্রেশ বাটনে ক্লিক করুন
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each filteredSettlements as st (st.id)}
							{@const methodInfo = getMethodBadgeStyle(st.method)}
							{@const statusInfo = getStatusBadge(st.status)}
							{@const netAmount = getSettlementNet(st)}
							{@const isActionable = st.status === 'pending' || st.status === 'processing'}
							<div
								class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col lg:flex-row lg:items-center justify-between gap-4"
							>
								<div class="space-y-2 min-w-0 flex-1">
									<div class="flex items-center flex-wrap gap-2">
										<h3 class="text-sm font-bold text-slate-900 dark:text-white truncate">
											{st.merchant_name}
										</h3>
										<Badge variant="outline" class="text-[11px] font-bold {statusInfo.cls}">
											{statusInfo.label}
										</Badge>
										<Badge variant="outline" class="text-[11px] font-semibold {methodInfo.cls}">
											{methodInfo.label}
										</Badge>
									</div>

									<!-- Amounts breakdown -->
									<div class="flex items-center flex-wrap gap-x-4 gap-y-1 text-xs">
										<span
											class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 font-black font-mono text-sm"
										>
											নেট প্রদেয়: {formatTaka(netAmount)}
										</span>
										<span class="text-slate-600 dark:text-slate-400">
											মোট: <strong class="font-mono text-slate-800 dark:text-slate-200"
												>{formatTaka(st.amount)}</strong
											>
										</span>
										{#if (st.fee || 0) > 0}
											<span class="text-rose-600 dark:text-rose-400">
												ফি: <strong class="font-mono">-{formatTaka(st.fee)}</strong>
											</span>
										{/if}
									</div>

									<!-- Account details + Copy + Reference + Timestamp -->
									<div
										class="flex items-center flex-wrap gap-x-4 gap-y-1.5 text-[11px] text-slate-500 dark:text-slate-400"
									>
										{#if st.account_number}
											<span
												class="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 font-mono font-semibold"
											>
												<CreditCard class="w-3.5 h-3.5 text-slate-400" />
												{st.account_number}
												<button
													type="button"
													onclick={() => copyText(st.account_number, `st-acc-${st.id}`, 'অ্যাকাউন্ট নম্বর')}
													title="অ্যাকাউন্ট নম্বর কপি করুন"
													class="p-0.5 rounded hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-300 cursor-pointer"
												>
													{#if copiedKey === `st-acc-${st.id}`}
														<Check class="w-3.5 h-3.5 text-emerald-500" />
													{:else}
														<Copy class="w-3.5 h-3.5" />
													{/if}
												</button>
											</span>
										{/if}
										{#if st.account_name}
											<span>অ্যাকাউন্ট নাম: <strong class="text-slate-700 dark:text-slate-200">{st.account_name}</strong></span>
										{/if}
										{#if st.reference_no}
											<span class="inline-flex items-center gap-1 font-mono text-emerald-700 dark:text-emerald-400">
												TrxID: <strong>{st.reference_no}</strong>
												<button
													type="button"
													onclick={() => copyText(st.reference_no, `st-ref-${st.id}`, 'TrxID')}
													title="TrxID কপি করুন"
													class="p-0.5 rounded hover:bg-emerald-100 dark:hover:bg-emerald-500/20 cursor-pointer"
												>
													{#if copiedKey === `st-ref-${st.id}`}
														<Check class="w-3 h-3" />
													{:else}
														<Copy class="w-3 h-3" />
													{/if}
												</button>
											</span>
										{/if}
										<span class="inline-flex items-center gap-1">
											<Clock class="w-3 h-3" /> অনুরোধ: {formatDateTime(st.requested_at)}
										</span>
										{#if st.completed_at}
											<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
												<CheckCircle2 class="w-3 h-3" /> সম্পন্ন: {formatDateTime(st.completed_at)}
											</span>
										{/if}
									</div>

									{#if st.failure_reason}
										<div
											class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg border text-[11px] {st.status ===
											'cancelled'
												? 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300'
												: 'bg-rose-50 dark:bg-rose-500/15 border-rose-200/80 dark:border-rose-500/30 text-rose-700 dark:text-rose-300'}"
										>
											<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
											<span>
												{st.status === 'cancelled'
													? 'বাতিলের কারণ'
													: st.status === 'failed'
														? 'ব্যর্থতার কারণ'
														: 'রিজেক্টের কারণ'}: {st.failure_reason}
											</span>
										</div>
									{/if}
								</div>

								<!-- Actions -->
								{#if isActionable}
									<div class="flex items-center flex-wrap gap-2 shrink-0">
										{#if st.status === 'pending'}
											<Button
												size="sm"
												variant="outline"
												disabled={actionBusyId === st.id}
												onclick={() => markProcessing('settlement', st.id)}
												class="rounded-xl text-xs font-bold cursor-pointer border-sky-200 dark:border-sky-500/30 text-sky-700 dark:text-sky-300 bg-sky-50/70 dark:bg-sky-500/10 hover:bg-sky-100 dark:hover:bg-sky-500/20"
											>
												{#if actionBusyId === st.id}
													<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
												{:else}
													<PlayCircle class="w-3.5 h-3.5 mr-1" />
												{/if}
												প্রসেসিং
											</Button>
										{/if}
										<Button
											size="sm"
											disabled={actionBusyId === st.id}
											onclick={() => openPayoutModalForSettlement(st)}
											class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
										>
											<CheckCircle2 class="w-3.5 h-3.5 mr-1" /> পেইড মার্ক করুন
										</Button>
										<Button
											size="sm"
											variant="outline"
											disabled={actionBusyId === st.id}
											onclick={() => openRejectModalForSettlement(st)}
											class="rounded-xl text-xs font-bold cursor-pointer border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15"
										>
											<XCircle class="w-3.5 h-3.5 mr-1" /> বাতিল/রিজেক্ট
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{:else if activeTab === 'cashouts'}
				<!-- TAB 2: RIDER CASHOUTS -->
				{#if filteredCashouts.length === 0}
					<div class="py-16 px-6 text-center space-y-2">
						<Bike class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
							কোনো রাইডার ক্যাশআউট রিকোয়েস্ট পাওয়া যায়নি
						</p>
						<p class="text-xs text-slate-400 dark:text-slate-500">
							রাইডাররা ক্যাশআউট রিকোয়েস্ট করলে এখানে প্রদর্শিত হবে
						</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100 dark:divide-slate-800">
						{#each filteredCashouts as co (co.id)}
							{@const methodInfo = getMethodBadgeStyle(co.method)}
							{@const statusInfo = getStatusBadge(co.status)}
							{@const isActionable = co.status === 'pending' || co.status === 'processing'}
							<div
								class="p-4 sm:p-5 hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors flex flex-col lg:flex-row lg:items-center justify-between gap-4"
							>
								<div class="space-y-2 min-w-0 flex-1">
									<div class="flex items-center flex-wrap gap-2">
										<h3 class="text-sm font-bold text-slate-900 dark:text-white">
											{co.driver_name}
										</h3>
										{#if co.driver_phone}
											<a
												href="tel:{co.driver_phone}"
												class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-slate-800 text-[11px] font-semibold text-slate-700 dark:text-slate-300 hover:text-[#5B4DFF] dark:hover:text-violet-400 transition-colors"
											>
												<Phone class="w-3 h-3" /> {co.driver_phone}
											</a>
										{/if}
										<Badge variant="outline" class="text-[11px] font-bold {statusInfo.cls}">
											{statusInfo.label}
										</Badge>
										<Badge variant="outline" class="text-[11px] font-semibold {methodInfo.cls}">
											{methodInfo.label}
										</Badge>
									</div>

									<div class="flex items-center flex-wrap gap-3">
										<span
											class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-orange-500/10 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300 font-black font-mono text-sm"
										>
											ক্যাশআউট: {formatTaka(co.amount)}
										</span>
										{#if co.account_number}
											<span
												class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-slate-100 dark:bg-slate-800 text-xs font-mono font-semibold text-slate-700 dark:text-slate-200"
											>
												<CreditCard class="w-3.5 h-3.5 text-slate-400" />
												{co.account_number}
												<button
													type="button"
													onclick={() => copyText(co.account_number, `co-acc-${co.id}`, 'অ্যাকাউন্ট নম্বর')}
													title="অ্যাকাউন্ট নম্বর কপি করুন"
													class="p-0.5 rounded hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-500 dark:text-slate-300 cursor-pointer"
												>
													{#if copiedKey === `co-acc-${co.id}`}
														<Check class="w-3.5 h-3.5 text-emerald-500" />
													{:else}
														<Copy class="w-3.5 h-3.5" />
													{/if}
												</button>
											</span>
										{/if}
									</div>

									<div
										class="flex items-center flex-wrap gap-x-4 gap-y-1 text-[11px] text-slate-500 dark:text-slate-400"
									>
										{#if co.account_name}
											<span>অ্যাকাউন্ট নাম: <strong class="text-slate-700 dark:text-slate-200">{co.account_name}</strong></span>
										{/if}
										{#if co.reference_id}
											<span class="inline-flex items-center gap-1 font-mono text-emerald-700 dark:text-emerald-400">
												TrxID: <strong>{co.reference_id}</strong>
												<button
													type="button"
													onclick={() => copyText(co.reference_id, `co-ref-${co.id}`, 'TrxID')}
													title="TrxID কপি করুন"
													class="p-0.5 rounded hover:bg-emerald-100 dark:hover:bg-emerald-500/20 cursor-pointer"
												>
													{#if copiedKey === `co-ref-${co.id}`}
														<Check class="w-3 h-3" />
													{:else}
														<Copy class="w-3 h-3" />
													{/if}
												</button>
											</span>
										{/if}
										<span class="inline-flex items-center gap-1">
											<Clock class="w-3 h-3" /> রিকোয়েস্ট: {formatDateTime(co.created_at)}
										</span>
										{#if co.processed_at}
											<span class="inline-flex items-center gap-1 text-emerald-600 dark:text-emerald-400">
												<CheckCircle2 class="w-3 h-3" /> প্রসেসড: {formatDateTime(co.processed_at)}
											</span>
										{/if}
									</div>

									{#if co.failure_reason}
										<div
											class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-rose-50 dark:bg-rose-500/15 border border-rose-200/80 dark:border-rose-500/30 text-[11px] text-rose-700 dark:text-rose-300"
										>
											<AlertTriangle class="w-3.5 h-3.5 shrink-0" />
											<span>{co.status === 'cancelled' ? 'বাতিলের কারণ' : 'ব্যর্থতার কারণ'}: {co.failure_reason}</span>
										</div>
									{/if}
								</div>

								{#if isActionable}
									<div class="flex items-center flex-wrap gap-2 shrink-0">
										{#if co.status === 'pending'}
											<Button
												size="sm"
												variant="outline"
												disabled={actionBusyId === co.id}
												onclick={() => markProcessing('cashout', co.id)}
												class="rounded-xl text-xs font-bold cursor-pointer border-sky-200 dark:border-sky-500/30 text-sky-700 dark:text-sky-300 bg-sky-50/70 dark:bg-sky-500/10 hover:bg-sky-100 dark:hover:bg-sky-500/20"
											>
												{#if actionBusyId === co.id}
													<Loader2 class="w-3.5 h-3.5 mr-1 animate-spin" />
												{:else}
													<PlayCircle class="w-3.5 h-3.5 mr-1" />
												{/if}
												প্রসেসিং
											</Button>
										{/if}
										<Button
											size="sm"
											disabled={actionBusyId === co.id}
											onclick={() => openPayoutModalForCashout(co)}
											class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
										>
											<CheckCircle2 class="w-3.5 h-3.5 mr-1" /> পেইড মার্ক করুন
										</Button>
										<Button
											size="sm"
											variant="outline"
											disabled={actionBusyId === co.id}
											onclick={() => openRejectModalForCashout(co)}
											class="rounded-xl text-xs font-bold cursor-pointer border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15"
										>
											<XCircle class="w-3.5 h-3.5 mr-1" /> ব্যর্থ/বাতিল
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{:else}
				<!-- TAB 3: COMMISSION LEDGER TABLE -->
				{#if filteredLedger.length === 0}
					<div class="py-16 px-6 text-center space-y-2">
						<Receipt class="w-10 h-10 mx-auto text-slate-300 dark:text-slate-700" />
						<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
							কোনো কমিশন লেজার এন্ট্রি পাওয়া যায়নি
						</p>
						<p class="text-xs text-slate-400 dark:text-slate-500">
							অর্ডার ডেলিভার্ড হলে কমিশন লেজার স্বয়ংক্রিয়ভাবে যুক্ত হবে
						</p>
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-left border-collapse">
							<thead>
								<tr
									class="border-b border-slate-200 dark:border-slate-800 bg-slate-50/80 dark:bg-slate-950/60 text-[11px] font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider"
								>
									<th class="px-4 py-3">অর্ডার নং</th>
									<th class="px-4 py-3">মার্চেন্ট</th>
									<th class="px-4 py-3 text-right">অর্ডার মোট</th>
									<th class="px-4 py-3 text-center">কমিশন হার</th>
									<th class="px-4 py-3 text-right">কমিশন আয়</th>
									<th class="px-4 py-3 text-right">মার্চেন্ট নেট</th>
									<th class="px-4 py-3 text-right">তারিখ</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-xs">
								{#each filteredLedger as row (row.id)}
									<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
										<td class="px-4 py-3.5 font-mono font-bold whitespace-nowrap">
											{#if row.order_id}
												<a
													href="/admin/orders/{row.order_id}"
													class="inline-flex items-center gap-1 text-[#5B4DFF] dark:text-violet-400 hover:underline"
												>
													#{row.order_number}
													<ExternalLink class="w-3 h-3" />
												</a>
											{:else}
												<span class="text-slate-900 dark:text-white">#{row.order_number}</span>
											{/if}
										</td>
										<td class="px-4 py-3.5 font-semibold text-slate-800 dark:text-slate-200">
											{row.merchant_name}
										</td>
										<td class="px-4 py-3.5 text-right font-mono font-semibold text-slate-800 dark:text-slate-200">
											{formatTaka(row.order_total)}
										</td>
										<td class="px-4 py-3.5 text-center">
											<span
												class="inline-flex px-2 py-0.5 rounded-full text-[11px] font-bold bg-violet-100 text-[#5B4DFF] dark:bg-violet-500/20 dark:text-violet-300"
											>
												{Number(row.commission_rate || 0).toFixed(1)}%
											</span>
										</td>
										<td class="px-4 py-3.5 text-right">
											<span class="font-mono font-bold text-emerald-700 dark:text-emerald-400">
												{formatTaka(row.commission_amt)}
											</span>
											{#if (row.tax_on_commission || 0) > 0}
												<span class="block text-[10px] text-slate-400">
													ট্যাক্স: {formatTaka(row.tax_on_commission)}
												</span>
											{/if}
										</td>
										<td class="px-4 py-3.5 text-right font-mono font-bold text-slate-900 dark:text-white">
											{formatTaka(row.net_to_merchant)}
										</td>
										<td class="px-4 py-3.5 text-right text-[11px] text-slate-500 dark:text-slate-400 whitespace-nowrap">
											{formatDateTime(row.created_at)}
										</td>
									</tr>
								{/each}
							</tbody>
							<tfoot>
								<tr
									class="border-t-2 border-slate-200 dark:border-slate-700 bg-slate-50/90 dark:bg-slate-950/70 text-xs font-black"
								>
									<td colspan="2" class="px-4 py-3 text-slate-700 dark:text-slate-300">
										মোট ({filteredLedger.length}টি এন্ট্রি)
									</td>
									<td class="px-4 py-3 text-right font-mono text-slate-900 dark:text-white">
										{formatTaka(ledgerTotals.orderTotal)}
									</td>
									<td class="px-4 py-3 text-center text-slate-400">—</td>
									<td class="px-4 py-3 text-right font-mono text-emerald-700 dark:text-emerald-400">
										{formatTaka(ledgerTotals.commissionTotal)}
									</td>
									<td class="px-4 py-3 text-right font-mono text-slate-900 dark:text-white">
										{formatTaka(ledgerTotals.merchantNetTotal)}
									</td>
									<td class="px-4 py-3"></td>
								</tr>
							</tfoot>
						</table>
					</div>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Payout Confirmation Modal (TrxID / Reference) -->
{#if payoutModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="মডাল বন্ধ করুন"
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="payout-modal-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
			>
				<div>
					<h2 id="payout-modal-title" class="text-base font-black text-slate-900 dark:text-white">
						পে-আউট নিশ্চিত করুন
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{payoutModal.kind === 'settlement' ? 'মার্চেন্ট সেটেলমেন্ট' : 'রাইডার ক্যাশআউট'} — ট্রানজেকশন রেফারেন্স যুক্ত করুন
					</p>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label="বন্ধ করুন"
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={confirmMarkPaid} class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-emerald-200/80 dark:border-emerald-500/25 bg-emerald-50/50 dark:bg-emerald-500/10 p-4 space-y-2"
				>
					<div class="flex items-center justify-between gap-2">
						<span class="text-xs font-bold text-slate-800 dark:text-slate-200">
							{payoutModal.recipientName}
						</span>
						<Badge variant="outline" class="text-[11px] font-bold {getMethodBadgeStyle(payoutModal.method).cls}">
							{getMethodBadgeStyle(payoutModal.method).label}
						</Badge>
					</div>
					<p class="text-2xl font-black font-mono text-emerald-700 dark:text-emerald-300">
						{formatTaka(payoutModal.payablePaisa)}
					</p>
					{#if payoutModal.accountNumber}
						<div class="flex items-center justify-between gap-2 pt-1 text-xs text-slate-600 dark:text-slate-300">
							<span class="font-mono font-semibold">
								অ্যাকাউন্ট: {payoutModal.accountNumber}
								{#if payoutModal.accountName}
									({payoutModal.accountName})
								{/if}
							</span>
							<button
								type="button"
								onclick={() => copyText(payoutModal?.accountNumber, 'modal-acc', 'অ্যাকাউন্ট নম্বর')}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-[11px] font-semibold cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-700"
							>
								{#if copiedKey === 'modal-acc'}
									<Check class="w-3 h-3 text-emerald-500" /> কপি হয়েছে
								{:else}
									<Copy class="w-3 h-3" /> কপি
								{/if}
							</button>
						</div>
					{/if}
				</div>

				<div class="space-y-1.5">
					<div class="flex items-center justify-between gap-2">
						<label
							for="payout-trx-input"
							class="text-xs font-bold text-slate-700 dark:text-slate-300"
						>
							ট্রানজেকশন রেফারেন্স / TrxID <span class="text-rose-500">*</span>
						</label>
						<button
							type="button"
							onclick={() => {
								if (payoutModal) referenceInput = generateSuggestedReference(payoutModal.method);
							}}
							class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] dark:text-violet-400 hover:underline cursor-pointer"
						>
							<Sparkles class="w-3 h-3" /> অটো-সাজেশন বসান
						</button>
					</div>
					<input
						id="payout-trx-input"
						type="text"
						bind:value={referenceInput}
						required
						placeholder="যেমন: BKA8X92K4L বা ব্যাংক রেফারেন্স নং"
						class="w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/30 focus:border-emerald-500"
					/>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						bKash, Nagad বা ব্যাংক ট্রান্সফারের আসল TrxID লিখলে অডিট ও হিসাব মিলাতে সুবিধা হবে।
					</p>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={modalSubmitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						বাতিল
					</Button>
					<Button
						type="submit"
						disabled={modalSubmitting}
						class="rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if modalSubmitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						পেইড নিশ্চিত করুন
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}

<!-- Reject Settlement / Fail Cashout Modal -->
{#if rejectModal}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="মডাল বন্ধ করুন"
			onclick={closeModals}
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
		></button>
		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="reject-modal-title"
			class="relative z-10 w-full max-w-md rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div
				class="px-5 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
			>
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-5 h-5 text-rose-500" />
					<h2 id="reject-modal-title" class="text-base font-black text-slate-900 dark:text-white">
						{rejectModal.kind === 'settlement'
							? 'সেটেলমেন্ট বাতিল/রিজেক্ট করুন'
							: 'ক্যাশআউট ব্যর্থ মার্ক করুন'}
					</h2>
				</div>
				<button
					type="button"
					onclick={closeModals}
					aria-label="বন্ধ করুন"
					class="p-1.5 rounded-xl text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<form onsubmit={confirmRejectOrFail} class="p-5 space-y-4">
				<div
					class="rounded-2xl border border-rose-200/80 dark:border-rose-500/25 bg-rose-50/50 dark:bg-rose-500/10 p-3.5 text-xs text-rose-800 dark:text-rose-200 space-y-1"
				>
					<p class="font-bold">{rejectModal.recipientName}</p>
					<p>
						পরিমাণ: <strong class="font-mono">{formatTaka(rejectModal.payablePaisa)}</strong> · মাধ্যম:
						<strong>{rejectModal.method}</strong>
					</p>
				</div>

				<div class="space-y-2">
					<label
						for="reject-reason-input"
						class="text-xs font-bold text-slate-700 dark:text-slate-300 block"
					>
						{rejectModal.kind === 'cashout'
							? 'ব্যর্থতার কারণ *'
							: 'রিজেক্টের কারণ (Rejection Reason)'}
					</label>

					<div class="flex flex-wrap gap-1.5">
						{#each rejectModal.kind === 'cashout' ? cashoutFailPresets : settlementRejectPresets as preset (preset)}
							<button
								type="button"
								onclick={() => (failureReasonInput = preset)}
								class="px-2.5 py-1 rounded-lg text-[11px] font-semibold border transition-colors cursor-pointer {failureReasonInput ===
								preset
									? 'border-rose-400 dark:border-rose-500 bg-rose-50 dark:bg-rose-500/20 text-rose-700 dark:text-rose-200'
									: 'border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 hover:border-rose-300 dark:hover:border-rose-500/40'}"
							>
								{preset}
							</button>
						{/each}
					</div>

					<textarea
						id="reject-reason-input"
						rows="3"
						bind:value={failureReasonInput}
						required={rejectModal.kind === 'cashout'}
						placeholder={rejectModal.kind === 'cashout'
							? 'কেন ক্যাশআউট ব্যর্থ হলো তা লিখুন...'
							: 'রিজেক্ট করার কারণ লিখুন (ঐচ্ছিক, তবে সুপারিশকৃত)...'}
						class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-rose-500/30 focus:border-rose-500"
					></textarea>
				</div>

				<div class="flex items-center justify-end gap-2 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={closeModals}
						disabled={modalSubmitting}
						class="rounded-xl text-xs font-bold cursor-pointer dark:border-slate-700"
					>
						ফিরে যান
					</Button>
					<Button
						type="submit"
						disabled={modalSubmitting}
						class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer"
					>
						{#if modalSubmitting}
							<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<XCircle class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{rejectModal.kind === 'settlement' ? 'রিজেক্ট নিশ্চিত করুন' : 'ব্যর্থ মার্ক করুন'}
					</Button>
				</div>
			</form>
		</div>
	</div>
{/if}
