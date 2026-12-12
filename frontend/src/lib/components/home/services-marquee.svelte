<script lang="ts" generics="T extends { id: string }">
	import type { Snippet } from 'svelte';
	import { ArrowRight, ChevronLeft, ChevronRight } from 'lucide-svelte';
	import { serviceIcon } from '$lib/data/service-icons';

	/**
	 * Services as two horizontal snap-slider rows across mobile, tablet, and desktop.
	 *
	 * - Mobile-style touch/trackpad swipe with scroll-snap and next-card peek on every viewport.
	 * - Subtle Prev/Next arrow buttons on sm+ screens when a row overflows, plus a pill progress bar.
	 * - Colours come from the public theme tokens (--color-*, plus --glass-* when the glass theme is
	 *   active), so Obsidian, Light, Glass and Aurora all match without per-theme classes.
	 */
	interface MarqueeService {
		id: string;
		href: string;
		title: string;
		subtitle: string;
		icon: string;
		badge?: string;
		imageUrl?: string;
		availabilityMode?: 'live' | 'coming_soon' | 'maintenance';
	}

	let {
		services,
		label,
		pauseLabel: _pauseLabel = 'Pause',
		playLabel: _playLabel = 'Play',
		card: customCard
	}: {
		services: T[];
		label: string;
		pauseLabel?: string;
		playLabel?: string;
		/** Optional custom card (e.g. the image cards of the Global section). */
		card?: Snippet<[T, boolean]>;
	} = $props();

	/** with this few services a 2-row slider looks sparse, show a single still grid instead */
	const MIN_FOR_SLIDER = 4;

	let root = $state<HTMLElement | null>(null);
	let brokenImages = $state<Record<string, boolean>>({});
	let rowEls = $state<(HTMLDivElement | null)[]>([]);
	let swiped = $state<number[]>([]);
	let canScrollLeft = $state<boolean[]>([]);
	let canScrollRight = $state<boolean[]>([]);

	function markImageBroken(id: string) {
		if (!brokenImages[id]) {
			brokenImages = { ...brokenImages, [id]: true };
		}
	}

	function updateRowScrollState(row: number, el: HTMLElement | null) {
		if (!el) return;
		const room = el.scrollWidth - el.clientWidth;
		swiped[row] = room > 2 ? Math.min(1, Math.max(0, el.scrollLeft / room)) : 0;
		canScrollLeft[row] = el.scrollLeft > 4;
		canScrollRight[row] = room - el.scrollLeft > 4;
	}

	function slideRow(row: number, direction: -1 | 1) {
		const el = rowEls[row];
		if (!el) return;
		const step = Math.max(240, Math.round(el.clientWidth * 0.8));
		el.scrollBy({ left: direction * step, behavior: 'smooth' });
	}

	const useSlider = $derived(services.length >= MIN_FOR_SLIDER);
	const rows = $derived(
		[services.filter((_, i) => i % 2 === 0), services.filter((_, i) => i % 2 === 1)].filter(
			(r) => r.length > 0
		)
	);

	// Re-measure overflow state whenever container width or row items change.
	$effect(() => {
		const count = rows.length;
		if (!root || typeof ResizeObserver === 'undefined') return;
		const syncAll = () => {
			for (let r = 0; r < count; r++) {
				updateRowScrollState(r, rowEls[r] ?? null);
			}
		};
		const raf = requestAnimationFrame(syncAll);
		const ro = new ResizeObserver(syncAll);
		ro.observe(root);
		return () => {
			cancelAnimationFrame(raf);
			ro.disconnect();
		};
	});
</script>

