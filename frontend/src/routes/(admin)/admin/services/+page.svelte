<script lang="ts">
	import { SERVICE_ICON_KEYS, serviceIcon } from '$lib/data/service-icons';
	import { resolveServiceImage } from '$lib/data/service-images';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Plus, GripVertical, Pencil, Trash2, Eye, EyeOff, Globe, ToggleLeft, ToggleRight,
		Save, X, ArrowUpDown, ChevronDown, ChevronUp, LayoutGrid, Upload, Image as ImageIcon, RotateCcw, ArrowRight
	} from 'lucide-svelte';

	interface ServiceItem {
		id: string;
		slug: string;
		title: string;
		title_bn: string;
		subtitle: string;
		subtitle_bn: string;
		icon: string;
		href: string;
		href_global: string;
		badge: string;
		badge_bn: string;
		accent: string;
		accent_global: string;
		image_url: string;
		sort_order: number;
		is_active: boolean;
		is_global: boolean;
		global_desc: string;
		global_desc_bn: string;
		section: string;
		parent_id?: string | null;
		allowed_countries?: string[];
		allowed_cities?: string[];
	}

	let isBn = $derived(i18n.locale === 'bn');
	let items = $state<ServiceItem[]>([]);
	let loading = $state(true);
	let editingId = $state<string | null>(null);
	let editForm = $state<Partial<ServiceItem>>({});
	let editCountriesCsv = $state('');
	let editCitiesCsv = $state('');
	let showAddForm = $state(false);
	let newForm = $state<Partial<ServiceItem>>({
		slug: '', title: '', title_bn: '', subtitle: '', subtitle_bn: '',
		icon: 'Package', href: '/', href_global: '',
		badge: '', badge_bn: '', accent: '', accent_global: '',
		image_url: '', is_active: true, is_global: false,
		global_desc: '', global_desc_bn: '', section: 'local',
		parent_id: ''
	});
	let newCountriesCsv = $state('');
	let newCitiesCsv = $state('');

	function parseCsv(raw: string, upper = false): string[] {
		return raw
			.split(',')
			.map((s) => (upper ? s.trim().toUpperCase() : s.trim()))
			.filter(Boolean);
	}

	function formatCsv(list?: string[] | null): string {
		return Array.isArray(list) ? list.join(', ') : '';
	}

	function parentTitleOf(parentId?: string | null): string {
		if (!parentId) return '';
		return items.find((i) => i.id === parentId)?.title || '';
	}
	let saving = $state(false);
	let uploadingTarget = $state<'new' | 'edit' | null>(null);
	let dragIdx = $state<number | null>(null);

	async function uploadServiceImage(file: File, target: 'new' | 'edit') {
		if (!file.type.startsWith('image/')) {
			toast.error(t('ui_please_select_an_image_file_jpg_png_webp'));
			return;
		}
		if (file.size > 10 * 1024 * 1024) {
			toast.error(t('ui_image_must_be_under_10_mb'));
			return;
		}
		uploadingTarget = target;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const formRef = target === 'new' ? newForm : editForm;
			fd.append('title', `${formRef.title || formRef.slug || 'service'} card image`);
			fd.append('source_type', 'SERVICE_CARD');
			fd.append('source_name', 'Service Card Image');
			const res = await api.upload<{ file_url?: string; url?: string }>('/admin/gallery/upload', fd);
			const uploadedUrl = res.data?.file_url || res.data?.url || '';
			if (res.success && uploadedUrl) {
				if (target === 'new') {
					newForm.image_url = uploadedUrl;
				} else {
					editForm.image_url = uploadedUrl;
				}
				toast.success(t('ui_image_uploaded_click_save_to_apply'));
			} else {
				toast.error(res.error || (t('upload_failed')));
			}
		} catch {
			toast.error(t('ui_failed_to_upload_image_2'));
		} finally {
			uploadingTarget = null;
		}
	}

	function handleImageFileInput(e: Event, target: 'new' | 'edit') {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (file) void uploadServiceImage(file, target);
		input.value = '';
	}

	function handleImageDrop(e: DragEvent, target: 'new' | 'edit') {
		e.preventDefault();
		const file = e.dataTransfer?.files?.[0];
		if (file) void uploadServiceImage(file, target);
	}

	function handleImagePaste(e: ClipboardEvent, target: 'new' | 'edit') {
		const items = e.clipboardData?.items;
		if (!items) return;
		for (const item of items) {
			if (item.type.startsWith('image/')) {
				const file = item.getAsFile();
				if (file) {
					e.preventDefault();
					void uploadServiceImage(file, target);
					return;
				}
			}
		}
	}

	onMount(loadServices);

	async function loadServices() {
		loading = true;
		try {
			const res = await api.get<ServiceItem[]>('/admin/services');
			if (res.success && Array.isArray(res.data)) {
				items = res.data;
			}
		} catch {
			toast.error(t('ui_failed_to_load_services'));
		} finally {
			loading = false;
		}
	}

	function startEdit(item: ServiceItem) {
		editingId = item.id;
		editForm = { ...item, parent_id: item.parent_id || '' };
		editCountriesCsv = formatCsv(item.allowed_countries);
		editCitiesCsv = formatCsv(item.allowed_cities);
	}

	function cancelEdit() {
		editingId = null;
		editForm = {};
		editCountriesCsv = '';
		editCitiesCsv = '';
	}

	async function saveEdit() {
		if (!editingId) return;
		saving = true;
		try {
			const payload = {
				...editForm,
				parent_id: editForm.parent_id || null,
				allowed_countries: parseCsv(editCountriesCsv, true),
				allowed_cities: parseCsv(editCitiesCsv, false)
			};
			const res = await api.put(`/admin/services/${editingId}`, payload);
			if (res.success) {
				toast.success(t('ui_updated'));
				await loadServices();
				cancelEdit();
			} else {
				toast.error(res.error || 'Update failed');
			}
		} catch {
			toast.error('Server error');
		} finally {
			saving = false;
		}
	}

	async function addService() {
		if (!newForm.slug || !newForm.title) {
			toast.error(t('ui_slug_and_title_are_required'));
			return;
		}
		saving = true;
		try {
			const payload = {
				...newForm,
				parent_id: newForm.parent_id || null,
				allowed_countries: parseCsv(newCountriesCsv, true),
				allowed_cities: parseCsv(newCitiesCsv, false)
			};
			const res = await api.post('/admin/services', payload);
			if (res.success) {
				toast.success(t('ui_service_added'));
				showAddForm = false;
				newForm = {
					slug: '', title: '', title_bn: '', subtitle: '', subtitle_bn: '',
					icon: 'Package', href: '/', href_global: '',
					badge: '', badge_bn: '', accent: '', accent_global: '',
					image_url: '', is_active: true, is_global: false,
					global_desc: '', global_desc_bn: '', section: 'local',
					parent_id: ''
				};
				newCountriesCsv = '';
				newCitiesCsv = '';
				await loadServices();
			} else {
				toast.error(res.error || 'Failed');
			}
		} catch {
			toast.error('Server error');
		} finally {
			saving = false;
		}
	}

	async function deleteService(id: string) {
		if (!confirm(t('ui_delete_this_service'))) return;
		try {
			const res = await api.delete(`/admin/services/${id}`);
			if (res.success) {
				toast.success(t('ui_deleted'));
				await loadServices();
			}
		} catch {
			toast.error('Failed');
		}
	}

	async function toggleField(id: string, field: 'is_active' | 'is_global') {
		try {
			const res = await api.patch(`/admin/services/${id}/toggle?field=${field}`);
			if (res.success) {
				const item = items.find(i => i.id === id);
				if (item) {
					if (field === 'is_active') item.is_active = !item.is_active;
					else item.is_global = !item.is_global;
				}
				toast.success(t('ui_toggled'));
			}
		} catch {
			toast.error('Failed');
		}
	}

	async function moveItem(idx: number, dir: -1 | 1) {
		const newIdx = idx + dir;
		if (newIdx < 0 || newIdx >= items.length) return;
		const temp = items[idx];
		items[idx] = items[newIdx];
		items[newIdx] = temp;
		// Save new order
		const order = items.map(i => i.id);
		await api.put('/admin/services/reorder', { order });
	}

	const inputCls = 'w-full h-9 px-3 rounded-lg border border-slate-200 text-sm bg-white focus:border-[#5B4DFF] focus:outline-none dark:bg-slate-800 dark:border-slate-700 dark:text-white';
	const labelCls = 'text-[11px] font-bold text-slate-500 dark:text-slate-400 block mb-0.5';

	const ICON_OPTIONS = SERVICE_ICON_KEYS;
