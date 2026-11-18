<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		ArrowLeft,
		Layers,
		Save,
		Store,
		CheckCircle2,
		XCircle,
		Trash2,
		RefreshCw,
		Package,
		ExternalLink
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	interface CategoryData {
		id: string;
		merchant_id: string;
		name: string;
		name_bn?: string;
		sort_order: number;
		is_active: boolean;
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
	let stores = $state<StoreItem[]>([]);
	let category = $state<CategoryData | null>(null);

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let sortOrder = $state<number>(0);
	let isActive = $state(true);

	async function loadData() {
		try {
			loading = true;
			const [catRes, storeRes] = await Promise.all([
				api.get<CategoryData>(`/admin/catalog/categories/${categoryId}`),
				api.get<StoreItem[]>('/admin/stores')
			]);

			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
			}

			if (catRes.success && catRes.data) {
				category = catRes.data;
				name = category.name || '';
				nameBn = category.name_bn || '';
				merchantId = category.merchant_id || '';
				sortOrder = category.sort_order ?? 0;
				isActive = category.is_active ?? true;
			} else {
				toast.error(catRes.error || 'ক্যাটাগরি ডাটা খুঁজে পাওয়া যায়নি');
			}
		} catch (err) {
			toast.error('তথ্য লোড করার সময় সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			toast.error('ক্যাটাগরির নাম (English) আবশ্যক');
			return;
		}
		if (!merchantId) {
			toast.error('অনুগ্রহ করে সংশ্লিষ্ট স্টোর নির্বাচন করুন');
			return;
		}

		try {
			saving = true;
			const payload = {
				merchant_id: merchantId,
				name: name.trim(),
				name_bn: nameBn.trim() || undefined,
				sort_order: Number(sortOrder) || 0,
				is_active: Boolean(isActive)
			};

			const res = await api.put(`/admin/catalog/categories/${categoryId}`, payload);
			if (res.success) {
				toast.success('ক্যাটাগরি তথ্য সফলভাবে আপডেট হয়েছে!');
				goto('/admin/catalog/categories');
			} else {
				toast.error(res.error || 'আপডেট ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	async function handleDelete() {
		if (!category) return;
		const productCount = category.products ? category.products.length : 0;
		const confirmMsg =
			productCount > 0
				? `সতর্কতা: এই ক্যাটাগরিতে ${productCount}টি প্রোডাক্ট যুক্ত আছে!\nআপনি কি নিশ্চিতভাবে এই ক্যাটাগরিটি মুছে ফেলতে চান?`
				: `আপনি কি নিশ্চিতভাবে "${category.name_bn || category.name}" মুছে ফেলতে চান?`;

		if (!confirm(confirmMsg)) return;

		try {
			deleting = true;
			const res = await api.delete(`/admin/catalog/categories/${categoryId}`);
			if (res.success) {
				toast.success('ক্যাটাগরি সফলভাবে মুছে ফেলা হয়েছে');
				goto('/admin/catalog/categories');
			} else {
				toast.error(res.error || 'মুছে ফেলা সম্ভব হয়নি');
			}
		} catch (err) {
			toast.error('ডিলিট করার সময় ত্রুটি হয়েছে');
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		loadData();
	});
</script>

<svelte:head>
	<title>{name ? `${name} এডিট করুন` : 'ক্যাটাগরি এডিট'} | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-4xl mx-auto pb-12">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/categories">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Layers class="w-6 h-6 text-[#5B4DFF]" />
					<span>ক্যাটাগরি এডিট করুন (Edit Category)</span>
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					ক্যাটাগরি নাম, ভাষা, স্টোর অ্যাসাইনমেন্ট ও ক্রম পরিবর্তন
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			{#if category}
				<Badge
					variant="outline"
					class={category.is_active
						? 'bg-emerald-50 text-emerald-700 border-emerald-200 text-xs font-bold'
						: 'bg-rose-50 text-rose-700 border-rose-200 text-xs font-bold'}
				>
					{category.is_active ? 'সক্রিয় (Active)' : 'নিষ্ক্রিয় (Inactive)'}
				</Badge>
			{/if}
		</div>
	</div>

	{#if loading}
		<div class="text-center py-24 text-slate-400">
			<RefreshCw class="w-8 h-8 animate-spin mx-auto mb-3 text-[#5B4DFF]" />
			<p class="font-bold text-slate-600 text-sm">ক্যাটাগরি ডাটা লোড হচ্ছে...</p>
			<p class="text-xs text-slate-400 mt-1">অনুগ্রহ করে কয়েক সেকেন্ড অপেক্ষা করুন</p>
		</div>
	{:else if !category}
		<Card class="rounded-2xl border-rose-200 bg-rose-50/40 p-8 text-center">
			<XCircle class="w-10 h-10 text-rose-500 mx-auto mb-2" />
			<h2 class="text-base font-bold text-slate-900">ক্যাটাগরি পাওয়া যায়নি</h2>
			<p class="text-xs text-slate-500 mt-1">
				অনুরোধকৃত ক্যাটাগরি আইডি不存在 বা ইতিমধ্যে মুছে ফেলা হয়েছে।
			</p>
			<a href="/admin/catalog/categories" class="mt-4 inline-block">
				<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs">
					ক্যাটাগরি তালিকায় ফিরে যান
				</Button>
			</a>
		</Card>
	{:else}
		<!-- Edit Form Layout -->
		<form onsubmit={handleSubmit} class="grid grid-cols-1 md:grid-cols-3 gap-6">
			<!-- Left Column: Primary Details (2 Cols) -->
			<div class="md:col-span-2 space-y-6">
				<!-- Category Info -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Layers class="w-4 h-4 text-[#5B4DFF]" />
							<span>ক্যাটাগরির বিবরণ</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div>
							<label for="category-name" class="text-xs font-bold text-slate-700 block mb-1.5">
								ক্যাটাগরির নাম (English) *
							</label>
							<Input
								id="category-name"
								bind:value={name}
								placeholder="e.g. Traditional Biryani, Fast Food, Snacks"
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
								required
							/>
						</div>

						<div>
							<label for="category-name-bn" class="text-xs font-bold text-slate-700 block mb-1.5">
								ক্যাটাগরির নাম (বাংলা)
							</label>
							<Input
								id="category-name-bn"
								bind:value={nameBn}
								placeholder="যেমন: ঐতিহ্যবাহী বিরিয়ানি, ফাস্ট ফুড"
								class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
							/>
							<p class="text-[11px] text-slate-400 mt-1">
								কাস্টমার মোবাইল অ্যাপ ও ওয়েবসাইটে বাংলা ইন্টারফেসে প্রদর্শনের জন্য
							</p>
						</div>

						<div>
							<label for="category-store" class="text-xs font-bold text-slate-700 block mb-1.5">
								সংযুক্ত রেস্তোরাঁ / স্টোর (Store Mapping) *
							</label>
							<div class="relative">
								<select
									id="category-store"
									bind:value={merchantId}
									class="w-full h-11 px-3.5 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
									required
								>
									<option value="" disabled>স্টোর নির্বাচন করুন</option>
									{#each stores as store}
										<option value={store.id}>{store.business_name}</option>
									{/each}
								</select>
							</div>
							<p class="text-[11px] text-slate-400 mt-1">
								এই ক্যাটাগরি কোন স্টোর বা রেস্তোরাঁর মেনুবারে দেখাবে
							</p>
						</div>
					</CardContent>
				</Card>

				<!-- Attached Products Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-5 border-b border-slate-100 flex flex-row items-center justify-between">
						<CardTitle class="text-xs font-bold text-slate-900 flex items-center gap-2">
							<Package class="w-4 h-4 text-slate-600" />
							<span>সংযুক্ত প্রোডাক্ট ({category.products ? category.products.length : 0} টি)</span>
						</CardTitle>

						<a
							href="/admin/catalog/products"
							class="text-[11px] font-bold text-[#5B4DFF] hover:underline flex items-center gap-1"
						>
							<span>প্রোডাক্ট ক্যাটালগে দেখুন</span>
							<ExternalLink class="w-3 h-3" />
						</a>
					</CardHeader>
					<CardContent class="p-5">
						{#if category.products && category.products.length > 0}
							<div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-48 overflow-y-auto pr-1">
								{#each category.products as prod}
									<div class="p-2.5 rounded-xl bg-slate-50 border border-slate-100 flex items-center justify-between text-xs">
										<span class="font-bold text-slate-800 truncate mr-2">{prod.name}</span>
										<a
											href="/admin/catalog/products/{prod.id}/edit"
											class="text-[10px] font-semibold text-indigo-600 hover:text-indigo-800 shrink-0"
										>
											এডিট
										</a>
									</div>
								{/each}
							</div>
						{:else}
							<div class="py-6 text-center text-slate-400 text-xs">
								<Package class="w-7 h-7 mx-auto mb-1.5 text-slate-300" />
								<p class="font-medium">বর্তমানে এই ক্যাটাগরিতে কোনো প্রোডাক্ট যুক্ত নেই</p>
							</div>
						{/if}
					</CardContent>
				</Card>
			</div>

			<!-- Right Column: Settings & Actions (1 Col) -->
			<div class="space-y-6">
				<!-- Settings Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
					<CardHeader class="p-5 border-b border-slate-100">
						<CardTitle class="text-xs font-bold text-slate-900">
							ডিসপ্লে সেটিংস ও ক্রম
						</CardTitle>
					</CardHeader>
					<CardContent class="p-5 space-y-4">
						<!-- Sort Order -->
						<div>
							<label for="sort-order" class="text-xs font-bold text-slate-700 block mb-1">
								সাজানোর ক্রম (Sort Order)
							</label>
							<Input
								id="sort-order"
								type="number"
								bind:value={sortOrder}
								min="0"
								class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono font-bold"
							/>
							<p class="text-[11px] text-slate-400 mt-1">
								ছোট সংখ্যা আগে প্রদর্শিত হবে (যেমন: 0, 1, 2...)
							</p>
						</div>

						<!-- Active Status Toggle -->
						<div class="pt-3 border-t border-slate-100">
							<div class="flex items-center justify-between">
								<div>
									<p class="text-xs font-bold text-slate-800">ক্যাটাগরি স্ট্যাটাস</p>
									<p class="text-[11px] text-slate-500">
										{isActive ? 'গ্রাহকদের কাছে দৃশ্যমান' : 'সাময়িকভাবে লুকানো'}
									</p>
								</div>
								<Switch bind:checked={isActive} />
							</div>
						</div>
					</CardContent>
				</Card>

				<!-- Save Action Card -->
				<Card class="rounded-2xl border-slate-200 shadow-xs bg-white p-5 space-y-3">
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
							class="w-full rounded-xl border-slate-200 text-slate-600 hover:text-slate-900 h-10 text-xs font-bold"
						>
							বাতিল করুন
						</Button>
					</a>

					<div class="pt-3 border-t border-slate-100">
						<Button
							type="button"
							variant="outline"
							onclick={handleDelete}
							disabled={deleting}
							class="w-full rounded-xl border-rose-200 bg-rose-50/50 hover:bg-rose-50 text-rose-600 hover:text-rose-700 h-10 text-xs font-bold flex items-center justify-center gap-1.5 cursor-pointer"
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
