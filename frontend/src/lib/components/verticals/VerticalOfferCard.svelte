<script lang="ts">
	import type { VerticalConfig, VerticalOffer } from '$lib/config/verticals-catalog';
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import VerticalIcon from './VerticalIcon.svelte';
	import { Star, Clock, Users, ShieldCheck, MapPin, HeartHandshake } from 'lucide-svelte';

	let {
		offer,
		config,
		onSelect
	}: {
		offer: VerticalOffer;
		config: VerticalConfig;
		onSelect: (offer: VerticalOffer) => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let imgFailed = $state(false);

	let title = $derived(isBn && offer.title_bn ? offer.title_bn : offer.title);
	let description = $derived(isBn && offer.description_bn ? offer.description_bn : offer.description || '');
	let provider = $derived(isBn && offer.provider_name_bn ? offer.provider_name_bn : offer.provider_name);
	let duration = $derived(isBn && offer.duration_label_bn ? offer.duration_label_bn : offer.duration_label);
	let badge = $derived(isBn && offer.badge_bn ? offer.badge_bn : offer.badge);
	let ctaLabel = $derived(isBn ? config.ctaLabelBn : config.ctaLabel);

	let resolvedImg = $derived(!imgFailed && offer.image_url ? mediaUrl(offer.image_url) : '');

	let charityGoalBdt = $derived(Number(offer.metadata?.goal_bdt || 0));
	let charityRaisedBdt = $derived(Math.round(Number(offer.metadata?.raised_paisa || 0) / 100));
	let charityPct = $derived(
		charityGoalBdt > 0 ? Math.min(100, Math.round((charityRaisedBdt / charityGoalBdt) * 100)) : 0
	);

	let isSoldOut = $derived(offer.remaining_capacity !== null && offer.remaining_capacity !== undefined && offer.remaining_capacity <= 0);
</script>

<Card class="group rounded-3xl border-slate-200/80 dark:border-white/10 bg-white dark:bg-slate-900/90 hover:border-[#00EB79]/70 hover:shadow-lg transition-all duration-200 overflow-hidden flex flex-col h-full">
	<!-- Top Visual Strip / Image -->
	{#if resolvedImg}
		<div class="relative h-44 w-full overflow-hidden bg-slate-100 dark:bg-slate-800">
			<img
				src={resolvedImg}
				alt={title}
				onerror={() => (imgFailed = true)}
				class="h-full w-full object-cover group-hover:scale-105 transition-transform duration-300"
			/>
			<div class="absolute inset-0 bg-gradient-to-t from-black/60 via-transparent to-transparent"></div>
			<div class="absolute top-3 left-3 right-3 flex items-center justify-between gap-2">
				{#if badge}
					<Badge class="bg-[#00EB79] text-[#04110D] border-0 font-bold text-[10px] shadow-xs">
						{badge}
					</Badge>
				{:else}
					<span></span>
				{/if}
				{#if offer.is_featured}
					<Badge class="bg-amber-400 text-amber-950 border-0 font-bold text-[10px] shadow-xs">
						<Star class="h-3 w-3 shrink-0 fill-current" strokeWidth={0} aria-hidden="true" /> {isBn ? 'ফিচার্ড' : 'Featured'}
					</Badge>
				{/if}
			</div>
			<div class="absolute bottom-3 left-3 flex items-center gap-1.5 text-white text-xs font-bold">
				<VerticalIcon slug={config.slug} class="w-4 h-4 text-[#00EB79] shrink-0" />
				<span class="truncate max-w-[220px]">{provider}</span>
			</div>
		</div>
	{:else}
		<div class="px-5 pt-5 pb-0 flex items-center justify-between gap-2">
			<div class="flex items-center gap-2 min-w-0">
				<div class="w-10 h-10 rounded-2xl bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200/70 dark:border-emerald-500/20 flex items-center justify-center text-emerald-600 dark:text-[#00EB79] shrink-0">
					<VerticalIcon slug={config.slug} class="w-5 h-5" />
				</div>
				<div class="min-w-0">
					<p class="text-xs font-bold text-slate-600 dark:text-slate-300 truncate">{provider}</p>
					{#if offer.metadata?.bmdc_no}
						<p class="text-[10px] text-emerald-600 dark:text-[#00EB79] font-semibold">BMDC: {offer.metadata.bmdc_no}</p>
					{/if}
				</div>
			</div>
			<div class="flex items-center gap-1.5 shrink-0">
				{#if badge}
					<Badge class="bg-[#00EB79]/15 text-emerald-800 dark:text-[#00EB79] border border-[#00EB79]/30 text-[10px] font-bold">
						{badge}
					</Badge>
				{/if}
			</div>
		</div>
	{/if}

	<CardContent class="p-5 flex-1 flex flex-col justify-between gap-4">
		<div class="space-y-2.5">
			<div class="flex items-start justify-between gap-3">
				<div class="space-y-1 min-w-0">
					<h3 class="font-black text-base text-slate-900 dark:text-white leading-snug line-clamp-2 group-hover:text-emerald-700 dark:group-hover:text-[#00EB79] transition-colors">
						{title}
					</h3>
					{#if description}
						<p class="text-xs text-slate-500 dark:text-slate-400 line-clamp-2 leading-relaxed">
							{description}
						</p>
					{/if}
				</div>
				<div class="text-right shrink-0">
					{#if offer.vertical === 'charity' && offer.price_bdt === 0}
						<div class="text-sm font-black text-emerald-600 dark:text-[#00EB79]">
							{isBn ? 'স্বেচ্ছা অনুদান' : 'Flexible'}
						</div>
					{:else}
						<div class="text-xl font-black text-emerald-600 dark:text-[#00EB79] font-mono">
							৳{offer.price_bdt.toLocaleString()}
						</div>
					{/if}
					{#if offer.rating_count > 0}
						<div class="text-[11px] text-amber-600 dark:text-amber-400 font-bold inline-flex items-center gap-0.5 mt-0.5">
							<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
							{Number(offer.rating_avg).toFixed(1)}
							<span class="text-slate-400 font-normal">({offer.rating_count})</span>
						</div>
					{:else}
						<span class="inline-block text-[10px] font-bold text-slate-400 mt-0.5">
							{isBn ? 'নতুন সার্ভিস' : 'New'}
						</span>
					{/if}
				</div>
			</div>

			<!-- Vertical-specific real metadata chips -->
			<div class="flex flex-wrap gap-1.5 text-[11px] text-slate-500 dark:text-slate-400">
				{#if offer.metadata?.venue}
					<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-white/5">
						<MapPin class="w-3 h-3 text-emerald-600 dark:text-[#00EB79]" />
						{offer.metadata.venue}
					</span>
				{/if}
				{#if offer.metadata?.from_station && offer.metadata?.to_station}
					<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 dark:bg-white/5 font-semibold">
						{offer.metadata.from_station} → {offer.metadata.to_station}
					</span>
				{/if}
				{#if offer.metadata?.warranty_days}
					<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/50 text-emerald-700 dark:text-emerald-300 font-semibold">
						<ShieldCheck class="w-3 h-3" />
						{offer.metadata.warranty_days} {isBn ? 'দিনের ওয়ারেন্টি' : 'd Warranty'}
					</span>
				{/if}
				{#if offer.remaining_capacity !== null && offer.remaining_capacity !== undefined}
					<span class={`inline-flex items-center gap-1 px-2 py-0.5 rounded-lg font-semibold ${isSoldOut ? 'bg-rose-50 text-rose-600' : 'bg-amber-50 dark:bg-amber-500/10 text-amber-700 dark:text-amber-300'}`}>
						<Users class="w-3 h-3" />
						{isSoldOut
							? (isBn ? 'স্লট শেষ' : 'Sold Out')
							: (isBn ? `বাকি: ${offer.remaining_capacity} টি` : `${offer.remaining_capacity} left`)}
					</span>
				{/if}
			</div>

			<!-- Charity Progress Bar when fundraising goal configured -->
			{#if offer.vertical === 'charity' && charityGoalBdt > 0}
				<div class="space-y-1 pt-1">
					<div class="flex items-center justify-between text-[11px] font-bold">
						<span class="text-emerald-700 dark:text-[#00EB79] inline-flex items-center gap-1">
							<HeartHandshake class="w-3.5 h-3.5" />
							{isBn ? 'সংগৃহীত' : 'Raised'}: ৳{charityRaisedBdt.toLocaleString()}
						</span>
						<span class="text-slate-500">{isBn ? 'লক্ষ্য' : 'Goal'}: ৳{charityGoalBdt.toLocaleString()}</span>
					</div>
					<div class="w-full h-2 rounded-full bg-slate-100 dark:bg-white/10 overflow-hidden">
						<div class="h-full rounded-full bg-gradient-to-r from-emerald-500 to-[#00EB79]" style={`width: ${charityPct}%`}></div>
					</div>
				</div>
			{/if}
		</div>

		<div class="flex items-center justify-between gap-2 pt-3 border-t border-slate-100 dark:border-white/10">
			<span class="text-xs text-slate-500 dark:text-slate-400 inline-flex items-center gap-1 truncate">
				<Clock class="w-3.5 h-3.5 shrink-0" />
				{duration || (isBn ? 'ফ্লেক্সিবল' : 'Flexible')}
			</span>
			<Button
				size="sm"
				disabled={isSoldOut}
				onclick={() => onSelect(offer)}
				class="rounded-xl bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] text-xs font-black px-4 h-9 cursor-pointer shrink-0 disabled:opacity-50"
			>
				{isSoldOut ? (isBn ? 'শেষ' : 'Full') : ctaLabel}
			</Button>
		</div>
	</CardContent>
</Card>
