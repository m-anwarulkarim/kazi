<script lang="ts">
	import {
		FolderPlus,
		Globe,
		Image as ImageIcon,
		Layers,
		Loader2,
		Ruler,
		SlidersHorizontal,
		Tag,
		Upload,
		X
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';

	export type EntityKind = 'filter' | 'unit' | 'unit-group';

	export interface VerticalOption {
		slug: string;
		name: string;
	}

	export interface CatalogFilter {
		id: string;
		slug: string;
		label: string;
		label_bn?: string;
		filter_type: string;
		tag_value: string;
		icon_name: string;
		image_url?: string;
		vertical_slug?: string;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
		sort_order: number;
		is_active: boolean;
	}

	export interface UnitItem {
		id: string;
		group_id: string;
		code: string;
		label: string;
		label_bn?: string;
		sort_order: number;
		is_active: boolean;
	}

	export interface UnitGroup {
		id: string;
		slug: string;
		name: string;
		name_bn?: string;
		vertical_slug?: string;
		sort_order: number;
		is_active: boolean;
		units: UnitItem[];
	}

	export type FilterUnitSubmitPayload =
		| {
				kind: 'filter';
				data: {
					slug: string;
					label: string;
					label_bn: string;
					filter_type: 'dietary' | 'attribute' | 'sort';
					tag_value: string;
					icon_name: string;
					image_url: string;
					vertical_slug: string;
					meta_title: string;
					meta_description: string;
					meta_keywords: string[];
					sort_order: number;
					is_active: boolean;
				};
		  }
		| {
				kind: 'unit';
				data: {
					group_id: string;
					code: string;
					label: string;
					label_bn: string;
					sort_order: number;
					is_active: boolean;
				};
		  }
		| {
				kind: 'unit-group';
				data: {
					name: string;
					name_bn: string;
					vertical_slug: string;
					sort_order: number;
					is_active: boolean;
				};
		  };

	let {
		mode,
		initialKind = 'filter',
		initialFilter = null,
		initialUnit = null,
		initialUnitGroup = null,
		initialGroupId = '',
		unitGroups = [],
		verticals = [],
		defaultSortOrder = 10,
		saving = false,
		onsubmit
	}: {
		mode: 'create' | 'edit';
		initialKind?: EntityKind;
		initialFilter?: CatalogFilter | null;
		initialUnit?: UnitItem | null;
		initialUnitGroup?: UnitGroup | null;
		initialGroupId?: string;
		unitGroups: UnitGroup[];
		verticals?: VerticalOption[];
		defaultSortOrder?: number;
		saving?: boolean;
		onsubmit: (payload: FilterUnitSubmitPayload) => void | Promise<void>;
	} = $props();

	let kind = $state<EntityKind>('filter');

	// Filter fields
	let filterSlug = $state('');
	let filterLabel = $state('');
	let filterType = $state<'dietary' | 'attribute' | 'sort'>('dietary');
	let filterTagValue = $state('');
	let filterIconName = $state('');
	let filterImageUrl = $state('');
	let filterVerticalSlug = $state('');
	let filterMetaTitle = $state('');
	let filterMetaDescription = $state('');
	let filterMetaKeywords = $state<string[]>([]);
	let filterSortOrder = $state(10);
	let filterIsActive = $state(true);
	let uploadingBadge = $state(false);
	let badgeInputEl = $state<HTMLInputElement | null>(null);

	// Unit fields
	let unitGroupId = $state('');
	let unitCode = $state('');
	let unitLabel = $state('');
	let unitSortOrder = $state(10);
	let unitIsActive = $state(true);

	// Unit Group fields
	let groupName = $state('');
	let groupVerticalSlug = $state('');
	let groupSortOrder = $state(10);
	let groupIsActive = $state(true);

	let initializedKey = $state('');
	let fieldErrors = $state<FieldErrors>({});

	function clearFieldError(field: string) {
		if (!fieldErrors[field]) return;
		const next = { ...fieldErrors };
		delete next[field];
		fieldErrors = next;
	}

	$effect(() => {
		const key =
			mode === 'edit'
				? `edit:${initialKind}:${initialFilter?.id ?? initialUnit?.id ?? initialUnitGroup?.id ?? ''}`
				: `create:${initialKind}:${initialGroupId}:${unitGroups.length}`;
		if (initializedKey === key) return;

		kind = initialKind;

		if (mode === 'edit' && initialKind === 'filter' && initialFilter) {
			filterSlug = initialFilter.slug || '';
			filterLabel = resolveLocalized(initialFilter, 'label', 'en') || initialFilter.label || '';
			filterType =
				initialFilter.filter_type === 'attribute' || initialFilter.filter_type === 'sort'
					? initialFilter.filter_type
					: 'dietary';
			filterTagValue = initialFilter.tag_value || '';
			filterIconName = initialFilter.icon_name || '';
			filterImageUrl = initialFilter.image_url || '';
			filterVerticalSlug = initialFilter.vertical_slug || '';
			filterMetaTitle = initialFilter.meta_title || '';
			filterMetaDescription = initialFilter.meta_description || '';
			filterMetaKeywords = Array.isArray(initialFilter.meta_keywords)
				? [...initialFilter.meta_keywords]
				: [];
			filterSortOrder = initialFilter.sort_order ?? 10;
			filterIsActive = initialFilter.is_active ?? true;
			initializedKey = key;
		} else if (mode === 'edit' && initialKind === 'unit' && initialUnit) {
			unitGroupId = initialUnit.group_id || unitGroups[0]?.id || '';
			unitCode = initialUnit.code || '';
			unitLabel = resolveLocalized(initialUnit, 'label', 'en') || initialUnit.label || '';
			unitSortOrder = initialUnit.sort_order ?? 10;
			unitIsActive = initialUnit.is_active ?? true;
			initializedKey = key;
		} else if (mode === 'edit' && initialKind === 'unit-group' && initialUnitGroup) {
			groupName = resolveLocalized(initialUnitGroup, 'name', 'en') || initialUnitGroup.name || '';
			groupVerticalSlug = initialUnitGroup.vertical_slug || '';
			groupSortOrder = initialUnitGroup.sort_order ?? 10;
			groupIsActive = initialUnitGroup.is_active ?? true;
			initializedKey = key;
		} else if (mode === 'create') {
			if (!initializedKey.startsWith('create:')) {
				filterSortOrder = defaultSortOrder;
				unitSortOrder = defaultSortOrder;
				groupSortOrder = defaultSortOrder;
				filterVerticalSlug = '';
				groupVerticalSlug = '';
				filterIsActive = true;
				unitIsActive = true;
				groupIsActive = true;
			}
			if (!unitGroupId) {
				unitGroupId = initialGroupId || unitGroups[0]?.id || '';
			}
			initializedKey = key;
		}
	});

	const pageTitle = $derived(
		mode === 'edit'
			? kind === 'filter'
				? 'Edit Store Filter'
				: kind === 'unit'
					? 'Edit Measurement Unit'
					: 'Edit Unit Group'
			: kind === 'filter'
				? 'Add Store Filter'
				: kind === 'unit'
					? 'Add Measurement Unit'
					: 'Add Unit Group'
	);

	const pageSubtitle = $derived(
		kind === 'filter'
			? 'Configure storefront dietary, attribute, or sort filters.'
			: kind === 'unit'
				? 'Define a product measurement unit inside a unit group.'
				: 'Create or manage a logical group of measurement units (e.g. Weight, Volume, Portion).'
	);

	const submitLabel = $derived(
		mode === 'edit'
			? 'Save Changes'
			: kind === 'filter'
				? 'Create Filter'
				: kind === 'unit'
					? 'Create Unit'
					: 'Create Unit Group'
	);

	async function handleBadgeUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingBadge = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=filters', fd);
			if (res.success && res.data?.url) {
				filterImageUrl = res.data.url;
				toast.success('Filter badge image uploaded.');
			} else {
				toast.error(res.error || res.message || 'Upload failed.');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Upload failed.');
		} finally {
			uploadingBadge = false;
			input.value = '';
		}
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};

		if (kind === 'filter') {
			if (!filterLabel.trim()) {
				nextErrors.filter_label = 'Filter label is required.';
			}
			if (Object.keys(nextErrors).length > 0) {
				fieldErrors = nextErrors;
				toast.error(Object.values(nextErrors)[0]);
				await scrollToFirstError(nextErrors, ['filter_label']);
				return;
			}
			fieldErrors = {};
			try {
				await onsubmit({
					kind: 'filter',
					data: {
						slug: filterSlug.trim(),
						label: filterLabel.trim(),
						label_bn: initialFilter?.label_bn ?? '',
						filter_type: filterType,
						tag_value: filterTagValue.trim(),
						icon_name: filterIconName.trim(),
						image_url: filterImageUrl.trim(),
						vertical_slug: filterVerticalSlug.trim(),
						meta_title: filterMetaTitle.trim(),
						meta_description: filterMetaDescription.trim(),
						meta_keywords: filterMetaKeywords,
						sort_order: Math.max(0, Number(filterSortOrder) || 0),
						is_active: filterIsActive
					}
				});
			} catch (err: any) {
				const clean = sanitizeErrorMessage(err?.message, 'Failed to save filter.');
				const mapped = mapApiErrorToField(clean, {
					filter_label: /label|name|slug|duplicate|already exists/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					await scrollToFirstError(fieldErrors, ['filter_label']);
				}
				toast.error(clean);
			}
			return;
		}

		if (kind === 'unit') {
			if (!unitGroupId) {
				nextErrors.unit_group_id = 'Please select a unit group.';
			}
			if (!unitCode.trim()) {
				nextErrors.unit_code = 'Unit code is required.';
			}
			if (!unitLabel.trim()) {
				nextErrors.unit_label = 'Unit label is required.';
			}
			if (Object.keys(nextErrors).length > 0) {
				fieldErrors = nextErrors;
				toast.error(Object.values(nextErrors)[0]);
				await scrollToFirstError(nextErrors, ['unit_group_id', 'unit_code', 'unit_label']);
				return;
			}
			fieldErrors = {};
			try {
				await onsubmit({
					kind: 'unit',
					data: {
						group_id: unitGroupId,
						code: unitCode.trim(),
						label: unitLabel.trim(),
						label_bn: initialUnit?.label_bn ?? '',
						sort_order: Math.max(0, Number(unitSortOrder) || 0),
						is_active: unitIsActive
					}
				});
			} catch (err: any) {
				const clean = sanitizeErrorMessage(err?.message, 'Failed to save unit.');
				const mapped = mapApiErrorToField(clean, {
					unit_code: /code|duplicate|already exists/i,
					unit_label: /label/i,
					unit_group_id: /group/i
				});
				if (mapped) {
					fieldErrors = { [mapped.field]: mapped.message };
					await scrollToFirstError(fieldErrors, ['unit_group_id', 'unit_code', 'unit_label']);
				}
				toast.error(clean);
			}
			return;
		}

		if (!groupName.trim()) {
			nextErrors.group_name = 'Unit group name is required.';
		}
		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, ['group_name']);
			return;
		}
		fieldErrors = {};
		try {
			await onsubmit({
				kind: 'unit-group',
				data: {
					name: groupName.trim(),
					name_bn: initialUnitGroup?.name_bn ?? '',
					vertical_slug: groupVerticalSlug.trim(),
					sort_order: Math.max(0, Number(groupSortOrder) || 0),
					is_active: groupIsActive
				}
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save unit group.');
			const mapped = mapApiErrorToField(clean, {
				group_name: /name|slug|duplicate|already exists/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, ['group_name']);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={pageTitle}
	subtitle={pageSubtitle}
	backHref="/admin/catalog/filters-units"
	backLabel="Back to Filters & Units"
	{submitLabel}
	{saving}
	formId="filter-unit-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		{#if mode === 'create'}
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-3">
				<span class="block text-xs font-bold text-slate-700">Item Type</span>
				<div class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
					{#each [
						{ key: 'filter' as const, label: 'Store Filter', desc: 'Dietary, attribute, or sort chip', icon: SlidersHorizontal },
						{ key: 'unit' as const, label: 'Measurement Unit', desc: 'e.g. g, kg, ml, pcs', icon: Ruler },
						{ key: 'unit-group' as const, label: 'Unit Group', desc: 'e.g. Weight, Volume', icon: FolderPlus }
					] as option (option.key)}
						{@const Icon = option.icon}
						<button
							type="button"
							onclick={() => {
								kind = option.key;
								fieldErrors = {};
							}}
							class="flex items-start gap-3 rounded-xl border p-3.5 text-left transition-all cursor-pointer {kind === option.key
								? 'border-[#5B4DFF] bg-[#5B4DFF]/5 ring-1 ring-[#5B4DFF]/20'
								: 'border-slate-200 bg-white hover:bg-slate-50'}"
						>
							<div
								class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg {kind === option.key
									? 'bg-[#5B4DFF] text-white'
									: 'bg-slate-100 text-slate-600'}"
							>
								<Icon class="h-4 w-4" />
							</div>
							<div class="min-w-0">
								<p class="text-xs font-black text-slate-900">{option.label}</p>
								<p class="mt-0.5 text-[11px] text-slate-500">{option.desc}</p>
							</div>
						</button>
					{/each}
				</div>
			</section>
		{/if}

		{#if kind === 'filter'}
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
				<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
					<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
						<SlidersHorizontal class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-slate-900">Filter Configuration</h2>
						<p class="text-xs text-slate-500">Shown as interactive filter chips across storefront discovery</p>
					</div>
				</div>

				<div class="space-y-4">
					<div data-field="filter_label">
						<label for="fu-filter-label" class="mb-1.5 block text-xs font-bold text-slate-700">
							Label <span class="text-rose-500">*</span>
						</label>
						<Input
							id="fu-filter-label"
							bind:value={filterLabel}
							oninput={() => clearFieldError('filter_label')}
							placeholder="e.g. Halal, Vegan, Gluten-Free, Top Rated"
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-semibold text-slate-900 {fieldErrorClass(Boolean(fieldErrors.filter_label))}"
							required
						/>
						{#if fieldErrors.filter_label}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.filter_label}</p>
						{/if}
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div>
							<label for="fu-filter-type" class="mb-1.5 block text-xs font-bold text-slate-700">
								Filter Type
							</label>
							<Select.Root type="single" bind:value={filterType}>
								<Select.Trigger
									id="fu-filter-type"
									class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
								>
									{filterType === 'attribute' ? 'Attribute' : filterType === 'sort' ? 'Sort' : 'Dietary'}
								</Select.Trigger>
								<Select.Content>
									<Select.Item value="dietary" label="Dietary">Dietary</Select.Item>
									<Select.Item value="attribute" label="Attribute">Attribute</Select.Item>
									<Select.Item value="sort" label="Sort">Sort</Select.Item>
								</Select.Content>
							</Select.Root>
						</div>

						<div>
							<label for="fu-filter-tag" class="mb-1.5 block text-xs font-bold text-slate-700">
								Tag Value
							</label>
							<Input
								id="fu-filter-tag"
								bind:value={filterTagValue}
								placeholder="e.g. halal, vegan, rating"
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs text-slate-900"
							/>
						</div>
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
						<div>
							<label for="fu-filter-icon" class="mb-1.5 block text-xs font-bold text-slate-700">
								Lucide Icon Name (Optional)
							</label>
							<Input
								id="fu-filter-icon"
								bind:value={filterIconName}
								placeholder="e.g. leaf, flame, star"
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs text-slate-900"
							/>
						</div>

						<div>
							<label for="fu-filter-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
								Sort Order
							</label>
							<Input
								id="fu-filter-sort"
								type="number"
								min="0"
								bind:value={filterSortOrder}
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900"
							/>
						</div>
					</div>

					<!-- Optional Badge / Sign Image Upload -->
					<div class="space-y-2 pt-3 border-t border-slate-100 dark:border-slate-800">
						<div class="flex flex-wrap items-center justify-between gap-2">
							<span class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								Badge / Sign Image (Optional)
							</span>
							<span class="text-[11px] font-medium text-indigo-600 dark:text-indigo-400">
								Recommended: 128 × 128 px (1:1), PNG / SVG / WebP with transparent background
							</span>
						</div>
						<div class="flex flex-wrap items-center gap-3">
							<div class="relative flex h-12 w-12 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-700 dark:bg-slate-800 shrink-0">
								{#if filterImageUrl.trim()}
									<img
										src={mediaUrl(filterImageUrl)}
										alt={filterLabel || 'Filter badge'}
										class="h-full w-full object-contain p-1"
									/>
									<button
										type="button"
										onclick={() => (filterImageUrl = '')}
										class="absolute right-0.5 top-0.5 flex h-4 w-4 items-center justify-center rounded-full bg-slate-900/80 text-white hover:bg-rose-600 cursor-pointer"
										aria-label="Clear badge image"
									>
										<X class="h-2.5 w-2.5" />
									</button>
								{:else}
									<ImageIcon class="h-5 w-5 text-slate-400" />
								{/if}
							</div>
							<div class="flex-1 min-w-[220px] flex flex-wrap items-center gap-2">
								<input
									bind:this={badgeInputEl}
									type="file"
									accept="image/png,image/jpeg,image/webp,image/svg+xml"
									class="hidden"
									onchange={handleBadgeUpload}
								/>
								<button
									type="button"
									disabled={uploadingBadge}
									onclick={() => badgeInputEl?.click()}
									class="inline-flex h-10 items-center gap-1.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-xs font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50"
								>
									{#if uploadingBadge}
										<Loader2 class="h-3.5 w-3.5 animate-spin" />
										<span>Uploading...</span>
									{:else}
										<Upload class="h-3.5 w-3.5" />
										<span>Upload Sign</span>
									{/if}
								</button>
								<Input
									bind:value={filterImageUrl}
									placeholder="Or paste badge image URL (e.g. Halal sign, Veg icon)..."
									class="h-10 flex-1 min-w-[180px] rounded-xl border-slate-200 bg-slate-50/70 text-xs"
								/>
							</div>
						</div>
					</div>
				</div>
			</section>

			<SeoMetadataSection
				bind:slug={filterSlug}
				bind:metaTitle={filterMetaTitle}
				bind:metaDescription={filterMetaDescription}
				bind:metaKeywords={filterMetaKeywords}
				sourceName={filterLabel}
				urlPrefix="/filters/"
				defaultOpen={true}
			/>
		{:else if kind === 'unit'}
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
				<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
					<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600">
						<Ruler class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-slate-900">Unit Configuration</h2>
						<p class="text-xs text-slate-500">Attach a standardized unit to an existing unit group</p>
					</div>
				</div>

				<div class="space-y-4">
					<div data-field="unit_group_id">
						<label for="fu-unit-group" class="mb-1.5 block text-xs font-bold text-slate-700">
							Unit Group <span class="text-rose-500">*</span>
						</label>
						<Select.Root
							type="single"
							value={unitGroupId || '__none__'}
							onValueChange={(v) => {
								unitGroupId = v === '__none__' ? '' : v;
								clearFieldError('unit_group_id');
							}}
						>
							<Select.Trigger
								id="fu-unit-group"
								class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 {fieldErrorClass(Boolean(fieldErrors.unit_group_id))}"
							>
								{unitGroupId
									? unitGroups.find((g) => g.id === unitGroupId)?.name || 'Select Unit Group'
									: unitGroups.length === 0
										? 'No unit groups available'
										: 'Select Unit Group'}
							</Select.Trigger>
							<Select.Content class="max-h-72 overflow-y-auto">
								{#if unitGroups.length === 0}
									<Select.Item value="__none__" label="No unit groups available">No unit groups available</Select.Item>
								{/if}
								{#each unitGroups as g (g.id)}
									<Select.Item value={g.id} label={g.name}>{g.name}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						{#if fieldErrors.unit_group_id}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.unit_group_id}</p>
						{/if}
					</div>

					<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
						<div data-field="unit_code">
							<label for="fu-unit-code" class="mb-1.5 block text-xs font-bold text-slate-700">
								Code <span class="text-rose-500">*</span>
							</label>
							<Input
								id="fu-unit-code"
								bind:value={unitCode}
								oninput={() => clearFieldError('unit_code')}
								placeholder="e.g. g, kg, ml, pcs"
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900 {fieldErrorClass(Boolean(fieldErrors.unit_code))}"
								required
							/>
							{#if fieldErrors.unit_code}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.unit_code}</p>
							{/if}
						</div>

						<div data-field="unit_label">
							<label for="fu-unit-label" class="mb-1.5 block text-xs font-bold text-slate-700">
								Label <span class="text-rose-500">*</span>
							</label>
							<Input
								id="fu-unit-label"
								bind:value={unitLabel}
								oninput={() => clearFieldError('unit_label')}
								placeholder="e.g. Gram, Kilogram, Piece"
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-semibold text-slate-900 {fieldErrorClass(Boolean(fieldErrors.unit_label))}"
								required
							/>
							{#if fieldErrors.unit_label}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.unit_label}</p>
							{/if}
						</div>

						<div>
							<label for="fu-unit-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
								Sort Order
							</label>
							<Input
								id="fu-unit-sort"
								type="number"
								min="0"
								bind:value={unitSortOrder}
								class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900"
							/>
						</div>
					</div>
				</div>
			</section>
		{:else}
			<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
				<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
					<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
						<Layers class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-slate-900">Unit Group Configuration</h2>
						<p class="text-xs text-slate-500">Organize related measurement units for merchant product editors</p>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
					<div class="sm:col-span-2" data-field="group_name">
						<label for="fu-group-name" class="mb-1.5 block text-xs font-bold text-slate-700">
							Group Name <span class="text-rose-500">*</span>
						</label>
						<Input
							id="fu-group-name"
							bind:value={groupName}
							oninput={() => clearFieldError('group_name')}
							placeholder="e.g. Weight, Volume, Meal & Set"
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-semibold text-slate-900 {fieldErrorClass(Boolean(fieldErrors.group_name))}"
							required
						/>
						{#if fieldErrors.group_name}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.group_name}</p>
						{/if}
					</div>

					<div>
						<label for="fu-group-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
							Sort Order
						</label>
						<Input
							id="fu-group-sort"
							type="number"
							min="0"
							bind:value={groupSortOrder}
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900"
						/>
					</div>
				</div>
			</section>
		{/if}
	{/snippet}

	{#snippet sidebar()}
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
				<Tag class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900">Publishing & Guidance</h2>
			</div>

			{#if kind === 'filter'}
				<div>
					<label
						for="fu-filter-vertical"
						class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-slate-700"
					>
						<Globe class="h-3.5 w-3.5 text-slate-400" />
						<span>Vertical Scope</span>
					</label>
					<Select.Root
						type="single"
						value={filterVerticalSlug || '__global__'}
						onValueChange={(v) => {
							filterVerticalSlug = v === '__global__' ? '' : v;
						}}
					>
						<Select.Trigger
							id="fu-filter-vertical"
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
						>
							{filterVerticalSlug
								? verticals.find((v) => v.slug === filterVerticalSlug)?.name || 'All Verticals (Global)'
								: 'All Verticals (Global)'}
						</Select.Trigger>
						<Select.Content class="max-h-72 overflow-y-auto">
							<Select.Item value="__global__" label="All Verticals (Global)">All Verticals (Global)</Select.Item>
							{#each verticals as v (v.slug)}
								<Select.Item value={v.slug} label={v.name}>{v.name}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
					<p class="mt-1 text-[11px] text-slate-500">
						Restrict this filter to a specific vertical or keep it global across all verticals.
					</p>
				</div>

				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Active on Storefront</p>
						<p class="text-[11px] text-slate-500">
							{filterIsActive ? 'Available for customer filtering' : 'Hidden from storefront'}
						</p>
					</div>
					<Switch bind:checked={filterIsActive} />
				</div>
			{:else if kind === 'unit-group'}
				<div>
					<label
						for="fu-group-vertical"
						class="mb-1.5 flex items-center gap-1.5 text-xs font-bold text-slate-700"
					>
						<Globe class="h-3.5 w-3.5 text-slate-400" />
						<span>Vertical Scope</span>
					</label>
					<Select.Root
						type="single"
						value={groupVerticalSlug || '__global__'}
						onValueChange={(v) => {
							groupVerticalSlug = v === '__global__' ? '' : v;
						}}
					>
						<Select.Trigger
							id="fu-group-vertical"
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
						>
							{groupVerticalSlug
								? verticals.find((v) => v.slug === groupVerticalSlug)?.name || 'All Verticals (Global)'
								: 'All Verticals (Global)'}
						</Select.Trigger>
						<Select.Content class="max-h-72 overflow-y-auto">
							<Select.Item value="__global__" label="All Verticals (Global)">All Verticals (Global)</Select.Item>
							{#each verticals as v (v.slug)}
								<Select.Item value={v.slug} label={v.name}>{v.name}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
					<p class="mt-1 text-[11px] text-slate-500">
						Scope this unit group to a single vertical or share it across every vertical.
					</p>
				</div>

				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Active Unit Group</p>
						<p class="text-[11px] text-slate-500">
							{groupIsActive ? 'Available in merchant product editors' : 'Hidden from merchant editors'}
						</p>
					</div>
					<Switch bind:checked={groupIsActive} />
				</div>
			{:else}
				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Active Unit</p>
						<p class="text-[11px] text-slate-500">
							{unitIsActive ? 'Selectable when pricing products' : 'Hidden from product unit pickers'}
						</p>
					</div>
					<Switch bind:checked={unitIsActive} />
				</div>
			{/if}

			<div class="rounded-xl bg-slate-50 p-3.5 text-[11px] text-slate-600 space-y-2">
				{#if kind === 'filter'}
					<p class="font-bold text-slate-800">Tag Value Tip</p>
					<p>
						Use lowercase machine-friendly tag values (such as <code>halal</code>, <code>vegan</code>, or <code>rating</code>) so storefront queries match product attributes consistently.
					</p>
				{:else if kind === 'unit'}
					<p class="font-bold text-slate-800">Unit Code Tip</p>
					<p>
						Keep unit codes short and standardized (<code>g</code>, <code>kg</code>, <code>ml</code>, <code>pcs</code>) so pricing labels remain compact on product cards.
					</p>
				{:else}
					<p class="font-bold text-slate-800">Unit Group Tip</p>
					<p>
						After creating a unit group, add individual units to it so merchants can select them when listing products.
					</p>
				{/if}
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
