<script lang="ts">
	import { ChevronLeft, ChevronRight, MapPinOff } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import HomeStoreCard from './home-store-card.svelte';
	import HomeProductCard from './home-product-card.svelte';
	import SectionHeading from './section-heading.svelte';
	import type { HomeProduct, HomeScope, HomeStore } from './home-types';

	/**
	 * A horizontal rail of stores (recommended / trending / popular / one category).
	 * Loads only when it scrolls near the viewport, keeps its height while loading (no layout jump),
	 * and removes itself entirely when there is nothing to show for the visitor's area.
	 */
	let {
		mode,
		businessType = '',
		limit = 12,
		eyebrow = '',
		title,
		subtitle = '',
		href = '',
		linkLabel = '',
		eager = false,
		scope = 'local',
		cards,
		service = ''
	}: {
		mode: 'recommended' | 'trending' | 'popular' | 'category';
		businessType?: string;
		limit?: number;
		eyebrow?: string;
		title: string;
		subtitle?: string;
		href?: string;
		linkLabel?: string;
		/** load immediately (for the first rail below the hero) instead of when it nears the viewport */
		eager?: boolean;
		/** local = store cards near the visitor; global / collection = product cards */
		scope?: HomeScope;
		/** card type; defaults to stores for local and products for global / collection */
		cards?: 'stores' | 'products';
		/** food | pharmacy: only stores that really serve that service (see the server's relevance rules) */
		service?: string;
	} = $props();

	const kind = $derived(cards ?? (scope === 'local' ? 'stores' : 'products'));

	let root = $state<HTMLElement | null>(null);
	let scroller = $state<HTMLElement | null>(null);
	let visible = $state(false);
	$effect.pre(() => {
		if (eager) visible = true;
	});
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let stores = $state<(HomeStore | HomeProduct)[]>([]);
	let canPrev = $state(false);
	let canNext = $state(false);
	let seq = 0;

	// Start loading when the rail is within ~400px of the viewport. Checked right away (so rails already on
	// screen never wait), on scroll, and by IntersectionObserver; whichever fires first wins.
	$effect(() => {
		if (!root || visible) return;
		const el = root;
		const near = () => {
			const r = el.getBoundingClientRect();
			return r.top < window.innerHeight + 400 && r.bottom > -400;
		};
		if (near()) {
			visible = true;
			return;
		}
		const stop = () => {
			window.removeEventListener('scroll', onScroll);
			io?.disconnect();
		};
		const onScroll = () => {
			if (near()) {
				visible = true;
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
								visible = true;
								stop();
							}
						},
						{ rootMargin: '400px 0px' }
					);
		io?.observe(el);
		return stop;
	});

	async function load() {
		const mine = ++seq;
		status = 'loading';
		const params = new URLSearchParams({ mode, limit: String(limit) });
		if (service && kind === 'products') params.set('service', service);
		else if (businessType) params.set('business_type', businessType);
		if (Number.isFinite(userLocation.lat) && Number.isFinite(userLocation.lng)) {
			params.set('lat', String(userLocation.lat));
			params.set('lng', String(userLocation.lng));
		}
		try {
			if (kind === 'products') params.set('scope', scope);
			const res = await api.get<(HomeStore | HomeProduct)[]>(`/home/${kind}?${params}`);
			if (mine !== seq) return;
			stores = Array.isArray(res.data) ? res.data : [];
			status = 'ready';
		} catch {
			if (mine === seq) status = 'error';
		}
	}

	// Reload when the visitor, the place or the rail's own settings change.
	$effect(() => {
		if (!visible) return;
		void auth.user?.id;
		void userLocation.lat;
		void userLocation.lng;
		void mode;
		void businessType;
		void limit;
		void scope;
		void kind;
		void service;
		void load();
	});

	function measure() {
		if (!scroller) return;
		canPrev = scroller.scrollLeft > 4;
		canNext = scroller.scrollLeft + scroller.clientWidth < scroller.scrollWidth - 4;
	}
	$effect(() => {
		void stores;
		if (!scroller) return;
		measure();
		const ro = new ResizeObserver(measure);
		ro.observe(scroller);
		return () => ro.disconnect();
	});
	function page(dir: 1 | -1) {
		scroller?.scrollBy({ left: dir * scroller.clientWidth * 0.85, behavior: 'smooth' });
	}

	const empty = $derived(status === 'ready' && stores.length === 0);
	// The first rail explains an empty area instead of vanishing, so the page never just looks broken.
	const explainEmpty = $derived(empty && mode === 'recommended' && scope === 'local' && kind === 'stores');
	let locationOpen = $state(false);
	const isBn = $derived(i18n.isBangla);
