<script lang="ts">
	import { getAccessToken } from '$lib/auth/tab-session';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import {
		ArrowLeft,
		Gift,
		Loader2,
		RefreshCw,
		CheckCircle2,
		Clock,
		Search,
		Download,
		Filter,
		Coins,
		Users,
		TrendingUp,
		CreditCard,
		Copy,
		Check,
		X,
		ChevronDown,
		ChevronUp,
		AlertCircle,
		Sparkles
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	interface ReferralRewardRule {
		id: string;
		referrer_role: string;
		referred_role: string;
		reward_type: 'loyalty_points' | 'wallet_cash' | 'pending_manual';
		reward_amount: number;
		qualification_type: string;
		is_active: boolean;
	}

	interface AdminReferralRow {
		id: string;
		code: string;
		status: string;
		referrer_name: string;
		referrer_phone: string;
		referrer_role?: string;
		referee_name?: string;
		referee_phone?: string;
		referred_role?: string;
		reward_type?: string;
		reward_amount?: number;
		payout_status: string;
		payout_reference?: string;
		payout_notes?: string;
		paid_by?: string;
		paid_by_name?: string;
		created_at: string;
		completed_at?: string;
	}

	interface ReferralAnalytics {
		total_invites: number;
		total_conversions: number;
		conversion_rate: number;
		total_points_awarded: number;
		total_cash_awarded_paisa: number;
		pending_payouts_count: number;
		pending_payouts_paisa: number;
		paid_payouts_count: number;
		paid_payouts_paisa: number;
	}

	// ---- Analytics ----
	let analytics = $state<ReferralAnalytics | null>(null);
	let analyticsLoading = $state(true);

	async function loadAnalytics() {
		analyticsLoading = true;
		try {
			const res = await api.get<ReferralAnalytics>('/admin/referrals/analytics');
			analytics = res.data ?? null;
		} catch {
			// silent fallback
		} finally {
			analyticsLoading = false;
		}
	}

	// ---- Reward rules ----
	let rules = $state<ReferralRewardRule[]>([]);
	let rulesLoading = $state(true);
	let rulesCollapsed = $state(false);
	let ruleEditAmount = $state<Record<string, string>>({});
	let ruleSaving = $state<string | null>(null);

	async function loadRules() {
		rulesLoading = true;
		try {
			const res = await api.get<ReferralRewardRule[]>('/admin/referrals/rules');
			rules = res.data ?? [];
			for (const r of rules) {
				ruleEditAmount[r.id] = displayAmount(r);
			}
		} catch {
			toast.error(t('p4_failed_to_load_reward_rules'));
		} finally {
			rulesLoading = false;
		}
	}

	function displayAmount(r: ReferralRewardRule): string {
		if (r.reward_type === 'wallet_cash' || r.reward_type === 'pending_manual') {
			return String(r.reward_amount / 100);
		}
		return String(r.reward_amount);
	}

	function formatAmount(r: ReferralRewardRule): string {
		if (r.reward_type === 'loyalty_points') {
			return t('p4_p0_points', { p0: r.reward_amount });
		}
		if (r.reward_type === 'wallet_cash') {
			return formatCurrency(r.reward_amount, country.current, { isMinorUnits: true });
		}
		return t('p4_p0_manual', { p0: (r.reward_amount / 100).toFixed(0), currency: country.currencySymbol });
	}

	function roleLabel(role?: string | null): string {
		if (!role) return t('p4_n_a');
		if (role === 'any') return t('p4_any');
		if (role === 'customer') return t('p4_customer');
		if (role === 'driver') return t('p4_rider_2');
		if (role === 'merchant') return t('p4_merchant');
		return role;
	}

	async function saveRule(rule: ReferralRewardRule, isActive?: boolean) {
		ruleSaving = rule.id;
		try {
			const body: { reward_amount?: number; is_active?: boolean } = {};
			if (isActive !== undefined) {
				body.is_active = isActive;
			} else {
				const raw = parseFloat(ruleEditAmount[rule.id] ?? '0');
				if (isNaN(raw) || raw < 0) {
					toast.error(t('p4_enter_a_valid_amount_2'));
					ruleSaving = null;
					return;
				}
				body.reward_amount =
					rule.reward_type === 'wallet_cash' || rule.reward_type === 'pending_manual'
						? Math.round(raw * 100)
						: Math.round(raw);
			}
			await api.put(`/admin/referrals/rules/${rule.id}`, body);
			toast.success(t('p4_rule_updated'));
			await loadRules();
		} catch {
			toast.error(t('p4_failed_to_save_rule'));
		} finally {
			ruleSaving = null;
		}
	}

	// ---- Referrals Review ----
	let referrals = $state<AdminReferralRow[]>([]);
	let referralsTotal = $state(0);
	let referralsLoading = $state(true);

	// Filters
	let searchQuery = $state('');
	let statusFilter = $state('');
	let payoutFilter = $state('');
	let referrerRoleFilter = $state('');
	let referredRoleFilter = $state('');
	let offset = $state(0);
	const PAGE_SIZE = 50;

	// Copy tracking
	let copiedCode = $state<string | null>(null);

	// Search debounce
	let searchTimeout: ReturnType<typeof setTimeout> | null = null;

	function handleSearchInput() {
		if (searchTimeout) clearTimeout(searchTimeout);
		searchTimeout = setTimeout(() => {
			void loadReferrals(true);
		}, 350);
	}

	function resetFilters() {
		searchQuery = '';
		statusFilter = '';
		payoutFilter = '';
		referrerRoleFilter = '';
		referredRoleFilter = '';
		void loadReferrals(true);
	}

	let hasActiveFilters = $derived(
		Boolean(searchQuery.trim() || statusFilter || payoutFilter || referrerRoleFilter || referredRoleFilter)
	);

	async function loadReferrals(reset = false) {
		if (reset) {
			offset = 0;
			referrals = [];
		}
		referralsLoading = true;
		try {
			const params = new URLSearchParams();
			if (searchQuery.trim()) params.set('search', searchQuery.trim());
			if (statusFilter) params.set('status', statusFilter);
			if (payoutFilter) params.set('payout_status', payoutFilter);
			if (referrerRoleFilter) params.set('referrer_role', referrerRoleFilter);
			if (referredRoleFilter) params.set('referred_role', referredRoleFilter);
			params.set('limit', String(PAGE_SIZE));
			params.set('offset', String(offset));

			const res = await api.get<{ referrals: AdminReferralRow[]; total: number }>(
				`/admin/referrals?${params.toString()}`
			);
			const page = res.data?.referrals ?? [];
			referrals = reset ? page : [...referrals, ...page];
			referralsTotal = res.data?.total ?? 0;
		} catch {
			toast.error(t('p4_failed_to_load_referrals'));
		} finally {
			referralsLoading = false;
		}
	}

	// ---- Manual Payout Modal ----
	let payoutModalOpen = $state(false);
	let selectedReferral = $state<AdminReferralRow | null>(null);
	let payoutTrxId = $state('');
	let payoutNotes = $state('');
	let payoutSubmitting = $state(false);

	function openPayoutModal(ref: AdminReferralRow) {
		selectedReferral = ref;
		payoutTrxId = '';
		payoutNotes = '';
		payoutModalOpen = true;
	}

	function closePayoutModal() {
		payoutModalOpen = false;
		selectedReferral = null;
		payoutTrxId = '';
		payoutNotes = '';
	}

	async function confirmPayout() {
		if (!selectedReferral) return;
		payoutSubmitting = true;
		try {
			await api.post(`/admin/referrals/${selectedReferral.id}/mark-paid`, {
				transaction_id: payoutTrxId.trim(),
				notes: payoutNotes.trim()
			});
			toast.success(t('p4_payout_recorded_successfully'));
			closePayoutModal();
			// reload current list and analytics
			void loadReferrals(true);
			void loadAnalytics();
		} catch {
			toast.error(t('p4_failed_to_record_payout'));
		} finally {
			payoutSubmitting = false;
		}
	}

	// ---- CSV Export ----
	let exportingCsv = $state(false);

	async function exportCSV() {
		exportingCsv = true;
		try {
			const params = new URLSearchParams();
			if (searchQuery.trim()) params.set('search', searchQuery.trim());
			if (statusFilter) params.set('status', statusFilter);
			if (payoutFilter) params.set('payout_status', payoutFilter);
			if (referrerRoleFilter) params.set('referrer_role', referrerRoleFilter);
			if (referredRoleFilter) params.set('referred_role', referredRoleFilter);

			const token = getAccessToken();
			const res = await fetch(`/api/v1/admin/referrals/export?${params.toString()}`, {
				headers: token ? { Authorization: `Bearer ${token}` } : {}
			});
			if (!res.ok) throw new Error('Export failed');
			const blob = await res.blob();
			const url = window.URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = `kazi_referrals_${new Date().toISOString().slice(0, 10)}.csv`;
			document.body.appendChild(a);
			a.click();
			a.remove();
			window.URL.revokeObjectURL(url);
			toast.success(t('p4_csv_exported_successfully'));
		} catch {
			toast.error(t('p4_failed_to_export_csv'));
		} finally {
			exportingCsv = false;
		}
	}

	function copyToClipboard(text: string) {
		navigator.clipboard.writeText(text);
		copiedCode = text;
		toast.success(t('p4_code_copied'));
		setTimeout(() => {
			if (copiedCode === text) copiedCode = null;
		}, 2000);
	}

	function formatDate(iso?: string | null): string {
		if (!iso) return '—';
		return new Date(iso).toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			month: 'short',
			day: 'numeric',
			year: 'numeric'
		});
	}

	function refreshAll() {
		void loadAnalytics();
		void loadRules();
		void loadReferrals(true);
	}

	onMount(() => {
		refreshAll();
	});
