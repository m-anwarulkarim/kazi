<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { t, i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Shield,
		RefreshCw,
		Sparkles,
		Activity,
		Clock,
		Coins,
		Flag,
		Zap,
		Search,
		Eye,
		SlidersHorizontal,
		Save,
		CheckCircle2,
		AlertTriangle,
		XCircle,
		ShieldAlert,
		ChevronLeft,
		ChevronRight,
		Power,
		User,
		Cpu
	} from 'lucide-svelte';

	interface AIGovernancePolicy {
		daily_budget: number;
		content_filter_mode: 'strict' | 'balanced' | 'relaxed' | string;
		human_override_alert: boolean;
		feature_flags: Record<string, boolean>;
		updated_at?: string;
	}

	interface AIFeatureBreakdown {
		feature: string;
		calls: number;
		avg_latency_ms: number;
		tokens: number;
		flagged: number;
		cached: number;
		enabled: boolean;
	}

	interface AIGovernanceStats {
		total_calls: number;
		calls_today: number;
		flagged_calls: number;
		error_calls: number;
		cached_calls: number;
		cache_hit_rate_pct: number;
		avg_latency_ms: number;
		total_tokens_in: number;
		total_tokens_out: number;
		total_tokens: number;
		estimated_cost_usd: number;
		provider_name: string;
		model_name: string;
		provider_ready: boolean;
		policy?: AIGovernancePolicy;
		feature_breakdown?: AIFeatureBreakdown[];
	}

	interface AIAuditLog {
		id: string;
		user_id?: string | null;
		user_name?: string | null;
		user_role: string;
		feature: string;
		provider?: string;
		model: string;
		prompt_preview: string;
		response_preview: string;
		tokens_in: number;
		tokens_out: number;
		latency_ms: number;
		cached: boolean;
		flagged: boolean;
		flag_reason?: string | null;
		status: string;
		created_at: string;
	}

	interface AIAuditLogResponse {
		logs: AIAuditLog[];
		total: number;
		page: number;
		limit: number;
		total_pages: number;
	}

	const FEATURE_META: Record<string, { en: string; bn: string; descEn: string; descBn: string }> = {
		customer_chat: {
			en: 'Customer AI Chatbot',
			bn: 'গ্রাহক AI চ্যাটবট',
			descEn: 'Conversational ordering & menu recommendations for customers',
			descBn: 'গ্রাহকদের জন্য চ্যাটভিত্তিক অর্ডার ও মেনু সাজেশন'
		},
		support_chat: {
			en: '24/7 AI Support',
			bn: '২৪/৭ AI সাপোর্ট',
			descEn: 'Automated customer support triage & instant issue resolution',
			descBn: 'স্বয়ংক্রিয় কাস্টমার সাপোর্ট ও তাৎক্ষণিক সমস্যা সমাধান'
		},
		nlp_search: {
			en: 'NLP Food Search',
			bn: 'NLP ফুড সার্চ',
			descEn: 'Natural language intent parsing for food & grocery search',
			descBn: 'স্বাভাবিক ভাষায় খাবার ও গ্রোসারি সার্চ বিশ্লেষণ'
		},
		translate: {
			en: 'Auto Translation',
			bn: 'অটো ট্রান্সলেশন',
			descEn: 'Automatic Bangla ↔ English menu and catalog translation',
			descBn: 'মেনু ও ক্যাটালগের বাংলা ↔ ইংরেজি স্বয়ংক্রিয় অনুবাদ'
		},
		merchant_menu_gen: {
			en: 'Menu Description Generator',
			bn: 'মেনু বিবরণ জেনারেটর',
			descEn: 'AI-generated dish descriptions & tag suggestions for merchants',
			descBn: 'মার্চেন্টদের জন্য খাবারের বিবরণ ও ট্যাগ তৈরি'
		},
		merchant_copilot: {
			en: 'Merchant AI Co-Pilot',
			bn: 'মার্চেন্ট AI কো-পাইলট',
			descEn: 'Sales insights, pricing hints, and operational advice for stores',
			descBn: 'স্টোরের বিক্রি বিশ্লেষণ, প্রাইসিং ও অপারেশন পরামর্শ'
		},
		review_reply: {
			en: 'Review Auto-Reply',
			bn: 'রিভিউ অটো-রিপ্লাই',
			descEn: 'Polite, contextual draft replies to customer reviews',
			descBn: 'গ্রাহকদের রিভিউতে প্রাসঙ্গিক ও ভদ্র উত্তর তৈরি'
		},
		rider_coach: {
			en: 'Rider AI Route Coach',
			bn: 'রাইডার AI রুট কোচ',
			descEn: 'Smart zone demand tips & delivery efficiency guidance for riders',
			descBn: 'রাইডারদের জন্য স্মার্ট জোন চাহিদা ও ডেলিভারি গাইডেন্স'
		},
		admin_nl_bi: {
			en: 'Admin NL BI Query',
			bn: 'অ্যাডমিন NL BI কোয়েরি',
			descEn: 'Natural language business intelligence analytics for admins',
			descBn: 'অ্যাডমিনদের জন্য স্বাভাবিক ভাষায় বিজনেস অ্যানালিটিক্স'
		},
		marketing_gen: {
			en: 'Marketing Copy Generator',
			bn: 'মার্কেটিং কপি জেনারেটর',
			descEn: 'Promo banners, push notification & campaign copywriting',
			descBn: 'প্রোমো ব্যানার, পুশ নোটিফিকেশন ও ক্যাম্পেইন কপি তৈরি'
		}
	};

	const DEFAULT_FEATURE_FLAGS: Record<string, boolean> = Object.fromEntries(
		Object.keys(FEATURE_META).map((k) => [k, true])
	);

	let activeTab = $state<'overview' | 'policy'>('overview');

	let stats = $state<AIGovernanceStats | null>(null);
	let logs = $state<AIAuditLog[]>([]);
	let totalLogs = $state(0);
	let page = $state(1);
	let totalPages = $state(1);
	const limit = 25;

	let loadingStats = $state(true);
	let loadingLogs = $state(true);
	let savingPolicy = $state(false);

	// Filters
	let searchQuery = $state('');
	let featureFilter = $state('');
	let roleFilter = $state('');
	let statusFilter = $state('');
	let flaggedOnly = $state(false);
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	// Policy editor state
	let policyForm = $state<AIGovernancePolicy>({
		daily_budget: 2000,
		content_filter_mode: 'balanced',
		human_override_alert: true,
		feature_flags: { ...DEFAULT_FEATURE_FLAGS }
	});

	// Inspect modal state
	let inspectModalOpen = $state(false);
	let inspectTarget = $state<AIAuditLog | null>(null);

	// Flag modal state
	let flagModalOpen = $state(false);
	let flagTarget = $state<AIAuditLog | null>(null);
	let flagReason = $state('');
	let submittingFlag = $state(false);

	function featureLabel(key: string): string {
		const meta = FEATURE_META[key];
		if (meta) return i18n.isBangla ? meta.bn : meta.en;
		return key
			.split('_')
			.map((w) => (w ? w[0].toUpperCase() + w.slice(1) : ''))
			.join(' ');
	}

	function featureDesc(key: string): string {
		const meta = FEATURE_META[key];
		if (meta) return i18n.isBangla ? meta.descBn : meta.descEn;
		return key;
	}

	function syncPolicyForm(p?: AIGovernancePolicy) {
		if (!p) return;
		policyForm = {
			daily_budget: Number(p.daily_budget ?? 2000),
			content_filter_mode: p.content_filter_mode || 'balanced',
			human_override_alert: Boolean(p.human_override_alert),
			feature_flags: {
				...DEFAULT_FEATURE_FLAGS,
				...(p.feature_flags || {})
			},
			updated_at: p.updated_at
		};
	}

	async function loadStats() {
		loadingStats = true;
		try {
			const res = await api.get<AIGovernanceStats>('/admin/ai-governance/stats');
			if (res.success && res.data) {
				stats = res.data;
				syncPolicyForm(res.data.policy);
			} else if (!res.success) {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'AI পরিসংখ্যান লোড ব্যর্থ' : 'Failed to load AI stats')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'AI পরিসংখ্যান লোড ব্যর্থ'
						: 'Failed to load AI stats';
			toast.error(msg);
		} finally {
			loadingStats = false;
		}
	}

	async function loadLogs(targetPage = page) {
		loadingLogs = true;
		try {
			const params = new URLSearchParams();
			params.set('page', String(targetPage));
			params.set('limit', String(limit));
			if (featureFilter) params.set('feature', featureFilter);
			if (roleFilter) params.set('user_role', roleFilter);
			if (statusFilter) params.set('status', statusFilter);
			if (flaggedOnly) params.set('flagged', 'true');
			if (searchQuery.trim()) params.set('search', searchQuery.trim());

			const res = await api.get<AIAuditLog[] | AIAuditLogResponse>(
				`/admin/ai-governance/logs?${params.toString()}`
			);
			if (res.success && res.data) {
				if (Array.isArray(res.data)) {
					logs = res.data;
					totalLogs = res.data.length;
					page = 1;
					totalPages = 1;
				} else {
					logs = res.data.logs ?? [];
					totalLogs = res.data.total ?? logs.length;
					page = res.data.page ?? targetPage;
					totalPages = Math.max(1, res.data.total_pages ?? Math.ceil(totalLogs / limit));
				}
			} else if (!res.success) {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'AI অডিট লগ লোড ব্যর্থ' : 'Failed to load AI audit logs')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'AI অডিট লগ লোড ব্যর্থ'
						: 'Failed to load AI audit logs';
			toast.error(msg);
		} finally {
			loadingLogs = false;
		}
	}

	async function refreshAll() {
		await Promise.all([loadStats(), loadLogs(page)]);
	}

	function applyFilters() {
		page = 1;
		loadLogs(1);
	}

	function handleSearchInput() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			page = 1;
			loadLogs(1);
		}, 300);
	}

	function resetFilters() {
		searchQuery = '';
		featureFilter = '';
		roleFilter = '';
		statusFilter = '';
		flaggedOnly = false;
		page = 1;
		loadLogs(1);
	}

	function filterByFeature(featureKey: string) {
		featureFilter = featureFilter === featureKey ? '' : featureKey;
		page = 1;
		loadLogs(1);
	}

	function openInspect(log: AIAuditLog) {
		inspectTarget = log;
		inspectModalOpen = true;
	}

	function openFlagModal(log: AIAuditLog) {
		flagTarget = log;
		flagReason = log.flag_reason || '';
		flagModalOpen = true;
	}

	async function submitFlag(nextFlagged: boolean) {
		if (!flagTarget) return;
		if (nextFlagged && !flagReason.trim()) {
			toast.error(
				i18n.isBangla ? 'ফ্ল্যাগ করার কারণ লিখুন' : 'Please enter a reason for flagging'
			);
			return;
		}
		submittingFlag = true;
		try {
			const res = await api.put(`/admin/ai-governance/logs/${flagTarget.id}/flag`, {
				flagged: nextFlagged,
				flag_reason: nextFlagged ? flagReason.trim() : ''
			});
			if (res.success) {
				toast.success(
					nextFlagged
						? i18n.isBangla
							? 'অডিট লগ ফ্ল্যাগ করা হয়েছে'
							: 'AI log flagged for safety review'
						: i18n.isBangla
							? 'ফ্ল্যাগ সরানো হয়েছে'
							: 'Flag removed from AI log'
				);
				flagModalOpen = false;
				flagTarget = null;
				await refreshAll();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'ফ্ল্যাগ আপডেট ব্যর্থ হয়েছে' : 'Failed to update flag')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'ফ্ল্যাগ আপডেট ব্যর্থ হয়েছে'
						: 'Failed to update flag';
			toast.error(msg);
		} finally {
			submittingFlag = false;
		}
	}

	async function savePolicy() {
		const budget = Number(policyForm.daily_budget);
		if (!Number.isFinite(budget) || budget < 1) {
			toast.error(
				i18n.isBangla
					? 'দৈনিক সর্বোচ্চ কল লিমিট অবশ্যই ১ বা তার বেশি হতে হবে'
					: 'Daily AI call budget must be at least 1'
			);
			return;
		}

		savingPolicy = true;
		try {
			const payload = {
				daily_budget: Math.round(budget),
				content_filter_mode: policyForm.content_filter_mode,
				human_override_alert: Boolean(policyForm.human_override_alert),
				feature_flags: { ...policyForm.feature_flags }
			};
			const res = await api.put('/admin/ai-governance/policy', payload);
			if (res.success) {
				toast.success(t('aigov_policy_saved'));
				await loadStats();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'পলিসি সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save policy')
				);
			}
		} catch (err: unknown) {
			const msg =
				err instanceof Error
					? err.message
					: i18n.isBangla
						? 'পলিসি সংরক্ষণ ব্যর্থ হয়েছে'
						: 'Failed to save policy';
			toast.error(msg);
		} finally {
			savingPolicy = false;
		}
	}

	function toggleFeatureSwitch(key: string) {
		policyForm.feature_flags = {
			...policyForm.feature_flags,
			[key]: !policyForm.feature_flags[key]
		};
	}

	function statusBadgeClass(status: string): string {
		switch (status) {
			case 'success':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			case 'error':
				return 'bg-rose-50 text-rose-700 border-rose-200';
			case 'blocked':
				return 'bg-red-50 text-red-700 border-red-200';
			case 'fallback':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			default:
				return 'bg-slate-100 text-slate-600 border-slate-200';
		}
	}

	function formatDateTime(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		const loc = i18n.locale === 'bn' ? 'bn-BD' : 'en-US';
		return d.toLocaleString(loc, { dateStyle: 'medium', timeStyle: 'short' });
	}

	// Derived helpers
	let isBusy = $derived(loadingStats || loadingLogs);
	let hasActiveFilters = $derived(
		Boolean(searchQuery.trim() || featureFilter || roleFilter || statusFilter || flaggedOnly)
	);

	let dailyBudgetLimit = $derived(
		Math.max(1, Number(stats?.policy?.daily_budget ?? policyForm.daily_budget ?? 2000))
	);
	let dailyBudgetPct = $derived(
		Math.min(100, Math.round(((stats?.calls_today ?? 0) / dailyBudgetLimit) * 100))
	);
	let dailyBudgetBarClass = $derived(
		dailyBudgetPct >= 90 ? 'bg-rose-500' : dailyBudgetPct >= 70 ? 'bg-amber-500' : 'bg-[#5B4DFF]'
	);

	let allFeatureKeys = $derived.by(() => {
		const keys = new Set<string>(Object.keys(FEATURE_META));
		for (const k of Object.keys(policyForm.feature_flags || {})) keys.add(k);
		for (const row of stats?.feature_breakdown || []) keys.add(row.feature);
		return Array.from(keys);
	});

	let enabledSwitchCount = $derived(
		allFeatureKeys.filter((k) => policyForm.feature_flags[k] !== false).length
	);

	onMount(refreshAll);
