<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { AlertTriangle, CheckCircle2, Eye, Image as ImageIcon, Loader2, RefreshCw, Upload } from 'lucide-svelte';

	interface Props {
		label: string;
		mandatory?: boolean;
		/** Stored file URL of the application. */
		url?: string;
		/** Local `blob:` preview of a file that is being uploaded or failed. */
		previewUrl?: string;
		uploading?: boolean;
		error?: string;
		retryable?: boolean;
		/** False once the application is approved. */
		canUpload?: boolean;
		/** True while another document is uploading. */
		busy?: boolean;
		hint?: string;
		onFile: (file: File) => void;
		onView: () => void;
		onRetry?: () => void;
	}

	let {
		label,
		mandatory = false,
		url,
		previewUrl,
		uploading = false,
		error,
		retryable = false,
		canUpload = true,
		busy = false,
		hint,
		onFile,
		onView,
		onRetry
	}: Props = $props();

	const bn = $derived(i18n.isBangla);
	const shownSrc = $derived(previewUrl || mediaUrl(url));
	const hasFile = $derived(Boolean(url));
	let broken = $state(false);
	let dragging = $state(false);
	let input = $state<HTMLInputElement>();

	$effect(() => {
		shownSrc;
		broken = false;
	});

	function pick(files: FileList | null | undefined) {
		const file = files?.[0];
		if (file) onFile(file);
	}

	function onDrop(e: DragEvent) {
		e.preventDefault();
		dragging = false;
		if (canUpload && !busy) pick(e.dataTransfer?.files);
	}

	const tone = $derived(error ? 'error' : hasFile ? 'done' : mandatory ? 'required' : 'optional');
	const frame = $derived(
		{
			error: 'border-rose-300 bg-rose-50/60',
			done: 'border-emerald-200 bg-white',
			required: 'border-amber-300 bg-amber-50/40',
			optional: 'border-slate-200 bg-white'
		}[tone]
	);
</script>

