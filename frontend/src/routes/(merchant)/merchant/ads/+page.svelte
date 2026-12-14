<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Megaphone,
		Plus,
		Trash2,
		Pause,
		Play,
		TrendingUp,
		DollarSign,
		RefreshCw,
		MousePointerClick,
		Pencil,
		Calendar,
		Eye,
		AlertTriangle,
		X,
		Loader2
	} from 'lucide-svelte';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	type AdType = 'sponsored_search' | 'banner' | 'featured' | 'checkout';
	type AdStatusFilter = 'all' | 'active' | 'paused' | 'exhausted' | 'completed';

	interface AdCampaign {
		id: string;
		name: string;
		type: string;
		budget_total: number;
		budget_daily: number;
		spent_total: number;
		locked_budget?: number;
		refunded_budget?: number;
		bid_amount: number;
		status: string;
		approval_status?: 'pending_review' | 'approved' | 'rejected' | string;
		rejection_reason?: string | null;
		impressions?: number;
		clicks?: number;
		conversions?: number;
		attributed_orders?: number;
		attributed_revenue?: number;
		ctr_pct?: number;
		roas?: number;
		starts_at?: string | null;
		ends_at?: string | null;
		created_at: string;
	}

	interface AdsSummary {
		active_count: number;
		paused_count: number;
		pending_review_count?: number;
		rejected_count?: number;
		total_budget: number;
		total_spent: number;
		total_locked_budget?: number;
		total_impressions: number;
		total_clicks: number;
		total_conversions: number;
		total_attributed_orders?: number;
		total_attributed_revenue?: number;
		ctr_pct: number;
		roas: number;
		wallet_balance?: number;
		wallet_currency?: string;
	}

	interface AdsListPayload {
		campaigns?: AdCampaign[];
		summary?: AdsSummary;
	}

	const VALID_AD_TYPES: AdType[] = ['sponsored_search', 'banner', 'featured', 'checkout'];

	let ads = $state<AdCampaign[]>([]);
	let backendSummary = $state<AdsSummary | null>(null);
	let loading = $state(true);
	let showForm = $state(false);
	let editingId = $state<string | null>(null);
	let saving = $state(false);
	let togglingId = $state<string | null>(null);
	let simulatingId = $state<string | null>(null);
	let deleteTarget = $state<AdCampaign | null>(null);
	let deleting = $state(false);
	let statusFilter = $state<AdStatusFilter>('all');
	let searchQuery = $state('');

	let form = $state({
		name: '',
		type: 'sponsored_search' as AdType,
		budget_total_bdt: 3000,
		budget_daily_bdt: 500,
		bid_amount_bdt: 15,
		starts_at: '',
		ends_at: ''
	});

	let summary = $derived.by<AdsSummary>(() => {
		if (backendSummary) return backendSummary;
		let active_count = 0;
		let paused_count = 0;
		let total_budget = 0;
		let total_spent = 0;
		let total_impressions = 0;
		let total_clicks = 0;
		let total_conversions = 0;
		let total_attributed_revenue = 0;
		for (const ad of ads) {
			if (ad.status === 'active') active_count++;
			if (ad.status === 'paused') paused_count++;
			total_budget += ad.budget_total || 0;
			total_spent += ad.spent_total || 0;
			total_impressions += ad.impressions || 0;
			total_clicks += ad.clicks || 0;
			total_conversions += ad.conversions || 0;
			total_attributed_revenue += ad.attributed_revenue || 0;
		}
		const ctr_pct = total_impressions > 0 ? (total_clicks / total_impressions) * 100 : 0;
		const roas = total_spent > 0 && total_attributed_revenue > 0 ? total_attributed_revenue / total_spent : 0;
		return {
			active_count,
			paused_count,
			total_budget,
			total_spent,
			total_impressions,
			total_clicks,
			total_conversions,
			total_attributed_revenue,
			ctr_pct,
			roas
		};
	});

	let filteredAds = $derived.by(() => {
		let result = statusFilter === 'all' ? ads : ads.filter((a) => a.status === statusFilter);
		const q = searchQuery.trim().toLowerCase();
		if (q) {
			result = result.filter((a) =>
				(a.name ?? '').toLowerCase().includes(q) ||
				(a.type ?? '').toLowerCase().includes(q) ||
				(placementLabel(a.type) ?? '').toLowerCase().includes(q) ||
				(a.status ?? '').toLowerCase().includes(q) ||
				(a.id ?? '').toLowerCase().includes(q)
			);
		}
		return result;
	});

	let filterCounts = $derived.by(() => ({
		all: ads.length,
		active: ads.filter((a) => a.status === 'active').length,
		paused: ads.filter((a) => a.status === 'paused').length,
		exhausted: ads.filter((a) => a.status === 'exhausted').length,
		completed: ads.filter((a) => a.status === 'completed').length
	}));

	let deleteModalOpen = $derived(deleteTarget !== null);

	function normalizeAdType(raw: string): AdType {
		if ((VALID_AD_TYPES as string[]).includes(raw)) return raw as AdType;
		if (raw === 'home_banner') return 'banner';
		if (raw === 'featured_dish') return 'featured';
		return 'sponsored_search';
	}

	function toDatetimeLocal(iso?: string | null): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		const pad = (n: number) => String(n).padStart(2, '0');
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	function formatShortDate(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			year: 'numeric'
		});
	}

	function placementLabel(type: string): string {
		const norm = normalizeAdType(type);
		return t(`mads_type_${norm}`);
	}

	function statusLabel(status: string): string {
		switch (status) {
			case 'active':
				return t('mads_status_active');
			case 'paused':
				return t('mads_status_paused');
			case 'draft':
				return t('mads_status_draft');
			case 'completed':
				return t('mads_status_completed');
			case 'exhausted':
				return t('mads_status_exhausted');
			default:
				return status;
		}
	}

	function statusBadgeClass(status: string): string {
		switch (status) {
			case 'active':
				return 'bg-emerald-100 text-emerald-700 border-emerald-200';
			case 'paused':
				return 'bg-amber-100 text-amber-700 border-amber-200';
			case 'exhausted':
				return 'bg-rose-100 text-rose-700 border-rose-200';
			case 'completed':
				return 'bg-sky-100 text-sky-700 border-sky-200';
			default:
				return 'bg-muted text-muted-foreground border-border';
		}
	}

	function spendPct(ad: AdCampaign): number {
		if (!ad.budget_total || ad.budget_total <= 0) return 0;
		return Math.min(100, Math.round(((ad.spent_total || 0) / ad.budget_total) * 100));
	}

	function calcCtr(ad: AdCampaign): number {
		if (typeof ad.ctr_pct === 'number') return ad.ctr_pct;
		const imp = ad.impressions || 0;
		const clk = ad.clicks || 0;
		return imp > 0 ? (clk / imp) * 100 : 0;
	}

	function extractErrMsg(err: unknown, fallback: string): string {
		if (err instanceof Error && err.message) return err.message;
		return fallback;
	}

	async function loadAds() {
		loading = true;
		try {
			const res = await api.get<AdsListPayload | AdCampaign[]>('/restaurants/my/ads');
			if (res.success && res.data) {
				if (Array.isArray(res.data)) {
					ads = res.data;
					backendSummary = null;
				} else {
					ads = Array.isArray(res.data.campaigns) ? res.data.campaigns : [];
					backendSummary = res.data.summary ?? null;
				}
			} else {
				toast.error(
					res.error ||
						(t('failed_to_load_ad_campaigns'))
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					t('failed_to_load_ad_campaigns')
				)
			);
		} finally {
			loading = false;
		}
	}

	function resetForm() {
		editingId = null;
		form = {
			name: '',
			type: 'sponsored_search',
			budget_total_bdt: 3000,
			budget_daily_bdt: 500,
			bid_amount_bdt: 15,
			starts_at: '',
			ends_at: ''
		};
	}

	function openCreateForm() {
		if (showForm && !editingId) {
			showForm = false;
			return;
		}
		resetForm();
		showForm = true;
	}

	function openEditForm(ad: AdCampaign) {
		editingId = ad.id;
		form = {
			name: ad.name,
			type: normalizeAdType(ad.type),
			budget_total_bdt: Math.max(100, Math.round((ad.budget_total || 0) / 100)),
			budget_daily_bdt: Math.max(50, Math.round((ad.budget_daily || 0) / 100)),
			bid_amount_bdt: Math.max(1, Math.round((ad.bid_amount || 0) / 100)),
			starts_at: toDatetimeLocal(ad.starts_at),
			ends_at: toDatetimeLocal(ad.ends_at)
		};
		showForm = true;
		if (typeof window !== 'undefined') {
			window.scrollTo({ top: 0, behavior: 'smooth' });
		}
	}

	function closeForm() {
		showForm = false;
		resetForm();
	}

	async function submitForm(e: SubmitEvent) {
		e.preventDefault();
		const trimmedName = form.name.trim();
		if (!trimmedName) {
			toast.error(t('please_enter_a_campaign_name'));
			return;
		}
		const totalBdt = Number(form.budget_total_bdt);
		const dailyBdt = Number(form.budget_daily_bdt);
		const bidBdt = Number(form.bid_amount_bdt);

		if (!Number.isFinite(bidBdt) || bidBdt < 1) {
			toast.error(
				t('ui_cpc_bid_must_be_at_least_1')
			);
			return;
		}
		if (!Number.isFinite(totalBdt) || totalBdt < 100) {
			toast.error(
				t('ui_total_budget_must_be_at_least_100')
			);
			return;
		}
		if (!Number.isFinite(dailyBdt) || dailyBdt < 50) {
			toast.error(
				t('ui_daily_limit_must_be_at_least_50')
			);
			return;
		}
		if (dailyBdt > totalBdt) {
			toast.error(
				t('daily_limit_cannot_exceed_total_budget')
			);
			return;
		}
		if (form.starts_at && form.ends_at) {
			const s = new Date(form.starts_at).getTime();
			const en = new Date(form.ends_at).getTime();
			if (en <= s) {
				toast.error(
					t('end_date_must_be_after_start_date')
				);
				return;
			}
		}

		const payload: Record<string, unknown> = {
			name: trimmedName,
			type: form.type,
			budget_total_bdt: totalBdt,
			budget_daily_bdt: dailyBdt,
			bid_amount_bdt: bidBdt
		};
		if (form.starts_at) payload.starts_at = new Date(form.starts_at).toISOString();
		if (form.ends_at) payload.ends_at = new Date(form.ends_at).toISOString();

		saving = true;
		try {
			const res = editingId
				? await api.put(`/restaurants/my/ads/${editingId}`, payload)
				: await api.post('/restaurants/my/ads', payload);

			if (res.success) {
				toast.success(
					editingId
						? t('ad_campaign_updated')
						: t('sponsored_ad_campaign_launched')
				);
				closeForm();
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_save_campaign'))
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					t('failed_to_save_campaign')
				)
			);
		} finally {
			saving = false;
		}
	}

	async function toggleStatus(ad: AdCampaign) {
		const next = ad.status === 'active' ? 'paused' : 'active';
		togglingId = ad.id;
		try {
			const res = await api.put(`/restaurants/my/ads/${ad.id}`, { status: next });
			if (res.success) {
				toast.success(
					next === 'active'
						? t('campaign_resumed')
						: t('campaign_paused')
				);
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_update_status'))
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					t('failed_to_update_status')
				)
			);
		} finally {
			togglingId = null;
		}
	}

	async function simulateClick(ad: AdCampaign) {
		simulatingId = ad.id;
		try {
			const res = await api.post(`/restaurants/my/ads/${ad.id}/simulate-event`, {
				type: 'click'
			});
			if (res.success) {
				toast.success(
					t('test_click_recorded_spend_updated')
				);
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_simulate_click'))
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					t('failed_to_simulate_click')
				)
			);
		} finally {
			simulatingId = null;
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const res = await api.delete(`/restaurants/my/ads/${deleteTarget.id}`);
			if (res.success) {
				toast.success(t('campaign_deleted'));
				deleteTarget = null;
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(t('failed_to_delete_campaign'))
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					t('failed_to_delete_campaign')
				)
			);
		} finally {
			deleting = false;
		}
	}

	onMount(loadAds);
