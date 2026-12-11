<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import { Image as ImageIcon, Loader2, Upload, Trash2, RefreshCw } from 'lucide-svelte';

	let {
		label,
		value = $bindable(''),
		folder = 'merchants',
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
		onUploaded?: (url: string) => Promise<void> | void;
	} = $props();

	let uploading = $state(false);
	let saving = $state(false);
	let dragging = $state(false);
	let broken = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);

	$effect(() => {
		void value;
		broken = false;
	});

	const busy = $derived(uploading || saving);

	async function uploadFile(file: File) {
		if (disabled || busy) return;
		if (!file.type.startsWith('image/')) {
			toast.error('Please select a valid image file (PNG, JPG, WebP)');
			return;
		}
		if (file.size > 10 * 1024 * 1024) {
			toast.error('Image must be smaller than 10 MB');
			return;
		}

		uploading = true;
		try {
			const form = new FormData();
			form.append('file', file);
			const res = await api.upload<{ url: string }>(
				`/upload?folder=${encodeURIComponent(folder)}`,
				form
			);
			if (!res.success || !res.data?.url) {
				toast.error(res.error || res.message || 'Image upload failed');
				return;
			}

			const nextUrl = res.data.url;
			if (onUploaded) {
				saving = true;
				try {
					await onUploaded(nextUrl);
					value = nextUrl;
				} finally {
					saving = false;
				}
			} else {
				value = nextUrl;
				toast.success(`${label} uploaded`);
			}
		} catch (err) {
			toast.error(err instanceof Error && err.message ? err.message : 'Image upload failed');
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
		if (disabled || busy) return;
		const file = e.dataTransfer?.files?.[0];
		if (file) void uploadFile(file);
	}

	async function handleRemove() {
		if (disabled || busy) return;
		if (onUploaded) {
			saving = true;
			try {
				await onUploaded('');
				value = '';
			} catch (err) {
				toast.error(err instanceof Error && err.message ? err.message : 'Failed to remove image');
			} finally {
				saving = false;
			}
		} else {
			value = '';
		}
	}
</script>

<div class="space-y-2 min-w-0">
	<div class="flex items-center justify-between gap-2">
		<span class="text-xs font-bold text-slate-700 dark:text-slate-300">{label}</span>
		{#if value && !disabled}
			<div class="flex items-center gap-1.5">
				<button
					type="button"
					disabled={busy}
					onclick={() => fileInputEl?.click()}
					class="inline-flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:text-[#493CE8] cursor-pointer disabled:opacity-50"
				>
					<RefreshCw class="w-3 h-3" />
					Replace
				</button>
				<span class="text-slate-300 dark:text-slate-700">|</span>
				<button
					type="button"
					disabled={busy}
					onclick={() => void handleRemove()}
					class="inline-flex items-center gap-1 text-[11px] font-bold text-rose-600 hover:text-rose-700 cursor-pointer disabled:opacity-50"
				>
					<Trash2 class="w-3 h-3" />
					Remove
				</button>
			</div>
		{/if}
	</div>

	<input
		bind:this={fileInputEl}
		type="file"
		accept="image/*"
		class="hidden"
		disabled={disabled || busy}
		onchange={handleFileChange}
	/>

	<div
		role="button"
		tabindex={disabled ? -1 : 0}
		onclick={() => !disabled && !busy && fileInputEl?.click()}
		onkeydown={(e) => {
			if (!disabled && !busy && (e.key === 'Enter' || e.key === ' ')) {
				e.preventDefault();
				fileInputEl?.click();
			}
		}}
		ondragover={(e) => {
			e.preventDefault();
			if (!disabled && !busy) dragging = true;
		}}
		ondragleave={() => (dragging = false)}
		ondrop={handleDrop}
		class="relative group rounded-2xl border-2 border-dashed transition-all overflow-hidden flex items-center justify-center {aspect === 'banner'
			? 'h-32 w-full'
			: 'h-32 w-full'} {dragging
			? 'border-[#5B4DFF] bg-indigo-50/60 dark:bg-indigo-500/10'
			: 'border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/40 hover:border-[#5B4DFF]/60'} {disabled
			? 'opacity-70 cursor-not-allowed'
			: 'cursor-pointer'}"
	>
		{#if value && !broken}
			<img
				src={mediaUrl(value)}
				alt={label}
				onerror={() => (broken = true)}
				class={aspect === 'square'
					? 'h-24 w-24 rounded-2xl object-cover border border-slate-200 dark:border-slate-700 shadow-xs'
					: 'h-full w-full object-cover'}
			/>
			{#if !disabled && !busy}
				<div
					class="absolute inset-0 bg-slate-900/45 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-1.5 text-white text-xs font-bold"
				>
					<Upload class="w-4 h-4" />
					<span>Drop or click to replace</span>
				</div>
			{/if}
		{:else}
			<div class="flex flex-col items-center justify-center gap-1.5 px-4 text-center">
				<div
					class="w-9 h-9 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 flex items-center justify-center text-slate-400 group-hover:text-[#5B4DFF] transition-colors"
				>
					{#if busy}
						<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					{:else}
						<ImageIcon class="w-4 h-4" />
					{/if}
				</div>
				<div class="text-xs font-bold text-slate-700 dark:text-slate-200">
					{#if uploading}
						Uploading image...
					{:else if saving}
						Saving...
					{:else if disabled}
						No image uploaded
					{:else}
						Drop image here or <span class="text-[#5B4DFF]">browse</span>
					{/if}
				</div>
			</div>
		{/if}

		{#if busy && value && !broken}
			<div class="absolute inset-0 bg-white/75 dark:bg-slate-900/75 flex items-center justify-center gap-2 text-xs font-bold text-[#5B4DFF]">
				<Loader2 class="w-4 h-4 animate-spin" />
				<span>{uploading ? 'Uploading...' : 'Saving...'}</span>
			</div>
		{/if}
	</div>

	{#if hint}
		<p class="text-[11px] text-slate-400 dark:text-slate-500">{hint}</p>
	{/if}
</div>
