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

	type AdType = 'sponsored_search' | 'banner' | 'featured' | 'checkout';
	type AdStatusFilter = 'all' | 'active' | 'paused' | 'exhausted' | 'completed';

	interface AdCampaign {
		id: string;
		name: string;
		type: string;
		budget_total: number;
		budget_daily: number;
		spent_total: number;
		bid_amount: number;
		status: string;
		impressions?: number;
		clicks?: number;
		conversions?: number;
		ctr_pct?: number;
		starts_at?: string | null;
		ends_at?: string | null;
		created_at: string;
	}

	interface AdsSummary {
		active_count: number;
		paused_count: number;
		total_budget: number;
		total_spent: number;
		total_impressions: number;
		total_clicks: number;
		total_conversions: number;
		ctr_pct: number;
		roas: number;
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
		for (const ad of ads) {
			if (ad.status === 'active') active_count++;
			if (ad.status === 'paused') paused_count++;
			total_budget += ad.budget_total || 0;
			total_spent += ad.spent_total || 0;
			total_impressions += ad.impressions || 0;
			total_clicks += ad.clicks || 0;
			total_conversions += ad.conversions || 0;
		}
		const ctr_pct = total_impressions > 0 ? (total_clicks / total_impressions) * 100 : 0;
		const roas = total_spent > 0 && total_conversions > 0 ? (total_conversions * 35000) / total_spent : 0;
		return {
			active_count,
			paused_count,
			total_budget,
			total_spent,
			total_impressions,
			total_clicks,
			total_conversions,
			ctr_pct,
			roas
		};
	});

	let filteredAds = $derived.by(() => {
		if (statusFilter === 'all') return ads;
		return ads.filter((a) => a.status === statusFilter);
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
				return 'bg-slate-100 text-slate-600 border-slate-200';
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
						(i18n.isBangla ? 'অ্যাড ক্যাম্পেইন লোড করা যায়নি' : 'Failed to load ad campaigns')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'অ্যাড ক্যাম্পেইন লোড ব্যর্থ' : 'Failed to load ad campaigns'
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
			toast.error(i18n.isBangla ? 'ক্যাম্পেইনের নাম লিখুন' : 'Please enter a campaign name');
			return;
		}
		const totalBdt = Number(form.budget_total_bdt);
		const dailyBdt = Number(form.budget_daily_bdt);
		const bidBdt = Number(form.bid_amount_bdt);

		if (!Number.isFinite(bidBdt) || bidBdt < 1) {
			toast.error(
				i18n.isBangla ? 'CPC বিড ন্যূনতম ৳১ হতে হবে' : 'CPC bid must be at least ৳1'
			);
			return;
		}
		if (!Number.isFinite(totalBdt) || totalBdt < 100) {
			toast.error(
				i18n.isBangla ? 'মোট বাজেট ন্যূনতম ৳১০০ হতে হবে' : 'Total budget must be at least ৳100'
			);
			return;
		}
		if (!Number.isFinite(dailyBdt) || dailyBdt < 50) {
			toast.error(
				i18n.isBangla ? 'দৈনিক লিমিট ন্যূনতম ৳৫০ হতে হবে' : 'Daily limit must be at least ৳50'
			);
			return;
		}
		if (dailyBdt > totalBdt) {
			toast.error(
				i18n.isBangla
					? 'দৈনিক লিমিট মোট বাজেটের বেশি হতে পারবে না'
					: 'Daily limit cannot exceed total budget'
			);
			return;
		}
		if (form.starts_at && form.ends_at) {
			const s = new Date(form.starts_at).getTime();
			const en = new Date(form.ends_at).getTime();
			if (en <= s) {
				toast.error(
					i18n.isBangla
						? 'শেষের তারিখ শুরুর তারিখের পরে হতে হবে'
						: 'End date must be after start date'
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
						? i18n.isBangla
							? 'অ্যাড ক্যাম্পেইন আপডেট হয়েছে!'
							: 'Ad campaign updated!'
						: i18n.isBangla
							? 'স্পন্সরড অ্যাড ক্যাম্পেইন চালু হয়েছে!'
							: 'Sponsored ad campaign launched!'
				);
				closeForm();
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'সংরক্ষণ করা যায়নি' : 'Failed to save campaign')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'ক্যাম্পেইন সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save campaign'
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
						? i18n.isBangla
							? 'ক্যাম্পেইন চালু হয়েছে'
							: 'Campaign resumed'
						: i18n.isBangla
							? 'ক্যাম্পেইন পজ করা হয়েছে'
							: 'Campaign paused'
				);
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to update status')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'স্ট্যাটাস পরিবর্তন ব্যর্থ' : 'Failed to update status'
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
					i18n.isBangla
						? 'টেস্ট ক্লিক রেকর্ড হয়েছে এবং খরচ আপডেট হয়েছে'
						: 'Test click recorded & spend updated'
				);
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'টেস্ট ক্লিক ব্যর্থ হয়েছে' : 'Failed to simulate click')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'টেস্ট ক্লিক ব্যর্থ হয়েছে' : 'Failed to simulate click'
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
				toast.success(i18n.isBangla ? 'ক্যাম্পেইন মুছে ফেলা হয়েছে' : 'Campaign deleted');
				deleteTarget = null;
				await loadAds();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'ক্যাম্পেইন মোছা যায়নি' : 'Failed to delete campaign')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'ক্যাম্পেইন মোছা যায়নি' : 'Failed to delete campaign'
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
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 flex items-center justify-center">
					<Megaphone class="w-5 h-5 text-[#5B4DFF]" />
				</span>
				<span>{t('mads_heading')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">{t('mads_subtitle')}</p>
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
			<Button
				onclick={openCreateForm}
				class="rounded-xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white text-xs font-bold gap-1.5 cursor-pointer shadow-sm"
			>
				<Plus class="w-4 h-4" />
				{t('mads_new_campaign')}
			</Button>
		</div>
	</div>

	<!-- 4 Real KPI Cards -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('mads_stat_active')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
						{formatNumber(summary.active_count)}
					</p>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{t('mads_status_paused')}: {formatNumber(summary.paused_count)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 flex items-center justify-center">
					<Megaphone class="w-5 h-5 text-[#5B4DFF]" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('mads_stat_budget')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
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

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('mads_stat_clicks')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
						{formatNumber(summary.total_impressions)}
						<span class="text-sm font-bold text-slate-400">/</span>
						{formatNumber(summary.total_clicks)}
					</p>
					<p class="text-[11px] text-[#5B4DFF] font-semibold mt-0.5">
						CTR: {formatNumber(summary.ctr_pct.toFixed(1))}%
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-sky-50 flex items-center justify-center">
					<MousePointerClick class="w-5 h-5 text-sky-600" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex justify-between items-start">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('mads_stat_roas')}</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">
						{summary.roas > 0 ? `${formatNumber(summary.roas.toFixed(1))}x` : '—'}
					</p>
					<p class="text-[11px] text-slate-400 mt-0.5">
						{i18n.isBangla ? 'কনভার্সন' : 'Conversions'}: {formatNumber(summary.total_conversions)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 flex items-center justify-center">
					<TrendingUp class="w-5 h-5 text-amber-500" />
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- Create / Edit Campaign Form -->
	{#if showForm}
		<Card class="rounded-3xl border-[#5B4DFF]/30 bg-violet-50/40 shadow-sm">
			<CardContent class="p-6">
				<div class="flex items-center justify-between mb-4">
					<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
						<Megaphone class="w-4 h-4 text-[#5B4DFF]" />
						{editingId ? t('mads_edit_title') : t('mads_create_title')}
					</h2>
					<button
						type="button"
						onclick={closeForm}
						aria-label={t('close')}
						class="w-7 h-7 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 hover:bg-white cursor-pointer"
					>
						<X class="w-4 h-4" />
					</button>
				</div>

				<form onsubmit={submitForm} class="space-y-4">
					<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3.5">
						<div class="md:col-span-2">
							<label for="ad-name" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_name')} *
							</label>
							<input
								id="ad-name"
								type="text"
								required
								bind:value={form.name}
								placeholder={t('mads_field_name_ph')}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/15"
							/>
						</div>

						<div>
							<label for="ad-type" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_type')}
							</label>
							<select
								id="ad-type"
								bind:value={form.type}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF]"
							>
								<option value="sponsored_search">{t('mads_type_sponsored_search')}</option>
								<option value="banner">{t('mads_type_banner')}</option>
								<option value="featured">{t('mads_type_featured')}</option>
								<option value="checkout">{t('mads_type_checkout')}</option>
							</select>
						</div>

						<div>
							<label for="ad-bid" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_bid')}
							</label>
							<input
								id="ad-bid"
								type="number"
								min="1"
								step="1"
								required
								bind:value={form.bid_amount_bdt}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="ad-total" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_total')}
							</label>
							<input
								id="ad-total"
								type="number"
								min="100"
								step="50"
								required
								bind:value={form.budget_total_bdt}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="ad-daily" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_daily')}
							</label>
							<input
								id="ad-daily"
								type="number"
								min="50"
								max={form.budget_total_bdt || undefined}
								step="50"
								required
								bind:value={form.budget_daily_bdt}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="ad-starts" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_starts')}
							</label>
							<input
								id="ad-starts"
								type="datetime-local"
								bind:value={form.starts_at}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-[#5B4DFF]"
							/>
						</div>

						<div>
							<label for="ad-ends" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mads_field_ends')}
							</label>
							<input
								id="ad-ends"
								type="datetime-local"
								bind:value={form.ends_at}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-[#5B4DFF]"
							/>
						</div>
					</div>

					<div class="flex justify-end gap-2 pt-1">
						<Button
							type="button"
							variant="outline"
							size="sm"
							onclick={closeForm}
							class="rounded-xl text-xs cursor-pointer"
						>
							{t('cancel')}
						</Button>
						<Button
							type="submit"
							size="sm"
							disabled={saving}
							class="rounded-xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white text-xs font-bold cursor-pointer gap-1.5"
						>
							{#if saving}
								<Loader2 class="w-3.5 h-3.5 animate-spin" />
								{t('loading')}
							{:else}
								{editingId ? t('mads_btn_update') : t('mads_btn_launch')}
							{/if}
						</Button>
					</div>
				</form>
			</CardContent>
		</Card>
	{/if}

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
					? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-xs'
					: 'bg-white text-slate-600 border-slate-200 hover:border-slate-300'}"
			>
				<span>{tab.label}</span>
				<span
					class="px-1.5 py-0.5 rounded-full text-[10px] {statusFilter === tab.id
						? 'bg-white/20 text-white'
						: 'bg-slate-100 text-slate-500'}"
				>
					{formatNumber(tab.count)}
				</span>
			</button>
		{/each}
	</div>

	<!-- Campaign List -->
	<div class="space-y-3">
		{#if loading}
			<div class="flex items-center justify-center py-16 gap-2 text-xs text-slate-500">
				<Loader2 class="w-5 h-5 animate-spin text-[#5B4DFF]" />
				<span>{t('loading')}</span>
			</div>
		{:else if filteredAds.length === 0}
			<Card class="rounded-2xl border-dashed border-slate-300">
				<CardContent class="p-12 text-center space-y-3">
					<div class="w-12 h-12 rounded-2xl bg-violet-50 mx-auto flex items-center justify-center">
						<Megaphone class="w-6 h-6 text-[#5B4DFF]" />
					</div>
					<p class="text-sm text-slate-500">{t('mads_empty')}</p>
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
				</CardContent>
			</Card>
		{:else}
			{#each filteredAds as ad (ad.id)}
				{@const pct = spendPct(ad)}
				{@const ctr = calcCtr(ad)}
				<Card class="rounded-2xl border-slate-200/80 hover:border-violet-200 transition-colors">
					<CardContent class="p-5 space-y-4">
						<div class="flex flex-wrap items-start justify-between gap-4">
							<div class="space-y-1.5 min-w-0 flex-1">
								<div class="flex items-center flex-wrap gap-2">
									<h3 class="font-extrabold text-sm text-slate-900">{ad.name}</h3>
									<Badge class="border text-[11px] font-bold {statusBadgeClass(ad.status)}">
										{statusLabel(ad.status)}
									</Badge>
									<Badge variant="outline" class="text-[10px] font-semibold bg-slate-50">
										{placementLabel(ad.type)}
									</Badge>
								</div>

								<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500">
									<span>
										{t('mads_field_total')}:
										<strong class="text-slate-800">
											{formatPrice(Math.round((ad.budget_total || 0) / 100))}
										</strong>
									</span>
									<span>
										{t('mads_daily_label')}:
										<strong class="text-slate-800">
											{formatPrice(Math.round((ad.budget_daily || 0) / 100))}
										</strong>
									</span>
									<span>
										{t('mads_bid_label')}:
										<strong class="text-slate-800">
											{formatPrice(Math.round((ad.bid_amount || 0) / 100))}
										</strong>
									</span>
									{#if ad.starts_at || ad.ends_at}
										<span class="inline-flex items-center gap-1 text-[11px] text-slate-400">
											<Calendar class="w-3 h-3" />
											{formatShortDate(ad.starts_at)} → {formatShortDate(ad.ends_at)}
										</span>
									{/if}
								</div>
							</div>

							<div class="flex items-center flex-wrap gap-2">
								{#if ad.status === 'active'}
									<Button
										variant="outline"
										size="sm"
										onclick={() => simulateClick(ad)}
										disabled={simulatingId === ad.id}
										class="rounded-xl text-xs font-semibold text-[#5B4DFF] border-violet-200 hover:bg-violet-50 cursor-pointer gap-1"
									>
										{#if simulatingId === ad.id}
											<Loader2 class="w-3.5 h-3.5 animate-spin" />
										{:else}
											<MousePointerClick class="w-3.5 h-3.5" />
										{/if}
										{t('mads_btn_test_click')}
									</Button>
								{/if}

								<Button
									variant="outline"
									size="sm"
									onclick={() => openEditForm(ad)}
									class="rounded-xl text-xs font-semibold cursor-pointer gap-1"
								>
									<Pencil class="w-3.5 h-3.5" />
									{t('edit')}
								</Button>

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
						<div class="grid grid-cols-1 md:grid-cols-12 gap-4 items-center pt-2 border-t border-slate-100">
							<div class="md:col-span-6 space-y-1.5">
								<div class="flex items-center justify-between text-[11px]">
									<span class="font-semibold text-slate-500">
										{t('mads_spent_label')}:
										<strong class="text-slate-800">
											{formatPrice(Math.round((ad.spent_total || 0) / 100))}
										</strong>
										/ {formatPrice(Math.round((ad.budget_total || 0) / 100))}
									</span>
									<span class="font-bold {pct >= 90 ? 'text-rose-600' : 'text-[#5B4DFF]'}">
										{formatNumber(pct)}%
									</span>
								</div>
								<div class="w-full h-2 rounded-full bg-slate-100 overflow-hidden">
									<div
										class="h-full rounded-full transition-all duration-300 {pct >= 95
											? 'bg-rose-500'
											: pct >= 75
												? 'bg-amber-500'
												: 'bg-[#5B4DFF]'}"
										style="width: {pct}%"
									></div>
								</div>
							</div>

							<div class="md:col-span-6 flex items-center flex-wrap md:justify-end gap-2">
								<div class="px-2.5 py-1 rounded-lg bg-slate-50 border border-slate-200/70 text-[11px] flex items-center gap-1.5">
									<Eye class="w-3.5 h-3.5 text-slate-400" />
									<span class="text-slate-500">{i18n.isBangla ? 'ইমপ্রেশন' : 'Impr.'}:</span>
									<strong class="text-slate-800">{formatNumber(ad.impressions || 0)}</strong>
								</div>
								<div class="px-2.5 py-1 rounded-lg bg-slate-50 border border-slate-200/70 text-[11px] flex items-center gap-1.5">
									<MousePointerClick class="w-3.5 h-3.5 text-sky-500" />
									<span class="text-slate-500">{i18n.isBangla ? 'ক্লিক' : 'Clicks'}:</span>
									<strong class="text-slate-800">{formatNumber(ad.clicks || 0)}</strong>
								</div>
								<div class="px-2.5 py-1 rounded-lg bg-violet-50 border border-violet-200/70 text-[11px] flex items-center gap-1">
									<span class="text-[#5B4DFF] font-semibold">CTR:</span>
									<strong class="text-[#5B4DFF]">{formatNumber(ctr.toFixed(1))}%</strong>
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
			<Dialog.Title class="flex items-center gap-2 text-base font-black text-slate-900">
				<span class="w-8 h-8 rounded-xl bg-rose-100 flex items-center justify-center">
					<AlertTriangle class="w-4 h-4 text-rose-600" />
				</span>
				<span>{t('mads_delete_title')}</span>
			</Dialog.Title>
			<Dialog.Description class="text-xs text-slate-600 pt-2 leading-relaxed">
				{t('mads_delete_confirm')}
				{#if deleteTarget}
					<span class="block mt-2 font-bold text-slate-900">"{deleteTarget.name}"</span>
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