</script>

<svelte:head>
	<title>{t('mads_page_title')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<!-- Header -->
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-foreground flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-primary/10 flex items-center justify-center">
					<Megaphone class="w-5 h-5 text-primary" />
				</span>
				<span>{t('mads_heading')}</span>
			</h1>
			<p class="text-xs text-muted-foreground mt-1">{t('mads_subtitle')}</p>
		</div>
		<div class="flex items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				onclick={loadAds}
				disabled={loading}
				class="rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
			<a
				href="/merchant/ads/create"
				class="inline-flex items-center rounded-xl bg-primary hover:bg-[#4A3CE8] text-white text-xs font-bold gap-1.5 px-3.5 py-2 shadow-sm transition-all"
			>
				<Plus class="w-4 h-4" />
				{t('mads_new_campaign')}
			</a>
		</div>
	</div>

	<!-- Ad Wallet & Escrow Summary Bar -->
	<div class="rounded-2xl border border-border/80 bg-gradient-to-r from-indigo-50/70 via-white to-emerald-50/70 px-4 py-3.5 flex flex-wrap items-center justify-between gap-4">
		<div class="flex flex-wrap items-center gap-x-6 gap-y-2 text-xs">
			<div>
				<span class="text-muted-foreground font-semibold block">Ad Wallet Balance</span>
				<span class="text-base font-black text-foreground">
					{formatPrice(Math.round((summary.wallet_balance || 0) / 100))}
				</span>
			</div>
			<div class="h-7 w-px bg-muted hidden sm:block"></div>
			<div>
				<span class="text-muted-foreground font-semibold block">Escrow Locked</span>
				<span class="text-sm font-bold text-indigo-700">
					{formatPrice(Math.round((summary.total_locked_budget || 0) / 100))}
				</span>
			</div>
			<div class="h-7 w-px bg-muted hidden sm:block"></div>
			<div>
				<span class="text-muted-foreground font-semibold block">Attributed Revenue (24h)</span>
				<span class="text-sm font-bold text-emerald-700">
					{formatPrice(Math.round((summary.total_attributed_revenue || 0) / 100))}
				</span>
			</div>
			{#if (summary.pending_review_count || 0) > 0}
				<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-amber-100 text-amber-800 font-bold text-[11px]">
					{summary.pending_review_count} Pending Review
				</span>
			{/if}
		</div>
		<a
			href="/merchant/wallet"
			class="text-xs font-bold text-primary hover:underline"
		>
			Manage Wallet →
		</a>
	</div>

	<!-- 4 Real KPI Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-border/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-muted-foreground">{t('mads_stat_active')}</p>
					<p class="text-2xl font-black text-foreground mt-1">
						{formatNumber(summary.active_count)}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{t('mads_status_paused')}: {formatNumber(summary.paused_count)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center">
					<Megaphone class="w-5 h-5 text-primary" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-border/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-muted-foreground">{t('mads_stat_budget')}</p>
					<p class="text-2xl font-black text-foreground mt-1">
						{formatPrice(Math.round(summary.total_budget / 100))}
					</p>
					<p class="text-[11px] text-emerald-600 font-semibold mt-0.5">
						{t('mads_spent_label')}: {formatPrice(Math.round(summary.total_spent / 100))}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 flex items-center justify-center">
					<DollarSign class="w-5 h-5 text-emerald-600" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-border/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-muted-foreground">{t('mads_stat_clicks')}</p>
					<p class="text-2xl font-black text-foreground mt-1">
						{formatNumber(summary.total_impressions)}
						<span class="text-sm font-bold text-muted-foreground">/</span>
						{formatNumber(summary.total_clicks)}
					</p>
					<p class="text-[11px] text-primary font-semibold mt-0.5">
						CTR: {formatNumber(summary.ctr_pct.toFixed(1))}%
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-sky-50 flex items-center justify-center">
					<MousePointerClick class="w-5 h-5 text-sky-600" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-border/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-muted-foreground">{t('mads_stat_roas')}</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">
						{summary.roas > 0 ? `${formatNumber(summary.roas.toFixed(1))}x` : '—'}
					</p>
					<p class="text-[11px] text-muted-foreground mt-0.5">
						{t('conversions')}: {formatNumber(summary.total_conversions)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 flex items-center justify-center">
					<TrendingUp class="w-5 h-5 text-amber-500" />
				</div>
			</CardContent>
		</Card>
	</div>



	<!-- Status Filter Tabs -->
	<div class="flex items-center gap-2 flex-wrap">
		{#each [
			{ id: 'all', label: t('mads_filter_all'), count: filterCounts.all },
			{ id: 'active', label: t('mads_status_active'), count: filterCounts.active },
			{ id: 'paused', label: t('mads_status_paused'), count: filterCounts.paused },
			{ id: 'exhausted', label: t('mads_status_exhausted'), count: filterCounts.exhausted },
			{ id: 'completed', label: t('mads_status_completed'), count: filterCounts.completed }
		] as tab (tab.id)}
			<button
				type="button"
				onclick={() => (statusFilter = tab.id as AdStatusFilter)}
				class="px-3.5 py-1.5 rounded-full text-xs font-bold border transition-all cursor-pointer flex items-center gap-1.5 {statusFilter ===
				tab.id
					? 'bg-primary text-white border-primary shadow-xs'
					: 'bg-background text-muted-foreground border-border hover:border-border'}"
			>
				<span>{tab.label}</span>
				<span
					class="px-1.5 py-0.5 rounded-full text-[10px] {statusFilter === tab.id
						? 'bg-background/20 text-white'
						: 'bg-muted text-muted-foreground'}"
				>
					{formatNumber(tab.count)}
				</span>
			</button>
		{/each}
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder={t('ui_search_campaigns')} compact resultCount={filteredAds.length} totalCount={ads.length} />

	<!-- Campaign List -->
	<div class="space-y-3">
		{#if loading}
			<div class="flex items-center justify-center py-16 gap-2 text-xs text-muted-foreground">
				<Loader2 class="w-5 h-5 animate-spin text-primary" />
				<span>{t('loading')}</span>
			</div>
		{:else if filteredAds.length === 0}
			<Card class="rounded-2xl border-dashed border-border">
				<CardContent class="p-12 text-center space-y-3">
					<div class="w-12 h-12 rounded-2xl bg-violet-50 mx-auto flex items-center justify-center">
						<Megaphone class="w-6 h-6 text-primary" />
					</div>
					<p class="text-sm text-muted-foreground">
						{searchQuery.trim().length > 0 ? 'No ad campaigns match your search.' : t('mads_empty')}
					</p>
					<div class="flex items-center justify-center gap-2 flex-wrap">
						{#if searchQuery.trim().length > 0}
							<Button
								variant="outline"
								size="sm"
								onclick={() => (searchQuery = '')}
								class="rounded-xl text-xs cursor-pointer"
							>
								Clear search
							</Button>
						{/if}
						{#if statusFilter !== 'all'}
							<Button
								variant="outline"
								size="sm"
								onclick={() => (statusFilter = 'all')}
								class="rounded-xl text-xs cursor-pointer"
							>
								{t('mads_filter_all')}
							</Button>
						{/if}
					</div>
				</CardContent>
			</Card>
		{:else}
			{#each filteredAds as ad (ad.id)}
				{@const pct = spendPct(ad)}
				{@const ctr = calcCtr(ad)}
				<Card class="rounded-2xl border-border/80 hover:border-violet-200 transition-colors">
					<CardContent class="p-5 space-y-4">
						<div class="flex flex-wrap items-start justify-between gap-4">
							<div class="space-y-1.5 min-w-0 flex-1">
								<div class="flex items-center flex-wrap gap-2">
									<h3 class="font-extrabold text-sm text-foreground">
										<a href="/merchant/ads/{ad.id}" class="hover:text-primary hover:underline transition-colors">
											{ad.name}
										</a>
									</h3>
									<Badge class="border text-[11px] font-bold {statusBadgeClass(ad.status)}">
										{statusLabel(ad.status)}
									</Badge>
									<Badge variant="outline" class="text-[10px] font-semibold bg-muted">
										{placementLabel(ad.type)}
									</Badge>
								</div>

								<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-muted-foreground">
									<span>
										{t('mads_field_total')}:
										<strong class="text-foreground">
											{formatPrice(Math.round((ad.budget_total || 0) / 100))}
										</strong>
									</span>
									<span>
										{t('mads_daily_label')}:
										<strong class="text-foreground">
											{formatPrice(Math.round((ad.budget_daily || 0) / 100))}
										</strong>
									</span>
									<span>
										{t('mads_bid_label')}:
										<strong class="text-foreground">
											{formatPrice(Math.round((ad.bid_amount || 0) / 100))}
										</strong>
									</span>
									{#if ad.starts_at || ad.ends_at}
										<span class="inline-flex items-center gap-1 text-[11px] text-muted-foreground">
											<Calendar class="w-3 h-3" />
											{formatShortDate(ad.starts_at)} → {formatShortDate(ad.ends_at)}
										</span>
									{/if}
									{#if ad.approval_status === 'pending_review'}
										<span class="inline-flex items-center px-2 py-0.5 rounded-full bg-amber-100 text-amber-800 text-[10px] font-bold">
											Pending Admin Review
										</span>
									{:else if ad.approval_status === 'rejected'}
										<span class="inline-flex items-center px-2 py-0.5 rounded-full bg-rose-100 text-rose-700 text-[10px] font-bold">
											Rejected{ad.rejection_reason ? `: ${ad.rejection_reason}` : ''}
										</span>
									{/if}
								</div>
							</div>

							<div class="flex items-center flex-wrap gap-2">
								<a
									href="/merchant/ads/{ad.id}"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-border text-xs font-bold text-foreground hover:text-primary hover:border-violet-200 hover:bg-violet-50 transition-colors shadow-2xs"
								>
									<TrendingUp class="w-3.5 h-3.5 text-primary" />
									<span>{t('analytics')}</span>
								</a>

								<a
									href="/merchant/ads/{ad.id}/edit"
									class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-border text-xs font-bold text-foreground hover:text-foreground hover:bg-muted transition-colors shadow-2xs"
								>
									<Pencil class="w-3.5 h-3.5" />
									<span>{t('edit')}</span>
								</a>

								{#if ad.status === 'active' || ad.status === 'paused' || ad.status === 'draft'}
									<Button
										variant="outline"
										size="sm"
										onclick={() => toggleStatus(ad)}
										disabled={togglingId === ad.id}
										class="rounded-xl text-xs font-semibold cursor-pointer gap-1"
									>
										{#if togglingId === ad.id}
											<Loader2 class="w-3.5 h-3.5 animate-spin" />
										{:else if ad.status === 'active'}
											<Pause class="w-3.5 h-3.5" />
											{t('mads_btn_pause')}
										{:else}
											<Play class="w-3.5 h-3.5" />
											{t('mads_btn_resume')}
										{/if}
									</Button>
								{/if}

								<Button
									variant="outline"
									size="sm"
									onclick={() => (deleteTarget = ad)}
									aria-label={t('delete')}
									class="rounded-xl text-xs text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer"
								>
									<Trash2 class="w-3.5 h-3.5" />
								</Button>
							</div>
						</div>

						<!-- Spend Progress Bar & Performance Stats -->
						<div class="grid grid-cols-1 md:grid-cols-12 gap-4 items-center pt-2 border-t border-border">
							<div class="md:col-span-6 space-y-1.5">
								<div class="flex items-center justify-between text-[11px]">
									<span class="font-semibold text-muted-foreground">
										{t('mads_spent_label')}:
										<strong class="text-foreground">
											{formatPrice(Math.round((ad.spent_total || 0) / 100))}
										</strong>
										/ {formatPrice(Math.round((ad.budget_total || 0) / 100))}
									</span>
									<span class="font-bold {pct >= 90 ? 'text-rose-600' : 'text-primary'}">
										{formatNumber(pct)}%
									</span>
								</div>
								<div class="w-full h-2 rounded-full bg-muted overflow-hidden">
									<div
										class="h-full rounded-full transition-all duration-300 {pct >= 95
											? 'bg-rose-500'
											: pct >= 75
												? 'bg-amber-500'
												: 'bg-primary'}"
										style="width: {pct}%"
									></div>
								</div>
							</div>

							<div class="md:col-span-6 flex items-center flex-wrap md:justify-end gap-2">
								<div class="px-2.5 py-1 rounded-lg bg-muted border border-border/70 text-[11px] flex items-center gap-1.5">
									<Eye class="w-3.5 h-3.5 text-muted-foreground" />
									<span class="text-muted-foreground">{t('impr')}:</span>
									<strong class="text-foreground">{formatNumber(ad.impressions || 0)}</strong>
								</div>
								<div class="px-2.5 py-1 rounded-lg bg-muted border border-border/70 text-[11px] flex items-center gap-1.5">
									<MousePointerClick class="w-3.5 h-3.5 text-sky-500" />
									<span class="text-muted-foreground">{t('clicks')}:</span>
									<strong class="text-foreground">{formatNumber(ad.clicks || 0)}</strong>
								</div>
								<div class="px-2.5 py-1 rounded-lg bg-violet-50 border border-violet-200/70 text-[11px] flex items-center gap-1">
									<span class="text-primary font-semibold">CTR:</span>
									<strong class="text-primary">{formatNumber(ctr.toFixed(1))}%</strong>
								</div>
							</div>
						</div>
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>

<!-- Styled Delete Confirmation Modal -->
<Dialog.Root
	open={deleteModalOpen}
	onOpenChange={(open) => {
		if (!open && !deleting) deleteTarget = null;
	}}
>
	<Dialog.Content class="sm:max-w-md rounded-2xl p-6">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2 text-base font-black text-foreground">
				<span class="w-8 h-8 rounded-xl bg-rose-100 flex items-center justify-center">
					<AlertTriangle class="w-4 h-4 text-rose-600" />
				</span>
				<span>{t('mads_delete_title')}</span>
			</Dialog.Title>
			<Dialog.Description class="text-xs text-muted-foreground pt-2 leading-relaxed">
				{t('mads_delete_confirm')}
				{#if deleteTarget}
					<span class="block mt-2 font-bold text-foreground">"{deleteTarget.name}"</span>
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
