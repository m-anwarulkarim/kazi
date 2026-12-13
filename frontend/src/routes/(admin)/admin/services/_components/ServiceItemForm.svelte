<script lang="ts">
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import { Card, CardContent, CardHeader, CardTitle } from '$lib/components/ui/card/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import ServiceIconPicker from '$lib/components/shared/ServiceIconPicker.svelte';
	import { serviceIcon } from '$lib/data/service-icons';
	import { resolveServiceImage } from '$lib/data/service-images';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Upload, Image as ImageIcon, RotateCcw, ArrowRight } from 'lucide-svelte';

	export interface ServiceItem {
		id: string;
		slug: string;
		title: string;
		title_bn?: string;
		subtitle: string;
		subtitle_bn?: string;
		icon: string;
		href: string;
		href_global: string;
		badge: string;
		badge_bn?: string;
		accent: string;
		accent_global: string;
		image_url: string;
		sort_order: number;
		is_active: boolean;
		is_global: boolean;
		global_desc: string;
		global_desc_bn?: string;
		section: string;
		parent_id?: string | null;
		allowed_countries?: string[];
		allowed_cities?: string[];
	}

	let {
		mode = 'create',
		initial = null,
		allServices = [],
		saving = false,
		onsubmit
	}: {
		mode?: 'create' | 'edit';
		initial?: Partial<ServiceItem> | null;
		allServices?: ServiceItem[];
		saving?: boolean;
		onsubmit: (payload: Record<string, unknown>) => void | Promise<void>;
	} = $props();

	let slug = $state('');
	let title = $state('');
	let subtitle = $state('');
	let icon = $state('Package');
	let href = $state('/');
	let href_global = $state('');
	let badge = $state('');
	let accent = $state('');
	let accent_global = $state('');
	let image_url = $state('');
	let sort_order = $state(0);
	let is_active = $state(true);
	let is_global = $state(false);
	let global_desc = $state('');
	let section = $state('local');
	let parent_id = $state('');
	let countries_csv = $state('');
	let cities_csv = $state('');
	let uploading = $state(false);

	$effect(() => {
		if (initial) {
			slug = initial.slug || '';
			title = initial.title || '';
			subtitle = initial.subtitle || '';
			icon = initial.icon || 'Package';
			href = initial.href || '/';
			href_global = initial.href_global || '';
			badge = initial.badge || '';
			accent = initial.accent || '';
			accent_global = initial.accent_global || '';
			image_url = initial.image_url || '';
			sort_order = initial.sort_order ?? 0;
			is_active = initial.is_active ?? true;
			is_global = initial.is_global ?? false;
			global_desc = initial.global_desc || '';
			section = initial.section || 'local';
			parent_id = initial.parent_id || '';
			countries_csv = Array.isArray(initial.allowed_countries)
				? initial.allowed_countries.join(', ')
				: '';
			cities_csv = Array.isArray(initial.allowed_cities)
				? initial.allowed_cities.join(', ')
				: '';
		}
	});

	let parentOptions = $derived(allServices.filter((s) => s.id !== initial?.id));
	let previewImg = $derived(resolveServiceImage(slug, image_url));
	let IconComp = $derived(serviceIcon(icon || 'Package'));

	function parseCsv(raw: string, upper = false): string[] {
		return raw
			.split(',')
			.map((s) => (upper ? s.trim().toUpperCase() : s.trim()))
			.filter(Boolean);
	}

	async function uploadServiceImage(file: File) {
		if (!file.type.startsWith('image/')) {
			toast.error('Please select an image file (JPG, PNG, WebP)');
			return;
		}
		if (file.size > 10 * 1024 * 1024) {
			toast.error('Image must be under 10 MB');
			return;
		}
		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			fd.append('title', `${title || slug || 'service'} card image`);
			fd.append('source_type', 'SERVICE_CARD');
			fd.append('source_name', 'Service Card Image');
			const res = await api.upload<{ file_url?: string; url?: string }>(
				'/admin/gallery/upload',
				fd
			);
			const uploadedUrl = res.data?.file_url || res.data?.url || '';
			if (res.success && uploadedUrl) {
				image_url = uploadedUrl;
				toast.success('Image uploaded. Save changes to apply.');
			} else {
				toast.error(res.error || 'Upload failed');
			}
		} catch {
			toast.error('Failed to upload image');
		} finally {
			uploading = false;
		}
	}

	function handleImageFileInput(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (file) void uploadServiceImage(file);
		input.value = '';
	}

	function handleImageDrop(e: DragEvent) {
		e.preventDefault();
		const file = e.dataTransfer?.files?.[0];
		if (file) void uploadServiceImage(file);
	}

	function handleImagePaste(e: ClipboardEvent) {
		const clipItems = e.clipboardData?.items;
		if (!clipItems) return;
		for (const item of clipItems) {
			if (item.type.startsWith('image/')) {
				const file = item.getAsFile();
				if (file) {
					e.preventDefault();
					void uploadServiceImage(file);
					return;
				}
			}
		}
	}

	async function handleSubmit() {
		if (!slug.trim() || !title.trim()) {
			toast.error('Slug and Title are required');
			return;
		}
		await onsubmit({
			slug: slug.trim(),
			title: title.trim(),
			title_bn: initial?.title_bn ?? '',
			subtitle: subtitle.trim(),
			subtitle_bn: initial?.subtitle_bn ?? '',
			icon,
			href: href.trim() || '/',
			href_global: href_global.trim(),
			badge: badge.trim(),
			badge_bn: initial?.badge_bn ?? '',
			accent: accent.trim(),
			accent_global: accent_global.trim(),
			image_url: image_url.trim(),
			sort_order: Number(sort_order) || 0,
			is_active,
			is_global,
			global_desc: global_desc.trim(),
			global_desc_bn: initial?.global_desc_bn ?? '',
			section,
			parent_id: parent_id || null,
			allowed_countries: parseCsv(countries_csv, true),
			allowed_cities: parseCsv(cities_csv, false)
		});
	}
