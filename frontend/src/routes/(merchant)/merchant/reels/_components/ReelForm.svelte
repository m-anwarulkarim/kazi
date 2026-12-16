<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { fetchMenu } from '../../_lib/menu';
	import { toast } from 'svelte-sonner';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		Clock,
		Film,
		Image as ImageIcon,
		Loader2,
		Search,
		ShoppingBag,
		Tag,
		Upload,
		Video
	} from 'lucide-svelte';

	export interface ReelFormPayload {
		title: string;
		caption: string;
		video_url: string;
		thumbnail_url: string;
		product_ids: string[];
		is_story: boolean;
		visibility: 'store_only' | 'public_and_store';
		promotion_requested: boolean;
		status: 'published' | 'draft';
		tags: string[];
	}

	export interface ReelInitialData {
		title?: string;
		caption?: string;
		video_url?: string;
		thumbnail_url?: string;
		product_ids?: string[];
		is_story?: boolean;
		visibility?: 'store_only' | 'public_and_store' | 'hidden';
		promotion_requested?: boolean;
		status?: string;
		tags?: string[];
	}

	let {
		mode = 'create',
		initial = {},
		saving = false,
		headerActions,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: ReelInitialData;
		saving?: boolean;
		headerActions?: Snippet;
		onsubmit: (payload: ReelFormPayload) => void | Promise<void>;
	} = $props();

	let title = $state(initial.title ?? '');
	let caption = $state(initial.caption ?? '');
	let videoUrl = $state(initial.video_url ?? '');
	let thumbnailUrl = $state(initial.thumbnail_url ?? '');
	let isStory = $state(initial.is_story ?? false);
	let visibility = $state<'store_only' | 'public_and_store'>(
		initial.visibility === 'public_and_store' ? 'public_and_store' : 'store_only'
	);
	let promotionRequested = $state(Boolean(initial.promotion_requested));
	let published = $state((initial.status ?? 'published') !== 'draft');
	let selectedProducts = $state<string[]>(
		Array.isArray(initial.product_ids) ? [...initial.product_ids] : []
	);
	let tagsInput = $state(
		Array.isArray(initial.tags) && initial.tags.length > 0
			? initial.tags.join(', ')
			: 'kazi, shoppable'
	);

	let products = $state<any[]>([]);
	let loadingProducts = $state(true);
	let productSearch = $state('');
	let uploadingVideo = $state(false);
	let uploadingThumb = $state(false);

	let filteredProducts = $derived.by(() => {
		const q = productSearch.trim().toLowerCase();
		if (!q) return products;
		return products.filter(
			(p: any) =>
				(p.name ?? '').toLowerCase().includes(q) ||
				(p.category ?? '').toLowerCase().includes(q)
		);
	});

	async function loadCatalogProducts() {
		loadingProducts = true;
		try {
			const menu = await fetchMenu();
			if (Array.isArray(menu)) {
				const seen = new Set<string>();
				const flattened: Array<{
					id: string;
					name: string;
					price: number;
					image_url: string;
					category: string;
				}> = [];
				for (const cat of menu) {
					for (const item of cat.items ?? []) {
						if (!item.id || seen.has(item.id)) continue;
						seen.add(item.id);
						flattened.push({
							id: item.id,
							name: item.name,
							price: item.base_price,
							image_url: item.image_url,
							category: item.category_name || cat.name || ''
						});
					}
				}
				products = flattened;
			}
		} catch {
			// Optional catalog lookup
		} finally {
			loadingProducts = false;
		}
	}

	function toggleProduct(id: string) {
		if (selectedProducts.includes(id)) {
			selectedProducts = selectedProducts.filter((x) => x !== id);
		} else {
			selectedProducts = [...selectedProducts, id];
		}
	}

	async function handleFileUpload(e: Event, kind: 'video' | 'thumbnail') {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;

		if (kind === 'video') uploadingVideo = true;
		else uploadingThumb = true;

		try {
			const fd = new FormData();
			fd.append('file', file);
			const endpoint = kind === 'video' ? '/upload/video?folder=reels' : '/upload?folder=reels';
			const res = await api.upload<{ url: string }>(endpoint, fd);
			if (res.success && res.data?.url) {
				if (kind === 'video') {
					videoUrl = res.data.url;
					toast.success('Video uploaded.');
				} else {
					thumbnailUrl = res.data.url;
					toast.success('Thumbnail uploaded.');
				}
			} else {
				toast.error(res.error || res.message || `Failed to upload ${kind}.`);
			}
		} catch (err) {
			toast.error(formatApiError(err, `Failed to upload ${kind}.`));
		} finally {
			if (kind === 'video') uploadingVideo = false;
			else uploadingThumb = false;
			input.value = '';
		}
	}

	async function handleSubmit() {
		const parsedTags = tagsInput
			.split(',')
			.map((t) => t.trim())
			.filter(Boolean);

		await onsubmit({
			title: title.trim(),
			caption: caption.trim(),
			video_url: videoUrl.trim(),
			thumbnail_url: thumbnailUrl.trim(),
			product_ids: selectedProducts,
			is_story: isStory,
			visibility: promotionRequested ? 'public_and_store' : visibility,
			promotion_requested: promotionRequested,
			status: published ? 'published' : 'draft',
			tags: parsedTags.length > 0 ? parsedTags : ['kazi', 'shoppable']
		});
	}

	onMount(() => {
		loadCatalogProducts();
	});
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Create Shoppable Reel' : 'Edit Shoppable Reel'}
	subtitle={mode === 'create'
		? 'Upload a vertical video or paste a video URL and tag products customers can add to cart.'
		: 'Update your reel details, media links, tagged products, and publishing options.'}
	backHref="/merchant/reels"
	backLabel="Back to Reels"
	submitLabel={mode === 'create' ? 'Publish Reel' : 'Save Changes'}
	{saving}
	disabled={!title.trim() || !videoUrl.trim() || uploadingVideo || uploadingThumb}
	formId="reel-entity-form"
	onsubmit={handleSubmit}
	{headerActions}