<div class="flex flex-col gap-3 rounded-2xl border p-3 shadow-xs transition-shadow hover:shadow-md {frame}">
	<!-- Preview / drop zone -->
	<div
		class="relative aspect-[4/3] overflow-hidden rounded-xl border-2 {shownSrc && !broken ? 'border-transparent bg-slate-100' : dragging ? 'border-dashed border-[#5B4DFF] bg-[#5B4DFF]/5' : 'border-dashed border-slate-300 bg-slate-50'}"
		role="presentation"
		ondragover={(e) => {
			if (canUpload && !busy) {
				e.preventDefault();
				dragging = true;
			}
		}}
		ondragleave={() => (dragging = false)}
		ondrop={onDrop}
	>
		{#if shownSrc && !broken}
			<button
				type="button"
				onclick={onView}
				class="group absolute inset-0 h-full w-full cursor-zoom-in focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF]"
				aria-label={(bn ? 'ছবি দেখুন: ' : 'View image: ') + label}
			>
				<img src={shownSrc} alt={label} class="h-full w-full object-cover" onerror={() => (broken = true)} loading="lazy" />
				<span class="absolute inset-0 flex items-center justify-center bg-slate-900/0 text-white opacity-0 transition group-hover:bg-slate-900/35 group-hover:opacity-100 group-focus-visible:bg-slate-900/35 group-focus-visible:opacity-100">
					<span class="inline-flex items-center gap-1.5 rounded-full bg-slate-900/70 px-3 py-1.5 text-xs font-bold">
						<Eye class="h-3.5 w-3.5" aria-hidden="true" />
						{bn ? 'বড় করে দেখুন' : 'View larger'}
					</span>
				</span>
			</button>
		{:else if hasFile && broken}
			<div class="flex h-full flex-col items-center justify-center gap-1.5 px-3 text-center">
				<ImageIcon class="h-7 w-7 text-slate-400" aria-hidden="true" />
				<p class="text-[11px] font-semibold text-slate-600">{bn ? 'প্রিভিউ দেখানো যাচ্ছে না' : 'Preview unavailable'}</p>
				<a href={url} target="_blank" rel="noopener noreferrer" class="text-[11px] font-bold text-[#5B4DFF] underline">{bn ? 'ফাইলটি খুলুন' : 'Open file'}</a>
			</div>
		{:else}
			<button
				type="button"
				onclick={() => input?.click()}
				disabled={!canUpload || busy}
				class="flex h-full w-full flex-col items-center justify-center gap-1.5 px-3 text-center text-slate-500 transition hover:text-[#5B4DFF] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:cursor-not-allowed disabled:opacity-60"
			>
				<Upload class="h-6 w-6" aria-hidden="true" />
				<span class="text-xs font-bold">{bn ? 'ছবি বেছে নিন বা এখানে ছেড়ে দিন' : 'Choose or drop an image'}</span>
				<span class="text-[11px] text-slate-400">JPG · PNG · WebP · ≤ 5 MB</span>
			</button>
		{/if}

		{#if uploading}
			<div class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-white/80 backdrop-blur-[1px]" role="status">
				<Loader2 class="h-6 w-6 animate-spin text-[#5B4DFF]" aria-hidden="true" />
				<span class="text-xs font-bold text-[#5B4DFF]">{bn ? 'আপলোড হচ্ছে…' : 'Uploading…'}</span>
			</div>
		{/if}
	</div>

	<!-- Title + status -->
	<div class="min-w-0">
		<p class="flex items-center gap-1.5 text-sm font-bold text-slate-900">
			<span class="truncate">{label}</span>
			{#if mandatory}<span class="text-rose-500" title={bn ? 'আবশ্যক' : 'Required'}>*</span>{/if}
		</p>
		<p class="mt-0.5 flex items-start gap-1 text-[11px] leading-snug {error ? 'font-semibold text-rose-600' : hasFile ? 'font-semibold text-emerald-700' : mandatory ? 'font-semibold text-amber-700' : 'text-slate-400'}" role={error ? 'alert' : undefined}>
			{#if error}
				<AlertTriangle class="mt-px h-3 w-3 shrink-0" aria-hidden="true" /><span>{error}</span>
			{:else if hasFile}
				<CheckCircle2 class="mt-px h-3 w-3 shrink-0" aria-hidden="true" /><span>{bn ? 'আপলোড সম্পন্ন' : 'Uploaded'}</span>
			{:else if mandatory}
				<span>{bn ? 'আবশ্যক — এখনো দেওয়া হয়নি' : 'Required — not uploaded yet'}</span>
			{:else}
				<span>{hint ?? (bn ? 'ঐচ্ছিক' : 'Optional')}</span>
			{/if}
		</p>
	</div>

	<!-- Actions -->
	{#if canUpload}
		<div class="flex items-center gap-2">
			<input
				bind:this={input}
				type="file"
				accept="image/jpeg,image/png,image/webp"
				class="sr-only"
				tabindex="-1"
				disabled={busy}
				onchange={(e) => {
					pick(e.currentTarget.files);
					e.currentTarget.value = '';
				}}
			/>
			<button
				type="button"
				onclick={() => input?.click()}
				disabled={busy}
				class="inline-flex h-9 flex-1 items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-800 transition hover:border-[#5B4DFF] hover:text-[#5B4DFF] focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF] disabled:cursor-not-allowed disabled:opacity-50"
				aria-label={(hasFile ? (bn ? 'পরিবর্তন করুন: ' : 'Replace: ') : bn ? 'আপলোড করুন: ' : 'Upload: ') + label}
			>
				<Upload class="h-3.5 w-3.5" aria-hidden="true" />
				{hasFile ? (bn ? 'পরিবর্তন করুন' : 'Replace') : bn ? 'আপলোড করুন' : 'Upload'}
			</button>
			{#if error && retryable && onRetry}
				<button
					type="button"
					onclick={onRetry}
					disabled={busy}
					class="inline-flex h-9 items-center gap-1.5 rounded-xl border border-rose-200 bg-rose-50 px-3 text-xs font-bold text-rose-700 transition hover:bg-rose-100 focus:outline-none focus-visible:ring-2 focus-visible:ring-rose-400 disabled:opacity-50"
					aria-label={(bn ? 'আবার চেষ্টা: ' : 'Retry: ') + label}
				>
					<RefreshCw class="h-3.5 w-3.5" aria-hidden="true" />
					{bn ? 'আবার' : 'Retry'}
				</button>
			{/if}
		</div>
	{/if}
</div>