</script>

<svelte:head>
	<title>{t('p4_referral_program_kazi_admin')}</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-12">
	<!-- Top Navigation and Page Title -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800">
		<div>
			<button
				type="button"
				onclick={() => goto('/admin')}
				class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-500 hover:text-[#5B4DFF] dark:text-slate-400 dark:hover:text-indigo-400 cursor-pointer mb-1.5 transition-colors"
			>
				<ArrowLeft class="w-3.5 h-3.5" />
				{t('p4_back_to_dashboard')}
			</button>
			<h1 class="text-2xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
				<div class="w-9 h-9 rounded-xl bg-gradient-to-tr from-[#5B4DFF] to-indigo-400 flex items-center justify-center text-white shadow-md shadow-indigo-500/20">
					<Gift class="w-5 h-5" />
				</div>
				{t('p4_referral_affiliate_program')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
				{t('p4_track_referral_conversions_configure_reward_tier')}
			</p>
		</div>

		<!-- Action buttons -->
		<div class="flex items-center gap-2.5 flex-wrap">
			<Button
				variant="outline"
				size="sm"
				onclick={exportCSV}
				disabled={exportingCsv}
				class="rounded-xl text-xs font-bold h-9 cursor-pointer border-slate-200 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors shadow-sm"
			>
				{#if exportingCsv}
					<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
				{:else}
					<Download class="w-3.5 h-3.5 mr-1.5 text-emerald-600 dark:text-emerald-400" />
				{/if}
				{t('p4_export_csv')}
			</Button>

			<Button
				variant="outline"
				size="sm"
				onclick={refreshAll}
				class="rounded-xl text-xs font-bold h-9 cursor-pointer border-slate-200 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors shadow-sm"
			>
				<RefreshCw class="w-3.5 h-3.5 mr-1.5 text-indigo-500" />
				{t('p4_refresh')}
			</Button>
		</div>
	</div>

	<!-- Analytics Summary KPI Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- Total Invites -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white/70 dark:bg-slate-900/60 backdrop-blur shadow-sm hover:shadow-md transition-shadow">
			<CardContent class="p-4 sm:p-5">
				<div class="flex items-center justify-between">
					<p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_total_invites')}
					</p>
					<div class="w-8 h-8 rounded-lg bg-blue-50 dark:bg-blue-950/60 text-blue-600 dark:text-blue-400 flex items-center justify-center">
						<Users class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2.5 flex items-baseline gap-2">
					{#if analyticsLoading}
						<div class="h-8 w-20 bg-slate-200 dark:bg-slate-800 animate-pulse rounded"></div>
					{:else}
						<span class="text-2xl font-black text-slate-900 dark:text-white">
							{analytics?.total_invites?.toLocaleString() ?? 0}
						</span>
					{/if}
				</div>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
					{t('p4_generated_referral_codes')}
				</p>
			</CardContent>
		</Card>

		<!-- Conversions & Rate -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white/70 dark:bg-slate-900/60 backdrop-blur shadow-sm hover:shadow-md transition-shadow">
			<CardContent class="p-4 sm:p-5">
				<div class="flex items-center justify-between">
					<p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_conversions')}
					</p>
					<div class="w-8 h-8 rounded-lg bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
						<TrendingUp class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2.5 flex items-baseline gap-2">
					{#if analyticsLoading}
						<div class="h-8 w-24 bg-slate-200 dark:bg-slate-800 animate-pulse rounded"></div>
					{:else}
						<span class="text-2xl font-black text-emerald-600 dark:text-emerald-400">
							{analytics?.total_conversions?.toLocaleString() ?? 0}
						</span>
						<span class="text-xs font-bold text-slate-500 dark:text-slate-400">
							({analytics?.conversion_rate ?? 0}%)
						</span>
					{/if}
				</div>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
					{t('p4_qualified_through_1st_order_role')}
				</p>
			</CardContent>
		</Card>

		<!-- Pending Manual Payouts -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white/70 dark:bg-slate-900/60 backdrop-blur shadow-sm hover:shadow-md transition-shadow {analytics?.pending_payouts_count ? 'ring-1 ring-amber-500/40' : ''}">
			<CardContent class="p-4 sm:p-5">
				<div class="flex items-center justify-between">
					<p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_pending_payouts')}
					</p>
					<div class="w-8 h-8 rounded-lg bg-amber-50 dark:bg-amber-950/60 text-amber-600 dark:text-amber-400 flex items-center justify-center">
						<CreditCard class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2.5 flex items-baseline gap-2">
					{#if analyticsLoading}
						<div class="h-8 w-24 bg-slate-200 dark:bg-slate-800 animate-pulse rounded"></div>
					{:else}
						<span class="text-2xl font-black text-amber-600 dark:text-amber-400">
							{formatCurrency(analytics?.pending_payouts_paisa ?? 0, country.current, { isMinorUnits: true })}
						</span>
						<span class="text-[11px] font-bold px-1.5 py-0.5 rounded bg-amber-100 dark:bg-amber-950/80 text-amber-800 dark:text-amber-300">
							{analytics?.pending_payouts_count ?? 0} {t('p4_due')}
						</span>
					{/if}
				</div>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
					{t('p4_merchant_onboarding_bonuses')}
				</p>
			</CardContent>
		</Card>

		<!-- Total Rewards Distributed -->
		<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white/70 dark:bg-slate-900/60 backdrop-blur shadow-sm hover:shadow-md transition-shadow">
			<CardContent class="p-4 sm:p-5">
				<div class="flex items-center justify-between">
					<p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
						{t('p4_distributed_rewards')}
					</p>
					<div class="w-8 h-8 rounded-lg bg-purple-50 dark:bg-purple-950/60 text-purple-600 dark:text-purple-400 flex items-center justify-center">
						<Coins class="w-4 h-4" />
					</div>
				</div>
				<div class="mt-2.5 flex items-baseline gap-2">
					{#if analyticsLoading}
						<div class="h-8 w-28 bg-slate-200 dark:bg-slate-800 animate-pulse rounded"></div>
					{:else}
						<span class="text-2xl font-black text-purple-600 dark:text-purple-400">
							{formatCurrency(analytics?.total_cash_awarded_paisa ?? 0, country.current, { isMinorUnits: true })}
						</span>
						<span class="text-xs font-bold text-slate-500 dark:text-slate-400">
							+ {analytics?.total_points_awarded?.toLocaleString() ?? 0} {t('p4_pts')}
						</span>
					{/if}
				</div>
				<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
					{t('p4_wallet_cash_loyalty_points')}
				</p>
			</CardContent>
		</Card>
	</div>

	<!-- Reward Rules Configuration Accordion/Card -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white dark:bg-slate-900 shadow-sm overflow-hidden">
		<div class="p-4 sm:p-5 flex items-center justify-between border-b border-slate-100 dark:border-slate-800/80">
			<div class="flex items-center gap-2.5">
				<div class="w-8 h-8 rounded-lg bg-indigo-50 dark:bg-indigo-950/60 text-indigo-600 dark:text-indigo-400 flex items-center justify-center">
					<Sparkles class="w-4 h-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-slate-900 dark:text-white">
						{t('p4_reward_tier_rules')}
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{t('p4_configure_reward_amounts_and_qualification_trigg')}
					</p>
				</div>
			</div>
			<button
				type="button"
				onclick={() => (rulesCollapsed = !rulesCollapsed)}
				class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 rounded-lg cursor-pointer transition-colors"
			>
				{#if rulesCollapsed}
					<ChevronDown class="w-5 h-5" />
				{:else}
					<ChevronUp class="w-5 h-5" />
				{/if}
			</button>
		</div>

		{#if !rulesCollapsed}
			<CardContent class="p-4 sm:p-5 pt-3">
				{#if rulesLoading}
					<div class="py-8 text-center"><Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF] mx-auto" /></div>
				{:else if rules.length === 0}
					<p class="text-xs text-slate-500 dark:text-slate-400 py-6 text-center">
						{t('p4_no_reward_rules_found')}
					</p>
				{:else}
					<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
						{#each rules as rule (rule.id)}
							<div class="flex items-center justify-between gap-3 p-3.5 rounded-xl border border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/50">
								<div class="min-w-0">
									<div class="flex items-center gap-2 flex-wrap text-xs font-bold text-slate-900 dark:text-white">
										<span class="px-2 py-0.5 rounded-md bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300">
											{roleLabel(rule.referrer_role)} → {roleLabel(rule.referred_role)}
										</span>
										<span class="text-[10px] font-semibold px-2 py-0.5 rounded-md bg-indigo-50 dark:bg-indigo-950/60 text-indigo-700 dark:text-indigo-300 border border-indigo-200/50 dark:border-indigo-800/40">
											{rule.qualification_type === 'first_delivered_order'
												? t('p4_1st_order')
												: t('p4_role_promotion')}
										</span>
									</div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1 font-medium">
										{formatAmount(rule)} ·
										<span class="text-slate-400">
											{rule.reward_type === 'loyalty_points'
												? (t('p4_loyalty_points'))
												: rule.reward_type === 'wallet_cash'
													? (t('p4_instant_wallet_cash'))
													: (t('p4_admin_manual_approval'))}
										</span>
									</p>
								</div>
								<div class="flex items-center gap-2 shrink-0">
									<div class="relative flex items-center">
										<span class="absolute left-2.5 text-[11px] text-slate-400 font-bold">
											{rule.reward_type === 'loyalty_points' ? 'pts' : country.currencySymbol}
										</span>
										<input
											type="number"
											min="0"
											step="any"
											bind:value={ruleEditAmount[rule.id]}
											class="h-8 w-24 pl-7 pr-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-[11px] font-bold text-slate-900 dark:text-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
										/>
									</div>
									<button
										type="button"
										onclick={() => saveRule(rule)}
										disabled={ruleSaving === rule.id}
										class="h-8 px-2.5 rounded-lg text-[11px] font-bold bg-[#5B4DFF] hover:bg-[#4838F5] text-white cursor-pointer disabled:opacity-60 inline-flex items-center gap-1 transition-colors shadow-sm"
									>
										{#if ruleSaving === rule.id}<Loader2 class="w-3 h-3 animate-spin" />{/if}
										{t('p4_save_2')}
									</button>
									<Switch
										checked={rule.is_active}
										disabled={ruleSaving === rule.id}
										onCheckedChange={(v: boolean) => saveRule(rule, v)}
									/>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</CardContent>
		{/if}
	</Card>

	<!-- Referrals Review & Enterprise Table -->
	<Card class="rounded-2xl border-slate-200/80 dark:border-slate-800/80 bg-white dark:bg-slate-900 shadow-sm overflow-hidden">
		<!-- Search and Filter Bar -->
		<div class="p-4 sm:p-5 border-b border-slate-100 dark:border-slate-800/80 space-y-3">
			<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
				<div>
					<h2 class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
						{t('p4_referral_directory_audit')}
						<span class="text-xs px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 font-bold">
							{referralsTotal}
						</span>
					</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{t('p4_filter_and_search_through_all_generated')}
					</p>
				</div>

				<!-- Search Input -->
				<div class="relative w-full lg:w-80">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-2.5" />
					<input
						type="text"
						bind:value={searchQuery}
						oninput={handleSearchInput}
						placeholder={t('p4_search_code_name_phone_trxid')}
						class="w-full h-9 pl-9 pr-8 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-medium text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all shadow-sm"
					/>
					{#if searchQuery}
						<button
							type="button"
							onclick={() => {
								searchQuery = '';
								void loadReferrals(true);
							}}
							class="absolute right-2.5 top-2.5 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer"
						>
							<X class="w-4 h-4" />
						</button>
					{/if}
				</div>
			</div>

			<!-- Filter Dropdowns Row -->
			<div class="flex items-center gap-2 flex-wrap pt-1">
				<div class="flex items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400 font-bold mr-1">
					<Filter class="w-3.5 h-3.5" />
					{t('p4_filters')}
				</div>

				<!-- Status Filter -->
				<select
					bind:value={statusFilter}
					onchange={() => loadReferrals(true)}
					class="h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="">{t('p4_all_statuses')}</option>
					<option value="pending">{t('p4_pending_3')}</option>
					<option value="completed">{t('p4_completed')}</option>
				</select>

				<!-- Payout Filter -->
				<select
					bind:value={payoutFilter}
					onchange={() => loadReferrals(true)}
					class="h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="">{t('p4_all_payouts')}</option>
					<option value="pending_manual">{t('p4_pending_manual')}</option>
					<option value="paid">{t('p4_paid')}</option>
					<option value="n/a">{t('p4_n_a_2')}</option>
				</select>

				<!-- Referrer Role Filter -->
				<select
					bind:value={referrerRoleFilter}
					onchange={() => loadReferrals(true)}
					class="h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="">{t('p4_referrer_role_all')}</option>
					<option value="customer">{t('p4_customer')}</option>
					<option value="driver">{t('p4_rider_2')}</option>
					<option value="merchant">{t('p4_merchant')}</option>
				</select>

				<!-- Referred Role Filter -->
				<select
					bind:value={referredRoleFilter}
					onchange={() => loadReferrals(true)}
					class="h-8 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-semibold text-slate-700 dark:text-slate-300 focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="">{t('p4_referred_role_all')}</option>
					<option value="customer">{t('p4_customer')}</option>
					<option value="driver">{t('p4_rider_2')}</option>
					<option value="merchant">{t('p4_merchant')}</option>
				</select>

				{#if hasActiveFilters}
					<button
						type="button"
						onclick={resetFilters}
						class="h-8 px-2.5 rounded-xl text-xs font-bold text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/40 border border-rose-200 dark:border-rose-900/50 cursor-pointer inline-flex items-center gap-1 transition-colors"
					>
						<X class="w-3.5 h-3.5" />
						{t('p4_reset')}
					</button>
				{/if}
			</div>
		</div>

		<!-- Data Table -->
		<CardContent class="p-0">
			{#if referralsLoading && referrals.length === 0}
				<div class="py-16 text-center">
					<Loader2 class="w-8 h-8 animate-spin text-[#5B4DFF] mx-auto mb-2" />
					<p class="text-xs text-slate-500 dark:text-slate-400 font-medium">
						{t('p4_loading_referrals')}
					</p>
				</div>
			{:else if referrals.length === 0}
				<div class="py-16 text-center">
					<div class="w-12 h-12 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-400 flex items-center justify-center mx-auto mb-3">
						<Search class="w-6 h-6" />
					</div>
					<p class="text-sm font-bold text-slate-700 dark:text-slate-300">
						{t('p4_no_referrals_found')}
					</p>
					<p class="text-xs text-slate-400 dark:text-slate-500 mt-1">
						{hasActiveFilters
							? (t('p4_try_adjusting_your_search_or_filters'))
							: (t('p4_no_referral_codes_have_been_created'))}
					</p>
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead>
							<tr class="border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 text-slate-500 dark:text-slate-400 uppercase text-[10px] font-bold tracking-wider">
								<th class="py-3 px-4">{t('p4_code')}</th>
								<th class="py-3 px-4">{t('p4_referrer')}</th>
								<th class="py-3 px-4">{t('p4_referee')}</th>
								<th class="py-3 px-4">{t('p4_reward')}</th>
								<th class="py-3 px-4">{t('p4_status')}</th>
								<th class="py-3 px-4">{t('p4_payout')}</th>
								<th class="py-3 px-4">{t('p4_date')}</th>
								<th class="py-3 px-4 text-right">{t('p4_action')}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
							{#each referrals as r (r.id)}
								<tr class="hover:bg-slate-50/50 dark:hover:bg-slate-800/40 transition-colors">
									<!-- Referral Code -->
									<td class="py-3 px-4 font-mono font-bold text-slate-900 dark:text-white">
										<div class="flex items-center gap-1.5">
											<span class="bg-indigo-50 dark:bg-indigo-950/60 text-indigo-700 dark:text-indigo-300 px-2 py-0.5 rounded-md border border-indigo-200/50 dark:border-indigo-800/40">
												{r.code}
											</span>
											<button
												type="button"
												onclick={() => copyToClipboard(r.code)}
												title={t('p4_copy_code')}
												class="text-slate-400 hover:text-indigo-600 dark:hover:text-indigo-400 cursor-pointer p-0.5 rounded transition-colors"
											>
												{#if copiedCode === r.code}
													<Check class="w-3.5 h-3.5 text-emerald-500" />
												{:else}
													<Copy class="w-3.5 h-3.5" />
												{/if}
											</button>
										</div>
									</td>

									<!-- Referrer -->
									<td class="py-3 px-4">
										<div>
											<p class="font-bold text-slate-800 dark:text-slate-200">
												{r.referrer_name || (t('p4_unnamed'))}
											</p>
											<div class="flex items-center gap-1.5 text-[11px] text-slate-400 mt-0.5">
												<span>{r.referrer_phone || '—'}</span>
												{#if r.referrer_role}
													<span class="px-1.5 py-0.2 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 font-semibold text-[10px]">
														{roleLabel(r.referrer_role)}
													</span>
												{/if}
											</div>
										</div>
									</td>

									<!-- Referee -->
									<td class="py-3 px-4">
										{#if r.referee_name || r.referee_phone}
											<div>
												<p class="font-bold text-slate-800 dark:text-slate-200">
													{r.referee_name || (t('p4_new_user'))}
												</p>
												<div class="flex items-center gap-1.5 text-[11px] text-slate-400 mt-0.5">
													<span>{r.referee_phone || '—'}</span>
													{#if r.referred_role}
														<span class="px-1.5 py-0.2 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 font-semibold text-[10px]">
															{roleLabel(r.referred_role)}
														</span>
													{/if}
												</div>
											</div>
										{:else}
											<span class="inline-flex items-center gap-1 text-[11px] text-slate-400 font-medium">
												<Clock class="w-3 h-3" />
												{t('p4_waiting_signup')}
											</span>
										{/if}
									</td>

									<!-- Reward -->
									<td class="py-3 px-4">
										{#if r.reward_type}
											<div class="font-semibold">
												{#if r.reward_type === 'loyalty_points'}
													<span class="text-purple-600 dark:text-purple-400 font-bold">
														{r.reward_amount ?? 0} {t('p4_pts')}
													</span>
												{:else if r.reward_type === 'wallet_cash'}
													<span class="text-emerald-600 dark:text-emerald-400 font-bold">
														{formatCurrency(r.reward_amount ?? 0, country.current, { isMinorUnits: true })}
													</span>
													<span class="text-[10px] text-slate-400 block">{t('p4_wallet')}</span>
												{:else}
													<span class="text-amber-600 dark:text-amber-400 font-bold">
														{formatCurrency(r.reward_amount ?? 0, country.current, { isMinorUnits: true })}
													</span>
													<span class="text-[10px] text-amber-500 block">{t('p4_manual_cash')}</span>
												{/if}
											</div>
										{:else}
											<span class="text-slate-400 text-[11px]">—</span>
										{/if}
									</td>

									<!-- Status -->
									<td class="py-3 px-4">
										{#if r.status === 'completed'}
											<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200/50 dark:border-emerald-800/40">
												<CheckCircle2 class="w-3 h-3 text-emerald-500" />
												{t('p4_completed_2')}
											</span>
										{:else}
											<span class="inline-flex items-center gap-1 text-[11px] font-bold text-slate-600 dark:text-slate-400 px-2 py-0.5 rounded-full bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700">
												<Clock class="w-3 h-3 text-slate-400" />
												{t('p4_pending_4')}
											</span>
										{/if}
									</td>

									<!-- Payout Status -->
									<td class="py-3 px-4">
										{#if r.payout_status === 'pending_manual'}
											<span class="inline-flex items-center gap-1 text-[11px] font-bold text-amber-700 dark:text-amber-300 px-2 py-0.5 rounded-full bg-amber-50 dark:bg-amber-950/60 border border-amber-200/50 dark:border-amber-800/40">
												<AlertCircle class="w-3 h-3 text-amber-500" />
												{t('p4_manual_due')}
											</span>
										{:else if r.payout_status === 'paid'}
											<div>
												<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-700 dark:text-emerald-300 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200/50 dark:border-emerald-800/40">
													<CheckCircle2 class="w-3 h-3 text-emerald-500" />
													{t('p4_paid_2')}
												</span>
												{#if r.payout_reference}
													<p class="text-[10px] text-slate-400 font-mono mt-0.5" title={r.payout_notes || ''}>
														Trx: {r.payout_reference}
													</p>
												{/if}
											</div>
										{:else}
											<span class="text-slate-400 text-[11px]">N/A</span>
										{/if}
									</td>

									<!-- Created At -->
									<td class="py-3 px-4 text-slate-500 dark:text-slate-400 whitespace-nowrap">
										<p>{formatDate(r.created_at)}</p>
										{#if r.completed_at}
											<p class="text-[10px] text-emerald-600 dark:text-emerald-400">
												{t('p4_done')} {formatDate(r.completed_at)}
											</p>
										{/if}
									</td>

									<!-- Action -->
									<td class="py-3 px-4 text-right">
										{#if r.payout_status === 'pending_manual'}
											<Button
												size="sm"
												onclick={() => openPayoutModal(r)}
												class="h-7 px-2.5 rounded-lg text-[11px] font-bold bg-amber-500 hover:bg-amber-600 text-white cursor-pointer shadow-sm transition-colors"
											>
												<CreditCard class="w-3 h-3 mr-1" />
												{t('p4_mark_paid')}
											</Button>
										{:else if r.payout_status === 'paid' && (r.payout_reference || r.payout_notes)}
											<span
												class="text-[10px] font-semibold text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-help"
												title="{r.payout_reference ? 'Trx: ' + r.payout_reference : ''} {r.payout_notes ? ' | Notes: ' + r.payout_notes : ''} {r.paid_by_name ? ' | By: ' + r.paid_by_name : ''}"
											>
												{t('p4_view_details')}
											</span>
										{:else}
											<span class="text-slate-300 dark:text-slate-700 text-xs">—</span>
										{/if}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>

				<!-- Pagination / Load more -->
				{#if referrals.length < referralsTotal}
					<div class="p-4 border-t border-slate-100 dark:border-slate-800 text-center">
						<Button
							variant="outline"
							size="sm"
							onclick={() => {
								offset += PAGE_SIZE;
								loadReferrals(false);
							}}
							disabled={referralsLoading}
							class="rounded-xl text-xs font-bold h-9 cursor-pointer border-slate-200 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800"
						>
							{#if referralsLoading}
								<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
							{/if}
							{t('p4_load_more_p0_p1', { p0: referrals.length, p1: referralsTotal })}
						</Button>
					</div>
				{/if}
			{/if}
		</CardContent>
	</Card>
</div>

<!-- Manual Payout Modal Dialog -->
{#if payoutModalOpen && selectedReferral}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm animate-in fade-in duration-200">
		<div class="bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl w-full max-w-md p-6 shadow-2xl space-y-4">
			<div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex items-center gap-2">
					<div class="w-8 h-8 rounded-lg bg-amber-50 dark:bg-amber-950/60 text-amber-600 dark:text-amber-400 flex items-center justify-center">
						<CreditCard class="w-4 h-4" />
					</div>
					<h3 class="text-base font-bold text-slate-900 dark:text-white">
						{t('p4_approve_manual_payout')}
					</h3>
				</div>
				<button
					type="button"
					onclick={closePayoutModal}
					class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 cursor-pointer p-1 rounded-lg"
				>
					<X class="w-5 h-5" />
				</button>
			</div>

			<!-- Recipient Summary -->
			<div class="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-950/60 border border-slate-100 dark:border-slate-800 text-xs space-y-2">
				<div class="flex justify-between">
					<span class="text-slate-500 dark:text-slate-400">{t('p4_recipient')}</span>
					<span class="font-bold text-slate-800 dark:text-slate-200">
						{selectedReferral.referrer_name} ({selectedReferral.referrer_phone})
					</span>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-500 dark:text-slate-400">{t('p4_referred_merchant')}</span>
					<span class="font-semibold text-slate-700 dark:text-slate-300">
						{selectedReferral.referee_name ?? '—'}
					</span>
				</div>
				<div class="flex justify-between">
					<span class="text-slate-500 dark:text-slate-400">{t('p4_referral_code')}</span>
					<span class="font-mono font-bold text-indigo-600 dark:text-indigo-400">
						{selectedReferral.code}
					</span>
				</div>
				<div class="flex justify-between border-t border-slate-200/60 dark:border-slate-800 pt-2 font-bold text-sm">
					<span class="text-slate-700 dark:text-slate-300">{t('p4_payout_amount')}</span>
					<span class="text-emerald-600 dark:text-emerald-400">
						{formatCurrency(selectedReferral.reward_amount ?? 0, country.current, { isMinorUnits: true })} {country.currencyCode}
					</span>
				</div>
			</div>

			<!-- Inputs -->
			<div class="space-y-3">
				<div>
					<label for="trx-id" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						{t('p4_transaction_id_reference')}
					</label>
					<input
						id="trx-id"
						type="text"
						bind:value={payoutTrxId}
						placeholder={t('p4_e_g_bkash_trxid_8a92bc_or')}
						class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-medium text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-indigo-500"
					/>
				</div>

				<div>
					<label for="payout-notes" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
						{t('p4_payment_notes_optional')}
					</label>
					<textarea
						id="payout-notes"
						bind:value={payoutNotes}
						rows="2"
						placeholder={t('p4_e_g_disbursed_via_bkash_personal')}
						class="w-full p-2.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-medium text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-indigo-500 resize-none"
					></textarea>
				</div>
			</div>

			<!-- Modal Buttons -->
			<div class="flex items-center justify-end gap-2.5 pt-2">
				<Button
					variant="outline"
					size="sm"
					onclick={closePayoutModal}
					disabled={payoutSubmitting}
					class="rounded-xl text-xs font-bold h-9 cursor-pointer"
				>
					{t('p4_cancel')}
				</Button>
				<Button
					size="sm"
					onclick={confirmPayout}
					disabled={payoutSubmitting}
					class="rounded-xl text-xs font-bold h-9 bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer shadow-md shadow-emerald-600/20"
				>
					{#if payoutSubmitting}
						<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{:else}
						<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
					{/if}
					{t('p4_confirm_payout_completed')}
				</Button>
			</div>
		</div>
	</div>
{/if}
