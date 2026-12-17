<script lang="ts">
	import { untrack } from 'svelte';
	import { ArrowRight, Globe, PackageCheck } from 'lucide-svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { userLocation } from '$lib/stores/location.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { collageOf, summarizeGlobal, type GatewayProduct } from './gateway';
	import { railKey, readRail, roundCoord, writeRail } from '$lib/utils/rail-cache';

	/** The two doors beside the local list: Worldwide and Collection, shown with their real products. */
	type Part = 'global' | 'collection';
	// with onselect the doors open their content in place; without it they link to the full pages
	// pictures=false where the food catalogue's pictures and counts would not describe the page
	let { parts, selected = null, onselect, pictures = true }: { parts?: Part[]; selected?: Part | null; onselect?: (part: Part) => void; pictures?: boolean } = $props();
	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	// null = still loading, or the list could not be read (the door still opens, without pictures)
	let worldwide = $state<GatewayProduct[] | null>(null);
	let collection = $state<{ items: GatewayProduct[]; total: number } | null>(null);

	let globalSeq = 0;
	let collectionSeq = 0;

	// The last answer is shown at once and replaced when the fresh one arrives; a failed refresh keeps it.
	$effect(() => {
		const code = country.code;
		if (!pictures) return;
		const mine = ++globalSeq;
		const key = railKey(['gateway-global', code]);
		const saved = readRail<GatewayProduct>(key);
		if (saved) worldwide = saved;
		api
			.get<GatewayProduct[]>(`/restaurants/global-products?limit=24${code ? `&country=${code}` : ''}`)
			.then((res) => {
				if (mine !== globalSeq || !(res.success && Array.isArray(res.data))) return;
				worldwide = res.data;
				writeRail(key, res.data);
			})
			.catch(() => {});
	});

	$effect(() => {
		if (!pictures) return;
		const mine = ++collectionSeq;
		const lat = roundCoord(userLocation.lat);
		const lng = roundCoord(userLocation.lng);
		const key = railKey(['gateway-collection', lat, lng]);
		const saved = readRail<GatewayProduct>(key);
		if (saved) {
			const prevTotal = untrack(() => collection?.total);
			collection = { items: saved, total: prevTotal ?? saved.length };
		}
		const params = new URLSearchParams({ lat, lng, limit: '12', offset: '0' });
		api
			.get<{ items: GatewayProduct[]; total: number }>(`/restaurants/collection/products?${params}`)
			.then((res) => {
				if (mine !== collectionSeq || !(res.success && res.data)) return;
				collection = res.data;
				writeRail(key, res.data.items);
			})
			.catch(() => {});
	});

	const summary = $derived(summarizeGlobal(worldwide ?? []));

	const doors = $derived(
		[
			{
				key: 'global' as const,
				href: '/food/global',
				icon: Globe,
				title: 'Worldwide',
				text: 'Products from abroad, to your door',
				facts: [
					summary.countries > 0 ? `From ${summary.countries} ${summary.countries === 1 ? 'country' : 'countries'}` : '',
					summary.fastestDays ? `From ${summary.fastestDays} days` : ''
				],
				images: collageOf(worldwide ?? []),
				empty: worldwide !== null && worldwide.length === 0
			},
			{
				key: 'collection' as const,
				href: '/food/collection',
				icon: PackageCheck,
				title: 'Collection',
				text: 'Everything nearby and worldwide in one place',
				facts: [collection?.total ? `${collection.total} products` : ''],
				images: collageOf(collection?.items ?? []),
				empty: collection !== null && collection.total === 0
			}
		].filter((d) => (parts ? parts.includes(d.key) : !d.empty))
	);
</script>

