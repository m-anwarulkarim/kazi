<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../_components/MenuTabs.svelte';
	import ProductForm, { type ProductTagSelection } from '../../_components/ProductForm.svelte';
	import { emptyProductForm, fetchMenu, UNCATEGORIZED_ID, type MenuCategory } from '../../_lib/menu';

	let categories = $state<MenuCategory[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const presetCategory = page.url.searchParams.get('category') ?? '';
	let initial = $derived(emptyProductForm(presetCategory || categories[0]?.id || ''));

	onMount(async () => {
		const data = await fetchMenu();
		if (data) {
			categories = data.filter((c) => c.id !== UNCATEGORIZED_ID);
		} else {
			toast.error(i18n.isBangla ? 'ক্যাটাগরি লোড করতে সমস্যা হয়েছে' : 'Failed to load categories');
		}
		loading = false;
	});

	async function save(payload: Record<string, unknown>, tags?: ProductTagSelection) {
		saving = true;
		try {
			const res = await api.post<{ id?: string; data?: { id?: string } }>('/restaurants/my/products', payload);
			if (res.success) {
				const createdId = res.data?.id || (res as any)?.id;
				if (createdId && tags) {
					const calls: Promise<unknown>[] = [];
					if (tags.cuisineIds.length > 0) {
						calls.push(api.put(`/restaurants/my/products/${createdId}/cuisines`, { cuisine_ids: tags.cuisineIds }));
					}
					if (tags.categoryIds.length > 0) {
						calls.push(
							api.put(`/restaurants/my/products/${createdId}/categories`, {
								category_ids: tags.categoryIds,
								primary_id: tags.primaryCategoryId || tags.categoryIds[0]
							})
						);
					}
					if (calls.length > 0) await Promise.allSettled(calls);
				}
				toast.success(i18n.isBangla ? 'নতুন আইটেম মেনুতে যোগ হয়েছে!' : 'New item added to menu!');
				await goto('/merchant/menu');
			} else {
				toast.error(res.error || (i18n.isBangla ? 'আইটেম সংরক্ষণ করা যায়নি' : 'Could not save item'));
			}
		} catch {
			toast.error(i18n.isBangla ? 'সার্ভার ত্রুটি' : 'Server error');
		} finally {
			saving = false;
		}
	}
</script>

<div class="space-y-5">
	<div>
		<a
			href="/merchant/menu"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-800"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> {i18n.isBangla ? 'মেনুতে ফিরে যান' : 'Back to Menu'}
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-2">{i18n.isBangla ? 'নতুন ডিশ যোগ করুন' : 'Add New Dish'}</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">{i18n.isBangla ? 'লোড হচ্ছে...' : 'Loading...'}</p>
		</div>
	{:else}
		<ProductForm
			{categories}
			{initial}
			submitLabel={i18n.isBangla ? 'মেনুতে যোগ করুন' : 'Add to Menu'}
			{saving}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu')}
		/>
	{/if}
</div>
