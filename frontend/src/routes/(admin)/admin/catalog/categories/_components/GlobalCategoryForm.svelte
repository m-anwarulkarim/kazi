<script lang="ts">
	import {
		FolderTree,
		Globe,
		Layers,
		Loader2,
		Lock,
		Tag,
		Upload
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { country } from '$lib/stores/country.svelte';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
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
		allow_merchant_subcategories: boolean;
		is_locked_by_admin: boolean;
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
		if (slug.includes('grocery') || slug.includes('retail')) return 'grocery_mart';
		if (slug.includes('pharmacy') || slug.includes('health')) return 'pharmacy';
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
	let legacyVertical = $state('food');
	let allowMerchantSubcategories = $state(true);
	let isLockedByAdmin = $state(true);
	let scope = $state<'global' | 'country'>('global');
	let countryId = $state('');
	let uploadingIcon = $state(false);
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
			legacyVertical = initial.vertical || 'food';
			allowMerchantSubcategories = initial.allow_merchant_subcategories ?? true;
			isLockedByAdmin = initial.is_locked_by_admin ?? true;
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
			if (!initializedKey.startsWith('create:')) {
				parentId = parent?.id || initialParentId || '';
				sortOrder = nextOrder(parent);
				isActive = true;
				allowMerchantSubcategories = parent?.allow_merchant_subcategories ?? true;
				isLockedByAdmin = parent?.is_locked_by_admin ?? true;
				if (!country.isGlobalView && country.current) {
					scope = 'country';
					countryId = country.current.id;
				} else {
					scope = 'global';
					countryId = '';
				}
			}
			if (parent) {
				if (!verticalId && parent.vertical_id) verticalId = parent.vertical_id;
				if (!serviceId && parent.service_id) serviceId = parent.service_id;
				if (parent.vertical) legacyVertical = parent.vertical;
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
		const out: Array<{ id: string; label: string }> = [];
		const walk = (list: GlobalCategoryItem[]) => {
			for (const n of list) {
				if (blocked.has(n.id)) continue;
				out.push({ id: n.id, label: labels.get(n.id) ?? n.name });
				walk(n.children ?? []);
			}
		};
		walk(allCategories);
		return out;
	});

	const parentNode = $derived(parentId ? findNode(parentId) : undefined);
	const effectiveVerticalId = $derived(parentNode?.vertical_id || verticalId);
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

	function handleVerticalChange(e: Event) {
		const nextId = (e.currentTarget as HTMLSelectElement).value;
		verticalId = nextId;
		serviceId = '';
		const found = verticalsTree.find((v) => v.id === nextId);
		if (found) {
			legacyVertical = mapVerticalSlugToLegacy(found.slug);
		}
	}

	function handleScopeChange(e: Event) {
		const nextScope = (e.currentTarget as HTMLSelectElement).value as 'global' | 'country';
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
				service_id: effectiveServiceId || null,
				allow_merchant_subcategories: allowMerchantSubcategories,
				is_locked_by_admin: isLockedByAdmin,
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
				<div>
					<label for="gc-parent" class="mb-1.5 block text-xs font-bold text-slate-700">
						Parent Master Category
					</label>
					<select
						id="gc-parent"
						bind:value={parentId}
						class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
					>
						<option value="">Root Level (No Parent)</option>
						{#each parentOptions as opt (opt.id)}
							<option value={opt.id}>{opt.label}</option>
						{/each}
					</select>
					<p class="mt-1 text-[11px] text-slate-400">
						Leave at Root Level for a top-level category, or pick a parent to nest as a sub-category.
					</p>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label for="gc-vertical" class="mb-1.5 block text-xs font-bold text-slate-700">
							Vertical (Auto-Sync Target)
						</label>
						<select
							id="gc-vertical"
							value={effectiveVerticalId}
							disabled={Boolean(parentId)}
							onchange={handleVerticalChange}
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 disabled:opacity-60"
						>
							<option value="">Select Vertical</option>
							{#each verticalsTree as v (v.id)}
								<option value={v.id}>{v.name}</option>
							{/each}
						</select>
						{#if parentId}
							<p class="mt-1 text-[11px] text-slate-400">
								Sub-categories inherit their parent category's vertical.
							</p>
						{/if}
					</div>

					<div>
						<label for="gc-service" class="mb-1.5 block text-xs font-bold text-slate-700">
							Specific Service (Optional)
						</label>
						<select
							id="gc-service"
							value={effectiveServiceId}
							disabled={Boolean(parentId) || availableServices.length === 0}
							onchange={(e) => (serviceId = (e.currentTarget as HTMLSelectElement).value)}
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 disabled:opacity-60"
						>
							<option value="">All services in vertical</option>
							{#each availableServices as s (s.id)}
								<option value={s.id}>{s.name}</option>
							{/each}
						</select>
						<p class="mt-1 text-[11px] text-slate-400">
							Leave as all services to sync across the whole vertical.
						</p>
					</div>
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div>
						<label for="gc-scope" class="mb-1.5 block text-xs font-bold text-slate-700">
							Country Scope
						</label>
						<select
							id="gc-scope"
							value={scope}
							onchange={handleScopeChange}
							class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
						>
							<option value="global">All Countries (Global)</option>
							<option value="country">Specific Country</option>
						</select>
						<p class="mt-1 text-[11px] text-slate-400">
							Global categories sync to matching stores in every country.
						</p>
					</div>

					{#if scope === 'country'}
						<div data-field="country_id">
							<label for="gc-country" class="mb-1.5 block text-xs font-bold text-slate-700">
								Country <span class="text-rose-500">*</span>
							</label>
							<select
								id="gc-country"
								bind:value={countryId}
								onchange={() => clearFieldError('country_id')}
								class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 {fieldErrorClass(Boolean(fieldErrors.country_id))}"
							>
								<option value="">Select a country</option>
								{#each country.countries as c (c.id)}
									<option value={c.id}>{c.name} ({c.code})</option>
								{/each}
							</select>
							{#if fieldErrors.country_id}
								<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.country_id}</p>
							{/if}
						</div>
					{/if}
				</div>
			</div>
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
