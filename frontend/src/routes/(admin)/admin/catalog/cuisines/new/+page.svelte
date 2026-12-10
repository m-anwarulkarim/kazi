<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import CuisineForm, {
		type CuisineItem,
		type CuisineSubmitPayload
	} from '../_components/CuisineForm.svelte';

	let allCuisines = $state<CuisineItem[]>([]);
	let nestedCuisinesEnabled = $state(false);
	let loading = $state(true);
	let saving = $state(false);

	const initialParentId = $derived(page.url.searchParams.get('parent_id') ?? '');

	onMount(async () => {
		loading = true;
		try {
			const [res, settingsRes] = await Promise.all([
				api.get<CuisineItem[]>('/admin/cuisines'),
				api
					.get<{ nested_cuisines_enabled: boolean; sub_cuisines_count: number }>(
						'/admin/cuisines/settings'
					)
					.catch(() => null)
			]);
			allCuisines = Array.isArray(res.data) ? res.data : [];
			if (settingsRes?.data) {
				nestedCuisinesEnabled = Boolean(settingsRes.data.nested_cuisines_enabled);
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load cuisine metadata.');
		} finally {
			loading = false;
		}
	});

	async function handleCreate(payload: CuisineSubmitPayload) {
		saving = true;
		try {
			await api.post('/admin/cuisines', payload);
			toast.success('Cuisine created.');
			await goto('/admin/catalog/cuisines');
		} catch (err: any) {
			toast.error(err?.message || 'Failed to create cuisine.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Create Cuisine | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading cuisine form...</span>
	</div>
{:else}
	<CuisineForm
		mode="create"
		{initialParentId}
		{allCuisines}
		{nestedCuisinesEnabled}
		{saving}
		onsubmit={handleCreate}
	/>
{/if}
