<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { AlertCircle, ArrowLeft, Loader2 } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import GlobalCategoryForm, {
		type AdminVerticalOption,
		type GlobalCategorySubmitPayload
	} from '../../../_components/GlobalCategoryForm.svelte';
	import type { GlobalCategoryItem } from '../../../_lib/types';

	const categoryId = $derived(page.params.id ?? '');

	let allCategories = $state<GlobalCategoryItem[]>([]);
	let verticalsTree = $state<AdminVerticalOption[]>([]);
	let category = $state<GlobalCategoryItem | null>(null);
	let loading = $state(true);
	let saving = $state(false);

	function findNode(id: string, list: GlobalCategoryItem[]): GlobalCategoryItem | null {
		for (const n of list) {
			if (n.id === id) return n;
			const hit = findNode(id, n.children ?? []);
			if (hit) return hit;
		}
		return null;
	}

	onMount(async () => {
		loading = true;
		try {
			const [catRes, vertRes] = await Promise.all([
				api.get<GlobalCategoryItem[]>('/admin/catalog/global-categories'),
				api.get<AdminVerticalOption[]>('/admin/verticals-tree').catch(() => null)
			]);
			if (catRes.success && Array.isArray(catRes.data)) {
				allCategories = catRes.data;
				category = findNode(categoryId, catRes.data);
			}
			if (vertRes?.success && Array.isArray(vertRes.data)) {
				verticalsTree = vertRes.data;
			}
		} catch {
			toast.error('Could not load master category.');
		} finally {
			loading = false;
		}
	});

	async function handleUpdate(payload: GlobalCategorySubmitPayload) {
		if (!categoryId) return;
		saving = true;
		try {
			const res = await api.put<GlobalCategoryItem>(
				`/admin/catalog/global-categories/${categoryId}`,
				payload
			);
			if (!res.success) {
				toast.error(res.error || res.message || 'Could not update category.');
				return;
			}
			toast.success('Master category updated.');
			await goto('/admin/catalog/categories');
		} catch (e) {
			toast.error(e instanceof Error && e.message ? e.message : 'Could not update category.');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>Edit Master Category | KAZI SuperApp Admin</title>
</svelte:head>

{#if loading}
	<div class="flex items-center justify-center py-24 text-slate-400 gap-2 text-xs font-bold">
		<Loader2 class="h-4 w-4 animate-spin" />
		<span>Loading master category...</span>
	</div>
{:else if !category}
	<div class="mx-auto max-w-xl rounded-2xl border border-slate-200 bg-white p-8 text-center space-y-4">
		<div class="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-rose-50 text-rose-600">
			<AlertCircle class="h-6 w-6" />
		</div>
		<div>
			<h1 class="text-lg font-black text-slate-900">Master Category Not Found</h1>
			<p class="mt-1 text-xs text-slate-500">
				The category you are trying to edit may have been deleted or moved.
			</p>
		</div>
		<a href="/admin/catalog/categories">
			<Button variant="outline" class="rounded-xl text-xs font-bold gap-1.5">
				<ArrowLeft class="h-3.5 w-3.5" />
				<span>Back to Categories</span>
			</Button>
		</a>
	</div>
{:else}
	<GlobalCategoryForm
		mode="edit"
		initial={category}
		{allCategories}
		{verticalsTree}
		{saving}
		onsubmit={handleUpdate}
	/>
{/if}
