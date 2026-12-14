<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../../_components/MenuTabs.svelte';
	import ProductForm, { type ProductTagSelection } from '../../../_components/ProductForm.svelte';
	import {
		fetchMenu,
		productToForm,
		UNCATEGORIZED_ID,
		type MenuCategory,
		type MenuItem
	} from '../../../_lib/menu';
	import { merchantStore } from '../../../_lib/merchant.svelte';

	let categories = $state<MenuCategory[]>([]);
	let item = $state<MenuItem | null>(null);
	let initialCuisineIds = $state<string[]>([]);
	let initialCategoryIds = $state<string[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const productId = page.params.id;

	let validCuisineIds = $state<Set<string>>(new Set());

	onMount(async () => {
		const [data, tagsRes, cuisinesRes] = await Promise.all([
			fetchMenu(),
			api
				.get<{ cuisine_ids: string[]; category_ids: string[] }>(
					`/restaurants/my/products/${productId}/tags`
				)
				.catch(() => null),
			api.get<Array<{ id: string }>>('/restaurants/cuisines').catch(() => null)
		]);
		if (cuisinesRes?.success && Array.isArray(cuisinesRes.data)) {
			validCuisineIds = new Set(cuisinesRes.data.map((c) => c.id));
		}
		if (data) {
			categories = data.filter((c) => c.id !== UNCATEGORIZED_ID);
			item = data.flatMap((c) => c.items).find((i) => i.id === productId) ?? null;
		} else {
			toast.error(t('p4_toast_78aca134'));
		}
		if (tagsRes?.data) {
			const rawCuisines = Array.isArray(tagsRes.data.cuisine_ids) ? tagsRes.data.cuisine_ids : [];
			initialCuisineIds =
				validCuisineIds.size > 0
					? rawCuisines.filter((id) => validCuisineIds.has(id))
					: rawCuisines;
			initialCategoryIds = Array.isArray(tagsRes.data.category_ids) ? tagsRes.data.category_ids : [];
		}
		loading = false;
	});

	async function save(payload: Record<string, unknown>, tags?: ProductTagSelection) {
		saving = true;
		try {
			const res = await api.put(`/restaurants/my/products/${productId}`, payload);
			if (res.success) {
				if (tags) {
					const cleanCuisineIds =
						validCuisineIds.size > 0
							? tags.cuisineIds.filter((id) => validCuisineIds.has(id))
							: tags.cuisineIds;
					const calls: Promise<unknown>[] = [
						api.put(`/restaurants/my/products/${productId}/cuisines`, { cuisine_ids: cleanCuisineIds })
					];
					if (tags.categoryIds.length > 0) {
						calls.push(
							api.put(`/restaurants/my/products/${productId}/categories`, {
								category_ids: tags.categoryIds,
								primary_id: tags.primaryCategoryId || tags.categoryIds[0]
							})
						);
					}
					await Promise.allSettled(calls);
				}
				toast.success(t('p4_toast_1c5310a6'));
				await goto('/merchant/menu');
			} else {
				toast.error(res.error || 'Could not save item');
			}
		} catch {
			toast.error(t('p4_toast_9f10adc3'));
		} finally {
			saving = false;
		}
	}
</script>

<div class="space-y-5">
	<div>
		<a
			href="/merchant/menu"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-foreground"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> Back to {merchantStore.terminology.itemPlural}
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight mt-2">
			Edit {merchantStore.terminology.itemSingular}{item ? `: ${item.name}` : ''}
		</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-24 text-center bg-background rounded-2xl border border-border/80">
			<div class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-muted-foreground">Loading...</p>
		</div>
	{:else if !item}
		<div class="p-14 rounded-2xl border border-border/80 bg-background text-center space-y-3 shadow-xs">
			<p class="text-sm font-bold text-foreground">{merchantStore.terminology.itemSingular} not found (it may have been deleted)</p>
			<a href="/merchant/menu" class="text-xs font-bold text-primary hover:underline">Back to {merchantStore.terminology.itemPlural}</a>
		</div>
	{:else}
		<ProductForm
			{categories}
			initial={productToForm(item)}
			{initialCuisineIds}
			{initialCategoryIds}
			submitLabel="Update"
			{saving}
			serviceSlugs={merchantStore.serviceSlugs}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu')}
		/>
	{/if}
</div>
