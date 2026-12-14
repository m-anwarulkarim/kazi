<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import ImageUploadField from '$lib/components/admin/category-tree/image-upload-field.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import SeoMetadataSection from '$lib/components/shared/SeoMetadataSection.svelte';
	import { mediaUrl } from '$lib/utils/media-url';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { descendantIds, pathLabels } from '$lib/utils/category-tree';
	import { GitBranch, Layers, ShieldCheck, AlertTriangle, Save, Eye, FolderOpen } from 'lucide-svelte';
	import type { CategoryTreeItem } from '../_lib/menu';

	export interface CategoryFormState {
		name: string;
		name_bn: string;
		sort_order: number | '';
		parent_id: string;
		icon_url?: string;
		is_active?: boolean;
		slug?: string;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
	}

	interface Props {
		initial: CategoryFormState;
		submitLabel: string;
		saving?: boolean;
		parentOptions?: CategoryTreeItem[];
		editingId?: string | null;
		canCreateRoot?: boolean;
		allowIconUpload?: boolean;
		onsubmit: (payload: {
			name: string;
			name_bn: string;
			sort_order: number;
			parent_id?: string | null;
			icon_url?: string;
			is_active: boolean;
			slug?: string;
			meta_title?: string;
			meta_description?: string;
			meta_keywords?: string[];
		}) => void;
		oncancel: () => void;
	}

	let {
		initial,
		submitLabel,
		saving = false,
		parentOptions = [],
		editingId = null,
		canCreateRoot = true,
		allowIconUpload = true,
		onsubmit,
		oncancel
	}: Props = $props();

	let form = $state<Required<CategoryFormState>>(
		untrack(() => ({
			name: initial.name || '',
			name_bn: initial.name_bn || '',
			sort_order: initial.sort_order ?? 0,
			parent_id: initial.parent_id || '',
			icon_url: initial.icon_url || '',
			is_active: initial.is_active ?? true,
			slug: initial.slug || '',
			meta_title: initial.meta_title || '',
			meta_description: initial.meta_description || '',
			meta_keywords: Array.isArray(initial.meta_keywords) ? [...initial.meta_keywords] : []
		}))
	);

	const inputCls =
		'w-full h-11 px-3.5 rounded-xl border border-border text-sm bg-background/80 text-foreground focus:border-primary focus:ring-2 focus:ring-primary/20 focus:outline-none transition-all';
	const labelCls = 'text-xs font-bold text-foreground block mb-1.5';

	function findNode(nodes: CategoryTreeItem[], targetId: string): CategoryTreeItem | undefined {
		for (const n of nodes) {
			if (n.id === targetId) return n;
			const sub = findNode(n.children ?? [], targetId);
			if (sub) return sub;
		}
		return undefined;
	}

	let selectableParents = $derived.by(() => {
		const blocked = editingId ? descendantIds(findNode(parentOptions, editingId)) : new Set<string>();
		if (editingId) blocked.add(editingId);
		const labels = pathLabels(parentOptions, (n) =>
			i18n.isBangla ? n.name_bn || n.name : n.name
		);
		return Array.from(labels.entries())
			.filter(([id]) => !blocked.has(id))
			.map(([id, label]) => ({ id, label }));
	});

	$effect(() => {
		if (!canCreateRoot && !form.parent_id && selectableParents.length > 0) {
			form.parent_id = selectableParents[0].id;
		}
	});

	let selectedParentLabel = $derived(
		form.parent_id ? selectableParents.find((p) => p.id === form.parent_id)?.label || '' : ''
	);

	let blockedByMissingRoot = $derived(!canCreateRoot && selectableParents.length === 0);

	function submit(e: Event) {
		e.preventDefault();
		const name = form.name.trim();
		if (name.length < 2) {
			toast.error(t('p4_toast_d63ebab2'));
			return;
		}
		if (!canCreateRoot && !form.parent_id) {
			toast.error(t('md_only_admins_root_cat'));
			return;
		}
		const sort = Number(form.sort_order);
		onsubmit({
			name,
			name_bn: form.name_bn.trim() || name,
			sort_order: form.sort_order === '' || !Number.isFinite(sort) ? 0 : Math.max(0, Math.round(sort)),
			parent_id: form.parent_id ? form.parent_id : null,
			icon_url: form.icon_url.trim(),
			is_active: Boolean(form.is_active),
			slug: form.slug.trim(),
			meta_title: form.meta_title.trim(),
			meta_description: form.meta_description.trim(),
			meta_keywords: form.meta_keywords
		});
	}
