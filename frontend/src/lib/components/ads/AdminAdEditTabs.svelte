<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Megaphone, Target, Layers } from 'lucide-svelte';

	let {
		activeLevel,
		campaignId = '',
		adSetId = '',
		creativeId = ''
	}: {
		activeLevel: 1 | 2 | 3;
		campaignId?: string;
		adSetId?: string;
		creativeId?: string;
	} = $props();

	let isBn = $derived(i18n.isBangla);
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white p-2.5 shadow-2xs">
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
		<!-- Level 1: Campaign Edit -->
		{#if campaignId}
			<a
				href="/admin/ads/campaigns/{campaignId}/edit"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border transition-all {activeLevel === 1
					? 'border-indigo-600 bg-indigo-50/80 text-indigo-900 shadow-2xs'
					: 'border-slate-100 bg-slate-50/70 text-slate-700 hover:border-indigo-300 hover:bg-indigo-50/40'}"
			>
				<span class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0 {activeLevel === 1 ? 'bg-indigo-600 text-white' : 'bg-white text-slate-600 border border-slate-200'}">
					<Megaphone class="w-3.5 h-3.5" />
				</span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{t('ui_lbl_1_edit_campaign')}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 1 ? (t('ui_current')) : (t('ui_click_to_edit'))}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Megaphone class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{t('ui_lbl_1_campaign')}</div>
			</div>
		{/if}

		<!-- Level 2: Ad Set Edit -->
		{#if adSetId}
			<a
				href="/admin/ads/ad-sets/{adSetId}/edit"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border transition-all {activeLevel === 2
					? 'border-indigo-600 bg-indigo-50/80 text-indigo-900 shadow-2xs'
					: 'border-slate-100 bg-slate-50/70 text-slate-700 hover:border-indigo-300 hover:bg-indigo-50/40'}"
			>
				<span class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0 {activeLevel === 2 ? 'bg-indigo-600 text-white' : 'bg-white text-slate-600 border border-slate-200'}">
					<Target class="w-3.5 h-3.5" />
				</span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{t('ui_lbl_2_edit_ad_set')}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 2 ? (t('ui_current')) : (t('ui_edit_targeting_bid'))}</div>
				</div>
			</a>
		{:else if campaignId}
			<a
				href="/admin/ads/ad-sets/create?campaign_id={campaignId}"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-dashed border-indigo-200 bg-indigo-50/30 text-indigo-700 hover:bg-indigo-50 transition-all"
			>
				<span class="w-7 h-7 rounded-lg bg-indigo-100 text-indigo-700 flex items-center justify-center shrink-0"><Target class="w-3.5 h-3.5" /></span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{t('ui_lbl_2_create_ad_set')}</div>
					<div class="text-[10px] text-indigo-500 truncate">{t('ui_no_ad_set_yet')}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Target class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{t('ui_lbl_2_ad_set')}</div>
			</div>
		{/if}

		<!-- Level 3: Creative Edit -->
		{#if creativeId}
			<a
				href="/admin/ads/creatives/{creativeId}/edit"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border transition-all {activeLevel === 3
					? 'border-indigo-600 bg-indigo-50/80 text-indigo-900 shadow-2xs'
					: 'border-slate-100 bg-slate-50/70 text-slate-700 hover:border-indigo-300 hover:bg-indigo-50/40'}"
			>
				<span class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0 {activeLevel === 3 ? 'bg-indigo-600 text-white' : 'bg-white text-slate-600 border border-slate-200'}">
					<Layers class="w-3.5 h-3.5" />
				</span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{t('ui_lbl_3_edit_creative')}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 3 ? (t('ui_current')) : (t('ui_edit_media_styles'))}</div>
				</div>
			</a>
		{:else if campaignId && adSetId}
			<a
				href="/admin/ads/creatives/create?campaign_id={campaignId}&ad_set_id={adSetId}"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-dashed border-indigo-200 bg-indigo-50/30 text-indigo-700 hover:bg-indigo-50 transition-all"
			>
				<span class="w-7 h-7 rounded-lg bg-indigo-100 text-indigo-700 flex items-center justify-center shrink-0"><Layers class="w-3.5 h-3.5" /></span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{t('ui_lbl_3_create_creative')}</div>
					<div class="text-[10px] text-indigo-500 truncate">{t('ui_no_creative_yet')}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Layers class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{t('ui_lbl_3_creative')}</div>
			</div>
		{/if}
	</div>
</div>
