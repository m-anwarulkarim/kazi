<script lang="ts">
	import * as Tabs from '$lib/components/ui/tabs';
	import { Card } from '$lib/components/ui/card';
	import { Badge } from '$lib/components/ui/badge';
	import { cn } from '$lib/utils';
	import { FileText, ShieldCheck, Truck, MapPin, Clock, Sparkles, Pill } from 'lucide-svelte';

	interface Props {
		product: {
			name: string;
			description?: string;
			ai_description?: string;
			sku?: string;
			brand_name?: string;
			category_name?: string;
			unit?: string;
			unit_value?: number;
			dietary_tags?: string[];
			allergens?: string[];
			requires_prescription?: boolean;
			generic_name?: string;
			dosage_strength?: string;
		};
		merchant: {
			name: string;
			vertical?: string;
			address?: string;
			city?: string;
			eta_label?: string;
			distance_km?: number | null;
			is_open?: boolean;
		};
		class?: string;
	}

	let { product, merchant, class: className = '' }: Props = $props();

	const hasSpecs = $derived(
		Boolean(
			(product.dietary_tags && product.dietary_tags.length > 0) ||
				(product.allergens && product.allergens.length > 0) ||
				product.generic_name ||
				product.dosage_strength ||
				product.requires_prescription ||
				product.unit
		)
	);
</script>

