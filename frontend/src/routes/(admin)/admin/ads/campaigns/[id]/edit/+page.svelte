<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import AdminAdEditTabs from '$lib/components/ads/AdminAdEditTabs.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Eye,
		MousePointerClick,
		ShoppingBag,
		CheckCircle2,
		Pencil,
		Plus,
		Target,
		Calendar,
		Layers,
		ArrowRight
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let campId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);
	let childAdSets = $state<Array<{ id: string; name: string; status: string; bid_model: string; ads_count?: number }>>([]);
	let firstCreativeId = $state<string>('');

	let form = $state({
		name: '',
		merchant_name: '',
		objective: 'traffic',
		buying_type: 'auction',
		budget_type: 'adset',
		status: 'active',
		budget_total_bdt: 5000,
		budget_daily_bdt: 1000,
		starts_at: '',
		ends_at: ''
	});

	onMount(async () => {
		try {
			const [campRaw, setsRaw, adsRaw] = await Promise.all([
				api.get<any>(`/admin/ads/campaigns/${campId}`),
				api.get<any>(`/admin/ads/ad-sets?campaign_id=${campId}&limit=50`).catch(() => null),
				api.get<any>(`/admin/ads/creatives?campaign_id=${campId}&limit=10`).catch(() => null)
			]);
			const res = campRaw?.data || campRaw;
			if (res) {
				form.name = res.name || '';
				form.merchant_name = res.merchant_name || 'KAZI SuperApp';
				form.objective = res.objective || 'traffic';
				form.buying_type = res.buying_type || 'auction';
				form.budget_type = res.budget_type || 'adset';
				form.status = res.status || 'active';
				if (res.budget_total != null) form.budget_total_bdt = Math.round(res.budget_total / 100);
				if (res.budget_daily != null) form.budget_daily_bdt = Math.round(res.budget_daily / 100);
				if (res.starts_at) form.starts_at = new Date(res.starts_at).toISOString().slice(0, 10);
				if (res.ends_at) form.ends_at = new Date(res.ends_at).toISOString().slice(0, 10);
			}
			const sData = setsRaw?.data || setsRaw;
			const sList = sData?.ad_sets || (Array.isArray(sData) ? sData : []);
			if (Array.isArray(sList)) childAdSets = sList;

			const aData = adsRaw?.data || adsRaw;
			const aList = aData?.ads || (Array.isArray(aData) ? aData : []);
			if (Array.isArray(aList) && aList.length > 0) firstCreativeId = aList[0].id;
		} catch (err: any) {
			toast.error(t('failed_to_load_campaign'));
		} finally {
			loading = false;
		}
	});

	async function saveCampaign(nextAction: 'list' | 'adset' = 'list') {
		if (!form.name.trim()) {
			toast.error(t('please_enter_campaign_name'));
			return;
		}

		saving = true;
		try {
			await api.put(`/admin/ads/campaigns/${campId}`, {
				name: form.name.trim(),
				objective: form.objective,
				buying_type: form.buying_type,
				budget_type: form.budget_type,
				status: form.status,
				budget_total: Math.round(form.budget_total_bdt * 100),
				budget_daily: Math.round(form.budget_daily_bdt * 100),
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			});
			toast.success(t('campaign_updated_successfully'));
			if (nextAction === 'adset') {
				if (childAdSets.length > 0) {
					goto(`/admin/ads/ad-sets/${childAdSets[0].id}/edit`);
				} else {
					goto(`/admin/ads/ad-sets/create?campaign_id=${campId}&wizard=1`);
				}
			} else {
				goto('/admin/ads');
			}
		} catch (err: any) {
			toast.error(err.message || 'Failed to update campaign');
		} finally {
			saving = false;
		}
	}

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		await saveCampaign('list');
	}
</script>

<svelte:head>
	<title>{t('edit_campaign')} — KAZI Admin</title>
</svelte:head>