{#if doors.length > 0}
	<nav class="grid gap-2 sm:gap-4 {doors.length > 1 ? 'grid-cols-2' : ''}" aria-label={'Explore more'}>
		{#each doors as door (door.key)}
			{@const Icon = door.icon}
			<svelte:element
				this={onselect ? 'button' : 'a'}
				href={onselect ? undefined : door.href}
				type={onselect ? 'button' : undefined}
				role={onselect ? 'button' : 'link'}
				aria-expanded={onselect ? selected === door.key : undefined}
				onclick={onselect ? () => onselect(door.key) : undefined}
				class="door door-{door.key} group"
				class:chosen={selected === door.key}
				data-sveltekit-preload-data={onselect ? undefined : 'hover'}
			>
				<span class="door-body">
					<span class="door-icon" aria-hidden="true"><Icon class="size-5" /></span>
					<span class="block text-xl font-black tracking-tight sm:text-2xl">{door.title}</span>
					<span class="block text-sm text-muted-foreground">{door.text}</span>
					<span class="mt-2 flex flex-wrap gap-1.5">
						{#each door.facts.filter(Boolean) as fact (fact)}<span class="door-pill">{fact}</span>{/each}
					</span>
					<span class="door-go">{selected === door.key ? 'Hide' : 'Explore'}<ArrowRight class="size-4 transition-transform group-hover:translate-x-1" aria-hidden="true" /></span>
				</span>
				{#if door.images.length > 0}
					<span class="door-collage" aria-hidden="true">
						{#each door.images as src, i (src)}
							<img src={mediaUrl(src)} alt="" loading="lazy" decoding="async" class="shot shot-{i}" />
						{/each}
					</span>
				{/if}
			</svelte:element>
		{/each}
	</nav>
{/if}

<style>
	.door {
		--tone: var(--color-primary);
		position: relative;
		display: flex;
		width: 100%;
		min-width: 0;
		min-height: 12rem;
		padding: 0;
		text-align: left;
		cursor: pointer;
		overflow: hidden;
		border-radius: 1.5rem;
		border: 1px solid var(--glass-line, color-mix(in oklab, var(--tone) 30%, var(--color-border)));
		background: var(--glass-fill, linear-gradient(135deg, color-mix(in oklab, var(--tone) 18%, var(--color-card)), var(--color-card) 70%));
		color: var(--color-card-foreground);
		box-shadow: var(--glass-sheen, 0 1px 2px rgb(0 0 0 / 0.05));
		transition: transform 0.25s ease, box-shadow 0.25s ease, border-color 0.25s ease;
		-webkit-tap-highlight-color: transparent;
	}
	.door.chosen {
		border-color: var(--tone);
		box-shadow: 0 0 0 2px var(--tone);
	}
	.door-global {
		--tone: #4f7dff;
	}
	.door-collection {
		--tone: #f59e0b;
	}
	.door:hover {
		transform: translateY(-3px);
		border-color: var(--tone);
		box-shadow: 0 16px 36px color-mix(in oklab, var(--tone) 22%, transparent);
	}
	.door:active {
		transform: scale(0.98);
	}
	.door:focus-visible {
		outline: 2px solid var(--color-ring);
		outline-offset: 3px;
	}
	.door-body {
		position: relative;
		z-index: 4;
		display: flex;
		max-width: 62%;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.25rem;
		padding: 1.25rem;
	}
	.door-icon {
		display: grid;
		width: 2.5rem;
		height: 2.5rem;
		place-items: center;
		margin-bottom: 0.25rem;
		border-radius: 0.85rem;
		background: color-mix(in oklab, var(--tone) 18%, transparent);
		color: var(--tone);
	}
	.door-pill {
		border-radius: 9999px;
		border: 1px solid color-mix(in oklab, var(--tone) 35%, transparent);
		padding: 0.125rem 0.625rem;
		font-size: 0.6875rem;
		font-weight: 700;
	}
	.door-go {
		display: inline-flex;
		align-items: center;
		gap: 0.375rem;
		margin-top: auto;
		padding-top: 0.75rem;
		font-size: 0.8125rem;
		font-weight: 800;
		color: var(--tone);
	}
	.door-collage {
		position: absolute;
		inset: 0 0 0 auto;
		width: 45%;
	}
	.shot {
		position: absolute;
		width: 5.75rem;
		height: 7rem;
		object-fit: cover;
		border-radius: 0.9rem;
		border: 3px solid var(--color-card);
		box-shadow: 0 10px 24px rgb(0 0 0 / 0.28);
		transition: transform 0.35s cubic-bezier(0.22, 1, 0.36, 1);
	}
	.shot-0 {
		right: 1rem;
		top: 1.25rem;
		z-index: 3;
		transform: rotate(5deg);
	}
	.shot-1 {
		right: 3.5rem;
		top: 3rem;
		z-index: 2;
		transform: rotate(-7deg);
	}
	.shot-2 {
		right: -1rem;
		top: 4.5rem;
		z-index: 1;
		transform: rotate(14deg);
	}
	.door:hover .shot-0 {
		transform: rotate(8deg) translate(4px, -6px);
	}
	.door:hover .shot-1 {
		transform: rotate(-12deg) translate(-8px, 0);
	}
	/* phones: two doors side by side, pictures sit faintly behind the words */
	@media (max-width: 639px) {
		.door {
			min-height: 10rem;
			border-radius: 1.1rem;
		}
		.door-body {
			max-width: 100%;
			padding: 0.75rem;
			gap: 0.15rem;
		}
		.door-body > :global(.text-xl) {
			font-size: 1rem;
		}
		.door-body > :global(.text-sm) {
			font-size: 0.6875rem;
			line-height: 1.35;
		}
		.door-icon {
			width: 2rem;
			height: 2rem;
		}
		.door-pill {
			padding: 0 0.4rem;
			font-size: 0.5625rem;
		}
		.door-collage {
			width: 60%;
			opacity: 0.3;
		}
		.shot {
			width: 3.5rem;
			height: 4.5rem;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.door,
		.door:hover,
		.door:active,
		.shot {
			transition: none;
		}
		.door:hover,
		.door:active {
			transform: none;
		}
	}
</style>
