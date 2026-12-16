<script lang="ts">
	import { onMount } from 'svelte';
	import { api, formatApiError } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import StorePicker from '$lib/components/shared/StorePicker.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Upload, Video, Image as ImageIcon, Loader2, Megaphone, Pin, Globe2 } from 'lucide-svelte';

	export interface AdminReelPayload {
		merchant_id: string;
		title: string;
		caption: string;
		video_url: string;
		thumbnail_url: string;
		product_ids: string[];
		tags: string[];
		is_story: boolean;
		visibility: 'public_and_store' | 'store_only' | 'hidden';
		main_feed_approved: boolean;
		is_promoted: boolean;
		pin_order: number;
		status: 'published' | 'draft' | 'archived' | 'rejected';
	}

	let {
		mode = 'create',
		initial = {},
		saving = false,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: Partial<AdminReelPayload>;
		saving?: boolean;
		onsubmit: (payload: AdminReelPayload) => void | Promise<void>;
	} = $props();

	let merchantId = $state(initial.merchant_id ?? '');
	let title = $state(initial.title ?? '');
	let caption = $state(initial.caption ?? '');
	let videoUrl = $state(initial.video_url ?? '');
	let thumbnailUrl = $state(initial.thumbnail_url ?? '');
	let isStory = $state(initial.is_story ?? false);
	let visibility = $state<'public_and_store' | 'store_only' | 'hidden'>(
		initial.visibility ?? 'public_and_store'
	);
	let mainFeedApproved = $state(initial.main_feed_approved ?? true);
	let isPromoted = $state(initial.is_promoted ?? false);
	let pinOrder = $state<number>(initial.pin_order ?? 0);
	let status = $state<'published' | 'draft' | 'archived' | 'rejected'>(initial.status ?? 'published');
	let tagsInput = $state(
		Array.isArray(initial.tags) && initial.tags.length > 0 ? initial.tags.join(', ') : 'kazi, featured'
	);
	let selectedProducts = $state<string[]>(Array.isArray(initial.product_ids) ? [...initial.product_ids] : []);

	let stores = $state<Array<{ id: string; business_name: string; business_type?: string }>>([]);
	let storeProducts = $state<Array<{ id: string; name: string }>>([]);
	let uploadingVideo = $state(false);
	let uploadingThumb = $state(false);

	async function loadStores() {
		try {
			const res = await api.get<any>('/admin/stores');
			if (res.success) {
				const arr = Array.isArray(res.data) ? res.data : res.data?.stores ?? [];
				stores = arr;
			}
		} catch {
			// ignore
		}
	}

	async function loadStoreProducts(mid: string) {
		if (!mid) {
			storeProducts = [];
			return;
		}
		try {
			const res = await api.get<any>(`/admin/products?merchant_id=${encodeURIComponent(mid)}`);
			if (res.success) {
				const arr = Array.isArray(res.data) ? res.data : res.data?.products ?? [];
				storeProducts = arr.map((p: any) => ({ id: String(p.id), name: String(p.name || 'Product') }));
			}
		} catch {
			storeProducts = [];
		}
	}

	$effect(() => {
		void loadStoreProducts(merchantId);
	});

	async function uploadFile(e: Event, kind: 'video' | 'thumbnail') {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (kind === 'video') uploadingVideo = true;
		else uploadingThumb = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const endpoint = kind === 'video' ? '/upload/video?folder=reels' : '/upload?folder=reels';
			const res = await api.upload<{ url: string }>(endpoint, fd);
			if (res.success && res.data?.url) {
				if (kind === 'video') {
					videoUrl = res.data.url;
					toast.success('Video uploaded.');
				} else {
					thumbnailUrl = res.data.url;
					toast.success('Thumbnail uploaded.');
				}
			} else {
				toast.error(res.error || res.message || `Failed to upload ${kind}`);
			}
		} catch (err) {
			toast.error(formatApiError(err, `Failed to upload ${kind}`));
		} finally {
			if (kind === 'video') uploadingVideo = false;
			else uploadingThumb = false;
			input.value = '';
		}
	}

	function toggleProd(id: string) {
		selectedProducts = selectedProducts.includes(id)
			? selectedProducts.filter((x) => x !== id)
			: [...selectedProducts, id];
	}

	async function handleSubmit() {
		await onsubmit({
			merchant_id: merchantId,
			title: title.trim(),
			caption: caption.trim(),
			video_url: videoUrl.trim(),
			thumbnail_url: thumbnailUrl.trim(),
			product_ids: selectedProducts,
			tags: tagsInput
				.split(',')
				.map((t) => t.trim())
				.filter(Boolean),
			is_story: isStory,
			visibility,
			main_feed_approved: mainFeedApproved,
			is_promoted: isPromoted,
			pin_order: Math.max(0, Number(pinOrder) || 0),
			status
		});
	}

	onMount(() => {
		void loadStores();
	});
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Create Admin Reel / Video Ad' : 'Edit Reel / Video Ad'}
	subtitle="Upload an MP4/WebM clip or paste a video URL, link a store & products, and control main feed placement."
	backHref="/admin/reels"
	backLabel="Back to Reels Hub"
	submitLabel={mode === 'create' ? 'Publish Reel' : 'Save Changes'}
	{saving}
	disabled={!title.trim() || !videoUrl.trim() || uploadingVideo || uploadingThumb}
	formId="admin-reel-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Video class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">Reel Content & Media</h2>
			</div>

			<div class="space-y-1.5">
				<label for="adm-reel-title" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
					Title <span class="text-rose-500">*</span>
				</label>
				<input
					id="adm-reel-title"
					type="text"
					required
					bind:value={title}
					placeholder="e.g. Fresh Sushi Bento Box — Ready in 15 mins"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white"
				/>
			</div>

			<div class="space-y-1.5">
				<label for="adm-reel-caption" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
					Caption
				</label>
				<textarea
					id="adm-reel-caption"
					rows={3}
					bind:value={caption}
					placeholder="Short shoppable description shown over the video..."
					class="w-full p-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-sm text-slate-900 dark:text-white"
				></textarea>
			</div>

			<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
				<div class="space-y-1.5">
					<label for="adm-reel-video" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Video URL (MP4/WebM or YouTube/Shorts) <span class="text-rose-500">*</span>
					</label>
					<div class="flex gap-2">
						<input
							id="adm-reel-video"
							type="url"
							required
							bind:value={videoUrl}
							placeholder="https://... or upload MP4"
							class="flex-1 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white"
						/>
						<label class="inline-flex h-10 items-center gap-1.5 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 cursor-pointer shrink-0">
							{#if uploadingVideo}
								<Loader2 class="h-3.5 w-3.5 animate-spin" />
							{:else}
								<Upload class="h-3.5 w-3.5" />
							{/if}
							<span>MP4</span>
							<input type="file" accept="video/mp4,video/webm,video/quicktime" class="hidden" onchange={(e) => void uploadFile(e, 'video')} />
						</label>
					</div>
				</div>

				<div class="space-y-1.5">
					<label for="adm-reel-thumb" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Thumbnail Cover URL
					</label>
					<div class="flex gap-2">
						<input
							id="adm-reel-thumb"
							type="url"
							bind:value={thumbnailUrl}
							placeholder="Optional cover image URL"
							class="flex-1 h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white"
						/>
						<label class="inline-flex h-10 items-center gap-1.5 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 cursor-pointer shrink-0">
							{#if uploadingThumb}
								<Loader2 class="h-3.5 w-3.5 animate-spin" />
							{:else}
								<ImageIcon class="h-3.5 w-3.5" />
							{/if}
							<span>Img</span>
							<input type="file" accept="image/*" class="hidden" onchange={(e) => void uploadFile(e, 'thumbnail')} />
						</label>
					</div>
				</div>
			</div>

			<div class="space-y-1.5">
				<label for="adm-reel-tags" class="block text-xs font-bold text-slate-700 dark:text-slate-300">
					Tags (comma-separated)
				</label>
				<input
					id="adm-reel-tags"
					type="text"
					bind:value={tagsInput}
					placeholder="sushi, bento, promo"
					class="w-full h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white"
				/>
			</div>
		</section>

		<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<h2 class="text-sm font-black text-slate-900 dark:text-white">Linked Store & Shoppable Products</h2>
			<div>
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1.5">Store (Optional for Global Brand Ads)</span>
				<StorePicker {stores} bind:value={merchantId} emptyLabel="Platform-Wide / No Store" />
			</div>
			{#if storeProducts.length > 0}
				<div class="space-y-1.5">
					<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">
						Tag Products ({selectedProducts.length} selected)
					</span>
					<div class="max-h-44 overflow-y-auto grid grid-cols-1 sm:grid-cols-2 gap-1.5 p-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950">
						{#each storeProducts as p (p.id)}
							{@const checked = selectedProducts.includes(p.id)}
							<label class="flex items-center gap-2 px-2.5 py-1.5 rounded-lg text-xs cursor-pointer {checked ? 'bg-[#5B4DFF]/10 text-[#5B4DFF] font-bold' : 'text-slate-700 dark:text-slate-300 hover:bg-white dark:hover:bg-slate-800'}">
								<input type="checkbox" {checked} onchange={() => toggleProd(p.id)} class="accent-[#5B4DFF]" />
								<span class="truncate">{p.name}</span>
							</label>
						{/each}
					</div>
				</div>
			{/if}
		</section>
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<h2 class="text-sm font-black text-slate-900 dark:text-white flex items-center gap-2">
				<Globe2 class="h-4 w-4 text-[#5B4DFF]" /> Distribution & Ad Controls
			</h2>

			<div class="space-y-1.5">
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Visibility Scope</span>
				<div class="grid grid-cols-3 gap-1.5">
					{#each [
						{ v: 'public_and_store', l: 'Public + Store' },
						{ v: 'store_only', l: 'Store Only' },
						{ v: 'hidden', l: 'Hidden' }
					] as opt}
						<button
							type="button"
							onclick={() => (visibility = opt.v as typeof visibility)}
							class="h-8 rounded-lg border text-[11px] font-bold cursor-pointer transition {visibility === opt.v
								? 'border-[#5B4DFF] bg-[#5B4DFF]/10 text-[#5B4DFF]'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{opt.l}
						</button>
					{/each}
				</div>
			</div>

			<div class="space-y-1.5">
				<span class="block text-xs font-bold text-slate-700 dark:text-slate-300">Status</span>
				<div class="grid grid-cols-2 gap-1.5">
					{#each ['published', 'draft', 'archived', 'rejected'] as st}
						<button
							type="button"
							onclick={() => (status = st as typeof status)}
							class="h-8 rounded-lg border text-[11px] font-bold capitalize cursor-pointer transition {status === st
								? 'border-emerald-500 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
								: 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'}"
						>
							{st}
						</button>
					{/each}
				</div>
			</div>

			<div class="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-800">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-white">Approve on Main Feed</p>
					<p class="text-[11px] text-slate-500">Eligible for public /reels feed</p>
				</div>
				<Switch bind:checked={mainFeedApproved} />
			</div>

			<div class="flex items-center justify-between">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-white flex items-center gap-1">
						<Megaphone class="h-3.5 w-3.5 text-amber-500" /> Promoted Ad
					</p>
					<p class="text-[11px] text-slate-500">Boosted with Sponsored badge</p>
				</div>
				<Switch bind:checked={isPromoted} />
			</div>

			<div class="flex items-center justify-between">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-white">24h Story Format</p>
					<p class="text-[11px] text-slate-500">Appears in top Stories strip</p>
				</div>
				<Switch bind:checked={isStory} />
			</div>

			<div class="space-y-1.5 pt-2 border-t border-slate-100 dark:border-slate-800">
				<label for="adm-pin-order" class="flex items-center gap-1 text-xs font-bold text-slate-700 dark:text-slate-300">
					<Pin class="h-3.5 w-3.5 text-[#5B4DFF]" /> Pin Order (higher = shown first)
				</label>
				<input
					id="adm-pin-order"
					type="number"
					min="0"
					max="999"
					bind:value={pinOrder}
					class="w-full h-9 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs font-mono text-slate-900 dark:text-white"
				/>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
