<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { type Area, type JobView, downloadFile, errorText, listJobs } from '$lib/import-export/api';
	import { RefreshCw, Loader2, Download, History, AlertTriangle } from 'lucide-svelte';

	interface Props {
		area: Area;
		/** Bump this number to reload the list (after an import finishes). */
		version?: number;
	}

	let { area, version = 0 }: Props = $props();

	const bn = $derived(i18n.isBangla);
	let jobs = $state<JobView[]>([]);
	let loading = $state(true);
	let failed = $state(false);
	let seq = 0;

	const names: Record<string, [string, string]> = {
		products: ['Products', 'পণ্য'],
		categories: ['Categories', 'ক্যাটাগরি'],
		coupons: ['Coupons', 'কুপন']
	};
	const statusStyle: Record<string, string> = {
		done: 'bg-emerald-100 text-emerald-700',
		failed: 'bg-rose-100 text-rose-700',
		running: 'bg-indigo-100 text-indigo-700',
		queued: 'bg-amber-100 text-amber-700',
		previewed: 'bg-slate-100 text-slate-600'
	};
	const statusText = (s: string) =>
		({ done: ['Done', 'সম্পন্ন'], failed: ['Failed', 'ব্যর্থ'], running: ['Running', 'চলছে'], queued: ['Queued', 'অপেক্ষমাণ'], previewed: ['Not applied', 'প্রয়োগ হয়নি'] })[s]?.[bn ? 1 : 0] ?? s;

	async function load() {
		const id = ++seq;
		loading = true;
		failed = false;
		try {
			const res = await listJobs(area);
			if (id === seq) jobs = res;
		} catch {
			if (id === seq) failed = true;
		} finally {
			if (id === seq) loading = false;
		}
	}

	async function report(j: JobView) {
		try {
			await downloadFile(area, `/${area}/import/jobs/${j.id}/errors`, 'import-errors.csv');
		} catch (err) {
			toast.error(errorText(err));
		}
	}

	function when(iso: string): string {
		return new Date(iso).toLocaleString(bn ? 'bn-BD' : 'en-GB', { timeZone: 'Asia/Dhaka', dateStyle: 'medium', timeStyle: 'short' });
	}

	onMount(load);
	$effect(() => {
		void version;
		if (version > 0) void load();
	});
</script>

<section aria-labelledby="history-title" class="space-y-4">
	<div class="flex items-center justify-between">
		<h2 id="history-title" class="text-sm font-black text-slate-900 dark:text-white">{bn ? 'ইমপোর্টের ইতিহাস' : 'Import history'}</h2>
		<button type="button" onclick={load} disabled={loading} class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-xs font-bold text-slate-700 hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:opacity-50 dark:border-slate-700 dark:text-slate-200" aria-label={bn ? 'রিফ্রেশ' : 'Refresh'}>
			<RefreshCw class="h-3.5 w-3.5 {loading ? 'animate-spin' : ''}" aria-hidden="true" />{bn ? 'রিফ্রেশ' : 'Refresh'}
		</button>
	</div>

	{#if loading && jobs.length === 0}
		<div class="flex items-center justify-center gap-2 rounded-3xl border border-slate-200 bg-white py-12 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-900"><Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{bn ? 'লোড হচ্ছে…' : 'Loading…'}</div>
	{:else if failed}
		<div class="flex items-center justify-center gap-2 rounded-3xl border border-rose-200 bg-rose-50 py-10 text-sm font-semibold text-rose-700" role="alert"><AlertTriangle class="h-4 w-4" aria-hidden="true" />{bn ? 'ইতিহাস লোড করা যায়নি' : 'Could not load the history'}</div>
	{:else if jobs.length === 0}
		<div class="flex flex-col items-center gap-2 rounded-3xl border border-dashed border-slate-300 bg-white py-14 text-center dark:border-slate-700 dark:bg-slate-900"><History class="h-6 w-6 text-slate-400" aria-hidden="true" /><p class="text-sm font-bold text-slate-700 dark:text-slate-200">{bn ? 'এখনো কোনো ইমপোর্ট করা হয়নি' : 'No imports yet'}</p><p class="text-xs text-slate-500">{bn ? 'ইমপোর্ট ট্যাব থেকে প্রথম ফাইলটি দিন।' : 'Use the Import tab to upload your first file.'}</p></div>
	{:else}
		<div class="overflow-x-auto rounded-3xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
			<table class="w-full text-left text-xs">
				<thead class="bg-slate-50 text-[10px] font-black uppercase tracking-wider text-slate-400 dark:bg-slate-800/60">
					<tr><th class="px-4 py-3">{bn ? 'সময়' : 'When'}</th><th class="px-4 py-3">{bn ? 'ধরন' : 'Type'}</th><th class="px-4 py-3">{bn ? 'ফাইল' : 'File'}</th><th class="px-4 py-3">{bn ? 'অবস্থা' : 'Status'}</th><th class="px-4 py-3 text-right">{bn ? 'নতুন' : 'New'}</th><th class="px-4 py-3 text-right">{bn ? 'আপডেট' : 'Upd.'}</th><th class="px-4 py-3 text-right">{bn ? 'বাদ/ব্যর্থ' : 'Skip/Fail'}</th><th class="px-4 py-3"><span class="sr-only">{bn ? 'রিপোর্ট' : 'Report'}</span></th></tr>
				</thead>
				<tbody>
					{#each jobs as j (j.id)}
						<tr class="border-t border-slate-100 dark:border-slate-800">
							<td class="whitespace-nowrap px-4 py-3 text-slate-500">{when(j.created_at)}</td>
							<td class="px-4 py-3 font-bold">{names[j.dataset]?.[bn ? 1 : 0] ?? j.dataset}</td>
							<td class="max-w-[14rem] truncate px-4 py-3 text-slate-600 dark:text-slate-300" title={j.file_name}>{j.file_name}</td>
							<td class="px-4 py-3"><span class="rounded-full px-2 py-0.5 text-[10px] font-black {statusStyle[j.status] ?? ''}">{statusText(j.status)}</span></td>
							<td class="px-4 py-3 text-right font-mono">{j.created}</td>
							<td class="px-4 py-3 text-right font-mono">{j.updated}</td>
							<td class="px-4 py-3 text-right font-mono">{j.skipped + j.failed}</td>
							<td class="px-4 py-3 text-right">
								{#if j.error_count > 0}<button type="button" onclick={() => report(j)} class="inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-lg text-slate-500 hover:bg-slate-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:hover:bg-slate-800" title={bn ? 'ত্রুটির রিপোর্ট' : 'Error report'} aria-label={(bn ? 'ত্রুটির রিপোর্ট: ' : 'Error report: ') + j.file_name}><Download class="h-4 w-4" aria-hidden="true" /></button>{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>
