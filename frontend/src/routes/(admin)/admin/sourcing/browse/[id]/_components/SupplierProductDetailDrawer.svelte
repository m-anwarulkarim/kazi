<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import {
		X,
		ExternalLink,
		Package,
		Plus,
		CheckCircle2,
		Loader2,
		ChevronLeft,
		ChevronRight,
		Images
	} from 'lucide-svelte';

	export interface BrowsedDetailItem {
		title: string;
		description: string;
		price_minor: number;
		currency: string;
		image_url: string;
		image_urls?: string[];
		specs?: string[];
		product_url: string;
		sku: string;
		brand: string;
		in_stock: boolean;
	}

	interface Props {
		item: BrowsedDetailItem | null;
		titleValue: string;
		priceValue: string;
		descValue: string;
		saving: boolean;
		saved: boolean;
		destinationLabel: string;
		onTitleChange: (v: string) => void;
		onPriceChange: (v: string) => void;
		onDescChange: (v: string) => void;
		onSave: () => void;
		onClose: () => void;
	}

	let {
		item,
		titleValue,
		priceValue,
		descValue,
		saving,
		saved,
		destinationLabel,
		onTitleChange,
		onPriceChange,
		onDescChange,
		onSave,
		onClose
	}: Props = $props();

	let activeImgIdx = $state(0);

	const gallery = $derived.by(() => {
		if (!item) return [] as string[];
		const list = Array.isArray(item.image_urls) && item.image_urls.length > 0 ? item.image_urls : item.image_url ? [item.image_url] : [];
		return list.filter(Boolean);
	});

	$effect(() => {
		void item?.product_url;
		activeImgIdx = 0;
	});

	function prevImg() {
		if (gallery.length <= 1) return;
		activeImgIdx = (activeImgIdx - 1 + gallery.length) % gallery.length;
	}

	function nextImg() {
		if (gallery.length <= 1) return;
		activeImgIdx = (activeImgIdx + 1) % gallery.length;
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if (!item) return;
		if (e.key === 'Escape') onClose();
		if (e.key === 'ArrowLeft') prevImg();
		if (e.key === 'ArrowRight') nextImg();
	}}
/>

