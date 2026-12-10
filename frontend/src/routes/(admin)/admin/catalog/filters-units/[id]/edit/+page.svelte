<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AlertCircle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import FilterUnitForm, {
		type CatalogFilter,
		type EntityKind,
		type FilterUnitSubmitPayload,
		type UnitGroup,
		type UnitItem,
		type VerticalOption
	} from '../../_components/FilterUnitForm.svelte';

	const itemId = $derived(page.params.id ?? '');
	const itemType = $derived.by<EntityKind>(() => {
		const raw = (page.url.searchParams.get('type') ?? 'filter').toLowerCase();
		if (raw === 'unit') return 'unit';
		if (raw === 'unit-group' || raw === 'group') return 'unit-group';
		return 'filter';
	});

	let unitGroups = $state<UnitGroup[]>([]);
	let verticals = $state<VerticalOption[]>([]);
	let filterItem = $state<CatalogFilter | null>(null);
	let unitItem = $state<UnitItem | null>(null);
	let unitGroupItem = $state<UnitGroup | null>(null);
	let loading = $state(true);
	let saving = $state(false);

	onMount(async () => {
		loading = true;
		try {
			const vPromise = api.get<{ verticals?: VerticalOption[] } | VerticalOption[]>('/admin/verticals-tree');

			if (itemType === 'filter') {
				const [res, vRes] = await Promise.all([
					api.get<CatalogFilter[]>('/admin/catalog-meta/filters'),
					vPromise
				]);
				if (res.success && Array.isArray(res.data)) {
					filterItem = res.data.find((f) => f.id === itemId) ?? null;
				}
				if (vRes.success && vRes.data) {
					const raw = Array.isArray((vRes.data as { verticals?: VerticalOption[] }).verticals)
						? (vRes.data as { verticals: VerticalOption[] }).verticals
						: Array.isArray(vRes.data)
							? vRes.data
							: [];
					verticals = raw
						.filter((v) => v && typeof v.slug === 'string' && v.slug.trim() !== '')
						.map((v) => ({ slug: v.slug, name: v.name || v.slug }));
				}
			} else {
				const [res, vRes] = await Promise.all([
					api.get<UnitGroup[]>('/admin/catalog-meta/unit-groups'),
					vPromise
				]);
				if (res.success && Array.isArray(res.data)) {
					unitGroups = res.data;
					if (itemType === 'unit-group') {
						unitGroupItem = res.data.find((g) => g.id === itemId) ?? null;
					} else {
						for (const g of res.data) {
							const foundUnit = (g.units ?? []).find((u) => u.id === itemId);
							if (foundUnit) {
								unitItem = foundUnit;
								break;
							}
						}
					}
				}
				if (vRes.success && vRes.data) {
					const raw = Array.isArray((vRes.data as { verticals?: VerticalOption[] }).verticals)
						? (vRes.data as { verticals: VerticalOption[] }).verticals
						: Array.isArray(vRes.data)
							? vRes.data
							: [];
					verticals = raw
						.filter((v) => v && typeof v.slug === 'string' && v.slug.trim() !== '')
						.map((v) => ({ slug: v.slug, name: v.name || v.slug }));
				}
			}
		} catch {
			toast.error('Failed to load item.');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: FilterUnitSubmitPayload) {
		if (!itemId) return;
		saving = true;
		try {
			if (payload.kind === 'filter') {
				const res = await api.put(`/admin/catalog-meta/filters/${itemId}`, payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to update filter.');
					return;
				}
				toast.success('Filter updated.');
				await goto('/admin/catalog/filters-units?tab=filters');
			} else if (payload.kind === 'unit') {
				const res = await api.put(`/admin/catalog-meta/units/${itemId}`, payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to update unit.');
					return;
				}
				toast.success('Unit updated.');
				await goto('/admin/catalog/filters-units?tab=units');
			} else {
				const res = await api.put(`/admin/catalog-meta/unit-groups/${itemId}`, payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to update unit group.');
					return;
				}
				toast.success('Unit group updated.');
				await goto('/admin/catalog/filters-units?tab=units');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not update item.');
		} finally {
			saving = false;
		}
	}

	const found = $derived(
		itemType === 'filter'
			? filterItem !== null
			: itemType === 'unit'
				? unitItem !== null
				: unitGroupItem !== null
	);

	const typeTitleLabel = $derived(
		itemType === 'filter' ? 'Filter' : itemType === 'unit' ? 'Unit' : 'Unit Group'
	);
</script>

<svelte:head>
	<title>Edit {typeTitleLabel} | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading item...</span>
	</div>
{:else if !found}
	<div class="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center space-y-4">
		<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
			<AlertCircle class="h-6 w-6" />
		</div>
		<div>
			<h1 class="text-lg font-black text-slate-900">Item Not Found</h1>
			<p class="mt-1 text-xs text-slate-500">
				The {typeTitleLabel.toLowerCase()} you are trying to edit may have been deleted.
			</p>
		</div>
		<a href="/admin/catalog/filters-units">
			<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Filters & Units</span>
			</Button>
		</a>
	</div>
{:else}
	<FilterUnitForm
		mode="edit"
		initialKind={itemType}
		initialFilter={filterItem}
		initialUnit={unitItem}
		initialUnitGroup={unitGroupItem}
		{unitGroups}
		{verticals}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
