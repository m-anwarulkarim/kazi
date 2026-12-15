<script lang="ts">
	import { onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { resizeImageFile } from '$lib/utils/image-resize';
	import CameraOrFilePicker from '$lib/components/shared/CameraOrFilePicker.svelte';
	import { toast } from 'svelte-sonner';
	import { Search, Camera, Mic, Loader2, ArrowRight, Sparkles, X } from 'lucide-svelte';

	let query = $state('');
	let cameraOpen = $state(false);
	let analyzingPhoto = $state(false);
	let placeholderIdx = $state(0);
	let inputEl = $state<HTMLInputElement | null>(null);

	const QUICK_SCOPES = $derived.by(() =>
		i18n.isBangla
			? [
					{ label: 'খাবার', q: 'food' },
					{ label: 'গ্রোসারি', q: 'grocery' },
					{ label: 'ফার্মেসি', q: 'pharmacy' },
					{ label: 'ইলেকট্রনিক্স', q: 'electronics' },
					{ label: 'ফ্যাশন', q: 'fashion' },
					{ label: 'ভেরিফায়েড সোর্সিং', q: 'global sourcing' }
				]
			: [
					{ label: 'Food', q: 'food' },
					{ label: 'Grocery', q: 'grocery' },
					{ label: 'Pharmacy', q: 'pharmacy' },
					{ label: 'Electronics', q: 'electronics' },
					{ label: 'Fashion', q: 'fashion' },
					{ label: 'Global Sourcing', q: 'global sourcing' }
				]
	);

	const cp = $derived(getCountryPlaceholders(country.code || 'BD'));

	// Country-aware cycling placeholders across ALL verticals (zero BD-only hardcodes on GB/US/AE/SA)
	const PLACEHOLDERS = $derived.by(() => {
		const cc = (cp.code || country.code || 'BD').toUpperCase();
		const isBn = i18n.isBangla;
		if (isBn) {
			return [
				'যেকোনো পণ্য, খাবার, ওষুধ, টিভি বক্স বা গ্রোসারি খুঁজুন...',
				'ছবি তুলে বা ভয়েসে বলুন — টিভি বক্স, হেডফোন, জুতা, ক্রিম...',
				`${cp.city}-এ খাবার, ফার্মেসি, ইলেকট্রনিক্স ও ভেরিফায়েড সোর্সিং...`
			];
		}
		if (cc === 'GB') {
			return [
				`Search Bento Box, Sony headphones, milk, paracetamol in ${cp.city}...`,
				'Search iPhone 16, Android TV Box, sneakers, skincare, groceries...',
				'Snap a photo or speak to find any product across the UK...'
			];
		}
		if (cc === 'US' || cc === 'CA') {
			return [
				`Search tacos, Sony headphones, groceries, pain relief in ${cp.city}...`,
				'Search iPhone 16, Android TV Box, sneakers, skincare, coffee...',
				'Snap a photo or speak to find any product nearby...'
			];
		}
		if (cc === 'AE' || cc === 'SA') {
			return [
				`Search shawarma, iPhone 16, skincare, groceries in ${cp.city}...`,
				'Search Android TV Box, pharmacy, electronics, fashion...',
				'Snap a photo or speak to find any product nearby...'
			];
		}
		if (cc === 'BD') {
			return [
				'Search Kacchi Biryani, Napa Extra, Android TV Box, milk...',
				'Search iPhone 16, headphones, sneakers, Olay cream, groceries...',
				`Snap a photo or speak to find anything in ${cp.city}...`
			];
		}
		return [
			'Search dishes, electronics, medicines, groceries, fashion...',
			'Search Android TV Box, headphones, sneakers, skincare...',
			'Snap a photo or speak to find any product on KAZI...'
		];
	});

	const activePlaceholder = $derived(PLACEHOLDERS[placeholderIdx % PLACEHOLDERS.length]);

	let phTimer: ReturnType<typeof setInterval> | null = null;
	if (typeof window !== 'undefined') {
		phTimer = setInterval(() => {
			placeholderIdx = (placeholderIdx + 1) % 3;
		}, 3600);
	}

	onDestroy(() => {
		if (phTimer) clearInterval(phTimer);
	});

	function submitSearch(raw?: string) {
		const q = (raw ?? query).trim();
		if (!q) {
			void goto('/search');
			return;
		}
		void goto(`/search?q=${encodeURIComponent(q)}`);
	}

	function handleFormSubmit(e: SubmitEvent) {
		e.preventDefault();
		submitSearch();
	}

	function handleVoiceClick() {
		searchModal.openWithVoice();
	}

	async function handlePhotoSelected(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error(t('please_upload_an_image_file_jpg_png_webp'));
			return;
		}
		analyzingPhoto = true;
		try {
			const resized = await resizeImageFile(file);
			const fd = new FormData();
			fd.append('image', resized);
			const res = await fetch(
				`/api/v1/restaurants/search/image?lat=${userLocation.lat}&lng=${userLocation.lng}`,
				{ method: 'POST', body: fd }
			);
			const json = await res.json().catch(() => null);
			const data = json?.data;
			const detected: string[] =
				Array.isArray(data?.detected_items) && data.detected_items.length > 0
					? data.detected_items
					: Array.isArray(data?.detected_foods)
						? data.detected_foods
						: [];
			const q = (data?.query_used || detected[0] || '').trim();
			if (res.ok && q && !data?.is_fallback) {
				query = q;
				toast.success(i18n.isBangla ? `শনাক্ত করা হয়েছে: ${q}` : `AI identified: ${q}`);
				submitSearch(q);
			} else {
				toast.error(
					i18n.isBangla
						? 'পণ্যটি স্পষ্টভাবে চেনা যায়নি — আরও পরিষ্কার ছবি তুলে চেষ্টা করুন'
						: 'Could not identify the product or item — try a clearer photo'
				);
			}
		} catch {
			toast.error(
				i18n.isBangla
					? 'ছবি দিয়ে সার্চ করা যায়নি — আবার চেষ্টা করুন'
					: 'Visual search failed — please try again'
			);
		} finally {
			analyzingPhoto = false;
		}
	}
