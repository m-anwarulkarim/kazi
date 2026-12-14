<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Lock } from 'lucide-svelte';
	import MenuTabs from '../../../_components/MenuTabs.svelte';
	import CategoryForm from '../../../_components/CategoryForm.svelte';
	import {
		fetchMenu,
		fetchCategoryTree,
		fetchCategoryPolicy,
		DEFAULT_MERCHANT_CATEGORY_POLICY,
		UNCATEGORIZED_ID,
		type CategoryTreeItem,
		type MerchantCategoryPolicy
	} from '../../../_lib/menu';

	let loading = $state(true);
	let saving = $state(false);
	let nextOrder = $state(1);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let policy = $state<MerchantCategoryPolicy>({ ...DEFAULT_MERCHANT_CATEGORY_POLICY });
	let initialParentId = $state('');

	onMount(async () => {
		const params = new URLSearchParams(window.location.search);
		const qParent = params.get('parent') || '';

		const [data, tree, pol] = await Promise.all([
			fetchMenu(),
			fetchCategoryTree(),
			fetchCategoryPolicy()
		]);
		if (data) {
			const orders = data.filter((c) => c.id !== UNCATEGORIZED_ID).map((c) => c.sort_order);
			nextOrder = orders.length > 0 ? Math.max(...orders) + 1 : 1;
		}
		if (tree) categoryTree = tree;
		policy = pol;
		initialParentId = qParent || (!pol.can_create_root && tree?.length ? tree[0].id : '');
		loading = false;
	});

	async function save(payload: {
		name: string;
		name_bn: string;
		sort_order: number;
		parent_id?: string | null;
		icon_url?: string;
		is_active: boolean;
		slug?: string;
		meta_title?: string;
		meta_description?: string;
		meta_keywords?: string[];
	}) {
		saving = true;
		try {
			const res = await api.post<{ id?: string }>('/restaurants/my/categories', {
				name: payload.name,
				name_bn: payload.name_bn,
				sort_order: payload.sort_order,
				parent_id: payload.parent_id || undefined,
				icon_url: payload.icon_url || undefined,
				slug: payload.slug || undefined,
				meta_title: payload.meta_title || undefined,
				meta_description: payload.meta_description || undefined,
				meta_keywords: payload.meta_keywords ?? []
			});
			if (res.success) {
				if (!payload.is_active && res.data?.id) {
					await api.put(`/restaurants/my/categories/${res.data.id}`, { is_active: false });
				}
				toast.success(t('p4_toast_74790f66'));
				await goto('/merchant/menu/categories');
			} else {
				toast.error(res.error || 'Could not create category');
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
			class="inline-flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-foreground dark:hover:text-muted-foreground"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> Back to Categories
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-foreground tracking-tight mt-2">
			{policy.can_create_root && !initialParentId ? 'New Category' : 'New Subcategory'}
		</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-20 text-center bg-background rounded-2xl border border-border/80">
			<div class="w-10 h-10 border-4 border-primary border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if policy.effective_mode === 'read_only'}
		<div
			class="max-w-xl p-10 rounded-2xl border border-amber-200 dark:border-amber-500/30 bg-amber-50/70 dark:bg-amber-500/10 text-center space-y-3"
		>
			<Lock class="w-10 h-10 text-amber-600 dark:text-amber-400 mx-auto" />
			<p class="text-base font-bold text-foreground">
				Category creation is currently disabled
			</p>
			<p class="text-xs text-muted-foreground">
				Per admin policy, this store's category structure is managed by the admin. You can still add items to existing categories.
			</p>
			<Button
				size="sm"
				variant="outline"
				onclick={() => goto('/merchant/menu/categories')}
				class="rounded-xl text-xs font-bold cursor-pointer"
			>
				Back to Categories
			</Button>
		</div>
	{:else}
		<CategoryForm
			initial={{
				name: '',
				name_bn: '',
				sort_order: nextOrder,
				parent_id: initialParentId,
				icon_url: '',
				is_active: true
			}}
			submitLabel="Create"
			{saving}
			parentOptions={categoryTree}
			canCreateRoot={policy.can_create_root}
			allowIconUpload={policy.allow_icon_upload}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu/categories')}
		/>
	{/if}
</div>
