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
		type UnitItem
	} from '../../_components/FilterUnitForm.svelte';

	const itemId = $derived(page.params.id ?? '');
	const itemType = $derived.by<EntityKind>(() => {
		const raw = (page.url.searchParams.get('type') ?? 'filter').toLowerCase();
		return raw === 'unit' ? 'unit' : 'filter';
	});

	let unitGroups = $state<UnitGroup[]>([]);
	let filterItem = $state<CatalogFilter | null>(null);
	let unitItem = $state<UnitItem | null>(null);
	let loading = $state(true);
	let saving = $state(false);

	onMount(async () => {
		loading = true;
		try {
			if (itemType === 'filter') {
				const res = await api.get<CatalogFilter[]>('/admin/catalog-meta/filters');
				if (res.success && Array.isArray(res.data)) {
					filterItem = res.data.find((f) => f.id === itemId) ?? null;
				}
			} else {
				const res = await api.get<UnitGroup[]>('/admin/catalog-meta/unit-groups');
				if (res.success && Array.isArray(res.data)) {
					unitGroups = res.data;
					for (const g of res.data) {
						const found = (g.units ?? []).find((u) => u.id === itemId);
						if (found) {
							unitItem = found;
							break;
						}
					}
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
				const createRes = await api.post('/admin/catalog-meta/units', payload.data);
				if (!createRes.success) {
					toast.error(createRes.error || 'Failed to update unit.');
					return;
				}
				await api.delete(`/admin/catalog-meta/units/${itemId}`);
				toast.success('Unit updated.');
				await goto('/admin/catalog/filters-units?tab=units');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not update item.');
		} finally {
			saving = false;
		}
	}

	const found = $derived(itemType === 'filter' ? filterItem !== null : unitItem !== null);
</script>

<svelte:head>
	<title>Edit {itemType === 'filter' ? 'Filter' : 'Unit'} | KAZI SuperApp Admin</title>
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
				The {itemType === 'filter' ? 'filter' : 'unit'} you are trying to edit may have been deleted.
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
		{unitGroups}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
