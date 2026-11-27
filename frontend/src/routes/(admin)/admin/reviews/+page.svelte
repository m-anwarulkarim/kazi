<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Star, Flag, Trash2, RefreshCw, MessageSquare, Store, Bike } from 'lucide-svelte';

	const isBn = $derived(i18n.isBangla);

	interface ReviewItem {
		id: string;
		customer_name: string;
		order_number?: string;
		merchant_name?: string;
		driver_name?: string;
		target_type: string;
		rating: number;
		comment?: string;
		image_urls?: string[];
		is_verified: boolean;
		is_flagged: boolean;
		created_at: string;
	}

	let loading = $state(true);
	let reviews = $state<ReviewItem[]>([]);
	let total = $state(0);
	let page = $state(1);
	let totalPages = $state(1);
	let targetFilter = $state<'' | 'merchant' | 'driver'>('');
	let flaggedOnly = $state(false);
	let busyId = $state<string | null>(null);

	async function load() {
		loading = true;
		try {
			const qs = new URLSearchParams();
			if (targetFilter) qs.set('target_type', targetFilter);
			if (flaggedOnly) qs.set('flagged', '1');
			qs.set('page', String(page));
			qs.set('limit', '20');
			const res = await api.get<{ data: ReviewItem[]; total: number; total_pages: number }>(
				`/admin/reviews?${qs.toString()}`
			);
			if (res.success && res.data) {
				reviews = res.data.data || [];
				total = res.data.total || 0;
				totalPages = res.data.total_pages || 1;
			}
		} catch {
			toast.error(isBn ? 'রিভিউ লোড করা যায়নি' : 'Failed to load reviews');
		} finally {
			loading = false;
		}
	}

	async function toggleFlag(rv: ReviewItem) {
		busyId = rv.id;
		try {
			const res = await api.put(`/admin/reviews/${rv.id}/flag`, { is_flagged: !rv.is_flagged });
			if (res.success) {
				rv.is_flagged = !rv.is_flagged;
				toast.success(rv.is_flagged ? (isBn ? 'রিভিউ ফ্ল্যাগ করা হয়েছে' : 'Review flagged') : (isBn ? 'ফ্ল্যাগ সরানো হয়েছে' : 'Flag removed'));
			} else {
				toast.error(res.error || (isBn ? 'ব্যর্থ হয়েছে' : 'Failed'));
			}
		} finally {
			busyId = null;
		}
	}

	async function removeReview(rv: ReviewItem) {
		if (!confirm(isBn ? 'এই রিভিউটি স্থায়ীভাবে মুছে ফেলবেন?' : 'Permanently delete this review?')) return;
		busyId = rv.id;
		try {
			const res = await api.delete(`/admin/reviews/${rv.id}`);
			if (res.success) {
				reviews = reviews.filter((r) => r.id !== rv.id);
				toast.success(isBn ? 'রিভিউ মুছে ফেলা হয়েছে' : 'Review deleted');
			} else {
				toast.error(res.error || (isBn ? 'ব্যর্থ হয়েছে' : 'Failed'));
			}
		} finally {
			busyId = null;
		}
	}

	function setFilter(v: '' | 'merchant' | 'driver') {
		targetFilter = v;
		page = 1;
		load();
	}

	onMount(load);
</script>

<svelte:head>
	<title>{isBn ? 'রিভিউ ও রেটিং' : 'Reviews & Ratings'} | KAZI Admin</title>
</svelte:head>

