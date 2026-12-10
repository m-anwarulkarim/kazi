<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import FilterUnitForm, {
		type CatalogFilter,
		type EntityKind,
		type FilterUnitSubmitPayload,
		type UnitGroup,
		type VerticalOption
	} from '../_components/FilterUnitForm.svelte';

	let filters = $state<CatalogFilter[]>([]);
	let unitGroups = $state<UnitGroup[]>([]);
	let verticals = $state<VerticalOption[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const initialKind = $derived.by<EntityKind>(() => {
		const raw = (page.url.searchParams.get('type') ?? 'filter').toLowerCase();
		if (raw === 'unit') return 'unit';
		if (raw === 'unit-group' || raw === 'group') return 'unit-group';
		return 'filter';
	});

	const initialGroupId = $derived(page.url.searchParams.get('group_id') ?? '');

	const defaultSortOrder = $derived(
		initialKind === 'filter'
			? (filters.length + 1) * 10
			: (unitGroups.length + 1) * 10
	);

	onMount(async () => {
		loading = true;
		try {
			const [fRes, uRes, vRes] = await Promise.all([
				api.get<CatalogFilter[]>('/admin/catalog-meta/filters'),
				api.get<UnitGroup[]>('/admin/catalog-meta/unit-groups'),
				api.get<{ verticals?: VerticalOption[] } | VerticalOption[]>('/admin/verticals-tree')
			]);
			if (fRes.success && Array.isArray(fRes.data)) filters = fRes.data;
			if (uRes.success && Array.isArray(uRes.data)) unitGroups = uRes.data;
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
		} catch {
			toast.error('Failed to load filters and unit groups.');
		} finally {
			loading = false;
		}
	});

	async function handleCreate(payload: FilterUnitSubmitPayload) {
		saving = true;
		try {
			if (payload.kind === 'filter') {
				const res = await api.post('/admin/catalog-meta/filters', payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to create filter.');
					return;
				}
				toast.success('Filter created.');
				await goto('/admin/catalog/filters-units?tab=filters');
			} else if (payload.kind === 'unit') {
				const res = await api.post('/admin/catalog-meta/units', payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to create unit.');
					return;
				}
				toast.success('Unit created.');
				await goto('/admin/catalog/filters-units?tab=units');
			} else {
				const res = await api.post('/admin/catalog-meta/unit-groups', payload.data);
				if (!res.success) {
					toast.error(res.error || 'Failed to create unit group.');
					return;
				}
				toast.success('Unit group created.');
				await goto('/admin/catalog/filters-units?tab=units');
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not save.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Add Filter or Unit | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading form...</span>
	</div>
{:else}
	<FilterUnitForm
		mode="create"
		{initialKind}
		{initialGroupId}
		{unitGroups}
		{verticals}
		{defaultSortOrder}
		{saving}
		onsubmit={handleCreate}
	/>
{/if}
