<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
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

	// Tabs: 'campaigns' | 'ad_sets' | 'ads'
	let activeTab = $state<'campaigns' | 'ad_sets' | 'ads'>('campaigns');
	let statusFilter = $state<string>('all');
	let searchQuery = $state<string>('');
	let loading = $state<boolean>(true);

	interface Summary {
		total_campaigns: number;
		active_count: number;
		paused_count: number;
		total_ad_sets: number;
		total_ads: number;
		total_budget: number;
		total_spent: number;
		total_impressions: number;
		total_clicks: number;
		total_conversions: number;
		avg_ctr: number;
		total_ad_revenue: number;
	}

	interface CampaignItem {
		id: string;
		merchant_id?: string;
		merchant_name: string;
		name: string;
		objective: string;
		buying_type: string;
		budget_total: number;
		budget_daily: number;
		spent_total: number;
		status: string;
		ad_sets_count: number;
		ads_count: number;
		impressions: number;
		clicks: number;
		conversions: number;
		ctr_pct: number;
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
	let adSets = $state<AdSetItem[]>([]);
	let ads = $state<AdCreativeItem[]>([]);

	async function loadAll() {
		loading = true;
		try {
			const [sumRes, campRes, setRes, adsRes] = await Promise.all([
				api.get<any>('/admin/ads/overview').catch(() => null),
				api.get<any>(`/admin/ads/campaigns?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null),
				api.get<any>(`/admin/ads/ad-sets?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null),
				api.get<any>(`/admin/ads/creatives?status=${statusFilter}&search=${encodeURIComponent(searchQuery)}`).catch(() => null)
			]);

			const s = sumRes?.data || sumRes;
			if (s && typeof s.total_campaigns === 'number') summary = s;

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
			toast.error(isBn ? 'ডেটা লোড করতে ব্যর্থ হয়েছে' : 'Failed to load ad data');
		} finally {
			loading = false;
		}
	}

	async function toggleCampaignStatus(c: CampaignItem) {
		const next = c.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/campaigns/${c.id}/status`, { status: next });
			c.status = next;
			toast.success(isBn ? `ক্যাম্পেইন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Campaign ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleAdSetStatus(s: AdSetItem) {
		const next = s.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/ad-sets/${s.id}/status`, { status: next });
			s.status = next;
			toast.success(isBn ? `অ্যাড সেট ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Ad Set ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleAdStatus(a: AdCreativeItem) {
		const next = a.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/creatives/${a.id}/status`, { status: next });
			a.status = next;
			toast.success(isBn ? `বিজ্ঞাপন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Ad ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function deleteCampaign(id: string) {
		if (!confirm(isBn ? 'আপনি কি নিশ্চিতভাবে এই ক্যাম্পেইনটি ডিলিট করতে চান?' : 'Are you sure you want to delete this campaign?')) return;
		try {
			await api.delete(`/admin/ads/campaigns/${id}`);
			campaigns = campaigns.filter((c) => c.id !== id);
			toast.success(isBn ? 'ক্যাম্পেইন ডিলিট সম্পন্ন' : 'Campaign deleted');
		} catch (err: any) {
			toast.error(err.message || 'Error deleting');
		}
	}

	async function deleteAdSet(id: string) {
		if (!confirm(isBn ? 'আপনি কি নিশ্চিতভাবে এই অ্যাড সেটটি ডিলিট করতে চান?' : 'Are you sure you want to delete this ad set?')) return;
		try {
			await api.delete(`/admin/ads/ad-sets/${id}`);
			adSets = adSets.filter((s) => s.id !== id);
			toast.success(isBn ? 'অ্যাড সেট ডিলিট সম্পন্ন' : 'Ad Set deleted');
		} catch (err: any) {
			toast.error(err.message || 'Error deleting');
		}
	}

	async function deleteAd(id: string) {
		if (!confirm(isBn ? 'আপনি কি নিশ্চিতভাবে এই বিজ্ঞাপনটি ডিলিট করতে চান?' : 'Are you sure you want to delete this ad?')) return;
		try {
			await api.delete(`/admin/ads/creatives/${id}`);
			ads = ads.filter((a) => a.id !== id);
			toast.success(isBn ? 'বিজ্ঞাপন ডিলিট সম্পন্ন' : 'Ad deleted');
		} catch (err: any) {
			toast.error(err.message || 'Error deleting');
		}
	}

	onMount(() => {
		loadAll();
	});
</script>

<svelte:head>
	<title>{isBn ? 'অ্যাড ম্যানেজার (Meta Ads)' : 'Ads Manager'} — KAZI Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto pb-16">
	<!-- Top Header Banner -->
	<div class="bg-gradient-to-r from-slate-900 via-indigo-950 to-slate-900 text-white rounded-3xl p-6 sm:p-8 shadow-xl relative overflow-hidden border border-indigo-900/40">
		<div class="absolute -right-8 -top-8 w-48 h-48 bg-indigo-500/10 rounded-full blur-3xl pointer-events-none"></div>
		<div class="relative z-10 flex flex-col md:flex-row md:items-center justify-between gap-6">
			<div>
				<div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-indigo-500/20 border border-indigo-400/30 text-indigo-300 text-xs font-semibold mb-3">
					<Sparkles class="w-3.5 h-3.5" />
					<span>{isBn ? 'মেটা অ্যাড ম্যানেজার আর্কিটেকচার' : 'Meta Ads Engine'}</span>
				</div>
				<h1 class="text-2xl sm:text-3xl font-black tracking-tight text-white flex items-center gap-3">
					<Megaphone class="w-7 h-7 text-indigo-400" />
					{isBn ? 'KAZI অ্যাড ম্যানেজার' : 'KAZI Ads Manager'}
				</h1>
				<p class="text-indigo-200/80 text-sm mt-1 max-w-xl">
					{isBn
						? 'ফেসবুক অ্যাডস-এর মতো ৩-স্তরবিশিষ্ট ক্যাম্পেইন, অ্যাড সেট ও ক্রিয়েটিভ নিয়ন্ত্রণ কেন্দ্র।'
						: 'Enterprise 3-level Facebook-inspired advertising platform: Campaigns, Ad Sets & Creatives.'}
				</p>
			</div>

			<!-- Action Buttons -->
			<div class="flex flex-wrap items-center gap-2.5">
				<a
					href="/admin/ads/campaigns/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-md transition-all cursor-pointer"
				>
					<Plus class="w-4 h-4" />
					{isBn ? '+ নতুন ক্যাম্পেইন' : '+ Create Campaign'}
				</a>
				<a
					href="/admin/ads/ad-sets/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-white/10 hover:bg-white/20 text-white text-xs font-bold rounded-xl backdrop-blur-xs transition-all cursor-pointer border border-white/15"
				>
					<Plus class="w-4 h-4" />
					{isBn ? '+ নতুন অ্যাড সেট' : '+ Create Ad Set'}
				</a>
				<a
					href="/admin/ads/creatives/create"
					class="inline-flex items-center gap-2 px-4 py-2.5 bg-white/10 hover:bg-white/20 text-white text-xs font-bold rounded-xl backdrop-blur-xs transition-all cursor-pointer border border-white/15"
				>
					<Plus class="w-4 h-4" />
					{isBn ? '+ নতুন অ্যাড (Creative)' : '+ Create Ad'}
				</a>
			</div>
		</div>
	</div>

	<!-- 6 KPI Metric Cards -->
	<div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3.5">
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'সক্রিয় ক্যাম্পেইন' : 'Active Campaigns'}</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(summary.active_count)}</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'মোট' : 'Total'}: {formatNumber(summary.total_campaigns)}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'অ্যাড সেট ও ক্রিয়েটিভ' : 'Sets & Ads'}</div>
				<div class="text-2xl font-black text-indigo-600 mt-1 font-mono">
					{formatNumber(summary.total_ad_sets)} / {formatNumber(summary.total_ads)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'সেট / বিজ্ঞাপন' : 'Sets / Creatives'}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'মোট খরচ (Spent)' : 'Total Spent'}</div>
				<div class="text-2xl font-black text-emerald-600 mt-1 font-mono">
					{formatPrice(summary.total_spent / 100)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'বাজেট' : 'Budget'}: {formatPrice(summary.total_budget / 100)}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'ইমপ্রেশন (Reach)' : 'Impressions'}</div>
				<div class="text-2xl font-black text-slate-900 mt-1 font-mono">
					{formatNumber(summary.total_impressions)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'বিজ্ঞাপন ভিউ' : 'Total views'}</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'মোট ক্লিক ও CTR' : 'Clicks & CTR'}</div>
				<div class="text-2xl font-black text-amber-600 mt-1 font-mono">
					{formatNumber(summary.total_clicks)}
				</div>
				<div class="text-[11px] text-slate-500 font-bold mt-0.5">CTR: {summary.avg_ctr.toFixed(2)}%</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-4">
				<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'কনভার্সন ও সেলস' : 'Conversions'}</div>
				<div class="text-2xl font-black text-purple-600 mt-1 font-mono">
					{formatNumber(summary.total_conversions)}
				</div>
				<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'সরাসরি অর্ডার' : 'Direct orders'}</div>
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
					<span>{isBn ? '১. ক্যাম্পেইন' : '1. Campaigns'}</span>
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
					<span>{isBn ? '২. অ্যাড সেট' : '2. Ad Sets'}</span>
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
					<span>{isBn ? '৩. বিজ্ঞাপন (Creatives)' : '3. Ads'}</span>
					<span class="px-1.5 py-0.2 rounded-full text-[10px] bg-slate-200/80 font-mono text-slate-700">{formatNumber(ads.length)}</span>
				</button>
			</div>

			<!-- Filter & Search Controls -->
			<div class="flex items-center gap-3">
				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<input
						type="text"
						bind:value={searchQuery}
						oninput={() => loadAll()}
						placeholder={isBn ? 'নাম বা মার্চেন্ট দিয়ে খুঁজুন...' : 'Search by name/merchant...'}
						class="pl-8 pr-3 py-1.5 bg-slate-50 border border-slate-200 rounded-xl text-xs text-slate-800 placeholder:text-slate-400 focus:outline-none focus:ring-1 focus:ring-indigo-500 w-48 sm:w-60"
					/>
				</div>

				<select
					bind:value={statusFilter}
					onchange={() => loadAll()}
					class="px-3 py-1.5 bg-slate-50 border border-slate-200 rounded-xl text-xs text-slate-700 font-semibold focus:outline-none focus:ring-1 focus:ring-indigo-500"
				>
					<option value="all">{isBn ? 'সকল স্ট্যাটাস' : 'All Status'}</option>
					<option value="active">{isBn ? 'সক্রিয় (Active)' : 'Active'}</option>
					<option value="paused">{isBn ? 'পজ করা (Paused)' : 'Paused'}</option>
					<option value="draft">{isBn ? 'ড্রাফট (Draft)' : 'Draft'}</option>
				</select>

				<button
					type="button"
					onclick={loadAll}
					class="p-2 rounded-xl hover:bg-slate-100 text-slate-500 hover:text-slate-800 transition-colors"
					title={isBn ? 'রিফ্রেশ' : 'Refresh'}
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
								<th class="py-3 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3">{isBn ? 'ক্যাম্পেইনের নাম' : 'Campaign Name'}</th>
								<th class="py-3 px-3">{isBn ? 'অবজেক্টিভ' : 'Objective'}</th>
								<th class="py-3 px-3">{isBn ? 'মার্চেন্ট / ব্র্যান্ড' : 'Merchant'}</th>
								<th class="py-3 px-3 text-center">{isBn ? 'সেট / অ্যাড' : 'Sets/Ads'}</th>
								<th class="py-3 px-3">{isBn ? 'বাজেট' : 'Budget'}</th>
								<th class="py-3 px-3">{isBn ? 'খরচ (Spent)' : 'Spent'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ক্লিক (CTR)' : 'Clicks (CTR)'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if campaigns.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{isBn ? 'কোনো ক্যাম্পেইন পাওয়া যায়নি' : 'No campaigns found'}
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
													<span>{isBn ? 'চলছে' : 'Active'}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{isBn ? 'পজ' : 'Paused'}</span>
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
											{formatPrice(c.budget_total / 100)}
										</td>

										<!-- Spent -->
										<td class="py-3.5 px-3 font-mono font-bold text-emerald-600">
											{formatPrice(c.spent_total / 100)}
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
													title={isBn ? 'বিস্তারিত দেখুন' : 'View Campaign'}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/campaigns/{c.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={isBn ? 'এডিট করুন' : 'Edit Campaign'}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<button
													type="button"
													onclick={() => deleteCampaign(c.id)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={isBn ? 'ডিলিট করুন' : 'Delete'}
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
								<th class="py-3 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3">{isBn ? 'অ্যাড সেটের নাম' : 'Ad Set Name'}</th>
								<th class="py-3 px-3">{isBn ? 'মূল ক্যাম্পেইন' : 'Parent Campaign'}</th>
								<th class="py-3 px-3">{isBn ? 'অডিয়েন্স' : 'Audience'}</th>
								<th class="py-3 px-3">{isBn ? 'বিড মডেল' : 'Bid Model'}</th>
								<th class="py-3 px-3">{isBn ? 'বাজেট' : 'Budget'}</th>
								<th class="py-3 px-3">{isBn ? 'খরচ (Spent)' : 'Spent'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ক্লিক (CTR)' : 'Clicks (CTR)'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if adSets.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{isBn ? 'কোনো অ্যাড সেট পাওয়া যায়নি' : 'No ad sets found'}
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
													<span>{isBn ? 'চলছে' : 'Active'}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{isBn ? 'পজ' : 'Paused'}</span>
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
											<span class="text-[10px] text-slate-400 block font-mono">@{formatPrice(s.bid_amount / 100)}</span>
										</td>

										<!-- Budget -->
										<td class="py-3.5 px-3 font-mono font-semibold text-slate-800">
											{formatPrice(s.budget / 100)} <span class="text-[10px] text-slate-400">/{s.budget_type}</span>
										</td>

										<!-- Spent -->
										<td class="py-3.5 px-3 font-mono font-bold text-emerald-600">
											{formatPrice(s.spent / 100)}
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
													title={isBn ? 'বিস্তারিত দেখুন' : 'View Ad Set'}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/ad-sets/{s.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={isBn ? 'অ্যাড সেট এডিট' : 'Edit Ad Set'}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<button
													type="button"
													onclick={() => deleteAdSet(s.id)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={isBn ? 'ডিলিট করুন' : 'Delete'}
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
								<th class="py-3 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
								<th class="py-3 px-3">{isBn ? 'মিডিয়া ও বিজ্ঞাপন' : 'Ad Creative'}</th>
								<th class="py-3 px-3">{isBn ? 'অ্যাড সেট ও ক্যাম্পেইন' : 'Set & Campaign'}</th>
								<th class="py-3 px-3">{isBn ? 'ফরম্যাট' : 'Format'}</th>
								<th class="py-3 px-3">{isBn ? 'হেডলাইন ও কপি' : 'Headline & Copy'}</th>
								<th class="py-3 px-3">{isBn ? 'CTA বাটন' : 'CTA'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'ক্লিক (CTR)' : 'Clicks'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'অর্ডার (Conv)' : 'Orders'}</th>
								<th class="py-3 px-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
							</tr>
						</thead>
						<tbody class="divide-y divide-slate-100">
							{#if ads.length === 0}
								<tr>
									<td colspan="10" class="py-12 text-center text-slate-400 font-medium">
										{isBn ? 'কোনো বিজ্ঞাপন পাওয়া যায়নি' : 'No ads found'}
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
													<span>{isBn ? 'চলছে' : 'Active'}</span>
												{:else}
													<Pause class="w-3 h-3 text-slate-500" />
													<span>{isBn ? 'পজ' : 'Paused'}</span>
												{/if}
											</button>
										</td>

										<!-- Thumbnail & Name -->
										<td class="py-3.5 px-3">
											<div class="flex items-center gap-3">
												{#if a.media_url}
													<img src={a.media_url} alt="" class="w-10 h-10 rounded-xl object-cover border border-slate-200 shrink-0" />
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
													title={isBn ? 'প্রিভিউ ও বিস্তারিত' : 'Preview Ad'}
												>
													<Eye class="w-3.5 h-3.5" />
												</a>
												<a
													href="/admin/ads/creatives/{a.id}/edit"
													class="p-1.5 rounded-lg text-slate-500 hover:text-indigo-600 hover:bg-slate-100 transition-colors"
													title={isBn ? 'বিজ্ঞাপন এডিট' : 'Edit Ad'}
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
												<button
													type="button"
													onclick={() => deleteAd(a.id)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
													title={isBn ? 'ডিলিট করুন' : 'Delete'}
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
			{/if}
		</div>
	</div>
</div>
