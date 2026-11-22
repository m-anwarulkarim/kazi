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
		Target,
		Megaphone,
		Layers,
		Pencil,
		Plus,
		Play,
		Pause,
		Calendar,
		DollarSign,
		Eye,
		MousePointerClick,
		ShoppingBag,
		MapPin
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let setId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let adSet = $state<any>(null);
	let creatives = $state<any[]>([]);

	onMount(async () => {
		try {
			const [sRes, cRes] = await Promise.all([
				api.get<any>(`/admin/ads/ad-sets/${setId}`).catch(() => null),
				api.get<any>(`/admin/ads/creatives?ad_set_id=${setId}`).catch(() => null)
			]);

			const sData = sRes?.data || sRes;
			if (sData) adSet = sData;

			const cData = cRes?.data || cRes;
			const list = cData?.ads || (Array.isArray(cData) ? cData : []);
			if (Array.isArray(list)) creatives = list;
		} catch (err: any) {
			toast.error(isBn ? 'অ্যাড সেট লোড করা যায়নি' : 'Failed to load ad set');
		} finally {
			loading = false;
		}
	});

	async function toggleSetStatus() {
		if (!adSet) return;
		const next = adSet.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/ad-sets/${setId}/status`, { status: next });
			adSet.status = next;
			toast.success(isBn ? `অ্যাড সেট ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Ad Set ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}

	async function toggleCreativeStatus(a: any) {
		const next = a.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/creatives/${a.id}/status`, { status: next });
			a.status = next;
			toast.success(isBn ? `বিজ্ঞাপন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Creative ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}
</script>