</script>

<svelte:head>
	<title>{t('ui_services_management')} | Admin</title>
</svelte:head>

<div class="space-y-6">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
		<div>
			<div class="flex items-center gap-2 mb-1">
				<LayoutGrid class="w-5 h-5 text-[#5B4DFF] dark:text-[#00EB79]" />
				<h1 class="text-xl font-black text-slate-900 dark:text-white">
					{t('ui_services_management')}
				</h1>
			</div>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				{t('ui_manage_all_services_shown_on_homepage_navb')}
			</p>
		</div>
		<Button
			size="sm"
			class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
			onclick={() => (showAddForm = !showAddForm)}
		>
			<Plus class="w-3.5 h-3.5 mr-1" />
			{t('ui_add_service')}
		</Button>
	</div>

	<!-- Stats -->
	<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
		<div class="bg-white dark:bg-white/[0.04] rounded-xl border border-slate-200/80 dark:border-white/10 p-4">
			<p class="text-2xl font-black text-slate-900 dark:text-white">{items.length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">{t('ui_total_services')}</p>
		</div>
		<div class="bg-white dark:bg-white/[0.04] rounded-xl border border-slate-200/80 dark:border-white/10 p-4">
			<p class="text-2xl font-black text-emerald-600">{items.filter(i => i.is_active).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">{t('active')}</p>
		</div>
		<div class="bg-white dark:bg-white/[0.04] rounded-xl border border-slate-200/80 dark:border-white/10 p-4">
			<p class="text-2xl font-black text-blue-600">{items.filter(i => i.is_global).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">{t('global_delivery')}</p>
		</div>
		<div class="bg-white dark:bg-white/[0.04] rounded-xl border border-slate-200/80 dark:border-white/10 p-4">
			<p class="text-2xl font-black text-amber-600">{items.filter(i => !i.is_active).length}</p>
			<p class="text-[11px] font-semibold text-slate-500 dark:text-slate-400">{t('inactive')}</p>
		</div>
	</div>

	<!-- Add New Form -->
	{#if showAddForm}
		{@const newPreviewImg = resolveServiceImage(newForm.slug, newForm.image_url)}
		{@const NewIconComp = serviceIcon(newForm.icon || 'Package')}
		<div class="bg-white dark:bg-white/[0.04] rounded-2xl border border-[#5B4DFF]/30 dark:border-[#00EB79]/30 p-5 space-y-4">
			<h2 class="text-sm font-black text-slate-900 dark:text-white">{t('ui_add_new_service')}</h2>
			<div class="grid grid-cols-1 md:grid-cols-3 gap-3">
				<div>
					<label class={labelCls}>Slug *</label>
					<input bind:value={newForm.slug} placeholder="e.g. food" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Title (EN) *</label>
					<input bind:value={newForm.title} placeholder="Food" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Title (BN)</label>
					<input bind:value={newForm.title_bn} placeholder="খাবার" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Subtitle (EN)</label>
					<input bind:value={newForm.subtitle} placeholder="Top restaurants..." class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Subtitle (BN)</label>
					<input bind:value={newForm.subtitle_bn} placeholder="৩০ মিনিটে..." class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Icon</label>
					<select bind:value={newForm.icon} class={inputCls}>
						{#each ICON_OPTIONS as ico}
							<option value={ico}>{ico}</option>
						{/each}
					</select>
				</div>
				<div>
					<label class={labelCls}>Route (href)</label>
					<input bind:value={newForm.href} placeholder="/food" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Global Route</label>
					<input bind:value={newForm.href_global} placeholder="/food?mode=global" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Badge</label>
					<input bind:value={newForm.badge} placeholder="Popular" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>Section</label>
					<select bind:value={newForm.section} class={inputCls}>
						<option value="local">Local Only</option>
						<option value="global">Global Only</option>
						<option value="both">Both</option>
					</select>
				</div>
				<div>
					<label class={labelCls}>{t('ui_parent_service')}</label>
					<select bind:value={newForm.parent_id} class={inputCls}>
						<option value="">{t('ui_none_top_level')}</option>
						{#each items as p (p.id)}
							<option value={p.id}>{p.title} ({p.slug})</option>
						{/each}
					</select>
				</div>
				<div>
					<label class={labelCls}>{t('ui_allowed_countries_comma_separated_2')}</label>
					<input bind:value={newCountriesCsv} placeholder="BD, GB, US (empty = all)" class={inputCls} />
				</div>
				<div>
					<label class={labelCls}>{t('ui_allowed_cities_comma_separated_2')}</label>
					<input bind:value={newCitiesCsv} placeholder="Dhaka, London (empty = all)" class={inputCls} />
				</div>
				<div class="flex items-center gap-4 pt-4">
					<label class="flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
						<input type="checkbox" bind:checked={newForm.is_active} class="accent-[#5B4DFF]" />
						Active
					</label>
					<label class="flex items-center gap-2 text-xs font-bold text-slate-700 dark:text-slate-300 cursor-pointer">
						<input type="checkbox" bind:checked={newForm.is_global} class="accent-blue-600" />
						Global
					</label>
				</div>
			</div>
			<!-- Service Card Image Upload & Live Preview -->
			<div
				class="rounded-xl border border-slate-200/80 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.02] p-4 grid grid-cols-1 lg:grid-cols-3 gap-4 items-center"
				ondragover={(e) => e.preventDefault()}
				ondrop={(e) => handleImageDrop(e, 'new')}
				onpaste={(e) => handleImagePaste(e, 'new')}
			>
				<div class="lg:col-span-2 space-y-2.5">
					<div class="flex items-center justify-between gap-2">
						<label class={labelCls + ' !mb-0 flex items-center gap-1.5'}>
							<ImageIcon class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-[#00EB79]" />
							{t('ui_service_card_image_upload_paste_url')}
						</label>
						{#if newForm.image_url}
							<button
								type="button"
								onclick={() => (newForm.image_url = '')}
								class="inline-flex items-center gap-1 text-[10px] font-bold text-rose-500 hover:text-rose-600 cursor-pointer"
							>
								<RotateCcw class="w-3 h-3" />{t('ui_clear_default')}
							</button>
						{/if}
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<label class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#041811] text-xs font-bold cursor-pointer hover:opacity-90 transition-opacity">
							<Upload class="w-3.5 h-3.5" />
							{uploadingTarget === 'new' ? (t('uploading')) : (t('ui_upload_image'))}
							<input type="file" accept="image/*" class="hidden" disabled={uploadingTarget === 'new'} onchange={(e) => handleImageFileInput(e, 'new')} />
						</label>
						<input
							bind:value={newForm.image_url}
							placeholder="https://... or /images/services/food.jpg"
							class="flex-1 min-w-[200px] px-3 py-2 rounded-lg bg-white dark:bg-white/[0.06] border border-slate-200 dark:border-white/10 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
						/>
					</div>
					<p class="text-[10px] text-slate-500 dark:text-slate-400">
						{t('ui_tip_16_9_landscape_images_work_best_suppor')}
					</p>
				</div>
				<!-- Live Mini Card Preview -->
				<div class="relative overflow-hidden rounded-2xl h-32 p-3.5 flex flex-col justify-between border border-white/15 bg-[#061812] shadow-md">
					{#if newPreviewImg}
						<img src={newPreviewImg} alt="Preview" class="absolute inset-0 w-full h-full object-cover" />
						<div class="absolute inset-0 bg-gradient-to-b from-black/25 via-black/45 to-black/90"></div>
					{/if}
					<div class="relative z-10 flex items-start justify-between">
						<span class="w-8 h-8 rounded-lg bg-black/60 backdrop-blur-md border border-[#00EB79]/35 text-[#00EB79] flex items-center justify-center">
							<NewIconComp class="w-4 h-4" />
						</span>
						{#if newForm.badge}
							<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-black/65 text-[#00EB79] border border-[#00EB79]/35">{newForm.badge}</span>
						{/if}
					</div>
					<div class="relative z-10">
						<div class="flex items-center justify-between gap-1">
							<p class="text-sm font-extrabold text-white truncate">{newForm.title || 'Service Title'}</p>
							<ArrowRight class="w-3.5 h-3.5 text-white/75 shrink-0" />
						</div>
						<p class="text-[10px] text-white/75 truncate">{newForm.subtitle || 'Service subtitle preview'}</p>
					</div>
				</div>
			</div>
			<div class="flex gap-2 pt-2">
				<Button size="sm" class="rounded-lg bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer" disabled={saving || uploadingTarget === 'new'} onclick={addService}>
					<Save class="w-3.5 h-3.5 mr-1" />{saving ? 'Saving...' : (t('p4_save_3'))}
				</Button>
				<Button size="sm" variant="outline" class="rounded-lg text-xs cursor-pointer" onclick={() => (showAddForm = false)}>
					<X class="w-3.5 h-3.5 mr-1" />{t('p4_cancel')}
				</Button>
			</div>
		</div>
	{/if}

	<!-- Services List -->
	{#if loading}
		<div class="py-20 text-center bg-white dark:bg-white/[0.04] rounded-2xl border border-slate-200/80 dark:border-white/10">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{t('loading')}</p>
		</div>
	{:else if items.length === 0}
		<div class="py-20 text-center bg-white dark:bg-white/[0.04] rounded-2xl border border-slate-200/80 dark:border-white/10">
			<LayoutGrid class="w-10 h-10 text-slate-300 dark:text-slate-600 mx-auto mb-3" />
			<p class="text-sm font-bold text-slate-500">{t('ui_no_services_yet')}</p>
		</div>
	{:else}
		<div class="space-y-2">
			{#each items as item, idx (item.id)}
				{#if editingId === item.id}
					{@const editPreviewImg = resolveServiceImage(editForm.slug, editForm.image_url)}
					{@const EditIconComp = serviceIcon(editForm.icon || 'Package')}
					<!-- Inline Edit Form -->
					<div class="bg-white dark:bg-white/[0.04] rounded-xl border-2 border-[#5B4DFF]/40 dark:border-[#00EB79]/40 p-4 space-y-3">
						<div class="grid grid-cols-1 md:grid-cols-4 gap-3">
							<div>
								<label class={labelCls}>Slug</label>
								<input bind:value={editForm.slug} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Title (EN)</label>
								<input bind:value={editForm.title} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Title (BN)</label>
								<input bind:value={editForm.title_bn} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Icon</label>
								<select bind:value={editForm.icon} class={inputCls}>
									{#each ICON_OPTIONS as ico}
										<option value={ico}>{ico}</option>
									{/each}
								</select>
							</div>
							<div>
								<label class={labelCls}>Subtitle (EN)</label>
								<input bind:value={editForm.subtitle} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Subtitle (BN)</label>
								<input bind:value={editForm.subtitle_bn} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Route</label>
								<input bind:value={editForm.href} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Global Route</label>
								<input bind:value={editForm.href_global} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Badge</label>
								<input bind:value={editForm.badge} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Badge (BN)</label>
								<input bind:value={editForm.badge_bn} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Section</label>
								<select bind:value={editForm.section} class={inputCls}>
									<option value="local">Local Only</option>
									<option value="global">Global Only</option>
									<option value="both">Both</option>
								</select>
							</div>
							<div>
								<label class={labelCls}>Global Desc (EN)</label>
								<input bind:value={editForm.global_desc} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Global Desc (BN)</label>
								<input bind:value={editForm.global_desc_bn} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Accent Classes</label>
								<input bind:value={editForm.accent} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>Global Accent</label>
								<input bind:value={editForm.accent_global} class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>{t('ui_parent_service')}</label>
								<select bind:value={editForm.parent_id} class={inputCls}>
									<option value="">{t('ui_none_top_level')}</option>
									{#each items.filter((p) => p.id !== item.id) as p (p.id)}
										<option value={p.id}>{p.title} ({p.slug})</option>
									{/each}
								</select>
							</div>
							<div>
								<label class={labelCls}>{t('ui_allowed_countries')}</label>
								<input bind:value={editCountriesCsv} placeholder="BD, GB (empty = all)" class={inputCls} />
							</div>
							<div>
								<label class={labelCls}>{t('ui_allowed_cities')}</label>
								<input bind:value={editCitiesCsv} placeholder="Dhaka, London (empty = all)" class={inputCls} />
							</div>
							<div class="flex items-center gap-4 pt-4">
								<label class="flex items-center gap-2 text-xs font-bold cursor-pointer">
									<input type="checkbox" bind:checked={editForm.is_active} class="accent-[#5B4DFF]" /> Active
								</label>
								<label class="flex items-center gap-2 text-xs font-bold cursor-pointer">
									<input type="checkbox" bind:checked={editForm.is_global} class="accent-blue-600" /> Global
								</label>
							</div>
						</div>
						<!-- Inline Edit Image Manager & Live Preview -->
						<div
							class="rounded-xl border border-slate-200/80 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.02] p-3.5 grid grid-cols-1 lg:grid-cols-3 gap-4 items-center"
							ondragover={(e) => e.preventDefault()}
							ondrop={(e) => handleImageDrop(e, 'edit')}
							onpaste={(e) => handleImagePaste(e, 'edit')}
						>
							<div class="lg:col-span-2 space-y-2">
								<div class="flex items-center justify-between gap-2">
									<label class={labelCls + ' !mb-0 flex items-center gap-1.5'}>
										<ImageIcon class="w-3.5 h-3.5 text-[#5B4DFF] dark:text-[#00EB79]" />
										{t('ui_card_image_upload_paste_url')}
									</label>
									{#if editForm.image_url}
										<button
											type="button"
											onclick={() => (editForm.image_url = '')}
											class="inline-flex items-center gap-1 text-[10px] font-bold text-rose-500 hover:text-rose-600 cursor-pointer"
										>
											<RotateCcw class="w-3 h-3" />{t('ui_reset_to_default')}
										</button>
									{/if}
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<label class="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg bg-[#5B4DFF] dark:bg-[#00EB79] text-white dark:text-[#041811] text-xs font-bold cursor-pointer hover:opacity-90 transition-opacity">
										<Upload class="w-3.5 h-3.5" />
										{uploadingTarget === 'edit' ? (t('uploading')) : (t('ui_upload_image_2'))}
										<input type="file" accept="image/*" class="hidden" disabled={uploadingTarget === 'edit'} onchange={(e) => handleImageFileInput(e, 'edit')} />
									</label>
									<input
										bind:value={editForm.image_url}
										placeholder="https://... or /images/services/food.jpg (empty = default)"
										class="flex-1 min-w-[200px] px-3 py-2 rounded-lg bg-white dark:bg-white/[0.06] border border-slate-200 dark:border-white/10 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
									/>
								</div>
								<p class="text-[10px] text-slate-500 dark:text-slate-400">
									{editForm.image_url
										? (t('ui_custom_image_set_click_save_to_publish_imm'))
										: (t('ui_using_built_in_default_image_upload_or_pas'))}
								</p>
							</div>
							<div class="relative overflow-hidden rounded-2xl h-32 p-3.5 flex flex-col justify-between border border-white/15 bg-[#061812] shadow-md">
								{#if editPreviewImg}
									<img src={editPreviewImg} alt="Preview" class="absolute inset-0 w-full h-full object-cover" />
									<div class="absolute inset-0 bg-gradient-to-b from-black/25 via-black/45 to-black/90"></div>
								{/if}
								<div class="relative z-10 flex items-start justify-between">
									<span class="w-8 h-8 rounded-lg bg-black/60 backdrop-blur-md border border-[#00EB79]/35 text-[#00EB79] flex items-center justify-center">
										<EditIconComp class="w-4 h-4" />
									</span>
									{#if editForm.badge}
										<span class="px-2 py-0.5 rounded-full text-[9px] font-bold bg-black/65 text-[#00EB79] border border-[#00EB79]/35">{editForm.badge}</span>
									{/if}
								</div>
								<div class="relative z-10">
									<div class="flex items-center justify-between gap-1">
										<p class="text-sm font-extrabold text-white truncate">{editForm.title || 'Service Title'}</p>
										<ArrowRight class="w-3.5 h-3.5 text-white/75 shrink-0" />
									</div>
									<p class="text-[10px] text-white/75 truncate">{editForm.subtitle || ''}</p>
								</div>
							</div>
						</div>
						<div class="flex gap-2">
							<Button size="sm" class="rounded-lg bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer" disabled={saving || uploadingTarget === 'edit'} onclick={saveEdit}>
								<Save class="w-3 h-3 mr-1" />{saving ? '...' : 'Save'}
							</Button>
							<Button size="sm" variant="outline" class="rounded-lg text-xs cursor-pointer" onclick={cancelEdit}>
								<X class="w-3 h-3 mr-1" />Cancel
							</Button>
						</div>
					</div>
				{:else}
					{@const rowImg = resolveServiceImage(item.slug, item.image_url)}
					{@const RowIcon = serviceIcon(item.icon)}
					<!-- Service Row -->
					<div class="group bg-white dark:bg-white/[0.04] rounded-xl border border-slate-200/80 dark:border-white/10 hover:border-[#5B4DFF]/30 dark:hover:border-[#00EB79]/30 p-4 flex items-center gap-4 transition-colors">
						<!-- Drag handle -->
						<div class="flex flex-col gap-0.5">
							<button type="button" onclick={() => moveItem(idx, -1)} disabled={idx === 0}
								class="p-0.5 text-slate-400 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] disabled:opacity-20 cursor-pointer">
								<ChevronUp class="w-3.5 h-3.5" />
							</button>
							<button type="button" onclick={() => moveItem(idx, 1)} disabled={idx === items.length - 1}
								class="p-0.5 text-slate-400 hover:text-[#5B4DFF] dark:hover:text-[#00EB79] disabled:opacity-20 cursor-pointer">
								<ChevronDown class="w-3.5 h-3.5" />
							</button>
						</div>

						<!-- Thumbnail / Icon badge -->
						{#if rowImg}
							<div class="relative w-16 h-11 rounded-xl overflow-hidden border border-slate-200/80 dark:border-white/15 shrink-0 bg-slate-900">
								<img src={rowImg} alt={item.title} loading="lazy" class="w-full h-full object-cover" />
								<div class="absolute inset-0 bg-gradient-to-t from-black/55 to-transparent"></div>
								<span class="absolute bottom-1 left-1 w-5 h-5 rounded-md bg-black/65 text-[#00EB79] flex items-center justify-center">
									<RowIcon class="w-3 h-3" />
								</span>
							</div>
						{:else}
							<div class="w-16 h-11 rounded-xl bg-[#5B4DFF]/10 dark:bg-[#00EB79]/15 flex items-center justify-center shrink-0 text-[#5B4DFF] dark:text-[#00EB79]">
								<RowIcon class="w-5 h-5" />
							</div>
						{/if}

						<!-- Info -->
						<div class="flex-1 min-w-0">
							<div class="flex items-center gap-2 flex-wrap">
								<span class="text-sm font-bold text-slate-900 dark:text-white">{item.title}</span>
								{#if item.title_bn}
									<span class="text-xs text-slate-400 dark:text-slate-500">({item.title_bn})</span>
								{/if}
								<span class="px-1.5 py-0.5 rounded text-[9px] font-bold bg-slate-100 dark:bg-white/10 text-slate-500 dark:text-slate-400">{item.slug}</span>
								{#if item.badge}
									<span class="px-1.5 py-0.5 rounded-full text-[9px] font-bold bg-[#5B4DFF]/10 text-[#5B4DFF] dark:bg-[#00EB79]/15 dark:text-[#00EB79]">{item.badge}</span>
								{/if}
								{#if item.parent_id && parentTitleOf(item.parent_id)}
									<span class="px-1.5 py-0.5 rounded-full text-[9px] font-bold bg-violet-100 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300">↳ {parentTitleOf(item.parent_id)}</span>
								{/if}
								{#if item.allowed_countries && item.allowed_countries.length > 0}
									<span class="px-1.5 py-0.5 rounded-full text-[9px] font-bold bg-sky-100 text-sky-700 dark:bg-sky-900/30 dark:text-sky-300">{item.allowed_countries.join(', ')}</span>
								{/if}
								{#if item.allowed_cities && item.allowed_cities.length > 0}
									<span class="px-1.5 py-0.5 rounded-full text-[9px] font-bold bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300">{item.allowed_cities.join(', ')}</span>
								{/if}
							</div>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{item.subtitle}</p>
						</div>

						<!-- Badges -->
						<div class="hidden sm:flex items-center gap-2">
							{#if item.is_active}
								<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800">
									Active
								</span>
							{:else}
								<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-500 border border-slate-200 dark:border-slate-700">
									Off
								</span>
							{/if}
							{#if item.is_global}
								<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-blue-50 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400 border border-blue-200 dark:border-blue-800">
									<Globe class="w-2.5 h-2.5 inline mr-0.5" />Global
								</span>
							{/if}
							<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-slate-50 text-slate-500 dark:bg-white/5 dark:text-slate-500 border border-slate-200 dark:border-slate-700">
								{item.section}
							</span>
						</div>

						<!-- Actions -->
						<div class="flex items-center gap-1">
							<button type="button" onclick={() => toggleField(item.id, 'is_active')}
								class="p-1.5 rounded-lg text-slate-400 hover:text-emerald-600 hover:bg-emerald-50 dark:hover:bg-emerald-900/20 transition-colors cursor-pointer"
								title={item.is_active ? 'Deactivate' : 'Activate'}>
								{#if item.is_active}
									<Eye class="w-4 h-4" />
								{:else}
									<EyeOff class="w-4 h-4" />
								{/if}
							</button>
							<button type="button" onclick={() => toggleField(item.id, 'is_global')}
								class="p-1.5 rounded-lg text-slate-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 transition-colors cursor-pointer"
								title={item.is_global ? 'Remove Global' : 'Make Global'}>
								<Globe class="w-4 h-4" />
							</button>
							<button type="button" onclick={() => startEdit(item)}
								class="p-1.5 rounded-lg text-slate-400 hover:text-[#5B4DFF] hover:bg-[#5B4DFF]/10 transition-colors cursor-pointer"
								title="Edit">
								<Pencil class="w-4 h-4" />
							</button>
							<button type="button" onclick={() => deleteService(item.id)}
								class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-900/20 transition-colors cursor-pointer"
								title="Delete">
								<Trash2 class="w-4 h-4" />
							</button>
						</div>
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</div>