<Card class={cn('rounded-2xl border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 sm:p-5', className)}>
	<Tabs.Root value="description" class="w-full">
		<Tabs.List class="grid w-full grid-cols-3 rounded-xl bg-slate-100/90 dark:bg-slate-800/80 p-1">
			<Tabs.Trigger value="description" class="rounded-lg text-xs font-bold gap-1.5 cursor-pointer">
				<FileText class="h-3.5 w-3.5 hidden sm:inline" />
				<span>Description</span>
			</Tabs.Trigger>
			<Tabs.Trigger value="specs" class="rounded-lg text-xs font-bold gap-1.5 cursor-pointer">
				<Sparkles class="h-3.5 w-3.5 hidden sm:inline" />
				<span>Specs &amp; Ingredients</span>
			</Tabs.Trigger>
			<Tabs.Trigger value="delivery" class="rounded-lg text-xs font-bold gap-1.5 cursor-pointer">
				<Truck class="h-3.5 w-3.5 hidden sm:inline" />
				<span>Delivery &amp; Store</span>
			</Tabs.Trigger>
		</Tabs.List>

		<Tabs.Content value="description" class="pt-4 space-y-3">
			{#if product.description || product.ai_description}
				<p class="text-sm leading-relaxed text-slate-700 dark:text-slate-300 whitespace-pre-line">
					{product.description || product.ai_description}
				</p>
			{:else}
				<p class="text-sm text-slate-500 dark:text-slate-400">
					Freshly prepared and fulfilled directly by {merchant.name}.
				</p>
			{/if}

			<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
				{#if product.brand_name}
					<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3 py-2">
						<span class="block text-[10px] font-bold uppercase tracking-wide text-slate-400">Brand</span>
						<span class="text-xs font-bold text-slate-900 dark:text-white">{product.brand_name}</span>
					</div>
				{/if}
				{#if product.category_name}
					<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3 py-2">
						<span class="block text-[10px] font-bold uppercase tracking-wide text-slate-400">Category</span>
						<span class="text-xs font-bold text-slate-900 dark:text-white">{product.category_name}</span>
					</div>
				{/if}
				{#if product.sku}
					<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3 py-2">
						<span class="block text-[10px] font-bold uppercase tracking-wide text-slate-400">SKU</span>
						<span class="text-xs font-mono font-bold text-slate-900 dark:text-white">{product.sku}</span>
					</div>
				{/if}
				{#if product.unit}
					<div class="rounded-xl bg-slate-50 dark:bg-slate-800/60 px-3 py-2">
						<span class="block text-[10px] font-bold uppercase tracking-wide text-slate-400">Pack / Unit</span>
						<span class="text-xs font-bold text-slate-900 dark:text-white">
							{product.unit_value ? `${product.unit_value} ` : ''}{product.unit}
						</span>
					</div>
				{/if}
			</div>
		</Tabs.Content>

		<Tabs.Content value="specs" class="pt-4 space-y-3">
			{#if !hasSpecs}
				<p class="text-sm text-slate-500 dark:text-slate-400">
					No additional dietary, allergen, or clinical specifications listed for this item.
				</p>
			{:else}
				{#if product.requires_prescription || product.generic_name || product.dosage_strength}
					<div class="rounded-xl border border-amber-200 dark:border-amber-900/50 bg-amber-50/70 dark:bg-amber-950/20 p-3 space-y-1.5">
						<div class="flex items-center gap-1.5 text-xs font-black text-amber-800 dark:text-amber-300">
							<Pill class="h-3.5 w-3.5" />
							<span>Pharmacy &amp; Clinical Information</span>
						</div>
						<div class="flex flex-wrap gap-2 text-xs text-slate-700 dark:text-slate-300">
							{#if product.generic_name}<span><strong>Generic:</strong> {product.generic_name}</span>{/if}
							{#if product.dosage_strength}<span><strong>Strength:</strong> {product.dosage_strength}</span>{/if}
							{#if product.requires_prescription}
								<Badge variant="outline" class="border-amber-300 text-amber-800 dark:text-amber-300 text-[10px]">
									Prescription Required
								</Badge>
							{/if}
						</div>
					</div>
				{/if}

				{#if product.dietary_tags && product.dietary_tags.length > 0}
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Dietary &amp; Highlights</span>
						<div class="flex flex-wrap gap-1.5">
							{#each product.dietary_tags as tag}
								<Badge variant="secondary" class="text-[11px]">{tag}</Badge>
							{/each}
						</div>
					</div>
				{/if}

				{#if product.allergens && product.allergens.length > 0}
					<div class="space-y-1.5">
						<span class="block text-xs font-bold text-rose-700 dark:text-rose-300">Allergens</span>
						<div class="flex flex-wrap gap-1.5">
							{#each product.allergens as a}
								<Badge variant="outline" class="border-rose-200 bg-rose-50/70 text-rose-700 dark:border-rose-800 dark:bg-rose-950/30 dark:text-rose-300 text-[11px]">
									{a}
								</Badge>
							{/each}
						</div>
					</div>
				{/if}
			{/if}
		</Tabs.Content>

		<Tabs.Content value="delivery" class="pt-4 space-y-3">
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 p-3 flex items-start gap-2.5">
					<Clock class="h-4 w-4 text-emerald-600 shrink-0 mt-0.5" />
					<div>
						<span class="block text-xs font-black text-slate-900 dark:text-white">Estimated Delivery</span>
						<span class="text-xs text-slate-600 dark:text-slate-400">
							{merchant.eta_label || '25–35 min'}
							{#if merchant.distance_km != null} · {merchant.distance_km} km away{/if}
						</span>
					</div>
				</div>
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 p-3 flex items-start gap-2.5">
					<MapPin class="h-4 w-4 text-[#5845eb] shrink-0 mt-0.5" />
					<div>
						<span class="block text-xs font-black text-slate-900 dark:text-white">{merchant.name}</span>
						<span class="text-xs text-slate-600 dark:text-slate-400">
							{[merchant.address, merchant.city].filter(Boolean).join(', ') || 'Verified Local Partner'}
						</span>
					</div>
				</div>
				<div class="rounded-xl border border-slate-200/80 dark:border-slate-800 p-3 flex items-start gap-2.5">
					<ShieldCheck class="h-4 w-4 text-sky-600 shrink-0 mt-0.5" />
					<div>
						<span class="block text-xs font-black text-slate-900 dark:text-white">KAZI Buyer Protection</span>
						<span class="text-xs text-slate-600 dark:text-slate-400">
							Quality-checked fulfillment &amp; live GPS order tracking.
						</span>
					</div>
				</div>
			</div>
		</Tabs.Content>
	</Tabs.Root>
</Card>
