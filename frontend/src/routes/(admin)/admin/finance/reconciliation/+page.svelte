<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatDateTimeInCountryTz } from '$lib/utils/country-time';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { toast } from 'svelte-sonner';
	import {
		PlayCircle,
		RefreshCw,
		Loader2,
		CheckCircle2,
		AlertTriangle,
		ShieldCheck,
		AlertCircle,
		Calendar,
		Download,
		ExternalLink,
		Search,
		Clock,
		Zap,
		Copy,
		Check,
		CircleDollarSign,
		Info,
		Layers
	} from 'lucide-svelte';
	import { bdt } from '$lib/utils/finance-ui';

	interface CheckItem {
		name: string;
		title: string;
		status: string; // ok | issues | skipped
		count: number;
		note?: string;
	}

	interface Issue {
		check: string;
		severity: string; // error | warning | info
		ref: string;
		entity_kind?: string; // order | ride | parcel | rider | journal | payout
		entity_ref?: string;
		detail: string;
		amount?: number;
		currency?: string;
	}

	interface Report {
		window_days: number;
		checks: CheckItem[];
		issues: Issue[];
		issue_count: number;
		truncated: boolean;
		generated_at: string;
		currency?: string;
	}

	interface Run {
		id: string;
		started_at: string;
		finished_at?: string;
		window_days: number;
		status: string;
		issue_count: number;
		trigger: string;
		report: Report;
	}

	const isBn = $derived(i18n.isBangla);

	// Core State
	let runs = $state<Run[]>([]);
	let selected = $state<Run | null>(null);
	let loading = $state(true);
	let running = $state(false);
	let error = $state<string | null>(null);

	// Filters & Controls
	let selectedWindow = $state(7);
	let settlingId = $state<string | null>(null);
	let copiedRef = $state<string | null>(null);
	let searchQuery = $state('');
	let filterSeverity = $state<'all' | 'error' | 'warning' | 'info'>('all');
	let filterCheck = $state<string>('all');

	// Explanations & Friendly Metadata for all 6 core audits
	const checkMeta: Record<string, { bnTitle: string; enTitle: string; bnDesc: string; enDesc: string; tip: string }> = {
		journal_balanced: {
			bnTitle: 'Double-Entry Journal Balance',
			enTitle: 'Double-Entry Journal Balance',
			bnDesc: 'Verifies every journal entry has debits exactly equal to credits',
			enDesc: 'Verifies every journal entry has debits exactly equal to credits',
			tip: 'If debits and credits do not match, re-audit the ledger journal entries.'
		},
		merchant_mirror: {
			bnTitle: 'Merchant Ledger vs Journal',
			enTitle: 'Merchant Ledger vs Journal',
			bnDesc: 'Matches merchant commission ledger with financial payable records',
			enDesc: 'Matches merchant commission ledger with financial payable records',
			tip: 'Cross-check merchant net commission and order balances.'
		},
		rider_mirror: {
			bnTitle: 'Rider Earnings vs Journal',
			enTitle: 'Rider Earnings vs Journal',
			bnDesc: 'Matches driver delivery & tips earning with payable journal lines',
			enDesc: 'Matches driver delivery & tips earning with payable journal lines',
			tip: 'Verify rider trip and delivery earnings entries.'
		},
		rider_cash: {
			bnTitle: 'Rider Cash Liability',
			enTitle: 'Rider Cash Liability',
			bnDesc: 'Ensures journal cash liability does not exceed physical collected cash',
			enDesc: 'Ensures journal cash liability does not exceed physical collected cash',
			tip: 'Reconcile rider cash-in-hand balances with cash deposit receipts.'
		},
		settlement_gaps: {
			bnTitle: 'Delivered Work Settlement',
			enTitle: 'Delivered Work Settlement',
			bnDesc: 'Ensures completed rides and delivered orders have settled journal records',
			enDesc: 'Ensures completed rides and delivered orders have settled journal records',
			tip: 'Click "Settle Now" to immediately settle orders with pending accounting.'
		},
		payouts_clearing: {
			bnTitle: 'Payouts Clearing Account',
			enTitle: 'Payouts Clearing Account',
			bnDesc: 'Verifies clearing balance matches pending merchant & rider cashout requests',
			enDesc: 'Verifies clearing balance matches pending merchant & rider cashout requests',
			tip: 'Verify holding escrow balances and processed withdrawal requests.'
		}
	};

	function fmt(d?: string) {
		return d ? formatDateTimeInCountryTz(d) : '—';
	}

	async function load() {
		loading = true;
		error = null;
		try {
			const res = await api.get<Run[]>('/admin/finance/reconciliation?limit=30');
			if (res.success && Array.isArray(res.data)) {
				runs = res.data;
				if (runs.length > 0) {
					// Auto-load full report of the first/selected run
					const target = selected ? runs.find((r) => r.id === selected?.id) || runs[0] : runs[0];
					await open(target);
				} else {
					selected = null;
				}
			} else {
				error = res.error || res.message || t('could_not_load');
			}
		} catch (e) {
			error = e instanceof Error ? e.message : String(e);
		} finally {
			loading = false;
		}
	}

	async function open(r: Run) {
		selected = r;
		try {
			const res = await api.get<Run>(`/admin/finance/reconciliation/${r.id}`);
			if (res.success && res.data) {
				selected = res.data;
				// Sync back to list
				const idx = runs.findIndex((x) => x.id === r.id);
				if (idx !== -1) runs[idx] = res.data;
			}
		} catch {
			/* keep copy */
		}
	}

	async function runNow() {
		running = true;
		try {
			const res = await api.post<Run>(`/admin/finance/reconciliation/run?window_days=${selectedWindow}`);
			if (res.success && res.data) {
				const count = res.data.issue_count;
				toast.success(
					count === 0
						? t('p4_all_records_reconciled_successfully')
						: t('p4_p0_issue_s_detected_during_audit', { p0: count })
				);
				selected = res.data;
				await load();
			} else {
				toast.error(res.error || res.message || 'Audit run failed');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Audit run failed');
		} finally {
			running = false;
		}
	}

	async function settleEntity(kind: string, id: string) {
		settlingId = id;
		try {
			const res = await api.post(`/admin/finance/reconciliation/settle/${kind}/${id}`);
			if (res.success) {
				toast.success(t('p4_settlement_succeeded'));
				await runNow();
			} else {
				toast.error(res.error || res.message || 'Settlement failed');
			}
		} catch (e) {
			toast.error(e instanceof Error ? e.message : 'Settlement failed');
		} finally {
			settlingId = null;
		}
	}

	function copyToClipboard(text: string) {
		navigator.clipboard.writeText(text);
		copiedRef = text;
		toast.success(t('p4_copied_to_clipboard'));
		setTimeout(() => {
			if (copiedRef === text) copiedRef = null;
		}, 2000);
	}

	function exportReportCSV() {
		if (!selected?.report) return;
		const rep = selected.report;
		const cc = rep.currency || country.current?.currency_code || 'BDT';
		const factor = country.current?.config?.minor_units_per_major ?? 100;
		const rows = [
			['Check', 'Severity', 'Entity Kind', 'Entity Ref', 'Internal ID', 'Detail', `Difference (${cc})`, 'Generated At']
		];
		for (const is of rep.issues || []) {
			rows.push([
				is.check,
				is.severity,
				is.entity_kind || '',
				is.entity_ref || '',
				is.ref,
				`"${(is.detail || '').replace(/"/g, '""')}"`,
				is.amount ? (is.amount / factor).toFixed(2) : '0.00',
				rep.generated_at || selected.started_at
			]);
		}
		const csvContent = 'data:text/csv;charset=utf-8,\uFEFF' + rows.map((e) => e.join(',')).join('\n');
		const encodedUri = encodeURI(csvContent);
		const link = document.createElement('a');
		link.setAttribute('href', encodedUri);
		link.setAttribute('download', `kazi-audit-reconciliation-${selected.id.slice(0, 8)}.csv`);
		document.body.appendChild(link);
		link.click();
		document.body.removeChild(link);
		toast.success(t('p4_report_exported_successfully'));
	}

	// Filtered issues list
	const filteredIssues = $derived.by(() => {
		if (!selected?.report?.issues) return [];
		let list = selected.report.issues;
		if (filterSeverity !== 'all') {
			list = list.filter((i) => i.severity === filterSeverity);
		}
		if (filterCheck !== 'all') {
			list = list.filter((i) => i.check === filterCheck);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase().trim();
			list = list.filter(
				(i) =>
					(i.ref && i.ref.toLowerCase().includes(q)) ||
					(i.entity_ref && i.entity_ref.toLowerCase().includes(q)) ||
					(i.detail && i.detail.toLowerCase().includes(q)) ||
					(i.check && i.check.toLowerCase().includes(q))
			);
		}
		return list;
	});

	// Total discrepancy sum in paisa
	const totalDiscrepancyPaisa = $derived.by(() => {
		if (!selected?.report?.issues) return 0;
		return selected.report.issues.reduce((sum, is) => sum + Math.abs(is.amount || 0), 0);
	});

	onMount(load);
</script>

<svelte:head>
	<title>{t('p4_financial_reconciliation')} — KAZI Admin</title>
</svelte:head>

<div class="p-4 sm:p-6 space-y-6 max-w-7xl mx-auto">
	<!-- Top Header & Actions -->
	<div class="flex flex-col md:flex-row md:items-center justify-between gap-4 bg-white dark:bg-slate-900 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 shadow-sm">
		<div>
			<div class="flex items-center gap-2.5">
				<div class="w-10 h-10 rounded-xl bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-800 flex items-center justify-center text-emerald-600 dark:text-emerald-400">
					<ShieldCheck class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl font-black text-slate-900 dark:text-white">
						{t('p4_financial_audit_reconciliation')}
					</h1>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('p4_daily_consistency_audit_comparing_ledger_lines')}
					</p>
				</div>
			</div>
		</div>

		<!-- Action Controls -->
		<div class="flex flex-wrap items-center gap-2.5">
			<!-- Window Days Selector -->
			<div class="flex items-center gap-1.5 bg-slate-50 dark:bg-slate-800/80 px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-300">
				<Calendar class="w-3.5 h-3.5 text-slate-500" />
				<span>{t('p4_window')}</span>
				<select
					bind:value={selectedWindow}
					class="bg-transparent font-bold focus:outline-none cursor-pointer text-emerald-700 dark:text-emerald-400"
				>
					<option value={1}>{t('p4_1_day_24h')}</option>
					<option value={7}>{t('p4_7_days_default')}</option>
					<option value={15}>{t('p4_15_days')}</option>
					<option value={30}>{t('p4_30_days')}</option>
					<option value={90}>{t('p4_90_days')}</option>
				</select>
			</div>

			<!-- Refresh -->
			<Button variant="outline" size="sm" onclick={load} disabled={loading} class="h-9">
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 {loading ? 'animate-spin' : ''}" />
				{t('p4_refresh')}
			</Button>

			<!-- Run Audit Now -->
			<Button
				size="sm"
				onclick={runNow}
				disabled={running}
				class="h-9 bg-emerald-600 hover:bg-emerald-700 text-white font-semibold shadow-sm shadow-emerald-500/20"
			>
				{#if running}
					<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{t('p4_auditing')}
				{:else}
					<PlayCircle class="w-3.5 h-3.5 mr-1.5" />
					{t('p4_run_audit_now')}
				{/if}
			</Button>
		</div>
	</div>

	{#if loading && runs.length === 0}
		<div class="flex flex-col items-center justify-center py-24 text-slate-500 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800">
			<Loader2 class="w-8 h-8 animate-spin text-emerald-600 mb-3" />
			<p class="text-sm font-semibold">{t('p4_loading_reconciliation_runs')}</p>
		</div>
	{:else if error}
		<Card class="border-rose-200 dark:border-rose-900/50 bg-rose-50/50 dark:bg-rose-950/20">
			<CardContent class="p-6 flex items-center gap-3 text-sm text-rose-600 dark:text-rose-400">
				<AlertCircle class="w-5 h-5 shrink-0" />
				<span>{error}</span>
			</CardContent>
		</Card>
	{:else if runs.length === 0}
		<Card class="bg-white dark:bg-slate-900 border-dashed border-2">
			<CardContent class="p-12 text-center space-y-3">
				<ShieldCheck class="w-12 h-12 text-slate-400 mx-auto" />
				<h3 class="text-base font-bold text-slate-800 dark:text-slate-200">
					{t('p4_no_reconciliation_runs_recorded_yet')}
				</h3>
				<p class="text-xs text-slate-500 max-w-md mx-auto">
					{t('p4_click_run_audit_now_to_trigger')}
				</p>
				<Button size="sm" onclick={runNow} disabled={running} class="bg-emerald-600 hover:bg-emerald-700 text-white mt-2">
					<PlayCircle class="w-4 h-4 mr-1.5" />
					{t('p4_run_first_audit')}
				</Button>
			</CardContent>
		</Card>
	{:else}
		<!-- TOP 4 OVERVIEW KPI CARDS -->
		{#if selected}
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
				<!-- KPI 1: System Health -->
				<div class="p-4 rounded-xl border transition-all {selected.issue_count === 0 ? 'bg-emerald-50/60 dark:bg-emerald-950/20 border-emerald-200 dark:border-emerald-800/50' : 'bg-rose-50/60 dark:bg-rose-950/20 border-rose-200 dark:border-rose-800/50'}">
					<div class="flex items-center justify-between">
						<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
							{t('p4_system_health')}
						</span>
						{#if selected.issue_count === 0}
							<div class="w-7 h-7 rounded-full bg-emerald-100 dark:bg-emerald-900/60 text-emerald-600 flex items-center justify-center">
								<ShieldCheck class="w-4 h-4" />
							</div>
						{:else}
							<div class="w-7 h-7 rounded-full bg-rose-100 dark:bg-rose-900/60 text-rose-600 flex items-center justify-center">
								<AlertTriangle class="w-4 h-4" />
							</div>
						{/if}
					</div>
					<div class="mt-2">
						<div class="text-lg font-black {selected.issue_count === 0 ? 'text-emerald-700 dark:text-emerald-400' : 'text-rose-700 dark:text-rose-400'}">
							{#if selected.issue_count === 0}
								{t('p4_100_balanced')}
							{:else}
								{t('p4_p0_issues_found', { p0: selected.issue_count })}
							{/if}
						</div>
						<p class="text-[11px] text-slate-500 mt-0.5">
							{selected.issue_count === 0
								? t('p4_all_ledger_lines_mirror_perfectly')
								: t('p4_discrepancies_require_attention')}
						</p>
					</div>
				</div>

				<!-- KPI 2: Total Discrepancy Amount -->
				<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800">
					<div class="flex items-center justify-between">
						<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
							{t('p4_total_discrepancy')}
						</span>
						<div class="w-7 h-7 rounded-full bg-amber-50 dark:bg-amber-950/60 text-amber-600 border border-amber-200 dark:border-amber-800 flex items-center justify-center">
							<CircleDollarSign class="w-4 h-4" />
						</div>
					</div>
					<div class="mt-2">
						<div class="text-lg font-black text-slate-900 dark:text-white">
							{bdt(totalDiscrepancyPaisa, selected.report?.currency || country.currencyCode)}
						</div>
						<p class="text-[11px] text-slate-500 mt-0.5">
							{totalDiscrepancyPaisa === 0
								? t('p4_zero_monetary_gap')
								: t('p4_net_unaligned_amount')}
						</p>
					</div>
				</div>

				<!-- KPI 3: Audited Scope & Trigger -->
				<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800">
					<div class="flex items-center justify-between">
						<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
							{t('p4_audit_scope')}
						</span>
						<div class="w-7 h-7 rounded-full bg-blue-50 dark:bg-blue-950/60 text-blue-600 border border-blue-200 dark:border-blue-800 flex items-center justify-center">
							<Calendar class="w-4 h-4" />
						</div>
					</div>
					<div class="mt-2">
						<div class="text-lg font-black text-slate-900 dark:text-white">
							{t('p4_past_p0_days', { p0: selected.window_days })}
						</div>
						<p class="text-[11px] text-slate-500 mt-0.5 capitalize">
							{selected.trigger === 'manual'
								? t('p4_manually_triggered')
								: t('p4_scheduled_daily')}
						</p>
					</div>
				</div>

				<!-- KPI 4: Last Timestamp & Run Status -->
				<div class="p-4 rounded-xl border bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800">
					<div class="flex items-center justify-between">
						<span class="text-xs font-bold text-slate-600 dark:text-slate-400 uppercase tracking-wider">
							{t('p4_audit_timestamp')}
						</span>
						<div class="w-7 h-7 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 flex items-center justify-center">
							<Clock class="w-4 h-4" />
						</div>
					</div>
					<div class="mt-2">
						<div class="text-xs font-bold text-slate-800 dark:text-slate-200 truncate">
							{fmt(selected.finished_at || selected.started_at)}
						</div>
						<div class="flex items-center gap-1.5 mt-1">
							<span class="w-2 h-2 rounded-full {selected.status === 'ok' ? 'bg-emerald-500' : selected.status === 'running' ? 'bg-amber-500 animate-pulse' : 'bg-rose-500'}"></span>
							<span class="text-[11px] text-slate-500 uppercase font-semibold">{selected.status}</span>
						</div>
					</div>
				</div>
			</div>
		{/if}

		<!-- MAIN SECTION: Left (Runs History) + Right (Audit Details & Actions) -->
		<div class="grid lg:grid-cols-12 gap-5">
			<!-- LEFT COLUMN: Run History List (4 Cols) -->
			<div class="lg:col-span-4 space-y-3">
				<div class="flex items-center justify-between px-1">
					<h3 class="text-xs font-bold uppercase tracking-wider text-slate-500">
						{t('p4_audit_history_runs')} ({runs.length})
					</h3>
					<span class="text-[11px] text-slate-400">{t('p4_latest_30')}</span>
				</div>

				<div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800/80 max-h-[38rem] overflow-y-auto shadow-sm">
					{#each runs as r (r.id)}
						<button
							class="w-full text-left p-3.5 transition-colors flex items-center justify-between gap-3 hover:bg-slate-50 dark:hover:bg-slate-800/50 {selected?.id === r.id ? 'bg-emerald-50/70 dark:bg-emerald-950/30 border-l-4 border-l-emerald-600 dark:border-l-emerald-400' : ''}"
							onclick={() => open(r)}
						>
							<div class="min-w-0">
								<div class="text-xs font-bold text-slate-800 dark:text-slate-200">
									{fmt(r.started_at)}
								</div>
								<div class="text-[11px] text-slate-500 mt-0.5 flex items-center gap-1.5 flex-wrap">
									<span>{r.trigger === 'manual' ? (t('p4_manual')) : (t('p4_auto'))}</span>
									<span>·</span>
									<span>{r.window_days} {t('p4_days')}</span>
									<span>·</span>
									<span class="uppercase text-[10px] font-semibold text-slate-400">{r.status}</span>
								</div>
							</div>

							<div>
								{#if r.issue_count === 0}
									<Badge class="bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800 text-[10px] font-bold">
										<Check class="w-3 h-3 mr-1" />
										{t('p4_ok')}
									</Badge>
								{:else}
									<Badge class="bg-rose-50 dark:bg-rose-950/60 text-rose-700 dark:text-rose-400 border border-rose-200 dark:border-rose-800 text-[10px] font-bold">
										<AlertTriangle class="w-3 h-3 mr-1" />
										{r.issue_count} {t('p4_issues')}
									</Badge>
								{/if}
							</div>
						</button>
					{/each}
				</div>
			</div>

			<!-- RIGHT COLUMN: Checks Breakdown + Detailed Issues Table (8 Cols) -->
			<div class="lg:col-span-8 space-y-5">
				{#if selected}
					<!-- 1. The 6 Core Audit Checks -->
					<Card class="bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
						<CardHeader class="p-4 pb-3 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between">
							<div>
								<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
									<Layers class="w-4 h-4 text-emerald-600" />
									{t('p4_core_consistency_checks')}
								</CardTitle>
								<p class="text-[11px] text-slate-500 mt-0.5">
									{t('p4_double_entry_rules_mirror_integrity_and')}
								</p>
							</div>
							<Badge variant="outline" class="text-[11px] font-bold text-slate-600 dark:text-slate-300">
								{selected.report?.checks?.filter((c) => c.status === 'ok').length || 0} / {selected.report?.checks?.length || 0} {t('p4_passed')}
							</Badge>
						</CardHeader>

						<CardContent class="p-4">
							<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
								{#each selected.report?.checks ?? [] as c (c.name)}
									{@const meta = checkMeta[c.name]}
									<div class="p-3 rounded-xl border transition-all {c.status === 'ok' ? 'bg-slate-50/70 dark:bg-slate-800/40 border-slate-200 dark:border-slate-800' : c.status === 'skipped' ? 'bg-slate-50/40 dark:bg-slate-900/40 border-dashed border-slate-200 dark:border-slate-800 text-slate-400' : 'bg-rose-50/60 dark:bg-rose-950/20 border-rose-200 dark:border-rose-900/60'}">
										<div class="flex items-start justify-between gap-2">
											<div class="flex items-start gap-2.5">
												{#if c.status === 'ok'}
													<CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400 mt-0.5 shrink-0" />
												{:else if c.status === 'skipped'}
													<span class="w-4 h-4 mt-0.5 shrink-0 text-slate-400 font-bold text-center">–</span>
												{:else}
													<AlertTriangle class="w-4 h-4 text-rose-600 dark:text-rose-400 mt-0.5 shrink-0" />
												{/if}
												<div class="min-w-0">
													<div class="text-xs font-bold text-slate-900 dark:text-slate-100 flex items-center gap-1.5">
														<span>{isBn && meta ? meta.bnTitle : c.title}</span>
													</div>
													<p class="text-[11px] text-slate-500 mt-0.5 leading-snug">
														{isBn && meta ? meta.bnDesc : meta?.enDesc || c.note || ''}
													</p>
												</div>
											</div>

											<div class="shrink-0">
												{#if c.status === 'ok'}
													<Badge class="bg-emerald-100/70 dark:bg-emerald-950/60 text-emerald-700 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800 text-[10px] font-bold">
														{t('p4_passed_2')}
													</Badge>
												{:else if c.status === 'skipped'}
													<span class="text-[10px] text-slate-400 font-semibold">{t('p4_skipped_2')}</span>
												{:else}
													<Badge class="bg-rose-100 dark:bg-rose-950/60 text-rose-700 dark:text-rose-400 border border-rose-200 dark:border-rose-800 text-[10px] font-bold">
														{c.count} {t('p4_issues_2')}
													</Badge>
												{/if}
											</div>
										</div>

										{#if c.count > 0 && meta?.tip}
											<div class="mt-2.5 pt-2 border-t border-rose-200/60 dark:border-rose-900/40 text-[11px] text-rose-700 dark:text-rose-400 flex items-start gap-1.5">
												<Info class="w-3.5 h-3.5 shrink-0 mt-0.5" />
												<span>{meta.tip}</span>
											</div>
										{/if}
									</div>
								{/each}
							</div>
						</CardContent>
					</Card>

					<!-- 2. Detailed Issues Table & Action Controls -->
					<Card class="bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden">
						<CardHeader class="p-4 pb-3 border-b border-slate-100 dark:border-slate-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
							<div>
								<CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
									<AlertCircle class="w-4 h-4 text-amber-600" />
									{t('p4_audit_findings_actionable_issues')}
									<Badge variant="outline" class="ml-1 text-[11px] font-semibold">
										{filteredIssues.length} {t('p4_records')}
									</Badge>
								</CardTitle>
								<p class="text-[11px] text-slate-500 mt-0.5">
									{t('p4_click_references_to_inspect_orders_directly')}
								</p>
							</div>

							<!-- Export CSV Button -->
							<Button
								variant="outline"
								size="sm"
								onclick={exportReportCSV}
								disabled={!selected.report?.issues || selected.report.issues.length === 0}
								class="h-8 text-xs font-semibold"
							>
								<Download class="w-3.5 h-3.5 mr-1.5 text-slate-500" />
								{t('p4_export_csv_2')}
							</Button>
						</CardHeader>

						<!-- Filters Bar -->
						{#if (selected.report?.issues ?? []).length > 0}
							<div class="p-3 bg-slate-50/70 dark:bg-slate-800/40 border-b border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2.5">
								<!-- Search Input -->
								<div class="relative flex-1 min-w-[160px] max-w-xs">
									<Search class="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-slate-400" />
									<Input
										type="text"
										placeholder={t('p4_search_ref_or_detail')}
										bind:value={searchQuery}
										class="pl-8 h-8 text-xs bg-white dark:bg-slate-900"
									/>
								</div>

								<!-- Severity Filter Tabs -->
								<div class="flex items-center gap-1 bg-white dark:bg-slate-900 p-0.5 rounded-lg border border-slate-200 dark:border-slate-700 text-[11px] font-semibold">
									<button
										class="px-2.5 py-1 rounded-md transition-colors {filterSeverity === 'all' ? 'bg-slate-800 dark:bg-slate-200 text-white dark:text-slate-900' : 'text-slate-500 hover:text-slate-900'}"
										onclick={() => (filterSeverity = 'all')}
									>
										{t('p4_all')}
									</button>
									<button
										class="px-2.5 py-1 rounded-md transition-colors {filterSeverity === 'error' ? 'bg-rose-600 text-white' : 'text-slate-500 hover:text-rose-600'}"
										onclick={() => (filterSeverity = 'error')}
									>
										{t('p4_errors')}
									</button>
									<button
										class="px-2.5 py-1 rounded-md transition-colors {filterSeverity === 'warning' ? 'bg-amber-600 text-white' : 'text-slate-500 hover:text-amber-600'}"
										onclick={() => (filterSeverity = 'warning')}
									>
										{t('p4_warnings')}
									</button>
								</div>
							</div>
						{/if}

						<CardContent class="p-0">
							{#if (selected.report?.issues ?? []).length === 0}
								<div class="py-14 px-4 text-center space-y-2.5">
									<div class="w-12 h-12 rounded-full bg-emerald-100 dark:bg-emerald-950/60 text-emerald-600 flex items-center justify-center mx-auto">
										<ShieldCheck class="w-6 h-6" />
									</div>
									<h4 class="text-sm font-bold text-slate-800 dark:text-slate-200">
										{t('p4_no_discrepancies_found')}
									</h4>
									<p class="text-xs text-slate-500 max-w-md mx-auto">
										{t('p4_all_double_entry_lines_merchant_ledgers')}
									</p>
								</div>
							{:else if filteredIssues.length === 0}
								<div class="py-10 text-center text-xs text-slate-500">
									{t('p4_no_issues_match_the_current_filter')}
								</div>
							{:else}
								<div class="overflow-x-auto max-h-[28rem] overflow-y-auto">
									<table class="w-full text-xs">
										<thead class="bg-slate-50 dark:bg-slate-800/60 text-slate-500 uppercase tracking-wider text-[10px] font-bold sticky top-0 z-10 border-b border-slate-200 dark:border-slate-800">
											<tr>
												<th class="py-2.5 px-3 text-left">{t('p4_check')}</th>
												<th class="py-2.5 px-3 text-left">{t('p4_reference_entity')}</th>
												<th class="py-2.5 px-3 text-left">{t('p4_details')}</th>
												<th class="py-2.5 px-3 text-right">{t('p4_difference')}</th>
												<th class="py-2.5 px-3 text-center">{t('p4_action_2')}</th>
											</tr>
										</thead>
										<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
											{#each filteredIssues as i, idx (idx)}
												{@const meta = checkMeta[i.check]}
												<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors align-top">
													<!-- Check & Severity -->
													<td class="py-2.5 px-3">
														<div class="font-bold text-slate-900 dark:text-slate-100">
															{isBn && meta ? meta.bnTitle : i.check}
														</div>
														<div class="mt-1">
															{#if i.severity === 'error'}
																<Badge class="bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/50 dark:text-rose-400 text-[10px] font-bold">
																	Error
																</Badge>
															{:else if i.severity === 'warning'}
																<Badge class="bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/50 dark:text-amber-400 text-[10px] font-bold">
																	Warning
																</Badge>
															{:else}
																<Badge class="bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/50 dark:text-blue-400 text-[10px] font-bold">
																	Info
																</Badge>
															{/if}
														</div>
													</td>

													<!-- Reference / Entity -->
													<td class="py-2.5 px-3">
														<div class="flex items-center gap-1.5 flex-wrap">
															{#if i.entity_kind === 'order' || i.check === 'merchant_mirror' || i.detail.includes('order')}
																<a
																	href="/admin/orders/{i.ref}"
																	target="_blank"
																	class="inline-flex items-center gap-1 font-bold text-emerald-600 dark:text-emerald-400 hover:underline"
																	title={t('p4_view_order_details')}
																>
																	<span>{i.entity_ref || `#${i.ref.slice(0, 8)}`}</span>
																	<ExternalLink class="w-3 h-3" />
																</a>
															{:else if i.entity_kind === 'parcel' || i.detail.includes('parcel')}
																<a
																	href="/admin/courier-hub"
																	target="_blank"
																	class="inline-flex items-center gap-1 font-bold text-blue-600 dark:text-blue-400 hover:underline"
																	title={t('p4_view_in_courier_hub')}
																>
																	<span>{i.entity_ref || `#${i.ref.slice(0, 8)}`}</span>
																	<ExternalLink class="w-3 h-3" />
																</a>
															{:else if i.entity_kind === 'ride' || i.detail.includes('ride')}
																<span class="font-bold text-purple-700 dark:text-purple-400">
																	{i.entity_ref || `Ride #${i.ref.slice(0, 8)}`}
																</span>
															{:else if i.entity_kind === 'rider'}
																<span class="font-bold text-indigo-700 dark:text-indigo-400">
																	{i.entity_ref || `Rider #${i.ref.slice(0, 8)}`}
																</span>
															{:else}
																<span class="font-mono text-slate-700 dark:text-slate-300">
																	{i.entity_ref || i.ref.slice(0, 8)}
																</span>
															{/if}

															<!-- Copy Raw ID Button -->
															<button
																onclick={() => copyToClipboard(i.ref)}
																class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 transition-colors p-0.5 rounded"
																title={t('p4_copy_uuid')}
															>
																{#if copiedRef === i.ref}
																	<Check class="w-3 h-3 text-emerald-600" />
																{:else}
																	<Copy class="w-3 h-3" />
																{/if}
															</button>
														</div>
														<div class="text-[10px] font-mono text-slate-400 mt-0.5 truncate max-w-[140px]">
															{i.ref}
														</div>
													</td>

													<!-- Details -->
													<td class="py-2.5 px-3">
														<div class="text-slate-700 dark:text-slate-300 leading-snug">
															{i.detail}
														</div>
													</td>

													<!-- Diff Amount -->
													<td class="py-2.5 px-3 text-right">
														{#if i.amount}
															<span class="font-bold text-rose-600 dark:text-rose-400">
																{bdt(Math.abs(i.amount), i.currency || selected.report?.currency || country.currencyCode)}
															</span>
														{:else}
															<span class="text-slate-400">—</span>
														{/if}
													</td>

													<!-- One-Click Quick Actions -->
													<td class="py-2.5 px-3 text-center">
														{#if i.check === 'settlement_gaps' && (i.entity_kind === 'order' || i.detail.includes('order'))}
															<Button
																size="xs"
																variant="outline"
																class="h-7 text-xs font-semibold text-emerald-700 dark:text-emerald-400 border-emerald-300 dark:border-emerald-800 hover:bg-emerald-50 dark:hover:bg-emerald-950/60"
																disabled={settlingId === i.ref}
																onclick={() => settleEntity('order', i.ref)}
															>
																{#if settlingId === i.ref}
																	<Loader2 class="w-3 h-3 mr-1 animate-spin" />
																	{t('p4_settling')}
																{:else}
																	<Zap class="w-3 h-3 mr-1 text-emerald-600 fill-emerald-600" />
																	{t('p4_settle_now')}
																{/if}
															</Button>
														{:else if i.check === 'settlement_gaps' && (i.entity_kind === 'ride' || i.detail.includes('ride'))}
															<Button
																size="xs"
																variant="outline"
																class="h-7 text-xs font-semibold text-purple-700 dark:text-purple-400 border-purple-300 dark:border-purple-800 hover:bg-purple-50 dark:hover:bg-purple-950/60"
																disabled={settlingId === i.ref}
																onclick={() => settleEntity('ride', i.ref)}
															>
																{#if settlingId === i.ref}
																	<Loader2 class="w-3 h-3 mr-1 animate-spin" />
																	{t('p4_settling')}
																{:else}
																	<Zap class="w-3 h-3 mr-1 text-purple-600 fill-purple-600" />
																	{t('p4_settle_ride')}
																{/if}
															</Button>
														{:else if i.entity_kind === 'order' || i.check === 'merchant_mirror' || i.detail.includes('order')}
															<a
																href="/admin/orders/{i.ref}"
																target="_blank"
																class="inline-flex items-center gap-1 text-[11px] font-semibold text-slate-600 dark:text-slate-400 hover:text-emerald-600 dark:hover:text-emerald-400 border border-slate-200 dark:border-slate-700 px-2 py-1 rounded-md hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors"
															>
																<span>{t('p4_view')}</span>
																<ExternalLink class="w-3 h-3" />
															</a>
														{:else}
															<span class="text-slate-400 text-[11px]">—</span>
														{/if}
													</td>
												</tr>
											{/each}
										</tbody>
									</table>
								</div>

								{#if selected.report.truncated}
									<div class="p-3 bg-amber-50/60 dark:bg-amber-950/30 border-t border-amber-200/60 dark:border-amber-900/40 text-[11px] text-amber-700 dark:text-amber-400 flex items-center justify-between">
										<span>
											{t('p4_showing_first_200_issues_download_csv')}
										</span>
										<Button size="xs" variant="outline" onclick={exportReportCSV} class="h-6 text-[11px]">
											{t('p4_export_full_csv')}
										</Button>
									</div>
								{/if}
							{/if}
						</CardContent>
					</Card>
				{/if}
			</div>
		</div>
	{/if}
</div>
