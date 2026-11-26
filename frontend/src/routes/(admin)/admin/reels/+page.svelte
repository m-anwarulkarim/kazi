<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, formatPrice, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Video, Users, ShoppingBasket, CheckCircle2, XCircle, Sparkles } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let tab = $state<'ugc' | 'creators' | 'market'>('ugc');
	let ugcList = $state<any[]>([]);
	let creators = $state<any[]>([]);
	let marketOrders = $state<any[]>([]);
	let loading = $state(true);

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
			toast.success(status === 'approved' ? (isBn ? 'অনুমোদিত ও ১৫০ পয়েন্ট দেওয়া হয়েছে!' : 'Approved & 150 pts credited!') : 'Rejected');
			await loadAll();
		}
	}

	async function toggleCreator(cr: any) {
		await api.patch(`/admin/creators/${cr.id}/status`, { is_active: !cr.is_active });
		toast.success(isBn ? 'স্ট্যাটাস আপডেট হয়েছে' : 'Creator status updated');
		await loadAll();
	}
</script>

<svelte:head>
	<title>{isBn ? 'রিলস, ক্রিয়েটর ও কাঁচাবাজার | KAZI Admin' : 'Reels, Creators & Wet-Market | KAZI Admin'}</title>
</svelte:head>

<div class="mx-auto max-w-6xl space-y-6 pb-10">
	<div class="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-xs">
		<div>
			<h1 class="text-xl font-black text-slate-900">{isBn ? 'শপেবল রিলস, ক্রিয়েটর ও কাঁচাবাজার মনিটর' : 'Reels, Creators & Wet-Market Oversight'}</h1>
			<p class="text-xs text-slate-500">{isBn ? 'UGC রিওয়ার্ড অনুমোদন, ক্রিয়েটর কমিশন এবং কাঁচাবাজার পার্সোনাল শপার অর্ডার' : 'Moderate UGC submissions, manage creator storefronts & monitor wet-market orders'}</p>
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

	{#if loading}
		<div class="h-40 animate-pulse rounded-2xl bg-slate-200"></div>
	{:else if tab === 'ugc'}
		<div class="space-y-3">
			{#each ugcList as item (item.id)}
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
				<div class="rounded-2xl border border-slate-200 bg-white p-8 text-center text-xs text-slate-400">No UGC submissions yet.</div>
			{/each}
		</div>
	{:else if tab === 'creators'}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each creators as cr (cr.id)}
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
	{:else}
		<div class="space-y-3">
			{#each marketOrders as ord (ord.id)}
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
				<div class="rounded-2xl border border-slate-200 bg-white p-8 text-center text-xs text-slate-400">No wet-market orders yet.</div>
			{/each}
		</div>
	{/if}
</div>
