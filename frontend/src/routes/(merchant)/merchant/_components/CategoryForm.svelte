<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ImageUploadField from '$lib/components/admin/category-tree/image-upload-field.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { descendantIds, pathLabels } from '$lib/utils/category-tree';
	import { GitBranch, Layers, ShieldCheck, AlertTriangle, Save } from 'lucide-svelte';
	import type { CategoryTreeItem } from '../_lib/menu';

	export interface CategoryFormState {
		name: string;
		name_bn: string;
		sort_order: number | '';
		parent_id: string;
		icon_url?: string;
		is_active?: boolean;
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
			is_active: initial.is_active ?? true
		}))
	);

	const inputCls =
		'w-full h-11 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 text-sm bg-white dark:bg-slate-800/80 text-slate-900 dark:text-slate-100 focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/20 focus:outline-none transition-all';
	const labelCls = 'text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5';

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
			toast.error('Only admins can create root categories. Please select a parent category.');
			return;
		}
		const sort = Number(form.sort_order);
		onsubmit({
			name,
			name_bn: form.name_bn.trim() || name,
			sort_order: form.sort_order === '' || !Number.isFinite(sort) ? 0 : Math.max(0, Math.round(sort)),
			parent_id: form.parent_id ? form.parent_id : null,
			icon_url: form.icon_url.trim(),
			is_active: Boolean(form.is_active)
		});
	}
</script>

<form onsubmit={submit} class="max-w-2xl space-y-5">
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
				<ShieldCheck class="w-5 h-5 text-[#5B4DFF] dark:text-indigo-400 shrink-0 mt-0.5" />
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
		class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 p-5 sm:p-6 space-y-5 shadow-xs"
	>
		<!-- Parent Category Selector -->
		{#if selectableParents.length > 0 || !canCreateRoot}
			<div>
				<label for="cf-parent" class="{labelCls} flex items-center gap-1.5">
					<GitBranch class="w-3.5 h-3.5 text-[#5B4DFF]" />
					<span>Parent Category {!canCreateRoot ? '*' : '(Optional)'}</span>
				</label>
				<select
					id="cf-parent"
					bind:value={form.parent_id}
					disabled={blockedByMissingRoot}
					required={!canCreateRoot}
					class="{inputCls} font-semibold disabled:opacity-60"
				>
					{#if canCreateRoot}
						<option value="">— Root Category (No Parent) —</option>
					{:else if selectableParents.length === 0}
						<option value="">No parent root categories found</option>
					{/if}
					{#each selectableParents as opt (opt.id)}
						<option value={opt.id}>{opt.label}</option>
					{/each}
				</select>
				{#if selectedParentLabel}
					<p class="text-[11px] font-semibold text-[#5B4DFF] dark:text-indigo-400 mt-1.5 flex items-center gap-1">
						<Layers class="w-3 h-3" />
						<span>Nesting path: {selectedParentLabel} › {form.name.trim() || 'New Sub-Category'}</span>
					</p>
				{:else if canCreateRoot}
					<span class="text-[11px] text-slate-400 dark:text-slate-500 mt-1 block">
						Leave blank to create a root category, or choose a parent to create a sub-category
					</span>
				{/if}
			</div>
		{/if}

		<!-- Name -->
		<div>
			<div class="flex flex-wrap items-center justify-between gap-2 mb-1.5">
				<label for="cf-name" class="text-xs font-bold text-slate-700 dark:text-slate-300">Category Name *</label>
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

		<!-- Sort Order & Active Status -->
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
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

			<div class="flex items-center justify-between rounded-xl border border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-800/40 px-4 py-3">
				<div>
					<p class="text-xs font-bold text-slate-800 dark:text-slate-200">Keep Category Active</p>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{form.is_active ? 'Visible on customer menu' : 'Temporarily hidden from menu'}
					</p>
				</div>
				<Switch bind:checked={form.is_active} />
			</div>
		</div>
	</section>

	<div class="flex items-center justify-end gap-2.5">
		<Button
			type="button"
			variant="outline"
			size="sm"
			onclick={oncancel}
			class="rounded-xl h-10 px-4 text-xs font-bold cursor-pointer"
		>
			Cancel
		</Button>
		<Button
			type="submit"
			size="sm"
			disabled={saving || blockedByMissingRoot}
			class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-5 text-xs font-bold gap-1.5 cursor-pointer shadow-sm shadow-[#5B4DFF]/25"
		>
			<Save class="w-3.5 h-3.5" />
			<span>{saving ? 'Saving...' : submitLabel}</span>
		</Button>
	</div>
</form>