<div class="max-w-4xl mx-auto space-y-6 pb-20">
	<!-- Top Navigation -->
	<div class="flex items-center justify-between">
		<div class="flex items-center gap-3">
			<a
				href="/admin/ads"
				class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Pencil class="w-6 h-6 text-indigo-600" />
					{t('edit_campaign')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">ID: {campId} • {form.merchant_name}</p>
			</div>
		</div>

		{#if childAdSets.length > 0}
			<a
				href="/admin/ads/ad-sets/{childAdSets[0].id}/edit"
				class="inline-flex items-center gap-2 px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-xs transition-colors cursor-pointer"
			>
				<Pencil class="w-3.5 h-3.5" />
				{isBn ? 'অ্যাড সেট এডিট করুন' : 'Edit Ad Set'}
			</a>
		{:else}
			<a
				href="/admin/ads/ad-sets/create?campaign_id={campId}"
				class="inline-flex items-center gap-2 px-4 py-2 bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-xs font-bold rounded-xl border border-indigo-200 transition-colors cursor-pointer"
			>
				<Plus class="w-4 h-4" />
				{t('add_ad_set')}
			</a>
		{/if}
	</div>

	<AdminAdEditTabs
		activeLevel={1}
		campaignId={campId}
		adSetId={childAdSets[0]?.id || ''}
		creativeId={firstCreativeId}
	/>

	{#if loading}
		<div class="p-12 text-center text-slate-400 font-medium">
			{t('loading')}
		</div>
	{:else}
		<form onsubmit={handleUpdate} class="space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-8 space-y-6">
				<!-- Campaign Name -->
				<div class="space-y-1.5">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('mads_field_name')}
					</label>
					<input
						type="text"
						bind:value={form.name}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
					/>
				</div>

				<!-- Objective Selection -->
				<div class="space-y-3 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('campaign_objective')}
					</label>
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
						<!-- Awareness -->
						<button
							type="button"
							onclick={() => (form.objective = 'awareness')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'awareness'
								? 'border-purple-600 bg-purple-50/60 shadow-xs ring-2 ring-purple-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-purple-100 text-purple-700 flex items-center justify-center">
									<Eye class="w-5 h-5" />
								</div>
								{#if form.objective === 'awareness'}
									<CheckCircle2 class="w-5 h-5 text-purple-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('awareness')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('maximize_reach_and_impressions')}
								</p>
							</div>
						</button>

						<!-- Traffic -->
						<button
							type="button"
							onclick={() => (form.objective = 'traffic')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'traffic'
								? 'border-indigo-600 bg-indigo-50/60 shadow-xs ring-2 ring-indigo-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-indigo-100 text-indigo-700 flex items-center justify-center">
									<MousePointerClick class="w-5 h-5" />
								</div>
								{#if form.objective === 'traffic'}
									<CheckCircle2 class="w-5 h-5 text-indigo-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('traffic')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('maximize_clicks_to_storemenu')}
								</p>
							</div>
						</button>

						<!-- Conversion -->
						<button
							type="button"
							onclick={() => (form.objective = 'conversion')}
							class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex flex-col justify-between {form.objective === 'conversion'
								? 'border-emerald-600 bg-emerald-50/60 shadow-xs ring-2 ring-emerald-500/20'
								: 'border-slate-200 hover:border-slate-300 bg-slate-50/50'}"
						>
							<div class="flex items-center justify-between w-full mb-3">
								<div class="w-9 h-9 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center">
									<ShoppingBag class="w-5 h-5" />
								</div>
								{#if form.objective === 'conversion'}
									<CheckCircle2 class="w-5 h-5 text-emerald-600" />
								{/if}
							</div>
							<div>
								<div class="text-sm font-bold text-slate-900">{t('conversion')}</div>
								<p class="text-xs text-slate-500 mt-1">
									{t('optimize_for_direct_orders_and_sales')}
								</p>
							</div>
						</button>
					</div>
				</div>

				<!-- Buying Type & Budget Type -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'বায়িং টাইপ' : 'Buying Type'}</label>
						<select
							bind:value={form.buying_type}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
						>
							<option value="auction">Auction (Dynamic Bid)</option>
							<option value="fixed">Fixed / Reservation</option>
						</select>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{isBn ? 'বাজেট কন্ট্রোল লেভেল' : 'Budget Level'}</label>
						<select
							bind:value={form.budget_type}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
						>
							<option value="adset">Ad Set Budget (ABO)</option>
							<option value="campaign">Campaign Budget (CBO)</option>
						</select>
					</div>
				</div>

				<!-- Budget -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('mads_field_total')}</label>
						<input
							type="number"
							min="100"
							step="50"
							bind:value={form.budget_total_bdt}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('daily_budget_bdt')}</label>
						<input
							type="number"
							min="50"
							step="50"
							bind:value={form.budget_daily_bdt}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-bold text-slate-900 focus:bg-white focus:outline-none"
						/>
					</div>
				</div>

				<!-- Dates & Status -->
				<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-2 border-t border-slate-100">
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('mads_field_starts')}</label>
						<input
							type="date"
							bind:value={form.starts_at}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('mads_field_ends')}</label>
						<input
							type="date"
							bind:value={form.ends_at}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none"
						/>
					</div>
					<div>
						<label class="block text-xs font-semibold text-slate-700 mb-1">{t('admin_col_status')}</label>
						<select
							bind:value={form.status}
							class="w-full px-3.5 py-2 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
						>
							<option value="active">{t('active')}</option>
							<option value="paused">{t('mads_status_paused')}</option>
							<option value="completed">{t('ref_tab_completed')}</option>
							<option value="archived">{t('archived')}</option>
						</select>
					</div>
				</div>
			</Card>

			<!-- Bottom Buttons -->
			<div class="flex flex-wrap items-center justify-end gap-3">
				<a
					href="/admin/ads"
					class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
				>
					{t('cancel')}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-5 py-2.5 rounded-xl bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold shadow-xs transition-all cursor-pointer"
				>
					{saving ? (t('saving')) : (t('save_changes'))}
				</Button>
				<Button
					type="button"
					disabled={saving}
					onclick={() => saveCampaign('adset')}
					class="px-5 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer inline-flex items-center gap-1.5"
				>
					<span>{childAdSets.length > 0 ? (isBn ? 'সেভ করে অ্যাড সেটে যান' : 'Save & Edit Ad Set') : (isBn ? 'সেভ করে অ্যাড সেট বানান' : 'Save & Add Ad Set')}</span>
					<ArrowRight class="w-3.5 h-3.5" />
				</Button>
			</div>
		</form>

		<!-- Existing Ad Sets inside this Campaign (Direct Edit Jump) -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Target class="w-4 h-4 text-indigo-600" />
					<span>{isBn ? 'এই ক্যাম্পেইনের অধীনে থাকা অ্যাড সেটগুলো' : 'Ad Sets in This Campaign'} ({childAdSets.length})</span>
				</h2>
				<a
					href="/admin/ads/ad-sets/create?campaign_id={campId}"
					class="text-xs font-bold text-indigo-600 hover:underline flex items-center gap-1"
				>
					<Plus class="w-3.5 h-3.5" />
					{t('add_ad_set')}
				</a>
			</div>

			{#if childAdSets.length === 0}
				<p class="text-xs text-slate-500">
					{isBn ? 'এখনো কোনো অ্যাড সেট নেই।' : 'No ad sets yet in this campaign.'}
				</p>
			{:else}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
					{#each childAdSets as s}
						<div class="p-3.5 rounded-2xl border border-slate-200 bg-slate-50/70 flex items-center justify-between gap-3">
							<div class="min-w-0">
								<div class="text-xs font-bold text-slate-900 truncate">{s.name}</div>
								<div class="text-[11px] text-slate-500 uppercase font-mono mt-0.5">{s.status} • {s.bid_model} • {s.ads_count ?? 0} ads</div>
							</div>
							<div class="flex items-center gap-1.5 shrink-0">
								<a
									href="/admin/ads/ad-sets/{s.id}/edit"
									class="px-3 py-1.5 rounded-xl bg-white border border-slate-200 hover:border-indigo-500 text-indigo-600 text-[11px] font-bold"
								>
									{isBn ? 'এডিট' : 'Edit'}
								</a>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</Card>
	{/if}
</div>