</script>

<section bind:this={root} class="py-8 sm:py-10" class:hidden={empty && !explainEmpty} aria-label={title}>
	<SectionHeading {eyebrow} {title} {subtitle} {href} {linkLabel} />

	<div class="relative mx-auto mt-5 max-w-7xl px-4 sm:px-6 lg:px-8">
		{#if explainEmpty}
			<div class="flex flex-col items-start gap-3 rounded-2xl border border-dashed p-6 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex items-start gap-3">
					<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary"><MapPinOff class="h-5 w-5" aria-hidden="true" /></span>
					<div>
						<p class="font-bold text-foreground">{isBn ? `${userLocation.areaName || 'এই এলাকায়'} এ এখনো কোনো স্টোর নেই` : `No stores near ${userLocation.areaName || 'this area'} yet`}</p>
						<p class="text-sm text-muted-foreground">{isBn ? 'অন্য এলাকা বেছে নিয়ে দেখুন কাছে কী আছে।' : 'Pick another area to see what is available around it.'}</p>
					</div>
				</div>
				<Button type="button" variant="outline" class="shrink-0 rounded-full" onclick={() => (locationOpen = true)}>{isBn ? 'এলাকা বদলান' : 'Change location'}</Button>
			</div>
		{:else if status === 'error'}
			<div class="flex items-center justify-between gap-3 rounded-2xl border border-dashed p-5 text-sm text-muted-foreground">
				<span>{isBn ? 'লোড করা যায়নি।' : 'Could not load this section.'}</span>
				<Button type="button" size="sm" variant="outline" onclick={load}>{isBn ? 'আবার চেষ্টা করুন' : 'Try again'}</Button>
			</div>
		{:else}
			<div
				bind:this={scroller}
				onscroll={measure}
				class="rail -mx-1 flex snap-x snap-mandatory gap-4 overflow-x-auto px-1 pb-3 pt-1"
				role="list"
				tabindex="-1"
			>
				{#if status === 'loading'}
					{#each Array(4) as _, i (i)}
						<div class="w-60 shrink-0 animate-pulse overflow-hidden rounded-[1.25rem] border sm:w-64" role="status" aria-label={isBn ? 'লোড হচ্ছে' : 'Loading'}>
							<div class="{kind === 'stores' ? 'aspect-[16/10]' : 'aspect-[4/3]'} bg-muted"></div>
							<div class="space-y-2 p-3.5"><div class="h-3 w-3/4 rounded bg-muted"></div><div class="h-3 w-1/2 rounded bg-muted"></div></div>
						</div>
					{/each}
				{:else}
					{#each stores as s (s.id)}
						<div class="w-60 shrink-0 snap-start sm:w-64" role="listitem">
							{#if kind === 'stores'}<HomeStoreCard store={s as HomeStore} />{:else}<HomeProductCard product={s as HomeProduct} />{/if}
						</div>
					{/each}
				{/if}
			</div>

			{#if status === 'ready'}
				{#if canPrev}
					<Button type="button" variant="outline" size="icon" class="absolute left-1 top-[38%] hidden h-9 w-9 rounded-full shadow-md md:inline-flex" onclick={() => page(-1)} aria-label={isBn ? 'আগের' : 'Previous'}>
						<ChevronLeft class="h-4 w-4" />
					</Button>
				{/if}
				{#if canNext}
					<Button type="button" variant="outline" size="icon" class="absolute right-1 top-[38%] hidden h-9 w-9 rounded-full shadow-md md:inline-flex" onclick={() => page(1)} aria-label={isBn ? 'পরের' : 'Next'}>
						<ChevronRight class="h-4 w-4" />
					</Button>
				{/if}
			{/if}
		{/if}
	</div>
</section>

<LocationModal bind:isOpen={locationOpen} />

<style>
	.rail {
		scrollbar-width: none;
		-webkit-overflow-scrolling: touch;
		overscroll-behavior-x: contain;
	}
	.rail::-webkit-scrollbar {
		display: none;
	}
</style>
