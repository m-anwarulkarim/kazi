<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import { Image, Link, Loader2, Search, Upload, X } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';

	interface GalleryItem {
		id: number;
		title: string;
		file_url: string;
		file_name?: string;
		mime_type?: string;
		source_type?: string;
	}

	let {
		selected = $bindable<string[]>([]),
		multiple = true,
		sourceType = 'PRODUCT',
		sourceName = '',
		title = 'Add images',
		folder = 'products',
		onChange
	}: {
		selected?: string[];
		multiple?: boolean;
		sourceType?: string;
		sourceName?: string;
		title?: string;
		folder?: string;
		onChange?: (urls: string[]) => void;
	} = $props();

	let open = $state(false);
	let tab = $state<'upload' | 'url' | 'gallery'>('upload');
	let uploading = $state(false);
	let urlInput = $state('');
	let search = $state('');
	let gallery = $state<GalleryItem[]>([]);
	let galleryPage = $state(1);
	let galleryTotal = $state(0);
	let galleryLoading = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);
	const sourceTabs = [
		{ key: 'upload' as const, label: 'Upload from computer', icon: Upload },
		{ key: 'url' as const, label: 'Image URL', icon: Link },
		{ key: 'gallery' as const, label: 'Media gallery', icon: Image }
	];

	function addUrl(url: string) {
		const normalized = url.trim();
		if (!normalized) return;
		const next = multiple ? (selected.includes(normalized) ? selected : [...selected, normalized]) : [normalized];
		selected = next;
		onChange?.(next);
		open = false;
	}

	async function uploadFile(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploading = true;
		try {
			const form = new FormData();
			form.append('file', file);
			const res = await api.upload<{ url: string }>(`/upload?folder=${encodeURIComponent(folder)}`, form);
			if (res.success && res.data?.url) {
				addUrl(res.data.url);
				toast.success('Image uploaded to gallery');
			} else toast.error(res.error || res.message || 'Image upload failed');
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Image upload failed');
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	async function saveUrl() {
		const url = urlInput.trim();
		if (!url) return;
		uploading = true;
		try {
			const res = await api.post<GalleryItem>('/upload/gallery/url', {
				url,
				title: url.split('/').pop() || 'Web image',
				source_type: sourceType
			});
			if (res.success && res.data?.file_url) {
				addUrl(res.data.file_url);
				urlInput = '';
				toast.success('Image URL added to gallery');
			} else toast.error(res.error || res.message || 'Could not add image URL');
		} catch (error) {
			toast.error(error instanceof Error ? error.message : 'Could not add image URL');
		} finally {
			uploading = false;
		}
	}

	async function loadGallery(nextPage = 1) {
		galleryLoading = true;
		try {
			const params = new URLSearchParams({ limit: '60', page: String(nextPage) });
			if (search.trim()) params.set('search', search.trim());
			const res = await api.get<{ items: GalleryItem[]; total: number }>(`/upload/gallery?${params}`);
			if (res.success && res.data) {
				galleryPage = nextPage;
				galleryTotal = res.data.total || 0;
				gallery = nextPage === 1 ? (res.data.items || []) : [...gallery, ...(res.data.items || [])];
			}
		} finally {
			galleryLoading = false;
		}
	}

	function openPicker() {
		open = true;
		tab = 'upload';
	}
</script>

<div class="relative">
	<div class="flex items-center gap-3">
		{#if !multiple && selected[0]}<img src={mediaUrl(selected[0])} alt="Selected image" class="h-12 w-12 rounded-xl border border-slate-200 object-cover" />{/if}
		<Button type="button" variant="outline" size="sm" onclick={openPicker} class="border-indigo-200 text-indigo-700 hover:bg-indigo-50">
			<Image class="mr-1.5 h-3.5 w-3.5" /> {title}
		</Button>
		{#if !multiple && selected[0]}<button type="button" class="text-xs text-rose-600" onclick={() => { selected = []; onChange?.([]); }} aria-label="Remove selected image">Remove</button>{/if}
	</div>

	{#if open}
		<div class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/40 p-4" role="presentation" onclick={(event) => { if (event.target === event.currentTarget) open = false; }}>
			<section class="w-full max-w-2xl overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl" role="dialog" aria-modal="true" aria-label="Media selector">
				<header class="flex items-center justify-between border-b border-slate-100 px-5 py-4">
					<div><h2 class="text-sm font-bold text-slate-900">Media selector</h2><p class="mt-0.5 text-xs text-slate-500">Upload a file, add an image URL, or choose from the gallery.</p></div>
					<button type="button" class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100" onclick={() => (open = false)} aria-label="Close media selector"><X class="h-4 w-4" /></button>
				</header>
				<nav class="flex border-b border-slate-100 px-5" aria-label="Media source">
					{#each sourceTabs as item}
						{@const key = item.key}
						{@const Icon = item.icon}
						<button type="button" class="flex items-center gap-1.5 border-b-2 px-3 py-3 text-xs font-semibold {tab === key ? 'border-indigo-600 text-indigo-700' : 'border-transparent text-slate-500'}" onclick={() => { tab = key; if (key === 'gallery') loadGallery(); }}>
							<Icon class="h-3.5 w-3.5" />{item.label}
						</button>
					{/each}
				</nav>
				<div class="min-h-56 p-5">
					{#if tab === 'upload'}
						<button type="button" class="flex w-full flex-col items-center justify-center rounded-xl border-2 border-dashed border-slate-200 px-5 py-12 text-center hover:border-indigo-400 hover:bg-indigo-50/30" onclick={() => fileInput?.click()}>
							<Upload class="mb-3 h-7 w-7 text-indigo-600" />
							<span class="text-sm font-semibold text-slate-800">Choose an image from your computer</span>
							<span class="mt-1 text-xs text-slate-500">PNG, JPG, WEBP or GIF</span>
						</button>
						<input bind:this={fileInput} class="hidden" type="file" accept="image/*" onchange={uploadFile} disabled={uploading} />
					{:else if tab === 'url'}
						<form class="space-y-3" onsubmit={(event) => { event.preventDefault(); saveUrl(); }}>
							<label for="media-url" class="text-xs font-semibold text-slate-700">Public image URL</label>
							<input id="media-url" bind:value={urlInput} class="w-full rounded-xl border border-slate-200 px-3 py-2.5 text-sm outline-none focus:border-indigo-500" placeholder="https://example.com/image.jpg" type="url" required />
							<Button type="submit" disabled={uploading} class="bg-indigo-600 text-white">{uploading ? 'Saving...' : 'Add URL to gallery'}</Button>
						</form>
					{:else}
						<div class="space-y-3">
							<div class="flex gap-2"><input bind:value={search} onkeydown={(event) => event.key === 'Enter' && loadGallery()} class="min-w-0 flex-1 rounded-xl border border-slate-200 px-3 py-2 text-sm" placeholder="Search gallery" /><Button type="button" variant="outline" size="icon" onclick={() => loadGallery()} aria-label="Search gallery"><Search class="h-4 w-4" /></Button></div>
							{#if galleryLoading && galleryPage === 1}<div class="flex justify-center py-10"><Loader2 class="h-6 w-6 animate-spin text-indigo-600" /></div>{:else if gallery.length === 0}<div class="py-10 text-center text-sm text-slate-500">No images found in the gallery.</div>{:else}<div class="grid max-h-72 grid-cols-3 gap-3 overflow-y-auto sm:grid-cols-5">{#each gallery as item (item.id)}<button type="button" class="group overflow-hidden rounded-xl border border-slate-200 text-left hover:border-indigo-500" onclick={() => addUrl(item.file_url)}><img src={mediaUrl(item.file_url)} alt={item.title} class="aspect-square w-full object-cover" /><span class="block truncate px-2 py-1.5 text-[10px] text-slate-600">{item.title}</span></button>{/each}</div>{/if}
							{#if gallery.length < galleryTotal}<button type="button" class="w-full rounded-xl border border-slate-200 py-2 text-xs font-semibold text-indigo-700" disabled={galleryLoading} onclick={() => loadGallery(galleryPage + 1)}>{galleryLoading ? 'Loading...' : 'Load more images'}</button>{/if}
						</div>
					{/if}
				</div>
				{#if uploading}<div class="border-t border-slate-100 px-5 py-3 text-xs text-indigo-700">Saving image to the central gallery...</div>{/if}
			</section>
		</div>
	{/if}
</div>
