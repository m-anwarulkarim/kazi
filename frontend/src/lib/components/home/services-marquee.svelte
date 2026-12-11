<script lang="ts" generics="T extends { id: string }">
	import type { Snippet } from 'svelte';
	import { ArrowRight, Pause, Play } from 'lucide-svelte';
	import { serviceIcon } from '$lib/data/service-icons';

	/**
	 * Services as two sliding rows that drift in opposite directions.
	 *
	 * - Pure CSS transform animation (compositor only, no JS per frame).
	 * - Colours come from the public theme tokens (--color-*, plus --glass-* when the glass theme is
	 *   active), so Obsidian, Light, Glass and Aurora all match without per-theme classes.
	 * - Pauses on hover / keyboard focus, while off-screen, and with the pause button (WCAG 2.2.2).
	 *   With prefers-reduced-motion the rows become plain swipeable lists.
	 * - Repeated cards used to fill the loop are hidden from assistive tech and the tab order.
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
		pauseLabel = 'Pause',
		playLabel = 'Play',
		card: customCard
	}: {
		services: T[];
		label: string;
		pauseLabel?: string;
		playLabel?: string;
		/** Optional custom card (e.g. the image cards of the Global section). `real` is false for repeated filler cards: give them tabindex=-1 and aria-hidden. */
		card?: Snippet<[T, boolean]>;
	} = $props();

	/** cards per row group: wide enough that one group always covers an ultra-wide screen */
	const MIN_GROUP = 10;
	/** with this few services a moving marquee looks silly, show a still grid instead */
	const MIN_FOR_MOTION = 4;

	let paused = $state(false);
	let offscreen = $state(false);
	let root = $state<HTMLElement | null>(null);
	let brokenImages = $state<Record<string, boolean>>({});

	function markImageBroken(id: string) {
		if (!brokenImages[id]) {
			brokenImages = { ...brokenImages, [id]: true };
		}
	}

	/** how far each row has been swiped, 0 to 1 */
	let swiped = $state<number[]>([]);
	function trackSwipe(row: number, el: HTMLElement) {
		const room = el.scrollWidth - el.clientWidth;
		swiped[row] = room > 0 ? Math.min(1, Math.max(0, el.scrollLeft / room)) : 0;
	}

	const animate = $derived(services.length >= MIN_FOR_MOTION);
	const rows = $derived([services.filter((_, i) => i % 2 === 0), services.filter((_, i) => i % 2 === 1)].filter((r) => r.length > 0));

	/** one loop group: the row's services repeated until it is wide enough; only the first pass is "real" */
	function groupOf(items: T[]) {
		const reps = Math.max(1, Math.ceil(MIN_GROUP / items.length));
		return Array.from({ length: reps * items.length }, (_, i) => ({ svc: items[i % items.length], real: i < items.length }));
	}

	// Stop animating when the section is not visible: saves battery and main-thread work.
	$effect(() => {
		if (!root || typeof IntersectionObserver === 'undefined') return;
		const io = new IntersectionObserver(([e]) => (offscreen = !e.isIntersecting), { rootMargin: '80px' });
		io.observe(root);
		return () => io.disconnect();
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
	{#if animate}
		<div class="svc-rows" data-paused={paused || offscreen ? 'true' : 'false'}>
			{#each rows as items, r (r)}
				{@const group = groupOf(items)}
				<div class="svc-row" onscroll={(e) => trackSwipe(r, e.currentTarget)}>
					<div class="svc-track" class:reverse={r % 2 === 1} style="--svc-duration: {group.length * (r % 2 === 1 ? 7.5 : 6.5)}s">
						<div class="svc-group">
							{#each group as g, i (i)}
								<div class="svc-cell" class:decoy={!g.real}>{@render card(g.svc, g.real)}</div>
							{/each}
						</div>
						<div class="svc-group clone" aria-hidden="true">
							{#each group as g, i (i)}
								<div class="svc-cell">{@render card(g.svc, false)}</div>
							{/each}
						</div>
					</div>
				</div>
				<!-- shows where you are in a hand-swiped row; touch screens only -->
				{#if items.length > 3}
					<div class="svc-progress" aria-hidden="true">
						<span style="transform: translateX({(swiped[r] ?? 0) * 150}%)"></span>
					</div>
				{/if}
			{/each}
		</div>
		<button type="button" class="svc-pause" onclick={() => (paused = !paused)} aria-pressed={paused}>
			{#if paused}<Play class="h-3.5 w-3.5" aria-hidden="true" />{playLabel}{:else}<Pause class="h-3.5 w-3.5" aria-hidden="true" />{pauseLabel}{/if}
		</button>
	{:else}
		<div class="svc-still">
			{#each services as svc (svc.id)}
				<div class="svc-cell">{@render card(svc, true)}</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	/* how many cards fit across: 3 on phones, 4 on tablets, 5 on desktop. Card width is derived from
	   the container, so it always divides evenly whatever the screen width. */
	.svc-root {
		position: relative;
		container-type: inline-size;
		/* the same container as the section heading (max-w-7xl + its side padding), so the card
		   rows start and end on the heading's lines. Phones keep the full-width swipe feel. */
		box-sizing: border-box;
		width: 100%;
		max-width: 80rem;
		margin-inline: auto;
		--svc-n: 3;
		--svc-gap: 0.5rem;
		--svc-card-w: calc((100cqw - var(--svc-gap) * (var(--svc-n) - 1)) / var(--svc-n));
	}
	@media (min-width: 640px) {
		.svc-root {
			--svc-n: 4;
			--svc-gap: 1rem;
			padding-inline: 1.5rem;
		}
	}
	@media (min-width: 1024px) {
		.svc-root {
			--svc-n: 5;
			padding-inline: 2rem;
		}
	}
	.svc-rows {
		display: flex;
		flex-direction: column;
		gap: 1rem;
	}
	.svc-row {
		overflow: hidden;
		contain: layout paint;
		padding-block: 0.5rem;
		-webkit-mask-image: linear-gradient(to right, transparent, #000 2.5%, #000 97.5%, transparent);
		mask-image: linear-gradient(to right, transparent, #000 2.5%, #000 97.5%, transparent);
	}
	/* inside the container the rows end on the heading's lines: a softer, wider fade so the cards
	   dissolve into the page instead of being cut off by a hard edge */
	@media (min-width: 640px) {
		.svc-row {
			-webkit-mask-image: linear-gradient(to right, transparent, #000 5%, #000 95%, transparent);
			mask-image: linear-gradient(to right, transparent, #000 5%, #000 95%, transparent);
		}
	}
	.svc-track {
		display: flex;
		width: max-content;
		will-change: transform;
		animation: svc-slide var(--svc-duration, 60s) linear infinite;
	}
	.svc-track.reverse {
		animation-direction: reverse;
	}
	.svc-group {
		display: flex;
		flex: none;
		gap: var(--svc-gap);
		padding-right: var(--svc-gap); /* equals the gap, so the loop point is seamless */
	}
	.svc-cell {
		display: flex;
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
		grid-template-columns: repeat(var(--svc-n), var(--svc-card-w));
		gap: var(--svc-gap);
		justify-items: center;
	}

	/* pause: hover / keyboard focus on a row, the toggle button, or section off-screen */
	.svc-row:hover .svc-track,
	.svc-row:focus-within .svc-track,
	.svc-rows[data-paused='true'] .svc-track {
		animation-play-state: paused;
	}
	@keyframes svc-slide {
		to {
			transform: translate3d(-50%, 0, 0);
		}
	}

	.svc-pause {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		margin: 0.75rem 0 0 auto;
		padding: 0.375rem 0.75rem;
		border-radius: 9999px;
		font-size: 0.6875rem;
		font-weight: 700;
		cursor: pointer;
		color: var(--color-muted-foreground);
		background: var(--color-muted);
		border: 1px solid var(--color-border);
		transition: color 0.2s, border-color 0.2s;
	}
	.svc-pause:hover,
	.svc-pause:focus-visible {
		color: var(--color-primary);
		border-color: color-mix(in oklab, var(--color-primary) 50%, transparent);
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

	.svc-progress {
		display: none;
	}
	/* phones and touch screens: nothing moves by itself. Each row is swiped by hand, snaps to a card,
	   shows part of the next one as a hint, and answers a press. */
	@media (hover: none), (max-width: 639px) {
		.svc-rows {
			gap: 0.375rem;
			--svc-card-w: calc((100cqw - var(--svc-gap) * 3) / 3.3);
		}
		.svc-track {
			animation: none;
			will-change: auto;
		}
		.svc-row {
			overflow-x: auto;
			overscroll-behavior-x: contain;
			scroll-snap-type: x mandatory;
			scroll-padding-inline: 0.75rem;
			padding-inline: 0.75rem;
			scrollbar-width: none;
			-webkit-mask-image: none;
			mask-image: none;
		}
		.svc-row::-webkit-scrollbar {
			display: none;
		}
		.svc-cell {
			scroll-snap-align: start;
		}
		.clone,
		.decoy,
		.svc-pause {
			display: none;
		}
		.svc-card {
			-webkit-tap-highlight-color: transparent;
		}
		.svc-card:active {
			transform: scale(0.96);
			border-color: var(--color-primary);
			box-shadow: 0 0 0 2px color-mix(in oklab, var(--color-primary) 55%, transparent);
		}
		.svc-progress {
			display: block;
			width: 3.5rem;
			height: 0.25rem;
			margin: 0 auto 0.5rem;
			overflow: hidden;
			border-radius: 9999px;
			background: var(--color-muted);
		}
		.svc-progress span {
			display: block;
			width: 40%;
			height: 100%;
			border-radius: inherit;
			background: var(--color-primary);
		}
	}

	/* reduced motion: no animation, each row is a plain swipeable list without the repeated cards */
	@media (prefers-reduced-motion: reduce) {
		.svc-track {
			animation: none;
			width: auto;
		}
		.svc-row {
			overflow-x: auto;
			scroll-snap-type: x proximity;
			-webkit-mask-image: none;
			mask-image: none;
		}
		.svc-cell {
			scroll-snap-align: start;
		}
		.clone,
		.decoy,
		.svc-pause {
			display: none;
		}
		.svc-card,
		.svc-card:hover {
			transition: none;
			transform: none;
		}
	}
</style>
