<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Lock } from 'lucide-svelte';
	import MenuTabs from '../../../../_components/MenuTabs.svelte';
	import CategoryForm from '../../../../_components/CategoryForm.svelte';
	import {
		fetchMenu,
		fetchCategoryTree,
		fetchCategoryPolicy,
		findCategoryInTree,
		isMerchantCategoryProtected,
		DEFAULT_MERCHANT_CATEGORY_POLICY,
		NIL_UUID,
		type MenuCategory,
		type CategoryTreeItem,
		type MerchantCategoryPolicy
	} from '../../../../_lib/menu';

	let category = $state<MenuCategory | null>(null);
	let categoryTree = $state<CategoryTreeItem[]>([]);
	let policy = $state<MerchantCategoryPolicy>({ ...DEFAULT_MERCHANT_CATEGORY_POLICY });
	let loading = $state(true);
	let saving = $state(false);

	const categoryId = page.params.id;

	let isProtected = $derived(
		category ? isMerchantCategoryProtected(category, policy) : false
	);

	onMount(async () => {
		const [data, tree, pol] = await Promise.all([
			fetchMenu(),
			fetchCategoryTree(),
			fetchCategoryPolicy()
		]);
		policy = pol;
		if (tree) categoryTree = tree;

		const fromMenu = data?.find((c) => c.id === categoryId) ?? null;
		const fromTree = tree && categoryId ? findCategoryInTree(tree, categoryId) : null;

		if (fromTree) {
			category = {
				id: fromTree.id,
				restaurant_id: fromTree.merchant_id,
				parent_id: fromTree.parent_id ?? null,
				name: fromTree.name,
				name_bn: fromTree.name_bn || fromMenu?.name_bn || '',
				slug: fromTree.slug,
				icon_url: fromTree.icon_url || fromMenu?.icon_url || '',
				sort_order: fromTree.sort_order ?? fromMenu?.sort_order ?? 0,
				is_active: fromTree.is_active ?? true,
				created_by_role: fromTree.created_by_role,
				is_locked_by_admin: fromTree.is_locked_by_admin ?? false,
				items: fromMenu?.items ?? []
			};
		} else if (fromMenu) {
			category = fromMenu;
		} else if (!data) {
			toast.error(t('p4_toast_27f44e33'));
		}

		loading = false;
	});

	async function save(payload: {
		name: string;
		name_bn: string;
		sort_order: number;
		parent_id?: string | null;
		icon_url?: string;
		is_active: boolean;
	}) {
		saving = true;
		try {
			const res = await api.put(`/restaurants/my/categories/${categoryId}`, {
				name: payload.name,
				name_bn: payload.name_bn,
				sort_order: payload.sort_order,
				parent_id: payload.parent_id ? payload.parent_id : NIL_UUID,
				icon_url: payload.icon_url ?? '',
				is_active: payload.is_active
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
			class="inline-flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
		>
			<ArrowLeft class="w-3.5 h-3.5" /> ক্যাটাগরি লিস্টে ফিরে যান
		</a>
		<h1 class="text-xl sm:text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight mt-2">
			ক্যাটাগরি এডিট করুন{category ? `: ${category.name}` : ''}
		</h1>
	</div>

	<MenuTabs />

	{#if loading}
		<div class="py-20 text-center bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto"></div>
		</div>
	{:else if !category}
		<div class="p-14 rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 text-center space-y-3 shadow-xs">
			<p class="text-sm font-bold text-slate-800 dark:text-slate-100">ক্যাটাগরিটি পাওয়া যায়নি</p>
			<a href="/merchant/menu/categories" class="text-xs font-bold text-[#5B4DFF] hover:underline">
				ক্যাটাগরি লিস্টে ফিরে যান
			</a>
		</div>
	{:else if isProtected}
		<div
			class="max-w-xl p-10 rounded-2xl border border-amber-200 dark:border-amber-500/30 bg-amber-50/70 dark:bg-amber-500/10 text-center space-y-3"
		>
			<Lock class="w-10 h-10 text-amber-600 dark:text-amber-400 mx-auto" />
			<p class="text-base font-bold text-slate-900 dark:text-slate-100">
				এই ক্যাটাগরিটি অ্যাডমিন দ্বারা সুরক্ষিত
			</p>
			<p class="text-xs text-slate-600 dark:text-slate-300">
				অ্যাডমিন নির্ধারিত বা লক করা রুট ক্যাটাগরি এডিট করা যায় না। তবে আপনি এর অধীনে নতুন সাব-ক্যাটাগরি বা ডিশ যোগ করতে পারবেন।
			</p>
			<div class="flex items-center justify-center gap-2 pt-1">
				<Button
					size="sm"
					variant="outline"
					onclick={() => goto('/merchant/menu/categories')}
					class="rounded-xl text-xs font-bold cursor-pointer"
				>
					তালিকায় ফিরে যান
				</Button>
				{#if policy.can_create_subcategory}
					<Button
						size="sm"
						onclick={() => goto(`/merchant/menu/categories/new?parent=${category?.id}`)}
						class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white text-xs font-bold cursor-pointer"
					>
						এর অধীনে সাব-ক্যাটাগরি বানান
					</Button>
				{/if}
			</div>
		</div>
	{:else}
		<CategoryForm
			initial={{
				name: category.name,
				name_bn: category.name_bn,
				sort_order: category.sort_order,
				parent_id: category.parent_id || '',
				icon_url: category.icon_url || '',
				is_active: category.is_active ?? true
			}}
			submitLabel="আপডেট করুন"
			{saving}
			parentOptions={categoryTree}
			editingId={categoryId}
			canCreateRoot={policy.can_create_root}
			allowIconUpload={policy.allow_icon_upload}
			onsubmit={save}
			oncancel={() => goto('/merchant/menu/categories')}
		/>
	{/if}
</div>
