<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Bike, RefreshCw, Car, Package, Clock, Map as MapIcon, ChevronUp, ChevronDown } from 'lucide-svelte';
	import LiveIndicator from './LiveIndicator.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		refreshing,
		autoRefresh,
		showMapPanel = $bindable(),
		failed,
		hidden,
		lastUpdated,
		errorMessage,
		onbook,
		onrefresh,
		onautorefresh
	}: {
		refreshing: boolean;
		autoRefresh: boolean;
		showMapPanel: boolean;
		failed: boolean;
		hidden: boolean;
		lastUpdated: number | null;
		errorMessage: string;
		onbook: (mode: 'ride' | 'parcel') => void;
		onrefresh: () => void;
		onautorefresh: (on: boolean) => void;
	} = $props();
</script>

<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800">
	<div>
		<h1 class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2.5">
			<Bike class="w-7 h-7 text-[#5B4DFF]" />
			<span>{isBn ? 'অ্যাডমিন ডিসপ্যাচ কন্ট্রোল সেন্টার' : 'Admin Dispatch Control Center'}</span>
		</h1>
		<p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-1">
			{isBn ? 'ফুড অর্ডার, প্যাসেঞ্জার রাইড ও পার্সেল — সব ভার্টিক্যালে ১-ক্লিক অটো/ম্যানুয়াল ডিসপ্যাচ, লাইভ ম্যাপ ও ফোন বুকিং' : 'Food orders, passenger rides & parcels — 1-click auto/manual dispatch, live map & phone booking across all verticals'}
		</p>
		<div class="mt-2"><LiveIndicator {failed} {hidden} {autoRefresh} {lastUpdated} {errorMessage} onretry={onrefresh} /></div>
	</div>

	<div class="flex items-center gap-2 flex-wrap">
		<Button onclick={() => onbook('ride')} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-black h-9 px-3.5 cursor-pointer shadow-sm" title={isBn ? 'ফোনে রাইড বুক করুন (B)' : 'Book a ride by phone (B)'}>
			<Car class="w-4 h-4 mr-1.5" /> {isBn ? 'রাইড বুক করুন' : 'Book ride'}
		</Button>
		<Button
			onclick={() => onbook('parcel')}
			variant="outline"
			class="rounded-xl border-[#5B4DFF]/50 text-[#5B4DFF] dark:text-indigo-300 dark:border-[#5B4DFF]/60 dark:bg-slate-900 text-xs font-black h-9 px-3.5 cursor-pointer"
			title={isBn ? 'ফোনে পার্সেল বুক করুন (P)' : 'Book a parcel by phone (P)'}
		>
			<Package class="w-4 h-4 mr-1.5" /> {isBn ? 'পার্সেল বুক করুন' : 'Book parcel'}
		</Button>
		<Button
			variant="outline"
			size="sm"
			onclick={() => (showMapPanel = !showMapPanel)}
			aria-pressed={showMapPanel}
			class="rounded-xl text-xs font-bold h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800 {showMapPanel
				? 'border-[#5B4DFF]/50 text-[#5B4DFF] bg-[#5B4DFF]/5 dark:border-[#5B4DFF]/60 dark:text-indigo-300'
				: ''}"
		>
			<MapIcon class="w-3.5 h-3.5 mr-1.5" />
			{isBn ? 'ম্যাপ ও ফ্লিট' : 'Map & Fleet'}
			{#if showMapPanel}<ChevronUp class="w-3.5 h-3.5 ml-1" />{:else}<ChevronDown class="w-3.5 h-3.5 ml-1" />{/if}
		</Button>
		<Button
			variant="outline"
			size="sm"
			onclick={() => onautorefresh(!autoRefresh)}
			aria-pressed={autoRefresh}
			class="rounded-xl text-xs h-9 cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
		>
			<Clock class="w-3.5 h-3.5 mr-1.5" /> {isBn ? 'অটো' : 'Auto'}: {autoRefresh ? (isBn ? 'চালু' : 'ON') : isBn ? 'বন্ধ' : 'OFF'}
		</Button>
		<Button
			variant="outline"
			size="icon"
			onclick={onrefresh}
			disabled={refreshing}
			class="h-9 w-9 rounded-xl cursor-pointer dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
			aria-label={isBn ? 'ডাটা রিফ্রেশ করুন (R)' : 'Refresh data (R)'}
			title={isBn ? 'রিফ্রেশ (R)' : 'Refresh (R)'}
		>
			<RefreshCw class="w-4 h-4 {refreshing ? 'animate-spin' : ''}" />
		</Button>
	</div>
</div>
