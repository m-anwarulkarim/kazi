<script lang="ts">
	import ProductImageGallery from '$lib/components/shared/ProductImageGallery.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Play, Image as ImageIcon } from 'lucide-svelte';

	let {
		images = [],
		alt = 'Product',
		videoUrl = '',
		reelId = null
	}: {
		images?: string[];
		alt?: string;
		videoUrl?: string;
		reelId?: string | null;
	} = $props();

	let showVideo = $state(false);
	const resolvedVideo = $derived(videoUrl ? mediaUrl(videoUrl) : '');
	const hasVideo = $derived(Boolean(resolvedVideo));
</script>

<div class="space-y-3">
	{#if hasVideo && showVideo}
		<div class="relative overflow-hidden rounded-2xl border border-slate-200 dark:border-slate-800 bg-black aspect-[4/3] flex items-center justify-center">
			<!-- svelte-ignore a11y_media_has_caption -->
			<video
				src={resolvedVideo}
				controls
				autoplay
				playsinline
				class="h-full w-full object-contain"
			></video>
		</div>
	{:else}
		<ProductImageGallery {images} {alt} />
	{/if}

	{#if hasVideo || reelId}
		<div class="flex flex-wrap items-center gap-2">
			{#if hasVideo}
				<Button
					type="button"
					size="sm"
					variant={showVideo ? 'default' : 'outline'}
					onclick={() => (showVideo = !showVideo)}
					class="h-8 rounded-xl text-xs font-bold gap-1.5 cursor-pointer"
				>
					{#if showVideo}
						<ImageIcon class="h-3.5 w-3.5" />
						<span>View Photos</span>
					{:else}
						<Play class="h-3.5 w-3.5 fill-current" />
						<span>Watch Product Reel</span>
					{/if}
				</Button>
			{/if}
			{#if reelId}
				<Button
					size="sm"
					variant="outline"
					href={`/reels?reel=${encodeURIComponent(reelId)}`}
					class="h-8 rounded-xl text-xs font-bold gap-1.5"
				>
					<Play class="h-3.5 w-3.5 text-[#5845eb]" />
					<span>Open in Full Reels</span>
				</Button>
			{/if}
		</div>
	{/if}
</div>
