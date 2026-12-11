<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { mediaUrl as resolveMediaUrl } from '$lib/utils/media-url';
	import { getAdStyleToken } from './ad-styles';
	import {
		Smartphone,
		Tablet,
		Monitor,
		Megaphone,
		Star,
		ChevronRight,
		Image as ImageIcon,
		ExternalLink
	} from 'lucide-svelte';

	export interface CarouselSlide {
		title: string;
		subtitle: string;
		image_url: string;
	}

	let {
		merchantName = '',
		merchantLogo = '',
		headline = '',
		body = '',
		mediaUrl = '',
		ctaText = '',
		format = 'single_image',
		stylePreset = 'flash_urgency',
		placement = 'banner',
		carouselCards = []
	}: {
		merchantName?: string;
		merchantLogo?: string;
		headline?: string;
		body?: string;
		mediaUrl?: string;
		ctaText?: string;
		format?: string;
		stylePreset?: string;
		placement?: string;
		carouselCards?: CarouselSlide[];
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let device = $state<'mobile' | 'tablet' | 'desktop'>('mobile');
	let viewMode = $state<'banner' | 'featured' | 'search'>('banner');

	$effect(() => {
		if (placement === 'featured') viewMode = 'featured';
		else if (placement === 'sponsored_search') viewMode = 'search';
		else viewMode = 'banner';
	});

	let styleTok = $derived(getAdStyleToken(stylePreset));
	let displayMerchant = $derived(merchantName.trim() || (t('ui_your_store')));
	let validSlides = $derived(carouselCards.filter((s) => s.title?.trim() || s.image_url?.trim()));
</script>

<div class="space-y-3 w-full">
	<!-- Top Toolbar: Device Switcher + Customer Placement Switcher -->
	<div class="flex flex-wrap items-center justify-between gap-2 bg-white border border-slate-200/80 rounded-2xl p-2 shadow-2xs">
		<div class="flex items-center gap-1" role="group" aria-label="Device preview">
			<button
				type="button"
				onclick={() => (device = 'mobile')}
				class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-[11px] font-bold transition-all cursor-pointer {device === 'mobile'
					? 'bg-indigo-600 text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<Smartphone class="w-3.5 h-3.5" />
				<span>{t('mobile')}</span>
			</button>
			<button
				type="button"
				onclick={() => (device = 'tablet')}
				class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-[11px] font-bold transition-all cursor-pointer {device === 'tablet'
					? 'bg-indigo-600 text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<Tablet class="w-3.5 h-3.5" />
				<span>{t('tablet')}</span>
			</button>
			<button
				type="button"
				onclick={() => (device = 'desktop')}
				class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-[11px] font-bold transition-all cursor-pointer {device === 'desktop'
					? 'bg-indigo-600 text-white shadow-xs'
					: 'text-slate-600 hover:bg-slate-100'}"
			>
				<Monitor class="w-3.5 h-3.5" />
				<span>{t('ui_pc_desktop')}</span>
			</button>
		</div>

		<div class="flex items-center gap-1 bg-slate-100 p-0.5 rounded-xl">
			<button
				type="button"
				onclick={() => (viewMode = 'banner')}
				class="px-2 py-1 rounded-lg text-[10px] font-bold cursor-pointer {viewMode === 'banner'
					? 'bg-white text-slate-900 shadow-2xs'
					: 'text-slate-500 hover:text-slate-800'}"
			>
				{t('admin_nav_banner')}
			</button>
			<button
				type="button"
				onclick={() => (viewMode = 'featured')}
				class="px-2 py-1 rounded-lg text-[10px] font-bold cursor-pointer {viewMode === 'featured'
					? 'bg-white text-slate-900 shadow-2xs'
					: 'text-slate-500 hover:text-slate-800'}"
			>
				{t('featured')}
			</button>
			<button
				type="button"
				onclick={() => (viewMode = 'search')}
				class="px-2 py-1 rounded-lg text-[10px] font-bold cursor-pointer {viewMode === 'search'
					? 'bg-white text-slate-900 shadow-2xs'
					: 'text-slate-500 hover:text-slate-800'}"
			>
				{t('ui_search')}
			</button>
		</div>
	</div>

	<!-- Responsive Viewport Canvas -->
	<div class="rounded-3xl border border-slate-200/90 bg-slate-100/80 p-3 sm:p-4 overflow-x-auto">
		<div
			class="mx-auto transition-all duration-300 bg-white overflow-hidden shadow-lg border border-slate-200 {device === 'mobile'
				? 'w-full max-w-[340px] rounded-[28px]'
				: device === 'tablet'
					? 'w-full max-w-[560px] rounded-2xl'
					: 'w-full min-w-[320px] rounded-xl'}"
		>
			<!-- Browser / App Chrome Bar (Reflects real device viewport) -->
			<div class="px-3.5 py-2 bg-slate-900 text-white flex items-center justify-between text-[10px]">
				<div class="flex items-center gap-2">
					{#if device === 'desktop'}
						<div class="flex items-center gap-1">
							<span class="w-2 h-2 rounded-full bg-rose-400"></span>
							<span class="w-2 h-2 rounded-full bg-amber-400"></span>
							<span class="w-2 h-2 rounded-full bg-emerald-400"></span>
						</div>
						<span class="font-mono text-slate-300">kazi.app/food</span>
					{:else}
						<span class="font-black tracking-tight text-[#00EB79]">KAZI</span>
						<span class="text-slate-400">• {device === 'mobile' ? 'Mobile View' : 'Tablet View'}</span>
					{/if}
				</div>
				<span class="px-2 py-0.5 rounded-full bg-white/10 text-emerald-300 font-semibold">
					{t('ui_real_preview')}
				</span>
			</div>

			<!-- Actual Customer Storefront Rendering -->
			<div class="p-3 sm:p-4 bg-slate-50">
				{#if viewMode === 'banner'}
					<!-- Exact match to SponsoredBannerAds storefront component -->
					{#if format === 'text_banner'}
						<div class="rounded-2xl border p-4 sm:p-5 bg-gradient-to-r from-slate-900 to-slate-800 text-white {styleTok.cardClass}">
							<div class="flex items-center justify-between gap-2 mb-2">
								<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase {styleTok.badgeClass}">
									<Megaphone class="w-3 h-3" />
									{styleTok.defaultBadge}
								</span>
								<span class="text-[11px] font-semibold text-white/80">{displayMerchant}</span>
							</div>
							<h3 class="font-bold {device === 'desktop' ? 'text-xl' : 'text-base'} leading-snug">
								{headline.trim() || (t('ui_your_ad_headline_will_appear_here'))}
							</h3>
							<p class="text-white/80 text-xs sm:text-sm mt-1">
								{body.trim() || (t('ui_enter_your_promotional_description'))}
							</p>
							{#if ctaText.trim()}
								<div class="mt-3">
									<span class="inline-flex items-center gap-1 px-3.5 py-1.5 rounded-full text-xs font-bold {styleTok.ctaClass}">
										{ctaText}
										<ExternalLink class="w-3 h-3" />
									</span>
								</div>
							{/if}
						</div>
					{:else if format === 'carousel'}
						<div class="space-y-2.5">
							<div class="flex items-center justify-between">
								<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold uppercase {styleTok.badgeClass}">
									<Megaphone class="w-3 h-3" />
									{styleTok.defaultBadge}
								</span>
								<span class="text-xs font-bold text-slate-700">{displayMerchant}</span>
							</div>
							{#if validSlides.length > 0}
								<div class="grid {device === 'mobile' ? 'grid-cols-2' : device === 'tablet' ? 'grid-cols-3' : 'grid-cols-4'} gap-2.5">
									{#each validSlides as slide}
										<div class="rounded-xl border border-slate-200 bg-white overflow-hidden shadow-2xs">
											{#if slide.image_url}
												<img src={resolveMediaUrl(slide.image_url)} alt={slide.title} style="filter: {styleTok.imageFilter}" class="w-full h-24 object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
											{:else}
												<div class="w-full h-24 bg-slate-100 flex items-center justify-center text-slate-400">
													<ImageIcon class="w-5 h-5" />
												</div>
											{/if}
											<div class="p-2">
												<div class="text-xs font-bold text-slate-900 truncate">{slide.title || (t('item'))}</div>
												{#if slide.subtitle}
													<div class="text-[10px] font-semibold text-indigo-600 truncate">{slide.subtitle}</div>
												{/if}
											</div>
										</div>
									{/each}
								</div>
							{:else}
								<div class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-xs text-slate-500">
									{t('ui_add_carousel_slides_to_preview_them_here')}
								</div>
							{/if}
							{#if headline.trim() || ctaText.trim()}
								<div class="flex items-center justify-between gap-3 pt-1">
									<div class="min-w-0">
										{#if headline.trim()}
											<div class="text-xs font-bold text-slate-900 truncate">{headline}</div>
										{/if}
										{#if body.trim()}
											<div class="text-[11px] text-slate-500 truncate">{body}</div>
										{/if}
									</div>
									{#if ctaText.trim()}
										<span class="shrink-0 px-3 py-1 rounded-full text-[11px] font-bold {styleTok.ctaClass}">{ctaText}</span>
									{/if}
								</div>
							{/if}
						</div>
					{:else}
						<!-- Standard Home Banner Card (exact SponsoredBannerAds look) -->
						<div class="relative overflow-hidden rounded-2xl shadow-md {device === 'desktop' ? 'h-56' : device === 'tablet' ? 'h-48' : 'h-40'} w-full bg-slate-800">
							{#if mediaUrl.trim()}
								<img
									src={resolveMediaUrl(mediaUrl)}
									alt={headline || displayMerchant}
									style="filter: {styleTok.imageFilter}"
									class="w-full h-full object-cover"
									onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
								/>
							{:else}
								<div class="w-full h-full flex flex-col items-center justify-center text-slate-400 gap-1.5 bg-slate-900">
									<ImageIcon class="w-7 h-7 opacity-60" />
									<span class="text-[11px] font-medium">
										{t('ui_upload_or_enter_an_image_url_to_preview')}
									</span>
								</div>
							{/if}

							<div class="absolute inset-0 bg-gradient-to-t {styleTok.overlayGradient}"></div>

							<div class="absolute top-3 left-3 flex items-center gap-1.5 bg-white/95 backdrop-blur-sm px-2.5 py-1 rounded-full shadow-2xs">
								<Megaphone class="w-3 h-3 text-amber-600" />
								<span class="text-[10px] font-bold text-amber-700 uppercase tracking-wider">
									{t('ui_sponsored')}
								</span>
							</div>

							<div class="absolute bottom-0 left-0 right-0 p-3.5 sm:p-4">
								<div class="flex items-end justify-between gap-2">
									<div class="flex-1 min-w-0">
										<h3 class="text-white font-bold {device === 'desktop' ? 'text-xl' : 'text-base sm:text-lg'} leading-tight line-clamp-1">
											{headline.trim() || (t('ui_headline_preview'))}
										</h3>
										{#if body.trim()}
											<p class="text-white/85 text-xs sm:text-sm mt-0.5 line-clamp-1">{body}</p>
										{/if}
										<div class="flex items-center gap-2 mt-1.5">
											{#if merchantLogo}
												<img src={resolveMediaUrl(merchantLogo)} alt="" class="w-5 h-5 rounded-full border border-white/40 object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
											{/if}
											<span class="text-white/95 text-xs font-semibold truncate">{displayMerchant}</span>
										</div>
									</div>
									{#if ctaText.trim()}
										<span class="text-xs font-bold px-3.5 py-1.5 rounded-full whitespace-nowrap shrink-0 {styleTok.ctaClass}">
											{ctaText}
										</span>
									{/if}
								</div>
							</div>
						</div>
					{/if}
				{:else if viewMode === 'featured'}
					<!-- Exact match to SponsoredFeaturedRow storefront card -->
					<div class="grid {device === 'mobile' ? 'grid-cols-1 max-w-[240px] mx-auto' : device === 'tablet' ? 'grid-cols-2' : 'grid-cols-3'} gap-3">
						<div class="rounded-xl overflow-hidden shadow-sm bg-white border {styleTok.cardClass}">
							{#if format !== 'text_banner'}
								<div class="relative h-28 w-full overflow-hidden bg-slate-100">
									{#if mediaUrl.trim()}
										<img src={resolveMediaUrl(mediaUrl)} alt={displayMerchant} style="filter: {styleTok.imageFilter}" class="w-full h-full object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
									{:else}
										<div class="w-full h-full flex items-center justify-center text-slate-400">
											<ImageIcon class="w-6 h-6 opacity-60" />
										</div>
									{/if}
									<div class="absolute top-2 left-2 text-[9px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full {styleTok.badgeClass}">
										{styleTok.defaultBadge}
									</div>
								</div>
							{/if}
							<div class="p-3 space-y-1.5">
								<div class="flex items-center gap-2">
									{#if merchantLogo}
										<img src={resolveMediaUrl(merchantLogo)} alt="" class="w-6 h-6 rounded-full border border-slate-200 object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
									{/if}
									<h4 class="text-sm font-bold text-slate-900 truncate">{displayMerchant}</h4>
								</div>
								<p class="text-xs font-semibold text-slate-800 line-clamp-1">
									{headline.trim() || (t('ui_headline_preview_2'))}
								</p>
								{#if body.trim()}
									<p class="text-[11px] text-slate-500 line-clamp-1">{body}</p>
								{/if}
								<div class="flex items-center justify-between pt-1">
									<div class="flex items-center gap-1 text-xs text-slate-600">
										<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
										<span class="font-semibold">{t('ui_featured')}</span>
									</div>
									{#if ctaText.trim()}
										<span class="text-[11px] font-bold text-emerald-600 flex items-center gap-0.5">
											{ctaText}
											<ChevronRight class="w-3 h-3" />
										</span>
									{/if}
								</div>
							</div>
						</div>
					</div>
				{:else}
					<!-- Exact match to Sponsored Search Card -->
					<div class="rounded-2xl border bg-white p-3 sm:p-4 shadow-sm flex {device === 'mobile' ? 'flex-col' : 'flex-row items-center'} gap-3 {styleTok.cardClass}">
						{#if format !== 'text_banner'}
							<div class="{device === 'mobile' ? 'w-full h-32' : 'w-32 h-24 shrink-0'} rounded-xl overflow-hidden bg-slate-100 relative">
								{#if mediaUrl.trim()}
									<img src={resolveMediaUrl(mediaUrl)} alt={headline || displayMerchant} style="filter: {styleTok.imageFilter}" class="w-full h-full object-cover" onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')} />
								{:else}
									<div class="w-full h-full flex items-center justify-center text-slate-400">
										<ImageIcon class="w-6 h-6 opacity-60" />
									</div>
								{/if}
								<span class="absolute top-1.5 left-1.5 px-1.5 py-0.5 rounded text-[9px] font-bold uppercase {styleTok.badgeClass}">
									AD
								</span>
							</div>
						{/if}
						<div class="flex-1 min-w-0 space-y-1">
							<div class="flex items-center justify-between gap-2">
								<span class="text-[11px] font-bold text-slate-500 truncate">{displayMerchant}</span>
								<span class="text-[9px] font-bold uppercase px-2 py-0.5 rounded-full bg-slate-100 text-slate-600">
									{t('ui_sponsored_2')}
								</span>
							</div>
							<h4 class="text-sm font-black text-slate-900 line-clamp-1">
								{headline.trim() || (t('ui_headline_preview'))}
							</h4>
							<p class="text-xs text-slate-500 line-clamp-2">
								{body.trim() || (t('ui_ad_description_will_appear_here'))}
							</p>
							{#if ctaText.trim()}
								<div class="pt-1.5">
									<span class="inline-flex items-center gap-1 px-3 py-1 rounded-xl text-[11px] font-bold {styleTok.ctaClass}">
										{ctaText}
										<ExternalLink class="w-3 h-3" />
									</span>
								</div>
							{/if}
						</div>
					</div>
				{/if}
			</div>
		</div>
	</div>
</div>