</script>

<EntityFormLayout
	title={mode === 'edit' ? 'Edit Service' : 'Add Service'}
	subtitle={mode === 'edit'
		? 'Update service card details, routes, artwork, and regional availability'
		: 'Create a new service shown on the homepage, navigation bar, and global storefront'}
	backHref="/admin/services"
	backLabel="Back to Services"
	submitLabel={mode === 'edit' ? 'Save Changes' : 'Create Service'}
	saving={saving || uploading}
	formId="service-item-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Service Details</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="srv-title" class="text-xs font-semibold text-slate-700">Title *</Label>
						<Input
							id="srv-title"
							bind:value={title}
							placeholder="e.g. Food"
							class="rounded-xl"
						/>
					</div>
					<div class="space-y-1.5">
						<Label for="srv-slug" class="text-xs font-semibold text-slate-700">Slug *</Label>
						<Input
							id="srv-slug"
							bind:value={slug}
							placeholder="e.g. food"
							class="rounded-xl font-mono text-xs"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<Label for="srv-subtitle" class="text-xs font-semibold text-slate-700">Subtitle</Label>
					<Input
						id="srv-subtitle"
						bind:value={subtitle}
						placeholder="Top restaurants and meals delivered fast"
						class="rounded-xl"
					/>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="srv-icon" class="text-xs font-semibold text-slate-700 dark:text-slate-300">Icon</Label>
						<ServiceIconPicker id="srv-icon" bind:value={icon} />
					</div>
					<div class="space-y-1.5">
						<Label for="srv-badge" class="text-xs font-semibold text-slate-700">Badge</Label>
						<Input
							id="srv-badge"
							bind:value={badge}
							placeholder="e.g. Popular, New"
							class="rounded-xl"
						/>
					</div>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Routes & Styling</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="srv-href" class="text-xs font-semibold text-slate-700">Route (href)</Label>
						<Input id="srv-href" bind:value={href} placeholder="/food" class="rounded-xl" />
					</div>
					<div class="space-y-1.5">
						<Label for="srv-href-global" class="text-xs font-semibold text-slate-700">
							Global Route
						</Label>
						<Input
							id="srv-href-global"
							bind:value={href_global}
							placeholder="/food?mode=global"
							class="rounded-xl"
						/>
					</div>
				</div>

				<div class="space-y-1.5">
					<Label for="srv-global-desc" class="text-xs font-semibold text-slate-700">
						Global Description
					</Label>
					<Input
						id="srv-global-desc"
						bind:value={global_desc}
						placeholder="Short description shown in global delivery mode"
						class="rounded-xl"
					/>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div class="space-y-1.5">
						<Label for="srv-accent" class="text-xs font-semibold text-slate-700">
							Accent Classes
						</Label>
						<Input
							id="srv-accent"
							bind:value={accent}
							placeholder="Optional Tailwind accent classes"
							class="rounded-xl text-xs"
						/>
					</div>
					<div class="space-y-1.5">
						<Label for="srv-accent-global" class="text-xs font-semibold text-slate-700">
							Global Accent Classes
						</Label>
						<Input
							id="srv-accent-global"
							bind:value={accent_global}
							placeholder="Optional global accent classes"
							class="rounded-xl text-xs"
						/>
					</div>
				</div>
			</CardContent>
		</Card>

		<!-- Card Image Upload & Live Preview -->
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<div class="flex items-center justify-between gap-2">
					<CardTitle class="flex items-center gap-1.5 text-sm font-bold text-slate-900">
						<ImageIcon class="h-4 w-4 text-[#5B4DFF]" />
						Service Card Image
					</CardTitle>
					{#if image_url}
						<button
							type="button"
							onclick={() => (image_url = '')}
							class="inline-flex cursor-pointer items-center gap-1 text-xs font-semibold text-rose-600 hover:text-rose-700"
						>
							<RotateCcw class="h-3.5 w-3.5" />
							Reset to default
						</button>
					{/if}
				</div>
			</CardHeader>
			<CardContent>
				<div
					class="grid grid-cols-1 items-center gap-4 rounded-xl border border-slate-200/80 bg-slate-50/70 p-4 lg:grid-cols-3"
					ondragover={(e) => e.preventDefault()}
					ondrop={handleImageDrop}
					onpaste={handleImagePaste}
				>
					<div class="space-y-2.5 lg:col-span-2">
						<div class="flex flex-wrap items-center gap-2">
							<label
								class="inline-flex cursor-pointer items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-3.5 py-2 text-xs font-bold text-white transition-opacity hover:opacity-90"
							>
								<Upload class="h-3.5 w-3.5" />
								{uploading ? 'Uploading...' : 'Upload Image'}
								<input
									type="file"
									accept="image/*"
									class="hidden"
									disabled={uploading}
									onchange={handleImageFileInput}
								/>
							</label>
							<Input
								bind:value={image_url}
								placeholder="https://... or /images/services/food.jpg (empty = default)"
								class="min-w-[200px] flex-1 rounded-xl bg-white text-xs"
							/>
						</div>
						<p class="text-[11px] text-slate-500">
							16:9 landscape images work best. You can drag & drop or paste an image directly here.
						</p>
					</div>

					<!-- Live Mini Card Preview -->
					<div
						class="relative flex h-32 flex-col justify-between overflow-hidden rounded-2xl border border-white/15 bg-[#061812] p-3.5 shadow-md"
					>
						{#if previewImg}
							<img
								src={previewImg}
								alt="Preview"
								class="absolute inset-0 h-full w-full object-cover"
							/>
							<div
								class="absolute inset-0 bg-gradient-to-b from-black/25 via-black/45 to-black/90"
							></div>
						{/if}
						<div class="relative z-10 flex items-start justify-between">
							<span
								class="flex h-8 w-8 items-center justify-center rounded-lg border border-[#00EB79]/35 bg-black/60 text-[#00EB79] backdrop-blur-md"
							>
								<IconComp class="h-4 w-4" />
							</span>
							{#if badge}
								<span
									class="rounded-full border border-[#00EB79]/35 bg-black/65 px-2 py-0.5 text-[9px] font-bold text-[#00EB79]"
								>
									{badge}
								</span>
							{/if}
						</div>
						<div class="relative z-10">
							<div class="flex items-center justify-between gap-1">
								<p class="truncate text-sm font-extrabold text-white">
									{title || 'Service Title'}
								</p>
								<ArrowRight class="h-3.5 w-3.5 shrink-0 text-white/75" />
							</div>
							<p class="truncate text-[10px] text-white/75">
								{subtitle || 'Service subtitle preview'}
							</p>
						</div>
					</div>
				</div>
			</CardContent>
		</Card>
	{/snippet}

	{#snippet sidebar()}
		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Scope & Status</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div
					class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/60 px-3.5 py-3"
				>
					<div>
						<p class="text-xs font-bold text-slate-800">Active</p>
						<p class="text-[11px] text-slate-500">Show this service to customers</p>
					</div>
					<Switch bind:checked={is_active} aria-label="Active" />
				</div>

				<div
					class="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50/60 px-3.5 py-3"
				>
					<div>
						<p class="text-xs font-bold text-slate-800">Global Delivery</p>
						<p class="text-[11px] text-slate-500">Available for cross-border shipping</p>
					</div>
					<Switch bind:checked={is_global} aria-label="Global Delivery" />
				</div>

				<div class="space-y-1.5">
					<Label for="srv-section" class="text-xs font-semibold text-slate-700 dark:text-slate-300">Section</Label>
					<Select.Root type="single" bind:value={section}>
						<Select.Trigger
							id="srv-section"
							class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-xs font-medium text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
						>
							{section === 'global' ? 'Global Only' : section === 'both' ? 'Both' : 'Local Only'}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="local" label="Local Only">Local Only</Select.Item>
							<Select.Item value="global" label="Global Only">Global Only</Select.Item>
							<Select.Item value="both" label="Both">Both</Select.Item>
						</Select.Content>
					</Select.Root>
				</div>

				<div class="space-y-1.5">
					<Label for="srv-order" class="text-xs font-semibold text-slate-700 dark:text-slate-300">Sort Order</Label>
					<Input id="srv-order" type="number" bind:value={sort_order} class="rounded-xl" />
				</div>

				<div class="space-y-1.5">
					<Label for="srv-parent" class="text-xs font-semibold text-slate-700 dark:text-slate-300">
						Parent Service (Optional)
					</Label>
					<Select.Root
						type="single"
						value={parent_id || '__none__'}
						onValueChange={(v) => {
							parent_id = v === '__none__' ? '' : v;
						}}
					>
						<Select.Trigger
							id="srv-parent"
							class="h-10 w-full rounded-xl border border-slate-200 bg-white px-3 text-xs font-medium text-slate-800 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
						>
							{#if parent_id}
								{@const selectedParent = parentOptions.find((p) => p.id === parent_id)}
								{selectedParent ? `${selectedParent.title} (${selectedParent.slug})` : 'None (Top-level)'}
							{:else}
								None (Top-level)
							{/if}
						</Select.Trigger>
						<Select.Content>
							<Select.Item value="__none__" label="None (Top-level)">None (Top-level)</Select.Item>
							{#each parentOptions as p (p.id)}
								<Select.Item value={p.id} label={`${p.title} (${p.slug})`}>
									{p.title} ({p.slug})
								</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/90 shadow-2xs">
			<CardHeader class="pb-3">
				<CardTitle class="text-sm font-bold text-slate-900">Regional Availability</CardTitle>
			</CardHeader>
			<CardContent class="space-y-4">
				<div class="space-y-1.5">
					<Label for="srv-countries" class="text-xs font-semibold text-slate-700">
						Allowed Countries (Comma-separated)
					</Label>
					<Input
						id="srv-countries"
						bind:value={countries_csv}
						placeholder="BD, GB, US (empty = all)"
						class="rounded-xl"
					/>
				</div>
				<div class="space-y-1.5">
					<Label for="srv-cities" class="text-xs font-semibold text-slate-700">
						Allowed Cities (Comma-separated)
					</Label>
					<Input
						id="srv-cities"
						bind:value={cities_csv}
						placeholder="Dhaka, London (empty = all)"
						class="rounded-xl"
					/>
				</div>
			</CardContent>
		</Card>
	{/snippet}
</EntityFormLayout>
