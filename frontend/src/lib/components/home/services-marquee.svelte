<script lang="ts">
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
	}

	let {
		services,
		label,
		pauseLabel = 'Pause',
		playLabel = 'Play'
	}: { services: MarqueeService[]; label: string; pauseLabel?: string; playLabel?: string } = $props();

	/** cards per row group: wide enough that one group always covers an ultra-wide screen */
	const MIN_GROUP = 10;
	/** with this few services a moving marquee looks silly, show a still grid instead */
	const MIN_FOR_MOTION = 4;

	let paused = $state(false);
	let offscreen = $state(false);
	let root = $state<HTMLElement | null>(null);

	const animate = $derived(services.length >= MIN_FOR_MOTION);
	const rows = $derived([services.filter((_, i) => i % 2 === 0), services.filter((_, i) => i % 2 === 1)].filter((r) => r.length > 0));

	/** one loop group: the row's services repeated until it is wide enough; only the first pass is "real" */
	function groupOf(items: MarqueeService[]) {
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

{#snippet card(svc: MarqueeService, real: boolean)}
	{@const Icon = serviceIcon(svc.icon)}
	<a
		href={svc.href}
		class="svc-card group"
		tabindex={real ? undefined : -1}
		aria-hidden={real ? undefined : 'true'}
		data-sveltekit-preload-data="hover"
	>
		<div class="flex items-start justify-between gap-3">
			<span class="svc-icon"><Icon class="h-6 w-6" aria-hidden="true" /></span>
			{#if svc.badge}<span class="svc-badge">{svc.badge}</span>{/if}
		</div>
		<div class="mt-auto pt-6">
			<div class="flex items-center justify-between gap-2">
				<h3 class="svc-title">{svc.title}</h3>
				<ArrowRight class="svc-arrow h-4 w-4" aria-hidden="true" />
			</div>
			<p class="svc-sub">{svc.subtitle}</p>
		</div>
	</a>
{/snippet}

<div bind:this={root} class="svc-root" role="region" aria-label={label}>
	{#if animate}
		<div class="svc-rows" data-paused={paused || offscreen ? 'true' : 'false'}>
			{#each rows as items, r (r)}
				{@const group = groupOf(items)}
				<div class="svc-row">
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
	.svc-root {
		position: relative;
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
		-webkit-mask-image: linear-gradient(to right, transparent, #000 7%, #000 93%, transparent);
		mask-image: linear-gradient(to right, transparent, #000 7%, #000 93%, transparent);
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
		gap: 1rem;
		padding-right: 1rem; /* equals the gap, so the loop point is seamless */
	}
	.svc-cell {
		display: flex;
	}
	.svc-still {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr));
		gap: 1rem;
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
		display: flex;
		flex-direction: column;
		flex: none;
		width: 16.5rem;
		min-height: 10.5rem;
		padding: 1.25rem;
		border-radius: 1.75rem;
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
			width: 19rem;
			min-height: 11.5rem;
			padding: 1.5rem;
		}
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
		width: 3rem;
		height: 3rem;
		border-radius: 1rem;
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
		font-size: 1.125rem;
		font-weight: 800;
		line-height: 1.25;
		color: var(--color-foreground);
	}
	.svc-sub {
		margin-top: 0.375rem;
		font-size: 0.75rem;
		line-height: 1.5;
		color: var(--color-muted-foreground);
		display: -webkit-box;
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
