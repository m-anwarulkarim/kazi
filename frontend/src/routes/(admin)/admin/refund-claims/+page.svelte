<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Ticket,
		RefreshCw,
		Clock,
		CheckCircle2,
		XCircle,
		Search,
		TrendingDown,
		Download,
		Eye,
		Wallet,
		CreditCard,
		ExternalLink,
		MessageSquare,
		User,
		FileText,
		AlertTriangle
	} from 'lucide-svelte';

	interface UnifiedRefundItem {
		id: string;
		source: 'refund' | 'refund_claim' | string;
		refund_number?: string;
		order_id?: string | null;
		order_number?: string;
		order_total?: number; // paisa
		payment_method?: string | null;
		support_ticket_id?: string | null;
		user_id?: string;
		customer_name?: string;
		customer_phone?: string;
		customer_email?: string | null;
		amount: number; // paisa
		approved_amount?: number; // paisa
		reason: string;
		status: 'pending' | 'approved' | 'completed' | 'rejected' | string;
		refund_method?: 'wallet' | 'original' | string;
		review_notes?: string | null;
		reviewed_by?: string | null;
		reviewer_name?: string | null;
		processed_at?: string | null;
		created_at: string;
	}

	interface RefundStats {
		total: number;
		pending: number;
		approved: number;
		completed: number;
		rejected: number;
		total_refunded_paisa: number;
		pending_amount_paisa: number;
	}

	interface RefundListResponse {
		refunds: UnifiedRefundItem[];
		total: number;
		stats?: RefundStats;
	}

	const emptyStats: RefundStats = {
		total: 0,
		pending: 0,
		approved: 0,
		completed: 0,
		rejected: 0,
		total_refunded_paisa: 0,
		pending_amount_paisa: 0
	};

	let refunds = $state<UnifiedRefundItem[]>([]);
	let stats = $state<RefundStats>({ ...emptyStats });
	let loading = $state(true);

	let activeFilter = $state<'all' | 'pending' | 'approved' | 'completed' | 'rejected'>('all');
	let searchQuery = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	// Review modal state
	let reviewModalOpen = $state(false);
	let reviewTarget = $state<UnifiedRefundItem | null>(null);
	let reviewDecision = $state<'approved' | 'rejected'>('approved');
	let approvedAmountBDT = $state<number>(0);
	let reviewNotes = $state('');
	let submittingReview = $state(false);

	// Detail modal state
	let detailModalOpen = $state(false);
	let detailTarget = $state<UnifiedRefundItem | null>(null);

	function normalizeStatus(status: string): string {
		if (status === 'processed') return 'completed';
		return status || 'pending';
	}

	function computeFallbackStats(items: UnifiedRefundItem[]): RefundStats {
		const s: RefundStats = { ...emptyStats, total: items.length };
		for (const item of items) {
			const st = normalizeStatus(item.status);
			if (st === 'pending') {
				s.pending++;
				s.pending_amount_paisa += item.amount || 0;
			} else if (st === 'approved') {
				s.approved++;
				s.total_refunded_paisa += item.approved_amount || item.amount || 0;
			} else if (st === 'completed') {
				s.completed++;
				s.total_refunded_paisa += item.approved_amount || item.amount || 0;
			} else if (st === 'rejected') {
				s.rejected++;
			}
		}
		return s;
	}

	async function loadRefunds() {
		loading = true;
		try {
			const params = new URLSearchParams();
			params.set('limit', '100');
			if (activeFilter !== 'all') params.set('status', activeFilter);
			if (searchQuery.trim()) params.set('search', searchQuery.trim());

			const res = await api.get<UnifiedRefundItem[] | RefundListResponse>(
				`/admin/refund-claims?${params.toString()}`
			);
			if (res.success && res.data) {
				if (Array.isArray(res.data)) {
					refunds = res.data;
					stats = computeFallbackStats(res.data);
				} else {
					refunds = res.data.refunds ?? [];
					stats = res.data.stats ?? computeFallbackStats(refunds);
				}
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla
							? 'রিফান্ড ক্লেইম লোড করতে ব্যর্থ হয়েছে'
							: 'Failed to load refund claims')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'রিফান্ড ক্লেইম লোড করতে সমস্যা হয়েছে'
						: 'Error loading refund claims';
			toast.error(msg);
			refunds = [];
		} finally {
			loading = false;
		}
	}

	function setFilter(next: typeof activeFilter) {
		if (activeFilter === next) return;
		activeFilter = next;
		loadRefunds();
	}

	function handleSearchInput() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			loadRefunds();
		}, 300);
	}

	function clearFilters() {
		activeFilter = 'all';
		searchQuery = '';
		loadRefunds();
	}

	let displayedRefunds = $derived.by(() => {
		let list = [...refunds];
		if (activeFilter !== 'all') {
			list = list.filter((r) => normalizeStatus(r.status) === activeFilter);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.trim().toLowerCase();
			list = list.filter(
				(r) =>
					(r.refund_number ?? '').toLowerCase().includes(q) ||
					(r.order_number ?? r.order_id ?? '').toLowerCase().includes(q) ||
					(r.customer_name ?? '').toLowerCase().includes(q) ||
					(r.customer_phone ?? '').toLowerCase().includes(q) ||
					(r.reason ?? '').toLowerCase().includes(q)
			);
		}
		return list;
	});

	let completedTotal = $derived((stats.completed || 0) + (stats.approved || 0));

	let filterTabs = $derived([
		{ key: 'all' as const, label: t('ref_tab_all'), count: stats.total || 0 },
		{ key: 'pending' as const, label: t('ref_tab_pending'), count: stats.pending || 0 },
		{ key: 'approved' as const, label: t('ref_tab_approved'), count: stats.approved || 0 },
		{ key: 'completed' as const, label: t('ref_tab_completed'), count: stats.completed || 0 },
		{ key: 'rejected' as const, label: t('ref_tab_rejected'), count: stats.rejected || 0 }
	]);

	function openReviewModal(refund: UnifiedRefundItem, decision: 'approved' | 'rejected') {
		reviewTarget = refund;
		reviewDecision = decision;
		approvedAmountBDT = Math.max(1, Math.round((refund.amount || 0) / 100));
		reviewNotes = '';
		reviewModalOpen = true;
	}

	function openDetailModal(refund: UnifiedRefundItem) {
		detailTarget = refund;
		detailModalOpen = true;
	}

	async function submitReview() {
		if (!reviewTarget) return;

		const requestedBDT = Math.max(1, Math.round((reviewTarget.amount || 0) / 100));
		if (reviewDecision === 'approved') {
			const amt = Number(approvedAmountBDT);
			if (!Number.isFinite(amt) || amt < 1 || amt > requestedBDT) {
				toast.error(
					i18n.isBangla
						? `অনুমোদিত পরিমাণ ৳১ থেকে ৳${formatNumber(requestedBDT)} এর মধ্যে হতে হবে`
						: `Approved amount must be between ৳1 and ৳${requestedBDT}`
				);
				return;
			}
		} else if (!reviewNotes.trim()) {
			toast.error(
				i18n.isBangla
					? 'প্রত্যাখ্যানের কারণ উল্লেখ করুন'
					: 'Please provide a reason for rejection'
			);
			return;
		}

		submittingReview = true;
		try {
			const payload: Record<string, unknown> = {
				status: reviewDecision,
				review_notes: reviewNotes.trim(),
				source: reviewTarget.source || 'refund'
			};
			if (reviewDecision === 'approved') {
				payload.approved_amount = Math.round(Number(approvedAmountBDT) * 100);
			}

			const res = await api.put(`/admin/refund-claims/${reviewTarget.id}/review`, payload);
			if (res.success) {
				toast.success(
					reviewDecision === 'approved'
						? i18n.isBangla
							? 'রিফান্ড অনুমোদিত ও ওয়ালেটে ক্রেডিট করা হয়েছে!'
							: 'Refund approved and credited successfully!'
						: i18n.isBangla
							? 'রিফান্ড অনুরোধ প্রত্যাখ্যান করা হয়েছে'
							: 'Refund request rejected'
				);
				reviewModalOpen = false;
				reviewTarget = null;
				await loadRefunds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'রিফান্ড প্রক্রিয়াকরণ ব্যর্থ হয়েছে' : 'Failed to process refund')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'সার্ভার ত্রুটি ঘটেছে'
						: 'Server error occurred';
			toast.error(msg);
		} finally {
			submittingReview = false;
		}
	}

	function exportCSV() {
		if (displayedRefunds.length === 0) {
			toast.error(
				i18n.isBangla ? 'এক্সপোর্ট করার মতো কোনো ডেটা নেই' : 'No refund claims to export'
			);
			return;
		}
		const esc = (v: unknown) => `"${String(v ?? '').replace(/"/g, '""')}"`;
		const headers = [
			'Refund No',
			'Source',
			'Order No',
			'Customer Name',
			'Customer Phone',
			'Reason',
			'Requested (BDT)',
			'Approved (BDT)',
			'Method',
			'Status',
			'Review Notes',
			'Created At'
		];
		const rows = displayedRefunds.map((r) => [
			r.refund_number || r.id.slice(0, 8).toUpperCase(),
			r.source || 'refund',
			r.order_number || r.order_id || '',
			r.customer_name || '',
			r.customer_phone || '',
			r.reason || '',
			((r.amount || 0) / 100).toFixed(2),
			((r.approved_amount || 0) / 100).toFixed(2),
			r.refund_method || 'wallet',
			normalizeStatus(r.status),
			r.review_notes || '',
			r.created_at || ''
		]);

		const csv = '\uFEFF' + [headers.map(esc).join(','), ...rows.map((r) => r.map(esc).join(','))].join('\n');
		const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `kazi-refund-claims-${new Date().toISOString().slice(0, 10)}.csv`;
		document.body.appendChild(a);
		a.click();
		document.body.removeChild(a);
		URL.revokeObjectURL(url);
		toast.success(i18n.isBangla ? 'CSV ফাইল ডাউনলোড হয়েছে' : 'CSV exported successfully');
	}

	function statusInfo(status: string): { label: string; cls: string } {
		const norm = normalizeStatus(status);
		const map: Record<string, { label: string; cls: string }> = {
			pending: {
				label: t('ref_tab_pending'),
				cls: 'bg-amber-50 text-amber-700 border-amber-200'
			},
			approved: {
				label: t('ref_tab_approved'),
				cls: 'bg-blue-50 text-blue-700 border-blue-200'
			},
			completed: {
				label: t('ref_tab_completed'),
				cls: 'bg-emerald-50 text-emerald-700 border-emerald-200'
			},
			rejected: {
				label: t('ref_tab_rejected'),
				cls: 'bg-rose-50 text-rose-700 border-rose-200'
			}
		};
		return map[norm] ?? { label: status, cls: 'bg-slate-50 text-slate-600 border-slate-200' };
	}

	function formatDate(iso?: string | null, withTime = false): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		const loc = i18n.locale === 'bn' ? 'bn-BD' : 'en-US';
		return withTime
			? d.toLocaleString(loc, { dateStyle: 'medium', timeStyle: 'short' })
			: d.toLocaleDateString(loc, { day: '2-digit', month: 'short', year: 'numeric' });
	}

	function formatBDTFromPaisa(paisa?: number | null): string {
		return formatPrice(Math.round((paisa || 0) / 100));
	}

	onMount(loadRefunds);
