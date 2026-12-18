<script lang="ts">
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Camera,
		Upload,
		Sparkles,
		ShieldAlert,
		ShoppingBag,
		Loader2,
		ArrowLeft,
		CheckCircle2,
		Image as ImageIcon
	} from 'lucide-svelte';

	interface PhotoMatch {
		product_id: string;
		merchant_id: string;
		merchant_name: string;
		name: string;
		name_bn?: string;
		description?: string;
		price_bdt: number;
		image_url?: string;
		allergens: string[];
		matched_allergens: string[];
		has_allergen_conflict: boolean;
	}

	interface VisionResult {
		detected_dish: string;
		detected_dish_bn: string;
		category: string;
		keywords: string[];
		possible_allergens: string[];
		confidence: number;
		vision_mode: string;
		hard_block_enabled: boolean;
		matches: PhotoMatch[];
	}

	let isBn = $derived(i18n.isBangla);
	let previewUrl = $state('');
	let imageBase64 = $state('');
	let imageMime = $state('image/jpeg');
	let hint = $state('');
	let analyzing = $state(false);
	let result = $state<VisionResult | null>(null);
	let fileInput: HTMLInputElement | null = null;

	async function resizeImageToDataUrl(file: File): Promise<{ dataUrl: string; mime: string }> {
		return new Promise((resolve, reject) => {
			const reader = new FileReader();
			reader.onerror = () => reject(new Error('Failed to read image'));
			reader.onload = () => {
				const rawUrl = String(reader.result || '');
				const img = new window.Image();
				img.onerror = () => resolve({ dataUrl: rawUrl, mime: file.type || 'image/jpeg' });
				img.onload = () => {
					const maxDim = 960;
					let { width, height } = img;
					if (width > maxDim || height > maxDim) {
						const ratio = Math.min(maxDim / width, maxDim / height);
						width = Math.round(width * ratio);
						height = Math.round(height * ratio);
					}
					const canvas = document.createElement('canvas');
					canvas.width = width;
					canvas.height = height;
					const ctx = canvas.getContext('2d');
					if (!ctx) {
						resolve({ dataUrl: rawUrl, mime: file.type || 'image/jpeg' });
						return;
					}
					ctx.drawImage(img, 0, 0, width, height);
					resolve({ dataUrl: canvas.toDataURL('image/jpeg', 0.82), mime: 'image/jpeg' });
				};
				img.src = rawUrl;
			};
			reader.readAsDataURL(file);
		});
	}

	async function handleFileSelect(e: Event) {
		const target = e.currentTarget as HTMLInputElement;
		const file = target.files?.[0];
		if (!file) return;
		if (!file.type.startsWith('image/')) {
			toast.error(t('p4_please_select_an_image_file'));
			return;
		}
		try {
			const { dataUrl, mime } = await resizeImageToDataUrl(file);
			previewUrl = dataUrl;
			imageBase64 = dataUrl;
			imageMime = mime;
			result = null;
		} catch {
			toast.error(t('p4_failed_to_process_image'));
		}
	}

	async function analyzePhoto() {
		if (!auth.isLoggedIn) {
			toast.error(t('p4_please_sign_in_to_use_ai'));
			return;
		}
		if (!imageBase64) {
			toast.error(t('p4_please_upload_or_capture_a_photo'));
			return;
		}
		analyzing = true;
		try {
			const res = await api.post<VisionResult>('/ai/photo-order', {
				image_base64: imageBase64,
				mime_type: imageMime,
				hint: hint.trim()
			});
			if (res.success && res.data) {
				result = res.data;
				toast.success(t('p4_photo_analyzed_successfully'));
			} else {
				toast.error(res.error || 'Vision analysis failed');
			}
		} catch {
			toast.error(t('p4_failed_to_analyze_image'));
		} finally {
			analyzing = false;
		}
	}

	function addMatchToCart(m: PhotoMatch) {
		if (m.has_allergen_conflict && result?.hard_block_enabled) {
			toast.error(
				t('p4_allergen_guard_blocked_p0_contains_p1', { p0: m.name, p1: m.matched_allergens.join(', ') })
			);
			return;
		}
		const ok = cart.addItem(
			m.merchant_id,
			m.merchant_name,
			{ id: m.product_id, name: isBn && m.name_bn ? m.name_bn : m.name, price: m.price_bdt },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			isFoodVertical((m as any).business_type || (m as any).vertical || 'restaurant')
		);
		if (ok) toast.success(t('p4_p0_added_to_cart', { p0: m.name }));
	}
