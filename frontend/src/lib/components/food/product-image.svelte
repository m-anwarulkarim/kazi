<script lang="ts">
	import { PLACEHOLDER_IMG } from '$lib/utils/placeholder';

	/**
	 * Product / store image that never looks broken:
	 *  - fixed aspect box, so cards line up whatever the upload size;
	 *  - photos close to the box shape fill it (object-cover);
	 *  - tall, wide or small images are shown whole (object-contain) over a blurred copy of
	 *    themselves, so nothing is cropped and there are no empty bars;
	 *  - transparent PNGs get a clean white plate instead of a checkerboard/dark hole;
	 *  - a failed load falls back to the neutral placeholder.
	 */
	let {
		src,
		alt = '',
		ratio = '4 / 3',
		fill = false,
		class: className = '',
		loading = 'lazy'
	}: {
		src?: string | null;
		alt?: string;
		/** CSS aspect-ratio of the box, e.g. "4 / 3" or "1 / 1" */
		ratio?: string;
		/** fill the parent box (parent must be position:relative with its own size) instead of owning an aspect box */
		fill?: boolean;
		class?: string;
		loading?: 'lazy' | 'eager';
	} = $props();

	let failed = $state(false);
	let contain = $state(false);

	$effect(() => {
		void src;
		failed = false;
	});

	const url = $derived(!src || failed ? PLACEHOLDER_IMG : src);

	function onLoad(e: Event) {
		const img = e.currentTarget as HTMLImageElement;
		const w = img.naturalWidth;
		const h = img.naturalHeight;
		if (!w || !h) return;
		const imageRatio = w / h;
		const [bw, bh] = ratio.split('/').map((x) => parseFloat(x.trim()));
		const boxRatio = bw && bh ? bw / bh : 4 / 3;
		// Close enough to the box shape → cover is safe; otherwise show it whole.
		contain = Math.abs(imageRatio / boxRatio - 1) > 0.35;
	}
</script>

<div
	class="overflow-hidden bg-white dark:bg-slate-900 {fill ? 'absolute inset-0 h-full w-full' : 'relative w-full'} {className}"
	style={fill ? undefined : `aspect-ratio: ${ratio}`}
>
	{#if contain}
		<img src={url} alt="" aria-hidden="true" class="absolute inset-0 h-full w-full scale-125 object-cover opacity-60 blur-xl" />
	{/if}
	<img
		src={url}
		{alt}
		{loading}
		decoding="async"
		onload={onLoad}
		onerror={() => (failed = true)}
		class="relative h-full w-full transition-transform duration-500 {contain ? 'object-contain' : 'object-cover'}"
	/>
</div>