{#snippet card(svc: T, real: boolean)}
	{#if customCard}
		<div class="svc-slot">{@render customCard(svc, real)}</div>
	{:else}
		{@render defaultCard(svc as unknown as MarqueeService, real)}
	{/if}
{/snippet}

{#snippet defaultCard(svc: MarqueeService, real: boolean)}
	{@const Icon = serviceIcon(svc.icon)}
	{@const hasImg = Boolean(svc.imageUrl && !brokenImages[svc.id])}
	{@const isUnavailable = svc.availabilityMode === 'coming_soon' || svc.availabilityMode === 'maintenance'}
	{#if isUnavailable}
		<div
			class="svc-card group opacity-75 grayscale-[35%] cursor-not-allowed select-none"
			class:has-img={hasImg}
			aria-disabled="true"
			aria-hidden={real ? undefined : 'true'}
		>
			{#if hasImg}
				<img
					src={svc.imageUrl}
					alt={real ? svc.title : ''}
					loading="lazy"
					decoding="async"
					class="svc-bg-img"
					onerror={() => markImageBroken(svc.id)}
				/>
				<div class="svc-scrim" aria-hidden="true"></div>
			{/if}
			<div class="svc-card-inner flex items-start justify-between gap-3">
				<span class="svc-icon"><Icon class="h-5 w-5" aria-hidden="true" /></span>
				<span class="svc-badge bg-amber-500/90! text-slate-950! font-black!">
					{svc.badge || (svc.availabilityMode === 'maintenance' ? 'Maintenance' : 'Coming Soon')}
				</span>
			</div>
			<div class="svc-card-inner mt-auto pt-6">
				<div class="flex items-center justify-between gap-2">
					<h3 class="svc-title">{svc.title}</h3>
				</div>
				<p class="svc-sub">{svc.subtitle}</p>
			</div>
		</div>
	{:else}
		<a
			href={svc.href}
			class="svc-card group"
			class:has-img={hasImg}
			tabindex={real ? undefined : -1}
			aria-hidden={real ? undefined : 'true'}
			data-sveltekit-preload-data="hover"
		>
			{#if hasImg}
				<img
					src={svc.imageUrl}
					alt={real ? svc.title : ''}
					loading="lazy"
					decoding="async"
					class="svc-bg-img"
					onerror={() => markImageBroken(svc.id)}
				/>
				<div class="svc-scrim" aria-hidden="true"></div>
			{/if}
			<div class="svc-card-inner flex items-start justify-between gap-3">
				<span class="svc-icon"><Icon class="h-5 w-5" aria-hidden="true" /></span>
				{#if svc.badge}<span class="svc-badge">{svc.badge}</span>{/if}
			</div>
			<div class="svc-card-inner mt-auto pt-6">
				<div class="flex items-center justify-between gap-2">
					<h3 class="svc-title">{svc.title}</h3>
					<ArrowRight class="svc-arrow h-4 w-4" aria-hidden="true" />
				</div>
				<p class="svc-sub">{svc.subtitle}</p>
			</div>
		</a>
	{/if}
{/snippet}

<div bind:this={root} class="svc-root" role="region" aria-label={label}>
	{#if useSlider}
		<div class="svc-rows">
			{#each rows as items, r (r)}
				{@const hasOverflow = Boolean(canScrollLeft[r] || canScrollRight[r])}
				<div class="svc-row-wrap">
					{#if canScrollLeft[r]}
						<button
							type="button"
							class="svc-nav svc-nav-prev"
							onclick={() => slideRow(r, -1)}
							aria-label="Scroll services left"
						>
							<ChevronLeft class="h-5 w-5" aria-hidden="true" />
						</button>
					{/if}
					<div
						bind:this={rowEls[r]}
						class="svc-row"
						onscroll={(e) => updateRowScrollState(r, e.currentTarget)}
					>
						<div class="svc-track">
							{#each items as svc (svc.id)}
								<div class="svc-cell">{@render card(svc, true)}</div>
							{/each}
						</div>
					</div>
					{#if canScrollRight[r]}
						<button
							type="button"
							class="svc-nav svc-nav-next"
							onclick={() => slideRow(r, 1)}
							aria-label="Scroll services right"
						>
							<ChevronRight class="h-5 w-5" aria-hidden="true" />
						</button>
					{/if}
				</div>
				{#if hasOverflow}
					<div class="svc-progress" aria-hidden="true">
						<span style="transform: translateX({(swiped[r] ?? 0) * 150}%)"></span>
					</div>
				{/if}
			{/each}
		</div>
	{:else}
		<div class="svc-still">
			{#each services as svc (svc.id)}
				<div class="svc-cell">{@render card(svc, true)}</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	/* how many cards fit across: 3.3 on phones, 4.2 on tablets, 5.2 on desktop so the next card
	   always peeks in as a clear slider affordance on every screen size. */
	.svc-root {
		position: relative;
		container-type: inline-size;
		box-sizing: border-box;
		width: 100%;
		max-width: 80rem;
		margin-inline: auto;
		--svc-n: 3.3;
		--svc-gap: 0.5rem;
		--svc-card-w: calc((100cqw - var(--svc-gap) * 3) / var(--svc-n));
	}
	@media (min-width: 640px) {
		.svc-root {
			--svc-n: 4.2;
			--svc-gap: 1rem;
			padding-inline: 1.5rem;
			--svc-card-w: calc((100cqw - var(--svc-gap) * 4) / var(--svc-n));
		}
	}
	@media (min-width: 1024px) {
		.svc-root {
			--svc-n: 5.2;
			padding-inline: 2rem;
			--svc-card-w: calc((100cqw - var(--svc-gap) * 5) / var(--svc-n));
		}
	}
	.svc-rows {
		display: flex;
		flex-direction: column;
		gap: 0.5rem;
	}
	@media (min-width: 640px) {
		.svc-rows {
			gap: 0.875rem;
		}
	}
	.svc-row-wrap {
		position: relative;
	}
	.svc-row {
		overflow-x: auto;
		overscroll-behavior-x: contain;
		scroll-snap-type: x mandatory;
		scroll-padding-inline: 0.75rem;
		padding: 0.5rem 0.75rem;
		scrollbar-width: none;
		-webkit-overflow-scrolling: touch;
	}
	.svc-row::-webkit-scrollbar {
		display: none;
	}
	@media (min-width: 640px) {
		.svc-row {
			scroll-padding-inline: 0.25rem;
			padding: 0.5rem 0.25rem;
		}
	}
	.svc-track {
		display: flex;
		width: max-content;
		gap: var(--svc-gap);
	}
	.svc-cell {
		display: flex;
		scroll-snap-align: start;
	}
	/* custom cards: same width as the built-in card, the card itself fills the slot */
	.svc-slot {
		display: flex;
		flex: none;
		width: var(--svc-card-w);
	}
	.svc-slot > :global(*) {
		width: 100%;
	}
	.svc-still {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(10rem, var(--svc-card-w)));
		gap: var(--svc-gap);
		justify-items: center;
	}

	/* Desktop prev/next slider arrows (hidden on touch/phones where swipe is native) */
	.svc-nav {
		display: none;
	}
	@media (min-width: 640px) and (hover: hover) {
		.svc-nav {
			position: absolute;
			top: 50%;
			transform: translateY(-50%);
			z-index: 10;
			display: inline-flex;
			align-items: center;
			justify-content: center;
			width: 2.5rem;
			height: 2.5rem;
			border-radius: 9999px;
			cursor: pointer;
			color: var(--color-foreground);
			background: color-mix(in oklab, var(--color-card) 88%, transparent);
			border: 1px solid color-mix(in oklab, var(--color-border) 85%, transparent);
			box-shadow: 0 8px 24px rgba(0, 0, 0, 0.28);
			backdrop-filter: blur(10px);
			-webkit-backdrop-filter: blur(10px);
			transition: transform 0.2s ease, border-color 0.2s ease, color 0.2s ease, background-color 0.2s ease;
		}
		.svc-nav-prev {
			left: -0.75rem;
		}
		.svc-nav-next {
			right: -0.75rem;
		}
		.svc-nav:hover,
		.svc-nav:focus-visible {
			color: var(--color-primary-foreground);
			background: var(--color-primary);
			border-color: var(--color-primary);
			transform: translateY(-50%) scale(1.06);
		}
	}

	/* card: surface from the active theme (glass theme supplies --glass-*; the rest use their card colour) */
	.svc-card {
		position: relative;
		overflow: hidden;
		display: flex;
		flex-direction: column;
		flex: none;
		width: var(--svc-card-w);
		min-height: 9.5rem;
		padding: 0.625rem;
		border-radius: 1rem;
		color: var(--color-card-foreground);
		background: var(
			--glass-fill,
			linear-gradient(150deg, color-mix(in oklab, var(--color-primary) 9%, var(--color-card)), var(--color-card) 70%)
		);
		border: 1px solid var(--glass-line, var(--color-border));
		box-shadow: var(--glass-sheen, 0 1px 2px rgb(0 0 0 / 0.04));
		transition: transform 0.25s ease, border-color 0.25s ease, box-shadow 0.25s ease;
	}
	@media (min-width: 640px) {
		.svc-card {
			min-height: 11rem;
			padding: 1rem;
			border-radius: 1.5rem;
		}
	}
	@media (min-width: 1024px) {
		.svc-card {
			min-height: 12.5rem;
			padding: 1.125rem;
		}
	}
	.svc-card-inner {
		position: relative;
		z-index: 2;
	}
	.svc-bg-img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		object-position: center;
		z-index: 0;
		transition: transform 0.55s cubic-bezier(0.22, 1, 0.36, 1);
	}
	.svc-card:hover .svc-bg-img {
		transform: scale(1.07);
	}
	.svc-scrim {
		position: absolute;
		inset: 0;
		z-index: 1;
		background: linear-gradient(
			180deg,
			rgba(3, 14, 10, 0.22) 0%,
			rgba(3, 14, 10, 0.38) 42%,
			rgba(3, 12, 9, 0.9) 85%,
			rgba(2, 10, 7, 0.96) 100%
		);
		transition: background 0.25s ease;
	}
	.svc-card.has-img {
		border-color: rgba(255, 255, 255, 0.14);
		box-shadow: 0 10px 28px rgba(0, 0, 0, 0.24);
	}
	.svc-icon :global(svg) {
		width: 1rem;
		height: 1rem;
	}
	@media (min-width: 640px) {
		.svc-icon,
		.svc-card.has-img .svc-icon {
			width: 2.5rem;
			height: 2.5rem;
			border-radius: 0.85rem;
		}
		.svc-icon :global(svg) {
			width: 1.25rem;
			height: 1.25rem;
		}
	}
	.svc-card.has-img .svc-icon {
		width: 2rem;
		height: 2rem;
		border-radius: 0.65rem;
		color: #00eb79;
		background: rgba(4, 18, 13, 0.62);
		border-color: rgba(0, 235, 121, 0.35);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
	}
	.svc-card.has-img:hover .svc-icon {
		color: #041811;
		background: #00eb79;
		border-color: #00eb79;
	}
	.svc-card.has-img .svc-badge {
		color: #00eb79;
		background: rgba(4, 18, 13, 0.68);
		border-color: rgba(0, 235, 121, 0.35);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
	}
	.svc-card.has-img .svc-title {
		color: #ffffff;
		text-shadow: 0 2px 10px rgba(0, 0, 0, 0.45);
	}
	.svc-card.has-img .svc-sub {
		color: rgba(255, 255, 255, 0.8);
	}
	.svc-card.has-img :global(.svc-arrow) {
		color: rgba(255, 255, 255, 0.78);
	}
	.svc-card.has-img:hover :global(.svc-arrow) {
		color: #00eb79;
	}
	.svc-card:hover {
		transform: translate3d(0, -4px, 0);
		border-color: color-mix(in oklab, var(--color-primary) 55%, transparent);
		box-shadow: 0 14px 34px color-mix(in oklab, var(--color-primary) 20%, transparent);
	}
	.svc-card:focus-visible {
		outline: 2px solid var(--color-ring);
		outline-offset: 3px;
	}
	.svc-icon {
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border-radius: 0.65rem;
		color: var(--color-primary);
		background: color-mix(in oklab, var(--color-primary) 14%, transparent);
		border: 1px solid color-mix(in oklab, var(--color-primary) 28%, transparent);
		transition: background-color 0.25s ease, color 0.25s ease;
	}
	.svc-card:hover .svc-icon {
		color: var(--color-primary-foreground);
		background: var(--color-primary);
	}
	.svc-badge {
		display: none; /* too tight for 3-across on phones */
		padding: 0.25rem 0.625rem;
		border-radius: 9999px;
		font-size: 0.625rem;
		font-weight: 800;
		letter-spacing: 0.02em;
		white-space: nowrap;
		color: var(--color-primary);
		background: color-mix(in oklab, var(--color-primary) 13%, transparent);
		border: 1px solid color-mix(in oklab, var(--color-primary) 25%, transparent);
	}
	.svc-title {
		font-size: 0.8125rem;
		font-weight: 800;
		line-height: 1.2;
		color: var(--color-foreground);
		overflow-wrap: anywhere;
	}
	.svc-sub {
		display: none; /* phones: the image + name is enough */
		margin-top: 0.25rem;
		font-size: 0.625rem;
		line-height: 1.35;
		color: var(--color-muted-foreground);
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	:global(.svc-arrow) {
		flex: none;
		color: var(--color-muted-foreground);
		transition: transform 0.25s ease, color 0.25s ease;
	}
	.svc-card:hover :global(.svc-arrow) {
		color: var(--color-primary);
		transform: translate3d(4px, 0, 0);
	}

	@media (min-width: 640px) {
		.svc-badge {
			display: inline-block;
		}
		.svc-title {
			font-size: 1rem;
		}
		.svc-sub {
			display: -webkit-box;
			font-size: 0.75rem;
			line-height: 1.5;
		}
	}
	@media (min-width: 1024px) {
		.svc-title {
			font-size: 1.0625rem;
		}
	}

	.svc-card {
		-webkit-tap-highlight-color: transparent;
	}
	.svc-card:active {
		transform: scale(0.97);
		border-color: var(--color-primary);
		box-shadow: 0 0 0 2px color-mix(in oklab, var(--color-primary) 55%, transparent);
	}
	.svc-progress {
		display: block;
		width: 3.75rem;
		height: 0.25rem;
		margin: 0 auto 0.25rem;
		overflow: hidden;
		border-radius: 9999px;
		background: color-mix(in oklab, var(--color-muted-foreground) 25%, transparent);
	}
	.svc-progress span {
		display: block;
		width: 40%;
		height: 100%;
		border-radius: inherit;
		background: var(--color-primary);
		transition: transform 0.1s linear;
	}

	@media (prefers-reduced-motion: reduce) {
		.svc-card,
		.svc-card:hover,
		.svc-nav {
			transition: none;
			transform: none;
		}
	}
</style>
