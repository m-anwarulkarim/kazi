<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import AdminAdStepper from '$lib/components/ads/AdminAdStepper.svelte';
	import AdStyleOptimizer from '$lib/components/ads/AdStyleOptimizer.svelte';
	import AdLivePreview from '$lib/components/ads/AdLivePreview.svelte';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Image as ImageIcon,
		Smartphone,
		ExternalLink,
		Sparkles,
		CheckCircle2,
		Eye,
		MousePointerClick,
		Store
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let preselectedCampId = $derived(page.url.searchParams.get('campaign_id') || '');
	let preselectedSetId = $derived(page.url.searchParams.get('ad_set_id') || '');

	interface CampaignOption {
		id: string;
		name: string;
		merchant_id?: string;
		merchant_name: string;
	}

	interface AdSetOption {
		id: string;
		campaign_id: string;
		name: string;
		placements?: string[];
	}

	let campaigns = $state<CampaignOption[]>([]);
	let adSets = $state<AdSetOption[]>([]);
	let loadingData = $state<boolean>(true);
	let saving = $state<boolean>(false);

	let form = $state({
		campaign_id: '',
		ad_set_id: '',
		name: '',
		status: 'active',
		format: 'single_image', // 'single_image' | 'carousel' | 'text_banner'
		headline: '',
		body: '',
		media_url: '',
		cta_text: 'অর্ডার করুন (Order Now)',
		cta_link: '',
		style_preset: 'flash_urgency',
		product_name: '',
		offer_text: '',
		carousel_cards: [
			{ title: '', subtitle: '', image_url: '' }
		] as Array<{ title: string; subtitle: string; image_url: string }>
	});

	let selectedCampaign = $derived(campaigns.find((c) => c.id === form.campaign_id));
	let selectedAdSet = $derived(adSets.find((s) => s.id === form.ad_set_id));
	let activePlacement = $derived(
		Array.isArray(selectedAdSet?.placements) && selectedAdSet.placements.length > 0
			? selectedAdSet.placements[0]
			: 'banner'
	);

	function addCarouselCard() {
		form.carousel_cards = [...form.carousel_cards, { title: '', subtitle: '', image_url: form.media_url || '' }];
	}

	function removeCarouselCard(idx: number) {
		if (form.carousel_cards.length <= 1) return;
		form.carousel_cards = form.carousel_cards.filter((_, i) => i !== idx);
	}

	let filteredSets = $derived(adSets.filter((s) => s.campaign_id === form.campaign_id));

	onMount(async () => {
		try {
			const [campRes, setRes] = await Promise.all([
				api.get<any>('/admin/ads/campaigns?limit=50').catch(() => null),
				api.get<any>('/admin/ads/ad-sets?limit=100').catch(() => null)
			]);

			const campData = campRes?.data || campRes;
			const campList = campData?.campaigns || (Array.isArray(campData) ? campData : []);
			if (Array.isArray(campList)) {
				campaigns = campList;
				if (preselectedCampId) form.campaign_id = preselectedCampId;
				else if (campaigns.length > 0) form.campaign_id = campaigns[0].id;
			}

			const setData = setRes?.data || setRes;
			const setList = setData?.ad_sets || (Array.isArray(setData) ? setData : []);
			if (Array.isArray(setList)) {
				adSets = setList;
				if (preselectedSetId) form.ad_set_id = preselectedSetId;
				else if (filteredSets.length > 0) form.ad_set_id = filteredSets[0].id;
			}
		} catch (e) {
			// ignore fallback
		} finally {
			loadingData = false;
		}
	});

	function handleCampaignChange() {
		if (filteredSets.length > 0) {
			form.ad_set_id = filteredSets[0].id;
		} else {
			form.ad_set_id = '';
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!form.campaign_id) {
			toast.error(t('select_a_campaign'));
			return;
		}
		if (!form.ad_set_id) {
			toast.error(t('select_an_ad_set'));
			return;
		}
		if (!form.name.trim()) {
			toast.error(t('enter_ad_name'));
			return;
		}

		saving = true;
		try {
			const selCamp = campaigns.find((c) => c.id === form.campaign_id);
			const payload: any = {
				campaign_id: form.campaign_id,
				ad_set_id: form.ad_set_id,
				merchant_id: selCamp?.merchant_id,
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
			};

			await api.post('/admin/ads/creatives', payload);
			toast.success(t('ad_creative_created_successfully'));
			goto('/admin/ads');
		} catch (err: any) {
			toast.error(err.message || 'Failed to create ad');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{t('create_ad_creative')} — KAZI Admin</title>
</svelte:head>

<div class="max-w-7xl mx-auto space-y-6 pb-20">
	<!-- Back Header -->
	<div class="flex items-center gap-3">
		<a
			href="/admin/ads"
			class="p-2 rounded-xl bg-white border border-slate-200 text-slate-600 hover:text-slate-900 hover:bg-slate-50 transition-colors shadow-2xs"
		>
			<ArrowLeft class="w-4 h-4" />
		</a>
		<div>
			<h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Layers class="w-6 h-6 text-indigo-600" />
				{t('create_ad_creative_level_3')}
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				{t('visual_creative_copy_calltoaction_button_and_live')}
			</p>
		</div>
	</div>

	<AdminAdStepper currentStep={3} />

	<!-- 2-Column Layout: Form on Left (7 cols), Mobile Preview on Right (5 cols) -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
		<!-- Left: Form Controls (7 cols) -->
		<div class="lg:col-span-7 space-y-6">
			<Card class="rounded-3xl border-slate-200/80 shadow-xs bg-white p-6 sm:p-7 space-y-5">
				<!-- Campaign & Ad Set Link -->
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{t('campaign')}
						</label>
						<select
							bind:value={form.campaign_id}
							onchange={handleCampaignChange}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						>
							{#each campaigns as c}
								<option value={c.id}>{c.name}</option>
							{/each}
						</select>
					</div>

					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{t('ad_set')}
						</label>
						<select
							bind:value={form.ad_set_id}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						>
							{#if filteredSets.length === 0}
								<option value="">{t('no_ad_sets_in_this_campaign')}</option>
							{:else}
								{#each filteredSets as s}
									<option value={s.id}>{s.name}</option>
								{/each}
							{/if}
						</select>
					</div>
				</div>

				<!-- Ad Name -->
				<div class="space-y-1.5 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('ad_name')}
					</label>
					<input
						type="text"
						bind:value={form.name}
						placeholder={t('eg_biryani_hero_banner_1')}
						class="w-full px-4 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-sm font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500 transition-all"
					/>
				</div>

				<!-- Creative Format Selector -->
				<div class="space-y-2 pt-2 border-t border-slate-100">
					<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
						{t('ad_format')}
					</label>
					<div class="grid grid-cols-3 gap-2.5">
						{#each [
							{ id: 'single_image', label: 'সিঙ্গেল ইমেজ (Banner)' },
							{ id: 'carousel', label: 'ক্যারোসেল (Carousel)' },
							{ id: 'text_banner', label: 'টেক্সট ব্যানার (Text)' }
						] as fmt}
							<button
								type="button"
								onclick={() => (form.format = fmt.id)}
								class="p-3 rounded-2xl border text-center transition-all cursor-pointer font-bold text-xs {form.format === fmt.id
									? 'border-indigo-600 bg-indigo-50 text-indigo-700 shadow-2xs'
									: 'border-slate-200 hover:bg-slate-50 text-slate-600'}"
							>
								{fmt.label}
							</button>
						{/each}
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
						merchantName={campaigns.find((c) => c.id === form.campaign_id)?.merchant_name || 'KAZI Partner'}
					/>
				</div>

				<!-- Media Image URL (hidden for text_banner) -->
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
						<p class="text-[11px] text-slate-400">
							{t('recommended_1200x628_banner_or_1080x1080_square')}
						</p>
					</div>
				{/if}

				<!-- Carousel Cards Builder (only for carousel format) -->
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

				<!-- Headline & Copywriting -->
				<div class="space-y-4 pt-2 border-t border-slate-100">
					<div class="space-y-1.5">
						<label class="block text-xs font-bold text-slate-800 uppercase tracking-wider">
							{t('headline')}
						</label>
						<input
							type="text"
							bind:value={form.headline}
							placeholder={t('eg_25_off_this_weekend')}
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
							placeholder={t('describe_your_tempting_offer')}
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
							list="admin-cta-presets"
							bind:value={form.cta_text}
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
						/>
						<datalist id="admin-cta-presets">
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
							placeholder="/food বা /stores/slug"
							class="w-full px-3.5 py-2.5 rounded-xl border border-slate-200 bg-slate-50 text-xs font-mono font-medium text-slate-800 focus:bg-white focus:outline-none focus:ring-1 focus:ring-indigo-500"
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
					{saving ? (t('saving')) : (t('publish_ad'))}
				</Button>
			</div>
		</div>

		<!-- Right: Real Multi-Device Customer Preview (5 cols) -->
		<div class="lg:col-span-5 sticky top-6">
			<AdLivePreview
				merchantName={selectedCampaign?.merchant_name || ''}
				headline={form.headline}
				body={form.body}
				mediaUrl={form.media_url}
				ctaText={form.cta_text}
				format={form.format}
				stylePreset={form.style_preset}
				placement={activePlacement}
				carouselCards={form.carousel_cards}
			/>
		</div>
	</form>
</div>
