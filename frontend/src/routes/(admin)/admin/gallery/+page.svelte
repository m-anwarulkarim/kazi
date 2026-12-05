<script lang="ts">
	import { getAccessToken } from '$lib/auth/tab-session';
	import { onMount } from 'svelte';
	import { i18n, t} from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);
	import { api, PUBLIC_API_URL } from '$lib/api';
	import { compressFormDataImage } from '$lib/utils/compress-image';
	import { toast } from 'svelte-sonner';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import {
		Image as ImageIcon,
		UploadCloud,
		Search,
		Copy,
		ExternalLink,
		Trash2,
		Eye,
		Download,
		Check,
		X,
		SlidersHorizontal,
		Sparkles,
		Layers,
		CheckCircle2,
		HardDrive,
		AlertTriangle,
		RefreshCw,
		Plus,
		ChevronLeft,
		ChevronRight,
		Info,
		FileText,
		Globe,
		Radio
	} from 'lucide-svelte';

	interface GalleryMedia {
		id: number;
		title: string;
		file_name: string;
		file_url: string;
		file_size_bytes: number;
		file_size_formatted: string;
		file_hash: string;
		mime_type: string;
		dimensions: string;
		source_type: string;
		source_name: string;
		source_id?: number;
		is_duplicate: boolean;
		duplicate_of_id?: number;
		duplicate_count: number;
		uploaded_by_id?: number;
		uploaded_by_name: string;
		created_at: string;
		updated_at: string;
	}

	interface GalleryStats {
		total_images: number;
		duplicate_count: number;
		total_size_bytes: number;
		total_size_formatted: string;
		product_count: number;
		store_count: number;
		category_count: number;
		banner_count: number;
		recent_duplicates: GalleryMedia[];
	}

	// State
	let loading = $state(true);
	let statsLoading = $state(true);
	let mediaList = $state<GalleryMedia[]>([]);
	let stats = $state<GalleryStats | null>(null);

	// Filter & Search State
	let activeTab = $state<'ALL' | 'DUPLICATES' | 'PRODUCT' | 'STORE' | 'BANNER'>('ALL');
	let searchQuery = $state('');
	let copiedID = $state<number | null>(null);
	let selectedImage = $state<GalleryMedia | null>(null);

	// Delete Confirmation Modal Popup State
	let deleteModalOpen = $state(false);
	let itemToDelete = $state<GalleryMedia | null>(null);
	let deleting = $state(false);

	function openDeleteModal(item: GalleryMedia) {
		itemToDelete = item;
		deleteModalOpen = true;
	}

	function closeDeleteModal() {
		if (deleting) return;
		deleteModalOpen = false;
		itemToDelete = null;
	}

	async function confirmDeleteMedia() {
		if (!itemToDelete) return;
		try {
			deleting = true;
			const res = await api.delete(`/admin/gallery/${itemToDelete.id}`);
			if (res.success) {
				toast.success(isBn ? `"${itemToDelete.title}" গ্যালারি থেকে সফলভাবে মুছে ফেলা হয়েছে` : `"${itemToDelete.title}" removed from gallery successfully`);
				mediaList = mediaList.filter((m) => m.id !== itemToDelete!.id);
				if (selectedImage && selectedImage.id === itemToDelete.id) {
					selectedImage = null;
				}
				closeDeleteModal();
				await loadGalleryStats();
			} else {
				toast.error(res.error || (t('failed_to_delete_image')));
			}
		} catch {
			toast.error(t('failed_to_communicate_with_server'));
		} finally {
			deleting = false;
		}
	}

	// In-Page Upload Drawer State (100% No-Popup)
	let showUploadDrawer = $state(false);
	let uploadTab = $state<'FILE' | 'URL'>('FILE');
	let uploading = $state(false);
	let uploadFile = $state<File | null>(null);
	let uploadPreviewUrl = $state<string | null>(null);
	let uploadTitle = $state('');
	let uploadSourceType = $state('PRODUCT');
	let uploadSourceName = $state('');
	let uploadUrlInput = $state('');

	async function loadGalleryStats() {
		try {
			statsLoading = true;
			const res = await api.get<GalleryStats>('/admin/gallery/stats');
			if (res.success && res.data) {
				stats = res.data;
			}
		} catch {
			// fallback
		} finally {
			statsLoading = false;
		}
	}

	async function loadGalleryMedia() {
		try {
			loading = true;
			const params = new URLSearchParams();
			if (activeTab === 'DUPLICATES') {
				params.set('duplicate_only', 'true');
			} else if (activeTab !== 'ALL') {
				params.set('source_type', activeTab);
			}
			if (searchQuery.trim()) {
				params.set('search', searchQuery.trim());
			}
			params.set('limit', '50');

			const res = await api.get<{ items: GalleryMedia[]; total: number }>(
				`/admin/gallery?${params.toString()}`
			);
			if (res.success && res.data) {
				mediaList = res.data.items || [];
			}
		} catch {
			toast.error(t('failed_to_load_gallery_media'));
		} finally {
			loading = false;
		}
	}

	async function refreshAll(showToast = false) {
		await Promise.all([loadGalleryStats(), loadGalleryMedia()]);
		if (showToast) {
			toast.success(t('media_gallery_refreshed'));
		}
	}

	async function syncWebsiteMedia() {
		try {
			toast.info(t('scanning_and_syncing_platform_media'));
			const res = await api.post('/admin/gallery/sync', {});
			if (res.success) {
				toast.success(t('platform_media_synced_to_gallery_successfully'));
				await refreshAll(false);
			} else {
				toast.error(t('failed_to_sync_media'));
			}
		} catch {
			toast.error(t('failed_to_communicate_with_server'));
		}
	}

	function handleFileSelect(e: Event) {
		const target = e.target as HTMLInputElement;
		if (target.files && target.files[0]) {
			const file = target.files[0];
			uploadFile = file;
			uploadPreviewUrl = URL.createObjectURL(file);
			if (!uploadTitle) {
				uploadTitle = file.name.replace(/\.[^/.]+$/, '');
			}
		}
	}

	async function handleUploadSubmit(e: Event) {
		e.preventDefault();

		if (uploadTab === 'FILE') {
			if (!uploadFile) {
				toast.error(t('please_select_an_image_file'));
				return;
			}

			try {
				uploading = true;
				const formData = new FormData();
				formData.append('file', uploadFile);
				formData.append('title', uploadTitle.trim() || uploadFile.name);
				formData.append('source_type', uploadSourceType);
				formData.append('source_name', uploadSourceName.trim() || (t('platform_upload')));

				// Pre-compress in browser
				await compressFormDataImage(formData);

				const token = getAccessToken();
				const response = await fetch(`${PUBLIC_API_URL}/admin/gallery/upload`, {
					method: 'POST',
					headers: {
						Authorization: token ? `Bearer ${token}` : ''
					},
					body: formData
				});

				const result = await response.json();
				if (result.success && result.data) {
					const item: GalleryMedia = result.data;
					if (item.is_duplicate) {
						toast.warning(
							isBn ? `সতর্কতা: এই ছবিটি পূর্বেও আপলোড করা হয়েছিল! {isBn ? "ডুপ্লিকেট" : "Duplicate"} হিসেবে হাইলাইট করা হয়েছে (মূল ছবি ID: #${item.duplicate_of_id})` : `Warning: Duplicate image detected! Original image ID: #${item.duplicate_of_id}`,
							{ duration: 6000 }
						);
					} else {
						toast.success(t('new_image_uploaded_to_gallery_successfully'));
					}

					// Reset
					uploadFile = null;
					uploadPreviewUrl = null;
					uploadTitle = '';
					uploadSourceName = '';
					showUploadDrawer = false;
					await refreshAll(false);
				} else {
					toast.error(result.message || (t('upload_failed')));
				}
			} catch {
				toast.error(t('failed_to_communicate_with_server'));
			} finally {
				uploading = false;
			}
		} else {
			// URL Upload
			if (!uploadUrlInput.trim()) {
				toast.error(t('please_provide_an_image_web_url'));
				return;
			}

			try {
				uploading = true;
				const res = await api.post<GalleryMedia>('/admin/gallery/upload', {
					file_url: uploadUrlInput.trim(),
					file_name: uploadTitle.trim() || 'web-image.webp',
					title: uploadTitle.trim() || (t('web_image')),
					source_type: uploadSourceType,
					source_name: uploadSourceName.trim() || (t('web_link_upload'))
				});

				if (res.success && res.data) {
					const item = res.data;
					if (item.is_duplicate) {
						toast.warning(
							isBn ? `সতর্কতা: এই ছবিটি পূর্বেও আপলোড ছিল! {isBn ? "ডুপ্লিকেট" : "Duplicate"} হিসেবে হাইলাইট করা হয়েছে (মূল ID: #${item.duplicate_of_id})` : `Warning: Duplicate image detected! Original ID: #${item.duplicate_of_id}`,
							{ duration: 6000 }
						);
					} else {
						toast.success(t('image_saved_to_gallery_successfully'));
					}

					uploadUrlInput = '';
					uploadTitle = '';
					uploadSourceName = '';
					showUploadDrawer = false;
					await refreshAll(false);
				} else {
					toast.error(res.error || (t('failed_to_save_image')));
				}
			} catch {
				toast.error(t('failed_to_communicate_with_server'));
			} finally {
				uploading = false;
			}
		}
	}



	function copyImageURL(item: GalleryMedia) {
		const fullUrl = item.file_url.startsWith('http')
			? item.file_url
			: `${PUBLIC_API_URL.replace('/api/v1', '')}${item.file_url}`;
		navigator.clipboard.writeText(fullUrl);
		copiedID = item.id;
		toast.success(t('image_url_copied_to_clipboard'));
		setTimeout(() => {
			if (copiedID === item.id) copiedID = null;
		}, 2000);
	}

	function getSourceBadge(source: string) {
		switch (source) {
			case 'PRODUCT':
				return { label: t('product'), color: 'bg-emerald-50 text-emerald-700 border-emerald-200' };
			case 'STORE':
				return { label: t('store_merchant'), color: 'bg-blue-50 text-blue-700 border-blue-200' };
			case 'CATEGORY':
				return { label: t('admin_col_category'), color: 'bg-purple-50 text-purple-700 border-purple-200' };
			case 'BANNER':
				return { label: t('promo_banner'), color: 'bg-indigo-50 text-indigo-700 border-indigo-200' };
			default:
				return { label: t('gallery_upload'), color: 'bg-slate-50 text-slate-700 border-slate-200' };
		}
	}

	$effect(() => {
		// Re-fetch when tab changes
		if (activeTab) {
			loadGalleryMedia();
		}
	});

	onMount(() => {
		loadGalleryStats();
	});