<svelte:head>
	<title>{adSet?.name || 'Ad Set Details'} — KAZI Admin</title>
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
						{adSet?.name || (isBn ? 'অ্যাড সেট বিবরণ' : 'Ad Set Overview')}
					</h1>
					{#if adSet}
						<Badge class="text-[10px] font-black uppercase {adSet.status === 'active' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-700'}">
							{adSet.status}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{isBn ? 'লেভেল ২ অ্যাড সেট অডিয়েন্স টার্গেটিং, বাজেট ও ক্রিয়েটিভ তালিকা' : 'Level 2 Ad Set targeting, budget & creatives'}
				</p>
			</div>
		</div>

		{#if adSet}
			<div class="flex items-center gap-2.5">
				<Button
					variant="outline"
					size="sm"
					onclick={toggleSetStatus}
					class="rounded-xl text-xs font-bold cursor-pointer gap-1.5"
				>
					{#if adSet.status === 'active'}
						<Pause class="w-3.5 h-3.5 text-slate-600" />
						{isBn ? 'পজ করুন' : 'Pause'}
					{:else}
						<Play class="w-3.5 h-3.5 text-emerald-600 fill-emerald-600" />
						{isBn ? 'চালু করুন' : 'Resume'}
					{/if}
				</Button>

				<a
					href="/admin/ads/ad-sets/{setId}/edit"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Pencil class="w-3.5 h-3.5" />
					{isBn ? 'অ্যাড সেট এডিট' : 'Edit Ad Set'}
				</a>

				<a
					href="/admin/ads/creatives/create?campaign_id={adSet.campaign_id}&ad_set_id={setId}"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-slate-900 hover:bg-slate-800 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Plus class="w-3.5 h-3.5" />
					{isBn ? '+ নতুন ক্রিয়েটিভ (Ad)' : '+ Add Creative'}
				</a>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 text-center text-slate-400 font-medium">
			{isBn ? 'লোড হচ্ছে...' : 'Loading ad set...'}
		</div>
	{:else if adSet}
		<!-- 4 KPI Cards -->
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'খরচ (Spent)' : 'Spent'}</div>
					<div class="text-2xl font-black text-emerald-600 mt-1 font-mono">{formatPrice((adSet.spent || 0) / 100)}</div>
					<div class="text-[11px] text-slate-400 mt-0.5">{isBn ? 'বাজেট' : 'Budget'}: {formatPrice((adSet.budget || 0) / 100)}</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'ভিউ (Impressions)' : 'Impressions'}</div>
					<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(adSet.impressions || 0)}</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'ক্লিক (Clicks)' : 'Clicks'}</div>
					<div class="text-2xl font-black text-amber-600 mt-1 font-mono">{formatNumber(adSet.clicks || 0)}</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
				<CardContent class="p-4">
					<div class="text-[11px] font-bold text-slate-500 uppercase tracking-wider">{isBn ? 'কনভার্সন' : 'Conversions'}</div>
					<div class="text-2xl font-black text-purple-600 mt-1 font-mono">{formatNumber(adSet.conversions || 0)}</div>
				</CardContent>
			</Card>
		</div>

		<!-- Targeting Info -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5">
			<div class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-xs">
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'মূল ক্যাম্পেইন' : 'Parent Campaign'}</span>
					<a href="/admin/ads/campaigns/{adSet.campaign_id}" class="font-bold text-indigo-600 hover:underline text-sm mt-0.5 block">
						{adSet.campaign_name || 'View Campaign'}
					</a>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'অডিয়েন্স ও বিড' : 'Audience & Bid'}</span>
					<span class="font-bold text-slate-800 text-sm mt-0.5 block uppercase font-mono">
						{adSet.audience_type} / {adSet.bid_model} @ {formatPrice((adSet.bid_amount || 0) / 100)}
					</span>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'প্লেসমেন্ট' : 'Placements'}</span>
					<span class="font-semibold text-slate-700 text-xs mt-0.5 block">
						{Array.isArray(adSet.placements) ? adSet.placements.join(', ') : 'All placements'}
					</span>
				</div>
				<div>
					<span class="text-slate-400 font-semibold block">{isBn ? 'মার্চেন্ট' : 'Merchant'}</span>
					<span class="font-bold text-slate-800 text-sm mt-0.5 block">{adSet.merchant_name || 'KAZI SuperApp'}</span>
				</div>
			</div>
		</Card>

		<!-- Creatives Table -->
		<div class="bg-white rounded-3xl border border-slate-200/80 shadow-xs overflow-hidden">
			<div class="flex items-center justify-between border-b border-slate-100 px-6 py-4">
				<div class="flex items-center gap-2">
					<Layers class="w-4 h-4 text-indigo-600" />
					<h2 class="text-sm font-black text-slate-900">{isBn ? 'এই সেটের বিজ্ঞাপন ও ক্রিয়েটিভ সমূহ' : 'Creatives in this Ad Set'}</h2>
					<Badge variant="outline" class="text-[10px]">{formatNumber(creatives.length)}</Badge>
				</div>
				<a
					href="/admin/ads/creatives/create?campaign_id={adSet.campaign_id}&ad_set_id={setId}"
					class="text-xs font-bold text-indigo-600 hover:text-indigo-700 flex items-center gap-1"
				>
					<Plus class="w-3.5 h-3.5" />
					{isBn ? 'বিজ্ঞাপন যোগ করুন' : 'Add Creative'}
				</a>
			</div>

			<div class="p-6">
				{#if creatives.length === 0}
					<div class="py-12 text-center text-slate-400">
						<p class="text-xs font-medium">{isBn ? 'কোনো বিজ্ঞাপন ক্রিয়েটিভ নেই' : 'No creatives found in this ad set'}</p>
						<a
							href="/admin/ads/creatives/create?campaign_id={adSet.campaign_id}&ad_set_id={setId}"
							class="inline-flex items-center gap-1.5 mt-3 px-4 py-2 bg-indigo-600 text-white rounded-xl text-xs font-bold"
						>
							<Plus class="w-3.5 h-3.5" />
							{isBn ? 'প্রথম বিজ্ঞাপন তৈরি করুন' : 'Create Creative'}
						</a>
					</div>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-left border-collapse text-xs">
							<thead>
								<tr class="border-b border-slate-100 text-slate-400 font-bold uppercase text-[10px] tracking-wider">
									<th class="py-2.5 px-3">{isBn ? 'স্ট্যাটাস' : 'Status'}</th>
									<th class="py-2.5 px-3">{isBn ? 'ক্রিয়েটিভ' : 'Creative'}</th>
									<th class="py-2.5 px-3">{isBn ? 'ফরম্যাট' : 'Format'}</th>
									<th class="py-2.5 px-3">{isBn ? 'হেডলাইন' : 'Headline'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'ক্লিক' : 'Clicks'}</th>
									<th class="py-2.5 px-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100">
								{#each creatives as a}
									<tr class="hover:bg-slate-50/70 transition-colors">
										<td class="py-3 px-3">
											<button
												type="button"
												onclick={() => toggleCreativeStatus(a)}
												class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold cursor-pointer {a.status === 'active' ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-600'}"
											>
												{#if a.status === 'active'}
													<Play class="w-2.5 h-2.5 fill-emerald-600 text-emerald-600" />
												{:else}
													<Pause class="w-2.5 h-2.5 text-slate-500" />
												{/if}
												<span>{a.status}</span>
											</button>
										</td>
										<td class="py-3 px-3 font-bold text-slate-900">
											<a href="/admin/ads/creatives/{a.id}" class="hover:text-indigo-600">
												{a.name}
											</a>
										</td>
										<td class="py-3 px-3 uppercase font-mono text-[10px]">{a.format}</td>
										<td class="py-3 px-3 text-slate-600 truncate max-w-[200px]">{a.headline || '—'}</td>
										<td class="py-3 px-3 text-right font-mono">{formatNumber(a.impressions)}</td>
										<td class="py-3 px-3 text-right font-mono">{formatNumber(a.clicks)}</td>
										<td class="py-3 px-3 text-right">
											<a
												href="/admin/ads/creatives/{a.id}/edit"
												class="p-1 rounded-lg text-slate-400 hover:text-indigo-600 hover:bg-slate-100"
											>
												<Pencil class="w-3.5 h-3.5" />
											</a>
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
