<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, formatNumber, t} from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../../../_lib/merchant.svelte';
	import { pickVerticalText } from '$lib/config/merchant-vertical-config';
	import AdStyleOptimizer from '$lib/components/ads/AdStyleOptimizer.svelte';
	import AdLivePreview from '$lib/components/ads/AdLivePreview.svelte';
	import FilterDropdown from '$lib/components/admin/FilterDropdown.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Megaphone,
		Sparkles,
		DollarSign,
		Calendar,
		Image as ImageIcon,
		CheckCircle2,
		Smartphone,
		TrendingUp,
		Tag
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let adId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);
	let merchantName = $state<string>('');
	let merchantLogo = $state<string>('');

	let form = $state({
		name: '',
		type: 'sponsored_search',
		status: 'active',
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'Order Now',
		cta_link: '',
		style_preset: 'flash_urgency',
		product_name: '',
		offer_text: '',
		budget_total_bdt: 2000,
		budget_daily_bdt: 500,
		starts_at: '',
		ends_at: ''
	});

	onMount(async () => {
		try {
			const [res, mRes] = await Promise.all([
				api.get<any>(`/restaurants/my/ads/${adId}`),
				api.get<any>('/restaurants/my').catch(() => null)
			]);
			const m = mRes?.data || mRes;
			if (m?.business_name) merchantName = m.business_name;
			if (m?.logo_url) merchantLogo = m.logo_url;
			const data = res?.data || res;
			if (data) {
				const c = data.campaign || data;
				const cr = data.creative || {};
				form.name = c.name || '';
				form.type = c.type || 'sponsored_search';
				form.status = c.status || 'active';
				form.budget_total_bdt = (c.budget_total || 200000) / 100;
				form.budget_daily_bdt = (c.budget_daily || 50000) / 100;
				if (c.starts_at) form.starts_at = new Date(c.starts_at).toISOString().slice(0, 10);
				if (c.ends_at) form.ends_at = new Date(c.ends_at).toISOString().slice(0, 10);

				form.headline = cr.headline || '';
				form.body = cr.body || '';
				form.media_url = cr.media_url || '';
				form.cta_text = cr.cta_text || 'Order Now';
				form.cta_link = cr.cta_link || '';
				form.style_preset = cr.style_preset || 'flash_urgency';
			}
		} catch (err: any) {
			toast.error(t('failed_to_load_ad_details'));
		} finally {
			loading = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(t('enter_ad_name'));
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
				status: form.status,
				budget_total_bdt: form.budget_total_bdt,
				budget_daily_bdt: form.budget_daily_bdt,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.media_url.trim() || undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined,
				style_preset: form.style_preset || 'flash_urgency',
				starts_at: form.starts_at ? new Date(form.starts_at).toISOString() : undefined,
				ends_at: form.ends_at ? new Date(form.ends_at).toISOString() : undefined
			};

			await api.put(`/restaurants/my/ads/${adId}`, payload);
			toast.success(t('ad_updated_successfully'));
			goto('/merchant/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('edit_ad')} — KAZI Merchant</title>
</svelte:head>

<div class="p-4 sm:p-6 lg:p-8 space-y-6 max-w-7xl mx-auto">
	<!-- Top Back Navigation -->
	<div class="flex items-center gap-3">
		<a
			href="/merchant/ads"
			class="p-2 rounded-xl bg-background border border-border text-muted-foreground hover:text-foreground hover:bg-muted transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-foreground tracking-tight flex items-center gap-2">
				<Megaphone class="w-6 h-6 text-indigo-600" />
				{t('mads_edit_title')}
			</h1>
			<p class="text-xs text-muted-foreground mt-0.5">
				{t('update_budget_dates_headlines_and_creative_media')}
			</p>
		</div>
	</div>

	{#if loading}
		<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-12 text-center text-muted-foreground">
			<div class="w-8 h-8 border-3 border-indigo-600 border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			{t('loading_ad_details')}
		</Card>
	{:else}
		<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8">
			<!-- Left Form Column -->
			<div class="lg:col-span-7 space-y-6">
				<!-- Basic Details Card -->
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-foreground border-b border-border pb-3 flex items-center gap-2">
						<Tag class="w-4 h-4 text-indigo-600" />
						{t('campaign_basics')}
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-foreground">
							{t('ad_campaign_name')}
						</label>
						<input
							type="text"
							bind:value={form.name}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('placement_type')}
							</label>
							<div class="px-4 py-2.5 rounded-xl border border-border bg-muted text-xs font-bold text-muted-foreground uppercase">
								{form.type.replace('_', ' ')}
							</div>
						</div>

						<div class="space-y-1.5">
							<span class="block text-xs font-bold text-foreground">
								{t('admin_col_status')}
							</span>
							<FilterDropdown
								bind:value={form.status}
								options={[
									{ value: 'active', label: t('active'), dotColor: 'emerald' },
									{ value: 'paused', label: t('mads_status_paused'), dotColor: 'amber' }
								]}
								showAllOption={false}
								searchable={false}
								widthClass="w-full"
								menuWidthClass="w-56"
							/>
						</div>
					</div>
				</Card>

				<!-- Budget & Schedule Card -->
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-foreground border-b border-border pb-3 flex items-center gap-2">
						<DollarSign class="w-4 h-4 text-emerald-600" />
						{t('budget_schedule')}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('mads_field_total')}
							</label>
							<div class="relative">
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-sm font-bold text-muted-foreground">{country.currencySymbol}</span>
								<input
									type="number"
									min="100"
									step="50"
									bind:value={form.budget_total_bdt}
									class="w-full pl-8 pr-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-bold text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
								/>
							</div>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('daily_budget_bdt')}
							</label>
							<div class="relative">
								<span class="absolute left-3.5 top-1/2 -translate-y-1/2 text-sm font-bold text-muted-foreground">{country.currencySymbol}</span>
								<input
									type="number"
									min="50"
									step="50"
									bind:value={form.budget_daily_bdt}
									class="w-full pl-8 pr-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-bold text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
								/>
							</div>
						</div>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('mads_field_starts')}
							</label>
							<input
								type="date"
								bind:value={form.starts_at}
								class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('mads_field_ends')}
							</label>
							<input
								type="date"
								bind:value={form.ends_at}
								class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>
					</div>
				</Card>

				<!-- Creative Content Card -->
				<Card class="rounded-3xl border-border/80 shadow-xs bg-background p-6 sm:p-7 space-y-5">
					<div class="text-sm font-bold text-foreground border-b border-border pb-3 flex items-center gap-2">
						<ImageIcon class="w-4 h-4 text-purple-600" />
						{t('ad_creative_copy_media')}
					</div>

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
						<label class="block text-xs font-bold text-foreground">
							{t('ad_headline')}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={t('eg_50_off_mega_biryani_feast')}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-foreground">
							{t('body_description')}
						</label>
						<textarea
							rows="3"
							bind:value={form.body}
							placeholder={t('describe_your_offer')}
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all resize-none"
						></textarea>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-foreground">
							{t('banner_image_url')}
						</label>
						<input
							type="text"
							bind:value={form.media_url}
							placeholder="https://... or /media/ads/..."
							class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
						/>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('call_to_action_cta')}
							</label>
							<input
								type="text"
								list="merchant-edit-cta-presets"
								bind:value={form.cta_text}
								class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
							<datalist id="merchant-edit-cta-presets">
								<option value="Order Now">{t('order_now')}</option>
								<option value={pickVerticalText(merchantStore.verticalConfig.catalogLabels.viewCatalogCta, i18n.isBangla)}>{pickVerticalText(merchantStore.verticalConfig.catalogLabels.viewCatalogCta, i18n.isBangla)}</option>
								<option value="Get Offer">{t('get_offer')}</option>
								<option value="Learn More">{t('learn_more')}</option>
							</datalist>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-foreground">
								{t('target_route')}
							</label>
							<input
								type="text"
								bind:value={form.cta_link}
								class="w-full px-4 py-2.5 rounded-xl border border-border bg-muted text-sm font-medium text-foreground focus:bg-background focus:outline-none focus:ring-2 focus:ring-indigo-500/20 focus:border-indigo-500 transition-all"
							/>
						</div>
					</div>
				</Card>

				<!-- Submit Buttons -->
				<div class="flex items-center justify-end gap-3 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={() => goto('/merchant/ads')}
						class="rounded-xl px-5"
					>
						{t('cancel')}
					</Button>
					<Button
						type="submit"
						disabled={saving}
						class="rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white font-bold px-6 shadow-sm shadow-indigo-500/25 cursor-pointer"
					>
						{#if saving}
							<div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin mr-2"></div>
							{t('saving')}
						{:else}
							<CheckCircle2 class="w-4 h-4 mr-2" />
							{t('save_changes')}
						{/if}
					</Button>
				</div>
			</div>

			<!-- Right Live Multi-Device Customer Preview Column -->
			<div class="lg:col-span-5 sticky top-20">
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
	{/if}
</div>
