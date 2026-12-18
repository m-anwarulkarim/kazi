<script lang="ts">
	import { MapPinOff } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import LocationModal from '$lib/components/layout/location-modal.svelte';
	import OutOfZoneState from '$lib/components/shared/OutOfZoneState.svelte';
	import HomeStoreCard from './home-store-card.svelte';
	import HomeProductCard from './home-product-card.svelte';
	import SectionHeading from './section-heading.svelte';
	import type { HomeProduct, HomeScope, HomeStore } from './home-types';
	import { sectionSize } from '$lib/utils/section-size.svelte';
	import { railKey, readRail, roundCoord, writeRail } from '$lib/utils/rail-cache';

	const RELOAD_DELAY_MS = 120;

	/**
	 * A grid of stores or products (recommended / trending / popular / one category): 8 on phones,
	 * 16 on desktop, then "see more". Loads only when it scrolls near the viewport, keeps its height while loading (no layout jump),
	 * and removes itself entirely when there is nothing to show for the visitor's area.
	 */
	let {
		mode,
		businessType = '',
		eyebrow = '',
		title,
		subtitle = '',
		href = '',
		linkLabel = '',
		eager = false,
		scope = 'local',
		cards,
		sectionId = '',
		service = '',
		showOutOfZoneFallback = true
	}: {
		mode: 'recommended' | 'trending' | 'popular' | 'category' | 'reorder';
		businessType?: string;
		/** kept for the admin's layout settings; the grid size follows the screen */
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
		/** card type; supports products, stores, or both tabs */
		cards?: 'stores' | 'products' | 'products_and_stores';
		sectionId?: string;
		/** food | pharmacy: only stores that really serve that service (see the server's relevance rules) */
		service?: string;
		showOutOfZoneFallback?: boolean;
	} = $props();

	let activeSubTab = $state<'products' | 'stores'>('products');
	// "Order again" is always products; products_and_stores lets the visitor switch tabs
	const kind = $derived<'stores' | 'products'>(
		mode === 'reorder'
			? 'products'
			: cards === 'products_and_stores'
				? activeSubTab
				: (cards ?? (scope === 'local' ? 'stores' : 'products'))
	);
	const displaySubtitle = $derived(
		kind === 'products' && subtitle && /^stores picked/i.test(subtitle.trim())
			? 'Products picked from what you like and what is near you'
			: subtitle
	);

	let root = $state<HTMLElement | null>(null);
	let pages = $state(1);
	let visible = $state(false);
	$effect.pre(() => {
		if (eager) visible = true;
	});
	let status = $state<'loading' | 'ready' | 'error'>('loading');
	let stores = $state<(HomeStore | HomeProduct)[]>([]);
	let seq = 0;
	/** the server's cap for one section */
	const MAX_ITEMS = 24;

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

	/** Which list this is for: same key = same list, so the last answer can be shown while a fresh one loads. */
	const cacheKey = () =>
		railKey([kind, mode, businessType, service, scope, country.code, auth.user?.id, roundCoord(userLocation.lat), roundCoord(userLocation.lng)]);
	let shownKey = '';

	/** Shows the saved list for the current key right away, before any network call. */
	function paintSaved() {
		const key = cacheKey();
		if (key === shownKey) return;
		// A different list (area, country, visitor): the old cards would be wrong, the saved ones right.
		shownKey = key;
		const saved = readRail<HomeStore | HomeProduct>(key);
		stores = saved ?? [];
		pages = 1;
		status = saved ? 'ready' : 'loading';
	}
	$effect(paintSaved);

	async function load() {
		const mine = ++seq;
		const key = cacheKey();
		paintSaved();
		if (mode === 'reorder' && !auth.user) {
			// Nothing to order again for a visitor who is not signed in: no request, no empty box.
			stores = [];
			status = 'ready';
			return;
		}
		const params = new URLSearchParams({ mode, limit: String(MAX_ITEMS) });
		if (service && kind === 'products') params.set('service', service);
		else if (businessType) params.set('business_type', businessType);
		if (Number.isFinite(userLocation.lat) && Number.isFinite(userLocation.lng)) {
			params.set('lat', roundCoord(userLocation.lat));
			params.set('lng', roundCoord(userLocation.lng));
		}
		try {
			if (kind === 'products') {
				params.set('scope', scope);
				if (sectionId && !sectionId.startsWith('default-')) params.set('section_id', sectionId);
			}
			const res = await api.get<(HomeStore | HomeProduct)[]>(`/home/${kind}?${params}`);
			if (mine !== seq) return;
			stores = Array.isArray(res.data) ? res.data : [];
			writeRail(key, stores);
			status = 'ready';
		} catch {
			// With cards already on screen a failed refresh is invisible; only an empty rail shows the error.
			if (mine === seq && !stores.length) status = 'error';
		}
	}

	// Reload when the visitor, the country, the place or the rail's own settings change.
	$effect(() => {
		if (!visible) return;
		if (userLocation.isServiceable === false) {
			// Known out-of-zone: skip the fetch entirely and let the markup show OutOfZoneState.
			stores = [];
			status = 'ready';
			return;
		}
		void auth.user?.id;
		void country.code;
		void userLocation.lat;
		void userLocation.lng;
		void mode;
		void businessType;
		void scope;
		void kind;
		void service;
		// Location, country and sign-in settle one after another while the page starts; wait for the
		// last of them instead of fetching after each.
		const timer = setTimeout(() => void load(), RELOAD_DELAY_MS);
		return () => clearTimeout(timer);
	});

	const shown = $derived(stores.slice(0, pages * sectionSize()));

	const empty = $derived(status === 'ready' && stores.length === 0);
	// The first rail explains an empty area instead of vanishing, so the page never just looks broken.
	const explainEmpty = $derived(empty && mode === 'recommended' && scope === 'local' && kind === 'stores');
	let locationOpen = $state(false);
	const isBn = $derived(i18n.isBangla);
