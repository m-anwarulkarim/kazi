<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { formatPrice, formatNumber, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Video,
		Users,
		ShoppingBasket,
		CheckCircle2,
		XCircle,
		Sparkles,
		Plus,
		Megaphone,
		Pin,
		Pencil,
		Trash2,
		ExternalLink,
		Sliders,
		Eye,
		ShoppingBag
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';
	import ReelsPolicyPanel, { type ReelsPolicySettings } from './_components/ReelsPolicyPanel.svelte';

	type TabKey = 'reels' | 'policy' | 'ugc' | 'creators' | 'market';
	let tab = $state<TabKey>('reels');
	let searchQuery = $state('');
	let reelFilter = $state<'all' | 'approved' | 'promoted' | 'requests'>('all');

	let reelsList = $state<any[]>([]);
	let policySettings = $state<ReelsPolicySettings>({
		public_feed_mode: 'approved_and_ads_only',
		require_admin_approval: true,
		store_fee_minor: 0,
		free_store_quota: 0
	});
	let ugcList = $state<any[]>([]);
	let creators = $state<any[]>([]);
	let marketOrders = $state<any[]>([]);
	let loading = $state(true);

	const q = $derived(searchQuery.trim().toLowerCase());

	const filteredReels = $derived.by(() => {
		let list = reelsList;
		if (reelFilter === 'approved') list = list.filter((r) => r.main_feed_approved);
		else if (reelFilter === 'promoted') list = list.filter((r) => r.is_promoted);
		else if (reelFilter === 'requests') list = list.filter((r) => r.promotion_requested);
		if (!q) return list;
		return list.filter(
			(r) =>
				(r.title ?? '').toLowerCase().includes(q) ||
				(r.merchant_name ?? '').toLowerCase().includes(q) ||
				(r.country_code ?? '').toLowerCase().includes(q) ||
				(r.status ?? '').toLowerCase().includes(q)
		);
	});
	const filteredUgc = $derived(
		ugcList.filter(
			(i) =>
				!q ||
				(i.title ?? '').toLowerCase().includes(q) ||
				(i.user_name ?? '').toLowerCase().includes(q) ||
				(i.status ?? '').toLowerCase().includes(q)
		)
	);
	const filteredCreators = $derived(
		creators.filter(
			(c) => !q || (c.name ?? '').toLowerCase().includes(q) || (c.slug ?? '').toLowerCase().includes(q)
		)
	);
	const filteredMarket = $derived(
		marketOrders.filter(
			(o) =>
				!q ||
				(o.market_name ?? '').toLowerCase().includes(q) ||
				(o.customer_name ?? '').toLowerCase().includes(q)
		)
	);

	const kpiApproved = $derived(reelsList.filter((r) => r.main_feed_approved).length);
	const kpiPromoted = $derived(reelsList.filter((r) => r.is_promoted).length);
	const kpiRequests = $derived(reelsList.filter((r) => r.promotion_requested).length);

	onMount(loadAll);

	async function loadAll() {
		loading = true;
		try {
			const [rRes, uRes, cRes, mRes] = await Promise.all([
				api.get<{ reels: any[]; settings?: ReelsPolicySettings }>('/admin/reels'),
				api.get<{ submissions: any[] }>('/admin/ugc'),
				api.get<{ creators: any[] }>('/admin/creators'),
				api.get<{ orders: any[] }>('/admin/fresh-market')
			]);
			if (rRes.success && rRes.data) {
				reelsList = Array.isArray(rRes.data.reels) ? rRes.data.reels : [];
				if (rRes.data.settings) policySettings = rRes.data.settings;
			}
			if (uRes.success && uRes.data?.submissions) ugcList = uRes.data.submissions;
			if (cRes.success && cRes.data?.creators) creators = cRes.data.creators;
			if (mRes.success && mRes.data?.orders) marketOrders = mRes.data.orders;
		} finally {
			loading = false;
		}
	}

	async function moderateReel(reel: any, patch: Record<string, unknown>, label: string) {
		try {
			const res = await api.patch(`/admin/reels/${reel.id}/moderation`, patch);
			if (res.success) {
				toast.success(label);
				await loadAll();
			} else {
				toast.error(res.error || res.message || 'Update failed');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Update failed'));
		}
	}

	async function deleteReel(reel: any) {
		if (!confirm(`Delete reel "${reel.title}"?`)) return;
		try {
			const res = await api.delete(`/admin/reels/${reel.id}`);
			if (res.success) {
				toast.success('Reel deleted.');
				reelsList = reelsList.filter((r) => r.id !== reel.id);
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Delete failed'));
		}
	}

	async function reviewUGC(id: string, status: 'approved' | 'rejected') {
		const res = await api.put(`/admin/ugc/${id}/review`, {
			status,
			reward_points: status === 'approved' ? 150 : 0,
			publish_reel: status === 'approved'
		});
		if (res.success) {
			toast.success(status === 'approved' ? t('ui_approved_150_pts_credited') : 'Rejected');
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
	<title>Reels & Video Ads Hub | KAZI Admin</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-5 pb-10">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-xs">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white">Reels & Video Ads Hub</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				Control public /reels feed policy, approve merchant reels, boost video ads, and oversee UGC & creators.
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<a href="/admin/reels/new">
				<Button size="sm" class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold gap-1.5 cursor-pointer">
					<Plus class="h-4 w-4" /> Create Reel / Ad
				</Button>
			</a>
			<a href="/reels" target="_blank" rel="noopener noreferrer">
				<Button size="sm" variant="outline" class="h-9 rounded-xl text-xs font-bold gap-1.5 cursor-pointer">
					<ExternalLink class="h-3.5 w-3.5" /> Live Feed
				</Button>
			</a>
		</div>
	</div>

	<!-- Tabs -->
	<div class="flex flex-wrap items-center gap-1.5 rounded-2xl bg-slate-100 dark:bg-slate-900/80 p-1.5 border border-slate-200/80 dark:border-slate-800">
		{#each [
			{ k: 'reels', label: `All Reels & Ads (${reelsList.length})`, icon: Video },
			{ k: 'policy', label: 'Feed & Fee Policy', icon: Sliders },
			{ k: 'ugc', label: `UGC (${ugcList.length})`, icon: Sparkles },
			{ k: 'creators', label: `Creators (${creators.length})`, icon: Users },
			{ k: 'market', label: `Wet-Market (${marketOrders.length})`, icon: ShoppingBasket }
		] as item}
			{@const Icon = item.icon}
			<button
				type="button"
				onclick={() => (tab = item.k as TabKey)}
				class="inline-flex items-center gap-1.5 rounded-xl px-3.5 py-2 text-xs font-bold transition cursor-pointer {tab === item.k
					? 'bg-white dark:bg-slate-800 text-[#5B4DFF] dark:text-violet-300 shadow-xs'
					: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
			>
				<Icon class="h-3.5 w-3.5" />
				<span>{item.label}</span>
			</button>
		{/each}
	</div>

	{#if tab === 'policy'}
		<ReelsPolicyPanel bind:settings={policySettings} />
	{:else}
		{#if tab === 'reels'}
			<!-- KPI Cards -->
			<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
				<button type="button" onclick={() => (reelFilter = 'all')} class="rounded-2xl border p-4 text-left transition cursor-pointer {reelFilter === 'all' ? 'border-[#5B4DFF] bg-[#5B4DFF]/5' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'}">
					<p class="text-[11px] font-bold text-slate-500">Total Reels</p>
					<p class="mt-1 text-2xl font-black text-slate-900 dark:text-white font-mono">{reelsList.length}</p>
				</button>
				<button type="button" onclick={() => (reelFilter = 'approved')} class="rounded-2xl border p-4 text-left transition cursor-pointer {reelFilter === 'approved' ? 'border-emerald-500 bg-emerald-500/5' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'}">
					<p class="text-[11px] font-bold text-slate-500">Main-Feed Live</p>
					<p class="mt-1 text-2xl font-black text-emerald-600 font-mono">{kpiApproved}</p>
				</button>
				<button type="button" onclick={() => (reelFilter = 'promoted')} class="rounded-2xl border p-4 text-left transition cursor-pointer {reelFilter === 'promoted' ? 'border-amber-500 bg-amber-500/5' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'}">
					<p class="text-[11px] font-bold text-slate-500">Promoted Ads</p>
					<p class="mt-1 text-2xl font-black text-amber-600 font-mono">{kpiPromoted}</p>
				</button>
				<button type="button" onclick={() => (reelFilter = 'requests')} class="rounded-2xl border p-4 text-left transition cursor-pointer {reelFilter === 'requests' ? 'border-rose-500 bg-rose-500/5' : 'border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900'}">
					<p class="text-[11px] font-bold text-slate-500">Promo Requests</p>
					<p class="mt-1 text-2xl font-black text-rose-600 font-mono">{kpiRequests}</p>
				</button>
			</div>
		{/if}

		<SearchToolbar bind:value={searchQuery} placeholder="Search reels, stores, country, creators..." resultCount={tab === 'reels' ? filteredReels.length : tab === 'ugc' ? filteredUgc.length : tab === 'creators' ? filteredCreators.length : filteredMarket.length} totalCount={tab === 'reels' ? reelsList.length : tab === 'ugc' ? ugcList.length : tab === 'creators' ? creators.length : marketOrders.length} />

		{#if loading}
			<div class="h-40 animate-pulse rounded-2xl bg-slate-200 dark:bg-slate-800"></div>
		{:else if tab === 'reels'}
			<div class="space-y-3">
				{#each filteredReels as r (r.id)}
					<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs">
						<div class="min-w-0 flex-1 space-y-1">
							<div class="flex flex-wrap items-center gap-1.5">
								<h3 class="text-sm font-extrabold text-slate-900 dark:text-white truncate">{r.title}</h3>
								<Badge class={r.status === 'published' ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-700'}>{r.status}</Badge>
								{#if r.main_feed_approved}
									<Badge class="bg-indigo-100 text-indigo-800">Main Feed</Badge>
								{:else}
									<Badge variant="outline" class="text-[10px]">Store Only</Badge>
								{/if}
								{#if r.is_promoted}
									<Badge class="bg-amber-100 text-amber-800"><Megaphone class="mr-1 h-3 w-3" />Sponsored</Badge>
								{/if}
								{#if r.promotion_requested && !r.is_promoted}
									<Badge class="bg-rose-100 text-rose-700">Promo Requested</Badge>
								{/if}
								{#if r.pin_order > 0}
									<Badge class="bg-violet-100 text-violet-800"><Pin class="mr-1 h-3 w-3" />Pin #{r.pin_order}</Badge>
								{/if}
							</div>
							<p class="text-xs text-slate-500 dark:text-slate-400">
								{r.merchant_name || 'Platform Global'}
								{#if r.country_code}· {r.country_code.toUpperCase()}{/if}
								· <Eye class="inline h-3 w-3" /> {formatNumber(r.view_count || 0)}
								· <ShoppingBag class="inline h-3 w-3" /> {formatNumber(r.cart_add_count || 0)} cart adds
							</p>
						</div>

						<div class="flex flex-wrap items-center gap-1.5">
							<Button size="sm" variant={r.main_feed_approved ? 'outline' : 'default'} class="h-8 rounded-lg text-[11px] font-bold cursor-pointer" onclick={() => moderateReel(r, { main_feed_approved: !r.main_feed_approved }, r.main_feed_approved ? 'Removed from Main Feed' : 'Approved for Main Feed')}>
								{r.main_feed_approved ? 'Unapprove Feed' : 'Approve Feed'}
							</Button>
							<Button size="sm" variant="outline" class="h-8 rounded-lg text-[11px] font-bold cursor-pointer {r.is_promoted ? 'border-amber-400 text-amber-600' : ''}" onclick={() => moderateReel(r, { is_promoted: !r.is_promoted }, r.is_promoted ? 'Removed Ad Boost' : 'Marked as Promoted Ad')}>
								<Megaphone class="mr-1 h-3 w-3" /> {r.is_promoted ? 'Unboost' : 'Promote Ad'}
							</Button>
							<Button size="sm" variant="outline" class="h-8 rounded-lg text-[11px] font-bold cursor-pointer" onclick={() => moderateReel(r, { pin_order: r.pin_order > 0 ? 0 : 10 }, r.pin_order > 0 ? 'Unpinned' : 'Pinned to Top')}>
								<Pin class="mr-1 h-3 w-3" /> {r.pin_order > 0 ? 'Unpin' : 'Pin'}
							</Button>
							<a href="/admin/reels/{r.id}/edit">
								<Button size="sm" variant="outline" class="h-8 w-8 p-0 rounded-lg cursor-pointer" title="Edit Reel">
									<Pencil class="h-3.5 w-3.5" />
								</Button>
							</a>
							<Button size="sm" variant="outline" class="h-8 w-8 p-0 rounded-lg text-rose-600 cursor-pointer" title="Delete Reel" onclick={() => deleteReel(r)}>
								<Trash2 class="h-3.5 w-3.5" />
							</Button>
						</div>
					</div>
				{:else}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-10 text-center text-xs text-slate-400">
						No reels found matching your filter.
					</div>
				{/each}
			</div>
		{:else if tab === 'ugc'}
			<div class="space-y-3">
				{#each filteredUgc as item (item.id)}
					<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs">
						<div>
							<div class="flex items-center gap-2">
								<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">{item.title}</h3>
								<Badge class={item.status === 'approved' ? 'bg-emerald-100 text-emerald-800' : item.status === 'rejected' ? 'bg-rose-100 text-rose-800' : 'bg-amber-100 text-amber-800'}>{item.status}</Badge>
							</div>
							<p class="mt-0.5 text-xs text-slate-500">By {item.user_name} • {item.video_url}</p>
						</div>
						{#if item.status === 'pending'}
							<div class="flex gap-2">
								<Button size="sm" class="bg-emerald-600 text-white hover:bg-emerald-500" onclick={() => reviewUGC(item.id, 'approved')}><CheckCircle2 class="mr-1 h-3.5 w-3.5" /> Approve (+150 pts)</Button>
								<Button size="sm" variant="outline" class="text-rose-600" onclick={() => reviewUGC(item.id, 'rejected')}><XCircle class="mr-1 h-3.5 w-3.5" /> Reject</Button>
							</div>
						{/if}
					</div>
				{:else}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-400">No UGC submissions yet.</div>
				{/each}
			</div>
		{:else if tab === 'creators'}
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
				{#each filteredCreators as cr (cr.id)}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs">
						<div class="flex items-center justify-between">
							<div>
								<h3 class="font-extrabold text-slate-900 dark:text-white">{cr.name}</h3>
								<p class="text-xs text-slate-500">@{cr.slug} • {cr.commission_rate}% comm.</p>
							</div>
							<Badge class={cr.is_active ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-200 text-slate-600'}>{cr.is_active ? 'Active' : 'Paused'}</Badge>
						</div>
						<div class="mt-3 flex items-center justify-between text-xs text-slate-600 dark:text-slate-300">
							<span><Users class="mr-1 inline h-3.5 w-3.5" /> {formatNumber(cr.follower_count)}</span>
							<span class="font-bold text-emerald-700">{formatPrice(Math.round((cr.total_earned || 0) / 100))}</span>
						</div>
						<Button size="sm" variant="outline" class="mt-3 w-full text-xs" onclick={() => toggleCreator(cr)}>{cr.is_active ? 'Pause Storefront' : 'Activate Storefront'}</Button>
					</div>
				{:else}
					<div class="col-span-full rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-400">No creators yet.</div>
				{/each}
			</div>
		{:else}
			<div class="space-y-3">
				{#each filteredMarket as ord (ord.id)}
					<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 shadow-xs">
						<div>
							<div class="flex items-center gap-2">
								<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">{ord.market_name}</h3>
								<Badge>{ord.status}</Badge>
							</div>
							<p class="mt-0.5 text-xs text-slate-500">Customer: {ord.customer_name} • Slot: {ord.delivery_slot}</p>
						</div>
						<div class="text-right text-xs">
							<p class="text-slate-500">Est: {formatPrice(Math.round((ord.estimated_total || 0) / 100))}</p>
							<p class="font-black text-emerald-700">Actual: {formatPrice(Math.round((ord.actual_total || 0) / 100))}</p>
						</div>
					</div>
				{:else}
					<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-8 text-center text-xs text-slate-400">No wet-market orders yet.</div>
				{/each}
			</div>
		{/if}
	{/if}
</div>
