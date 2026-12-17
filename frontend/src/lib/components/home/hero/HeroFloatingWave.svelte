<script lang="ts">
	import { onDestroy } from 'svelte';
	import { goto } from '$app/navigation';
	import { country } from '$lib/stores/country.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { heroShowcaseStore, type HeroShowcaseItem } from '$lib/stores/hero-showcase.svelte';
	import { X } from 'lucide-svelte';

	let dismissed = $state(false);
	let activeItem = $state<HeroShowcaseItem | null>(null);
	let runKey = $state(0);
	let itemCursor = 0;

	let startTimer: ReturnType<typeof setTimeout> | null = null;
	let hideTimer: ReturnType<typeof setTimeout> | null = null;
	let nextTimer: ReturnType<typeof setTimeout> | null = null;
	let hovered = $state(false);
	let pendingHideAfterHover = false;

	function clearAllTimers() {
		if (startTimer) { clearTimeout(startTimer); startTimer = null; }
		if (hideTimer) { clearTimeout(hideTimer); hideTimer = null; }
		if (nextTimer) { clearTimeout(nextTimer); nextTimer = null; }
	}

	function scheduleNext(delayMs: number) {
		clearAllTimers();
		if (dismissed) return;
		const cfg = heroShowcaseStore.config;
		if (!cfg || !cfg.enabled || !cfg.items?.length) {
			activeItem = null;
			return;
		}
		startTimer = setTimeout(() => {
			launchOne();
		}, delayMs);
	}

	function launchOne() {
		if (dismissed) return;
		const cfg = heroShowcaseStore.config;
		if (!cfg || !cfg.enabled || !cfg.items?.length) {
			activeItem = null;
			return;
		}
		const list = cfg.items;
		activeItem = list[itemCursor % list.length];
		itemCursor = (itemCursor + 1) % list.length;
		runKey += 1;
		pendingHideAfterHover = false;

		const durationMs = Math.max(6, cfg.duration_seconds || 14) * 1000;
		const gapMs = Math.max(5, cfg.interval_seconds || 22) * 1000;

		hideTimer = setTimeout(() => {
			if (hovered) {
				pendingHideAfterHover = true;
				return;
			}
			activeItem = null;
			nextTimer = setTimeout(() => launchOne(), gapMs);
		}, durationMs + 150);
	}

	function handleMouseLeave() {
		hovered = false;
		if (pendingHideAfterHover) {
			pendingHideAfterHover = false;
			activeItem = null;
			const gapMs = Math.max(5, heroShowcaseStore.config?.interval_seconds || 22) * 1000;
			nextTimer = setTimeout(() => launchOne(), gapMs);
		}
	}

	function handleBubbleClick(item: HeroShowcaseItem) {
		const href = (item.href || '/food').trim();
		if (href.startsWith('http://') || href.startsWith('https://')) {
			window.open(href, '_blank', 'noopener,noreferrer');
		} else {
			void goto(href);
		}
	}

	function handleDismiss(e: MouseEvent) {
		e.stopPropagation();
		dismissed = true;
		activeItem = null;
		clearAllTimers();
	}

	$effect(() => {
		const cc = (country.code || '').toUpperCase();
		void heroShowcaseStore.load(cc);
	});

	$effect(() => {
		const cfg = heroShowcaseStore.config;
		if (dismissed || !cfg || !cfg.enabled || !cfg.items?.length) {
			clearAllTimers();
			activeItem = null;
			return;
		}
		itemCursor = 0;
		const initialMs = Math.max(0, cfg.initial_delay_seconds ?? 3) * 1000;
		scheduleNext(initialMs);
		return () => clearAllTimers();
	});

	onDestroy(() => {
		clearAllTimers();
	});

	const durationSec = $derived(Math.max(6, heroShowcaseStore.config?.duration_seconds || 14));
</script>

{#if !dismissed && activeItem}
	{#key runKey}
		<div
			class="pointer-events-none absolute inset-x-0 top-[14%] sm:top-[16%] h-[160px] sm:h-[200px] z-20 overflow-visible"
			aria-live="off"
		>
			<div
				class="kazi-wave-x pointer-events-auto absolute top-0 left-0 {hovered ? 'kazi-paused' : ''}"
				style="--wave-dur: {durationSec}s;"
				role="presentation"
				onmouseenter={() => (hovered = true)}
				onmouseleave={handleMouseLeave}
			>
				<div class="kazi-wave-y {hovered ? 'kazi-paused' : ''}" style="--wave-dur: {durationSec}s;">
					<div class="group relative flex flex-col items-center">
						<button
							type="button"
							onclick={() => activeItem && handleBubbleClick(activeItem)}
							aria-label={`Explore ${activeItem.title}`}
							title={activeItem.title}
							class="relative w-14 h-14 sm:w-[70px] sm:h-[70px] rounded-full p-1 bg-white/95 dark:bg-slate-900/95 ring-2 ring-emerald-400/70 dark:ring-emerald-400/60 shadow-[0_12px_32px_-8px_rgba(16,185,129,0.45)] hover:scale-115 hover:ring-indigo-500 transition-transform duration-300 cursor-pointer overflow-hidden"
						>
							<img
								src={mediaUrl(activeItem.image_url)}
								alt={activeItem.title}
								class="w-full h-full rounded-full object-cover"
							/>
						</button>

						<button
							type="button"
							onclick={handleDismiss}
							aria-label="Hide floating showcase"
							title="Hide"
							class="opacity-0 group-hover:opacity-100 absolute -top-1.5 -right-1.5 w-5 h-5 rounded-full bg-slate-900/85 text-white flex items-center justify-center shadow transition-opacity cursor-pointer"
						>
							<X class="w-3 h-3" />
						</button>

						<div class="mt-1.5 px-2.5 py-0.5 rounded-full bg-white/95 dark:bg-slate-900/95 border border-slate-200/90 dark:border-slate-700/80 shadow-sm text-[10px] sm:text-[11px] font-bold text-slate-800 dark:text-slate-100 whitespace-nowrap max-w-[140px] truncate transition-all group-hover:border-emerald-400">
							{activeItem.title}
						</div>
					</div>
				</div>
			</div>
		</div>
	{/key}
{/if}

<style>
	.kazi-wave-x {
		animation: kaziWaveAcross var(--wave-dur, 14s) linear forwards;
		will-change: transform, opacity;
	}
	.kazi-wave-y {
		animation: kaziWaveBob calc(var(--wave-dur, 14s) * 0.5) ease-in-out infinite alternate;
		will-change: transform;
	}
	.kazi-paused {
		animation-play-state: paused !important;
	}

	@keyframes kaziWaveAcross {
		0% {
			transform: translateX(-96px);
			opacity: 0;
		}
		7% {
			opacity: 1;
		}
		92% {
			opacity: 1;
		}
		100% {
			transform: translateX(calc(100vw + 96px));
			opacity: 0;
		}
	}

	@keyframes kaziWaveBob {
		0% {
			transform: translateY(8px) rotate(-3deg);
		}
		50% {
			transform: translateY(78px) rotate(3deg);
		}
		100% {
			transform: translateY(14px) rotate(-2deg);
		}
	}
</style>
