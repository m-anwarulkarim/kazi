<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Smartphone,
		ExternalLink,
		Pencil,
		Play,
		Pause,
		Store,
		Eye,
		MousePointerClick,
		ShoppingBag,
		Sparkles
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let creativeId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let ad = $state<any>(null);

	onMount(async () => {
		try {
			const res = await api.get<any>(`/admin/ads/creatives/${creativeId}`);
			const data = res?.data || res;
			if (data) ad = data;
		} catch (err: any) {
			toast.error(isBn ? 'বিজ্ঞাপন লোড করা যায়নি' : 'Failed to load ad creative');
		} finally {
			loading = false;
		}
	});

	async function toggleStatus() {
		if (!ad) return;
		const next = ad.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/admin/ads/creatives/${creativeId}/status`, { status: next });
			ad.status = next;
			toast.success(isBn ? `বিজ্ঞাপন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Creative ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Error updating status');
		}
	}
</script>

<svelte:head>
	<title>{ad?.name || 'Creative Details'} — KAZI Admin</title>
</svelte:head>

<div class="max-w-6xl mx-auto space-y-6 pb-20">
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
						{ad?.name || (isBn ? 'বিজ্ঞাপন ক্রিয়েটিভ প্রিভিউ' : 'Creative Preview & Stats')}
					</h1>
					{#if ad}
						<Badge class="text-[10px] font-black uppercase {ad.status === 'active' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-700'}">
							{ad.status}
						</Badge>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{isBn ? 'লেভেল ৩ ক্রিয়েটিভ ডিজাইন, টেক্সট, মিডিয়া ও লাইভ ফোন সিমুলেটর প্রিভিউ' : 'Level 3 Creative visual media, live mobile mockup & metrics'}
				</p>
			</div>
		</div>

		{#if ad}
			<div class="flex items-center gap-2.5">
				<Button
					variant="outline"
					size="sm"
					onclick={toggleStatus}
					class="rounded-xl text-xs font-bold cursor-pointer gap-1.5"
				>
					{#if ad.status === 'active'}
						<Pause class="w-3.5 h-3.5 text-slate-600" />
						{isBn ? 'পজ করুন' : 'Pause'}
					{:else}
						<Play class="w-3.5 h-3.5 text-emerald-600 fill-emerald-600" />
						{isBn ? 'চালু করুন' : 'Resume'}
					{/if}
				</Button>

				<a
					href="/admin/ads/creatives/{creativeId}/edit"
					class="inline-flex items-center gap-1.5 px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold rounded-xl shadow-xs transition-colors"
				>
					<Pencil class="w-3.5 h-3.5" />
					{isBn ? 'ক্রিয়েটিভ এডিট' : 'Edit Creative'}
				</a>
			</div>
		{/if}
	</div>

	{#if loading}
		<div class="py-16 text-center text-slate-400 font-medium">
			{isBn ? 'লোড হচ্ছে...' : 'Loading creative...'}
		</div>
	{:else if ad}
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
			<!-- Left Area: Metrics and Parents (7 cols) -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Metrics Grid -->
				<div class="grid grid-cols-3 gap-3.5">
					<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
						<CardContent class="p-4">
							<div class="text-[11px] font-bold text-slate-500 uppercase">{isBn ? 'ইমপ্রেশন' : 'Impressions'}</div>
							<div class="text-2xl font-black text-slate-900 mt-1 font-mono">{formatNumber(ad.impressions || 0)}</div>
						</CardContent>
					</Card>
					<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
						<CardContent class="p-4">
							<div class="text-[11px] font-bold text-slate-500 uppercase">{isBn ? 'ক্লিক ও CTR' : 'Clicks & CTR'}</div>
							<div class="text-2xl font-black text-amber-600 mt-1 font-mono">{formatNumber(ad.clicks || 0)}</div>
							<div class="text-[11px] text-amber-600 font-bold mt-0.5">CTR: {(ad.ctr_pct || 0).toFixed(2)}%</div>
						</CardContent>
					</Card>
					<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
						<CardContent class="p-4">
							<div class="text-[11px] font-bold text-slate-500 uppercase">{isBn ? 'কনভার্সন' : 'Orders'}</div>
							<div class="text-2xl font-black text-purple-600 mt-1 font-mono">{formatNumber(ad.conversions || 0)}</div>
						</CardContent>
					</Card>
				</div>

				<!-- Hierarchy Card -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-4">
					<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{isBn ? 'হায়ারার্কি ও প্লেসমেন্ট' : 'Ad Hierarchy & Parent Info'}</h3>
					<div class="space-y-3 text-xs">
						<div class="flex items-center justify-between pb-2 border-b border-slate-100">
							<span class="text-slate-500">{isBn ? 'মার্চেন্ট / ব্র্যান্ড' : 'Merchant'}</span>
							<span class="font-bold text-slate-900">{ad.merchant_name || 'KAZI SuperApp'}</span>
						</div>
						<div class="flex items-center justify-between pb-2 border-b border-slate-100">
							<span class="text-slate-500">{isBn ? 'মূল ক্যাম্পেইন' : 'Parent Campaign'}</span>
							<a href="/admin/ads/campaigns/{ad.campaign_id}" class="font-bold text-indigo-600 hover:underline">
								{ad.campaign_name || 'View Campaign'}
							</a>
						</div>
						<div class="flex items-center justify-between pb-2 border-b border-slate-100">
							<span class="text-slate-500">{isBn ? 'অ্যাড সেট' : 'Parent Ad Set'}</span>
							<a href="/admin/ads/ad-sets/{ad.ad_set_id}" class="font-bold text-indigo-600 hover:underline">
								{ad.ad_set_name || 'View Ad Set'}
							</a>
						</div>
						<div class="flex items-center justify-between pb-2 border-b border-slate-100">
							<span class="text-slate-500">{isBn ? 'ফরম্যাট' : 'Format'}</span>
							<span class="font-mono font-bold uppercase text-slate-700">{ad.format}</span>
						</div>
						<div class="flex items-center justify-between">
							<span class="text-slate-500">{isBn ? 'ডেসটিনেশন লিঙ্ক' : 'CTA Link'}</span>
							<span class="font-mono font-semibold text-slate-800">{ad.cta_link || '/food'}</span>
						</div>
					</div>
				</Card>
			</div>

			<!-- Right Area: Mobile Mockup Simulator (5 cols) -->
			<div class="lg:col-span-5 flex justify-center">
				<div class="w-[320px] rounded-[44px] bg-slate-900 p-3.5 shadow-2xl ring-1 ring-slate-800">
					<!-- Speaker notch -->
					<div class="w-24 h-4 bg-slate-800 rounded-full mx-auto mb-3"></div>

					<!-- Screen Area -->
					<div class="bg-white rounded-[32px] overflow-hidden min-h-[500px] flex flex-col justify-between p-4 border border-slate-100">
						<!-- App header mockup -->
						<div class="space-y-3">
							<div class="flex items-center justify-between border-b border-slate-100 pb-2">
								<div class="flex items-center gap-1.5">
									<div class="w-5 h-5 rounded-md bg-indigo-600 text-white flex items-center justify-center font-black text-[9px]">K</div>
									<span class="text-[11px] font-black text-slate-900 tracking-tight">KAZI</span>
								</div>
								<span class="text-[9px] font-extrabold uppercase px-1.5 py-0.5 rounded bg-amber-50 text-amber-700 border border-amber-200">
									SPONSORED
								</span>
							</div>

							<!-- Ad Card Preview -->
							<div class="rounded-2xl border border-indigo-100 bg-white overflow-hidden shadow-xs">
								{#if ad.media_url}
									<img src={ad.media_url} alt="" class="w-full h-40 object-cover" />
								{:else}
									<div class="w-full h-36 bg-gradient-to-br from-indigo-50 to-purple-50 flex items-center justify-center text-indigo-400 font-bold text-xs">
										{isBn ? 'কোনো ছবি নেই' : 'No Media Uploaded'}
									</div>
								{/if}

								<div class="p-3.5 space-y-1.5">
									<div class="text-xs font-bold text-slate-900 leading-snug">{ad.headline || 'Headline'}</div>
									<div class="text-[11px] text-slate-500 leading-relaxed">{ad.body || 'Body copy'}</div>
									<div class="pt-2">
										<button
											type="button"
											class="w-full py-2 rounded-xl bg-indigo-600 text-white text-[11px] font-bold shadow-xs text-center block"
										>
											{ad.cta_text || 'Order Now'}
										</button>
									</div>
								</div>
							</div>
						</div>

						<div class="text-center pt-4">
							<span class="text-[10px] text-slate-400 font-mono">Mobile App In-Feed Simulation</span>
						</div>
					</div>
				</div>
			</div>
		</div>
	{/if}
</div>
