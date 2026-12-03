<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft } from 'lucide-svelte';
	import MenuTabs from '../../../_components/MenuTabs.svelte';
	import CategoryForm from '../../../_components/CategoryForm.svelte';
	import { fetchMenu, fetchCategoryTree, UNCATEGORIZED_ID, type CategoryTreeItem } from '../../../_lib/menu';

	let loading = $state(true);
	let saving = $state(false);
	let nextOrder = $state(1);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let initialParentId = $state('');

	onMount(async () => {
		const [data, tree] = await Promise.all([fetchMenu(), fetchCategoryTree()]);
		if (data) {
			const orders = data.filter((c) => c.id !== UNCATEGORIZED_ID).map((c) => c.sort_order);
			nextOrder = orders.length > 0 ? Math.max(...orders) + 1 : 1;
		}
		if (tree) categoryTree = tree;
		const params = new URLSearchParams(window.location.search);
		initialParentId = params.get('parent') || '';
		loading = false;
	});

	async function save(payload: { name: string; name_bn: string; sort_order: number; parent_id?: string }) {
		saving = true;
		try {
			const res = await api.post('/restaurants/my/categories', {
			name: payload.name,
			name_bn: payload.name_bn,
			sort_order: payload.sort_order,
			parent_id: payload.parent_id || undefined,
		});
			if (res.success) {
				toast.success(t('p4_toast_74790f66'));
				await goto('/merchant/menu/categories');
			} else {
				toast.error(res.error || 'ক্যাটাগরি তৈরি করা যায়নি');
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
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight mt-2">নতুন ক্যাটাগরি</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-20 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else}
		<CategoryForm
			initial={{ name: '', name_bn: '', sort_order: nextOrder, parent_id: initialParentId }}
			submitLabel="তৈরি করুন"
			{saving}
			parentOptions={categoryTree}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu/categories')}
		/>
	{/if}
</div>
