<script lang="ts">
	import { onDestroy } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import {
		type Area,
		type ImportDataset,
		type JobView,
		type PreviewResult,
		MAX_UPLOAD_BYTES,
		commitImport,
		downloadFile,
		errorText,
		getJob,
		previewImport,
		rowErrorText
	} from '$lib/import-export/api';
	import MerchantPicker from './MerchantPicker.svelte';
	import {
		Upload, FileSpreadsheet, FileText, Loader2, CheckCircle2, AlertTriangle, X, Download, Package, Layers, Ticket, ChevronDown, RotateCcw, Info
	} from 'lucide-svelte';

	interface Props {
		area: Area;
		datasets: ImportDataset[];
		onFinished?: () => void;
	}

	let { area, datasets, onFinished }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const icons: Record<string, typeof Package> = { products: Package, categories: Layers, coupons: Ticket };
	const POLL_MS = 1500;
	const POLL_LIMIT_MS = 30 * 60 * 1000;

	let key = $state('');
	let merchantId = $state('');
	let file = $state<File | null>(null);
	let dragging = $state(false);
	let fileInput = $state<HTMLInputElement>();

	let previewing = $state(false);
	let preview = $state<PreviewResult | null>(null);
	let onlyErrors = $state(false);
	let skipInvalid = $state(false);
	let committing = $state(false);
	let job = $state<JobView | null>(null);
	let fileProblem = $state('');
	let showColumns = $state(false);

	let pollTimer: ReturnType<typeof setTimeout> | null = null;

	const current = $derived(datasets.find((d) => d.key === key) ?? null);
	const title = (d: ImportDataset) => (bn ? d.title_bn : d.title_en);
	const needsStore = $derived(area === 'admin' && !!current?.needs_merchant);
	const canCheck = $derived(!!current && !!file && !previewing && (!needsStore || !!merchantId));
	const running = $derived(job !== null && (job.status === 'queued' || job.status === 'running'));
	const finished = $derived(job !== null && (job.status === 'done' || job.status === 'failed'));
	const canConfirm = $derived(!!preview && preview.valid > 0 && (preview.invalid === 0 || skipInvalid) && !committing && !job);
	const visibleRows = $derived(preview ? (onlyErrors ? preview.sample.filter((r) => !r.ok) : preview.sample) : []);
	const progress = $derived(job && job.total > 0 ? Math.min(100, Math.round(((job.created + job.updated + job.failed) / Math.max(1, job.total - job.skipped)) * 100)) : 0);

	$effect(() => {
		if (!key && datasets.length > 0) key = datasets[0].key;
	});

	function choose(k: string) {
		if (k === key) return;
		key = k;
		resetFlow();
	}

	function resetFlow() {
		stopPolling();
		file = null;
		preview = null;
		job = null;
		fileProblem = '';
		onlyErrors = false;
		skipInvalid = false;
		if (fileInput) fileInput.value = '';
	}

	function acceptFile(f: File | undefined | null) {
		fileProblem = '';
		preview = null;
		job = null;
		if (!f) return;
		const name = f.name.toLowerCase();
		if (!name.endsWith('.csv') && !name.endsWith('.xlsx')) {
			fileProblem = bn ? 'শুধু .csv বা .xlsx ফাইল দেওয়া যাবে।' : 'Only .csv or .xlsx files are accepted.';
			return;
		}
		if (f.size > MAX_UPLOAD_BYTES) {
			fileProblem = bn ? 'ফাইলটি ৫ MB এর বেশি বড়।' : 'The file is larger than 5 MB.';
			return;
		}
		if (f.size === 0) {
			fileProblem = bn ? 'ফাইলটি খালি।' : 'The file is empty.';
			return;
		}
		file = f;
	}

	function onDrop(e: DragEvent) {
		e.preventDefault();
		dragging = false;
		acceptFile(e.dataTransfer?.files?.[0]);
	}

	async function downloadTemplate(format: 'csv' | 'xlsx') {
		if (!current) return;
		try {
			await downloadFile(area, `/${area}/import/${current.key}/template?format=${format}`, `kazi-${current.key}-template.${format}`);
		} catch (err) {
			toast.error(errorText(err));
		}
	}

	async function check() {
		if (!current || !file || previewing) return;
		previewing = true;
		fileProblem = '';
		preview = null;
		try {
			preview = await previewImport(area, current.key, file, merchantId);
			skipInvalid = false;
			onlyErrors = preview.invalid > 0 && preview.valid === 0;
		} catch (err) {
			fileProblem = errorText(err);
		} finally {
			previewing = false;
		}
	}

	function stopPolling() {
		if (pollTimer) clearTimeout(pollTimer);
		pollTimer = null;
	}

	function poll(id: string, startedAt: number) {
		pollTimer = setTimeout(async () => {
			try {
				job = await getJob(area, id);
			} catch {
				/* keep polling; a blip must not lose the job */
			}
			if (job && (job.status === 'done' || job.status === 'failed')) return done();
			if (Date.now() - startedAt > POLL_LIMIT_MS) return;
			poll(id, startedAt);
		}, POLL_MS);
	}

	function done() {
		stopPolling();
		onFinished?.();
		if (job?.status === 'done') toast.success(bn ? 'ইমপোর্ট সম্পন্ন হয়েছে' : 'Import finished');
		else toast.error(bn ? 'ইমপোর্ট ব্যর্থ হয়েছে' : 'Import failed');
	}

	async function confirm() {
		if (!current || !preview || !canConfirm) return;
		committing = true;
		try {
			const res = await commitImport(area, current.key, preview.job_id, skipInvalid);
			job = res.job;
			if (res.async || (job && (job.status === 'queued' || job.status === 'running'))) poll(preview.job_id, Date.now());
			else done();
		} catch (err) {
			toast.error(errorText(err));
		} finally {
			committing = false;
		}
	}

	async function errorReport() {
		const id = job?.id ?? preview?.job_id;
		if (!id) return;
		try {
			await downloadFile(area, `/${area}/import/jobs/${id}/errors`, 'import-errors.csv');
		} catch (err) {
			toast.error(errorText(err));
		}
	}

	function colHelp(c: { help_en: string; help_bn: string }) {
		return bn ? c.help_bn : c.help_en;
	}

	onDestroy(stopPolling);