<div class="space-y-5 max-w-5xl mx-auto">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-lg font-black text-slate-900">{isBn ? 'কাস্টমার রিভিউ ও রেটিং' : 'Customer Reviews & Ratings'}</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{isBn ? `মোট ${total}টি রিভিউ` : `${total} total reviews`} — {isBn ? 'রেস্টুরেন্ট ও রাইডার রেটিং এখানে মডারেট করুন' : 'moderate restaurant and rider ratings here'}
			</p>
		</div>
		<Button variant="outline" size="sm" class="rounded-xl text-xs gap-1.5" onclick={load} disabled={loading}>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{isBn ? 'রিফ্রেশ' : 'Refresh'}
		</Button>
	</div>

	<div class="flex items-center gap-2 flex-wrap">
		<Button variant={targetFilter === '' ? 'default' : 'outline'} size="sm" class="rounded-xl text-xs" onclick={() => setFilter('')}>
			{isBn ? 'সব' : 'All'}
		</Button>
		<Button variant={targetFilter === 'merchant' ? 'default' : 'outline'} size="sm" class="rounded-xl text-xs gap-1" onclick={() => setFilter('merchant')}>
			<Store class="w-3.5 h-3.5" />{isBn ? 'রেস্টুরেন্ট/স্টোর' : 'Restaurant/Store'}
		</Button>
		<Button variant={targetFilter === 'driver' ? 'default' : 'outline'} size="sm" class="rounded-xl text-xs gap-1" onclick={() => setFilter('driver')}>
			<Bike class="w-3.5 h-3.5" />{isBn ? 'রাইডার' : 'Rider'}
		</Button>
		<label class="inline-flex items-center gap-1.5 text-xs font-semibold text-slate-600 px-3 py-1.5 rounded-xl border border-slate-200 cursor-pointer">
			<input type="checkbox" bind:checked={flaggedOnly} onchange={() => { page = 1; load(); }} class="accent-rose-500" />
			<Flag class="w-3.5 h-3.5 text-rose-500" />
			{isBn ? 'শুধু ফ্ল্যাগ করা' : 'Flagged only'}
		</label>
	</div>

	{#if loading}
		<div class="py-20 text-center text-slate-400">
			<RefreshCw class="w-7 h-7 animate-spin mx-auto mb-2" />
			{isBn ? 'লোড হচ্ছে...' : 'Loading...'}
		</div>
	{:else if reviews.length === 0}
		<div class="py-20 text-center text-slate-400">
			<MessageSquare class="w-10 h-10 mx-auto mb-2 opacity-40" />
			{isBn ? 'কোনো রিভিউ পাওয়া যায়নি' : 'No reviews found'}
		</div>
	{:else}
		<div class="space-y-3">
			{#each reviews as rv (rv.id)}
				<Card class="rounded-2xl border-slate-200/80 shadow-xs {rv.is_flagged ? 'border-rose-300 bg-rose-50/40' : ''}">
					<CardContent class="p-4 space-y-2">
						<div class="flex items-start justify-between gap-3 flex-wrap">
							<div>
								<div class="flex items-center gap-2 flex-wrap">
									<span class="text-sm font-bold text-slate-900">{rv.customer_name}</span>
									<Badge variant="outline" class="text-[10px] px-2 py-0.5 {rv.target_type === 'driver' ? 'border-sky-300 text-sky-700 bg-sky-50' : 'border-emerald-300 text-emerald-700 bg-emerald-50'}">
										{rv.target_type === 'driver' ? (isBn ? 'রাইডার' : 'Rider') : (isBn ? 'স্টোর' : 'Store')}
									</Badge>
									{#if rv.is_flagged}
										<Badge class="text-[10px] px-2 py-0.5 bg-rose-100 text-rose-700 border-0">{isBn ? 'ফ্ল্যাগড' : 'Flagged'}</Badge>
									{/if}
								</div>
								<div class="text-[11px] text-slate-500 mt-0.5">
									{rv.merchant_name || rv.driver_name || ''} {rv.order_number ? `• #${rv.order_number}` : ''} • {new Date(rv.created_at).toLocaleDateString()}
								</div>
							</div>
							<div class="flex items-center gap-0.5">
								{#each [1, 2, 3, 4, 5] as star}
									<Star class="w-3.5 h-3.5 {star <= rv.rating ? 'fill-amber-400 text-amber-400' : 'text-slate-300'}" />
								{/each}
							</div>
						</div>

						{#if rv.comment}
							<p class="text-xs text-slate-700 bg-slate-50 rounded-xl p-2.5">{rv.comment}</p>
						{/if}

						<div class="flex items-center justify-end gap-2 pt-1">
							<Button
								variant="outline"
								size="sm"
								class="rounded-xl text-[11px] h-8 gap-1 {rv.is_flagged ? 'border-emerald-300 text-emerald-700' : 'border-amber-300 text-amber-700'}"
								onclick={() => toggleFlag(rv)}
								disabled={busyId === rv.id}
							>
								<Flag class="w-3 h-3" />
								{rv.is_flagged ? (isBn ? 'ফ্ল্যাগ সরান' : 'Unflag') : (isBn ? 'ফ্ল্যাগ করুন' : 'Flag')}
							</Button>
							<Button
								variant="outline"
								size="sm"
								class="rounded-xl text-[11px] h-8 gap-1 border-rose-300 text-rose-700 hover:bg-rose-50"
								onclick={() => removeReview(rv)}
								disabled={busyId === rv.id}
							>
								<Trash2 class="w-3 h-3" />
								{isBn ? 'মুছুন' : 'Delete'}
							</Button>
						</div>
					</CardContent>
				</Card>
			{/each}
		</div>

		{#if totalPages > 1}
			<div class="flex items-center justify-center gap-2 pt-2">
				<Button variant="outline" size="sm" class="rounded-xl text-xs" disabled={page <= 1} onclick={() => { page--; load(); }}>
					{isBn ? 'আগে' : 'Prev'}
				</Button>
				<span class="text-xs text-slate-500">{page} / {totalPages}</span>
				<Button variant="outline" size="sm" class="rounded-xl text-xs" disabled={page >= totalPages} onclick={() => { page++; load(); }}>
					{isBn ? 'পরে' : 'Next'}
				</Button>
			</div>
		{/if}
	{/if}
</div>
