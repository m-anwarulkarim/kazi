<script lang="ts">
	import type { FinanceSummary, MerchantSettlement, DriverCashout, CommissionLedgerRow, TabKey, StatusFilter } from './types';
	import { getSettlementNet, matchesStatusFilter } from './helpers';
	import { exportTabCsv } from './csv-export';
	import FinanceHeader from './_components/FinanceHeader.svelte';
	import FinanceKpiCards from './_components/FinanceKpiCards.svelte';
	import FinanceTabsToolbar from './_components/FinanceTabsToolbar.svelte';
	import SettlementsTable from './_components/SettlementsTable.svelte';
	import CashoutsTable from './_components/CashoutsTable.svelte';
	import CommissionLedgerTable from './_components/CommissionLedgerTable.svelte';
	import PayoutConfirmModal from './_components/PayoutConfirmModal.svelte';
	import RejectPayoutModal from './_components/RejectPayoutModal.svelte';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { toast } from 'svelte-sonner';
	import { Phone, AlertTriangle, Loader2 } from 'lucide-svelte';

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
				errors.push(i18n.isBangla ? 'সারাংশ' : 'Summary');
			}

			if (pRes.status === 'fulfilled' && pRes.value.success && Array.isArray(pRes.value.data)) {
				settlements = pRes.value.data;
			} else if (pRes.status === 'rejected') {
				errors.push(i18n.isBangla ? 'মার্চেন্ট সেটেলমেন্ট' : 'Settlements');
			}

			if (cRes.status === 'fulfilled' && cRes.value.success && Array.isArray(cRes.value.data)) {
				cashouts = cRes.value.data;
			} else if (cRes.status === 'rejected') {
				errors.push(i18n.isBangla ? 'রাইডার ক্যাশআউট' : 'Cashouts');
			}

			if (lRes.status === 'fulfilled' && lRes.value.success && Array.isArray(lRes.value.data)) {
				ledger = lRes.value.data;
			} else if (lRes.status === 'rejected') {
				errors.push(i18n.isBangla ? 'কমিশন লেজার' : 'Ledger');
			}

			if (errors.length > 0) {
				loadError = i18n.isBangla ? `কিছু তথ্য লোড করা যায়নি (${errors.join(', ')})। আবার চেষ্টা করুন।` : `Failed to load some data (${errors.join(', ')}). Please retry.`;
				toast.error(loadError);
			}
		} catch (err) {
			loadError = err instanceof Error ? err.message : (i18n.isBangla ? 'ফিন্যান্স ডেটা লোড করা যায়নি' : 'Failed to load finance data');
			toast.error(loadError);
		} finally {
			loading = false;
		}
	}

	const pendingSettlementCount = $derived(
		summary?.pending_settlement_count ??
			settlements.filter((s) => s.status === 'pending' || s.status === 'processing' || s.status === 'awaiting_second_approval').length
	);

	const pendingCashoutCount = $derived(
		summary?.pending_cashout_count ??
			cashouts.filter((c) => c.status === 'pending' || c.status === 'processing' || c.status === 'awaiting_second_approval').length
	);

	const totalPaidOutCombined = $derived(
		(summary?.total_paid_out || 0) + (summary?.total_driver_paid_out || 0)
	);

	const settlementCounts = $derived({
		all: settlements.length,
		pending: settlements.filter((s) => s.status === 'pending').length,
		processing: settlements.filter((s) => s.status === 'processing' || s.status === 'awaiting_second_approval').length,
		completed: settlements.filter((s) => s.status === 'completed').length,
		failed_rejected: settlements.filter((s) => s.status === 'failed' || s.status === 'rejected')
			.length,
		cancelled: settlements.filter((s) => s.status === 'cancelled').length
	});

	const cashoutCounts = $derived({
		all: cashouts.length,
		pending: cashouts.filter((c) => c.status === 'pending').length,
		processing: cashouts.filter((c) => c.status === 'processing' || c.status === 'awaiting_second_approval').length,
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

	async function copyText(text: string | null | undefined, key: string, label = (i18n.isBangla ? 'নম্বর' : 'Number')) {
		if (!text) return;
		try {
			await navigator.clipboard.writeText(text);
			copiedKey = key;
			toast.success(i18n.isBangla ? `${label} কপি করা হয়েছে: ${text}` : `${label} copied: ${text}`);
			setTimeout(() => {
				if (copiedKey === key) copiedKey = null;
			}, 1800);
		} catch {
			toast.error(i18n.isBangla ? 'ক্লিপবোর্ডে কপি করা যায়নি' : 'Failed to copy to clipboard');
		}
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
						? (i18n.isBangla ? 'সেটেলমেন্ট প্রসেসিং হিসেবে আপডেট হয়েছে' : 'Settlement updated to processing')
						: (i18n.isBangla ? 'ক্যাশআউট প্রসেসিং হিসেবে আপডেট হয়েছে' : 'Cashout updated to processing')
				);
				await loadFinance();
			} else {
				toast.error(res.error || res.message || (i18n.isBangla ? 'স্ট্যাটাস আপডেট করা যায়নি' : 'Failed to update status'));
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : (i18n.isBangla ? 'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে' : 'Status update failed'));
		} finally {
			actionBusyId = null;
		}
	}

	async function confirmMarkPaid(e: SubmitEvent) {
		e.preventDefault();
		if (!payoutModal) return;
		const ref = referenceInput.trim();
		if (!ref) {
			toast.error(i18n.isBangla ? 'অনুগ্রহ করে ট্রানজেকশন রেফারেন্স / TrxID লিখুন' : 'Please provide transaction reference / TrxID');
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
					toast.error(res.error || res.message || (i18n.isBangla ? 'সেটেলমেন্ট পেইড করা যায়নি' : 'Failed to mark settlement as paid'));
					return;
				}
				if ((res.data as any)?.awaiting_second_approval) {
					toast.info(i18n.isBangla ? `${payoutModal.recipientName} — প্রথম অনুমোদন হয়েছে। দ্বিতীয় একজন admin-কে অনুমোদন করতে হবে` : `${payoutModal.recipientName} — First approval recorded. Requires secondary admin approval.`);
				} else {
					toast.success(i18n.isBangla ? `${payoutModal.recipientName} — পে-আউট সম্পন্ন (TrxID: ${ref})` : `${payoutModal.recipientName} — Payout marked completed (TrxID: ${ref})`);
				}
			} else {
				const res = await api.put(`/admin/finance/driver-cashouts/${payoutModal.id}`, {
					status: 'completed',
					reference_id: ref
				});
				if (!res.success) {
					toast.error(res.error || res.message || (i18n.isBangla ? 'ক্যাশআউট পেইড করা যায়নি' : 'Failed to mark cashout as paid'));
					return;
				}
				if ((res.data as any)?.awaiting_second_approval) {
					toast.info(i18n.isBangla ? `${payoutModal.recipientName} — প্রথম অনুমোদন হয়েছে। দ্বিতীয় একজন admin-কে অনুমোদন করতে হবে` : `${payoutModal.recipientName} — First approval recorded. Requires secondary admin approval.`);
				} else {
					toast.success(i18n.isBangla ? `${payoutModal.recipientName} — ক্যাশআউট সম্পন্ন (TrxID: ${ref})` : `${payoutModal.recipientName} — Cashout marked completed (TrxID: ${ref})`);
				}
			}
			payoutModal = null;
			referenceInput = '';
			await loadFinance();
		} catch (err) {
			toast.error(err instanceof Error ? err.message : (i18n.isBangla ? 'পে-আউট নিশ্চিত করতে সমস্যা হয়েছে' : 'Failed to confirm payout'));
		} finally {
			modalSubmitting = false;
		}
	}

	async function confirmRejectOrFail(e: SubmitEvent) {
		e.preventDefault();
		if (!rejectModal) return;
		const reason = failureReasonInput.trim();
		if (rejectModal.kind === 'cashout' && !reason) {
			toast.error(i18n.isBangla ? 'অনুগ্রহ করে ব্যর্থতার কারণ উল্লেখ করুন' : 'Please provide reason for failure');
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
					toast.error(res.error || res.message || (i18n.isBangla ? 'সেটেলমেন্ট বাতিল করা যায়নি' : 'Failed to reject settlement'));
					return;
				}
				toast.success(i18n.isBangla ? `${rejectModal.recipientName} — সেটেলমেন্ট রিজেক্ট করা হয়েছে` : `${rejectModal.recipientName} — Settlement rejected`);
			} else {
				const res = await api.put(`/admin/finance/driver-cashouts/${rejectModal.id}`, {
					status: 'failed',
					failure_reason: reason
				});
				if (!res.success) {
					toast.error(res.error || res.message || (i18n.isBangla ? 'ক্যাশআউট ব্যর্থ মার্ক করা যায়নি' : 'Failed to mark cashout as failed'));
					return;
				}
				toast.success(i18n.isBangla ? `${rejectModal.recipientName} — ক্যাশআউট ব্যর্থ হিসেবে মার্ক হয়েছে` : `${rejectModal.recipientName} — Cashout marked as failed`);
			}
			rejectModal = null;
			failureReasonInput = '';
			await loadFinance();
		} catch (err) {
			toast.error(err instanceof Error ? err.message : (i18n.isBangla ? 'অপারেশনটি ব্যর্থ হয়েছে' : 'Operation failed'));
		} finally {
			modalSubmitting = false;
		}
	}

	function exportCurrentTabCsv() {
		exportTabCsv(activeTab, settlements, cashouts, filteredSettlements, filteredCashouts, filteredLedger);
	}

	function jumpTo(tab: TabKey, status: StatusFilter = 'all') {
		activeTab = tab;
		statusFilter = status;
	}

	onMount(loadFinance);
