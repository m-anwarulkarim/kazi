<script lang="ts">
	import { Mic, Sparkles, ShoppingBag, MapPin, CreditCard, Truck, X } from 'lucide-svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';

	let {
		align = 'right',
		onstart = undefined,
		onclose = undefined
	}: {
		align?: 'right' | 'left' | 'center';
		onstart?: () => void;
		onclose?: () => void;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');

	const alignClass = $derived(
		align === 'left'
			? 'left-0'
			: align === 'center'
				? 'left-1/2 -translate-x-1/2'
				: 'right-0'
	);
</script>

<!-- Invisible pt-2.5 hover-bridge prevents mouseleave when moving cursor from mic icon into the card -->
<div
	role="dialog"
	aria-label={t('ui_voice_ordering_guide')}
	class="absolute top-full {alignClass} pt-2.5 z-[80] w-[min(20rem,calc(100vw-1.5rem))] text-left"
>
	<div
		class="rounded-2xl border border-border bg-popover/98 backdrop-blur-xl text-popover-foreground shadow-2xl p-3.5 transition-all duration-150"
	>
		<!-- Header -->
		<div class="flex items-start justify-between gap-2 pb-2 mb-2 border-b border-border/70">
			<div class="flex items-center gap-2 min-w-0">
				<div
					class="w-7 h-7 rounded-xl bg-primary/15 border border-primary/30 text-primary flex items-center justify-center shrink-0"
				>
					<Mic class="w-3.5 h-3.5" />
				</div>
				<div class="min-w-0">
					<p class="text-xs font-bold text-foreground leading-tight">
						{t('ui_voice_ordering_guide_2')}
					</p>
					<p class="text-[10px] text-muted-foreground leading-tight mt-0.5">
						{t('ui_best_flow_for_fast_accurate_voice_orders')}
					</p>
				</div>
			</div>
			{#if onclose}
				<button
					type="button"
					onclick={onclose}
					aria-label={t('close_79')}
					class="w-5 h-5 rounded-full text-muted-foreground hover:text-foreground hover:bg-muted flex items-center justify-center shrink-0 cursor-pointer transition-colors"
				>
					<X class="w-3 h-3" />
				</button>
			{/if}
		</div>

		<!-- Guided Steps -->
		<ol class="space-y-1.5 text-[11px]">
			<li class="flex items-start gap-2">
				<span
					class="w-4 h-4 rounded-full bg-primary/15 text-primary font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5"
				>
					1
				</span>
				<div class="min-w-0">
					<span class="font-semibold text-foreground inline-flex items-center gap-1">
						<ShoppingBag class="w-3 h-3 text-primary" />
						{t('ui_items_2')}
					</span>
					<span class="text-muted-foreground ml-1">
						{t('ui_lbl_1_chicken_tikka_masala_1_pilau_rice')}
					</span>
				</div>
			</li>

			<li class="flex items-start gap-2">
				<span
					class="w-4 h-4 rounded-full bg-primary/15 text-primary font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5"
				>
					2
				</span>
				<div class="min-w-0">
					<span class="font-semibold text-foreground inline-flex items-center gap-1">
						<Truck class="w-3 h-3 text-primary" />
						{t('ui_delivery_collection')}
					</span>
					<span class="text-muted-foreground ml-1">
						{t('ui_delivery_at_8_pm_or_collection')}
					</span>
				</div>
			</li>

			<li class="flex items-start gap-2">
				<span
					class="w-4 h-4 rounded-full bg-primary/15 text-primary font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5"
				>
					3
				</span>
				<div class="min-w-0">
					<span class="font-semibold text-foreground inline-flex items-center gap-1">
						<MapPin class="w-3 h-3 text-primary" />
						{t('address')}
					</span>
					<span class="text-muted-foreground ml-1">
						{`“${getCountryPlaceholders(country.code, country.current).area}” (optional)`}
					</span>
				</div>
			</li>

			<li class="flex items-start gap-2">
				<span
					class="w-4 h-4 rounded-full bg-primary/15 text-primary font-bold text-[10px] flex items-center justify-center shrink-0 mt-0.5"
				>
					4
				</span>
				<div class="min-w-0">
					<span class="font-semibold text-foreground inline-flex items-center gap-1">
						<CreditCard class="w-3 h-3 text-primary" />
						{t('payment_13')}
					</span>
					<span class="text-muted-foreground ml-1">
						{t('ui_cash_on_delivery_or_card')}
					</span>
				</div>
			</li>
		</ol>

		<!-- Reassuring Footer + Optional Quick Start Voice Button -->
		<div class="mt-2.5 pt-2 border-t border-border/70 flex items-center justify-between gap-2">
			<div class="flex items-center gap-1.5 text-[10px] text-primary font-medium min-w-0">
				<Sparkles class="w-3 h-3 shrink-0" />
				<span class="leading-tight">
					{t('ui_speak_freely_in_bangla_or_english')}
				</span>
			</div>
			{#if onstart}
				<button
					type="button"
					onclick={onstart}
					class="shrink-0 inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-primary text-primary-foreground hover:bg-primary/90 text-[10px] font-bold shadow-xs cursor-pointer transition-colors"
				>
					<Mic class="w-2.5 h-2.5" />
					<span>{t('ui_speak')}</span>
				</button>
			{/if}
		</div>
	</div>
</div>
