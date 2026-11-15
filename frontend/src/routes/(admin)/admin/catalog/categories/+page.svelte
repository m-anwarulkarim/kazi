<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Layers,
		Plus,
		Edit3,
		RefreshCw,
		Save,
		ArrowLeft,
		CheckCircle2
	} from 'lucide-svelte';

	interface CategoryItem {
		id: number;
		restaurant_id: number;
		name: string;
		slug: string;
		priority: number;
		is_active: boolean;
		items?: Array<{ id: number }>;
	}

	interface StoreItem {
		id: number;
		name: string;
	}

	let loading = $state(true);
	let saving = $state(false);
	let categories = $state<CategoryItem[]>([]);
	let stores = $state<StoreItem[]>([]);

	// Form values for Create / Edit
	let editingId = $state<number | null>(null);
	let formName = $state('');
	let formSlug = $state('');
	let formRestaurantId = $state<number>(1);
	let formPriority = $state<number>(0);
	let formIsActive = $state(true);

	async function loadCategories() {
		try {
			loading = true;
			const [catRes, storeRes] = await Promise.all([
				api.get<CategoryItem[]>('/admin/catalog/categories'),
				api.get<StoreItem[]>('/admin/stores')
			]);

			if (catRes.success && catRes.data) categories = catRes.data;
			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
				if (stores.length > 0 && !formRestaurantId) {
					formRestaurantId = stores[0].id;
				}
			}
		} catch (err) {
			toast.error('ক্যাটাগরি ডাটা লোড ব্যর্থ হয়েছে');
		} finally {
			loading = false;
		}
	}

	function startEdit(cat: CategoryItem) {
		editingId = cat.id;
		formName = cat.name;
		formSlug = cat.slug;
		formRestaurantId = cat.restaurant_id;
		formPriority = cat.priority;
		formIsActive = cat.is_active;
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}

	function resetForm() {
		editingId = null;
		formName = '';
		formSlug = '';
		formPriority = 0;
		formIsActive = true;
		if (stores.length > 0) formRestaurantId = stores[0].id;
	}

	async function handleSaveCategory(e: Event) {
		e.preventDefault();
		if (!formName.trim()) {
			toast.error('ক্যাটাগরির নাম দিন');
			return;
		}

		try {
			saving = true;
			const payload = {
				restaurant_id: Number(formRestaurantId),
				name: formName.trim(),
				slug: formSlug.trim(),
				priority: Number(formPriority),
				is_active: Boolean(formIsActive)
			};

			if (editingId) {
				const res = await api.put(`/admin/catalog/categories/${editingId}`, payload);
				if (res.success) {
					toast.success('ক্যাটাগরি সফলভাবে আপডেট হয়েছে!');
					resetForm();
					await loadCategories();
				} else {
					toast.error(res.error || 'আপডেট ব্যর্থ হয়েছে');
				}
			} else {
				const res = await api.post('/admin/catalog/categories', payload);
				if (res.success) {
					toast.success('নতুন ক্যাটাগরি তৈরি সম্পন্ন!');
					resetForm();
					await loadCategories();
				} else {
					toast.error(res.error || 'তৈরি ব্যর্থ হয়েছে');
				}
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
	}

	function getStoreName(id: number): string {
		const s = stores.find((item) => item.id === id);
		return s ? s.name : `রেস্তোরাঁ #${id}`;
	}

	onMount(() => {
		loadCategories();
	});
</script>

<svelte:head>
	<title>ক্যাটাগরি ম্যানেজমেন্ট | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/products">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-bold text-slate-900 tracking-tight flex items-center gap-2">
					<Layers class="w-6 h-6 text-[#5B4DFF]" />
					<span>মেনু ক্যাটাগরি ম্যানেজমেন্ট</span>
				</h1>
				<p class="text-xs text-slate-400 mt-0.5">
					রেস্তোরাঁ অনুযায়ী মেনু ক্যাটাগরি তৈরি ও অগ্রাধিকার নির্ধারণ
				</p>
			</div>
		</div>

		<Button
			variant="outline"
			class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2"
			onclick={loadCategories}
			disabled={loading}
		>
			<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
			<span>রিফ্রেশ</span>
		</Button>
	</div>

	<!-- 2-Column Grid (Editor Card + Table Card) -->
	<div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
		<!-- Left: Create / Edit Category Card (1 Col) -->
		<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
			<CardHeader class="p-6 border-b border-slate-100 flex flex-row items-center justify-between">
				<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
					<Edit3 class="w-4 h-4 text-[#5B4DFF]" />
					<span>{editingId ? 'ক্যাটাগরি সংশোধন' : 'নতুন ক্যাটাগরি তৈরি'}</span>
				</CardTitle>
				{#if editingId}
					<Button variant="ghost" size="sm" class="text-xs text-slate-500 h-7" onclick={resetForm}>
						বাতিল
					</Button>
				{/if}
			</CardHeader>
			<CardContent class="p-6">
				<form onsubmit={handleSaveCategory} class="space-y-4">
					<div>
						<label for="cat-name" class="text-xs font-bold text-slate-700 block mb-1.5">
							ক্যাটাগরি নাম *
						</label>
						<Input
							id="cat-name"
							bind:value={formName}
							placeholder="e.g. বিরিয়ানি ও পোলাও"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs focus-visible:ring-[#5B4DFF]"
							required
						/>
					</div>

					<div>
						<label for="cat-slug" class="text-xs font-bold text-slate-700 block mb-1.5">
							স্লাগ (URL Slug)
						</label>
						<Input
							id="cat-slug"
							bind:value={formSlug}
							placeholder="e.g. biryani-pulao"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 font-mono text-xs focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div>
						<label for="cat-store" class="text-xs font-bold text-slate-700 block mb-1.5">
							রেস্তোরাঁ / মার্চেন্ট স্টোর *
						</label>
						<select
							id="cat-store"
							bind:value={formRestaurantId}
							class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
						>
							{#each stores as store}
								<option value={store.id}>{store.name}</option>
							{/each}
						</select>
					</div>

					<div>
						<label for="cat-priority" class="text-xs font-bold text-slate-700 block mb-1.5">
							অগ্রাধিকার (Priority)
						</label>
						<Input
							id="cat-priority"
							type="number"
							bind:value={formPriority}
							placeholder="0"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs"
						/>
					</div>

					<div class="pt-2 border-t border-slate-100 flex items-center justify-between">
						<div>
							<div class="text-xs font-bold text-slate-800">ক্যাটাগরি সক্রিয় রাখুন</div>
							<div class="text-[10px] text-slate-400">মেনুতে প্রদর্শিত হবে</div>
						</div>
						<Switch bind:checked={formIsActive} />
					</div>

					<Button
						type="submit"
						class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-11 text-xs font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 mt-2"
						disabled={saving}
					>
						<Save class="w-4 h-4" />
						<span>{saving ? 'সংরক্ষণ হচ্ছে...' : editingId ? 'ক্যাটাগরি আপডেট করুন' : 'ক্যাটাগরি সংরক্ষণ করুন'}</span>
					</Button>
				</form>
			</CardContent>
		</Card>

		<!-- Right: Categories List Table (2 Cols) -->
		<Card class="lg:col-span-2 rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
			<CardHeader class="p-6 border-b border-slate-100">
				<CardTitle class="text-base font-bold text-slate-900">
					বর্তমান ক্যাটাগরি তালিকা
				</CardTitle>
				<p class="text-xs text-slate-400 mt-0.5">
					মোট {categories.length} টি ক্যাটাগরি সক্রিয় রয়েছে
				</p>
			</CardHeader>
			<div class="overflow-x-auto">
				<Table.Root>
					<Table.Header class="bg-slate-50/70 border-b border-slate-100">
						<Table.Row>
							<Table.Head class="font-bold text-slate-700 text-xs">ক্যাটাগরি নাম</Table.Head>
							<Table.Head class="font-bold text-slate-700 text-xs">রেস্তোরাঁ</Table.Head>
							<Table.Head class="font-bold text-slate-700 text-xs">স্লাগ</Table.Head>
							<Table.Head class="font-bold text-slate-700 text-xs">প্রোডাক্ট সংখ্যা</Table.Head>
							<Table.Head class="font-bold text-slate-700 text-xs">স্ট্যাটাস</Table.Head>
							<Table.Head class="font-bold text-slate-700 text-xs text-right">অ্যাকশন</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#if loading}
							<Table.Row>
								<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
									<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
									<span>ক্যাটাগরি লোড হচ্ছে...</span>
								</Table.Cell>
							</Table.Row>
						{:else if categories.length > 0}
							{#each categories as cat}
								<Table.Row class="hover:bg-slate-50/50">
									<Table.Cell class="font-bold text-slate-900 text-xs">
										{cat.name}
									</Table.Cell>

									<Table.Cell class="text-xs text-slate-700 font-medium">
										{getStoreName(cat.restaurant_id)}
									</Table.Cell>

									<Table.Cell class="font-mono text-[11px] text-slate-500">
										{cat.slug}
									</Table.Cell>

									<Table.Cell class="text-xs font-semibold text-slate-800">
										{cat.items ? cat.items.length : 0} টি
									</Table.Cell>

									<Table.Cell>
										<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border {cat.is_active ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'}">
											<span class="w-1.5 h-1.5 rounded-full {cat.is_active ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
											<span>{cat.is_active ? 'সক্রিয়' : 'নিষ্ক্রিয়'}</span>
										</span>
									</Table.Cell>

									<Table.Cell class="text-right">
										<Button
											variant="outline"
											size="sm"
											class="rounded-xl border-slate-200 text-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF] text-xs h-8 px-2.5"
											onclick={() => startEdit(cat)}
										>
											<Edit3 class="w-3.5 h-3.5 mr-1" />
											<span>এডিট</span>
										</Button>
									</Table.Cell>
								</Table.Row>
							{/each}
						{:else}
							<Table.Row>
								<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
									কোনো ক্যাটাগরি পাওয়া যায়নি
								</Table.Cell>
							</Table.Row>
						{/if}
					</Table.Body>
				</Table.Root>
			</div>
		</Card>
	</div>
</div>
