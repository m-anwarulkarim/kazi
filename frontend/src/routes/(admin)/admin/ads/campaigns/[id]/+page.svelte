<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Pencil,
		Target,
		Plus,
		Play,
		Pause,
		Trash2,
		Calendar,
		Store,
		DollarSign,
		Eye,
		MousePointerClick,
		ShoppingBag,
		Layers
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let campId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let campaign = $state<any>(null);
	let adSets = $state<any[]>([]);

	onMount(async () => {
		try {
			const [cRes, sRes] = await Promise.all([
				api.get<any>(`/admin/ads/campaigns/${campId}`).catch(() => null),
				api.get<any>(`/admin/ads/ad-sets?campaign_id=${campId}`).catch(() => null)
			]);

			const cData = cRes?.data || cRes;
			if (cData) campaign = cData;

			const sData = sRes?.data || sRes;
			const list = sData?.ad_sets || (Array.isArray(sData) ? sData : []);
			if (Array.isArray(list)) adSets = list;
		} catch (err: any) {
			toast.error(isBn ? 'ক্যাম্পেইন লোড করা যায়নি' : 'Failed to load campaign');
		} finally {
			loading = false;
		}
	});

	async function toggleCampaignStatus() {
		if (!campaign) return;
		const next = campaign.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/campaigns/${campId}/status`, { status: next });
			campaign.status = next;
			toast.success(isBn ? `ক্যাম্পেইন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Campaign ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleAdSetStatus(s: any) {
		const next = s.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/ad-sets/${s.id}/status`, { status: next });
			s.status = next;
			toast.success(isBn ? `অ্যাড সেট ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Ad Set ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}
</script>

<svelte:head>
	<title>{campaign?.name || 'Campaign Details'} — KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-20">
	<!-- Top Navigation -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a
				href="/admin/ads"
				class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-2xl font-black text-slate-900 tracking-tight">
						{campaign?.name || (isBn ? 'ক্যাম্পেইন বিবরণ' : 'Campaign Overview')}
					</h1>
					{#if campaign}
						<Badge class="text-[10px] font-black uppercase {campaign.status === 'active' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-700'}">
							{campaign.status}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{isBn ? 'লেভেল ১ ক্যাম্পেইন সামগ্রিক বিশ্লেষণ ও অ্যাড সেট তালিকা' : 'Level 1 Campaign overview & child ad sets'}
				</p>
			</div>
		</div>

		{#if campaign}
			<div class="flex items-center gap-2.5">
				<Button
					variant="outline"
					size="sm"
					onclick={toggleCampaignStatus}
					class="rounded-xl text-xs font-bold cursor-pointer gap-1.5"
				>
					{#if campaign.status === 'active'}
						<Pause class="w-3.5 h-3.5 text-slate-600" />
						{isBn ? 'পজ করুন' : 'Pause'}
					{:else}
						<Play class="w-3.5 h-3.5 text-emerald-600 fill-emerald-600" />
						{isBn ? 'চালু করুন' : 'Resume'}
					{/if}
				</Button>

				<a
					href="/admin/ads/campaigns/{campId}/edit"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Pencil class="w-3.5 h-3.5" />
					{isBn ? 'ক্যাম্পেইন এডিট' : 'Edit Campaign'}
				</a>

				<a
					href="/admin/ads/ad-sets/create?campaign_id={campId}"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Plus class="w-3.5 h-3.5" />
					{isBn ? '+ নতুন অ্যাড সেট' : '+ Add Ad Set'}
				</a>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 text-center text-slate-400 font-medium">
			{isBn ? 'লোড হচ্ছে...' : 'Loading campaign...'}
		</div>
	{:else if campaign}
		<!-- 4 KPI Cards -->
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'মোট খরচ (Spent)' : 'Total Spent'}</div>
					<div class="text-2xl font-black text-emerald-600 mt-1 font-mono">{formatPrice((campaign.spent_total || 0) / 100)}</div>
					<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'বাজেট' : 'Budget'}: {formatPrice((campaign.budget_total || 0) / 100)}</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'ইমপ্রেশন (Views)' : 'Impressions'}</div>
					<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(campaign.impressions || 0)}</div>
					<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'বিজ্ঞাপন দেখা হয়েছে' : 'Total ad reach'}</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'ক্লিক ও CTR' : 'Clicks & CTR'}</div>
					<div class="text-2xl font-black text-amber-600 mt-1 font-mono">{formatNumber(campaign.clicks || 0)}</div>
					<div class="text-[11px] text-amber-600 font-bold mt-0.5">CTR: {(campaign.ctr_pct || 0).toFixed(2)}%</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'কনভার্সন' : 'Conversions'}</div>
					<div class="text-2xl font-black text-purple-600 mt-1 font-mono">{formatNumber(campaign.conversions || 0)}</div>
					<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'সরাসরি অর্ডার' : 'Direct orders'}</div>
				</CardContent>
			</Card>
		</div>

		<!-- Campaign Info Bar -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5">
			<div class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-xs">
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'মার্চেন্ট / ব্র্যান্ড' : 'Merchant / Brand'}</span>
					<span class="font-bold text-slate-800 text-sm mt-0.5 block">{campaign.merchant_name || 'KAZI SuperApp'}</span>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'অবজেক্টিভ' : 'Objective'}</span>
					<span class="font-bold text-indigo-700 uppercase font-mono text-sm mt-0.5 block">{campaign.objective}</span>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'বায়িং ও বাজেট টাইপ' : 'Buying & Budget Type'}</span>
					<span class="font-bold text-slate-800 text-sm mt-0.5 block capitalize">{campaign.buying_type} / {campaign.budget_type}</span>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'সময়কাল' : 'Schedule'}</span>
					<span class="font-bold text-slate-800 text-xs mt-0.5 block font-mono">
						{campaign.starts_at ? new Date(campaign.starts_at).toLocaleDateString() : '—'} → {campaign.ends_at ? new Date(campaign.ends_at).toLocaleDateString() : '—'}
					</span>
				</div>
			</div>
		</Card>

		<!-- Child Ad Sets Table -->
		<div class="bg-white rounded-3xl border border-slate-200/80 shadow-xs overflow-hidden">
			<div class="flex items-center justify-between border-b border-slate-100 px-6 py-4">
				<div class="flex items-center gap-2">
					<Target class="w-4 h-4 text-indigo-600" />
					<h2 class="text-sm font-black text-slate-900">{isBn ? 'এই ক্যাম্পেইনের অ্যাড সেট সমূহ' : 'Ad Sets in this Campaign'}</h2>
					<Badge variant="outline" class="text-[10px]">{formatNumber(adSets.length)}</Badge>
				</div>
				<a
					href="/admin/ads/ad-sets/create?campaign_id={campId}"
					class="text-xs font-bold text-indigo-600 hover:text-indigo-700 flex items-center gap-1"
				>
					<Plus class="w-3.5 h-3.5" />
					{isBn ? 'অ্যাড সেট যোগ করুন' : 'Add Ad Set'}
				</a>
			</div>

			<div class="p-6">
				{#if adSets.length === 0}
					<div class="py-12 text-center text-slate-400">
						<p class="text-xs font-medium">{isBn ? 'কোনো অ্যাড সেট তৈরি করা হয়নি' : 'No ad sets found in this campaign'}</p>
						<a
							href="/admin/ads/ad-sets/create?campaign_id={campId}"
							class="inline-flex items-center gap-1.5 mt-3 px-4 py-2 bg-indigo-600 text-white rounded-xl text-xs font-bold"
						>
							<Plus class="w-3.5 h-3.5" />
							{isBn ? 'প্রথম অ্যাড সেট তৈরি করুন' : 'Create First Ad Set'}
						</a>
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-left border-collapse text-xs">
							<thead>
								<tr class="border-b border-slate-100 text-slate-400 font-bold uppercase text-[10px] tracking-wider">
									<th class="py-2.5 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
									<th class="py-2.5 px-3">{isBn ? 'অ্যাড সেটের নাম' : 'Ad Set Name'}</th>
									<th class="py-2.5 px-3">{isBn ? 'অডিয়েন্স' : 'Audience'}</th>
									<th class="py-2.5 px-3">{isBn ? 'বিড মডেল' : 'Bid'}</th>
									<th class="py-2.5 px-3">{isBn ? 'বাজেট' : 'Budget'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'ক্লিক' : 'Clicks'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100">
								{#each adSets as s}
									<tr class="hover:bg-slate-50/70 transition-colors">
										<td class="py-3 px-3">
											<button
												type="button"
												onclick={() => toggleAdSetStatus(s)}
												class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold cursor-pointer {s.status === 'active' ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'}"
											>
												{#if s.status === 'active'}
													<Play class="w-2.5 h-2.5 fill-emerald-600 text-emerald-600" />
												{:else}
													<Pause class="w-2.5 h-2.5 text-slate-500" />
												{/if}
												<span>{s.status}</span>
											</button>
										</td>
										<td class="py-3 px-3">
											<a href="/admin/ads/ad-sets/{s.id}" class="font-bold text-slate-900 hover:text-indigo-600 transition-colors">
												{s.name}
											</a>
										</td>
										<td class="py-3 px-3 uppercase font-mono text-[10px]">{s.audience_type}</td>
										<td class="py-3 px-3 font-mono font-semibold uppercase">{s.bid_model} @ {formatPrice(s.bid_amount / 100)}</td>
										<td class="py-3 px-3 font-mono font-semibold">{formatPrice(s.budget / 100)}</td>
										<td class="py-3 px-3 text-right font-mono">{formatNumber(s.impressions)}</td>
										<td class="py-3 px-3 text-right font-mono">{formatNumber(s.clicks)}</td>
										<td class="py-3 px-3 text-right">
											<div class="inline-flex items-center gap-1.5">
												<a
													href="/admin/ads/ad-sets/{s.id}/edit"
													class="p-1 rounded-lg text-slate-400 hover:text-indigo-600 hover:bg-slate-100"
												>
													<Pencil class="w-3.5 h-3.5" />
												</a>
											</div>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
