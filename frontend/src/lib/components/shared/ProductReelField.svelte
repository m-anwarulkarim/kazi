<script lang="ts">
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Video, Upload, Loader2, X, Play, Link2, ChevronDown, Check } from 'lucide-svelte';

	interface StoreReelOption {
		id: string;
		title: string;
		video_url: string;
		thumbnail_url?: string;
	}

	let {
		videoUrl = $bindable(''),
		reelId = $bindable<string | null>(null),
		merchantId = '',
		mode = 'merchant'
	}: {
		videoUrl?: string;
		reelId?: string | null;
		merchantId?: string;
		mode?: 'merchant' | 'admin';
	} = $props();

	let uploading = $state(false);
	let pickerOpen = $state(false);
	let loadingReels = $state(false);
	let reels = $state<StoreReelOption[]>([]);
	let lastLoadedKey = $state('');

	async function loadExistingReels() {
		const key = `${mode}:${merchantId}`;
		if (key === lastLoadedKey && reels.length > 0) return;
		loadingReels = true;
		try {
			const url =
				mode === 'admin'
					? merchantId
						? `/admin/reels?merchant_id=${encodeURIComponent(merchantId)}`
						: '/admin/reels'
					: '/restaurants/my/reels';
			const res = await api.get<{ reels?: StoreReelOption[] }>(url);
			if (res.success && Array.isArray(res.data?.reels)) {
				reels = res.data.reels;
				lastLoadedKey = key;
			}
		} catch {
			// non-blocking
		} finally {
			loadingReels = false;
		}
	}

	async function handleVideoUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (file.size > 50 * 1024 * 1024) {
			toast.error('Video must be 50MB or smaller.');
			input.value = '';
			return;
		}
		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload/video?folder=reels', fd);
			if (res.success && res.data?.url) {
				videoUrl = res.data.url;
				reelId = null; // backend will auto-create/sync a store reel for this product
				toast.success('Product reel video uploaded.');
			} else {
				toast.error(res.error || res.message || 'Video upload failed.');
			}
		} catch (err) {
			toast.error(formatApiError(err, 'Video upload failed.'));
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	function selectExisting(r: StoreReelOption) {
		reelId = r.id;
		videoUrl = r.video_url;
		pickerOpen = false;
	}

	function clearVideo() {
		videoUrl = '';
		reelId = null;
	}

	const selectedReelTitle = $derived(
		reelId ? reels.find((r) => r.id === reelId)?.title || 'Linked Store Reel' : ''
	);
</script>

<div class="rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-900/50 p-4 space-y-3">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex items-center gap-2">
			<div class="grid h-7 w-7 place-items-center rounded-lg bg-rose-500/10 text-rose-600 dark:text-rose-400">
				<Video class="h-4 w-4" />
			</div>
			<div>
				<p class="text-xs font-extrabold text-slate-900 dark:text-white">Product Reel / Short Video</p>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					Upload MP4/WebM, paste a YouTube/MP4 URL, or link an existing Store Reel to show a ▶ Reel badge.
				</p>
			</div>
		</div>
		{#if videoUrl || reelId}
			<button
				type="button"
				onclick={clearVideo}
				class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-[11px] font-bold text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-500/10 cursor-pointer"
			>
				<X class="h-3.5 w-3.5" /> Remove
			</button>
		{/if}
	</div>

	<div class="flex flex-wrap items-center gap-2">
		<input
			type="url"
			bind:value={videoUrl}
			oninput={() => {
				if (reelId) reelId = null;
			}}
			placeholder="Paste MP4 / WebM / YouTube Shorts URL..."
			class="flex-1 min-w-[200px] h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-white placeholder:text-slate-400"
		/>

		<label class="inline-flex h-9 items-center gap-1.5 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 cursor-pointer shrink-0">
			{#if uploading}
				<Loader2 class="h-3.5 w-3.5 animate-spin text-[#5B4DFF]" />
			{:else}
				<Upload class="h-3.5 w-3.5 text-[#5B4DFF]" />
			{/if}
			<span>Upload Video</span>
			<input type="file" accept="video/mp4,video/webm,video/quicktime" class="hidden" onchange={(e) => void handleVideoUpload(e)} />
		</label>

		<div class="relative">
			<button
				type="button"
				onclick={() => {
					pickerOpen = !pickerOpen;
					if (pickerOpen) void loadExistingReels();
				}}
				class="inline-flex h-9 items-center gap-1.5 px-3 rounded-xl border border-indigo-200 dark:border-indigo-500/35 bg-indigo-50/70 dark:bg-indigo-500/15 text-xs font-bold text-[#5B4DFF] dark:text-violet-300 hover:bg-indigo-100 cursor-pointer shrink-0"
			>
				<Link2 class="h-3.5 w-3.5" />
				<span>{reelId ? 'Linked Reel' : 'Pick Existing Reel'}</span>
				<ChevronDown class="h-3.5 w-3.5" />
			</button>

			{#if pickerOpen}
				<button
					type="button"
					aria-label="Close reel picker"
					onclick={() => (pickerOpen = false)}
					class="fixed inset-0 z-40 cursor-default"
				></button>
				<div class="absolute right-0 mt-1.5 w-64 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-xl z-50 p-1.5 max-h-56 overflow-y-auto">
					{#if loadingReels}
						<p class="py-4 text-center text-xs text-slate-400">Loading store reels...</p>
					{:else if reels.length === 0}
						<p class="py-4 text-center text-xs text-slate-400">No store reels yet — upload or paste a URL to auto-create one.</p>
					{:else}
						{#each reels as r (r.id)}
							<button
								type="button"
								onclick={() => selectExisting(r)}
								class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-left text-xs hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer {reelId === r.id ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold' : 'text-slate-700 dark:text-slate-200'}"
							>
								<span class="truncate">{r.title}</span>
								{#if reelId === r.id}
									<Check class="h-3.5 w-3.5 shrink-0" />
								{/if}
							</button>
						{/each}
					{/if}
				</div>
			{/if}
		</div>
	</div>

	{#if videoUrl}
		<div class="flex items-center gap-2 rounded-xl border border-emerald-200 dark:border-emerald-500/30 bg-emerald-50/70 dark:bg-emerald-500/10 px-3 py-2 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300">
			<Play class="h-3.5 w-3.5 fill-current shrink-0" />
			<span class="truncate">
				{selectedReelTitle ? `Linked: ${selectedReelTitle}` : 'Video attached — will auto-sync as a Shoppable Store Reel on save'}
			</span>
		</div>
	{/if}
</div>
