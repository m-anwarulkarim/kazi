<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Video, Users, ShoppingBasket, CheckCircle2, XCircle, Sparkles } from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	let isBn = $derived(i18n.isBangla);
	let tab = $state<'ugc' | 'creators' | 'market'>('ugc');
	let searchQuery = $state('');
	let ugcList = $state<any[]>([]);
	let creators = $state<any[]>([]);
	let marketOrders = $state<any[]>([]);
	let loading = $state(true);

	const q = $derived(searchQuery.trim().toLowerCase());
	const filteredUgc = $derived(ugcList.filter(i => q === '' || (i.title ?? '').toLowerCase().includes(q) || (i.user_name ?? '').toLowerCase().includes(q) || (i.video_url ?? '').toLowerCase().includes(q) || (i.status ?? '').toLowerCase().includes(q)));
	const filteredCreators = $derived(creators.filter(c => q === '' || (c.name ?? '').toLowerCase().includes(q) || (c.slug ?? '').toLowerCase().includes(q)));
	const filteredMarket = $derived(marketOrders.filter(o => q === '' || (o.market_name ?? '').toLowerCase().includes(q) || (o.customer_name ?? '').toLowerCase().includes(q) || (o.shopper_name ?? '').toLowerCase().includes(q) || (o.delivery_slot ?? '').toLowerCase().includes(q) || (o.status ?? '').toLowerCase().includes(q)));
	const activeList = $derived(tab === 'ugc' ? filteredUgc : tab === 'creators' ? filteredCreators : filteredMarket);
	const totalList = $derived(tab === 'ugc' ? ugcList : tab === 'creators' ? creators : marketOrders);

	onMount(loadAll);

	async function loadAll() {
		loading = true;
		try {
			const [uRes, cRes, mRes] = await Promise.all([
				api.get<{ submissions: any[] }>('/admin/ugc'),
				api.get<{ creators: any[] }>('/admin/creators'),
				api.get<{ orders: any[] }>('/admin/fresh-market')
			]);
			if (uRes.success && uRes.data?.submissions) ugcList = uRes.data.submissions;
			if (cRes.success && cRes.data?.creators) creators = cRes.data.creators;
			if (mRes.success && mRes.data?.orders) marketOrders = mRes.data.orders;
		} finally {
			loading = false;
		}
	}

	async function reviewUGC(id: string, status: 'approved' | 'rejected') {
		const res = await api.put(`/admin/ugc/${id}/review`, {
			status,
			reward_points: status === 'approved' ? 150 : 0,
			publish_reel: status === 'approved'
		});
		if (res.success) {
			toast.success(status === 'approved' ? (t('ui_approved_150_pts_credited')) : 'Rejected');
			await loadAll();
		}
	}

	async function toggleCreator(cr: any) {
		await api.patch(`/admin/creators/${cr.id}/status`, { is_active: !cr.is_active });
		toast.success(t('ui_creator_status_updated'));
		await loadAll();
	}
</script>

