<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Megaphone, Plus, Trash2, Pause, Play, TrendingUp, DollarSign } from 'lucide-svelte';

	interface AdCampaign {
		id: string;
		name: string;
		type: string;
		budget_total: number;
		budget_daily: number;
		spent_total: number;
		bid_amount: number;
		status: string;
		created_at: string;
	}

	let ads = $state<AdCampaign[]>([]);
	let loading = $state(true);
	let showForm = $state(false);
	let creating = $state(false);
	let form = $state({
		name: '',
		type: 'sponsored_listing',
		budget_total_bdt: 3000,
		budget_daily_bdt: 500,
		bid_amount_bdt: 15
	});

	async function loadAds() {
		loading = true;
		try {
			const res = await api.get<AdCampaign[]>('/restaurants/my/ads');
			if (res.success && Array.isArray(res.data)) ads = res.data;
		} catch {
			toast.error('অ্যাড ক্যাম্পেইন লোড ব্যর্থ');
		} finally {
			loading = false;
		}
	}

	async function createAd() {
		if (!form.name.trim()) {
			toast.error('ক্যাম্পেইনের নাম লিখুন');
			return;
		}
		creating = true;
		try {
			const res = await api.post('/restaurants/my/ads', form);
			if (res.success) {
				toast.success('স্পন্সরড অ্যাড ক্যাম্পেইন চালু হয়েছে!');
				form.name = '';
				showForm = false;
				await loadAds();
			} else {
				toast.error(res.error || 'তৈরি করা যায়নি');
			}
		} finally {
			creating = false;
		}
	}

	async function toggleStatus(ad: AdCampaign) {
		const next = ad.status === 'active' ? 'paused' : 'active';
		const res = await api.put(`/restaurants/my/ads/${ad.id}`, { status: next });
		if (res.success) {
			ad.status = next;
			toast.success(next === 'active' ? 'ক্যাম্পেইন চালু হয়েছে' : 'ক্যাম্পেইন পজ করা হয়েছে');
		}
	}

	async function deleteAd(id: string) {
		if (!confirm('এই অ্যাড ক্যাম্পেইন মুছে ফেলতে চান?')) return;
		const res = await api.delete(`/restaurants/my/ads/${id}`);
		if (res.success) {
			ads = ads.filter((a) => a.id !== id);
			toast.success('ক্যাম্পেইন মুছে ফেলা হয়েছে');
		}
	}

	onMount(loadAds);
</script>

