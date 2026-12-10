<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AlertCircle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import CuisineForm, {
		type CuisineItem,
		type CuisineSubmitPayload
	} from '../../_components/CuisineForm.svelte';

	const cuisineId = $derived(page.params.id ?? '');

	let allCuisines = $state<CuisineItem[]>([]);
	let cuisine = $state<CuisineItem | null>(null);
	let nestedCuisinesEnabled = $state(false);
	let loading = $state(true);
	let saving = $state(false);

	function findCuisine(id: string, list: CuisineItem[]): CuisineItem | null {
		for (const item of list) {
			if (item.id === id) return item;
			if (item.children?.length) {
				const hit = findCuisine(id, item.children);
				if (hit) return hit;
			}
		}
		return null;
	}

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
			cuisine = findCuisine(cuisineId, allCuisines);
			if (settingsRes?.data) {
				nestedCuisinesEnabled = Boolean(settingsRes.data.nested_cuisines_enabled);
			}
		} catch (err: any) {
			toast.error(err?.message || 'Failed to load cuisine.');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: CuisineSubmitPayload) {
		if (!cuisineId) return;
		saving = true;
		try {
			await api.put(`/admin/cuisines/${cuisineId}`, payload);
			toast.success('Cuisine updated.');
			await goto('/admin/catalog/cuisines');
		} catch (err: any) {
			toast.error(err?.message || 'Failed to update cuisine.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Edit Cuisine | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading cuisine...</span>
	</div>
{:else if !cuisine}
	<div class="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center space-y-4">
		<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
			<AlertCircle class="h-6 w-6" />
		</div>
		<div>
			<h1 class="text-lg font-black text-slate-900">Cuisine Not Found</h1>
			<p class="mt-1 text-xs text-slate-500">
				The cuisine you are trying to edit may have been deleted.
			</p>
		</div>
		<a href="/admin/catalog/cuisines">
			<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Cuisines</span>
			</Button>
		</a>
	</div>
{:else}
	<CuisineForm
		mode="edit"
		initial={cuisine}
		{allCuisines}
		{nestedCuisinesEnabled}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
