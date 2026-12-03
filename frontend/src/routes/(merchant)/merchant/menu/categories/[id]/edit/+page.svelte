<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../../../_components/MenuTabs.svelte';
	import CategoryForm from '../../../../_components/CategoryForm.svelte';
	import { fetchMenu, fetchCategoryTree, type MenuCategory, type CategoryTreeItem } from '../../../../_lib/menu';

	let category = $state<MenuCategory | null>(null);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let loading = $state(true);
	let saving = $state(false);

	const categoryId = page.params.id;

	onMount(async () => {
		const [data, tree] = await Promise.all([fetchMenu(), fetchCategoryTree()]);
		if (data) {
			category = data.find((c) => c.id === categoryId) ?? null;
		} else {
			toast.error(t('p4_toast_27f44e33'));
		}
		if (tree) categoryTree = tree;
		loading = false;
	});

	async function save(payload: { name: string; name_bn: string; sort_order: number; parent_id?: string }) {
		saving = true;
		try {
			const res = await api.put(`/restaurants/my/categories/${categoryId}`, {
			name: payload.name,
			name_bn: payload.name_bn,
			sort_order: payload.sort_order,
			parent_id: payload.parent_id || undefined,
		});
			if (res.success) {
				toast.success(t('p4_toast_a08e3f73'));
				await goto('/merchant/menu/categories');
			} else {
				toast.error(res.error || 'ক্যাটাগরি আপডেট করা যায়নি');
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
			href="/merchant/menu/categories"
			class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-800"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> ক্যাটাগরি লিস্টে ফিরে যান
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-2">
			ক্যাটাগরি এডিট করুন{category ? `: ${category.name}` : ''}
		</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-20 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if !category}
		<div class="p-14 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<p class="text-sm font-bold text-slate-800">ক্যাটাগরিটি পাওয়া যায়নি</p>
			<a href="/merchant/menu/categories" class="text-xs font-bold text-[#5B4DFF] hover:underline">
				ক্যাটাগরি লিস্টে ফিরে যান
			</a>
		</div>
	{:else}
		<CategoryForm
			initial={{ name: category.name, name_bn: category.name_bn, sort_order: category.sort_order, parent_id: category.parent_id || '' }}
			submitLabel="আপডেট করুন"
			{saving}
			parentOptions={categoryTree}
			editingId={categoryId}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu/categories')}
		/>
	{/if}
</div>