</script>

<svelte:head>
	<title>{t('ref_page_title')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-start gap-3">
			<div
				class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
			>
				<Ticket class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
					{t('ref_heading')}
				</h1>
				<p class="text-xs sm:text-sm text-slate-500 mt-0.5">{t('ref_subtitle')}</p>
			</div>
		</div>
		<div class="flex items-center gap-2 self-start sm:self-auto">
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-9 px-3.5 text-xs font-semibold gap-1.5 cursor-pointer"
				onclick={exportCSV}
				disabled={loading || displayedRefunds.length === 0}
			>
				<Download class="w-3.5 h-3.5 text-slate-600" />
				{t('ref_export_csv')}
			</Button>
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-9 px-3.5 text-xs font-semibold gap-1.5 cursor-pointer"
				onclick={loadRefunds}
				disabled={loading}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- 4 KPI Cards -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<button
			type="button"
			onclick={() => setFilter('all')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer shadow-xs {activeFilter === 'all'
				? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/15'
				: 'border-slate-200/80 hover:border-slate-300'}"
		>
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('ref_stat_total')}
				</span>
				<div
					class="w-8 h-8 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
				>
					<Ticket class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-slate-900 font-mono">
				{formatNumber(stats.total || 0)}
			</div>
		</button>

		<button
			type="button"
			onclick={() => setFilter('pending')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer shadow-xs {activeFilter === 'pending'
				? 'border-amber-400 ring-2 ring-amber-100'
				: 'border-slate-200/80 hover:border-amber-300'}"
		>
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('ref_stat_pending')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center">
					<Clock class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-amber-600 font-mono">
				{formatNumber(stats.pending || 0)}
			</div>
			{#if (stats.pending || 0) > 0}
				<span class="text-[11px] text-amber-600 font-semibold flex items-center gap-1.5 mt-1">
					<span class="w-1.5 h-1.5 rounded-full bg-amber-500 animate-ping"></span>
					{t('ref_stat_pending_hint')}
				</span>
			{/if}
		</button>

		<button
			type="button"
			onclick={() => setFilter('completed')}
			class="p-5 rounded-2xl bg-white border text-left transition-all cursor-pointer shadow-xs {activeFilter === 'completed'
				? 'border-emerald-400 ring-2 ring-emerald-100'
				: 'border-slate-200/80 hover:border-emerald-300'}"
		>
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('ref_stat_completed')}
				</span>
				<div
					class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center"
				>
					<CheckCircle2 class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-emerald-600 font-mono">
				{formatNumber(completedTotal)}
			</div>
		</button>

		<div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
			<div class="flex items-center justify-between mb-2.5">
				<span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
					{t('ref_stat_total_amount')}
				</span>
				<div class="w-8 h-8 rounded-xl bg-rose-50 text-rose-500 flex items-center justify-center">
					<TrendingDown class="w-4 h-4" />
				</div>
			</div>
			<div class="text-2xl sm:text-3xl font-black text-rose-600 font-mono">
				{formatBDTFromPaisa(stats.total_refunded_paisa)}
			</div>
			<div class="text-[11px] text-slate-400 mt-1">{t('ref_stat_amount_sub')}</div>
		</div>
	</div>

	<!-- Filter & Table Card -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<div
			class="p-4 border-b border-slate-100 flex flex-col lg:flex-row lg:items-center justify-between gap-3"
		>
			<!-- Status Filter Tabs -->
			<div class="flex items-center gap-1.5 flex-wrap">
				{#each filterTabs as tab (tab.key)}
					<button
						type="button"
						onclick={() => setFilter(tab.key)}
						class="px-3 py-1.5 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-1.5 {activeFilter === tab.key
							? 'bg-[#5B4DFF] text-white shadow-xs'
							: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
					>
						<span>{tab.label}</span>
						<span
							class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {activeFilter === tab.key
								? 'bg-white/20 text-white'
								: 'bg-white text-slate-500'}"
						>
							{formatNumber(tab.count)}
						</span>
					</button>
				{/each}
			</div>

			<!-- Search -->
			<div class="flex items-center gap-2">
				<div class="relative flex-1 sm:flex-initial">
					<Search
						class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
					/>
					<label for="ref-search-input" class="sr-only">{t('search')}</label>
					<input
						id="ref-search-input"
						bind:value={searchQuery}
						oninput={handleSearchInput}
						type="text"
						placeholder={t('ref_search_ph')}
						class="pl-9 pr-3 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] focus:bg-white w-full sm:w-64 transition-all"
					/>
				</div>
				{#if activeFilter !== 'all' || searchQuery.trim()}
					<Button
						variant="ghost"
						size="sm"
						class="h-8 px-2.5 text-xs text-slate-500 hover:text-slate-800 rounded-xl cursor-pointer"
						onclick={clearFilters}
					>
						{t('ord_clear_filters')}
					</Button>
				{/if}
			</div>
		</div>

		{#if loading}
			<div class="py-20 text-center">
				<div
					class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
				></div>
				<p class="text-xs text-slate-500">{t('loading')}</p>
			</div>
		{:else if displayedRefunds.length === 0}
			<div class="py-20 text-center space-y-2.5 px-4">
				<Ticket class="w-12 h-12 text-slate-300 mx-auto" />
				<p class="text-sm font-bold text-slate-700">{t('ref_empty_title')}</p>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">{t('ref_empty_sub')}</p>
			</div>
		{:else}
			<div class="overflow-x-auto">
				<Table.Root class="w-full">
					<Table.Header class="bg-slate-50/80 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_number')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_order')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_customer')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3">
								{t('ref_col_reason')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_amount')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_method')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_status')}
							</Table.Head>
							<Table.Head class="text-[11px] font-bold text-slate-600 px-3 py-3 whitespace-nowrap">
								{t('ref_col_date')}
							</Table.Head>
							<Table.Head
								class="text-[11px] font-bold text-slate-600 px-3 py-3 text-right whitespace-nowrap"
							>
								{t('ref_col_action')}
							</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each displayedRefunds as r (r.id)}
							{@const st = statusInfo(r.status)}
							{@const normStatus = normalizeStatus(r.status)}
							{@const isPartial =
								(r.approved_amount ?? 0) > 0 && (r.approved_amount ?? 0) !== (r.amount ?? 0)}
							<Table.Row class="hover:bg-slate-50/70 transition-colors border-b border-slate-100/80">
								<!-- Refund No + Source -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									<div class="font-mono text-xs font-bold text-slate-800">
										{r.refund_number || r.id.slice(0, 8).toUpperCase()}
									</div>
									<span
										class="inline-flex items-center mt-1 px-1.5 py-0.5 rounded-md text-[10px] font-semibold {r.source === 'refund_claim'
											? 'bg-violet-50 text-[#5B4DFF] border border-violet-200/70'
											: 'bg-slate-100 text-slate-600 border border-slate-200/70'}"
									>
										{r.source === 'refund_claim'
											? t('ref_source_ticket')
											: t('ref_source_direct')}
									</span>
								</Table.Cell>

								<!-- Order -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									{#if r.order_id}
										<a
											href="/admin/orders/{r.order_id}"
											class="inline-flex items-center gap-1 font-mono text-xs font-bold text-[#5B4DFF] hover:underline"
										>
											{r.order_number || r.order_id.slice(0, 8)}
											<ExternalLink class="w-3 h-3 opacity-70" />
										</a>
									{:else}
										<span class="font-mono text-xs font-semibold text-slate-600">
											{r.order_number || '—'}
										</span>
									{/if}
									{#if (r.order_total ?? 0) > 0}
										<div class="text-[10px] text-slate-400 font-mono mt-0.5">
											{formatBDTFromPaisa(r.order_total)}
										</div>
									{/if}
								</Table.Cell>

								<!-- Customer -->
								<Table.Cell class="px-3 py-3 align-middle">
									<div class="text-xs font-semibold text-slate-800 max-w-[140px] truncate">
										{r.customer_name || '—'}
									</div>
									{#if r.customer_phone}
										<div class="text-[10px] text-slate-400 font-mono mt-0.5">
											{r.customer_phone}
										</div>
									{/if}
								</Table.Cell>

								<!-- Reason & Notes -->
								<Table.Cell class="px-3 py-3 align-middle max-w-[200px]">
									<p class="text-xs text-slate-700 truncate" title={r.reason}>
										{r.reason || '—'}
									</p>
									{#if r.review_notes}
										<p
											class="text-[10px] text-slate-400 truncate mt-0.5"
											title={r.review_notes}
										>
											{r.review_notes}
										</p>
									{/if}
								</Table.Cell>

								<!-- Amount -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									<div class="font-mono font-black text-xs text-slate-900">
										{formatBDTFromPaisa(r.amount)}
									</div>
									{#if isPartial}
										<div class="text-[10px] font-mono font-bold text-emerald-600 mt-0.5">
											{t('ref_tab_approved')}: {formatBDTFromPaisa(r.approved_amount)}
										</div>
									{/if}
								</Table.Cell>

								<!-- Method -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									<Badge
										variant="outline"
										class="border-slate-200 text-slate-600 text-[10px] font-semibold gap-1"
									>
										{#if r.refund_method === 'original'}
											<CreditCard class="w-3 h-3 text-slate-500" />
											{t('ref_method_original')}
										{:else}
											<Wallet class="w-3 h-3 text-[#5B4DFF]" />
											{t('ref_method_wallet')}
										{/if}
									</Badge>
								</Table.Cell>

								<!-- Status -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									<Badge class="{st.cls} border text-[10px] font-bold">{st.label}</Badge>
								</Table.Cell>

								<!-- Date -->
								<Table.Cell class="px-3 py-3 align-middle whitespace-nowrap">
									<span class="text-[11px] text-slate-500 font-mono">
										{formatDate(r.created_at)}
									</span>
								</Table.Cell>

								<!-- Actions -->
								<Table.Cell class="px-3 py-3 align-middle text-right whitespace-nowrap">
									{#if normStatus === 'pending'}
										<div class="inline-flex items-center gap-1.5">
											<button
												type="button"
												onclick={() => openReviewModal(r, 'approved')}
												class="px-2.5 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold transition-colors cursor-pointer"
											>
												{t('ref_btn_approve')}
											</button>
											<button
												type="button"
												onclick={() => openReviewModal(r, 'rejected')}
												class="px-2.5 py-1.5 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200 text-[11px] font-bold transition-colors cursor-pointer"
											>
												{t('ref_btn_reject')}
											</button>
										</div>
									{:else}
										<button
											type="button"
											onclick={() => openDetailModal(r)}
											class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] font-bold transition-colors cursor-pointer"
										>
											<Eye class="w-3 h-3" />
											{t('ref_btn_view')}
										</button>
									{/if}
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			</div>
		{/if}
	</div>
</div>

<!-- Approve / Reject Review Modal -->
<Dialog.Root bind:open={reviewModalOpen}>
	<Dialog.Content class="sm:max-w-lg rounded-2xl p-6 bg-white">
		{#if reviewTarget}
			{@const reqBDT = Math.max(1, Math.round((reviewTarget.amount || 0) / 100))}
			<Dialog.Header>
				<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
					{#if reviewDecision === 'approved'}
						<CheckCircle2 class="w-5 h-5 text-emerald-600" />
						{t('ref_modal_approve_title')}
					{:else}
						<XCircle class="w-5 h-5 text-rose-600" />
						{t('ref_modal_reject_title')}
					{/if}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-500">
					{reviewTarget.refund_number || reviewTarget.id.slice(0, 8).toUpperCase()}
				</Dialog.Description>
			</Dialog.Header>

			<div class="space-y-4 mt-2">
				<!-- Summary strip -->
				<div class="grid grid-cols-3 gap-2.5 p-3.5 rounded-xl bg-slate-50 border border-slate-200/80">
					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">{t('ref_col_order')}</div>
						<div class="text-xs font-mono font-bold text-[#5B4DFF] mt-0.5 truncate">
							{reviewTarget.order_number || reviewTarget.order_id?.slice(0, 8) || '—'}
						</div>
					</div>
					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">{t('ref_col_customer')}</div>
						<div class="text-xs font-bold text-slate-800 mt-0.5 truncate">
							{reviewTarget.customer_name || '—'}
						</div>
					</div>
					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('ref_requested_amt')}
						</div>
						<div class="text-sm font-mono font-black text-slate-900 mt-0.5">
							{formatPrice(reqBDT)}
						</div>
					</div>
				</div>

				<!-- Reason preview -->
				<div class="p-3 rounded-xl bg-slate-50/70 border border-slate-100 text-xs text-slate-700">
					<span class="font-bold text-slate-500 block text-[11px] mb-1">
						{t('ref_col_reason')}:
					</span>
					{reviewTarget.reason || '—'}
				</div>

				{#if reviewDecision === 'approved'}
					<div>
						<label
							for="ref-approved-amount"
							class="block text-xs font-bold text-slate-700 mb-1.5"
						>
							{t('ref_approved_amt_label')}
						</label>
						<input
							id="ref-approved-amount"
							type="number"
							min={1}
							max={reqBDT}
							step={1}
							bind:value={approvedAmountBDT}
							class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-sm font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						/>
						<p class="text-[11px] text-slate-400 mt-1">{t('ref_approved_amt_hint')}</p>
					</div>

					<div
						class="flex items-start gap-2.5 p-3 rounded-xl bg-blue-50 border border-blue-200/80 text-xs text-blue-800"
					>
						<Wallet class="w-4 h-4 text-blue-600 shrink-0 mt-0.5" />
						<span>{t('ref_wallet_auto_notice')}</span>
					</div>
				{:else}
					<div
						class="flex items-start gap-2.5 p-3 rounded-xl bg-rose-50 border border-rose-200/80 text-xs text-rose-800"
					>
						<AlertTriangle class="w-4 h-4 text-rose-600 shrink-0 mt-0.5" />
						<span>
							{i18n.isBangla
								? 'প্রত্যাখ্যানের পর গ্রাহক রিভিউ নোট দেখতে পারবেন। অনুগ্রহ করে স্পষ্ট কারণ লিখুন।'
								: 'Please provide a clear reason for rejecting this refund request.'}
						</span>
					</div>
				{/if}

				<div>
					<label for="ref-review-notes" class="block text-xs font-bold text-slate-700 mb-1.5">
						{t('ref_review_notes_label')}
						{#if reviewDecision === 'rejected'}
							<span class="text-rose-500">*</span>
						{/if}
					</label>
					<textarea
						id="ref-review-notes"
						rows="3"
						bind:value={reviewNotes}
						placeholder={t('ref_review_notes_ph')}
						class="w-full p-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] resize-none"
					></textarea>
				</div>
			</div>

			<Dialog.Footer class="mt-4 flex items-center justify-end gap-2">
				<Button
					variant="outline"
					class="rounded-xl text-xs cursor-pointer"
					onclick={() => (reviewModalOpen = false)}
					disabled={submittingReview}
				>
					{t('cancel')}
				</Button>
				<Button
					class="rounded-xl text-xs font-bold text-white cursor-pointer {reviewDecision === 'approved'
						? 'bg-emerald-600 hover:bg-emerald-700'
						: 'bg-rose-600 hover:bg-rose-700'}"
					onclick={submitReview}
					disabled={submittingReview}
				>
					{#if submittingReview}
						<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{/if}
					{reviewDecision === 'approved' ? t('ref_confirm_approve') : t('ref_confirm_reject')}
				</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- Read-only Detail Modal -->
<Dialog.Root bind:open={detailModalOpen}>
	<Dialog.Content class="sm:max-w-lg rounded-2xl p-6 bg-white">
		{#if detailTarget}
			{@const st = statusInfo(detailTarget.status)}
			<Dialog.Header>
				<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
					<FileText class="w-5 h-5 text-[#5B4DFF]" />
					{t('ref_modal_detail_title')}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-500 flex items-center gap-2 mt-1">
					<span class="font-mono font-bold text-slate-700">
						{detailTarget.refund_number || detailTarget.id}
					</span>
					<Badge class="{st.cls} border text-[10px] font-bold">{st.label}</Badge>
				</Dialog.Description>
			</Dialog.Header>

			<div class="space-y-4 mt-2 text-xs">
				<div class="grid grid-cols-2 gap-3 p-3.5 rounded-xl bg-slate-50 border border-slate-200/80">
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('ref_requested_amt')}
						</span>
						<span class="text-sm font-mono font-black text-slate-900">
							{formatBDTFromPaisa(detailTarget.amount)}
						</span>
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('ref_approved_amt_label')}
						</span>
						<span class="text-sm font-mono font-black text-emerald-600">
							{(detailTarget.approved_amount ?? 0) > 0
								? formatBDTFromPaisa(detailTarget.approved_amount)
								: '—'}
						</span>
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('ref_col_order')}
						</span>
						{#if detailTarget.order_id}
							<a
								href="/admin/orders/{detailTarget.order_id}"
								class="inline-flex items-center gap-1 font-mono font-bold text-[#5B4DFF] hover:underline mt-0.5"
							>
								{detailTarget.order_number || detailTarget.order_id.slice(0, 8)}
								<ExternalLink class="w-3 h-3" />
							</a>
						{:else}
							<span class="font-mono font-semibold text-slate-700">
								{detailTarget.order_number || '—'}
							</span>
						{/if}
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('ref_col_method')}
						</span>
						<span class="font-semibold text-slate-700">
							{detailTarget.refund_method === 'original'
								? t('ref_method_original')
								: t('ref_method_wallet')}
						</span>
					</div>
				</div>

				<!-- Customer Info -->
				<div class="flex items-start gap-2.5 p-3 rounded-xl border border-slate-200/80">
					<User class="w-4 h-4 text-slate-400 mt-0.5 shrink-0" />
					<div class="space-y-0.5 min-w-0">
						<div class="font-bold text-slate-800">{detailTarget.customer_name || '—'}</div>
						{#if detailTarget.customer_phone}
							<div class="font-mono text-slate-500">{detailTarget.customer_phone}</div>
						{/if}
						{#if detailTarget.customer_email}
							<div class="text-slate-500 truncate">{detailTarget.customer_email}</div>
						{/if}
					</div>
				</div>

				<!-- Support Ticket link if present -->
				{#if detailTarget.support_ticket_id}
					<div
						class="flex items-center justify-between p-3 rounded-xl bg-violet-50/70 border border-violet-200/70"
					>
						<div class="flex items-center gap-2 text-[#5B4DFF] font-semibold">
							<MessageSquare class="w-4 h-4" />
							<span>{t('ref_source_ticket')}</span>
						</div>
						<a
							href="/admin/support-tickets?ticket={detailTarget.support_ticket_id}"
							class="inline-flex items-center gap-1 font-mono font-bold text-[#5B4DFF] hover:underline"
						>
							{detailTarget.support_ticket_id.slice(0, 8).toUpperCase()}
							<ExternalLink class="w-3 h-3" />
						</a>
					</div>
				{/if}

				<!-- Full Reason -->
				<div>
					<div class="text-[11px] font-bold text-slate-500 mb-1">{t('ref_col_reason')}</div>
					<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/70 text-slate-800 whitespace-pre-wrap">
						{detailTarget.reason || '—'}
					</div>
				</div>

				<!-- Review Notes -->
				{#if detailTarget.review_notes}
					<div>
						<div class="text-[11px] font-bold text-slate-500 mb-1">
							{t('ref_review_notes_label')}
						</div>
						<div class="p-3 rounded-xl bg-slate-50 border border-slate-200/70 text-slate-800 whitespace-pre-wrap">
							{detailTarget.review_notes}
						</div>
					</div>
				{/if}

				<!-- Audit meta -->
				<div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-slate-100 text-[11px] text-slate-500">
					<div>
						<span class="font-semibold">{t('ref_reviewed_by')}:</span>
						<span class="text-slate-700 font-bold ml-1">
							{detailTarget.reviewer_name || detailTarget.reviewed_by || '—'}
						</span>
					</div>
					<div class="font-mono">
						{formatDate(detailTarget.processed_at || detailTarget.created_at, true)}
					</div>
				</div>
			</div>

			<Dialog.Footer class="mt-4">
				<Button
					variant="outline"
					class="rounded-xl text-xs cursor-pointer"
					onclick={() => (detailModalOpen = false)}
				>
					{t('cancel')}
				</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