</script>

<svelte:head><title>{i18n.isBangla ? 'ফিন্যান্স ও সেটেলমেন্ট | KAZI Admin' : 'Finance & Settlements | KAZI Admin'}</title></svelte:head>
<svelte:window onkeydown={handleKeydown} />

<div class="max-w-7xl mx-auto space-y-6 pb-10">
	<!-- Header -->
	<FinanceHeader {loading} {loadFinance} {exportCurrentTabCsv} />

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
				{i18n.isBangla ? 'পুনরায় চেষ্টা' : 'Retry'}
			</button>
		</div>
	{/if}

	<!-- 6 Clickable KPI Summary Cards -->
	<FinanceKpiCards
		{summary}
		{settlements}
		{cashouts}
		{ledger}
		{loading}
		{activeTab}
		{statusFilter}
		{loadFinance}
		{pendingSettlementCount}
		{pendingCashoutCount}
		{totalPaidOutCombined}
		{jumpTo}
	/>

	<!-- Main Workspace Card -->
	<Card
		class="rounded-3xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-xs"
	>
		<FinanceTabsToolbar
			{settlements}
			{cashouts}
			{ledger}
			bind:activeTab
			bind:statusFilter
			bind:searchQuery
			{settlementCounts}
			{cashoutCounts}
			{currentStatusCounts}
			{filteredLedger}
			{ledgerTotals}
		/>

		<!-- Tab Content -->
		<CardContent class="p-0">
			{#if loading && settlements.length === 0 && cashouts.length === 0 && ledger.length === 0}
				<div class="py-16 flex flex-col items-center justify-center gap-3 text-slate-400">
					<Loader2 class="w-7 h-7 animate-spin text-[#5B4DFF]" />
					<p class="text-xs font-semibold">{i18n.isBangla ? 'ফিন্যান্স ডেটা লোড হচ্ছে...' : 'Loading finance data...'}</p>
				</div>
			{:else if activeTab === 'settlements'}
				<SettlementsTable
					{copiedKey}
					{actionBusyId}
					{filteredSettlements}
					{copyText}
					{openPayoutModalForSettlement}
					{openRejectModalForSettlement}
					{markProcessing}
				/>
			{:else if activeTab === 'cashouts'}
				<CashoutsTable
					{copiedKey}
					{actionBusyId}
					{filteredCashouts}
					{copyText}
					{openPayoutModalForCashout}
					{openRejectModalForCashout}
					{markProcessing}
				/>
			{:else}
				<CommissionLedgerTable {filteredLedger} {ledgerTotals} />
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Payout Confirmation Modal (TrxID / Reference) -->
<PayoutConfirmModal
	{copiedKey}
	{payoutModal}
	bind:referenceInput
	{modalSubmitting}
	{copyText}
	{closeModals}
	{confirmMarkPaid}
/>

<!-- Reject Settlement / Fail Cashout Modal -->
<RejectPayoutModal
	{modalSubmitting}
	{rejectModal}
	bind:failureReasonInput
	{closeModals}
	{confirmRejectOrFail}
/>
