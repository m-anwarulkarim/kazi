<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import AdStyleOptimizer from '$lib/components/ads/AdStyleOptimizer.svelte';
	import AdLivePreview from '$lib/components/ads/AdLivePreview.svelte';
	import AdminAdEditTabs from '$lib/components/ads/AdminAdEditTabs.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Smartphone,
		ExternalLink,
		Pencil,
		CheckCircle2
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let adId = $derived(page.params.id);

	let loading = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		name: '',
		campaign_id: '',
		ad_set_id: '',
		campaign_name: '',
		ad_set_name: '',
		merchant_name: '',
		status: 'active',
		format: 'single_image',
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'Order Now',
		cta_link: '',
		style_preset: 'flash_urgency',
		product_name: '',
		offer_text: '',
		carousel_cards: [] as Array<{ title: string; subtitle: string; image_url: string }>
	});

	function addCarouselCard() {
		form.carousel_cards = [...form.carousel_cards, { title: '', subtitle: '', image_url: form.media_url || '' }];
	}

	function removeCarouselCard(idx: number) {
		if (form.carousel_cards.length <= 1) return;
		form.carousel_cards = form.carousel_cards.filter((_, i) => i !== idx);
	}

	onMount(async () => {
		try {
			const raw = await api.get<any>(`/admin/ads/creatives/${adId}`);
			const res = raw?.data || raw;
			if (res) {
				form.name = res.name || '';
				form.campaign_id = res.campaign_id || '';
				form.ad_set_id = res.ad_set_id || '';
				form.campaign_name = res.campaign_name || '';
				form.ad_set_name = res.ad_set_name || '';
				form.merchant_name = res.merchant_name || 'KAZI SuperApp';
				form.status = res.status || 'active';
				form.format = res.format || 'single_image';
				form.headline = res.headline || '';
				form.body = res.body || '';
				form.media_url = res.media_url || '';
				form.cta_text = res.cta_text || 'Order Now';
				form.cta_link = res.cta_link || '';
				form.style_preset = res.style_preset || 'flash_urgency';
				form.carousel_cards = Array.isArray(res.carousel_cards) ? res.carousel_cards : [];
			}
		} catch (err: any) {
			toast.error(t('failed_to_load_ad'));
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!form.name.trim()) {
			toast.error(t('enter_ad_name'));
			return;
		}

		saving = true;
		try {
			await api.put(`/admin/ads/creatives/${adId}`, {
				name: form.name.trim(),
				status: form.status,
				format: form.format,
				headline: form.headline.trim() || undefined,
				body: form.body.trim() || undefined,
				media_url: form.format === 'text_banner' ? undefined : (form.media_url.trim() || undefined),
				carousel_cards: form.format === 'carousel' ? form.carousel_cards.filter((c) => c.title.trim() || c.image_url.trim()) : undefined,
				cta_text: form.cta_text.trim() || undefined,
				cta_link: form.cta_link.trim() || undefined,
				style_preset: form.style_preset || 'flash_urgency'
			});
			toast.success(t('ad_updated_successfully'));
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('edit_ad_creative')} — KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-20">
	<!-- Top Navigation -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-3">
			<a
				href="/admin/ads"
				class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
			>
				<ArrowLeft class="w-4 h-4" />
			</a>
			<div>
				<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Pencil class="w-6 h-6 text-indigo-600" />
					{t('edit_ad_creative')}
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">Campaign: {form.campaign_name} • Set: {form.ad_set_name} • {form.merchant_name}</p>
			</div>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			{#if form.campaign_id}
				<a
					href="/admin/ads/campaigns/{form.campaign_id}/edit"
					class="px-3 py-1.5 rounded-xl bg-white border border-slate-200 hover:border-indigo-500 text-slate-700 hover:text-indigo-600 text-xs font-bold transition-colors"
				>
					← {isBn ? 'ক্যাম্পেইন এডিট' : 'Edit Campaign'}
				</a>
			{/if}
			{#if form.ad_set_id}
				<a
					href="/admin/ads/ad-sets/{form.ad_set_id}/edit"
					class="px-3 py-1.5 rounded-xl bg-indigo-50 border border-indigo-200 hover:bg-indigo-100 text-indigo-700 text-xs font-bold transition-colors"
				>
					← {isBn ? 'অ্যাড সেট এডিট' : 'Edit Ad Set'}
				</a>
			{/if}
		</div>
	</div>

	<AdminAdEditTabs
		activeLevel={3}
		campaignId={form.campaign_id}
		adSetId={form.ad_set_id}
		creativeId={adId}
	/>

	{#if loading}
		<div class="p-12 text-center text-slate-400 font-medium">
			{t('loading')}
		</div>
	{:else}
		<form onsubmit={handleUpdate} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
			<!-- Left: Form Controls (7 cols) -->
			<div class="lg:col-span-7 space-y-6">
				<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
					<!-- Ad Name -->
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{t('ad_name')}
						</label>
						<input
							type="text"
							bind:value={form.name}
							class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
						/>
					</div>

					<!-- Format & Status -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{t('format')}</label>
							<select
								bind:value={form.format}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="single_image">Single Image Banner</option>
								<option value="carousel">Carousel Slider</option>
								<option value="text_banner">Text Banner</option>
							</select>
						</div>

						<div>
							<label class="block text-xs font-semibold text-slate-700 mb-1">{t('admin_col_status')}</label>
							<select
								bind:value={form.status}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							>
								<option value="active">{t('active')}</option>
								<option value="paused">{t('mads_status_paused')}</option>
								<option value="archived">{t('archived')}</option>
							</select>
						</div>
					</div>

					<!-- AI Content & Image Optimizer (6 Styles) -->
					<div class="pt-2 border-t border-slate-100">
						<AdStyleOptimizer
							bind:headline={form.headline}
							bind:body={form.body}
							bind:mediaUrl={form.media_url}
							bind:ctaText={form.cta_text}
							bind:stylePreset={form.style_preset}
							bind:productName={form.product_name}
							bind:offerText={form.offer_text}
							merchantName={form.merchant_name || 'KAZI SuperApp'}
						/>
					</div>

					<!-- Media Image URL -->
					{#if form.format !== 'text_banner'}
						<div class="space-y-1.5 pt-2 border-t border-slate-100">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{t('banner_image_url')}
							</label>
							<input
								type="url"
								bind:value={form.media_url}
								placeholder="https://example.com/banner.jpg"
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
							/>
						</div>
					{/if}

					<!-- Carousel Cards Builder -->
					{#if form.format === 'carousel'}
						<div class="space-y-3 pt-2 border-t border-slate-100">
							<div class="flex items-center justify-between">
								<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
									{isBn ? 'ক্যারোসেল স্লাইড কার্ডসমূহ' : 'Carousel Slides'}
								</label>
								<button
									type="button"
									onclick={addCarouselCard}
									class="px-2.5 py-1 rounded-lg bg-indigo-50 text-indigo-700 text-[11px] font-bold hover:bg-indigo-100 cursor-pointer"
								>
									+ {isBn ? 'স্লাইড যোগ করুন' : 'Add Slide'}
								</button>
							</div>
							<div class="space-y-2.5">
								{#each form.carousel_cards as card, idx}
									<div class="p-3 rounded-xl border border-slate-200 bg-slate-50/70 space-y-2">
										<div class="flex items-center justify-between">
											<span class="text-[11px] font-bold text-slate-600">Slide #{idx + 1}</span>
											{#if form.carousel_cards.length > 1}
												<button type="button" onclick={() => removeCarouselCard(idx)} class="text-[11px] font-bold text-rose-600 hover:underline cursor-pointer">
													{isBn ? 'মুছুন' : 'Remove'}
												</button>
											{/if}
										</div>
										<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
											<input type="text" bind:value={card.title} placeholder={isBn ? 'কার্ড শিরোনাম' : 'Card title'} class="px-3 py-1.5 rounded-lg border border-slate-200 bg-white text-xs" />
											<input type="text" bind:value={card.subtitle} placeholder={isBn ? 'অফার / দাম' : 'Offer / price'} class="px-3 py-1.5 rounded-lg border border-slate-200 bg-white text-xs" />
										</div>
										<input type="url" bind:value={card.image_url} placeholder="https://..." class="w-full px-3 py-1.5 rounded-lg border border-slate-200 bg-white text-xs font-mono" />
									</div>
								{/each}
							</div>
						</div>
					{/if}

					<!-- Headline & Body -->
					<div class="space-y-4 pt-2 border-t border-slate-100">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{t('headline')}
							</label>
							<input
								type="text"
								bind:value={form.headline}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-bold text-slate-900 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
							/>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{t('body_description')}
							</label>
							<textarea
								rows="3"
								bind:value={form.body}
								class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all resize-none"
							></textarea>
						</div>
					</div>

					<!-- CTA & Destination Link -->
					<div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-2 border-t border-slate-100">
						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{t('call_to_action')}
							</label>
							<input
								type="text"
								list="admin-edit-cta-presets"
								bind:value={form.cta_text}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none"
							/>
							<datalist id="admin-edit-cta-presets">
								<option value="অর্ডার করুন (Order Now)"></option>
								<option value="মেনু দেখুন (View Menu)"></option>
								<option value="অফার নিন (Claim Offer)"></option>
								<option value="রেস্টুরেন্ট দেখুন (Visit Store)"></option>
							</datalist>
						</div>

						<div class="space-y-1.5">
							<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
								{t('destination_url')}
							</label>
							<input
								type="text"
								bind:value={form.cta_link}
								class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-medium text-slate-800 focus:bg-white focus:outline-none"
							/>
						</div>
					</div>
				</Card>

				<!-- Submit Bar -->
				<div class="flex items-center justify-end gap-3">
					<a
						href="/admin/ads"
						class="px-5 py-2.5 rounded-xl border border-slate-200 text-slate-600 hover:bg-slate-100 text-xs font-bold transition-colors cursor-pointer"
					>
						{t('cancel')}
					</a>
					<Button
						type="submit"
						disabled={saving}
						class="px-6 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-bold shadow-md transition-all cursor-pointer"
					>
						{saving ? (t('saving')) : (t('save_changes'))}
					</Button>
				</div>
			</div>

			<!-- Right: Real Multi-Device Customer Preview (5 cols) -->
			<div class="lg:col-span-5 sticky top-6">
				<AdLivePreview
					merchantName={form.merchant_name}
					headline={form.headline}
					body={form.body}
					mediaUrl={form.media_url}
					ctaText={form.cta_text}
					format={form.format}
					stylePreset={form.style_preset}
					carouselCards={form.carousel_cards}
				/>
			</div>
		</form>
	{/if}
</div>
