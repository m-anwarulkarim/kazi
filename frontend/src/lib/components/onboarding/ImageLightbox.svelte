<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import {
		ChevronLeft,
		ChevronRight,
		ExternalLink,
		X,
		ZoomIn,
		ZoomOut,
		RotateCw,
		Maximize2
	} from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	export interface LightboxItem {
		key: string;
		label: string;
		url: string;
	}

	interface Props {
		items: LightboxItem[];
		/** Index of the open image, or null when closed. */
		index: number | null;
		onClose: () => void;
		onIndexChange: (index: number) => void;
	}

	let { items, index, onClose, onIndexChange }: Props = $props();

	const current = $derived(index !== null ? items[index] : undefined);
	let broken = $state(false);
	let closeButton = $state<HTMLButtonElement>();

	let zoom = $state(1);
	let rotation = $state(0);

	$effect(() => {
		// A new image gets a fresh chance to load and resets view transforms.
		if (current?.url) {
			broken = false;
			zoom = 1;
			rotation = 0;
		}
	});

	function zoomIn() {
		zoom = Math.min(3, Math.round((zoom + 0.25) * 100) / 100);
	}

	function zoomOut() {
		zoom = Math.max(0.5, Math.round((zoom - 0.25) * 100) / 100);
	}

	function resetView() {
		zoom = 1;
		rotation = 0;
	}

	function rotateRight() {
		rotation = (rotation + 90) % 360;
	}

	// Lock page scroll and move focus into the dialog while it is open.
	$effect(() => {
		if (!current) return;
		const previous = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		closeButton?.focus();
		return () => {
			document.body.style.overflow = previous;
		};
	});

	function step(delta: number) {
		if (index === null || items.length < 2) return;
		onIndexChange((index + delta + items.length) % items.length);
	}

	function onKeydown(e: KeyboardEvent) {
		if (!current) return;
		if (e.key === 'Escape') onClose();
		else if (e.key === 'ArrowLeft') step(-1);
		else if (e.key === 'ArrowRight') step(1);
		else if (e.key === '+' || e.key === '=') zoomIn();
		else if (e.key === '-' || e.key === '_') zoomOut();
		else if (e.key === 'r' || e.key === 'R') rotateRight();
		else if (e.key === '0') resetView();
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#if current}
	<div
		class="fixed inset-0 z-[100] flex flex-col bg-slate-950/95 backdrop-blur-md select-none"
		role="dialog"
		aria-modal="true"
		aria-label={current.label}
	>
		<!-- Top Bar -->
		<header class="relative z-20 flex items-center justify-between gap-3 px-4 py-3 bg-slate-900/80 border-b border-white/10 text-white">
			<div class="min-w-0 flex items-center gap-3">
				<div>
					<p class="truncate text-sm font-bold tracking-wide">{current.label}</p>
					{#if items.length > 1 && index !== null}
						<p class="text-xs text-white/60 font-mono">{index + 1} / {items.length}</p>
					{/if}
				</div>
			</div>

			<!-- Controls: Zoom In, Zoom Out, Reset, Rotate, Open Original, Close -->
			<div class="flex items-center gap-1.5 sm:gap-2">
				<!-- Zoom Controls -->
				<div class="flex items-center bg-white/10 rounded-xl p-0.5 border border-white/10">
					<button
						type="button"
						onclick={zoomOut}
						disabled={zoom <= 0.5}
						class="inline-flex h-8 w-8 items-center justify-center rounded-lg hover:bg-white/20 disabled:opacity-40 disabled:hover:bg-transparent transition-colors text-white"
						title={i18n.isBangla ? 'ছোট করুন (-)' : 'Zoom out (-)'}
						aria-label={i18n.isBangla ? 'ছোট করুন' : 'Zoom out'}
					>
						<ZoomOut class="h-4 w-4" />
					</button>

					<button
						type="button"
						onclick={resetView}
						class="px-2 text-xs font-mono font-bold hover:bg-white/20 rounded-md h-8 inline-flex items-center text-white"
						title={i18n.isBangla ? 'রিসেট (0)' : 'Reset (0)'}
					>
						{Math.round(zoom * 100)}%
					</button>

					<button
						type="button"
						onclick={zoomIn}
						disabled={zoom >= 3}
						class="inline-flex h-8 w-8 items-center justify-center rounded-lg hover:bg-white/20 disabled:opacity-40 disabled:hover:bg-transparent transition-colors text-white"
						title={i18n.isBangla ? 'বড় করুন (+)' : 'Zoom in (+)'}
						aria-label={i18n.isBangla ? 'বড় করুন' : 'Zoom in'}
					>
						<ZoomIn class="h-4 w-4" />
					</button>
				</div>

				<!-- Rotate Control -->
				<button
					type="button"
					onclick={rotateRight}
					class="inline-flex h-9 w-9 items-center justify-center rounded-xl bg-white/10 hover:bg-white/20 border border-white/10 transition-colors text-white"
					title={i18n.isBangla ? 'ঘোরান ৯০° (R)' : 'Rotate 90° (R)'}
					aria-label={i18n.isBangla ? 'ঘোরান' : 'Rotate'}
				>
					<RotateCw class="h-4 w-4" />
				</button>

				<!-- Open Original -->
				<a
					href={mediaUrl(current.url)}
					target="_blank"
					rel="noopener noreferrer"
					class="inline-flex h-9 items-center gap-1.5 rounded-xl bg-white/10 hover:bg-white/20 px-3 text-xs font-semibold border border-white/10 transition-colors text-white"
					title={i18n.isBangla ? 'আসল ফাইল নতুন ট্যাবে খুলুন' : 'Open original file in new tab'}
				>
					<ExternalLink class="h-3.5 w-3.5" aria-hidden="true" />
					<span class="hidden sm:inline">{i18n.isBangla ? 'আসল ফাইল' : 'Original'}</span>
				</a>

				<!-- Close -->
				<button
					bind:this={closeButton}
					type="button"
					onclick={onClose}
					class="inline-flex h-9 w-9 items-center justify-center rounded-xl bg-rose-500/20 hover:bg-rose-500/40 text-rose-300 border border-rose-500/30 transition-colors"
					title={i18n.isBangla ? 'বন্ধ করুন (Esc)' : 'Close (Esc)'}
					aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
				>
					<X class="h-4 w-4" aria-hidden="true" />
				</button>
			</div>
		</header>

		<!-- Main Image Stage -->
		<div class="relative z-10 flex min-h-0 flex-1 items-center justify-center p-4 sm:p-6 overflow-hidden">
			<!-- Click outside backdrop to close -->
			<button
				type="button"
				class="absolute inset-0 cursor-zoom-out bg-transparent border-0"
				aria-label={i18n.isBangla ? 'বন্ধ করুন' : 'Close'}
				onclick={onClose}
				tabindex="-1"
			></button>

			{#if broken}
				<div class="relative z-10 rounded-2xl bg-white/10 p-8 text-center text-white max-w-sm border border-white/15">
					<p class="text-sm font-bold">{i18n.isBangla ? 'ছবিটি লোড করা সম্ভব হয়নি' : 'This image cannot be loaded'}</p>
					<p class="mt-2 text-xs text-white/70 leading-relaxed">
						{i18n.isBangla ? 'নিচের বাটনে ক্লিক করে মূল ফাইলটি সরাসরি নতুন ট্যাবে খুলুন।' : 'Click the button below to view the file directly in a new tab.'}
					</p>
					<a
						href={mediaUrl(current.url)}
						target="_blank"
						rel="noopener noreferrer"
						class="mt-4 inline-flex items-center gap-1.5 px-4 py-2 rounded-xl bg-[#5B4DFF] text-white text-xs font-bold hover:bg-[#4b3de6]"
					>
						<ExternalLink class="w-3.5 h-3.5" />
						{i18n.isBangla ? 'সরাসরি ব্রাউজারে খুলুন' : 'Open in Browser'}
					</a>
				</div>
			{:else}
				<div class="relative z-10 max-h-full max-w-full flex items-center justify-center overflow-auto pointer-events-auto">
					<img
						src={mediaUrl(current.url)}
						alt={current.label}
						style="transform: scale({zoom}) rotate({rotation}deg); transform-origin: center center; transition: transform 0.18s cubic-bezier(0.2, 0, 0, 1);"
						class="max-h-[82vh] max-w-[90vw] rounded-xl object-contain shadow-2xl ring-1 ring-white/10 cursor-move"
						onerror={() => (broken = true)}
					/>
				</div>
			{/if}
		</div>

		<!-- Bottom Thumbnail Indicator / Helper text -->
		<footer class="relative z-20 py-2.5 px-4 bg-slate-900/60 border-t border-white/5 text-center text-[11px] text-white/50">
			<span>{i18n.isBangla ? 'নেভিগেশন: ← / → তীরচিহ্ন • জুম: + / - • ঘোরান: R • রিসেট: 0' : 'Navigation: ← / → keys • Zoom: + / - • Rotate: R • Reset: 0'}</span>
		</footer>

		<!-- Next / Prev Chevrons -->
		{#if items.length > 1}
			<button
				type="button"
				onclick={() => step(-1)}
				class="absolute left-4 top-1/2 z-30 inline-flex h-12 w-12 -translate-y-1/2 items-center justify-center rounded-2xl bg-slate-900/80 text-white hover:bg-[#5B4DFF] border border-white/15 transition-all shadow-xl hover:scale-105"
				aria-label={i18n.isBangla ? 'আগের ছবি' : 'Previous image'}
				title={i18n.isBangla ? 'আগের ছবি (←)' : 'Previous image (←)'}
			>
				<ChevronLeft class="h-6 w-6" aria-hidden="true" />
			</button>
			<button
				type="button"
				onclick={() => step(1)}
				class="absolute right-4 top-1/2 z-30 inline-flex h-12 w-12 -translate-y-1/2 items-center justify-center rounded-2xl bg-slate-900/80 text-white hover:bg-[#5B4DFF] border border-white/15 transition-all shadow-xl hover:scale-105"
				aria-label={i18n.isBangla ? 'পরের ছবি' : 'Next image'}
				title={i18n.isBangla ? 'পরের ছবি (→)' : 'Next image (→)'}
			>
				<ChevronRight class="h-6 w-6" aria-hidden="true" />
			</button>
		{/if}
	</div>
{/if}
