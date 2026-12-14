<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Star, MessageSquare, RefreshCw } from 'lucide-svelte';

	const isBn = $derived(i18n.isBangla);

	interface DriverReviewItem {
		id: string;
		customer_name: string;
		rating: number;
		comment?: string;
		target_type: string;
		created_at: string;
	}

	let loading = $state(true);
	let reviews = $state<DriverReviewItem[]>([]);
	let total = $state(0);
	let avg = $derived(reviews.length ? reviews.reduce((s, r) => s + r.rating, 0) / reviews.length : 0);

	async function load() {
		loading = true;
		try {
			const res = await api.get<{ data: DriverReviewItem[]; total: number }>('/logistics/drivers/reviews?limit=50');
			if (res.success && res.data) {
				reviews = res.data.data || [];
				total = res.data.total || 0;
			}
		} catch {
			toast.error(t('ui_failed_to_load_reviews'));
		} finally {
			loading = false;
		}
	}

	onMount(load);
</script>

<svelte:head>
	<title>{t('my_reviews')} | KAZI Rider</title>
</svelte:head>

<div class="space-y-5 max-w-3xl mx-auto">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-lg font-black text-foreground">{t('ui_customer_reviews')}</h1>
			<p class="text-xs text-muted-foreground mt-0.5 inline-flex items-center gap-1 flex-wrap">
				<span>{t('ui_total_reviews', { p0: total })}</span>
				{#if reviews.length > 0}
					<span class="inline-flex items-center gap-0.5">
						<span>• {t('ui_avg')} {avg.toFixed(1)}</span>
						<Star class="w-3 h-3 fill-amber-400 text-amber-500 shrink-0" />
					</span>
				{/if}
			</p>
		</div>
		<button
			type="button"
			onclick={load}
			disabled={loading}
			class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl border border-border text-xs font-bold text-muted-foreground hover:bg-muted cursor-pointer disabled:opacity-50"
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			{t('refresh')}
		</button>
	</div>

	{#if loading}
		<div class="py-20 text-center text-muted-foreground">
			<RefreshCw class="w-7 h-7 animate-spin mx-auto mb-2" />
			{t('loading')}
		</div>
	{:else if reviews.length === 0}
		<div class="py-20 text-center text-muted-foreground">
			<MessageSquare class="w-10 h-10 mx-auto mb-2 opacity-40" />
			{t('ui_no_reviews_yet_2')}
		</div>
	{:else}
		<div class="space-y-3">
			{#each reviews as rv (rv.id)}
				<Card class="rounded-2xl border-border shadow-xs">
					<CardContent class="p-4 space-y-1.5">
						<div class="flex items-center justify-between gap-3">
							<span class="text-sm font-bold text-foreground">{rv.customer_name}</span>
							<div class="flex items-center gap-0.5">
								{#each [1, 2, 3, 4, 5] as star}
									<Star class="w-3.5 h-3.5 {star <= rv.rating ? 'fill-amber-400 text-amber-400' : 'text-muted-foreground/70'}" />
								{/each}
							</div>
						</div>
						<div class="text-[11px] text-muted-foreground">{new Date(rv.created_at).toLocaleDateString()}</div>
						{#if rv.comment}
							<p class="text-xs text-foreground bg-muted rounded-xl p-2.5 mt-1">{rv.comment}</p>
						{/if}
					</CardContent>
				</Card>
			{/each}
		</div>
	{/if}
</div>
