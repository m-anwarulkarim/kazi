<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, formatPrice, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import AdStyleOptimizer from '$lib/components/ads/AdStyleOptimizer.svelte';
	import AdLivePreview from '$lib/components/ads/AdLivePreview.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Smartphone,
		ExternalLink,
		Sparkles,
		CheckCircle2,
		DollarSign,
		Calendar,
		Store,
		Layers
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let saving = $state<boolean>(false);
	let merchantName = $state<string>('');
	let merchantLogo = $state<string>('');

	onMount(async () => {
		try {
			const res = await api.get<any>('/restaurants/my');
			const m = res?.data || res;
			if (m?.business_name) merchantName = m.business_name;
			if (m?.logo_url) merchantLogo = m.logo_url;
		} catch {}
	});

	let form = $state({
		name: '',
		type: 'sponsored_search', // 'sponsored_search' | 'banner' | 'featured' | 'checkout'
		objective: 'traffic',
		budget_total_bdt: 3000,
		budget_daily_bdt: 500,
		bid_amount_bdt: 12,
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'Order Now',
		cta_link: '',
		style_preset: 'flash_urgency',
		product_name: '',
		offer_text: '',
		starts_at: new Date().toISOString().slice(0, 10),
		ends_at: new Date(Date.now() + 14 * 24 * 3600 * 1000).toISOString().slice(0, 10)
	});

	const vc = $derived(merchantStore.verticalConfig);
	const viewCatalogCta = $derived(pickVerticalText(vc.catalogLabels.viewCatalogCta, isBn));

	const PLACEMENT_OPTIONS = $derived([
		{ id: 'sponsored_search', label: 'Sponsored Search (Top of Results)', desc: pickVerticalText(vc.catalogLabels.sponsoredSearchDesc, isBn) },
		{ id: 'banner', label: 'Home Banner', desc: 'Displays as a large featured banner in the top slider on the app home screen.' },
		{ id: 'featured', label: 'Featured Store', desc: 'Highlights your store at the top of the store list with a special badge.' },
		{ id: 'checkout', label: 'Checkout Cross-sell', desc: 'Appears as a suggested add-on item while customers are checking out.' }
	]);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(t('please_enter_campaign_name'));
			return;
		}
		if (form.budget_daily_bdt > form.budget_total_bdt) {
			toast.error(t('daily_budget_cannot_exceed_total_budget'));
			return;
		}

		saving = true;
		try {
			const payload = {
				name: form.name.trim(),
				type: form.type,
				objective: form.objective,
				budget_total_bdt: form.budget_total_bdt,
				budget_daily_bdt: form.budget_daily_bdt,
				bid_amount_bdt: form.bid_amount_bdt,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined,
				style_preset: form.style_preset || 'flash_urgency',
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			await api.post('/restaurants/my/ads', payload);
			toast.success(t('ad_campaign_launched_successfully'));
			goto('/merchant/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('create_new_ad')} — KAZI Merchant</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-20">
	<!-- Top Header Navigation -->
	<div class="flex items-center gap-3">
		<a
			href="/merchant/ads"
			class="p-2 rounded-xl bg-background border border-border text-muted-foreground hover:text-foreground hover:bg-muted transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-foreground tracking-tight flex items-center gap-2">
				<Megaphone class="w-6 h-6 text-primary" />
				{t('create_new_ad_campaign')}
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{t('boost_store_reach_attract_more_diners_and_grow_you')}
			</p>
		</div>
	</div>

	<!-- 2-Column Layout: Controls on Left (7 cols), Mobile Live Preview on Right (5 cols) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
		<!-- Left Form Area (7 cols) -->
		<div class="lg:col-span-7 space-y-6">
			<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 sm:p-7 space-y-6">
				<!-- Step 1: Placements -->
				<div class="space-y-3">
					<label class="block text-xs font-bold text-foreground uppercase tracking-wider">
						{t('1_where_to_show_your_ad')}
					</label>
					<div class="grid grid-cols-1 gap-2.5">
						{#each PLACEMENT_OPTIONS as p}
							{@const selected = form.type === p.id}
							<button
								type="button"
								onclick={() => (form.type = p.id)}
								class="p-4 rounded-2xl border text-left transition-all cursor-pointer flex items-start gap-3.5 {selected
									? 'border-primary bg-violet-50/50 shadow-2xs ring-1 ring-primary/30'
									: 'border-border hover:border-border bg-muted/40'}"
							>
								<div class="w-5 h-5 rounded-full border flex items-center justify-center shrink-0 mt-0.5 {selected ? 'border-primary bg-primary text-white' : 'border-border bg-background'}">
									{#if selected}
										<div class="w-2 h-2 rounded-full bg-background"></div>
									{/if}
								</div>
								<div>
									<div class="text-sm font-bold text-foreground">{p.label}</div>
									<div class="text-xs text-muted-foreground mt-0.5">{p.desc}</div>
								</div>
							</button>
						{/each}
					</div>
				</div>

				<!-- Step 2: Name & Copy + AI 6-Style Optimizer -->
				<div class="space-y-4 pt-2 border-t border-border">
					<label class="block text-xs font-bold text-foreground uppercase tracking-wider">
						{t('2_offer_details_content')}
					</label>

					<AdStyleOptimizer
						bind:headline={form.headline}
						bind:body={form.body}
						bind:mediaUrl={form.media_url}
						bind:ctaText={form.cta_text}
						bind:stylePreset={form.style_preset}
						bind:productName={form.product_name}
						bind:offerText={form.offer_text}
						{merchantName}
						placement={form.type}
					/>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-foreground">
							{t('campaign_name_internal')}
						</label>
						<input
							type="text"
							bind:value={form.name}
							placeholder={t('eg_ramadan_special_combo')}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-foreground">
							{t('banner_image_url')}
						</label>
						<input
							type="text"
							bind:value={form.media_url}
							placeholder="https://... or /media/ads/..."
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-xs font-mono text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-foreground">
							{t('headline')}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={t('eg_special_weekend_20_off')}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-bold text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-semibold text-foreground">
							{t('offer_description')}
						</label>
						<textarea
							rows="2"
							bind:value={form.body}
							placeholder={t('short_description_90')}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-xs font-medium text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary transition-all resize-none"
						></textarea>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-semibold text-foreground">{t('button_label')}</label>
							<input
								type="text"
								list="merchant-cta-presets"
								bind:value={form.cta_text}
								class="w-full px-3.5 py-2.5 rounded-xl border border-border bg-muted text-xs font-semibold text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary"
							/>
							<datalist id="merchant-cta-presets">
								<option value="Order Now"></option>
								<option value={viewCatalogCta}></option>
								<option value="Claim Offer"></option>
							</datalist>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-semibold text-foreground">{t('landing_link')}</label>
							<input
								type="text"
								bind:value={form.cta_link}
								placeholder="/food or /stores/your-store"
								class="w-full px-3.5 py-2.5 rounded-xl border border-border bg-muted text-xs font-mono font-medium text-foreground focus:bg-background focus:outline-none focus:ring-1 focus:ring-primary"
							/>
						</div>
					</div>
				</div>

				<!-- Step 3: Budget & Bidding -->
				<div class="space-y-4 pt-2 border-t border-border">
					<label class="block text-xs font-bold text-foreground uppercase tracking-wider">
						{t('3_budget_schedule')}
					</label>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
						<div>
							<label class="block text-xs font-semibold text-foreground mb-1">
								{t('mads_field_total')}
							</label>
							<input
								type="number"
								min="100"
								step="100"
								bind:value={form.budget_total_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-border bg-muted text-xs font-mono font-bold text-foreground focus:bg-background focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-foreground mb-1">
								{t('daily_budget_bdt')}
							</label>
							<input
								type="number"
								min="50"
								step="50"
								bind:value={form.budget_daily_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-border bg-muted text-xs font-mono font-bold text-foreground focus:bg-background focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-foreground mb-1">
								{t('cost_per_click_bdt')}
							</label>
							<input
								type="number"
								min="1"
								step="1"
								bind:value={form.bid_amount_bdt}
								class="w-full px-3.5 py-2 rounded-xl border border-border bg-muted text-xs font-mono font-bold text-indigo-600 focus:bg-background focus:outline-none"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
						<div>
							<label class="block text-xs font-semibold text-foreground mb-1">{t('mads_field_starts')}</label>
							<input
								type="date"
								bind:value={form.starts_at}
								class="w-full px-3.5 py-2 rounded-xl border border-border bg-muted text-xs font-medium text-foreground focus:bg-background focus:outline-none"
							/>
						</div>
						<div>
							<label class="block text-xs font-semibold text-foreground mb-1">{t('mads_field_ends')}</label>
							<input
								type="date"
								bind:value={form.ends_at}
								class="w-full px-3.5 py-2 rounded-xl border border-border bg-muted text-xs font-medium text-foreground focus:bg-background focus:outline-none"
							/>
						</div>
					</div>
				</div>
			</Card>

			<!-- Bottom Actions -->
			<div class="flex items-center justify-end gap-3">
				<a
					href="/merchant/ads"
					class="px-5 py-2.5 rounded-xl border border-border text-muted-foreground hover:bg-muted text-xs font-bold transition-colors cursor-pointer"
				>
					{t('cancel')}
				</a>
				<Button
					type="submit"
					disabled={saving}
					class="px-6 py-2.5 rounded-xl bg-primary hover:bg-[#4A3CE8] text-white text-xs font-bold shadow-md transition-all cursor-pointer"
				>
					{saving ? (t('launching')) : (t('mads_btn_launch'))}
				</Button>
			</div>
		</div>

		<!-- Right: Real Multi-Device Customer Preview (5 cols) -->
		<div class="lg:col-span-5 sticky top-6">
			<AdLivePreview
				{merchantName}
				{merchantLogo}
				headline={form.headline}
				body={form.body}
				mediaUrl={form.media_url}
				ctaText={form.cta_text}
				stylePreset={form.style_preset}
				placement={form.type}
			/>
		</div>
	</form>
</div>