</script>

<section aria-labelledby="import-title" class="space-y-5">
	<div>
		<h2 id="import-title" class="text-sm font-black text-slate-900 dark:text-white">{bn ? 'কী ইমপোর্ট করবেন?' : 'What do you want to import?'}</h2>
		<div class="mt-3 grid gap-2.5 sm:grid-cols-3" role="radiogroup" aria-labelledby="import-title">
			{#each datasets as d (d.key)}
				{@const Icon = icons[d.key] ?? FileText}
				<button
					type="button"
					role="radio"
					aria-checked={key === d.key}
					disabled={running}
					onclick={() => choose(d.key)}
					class="flex cursor-pointer items-center gap-2.5 rounded-2xl border px-3 py-3 text-left text-sm font-bold transition focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:cursor-not-allowed disabled:opacity-60
						{key === d.key ? 'border-[#5B4DFF] bg-[#5B4DFF]/5 text-[#5B4DFF] shadow-sm' : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200'}"
				>
					<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl {key === d.key ? 'bg-[#5B4DFF] text-white' : 'bg-slate-100 text-slate-500 dark:bg-slate-800'}"><Icon class="h-4 w-4" aria-hidden="true" /></span>
					{title(d)}
				</button>
			{/each}
		</div>
	</div>

	{#if current}
		<div class="rounded-3xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
			<div class="flex flex-wrap items-start justify-between gap-3">
				<div>
					<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{bn ? 'ধাপ ১ · টেমপ্লেট' : 'Step 1 · Template'}</h3>
					<p class="mt-1 text-xs text-slate-500">{bn ? 'টেমপ্লেটটি নামিয়ে সেটিতে তথ্য বসান। একই কোড/নাম আবার দিলে আগেরটি আপডেট হবে।' : 'Download the template and fill it in. The same code/name again updates the existing record.'}</p>
				</div>
				<div class="flex gap-2">
					<button type="button" onclick={() => downloadTemplate('csv')} class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-xs font-bold text-slate-700 hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"><FileText class="h-3.5 w-3.5" aria-hidden="true" />CSV</button>
					<button type="button" onclick={() => downloadTemplate('xlsx')} class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 px-3 text-xs font-bold text-slate-700 hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800"><FileSpreadsheet class="h-3.5 w-3.5" aria-hidden="true" />Excel</button>
				</div>
			</div>
			<button type="button" onclick={() => (showColumns = !showColumns)} aria-expanded={showColumns} class="mt-3 inline-flex cursor-pointer items-center gap-1 text-xs font-bold text-[#5B4DFF] focus:outline-none focus-visible:underline">
				<Info class="h-3.5 w-3.5" aria-hidden="true" />{bn ? 'কলামগুলোর বিবরণ' : 'Column guide'}
				<ChevronDown class="h-3.5 w-3.5 transition {showColumns ? 'rotate-180' : ''}" aria-hidden="true" />
			</button>
			{#if showColumns}
				<div class="mt-3 overflow-x-auto rounded-2xl border border-slate-100 dark:border-slate-800">
					<table class="w-full text-left text-xs">
						<thead class="bg-slate-50 text-[10px] font-black uppercase tracking-wider text-slate-400 dark:bg-slate-800/60"><tr><th class="px-3 py-2">{bn ? 'কলাম' : 'Column'}</th><th class="px-3 py-2">{bn ? 'আবশ্যক' : 'Required'}</th><th class="px-3 py-2">{bn ? 'বিবরণ' : 'Details'}</th><th class="px-3 py-2">{bn ? 'উদাহরণ' : 'Example'}</th></tr></thead>
						<tbody>
							{#each current.columns as c (c.name)}
								<tr class="border-t border-slate-100 dark:border-slate-800">
									<td class="px-3 py-2 font-mono font-bold">{c.name}</td>
									<td class="px-3 py-2">{#if c.required}<span class="font-bold text-rose-600">{bn ? 'হ্যাঁ' : 'Yes'}</span>{:else}<span class="text-slate-400">{bn ? 'না' : 'No'}</span>{/if}</td>
									<td class="px-3 py-2 text-slate-600 dark:text-slate-300">{colHelp(c)}</td>
									<td class="px-3 py-2 font-mono text-slate-500">{c.example}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</div>

		<div class="rounded-3xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900">
			<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{bn ? 'ধাপ ২ · ফাইল আপলোড' : 'Step 2 · Upload'}</h3>
			{#if needsStore}
				<div class="mt-3 max-w-md"><MerchantPicker bind:value={merchantId} required label={bn ? 'কোন স্টোরে ইমপোর্ট হবে' : 'Import into which store'} onchange={() => { preview = null; }} /></div>
			{/if}
			<input bind:this={fileInput} type="file" accept=".csv,.xlsx" class="sr-only" tabindex="-1" aria-hidden="true" onchange={(e) => acceptFile((e.currentTarget as HTMLInputElement).files?.[0])} />
			<div
				role="presentation"
				ondragover={(e) => { e.preventDefault(); dragging = true; }}
				ondragleave={() => (dragging = false)}
				ondrop={onDrop}
				class="mt-4 flex flex-col items-center justify-center gap-2 rounded-2xl border-2 border-dashed px-4 py-8 text-center transition {dragging ? 'border-[#5B4DFF] bg-[#5B4DFF]/5' : 'border-slate-200 dark:border-slate-700'}"
			>
				{#if file}
					<div class="flex items-center gap-2 rounded-xl bg-slate-50 px-3 py-2 text-sm font-semibold dark:bg-slate-800">
						{#if file.name.toLowerCase().endsWith('.xlsx')}<FileSpreadsheet class="h-4 w-4 text-emerald-600" aria-hidden="true" />{:else}<FileText class="h-4 w-4 text-slate-500" aria-hidden="true" />{/if}
						<span class="max-w-[16rem] truncate">{file.name}</span>
						<span class="text-xs text-slate-400">{(file.size / 1024).toFixed(0)} KB</span>
						<button type="button" onclick={resetFlow} disabled={running} class="flex h-6 w-6 cursor-pointer items-center justify-center rounded-lg text-slate-500 hover:bg-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:opacity-40" aria-label={bn ? 'ফাইল সরান' : 'Remove file'}><X class="h-3.5 w-3.5" aria-hidden="true" /></button>
					</div>
				{:else}
					<Upload class="h-6 w-6 text-slate-400" aria-hidden="true" />
					<p class="text-sm font-bold text-slate-700 dark:text-slate-200">{bn ? 'ফাইলটি এখানে ছেড়ে দিন' : 'Drop your file here'}</p>
					<p class="text-xs text-slate-500">{bn ? '.csv বা .xlsx · সর্বোচ্চ ৫ MB · ১০,০০০ সারি' : '.csv or .xlsx · max 5 MB · up to 10,000 rows'}</p>
					<button type="button" onclick={() => fileInput?.click()} class="mt-1 inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 text-xs font-bold text-slate-700 hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200">{bn ? 'ফাইল বেছে নিন' : 'Choose a file'}</button>
				{/if}
			</div>
			{#if fileProblem}<p class="mt-3 flex items-start gap-1.5 text-xs font-semibold text-rose-600" role="alert"><AlertTriangle class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />{fileProblem}</p>{/if}
			<div class="mt-4 flex justify-end">
				<button type="button" onclick={check} disabled={!canCheck || running} class="inline-flex h-10 cursor-pointer items-center gap-2 rounded-xl bg-slate-900 px-5 text-sm font-black text-white transition hover:bg-slate-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-white dark:text-slate-900">
					{#if previewing}<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{:else}<CheckCircle2 class="h-4 w-4" aria-hidden="true" />{/if}
					{bn ? 'ফাইল যাচাই করুন' : 'Check file'}
				</button>
			</div>
		</div>

		{#if preview}
			<div class="space-y-4 rounded-3xl border border-slate-200 bg-white p-5 dark:border-slate-800 dark:bg-slate-900" aria-live="polite">
				<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{bn ? 'ধাপ ৩ · পর্যালোচনা' : 'Step 3 · Review'}</h3>
				<div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
					{#each [
						{ l: bn ? 'মোট সারি' : 'Total rows', v: preview.total, c: 'text-slate-900 dark:text-white' },
						{ l: bn ? 'নতুন হবে' : 'New', v: preview.create, c: 'text-emerald-600' },
						{ l: bn ? 'আপডেট হবে' : 'Updates', v: preview.update, c: 'text-[#5B4DFF]' },
						{ l: bn ? 'ত্রুটিপূর্ণ সারি' : 'Rows with errors', v: preview.invalid, c: preview.invalid ? 'text-rose-600' : 'text-slate-400' }
					] as s (s.l)}
						<div class="rounded-2xl bg-slate-50 px-4 py-3 dark:bg-slate-800/60"><p class="text-[11px] font-bold text-slate-500">{s.l}</p><p class="text-xl font-black {s.c}">{s.v.toLocaleString(bn ? 'bn-BD' : 'en-US')}</p></div>
					{/each}
				</div>

				{#if preview.invalid > 0}
					<div class="rounded-2xl border border-rose-200 bg-rose-50 p-4 dark:border-rose-900/50 dark:bg-rose-950/30">
						<p class="flex items-center gap-1.5 text-sm font-bold text-rose-700 dark:text-rose-300"><AlertTriangle class="h-4 w-4" aria-hidden="true" />{bn ? `${preview.invalid} টি সারিতে সমস্যা আছে` : `${preview.invalid} row(s) have problems`}</p>
						<ul class="mt-2 max-h-52 space-y-1 overflow-auto text-xs text-rose-800 dark:text-rose-200">
							{#each preview.errors ?? [] as e, i (i)}<li><b>{bn ? 'সারি' : 'Row'} {e.row}</b>{#if e.column} · <span class="font-mono">{e.column}</span>{/if}: {rowErrorText(e)}</li>{/each}
						</ul>
						{#if preview.errors_truncated}<p class="mt-2 text-[11px] text-rose-700">{bn ? 'সব ত্রুটি দেখতে ত্রুটির রিপোর্ট ডাউনলোড করুন।' : 'Download the error report to see every error.'}</p>{/if}
						<div class="mt-3 flex flex-wrap items-center gap-4">
							<button type="button" onclick={errorReport} class="inline-flex cursor-pointer items-center gap-1.5 text-xs font-bold text-rose-700 underline-offset-2 hover:underline focus:outline-none focus-visible:underline"><Download class="h-3.5 w-3.5" aria-hidden="true" />{bn ? 'ত্রুটির রিপোর্ট (CSV)' : 'Error report (CSV)'}</button>
							{#if preview.valid > 0}
								<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-100"><input type="checkbox" bind:checked={skipInvalid} class="h-4 w-4 rounded border-slate-300 accent-[#5B4DFF]" />{bn ? 'ভুল সারিগুলো বাদ দিয়ে বাকিগুলো ইমপোর্ট করুন' : 'Skip the bad rows and import the rest'}</label>
							{/if}
						</div>
					</div>
				{/if}

				<div>
					<div class="mb-2 flex items-center justify-between gap-3">
						<p class="text-xs font-bold text-slate-600 dark:text-slate-300">{bn ? `প্রথম ${preview.sample.length} টি সারি` : `First ${preview.sample.length} rows`}</p>
						{#if preview.invalid > 0}<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-semibold text-slate-600"><input type="checkbox" bind:checked={onlyErrors} class="h-4 w-4 rounded border-slate-300 accent-[#5B4DFF]" />{bn ? 'শুধু ত্রুটিগুলো' : 'Errors only'}</label>{/if}
					</div>
					<div class="overflow-x-auto rounded-2xl border border-slate-100 dark:border-slate-800">
						<table class="w-full text-left text-xs">
							<thead class="bg-slate-50 text-[10px] font-black uppercase tracking-wider text-slate-400 dark:bg-slate-800/60">
								<tr><th class="px-3 py-2">#</th><th class="px-3 py-2">{bn ? 'ফলাফল' : 'Result'}</th>{#each current.columns as c (c.name)}<th class="whitespace-nowrap px-3 py-2">{c.name}</th>{/each}</tr>
							</thead>
							<tbody>
								{#each visibleRows as r (r.row)}
									<tr class="border-t border-slate-100 align-top dark:border-slate-800 {r.ok ? '' : 'bg-rose-50/60 dark:bg-rose-950/20'}">
										<td class="px-3 py-2 font-mono text-slate-400">{r.row}</td>
										<td class="px-3 py-2 whitespace-nowrap">
											{#if r.ok}<span class="rounded-full px-2 py-0.5 text-[10px] font-black {r.action === 'update' ? 'bg-indigo-100 text-indigo-700' : 'bg-emerald-100 text-emerald-700'}">{r.action === 'update' ? (bn ? 'আপডেট' : 'Update') : bn ? 'নতুন' : 'New'}</span>{:else}<span class="rounded-full bg-rose-100 px-2 py-0.5 text-[10px] font-black text-rose-700">{bn ? 'ত্রুটি' : 'Error'}</span>{/if}
										</td>
										{#each current.columns as c (c.name)}
											{@const bad = r.errors?.find((e) => e.column === c.name)}
											<td class="max-w-[14rem] px-3 py-2 {bad ? 'font-bold text-rose-700' : ''}" title={bad ? rowErrorText(bad) : r.values[c.name]}><span class="line-clamp-2 break-words">{r.values[c.name] ?? ''}</span>{#if bad}<span class="mt-0.5 block text-[10px] font-semibold text-rose-600">{rowErrorText(bad)}</span>{/if}</td>
										{/each}
									</tr>
								{:else}
									<tr><td colspan={current.columns.length + 2} class="px-3 py-6 text-center text-slate-500">{bn ? 'দেখানোর মতো সারি নেই' : 'No rows to show'}</td></tr>
								{/each}
							</tbody>
						</table>
					</div>
				</div>

				{#if !job}
					<div class="flex flex-wrap items-center justify-end gap-3">
						{#if preview.valid === 0}<p class="text-xs font-semibold text-rose-600">{bn ? 'ইমপোর্ট করার মতো কোনো সঠিক সারি নেই। ফাইল ঠিক করে আবার দিন।' : 'There are no valid rows to import. Fix the file and upload it again.'}</p>{/if}
						<button type="button" onclick={resetFlow} class="inline-flex h-10 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 px-4 text-sm font-bold text-slate-700 hover:bg-slate-50 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:border-slate-700 dark:text-slate-200"><RotateCcw class="h-4 w-4" aria-hidden="true" />{bn ? 'বাতিল' : 'Cancel'}</button>
						<button type="button" onclick={confirm} disabled={!canConfirm} class="inline-flex h-10 cursor-pointer items-center gap-2 rounded-xl bg-[#5B4DFF] px-5 text-sm font-black text-white shadow-sm transition hover:bg-[#4838F5] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50">
							{#if committing}<Loader2 class="h-4 w-4 animate-spin" aria-hidden="true" />{:else}<CheckCircle2 class="h-4 w-4" aria-hidden="true" />{/if}
							{bn ? `ইমপোর্ট নিশ্চিত করুন (${preview.valid})` : `Confirm import (${preview.valid})`}
						</button>
					</div>
				{/if}
			</div>
		{/if}

		{#if job}
			<div class="rounded-3xl border p-5 {job.status === 'failed' ? 'border-rose-200 bg-rose-50 dark:border-rose-900/50 dark:bg-rose-950/30' : job.status === 'done' ? 'border-emerald-200 bg-emerald-50 dark:border-emerald-900/50 dark:bg-emerald-950/30' : 'border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900'}" aria-live="polite">
				<h3 class="text-xs font-black uppercase tracking-wider text-slate-400">{bn ? 'ধাপ ৪ · ফলাফল' : 'Step 4 · Result'}</h3>
				{#if running}
					<p class="mt-2 flex items-center gap-2 text-sm font-bold text-slate-800 dark:text-slate-100"><Loader2 class="h-4 w-4 animate-spin text-[#5B4DFF]" aria-hidden="true" />{job.status === 'queued' ? (bn ? 'অপেক্ষমাণ…' : 'Queued…') : bn ? 'ইমপোর্ট চলছে… পেজ খোলা না রাখলেও চলবে' : 'Importing… it keeps running even if you leave this page'}</p>
					<div class="mt-3 h-2 overflow-hidden rounded-full bg-slate-100 dark:bg-slate-800" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={progress}><div class="h-full rounded-full bg-[#5B4DFF] transition-all" style="width:{progress}%"></div></div>
				{:else if job.status === 'done'}
					<p class="mt-2 flex items-center gap-2 text-sm font-black text-emerald-700 dark:text-emerald-300"><CheckCircle2 class="h-5 w-5" aria-hidden="true" />{bn ? 'ইমপোর্ট সম্পন্ন' : 'Import complete'}</p>
				{:else}
					<p class="mt-2 flex items-center gap-2 text-sm font-black text-rose-700"><AlertTriangle class="h-5 w-5" aria-hidden="true" />{bn ? 'ইমপোর্ট শেষ করা যায়নি' : 'The import could not finish'}</p>
				{/if}
				<div class="mt-3 grid grid-cols-2 gap-2.5 sm:grid-cols-4 text-center">
					{#each [{ l: bn ? 'নতুন' : 'Created', v: job.created }, { l: bn ? 'আপডেট' : 'Updated', v: job.updated }, { l: bn ? 'বাদ' : 'Skipped', v: job.skipped }, { l: bn ? 'ব্যর্থ' : 'Failed', v: job.failed }] as s (s.l)}
						<div class="rounded-2xl bg-white/70 px-3 py-2 dark:bg-slate-900/60"><p class="text-[11px] font-bold text-slate-500">{s.l}</p><p class="text-lg font-black">{s.v.toLocaleString(bn ? 'bn-BD' : 'en-US')}</p></div>
					{/each}
				</div>
				{#if finished}
					<div class="mt-4 flex flex-wrap items-center justify-end gap-3">
						{#if job.error_count > 0 || job.failed > 0}<button type="button" onclick={errorReport} class="inline-flex cursor-pointer items-center gap-1.5 text-xs font-bold text-slate-700 underline-offset-2 hover:underline focus:outline-none focus-visible:underline dark:text-slate-200"><Download class="h-3.5 w-3.5" aria-hidden="true" />{bn ? 'ত্রুটির রিপোর্ট' : 'Error report'}</button>{/if}
						<button type="button" onclick={resetFlow} class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl bg-slate-900 px-4 text-xs font-black text-white hover:bg-slate-700 focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] dark:bg-white dark:text-slate-900"><RotateCcw class="h-3.5 w-3.5" aria-hidden="true" />{bn ? 'আরেকটি ইমপোর্ট' : 'Import another'}</button>
					</div>
				{/if}
			</div>
		{/if}
	{/if}
</section>
