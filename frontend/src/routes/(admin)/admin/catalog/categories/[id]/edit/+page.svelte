<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { formatNumber, i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import ImageUploadField from '$lib/components/admin/category-tree/image-upload-field.svelte';
	import { buildTree, descendantIds, pathLabels } from '$lib/utils/category-tree';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Save,
		XCircle,
		Trash2,
		RefreshCw,
		Package,
		ExternalLink,
		AlertTriangle,
		GitBranch,
		Lock
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	interface CategoryData {
		id: string;
		merchant_id: string;
		parent_id?: string | null;
		name: string;
		name_bn?: string;
		slug?: string;
		icon_url?: string;
		sort_order: number;
		is_active: boolean;
		created_by_role?: string;
		is_locked_by_admin?: boolean;
		products?: Array<{ id: string; name: string }>;
		merchant?: {
			id: string;
			business_name: string;
		};
	}

	let categoryId = $derived(page.params.id);

	let loading = $state(true);
	let saving = $state(false);
	let deleting = $state(false);
	let deleteModalOpen = $state(false);
	let stores = $state<StoreItem[]>([]);
	let allCategories = $state<CategoryData[]>([]);
	let category = $state<CategoryData | null>(null);

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let parentId = $state<string>('');
	let iconUrl = $state<string>('');
	let sortOrder = $state<number>(0);
	let isActive = $state(true);
	let isLockedByAdmin = $state(false);

	let productCount = $derived(category?.products ? category.products.length : 0);
	let directChildCount = $derived(
		allCategories.filter((c) => c.parent_id === categoryId).length
	);
	let merchantChangedWithProducts = $derived(
		Boolean(
			category &&
				merchantId &&
				merchantId !== category.merchant_id &&
				(productCount > 0 || directChildCount > 0)
		)
	);

	let storeParentOptions = $derived.by(() => {
		if (!merchantId) return [];
		const scoped = allCategories.filter((c) => c.merchant_id === merchantId);
		const tree = buildTree(scoped);
		const findNode = (nodes: typeof tree): (typeof tree)[number] | undefined => {
			for (const n of nodes) {
				if (n.id === categoryId) return n;
				const sub = findNode(n.children ?? []);
				if (sub) return sub;
			}
			return undefined;
		};
		const blocked = descendantIds(findNode(tree));
		blocked.add(categoryId || '');
		const labels = pathLabels(tree, (n) => (i18n.isBangla ? n.name_bn || n.name : n.name));
		return Array.from(labels.entries())
			.filter(([id]) => !blocked.has(id))
			.map(([id, label]) => ({ id, label }));
	});

	function handleStoreChange() {
		if (parentId && !allCategories.some((c) => c.id === parentId && c.merchant_id === merchantId)) {
			parentId = '';
		}
	}

	async function loadData() {
		try {
			loading = true;
			const [catRes, storeRes, allCatRes] = await Promise.all([
				api.get<CategoryData>(`/admin/catalog/categories/${categoryId}`),
				api.get<StoreItem[]>('/admin/stores'),
				api.get<CategoryData[]>('/admin/catalog/categories')
			]);

			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
			}
			if (allCatRes.success && allCatRes.data) {
				allCategories = allCatRes.data;
			}

			if (catRes.success && catRes.data) {
				category = catRes.data;
				name = category.name || '';
				nameBn = category.name_bn || '';
				merchantId = category.merchant_id || '';
				parentId = category.parent_id || '';
				iconUrl = category.icon_url || '';
				sortOrder = category.sort_order ?? 0;
				isActive = category.is_active ?? true;
				isLockedByAdmin = category.is_locked_by_admin ?? false;
			} else {
				toast.error(catRes.error || 'Category data not found');
			}
		} catch {
			toast.error(t('p4_toast_7ebd47fe'));
		} finally {
			loading = false;
		}
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			toast.error(t('p4_toast_82ee0ba0'));
			return;
		}
		if (!merchantId) {
			toast.error(t('p4_toast_3fba4c33'));
			return;
		}

		try {
			saving = true;
			const payload = {
				merchant_id: merchantId,
				parent_id: parentId || null,
				name: name.trim(),
				name_bn: nameBn.trim() || undefined,
				icon_url: iconUrl.trim(),
				sort_order: Math.max(0, Number(sortOrder) || 0),
				is_active: Boolean(isActive),
				is_locked_by_admin: Boolean(isLockedByAdmin)
			};

			const res = await api.put(`/admin/catalog/categories/${categoryId}`, payload);
			if (res.success) {
				toast.success(t('p4_toast_545dc3c7'));
				goto('/admin/catalog/categories');
			} else {
				toast.error(res.error || 'Update failed');
			}
		} catch {
			toast.error(t('p4_toast_144f9725'));
		} finally {
			saving = false;
		}
	}

	function openDeleteModal() {
		if (!category) return;
		deleteModalOpen = true;
	}

	function closeDeleteModal() {
		if (deleting) return;
		deleteModalOpen = false;
	}

	async function confirmDelete() {
		if (!category) return;

		try {
			deleting = true;
			const res = await api.delete(`/admin/catalog/categories/${categoryId}`);
			if (res.success) {
				toast.success(t('p4_toast_d5bd5e31'));
				deleteModalOpen = false;
				goto('/admin/catalog/categories');
			} else {
				toast.error(res.error || 'Could not delete');
			}
		} catch {
			toast.error(t('p4_toast_af1428f8'));
		} finally {
			deleting = false;
		}
	}

	function handleWindowKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && deleteModalOpen) {
			closeDeleteModal();
		}
	}

	onMount(() => {
		loadData();
	});
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<svelte:head>
	<title>{name ? `${name} এডিট করুন` : 'ক্যাটাগরি এডিট'} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-4xl mx-auto pb-12">
	<!-- Page Header -->
	<div
		class="flex items-center justify-between pb-4 border-b border-slate-200 dark:border-slate-800"
	>
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/categories">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 hover:text-slate-900 dark:hover:text-white h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1
					class="text-xl lg:text-2xl font-black text-slate-900 dark:text-slate-100 tracking-tight flex items-center gap-2"
				>
					<Layers class="w-6 h-6 text-[#5B4DFF]" />
					<span>ক্যাটাগরি এডিট করুন (Edit Category)</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					নাম, প্যারেন্ট ট্রি, আইকন, স্টোর ম্যাপিং ও অ্যাডমিন সুরক্ষা পরিবর্তন করুন
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			{#if category?.is_locked_by_admin}
				<Badge
					variant="outline"
					class="bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200 dark:border-amber-500/30 text-xs font-bold gap-1"
				>
					<Lock class="w-3 h-3" /> অ্যাডমিন লকড
				</Badge>
			{/if}
			{#if category}
				<Badge
					variant="outline"
					class={category.is_active
						? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200 dark:border-emerald-500/30 text-xs font-bold'
						: 'bg-rose-50 dark:bg-rose-500/15 text-rose-700 dark:text-rose-300 border-rose-200 dark:border-rose-500/30 text-xs font-bold'}
				>
					{category.is_active ? 'সক্রিয় (Active)' : 'নিষ্ক্রিয় (Inactive)'}
				</Badge>
			{/if}
		</div>
	</div>

	{#if loading}
		<div class="text-center py-24 text-slate-400 dark:text-slate-500">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto mb-3 text-[#5B4DFF]" />
			<p class="font-bold text-slate-600 dark:text-slate-300 text-sm">
				ক্যাটাগরি ডাটা লোড হচ্ছে...
			</p>
			<p class="text-xs text-slate-400 dark:text-slate-500 mt-1">
				অনুগ্রহ করে কয়েক সেকেন্ড অপেক্ষা করুন
			</p>
		</div>
	{:else if !category}
		<Card
			class="rounded-2xl border-rose-200 dark:border-rose-500/30 bg-rose-50/40 dark:bg-rose-500/10 p-8 text-center"
		>
			<XCircle class="w-10 h-10 text-rose-500 mx-auto mb-2" />
			<h2 class="text-base font-bold text-slate-900 dark:text-slate-100">
				ক্যাটাগরি পাওয়া যায়নি
			</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
				অনুরোধকৃত ক্যাটাগরি আইডি পাওয়া যায়নি বা ইতিমধ্যে মুছে ফেলা হয়েছে।
			</p>
			<a href="/admin/catalog/categories" class="mt-4 inline-block">
				<Button
					class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs cursor-pointer"
				>
					ক্যাটাগরি তালিকায় ফিরে যান
				</Button>
			</a>
		</Card>
	{:else}
		<!-- Edit Form Layout -->
		<form onsubmit={handleSubmit} class="grid grid-cols-1 md:grid-cols-3 gap-6">
			<!-- Left Column: Primary Details (2 Cols) -->
			<div class="md:col-span-2 space-y-6">
				<Card
					class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
				>
					<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
						<CardTitle
							class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2"
						>
							<Layers class="w-4 h-4 text-[#5B4DFF]" />
							<span>ক্যাটাগরির বিবরণ ও ট্রি স্ট্রাকচার</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label
								for="category-store"
								class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
							>
								সংযুক্ত রেস্তোরাঁ / স্টোর (Store Mapping) *
							</label>
							<select
								id="category-store"
								bind:value={merchantId}
								onchange={handleStoreChange}
								class="w-full h-11 px-3.5 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-800 dark:text-slate-100 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
								required
							>
								<option value="" disabled>স্টোর নির্বাচন করুন</option>
								{#each stores as store (store.id)}
									<option value={store.id}>{store.business_name}</option>
								{/each}
							</select>

							{#if merchantChangedWithProducts}
								<div
									class="mt-3 rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/35 p-3 flex items-start gap-2.5 text-xs text-amber-800 dark:text-amber-200"
								>
									<AlertTriangle
										class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5"
									/>
									<div class="leading-relaxed">
										<span class="font-bold">
											সতর্কতা: স্টোর পরিবর্তন করলে সাব-ক্যাটাগরি ও সংযুক্ত প্রোডাক্টগুলোও নতুন স্টোরে স্থানান্তর হবে
										</span>
										<span class="block text-[11px] text-amber-700/90 dark:text-amber-300/90 mt-0.5">
											প্রোডাক্ট: {formatNumber(productCount)}টি • সাব-ক্যাটাগরি: {formatNumber(directChildCount)}টি
										</span>
									</div>
								</div>
							{/if}
						</div>

						<div>
							<label
								for="parent-select"
								class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5 mb-1.5"
							>
								<GitBranch class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>প্যারেন্ট ক্যাটাগরি</span>
							</label>
							<select
								id="parent-select"
								bind:value={parentId}
								class="w-full h-11 px-3.5 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-800 dark:text-slate-100 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							>
								<option value="">— রুট ক্যাটাগরি (শীর্ষ স্তর) —</option>
								{#each storeParentOptions as opt (opt.id)}
									<option value={opt.id}>{opt.label}</option>
								{/each}
							</select>
							<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
								নিজের বা নিজের সাব-ক্যাটাগরির ভেতরে নেস্ট করা স্বয়ংক্রিয়ভাবে ব্লক করা হয়েছে
							</p>
						</div>

						<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
							<div>
								<label
									for="category-name"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
								>
									ক্যাটাগরির নাম (English) *
								</label>
								<Input
									id="category-name"
									bind:value={name}
									placeholder="e.g. Traditional Biryani, Fast Food"
									class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
									required
								/>
							</div>

							<div>
								<label
									for="category-name-bn"
									class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
								>
									ক্যাটাগরির নাম (বাংলা)
								</label>
								<Input
									id="category-name-bn"
									bind:value={nameBn}
									placeholder="যেমন: ঐতিহ্যবাহী বিরিয়ানি, ফাস্ট ফুড"
									class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
								/>
							</div>
						</div>

						<div class="pt-1">
							<ImageUploadField
								id="category-icon"
								label="ক্যাটাগরি আইকন বা ছবি (ঐচ্ছিক)"
								bind:value={iconUrl}
								folder="categories"
								isBn={i18n.isBangla}
							/>
						</div>
					</CardContent>
				</Card>

				<!-- Attached Products Card -->
				<Card
					class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
				>
					<CardHeader
						class="p-5 border-b border-slate-100 dark:border-slate-800 flex flex-row items-center justify-between"
					>
						<CardTitle
							class="text-xs font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2"
						>
							<Package class="w-4 h-4 text-slate-600 dark:text-slate-400" />
							<span>সংযুক্ত প্রোডাক্ট ({formatNumber(productCount)} টি)</span>
						</CardTitle>

						<a
							href="/admin/catalog/products"
							class="text-[11px] font-bold text-[#5B4DFF] dark:text-indigo-400 hover:underline flex items-center gap-1"
						>
							<span>প্রোডাক্ট ক্যাটালগে দেখুন</span>
							<ExternalLink class="w-3 h-3" />
						</a>
					</CardHeader>
					<CardContent class="p-5">
						{#if category.products && category.products.length > 0}
							<div
								class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-48 overflow-y-auto pr-1"
							>
								{#each category.products as prod (prod.id)}
									<div
										class="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-100 dark:border-slate-700/80 flex items-center justify-between text-xs"
									>
										<span
											class="font-bold text-slate-800 dark:text-slate-200 truncate mr-2"
										>
											{prod.name}
										</span>
										<a
											href="/admin/catalog/products/{prod.id}/edit"
											class="text-[10px] font-semibold text-indigo-600 dark:text-indigo-400 hover:text-indigo-800 dark:hover:text-indigo-300 shrink-0"
										>
											এডিট
										</a>
									</div>
								{/each}
							</div>
						{:else}
							<div class="py-6 text-center text-slate-400 dark:text-slate-500 text-xs">
								<Package
									class="w-7 h-7 mx-auto mb-1.5 text-slate-300 dark:text-slate-600"
								/>
								<p class="font-medium">
									বর্তমানে এই ক্যাটাগরিতে কোনো প্রোডাক্ট যুক্ত নেই
								</p>
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>

			<!-- Right Column: Settings & Actions (1 Col) -->
			<div class="space-y-6">
				<Card
					class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
				>
					<CardHeader class="p-5 border-b border-slate-100 dark:border-slate-800">
						<CardTitle class="text-xs font-bold text-slate-900 dark:text-slate-100">
							ডিসপ্লে ও সুরক্ষা সেটিংস
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<div>
							<label
								for="sort-order"
								class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1"
							>
								সাজানোর ক্রম (Sort Order)
							</label>
							<Input
								id="sort-order"
								type="number"
								bind:value={sortOrder}
								min="0"
								class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-bold focus-visible:ring-[#5B4DFF]"
							/>
							<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">
								ছোট সংখ্যা আগে প্রদর্শিত হবে (যেমন: 0, 1, 2...)
							</p>
						</div>

						<div class="pt-3 border-t border-slate-100 dark:border-slate-800">
							<div class="flex items-center justify-between gap-3">
								<div>
									<p class="text-xs font-bold text-slate-800 dark:text-slate-200">
										ক্যাটাগরি স্ট্যাটাস
									</p>
									<p class="text-[11px] text-slate-500 dark:text-slate-400">
										{isActive ? 'গ্রাহকদের কাছে দৃশ্যমান' : 'সাময়িকভাবে লুকানো'}
									</p>
								</div>
								<Switch bind:checked={isActive} />
							</div>
						</div>

						<div class="pt-3 border-t border-slate-100 dark:border-slate-800">
							<div class="flex items-center justify-between gap-3">
								<div>
									<p class="text-xs font-bold text-slate-800 dark:text-slate-200 flex items-center gap-1.5">
										<Lock class="w-3.5 h-3.5 text-amber-500" />
										<span>অ্যাডমিন লক</span>
									</p>
									<p class="text-[11px] text-slate-500 dark:text-slate-400">
										মার্চেন্ট এটি এডিট/ডিলিট করতে পারবে না
									</p>
								</div>
								<Switch bind:checked={isLockedByAdmin} />
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Save Action Card -->
				<Card
					class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900 p-5 space-y-3"
				>
					<Button
						type="submit"
						disabled={saving}
						class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-11 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center justify-center gap-2 cursor-pointer transition-all"
					>
						{#if saving}
							<RefreshCw class="w-4 h-4 animate-spin" />
							<span>সংরক্ষণ করা হচ্ছে...</span>
						{:else}
							<Save class="w-4 h-4" />
							<span>পরিবর্তন সংরক্ষণ করুন</span>
						{/if}
					</Button>

					<a href="/admin/catalog/categories" class="block">
						<Button
							type="button"
							variant="outline"
							class="w-full rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-200 hover:text-slate-900 dark:hover:text-white h-10 text-xs font-bold cursor-pointer"
						>
							বাতিল করুন
						</Button>
					</a>

					<div class="pt-3 border-t border-slate-100 dark:border-slate-800">
						<Button
							type="button"
							variant="outline"
							onclick={openDeleteModal}
							disabled={deleting}
							class="w-full rounded-xl border-rose-200 dark:border-rose-500/30 bg-rose-50/50 dark:bg-rose-500/10 hover:bg-rose-50 dark:hover:bg-rose-500/20 text-rose-600 dark:text-rose-400 hover:text-rose-700 dark:hover:text-rose-300 h-10 text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer"
						>
							<Trash2 class="w-3.5 h-3.5 {deleting ? 'animate-spin' : ''}" />
							<span>ক্যাটাগরি মুছে ফেলুন</span>
						</Button>
					</div>
				</Card>
			</div>
		</form>
	{/if}
</div>

<!-- In-App Delete Confirmation Modal -->
{#if deleteModalOpen && category}
	<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
		<button
			type="button"
			aria-label="মডাল বন্ধ করুন"
			class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
			onclick={closeDeleteModal}
		></button>

		<div
			role="dialog"
			aria-modal="true"
			aria-labelledby="edit-delete-modal-title"
			class="relative z-10 w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div class="p-6 space-y-4">
				<div class="flex items-start gap-3.5">
					<div
						class="w-11 h-11 rounded-2xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
					>
						<AlertTriangle class="w-5 h-5" />
					</div>
					<div class="min-w-0 flex-1">
						<h2
							id="edit-delete-modal-title"
							class="text-base font-black text-slate-900 dark:text-slate-100"
						>
							ক্যাটাগরি মুছে ফেলবেন?
						</h2>
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-1 leading-relaxed">
							আপনি কি নিশ্চিতভাবে
							<span class="font-bold text-slate-900 dark:text-slate-100">
								"{category.name_bn || category.name}"
							</span>
							মুছে ফেলতে চান? এই কাজটি আর ফিরিয়ে আনা যাবে না।
						</p>
					</div>
				</div>

				{#if directChildCount > 0 || productCount > 0}
					<div
						class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-3 text-xs text-amber-800 dark:text-amber-300 font-medium space-y-1"
					>
						{#if directChildCount > 0}
							<p>
								এই ক্যাটাগরির অধীনে <strong>{formatNumber(directChildCount)}টি সাব-ক্যাটাগরি</strong> আছে — সেগুলো নিরাপদে এক ধাপ উপরে প্রমোট হয়ে যাবে।
							</p>
						{/if}
						{#if productCount > 0}
							<p>
								সংযুক্ত <strong>{formatNumber(productCount)}টি প্রোডাক্ট</strong> নিরাপদে আনক্যাটাগরাইজড হয়ে থাকবে, কোনো প্রোডাক্ট মুছে যাবে না।
							</p>
						{/if}
					</div>
				{/if}

				<div class="flex items-center justify-end gap-2.5 pt-2">
					<Button
						type="button"
						variant="outline"
						onclick={closeDeleteModal}
						disabled={deleting}
						class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-4 text-xs font-bold cursor-pointer"
					>
						বাতিল করুন
					</Button>
					<Button
						type="button"
						onclick={confirmDelete}
						disabled={deleting}
						class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white h-10 px-4 text-xs font-bold flex items-center gap-1.5 cursor-pointer"
					>
						{#if deleting}
							<RefreshCw class="w-3.5 h-3.5 animate-spin" />
							<span>মুছে ফেলা হচ্ছে...</span>
						{:else}
							<Trash2 class="w-3.5 h-3.5" />
							<span>হ্যাঁ, মুছে ফেলুন</span>
						{/if}
					</Button>
				</div>
			</div>
		</div>
	</div>
{/if}