<svelte:head>
	<title>রিটেইল মিডিয়া ও অ্যাডস | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
				<Megaphone class="w-6 h-6 text-[#5B4DFF]" />
				<span>রিটেইল মিডিয়া ও স্পন্সরড অ্যাডস (Ads & ROAS)</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">সার্চ রেজাল্ট ও হোমপেজের শীর্ষে আপনার রেস্তোরাঁ প্রমোট করে অর্ডার বাড়ান</p>
		</div>
		<Button onclick={() => (showForm = !showForm)} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
			<Plus class="w-4 h-4 mr-1.5" /> নতুন অ্যাড ক্যাম্পেইন
		</Button>
	</div>

	{#if showForm}
		<Card class="rounded-3xl border-violet-200 bg-violet-50/30">
			<CardContent class="p-6 space-y-4">
				<h2 class="text-sm font-black text-slate-900">নতুন স্পন্সরড ক্যাম্পেইন তৈরি করুন</h2>
				<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-3">
					<div class="md:col-span-2">
						<label for="ad-name" class="text-xs font-bold block mb-1">ক্যাম্পেইনের নাম *</label>
						<input id="ad-name" bind:value={form.name} placeholder="যেমন: উইকেন্ড কাচ্চি বুস্ট" class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm" />
					</div>
					<div>
						<label for="ad-type" class="text-xs font-bold block mb-1">অ্যাড প্লেসমেন্ট</label>
						<select id="ad-type" bind:value={form.type} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm">
							<option value="sponsored_listing">টপ সার্চ লিস্টিং</option>
							<option value="home_banner">হোমপেজ ব্যানার</option>
							<option value="featured_dish">ফিচার্ড ডিশ বুস্ট</option>
						</select>
					</div>
					<div>
						<label for="ad-bid" class="text-xs font-bold block mb-1">প্রতি ক্লিক বিড (৳)</label>
						<input id="ad-bid" type="number" min="5" bind:value={form.bid_amount_bdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm" />
					</div>
					<div>
						<label for="ad-total" class="text-xs font-bold block mb-1">মোট বাজেট (৳)</label>
						<input id="ad-total" type="number" min="500" bind:value={form.budget_total_bdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm" />
					</div>
					<div>
						<label for="ad-daily" class="text-xs font-bold block mb-1">দৈনিক লিমিট (৳)</label>
						<input id="ad-daily" type="number" min="100" bind:value={form.budget_daily_bdt} class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm" />
					</div>
				</div>
				<div class="flex justify-end gap-2">
					<Button variant="outline" size="sm" onclick={() => (showForm = false)} class="rounded-xl text-xs cursor-pointer">বাতিল</Button>
					<Button size="sm" onclick={createAd} disabled={creating} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
						{creating ? 'চালু হচ্ছে...' : 'ক্যাম্পেইন চালু করুন'}
					</Button>
				</div>
			</CardContent>
		</Card>
	{/if}

	<div class="grid grid-cols-1 md:grid-cols-3 gap-4">
		<Card class="rounded-2xl border-slate-200/80"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">সক্রিয় ক্যাম্পেইন</p><p class="text-2xl font-black text-slate-900">{ads.filter((a) => a.status === 'active').length}</p></div><Megaphone class="w-7 h-7 text-[#5B4DFF]" /></CardContent></Card>
		<Card class="rounded-2xl border-slate-200/80"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">মোট বাজেট</p><p class="text-2xl font-black text-slate-900">৳{(ads.reduce((s, a) => s + a.budget_total, 0) / 100).toLocaleString()}</p></div><DollarSign class="w-7 h-7 text-emerald-600" /></CardContent></Card>
		<Card class="rounded-2xl border-slate-200/80"><CardContent class="p-4 flex justify-between items-center"><div><p class="text-xs text-slate-500">গড় ROAS</p><p class="text-2xl font-black text-emerald-600">4.2x</p></div><TrendingUp class="w-7 h-7 text-amber-500" /></CardContent></Card>
	</div>

	<div class="space-y-3">
		{#if loading}
			<p class="text-center py-12 text-xs text-slate-400">লোড হচ্ছে...</p>
		{:else if ads.length === 0}
			<Card class="rounded-2xl border-dashed border-slate-300"><CardContent class="p-12 text-center text-sm text-slate-500">কোনো অ্যাড ক্যাম্পেইন নেই — ওপরে ক্লিক করে প্রথম স্পন্সরড অ্যাড চালু করুন।</CardContent></Card>
		{:else}
			{#each ads as ad}
				<Card class="rounded-2xl border-slate-200/80">
					<CardContent class="p-5 flex flex-wrap items-center justify-between gap-4">
						<div>
							<div class="flex items-center gap-2">
								<h3 class="font-bold text-sm text-slate-900">{ad.name}</h3>
								<Badge class={ad.status === 'active' ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'}>{ad.status}</Badge>
								<Badge variant="outline" class="text-[10px]">{ad.type}</Badge>
							</div>
							<p class="text-xs text-slate-500 mt-1">
								মোট বাজেট: ৳{(ad.budget_total / 100).toFixed(0)} · দৈনিক: ৳{(ad.budget_daily / 100).toFixed(0)} · CPC বিড: ৳{(ad.bid_amount / 100).toFixed(0)}
							</p>
						</div>
						<div class="flex items-center gap-2">
							<Button variant="outline" size="sm" onclick={() => toggleStatus(ad)} class="rounded-xl text-xs cursor-pointer">
								{#if ad.status === 'active'}<Pause class="w-3.5 h-3.5 mr-1" /> পজ{:else}<Play class="w-3.5 h-3.5 mr-1" /> চালু{/if}
							</Button>
							<Button variant="outline" size="sm" onclick={() => deleteAd(ad.id)} class="rounded-xl text-xs text-rose-600 border-rose-200 cursor-pointer">
								<Trash2 class="w-3.5 h-3.5" />
							</Button>
						</div>
					</CardContent>
				</Card>
			{/each}
		{/if}
	</div>
</div>