</script>

<section
	bind:this={root}
	class="py-8 sm:py-10"
	class:hidden={userLocation.isServiceable === false ? !showOutOfZoneFallback : empty && !explainEmpty}
	aria-label={title}
>
	<SectionHeading {eyebrow} {title} subtitle={displaySubtitle} {href} {linkLabel} />

	{#if cards === 'products_and_stores'}
		<div class="mx-auto mt-3 max-w-7xl px-4 sm:px-6 lg:px-8">
			<div class="inline-flex items-center gap-1 rounded-full border border-border bg-card p-1">
				<Button
					type="button"
					size="xs"
					variant={activeSubTab === 'products' ? 'default' : 'ghost'}
					onclick={() => (activeSubTab = 'products')}
					class="rounded-full px-3.5 text-xs font-bold cursor-pointer"
				>
					Products
				</Button>
				<Button
					type="button"
					size="xs"
					variant={activeSubTab === 'stores' ? 'default' : 'ghost'}
					onclick={() => (activeSubTab = 'stores')}
					class="rounded-full px-3.5 text-xs font-bold cursor-pointer"
				>
					Nearby Stores
				</Button>
			</div>
		</div>
	{/if}

	<div class="relative mx-auto mt-5 max-w-7xl px-4 sm:px-6 lg:px-8">
		{#if userLocation.isServiceable === false}
			{#if showOutOfZoneFallback}
				<OutOfZoneState compact />
			{/if}
		{:else if explainEmpty}
			<div class="flex flex-col items-start gap-3 rounded-2xl border border-dashed p-6 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex items-start gap-3">
					<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary"><MapPinOff class="h-5 w-5" aria-hidden="true" /></span>
					<div>
						<p class="font-bold text-foreground">{`No stores near ${userLocation.areaName || 'this area'} yet`}</p>
						<p class="text-sm text-muted-foreground">{t('ui_pick_another_area_to_see_what_is_available')}</p>
					</div>
				</div>
				<Button type="button" variant="outline" class="shrink-0 rounded-full" onclick={() => (locationOpen = true)}>{t('ui_change_location')}</Button>
			</div>
		{:else if status === 'error'}
			<div class="flex items-center justify-between gap-3 rounded-2xl border border-dashed p-5 text-sm text-muted-foreground">
				<span>{t('ui_could_not_load_this_section')}</span>
				<Button type="button" size="sm" variant="outline" onclick={load}>{t('try_again')}</Button>
			</div>
		{:else}
			<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 lg:grid-cols-4" role="list">
				{#if status === 'loading'}
					{#each Array(4) as _, i (i)}
						<div class="animate-pulse overflow-hidden rounded-[1.25rem] border" role="status" aria-label={t('loading_8')}>
							<div class="{kind === 'stores' ? 'aspect-[16/10]' : 'aspect-[4/3]'} bg-muted"></div>
							<div class="space-y-2 p-3.5"><div class="h-3 w-3/4 rounded bg-muted"></div><div class="h-3 w-1/2 rounded bg-muted"></div></div>
						</div>
					{/each}
				{:else}
					{#each shown as s (s.id)}
						<div class="grid min-w-0" role="listitem">
							{#if kind === 'stores'}<HomeStoreCard store={s as HomeStore} />{:else}<HomeProductCard product={s as HomeProduct} />{/if}
						</div>
					{/each}
				{/if}
			</div>
			{#if status === 'ready' && shown.length < stores.length}
				<div class="mt-5 flex justify-center">
					<Button type="button" variant="outline" class="rounded-full px-6 font-bold" onclick={() => pages++}>
						{t('ui_see_more')} ({stores.length - shown.length})
					</Button>
				</div>
			{/if}
		{/if}
	</div>
</section>

<LocationModal bind:isOpen={locationOpen} />
