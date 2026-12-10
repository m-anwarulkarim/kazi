<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import GlobalCategoryForm, {
		type AdminVerticalOption,
		type GlobalCategorySubmitPayload
	} from '../../_components/GlobalCategoryForm.svelte';
	import type { GlobalCategoryItem } from '../../_lib/types';

	let allCategories = $state<GlobalCategoryItem[]>([]);
	let verticalsTree = $state<AdminVerticalOption[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const initialParentId = $derived(page.url.searchParams.get('parent_id') ?? '');

	onMount(async () => {
		loading = true;
		try {
			const [catRes, vertRes] = await Promise.all([
				api.get<GlobalCategoryItem[]>('/admin/catalog/global-categories'),
				api.get<AdminVerticalOption[]>('/admin/verticals-tree').catch(() => null)
			]);
			if (catRes.success && Array.isArray(catRes.data)) {
				allCategories = catRes.data;
			}
			if (vertRes?.success && Array.isArray(vertRes.data)) {
				verticalsTree = vertRes.data;
			}
		} catch {
			toast.error('Could not load category metadata.');
		} finally {
			loading = false;
		}
	});

	async function handleCreate(payload: GlobalCategorySubmitPayload) {
		saving = true;
		try {
			const res = await api.post<GlobalCategoryItem>('/admin/catalog/global-categories', payload);
			if (!res.success) {
				toast.error(res.error || res.message || 'Could not create category.');
				return;
			}
			toast.success('Master category created.');
			await goto('/admin/catalog/categories');
		} catch (e) {
			toast.error(e instanceof Error && e.message ? e.message : 'Could not create category.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Master Category | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading category form...</span>
	</div>
{:else}
	<GlobalCategoryForm
		mode="create"
		{initialParentId}
		{allCategories}
		{verticalsTree}
		{saving}
		onsubmit={handleCreate}
	/>
{/if}