</script>

<svelte:head>
	<title>{t('media_image_gallery')} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Top Breadcrumbs -->
	<div class="text-[11px] font-medium text-slate-400 flex items-center gap-1.5 px-1">
		<span>Admin Panel</span>
		<span>/</span>
		<span>Content & Media</span>
		<span>/</span>
		<span class="text-slate-600 font-semibold">Central Image Gallery</span>
	</div>

	<!-- Action Banner Card -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-5 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div class="flex items-center gap-3.5">
			<div class="w-11 h-11 rounded-2xl bg-indigo-50 border border-indigo-100 flex items-center justify-center text-[#5B4DFF] shadow-xs shrink-0">
				<ImageIcon class="w-5 h-5" />
			</div>
			<div>
				<div class="flex items-center gap-2.5 flex-wrap">
					<h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">{t('media_central_image_gallery')}</h1>
					<span class="px-2.5 py-0.5 rounded-full text-xs font-semibold bg-indigo-50 text-[#5B4DFF] border border-indigo-200/70">
						{stats?.total_images ?? mediaList.length} {t('stored_images')}
					</span>
					{#if (stats?.duplicate_count ?? 0) > 0}
						<span class="px-2.5 py-0.5 rounded-full text-xs font-bold bg-amber-50 text-amber-700 border border-amber-300 animate-pulse flex items-center gap-1">
							<AlertTriangle class="w-3.5 h-3.5 text-amber-600" />
							<span>{stats?.duplicate_count} {t('duplicates_detected')}</span>
						</span>
					{/if}
				</div>
				<p class="text-xs text-slate-500 mt-1">
					{t('all_media_uploaded_across_the_platform_is_indexed')}
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2.5 flex-wrap">
			<!-- Sync Media Button -->
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 text-xs font-medium px-3.5 h-10 flex items-center gap-2 shadow-xs"
				onclick={syncWebsiteMedia}
				title={t('sync_images_from_catalog_stores')}
			>
				<Sparkles class="w-4 h-4 text-amber-500" />
				<span>{t('sync_media')}</span>
			</Button>

			<!-- Refresh -->
			<Button
				variant="outline"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 text-xs font-medium px-3.5 h-10 flex items-center gap-2 shadow-xs"
				onclick={() => refreshAll(true)}
				disabled={loading || statsLoading}
			>
				<RefreshCw class="w-4 h-4 text-slate-500 {loading || statsLoading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span>{t('refresh')}</span>
			</Button>

			<!-- Upload Image Primary CTA (100% No-Popup) -->
			<Button
				class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-semibold px-4 h-10 rounded-xl flex items-center gap-1.5 shadow-sm shadow-[#5B4DFF]/25"
				onclick={() => (showUploadDrawer = !showUploadDrawer)}
			>
				{#if showUploadDrawer}
					<X class="w-4 h-4" />
					<span>{t('close_form')}</span>
				{:else}
					<UploadCloud class="w-4 h-4" />
					<span>{t('upload_image')}</span>
				{/if}
			</Button>
		</div>
	</div>

	<!-- 4 Stat Cards in 4-Column Grid -->
	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
		<!-- 1. Total Images -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">{t('total_stored_images')}</span>
					<ImageIcon class="w-4 h-4 text-[#5B4DFF]" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-slate-900">{stats?.total_images ?? mediaList.length}</span>
					<span class="text-[11px] font-medium text-slate-400">{t('central_database')}</span>
				</div>
			</CardContent>
		</Card>

		<!-- 2. Duplicate Images (Highlighted Warning) -->
		<Card class="rounded-2xl border-amber-300 shadow-xs bg-gradient-to-br from-amber-50/40 to-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-bold text-amber-800 flex items-center gap-1">
						<AlertTriangle class="w-3.5 h-3.5 text-amber-600" />
						<span>{t('duplicates_detected')}</span>
					</span>
					<span class="text-[10px] font-bold px-2 py-0.5 rounded-full bg-amber-100 text-amber-800 border border-amber-300">
						{t('sha256_match')}
					</span>
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-amber-600">{stats?.duplicate_count ?? 0}</span>
					<span class="text-[11px] font-semibold text-amber-700">{t('repeated_uploads')}</span>
				</div>
			</CardContent>
		</Card>

		<!-- 3. Total Storage Used -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">{t('total_storage_used')}</span>
					<HardDrive class="w-4 h-4 text-emerald-600" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-emerald-600">{stats?.total_size_formatted || (t('0_b'))}</span>
					<span class="text-[11px] font-medium text-slate-400">{t('optimized_media')}</span>
				</div>
			</CardContent>
		</Card>

		<!-- 4. Catalog Breakdown -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardContent class="p-5 flex flex-col justify-between h-full">
				<div class="flex items-center justify-between">
					<span class="text-xs font-semibold text-slate-500">{t('catalog_sources')}</span>
					<Layers class="w-4 h-4 text-indigo-600" />
				</div>
				<div class="flex items-baseline justify-between mt-3">
					<span class="text-2xl sm:text-3xl font-extrabold text-[#5B4DFF]">
						{stats?.product_count ?? 0} <span class="text-xs font-normal text-slate-400">{t('products')}</span>
					</span>
					<span class="text-[11px] font-medium text-slate-500">
						{stats?.store_count ?? 0} {t('stores_57')} • {stats?.banner_count ?? 0} {t('banners')}
					</span>
				</div>
			</CardContent>
		</Card>
	</div>

	<!-- In-Page Expandable Upload Panel (100% No-Popup) -->
	{#if showUploadDrawer}
		<Card class="rounded-2xl border-slate-200/80 shadow-sm bg-white overflow-hidden transition-all">
			<CardHeader class="p-5 border-b border-slate-100 bg-slate-50/50 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<UploadCloud class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('upload_new_image_smart_duplicate_checker')}</span>
					</CardTitle>
					<p class="text-xs text-slate-500 mt-0.5">
						{t('uploaded_files_are_instantly_verified_via_sha256_h')}
					</p>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="h-8 w-8 rounded-xl text-slate-400 hover:text-slate-600 hover:bg-slate-100"
					onclick={() => (showUploadDrawer = false)}
				>
					<X class="w-4 h-4" />
				</Button>
			</CardHeader>

			<CardContent class="p-5">
				<!-- Upload Mode Selector Tabs -->
				<div class="flex items-center gap-2 mb-4 border-b border-slate-100 pb-3">
					<button
						type="button"
						class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {uploadTab === 'FILE' ? 'bg-[#5B4DFF] text-white shadow-2xs' : 'bg-slate-100 text-slate-600 hover:text-slate-900'}"
						onclick={() => (uploadTab = 'FILE')}
					>
						{t('local_file_upload')}
					</button>
					<button
						type="button"
						class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {uploadTab === 'URL' ? 'bg-[#5B4DFF] text-white shadow-2xs' : 'bg-slate-100 text-slate-600 hover:text-slate-900'}"
						onclick={() => (uploadTab = 'URL')}
					>
						{t('import_from_image_url')}
					</button>
				</div>

				<form onsubmit={handleUploadSubmit} class="space-y-4">
					{#if uploadTab === 'FILE'}
						<!-- Drag & Drop Zone -->
						<div class="border-2 border-dashed border-slate-200 rounded-2xl p-6 text-center hover:border-[#5B4DFF]/60 hover:bg-indigo-50/20 transition-all cursor-pointer relative">
							<input
								id="gallery-file-input"
								type="file"
								accept="image/*"
								class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
								onchange={handleFileSelect}
							/>
							{#if uploadPreviewUrl}
								<div class="flex flex-col items-center">
									<img src={uploadPreviewUrl} alt="Preview" class="h-28 w-28 object-cover rounded-xl shadow-xs border border-slate-200 mb-2" />
									<p class="text-xs font-bold text-slate-800">{uploadFile?.name}</p>
									<p class="text-[11px] text-slate-400">{t('size')}{(uploadFile?.size ? (uploadFile.size / 1024).toFixed(1) : 0)} KB</p>
									<span class="text-[11px] text-[#5B4DFF] font-medium mt-1">{t('click_to_select_a_different_image')}</span>
								</div>
							{:else}
								<div class="flex flex-col items-center py-2">
									<div class="w-12 h-12 rounded-2xl bg-indigo-50 border border-indigo-100 flex items-center justify-center text-[#5B4DFF] mb-2 shadow-2xs">
										<UploadCloud class="w-6 h-6" />
									</div>
									<h4 class="text-xs font-bold text-slate-800">{t('drag_and_drop_image_here_or_browse')}</h4>
									<p class="text-[11px] text-slate-400 mt-1">{t('supported_formats_webp_png_jpg_gif_max_20mb')}</p>
								</div>
							{/if}
						</div>
					{:else}
						<!-- URL Input -->
						<div>
							<label for="image-url-input" class="text-xs font-bold text-slate-700 block mb-1.5">
								{t('direct_image_url') }
							</label>
							<Input
								id="image-url-input"
								bind:value={uploadUrlInput}
								placeholder={t('httpsimagesunsplashcom_or_any_public_image_url')}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>
					{/if}

					<!-- Metadata Inputs -->
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-1">
						<!-- Title -->
						<div>
							<label for="image-title-input" class="text-xs font-bold text-slate-700 block mb-1.5">
								{t('image_title_name')}
							</label>
							<Input
								id="image-title-input"
								bind:value={uploadTitle}
								placeholder={t('eg_special_chicken_biryani')}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<!-- Source Type -->
						<div>
							<label for="image-source-type" class="text-xs font-bold text-slate-700 block mb-1.5">
								{t('source_category') }
							</label>
							<select
								id="image-source-type"
								bind:value={uploadSourceType}
								class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="PRODUCT">{t('product_item')}</option>
								<option value="STORE">{t('admin_col_store')}</option>
								<option value="CATEGORY">{t('category_icon')}</option>
								<option value="BANNER">{t('promotional_banner')}</option>
								<option value="MANUAL_UPLOAD">{t('general_gallery_upload')}</option>
							</select>
						</div>

						<!-- Source Name -->
						<div>
							<label for="image-source-name" class="text-xs font-bold text-slate-700 block mb-1.5">
								{t('reference_name_eg_menu_or_store_name')}
							</label>
							<Input
								id="image-source-name"
								bind:value={uploadSourceName}
								placeholder={t('eg_kacchi_bhai_or_chillox')}
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							/>
						</div>
					</div>

					<div class="flex items-center justify-end gap-2.5 pt-2 border-t border-slate-100">
						<Button
							type="button"
							variant="outline"
							class="rounded-xl border-slate-200 text-slate-600 text-xs h-10 px-4"
							onclick={() => (showUploadDrawer = false)}
						>
							{t('cancel')}
						</Button>
						<Button
							type="submit"
							class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-6 text-xs font-semibold shadow-xs flex items-center gap-2"
							disabled={uploading}
						>
							<UploadCloud class="w-4 h-4 {uploading ? 'animate-spin' : ''}" />
							<span>uploading ? (t('uploading_scanning')) : (t('save_scan_image'))</span>
						</Button>
					</div>
				</form>
			</CardContent>
		</Card>
	{/if}

	<!-- Filter Tabs & Search Bar -->
	<div class="bg-white rounded-2xl border border-slate-200/80 shadow-xs p-2.5 sm:p-3 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
		<!-- Filter Pills -->
		<div class="flex items-center gap-1 overflow-x-auto pb-1 sm:pb-0">
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'ALL' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => (activeTab = 'ALL')}
			>
				{t('all_images')} ({stats?.total_images ?? mediaList.length})
			</button>

			<!-- Duplicate Only Pill (High Visibility) -->
			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-bold transition-all flex items-center gap-1.5 {activeTab === 'DUPLICATES' ? 'bg-amber-100 text-amber-900 border border-amber-300 shadow-2xs' : 'text-amber-700 bg-amber-50/60 hover:bg-amber-100 border border-amber-200/80'}"
				onclick={() => (activeTab = 'DUPLICATES')}
			>
				<AlertTriangle class="w-3.5 h-3.5 text-amber-600" />
				<span>{t('duplicates')} ({stats?.duplicate_count ?? 0})</span>
			</button>

			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'PRODUCT' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => (activeTab = 'PRODUCT')}
			>
				{t('products')} ({stats?.product_count ?? 0})
			</button>

			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'STORE' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => (activeTab = 'STORE')}
			>
				{t('stores_57')} ({stats?.store_count ?? 0})
			</button>

			<button
				class="px-3.5 py-1.5 rounded-xl text-xs font-semibold transition-all {activeTab === 'BANNER' ? 'bg-slate-100 text-slate-900 shadow-2xs font-bold' : 'text-slate-500 hover:text-slate-900'}"
				onclick={() => (activeTab = 'BANNER')}
			>
				{t('banners_other')} ({stats?.banner_count ?? 0})
			</button>
		</div>

		<!-- Search Bar -->
		<div class="relative w-full sm:w-72">
			<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<Input
				bind:value={searchQuery}
				placeholder={t('search_by_image_title_file_name_or_source')}
				class="pl-9 h-9 bg-slate-50/70 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
				oninput={() => loadGalleryMedia()}
			/>
		</div>
	</div>

	<!-- Gallery Grid Section -->
	{#if loading}
		<div class="bg-white rounded-2xl border border-slate-200/80 p-16 text-center">
			<RefreshCw class="w-6 h-6 animate-spin text-[#5B4DFF] mx-auto mb-2" />
			<p class="text-xs font-medium text-slate-500">{t('loading_gallery_media')}</p>
		</div>
	{:else if mediaList.length > 0}
		<div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-5">
			{#each mediaList as item}
				{@const srcBadge = getSourceBadge(item.source_type)}
				<!-- Image Card with Duplicate Highlight -->
				<div
					class="group rounded-2xl bg-white border transition-all duration-200 overflow-hidden flex flex-col justify-between {item.is_duplicate ? 'border-amber-400 ring-2 ring-amber-400/30 shadow-md shadow-amber-500/10 bg-gradient-to-b from-amber-50/20 to-white' : 'border-slate-200/80 hover:border-slate-300 hover:shadow-xs'}"
				>
					<!-- Thumbnail Container -->
					<div class="relative aspect-4/3 bg-slate-100 overflow-hidden cursor-pointer" onclick={() => (selectedImage = item)}>
						<img
							src={item.file_url}
							alt={item.title}
							class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
							loading="lazy"
						/>

						<!-- Duplicate Highlight Ribbon -->
						{#if item.is_duplicate}
							<div class="absolute top-2.5 left-2.5 z-10">
								<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-500 text-white text-[10px] font-bold shadow-md shadow-amber-500/30">
									<AlertTriangle class="w-3 h-3" />
									<span>{t('duplicate')}</span>
								</span>
							</div>
						{/if}

						<!-- Source Badge -->
						<div class="absolute top-2.5 right-2.5 z-10">
							<span class="inline-flex items-center px-2 py-0.5 rounded-lg border text-[10px] font-semibold backdrop-blur-md bg-white/90 shadow-2xs {srcBadge.color}">
								{srcBadge.label}
							</span>
						</div>

						<!-- Hover Quick Preview Overlay -->
						<div class="absolute inset-0 bg-slate-900/40 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-2">
							<Button
								size="icon"
								variant="secondary"
								class="h-8 w-8 rounded-xl bg-white/90 text-slate-800 hover:bg-white shadow-xs"
								onclick={(e) => {
									e.stopPropagation();
									selectedImage = item;
								}}
								title={t('view_details')}
							>
								<Eye class="w-3.5 h-3.5" />
							</Button>

							<Button
								size="icon"
								variant="secondary"
								class="h-8 w-8 rounded-xl bg-white/90 text-slate-800 hover:bg-white shadow-xs"
								onclick={(e) => {
									e.stopPropagation();
									copyImageURL(item);
								}}
								title={t('copy_image_url')}
							>
								{#if copiedID === item.id}
									<Check class="w-3.5 h-3.5 text-emerald-600" />
								{:else}
									<Copy class="w-3.5 h-3.5" />
								{/if}
							</Button>
						</div>
					</div>

					<!-- Content Info -->
					<div class="p-4 flex-1 flex flex-col justify-between space-y-3">
						<div>
							<h3 class="text-xs font-bold text-slate-900 line-clamp-1" title={item.title}>
								{item.title}
							</h3>
							<p class="text-[11px] font-mono text-slate-400 truncate mt-0.5" title={item.file_name}>
								{item.file_name}
							</p>

							<!-- Duplicate Sibling Reference Alert -->
							{#if item.is_duplicate}
								<div class="mt-2 p-1.5 rounded-lg bg-amber-100/70 border border-amber-300 text-[10px] text-amber-900 font-semibold flex items-center gap-1.5">
									<AlertTriangle class="w-3 h-3 text-amber-700 shrink-0" />
									<span>{isBn ? `একই ছবি ২য় বার আপলোড (মূল ছবি #${item.duplicate_of_id})` : `Duplicate upload of original #${item.duplicate_of_id}`}</span>
								</div>
							{/if}
						</div>

						<!-- Meta Stats & Actions Row -->
						<div class="pt-2 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-500">
							<div class="flex items-center gap-2">
								<span class="font-medium text-slate-700">item.file_size_formatted || (t('normal_size'))</span>
								{#if item.dimensions}
									<span>•</span>
									<span>{item.dimensions}</span>
								{/if}
							</div>

							<div class="flex items-center gap-1">
								<button
									class="p-1 rounded-lg text-slate-400 hover:text-[#5B4DFF] hover:bg-slate-50 transition-colors"
									onclick={() => copyImageURL(item)}
									title={t('copy_url')}
								>
									{#if copiedID === item.id}
										<Check class="w-3.5 h-3.5 text-emerald-600" />
									{:else}
										<Copy class="w-3.5 h-3.5" />
									{/if}
								</button>

								<button
									class="p-1 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors"
									onclick={() => openDeleteModal(item)}
									title={t('delete')}
								>
									<Trash2 class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>
					</div>
				</div>
			{/each}
		</div>
	{:else}
		<!-- Empty State -->
		<div class="bg-white rounded-2xl border border-slate-200/80 p-16 text-center space-y-3">
			<div class="w-12 h-12 rounded-full bg-slate-100 flex items-center justify-center text-slate-400 mx-auto">
				<ImageIcon class="w-6 h-6" />
			</div>
			<div>
				<h4 class="text-sm font-bold text-slate-800">{t('no_images_found')}</h4>
				<p class="text-xs text-slate-400 mt-1">
					{#if activeTab === 'DUPLICATES'}
						{t('no_duplicate_images_found_in_gallery_all_uploaded')}
					{:else}
						{t('upload_a_new_image_or_click_sync_media_from_catalo')}
					{/if}
				</p>
			</div>
			<div class="flex items-center justify-center gap-2 pt-2">
				<Button
					variant="outline"
					class="rounded-xl text-xs h-9 px-4 border-slate-200"
					onclick={syncWebsiteMedia}
				>
					<Sparkles class="w-3.5 h-3.5 mr-1 text-amber-500" />
					<span>{t('sync_from_catalog')}</span>
				</Button>
				<Button
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-9 px-4"
					onclick={() => (showUploadDrawer = true)}
				>
					<Plus class="w-3.5 h-3.5 mr-1" />
					<span>{t('upload_image_58')}</span>
				</Button>
			</div>
		</div>
	{/if}

	<!-- In-Page Detailed Image Inspector Drawer (100% No-Popup) -->
	{#if selectedImage}
		<Card class="rounded-2xl border-slate-200/80 shadow-md bg-white overflow-hidden transition-all">
			<CardHeader class="p-5 border-b border-slate-100 bg-slate-50/50 flex flex-row items-center justify-between">
				<div>
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Eye class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('image_details_duplicate_analysis')}</span>
					</CardTitle>
					<p class="text-xs text-slate-400 mt-0.5">{t('file_hash_metadata_and_platform_usage_locations')}</p>
				</div>
				<Button
					variant="ghost"
					size="icon"
					class="h-8 w-8 rounded-xl text-slate-400 hover:text-slate-600"
					onclick={() => (selectedImage = null)}
				>
					<X class="w-4 h-4" />
				</Button>
			</CardHeader>
			<CardContent class="p-6">
				<div class="grid grid-cols-1 md:grid-cols-2 gap-6 items-center">
					<!-- Full Resolution Image View -->
					<div class="rounded-xl overflow-hidden border border-slate-200 bg-slate-50 flex items-center justify-center max-h-80">
						<img
							src={selectedImage.file_url}
							alt={selectedImage.title}
							class="max-h-80 w-auto object-contain"
						/>
					</div>

					<!-- Technical Details -->
					<div class="space-y-4">
						<div>
							<div class="flex items-center gap-2">
								<h2 class="text-base font-bold text-slate-900">{selectedImage.title}</h2>
								{#if selectedImage.is_duplicate}
									<Badge class="bg-amber-100 text-amber-800 border-amber-300 font-bold text-xs">
										{t('duplicate_image')}
									</Badge>
								{:else}
									<Badge class="bg-emerald-100 text-emerald-800 border-emerald-300 text-xs font-semibold">
										{t('original_image')}
									</Badge>
								{/if}
							</div>
							<p class="text-xs font-mono text-slate-400 mt-1">{selectedImage.file_name}</p>
						</div>

						<div class="space-y-2 text-xs divide-y divide-slate-100">
							<div class="flex items-center justify-between py-1.5">
								<span class="text-slate-500">{t('usage_context')}</span>
								<span class="font-semibold text-slate-800">{selectedImage.source_name} ({selectedImage.source_type})</span>
							</div>

							<div class="flex items-center justify-between py-1.5">
								<span class="text-slate-500">{t('file_size')}</span>
								<span class="font-semibold text-slate-800">{selectedImage.file_size_formatted} ({selectedImage.file_size_bytes} {t('bytes')})</span>
							</div>

							<div class="flex items-center justify-between py-1.5">
								<span class="text-slate-500">{t('dimensions')}</span>
								<span class="font-semibold text-slate-800">{selectedImage.dimensions || (t('standard_resolution'))}</span>
							</div>

							<div class="flex items-center justify-between py-1.5">
								<span class="text-slate-500">{t('uploader')}</span>
								<span class="font-semibold text-slate-800">selectedImage.uploaded_by_name || (t('admin_user'))</span>
							</div>

							<div class="flex items-center justify-between py-1.5">
								<span class="text-slate-500">{t('upload_date')}</span>
								<span class="font-semibold text-slate-800">{new Date(selectedImage.created_at).toLocaleString('bn-BD')}</span>
							</div>

							<div class="py-1.5">
								<span class="text-slate-500 block mb-1">{t('sha256_integrity_hash_duplicate_identifier')}</span>
								<code class="block p-2 rounded-lg bg-slate-100 text-[10px] text-slate-700 font-mono break-all border border-slate-200">
									{selectedImage.file_hash}
								</code>
							</div>
						</div>

						<!-- Action Buttons -->
						<div class="flex items-center gap-2 pt-2">
							<Button
								variant="outline"
								class="rounded-xl border-slate-200 text-xs h-9 px-3 flex items-center gap-1.5"
								onclick={() => copyImageURL(selectedImage!)}
							>
								{#if copiedID === selectedImage.id}
									<Check class="w-3.5 h-3.5 text-emerald-600" />
									<span>{t('url_copied')}</span>
								{:else}
									<Copy class="w-3.5 h-3.5" />
									<span>{t('copy_image_url')}</span>
								{/if}
							</Button>

							<a href={selectedImage.file_url} target="_blank" rel="noopener noreferrer">
								<Button variant="outline" class="rounded-xl border-slate-200 text-xs h-9 px-3 flex items-center gap-1.5">
									<ExternalLink class="w-3.5 h-3.5" />
									<span>{t('open_in_new_tab')}</span>
								</Button>
							</a>

							<Button
								variant="outline"
								class="rounded-xl border-rose-200 text-rose-600 hover:bg-rose-50 text-xs h-9 px-3 flex items-center gap-1.5 ml-auto"
								onclick={() => openDeleteModal(selectedImage!)}
							>
								<Trash2 class="w-3.5 h-3.5" />
								<span>{t('delete')}</span>
							</Button>
						</div>
					</div>
				</div>
			</CardContent>
		</Card>
	{/if}

	<!-- Delete Confirmation Modal Popup -->
	{#if deleteModalOpen && itemToDelete}
		<div
			class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/40 backdrop-blur-xs transition-opacity duration-200"
			role="dialog"
			aria-modal="true"
			tabindex="-1"
			onkeydown={(e) => e.key === 'Escape' && closeDeleteModal()}
		>
			<!-- Backdrop Click to Close -->
			<div
				class="fixed inset-0"
				role="button"
				tabindex="0"
				aria-label="Close modal backdrop"
				onclick={closeDeleteModal}
				onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && closeDeleteModal()}
			></div>

			<!-- Modal Card Container -->
			<div
				class="relative w-full max-w-md bg-white rounded-3xl shadow-2xl border border-slate-200/80 p-6 z-10 overflow-hidden transform transition-all animate-in fade-in zoom-in-95 duration-200"
			>
				<!-- Close Button -->
				<button
					type="button"
					class="absolute top-4 right-4 p-2 rounded-xl text-slate-400 hover:text-slate-600 hover:bg-slate-100 transition-colors"
					onclick={closeDeleteModal}
					aria-label="Close modal"
				>
					<X class="w-4 h-4" />
				</button>

				<!-- Header Icon & Title -->
				<div class="flex flex-col items-center text-center">
					<div class="w-14 h-14 rounded-2xl bg-rose-50 border border-rose-100 flex items-center justify-center text-rose-600 mb-3.5 shadow-2xs">
						<Trash2 class="w-7 h-7" />
					</div>

					<h3 class="text-base font-bold text-slate-900">
						{t('confirm_image_deletion')}
					</h3>
					<p class="text-xs text-slate-500 mt-1 max-w-xs leading-relaxed">
						{t('are_you_sure_you_want_to_permanently_delete_this_i')}
					</p>
				</div>

				<!-- Image Card Preview inside Modal -->
				<div class="mt-4 p-3 rounded-2xl bg-slate-50 border border-slate-200/80 flex items-center gap-3">
					<div class="w-14 h-14 rounded-xl overflow-hidden bg-slate-100 border border-slate-200 shrink-0 flex items-center justify-center">
						<img
							src={itemToDelete.file_url}
							alt={itemToDelete.title}
							class="w-full h-full object-cover"
						/>
					</div>
					<div class="min-w-0 flex-1">
						<div class="flex items-center gap-1.5">
							<h4 class="text-xs font-bold text-slate-800 truncate">{itemToDelete.title}</h4>
							{#if itemToDelete.is_duplicate}
								<Badge class="bg-amber-100 text-amber-800 border-amber-300 text-[10px] py-0 px-1.5 font-bold">
									{t('duplicate')}
								</Badge>
							{/if}
						</div>
						<p class="text-[11px] font-mono text-slate-400 truncate mt-0.5">{itemToDelete.file_name}</p>
						<div class="flex items-center gap-2 mt-1 text-[11px] text-slate-500">
							<span>সাইজ: itemToDelete.file_size_formatted || (t('admin_regular_customer'))</span>
							<span>•</span>
							<span>{itemToDelete.source_name}</span>
						</div>
					</div>
				</div>

				{#if !itemToDelete.is_duplicate && itemToDelete.duplicate_count > 0}
					<!-- Warning if deleting an original image that has duplicate copies -->
					<div class="mt-3 p-2.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-800 text-[11px] flex items-start gap-2">
						<AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
						<span>
							<strong>সতর্কতা:</strong> এটি একটি মূল ছবি যার <strong>{itemToDelete.duplicate_count}টি {t('duplicate')} কপি</strong> ক্যাটালগে রয়েছে।
						</span>
					</div>
				{/if}

				<!-- Action Buttons -->
				<div class="mt-6 flex items-center justify-end gap-2.5">
					<Button
						type="button"
						variant="outline"
						class="flex-1 rounded-xl border-slate-200 text-slate-700 hover:bg-slate-100 text-xs font-semibold h-10"
						onclick={closeDeleteModal}
						disabled={deleting}
					>
						{t('cancel')}
					</Button>
					<Button
						type="button"
						class="flex-1 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-semibold h-10 shadow-xs flex items-center justify-center gap-1.5"
						onclick={confirmDeleteMedia}
						disabled={deleting}
					>
						{#if deleting}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
							<span>{t('deleting')}</span>
						{:else}
							<Trash2 class="w-3.5 h-3.5" />
							<span>{t('yes_delete')}</span>
						{/if}
					</Button>
				</div>
			</div>
		</div>
	{/if}
</div>
