<script lang="ts">
	import {
		ChevronDown,
		ChevronUp,
		FolderTree,
		Globe,
		Layers,
		Loader2,
		Lock,
		Plus,
		Search,
		Tag,
		Upload,
		X
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { country } from '$lib/stores/country.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { descendantIds, pathLabels } from '$lib/utils/category-tree';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import {
		type FieldErrors,
		fieldErrorClass,
		mapApiErrorToField,
		sanitizeErrorMessage,
		scrollToFirstError
	} from '$lib/utils/form-errors';
	import type { GlobalCategoryItem } from '../_lib/types';

	export interface AdminServiceOption {
		id: string;
		slug: string;
		name: string;
	}

	export interface AdminVerticalOption {
		id: string;
		slug: string;
		name: string;
		services: AdminServiceOption[];
	}

	export interface GlobalCategorySubmitPayload {
		name: string;
		name_bn: string;
		slug: string;
		description: string;
		description_bn: string;
		icon_url: string;
		cover_url: string;
		color_hex: string;
		is_featured: boolean;
		sort_order: number;
		is_active: boolean;
		parent_id: string | null;
		vertical: string;
		vertical_id: string | null;
		service_id: string | null;
		service_ids: string[];
		allow_merchant_subcategories: boolean;
		is_locked_by_admin: boolean;
		meta_title: string;
		meta_description: string;
		meta_keywords: string[];
		filter_attributes: string[];
		scope: 'global' | 'country';
		country_id: string | null;
	}

	let {
		mode,
		initial = null,
		initialParentId = '',
		allCategories = [],
		verticalsTree = [],
		saving = false,
		onsubmit
	}: {
		mode: 'create' | 'edit';
		initial?: GlobalCategoryItem | null;
		initialParentId?: string;
		allCategories: GlobalCategoryItem[];
		verticalsTree: AdminVerticalOption[];
		saving?: boolean;
		onsubmit: (payload: GlobalCategorySubmitPayload) => void | Promise<void>;
	} = $props();

	function mapVerticalSlugToLegacy(slug: string): string {
		const s = slug.toLowerCase();
		if (s === 'retail' || s.includes('retail') || s.includes('fashion') || s.includes('electronics')) return 'retail';
		if (s.includes('grocery') || s.includes('convenience') || s.includes('mart')) return 'grocery_mart';
		if (s.includes('pharmacy') || s.includes('health')) return 'pharmacy';
		return 'food';
	}

	function slugify(text: string): string {
		return text
			.toLowerCase()
			.trim()
			.replace(/[^a-z0-9\s-]/g, '')
			.replace(/\s+/g, '-')
			.replace(/-+/g, '-')
			.replace(/^-|-$/g, '');
	}

	function findNode(id: string, list: GlobalCategoryItem[] = allCategories): GlobalCategoryItem | undefined {
		for (const n of list) {
			if (n.id === id) return n;
			const hit = findNode(id, n.children ?? []);
			if (hit) return hit;
		}
		return undefined;
	}

	function findAncestorChain(id: string, list: GlobalCategoryItem[] = allCategories, trail: GlobalCategoryItem[] = []): GlobalCategoryItem[] | undefined {
		for (const n of list) {
			const next = [...trail, n];
			if (n.id === id) return next;
			const hit = findAncestorChain(id, n.children ?? [], next);
			if (hit) return hit;
		}
		return undefined;
	}

	function resolveInheritedMeta(nodeId: string): { verticalId: string; serviceId: string; legacyVertical: string } {
		const chain = findAncestorChain(nodeId) ?? [];
		let vId = '';
		let sId = '';
		let leg = '';
		for (let i = chain.length - 1; i >= 0; i--) {
			if (!vId && chain[i].vertical_id) vId = chain[i].vertical_id || '';
			if (!sId && chain[i].service_id) sId = chain[i].service_id || '';
			if (!leg && chain[i].vertical) leg = chain[i].vertical || '';
		}
		return { verticalId: vId, serviceId: sId, legacyVertical: leg };
	}

	function nextOrder(parent?: GlobalCategoryItem): number {
		const siblings = parent ? (parent.children ?? []) : allCategories;
		return siblings.reduce((max, s) => Math.max(max, s.sort_order ?? 0), 0) + 1;
	}

	let name = $state('');
	let slug = $state('');
	let slugManuallyEdited = $state(false);
	let description = $state('');
	let iconUrl = $state('');
	let iconPreviewError = $state(false);
	let parentId = $state('');
	let sortOrder = $state(1);
	let isActive = $state(true);
	let verticalId = $state('');
	let serviceId = $state('');
	let serviceIds = $state<string[]>([]);
	let legacyVertical = $state('food');
	let allowMerchantSubcategories = $state(true);
	let isLockedByAdmin = $state(true);
	let metaTitle = $state('');
	let metaDescription = $state('');
	let metaKeywords = $state<string[]>([]);
	let keywordInput = $state('');
	let filterAttributes = $state<string[]>([]);
	let attrInput = $state('');
	let seoOpen = $state(false);
	let scope = $state<'global' | 'country'>('global');
	let countryId = $state('');
	let uploadingIcon = $state(false);
	let initializedKey = $state('');
	let lastCreateParentKey = $state('');
	let parentSearch = $state('');
	let parentDropdownOpen = $state(false);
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
				? `edit:${initial?.id ?? ''}:${verticalsTree.length}`
				: `create:${initialParentId}:${allCategories.length}:${verticalsTree.length}`;
		if (initializedKey === key) return;

		if (mode === 'edit' && initial) {
			name = resolveLocalized(initial, 'name', 'en') || initial.name || '';
			slug = initial.slug || '';
			slugManuallyEdited = Boolean(initial.slug);
			description = resolveLocalized(initial, 'description', 'en') || initial.description || '';
			iconUrl = initial.icon_url || '';
			iconPreviewError = false;
			parentId = initial.parent_id || '';
			sortOrder = initial.sort_order ?? 0;
			isActive = initial.is_active ?? true;
			verticalId = initial.vertical_id || '';
			serviceId = initial.service_id || '';
			serviceIds = Array.isArray(initial.service_ids) && initial.service_ids.length > 0
				? [...initial.service_ids]
				: initial.service_id
					? [initial.service_id]
					: [];
			legacyVertical = initial.vertical || 'food';
			allowMerchantSubcategories = initial.allow_merchant_subcategories ?? true;
			isLockedByAdmin = initial.is_locked_by_admin ?? true;
			metaTitle = initial.meta_title || '';
			metaDescription = initial.meta_description || '';
			metaKeywords = Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : [];
			filterAttributes = Array.isArray(initial.filter_attributes) ? [...initial.filter_attributes] : [];
			seoOpen = Boolean(metaTitle || metaDescription || metaKeywords.length > 0 || filterAttributes.length > 0);
			if (initial.country_id) {
				scope = 'country';
				countryId = initial.country_id;
			} else {
				scope = 'global';
				countryId = '';
			}
			initializedKey = key;
		} else if (mode === 'create') {
			const parent = initialParentId ? findNode(initialParentId) : undefined;
			const createParentKey = `create:${initialParentId}`;
			if (lastCreateParentKey !== createParentKey) {
				parentId = parent?.id || initialParentId || '';
				sortOrder = nextOrder(parent);
				isActive = true;
				allowMerchantSubcategories = parent?.allow_merchant_subcategories ?? true;
				isLockedByAdmin = parent?.is_locked_by_admin ?? true;
				if (parent) {
					if (parent.country_id) {
						scope = 'country';
						countryId = parent.country_id;
					} else {
						scope = 'global';
						countryId = '';
					}
				} else if (!country.isGlobalView && country.current) {
					scope = 'country';
					countryId = country.current.id;
				} else {
					scope = 'global';
					countryId = '';
				}
				lastCreateParentKey = createParentKey;
			}
			if (parent) {
				const inherited = resolveInheritedMeta(parent.id);
				if (inherited.verticalId) verticalId = inherited.verticalId;
				if (inherited.serviceId) serviceId = inherited.serviceId;
				if (Array.isArray(parent.service_ids) && parent.service_ids.length > 0) {
					serviceIds = [...parent.service_ids];
				} else if (inherited.serviceId) {
					serviceIds = [inherited.serviceId];
				}
				if (inherited.legacyVertical) legacyVertical = inherited.legacyVertical;
			} else if (!verticalId && verticalsTree.length > 0) {
				verticalId = verticalsTree[0].id;
				legacyVertical = mapVerticalSlugToLegacy(verticalsTree[0].slug);
			}
			initializedKey = key;
		}
	});

	const parentOptions = $derived.by(() => {
		const blocked = descendantIds(mode === 'edit' && initial ? findNode(initial.id) : undefined);
		const labels = pathLabels(allCategories, (n) => n.name);
		const out: Array<{ id: string; name: string; label: string; depth: number }> = [];
		const walk = (list: GlobalCategoryItem[], depth = 0) => {
			for (const n of list) {
				if (blocked.has(n.id)) continue;
				out.push({ id: n.id, name: n.name, label: labels.get(n.id) ?? n.name, depth });
				walk(n.children ?? [], depth + 1);
			}
		};
		walk(allCategories, 0);
		return out;
	});

	const filteredParentOptions = $derived.by(() => {
		const q = parentSearch.trim().toLowerCase();
		if (!q) return parentOptions;
		return parentOptions.filter(
			(opt) => opt.name.toLowerCase().includes(q) || opt.label.toLowerCase().includes(q)
		);
	});

	const selectedParentLabel = $derived.by(() => {
		if (!parentId) return 'Root Level (No Parent)';
		return parentOptions.find((o) => o.id === parentId)?.label ?? 'Root Level (No Parent)';
	});

	const parentNode = $derived(parentId ? findNode(parentId) : undefined);
	const parentInherited = $derived(parentId ? resolveInheritedMeta(parentId) : null);
	const effectiveVerticalId = $derived(parentInherited?.verticalId || verticalId);
	const selectedVerticalObj = $derived(
		verticalsTree.find((v) => v.id === effectiveVerticalId) ?? null
	);
	const availableServices = $derived(selectedVerticalObj?.services ?? []);
	const effectiveServiceId = $derived(parentNode?.service_id || serviceId);
	const effectiveLegacyVertical = $derived(
		parentNode?.vertical ||
			(selectedVerticalObj ? mapVerticalSlugToLegacy(selectedVerticalObj.slug) : legacyVertical)
	);

	function handleNameInput() {
		clearFieldError('name');
		if (!slugManuallyEdited) {
			slug = slugify(name);
			clearFieldError('slug');
		}
	}

	function handleSlugInput() {
		slugManuallyEdited = true;
		clearFieldError('slug');
	}

	function handleVerticalValueChange(nextId: string) {
		verticalId = nextId;
		serviceId = '';
		serviceIds = [];
		const found = verticalsTree.find((v) => v.id === nextId);
		if (found) {
			legacyVertical = mapVerticalSlugToLegacy(found.slug);
		}
	}

	function toggleServiceId(id: string) {
		if (parentId) return;
		if (serviceIds.includes(id)) {
			serviceIds = serviceIds.filter((s) => s !== id);
		} else {
			serviceIds = [...serviceIds, id];
		}
		serviceId = serviceIds[0] || '';
	}

	function addKeyword() {
		const parts = keywordInput
			.split(',')
			.map((s) => s.trim())
			.filter(Boolean);
		if (parts.length === 0) return;
		const existing = new Set(metaKeywords.map((k) => k.toLowerCase()));
		const next = [...metaKeywords];
		for (const p of parts) {
			if (!existing.has(p.toLowerCase())) {
				existing.add(p.toLowerCase());
				next.push(p);
			}
		}
		metaKeywords = next;
		keywordInput = '';
	}

	function removeKeyword(kw: string) {
		metaKeywords = metaKeywords.filter((k) => k !== kw);
	}

	function addFilterAttr(raw?: string) {
		const val = (raw ?? attrInput).trim();
		if (!val) return;
		if (!filterAttributes.some((a) => a.toLowerCase() === val.toLowerCase())) {
			filterAttributes = [...filterAttributes, val];
		}
		if (!raw) attrInput = '';
	}

	function removeFilterAttr(attr: string) {
		filterAttributes = filterAttributes.filter((a) => a !== attr);
	}

	function handleScopeValueChange(nextScope: 'global' | 'country') {
		scope = nextScope;
		clearFieldError('country_id');
		if (nextScope === 'global') {
			countryId = '';
		} else if (!countryId && country.current) {
			countryId = country.current.id;
		}
	}

	async function handleIconUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingIcon = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=categories', fd);
			if (res.success && res.data?.url) {
				iconUrl = res.data.url;
				iconPreviewError = false;
				toast.success('Icon uploaded');
			} else {
				toast.error(sanitizeErrorMessage(res.error || res.message, 'Failed to upload icon.'));
			}
		} catch (err: any) {
			toast.error(sanitizeErrorMessage(err?.message, 'Failed to upload icon.'));
		} finally {
			uploadingIcon = false;
			input.value = '';
		}
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		const trimmedName = name.trim();
		if (trimmedName.length < 2) {
			nextErrors.name = 'Category name must be at least 2 characters.';
		}
		if (scope === 'country' && !countryId) {
			nextErrors.country_id = 'Select a country or switch Country Scope to Global.';
		}

		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, ['name', 'slug', 'country_id']);
			return;
		}

		fieldErrors = {};
		try {
			await onsubmit({
				name: trimmedName,
				name_bn: initial?.name_bn ?? '',
				slug: slug.trim() || slugify(trimmedName),
				description: description.trim(),
				description_bn: initial?.description_bn ?? '',
				icon_url: iconUrl.trim(),
				cover_url: initial?.cover_url ?? '',
				color_hex: initial?.color_hex ?? '',
				is_featured: initial?.is_featured ?? false,
				sort_order: Math.max(0, Number(sortOrder) || 0),
				is_active: isActive,
				parent_id: parentId || null,
				vertical: effectiveLegacyVertical,
				vertical_id: effectiveVerticalId || null,
				service_id: (serviceIds[0] || effectiveServiceId) || null,
				service_ids: serviceIds,
				allow_merchant_subcategories: allowMerchantSubcategories,
				is_locked_by_admin: isLockedByAdmin,
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords,
				filter_attributes: filterAttributes,
				scope,
				country_id: scope === 'country' ? countryId : null
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save category.');
			const mapped = mapApiErrorToField(clean, {
				slug: /slug|already exists|duplicate/i,
				name: /name/i,
				country_id: /country/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, ['name', 'slug', 'country_id']);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Create Master Category' : 'Edit Master Category'}
	subtitle={mode === 'create'
		? 'Add a platform-level master category that auto-syncs across matching stores.'
		: 'Update master category details, hierarchy, scope, and merchant governance rules.'}
	backHref="/admin/catalog/categories"
	backLabel="Back to Categories"
	submitLabel={mode === 'create' ? 'Create Category' : 'Save Changes'}
	{saving}
	formId="global-category-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Core Details -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF]">
					<FolderTree class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Category Details</h2>
					<p class="text-xs text-slate-500">Primary identity shown on homepage and storefront discovery</p>
				</div>
			</div>

			<div class="space-y-4">
				<div data-field="name">
					<div class="mb-1.5 flex flex-wrap items-center justify-between gap-2">
						<label for="gc-name" class="text-xs font-bold text-slate-700">
							Name <span class="text-rose-500">*</span>
						</label>
						<AiCatalogAssistButton
							entityType="category"
							currentTitle={name}
							currentDescription={description}
							imageUrl={iconUrl}
							serviceSlug={selectedVerticalObj?.slug || ''}
							countryCode={country.code}
							onApply={(res) => {
								name = res.title;
								description = res.description;
								handleNameInput();
							}}
						/>
					</div>
					<Input
						id="gc-name"
						bind:value={name}
						oninput={handleNameInput}
						placeholder="e.g. Biryani, Fresh Produce, Pharmacy"
						class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-semibold text-slate-900 focus-visible:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.name))}"
						required
					/>
					{#if fieldErrors.name}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
					{/if}
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
					<div class="sm:col-span-2" data-field="slug">
						<label for="gc-slug" class="mb-1.5 block text-xs font-bold text-slate-700">
							URL Slug
						</label>
						<Input
							id="gc-slug"
							bind:value={slug}
							oninput={handleSlugInput}
							placeholder="e.g. fresh-produce"
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-semibold text-slate-900 focus-visible:ring-[#5B4DFF] {fieldErrorClass(Boolean(fieldErrors.slug))}"
						/>
						{#if fieldErrors.slug}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.slug}</p>
						{:else}
							<p class="mt-1 text-[11px] text-slate-400">
								Auto-generated from name; edit if you need a custom slug.
							</p>
						{/if}
					</div>

					<div>
						<label for="gc-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
							Sort Order
						</label>
						<Input
							id="gc-sort"
							type="number"
							min="0"
							bind:value={sortOrder}
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900 focus-visible:ring-[#5B4DFF]"
						/>
						<p class="mt-1 text-[11px] text-slate-400">Lower numbers appear first.</p>
					</div>
				</div>

				<div>
					<label for="gc-desc" class="mb-1.5 block text-xs font-bold text-slate-700">
						Description
					</label>
					<textarea
						id="gc-desc"
						rows="3"
						bind:value={description}
						placeholder="Short description of this master category..."
						class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2.5 text-xs font-medium text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
				</div>
			</div>
		</section>

		<!-- Hierarchy & Auto-Sync Scope -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600">
					<Layers class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900">Hierarchy & Auto-Sync Target</h2>
					<p class="text-xs text-slate-500">Control nesting, vertical/service targeting, and country availability</p>
				</div>
			</div>

			<div class="space-y-4">
				<div class="relative">
					<label for="gc-parent-search" class="mb-1.5 block text-xs font-bold text-slate-700">
						Parent Master Category
					</label>
					<button
						type="button"
						onclick={() => (parentDropdownOpen = !parentDropdownOpen)}
						class="flex h-10 w-full items-center justify-between gap-2 rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-left text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 cursor-pointer"
					>
						<span class="truncate">{selectedParentLabel}</span>
						<span class="text-[10px] font-bold text-slate-400 shrink-0">
							{parentDropdownOpen ? 'Close' : 'Choose'}
						</span>
					</button>

					{#if parentDropdownOpen}
						<div class="mt-1.5 rounded-xl border border-slate-200 bg-white shadow-lg overflow-hidden">
							<div class="p-2 border-b border-slate-100 bg-slate-50/70">
								<input
									id="gc-parent-search"
									type="text"
									bind:value={parentSearch}
									placeholder="Search parent category (any level)..."
									class="h-8 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-xs text-slate-900 outline-none focus:border-[#5B4DFF]"
								/>
							</div>
							<div class="max-h-60 overflow-y-auto divide-y divide-slate-100">
								<button
									type="button"
									onclick={() => {
										parentId = '';
										parentDropdownOpen = false;
										parentSearch = '';
									}}
									class="flex w-full items-center justify-between px-3 py-2 text-left text-xs font-bold transition-colors cursor-pointer {!parentId
										? 'bg-indigo-50 text-[#5B4DFF]'
										: 'text-slate-700 hover:bg-slate-50'}"
								>
									<span>Root Level (No Parent)</span>
									<span class="text-[10px] font-semibold text-slate-400">Level 1</span>
								</button>
								{#each filteredParentOptions as opt (opt.id)}
									<button
										type="button"
										onclick={() => {
											parentId = opt.id;
											parentDropdownOpen = false;
											parentSearch = '';
										}}
										class="flex w-full flex-col gap-0.5 px-3 py-2 text-left transition-colors cursor-pointer {parentId === opt.id
											? 'bg-indigo-50 text-[#5B4DFF]'
											: 'text-slate-700 hover:bg-slate-50'}"
									>
										<div class="flex items-center justify-between gap-2">
											<span class="text-xs font-semibold truncate">
												{'— '.repeat(opt.depth)}{opt.name}
											</span>
											<span class="text-[10px] font-mono text-slate-400 shrink-0">L{opt.depth + 1}</span>
										</div>
										{#if opt.depth > 0}
											<span class="text-[10px] text-slate-400 truncate">{opt.label}</span>
										{/if}
									</button>
								{:else}
									<div class="px-3 py-4 text-center text-xs text-slate-400">
										No matching categories found.
									</div>
								{/each}
							</div>
						</div>
					{/if}
					<p class="mt-1 text-[11px] text-slate-400">
						Leave at Root Level for a top-level category, or pick any parent/sub-category to nest arbitrarily deep.
					</p>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label for="gc-vertical" class="mb-1.5 block text-xs font-bold text-slate-700">
							Vertical (Auto-Sync Target)
						</label>
						<Select.Root
							type="single"
							value={effectiveVerticalId || '__none__'}
							disabled={Boolean(parentId)}
							onValueChange={(v) => handleVerticalValueChange(v === '__none__' ? '' : v)}
						>
							<Select.Trigger
								id="gc-vertical"
								class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
							>
								{effectiveVerticalId
									? verticalsTree.find((v) => v.id === effectiveVerticalId)?.name || 'Select Vertical'
									: 'Select Vertical'}
							</Select.Trigger>
							<Select.Content class="max-h-72 overflow-y-auto">
								<Select.Item value="__none__" label="Select Vertical">Select Vertical</Select.Item>
								{#each verticalsTree as v (v.id)}
									<Select.Item value={v.id} label={v.name}>{v.name}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
						{#if parentId}
							<p class="mt-1 text-[11px] text-slate-400">
								Sub-categories inherit their parent category's vertical.
							</p>
						{/if}
					</div>

					<div>
						<span class="mb-1.5 block text-xs font-bold text-slate-700">
							Specific Services (Optional Multi-Select)
						</span>
						{#if availableServices.length === 0}
							<div class="flex h-10 items-center rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs text-slate-400">
								Select a vertical to target specific services
							</div>
						{:else}
							<div class="flex flex-wrap gap-1.5 rounded-xl border border-slate-200 bg-slate-50/60 p-2.5">
								<button
									type="button"
									disabled={Boolean(parentId)}
									onclick={() => {
										serviceIds = [];
										serviceId = '';
									}}
									class="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer disabled:opacity-60 {serviceIds.length === 0
										? 'border-[#5B4DFF] bg-[#5B4DFF] text-white'
										: 'border-slate-200 bg-white text-slate-600 hover:border-slate-300'}"
								>
									All Services
								</button>
								{#each availableServices as s (s.id)}
									{@const active = serviceIds.includes(s.id)}
									<button
										type="button"
										disabled={Boolean(parentId)}
										onclick={() => toggleServiceId(s.id)}
										class="inline-flex items-center gap-1 rounded-lg border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer disabled:opacity-60 {active
											? 'border-[#5B4DFF] bg-indigo-50 text-[#5B4DFF]'
											: 'border-slate-200 bg-white text-slate-600 hover:border-slate-300'}"
									>
										{s.name}
									</button>
								{/each}
							</div>
						{/if}
						<p class="mt-1 text-[11px] text-slate-400">
							Select one or more services (e.g. Convenience Store + Pound Store), or leave on All Services.
						</p>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label for="gc-scope" class="mb-1.5 block text-xs font-bold text-slate-700">
							Country Scope
						</label>
						<Select.Root
							type="single"
							value={scope}
							onValueChange={(v) => handleScopeValueChange((v === 'country' ? 'country' : 'global'))}
						>
							<Select.Trigger
								id="gc-scope"
								class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
							>
								{scope === 'country' ? 'Specific Country' : 'All Countries (Global)'}
							</Select.Trigger>
							<Select.Content>
								<Select.Item value="global" label="All Countries (Global)">All Countries (Global)</Select.Item>
								<Select.Item value="country" label="Specific Country">Specific Country</Select.Item>
							</Select.Content>
						</Select.Root>
						<p class="mt-1 text-[11px] text-slate-400">
							Global categories sync to matching stores in every country.
						</p>
					</div>

					{#if scope === 'country'}
						<div data-field="country_id">
							<label for="gc-country" class="mb-1.5 block text-xs font-bold text-slate-700">
								Country <span class="text-rose-500">*</span>
							</label>
							<Select.Root
								type="single"
								value={countryId || '__none__'}
								onValueChange={(v) => {
									countryId = v === '__none__' ? '' : v;
									clearFieldError('country_id');
								}}
							>
								<Select.Trigger
									id="gc-country"
									class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100 {fieldErrorClass(Boolean(fieldErrors.country_id))}"
								>
									{#if countryId}
										{@const selC = country.countries.find((c) => c.id === countryId)}
										{selC ? `${selC.name} (${selC.code})` : 'Select a country'}
									{:else}
										Select a country
									{/if}
								</Select.Trigger>
								<Select.Content class="max-h-72 overflow-y-auto">
									<Select.Item value="__none__" label="Select a country">Select a country</Select.Item>
									{#each country.countries as c (c.id)}
										<Select.Item value={c.id} label={`${c.name} (${c.code})`}>
											{c.name} ({c.code})
										</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
							{#if fieldErrors.country_id}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.country_id}</p>
							{/if}
						</div>
					{/if}
				</div>
			</div>
		</section>

		<!-- Collapsible SEO Meta & Filter Attributes -->
		<section class="rounded-2xl border border-slate-200/90 bg-white shadow-2xs overflow-hidden">
			<button
				type="button"
				onclick={() => (seoOpen = !seoOpen)}
				class="flex w-full items-center justify-between gap-3 px-5 py-4 text-left hover:bg-slate-50/70 transition-colors cursor-pointer"
			>
				<div class="flex items-center gap-2.5">
					<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600">
						<Search class="h-4 w-4" />
					</div>
					<div>
						<h2 class="text-sm font-black text-slate-900">SEO Meta &amp; Filter Attributes</h2>
						<p class="text-xs text-slate-500">Optional search metadata and storefront filter chips (Size, Color, Brand, Weight)</p>
					</div>
				</div>
				{#if seoOpen}
					<ChevronUp class="h-4 w-4 text-slate-400 shrink-0" />
				{:else}
					<ChevronDown class="h-4 w-4 text-slate-400 shrink-0" />
				{/if}
			</button>

			{#if seoOpen}
				<div class="border-t border-slate-100 p-5 space-y-4">
					<div>
						<label for="gc-meta-title" class="mb-1.5 block text-xs font-bold text-slate-700">
							Meta Title
						</label>
						<Input
							id="gc-meta-title"
							bind:value={metaTitle}
							maxlength={160}
							placeholder="e.g. Fresh Groceries & Daily Essentials Delivered Fast | KAZI"
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-medium text-slate-900"
						/>
						<p class="mt-1 text-[11px] text-slate-400">{metaTitle.length}/160 characters</p>
					</div>

					<div>
						<label for="gc-meta-desc" class="mb-1.5 block text-xs font-bold text-slate-700">
							Meta Description
						</label>
						<textarea
							id="gc-meta-desc"
							rows="2"
							bind:value={metaDescription}
							placeholder="Concise search engine summary for this category page..."
							class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-xs font-medium text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
						></textarea>
					</div>

					<div>
						<label for="gc-meta-kw" class="mb-1.5 block text-xs font-bold text-slate-700">
							SEO Keywords
						</label>
						<div class="flex gap-2">
							<Input
								id="gc-meta-kw"
								bind:value={keywordInput}
								onkeydown={(e: KeyboardEvent) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addKeyword();
									}
								}}
								placeholder="Type keyword(s) separated by commas and press Enter"
								class="h-9 flex-1 rounded-xl border-slate-200 bg-slate-50/70 text-xs"
							/>
							<button
								type="button"
								onclick={addKeyword}
								class="inline-flex h-9 items-center gap-1 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-700 hover:bg-slate-50 cursor-pointer"
							>
								<Plus class="h-3.5 w-3.5" /> Add
							</button>
						</div>
						{#if metaKeywords.length > 0}
							<div class="mt-2 flex flex-wrap gap-1.5">
								{#each metaKeywords as kw (kw)}
									<span class="inline-flex items-center gap-1 rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-700">
										{kw}
										<button type="button" onclick={() => removeKeyword(kw)} class="text-slate-400 hover:text-rose-600 cursor-pointer" aria-label="Remove {kw}">
											<X class="h-3 w-3" />
										</button>
									</span>
								{/each}
							</div>
						{/if}
					</div>

					<div>
						<label for="gc-filter-attr" class="mb-1.5 block text-xs font-bold text-slate-700">
							Storefront Filter Attributes
						</label>
						<div class="flex gap-2">
							<Input
								id="gc-filter-attr"
								bind:value={attrInput}
								onkeydown={(e: KeyboardEvent) => {
									if (e.key === 'Enter') {
										e.preventDefault();
										addFilterAttr();
									}
								}}
								placeholder="e.g. Size, Color, Weight, Pack Size, Dietary"
								class="h-9 flex-1 rounded-xl border-slate-200 bg-slate-50/70 text-xs"
							/>
							<button
								type="button"
								onclick={() => addFilterAttr()}
								class="inline-flex h-9 items-center gap-1 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-700 hover:bg-slate-50 cursor-pointer"
							>
								<Plus class="h-3.5 w-3.5" /> Add
							</button>
						</div>
						<div class="mt-2 flex flex-wrap items-center gap-1.5">
							{#each ['Size', 'Color', 'Brand', 'Weight', 'Pack Size', 'Material'] as preset}
								{#if !filterAttributes.some((a) => a.toLowerCase() === preset.toLowerCase())}
									<button
										type="button"
										onclick={() => addFilterAttr(preset)}
										class="rounded-lg border border-dashed border-slate-300 px-2 py-0.5 text-[10px] font-bold text-slate-500 hover:border-[#5B4DFF] hover:text-[#5B4DFF] cursor-pointer"
									>
										+ {preset}
									</button>
								{/if}
							{/each}
						</div>
						{#if filterAttributes.length > 0}
							<div class="mt-2 flex flex-wrap gap-1.5">
								{#each filterAttributes as attr (attr)}
									<span class="inline-flex items-center gap-1 rounded-full bg-indigo-50 border border-indigo-200 px-2.5 py-1 text-[11px] font-bold text-[#5B4DFF]">
										{attr}
										<button type="button" onclick={() => removeFilterAttr(attr)} class="text-indigo-400 hover:text-rose-600 cursor-pointer" aria-label="Remove {attr}">
											<X class="h-3 w-3" />
										</button>
									</span>
								{/each}
							</div>
						{/if}
					</div>
				</div>
			{/if}
		</section>
	{/snippet}

	{#snippet sidebar()}
		<!-- Icon / Image Upload -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
				<Tag class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900">Category Icon</h2>
			</div>

			<div class="flex items-center gap-3">
				<div class="flex h-16 w-16 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-slate-200 bg-slate-50 text-slate-400">
					{#if iconUrl.trim() && !iconPreviewError}
						<img
							src={mediaUrl(iconUrl.trim())}
							alt="Category icon preview"
							class="h-full w-full object-cover"
							onerror={() => (iconPreviewError = true)}
						/>
					{:else}
						<FolderTree class="h-6 w-6" />
					{/if}
				</div>
				<div class="min-w-0 flex-1 space-y-2">
					<label class="inline-flex h-9 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-700 hover:bg-slate-50">
						{#if uploadingIcon}
							<Loader2 class="h-3.5 w-3.5 animate-spin" />
							<span>Uploading...</span>
						{:else}
							<Upload class="h-3.5 w-3.5" />
							<span>Upload Image</span>
						{/if}
						<input type="file" accept="image/*" class="hidden" onchange={handleIconUpload} />
					</label>
					<p class="text-[11px] text-slate-400">PNG, JPG, or WebP square icon recommended.</p>
				</div>
			</div>

			<div>
				<label for="gc-icon-url" class="mb-1.5 block text-xs font-bold text-slate-700">
					Or paste Icon URL
				</label>
				<Input
					id="gc-icon-url"
					bind:value={iconUrl}
					oninput={() => (iconPreviewError = false)}
					placeholder="https://example.com/icons/category.png"
					class="h-10 rounded-xl border-slate-200 bg-slate-50/70 text-xs font-medium text-slate-900 focus-visible:ring-[#5B4DFF]"
				/>
			</div>
		</section>

		<!-- Status & Merchant Governance -->
		<section class="rounded-2xl border border-slate-200/90 bg-white p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 pb-3">
				<Lock class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900">Visibility & Governance</h2>
			</div>

			<div class="space-y-3">
				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Active on Storefront</p>
						<p class="text-[11px] text-slate-500">
							{isActive ? 'Visible to customers and stores' : 'Hidden from storefront'}
						</p>
					</div>
					<Switch bind:checked={isActive} />
				</div>

				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Allow Merchant Sub-Categories</p>
						<p class="text-[11px] text-slate-500">Merchants can nest sub-categories here</p>
					</div>
					<Switch bind:checked={allowMerchantSubcategories} />
				</div>

				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 bg-slate-50/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900">Lock Master Category</p>
						<p class="text-[11px] text-slate-500">Prevent merchants from renaming or deleting</p>
					</div>
					<Switch bind:checked={isLockedByAdmin} />
				</div>
			</div>

			<div class="rounded-xl bg-slate-50 p-3 text-[11px] text-slate-500 flex items-start gap-2">
				<Globe class="h-3.5 w-3.5 text-[#5B4DFF] shrink-0 mt-0.5" />
				<span>Changes sync automatically to all stores matching the selected vertical, service, and country scope.</span>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
