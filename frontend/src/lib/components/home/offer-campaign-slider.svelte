<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { ArrowRight, ArrowLeft, Star, Clock, Heart, Flame, MapPin } from 'lucide-svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	interface DealRestaurant {
		id: number | string;
		name: string;
		rating: number;
		totalReviews: string;
		deliveryTime: string;
		distanceText?: string;
		priceLevel: string;
		cuisine: string;
		imageUrl: string;
		discountText?: string;
	}

	interface Props {
		title: string;
		subtitle?: string;
		discountPercent?: number;
		/** Real restaurants where the campaign applies. Nothing is shown without them. */
		restaurants?: DealRestaurant[];
		/** Campaign end time (ISO). The countdown is shown only when it ends within 24 hours. */
		expiresAt?: string;
	}

	let { title, subtitle = '', discountPercent = 0, restaurants, expiresAt }: Props = $props();

	let dealList = $derived(restaurants ?? []);

	// Real countdown to the campaign's end (only when it ends within a day).
	let nowMs = $state(Date.now());
	let timerInterval: any = null;
	const endMs = $derived(expiresAt ? new Date(expiresAt).getTime() : NaN);
	const remainingSeconds = $derived(
		Number.isFinite(endMs) ? Math.max(0, Math.floor((endMs - nowMs) / 1000)) : -1
	);
	const showCountdown = $derived(remainingSeconds > 0 && remainingSeconds <= 24 * 3600);
	const formattedTime = $derived.by(() => {
		const h = Math.floor(remainingSeconds / 3600);
		const m = Math.floor((remainingSeconds % 3600) / 60);
		const s = remainingSeconds % 60;
		const mm = m.toString().padStart(2, '0');
		const ss = s.toString().padStart(2, '0');
		return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
	});
	const validTill = $derived.by(() => {
		if (!Number.isFinite(endMs)) return '';
		const d = new Date(endMs);
		const sameYear = d.getFullYear() === new Date().getFullYear();
		return d.toLocaleDateString(i18n.isBangla ? 'bn-BD' : 'en-GB', {
			day: 'numeric',
			month: 'short',
			...(sameYear ? {} : { year: 'numeric' })
		});
	});

	// Slider Scrolling State
	let sliderRef = $state<HTMLDivElement | null>(null);
	let canScrollLeft = $state(false);
	let canScrollRight = $state(true);
	let isDragging = $state(false);
	let startX = 0;
	let scrollLeftPos = 0;

	function checkScroll() {
		if (!sliderRef) return;
		canScrollLeft = sliderRef.scrollLeft > 10;
		canScrollRight =
			sliderRef.scrollLeft + sliderRef.clientWidth < sliderRef.scrollWidth - 10;
	}

	function slide(direction: 'left' | 'right') {
		if (!sliderRef) return;
		const amount = Math.max(sliderRef.clientWidth * 0.75, 280);
		sliderRef.scrollBy({
			left: direction === 'left' ? -amount : amount,
			behavior: 'smooth'
		});
		setTimeout(checkScroll, 350);
	}

	function handleMouseDown(e: MouseEvent) {
		if (!sliderRef) return;
		isDragging = true;
		startX = e.pageX - sliderRef.offsetLeft;
		scrollLeftPos = sliderRef.scrollLeft;
	}

	function handleMouseMove(e: MouseEvent) {
		if (!isDragging || !sliderRef) return;
		e.preventDefault();
		const x = e.pageX - sliderRef.offsetLeft;
		const walk = (x - startX) * 1.5;
		sliderRef.scrollLeft = scrollLeftPos - walk;
		checkScroll();
	}

	function stopDragging() {
		isDragging = false;
	}

	onMount(() => {
		checkScroll();
		timerInterval = setInterval(() => {
			nowMs = Date.now();
		}, 1000);
	});

	onDestroy(() => {
		if (timerInterval) clearInterval(timerInterval);
	});
</script>

