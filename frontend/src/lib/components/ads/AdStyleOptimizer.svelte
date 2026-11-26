<script lang="ts">
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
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
				toast.success(isBn ? 'ইমেজ অপটিমাইজ ও আপলোড সম্পন্ন হয়েছে!' : 'Image optimized & uploaded!');
			} else {
				throw new Error(res.message || 'Upload failed');
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'ইমেজ আপলোড ব্যর্থ হয়েছে' : 'Failed to upload image'));
		} finally {
			uploadingImage = false;
			if (fileInput) fileInput.value = '';
		}
	}

	async function generateStyles() {
		if (!headline.trim() && !body.trim() && !productName.trim()) {
			toast.error(isBn ? 'অপটিমাইজ করতে অন্তত প্রোডাক্ট বা শিরোনাম লিখুন' : 'Enter a product name or headline first');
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
					isBn
						? `${variants.length}টি অপটিমাইজড অ্যাড স্টাইল তৈরি হয়েছে!`
						: `${variants.length} optimized ad styles generated!`
				);
			}
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'স্টাইল জেনারেট ব্যর্থ হয়েছে' : 'Failed to generate ad styles'));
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
			toast.success(isBn ? `"${v.style_name}" স্টাইল সিলেক্ট করা হয়েছে` : `Selected "${v.style_name}" style`);
		}
	}
</script>

<div class="rounded-2xl border border-[#5B4DFF]/20 bg-gradient-to-br from-[#5B4DFF]/[0.04] via-white to-emerald-500/[0.04] p-4 sm:p-5 space-y-4">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div>
			<h3 class="text-sm font-black text-slate-900 flex items-center gap-1.5">
				<Wand2 class="w-4 h-4 text-[#5B4DFF]" />
				{isBn ? 'AI কনটেন্ট ও ইমেজ অপটিমাইজার (৬টি স্টাইল)' : 'AI Content & Image Optimizer (6 Styles)'}
			</h3>
			<p class="text-[11px] text-slate-500 mt-0.5">
				{isBn
					? 'আপনার ছবি ও লেখা দিন — সিস্টেম অটোমেটিক ৫–৬টি আকর্ষণীয় স্টাইলে অপটিমাইজ করে দেখাবে।'
					: 'Upload an image and enter basic text — AI will optimize and preview 6 distinct styles.'}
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
					{isBn ? 'অপটিমাইজ হচ্ছে...' : 'Optimizing...'}
				{:else}
					<Upload class="w-3.5 h-3.5 mr-1.5 text-[#5B4DFF]" />
					{isBn ? 'ছবি অপটিমাইজ ও আপলোড' : 'Optimize & Upload Image'}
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
					{isBn ? 'তৈরি হচ্ছে...' : 'Generating...'}
				{:else}
					<Sparkles class="w-3.5 h-3.5 mr-1.5" />
					{isBn ? '৬টি স্টাইল তৈরি করুন' : 'Generate 6 Styles'}
				{/if}
			</Button>
		</div>
	</div>

	<!-- Quick Optimizer Inputs -->
	<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
		<div>
			<label class="block text-[11px] font-bold text-slate-600 mb-1">
				{isBn ? 'প্রোডাক্ট / আইটেমের নাম' : 'Product / Item Name'}
			</label>
			<input
				type="text"
				bind:value={productName}
				placeholder={isBn ? 'যেমন: স্পেশাল কাচ্চি বিরিয়ানি' : 'e.g. Special Kacchi Biryani'}
				class="w-full h-9 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
			/>
		</div>
		<div>
			<label class="block text-[11px] font-bold text-slate-600 mb-1">
				{isBn ? 'অফার / ডিসকাউন্ট (ঐচ্ছিক)' : 'Offer / Discount (optional)'}
			</label>
			<input
				type="text"
				bind:value={offerText}
				placeholder={isBn ? 'যেমন: ২৫% ছাড় বা ফ্রি ডেলিভারি' : 'e.g. 25% OFF or Free Delivery'}
				class="w-full h-9 px-3 rounded-xl border border-slate-200 bg-white text-xs text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
			/>
		</div>
	</div>

	<!-- 6 Generated Style Cards -->
	{#if variants.length > 0}
		<div class="space-y-2.5 pt-1">
			<div class="flex items-center justify-between">
				<span class="text-[11px] font-bold text-slate-700">
					{isBn ? 'যেকোনো একটি অপটিমাইজড স্টাইল বেছে নিন:' : 'Pick any optimized style below:'}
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
										src={mediaUrl}
										alt={v.style_name}
										style="filter: {v.image_filter}"
										class="w-full h-full object-cover opacity-85 group-hover:scale-105 transition-transform duration-300"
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
								{isSelected ? (isBn ? 'নির্বাচিত' : 'Selected') : (isBn ? 'সিলেক্ট করুন' : 'Use Style')}
							</span>
						</div>
					</button>
				{/each}
			</div>
		</div>
	{/if}
</div>