</script>

<form
	onsubmit={handleFormSubmit}
	class="w-full max-w-[700px] mx-auto mb-6 sm:mb-8 px-1"
	role="search"
	aria-label="Universal KAZI Search"
>
	<!-- Outer Luminous Halo + Gradient Double-Bezel Pill -->
	<div class="group relative w-full">
		<!-- Ambient soft emerald/teal aura -->
		<div
			class="pointer-events-none absolute -inset-1.5 rounded-full bg-gradient-to-r from-[#00EB79]/40 via-emerald-300/20 to-teal-400/35 blur-xl opacity-50 transition-all duration-500 group-hover:opacity-80 group-focus-within:opacity-100 group-focus-within:blur-2xl"
			aria-hidden="true"
		></div>

		<!-- 1.5px metallic-glass gradient bezel -->
		<div
			class="relative rounded-full p-[1.5px] bg-gradient-to-r from-[#00EB79]/75 via-white/30 to-emerald-300/55 transition-all duration-300 group-focus-within:from-[#00EB79] group-focus-within:via-[#7CFFB9]/80 group-focus-within:to-[#00EB79]"
		>
			<div
				class="relative flex items-center gap-1.5 sm:gap-2.5 w-full h-13 sm:h-[60px] rounded-full bg-[#061A13]/88 backdrop-blur-2xl px-2 sm:px-2.5 shadow-[0_24px_60px_-12px_rgba(0,0,0,0.75),inset_0_1px_0_rgba(255,255,255,0.16)]"
			>
				<!-- Leading AI Search Badge -->
				<div
					class="w-9 h-9 sm:w-10 sm:h-10 rounded-full bg-[#00EB79]/12 border border-[#00EB79]/25 flex items-center justify-center text-[#00EB79] shrink-0 transition-transform duration-300 group-focus-within:scale-105 group-focus-within:bg-[#00EB79]/20"
				>
					{#if analyzingPhoto}
						<Loader2 class="w-4 h-4 sm:w-[18px] sm:h-[18px] animate-spin text-[#00EB79]" />
					{:else}
						<Search class="w-4 h-4 sm:w-[18px] sm:h-[18px]" strokeWidth={2.25} />
					{/if}
				</div>

				<!-- Main Input -->
				<input
					bind:this={inputEl}
					type="search"
					bind:value={query}
					disabled={analyzingPhoto}
					placeholder={analyzingPhoto
						? i18n.isBangla
							? 'KAZI AI ছবি বিশ্লেষণ করছে...'
							: 'Analyzing photo with KAZI AI...'
						: activePlaceholder}
					class="flex-1 min-w-0 bg-transparent text-white placeholder:text-white/55 text-[13px] sm:text-[15px] font-medium tracking-[-0.01em] outline-none py-2 px-1 [&::-webkit-search-cancel-button]:hidden"
				/>

				<!-- Clear button when typing -->
				{#if query.trim().length > 0 && !analyzingPhoto}
					<button
						type="button"
						onclick={() => {
							query = '';
							inputEl?.focus();
						}}
						aria-label="Clear search"
						class="w-7 h-7 rounded-full flex items-center justify-center text-white/55 hover:text-white hover:bg-white/10 transition-colors cursor-pointer shrink-0"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}

				<!-- Subtle vertical divider -->
				<div class="hidden sm:block h-6 w-px bg-white/12 shrink-0" aria-hidden="true"></div>

				<!-- Multimodal Controls + Flagship CTA -->
				<div class="flex items-center gap-1.5 shrink-0">
					<button
						type="button"
						onclick={() => (cameraOpen = true)}
						disabled={analyzingPhoto}
						title={i18n.isBangla ? 'ছবি তুলে বা আপলোড করে খুঁজুন' : 'Visual AI Search — Photo or Image'}
						aria-label={i18n.isBangla ? 'ছবি তুলে বা আপলোড করে খুঁজুন' : 'Visual AI Search — Photo or Image'}
						class="h-9 w-9 sm:h-10 sm:w-10 rounded-full flex items-center justify-center bg-white/[0.07] hover:bg-[#00EB79]/18 border border-white/12 hover:border-[#00EB79]/50 text-white/85 hover:text-[#00EB79] transition-all duration-200 hover:scale-105 active:scale-95 cursor-pointer shrink-0"
					>
						<Camera class="w-4 h-4" />
					</button>

					<button
						type="button"
						onclick={handleVoiceClick}
						disabled={analyzingPhoto}
						title={i18n.isBangla ? 'ভয়েস দিয়ে খুঁজুন' : 'Voice Search'}
						aria-label={i18n.isBangla ? 'ভয়েস দিয়ে খুঁজুন' : 'Voice Search'}
						class="h-9 w-9 sm:h-10 sm:w-10 rounded-full flex items-center justify-center bg-white/[0.07] hover:bg-[#00EB79]/18 border border-white/12 hover:border-[#00EB79]/50 text-white/85 hover:text-[#00EB79] transition-all duration-200 hover:scale-105 active:scale-95 cursor-pointer shrink-0"
					>
						<Mic class="w-4 h-4" />
					</button>

					<button
						type="submit"
						disabled={analyzingPhoto}
						class="group/btn h-9 sm:h-11 px-3.5 sm:px-5 rounded-full bg-gradient-to-r from-[#00EB79] via-[#1AF58D] to-[#00D676] hover:from-[#12F586] hover:to-[#00E07C] text-[#041811] font-black text-xs sm:text-sm inline-flex items-center justify-center gap-1.5 shadow-[0_6px_24px_rgba(0,235,121,0.42)] hover:shadow-[0_8px_32px_rgba(0,235,121,0.65)] active:scale-[0.97] transition-all duration-200 cursor-pointer shrink-0"
					>
						<span class="hidden sm:inline tracking-tight">{i18n.isBangla ? 'খুঁজুন' : 'Search'}</span>
						<ArrowRight class="w-4 h-4 transition-transform duration-200 group-hover/btn:translate-x-0.5" strokeWidth={2.5} />
					</button>
				</div>
			</div>
		</div>
	</div>

	<!-- Subtle Interactive Quick-Vertical Discovery Strip -->
	<div class="mt-3 w-full flex flex-wrap items-center justify-center gap-1.5 sm:gap-2 px-2">
		<span class="inline-flex items-center gap-1 text-[10px] sm:text-[11px] font-bold text-[#00EB79]/90 mr-0.5 shrink-0">
			<Sparkles class="w-3 h-3 shrink-0" />
			<span>AI</span>
		</span>
		{#each QUICK_SCOPES as item}
			<button
				type="button"
				onclick={() => submitSearch(item.q)}
				class="shrink-0 whitespace-nowrap px-2.5 py-0.5 rounded-full text-[10px] sm:text-[11px] font-medium text-white/75 hover:text-white bg-white/[0.06] hover:bg-[#00EB79]/18 border border-white/10 hover:border-[#00EB79]/40 backdrop-blur-md transition-all duration-200 cursor-pointer"
			>
				{item.label}
			</button>
		{/each}
	</div>
</form>

<CameraOrFilePicker bind:open={cameraOpen} onSelectFile={(f) => void handlePhotoSelected(f)} />
