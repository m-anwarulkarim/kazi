<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import AdLivePreview from '$lib/components/ads/AdLivePreview.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		AlertTriangle,
		Loader2,
		Megaphone,
		Plus,
		Layers,
		Sparkles,
		Eye,
		MousePointerClick,
		TrendingUp,
		DollarSign,
		RefreshCw,
		Play,
		Pause,
		Trash2,
		Pencil,
		Calendar,
		Store,
		Target,
		Sliders,
		CheckCircle2,
		XCircle,
		Search,
		ChevronRight,
		ExternalLink
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	const canCreate = $derived(auth.hasPermission('promotions.create'));
	const canEdit = $derived(auth.hasPermission('promotions.edit'));
	const canDelete = $derived(auth.hasPermission('promotions.delete'));
	const canApprove = $derived(auth.hasPermission('promotions.approve'));

	// Tabs: 'campaigns' | 'ad_sets' | 'ads' | 'pending'
	let activeTab = $state<'campaigns' | 'ad_sets' | 'ads' | 'pending'>('campaigns');
	let statusFilter = $state<string>('all');
	let searchQuery = $state<string>('');
	let loading = $state<boolean>(true);
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	// Moderation review modal state
	let reviewTarget = $state<CampaignItem | null>(null);
	let rejectReason = $state<string>('');
	let reviewing = $state<boolean>(false);

	interface Summary {
		total_campaigns: number;
		active_count: number;
		paused_count: number;
		pending_review_count?: number;
		total_ad_sets: number;
		total_ads: number;
		total_budget: number;
		total_spent: number;
		total_impressions: number;
		total_clicks: number;
		total_conversions: number;
		attributed_orders?: number;
		attributed_revenue?: number;
		avg_ctr: number;
		total_ad_revenue: number;
		roas?: number;
	}

	interface CampaignItem {
		id: string;
		merchant_id?: string;
		merchant_name: string;
		name: string;
		type?: string;
		service_slug?: string | null;
		objective: string;
		buying_type: string;
		budget_total: number;
		budget_daily: number;
		spent_total: number;
		locked_budget?: number;
		status: string;
		approval_status?: string;
		rejection_reason?: string | null;
		ad_sets_count: number;
		ads_count: number;
		impressions: number;
		clicks: number;
		conversions: number;
		attributed_orders?: number;
		attributed_revenue?: number;
		ctr_pct: number;
		roas?: number;
		created_at: string;
	}

	interface AdSetItem {
		id: string;
		campaign_id: string;
		campaign_name: string;
		merchant_id?: string;
		merchant_name: string;
		name: string;
		status: string;
		bid_model: string;
		bid_amount: number;
		budget_type: string;
		budget: number;
		spent: number;
		placements: string[];
		audience_type: string;
		ads_count: number;
		impressions: number;
		clicks: number;
		conversions: number;
		ctr_pct: number;
		created_at: string;
	}

	interface AdCreativeItem {
		id: string;
		campaign_id: string;
		campaign_name: string;
		ad_set_id: string;
		ad_set_name: string;
		merchant_name: string;
		name: string;
		status: string;
		format: string;
		headline?: string;
		body?: string;
		media_url?: string;
		cta_text?: string;
		cta_link?: string;
		impressions: number;
		clicks: number;
		conversions: number;
		ctr_pct: number;
		created_at: string;
	}

	let summary = $state<Summary>({
		total_campaigns: 0,
		active_count: 0,
		paused_count: 0,
		total_ad_sets: 0,
		total_ads: 0,
		total_budget: 0,
		total_spent: 0,
		total_impressions: 0,
		total_clicks: 0,
		total_conversions: 0,
		avg_ctr: 0,
		total_ad_revenue: 0
	});

	let campaigns = $state<CampaignItem[]>([]);
	let pendingCampaigns = $state<CampaignItem[]>([]);
	let adSets = $state<AdSetItem[]>([]);
	let ads = $state<AdCreativeItem[]>([]);

	const reviewCreative = $derived.by(() => {
		if (!reviewTarget) return null;
		return ads.find((a) => a.campaign_id === reviewTarget?.id) ?? null;
	});

	function scheduleLoadAll() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			void loadAll();
		}, 250);
	}

	async function submitModeration(action: 'approve' | 'reject') {
		if (!reviewTarget || !canApprove || reviewing) return;
		if (action === 'reject' && rejectReason.trim().length < 3) {
			toast.error('Please enter a rejection reason (at least 3 characters)');
			return;
		}
		reviewing = true;
		try {
			const res = await api.post<any>(`/admin/ads/campaigns/${reviewTarget.id}/review`, {
				action,
				reason: rejectReason.trim()
			});
			if (res?.success === false) {
				toast.error(res.message || 'Moderation action failed');
				return;
			}
			toast.success(
				action === 'approve'
					? 'Ad campaign approved and live!'
					: 'Ad campaign rejected and unspent budget refunded'
			);
			reviewTarget = null;
			rejectReason = '';
			await loadAll();
		} catch (err: any) {
			toast.error(err?.message || 'Moderation action failed');
		} finally {
			reviewing = false;
		}
	}

	async function loadAll() {
		loading = true;
		try {
			const [sumRes, campRes, pendingRes, setRes, adsRes] = await Promise.all([
				api.get<any>('/admin/ads/overview').catch(() => null),
				api.get<any>(`/admin/ads/campaigns?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null),
				api.get<any>('/admin/ads/campaigns?status=pending_review&limit=50').catch(() => null),
				api.get<any>(`/admin/ads/ad-sets?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null),
				api.get<any>(`/admin/ads/creatives?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null)
			]);

			const s = sumRes?.data || sumRes;
			if (s && typeof s.total_campaigns === 'number') summary = s;

			const p = pendingRes?.data || pendingRes;
			pendingCampaigns = Array.isArray(p?.items) ? p.items : Array.isArray(p) ? p : [];

			const c = campRes?.data || campRes;
			if (c?.campaigns) campaigns = c.campaigns;
			else if (Array.isArray(c)) campaigns = c;

			const set = setRes?.data || setRes;
			if (set?.ad_sets) adSets = set.ad_sets;
			else if (Array.isArray(set)) adSets = set;

			const ad = adsRes?.data || adsRes;
			if (ad?.ads) ads = ad.ads;
			else if (Array.isArray(ad)) ads = ad;
		} catch (err: any) {
			toast.error(t('failed_to_load_ad_data'));
		} finally {
			loading = false;
		}
	}

	async function toggleCampaignStatus(c: CampaignItem) {
		const next = c.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/campaigns/${c.id}/status`, { status: next });
			c.status = next;
			toast.success(`Campaign ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleAdSetStatus(s: AdSetItem) {
		const next = s.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/ad-sets/${s.id}/status`, { status: next });
			s.status = next;
			toast.success(`Ad Set ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleAdStatus(a: AdCreativeItem) {
		const next = a.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/creatives/${a.id}/status`, { status: next });
			a.status = next;
			toast.success(`Ad ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	let deleteTarget = $state<{ kind: 'campaign' | 'ad_set' | 'ad'; id: string; name: string } | null>(null);
	let deleting = $state(false);

	function requestDelete(kind: 'campaign' | 'ad_set' | 'ad', id: string, name: string) {
		deleteTarget = { kind, id, name };
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		const { kind, id } = deleteTarget;
		deleting = true;
		try {
			if (kind === 'campaign') {
				await api.delete(`/admin/ads/campaigns/${id}`);
				campaigns = campaigns.filter((c) => c.id !== id);
				toast.success(t('campaign_deleted'));
			} else if (kind === 'ad_set') {
				await api.delete(`/admin/ads/ad-sets/${id}`);
				adSets = adSets.filter((s) => s.id !== id);
				toast.success(t('ad_set_deleted'));
			} else {
				await api.delete(`/admin/ads/creatives/${id}`);
				ads = ads.filter((a) => a.id !== id);
				toast.success(t('ad_deleted'));
			}
			deleteTarget = null;
			loadAll();
		} catch (err: any) {
			toast.error(err?.message || (t('ui_failed_to_delete')));
		} finally {
			deleting = false;
		}
	}

	let lastCountryCode = $state('');
	$effect(() => {
		const code = country.code;
		if (code && code !== lastCountryCode) {
			lastCountryCode = code;
			void loadAll();
		}
	});

	onMount(() => {
		lastCountryCode = country.code;
		void loadAll();
		return () => {
			if (searchTimer) clearTimeout(searchTimer);
		};
	});
</script>

<svelte:head>
	<title>{t('ads_manager')} — KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-16">
	<!-- Top Header Banner -->
	<div class="bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white rounded-3xl p-6 sm:p-8 shadow-xl relative overflow-hidden border border-indigo-900/40">
		<div class="absolute -right-8 -top-8 w-48 h-48 bg-indigo-500/10 rounded-full blur-3xl pointer-events-none"></div>
		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div>
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-indigo-500/20 border border-indigo-400/30 text-indigo-300 text-xs font-semibold mb-3">
					<Sparkles class="w-3.5 h-3.5" />
					<span>{t('meta_ads_engine')}</span>
				</div>
				<h1 class="text-2xl sm:text-3xl font-black tracking-tight text-white flex items-center gap-3">
					<Megaphone class="w-7 h-7 text-indigo-400" />
					{t('kazi_ads_manager')}
				</h1>
				<p class="text-indigo-200/80 text-sm mt-1 max-w-xl">
					{t('enterprise_3level_facebookinspired_advertising_pla')}
				</p>
			</div>

			<!-- Action Buttons -->
			{#if canCreate}
			<div class="flex flex-wrap items-center gap-2.5">
				<a
					href="/admin/ads/campaigns/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-md transition-all cursor-pointer"
				>
					<Plus class="w-4 h-4" />
					{t('create_campaign')}
				</a>
				<a
					href="/admin/ads/ad-sets/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-white/10 hover:bg-white/20 text-white text-xs font-bold rounded-xl backdrop-blur-xs transition-all cursor-pointer border border-white/15"
				>
					<Plus class="w-4 h-4" />
					{t('create_ad_set')}
				</a>
				<a
					href="/admin/ads/creatives/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-white/10 hover:bg-white/20 text-white text-xs font-bold rounded-xl backdrop-blur-xs transition-all cursor-pointer border border-white/15"
				>
					<Plus class="w-4 h-4" />
					{t('create_ad')}
				</a>
			</div>
			{/if}
		</div>
	</div>

	<!-- 6 KPI Metric Cards -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3.5">
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('mads_stat_active')}</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(summary.active_count)}</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{t('total')}: {formatNumber(summary.total_campaigns)}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('sets_ads')}</div>
				<div class="text-2xl font-black text-indigo-600 mt-1 font-mono">
					{formatNumber(summary.total_ad_sets)} / {formatNumber(summary.total_ads)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{t('sets_creatives')}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('total_spent')}</div>
				<div class="text-2xl font-black text-emerald-600 mt-1 font-mono">
					{formatPrice(summary.total_spent / 100, country.current.currency_code)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{t('budget')}: {formatPrice(summary.total_budget / 100, country.current.currency_code)}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('impressions')}</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">
					{formatNumber(summary.total_impressions)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{t('total_views')}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{t('clicks_ctr')}</div>
				<div class="text-2xl font-black text-amber-600 mt-1 font-mono">
					{formatNumber(summary.total_clicks)}
				</div>
				<div class="text-[11px] text-slate-500 font-bold mt-0.5">CTR: {summary.avg_ctr.toFixed(2)}%</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">ROAS / Orders</div>
				<div class="text-2xl font-black text-purple-600 mt-1 font-mono">
					{(summary.roas || 0) > 0 ? `${Number(summary.roas).toFixed(1)}x` : formatNumber(summary.total_conversions)}
				</div>
				<div class="text-[11px] text-slate-500 mt-0.5 truncate">
					Rev: {formatPrice((summary.attributed_revenue || summary.total_ad_revenue || 0) / 100, country.current.currency_code)} · {formatNumber(summary.attributed_orders ?? summary.total_conversions)} ord
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Master Meta 3-Level Tabs & Controls -->
	<div class="bg-white rounded-3xl border border-slate-200/80 shadow-xs overflow-hidden">
		<!-- Tabs Header -->
		<div class="flex flex-col sm:flex-row sm:items-center justify-between border-b border-slate-100 px-6 pt-5 pb-3 gap-4">
			<div class="flex items-center gap-2 p-1 bg-slate-100 rounded-2xl w-fit">
				<button
					type="button"
					onclick={() => (activeTab = 'campaigns')}
					class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-2 {activeTab === 'campaigns'
						? 'bg-white text-indigo-600 shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<Megaphone class="w-3.5 h-3.5" />
					<span>{t('1_campaigns')}</span>
					<span class="px-1.5 py-0.2 rounded-full text-[10px] bg-slate-200/80 font-mono text-slate-700">{formatNumber(campaigns.length)}</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'ad_sets')}
					class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-2 {activeTab === 'ad_sets'
						? 'bg-white text-indigo-600 shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<Target class="w-3.5 h-3.5" />
					<span>{t('2_ad_sets')}</span>
					<span class="px-1.5 py-0.2 rounded-full text-[10px] bg-slate-200/80 font-mono text-slate-700">{formatNumber(adSets.length)}</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'ads')}
					class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-2 {activeTab === 'ads'
						? 'bg-white text-indigo-600 shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<Layers class="w-3.5 h-3.5" />
					<span>{t('3_ads')}</span>
					<span class="px-1.5 py-0.2 rounded-full text-[10px] bg-slate-200/80 font-mono text-slate-700">{formatNumber(ads.length)}</span>
				</button>

				<button
					type="button"
					onclick={() => (activeTab = 'pending')}
					class="px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-2 {activeTab === 'pending'
						? 'bg-white text-amber-700 shadow-xs'
						: 'text-slate-600 hover:text-slate-900'}"
				>
					<AlertTriangle class="w-3.5 h-3.5 text-amber-500" />
					<span>Pending Approval</span>
					<span class="px-1.5 py-0.2 rounded-full text-[10px] font-mono {pendingCampaigns.length > 0 ? 'bg-amber-500 text-white' : 'bg-slate-200/80 text-slate-700'}">
						{formatNumber(pendingCampaigns.length)}
					</span>
				</button>
			</div>

			<!-- Filter & Search Controls -->
			<div class="flex items-center gap-3">
				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<input
						type="text"
						bind:value={searchQuery}
						oninput={scheduleLoadAll}
						placeholder={t('search_by_namemerchant')}
						class="pl-8 pr-3 py-1.5 bg-slate-50 border border-slate-200 rounded-xl text-xs text-slate-800 placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-indigo-500 w-48 sm:w-60"
					/>
				</div>

				<select
					bind:value={statusFilter}
					onchange={() => loadAll()}
					class="px-3 py-1.5 bg-slate-50 border border-slate-200 rounded-xl text-xs text-slate-700 font-semibold focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="all">{t('admin_filter_all_status')}</option>
					<option value="active">{t('active')}</option>
					<option value="paused">{t('mads_status_paused')}</option>
					<option value="draft">{t('mads_status_draft')}</option>
					<option value="pending_review">Pending Review</option>
					<option value="rejected">Rejected</option>
				</select>

				<button
					type="button"
					onclick={loadAll}
					class="p-2 rounded-xl hover:bg-slate-100 text-slate-500 hover:text-slate-800 transition-colors"
					title={t('refresh')}
				>
					<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
				</button>
			</div>
		</div>

		<!-- Table Contents based on activeTab -->
		<div class="p-6">
			{#if activeTab === 'campaigns'}
				<!-- TAB 1: CAMPAIGNS -->
				<div class="overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead>
							<tr class="border-b border-slate-100 text-slate-400 font-bold uppercase text-[10px] tracking-wider">
								<th class="py-3 px-3">{t('admin_col_status')}</th>
								<th class="py-3 px-3">{t('mads_field_name')}</th>
								<th class="py-3 px-3">{t('objective')}</th>
								<th class="py-3 px-3">{t('comm_type_merchant')}</th>
								<th class="py-3 px-3 text-center">{t('setsads')}</th>
								<th class="py-3 px-3">{t('budget')}</th>
								<th class="py-3 px-3">{t('mads_spent_label')}</th>
								<th class="py-3 px-3 text-right">{t('impressions')}</th>
								<th class="py-3 px-3 text-right">{t('clicks_ctr_22')}</th>
								<th class="py-3 px-3 text-right">{t('admin_col_action')}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if campaigns.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{t('no_campaigns_found')}
									</td>
								</tr>
							{:else}
								{#each campaigns as c}
									<tr class="hover:bg-slate-50/70 transition-colors">
										<!-- Status Toggle -->
										<td class="py-3.5 px-3">
											<button
												type="button"
												onclick={() => toggleCampaignStatus(c)}
												class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-all {c.status === 'active'
													? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
													: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
											>
												{#if c.status === 'active'}
													<Play class="w-3 h-3 fill-emerald-600 text-emerald-600" />
													<span>{t('active')}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{t('mads_status_paused')}</span>
												{/if}
											</button>
										</td>

										<!-- Name & View Link -->
										<td class="py-3.5 px-3">
											<a
												href="/admin/ads/campaigns/{c.id}"
												class="font-bold text-slate-900 hover:text-indigo-600 transition-colors block text-sm"
											>
												{c.name}
											</a>
											<span class="text-[10px] text-slate-400 font-mono">ID: {c.id.slice(0, 8)}...</span>
										</td>

										<!-- Objective Badge -->
										<td class="py-3.5 px-3">
											<span
												class="px-2 py-0.5 rounded-md text-[10px] font-extrabold uppercase font-mono {c.objective === 'awareness'
													? 'bg-purple-50 text-purple-700 border border-purple-200'
													: c.objective === 'conversion'
														? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
														: 'bg-indigo-50 text-indigo-700 border border-indigo-200'}"
											>
												{c.objective}
											</span>
										</td>

										<!-- Merchant -->
										<td class="py-3.5 px-3 font-semibold text-slate-700">
											{c.merchant_name}
										</td>

										<!-- Sets/Ads Count -->
										<td class="py-3.5 px-3 text-center font-mono font-bold text-slate-700">
											<span class="text-indigo-600">{formatNumber(c.ad_sets_count)}</span> /
											<span class="text-slate-500">{formatNumber(c.ads_count)}</span>
										</td>

										<!-- Budget -->
										<td class="py-3.5 px-3 font-mono font-semibold text-slate-800">
											{formatPrice(c.budget_total / 100, (c as any).currency_code || country.current.currency_code)}
										</td>

										<!-- Spent -->
										<td class="py-3.5 px-3 font-mono font-bold text-emerald-600">
											{formatPrice(c.spent_total / 100, (c as any).currency_code || country.current.currency_code)}
										</td>

										<!-- Impressions -->
										<td class="py-3.5 px-3 text-right font-mono text-slate-700">
											{formatNumber(c.impressions)}
										</td>

										<!-- Clicks & CTR -->
										<td class="py-3.5 px-3 text-right">
											<div class="font-mono font-bold text-slate-900">{formatNumber(c.clicks)}</div>
											<div class="text-[10px] text-amber-600 font-mono font-semibold">{c.ctr_pct.toFixed(2)}% CTR</div>
										</td>

										<!-- Actions -->
										<td class="py-3.5 px-3 text-right">
											<div class="inline-flex items-center gap-1.5">
												<a
													href="/admin/ads/campaigns/{c.id}"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('view_campaign')}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/campaigns/{c.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('edit_campaign')}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<a
													href={c.ad_sets_count > 0 ? `/admin/ads/campaigns/${c.id}` : `/admin/ads/ad-sets/create?campaign_id=${c.id}`}
													class="px-2 py-1 rounded-lg bg-indigo-50 text-indigo-700 hover:bg-indigo-100 text-[10px] font-bold transition-colors"
													title={c.ad_sets_count > 0 ? (t('ui_view_edit_ad_sets')) : t('add_ad_set')}
												>
													{c.ad_sets_count > 0 ? `Sets (${c.ad_sets_count})` : '+ Set'}
												</a>
												<button
													type="button"
													onclick={() => requestDelete('campaign', c.id, c.name)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={t('delete')}
												>
													<Trash2 class="w-3.5 h-3.5" />
												</button>
											</div>
										</td>
									</tr>
								{/each}
							{/if}
						</tbody>
					</table>
				</div>
			{:else if activeTab === 'ad_sets'}
				<!-- TAB 2: AD SETS -->
				<div class="overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead>
							<tr class="border-b border-slate-100 text-slate-400 font-bold uppercase text-[10px] tracking-wider">
								<th class="py-3 px-3">{t('admin_col_status')}</th>
								<th class="py-3 px-3">{t('ad_set_name')}</th>
								<th class="py-3 px-3">{t('parent_campaign')}</th>
								<th class="py-3 px-3">{t('audience')}</th>
								<th class="py-3 px-3">{t('bid_model')}</th>
								<th class="py-3 px-3">{t('budget')}</th>
								<th class="py-3 px-3">{t('mads_spent_label')}</th>
								<th class="py-3 px-3 text-right">{t('impressions')}</th>
								<th class="py-3 px-3 text-right">{t('clicks_ctr_22')}</th>
								<th class="py-3 px-3 text-right">{t('admin_col_action')}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if adSets.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{t('no_ad_sets_found')}
									</td>
								</tr>
							{:else}
								{#each adSets as s}
									<tr class="hover:bg-slate-50/70 transition-colors">
										<!-- Status Toggle -->
										<td class="py-3.5 px-3">
											<button
												type="button"
												onclick={() => toggleAdSetStatus(s)}
												class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-all {s.status === 'active'
													? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
													: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
											>
												{#if s.status === 'active'}
													<Play class="w-3 h-3 fill-emerald-600 text-emerald-600" />
													<span>{t('active')}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{t('mads_status_paused')}</span>
												{/if}
											</button>
										</td>

										<!-- Name & View Link -->
										<td class="py-3.5 px-3">
											<a
												href="/admin/ads/ad-sets/{s.id}"
												class="font-bold text-slate-900 hover:text-indigo-600 transition-colors block text-sm"
											>
												{s.name}
											</a>
											<span class="text-[10px] text-slate-400 font-mono">{s.merchant_name}</span>
										</td>

										<!-- Parent Campaign -->
										<td class="py-3.5 px-3">
											<span class="font-semibold text-indigo-700 block">{s.campaign_name}</span>
										</td>

										<!-- Audience Type -->
										<td class="py-3.5 px-3">
											<span class="px-2 py-0.5 rounded-md text-[10px] font-mono font-bold uppercase bg-slate-100 text-slate-700">
												{s.audience_type}
											</span>
										</td>

										<!-- Bid Model & Amount -->
										<td class="py-3.5 px-3">
											<span class="font-bold uppercase text-[11px] font-mono text-slate-800">{s.bid_model}</span>
											<span class="text-[10px] text-slate-400 block font-mono">@{formatPrice(s.bid_amount / 100, (s as any).currency_code || country.current.currency_code)}</span>
										</td>

										<!-- Budget -->
										<td class="py-3.5 px-3 font-mono font-semibold text-slate-800">
											{formatPrice(s.budget / 100, (s as any).currency_code || country.current.currency_code)} <span class="text-[10px] text-slate-400">/{s.budget_type}</span>
										</td>

										<!-- Spent -->
										<td class="py-3.5 px-3 font-mono font-bold text-emerald-600">
											{formatPrice(s.spent / 100, (s as any).currency_code || country.current.currency_code)}
										</td>

										<!-- Impressions -->
										<td class="py-3.5 px-3 text-right font-mono text-slate-700">
											{formatNumber(s.impressions)}
										</td>

										<!-- Clicks & CTR -->
										<td class="py-3.5 px-3 text-right">
											<div class="font-mono font-bold text-slate-900">{formatNumber(s.clicks)}</div>
											<div class="text-[10px] text-amber-600 font-mono font-semibold">{s.ctr_pct.toFixed(2)}% CTR</div>
										</td>

										<!-- Actions -->
										<td class="py-3.5 px-3 text-right">
											<div class="inline-flex items-center gap-1.5">
												<a
													href="/admin/ads/ad-sets/{s.id}"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('view_ad_set')}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/ad-sets/{s.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('edit_ad_set')}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/ad-sets/{s.id}"
													class="px-2 py-1 rounded-lg bg-indigo-50 text-indigo-700 hover:bg-indigo-100 text-[10px] font-bold transition-colors"
													title={t('ui_view_or_add_creatives')}
												>
													{s.ads_count > 0 ? `Ads (${s.ads_count})` : '+ Creative'}
												</a>
												<button
													type="button"
													onclick={() => requestDelete('ad_set', s.id, s.name)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={t('delete')}
												>
													<Trash2 class="w-3.5 h-3.5" />
												</button>
											</div>
										</td>
									</tr>
								{/each}
							{/if}
						</tbody>
					</table>
				</div>
			{:else if activeTab === 'ads'}
				<!-- TAB 3: ADS (CREATIVES) -->
				<div class="overflow-x-auto">
					<table class="w-full text-left border-collapse text-xs">
						<thead>
							<tr class="border-b border-slate-100 text-slate-400 font-bold uppercase text-[10px] tracking-wider">
								<th class="py-3 px-3">{t('admin_col_status')}</th>
								<th class="py-3 px-3">{t('ad_creative')}</th>
								<th class="py-3 px-3">{t('set_campaign')}</th>
								<th class="py-3 px-3">{t('format')}</th>
								<th class="py-3 px-3">{t('headline_copy')}</th>
								<th class="py-3 px-3">{t('cta')}</th>
								<th class="py-3 px-3 text-right">{t('impressions')}</th>
								<th class="py-3 px-3 text-right">{t('clicks')}</th>
								<th class="py-3 px-3 text-right">{t('orders')}</th>
								<th class="py-3 px-3 text-right">{t('admin_col_action')}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if ads.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{t('no_ads_found')}
									</td>
								</tr>
							{:else}
								{#each ads as a}
									<tr class="hover:bg-slate-50/70 transition-colors">
										<!-- Status Toggle -->
										<td class="py-3.5 px-3">
											<button
												type="button"
												onclick={() => toggleAdStatus(a)}
												class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold cursor-pointer transition-all {a.status === 'active'
													? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
													: 'bg-slate-100 text-slate-600 hover:bg-slate-200'}"
											>
												{#if a.status === 'active'}
													<Play class="w-3 h-3 fill-emerald-600 text-emerald-600" />
													<span>{t('active')}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{t('mads_status_paused')}</span>
												{/if}
											</button>
										</td>

										<!-- Thumbnail & Name -->
										<td class="py-3.5 px-3">
											<div class="flex items-center gap-3">
												{#if a.media_url}
													<img
														src={mediaUrl(a.media_url)}
														alt=""
														onerror={(e) => { (e.currentTarget as HTMLImageElement).src = PLACEHOLDER_IMG; }}
														class="w-10 h-10 rounded-xl object-cover border border-slate-200 shrink-0"
													/>
												{:else}
													<div class="w-10 h-10 rounded-xl bg-indigo-50 text-indigo-600 flex items-center justify-center font-bold text-xs shrink-0 border border-indigo-100">
														AD
													</div>
												{/if}
												<div class="min-w-0">
													<a
														href="/admin/ads/creatives/{a.id}"
														class="font-bold text-slate-900 hover:text-indigo-600 transition-colors block text-sm truncate max-w-[180px]"
													>
														{a.name}
													</a>
													<span class="text-[10px] text-slate-400 font-mono">{a.merchant_name}</span>
												</div>
											</div>
										</td>

										<!-- Set & Campaign -->
										<td class="py-3.5 px-3">
											<div class="font-semibold text-slate-800 text-xs">{a.ad_set_name}</div>
											<div class="text-[10px] text-slate-400">{a.campaign_name}</div>
										</td>

										<!-- Format -->
										<td class="py-3.5 px-3">
											<span class="px-2 py-0.5 rounded-md text-[10px] font-mono font-bold uppercase bg-slate-100 text-slate-700">
												{a.format}
											</span>
										</td>

										<!-- Headline & Copy -->
										<td class="py-3.5 px-3 max-w-[200px]">
											<div class="font-bold text-slate-900 truncate">{a.headline || '—'}</div>
											<div class="text-[10px] text-slate-500 truncate">{a.body || '—'}</div>
										</td>

										<!-- CTA -->
										<td class="py-3.5 px-3 font-semibold text-indigo-600">
											{a.cta_text || 'Order Now'}
										</td>

										<!-- Impressions -->
										<td class="py-3.5 px-3 text-right font-mono text-slate-700">
											{formatNumber(a.impressions)}
										</td>

										<!-- Clicks & CTR -->
										<td class="py-3.5 px-3 text-right">
											<div class="font-mono font-bold text-slate-900">{formatNumber(a.clicks)}</div>
											<div class="text-[10px] text-amber-600 font-mono font-semibold">{a.ctr_pct.toFixed(2)}%</div>
										</td>

										<!-- Conversions -->
										<td class="py-3.5 px-3 text-right font-mono font-bold text-purple-600">
											{formatNumber(a.conversions)}
										</td>

										<!-- Actions -->
										<td class="py-3.5 px-3 text-right">
											<div class="inline-flex items-center gap-1.5">
												<a
													href="/admin/ads/creatives/{a.id}"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('preview_ad')}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/creatives/{a.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={t('edit_ad')}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<button
													type="button"
													onclick={() => requestDelete('ad', a.id, a.name)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={t('delete')}
												>
													<Trash2 class="w-3.5 h-3.5" />
												</button>
											</div>
										</td>
									</tr>
								{/each}
							{/if}
						</tbody>
					</table>
				</div>
			{:else if activeTab === 'pending'}
				{#if pendingCampaigns.length === 0}
					<div class="py-16 text-center text-slate-400 text-xs">
						<CheckCircle2 class="w-8 h-8 mx-auto mb-2 text-emerald-500" />
						No merchant ad campaigns awaiting moderation.
					</div>
				{:else}
					<div class="divide-y divide-slate-100">
						{#each pendingCampaigns as camp (camp.id)}
							<div class="p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4 hover:bg-amber-50/30 transition-colors">
								<div class="space-y-1 min-w-0">
									<div class="flex items-center gap-2 flex-wrap">
										<span class="font-bold text-sm text-slate-900">{camp.name}</span>
										<Badge class="bg-amber-100 text-amber-800 border-amber-200 text-[10px] font-bold">
											Pending Review
										</Badge>
										{#if camp.service_slug}
											<Badge variant="outline" class="text-[10px] uppercase">{camp.service_slug}</Badge>
										{/if}
									</div>
									<div class="text-xs text-slate-500 flex flex-wrap items-center gap-x-4 gap-y-1">
										<span>Merchant: <strong class="text-slate-800">{camp.merchant_name}</strong></span>
										<span>Budget Locked: <strong class="text-indigo-700">{formatPrice((camp.locked_budget || camp.budget_total || 0) / 100, (camp as any).currency_code || country.current.currency_code)}</strong></span>
										<span>Objective: <strong class="uppercase">{camp.objective}</strong></span>
									</div>
								</div>
								{#if canApprove}
									<div class="flex items-center gap-2 shrink-0">
										<Button
											size="sm"
											variant="outline"
											onclick={() => {
												reviewTarget = camp;
												rejectReason = '';
											}}
											class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
										>
											<Eye class="w-3.5 h-3.5" />
											Review & Preview
										</Button>
									</div>
								{/if}
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		</div>
	</div>
</div>

<!-- Moderation Review Modal with Live Ad Preview -->
<Dialog.Root
	open={reviewTarget !== null}
	onOpenChange={(open) => {
		if (!open && !reviewing) {
			reviewTarget = null;
			rejectReason = '';
		}
	}}
>
	<Dialog.Content class="sm:max-w-2xl rounded-2xl p-6 max-h-[90vh] overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title class="text-base font-black text-slate-900 flex items-center gap-2">
				<Megaphone class="w-4 h-4 text-indigo-600" />
				Review Ad Campaign: {reviewTarget?.name}
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-500">
				Merchant: <strong>{reviewTarget?.merchant_name}</strong> · Escrow Locked:
				<strong>{formatPrice(((reviewTarget?.locked_budget || reviewTarget?.budget_total || 0) / 100), (reviewTarget as any)?.currency_code || country.current.currency_code)}</strong>
			</Dialog.Description>
		</Dialog.Header>

		{#if reviewCreative}
			<div class="py-3">
				<AdLivePreview
					format={(reviewCreative.format as 'single_image' | 'carousel' | 'text_banner') || 'single_image'}
					placement={reviewTarget?.type || 'banner'}
					headline={reviewCreative.headline || reviewTarget?.name || ''}
					body={reviewCreative.body || ''}
					mediaUrl={reviewCreative.media_url || ''}
					ctaText={reviewCreative.cta_text || 'Order Now'}
					merchantName={reviewTarget?.merchant_name || 'Merchant'}
				/>
			</div>
		{:else}
			<div class="my-3 rounded-xl border border-dashed border-slate-200 p-4 text-xs text-slate-500 text-center">
				No linked creative preview found for this campaign yet.
			</div>
		{/if}

		<div class="space-y-1.5">
			<label for="ad-reject-reason" class="text-xs font-bold text-slate-700">
				Rejection Reason (required only if rejecting — auto-refunds locked budget)
			</label>
			<textarea
				id="ad-reject-reason"
				rows="2"
				bind:value={rejectReason}
				placeholder="e.g. Misleading discount claim or low-resolution banner image..."
				class="w-full rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
			></textarea>
		</div>

		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button
				variant="outline"
				size="sm"
				disabled={reviewing}
				onclick={() => (reviewTarget = null)}
				class="rounded-xl text-xs cursor-pointer"
			>
				Cancel
			</Button>
			<Button
				size="sm"
				variant="outline"
				disabled={reviewing}
				onclick={() => void submitModeration('reject')}
				class="rounded-xl text-xs font-bold border-rose-200 text-rose-700 bg-rose-50 hover:bg-rose-100 cursor-pointer gap-1.5"
			>
				<XCircle class="w-3.5 h-3.5" />
				Reject & Refund
			</Button>
			<Button
				size="sm"
				disabled={reviewing}
				onclick={() => void submitModeration('approve')}
				class="rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer gap-1.5"
			>
				{#if reviewing}
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
				{:else}
					<CheckCircle2 class="w-3.5 h-3.5" />
				{/if}
				Approve & Publish
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Styled Delete Confirmation Modal -->
<Dialog.Root
	open={deleteTarget !== null}
	onOpenChange={(open) => {
		if (!open && !deleting) deleteTarget = null;
	}}
>
	<Dialog.Content class="sm:max-w-md rounded-2xl p-6">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2.5 text-base font-black text-slate-900">
				<span class="w-9 h-9 rounded-xl bg-rose-100 flex items-center justify-center shrink-0">
					<AlertTriangle class="w-4 h-4 text-rose-600" />
				</span>
				<span>
					{deleteTarget?.kind === 'campaign'
						? (t('ui_delete_campaign'))
						: deleteTarget?.kind === 'ad_set'
							? (t('ui_delete_ad_set'))
							: (t('ui_delete_ad_creative'))}
				</span>
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-600 pt-2 leading-relaxed">
				{#if deleteTarget?.kind === 'campaign'}
					{t('ui_deleting_this_campaign_will_permanently_re')}
				{:else if deleteTarget?.kind === 'ad_set'}
					{t('ui_deleting_this_ad_set_will_permanently_remo')}
				{:else}
					{t('ui_are_you_sure_you_want_to_permanently_delet')}
				{/if}
				{#if deleteTarget}
					<span class="block mt-2.5 px-3 py-2 rounded-xl bg-slate-50 border border-slate-200/80 font-bold text-slate-900">
						"{deleteTarget.name}"
					</span>
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="flex justify-end gap-2 pt-4">
			<Button
				variant="outline"
				size="sm"
				disabled={deleting}
				onclick={() => (deleteTarget = null)}
				class="rounded-xl text-xs cursor-pointer"
			>
				{t('cancel')}
			</Button>
			<Button
				size="sm"
				disabled={deleting}
				onclick={confirmDelete}
				class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-bold cursor-pointer gap-1.5"
			>
				{#if deleting}
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
				{:else}
					<Trash2 class="w-3.5 h-3.5" />
				{/if}
				{t('delete')}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
