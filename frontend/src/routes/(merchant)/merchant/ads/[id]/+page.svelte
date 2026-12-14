<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { country } from '$lib/stores/country.svelte';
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
			toast.error(t('failed_to_load_ad'));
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
			toast.success(`Ad ${next}`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to toggle status');
		}
	}
</script>

<svelte:head>
	<title>{t('ad_performance_analytics')} — KAZI Merchant</title>
</svelte:head>

<div class="p-4 sm:p-6 lg:p-8 space-y-6 max-w-7xl mx-auto">
	<!-- Top Navigation -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div class="flex items-center gap-3">
			<a
				href="/merchant/ads"
				class="p-2 rounded-xl bg-background border border-border text-muted-foreground hover:text-foreground hover:bg-muted transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<div class="flex items-center gap-2">
					<h1 class="text-2xl font-black text-foreground tracking-tight">
						{ad?.name || (t('ad_details'))}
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
				<p class="text-xs text-muted-foreground mt-0.5">
					{t('detailed_performance_reach_spend_and_roas_metrics')}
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
						{t('mads_btn_pause')}
					{:else}
						<Play class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
						{t('mads_btn_resume')}
					{/if}
				</Button>

				<Button
					size="sm"
					onclick={() => goto(`/merchant/ads/${adId}/edit`)}
					class="rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white font-bold cursor-pointer shadow-sm shadow-indigo-500/20"
				>
					<Edit3 class="w-3.5 h-3.5 mr-1.5" />
					{t('edit_ad')}
				</Button>
			</div>
		{/if}
	</div>

	{#if loading}
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-12 text-center text-muted-foreground">
			<div class="w-8 h-8 border-3 border-indigo-600 border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			{t('loading_ad_details')}
		</Card>
	{:else if !ad}
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-12 text-center text-muted-foreground">
			{t('ad_not_found')}
		</Card>
	{:else}
		{#if ad.approval_status === 'pending_review'}
			<div class="rounded-2xl border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-800 font-semibold">
				Pending Admin Review — your campaign budget ({formatPrice(Math.round((ad.locked_budget || ad.budget_total || 0) / 100))}) is held in escrow and will go live immediately upon approval.
			</div>
		{:else if ad.approval_status === 'rejected'}
			<div class="rounded-2xl border border-rose-200 bg-rose-50 px-4 py-3 text-xs text-rose-800 font-semibold">
				Rejected by Admin{ad.rejection_reason ? `: ${ad.rejection_reason}` : ''}. Any unspent locked budget has been refunded to your wallet.
			</div>
		{/if}

		<!-- 4 KPI Summary Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<Card class="rounded-2xl border-border/80 shadow-xs bg-background p-5 space-y-1">
				<div class="flex items-center justify-between text-muted-foreground text-xs font-semibold">
					<span>{t('total_impressions')}</span>
					<div class="p-1.5 rounded-lg bg-blue-50 text-blue-600"><Eye class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-foreground tracking-tight">
					{formatNumber(ad.impressions || 0)}
				</div>
				<p class="text-[11px] text-muted-foreground">{t('shown_to_customers')}</p>
			</Card>

			<Card class="rounded-2xl border-border/80 shadow-xs bg-background p-5 space-y-1">
				<div class="flex items-center justify-between text-muted-foreground text-xs font-semibold">
					<span>{t('total_clicks')}</span>
					<div class="p-1.5 rounded-lg bg-purple-50 text-purple-600"><MousePointerClick class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-foreground tracking-tight">
					{formatNumber(ad.clicks || 0)}
				</div>
				<div class="flex items-center gap-1 text-[11px] font-bold text-indigo-600">
					<span>CTR:</span>
					<span>{ad.impressions > 0 ? ((ad.clicks / ad.impressions) * 100).toFixed(1) : '0.0'}%</span>
				</div>
			</Card>

			<Card class="rounded-2xl border-border/80 shadow-xs bg-background p-5 space-y-1">
				<div class="flex items-center justify-between text-muted-foreground text-xs font-semibold">
					<span>{t('conversions_orders')} / ROAS</span>
					<div class="p-1.5 rounded-lg bg-emerald-50 text-emerald-600"><ShoppingBag class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-foreground tracking-tight">
					{formatNumber(ad.attributed_orders ?? ad.conversions ?? 0)}
					{#if (ad.roas || 0) > 0}
						<span class="text-sm font-bold text-emerald-600 ml-1">({Number(ad.roas).toFixed(1)}x)</span>
					{/if}
				</div>
				<p class="text-[11px] text-muted-foreground">
					Attributed Revenue: {formatPrice(Math.round((ad.attributed_revenue || 0) / 100))}
				</p>
			</Card>

			<Card class="rounded-2xl border-border/80 shadow-xs bg-background p-5 space-y-1">
				<div class="flex items-center justify-between text-muted-foreground text-xs font-semibold">
					<span>{t('total_spent')}</span>
					<div class="p-1.5 rounded-lg bg-amber-50 text-amber-600"><DollarSign class="w-4 h-4" /></div>
				</div>
				<div class="text-2xl font-black text-foreground tracking-tight">
					{formatPrice(Math.round((ad.spent_total || 0) / 100))}
				</div>
				<p class="text-[11px] text-muted-foreground">
					{t('budget_91')} {formatPrice(Math.round((ad.budget_total || 0) / 100))}
				</p>
			</Card>
		</div>

		<!-- Main Breakdown & Creative Preview Grid -->
		<div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
			<!-- Left Column: Settings & Schedule -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Campaign Configuration Details -->
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 space-y-4">
					<h3 class="text-base font-extrabold text-foreground border-b border-border pb-3">
						{t('campaign_settings')}
					</h3>
					<div class="grid grid-cols-2 gap-4 text-xs">
						<div>
							<span class="text-muted-foreground font-medium">{t('placement_slot')}</span>
							<p class="font-bold text-foreground uppercase mt-0.5">{ad.type?.replace('_', ' ')}</p>
						</div>
						<div>
							<span class="text-muted-foreground font-medium">{t('objective_92')}</span>
							<p class="font-bold text-foreground uppercase mt-0.5">{ad.objective || 'Traffic'}</p>
						</div>
						<div>
							<span class="text-muted-foreground font-medium">{t('daily_budget')}</span>
							<p class="font-bold text-foreground mt-0.5">{country.currencySymbol}{formatNumber((ad.budget_daily || 0) / 100)}</p>
						</div>
						<div>
							<span class="text-muted-foreground font-medium">{t('max_bid_amount')}</span>
							<p class="font-bold text-foreground mt-0.5">{country.currencySymbol}{formatNumber((ad.bid_amount || 0) / 100)}</p>
						</div>
						<div>
							<span class="text-muted-foreground font-medium">{t('starts_at')}</span>
							<p class="font-bold text-foreground mt-0.5">{ad.starts_at ? new Date(ad.starts_at).toLocaleDateString() : 'Immediate'}</p>
						</div>
						<div>
							<span class="text-muted-foreground font-medium">{t('ends_at')}</span>
							<p class="font-bold text-foreground mt-0.5">{ad.ends_at ? new Date(ad.ends_at).toLocaleDateString() : 'Continuous'}</p>
						</div>
					</div>
				</Card>

				<!-- Budget Utilization Meter -->
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 space-y-3">
					<div class="flex items-center justify-between text-sm">
						<span class="font-extrabold text-foreground">{t('budget_utilization')}</span>
						<span class="text-xs font-bold text-indigo-600">
							{ad.budget_total > 0 ? (((ad.spent_total || 0) / ad.budget_total) * 100).toFixed(1) : 0}%
						</span>
					</div>
					<div class="w-full h-3 rounded-full bg-muted overflow-hidden">
						<div
							class="h-full bg-gradient-to-r from-indigo-500 to-purple-600 rounded-full transition-all duration-500"
							style="width: {Math.min(100, ad.budget_total > 0 ? ((ad.spent_total || 0) / ad.budget_total) * 100 : 0)}%"
						></div>
					</div>
					<div class="flex items-center justify-between text-[11px] text-muted-foreground font-mono">
						<span>{country.currencySymbol}{formatNumber((ad.spent_total || 0) / 100)} spent</span>
						<span>{country.currencySymbol}{formatNumber((ad.budget_total || 0) / 100)} total</span>
					</div>
				</Card>
			</div>

			<!-- Right Column: Live Creative Representation -->
			<div class="lg:col-span-5 space-y-4">
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 space-y-4">
					<h3 class="text-base font-extrabold text-foreground border-b border-border pb-3">
						{t('creative_preview')}
					</h3>

					<div class="rounded-2xl border border-border shadow-sm overflow-hidden bg-background">
						{#if creative?.media_url}
							<div class="relative h-44 bg-muted overflow-hidden">
								<img
									src={mediaUrl(creative.media_url)}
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
							<div class="font-extrabold text-base text-foreground">
								{creative?.headline || ad.name}
							</div>
							{#if creative?.body}
								<p class="text-xs text-muted-foreground leading-relaxed">
									{creative.body}
								</p>
							{/if}
							<div class="pt-2 flex items-center justify-between border-t border-border">
								<span class="text-xs font-mono text-muted-foreground">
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