>
	{#snippet main()}
		<!-- Reel Details Card -->
		<div class="rounded-2xl border border-border bg-background p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-border pb-3">
				<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
					<Video class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-foreground">Reel Details</h2>
					<p class="text-xs text-muted-foreground">Write a clear title, caption, and discovery tags.</p>
				</div>
			</div>

			<div class="space-y-1.5">
				<label for="reel-title" class="flex items-center justify-between text-xs font-bold text-foreground">
					<span>Title <span class="text-rose-500">*</span></span>
					<span class="font-normal text-[11px] text-muted-foreground">{title.length}/120</span>
				</label>
				<input
					id="reel-title"
					type="text"
					required
					maxlength="120"
					bind:value={title}
					placeholder="e.g. Freshly Baked Sourdough & Cheese Pull"
					class="w-full rounded-xl border border-border bg-muted/50 px-3.5 py-2.5 text-sm font-medium text-foreground outline-none transition-all focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
				/>
			</div>

			<div class="space-y-1.5">
				<label for="reel-caption" class="block text-xs font-bold text-foreground">Caption</label>
				<textarea
					id="reel-caption"
					rows="3"
					bind:value={caption}
					placeholder="Tell shoppers what is featured in this video and highlight any offers..."
					class="w-full resize-none rounded-xl border border-border bg-muted/50 px-3.5 py-2.5 text-sm text-foreground outline-none transition-all focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
				></textarea>
			</div>

			<div class="space-y-1.5">
				<label for="reel-tags" class="flex items-center gap-1.5 text-xs font-bold text-foreground">
					<Tag class="h-3.5 w-3.5 text-muted-foreground" />
					<span>Tags</span>
				</label>
				<input
					id="reel-tags"
					type="text"
					bind:value={tagsInput}
					placeholder="kazi, shoppable, trending"
					class="w-full rounded-xl border border-border bg-muted/50 px-3.5 py-2.5 text-sm text-foreground outline-none transition-all focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
				/>
				<p class="text-[11px] text-muted-foreground">Separate multiple tags with commas.</p>
			</div>
		</div>

		<!-- Media Card -->
		<div class="rounded-2xl border border-border bg-background p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-border pb-3">
				<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-primary/10 text-primary">
					<Film class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-bold text-foreground">Video & Thumbnail</h2>
					<p class="text-xs text-muted-foreground">Provide direct media URLs or upload files directly.</p>
				</div>
			</div>

			<!-- Video URL / Upload -->
			<div class="space-y-1.5">
				<label for="reel-video-url" class="block text-xs font-bold text-foreground">
					Video URL <span class="text-rose-500">*</span>
				</label>
				<div class="flex flex-col gap-2 sm:flex-row">
					<input
						id="reel-video-url"
						type="url"
						required
						bind:value={videoUrl}
						placeholder="https://example.com/videos/reel.mp4"
						class="flex-1 rounded-xl border border-border bg-muted/50 px-3.5 py-2.5 text-sm text-foreground outline-none transition-all focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
					/>
					<label
						class="inline-flex h-10 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-xl border border-border bg-background px-4 text-xs font-bold text-foreground transition-colors hover:bg-muted"
					>
						{#if uploadingVideo}
							<Loader2 class="h-4 w-4 animate-spin text-primary" />
							<span>Uploading...</span>
						{:else}
							<Upload class="h-4 w-4 text-muted-foreground" />
							<span>Upload Video</span>
						{/if}
						<input
							type="file"
							accept="video/*"
							class="hidden"
							disabled={uploadingVideo}
							onchange={(e) => handleFileUpload(e, 'video')}
						/>
					</label>
				</div>
			</div>

			<!-- Thumbnail URL / Upload -->
			<div class="space-y-1.5">
				<label for="reel-thumb-url" class="block text-xs font-bold text-foreground">
					Thumbnail Image URL
				</label>
				<div class="flex flex-col gap-2 sm:flex-row">
					<input
						id="reel-thumb-url"
						type="url"
						bind:value={thumbnailUrl}
						placeholder="https://example.com/images/cover.jpg (optional)"
						class="flex-1 rounded-xl border border-border bg-muted/50 px-3.5 py-2.5 text-sm text-foreground outline-none transition-all focus:border-primary focus:bg-background focus:ring-2 focus:ring-primary/15"
					/>
					<label
						class="inline-flex h-10 shrink-0 cursor-pointer items-center justify-center gap-1.5 rounded-xl border border-border bg-background px-4 text-xs font-bold text-foreground transition-colors hover:bg-muted"
					>
						{#if uploadingThumb}
							<Loader2 class="h-4 w-4 animate-spin text-primary" />
							<span>Uploading...</span>
						{:else}
							<ImageIcon class="h-4 w-4 text-muted-foreground" />
							<span>Upload Cover</span>
						{/if}
						<input
							type="file"
							accept="image/*"
							class="hidden"
							disabled={uploadingThumb}
							onchange={(e) => handleFileUpload(e, 'thumbnail')}
						/>
					</label>
				</div>
			</div>
		</div>

		<!-- Tagged Products / Menu Items Card -->
		<div class="rounded-2xl border border-border bg-background p-5 shadow-2xs space-y-4">
			<div class="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-3">
				<div class="flex items-center gap-2.5">
					<div class="flex h-8 w-8 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600">
						<ShoppingBag class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-bold text-foreground">Tagged Products & Menu Items</h2>
						<p class="text-xs text-muted-foreground">
							Select items to feature as shoppable links on this reel.
						</p>
					</div>
				</div>
				<Badge class="bg-emerald-50 text-emerald-700 text-[11px] font-bold">
					{selectedProducts.length} selected
				</Badge>
			</div>

			{#if loadingProducts}
				<div class="flex items-center gap-2 py-4 text-xs text-muted-foreground">
					<Loader2 class="h-4 w-4 animate-spin text-primary" />
					<span>Loading catalog items...</span>
				</div>
			{:else if products.length === 0}
				<p class="rounded-xl border border-dashed border-border p-4 text-center text-xs text-muted-foreground">
					No catalog items available to tag right now. You can still publish your reel without tagged products.
				</p>
			{:else}
				<div class="relative">
					<Search class="pointer-events-none absolute top-1/2 left-3 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
					<input
						type="text"
						bind:value={productSearch}
						placeholder="Filter products by name..."
						class="w-full rounded-xl border border-border bg-muted/50 py-2 pr-3 pl-9 text-xs text-foreground outline-none focus:border-primary focus:bg-background"
					/>
				</div>

				<div class="flex max-h-48 flex-wrap gap-2 overflow-y-auto rounded-xl border border-border bg-muted/70 p-3">
					{#each filteredProducts as p (p.id)}
						{@const active = selectedProducts.includes(p.id)}
						<button
							type="button"
							onclick={() => toggleProduct(p.id)}
							class="cursor-pointer rounded-full border px-3 py-1.5 text-xs font-semibold transition-all {active
								? 'border-emerald-500 bg-emerald-500 text-white shadow-2xs'
								: 'border-border bg-background text-foreground hover:border-border'}"
						>
							{p.name}
						</button>
					{:else}
						<p class="w-full py-2 text-center text-xs text-muted-foreground">
							No products match "{productSearch}".
						</p>
					{/each}
				</div>
			{/if}
		</div>
	{/snippet}

	{#snippet sidebar()}
		<!-- Publishing Options Card -->
		<div class="rounded-2xl border border-border bg-background p-5 shadow-2xs space-y-4">
			<h3 class="text-sm font-bold text-foreground">Publishing Options</h3>

			<label class="flex cursor-pointer items-center justify-between gap-3 rounded-xl border border-border bg-muted/70 p-3.5">
				<div>
					<p class="text-xs font-bold text-foreground">Published</p>
					<p class="text-[11px] text-muted-foreground">
						{published ? 'Visible immediately in the shoppable feed.' : 'Saved as draft.'}
					</p>
				</div>
				<input
					type="checkbox"
					bind:checked={published}
					class="h-4 w-4 rounded border-border text-primary focus:ring-primary"
				/>
			</label>

			<label class="flex cursor-pointer items-center justify-between gap-3 rounded-xl border border-amber-200 dark:border-amber-500/30 bg-amber-50/70 dark:bg-amber-500/10 p-3.5">
				<div>
					<p class="text-xs font-bold text-foreground">Request Main Feed Ad Promotion</p>
					<p class="text-[11px] text-muted-foreground">
						Submit to KAZI Admin for featured placement on the public /reels feed. Your reel is always live on your Storefront immediately.
					</p>
				</div>
				<input
					type="checkbox"
					bind:checked={promotionRequested}
					class="h-4 w-4 rounded border-border text-primary focus:ring-primary"
				/>
			</label>

			<label class="flex cursor-pointer items-center justify-between gap-3 rounded-xl border border-border bg-muted/70 p-3.5">
				<div>
					<p class="flex items-center gap-1.5 text-xs font-bold text-foreground">
						<Clock class="h-3.5 w-3.5 text-amber-600" />
						<span>Publish as 24h Story</span>
					</p>
					<p class="text-[11px] text-muted-foreground">
						Automatically expires after 24 hours.
					</p>
				</div>
				<input
					type="checkbox"
					bind:checked={isStory}
					class="h-4 w-4 rounded border-border text-primary focus:ring-primary"
				/>
			</label>
		</div>

		<!-- Preview Card -->
		<div class="rounded-2xl border border-border bg-background p-5 shadow-2xs space-y-3">
			<h3 class="text-sm font-bold text-foreground">Reel Preview</h3>
			<div class="overflow-hidden rounded-xl border border-border bg-background aspect-[9/12] relative flex items-center justify-center">
				{#if thumbnailUrl.trim()}
					<img
						src={thumbnailUrl.trim()}
						alt={title || 'Reel thumbnail preview'}
						class="h-full w-full object-cover"
					/>
				{:else}
					<div class="flex flex-col items-center gap-2 p-4 text-center text-muted-foreground">
						<Video class="h-8 w-8" />
						<span class="text-xs font-medium">Add a thumbnail URL to preview cover</span>
					</div>
				{/if}

				<div class="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent p-3 text-white">
					<div class="flex items-center gap-1.5">
						{#if isStory}
							<Badge class="bg-amber-400 text-foreground text-[10px] font-bold">24h Story</Badge>
						{/if}
						<Badge class="bg-background/20 text-white text-[10px] font-bold backdrop-blur-xs">
							{selectedProducts.length} items
						</Badge>
					</div>
					<p class="mt-1.5 truncate text-xs font-bold">
						{title.trim() || 'Untitled Reel'}
					</p>
					{#if caption.trim()}
						<p class="mt-0.5 line-clamp-2 text-[11px] text-muted-foreground">{caption.trim()}</p>
					{/if}
				</div>
			</div>
		</div>
	{/snippet}
</EntityFormLayout>