</script>

<svelte:head>
	<title>{t('aigov_page_title')} | KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6">
	<!-- Header -->
	<div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
		<div class="flex items-start gap-3">
			<div
				class="w-11 h-11 rounded-2xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
			>
				<Shield class="w-5 h-5" />
			</div>
			<div>
				<h1 class="text-xl font-extrabold text-slate-900 tracking-tight">
					{t('aigov_heading')}
				</h1>
				<p class="text-xs sm:text-sm text-slate-500 mt-0.5">{t('aigov_subtitle')}</p>
			</div>
		</div>

		<div class="flex flex-wrap items-center gap-2.5 self-start lg:self-auto">
			{#if stats}
				<div
					class="inline-flex items-center gap-2 px-3 py-1.5 rounded-xl border text-xs font-semibold {stats.provider_ready
						? 'bg-emerald-50/80 border-emerald-200 text-emerald-800'
						: 'bg-amber-50/80 border-amber-200 text-amber-800'}"
				>
					<span
						class="w-2 h-2 rounded-full {stats.provider_ready
							? 'bg-emerald-500 animate-pulse'
							: 'bg-amber-500'}"
					></span>
					<Cpu class="w-3.5 h-3.5 opacity-80" />
					<span class="font-mono font-bold">
						{stats.provider_name || 'AI'} · {stats.model_name || 'default'}
					</span>
					<span
						class="px-1.5 py-0.5 rounded-md text-[10px] font-bold {stats.provider_ready
							? 'bg-emerald-100 text-emerald-700'
							: 'bg-amber-100 text-amber-700'}"
					>
						{stats.provider_ready ? t('aigov_provider_ready') : t('aigov_provider_mock')}
					</span>
				</div>
			{/if}

			<Button
				variant="outline"
				class="rounded-xl border-slate-200 h-9 px-3.5 text-xs font-semibold gap-1.5 cursor-pointer"
				onclick={refreshAll}
				disabled={isBusy}
			>
				<RefreshCw class="w-3.5 h-3.5 {isBusy ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- Top-level Tabs -->
	<div class="inline-flex items-center gap-1 p-1 rounded-2xl bg-slate-100 border border-slate-200/70">
		<button
			type="button"
			onclick={() => (activeTab = 'overview')}
			class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-2 {activeTab === 'overview'
				? 'bg-[#5B4DFF] text-white shadow-xs'
				: 'text-slate-600 hover:text-slate-900'}"
		>
			<Activity class="w-3.5 h-3.5" />
			{t('aigov_tab_overview')}
		</button>
		<button
			type="button"
			onclick={() => (activeTab = 'policy')}
			class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer inline-flex items-center gap-2 {activeTab === 'policy'
				? 'bg-[#5B4DFF] text-white shadow-xs'
				: 'text-slate-600 hover:text-slate-900'}"
		>
			<SlidersHorizontal class="w-3.5 h-3.5" />
			{t('aigov_tab_policy')}
		</button>
	</div>

	{#if activeTab === 'overview'}
		<!-- 6 KPI Cards -->
		<div class="grid grid-cols-2 md:grid-cols-3 xl:grid-cols-6 gap-3.5">
			<!-- 1. Total Calls -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_total')}
					</span>
					<div
						class="w-7 h-7 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center"
					>
						<Sparkles class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="text-2xl font-black text-slate-900 font-mono">
					{formatNumber(stats?.total_calls ?? 0)}
				</div>
			</div>

			<!-- 2. Calls Today + Budget Progress Bar -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_today')}
					</span>
					<div class="w-7 h-7 rounded-lg bg-sky-50 text-sky-600 flex items-center justify-center">
						<Activity class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="flex items-baseline gap-1 font-mono">
					<span class="text-2xl font-black text-slate-900">
						{formatNumber(stats?.calls_today ?? 0)}
					</span>
					<span class="text-[10px] text-slate-400">
						/ {formatNumber(dailyBudgetLimit)}
					</span>
				</div>
				<div class="mt-2 h-1.5 w-full rounded-full bg-slate-100 overflow-hidden">
					<div
						class="h-full rounded-full transition-all {dailyBudgetBarClass}"
						style="width: {dailyBudgetPct}%"
					></div>
				</div>
			</div>

			<!-- 3. Avg Latency -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_latency')}
					</span>
					<div
						class="w-7 h-7 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center"
					>
						<Clock class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="text-2xl font-black text-[#5B4DFF] font-mono">
					{formatNumber(Math.round(stats?.avg_latency_ms ?? 0))}
					<span class="text-xs font-bold text-slate-400">ms</span>
				</div>
			</div>

			<!-- 4. Total Tokens & Est. Cost -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_tokens')}
					</span>
					<div
						class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center"
					>
						<Coins class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="text-xl font-black text-slate-900 font-mono truncate">
					{formatNumber(stats?.total_tokens ?? 0)}
				</div>
				<div class="text-[11px] font-mono font-bold text-emerald-600 mt-0.5">
					${(stats?.estimated_cost_usd ?? 0).toFixed(4)}
				</div>
			</div>

			<!-- 5. Flagged / Blocked -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_flagged')}
					</span>
					<div class="w-7 h-7 rounded-lg bg-rose-50 text-rose-600 flex items-center justify-center">
						<Flag class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="text-2xl font-black text-rose-600 font-mono">
					{formatNumber(stats?.flagged_calls ?? 0)}
				</div>
				{#if (stats?.error_calls ?? 0) > 0}
					<div class="text-[10px] font-semibold text-rose-500 mt-0.5 font-mono">
						{formatNumber(stats?.error_calls ?? 0)} err
					</div>
				{/if}
			</div>

			<!-- 6. Cache Hit Rate -->
			<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
				<div class="flex items-center justify-between mb-2">
					<span class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">
						{t('aigov_stat_cached')}
					</span>
					<div
						class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center"
					>
						<Zap class="w-3.5 h-3.5" />
					</div>
				</div>
				<div class="text-2xl font-black text-emerald-600 font-mono">
					{formatNumber((stats?.cache_hit_rate_pct ?? 0).toFixed(1))}%
				</div>
				<div class="text-[10px] text-slate-400 font-mono mt-0.5">
					{formatNumber(stats?.cached_calls ?? 0)} {t('aigov_cached_badge')}
				</div>
			</div>
		</div>

		<!-- Usage Breakdown by Feature -->
		{#if stats?.feature_breakdown && stats.feature_breakdown.length > 0}
			<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs p-5 space-y-3.5">
				<div class="flex items-center justify-between">
					<h2 class="text-sm font-extrabold text-slate-900 flex items-center gap-2">
						<Sparkles class="w-4 h-4 text-[#5B4DFF]" />
						{t('aigov_feature_breakdown')}
					</h2>
					<span class="text-[11px] text-slate-400 font-mono">
						{formatNumber(stats.feature_breakdown.length)}
					</span>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-2.5">
					{#each stats.feature_breakdown as item (item.feature)}
						<button
							type="button"
							onclick={() => filterByFeature(item.feature)}
							class="p-3 rounded-xl border text-left transition-all cursor-pointer {featureFilter === item.feature
								? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-2 ring-[#5B4DFF]/15'
								: 'border-slate-200/80 bg-slate-50/50 hover:bg-white hover:border-slate-300'}"
						>
							<div class="flex items-center justify-between gap-1.5 mb-1.5">
								<span class="text-xs font-bold text-slate-800 truncate">
									{featureLabel(item.feature)}
								</span>
								<span
									class="shrink-0 px-1.5 py-0.5 rounded-md text-[9px] font-bold {item.enabled
										? 'bg-emerald-50 text-emerald-700 border border-emerald-200/80'
										: 'bg-slate-200 text-slate-600'}"
								>
									{item.enabled ? t('active') : t('inactive')}
								</span>
							</div>
							<div class="flex items-center justify-between text-[11px] font-mono text-slate-500">
								<span class="font-extrabold text-slate-900">
									{formatNumber(item.calls)}
								</span>
								<span>{formatNumber(Math.round(item.avg_latency_ms || 0))}ms</span>
								<span>{formatNumber(item.tokens || 0)} tok</span>
								{#if (item.flagged || 0) > 0}
									<span class="text-rose-600 font-bold">
										⚑ {formatNumber(item.flagged)}
									</span>
								{/if}
							</div>
						</button>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Audit Logs Card -->
		<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
			<!-- Filter Bar -->
			<div class="p-4 border-b border-slate-100 space-y-3">
				<div class="flex flex-wrap items-center gap-2.5">
					<!-- Search -->
					<div class="relative flex-1 min-w-[200px]">
						<Search
							class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
						/>
						<label for="aigov-search" class="sr-only">{t('search')}</label>
						<input
							id="aigov-search"
							type="text"
							bind:value={searchQuery}
							oninput={handleSearchInput}
							placeholder={t('aigov_search_ph')}
							class="w-full pl-9 pr-3 py-2 rounded-xl border border-slate-200 text-xs text-slate-700 bg-slate-50 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] focus:bg-white transition-all"
						/>
					</div>

					<!-- Feature Filter -->
					<div>
						<label for="aigov-filter-feature" class="sr-only">{t('aigov_filter_feature')}</label>
						<select
							id="aigov-filter-feature"
							bind:value={featureFilter}
							onchange={applyFilters}
							class="h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">{t('aigov_filter_feature')}</option>
							{#each allFeatureKeys as key (key)}
								<option value={key}>{featureLabel(key)}</option>
							{/each}
						</select>
					</div>

					<!-- Role Filter -->
					<div>
						<label for="aigov-filter-role" class="sr-only">{t('aigov_filter_role')}</label>
						<select
							id="aigov-filter-role"
							bind:value={roleFilter}
							onchange={applyFilters}
							class="h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">{t('aigov_filter_role')}</option>
							<option value="customer">customer</option>
							<option value="merchant">merchant</option>
							<option value="rider">rider</option>
							<option value="admin">admin</option>
							<option value="super_admin">super_admin</option>
							<option value="system">system</option>
						</select>
					</div>

					<!-- Status Filter -->
					<div>
						<label for="aigov-filter-status" class="sr-only">{t('aigov_filter_status')}</label>
						<select
							id="aigov-filter-status"
							bind:value={statusFilter}
							onchange={applyFilters}
							class="h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
						>
							<option value="">{t('aigov_filter_status')}</option>
							<option value="success">success</option>
							<option value="error">error</option>
							<option value="blocked">blocked</option>
							<option value="fallback">fallback</option>
						</select>
					</div>

					<!-- Flagged Only Chip -->
					<button
						type="button"
						onclick={() => {
							flaggedOnly = !flaggedOnly;
							applyFilters();
						}}
						class="h-9 px-3 rounded-xl border text-xs font-bold inline-flex items-center gap-1.5 transition-all cursor-pointer {flaggedOnly
							? 'bg-rose-600 text-white border-rose-600 shadow-xs'
							: 'bg-white text-slate-600 border-slate-200 hover:border-rose-300 hover:text-rose-600'}"
					>
						<Flag class="w-3.5 h-3.5" />
						{t('aigov_filter_flagged_only')}
					</button>

					{#if hasActiveFilters}
						<Button
							variant="ghost"
							size="sm"
							class="h-9 px-2.5 text-xs text-slate-500 hover:text-slate-900 rounded-xl cursor-pointer"
							onclick={resetFilters}
						>
							{t('ord_clear_filters')}
						</Button>
					{/if}
				</div>
			</div>

			<!-- Logs List -->
			{#if loadingLogs}
				<div class="py-16 text-center">
					<div
						class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"
					></div>
					<p class="text-xs text-slate-500">{t('loading')}</p>
				</div>
			{:else if logs.length === 0}
				<div class="py-16 text-center space-y-2 px-4">
					<Shield class="w-11 h-11 text-slate-300 mx-auto" />
					<p class="text-sm font-bold text-slate-600">{t('aigov_empty_logs')}</p>
				</div>
			{:else}
				<div class="divide-y divide-slate-100">
					{#each logs as log (log.id)}
						<div class="p-4 hover:bg-slate-50/60 transition-colors space-y-2">
							<!-- Top Meta Row -->
							<div class="flex flex-wrap items-center justify-between gap-2">
								<div class="flex flex-wrap items-center gap-1.5">
									<Badge class="bg-violet-50 text-[#5B4DFF] border border-violet-200/80 text-[10px] font-bold gap-1">
										<Sparkles class="w-3 h-3" />
										{featureLabel(log.feature)}
									</Badge>

									<Badge variant="outline" class="border-slate-200 text-slate-600 font-mono text-[10px]">
										{log.provider ? `${log.provider} · ` : ''}{log.model || 'default'}
									</Badge>

									<Badge class="{statusBadgeClass(log.status)} border text-[10px] font-bold uppercase">
										{log.status || 'success'}
									</Badge>

									{#if log.cached}
										<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 text-[10px] font-bold gap-1">
											<Zap class="w-2.5 h-2.5" />
											{t('aigov_cached_badge')}
										</Badge>
									{/if}

									{#if log.flagged}
										<Badge class="bg-rose-100 text-rose-700 border border-rose-200 text-[10px] font-bold gap-1">
											<Flag class="w-2.5 h-2.5" />
											{t('aigov_flagged_badge')}
										</Badge>
									{/if}
								</div>

								<div class="flex items-center gap-2 text-[11px] text-slate-500">
									<span class="font-mono">
										{formatNumber(log.latency_ms ?? 0)}ms · {formatNumber(log.tokens_in ?? 0)}/{formatNumber(log.tokens_out ?? 0)} tok
									</span>
									<span class="text-slate-300">|</span>
									<span class="inline-flex items-center gap-1 font-medium text-slate-600">
										<User class="w-3 h-3 text-slate-400" />
										{log.user_name || log.user_role || 'system'}
										{#if log.user_name && log.user_role}
											<span class="text-slate-400">({log.user_role})</span>
										{/if}
									</span>
									<span class="text-slate-300 hidden sm:inline">|</span>
									<span class="font-mono text-[10px] text-slate-400 hidden sm:inline">
										{formatDateTime(log.created_at)}
									</span>
								</div>
							</div>

							<!-- Flag Reason Banner -->
							{#if log.flagged && log.flag_reason}
								<div
									class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-rose-50 border border-rose-200/80 text-[11px] text-rose-700 font-medium"
								>
									<ShieldAlert class="w-3.5 h-3.5 shrink-0" />
									<span>{log.flag_reason}</span>
								</div>
							{/if}

							<!-- Prompt & Response Preview + Actions -->
							<div class="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
								<div class="space-y-1 min-w-0 flex-1 text-xs">
									<p class="text-slate-800 truncate">
										<span class="font-bold text-slate-500 mr-1">Prompt:</span>
										{log.prompt_preview || '—'}
									</p>
									<p class="text-slate-500 truncate">
										<span class="font-bold text-slate-400 mr-1">Response:</span>
										{log.response_preview || '—'}
									</p>
								</div>

								<div class="flex items-center gap-1.5 shrink-0">
									<button
										type="button"
										onclick={() => openInspect(log)}
										class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg bg-slate-100 hover:bg-slate-200 text-slate-700 text-[11px] font-bold transition-colors cursor-pointer"
									>
										<Eye class="w-3 h-3" />
										{t('aigov_btn_inspect')}
									</button>
									<button
										type="button"
										onclick={() => openFlagModal(log)}
										class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg text-[11px] font-bold transition-colors cursor-pointer {log.flagged
											? 'bg-emerald-50 hover:bg-emerald-100 text-emerald-700 border border-emerald-200'
											: 'bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200'}"
									>
										<Flag class="w-3 h-3" />
										{log.flagged ? t('aigov_btn_unflag') : t('aigov_btn_flag')}
									</button>
								</div>
							</div>
						</div>
					{/each}
				</div>

				<!-- Pagination Footer -->
				<div
					class="px-4 py-3 border-t border-slate-100 bg-slate-50/60 flex items-center justify-between gap-3 text-xs"
				>
					<span class="text-slate-500 font-medium">
						{t('admin_page_of', { current: page, total: totalPages })}
						<span class="text-slate-400 font-mono ml-1.5">({formatNumber(totalLogs)})</span>
					</span>
					<div class="flex items-center gap-1.5">
						<Button
							variant="outline"
							size="sm"
							class="h-8 px-3 rounded-xl text-xs gap-1 cursor-pointer"
							disabled={page <= 1 || loadingLogs}
							onclick={() => loadLogs(page - 1)}
						>
							<ChevronLeft class="w-3.5 h-3.5" />
							{t('admin_prev')}
						</Button>
						<Button
							variant="outline"
							size="sm"
							class="h-8 px-3 rounded-xl text-xs gap-1 cursor-pointer"
							disabled={page >= totalPages || loadingLogs}
							onclick={() => loadLogs(page + 1)}
						>
							{t('admin_next')}
							<ChevronRight class="w-3.5 h-3.5" />
						</Button>
					</div>
				</div>
			{/if}
		</div>
	{:else}
		<!-- Tab 2: Safety Policy & Feature Kill-Switches -->
		<div class="space-y-6">
			<!-- Daily Quota & Guardrails Card -->
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardHeader class="border-b border-slate-100 pb-4">
					<CardTitle class="text-base font-extrabold text-slate-900 flex items-center gap-2">
						<Shield class="w-5 h-5 text-[#5B4DFF]" />
						{t('aigov_policy_budget_title')}
					</CardTitle>
				</CardHeader>
				<CardContent class="pt-5 space-y-6">
					<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
						<!-- Daily Max AI Call Limit -->
						<div>
							<label
								for="aigov-daily-budget"
								class="block text-xs font-bold text-slate-700 mb-1.5"
							>
								{t('aigov_policy_budget_label')}
							</label>
							<input
								id="aigov-daily-budget"
								type="number"
								min={1}
								step={100}
								bind:value={policyForm.daily_budget}
								class="w-full h-10 px-3.5 rounded-xl border border-slate-200 text-sm font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
							/>
							{#if stats}
								<p class="text-[11px] text-slate-400 mt-1.5 font-mono">
									{t('aigov_stat_today')}: {formatNumber(stats.calls_today ?? 0)} / {formatNumber(
										policyForm.daily_budget || 0
									)}
								</p>
							{/if}
						</div>

						<!-- Human Override Alert Toggle -->
						<div class="flex items-center justify-between p-4 rounded-xl bg-slate-50 border border-slate-200/80">
							<div class="pr-4">
								<label
									for="aigov-human-alert"
									class="text-xs font-bold text-slate-800 block cursor-pointer"
								>
									{t('aigov_policy_human_alert')}
								</label>
								<p class="text-[11px] text-slate-500 mt-0.5">
									{i18n.isBangla
										? 'সন্দেহজনক বা ফ্ল্যাগড AI রেসপন্স শনাক্ত হলে অ্যাডমিনদের সতর্ক করুন'
										: 'Notify admins when high-risk or flagged AI outputs require human review'}
								</p>
							</div>
							<button
								id="aigov-human-alert"
								type="button"
								role="switch"
								aria-label={t('aigov_policy_human_alert')}
								aria-checked={policyForm.human_override_alert}
								onclick={() => (policyForm.human_override_alert = !policyForm.human_override_alert)}
								class="relative inline-flex h-6 w-11 shrink-0 rounded-full transition-colors cursor-pointer {policyForm.human_override_alert
									? 'bg-[#5B4DFF]'
									: 'bg-slate-300'}"
							>
								<span
									class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-xs transition-transform mt-0.5 {policyForm.human_override_alert
										? 'translate-x-5.5'
										: 'translate-x-0.5'}"
								></span>
							</button>
						</div>
					</div>

					<!-- Content Safety Filter Mode -->
					<div>
						<span class="block text-xs font-bold text-slate-700 mb-2">
							{t('aigov_policy_filter_label')}
						</span>
						<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
							{#each [
								{
									mode: 'strict',
									label: t('aigov_filter_strict'),
									descEn: 'Maximum safety filtering; blocks borderline prompts immediately',
									descBn: 'সর্বোচ্চ সেফটি ফিল্টার; সন্দেহজনক প্রম্পট সাথে সাথে ব্লক করে'
								},
								{
									mode: 'balanced',
									label: t('aigov_filter_balanced'),
									descEn: 'Recommended default balancing safety guardrails and helpfulness',
									descBn: 'সেফটি গার্ডরেইল ও ব্যবহারযোগ্যতার ভারসাম্যপূর্ণ ডিফল্ট মোড'
								},
								{
									mode: 'relaxed',
									label: t('aigov_filter_relaxed'),
									descEn: 'Minimal filtering; blocks only severe policy violations',
									descBn: 'ন্যূনতম ফিল্টার; কেবল গুরুতর নীতিমালা লঙ্ঘন ব্লক করে'
								}
							] as opt (opt.mode)}
								{@const selected = policyForm.content_filter_mode === opt.mode}
								<button
									type="button"
									onclick={() => (policyForm.content_filter_mode = opt.mode)}
									class="p-3.5 rounded-xl border text-left transition-all cursor-pointer {selected
										? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-2 ring-[#5B4DFF]/15'
										: 'border-slate-200 hover:border-slate-300 bg-white'}"
								>
									<div class="flex items-center justify-between mb-1">
										<span class="text-xs font-extrabold {selected ? 'text-[#5B4DFF]' : 'text-slate-800'}">
											{opt.label}
										</span>
										{#if selected}
											<CheckCircle2 class="w-4 h-4 text-[#5B4DFF]" />
										{/if}
									</div>
									<p class="text-[11px] text-slate-500">
										{i18n.isBangla ? opt.descBn : opt.descEn}
									</p>
								</button>
							{/each}
						</div>
					</div>
				</CardContent>
			</Card>

			<!-- Feature Kill-Switches Card -->
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardHeader class="border-b border-slate-100 pb-4 flex flex-row items-center justify-between">
					<div>
						<CardTitle class="text-base font-extrabold text-slate-900 flex items-center gap-2">
							<Power class="w-5 h-5 text-[#5B4DFF]" />
							{t('aigov_policy_switches_title')}
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">{t('aigov_policy_switches_sub')}</p>
					</div>
					<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 font-mono text-xs font-bold">
						{formatNumber(enabledSwitchCount)} / {formatNumber(allFeatureKeys.length)} {t('active')}
					</Badge>
				</CardHeader>
				<CardContent class="pt-5">
					<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
						{#each allFeatureKeys as key (key)}
							{@const isEnabled = policyForm.feature_flags[key] !== false}
							<div
								class="p-3.5 rounded-xl border flex items-center justify-between gap-3 transition-colors {isEnabled
									? 'border-slate-200/90 bg-white'
									: 'border-rose-200/70 bg-rose-50/30'}"
							>
								<div class="min-w-0">
									<div class="flex items-center gap-2">
										<label
											for="switch-{key}"
											class="text-xs font-extrabold text-slate-900 truncate cursor-pointer"
										>
											{featureLabel(key)}
										</label>
										<span class="text-[10px] font-mono text-slate-400 hidden sm:inline">
											{key}
										</span>
									</div>
									<p class="text-[11px] text-slate-500 mt-0.5 line-clamp-1">
										{featureDesc(key)}
									</p>
								</div>

								<div class="flex items-center gap-2 shrink-0">
									<span
										class="text-[10px] font-bold {isEnabled ? 'text-emerald-600' : 'text-rose-600'}"
									>
										{isEnabled ? t('active') : t('inactive')}
									</span>
									<button
										id="switch-{key}"
										type="button"
										role="switch"
										aria-label={featureLabel(key)}
										aria-checked={isEnabled}
										onclick={() => toggleFeatureSwitch(key)}
										class="relative inline-flex h-6 w-11 shrink-0 rounded-full transition-colors cursor-pointer {isEnabled
											? 'bg-[#5B4DFF]'
											: 'bg-slate-300'}"
									>
										<span
											class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-xs transition-transform mt-0.5 {isEnabled
												? 'translate-x-5.5'
												: 'translate-x-0.5'}"
										></span>
									</button>
								</div>
							</div>
						{/each}
					</div>

					<div class="mt-6 pt-4 border-t border-slate-100 flex items-center justify-between gap-3">
						<div class="text-[11px] text-slate-400 font-mono">
							{#if policyForm.updated_at}
								{formatDateTime(policyForm.updated_at)}
							{/if}
						</div>
						<Button
							class="rounded-xl h-10 px-5 text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white shadow-xs cursor-pointer"
							onclick={savePolicy}
							disabled={savingPolicy}
						>
							{#if savingPolicy}
								<RefreshCw class="w-4 h-4 mr-1.5 animate-spin" />
							{:else}
								<Save class="w-4 h-4 mr-1.5" />
							{/if}
							{t('aigov_policy_save')}
						</Button>
					</div>
				</CardContent>
			</Card>
		</div>
	{/if}
</div>

<!-- Inspect Full Log Modal -->
<Dialog.Root bind:open={inspectModalOpen}>
	<Dialog.Content class="sm:max-w-2xl rounded-2xl p-6 bg-white max-h-[88vh] overflow-y-auto">
		{#if inspectTarget}
			<Dialog.Header>
				<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
					<Sparkles class="w-5 h-5 text-[#5B4DFF]" />
					{t('aigov_modal_log_title')}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-500 flex flex-wrap items-center gap-2 mt-1">
					<Badge class="bg-violet-50 text-[#5B4DFF] border border-violet-200 text-[10px] font-bold">
						{featureLabel(inspectTarget.feature)}
					</Badge>
					<Badge variant="outline" class="font-mono text-[10px]">
						{inspectTarget.provider ? `${inspectTarget.provider} · ` : ''}{inspectTarget.model}
					</Badge>
					<Badge class="{statusBadgeClass(inspectTarget.status)} border text-[10px] uppercase font-bold">
						{inspectTarget.status}
					</Badge>
				</Dialog.Description>
			</Dialog.Header>

			<div class="space-y-4 mt-2 text-xs">
				<!-- Metrics Grid -->
				<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 p-3.5 rounded-xl bg-slate-50 border border-slate-200/80">
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('aigov_tokens_in_out')}
						</span>
						<span class="font-mono font-bold text-slate-900">
							{formatNumber(inspectTarget.tokens_in ?? 0)} / {formatNumber(inspectTarget.tokens_out ?? 0)}
						</span>
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('aigov_stat_latency')}
						</span>
						<span class="font-mono font-bold text-[#5B4DFF]">
							{formatNumber(inspectTarget.latency_ms ?? 0)} ms
						</span>
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('aigov_filter_role')}
						</span>
						<span class="font-bold text-slate-800">
							{inspectTarget.user_name || inspectTarget.user_role || 'system'}
						</span>
					</div>
					<div>
						<span class="text-[10px] font-bold text-slate-400 uppercase block">
							{t('ref_col_date')}
						</span>
						<span class="font-mono text-slate-600">
							{formatDateTime(inspectTarget.created_at)}
						</span>
					</div>
				</div>

				{#if inspectTarget.flagged}
					<div
						class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 flex items-start gap-2"
					>
						<AlertTriangle class="w-4 h-4 text-rose-600 shrink-0 mt-0.5" />
						<div>
							<div class="font-bold">{t('aigov_flagged_badge')}</div>
							<div class="mt-0.5">{inspectTarget.flag_reason || '—'}</div>
						</div>
					</div>
				{/if}

				<div>
					<div class="text-[11px] font-bold text-slate-500 uppercase mb-1.5">Prompt</div>
					<pre
						class="p-3.5 rounded-xl bg-slate-900 text-slate-100 text-xs font-mono whitespace-pre-wrap break-words max-h-52 overflow-y-auto">{inspectTarget.prompt_preview || '—'}</pre>
				</div>

				<div>
					<div class="text-[11px] font-bold text-slate-500 uppercase mb-1.5">Response</div>
					<pre
						class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-slate-800 text-xs font-mono whitespace-pre-wrap break-words max-h-60 overflow-y-auto">{inspectTarget.response_preview || '—'}</pre>
				</div>
			</div>

			<Dialog.Footer class="mt-4 flex items-center justify-between gap-2">
				<Button
					variant="outline"
					class="rounded-xl text-xs gap-1.5 cursor-pointer {inspectTarget.flagged
						? 'text-emerald-700 border-emerald-200 hover:bg-emerald-50'
						: 'text-rose-700 border-rose-200 hover:bg-rose-50'}"
					onclick={() => {
						const target = inspectTarget;
						inspectModalOpen = false;
						if (target) openFlagModal(target);
					}}
				>
					<Flag class="w-3.5 h-3.5" />
					{inspectTarget.flagged ? t('aigov_btn_unflag') : t('aigov_btn_flag')}
				</Button>
				<Button
					variant="outline"
					class="rounded-xl text-xs cursor-pointer"
					onclick={() => (inspectModalOpen = false)}
				>
					{t('cancel')}
				</Button>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>

<!-- Flag / Unflag Modal -->
<Dialog.Root bind:open={flagModalOpen}>
	<Dialog.Content class="sm:max-w-md rounded-2xl p-6 bg-white">
		{#if flagTarget}
			<Dialog.Header>
				<Dialog.Title class="text-base font-extrabold text-slate-900 flex items-center gap-2">
					{#if flagTarget.flagged}
						<XCircle class="w-5 h-5 text-emerald-600" />
						{t('aigov_btn_unflag')}
					{:else}
						<Flag class="w-5 h-5 text-rose-600" />
						{t('aigov_modal_flag_title')}
					{/if}
				</Dialog.Title>
				<Dialog.Description class="text-xs text-slate-500 mt-1">
					{featureLabel(flagTarget.feature)} · {flagTarget.model}
				</Dialog.Description>
			</Dialog.Header>

			<div class="space-y-3 mt-2">
				{#if !flagTarget.flagged}
					<div>
						<label for="aigov-flag-reason" class="block text-xs font-bold text-slate-700 mb-1.5">
							{t('aigov_flag_reason_label')} <span class="text-rose-500">*</span>
						</label>
						<textarea
							id="aigov-flag-reason"
							rows="3"
							bind:value={flagReason}
							placeholder={t('aigov_flag_reason_ph')}
							class="w-full p-3 rounded-xl border border-slate-200 text-xs text-slate-800 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF] resize-none"
						></textarea>
					</div>
				{:else}
					<div class="p-3 rounded-xl bg-rose-50 border border-rose-200/80 text-xs text-rose-800">
						<span class="font-bold block mb-0.5">{t('aigov_flag_reason_label')}:</span>
						{flagTarget.flag_reason || '—'}
					</div>
				{/if}
			</div>

			<Dialog.Footer class="mt-4 flex items-center justify-end gap-2">
				<Button
					variant="outline"
					class="rounded-xl text-xs cursor-pointer"
					onclick={() => (flagModalOpen = false)}
					disabled={submittingFlag}
				>
					{t('cancel')}
				</Button>
				{#if flagTarget.flagged}
					<Button
						class="rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer"
						onclick={() => submitFlag(false)}
						disabled={submittingFlag}
					>
						{#if submittingFlag}
							<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{/if}
						{t('aigov_btn_unflag')}
					</Button>
				{:else}
					<Button
						class="rounded-xl text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white cursor-pointer"
						onclick={() => submitFlag(true)}
						disabled={submittingFlag}
					>
						{#if submittingFlag}
							<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{/if}
						{t('aigov_btn_flag')}
					</Button>
				{/if}
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
