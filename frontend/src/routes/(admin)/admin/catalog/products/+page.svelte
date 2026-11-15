<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Package,
		Plus,
		Search,
		Edit3,
		RefreshCw,
		CheckCircle2,
		XCircle,
		UtensilsCrossed,
		Layers
	} from 'lucide-svelte';

	interface MenuItem {
		id: number;
		restaurant_id: number;
		category_id: number;
		name: string;
		description: string;
		base_price: number;
		discount_price: number;
		cost_price: number;
		sku: string;
		stock_quantity: number;
		track_stock: boolean;
		is_available: boolean;
		food_type: string;
		spicy_level: string;
		priority: number;
	}

	interface StoreItem {
		id: number;
		name: string;
	}

	let loading = $state(true);
	let products = $state<MenuItem[]>([]);
	let stores = $state<StoreItem[]>([]);
	let searchQuery = $state('');
	let selectedStore = $state<number>(0);

	async function loadCatalog() {
		try {
			loading = true;
			const [prodRes, storeRes] = await Promise.all([
				api.get<MenuItem[]>('/admin/catalog/products'),
				api.get<StoreItem[]>('/admin/stores')
			]);

			if (prodRes.success && prodRes.data) {
				products = prodRes.data;
			}
			if (storeRes.success && storeRes.data) {
				stores = storeRes.data;
			}
		} catch (err) {
			toast.error('ক্যাটালগ লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	let filteredProducts = $derived.by(() => {
		let list = products;
		if (selectedStore > 0) {
			list = list.filter((p) => p.restaurant_id === selectedStore);
		}
		if (searchQuery.trim()) {
			const q = searchQuery.toLowerCase();
			list = list.filter(
				(p) =>
					p.name.toLowerCase().includes(q) ||
					(p.sku && p.sku.toLowerCase().includes(q))
			);
		}
		return list;
	});

	function getStoreName(restaurantId: number): string {
		const s = stores.find((item) => item.id === restaurantId);
		return s ? s.name : `রেস্তোরাঁ #${restaurantId}`;
	}

	onMount(() => {
		loadCatalog();
	});
</script>

<svelte:head>
	<title>প্রোডাক্ট ক্যাটালগ | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<Package class="w-7 h-7 text-[#5B4DFF]" />
				<span>প্রোডাক্ট ও মেনু ক্যাটালগ ম্যানেজমেন্ট</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				রেস্তোরাঁ ও গ্রোসারি আইটেমের মূল্য, ইনভেন্টরি স্টক ও অ্যাভেইলেবিলিটি
			</p>
		</div>

		<div class="flex items-center gap-3">
			<a href="/admin/catalog/categories">
				<Button variant="outline" class="rounded-xl border-slate-200 bg-white hover:bg-slate-50 text-slate-700 h-10 px-4 text-xs font-medium flex items-center gap-2">
					<Layers class="w-3.5 h-3.5" />
					<span>ক্যাটাগরি সমূহ</span>
				</Button>
			</a>

			<!-- Dedicated Add Product Page Button (100% No-Popup) -->
			<a href="/admin/catalog/products/create">
				<Button class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-medium shadow-md shadow-[#5B4DFF]/25 flex items-center gap-2">
					<Plus class="w-4 h-4" />
					<span>নতুন প্রোডাক্ট যুক্ত করুন</span>
				</Button>
			</a>
		</div>
	</div>

	<!-- Filter & Search Bar -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
		<CardContent class="p-4 flex flex-col sm:flex-row items-center gap-3">
			<div class="relative flex-1 w-full">
				<Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
				<Input
					bind:value={searchQuery}
					placeholder="প্রোডাক্টের নাম বা SKU/বারকোড দিয়ে খুঁজুন..."
					class="pl-10 h-10 bg-slate-50 border-slate-200/80 rounded-xl text-xs focus-visible:ring-[#5B4DFF]"
				/>
			</div>

			<div class="w-full sm:w-64">
				<select
					bind:value={selectedStore}
					class="w-full h-10 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-medium focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
				>
					<option value={0}>সকল রেস্তোরাঁ / স্টোর</option>
					{#each stores as store}
						<option value={store.id}>{store.name}</option>
					{/each}
				</select>
			</div>

			<Button
				variant="outline"
				size="icon"
				class="h-10 w-10 rounded-xl border-slate-200 hover:bg-slate-50"
				onclick={loadCatalog}
				disabled={loading}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</CardContent>
	</Card>

	<!-- Products Table Card -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">প্রোডাক্ট নাম</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">রেস্তোরাঁ / স্টোর</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">মূল্য (৳)</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ক্রয়মূল্য (Cost)</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">স্টক সংখ্যা</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">খাদ্য টাইপ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">অ্যাকশন</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if loading}
						<Table.Row>
							<Table.Cell colspan={8} class="text-center py-12 text-slate-400 text-xs">
								<RefreshCw class="w-5 h-5 animate-spin mx-auto mb-2 text-[#5B4DFF]" />
								<span>প্রোডাক্ট ডাটা লোড হচ্ছে...</span>
							</Table.Cell>
						</Table.Row>
					{:else if filteredProducts.length > 0}
						{#each filteredProducts as prod}
							<Table.Row class="hover:bg-slate-50/50">
								<!-- Name -->
								<Table.Cell class="text-xs">
									<div class="font-bold text-slate-900">{prod.name}</div>
									{#if prod.sku}
										<div class="text-[10px] font-mono text-slate-400">SKU: {prod.sku}</div>
									{/if}
								</Table.Cell>

								<!-- Store -->
								<Table.Cell class="text-xs text-slate-700 font-medium">
									{getStoreName(prod.restaurant_id)}
								</Table.Cell>

								<!-- Price -->
								<Table.Cell class="text-xs">
									<div class="font-extrabold text-slate-900">
										৳{prod.discount_price > 0 ? prod.discount_price : prod.base_price}
									</div>
									{#if prod.discount_price > 0}
										<div class="text-[10px] text-slate-400 line-through">
											৳{prod.base_price}
										</div>
									{/if}
								</Table.Cell>

								<!-- Cost Price -->
								<Table.Cell class="text-xs text-slate-500 font-medium">
									৳{prod.cost_price || 0}
								</Table.Cell>

								<!-- Stock -->
								<Table.Cell class="text-xs">
									{#if prod.track_stock}
										<Badge variant="outline" class="font-bold {prod.stock_quantity > 0 ? 'border-emerald-200 text-emerald-700' : 'border-rose-200 text-rose-700'}">
											{prod.stock_quantity} টি মজুদ
										</Badge>
									{:else}
										<span class="text-slate-400 text-[11px]">আনলিমিটেড</span>
									{/if}
								</Table.Cell>

								<!-- Food Type -->
								<Table.Cell class="text-xs">
									<Badge class="text-[10px] font-semibold {prod.food_type === 'VEG' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-violet-50 text-[#5B4DFF] border-violet-200'}">
										{prod.food_type || 'HALAL'}
									</Badge>
								</Table.Cell>

								<!-- Availability -->
								<Table.Cell>
									<span class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold border {prod.is_available ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'}">
										<span class="w-1.5 h-1.5 rounded-full {prod.is_available ? 'bg-emerald-500' : 'bg-slate-400'}"></span>
										<span>{prod.is_available ? 'সক্রিয়' : 'বন্ধ'}</span>
									</span>
								</Table.Cell>

								<!-- Actions (100% Dedicated Full Page Edit Link) -->
								<Table.Cell class="text-right">
									<a
										href="/admin/catalog/products/{prod.id}/edit"
										class="inline-flex items-center justify-center rounded-xl border border-slate-200 hover:border-[#5B4DFF] bg-white text-slate-700 hover:text-[#5B4DFF] h-8 px-2.5 text-xs font-medium transition-colors shadow-2xs"
									>
										<Edit3 class="w-3.5 h-3.5 mr-1" />
										<span>এডিট</span>
									</a>
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={8} class="text-center py-12 text-slate-400 text-xs">
								কোনো প্রোডাক্ট পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
