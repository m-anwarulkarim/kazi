<script lang="ts">
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Store, Star, Clock, MapPin, ArrowRight } from 'lucide-svelte';

	export interface ProductMerchantInfo {
		id: string;
		name: string;
		slug: string;
		logo_url?: string;
		vertical: string;
		rating: number;
		review_count: number;
		address?: string;
		city?: string;
		distance_km?: number | null;
		eta_label: string;
		is_open: boolean;
		currency: string;
		country_id?: string | null;
		country_code?: string;
		zone_id?: string | null;
	}

	let { merchant }: { merchant: ProductMerchantInfo } = $props();

	const storeHref = $derived(`/restaurants/${merchant.slug || merchant.id}`);
	const distLabel = $derived(
		merchant.distance_km == null
			? ''
			: merchant.distance_km < 1
				? `${Math.round(merchant.distance_km * 1000)} m`
				: `${merchant.distance_km.toFixed(1)} km`
	);
</script>

<Card class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs">
	<CardContent class="p-4 flex flex-wrap items-center justify-between gap-3">
		<div class="flex items-center gap-3 min-w-0">
			{#if merchant.logo_url}
				<img
					src={mediaUrl(merchant.logo_url)}
					alt={merchant.name}
					class="h-12 w-12 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0 bg-white"
				/>
			{:else}
				<span class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-indigo-50 dark:bg-indigo-950/60 text-[#5845eb]">
					<Store class="h-5 w-5" />
				</span>
			{/if}

			<div class="min-w-0 space-y-1">
				<div class="flex flex-wrap items-center gap-1.5">
					<a href={storeHref} class="text-sm font-black text-slate-900 dark:text-white hover:text-[#5845eb] truncate">
						{merchant.name}
					</a>
					<Badge
						variant="outline"
						class="text-[10px] font-bold {merchant.is_open
							? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300'
							: 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300'}"
					>
						{merchant.is_open ? 'Open Now' : 'Closed'}
					</Badge>
				</div>

				<div class="flex flex-wrap items-center gap-2.5 text-[11px] text-slate-500 dark:text-slate-400">
					<span class="inline-flex items-center gap-1 font-bold text-slate-800 dark:text-slate-200">
						<Star class="h-3.5 w-3.5 fill-amber-400 text-amber-400" />
						{Number(merchant.rating || 4.7).toFixed(1)}
						{#if merchant.review_count > 0}
							<span class="font-normal text-slate-400">({merchant.review_count})</span>
						{/if}
					</span>
					{#if merchant.eta_label}
						<span class="inline-flex items-center gap-1">
							<Clock class="h-3 w-3" /> {merchant.eta_label}
						</span>
					{/if}
					{#if distLabel}
						<span class="inline-flex items-center gap-1">
							<MapPin class="h-3 w-3" /> {distLabel}
						</span>
					{:else if merchant.city}
						<span class="inline-flex items-center gap-1">
							<MapPin class="h-3 w-3" /> {merchant.city}
						</span>
					{/if}
				</div>
			</div>
		</div>

		<Button variant="outline" size="sm" href={storeHref} class="h-8 rounded-xl text-xs font-bold gap-1 shrink-0">
			<span>Visit Store</span>
			<ArrowRight class="h-3.5 w-3.5" />
		</Button>
	</CardContent>
</Card>
