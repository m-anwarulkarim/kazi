<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';
	import { ChevronLeft, ChevronRight, Images } from 'lucide-svelte';

	let {
		images = [],
		alt = 'Product',
		heightClass = 'h-56 sm:h-64',
		roundedClass = 'rounded-2xl',
		showThumbnails = true
	}: {
		images?: (string | null | undefined)[];
		alt?: string;
		heightClass?: string;
		roundedClass?: string;
		showThumbnails?: boolean;
	} = $props();

	let activeIndex = $state(0);
	let touchStartX = $state<number | null>(null);

	const normalizedImages = $derived.by(() => {
		const list = (images || [])
			.map((u) => (typeof u === 'string' ? u.trim() : ''))
			.filter(Boolean);
		return list.length > 0 ? list : [PLACEHOLDER_IMG];
	});

	$effect(() => {
		if (activeIndex >= normalizedImages.length) {
			activeIndex = 0;
		}
	});

	function prev(e?: MouseEvent) {
		e?.stopPropagation();
		if (normalizedImages.length <= 1) return;
		activeIndex = (activeIndex - 1 + normalizedImages.length) % normalizedImages.length;
	}

	function next(e?: MouseEvent) {
		e?.stopPropagation();
		if (normalizedImages.length <= 1) return;
		activeIndex = (activeIndex + 1) % normalizedImages.length;
	}

	function handleTouchStart(e: TouchEvent) {
		if (normalizedImages.length <= 1) return;
		touchStartX = e.touches[0]?.clientX ?? null;
	}

	function handleTouchEnd(e: TouchEvent) {
		if (touchStartX === null || normalizedImages.length <= 1) return;
		const endX = e.changedTouches[0]?.clientX ?? touchStartX;
		const delta = endX - touchStartX;
		touchStartX = null;
		if (Math.abs(delta) < 36) return;
		if (delta < 0) next();
		else prev();
	}
</script>

<div class="space-y-2.5">
	<div
		class="relative w-full {heightClass} {roundedClass} overflow-hidden bg-slate-100 dark:bg-slate-800 border border-slate-200/80 dark:border-slate-700/80 select-none"
		ontouchstart={handleTouchStart}
		ontouchend={handleTouchEnd}
	>
		<img
			src={mediaUrl(normalizedImages[activeIndex] || PLACEHOLDER_IMG)}
			{alt}
			class="w-full h-full object-cover transition-opacity duration-200"
		/>

		{#if normalizedImages.length > 1}
			<button
				type="button"
				onclick={prev}
				aria-label="Previous image"
				class="absolute left-2.5 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-slate-950/65 hover:bg-slate-950/85 text-white flex items-center justify-center shadow-md backdrop-blur-xs transition-colors cursor-pointer"
			>
				<ChevronLeft class="w-4 h-4" />
			</button>
			<button
				type="button"
				onclick={next}
				aria-label="Next image"
				class="absolute right-2.5 top-1/2 -translate-y-1/2 w-8 h-8 rounded-full bg-slate-950/65 hover:bg-slate-950/85 text-white flex items-center justify-center shadow-md backdrop-blur-xs transition-colors cursor-pointer"
			>
				<ChevronRight class="w-4 h-4" />
			</button>

			<div class="absolute bottom-2.5 right-2.5 inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-slate-950/75 text-white text-[10px] font-bold backdrop-blur-xs">
				<Images class="w-3 h-3 text-[#00EB79]" />
				<span>{activeIndex + 1} / {normalizedImages.length}</span>
			</div>
		{/if}
	</div>

	{#if showThumbnails && normalizedImages.length > 1}
		<div class="flex items-center gap-2 overflow-x-auto pb-0.5">
			{#each normalizedImages as img, idx (img + idx)}
				<button
					type="button"
					onclick={() => (activeIndex = idx)}
					aria-label={`View image ${idx + 1}`}
					class="relative w-14 h-14 rounded-xl overflow-hidden shrink-0 border-2 transition-all cursor-pointer {idx === activeIndex
						? 'border-[#00EB79] ring-2 ring-[#00EB79]/25 opacity-100'
						: 'border-slate-200 dark:border-slate-700 opacity-70 hover:opacity-100'}"
				>
					<img src={mediaUrl(img)} alt={`${alt} ${idx + 1}`} class="w-full h-full object-cover" />
				</button>
			{/each}
		</div>
	{/if}
</div>