</script>

<svelte:head>
	<title>{t('p4_ai_photo_to_order_kazi')}</title>
</svelte:head>

<div class="max-w-5xl mx-auto px-4 sm:px-6 py-8 space-y-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div class="flex items-center gap-3">
			<a href="/ai/assistant">
				<Button variant="outline" size="icon" class="rounded-xl h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-white flex items-center gap-2">
					<Camera class="w-6 h-6 text-[#00EB79]" />
					<span>{t('p4_ai_photo_to_order_gemini_vision')}</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('p4_snap_or_upload_any_dish_or')}
				</p>
			</div>
		</div>
		<a href="/subscriptions" class="text-xs font-bold px-3.5 py-2 rounded-xl bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-[#00EB79] border border-emerald-200 dark:border-emerald-800/50">
			{t('p4_view_subscription_boxes')}
		</a>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
		<Card class="lg:col-span-5 rounded-3xl border-slate-200/80 dark:border-slate-800 shadow-sm">
			<CardContent class="p-5 sm:p-6 space-y-4">
				<input
					bind:this={fileInput}
					type="file"
					accept="image/*"
					capture="environment"
					onchange={handleFileSelect}
					class="hidden"
				/>

				{#if previewUrl}
					<div class="relative rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800 aspect-[4/3]">
						<img src={previewUrl} alt="Uploaded food preview" class="w-full h-full object-cover" />
						<button
							type="button"
							onclick={() => fileInput?.click()}
							class="absolute bottom-3 right-3 px-3 py-1.5 rounded-xl bg-black/70 text-white text-xs font-bold hover:bg-black cursor-pointer"
						>
							{t('p4_change_photo')}
						</button>
					</div>
				{:else}
					<button
						type="button"
						onclick={() => fileInput?.click()}
						class="w-full aspect-[4/3] rounded-2xl border-2 border-dashed border-slate-300 dark:border-slate-700 hover:border-[#00EB79] bg-slate-50 dark:bg-slate-800/40 flex flex-col items-center justify-center gap-3 p-6 text-center cursor-pointer transition-colors"
					>
						<div class="w-14 h-14 rounded-2xl bg-[#00EB79]/15 flex items-center justify-center text-[#00c766]">
							<Upload class="w-7 h-7" />
						</div>
						<div>
							<p class="text-sm font-black text-slate-900 dark:text-white">
								{t('p4_upload_dish_photo_or_open_camera')}
							</p>
							<p class="text-xs text-slate-500 mt-1">JPG, PNG or WebP · Max 6MB</p>
						</div>
					</button>
				{/if}

				<div class="space-y-1.5">
					<label for="photo-hint" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						{t('p4_optional_hint_e_g_kacchi_burger')}
					</label>
					<input
						id="photo-hint"
						type="text"
						bind:value={hint}
						placeholder={t('p4_optional_dish_hint')}
						class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs sm:text-sm text-slate-900 dark:text-white focus:outline-none focus:border-[#00EB79]"
					/>
				</div>

				<Button
					type="button"
					onclick={analyzePhoto}
					disabled={analyzing || !imageBase64}
					class="w-full h-11 rounded-xl bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-black text-sm gap-2 cursor-pointer"
				>
					{#if analyzing}
						<Loader2 class="w-4 h-4 animate-spin" />
						<span>{t('p4_analyzing_dish_with_vision_ai')}</span>
					{:else}
						<Sparkles class="w-4 h-4" />
						<span>{t('p4_detect_dish_find_matches')}</span>
					{/if}
				</Button>
			</CardContent>
		</Card>

		<div class="lg:col-span-7 space-y-4">
			{#if !result}
				<Card class="rounded-3xl border-slate-200/80 dark:border-slate-800">
					<CardContent class="py-16 text-center space-y-3">
						<ImageIcon class="w-12 h-12 mx-auto text-slate-300 dark:text-slate-600" />
						<h2 class="text-base font-bold text-slate-900 dark:text-white">
							{t('p4_visual_menu_grocery_recognition')}
						</h2>
						<p class="text-xs text-slate-500 max-w-md mx-auto">
							{t('p4_upload_a_food_or_grocery_photo')}
						</p>
					</CardContent>
				</Card>
			{:else}
				<div class="rounded-3xl p-5 bg-gradient-to-br from-emerald-950 to-slate-900 text-white border border-[#00EB79]/30 space-y-3">
					<div class="flex items-start justify-between gap-3 flex-wrap">
						<div>
							<span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full bg-[#00EB79]/20 text-[#00EB79]">
								<Sparkles class="w-3 h-3" />
								{result.vision_mode === 'gemini_vision' ? 'Gemini Multimodal Vision' : 'Smart Match'}
							</span>
							<h2 class="text-lg sm:text-xl font-black mt-2">{isBn ? result.detected_dish_bn : result.detected_dish}</h2>
							<p class="text-xs text-slate-300">{result.detected_dish} · {Math.round((result.confidence || 0.75) * 100)}% confidence</p>
						</div>
						<div class="flex flex-wrap gap-1.5">
							{#each result.possible_allergens || [] as pa}
								<span class="px-2 py-0.5 rounded-lg bg-rose-500/20 border border-rose-400/40 text-rose-200 text-[10px] font-bold">
									{pa}
								</span>
							{/each}
						</div>
					</div>
				</div>

				<div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
					{#each result.matches as m}
						<div class={`rounded-2xl p-4 bg-white dark:bg-slate-900 border shadow-xs flex flex-col justify-between gap-3 ${m.has_allergen_conflict ? 'border-rose-300 dark:border-rose-800' : 'border-slate-200 dark:border-slate-800'}`}>
							<div class="flex gap-3">
								{#if m.image_url}
									<img src={m.image_url} alt={m.name} class="w-16 h-16 rounded-xl object-cover shrink-0 bg-slate-100" />
								{:else}
									<div class="w-16 h-16 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0 text-slate-400">
										<ShoppingBag class="w-5 h-5" />
									</div>
								{/if}
								<div class="min-w-0 flex-1">
									<p class="text-[11px] font-bold text-[#00c766] truncate">{m.merchant_name}</p>
									<h3 class="text-sm font-black text-slate-900 dark:text-white truncate">{isBn && m.name_bn ? m.name_bn : m.name}</h3>
									<p class="text-sm font-black text-slate-800 dark:text-slate-100 mt-1">{formatPrice(m.price_bdt)}</p>
								</div>
							</div>

							{#if m.has_allergen_conflict}
								<div class="px-2.5 py-1.5 rounded-xl bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-800 text-[11px] font-bold text-rose-700 dark:text-rose-300 flex items-center gap-1.5">
									<ShieldAlert class="w-3.5 h-3.5 shrink-0" />
									<span>{t('p4_allergen')} {m.matched_allergens.join(', ')}</span>
								</div>
							{:else if m.allergens?.length > 0}
								<p class="text-[10px] text-slate-400">Tags: {m.allergens.join(', ')}</p>
							{:else}
								<p class="text-[10px] text-emerald-600 dark:text-emerald-400 flex items-center gap-1 font-semibold">
									<CheckCircle2 class="w-3 h-3" /> {t('p4_safe_for_your_profile')}
								</p>
							{/if}

							<Button
								type="button"
								onclick={() => addMatchToCart(m)}
								disabled={m.has_allergen_conflict && result?.hard_block_enabled}
								class={`w-full h-9 rounded-xl text-xs font-bold cursor-pointer ${
									m.has_allergen_conflict && result?.hard_block_enabled
										? 'bg-rose-100 text-rose-700 dark:bg-rose-950 dark:text-rose-300'
										: 'bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D]'
								}`}
							>
								{#if m.has_allergen_conflict && result?.hard_block_enabled}
									{t('p4_blocked_by_guard')}
								{:else}
									{t('p4_add_to_cart')}
								{/if}
							</Button>
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</div>
</div>
