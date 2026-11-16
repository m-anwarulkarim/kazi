<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Search,
		Star,
		Clock,
		MapPin,
		ArrowLeft,
		Store,
		Plus,
		ShoppingBag,
		X,
		Sparkles,
		Loader2
	} from 'lucide-svelte';
	import type { Merchant, Product } from '$lib/types';

	let query = $state('');
	let activeTab = $state<'merchants' | 'products'>('merchants');
	let merchants = $state<Merchant[]>([]);
	let products = $state<Product[]>([]);
	let loading = $state(false);
	let searched = $state(false);

	function initFromUrl() {
		const q = page.url.searchParams.get('q');
		if (q) {
			query = q;
			performSearch();
		}
	}

	async function performSearch() {
		if (!query.trim()) return;
		loading = true;
		searched = true;

		try {
			const [mRes, pRes] = await Promise.all([
				api.get<{ hits: Merchant[]; total_hits: number }>(`/restaurants/search?q=${encodeURIComponent(query)}&limit=20`).catch(() => null),
				api.get<{ hits: Product[]; total_hits: number }>(`/restaurants/search/products?q=${encodeURIComponent(query)}&limit=20`).catch(() => null)
			]);

			if (mRes?.success && mRes.data) {
				merchants = (mRes.data as any).hits ?? mRes.data as any ?? [];
			} else {
				merchants = [];
			}

			if (pRes?.success && pRes.data) {
				products = (pRes.data as any).hits ?? pRes.data as any ?? [];
			} else {
				products = [];
			}
		} catch {
			toast.error('সার্চে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		performSearch();
		const url = new URL(window.location.href);
		url.searchParams.set('q', query);
		window.history.replaceState({}, '', url.toString());
	}

	function handleAddToCart(product: Product, merchantName: string) {
		const price = product.compare_at_price && product.compare_at_price > 0
			? product.compare_at_price
			: product.price;
		const added = cart.addItem(
			product.merchant_id,
			merchantName,
			{ id: product.id, name: product.name, price },
			1,
			[]
		);
		if (added) {
			toast.success(`"${product.name}" কার্টে যোগ করা হয়েছে!`);
		}
	}

	onMount(initFromUrl);
</script>

<svelte:head>
	<title>{query ? `"${query}" সার্চ ফলাফল` : 'খাবার ও রেস্তোরাঁ খুঁজুন'} | KAZI SuperApp</title>
</svelte:head>

<div class="min-h-screen bg-[#F8F9FD] dark:bg-slate-950 py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-5xl mx-auto space-y-6">
		<!-- Header -->
		<div class="flex items-center gap-3">
			<a href="/">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">খাবার ও রেস্তোরাঁ সার্চ করুন</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Meilisearch দ্বারা তাৎক্ষণিক fuzzy সার্চ</p>
			</div>
		</div>

		<!-- Search Bar -->
		<form onsubmit={handleSubmit} class="flex items-center gap-3">
			<div class="relative flex-1">
				<Search class="absolute left-3.5 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400 dark:text-slate-500" />
				<input
					type="text"
					bind:value={query}
					placeholder="বিরিয়ানি, বার্গার, পিজ্জা, কাচ্চি ভাই..."
					class="w-full pl-10 pr-10 py-3 rounded-2xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 focus:border-[#5B4DFF] shadow-xs"
				/>
				{#if query}
					<button
						type="button"
						onclick={() => { query = ''; merchants = []; products = []; searched = false; }}
						class="absolute right-3 top-1/2 -translate-y-1/2 w-6 h-6 rounded-full bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 flex items-center justify-center cursor-pointer"
					>
						<X class="w-3.5 h-3.5 text-slate-500 dark:text-slate-400" />
					</button>
				{/if}
			</div>
			<Button type="submit" class="bg-[#5B4DFF] hover:bg-indigo-700 text-white rounded-2xl h-12 px-6 text-sm font-bold shadow-xs">
				সার্চ করুন
			</Button>
		</form>

		{#if loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-[#5B4DFF] animate-spin mx-auto" />
				<p class="text-sm text-slate-500 dark:text-slate-400 mt-3">সার্চ ফলাফল লোড হচ্ছে...</p>
			</div>
		{:else if searched}
			<!-- Tab Switcher -->
			<div class="flex items-center gap-2 text-sm font-semibold">
				<button
					onclick={() => (activeTab = 'merchants')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab === 'merchants' ? 'bg-[#5B4DFF] text-white shadow-xs' : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					রেস্তোরাঁ ({merchants.length})
				</button>
				<button
					onclick={() => (activeTab = 'products')}
					class="px-4 py-2 rounded-xl transition-all cursor-pointer {activeTab === 'products' ? 'bg-[#5B4DFF] text-white shadow-xs' : 'bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-400 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					খাবার ({products.length})
				</button>
			</div>

			<!-- Merchants Results -->
			{#if activeTab === 'merchants'}
				{#if merchants.length === 0}
					<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-12 text-center space-y-3">
						<Store class="w-12 h-12 text-slate-300 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">"{query}" দিয়ে কোনো রেস্তোরাঁ পাওয়া যায়নি</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">অন্য কোনো শব্দ দিয়ে সার্চ করুন</p>
					</div>
				{:else}
					<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
						{#each merchants as m}
							<a
								href="/restaurants/{m.id}"
								class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-700 overflow-hidden hover:shadow-md hover:border-[#5B4DFF]/40 transition-all group"
							>
								<div class="h-36 bg-slate-100 dark:bg-slate-800 overflow-hidden">
									<img
										src={m.cover_image_url || 'https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?w=600&auto=format&fit=crop&q=80'}
										alt={m.business_name}
										class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
									/>
								</div>
								<div class="p-4 space-y-2">
									<div class="flex items-start justify-between gap-2">
										<h3 class="font-bold text-sm text-slate-900 dark:text-white group-hover:text-[#5B4DFF] transition-colors">{m.business_name}</h3>
										<div class="flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 text-amber-700 border border-amber-200 text-xs font-bold shrink-0">
											<Star class="w-3 h-3 fill-amber-400 text-amber-400" />
											<span>{m.rating_avg?.toFixed(1) || '4.8'}</span>
										</div>
									</div>
									{#if m.full_address}
										<p class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center gap-1">
											<MapPin class="w-3 h-3 shrink-0" />
											<span class="truncate">{m.full_address}</span>
										</p>
									{/if}
								</div>
							</a>
						{/each}
					</div>
				{/if}
			{/if}

			<!-- Products Results -->
			{#if activeTab === 'products'}
				{#if products.length === 0}
					<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-12 text-center space-y-3">
						<ShoppingBag class="w-12 h-12 text-slate-300 mx-auto" />
						<h3 class="font-bold text-slate-700 dark:text-slate-300">"{query}" দিয়ে কোনো খাবার পাওয়া যায়নি</h3>
						<p class="text-xs text-slate-400 dark:text-slate-500">অন্য কোনো শব্দ দিয়ে সার্চ করুন</p>
					</div>
				{:else}
					<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
						{#each products as p}
							{@const price = (p.price / 100)}
							<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-700 p-4 flex items-center gap-3.5 hover:shadow-md hover:border-[#5B4DFF]/40 transition-all group">
								<div class="w-20 h-20 rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800 shrink-0">
									<img
										src={p.image_url || 'https://images.unsplash.com/photo-1546069901-ba9599a7e63c?w=400&auto=format&fit=crop&q=80'}
										alt={p.name}
										class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
									/>
								</div>
								<div class="flex-1 min-w-0">
									<h4 class="font-bold text-xs text-slate-900 dark:text-white truncate group-hover:text-[#5B4DFF] transition-colors">{p.name}</h4>
									{#if p.description}
										<p class="text-[10px] text-slate-500 dark:text-slate-400 truncate mt-0.5">{p.description}</p>
									{/if}
									<div class="flex items-center justify-between mt-2">
										<span class="text-xs font-black text-slate-900 dark:text-white">৳{price.toFixed(0)}</span>
										<Button
											onclick={() => handleAddToCart(p, '')}
											size="sm"
											class="h-7 px-2.5 rounded-lg bg-[#5B4DFF] hover:bg-indigo-700 text-white text-[11px] font-bold shadow-xs cursor-pointer"
										>
											<Plus class="w-3.5 h-3.5 mr-0.5" />
											কার্ট
										</Button>
									</div>
								</div>
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		{:else}
			<!-- Initial State - Popular Suggestions -->
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-700 p-8 text-center space-y-5">
				<Sparkles class="w-10 h-10 text-[#5B4DFF] mx-auto" />
				<h3 class="text-lg font-bold text-slate-900 dark:text-white">কী খাবেন আজ?</h3>
				<div class="flex flex-wrap justify-center gap-2">
					{#each ['বিরিয়ানি', 'বার্গার', 'পিজ্জা', 'চিকেন', 'কাচ্চি', 'ফ্রাইড রাইস', 'শর্মা', 'কফি'] as suggestion}
						<button
							onclick={() => { query = suggestion; performSearch(); }}
							class="px-4 py-2 rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs font-bold text-slate-700 dark:text-slate-300 hover:bg-violet-50 hover:border-[#5B4DFF]/40 hover:text-[#5B4DFF] transition-all cursor-pointer"
						>
							{suggestion}
						</button>
					{/each}
				</div>
			</div>
		{/if}
	</div>
</div>
