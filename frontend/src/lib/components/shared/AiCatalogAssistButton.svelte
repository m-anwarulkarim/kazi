<script lang="ts">
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Sparkles, Camera, Loader2, RotateCcw } from 'lucide-svelte';

	export type SpiceLevelValue = 'none' | 'mild' | 'medium' | 'hot' | 'extra_hot';

	export interface CatalogAssistResult {
		title: string;
		name_bn?: string;
		description: string;
		suggested_tags: string[];
		suggested_allergens: string[];
		suggested_spice_level?: SpiceLevelValue;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
		mode?: 'text' | 'vision' | 'hybrid';
	}

	let {
		entityType,
		currentTitle = '',
		currentDescription = '',
		currentTags = [],
		currentAllergens = [],
		currentSpiceLevel = 'none',
		imageUrl = '',
		serviceSlug = '',
		countryCode = '',
		onApply,
		onUndo
	}: {
		entityType: 'product' | 'category' | 'cuisine';
		currentTitle?: string;
		currentDescription?: string;
		currentTags?: string[];
		currentAllergens?: string[];
		currentSpiceLevel?: string;
		imageUrl?: string;
		serviceSlug?: string;
		countryCode?: string;
		onApply: (result: CatalogAssistResult) => void;
		onUndo?: () => void;
	} = $props();

	let loading = $state(false);
	let hintText = $state('');
	let fileInput = $state<HTMLInputElement | null>(null);
	let requestSeq = 0;
	let snapshot = $state<{
		title: string;
		description: string;
		tags: string[];
		allergens: string[];
		spiceLevel: string;
	} | null>(null);

	async function compressImageToBase64(file: File): Promise<string> {
		return new Promise((resolve, reject) => {
			const img = new Image();
			const objectUrl = URL.createObjectURL(file);
			img.onload = () => {
				try {
					const maxDim = 1024;
					let { width, height } = img;
					if (width > maxDim || height > maxDim) {
						if (width >= height) {
							height = Math.round((height * maxDim) / width);
							width = maxDim;
						} else {
							width = Math.round((width * maxDim) / height);
							height = maxDim;
						}
					}
					const canvas = document.createElement('canvas');
					canvas.width = Math.max(1, width);
					canvas.height = Math.max(1, height);
					const ctx = canvas.getContext('2d');
					if (!ctx) {
						reject(new Error('Canvas unavailable'));
						return;
					}
					ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
					resolve(canvas.toDataURL('image/jpeg', 0.82));
				} catch (err) {
					reject(err);
				} finally {
					URL.revokeObjectURL(objectUrl);
				}
			};
			img.onerror = () => {
				URL.revokeObjectURL(objectUrl);
				reject(new Error('Could not read selected image'));
			};
			img.src = objectUrl;
		});
	}

	async function runAssist(imageBase64?: string) {
		const rawText = [hintText.trim(), currentTitle.trim(), currentDescription.trim()]
			.filter(Boolean)
			.join(' — ');
		const cleanImageUrl = imageUrl.trim();
		if (!rawText && !cleanImageUrl && !imageBase64) {
			toast.error('Enter a few keywords, add a short hint, or pick a photo first');
			loading = false;
			return;
		}

		const seq = ++requestSeq;
		loading = true;
		const timeoutHandle = setTimeout(() => {
			if (seq === requestSeq && loading) {
				loading = false;
				toast.error('AI request timed out — please try again');
			}
		}, 30000);

		try {
			const res = await api.post<CatalogAssistResult>('/ai/catalog-assist', {
				entity_type: entityType,
				raw_text: rawText || undefined,
				image_url: !imageBase64 && cleanImageUrl ? cleanImageUrl : undefined,
				image_base64: imageBase64 || undefined,
				service_slug: serviceSlug || undefined,
				country_code: countryCode || undefined
			});

			if (seq !== requestSeq) return; // Stale request cancelled by Undo or newer run

			if (res.success && res.data) {
				snapshot = {
					title: currentTitle,
					description: currentDescription,
					tags: [...currentTags],
					allergens: [...currentAllergens],
					spiceLevel: currentSpiceLevel || 'none'
				};
				onApply({
					title: res.data.title || currentTitle,
					description: res.data.description || currentDescription,
					suggested_tags: Array.isArray(res.data.suggested_tags) ? res.data.suggested_tags : [],
					suggested_allergens: Array.isArray(res.data.suggested_allergens)
						? res.data.suggested_allergens
						: [],
					suggested_spice_level: res.data.suggested_spice_level,
					mode: res.data.mode
				});
				if (res.data.mode === 'vision') {
					toast.success('Generated title & description from photo');
				} else if (res.data.mode === 'hybrid') {
					toast.success('Generated title & description from photo + hint');
				} else {
					toast.success('Generated title & description from keywords');
				}
			} else {
				toast.error(res.error || res.message || 'AI assist failed');
			}
		} catch (err: any) {
			if (seq === requestSeq) {
				toast.error(err?.message || 'Could not reach AI catalog assistant');
			}
		} finally {
			clearTimeout(timeoutHandle);
			if (seq === requestSeq) {
				loading = false;
			}
		}
	}

	async function handlePhotoSelected(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		// Reset input immediately so selecting the same photo again always triggers onchange
		input.value = '';
		if (!file) return;
		loading = true;
		try {
			const dataUrl = await compressImageToBase64(file);
			await runAssist(dataUrl);
		} catch (err: any) {
			toast.error(err?.message || 'Failed to process photo');
			loading = false;
		}
	}

	function handleUndo() {
		if (!snapshot) return;
		// Cancel any in-flight request & reset input so user can immediately re-upload or re-run
		requestSeq++;
		loading = false;
		if (fileInput) fileInput.value = '';
		const prev = snapshot;
		snapshot = null;
		if (onUndo) {
			onUndo();
		} else {
			onApply({
				title: prev.title,
				description: prev.description,
				suggested_tags: prev.tags,
				suggested_allergens: prev.allergens,
				suggested_spice_level: (prev.spiceLevel as SpiceLevelValue) || 'none'
			});
		}
		toast.info('Restored previous values — ready for another AI run');
	}
	let hintPlaceholder = $derived.by(() => {
		const slug = (serviceSlug || '').toLowerCase().trim();
		const kind = String(entityType || '').toLowerCase();
		if (kind === 'category' || kind === 'brand') {
			if (slug.includes('pharm') || slug.includes('med') || slug.includes('health')) {
				return 'Optional hint (e.g. pain relief, vitamins, skincare)';
			}
			if (slug.includes('groc') || slug.includes('mart')) {
				return 'Optional hint (e.g. organic snacks, dairy, pantry)';
			}
			if (slug.includes('elec') || slug.includes('retail') || slug.includes('fashion')) {
				return 'Optional hint (e.g. audio, home care, apparel)';
			}
			return 'Optional hint (e.g. organic snacks, home care, audio)';
		}
		if (kind === 'cuisine') {
			return 'Optional hint (e.g. regional style, street food, fusion)';
		}
		if (slug.includes('pharm') || slug.includes('med') || slug.includes('health')) {
			return 'Optional hint (e.g. 500mg tablets, strip of 10, OTC)';
		}
		if (slug.includes('food') || slug.includes('rest') || slug.includes('cafe') || slug.includes('bak')) {
			return 'Optional hint (e.g. portion size, spice level, key ingredients)';
		}
		return 'Optional hint (e.g. brand, size, key feature)';
	});