{#if item}
	<div class="fixed inset-0 z-[1200] flex justify-end">
		<button type="button" aria-label="Close product details" onclick={onClose} class="fixed inset-0 bg-slate-950/45 backdrop-blur-[1px]"></button>

		<aside class="relative z-10 flex h-full w-full max-w-lg flex-col border-l border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 shadow-2xl">
			<div class="flex items-center justify-between border-b border-slate-200 dark:border-slate-800 px-4 py-3">
				<div class="flex items-center gap-2 min-w-0">
					<Images class="h-4 w-4 text-[#5B4DFF] shrink-0" />
					<h3 class="text-sm font-black text-slate-900 dark:text-white truncate">Product Details &amp; Gallery</h3>
					{#if gallery.length > 0}
						<Badge variant="outline" class="text-[10px] shrink-0">{activeImgIdx + 1} / {gallery.length} photos</Badge>
					{/if}
				</div>
				<div class="flex items-center gap-1.5 shrink-0">
					{#if item.product_url}
						<a
							href={item.product_url}
							target="_blank"
							rel="noopener noreferrer"
							class="inline-flex h-7 items-center gap-1 rounded-lg border border-slate-200 dark:border-slate-700 px-2 text-[11px] font-bold text-slate-600 dark:text-slate-300 hover:text-[#5B4DFF]"
						>
							<ExternalLink class="h-3 w-3" /> Original
						</a>
					{/if}
					<Button type="button" size="sm" variant="ghost" onclick={onClose} class="h-7 w-7 p-0 cursor-pointer">
						<X class="h-4 w-4" />
					</Button>
				</div>
			</div>

			<div class="flex-1 overflow-y-auto p-4 space-y-4">
				<!-- Main Image Viewer -->
				<div class="relative aspect-[4/3] rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900 flex items-center justify-center overflow-hidden">
					{#if gallery[activeImgIdx]}
						<img src={gallery[activeImgIdx]} alt={titleValue} class="h-full w-full object-contain p-3" />
					{:else}
						<Package class="h-12 w-12 text-slate-300 dark:text-slate-700" />
					{/if}
					{#if gallery.length > 1}
						<button
							type="button"
							onclick={prevImg}
							aria-label="Previous photo"
							class="absolute left-2 top-1/2 -translate-y-1/2 h-8 w-8 rounded-full bg-white/90 dark:bg-slate-900/90 border border-slate-200 dark:border-slate-700 flex items-center justify-center shadow-sm cursor-pointer hover:text-[#5B4DFF]"
						>
							<ChevronLeft class="h-4 w-4" />
						</button>
						<button
							type="button"
							onclick={nextImg}
							aria-label="Next photo"
							class="absolute right-2 top-1/2 -translate-y-1/2 h-8 w-8 rounded-full bg-white/90 dark:bg-slate-900/90 border border-slate-200 dark:border-slate-700 flex items-center justify-center shadow-sm cursor-pointer hover:text-[#5B4DFF]"
						>
							<ChevronRight class="h-4 w-4" />
						</button>
					{/if}
				</div>

				<!-- Thumbnail Gallery Strip -->
				{#if gallery.length > 1}
					<div class="flex items-center gap-2 overflow-x-auto pb-1">
						{#each gallery as imgUrl, i (imgUrl)}
							<button
								type="button"
								onclick={() => (activeImgIdx = i)}
								class="h-14 w-14 shrink-0 rounded-xl border-2 bg-slate-50 dark:bg-slate-900 overflow-hidden p-1 cursor-pointer transition-all {activeImgIdx === i
									? 'border-[#5B4DFF] ring-2 ring-[#5B4DFF]/25'
									: 'border-slate-200 dark:border-slate-700 opacity-75 hover:opacity-100'}"
							>
								<img src={imgUrl} alt={`Photo ${i + 1}`} class="h-full w-full object-contain" />
							</button>
						{/each}
					</div>
				{/if}

				<!-- Metadata Badges -->
				<div class="flex flex-wrap items-center gap-1.5">
					<Badge class={item.in_stock ? 'bg-emerald-600 text-white text-[10px]' : 'bg-slate-600 text-white text-[10px]'}>
						{item.in_stock ? 'In Stock' : 'Out of Stock'}
					</Badge>
					{#if item.brand}
						<Badge variant="outline" class="text-[10px]">Brand: {item.brand}</Badge>
					{/if}
					{#if item.sku}
						<Badge variant="outline" class="text-[10px] font-mono">SKU: {item.sku}</Badge>
					{/if}
				</div>

				<!-- Editable Fields -->
				<div class="space-y-3">
					<div class="space-y-1">
						<span class="text-[11px] font-bold text-slate-500">Product Title</span>
						<Input value={titleValue} oninput={(e) => onTitleChange((e.currentTarget as HTMLInputElement).value)} class="h-9 text-xs font-bold" />
					</div>
					<div class="space-y-1">
						<span class="text-[11px] font-bold text-slate-500">Selling Price ({item.currency})</span>
						<Input type="number" step="0.01" min="0" value={priceValue} oninput={(e) => onPriceChange((e.currentTarget as HTMLInputElement).value)} class="h-9 text-xs font-bold" />
					</div>
					<div class="space-y-1">
						<span class="text-[11px] font-bold text-slate-500">Full Description</span>
						<textarea
							rows="4"
							value={descValue}
							oninput={(e) => onDescChange((e.currentTarget as HTMLTextAreaElement).value)}
							class="w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 p-2.5 text-xs text-slate-800 dark:text-slate-100 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
						></textarea>
					</div>
				</div>

				{#if item.specs && item.specs.length > 0}
					<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 p-3 space-y-1.5">
						<p class="text-[11px] font-black text-slate-700 dark:text-slate-200">Extracted Specifications</p>
						<ul class="list-disc pl-4 space-y-1 text-[11px] text-slate-600 dark:text-slate-300">
							{#each item.specs as sp}
								<li>{sp}</li>
							{/each}
						</ul>
					</div>
				{/if}
			</div>

			<div class="border-t border-slate-200 dark:border-slate-800 p-3.5 flex items-center justify-between gap-2 bg-slate-50/70 dark:bg-slate-900/60">
				<span class="text-[11px] font-semibold text-slate-500 truncate">Saving to: {destinationLabel}</span>
				{#if saved}
					<Badge class="bg-emerald-50 text-emerald-700 border border-emerald-200 h-9 px-3 text-xs font-bold gap-1">
						<CheckCircle2 class="h-4 w-4" /> Saved
					</Badge>
				{:else}
					<Button type="button" size="sm" disabled={saving} onclick={onSave} class="h-9 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold gap-1.5 cursor-pointer">
						{#if saving}
							<Loader2 class="h-3.5 w-3.5 animate-spin" /> Saving...
						{:else}
							<Plus class="h-3.5 w-3.5" /> Save ({gallery.length || 0} Photos)
						{/if}
					</Button>
				{/if}
			</div>
		</aside>
	</div>
{/if}
