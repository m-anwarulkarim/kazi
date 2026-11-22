<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Eye,
		MousePointerClick,
		ShoppingBag,
		TrendingUp,
		DollarSign,
		Calendar,
		Clock,
		Play,
		Pause,
		Edit3,
		CheckCircle2,
		AlertCircle
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let adId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let ad = $state<any>(null);
	let creative = $state<any>(null);

	onMount(async () => {
		try {
			const res = await api.get<any>(`/restaurants/my/ads/${adId}`);
			const data = res?.data || res;
			if (data) {
				ad = data.campaign || data;
				creative = data.creative || {};
			}
		} catch (err: any) {
			toast.error(isBn ? 'বিজ্ঞাপন লোড করা যায়নি' : 'Failed to load ad');
		} finally {
			loading = false;
		}
	});

	async function toggleStatus() {
		if (!ad) return;
		const next = ad.status === 'active' ? 'paused' : 'active';
		try {
			await api.put(`/restaurants/my/ads/${adId}`, { status: next });
			ad.status = next;
			toast.success(isBn ? `বিজ্ঞাপন ${next === 'active' ? 'সক্রিয়' : 'পজ'} করা হয়েছে` : `Ad ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to toggle status');
		}
	}
</script>

<svelte:head>
	<title>{isBn ? 'বিজ্ঞাপন পারফরম্যান্স ও বিশ্লেষণ' : 'Ad Performance Analytics'} — KAZI Merchant</title>
</svelte:head>

<div class="p-4 sm:p-6 lg:p-8 space-y-6 max-w-7xl mx-auto">
	<!-- Top Navigation -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a
				href="/merchant/ads"
				class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-2xl font-black text-slate-900 tracking-tight">
						{ad?.name || (isBn ? 'বিজ্ঞাপন বিবরণ' : 'Ad Details')}
					</h1>
					{#if ad}
						<span
							class="text-[10px] font-black uppercase px-2.5 py-0.5 rounded-full {ad.status === 'active'
								? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
								: 'bg-amber-50 text-amber-700 border border-amber-200'}"
						>
							{ad.status}
						</span>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-0.5">
					{isBn ? 'বিজ্ঞাপনের বিস্তারিত রিচ, ক্লিক, ব্যয় এবং কনভার্সন বিশ্লেষণ' : 'Detailed performance, reach, spend, and ROAS metrics'}
				</p>
			</div>
		</div>

		{#if ad}
			<div class="flex items-center gap-2.5">
				<Button
					variant="outline"
					size="sm"
					onclick={toggleStatus}
					class="rounded-xl font-bold cursor-pointer"
				>
					{#if ad.status === 'active'}
						<Pause class="w-3.5 h-3.5 mr-1.5 text-amber-600" />
						{isBn ? 'পজ করুন' : 'Pause'}
					{:else}
						<Play class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
						{isBn ? 'চালু করুন' : 'Resume'}
					{/if}
				</Button>

				<Button
					size="sm"
					onclick={() => goto(`/merchant/ads/${adId}/edit`)}
					class="rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white font-bold cursor-pointer shadow-sm shadow-indigo-500/20"
				>
					<Edit3 class="w-3.5 h-3.5 mr-1.5" />
					{isBn ? 'এডিট করুন' : 'Edit Ad'}
				</Button>
			</div>
		{/if}
	</div>

	{#if loading}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-12 text-center text-slate-400">
			<div class="w-8 h-8 border-3 border-indigo-600 border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			{isBn ? 'বিজ্ঞাপন লোড হচ্ছে...' : 'Loading ad details...'}
		</Card>
	{:else if !ad}
		<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-12 text-center text-slate-400">
			{isBn ? 'কোনো বিজ্ঞাপন পাওয়া যায়নি' : 'Ad not found'}
		</Card>
	{:else}
		<!-- 4 KPI Summary Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5 space-y-1">
				<div class="flex items-center justify-between text-slate-500 text-xs font-semibold">
					<span>{isBn ? 'মোট ইমপ্রেশন (দেখা)' : 'Total Impressions'}</span>
					<div class="p-1.5 rounded-lg bg-blue-50 text-blue-600"><Eye class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-slate-900 tracking-tight">
					{formatNumber(ad.impressions || 0)}
				</div>
				<p class="text-[11px] text-slate-400">{isBn ? 'কাস্টমারদের স্ক্রিনে দেখানো হয়েছে' : 'Shown to customers'}</p>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5 space-y-1">
				<div class="flex items-center justify-between text-slate-500 text-xs font-semibold">
					<span>{isBn ? 'মোট ক্লিক (Clicks)' : 'Total Clicks'}</span>
					<div class="p-1.5 rounded-lg bg-purple-50 text-purple-600"><MousePointerClick class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-slate-900 tracking-tight">
					{formatNumber(ad.clicks || 0)}
				</div>
				<div class="flex items-center gap-1 text-[11px] font-bold text-indigo-600">
					<span>CTR:</span>
					<span>{ad.impressions > 0 ? ((ad.clicks / ad.impressions) * 100).toFixed(1) : '0.0'}%</span>
				</div>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5 space-y-1">
				<div class="flex items-center justify-between text-slate-500 text-xs font-semibold">
					<span>{isBn ? 'অর্ডার কনভার্সন' : 'Conversions / Orders'}</span>
					<div class="p-1.5 rounded-lg bg-emerald-50 text-emerald-600"><ShoppingBag class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-slate-900 tracking-tight">
					{formatNumber(ad.conversions || 0)}
				</div>
				<p class="text-[11px] text-slate-400">{isBn ? 'সরাসরি বিজ্ঞাপন থেকে আসা অর্ডার' : 'Direct orders placed'}</p>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white p-5 space-y-1">
				<div class="flex items-center justify-between text-slate-500 text-xs font-semibold">
					<span>{isBn ? 'মোট ব্যয় (Spend)' : 'Total Spent'}</span>
					<div class="p-1.5 rounded-lg bg-amber-50 text-amber-600"><DollarSign class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-slate-900 tracking-tight">
					৳{formatNumber((ad.spent_total || 0) / 100)}
				</div>
				<p class="text-[11px] text-slate-400">
					{isBn ? 'বাজেট:' : 'Budget:'} ৳{formatNumber((ad.budget_total || 0) / 100)}
				</p>
			</Card>
		</div>

		<!-- Main Breakdown & Creative Preview Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Left Column: Settings & Schedule -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Campaign Configuration Details -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-4">
					<h3 class="text-base font-extrabold text-slate-900 border-b border-slate-100 pb-3">
						{isBn ? 'ক্যাম্পেইন কনফিগারেশন' : 'Campaign Settings'}
					</h3>
					<div class="grid grid-cols-2 gap-4 text-xs">
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'প্লেসমেন্ট স্লট:' : 'Placement Slot:'}</span>
							<p class="font-bold text-slate-800 uppercase mt-0.5">{ad.type?.replace('_', ' ')}</p>
						</div>
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'মূল লক্ষ্য (Objective):' : 'Objective:'}</span>
							<p class="font-bold text-slate-800 uppercase mt-0.5">{ad.objective || 'Traffic'}</p>
						</div>
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'দৈনিক বাজেট:' : 'Daily Budget:'}</span>
							<p class="font-bold text-slate-800 mt-0.5">৳{formatNumber((ad.budget_daily || 0) / 100)}</p>
						</div>
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'সর্বোচ্চ বিড (CPC):' : 'Max Bid Amount:'}</span>
							<p class="font-bold text-slate-800 mt-0.5">৳{formatNumber((ad.bid_amount || 0) / 100)}</p>
						</div>
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'শুরুর সময়:' : 'Starts At:'}</span>
							<p class="font-bold text-slate-800 mt-0.5">{ad.starts_at ? new Date(ad.starts_at).toLocaleDateString() : 'Immediate'}</p>
						</div>
						<div>
							<span class="text-slate-400 font-medium">{isBn ? 'শেষের সময়:' : 'Ends At:'}</span>
							<p class="font-bold text-slate-800 mt-0.5">{ad.ends_at ? new Date(ad.ends_at).toLocaleDateString() : 'Continuous'}</p>
						</div>
					</div>
				</Card>

				<!-- Budget Utilization Meter -->
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-3">
					<div class="flex items-center justify-between text-sm">
						<span class="font-extrabold text-slate-900">{isBn ? 'বাজেট ব্যবহার (Budget Spent)' : 'Budget Utilization'}</span>
						<span class="text-xs font-bold text-indigo-600">
							{ad.budget_total > 0 ? (((ad.spent_total || 0) / ad.budget_total) * 100).toFixed(1) : 0}%
						</span>
					</div>
					<div class="w-full h-3 rounded-full bg-slate-100 overflow-hidden">
						<div
							class="h-full bg-gradient-to-r from-indigo-500 to-purple-600 rounded-full transition-all duration-500"
							style="width: {Math.min(100, ad.budget_total > 0 ? ((ad.spent_total || 0) / ad.budget_total) * 100 : 0)}%"
						></div>
					</div>
					<div class="flex items-center justify-between text-[11px] text-slate-400 font-mono">
						<span>৳{formatNumber((ad.spent_total || 0) / 100)} spent</span>
						<span>৳{formatNumber((ad.budget_total || 0) / 100)} total</span>
					</div>
				</Card>
			</div>

			<!-- Right Column: Live Creative Representation -->
			<div class="lg:col-span-5 space-y-4">
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 space-y-4">
					<h3 class="text-base font-extrabold text-slate-900 border-b border-slate-100 pb-3">
						{isBn ? 'লাইভ ক্রিয়েটিভ কার্ড' : 'Creative Preview'}
					</h3>

					<div class="rounded-2xl border border-slate-200 shadow-sm overflow-hidden bg-white">
						{#if creative?.media_url}
							<div class="relative h-44 bg-slate-100 overflow-hidden">
								<img
									src={creative.media_url}
									alt="Ad Preview"
									class="w-full h-full object-cover"
									onerror={(e) => {
										(e.currentTarget as HTMLImageElement).src = 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=600';
									}}
								/>
								<span class="absolute top-2 left-2 text-[9px] font-extrabold uppercase px-2 py-0.5 rounded bg-black/60 text-white backdrop-blur-xs">
									SPONSORED
								</span>
							</div>
						{:else}
							<div class="h-32 bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-white relative">
								<Megaphone class="w-8 h-8 opacity-40" />
								<span class="absolute top-2 left-2 text-[9px] font-extrabold uppercase px-2 py-0.5 rounded bg-black/40 text-white">
									SPONSORED
								</span>
							</div>
						{/if}

						<div class="p-4 space-y-2">
							<div class="font-extrabold text-base text-slate-900">
								{creative?.headline || ad.name}
							</div>
							{#if creative?.body}
								<p class="text-xs text-slate-600 leading-relaxed">
									{creative.body}
								</p>
							{/if}
							<div class="pt-2 flex items-center justify-between border-t border-slate-100">
								<span class="text-xs font-mono text-slate-400">
									Link: {creative?.cta_link || '/food'}
								</span>
								<span class="text-xs font-bold bg-indigo-600 text-white px-3 py-1.5 rounded-xl shadow-2xs">
									{creative?.cta_text || 'Order Now'}
								</span>
							</div>
						</div>
					</div>
				</Card>
			</div>
		</div>
	{/if}
</div>
