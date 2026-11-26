<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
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
					<div class="text-xs font-black truncate">{isBn ? '১. ক্যাম্পেইন এডিট' : '1. Edit Campaign'}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 1 ? (isBn ? 'বর্তমান ধাপ' : 'Current') : (isBn ? 'ক্লিক করে এডিট করুন' : 'Click to edit')}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Megaphone class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{isBn ? '১. ক্যাম্পেইন' : '1. Campaign'}</div>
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
					<div class="text-xs font-black truncate">{isBn ? '২. অ্যাড সেট এডিট' : '2. Edit Ad Set'}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 2 ? (isBn ? 'বর্তমান ধাপ' : 'Current') : (isBn ? 'টার্গেটিং ও বিড এডিট' : 'Edit targeting & bid')}</div>
				</div>
			</a>
		{:else if campaignId}
			<a
				href="/admin/ads/ad-sets/create?campaign_id={campaignId}"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-dashed border-indigo-200 bg-indigo-50/30 text-indigo-700 hover:bg-indigo-50 transition-all"
			>
				<span class="w-7 h-7 rounded-lg bg-indigo-100 text-indigo-700 flex items-center justify-center shrink-0"><Target class="w-3.5 h-3.5" /></span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{isBn ? '২. অ্যাড সেট তৈরি করুন' : '2. Create Ad Set'}</div>
					<div class="text-[10px] text-indigo-500 truncate">{isBn ? 'এখনো কোনো অ্যাড সেট নেই' : 'No ad set yet'}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Target class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{isBn ? '২. অ্যাড সেট' : '2. Ad Set'}</div>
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
					<div class="text-xs font-black truncate">{isBn ? '৩. ক্রিয়েটিভ এডিট' : '3. Edit Creative'}</div>
					<div class="text-[10px] text-slate-500 truncate">{activeLevel === 3 ? (isBn ? 'বর্তমান ধাপ' : 'Current') : (isBn ? 'ছবি, টেক্সট ও স্টাইল এডিট' : 'Edit media & styles')}</div>
				</div>
			</a>
		{:else if campaignId && adSetId}
			<a
				href="/admin/ads/creatives/create?campaign_id={campaignId}&ad_set_id={adSetId}"
				class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-dashed border-indigo-200 bg-indigo-50/30 text-indigo-700 hover:bg-indigo-50 transition-all"
			>
				<span class="w-7 h-7 rounded-lg bg-indigo-100 text-indigo-700 flex items-center justify-center shrink-0"><Layers class="w-3.5 h-3.5" /></span>
				<div class="min-w-0">
					<div class="text-xs font-black truncate">{isBn ? '৩. ক্রিয়েটিভ তৈরি করুন' : '3. Create Creative'}</div>
					<div class="text-[10px] text-indigo-500 truncate">{isBn ? 'এখনো কোনো ক্রিয়েটিভ নেই' : 'No creative yet'}</div>
				</div>
			</a>
		{:else}
			<div class="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border border-slate-100 bg-slate-50/50 opacity-50">
				<span class="w-7 h-7 rounded-lg bg-slate-200 text-slate-500 flex items-center justify-center shrink-0"><Layers class="w-3.5 h-3.5" /></span>
				<div class="text-xs font-bold text-slate-500">{isBn ? '৩. ক্রিয়েটিভ' : '3. Creative'}</div>
			</div>
		{/if}
	</div>
</div>