<svelte:head>
	<title>{t('ui_reels_creators_wet_market_kazi_admin')}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
		<div>
			<h1 class="text-xl font-black text-slate-900">{t('ui_reels_creators_wet_market_oversight')}</h1>
			<p class="text-xs text-slate-500">{t('ui_moderate_ugc_submissions_manage_creator_st')}</p>
		</div>
		<div class="inline-flex rounded-xl bg-slate-100 p-1">
			<button type="button" onclick={() => (tab = 'ugc')} class="rounded-lg px-3.5 py-1.5 text-xs font-bold {tab === 'ugc' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-600'}">
				<Video class="mr-1 inline h-3.5 w-3.5" /> UGC ({ugcList.length})
			</button>
			<button type="button" onclick={() => (tab = 'creators')} class="rounded-lg px-3.5 py-1.5 text-xs font-bold {tab === 'creators' ? 'bg-white text-indigo-600 shadow-xs' : 'text-slate-600'}">
				<Sparkles class="mr-1 inline h-3.5 w-3.5" /> Creators ({creators.length})
			</button>
			<button type="button" onclick={() => (tab = 'market')} class="rounded-lg px-3.5 py-1.5 text-xs font-bold {tab === 'market' ? 'bg-white text-emerald-600 shadow-xs' : 'text-slate-600'}">
				<ShoppingBasket class="mr-1 inline h-3.5 w-3.5" /> Wet-Market ({marketOrders.length})
			</button>
		</div>
	</div>

	<SearchToolbar bind:value={searchQuery} placeholder="Search reels, creators, orders..." resultCount={activeList.length} totalCount={totalList.length} />

	{#if loading}
		<div class="h-40 animate-pulse rounded-2xl bg-slate-200"></div>
	{:else if tab === 'ugc'}
		<div class="space-y-3">
			{#each filteredUgc as item (item.id)}
				<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
					<div>
						<div class="flex items-center gap-2">
							<h3 class="text-sm font-extrabold text-slate-900">{item.title}</h3>
							<Badge class={item.status === 'approved' ? 'bg-emerald-100 text-emerald-800' : item.status === 'rejected' ? 'bg-rose-100 text-rose-800' : 'bg-amber-100 text-amber-800'}>
								{item.status}
							</Badge>
						</div>
						<p class="mt-0.5 text-xs text-slate-500">By {item.user_name} • {item.video_url}</p>
					</div>
					{#if item.status === 'pending'}
						<div class="flex gap-2">
							<Button size="sm" class="bg-emerald-600 text-white hover:bg-emerald-500" onclick={() => reviewUGC(item.id, 'approved')}>
								<CheckCircle2 class="mr-1 h-3.5 w-3.5" /> Approve (+150 pts)
							</Button>
							<Button size="sm" variant="outline" class="text-rose-600" onclick={() => reviewUGC(item.id, 'rejected')}>
								<XCircle class="mr-1 h-3.5 w-3.5" /> Reject
							</Button>
						</div>
					{/if}
				</div>
			{:else}
				<div class="rounded-2xl border border-slate-200 bg-white p-8 flex flex-col items-center gap-2 text-center text-xs text-slate-400">
					<p>{searchQuery.trim() ? 'No UGC submissions match your search.' : 'No UGC submissions yet.'}</p>
					{#if searchQuery.trim()}
						<Button size="sm" variant="outline" class="rounded-xl text-xs" onclick={() => (searchQuery = '')}>Clear search</Button>
					{/if}
				</div>
			{/each}
		</div>
	{:else if tab === 'creators'}
		{#if filteredCreators.length === 0}
			<div class="rounded-2xl border border-slate-200 bg-white p-8 flex flex-col items-center gap-2 text-center text-xs text-slate-400">
				<p>{searchQuery.trim() ? 'No creators match your search.' : 'No creators yet.'}</p>
				{#if searchQuery.trim()}
					<Button size="sm" variant="outline" class="rounded-xl text-xs" onclick={() => (searchQuery = '')}>Clear search</Button>
				{/if}
			</div>
		{:else}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each filteredCreators as cr (cr.id)}
				<div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
					<div class="flex items-center justify-between">
						<div>
							<h3 class="font-extrabold text-slate-900">{cr.name}</h3>
							<p class="text-xs text-slate-500">@{cr.slug} • {cr.commission_rate}% comm.</p>
						</div>
						<Badge class={cr.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'}>{cr.is_active ? 'Active' : 'Paused'}</Badge>
					</div>
					<div class="mt-3 flex items-center justify-between text-xs text-slate-600">
						<span><Users class="mr-1 inline h-3.5 w-3.5" /> {formatNumber(cr.follower_count)}</span>
						<span class="font-bold text-emerald-700">{formatPrice(Math.round((cr.total_earned || 0) / 100))}</span>
					</div>
					<Button size="sm" variant="outline" class="mt-3 w-full text-xs" onclick={() => toggleCreator(cr)}>
						{cr.is_active ? 'Pause Storefront' : 'Activate Storefront'}
					</Button>
				</div>
			{/each}
		</div>
		{/if}
	{:else}
		<div class="space-y-3">
			{#each filteredMarket as ord (ord.id)}
				<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-4 shadow-xs">
					<div>
						<div class="flex items-center gap-2">
							<h3 class="text-sm font-extrabold text-slate-900">{ord.market_name}</h3>
							<Badge>{ord.status}</Badge>
						</div>
						<p class="mt-0.5 text-xs text-slate-500">Customer: {ord.customer_name} {ord.shopper_name ? `• Shopper: ${ord.shopper_name}` : ''} • Slot: {ord.delivery_slot}</p>
					</div>
					<div class="text-right text-xs">
						<p class="text-slate-500">Est: {formatPrice(Math.round((ord.estimated_total || 0) / 100))}</p>
						<p class="font-black text-emerald-700">Actual: {formatPrice(Math.round((ord.actual_total || 0) / 100))}</p>
					</div>
				</div>
			{:else}
				<div class="rounded-2xl border border-slate-200 bg-white p-8 flex flex-col items-center gap-2 text-center text-xs text-slate-400">
					<p>{searchQuery.trim() ? 'No wet-market orders match your search.' : 'No wet-market orders yet.'}</p>
					{#if searchQuery.trim()}
						<Button size="sm" variant="outline" class="rounded-xl text-xs" onclick={() => (searchQuery = '')}>Clear search</Button>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
