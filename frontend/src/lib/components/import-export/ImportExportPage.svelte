<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { type Area, type DatasetLists, errorText, loadDatasets } from '$lib/import-export/api';
	import ExportPanel from './ExportPanel.svelte';
	import ImportPanel from './ImportPanel.svelte';
	import HistoryPanel from './HistoryPanel.svelte';
	import { ArrowLeftRight, Download, Upload, History, Loader2, AlertTriangle, RefreshCw } from 'lucide-svelte';

	interface Props {
		area: Area;
	}

	let { area }: Props = $props();

	type Tab = 'export' | 'import' | 'history';
	const bn = $derived(i18n.isBangla);

	let tab = $state<Tab>('export');
	let lists = $state<DatasetLists | null>(null);
	let loading = $state(true);
	let error = $state('');
	let historyVersion = $state(0);

	const tabs = $derived([
		{ id: 'export' as Tab, label: bn ? 'এক্সপোর্ট' : 'Export', icon: Download },
		{ id: 'import' as Tab, label: bn ? 'ইমপোর্ট' : 'Import', icon: Upload },
		{ id: 'history' as Tab, label: bn ? 'ইতিহাস' : 'History', icon: History }
	]);

	async function load() {
		loading = true;
		error = '';
		try {
			lists = await loadDatasets(area);
		} catch (err) {
			error = errorText(err);
		} finally {
			loading = false;
		}
	}

	function onKeydown(e: KeyboardEvent) {
		const i = tabs.findIndex((t) => t.id === tab);
		if (e.key === 'ArrowRight') tab = tabs[(i + 1) % tabs.length].id;
		else if (e.key === 'ArrowLeft') tab = tabs[(i - 1 + tabs.length) % tabs.length].id;
		else return;
		e.preventDefault();
		document.getElementById(`ie-tab-${tab}`)?.focus();
	}

	onMount(load);
</script>

<svelte:head><title>{bn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export'}</title></svelte:head>

<div class="mx-auto w-full max-w-5xl space-y-6 p-4 sm:p-6">
	<header class="flex items-start gap-3">
		<span class="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-[#5B4DFF] text-white shadow-sm"><ArrowLeftRight class="h-5 w-5" aria-hidden="true" /></span>
		<div>
			<h1 class="text-xl font-black tracking-tight text-slate-900 dark:text-white">{bn ? 'ইমপোর্ট / এক্সপোর্ট' : 'Import / Export'}</h1>
			<p class="mt-0.5 text-sm text-slate-500">
				{area === 'admin'
					? bn ? 'প্ল্যাটফর্মের তথ্য ফাইলে নামান, অথবা ফাইল থেকে পণ্য, ক্যাটাগরি ও কুপন একসাথে যোগ করুন।' : 'Download platform data as a file, or add products, categories and coupons in bulk from a file.'
					: bn ? 'আপনার স্টোরের তথ্য ফাইলে নামান, অথবা ফাইল থেকে পণ্য ও ক্যাটাগরি একসাথে যোগ করুন।' : 'Download your store data as a file, or add products and categories in bulk from a file.'}
			</p>
		</div>
	</header>

	{#if loading}
		<div class="flex items-center justify-center gap-2 rounded-3xl border border-slate-200 bg-white py-16 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-900"><Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'লোড হচ্ছে…' : 'Loading…'}</div>
	{:else if error || !lists}
		<div class="flex flex-col items-center gap-3 rounded-3xl border border-rose-200 bg-rose-50 py-12 text-center" role="alert">
			<AlertTriangle class="h-6 w-6 text-rose-500" aria-hidden="true" />
			<p class="max-w-sm text-sm font-semibold text-rose-700">{error}</p>
			<button type="button" onclick={load} class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl bg-rose-600 px-4 text-xs font-black text-white hover:bg-rose-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-rose-400"><RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />{bn ? 'আবার চেষ্টা করুন' : 'Try again'}</button>
		</div>
	{:else}
		<div class="inline-flex rounded-2xl bg-slate-100 p-1 dark:bg-slate-800" role="tablist" aria-label={bn ? 'ইমপোর্ট এক্সপোর্ট বিভাগ' : 'Import and export sections'} tabindex="-1" onkeydown={onKeydown}>
			{#each tabs as t (t.id)}
				<button
					id="ie-tab-{t.id}"
					type="button"
					role="tab"
					aria-selected={tab === t.id}
					aria-controls="ie-panel-{t.id}"
					tabindex={tab === t.id ? 0 : -1}
					onclick={() => (tab = t.id)}
					class="inline-flex cursor-pointer items-center gap-2 rounded-xl px-4 py-2 text-sm font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] {tab === t.id ? 'bg-white text-[#5B4DFF] shadow-sm dark:bg-slate-900' : 'text-slate-500 hover:text-slate-700'}"
				>
					<t.icon class="h-4 w-4" aria-hidden="true" />{t.label}
				</button>
			{/each}
		</div>

		<div id="ie-panel-{tab}" role="tabpanel" aria-labelledby="ie-tab-{tab}">
			{#if tab === 'export'}
				<ExportPanel {area} datasets={lists.export} />
			{:else if tab === 'import'}
				<ImportPanel {area} datasets={lists.import} onFinished={() => (historyVersion += 1)} />
			{:else}
				<HistoryPanel {area} version={historyVersion} />
			{/if}
		</div>
	{/if}
</div>
