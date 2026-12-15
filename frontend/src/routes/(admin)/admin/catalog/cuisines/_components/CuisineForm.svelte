<script lang="ts">
	import {
		Image as ImageIcon,
		Layers,
		Loader2,
		Palette,
		Plus,
		Sparkles,
		Tag,
		Upload,
		UtensilsCrossed,
		X
	} from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import EntityFormLayout from '$lib/components/shared/EntityFormLayout.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import AiCatalogAssistButton, {
		type CatalogAssistResult
	} from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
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

	export interface SuggestionItem {
		category_name: string;
		category_name_bn: string;
		sort_order: number;
	}

	export interface CuisineItem {
		id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		slug: string;
		icon_url?: string;
		cover_url?: string;
		description?: string;
		description_bn?: string;
		color_hex?: string;
		sort_order: number;
		is_active: boolean;
		is_featured: boolean;
		store_count: number;
		suggested_categories?: SuggestionItem[];
		vertical?: string;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
		children?: CuisineItem[];
	}

	export interface CuisineSubmitPayload {
		name: string;
		name_bn: string;
		slug: string;
		icon_url: string;
		cover_url: string;
		description: string;
		description_bn: string;
		color_hex: string;
		sort_order: number;
		is_active: boolean;
		is_featured: boolean;
		parent_id: string | null;
		vertical: string;
		suggested_categories: SuggestionItem[];
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
	}

	let {
		mode,
		initial = null,
		initialParentId = '',
		allCuisines = [],
		nestedCuisinesEnabled = false,
		saving = false,
		onsubmit
	}: {
		mode: 'create' | 'edit';
		initial?: CuisineItem | null;
		initialParentId?: string;
		allCuisines: CuisineItem[];
		nestedCuisinesEnabled?: boolean;
		saving?: boolean;
		onsubmit: (payload: CuisineSubmitPayload) => void | Promise<void>;
	} = $props();

	function flattenCuisines(list: CuisineItem[]): CuisineItem[] {
		const out: CuisineItem[] = [];
		for (const item of list) {
			out.push(item);
			if (item.children?.length) {
				out.push(...flattenCuisines(item.children));
			}
		}
		return out;
	}

	function subtreeIds(node: CuisineItem | undefined): Set<string> {
		const out = new Set<string>();
		const walk = (n: CuisineItem) => {
			out.add(n.id);
			n.children?.forEach(walk);
		};
		if (node) walk(node);
		return out;
	}

	const flatCuisines = $derived(flattenCuisines(allCuisines));

	const depthById = $derived.by(() => {
		const m = new Map<string, number>();
		const walk = (list: CuisineItem[], d: number) => {
			for (const n of list) {
				m.set(n.id, d);
				if (n.children?.length) walk(n.children, d + 1);
			}
		};
		walk(allCuisines, 0);
		return m;
	});

	const parentOptions = $derived.by(() => {
		const blocked = subtreeIds(
			mode === 'edit' && initial ? flatCuisines.find((c) => c.id === initial.id) : undefined
		);
		return flatCuisines
			.filter((c) => (c.vertical || 'food') === 'food' && !blocked.has(c.id))
			.map((c) => ({
				id: c.id,
				label: `${'— '.repeat(depthById.get(c.id) ?? 0)}${c.name}`
			}));
	});

	let name = $state('');
	let nameBn = $state('');
	let slug = $state('');
	let description = $state('');
	let metaTitle = $state('');
	let metaDescription = $state('');
	let metaKeywords = $state<string[]>([]);
	let iconUrl = $state('');
	let coverUrl = $state('');
	let colorHex = $state('#2E7D32');
	let sortOrder = $state(1);
	let isActive = $state(true);
	let isFeatured = $state(false);
	let parentId = $state('');
	let suggestions = $state<SuggestionItem[]>([]);
	let newSuggestionName = $state('');
	let uploading = $state<'' | 'icon' | 'cover'>('');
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
				? `edit:${initial?.id ?? ''}`
				: `create:${initialParentId}:${flatCuisines.length}`;
		if (initializedKey === key) return;

		if (mode === 'edit' && initial) {
			name = resolveLocalized(initial, 'name', 'en') || initial.name || '';
			nameBn = initial.name_bn || '';
			slug = initial.slug || '';
			description = resolveLocalized(initial, 'description', 'en') || initial.description || '';
			metaTitle = initial.meta_title || '';
			metaDescription = initial.meta_description || '';
			metaKeywords = Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : [];
			iconUrl = initial.icon_url || '';
			coverUrl = initial.cover_url || '';
			colorHex = initial.color_hex || '#2E7D32';
			sortOrder = initial.sort_order ?? 0;
			isActive = initial.is_active ?? true;
			isFeatured = initial.is_featured ?? false;
			parentId = initial.parent_id ?? '';
			suggestions = initial.suggested_categories
				? initial.suggested_categories.map((s) => ({ ...s }))
				: [];
			newSuggestionName = '';
			initializedKey = key;
		} else if (mode === 'create') {
			if (!initializedKey.startsWith('create:')) {
				const parent = initialParentId
					? flatCuisines.find((c) => c.id === initialParentId)
					: undefined;
				parentId = nestedCuisinesEnabled ? (parent?.id ?? initialParentId ?? '') : '';
				sortOrder =
					(parent?.children?.length ??
						flatCuisines.filter((c) => (c.vertical || 'food') === 'food' && !c.parent_id)
							.length) + 1;
				isActive = true;
				isFeatured = false;
				colorHex = '#2E7D32';
				suggestions = [];
				newSuggestionName = '';
			}
			initializedKey = key;
		}
	});

	function addSuggestion() {
		const trimmed = newSuggestionName.trim();
		if (!trimmed) return;
		if (suggestions.some((s) => s.category_name.toLowerCase() === trimmed.toLowerCase())) {
			toast.error('Category suggestion already added.');
			return;
		}
		suggestions = [
			...suggestions,
			{
				category_name: trimmed,
				category_name_bn: '',
				sort_order: suggestions.length + 1
			}
		];
		newSuggestionName = '';
	}

	function removeSuggestion(idx: number) {
		suggestions = suggestions.filter((_, i) => i !== idx);
	}

	async function uploadImage(kind: 'icon' | 'cover', e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploading = kind;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=categories', fd);
			if (res.success && res.data?.url) {
				if (kind === 'icon') iconUrl = res.data.url;
				else coverUrl = res.data.url;
				toast.success('Image uploaded.');
			} else {
				toast.error(sanitizeErrorMessage(res.error || res.message, 'Failed to upload image.'));
			}
		} catch (err: any) {
			toast.error(sanitizeErrorMessage(err?.message, 'Failed to upload image.'));
		} finally {
			uploading = '';
			input.value = '';
		}
	}

	function applyAiCuisineAssist(res: CatalogAssistResult) {
		if (res.title?.trim() && !name.trim()) name = res.title.trim();
		if (res.name_bn?.trim()) nameBn = res.name_bn.trim();
		if (res.description?.trim()) description = res.description.trim();
		if (res.meta_title?.trim()) metaTitle = res.meta_title.trim();
		if (res.meta_description?.trim()) metaDescription = res.meta_description.trim();
		if (Array.isArray(res.meta_keywords) && res.meta_keywords.length > 0) {
			metaKeywords = res.meta_keywords.map((k) => k.trim()).filter(Boolean);
		}
		if (Array.isArray(res.suggested_tags) && res.suggested_tags.length > 0) {
			const existing = new Set(suggestions.map((s) => s.category_name.toLowerCase()));
			const next = [...suggestions];
			for (const tag of res.suggested_tags) {
				const clean = tag.trim();
				if (clean && !existing.has(clean.toLowerCase())) {
					existing.add(clean.toLowerCase());
					next.push({ category_name: clean, category_name_bn: '', sort_order: next.length + 1 });
				}
			}
			suggestions = next;
		}
	}

	async function handleSubmit() {
		const nextErrors: FieldErrors = {};
		const trimmedName = name.trim();
		if (trimmedName.length < 2) {
			nextErrors.name = 'Cuisine name must be at least 2 characters.';
		}
		const trimmedColor = colorHex.trim();
		if (trimmedColor && !/^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(trimmedColor)) {
			nextErrors.color_hex = 'Color hex must be a valid hex code (e.g. #2E7D32).';
		}

		if (Object.keys(nextErrors).length > 0) {
			fieldErrors = nextErrors;
			toast.error(Object.values(nextErrors)[0]);
			await scrollToFirstError(nextErrors, ['name', 'slug', 'color_hex']);
			return;
		}

		fieldErrors = {};
		try {
			await onsubmit({
				name: trimmedName,
				name_bn: nameBn.trim() || initial?.name_bn || '',
				slug: slug.trim(),
				icon_url: iconUrl.trim(),
				cover_url: coverUrl.trim(),
				description: description.trim(),
				description_bn: initial?.description_bn ?? '',
				color_hex: trimmedColor || '#2E7D32',
				sort_order: Number(sortOrder) || 0,
				is_active: isActive,
				is_featured: isFeatured,
				parent_id: nestedCuisinesEnabled ? parentId || null : null,
				vertical: 'food',
				suggested_categories: suggestions,
				meta_title: metaTitle.trim(),
				meta_description: metaDescription.trim(),
				meta_keywords: metaKeywords
			});
		} catch (err: any) {
			const clean = sanitizeErrorMessage(err?.message, 'Failed to save cuisine.');
			const mapped = mapApiErrorToField(clean, {
				slug: /slug|already exists|duplicate/i,
				name: /name/i,
				color_hex: /color/i
			});
			if (mapped) {
				fieldErrors = { [mapped.field]: mapped.message };
				await scrollToFirstError(fieldErrors, ['name', 'slug', 'color_hex']);
			}
			toast.error(clean);
		}
	}