</script>

<form onsubmit={submit} class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
	<!-- LEFT COLUMN: Main Category Form (8 cols) -->
	<div class="lg:col-span-8 space-y-5 min-w-0">
		{#if !canCreateRoot}
			<div
				class="rounded-2xl border p-4 flex items-start gap-3 {blockedByMissingRoot
					? 'border-amber-200 bg-amber-50/80 text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-200'
					: 'border-indigo-200/80 bg-indigo-50/70 text-indigo-950 dark:border-indigo-500/30 dark:bg-indigo-500/10 dark:text-indigo-200'}"
			>
				{#if blockedByMissingRoot}
					<AlertTriangle class="w-5 h-5 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
					<div class="text-xs leading-relaxed">
						<p class="font-bold">No root categories available yet</p>
						<p class="mt-0.5 text-amber-800/90 dark:text-amber-300/90">
							This store is restricted to sub-categories only, but no root categories exist yet. Once an admin adds root categories, you can create sub-categories under them.
						</p>
					</div>
				{:else}
					<ShieldCheck class="w-5 h-5 text-primary dark:text-indigo-400 shrink-0 mt-0.5" />
					<div class="text-xs leading-relaxed">
						<p class="font-bold">Sub-Category Mode Active</p>
						<p class="mt-0.5 text-indigo-900/80 dark:text-indigo-300/90">
							Root categories are managed by admins. Select a parent category below to create a sub-category under it.
						</p>
					</div>
				{/if}
			</div>
		{/if}

		<section
			class="bg-background rounded-2xl border border-border/80 p-5 sm:p-6 space-y-5 shadow-xs"
		>
			<!-- Parent Category Selector -->
			{#if selectableParents.length > 0 || !canCreateRoot}
				<div>
					<label for="cf-parent" class="{labelCls} flex items-center gap-1.5">
						<GitBranch class="w-3.5 h-3.5 text-primary" />
						<span>Parent Category {!canCreateRoot ? '*' : '(Optional)'}</span>
					</label>
					<Select.Root
						type="single"
						value={form.parent_id || '__root__'}
						disabled={blockedByMissingRoot}
						onValueChange={(v) => {
							form.parent_id = v === '__root__' ? '' : v;
						}}
					>
						<Select.Trigger
							id="cf-parent"
							class="h-11 w-full rounded-xl border border-border bg-background/80 px-3.5 text-sm font-semibold text-foreground"
						>
							{#if form.parent_id && selectedParentLabel}
								{selectedParentLabel}
							{:else if canCreateRoot}
								— Root Category (No Parent) —
							{:else if selectableParents.length === 0}
								No parent root categories found
							{:else}
								Select parent category
							{/if}
						</Select.Trigger>
						<Select.Content class="max-h-72 overflow-y-auto">
							{#if canCreateRoot}
								<Select.Item value="__root__" label="— Root Category (No Parent) —">
									— Root Category (No Parent) —
								</Select.Item>
							{:else if selectableParents.length === 0}
								<Select.Item value="__root__" label="No parent root categories found">
									No parent root categories found
								</Select.Item>
							{/if}
							{#each selectableParents as opt (opt.id)}
								<Select.Item value={opt.id} label={opt.label}>{opt.label}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
					{#if selectedParentLabel}
						<p class="text-[11px] font-semibold text-primary dark:text-indigo-400 mt-1.5 flex items-center gap-1">
							<Layers class="w-3 h-3" />
							<span>Nesting path: {selectedParentLabel} › {form.name.trim() || 'New Sub-Category'}</span>
						</p>
					{:else if canCreateRoot}
						<span class="text-[11px] text-muted-foreground mt-1 block">
							Leave blank to create a root category, or choose a parent to create a sub-category
						</span>
					{/if}
				</div>
			{/if}

			<!-- Name -->
			<div>
				<div class="flex flex-wrap items-center justify-between gap-2 mb-1.5">
					<label for="cf-name" class="text-xs font-bold text-foreground">Category Name *</label>
					<AiCatalogAssistButton
						entityType="category"
						currentTitle={form.name}
						imageUrl={form.icon_url}
						serviceSlug={merchantStore.serviceSlugs[0] || ''}
						countryCode={country.code}
						onApply={(res) => {
							form.name = res.title;
						}}
					/>
				</div>
				<input
					id="cf-name"
					bind:value={form.name}
					placeholder="e.g. Fresh Produce, Pain Relief, Cold Drinks"
					class={inputCls}
					required
				/>
			</div>

			<!-- Icon Upload -->
			{#if allowIconUpload}
				<div class="pt-1">
					<ImageUploadField
						id="cf-icon"
						label="Category Icon or Thumbnail (Optional)"
						bind:value={form.icon_url}
						folder="categories"
						isBn={i18n.isBangla}
					/>
				</div>
			{/if}
		</section>

		<SeoMetadataSection
			bind:slug={form.slug}
			bind:metaTitle={form.meta_title}
			bind:metaDescription={form.meta_description}
			bind:metaKeywords={form.meta_keywords}
			sourceName={form.name}
			urlPrefix="/category/"
		/>
	</div>

	<!-- RIGHT COLUMN: Visibility, Ordering & Live Preview (4 cols) -->
	<div class="lg:col-span-4 space-y-5 min-w-0">
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-4 shadow-xs">
			<h2 class="text-xs font-black uppercase tracking-wider text-muted-foreground">
				Visibility &amp; Ordering
			</h2>

			<div class="flex items-center justify-between rounded-xl border border-border/80 bg-muted/40 px-4 py-3">
				<div>
					<p class="text-xs font-bold text-foreground">Keep Category Active</p>
					<p class="text-[11px] text-muted-foreground">
						{form.is_active ? 'Visible on customer menu' : 'Temporarily hidden from menu'}
					</p>
				</div>
				<Switch bind:checked={form.is_active} />
			</div>

			<div>
				<label for="cf-sort" class={labelCls}>Sort Order (lower numbers appear first)</label>
				<input
					id="cf-sort"
					type="number"
					min="0"
					bind:value={form.sort_order}
					class="{inputCls} font-mono font-bold"
				/>
			</div>
		</section>

		<!-- Live Storefront Preview -->
		<section class="bg-background rounded-2xl border border-border/80 p-5 space-y-3 shadow-xs">
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-xs font-black uppercase tracking-wider text-muted-foreground flex items-center gap-1.5">
					<Eye class="w-3.5 h-3.5 text-primary" />
					<span>Live Menu Preview</span>
				</h2>
				<span
					class="rounded-full px-2 py-0.5 text-[10px] font-bold {form.is_active
						? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
						: 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400'}"
				>
					{form.is_active ? 'Visible' : 'Hidden'}
				</span>
			</div>

			<div class="rounded-xl border border-border/80 bg-muted/30 p-3.5 flex items-center gap-3">
				<div class="w-12 h-12 rounded-xl border border-border bg-background overflow-hidden flex items-center justify-center shrink-0">
					{#if form.icon_url?.trim()}
						<img src={mediaUrl(form.icon_url)} alt="" class="w-full h-full object-cover" />
					{:else}
						<FolderOpen class="w-5 h-5 text-muted-foreground" />
					{/if}
				</div>
				<div class="min-w-0 flex-1">
					<p class="text-sm font-bold text-foreground truncate">
						{form.name.trim() || 'New Sub-Category'}
					</p>
					<p class="text-[11px] text-muted-foreground truncate mt-0.5">
						{selectedParentLabel ? `Under ${selectedParentLabel}` : 'Top-level Store Section'}
					</p>
				</div>
			</div>
		</section>

		<!-- Action Buttons -->
		<div class="flex items-center justify-end gap-2.5">
			<Button
				type="button"
				variant="outline"
				size="sm"
				onclick={oncancel}
				class="rounded-xl h-10 px-4 text-xs font-bold cursor-pointer flex-1 sm:flex-none"
			>
			Cancel
			</Button>
			<Button
				type="submit"
				size="sm"
				disabled={saving || blockedByMissingRoot}
				class="rounded-xl bg-primary hover:bg-primary/90 text-white h-10 px-5 text-xs font-bold gap-1.5 cursor-pointer shadow-sm shadow-primary/25 flex-1 sm:flex-none"
			>
				<Save class="w-3.5 h-3.5" />
				<span>{saving ? 'Saving...' : submitLabel}</span>
			</Button>
		</div>
	</div>
</form>
