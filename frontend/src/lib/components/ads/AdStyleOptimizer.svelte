<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl as resolveMediaUrl } from '$lib/utils/media-url';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		Upload,
		CheckCircle2,
		Wand2,
		Image as ImageIcon,
		Loader2
	} from 'lucide-svelte';

	export interface AdStyleVariant {
		style_id: string;
		style_name: string;
		style_tag: string;
		headline: string;
		body: string;
		cta_text: string;
		badge_text: string;
		theme_class: string;
		aspect_ratio: string;
		image_filter: string;
	}

	let {
		headline = $bindable(''),
		body = $bindable(''),
		mediaUrl = $bindable(''),
		ctaText = $bindable(''),
		stylePreset = $bindable('flash_urgency'),
		merchantName = '',
		placement = 'sponsored_search',
		productName = $bindable(''),
		offerText = $bindable('')
	}: {
		headline: string;
		body: string;
		mediaUrl: string;
		ctaText: string;
		stylePreset: string;
		merchantName?: string;
		placement?: string;
		productName?: string;
		offerText?: string;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let optimizing = $state(false);
	let uploadingImage = $state(false);
	let variants = $state<AdStyleVariant[]>([]);
	let activeSource = $state<string>('');
	let fileInput = $state<HTMLInputElement | null>(null);

	// Client-side Canvas optimization: resize to max 1200px, enhance contrast/saturation slightly, export compressed WebP
	async function optimizeImageFile(file: File): Promise<File> {
		return new Promise((resolve) => {
			const img = new Image();
			const objectUrl = URL.createObjectURL(file);
			img.onload = () => {
				URL.revokeObjectURL(objectUrl);
				const maxW = placement === 'banner' ? 1200 : 900;
				const scale = Math.min(1, maxW / Math.max(img.width, 1));
				const w = Math.max(1, Math.round(img.width * scale));
				const h = Math.max(1, Math.round(img.height * scale));
				const canvas = document.createElement('canvas');
				canvas.width = w;
				canvas.height = h;
				const ctx = canvas.getContext('2d');
				if (!ctx) {
					resolve(file);
					return;
				}
				ctx.filter = 'contrast(1.06) saturate(1.12) brightness(1.02)';
				ctx.drawImage(img, 0, 0, w, h);
				canvas.toBlob(
					(blob) => {
						if (!blob) {
							resolve(file);
							return;
						}
						const baseName = file.name.replace(/\.[^.]+$/, '') || 'ad-image';
						resolve(new File([blob], `${baseName}-opt.webp`, { type: 'image/webp' }));
					},
					'image/webp',
					0.86
				);
			};
			img.onerror = () => {
				URL.revokeObjectURL(objectUrl);
				resolve(file);
			};
			img.src = objectUrl;
		});
	}

	async function handleImagePick(e: Event) {
		const input = e.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		uploadingImage = true;
		try {
			const optimized = await optimizeImageFile(file);
			const fd = new FormData();
			fd.append('file', optimized);
			const res = await api.upload<{ url: string }>('/upload?folder=ads', fd);
			if (res.success && res.data?.url) {
				mediaUrl = res.data.url;
				toast.success(t('ui_image_optimized_uploaded'));
			} else {
				throw new Error(res.message || 'Upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || (t('ui_failed_to_upload_image')));
		} finally {
			uploadingImage = false;
			if (fileInput) fileInput.value = '';
		}
	}

	async function generateStyles() {
		if (!headline.trim() && !body.trim() && !productName.trim()) {
			toast.error(t('ui_enter_a_product_name_or_headline_first'));
			return;
		}
		optimizing = true;
		try {
			const res = await api.post<{ variants: AdStyleVariant[]; source: string }>('/ai/ads/optimize', {
				merchant_name: merchantName,
				product_name: productName.trim(),
				headline: headline.trim(),
				body: body.trim(),
				offer_text: offerText.trim(),
				placement,
				language: isBn ? 'bn' : 'en'
			});
			if (res.success && res.data?.variants?.length) {
				variants = res.data.variants;
				activeSource = res.data.source || 'ai';
				const selected = variants.find((v) => v.style_id === stylePreset) || variants[0];
				applyVariant(selected, false);
				toast.success(
					t('ui_optimized_ad_styles_generated', { p0: variants.length })
				);
			}
		} catch (err: any) {
			toast.error(err?.message || (t('ui_failed_to_generate_ad_styles')));
		} finally {
			optimizing = false;
		}
	}

	function applyVariant(v: AdStyleVariant, notify = true) {
		stylePreset = v.style_id;
		headline = v.headline;
		body = v.body;
		ctaText = v.cta_text;
		if (notify) {
			toast.success(t('ui_selected_style', { p0: v.style_name }));
		}
	}

	// ── AI Ad Poster Studio (16:9 Banner / 1:1 Square WebP Composer) ──
	let posterRatio = $state<'16:9' | '1:1'>('16:9');
	let posterPalette = $state<'emerald' | 'indigo' | 'amber' | 'rose' | 'slate'>('emerald');
	let posterBadge = $state('');
	let generatingPoster = $state(false);

	interface PosterSpec {
		headline: string;
		subheadline: string;
		badge_text: string;
		cta_text: string;
		width: number;
		height: number;
		bg_from: string;
		bg_to: string;
		accent_hex: string;
		text_hex: string;
		badge_bg_hex: string;
		badge_text_hex: string;
	}

	function drawRoundedRect(
		ctx: CanvasRenderingContext2D,
		x: number,
		y: number,
		w: number,
		h: number,
		r: number
	) {
		ctx.beginPath();
		ctx.moveTo(x + r, y);
		ctx.lineTo(x + w - r, y);
		ctx.quadraticCurveTo(x + w, y, x + w, y + r);
		ctx.lineTo(x + w, y + h - r);
		ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h);
		ctx.lineTo(x + r, y + h);
		ctx.quadraticCurveTo(x, y + h, x, y + h - r);
		ctx.lineTo(x, y + r);
		ctx.quadraticCurveTo(x, y, x + r, y);
		ctx.closePath();
	}

	async function composePosterWebP(spec: PosterSpec, sourceImageUrl: string): Promise<Blob> {
		const canvas = document.createElement('canvas');
		canvas.width = spec.width;
		canvas.height = spec.height;
		const ctx = canvas.getContext('2d');
		if (!ctx) throw new Error('Canvas 2D context unavailable');

		// 1. Rich brand gradient background
		const bgGrad = ctx.createLinearGradient(0, 0, spec.width, spec.height);
		bgGrad.addColorStop(0, spec.bg_from);
		bgGrad.addColorStop(1, spec.bg_to);
		ctx.fillStyle = bgGrad;
		ctx.fillRect(0, 0, spec.width, spec.height);

		// 2. Optional product/store photo with cover-crop + dark scrim
		if (sourceImageUrl) {
			try {
				const img = await new Promise<HTMLImageElement>((resolve, reject) => {
					const el = new Image();
					el.crossOrigin = 'anonymous';
					el.onload = () => resolve(el);
					el.onerror = reject;
					el.src = resolveMediaUrl(sourceImageUrl);
				});
				const scale = Math.max(spec.width / img.naturalWidth, spec.height / img.naturalHeight);
				const dw = img.naturalWidth * scale;
				const dh = img.naturalHeight * scale;
				ctx.save();
				ctx.globalAlpha = 0.72;
				ctx.drawImage(img, (spec.width - dw) / 2, (spec.height - dh) / 2, dw, dh);
				ctx.restore();

				const scrim = ctx.createLinearGradient(0, 0, spec.width * 0.85, spec.height);
				scrim.addColorStop(0, 'rgba(4, 17, 13, 0.88)');
				scrim.addColorStop(0.55, 'rgba(4, 17, 13, 0.58)');
				scrim.addColorStop(1, 'rgba(4, 17, 13, 0.25)');
				ctx.fillStyle = scrim;
				ctx.fillRect(0, 0, spec.width, spec.height);
			} catch {
				// Graceful fallback to gradient-only poster if CORS/network blocks image
			}
		}

		// 3. Accent glow circle
		const glow = ctx.createRadialGradient(
			spec.width * 0.85,
			spec.height * 0.2,
			20,
			spec.width * 0.85,
			spec.height * 0.2,
			spec.width * 0.4
		);
		glow.addColorStop(0, spec.accent_hex + '44');
		glow.addColorStop(1, 'transparent');
		ctx.fillStyle = glow;
		ctx.fillRect(0, 0, spec.width, spec.height);

		const padX = Math.round(spec.width * 0.065);
		const padY = Math.round(spec.height * 0.1);

		// 4. Discount / Offer pill badge
		ctx.font = '800 26px system-ui, -apple-system, sans-serif';
		const badgeLabel = (spec.badge_text || 'SPECIAL OFFER').slice(0, 28);
		const badgeW = Math.min(spec.width - padX * 2, ctx.measureText(badgeLabel).width + 48);
		drawRoundedRect(ctx, padX, padY, badgeW, 52, 26);
		ctx.fillStyle = spec.badge_bg_hex;
		ctx.fill();
		ctx.fillStyle = spec.badge_text_hex;
		ctx.textBaseline = 'middle';
		ctx.fillText(badgeLabel, padX + 24, padY + 27);

		// 5. Bold Headline (wrapped up to 2 lines)
		const headlineSize = spec.width >= 1200 ? 68 : 62;
		ctx.font = `900 ${headlineSize}px system-ui, -apple-system, sans-serif`;
		ctx.fillStyle = spec.text_hex;
		const maxTextW = spec.width * 0.78;
		const words = (spec.headline || 'Special Offer').split(/\s+/);
		const lines: string[] = [];
		let cur = '';
		for (const w of words) {
			const test = cur ? `${cur} ${w}` : w;
			if (ctx.measureText(test).width > maxTextW && cur) {
				lines.push(cur);
				cur = w;
			} else {
				cur = test;
			}
		}
		if (cur) lines.push(cur);
		const drawLines = lines.slice(0, 3);
		let yCursor = padY + 115;
		for (const line of drawLines) {
			ctx.fillText(line, padX, yCursor);
			yCursor += headlineSize + 14;
		}

		// 6. Subheadline
		ctx.font = '500 30px system-ui, -apple-system, sans-serif';
		ctx.fillStyle = 'rgba(255,255,255,0.88)';
		ctx.fillText((spec.subheadline || '').slice(0, 64), padX, yCursor + 12);

		// 7. Bottom CTA pill + Brand watermark
		const ctaY = spec.height - padY - 68;
		ctx.font = '800 28px system-ui, -apple-system, sans-serif';
		const ctaLabel = (spec.cta_text || 'Order Now').slice(0, 22);
		const ctaW = ctx.measureText(ctaLabel).width + 64;
		drawRoundedRect(ctx, padX, ctaY, ctaW, 64, 32);
		ctx.fillStyle = spec.accent_hex;
		ctx.fill();
		ctx.fillStyle = '#04110D';
		ctx.fillText(ctaLabel, padX + 32, ctaY + 33);

		return await new Promise<Blob>((resolve, reject) => {
			canvas.toBlob(
				(blob) => (blob ? resolve(blob) : reject(new Error('Failed to encode WebP poster'))),
				'image/webp',
				0.9
			);
		});
	}

	async function generateAdPoster() {
		generatingPoster = true;
		try {
			const res = await api.post<PosterSpec>('/ai/ads/poster', {
				product_name: productName.trim(),
				merchant_name: merchantName.trim(),
				offer_text: offerText.trim(),
				headline: headline.trim(),
				badge_text: posterBadge.trim(),
				aspect_ratio: posterRatio,
				palette: posterPalette
			});
			const spec = res?.data;
			if (!spec) {
				toast.error('Failed to generate poster specification');
				return;
			}
			const blob = await composePosterWebP(spec, mediaUrl);
			const fd = new FormData();
			fd.append('file', new File([blob], `kazi-ad-poster-${posterRatio.replace(':', 'x')}.webp`, { type: 'image/webp' }));
			const upRes = await api.upload<{ url: string }>('/upload?folder=ads', fd);
			if (!upRes.success || !upRes.data?.url) {
				toast.error(upRes.message || 'Failed to upload generated poster');
				return;
			}
			mediaUrl = upRes.data.url;
			if (!headline.trim()) headline = spec.headline;
			if (!body.trim()) body = spec.subheadline;
			if (!ctaText.trim()) ctaText = spec.cta_text;
			toast.success(`High-res ${posterRatio} AI Poster generated & applied!`);
		} catch (err: any) {
			toast.error(err?.message || 'Poster generation failed');
		} finally {
			generatingPoster = false;
		}
	}
</script>

<div class="rounded-2xl border border-[#5B4DFF]/20 bg-gradient-to-br from-[#5B4DFF]/[0.04] via-white to-emerald-500/[0.04] p-4 sm:p-5 space-y-4">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h3 class="text-sm font-black text-slate-900 flex items-center gap-1.5">
				<Wand2 class="w-4 h-4 text-[#5B4DFF]" />
				{t('ui_ai_content_image_optimizer_6_styles')}
			</h3>
			<p class="text-[11px] text-slate-500 mt-0.5">
				{t('ui_upload_an_image_and_enter_basic_text_ai_wi')}
			</p>
		</div>

		<div class="flex items-center gap-2 shrink-0">
			<input
				bind:this={fileInput}
				type="file"
				accept="image/*"
				onchange={handleImagePick}
				class="hidden"
			/>
			<Button
				type="button"
				variant="outline"
				onclick={() => fileInput?.click()}
				disabled={uploadingImage}
				class="h-9 px-3 rounded-xl text-xs font-bold border-slate-200 cursor-pointer"
			>
				{#if uploadingImage}
					<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{t('ui_optimizing')}
				{:else}
					<Upload class="w-3.5 h-3.5 mr-1.5 text-[#5B4DFF]" />
					{t('ui_optimize_upload_image')}
				{/if}
			</Button>

			<Button
				type="button"
				onclick={generateStyles}
				disabled={optimizing}
				class="h-9 px-3.5 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE8] text-white cursor-pointer shadow-xs"
			>
				{#if optimizing}
					<Loader2 class="w-3.5 h-3.5 mr-1.5 animate-spin" />
					{t('mcop_menu_generating')}
				{:else}
					<Sparkles class="w-3.5 h-3.5 mr-1.5" />
					{t('ui_generate_6_styles')}
				{/if}
			</Button>
		</div>
	</div>

	<!-- Quick Optimizer Inputs -->
	<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
		<div>
			<label class="block text-[11px] font-bold text-slate-600 mb-1">
				{t('ui_product_item_name')}
			</label>
			<input
				type="text"
				bind:value={productName}
				placeholder={t('ui_e_g_special_kacchi_biryani')}
				class="w-full h-9 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
			/>
		</div>
		<div>
			<label class="block text-[11px] font-bold text-slate-600 mb-1">
				{t('ui_offer_discount_optional')}
			</label>
			<input
				type="text"
				bind:value={offerText}
				placeholder={t('ui_e_g_25_off_or_free_delivery')}
				class="w-full h-9 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
			/>
		</div>
	</div>

	<!-- AI Ad Poster Studio (16:9 Banner / 1:1 Square WebP Generator) -->
	<div class="rounded-xl border border-emerald-200/80 bg-white/80 p-3.5 space-y-3">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div class="flex items-center gap-1.5">
				<ImageIcon class="w-4 h-4 text-emerald-600" />
				<span class="text-xs font-black text-slate-900">AI Ad Poster Studio</span>
				<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800">WebP HD</span>
			</div>
			<Button
				type="button"
				size="sm"
				disabled={generatingPoster}
				onclick={generateAdPoster}
				class="h-8 px-3 rounded-xl text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer gap-1.5"
			>
				{#if generatingPoster}
					<Loader2 class="w-3.5 h-3.5 animate-spin" />
					Rendering Poster...
				{:else}
					<Sparkles class="w-3.5 h-3.5" />
					Generate & Apply Poster
				{/if}
			</Button>
		</div>

		<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
			<select
				bind:value={posterRatio}
				class="h-8 px-2.5 rounded-lg border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800"
			>
				<option value="16:9">16:9 Banner (1280×720)</option>
				<option value="1:1">1:1 Square (1080×1080)</option>
			</select>
			<select
				bind:value={posterPalette}
				class="h-8 px-2.5 rounded-lg border border-slate-200 bg-slate-50 text-xs font-semibold text-slate-800"
			>
				<option value="emerald">Emerald Brand</option>
				<option value="indigo">Indigo Pro</option>
				<option value="amber">Sunset Amber</option>
				<option value="rose">Crimson Rose</option>
				<option value="slate">Dark Slate</option>
			</select>
			<input
				type="text"
				bind:value={posterBadge}
				placeholder="Badge (e.g. 25% OFF)"
				class="h-8 px-2.5 rounded-lg border border-slate-200 bg-slate-50 text-xs text-slate-800"
			/>
		</div>
	</div>

	<!-- 6 Generated Style Cards -->
	{#if variants.length > 0}
		<div class="space-y-2.5 pt-1">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-bold text-slate-700">
					{t('ui_pick_any_optimized_style_below')}
				</span>
				{#if activeSource}
					<span class="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-[#5B4DFF]/10 text-[#5B4DFF]">
						{activeSource === 'gemini_ai' ? 'AI Optimized' : 'Smart Presets'}
					</span>
				{/if}
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
				{#each variants as v (v.style_id)}
					{@const isSelected = stylePreset === v.style_id}
					<button
						type="button"
						onclick={() => applyVariant(v)}
						class="group text-left rounded-2xl border overflow-hidden transition-all cursor-pointer flex flex-col justify-between bg-white {isSelected
							? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/25 shadow-md'
							: 'border-slate-200 hover:border-slate-300 hover:shadow-xs'}"
					>
						<div>
							<!-- Visual Image + Theme Header -->
							<div class="relative h-28 w-full overflow-hidden bg-gradient-to-br {v.theme_class}">
								{#if mediaUrl}
									<img
										src={resolveMediaUrl(mediaUrl)}
										alt={v.style_name}
										style="filter: {v.image_filter}"
										class="w-full h-full object-cover opacity-85 group-hover:scale-105 transition-transform duration-300"
										onerror={(e) => ((e.currentTarget as HTMLImageElement).style.display = 'none')}
									/>
									<div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/20 to-transparent"></div>
								{:else}
									<div class="w-full h-full flex items-center justify-center text-white/40">
										<ImageIcon class="w-7 h-7" />
									</div>
								{/if}

								<div class="absolute top-2 left-2 px-2 py-0.5 rounded-full bg-white/95 text-slate-900 text-[9px] font-black tracking-wide shadow-xs">
									{v.badge_text}
								</div>
								{#if isSelected}
									<div class="absolute top-2 right-2 w-5 h-5 rounded-full bg-[#00EB79] text-slate-950 flex items-center justify-center shadow-xs">
										<CheckCircle2 class="w-3.5 h-3.5" />
									</div>
								{/if}
								<div class="absolute bottom-2 left-2.5 right-2.5 flex items-center justify-between gap-2">
									<span class="text-[10px] font-bold text-white truncate">{v.style_name}</span>
									<span class="text-[9px] px-1.5 py-0.5 rounded bg-black/50 text-emerald-300 font-semibold shrink-0">
										{v.style_tag}
									</span>
								</div>
							</div>

							<!-- Copy Preview -->
							<div class="p-3 space-y-1.5">
								<div class="font-bold text-xs text-slate-900 line-clamp-2 leading-snug">
									{v.headline}
								</div>
								<p class="text-[11px] text-slate-500 line-clamp-2 leading-relaxed">
									{v.body}
								</p>
							</div>
						</div>

						<div class="px-3 pb-3 pt-1 flex items-center justify-between">
							<span class="px-2.5 py-1 rounded-lg text-[10px] font-bold {isSelected ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-700'}">
								{v.cta_text}
							</span>
							<span class="text-[10px] font-bold {isSelected ? 'text-[#5B4DFF]' : 'text-slate-400'}">
								{isSelected ? (t('ui_selected')) : (t('ui_use_style'))}
							</span>
						</div>
					</button>
				{/each}
			</div>
		</div>
	{/if}
</div>