<!-- ===================================================================== -->
<!-- PROMOTIONAL OFFER CAMPAIGN SLIDER (Matching media_1794741956689_45825604) -->
<!-- ===================================================================== -->
{#if dealList.length > 0}
<section class="relative overflow-hidden rounded-3xl bg-gradient-to-r from-[#ffe1ea] via-[#fff0f4] to-[#ffdfe8] border border-pink-200/90 dark:from-[#071F17] dark:via-[#0A2B20] dark:to-[#061B14] dark:border-[#00EB79]/20 shadow-2xs dark:shadow-lg p-3.5 sm:p-5 md:p-6 transition-all">
	<!-- Subtle Decorative Background Glow -->
	<div class="absolute -top-12 -left-12 w-48 h-48 bg-pink-300/20 dark:bg-[#00EB79]/10 rounded-full blur-2xl pointer-events-none"></div>
	<div class="absolute -bottom-12 -right-12 w-64 h-64 bg-rose-300/20 dark:bg-emerald-400/10 rounded-full blur-3xl pointer-events-none"></div>

	<!-- 1. TOP HEADER (Gift Box Icon + Title + Subtitle + Countdown Timer) -->
	<div class="relative z-10 flex items-center justify-between gap-3 mb-3.5 sm:mb-4.5">
		<!-- Left: 3D Gift Box + Text Info -->
		<div class="flex items-center gap-2.5 sm:gap-3.5 min-w-0">
			<!-- 3D Exploding Gift Box Icon -->
			<div class="relative w-11 h-11 sm:w-13 sm:h-13 shrink-0 flex items-center justify-center">
				<div class="absolute inset-0 bg-[#E21A70]/15 dark:bg-[#00EB79]/20 rounded-2xl blur-xs"></div>
				<svg viewBox="0 0 48 48" class="w-full h-full drop-shadow-md select-none transform hover:rotate-3 transition-transform" fill="none" xmlns="http://www.w3.org/2000/svg">
					<rect x="8" y="18" width="32" height="24" rx="4" class="fill-[#D91668] dark:fill-[#00C967]" />
					<rect x="8" y="18" width="16" height="24" rx="4" class="fill-[#C2125B] dark:fill-[#00A354]" />
					<rect x="20" y="18" width="8" height="24" class="fill-white dark:fill-[#04110D]" />
					<g transform="rotate(-8 24 16)">
						<rect x="6" y="12" width="36" height="7" rx="3" class="fill-[#E21A70] dark:fill-[#00EB79] stroke-white dark:stroke-[#04110D]" stroke-width="1.5" />
						<rect x="20" y="12" width="8" height="7" class="fill-white dark:fill-[#04110D]" />
						<path d="M18 10C18 7.5 21 6 24 9C27 6 30 7.5 30 10C30 12 24 12.5 24 12.5C24 12.5 18 12 18 10Z" class="fill-white dark:fill-[#00EB79]" />
					</g>
					<circle cx="8" cy="10" r="1.5" fill="#FFAA00" />
					<circle cx="38" cy="11" r="1.5" fill="#00EB79" />
					<circle cx="42" cy="16" r="1" fill="#FFAA00" />
					<path d="M22 4L23.5 7.5L27 9L23.5 10.5L22 14L20.5 10.5L17 9L20.5 7.5L22 4Z" fill="#FFAA00" />
				</svg>
			</div>

			<!-- Title and Subtitle -->
			<div class="min-w-0">
				<h2 class="text-base sm:text-xl md:text-2xl font-black text-slate-900 dark:text-white tracking-tight leading-tight truncate">
					{title}
				</h2>
				<p class="text-[11px] sm:text-xs md:text-sm font-semibold text-[#b81258] dark:text-[#00EB79] truncate leading-tight mt-0.5">
					{subtitle}
				</p>
			</div>
		</div>

		<!-- Right: Countdown Timer Badge -->
		<div class="shrink-0 flex items-center">
			<div class="bg-[#96124C] hover:bg-[#850f42] text-white dark:bg-[#00EB79] dark:hover:bg-[#00D16B] dark:text-[#04110D] transition-colors font-mono font-extrabold text-xs sm:text-sm px-2.5 sm:px-3 py-1 sm:py-1.5 rounded-lg shadow-sm flex items-center gap-1 tracking-wider select-none">
				<span>{showCountdown ? formattedTime : validTill ? (t('ui_till', { p0: validTill })) : ''}</span>
			</div>
		</div>
	</div>

	<!-- 2. HORIZONTAL RESTAURANT CARDS SLIDER -->
	<div class="relative group/slider-track">
		{#if canScrollLeft}
			<button
				type="button"
				onclick={() => slide('left')}
				aria-label="Previous offers"
				class="absolute -left-2 sm:-left-3.5 top-1/2 -translate-y-1/2 z-20 w-8 h-8 sm:w-9 sm:h-9 rounded-full bg-white dark:bg-[#091D16] shadow-lg border border-slate-200 dark:border-white/15 flex items-center justify-center text-slate-700 dark:text-white/80 hover:text-[#E21A70] dark:hover:text-[#00EB79] hover:scale-110 active:scale-95 transition-all cursor-pointer"
			>
				<ArrowLeft class="w-4 h-4 stroke-[2.2]" />
			</button>
		{/if}

		{#if canScrollRight}
			<button
				type="button"
				onclick={() => slide('right')}
				aria-label="Next offers"
				class="absolute -right-2 sm:-right-3.5 top-1/2 -translate-y-1/2 z-20 w-8 h-8 sm:w-9 sm:h-9 rounded-full bg-white dark:bg-[#091D16] shadow-lg border border-slate-200 dark:border-white/15 flex items-center justify-center text-slate-700 dark:text-white/80 hover:text-[#E21A70] dark:hover:text-[#00EB79] hover:scale-110 active:scale-95 transition-all cursor-pointer"
			>
				<ArrowRight class="w-4 h-4 stroke-[2.2]" />
			</button>
		{/if}

		<div
			bind:this={sliderRef}
			onscroll={checkScroll}
			onmousedown={handleMouseDown}
			onmousemove={handleMouseMove}
			onmouseup={stopDragging}
			onmouseleave={stopDragging}
			class="flex items-stretch gap-3 sm:gap-4 overflow-x-auto no-scrollbar scrollbar-none py-1 select-none {isDragging ? 'cursor-grabbing scroll-auto' : 'cursor-grab scroll-smooth'}"
			style="-webkit-overflow-scrolling: touch;"
			role="region"
			aria-label="Offers slider"
		>
			{#each dealList as item}
				<a
					href="/restaurants/{item.id}"
					class="w-52 sm:w-60 md:w-64 flex-shrink-0 bg-white dark:bg-[#091D16] rounded-2xl overflow-hidden shadow-xs hover:shadow-lg border border-pink-100 hover:border-pink-200 dark:border-white/10 dark:hover:border-[#00EB79]/45 transition-all duration-200 group flex flex-col justify-between cursor-pointer"
				>
					<div class="relative w-full aspect-[16/10] bg-slate-100 dark:bg-[#0B241B] overflow-hidden">
						<img
							src={item.imageUrl}
							alt={item.name}
							loading="lazy"
							class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300 pointer-events-none"
						/>

						{#if item.discountText}
							<div class="absolute top-2 left-2 z-10">
								<span class="inline-flex items-center px-2 py-0.5 rounded-lg bg-[#E21A70] text-white dark:bg-[#00EB79] dark:text-[#04110D] text-[10px] sm:text-[11px] font-extrabold shadow-xs tracking-wide">
									{item.discountText}
								</span>
							</div>
						{/if}

						<button
							type="button"
							onclick={(e) => {
								e.preventDefault();
								e.stopPropagation();
							}}
							aria-label="Add to favorites"
							class="absolute top-2 right-2 z-10 w-6 h-6 rounded-full bg-white/90 dark:bg-[#04110D]/80 backdrop-blur-xs text-slate-500 dark:text-white/70 hover:text-[#E21A70] dark:hover:text-[#00EB79] flex items-center justify-center transition-colors shadow-2xs cursor-pointer"
						>
							<Heart class="w-3.5 h-3.5" />
						</button>

						<div class="absolute bottom-2 left-2 right-2 z-10 flex items-center justify-between gap-1 pointer-events-none">
							<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-slate-950/75 dark:bg-[#04110D]/80 text-cyan-300 dark:text-teal-300 text-[9px] font-bold backdrop-blur-xs">
								<MapPin class="w-2.5 h-2.5" />
								{item.distanceText || (t('15_km'))}
							</span>
							<span class="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md bg-slate-950/75 dark:bg-[#04110D]/80 text-emerald-300 dark:text-[#00EB79] text-[9px] font-bold backdrop-blur-xs">
								<Clock class="w-2.5 h-2.5" />
								{item.deliveryTime}
							</span>
						</div>
					</div>

					<div class="p-2.5 sm:p-3 flex flex-col justify-between flex-1">
						<div class="flex items-center justify-between gap-1.5">
							<h3 class="text-xs sm:text-sm font-bold text-slate-900 dark:text-white group-hover:text-[#E21A70] dark:group-hover:text-[#00EB79] transition-colors truncate">
								{item.name}
							</h3>
							<div class="flex items-center gap-1 text-[11px] sm:text-xs font-bold text-slate-700 dark:text-white/80 shrink-0">
								{#if item.rating > 0}
									<Star class="w-3 h-3 fill-amber-500 text-amber-500 dark:fill-amber-400 dark:text-amber-400" />
									<span>{item.rating.toFixed(1)}</span>
									<span class="text-slate-400 dark:text-white/45 font-normal">({item.totalReviews})</span>
								{:else}
									<span class="text-[10px] text-emerald-600 dark:text-emerald-400">{t('new_3')}</span>
								{/if}
							</div>
						</div>

						<div class="mt-1 text-[11px] sm:text-xs text-slate-500 dark:text-white/55 font-medium truncate flex items-center gap-1.5">
							<span>{item.distanceText || ''}</span>
							<span class="text-slate-300 dark:text-white/25">•</span>
							<span>{item.deliveryTime}</span>
							<span class="text-slate-300 dark:text-white/25">•</span>
							<span class="truncate">{item.cuisine}</span>
						</div>
					</div>
				</a>
			{/each}
		</div>
	</div>
</section>
{/if}