</script>

<EntityFormLayout
	title={mode === 'create' ? 'Create Cuisine' : 'Edit Cuisine'}
	subtitle={mode === 'create'
		? 'Add a master food cuisine for restaurant onboarding and customer discovery.'
		: 'Update cuisine details, visuals, status, and merchant category suggestions.'}
	backHref="/admin/catalog/cuisines"
	backLabel="Back to Cuisines"
	submitLabel={mode === 'create' ? 'Create Cuisine' : 'Save Changes'}
	{saving}
	formId="cuisine-form"
	onsubmit={handleSubmit}
>
	{#snippet main()}
		<!-- Core Information -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-emerald-500/10 text-emerald-600">
					<UtensilsCrossed class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Cuisine Details</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">Shown on Food & Cuisines filters and restaurant profiles</p>
				</div>
			</div>

			<AiCatalogAssistButton
				entityType="cuisine"
				currentTitle={name}
				currentDescription={description}
				imageUrl={coverUrl || iconUrl}
				serviceSlug="food"
				onApply={applyAiCuisineAssist}
			/>

			<div class="space-y-4">
				<div data-field="name">
					<label for="cuisine-name" class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-200">
						Name <span class="text-rose-500">*</span>
					</label>
					<Input
						id="cuisine-name"
						bind:value={name}
						oninput={() => clearFieldError('name')}
						placeholder="e.g. Bangladeshi, Biryani, Italian"
						class="h-10 rounded-xl border-slate-200 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-slate-100 {fieldErrorClass(Boolean(fieldErrors.name))}"
						required
					/>
					{#if fieldErrors.name}
						<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.name}</p>
					{/if}
				</div>

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
					<div data-field="slug">
						<label for="cuisine-slug" class="mb-1.5 block text-xs font-bold text-slate-700">
							URL Slug (Optional)
						</label>
						<Input
							id="cuisine-slug"
							bind:value={slug}
							oninput={() => clearFieldError('slug')}
							placeholder="Auto-generated if left blank"
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs text-slate-900 {fieldErrorClass(Boolean(fieldErrors.slug))}"
						/>
						{#if fieldErrors.slug}
							<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.slug}</p>
						{/if}
					</div>

					<div>
						<label for="cuisine-sort" class="mb-1.5 block text-xs font-bold text-slate-700">
							Sort Order
						</label>
						<Input
							id="cuisine-sort"
							type="number"
							min="0"
							bind:value={sortOrder}
							class="h-10 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold text-slate-900"
						/>
					</div>
				</div>

				{#if nestedCuisinesEnabled}
					<div>
						<label for="cuisine-parent" class="mb-1.5 block text-xs font-bold text-slate-700">
							Parent Cuisine (Optional)
						</label>
						<Select.Root
							type="single"
							value={parentId || '__root__'}
							onValueChange={(v) => {
								parentId = v === '__root__' ? '' : v;
							}}
						>
							<Select.Trigger
								id="cuisine-parent"
								class="h-10 w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 text-xs font-semibold text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
							>
								{parentId
									? parentOptions.find((opt) => opt.id === parentId)?.label || 'Top Level (Root Cuisine)'
									: 'Top Level (Root Cuisine)'}
							</Select.Trigger>
							<Select.Content class="max-h-72 overflow-y-auto">
								<Select.Item value="__root__" label="Top Level (Root Cuisine)">
									Top Level (Root Cuisine)
								</Select.Item>
								{#each parentOptions as opt (opt.id)}
									<Select.Item value={opt.id} label={opt.label}>{opt.label}</Select.Item>
								{/each}
							</Select.Content>
						</Select.Root>
					</div>
				{/if}

				<div>
					<label for="cuisine-desc" class="mb-1.5 block text-xs font-bold text-slate-700">
						Description
					</label>
					<textarea
						id="cuisine-desc"
						rows="3"
						bind:value={description}
						placeholder="Authentic traditional flavors, slow-cooked dishes, and local favorites..."
						class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2.5 text-xs font-medium text-slate-900 outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20"
					></textarea>
				</div>
			</div>
		</section>

		<!-- Media & Visuals -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-50 dark:bg-indigo-950/50 text-indigo-600 dark:text-indigo-400">
					<ImageIcon class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Icon & Cover Banner</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">Upload images or provide direct image URLs</p>
				</div>
			</div>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				{#each [
					{ k: 'icon' as const, label: 'Icon Image', hint: 'Recommended: 256 × 256 px (1:1)', id: 'cuisine-icon' },
					{ k: 'cover' as const, label: 'Cover Banner', hint: 'Recommended: 1200 × 400 px (3:1)', id: 'cuisine-cover' }
				] as field (field.k)}
					{@const currentUrl = field.k === 'icon' ? iconUrl : coverUrl}
					<div class="space-y-2">
						<div class="flex flex-wrap items-center justify-between gap-1">
							<label for={field.id} class="block text-xs font-bold text-slate-700 dark:text-slate-200">
								{field.label}
							</label>
							<span class="text-[10px] font-medium text-indigo-600 dark:text-indigo-400">
								{field.hint}
							</span>
						</div>
						<div class="flex items-center gap-2">
							{#if currentUrl}
								<img
									src={mediaUrl(currentUrl)}
									alt="{field.label} preview"
									onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display = 'none'; }}
									class="h-10 w-10 shrink-0 rounded-xl border border-slate-200 object-cover"
								/>
							{/if}
							<Input
								id={field.id}
								value={currentUrl}
								oninput={(e) => {
									const v = (e.currentTarget as HTMLInputElement).value;
									if (field.k === 'icon') iconUrl = v;
									else coverUrl = v;
								}}
								placeholder="https://... or upload"
								class="h-10 flex-1 rounded-xl border-slate-200 bg-slate-50/70 text-xs"
							/>
							<label class="inline-flex h-10 shrink-0 cursor-pointer items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 text-xs font-bold text-slate-700 hover:bg-slate-50">
								{#if uploading === field.k}
									<Loader2 class="h-3.5 w-3.5 animate-spin" />
								{:else}
									<Upload class="h-3.5 w-3.5" />
								{/if}
								<span>Upload</span>
								<input
									type="file"
									accept="image/*"
									class="hidden"
									onchange={(e) => uploadImage(field.k, e)}
								/>
							</label>
						</div>
					</div>
				{/each}
			</div>
		</section>

		<!-- Suggested Menu Categories -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2.5 border-b border-slate-100 dark:border-slate-800 pb-3">
				<div class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-50 dark:bg-amber-950/50 text-amber-600 dark:text-amber-400">
					<Tag class="h-4 w-4" />
				</div>
				<div>
					<h2 class="text-sm font-black text-slate-900 dark:text-white">Suggested Menu Categories</h2>
					<p class="text-xs text-slate-500 dark:text-slate-400">Auto-suggested to merchants who select this cuisine</p>
				</div>
			</div>

			{#if suggestions.length > 0}
				<div class="flex flex-wrap gap-2">
					{#each suggestions as sug, idx (sug.category_name)}
						<span class="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-3 py-1 text-xs font-bold text-emerald-700">
							<span>{sug.category_name}</span>
							<button
								type="button"
								onclick={() => removeSuggestion(idx)}
								aria-label="Remove suggestion"
								class="text-emerald-600 hover:text-rose-600 cursor-pointer"
							>
								<X class="h-3.5 w-3.5" />
							</button>
						</span>
					{/each}
				</div>
			{:else}
				<p class="text-xs text-slate-400">No suggested categories added yet.</p>
			{/if}

			<div class="flex flex-col gap-2 sm:flex-row">
				<Input
					bind:value={newSuggestionName}
					placeholder="Category name (e.g. Biryani, Starters, Beverages)"
					class="h-10 flex-1 rounded-xl border-slate-200 bg-slate-50/70 text-xs"
					onkeydown={(e) => {
						if (e.key === 'Enter') {
							e.preventDefault();
							addSuggestion();
						}
					}}
				/>
				<Button
					type="button"
					variant="outline"
					onclick={addSuggestion}
					class="h-10 rounded-xl border-slate-200 px-4 text-xs font-bold cursor-pointer"
				>
					<Plus class="mr-1.5 h-4 w-4" />
					<span>Add Suggestion</span>
				</Button>
			</div>
		</section>

		<SeoMetadataSection
			bind:slug
			bind:metaTitle
			bind:metaDescription
			bind:metaKeywords
			sourceName={name}
			sourceDescription={description}
			showSlug={false}
			urlPrefix="/cuisines/"
		/>
	{/snippet}

	{#snippet sidebar()}
		<!-- Accent Color -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Palette class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">Theme Accent</h2>
			</div>

			<div data-field="color_hex">
				<label for="cuisine-color" class="mb-1.5 block text-xs font-bold text-slate-700">
					Color Hex
				</label>
				<div class="flex items-center gap-2.5">
					<input
						id="cuisine-color"
						type="color"
						bind:value={colorHex}
						oninput={() => clearFieldError('color_hex')}
						class="h-10 w-12 cursor-pointer rounded-xl border border-slate-200 bg-white p-1"
					/>
					<Input
						bind:value={colorHex}
						oninput={() => clearFieldError('color_hex')}
						class="h-10 flex-1 rounded-xl border-slate-200 bg-slate-50/70 font-mono text-xs font-bold {fieldErrorClass(Boolean(fieldErrors.color_hex))}"
					/>
				</div>
				{#if fieldErrors.color_hex}
					<p class="mt-1 text-xs font-medium text-red-600">{fieldErrors.color_hex}</p>
				{/if}
			</div>
		</section>

		<!-- Status & Visibility -->
		<section class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 shadow-2xs space-y-4">
			<div class="flex items-center gap-2 border-b border-slate-100 dark:border-slate-800 pb-3">
				<Sparkles class="h-4 w-4 text-[#5B4DFF]" />
				<h2 class="text-sm font-black text-slate-900 dark:text-white">Visibility & Status</h2>
			</div>

			<div class="space-y-3">
				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">Active</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">
							{isActive ? 'Visible in storefront and merchant signup' : 'Hidden from storefront'}
						</p>
					</div>
					<Switch bind:checked={isActive} />
				</div>

				<div class="flex items-center justify-between gap-3 rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/60 p-3">
					<div>
						<p class="text-xs font-bold text-slate-900 dark:text-white">Featured Cuisine</p>
						<p class="text-[11px] text-slate-500 dark:text-slate-400">Highlight in homepage discovery carousel</p>
					</div>
					<Switch bind:checked={isFeatured} />
				</div>
			</div>

			<div class="rounded-xl bg-slate-50 dark:bg-slate-800/70 p-3 text-[11px] text-slate-500 dark:text-slate-300 flex items-start gap-2">
				<Layers class="h-3.5 w-3.5 text-emerald-600 shrink-0 mt-0.5" />
				<span>Cuisines are scoped to the Food & Cuisines vertical.</span>
			</div>
		</section>
	{/snippet}
</EntityFormLayout>
