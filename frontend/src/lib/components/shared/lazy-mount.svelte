<script lang="ts">
	import type { Snippet } from 'svelte';

	/**
	 * Renders its children only when it is close to the viewport, so long pages do not fetch and paint
	 * sections far below the fold. Checked right away, on scroll and by IntersectionObserver (first wins).
	 */
	let {
		children,
		margin = 500,
		minHeight = '12rem',
		onvisible
	}: { children: Snippet; margin?: number; minHeight?: string; onvisible?: () => void } = $props();

	let root = $state<HTMLElement | null>(null);
	let visible = $state(false);

	function show() {
		if (visible) return;
		visible = true;
		onvisible?.();
	}

	$effect(() => {
		if (!root || visible) return;
		const el = root;
		const near = () => {
			const r = el.getBoundingClientRect();
			return r.top < window.innerHeight + margin && r.bottom > -margin;
		};
		if (near()) {
			show();
			return;
		}
		const stop = () => {
			window.removeEventListener('scroll', onScroll);
			io?.disconnect();
		};
		const onScroll = () => {
			if (near()) {
				show();
				stop();
			}
		};
		window.addEventListener('scroll', onScroll, { passive: true });
		const io =
			typeof IntersectionObserver === 'undefined'
				? null
				: new IntersectionObserver(
						(entries) => {
							if (entries.some((e) => e.isIntersecting)) {
								show();
								stop();
							}
						},
						{ rootMargin: `${margin}px 0px` }
					);
		io?.observe(el);
		return stop;
	});
</script>

<div bind:this={root} style={visible ? undefined : `min-height:${minHeight}`}>
	{#if visible}{@render children()}{/if}
</div>
