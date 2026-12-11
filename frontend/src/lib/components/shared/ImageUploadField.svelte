<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import { Upload, X, Loader2, Image as ImageIcon, Link2 } from 'lucide-svelte';

	let {
		label,
		value = $bindable(''),
		folder = 'stores',
		hint = '',
		aspect = 'square',
		disabled = false,
		onUploaded
	}: {
		label: string;
		value?: string;
		folder?: string;
		hint?: string;
		aspect?: 'square' | 'banner';
		disabled?: boolean;
		onUploaded?: (url: string) => void | Promise<void>;
	} = $props();

	let uploading = $state(false);
	let dragging = $state(false);
	let imgFailed = $state(false);
	let showUrlInput = $state(false);
	let urlDraft = $state('');
	let fileInputEl = $state<HTMLInputElement | null>(null);

	$effect(() => {
		// Reset error state whenever value changes
		void value;
		imgFailed = false;
	});

	const resolvedPreview = $derived(value.trim() ? mediaUrl(value.trim()) : '');

	async function uploadFile(file: File) {
		if (disabled || uploading) return;
		if (!file.type.startsWith('image/')) {
			toast.error('Please select a valid image file (PNG, JPG, or WebP)');
			return;
		}
		if (file.size > 15 * 1024 * 1024) {
			toast.error('Image must be 15MB or smaller');
			return;
		}

		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>(
				`/upload?folder=${encodeURIComponent(folder)}`,
				fd
			);
			const url = res.data?.url?.trim();
			if (!res.success || !url) {
				throw new Error(res.message || res.error || 'Upload failed');
			}
			value = url;
			imgFailed = false;
			if (onUploaded) {
				await onUploaded(url);
			} else {
				toast.success(`${label} uploaded`);
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : `Failed to upload ${label.toLowerCase()}`);
		} finally {
			uploading = false;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	function handleFileChange(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (file) void uploadFile(file);
	}

	function handleDrop(e: DragEvent) {
		e.preventDefault();
		dragging = false;
		if (disabled || uploading) return;
		const file = e.dataTransfer?.files?.[0];
		if (file) void uploadFile(file);
	}

	async function handleClear() {
		if (disabled || uploading) return;
		value = '';
		imgFailed = false;
		if (onUploaded) {
			try {
				await onUploaded('');
			} catch (err) {
				toast.error(err instanceof Error ? err.message : 'Failed to remove image');
			}
		}
	}

	async function handleApplyUrl() {
		if (disabled || uploading) return;
		const trimmed = urlDraft.trim();
		value = trimmed;
		imgFailed = false;
		showUrlInput = false;
		if (onUploaded) {
			try {
				await onUploaded(trimmed);
			} catch (err) {
				toast.error(err instanceof Error ? err.message : 'Failed to save image URL');
			}
		}
	}
</script>

<div class="space-y-1.5">
	<div class="flex items-center justify-between gap-2">
		<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
			{label}
		</span>
		{#if !disabled}
			<button
				type="button"
				onclick={() => {
					showUrlInput = !showUrlInput;
					urlDraft = value;
				}}
				class="inline-flex items-center gap-1 text-[11px] font-semibold text-slate-500 hover:text-[#5B4DFF] transition-colors cursor-pointer"
			>
				<Link2 class="w-3 h-3" />
				<span>{showUrlInput ? 'Hide URL' : 'Paste URL'}</span>
			</button>
		{/if}
	</div>

	<input
		bind:this={fileInputEl}
		type="file"
		accept="image/png,image/jpeg,image/webp"
		onchange={handleFileChange}
		{disabled}
		class="hidden"
	/>

	<div
		role="button"
		tabindex={disabled ? -1 : 0}
		onclick={() => {
			if (!disabled && !uploading) fileInputEl?.click();
		}}
		onkeydown={(e) => {
			if ((e.key === 'Enter' || e.key === ' ') && !disabled && !uploading) {
				e.preventDefault();
				fileInputEl?.click();
			}
		}}
		ondragover={(e) => {
			e.preventDefault();
			if (!disabled && !uploading) dragging = true;
		}}
		ondragleave={() => (dragging = false)}
		ondrop={handleDrop}
		class="group relative rounded-xl border-2 border-dashed transition-all overflow-hidden {dragging
			? 'border-[#5B4DFF] bg-[#5B4DFF]/5'
			: 'border-slate-200 dark:border-slate-700 bg-slate-50/80 dark:bg-slate-950/70 hover:border-[#5B4DFF]/60'} {disabled
			? 'opacity-60 cursor-not-allowed'
			: 'cursor-pointer'}"
	>
		{#if resolvedPreview && !imgFailed}
			<div class="relative {aspect === 'banner' ? 'w-full h-28' : 'flex items-center gap-3 p-2.5'}">
				<img
					src={resolvedPreview}
					alt="{label} preview"
					onerror={() => (imgFailed = true)}
					class="{aspect === 'banner'
						? 'w-full h-full object-cover'
						: 'w-14 h-14 rounded-xl object-cover shrink-0 border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900'}"
				/>
				{#if aspect === 'square'}
					<div class="min-w-0 flex-1">
						<p class="text-xs font-bold text-slate-800 dark:text-slate-100 truncate">
							{uploading ? 'Uploading...' : 'Click or drop to replace'}
						</p>
						<p class="text-[10px] text-slate-400 truncate mt-0.5">{value}</p>
					</div>
				{:else}
					<div
						class="absolute inset-0 bg-slate-900/45 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-1.5 text-white text-xs font-bold"
					>
						{#if uploading}
							<Loader2 class="w-4 h-4 animate-spin" />
							<span>Uploading...</span>
						{:else}
							<Upload class="w-4 h-4" />
							<span>Replace Image</span>
						{/if}
					</div>
				{/if}

				{#if !disabled && !uploading}
					<button
						type="button"
						onclick={(e) => {
							e.stopPropagation();
							void handleClear();
						}}
						title="Remove image"
						class="absolute top-1.5 right-1.5 w-6 h-6 rounded-full bg-slate-900/75 hover:bg-rose-600 text-white flex items-center justify-center transition-colors cursor-pointer"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				{/if}
			</div>
		{:else}
			<div
				class="flex flex-col items-center justify-center text-center px-3 {aspect === 'banner'
					? 'h-28'
					: 'py-4'}"
			>
				{#if uploading}
					<Loader2 class="w-5 h-5 animate-spin text-[#5B4DFF] mb-1.5" />
					<p class="text-xs font-bold text-slate-700 dark:text-slate-200">Uploading...</p>
				{:else}
					<div
						class="w-8 h-8 rounded-lg bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center mb-1.5"
					>
						{#if imgFailed}
							<ImageIcon class="w-4 h-4" />
						{:else}
							<Upload class="w-4 h-4" />
						{/if}
					</div>
					<p class="text-xs font-bold text-slate-700 dark:text-slate-200">
						{imgFailed ? 'Preview unavailable — click to upload' : 'Click to upload or drag & drop'}
					</p>
					<p class="text-[10px] text-slate-400 mt-0.5">PNG, JPG or WebP</p>
				{/if}
			</div>
		{/if}
	</div>

	{#if showUrlInput && !disabled}
		<div class="flex items-center gap-1.5 pt-0.5">
			<input
				type="url"
				bind:value={urlDraft}
				placeholder="https://... or /uploads/..."
				class="flex-1 h-8 px-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-900 dark:text-white text-xs focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
			/>
			<button
				type="button"
				onclick={() => void handleApplyUrl()}
				class="h-8 px-2.5 rounded-lg bg-[#5B4DFF] hover:bg-[#493CE8] text-white text-xs font-bold cursor-pointer"
			>
				Apply
			</button>
		</div>
	{/if}

	{#if hint}
		<p class="text-[11px] text-slate-400 dark:text-slate-500">{hint}</p>
	{/if}
</div>