</script>

<div class="inline-flex flex-wrap items-center gap-1.5">
	<input
		bind:this={fileInput}
		type="file"
		accept="image/*"
		class="hidden"
		onchange={handlePhotoSelected}
	/>

	<input
		type="text"
		bind:value={hintText}
		disabled={loading}
		placeholder={hintPlaceholder}
		class="h-8 w-44 sm:w-52 rounded-lg border border-slate-200 bg-white px-2.5 text-[11px] text-slate-700 placeholder:text-slate-400 focus:border-violet-400 focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
	/>

	<button
		type="button"
		disabled={loading}
		onclick={() => void runAssist()}
		title="Generate polished title & description using your keywords, hint, and/or image"
		class="inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-lg border border-violet-200 bg-violet-50 px-2.5 text-[11px] font-bold text-violet-700 transition hover:bg-violet-100 disabled:cursor-not-allowed disabled:opacity-60 dark:border-violet-500/30 dark:bg-violet-500/15 dark:text-violet-300 dark:hover:bg-violet-500/25"
	>
		{#if loading}
			<Loader2 class="h-3.5 w-3.5 animate-spin" />
			<span>Generating...</span>
		{:else}
			<Sparkles class="h-3.5 w-3.5" />
			<span>AI Write</span>
		{/if}
	</button>

	<button
		type="button"
		disabled={loading}
		onclick={() => {
			if (fileInput) fileInput.value = '';
			fileInput?.click();
		}}
		title="Pick a local photo (optionally with hint) to auto-identify and write title & description"
		class="inline-flex h-8 cursor-pointer items-center gap-1 rounded-lg border border-slate-200 bg-white px-2 text-[11px] font-semibold text-slate-700 transition hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-60 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
	>
		<Camera class="h-3.5 w-3.5 text-slate-500" />
		<span class="hidden sm:inline">From Photo</span>
	</button>

	{#if snapshot && !loading}
		<button
			type="button"
			onclick={handleUndo}
			title="Restore previous values and reset AI assist"
			class="inline-flex h-8 cursor-pointer items-center gap-1 rounded-lg border border-amber-200 bg-amber-50 px-2 text-[11px] font-semibold text-amber-700 transition hover:bg-amber-100 dark:border-amber-500/30 dark:bg-amber-500/15 dark:text-amber-300"
		>
			<RotateCcw class="h-3 w-3" />
			<span>Undo AI</span>
		</button>
	{/if}
</div>
