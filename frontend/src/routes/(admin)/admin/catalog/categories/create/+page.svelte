<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api } from '$lib/api';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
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
		SlidersHorizontal,
		PlusCircle,
		Search,
		X,
		RefreshCw
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	let saving = $state(false);
	let savingMode = $state<'exit' | 'another' | null>(null);
	let loading = $state(true);
	let stores = $state<StoreItem[]>([]);
	let storeSearch = $state('');

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let sortOrder = $state<number>(0);
	let isActive = $state(true);
	let createdCount = $state(0);

	let filteredStores = $derived.by(() => {
		const q = storeSearch.trim().toLowerCase();
		if (!q) return stores;
		return stores.filter((s) => s.business_name.toLowerCase().includes(q));
	});

	$effect(() => {
		if (
			filteredStores.length > 0 &&
			!filteredStores.some((s) => s.id === merchantId)
		) {
			merchantId = filteredStores[0].id;
		}
	});

	async function loadStores() {
		try {
			loading = true;
			const res = await api.get<StoreItem[]>('/admin/stores');
			if (res.success && res.data) {
				stores = res.data;
				if (stores.length > 0) {
					merchantId = stores[0].id;
				}
			}
		} catch {
			toast.error('স্টোর তথ্য লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function submitCategory(addAnother: boolean) {
		if (!name.trim()) {
			toast.error('অনুগ্রহ করে ক্যাটাগরির ইংরেজি নাম লিখুন');
			return;
		}
		if (!merchantId) {
			toast.error('অনুগ্রহ করে রেস্তোরাঁ বা স্টোর নির্বাচন করুন');
			return;
		}

		try {
			saving = true;
			savingMode = addAnother ? 'another' : 'exit';

			const payload = {
				merchant_id: merchantId,
				name: name.trim(),
				name_bn: nameBn.trim() || undefined,
				sort_order: Math.max(0, Number(sortOrder) || 0),
				is_active: Boolean(isActive)
			};

			const res = await api.post('/admin/catalog/categories', payload);
			if (res.success) {
				if (addAnother) {
					createdCount += 1;
					toast.success(
						`"${nameBn.trim() || name.trim()}" তৈরি হয়েছে! এখন পরবর্তী ক্যাটাগরি যোগ করুন।`
					);
					name = '';
					nameBn = '';
					sortOrder = Math.max(0, (Number(sortOrder) || 0) + 1);
					const nameEl = document.getElementById('category-name');
					nameEl?.focus();
				} else {
					toast.success('নতুন ক্যাটাগরি সফলভাবে তৈরি করা হয়েছে!');
					goto('/admin/catalog/categories');
				}
			} else {
				toast.error(res.error || 'ক্যাটাগরি তৈরি ব্যর্থ হয়েছে');
			}
		} catch {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			saving = false;
			savingMode = null;
		}
	}

	function handleSubmit(e: Event) {
		e.preventDefault();
		submitCategory(false);
	}

	onMount(() => {
		loadStores();
	});
</script>

<svelte:head>
	<title>নতুন ক্যাটাগরি তৈরি করুন | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-4xl mx-auto pb-12">
	<!-- Page Header -->
	<div
		class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 pb-4 border-b border-slate-200 dark:border-slate-800"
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
					<span>নতুন ক্যাটাগরি তৈরি করুন (Create Category)</span>
				</h1>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					রেস্তোরাঁ ও সুপারশপের পণ্য সাজানোর জন্য ডেডিকেটেড ক্যাটাগরি
				</p>
			</div>
		</div>

		<div class="flex items-center gap-2">
			{#if createdCount > 0}
				<Badge
					variant="outline"
					class="border-emerald-200 dark:border-emerald-500/30 text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-500/15 text-xs font-bold px-3 py-1"
				>
					এই সেশনে তৈরি: {formatNumber(createdCount)}টি
				</Badge>
			{/if}
			<Badge
				variant="outline"
				class="border-[#5B4DFF]/30 dark:border-indigo-500/40 text-[#5B4DFF] dark:text-indigo-300 bg-[#5B4DFF]/5 dark:bg-indigo-500/15 text-xs font-semibold px-3 py-1"
			>
				Category Creator
			</Badge>
		</div>
	</div>

	<!-- Form Layout -->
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
						<span>ক্যাটাগরির সাধারণ তথ্য</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-4">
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
							placeholder="e.g. Traditional Biryani, Fast Food, Dairy & Eggs"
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
							placeholder="e.g. ট্র্যাডিশনাল বিরিয়ানি, ফাস্ট ফুড, ডেইরি ও ডিম"
							class="h-11 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div class="space-y-2">
						<div class="flex items-center justify-between gap-2">
							<label
								for="store-select"
								class="text-xs font-bold text-slate-700 dark:text-slate-300 flex items-center gap-1.5"
							>
								<Store class="w-3.5 h-3.5 text-[#5B4DFF]" />
								<span>সংশ্লিষ্ট রেস্তোরাঁ / স্টোর *</span>
							</label>
							<Badge
								variant="outline"
								class="bg-slate-50 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 text-[11px] font-bold"
							>
								{#if loading}
									লোড হচ্ছে...
								{:else if storeSearch.trim()}
									{formatNumber(filteredStores.length)} / {formatNumber(stores.length)}টি স্টোর
								{:else}
									মোট {formatNumber(stores.length)}টি স্টোর
								{/if}
							</Badge>
						</div>

						<!-- Quick Store Search -->
						<div class="relative">
							<Search
								class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
							/>
							<Input
								bind:value={storeSearch}
								placeholder="স্টোরের নাম দিয়ে দ্রুত খুঁজুন..."
								disabled={loading}
								class="pl-9 pr-8 h-9 rounded-xl bg-slate-50/70 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs focus-visible:ring-[#5B4DFF]"
							/>
							{#if storeSearch}
								<button
									type="button"
									onclick={() => (storeSearch = '')}
									aria-label="স্টোর সার্চ মুছুন"
									class="absolute right-2 top-1/2 -translate-y-1/2 w-5 h-5 rounded-md flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
								>
									<X class="w-3.5 h-3.5" />
								</button>
							{/if}
						</div>

						<select
							id="store-select"
							bind:value={merchantId}
							disabled={loading || filteredStores.length === 0}
							class="w-full h-11 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-800 dark:text-slate-100 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none disabled:opacity-60"
							required
						>
							{#if loading}
								<option value="">স্টোর তালিকা লোড হচ্ছে...</option>
							{:else if filteredStores.length === 0}
								<option value="">কোনো স্টোর পাওয়া যায়নি</option>
							{:else}
								{#each filteredStores as store (store.id)}
									<option value={store.id}>{store.business_name}</option>
								{/each}
							{/if}
						</select>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Right Column: Settings & Submit (1 Col) -->
		<div class="space-y-6">
			<Card
				class="rounded-2xl border-slate-200 dark:border-slate-800 shadow-xs bg-white dark:bg-slate-900"
			>
				<CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
					<CardTitle
						class="text-sm font-bold text-slate-900 dark:text-slate-100 flex items-center gap-2"
					>
						<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
						<span>প্রদর্শন ও স্ট্যাটাস</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-4">
					<div>
						<label
							for="sort-order"
							class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
						>
							সাজানোর অগ্রাধিকার (Sort Order)
						</label>
						<Input
							id="sort-order"
							type="number"
							min="0"
							bind:value={sortOrder}
							placeholder="0"
							class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-bold focus-visible:ring-[#5B4DFF]"
						/>
						<span class="text-[11px] text-slate-400 dark:text-slate-500 mt-1 block">
							ছোট সংখ্যা আগে প্রদর্শিত হবে (যেমন: 0, 1, 2...)
						</span>
					</div>

					<div
						class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between"
					>
						<div>
							<div class="text-xs font-bold text-slate-800 dark:text-slate-200">
								ক্যাটাগরি সক্রিয় রাখুন
							</div>
							<div class="text-[11px] text-slate-400 dark:text-slate-500">
								অ্যাপে মেনুতে প্রদর্শন করবে
							</div>
						</div>
						<Switch bind:checked={isActive} />
					</div>
				</CardContent>
			</Card>

			<!-- Submit Buttons -->
			<div class="space-y-2.5">
				<Button
					type="submit"
					class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 cursor-pointer transition-all active:scale-95"
					disabled={saving || loading}
				>
					{#if saving && savingMode === 'exit'}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>সংরক্ষণ করা হচ্ছে...</span>
					{:else}
						<Save class="w-4 h-4" />
						<span>ক্যাটাগরি সংরক্ষণ করুন</span>
					{/if}
				</Button>

				<Button
					type="button"
					variant="outline"
					onclick={() => submitCategory(true)}
					disabled={saving || loading}
					class="w-full rounded-xl h-11 text-xs font-bold border-[#5B4DFF]/30 dark:border-indigo-500/40 bg-white dark:bg-slate-900 text-[#5B4DFF] dark:text-indigo-300 hover:bg-[#5B4DFF]/5 dark:hover:bg-indigo-500/15 flex items-center justify-center gap-2 cursor-pointer transition-all"
				>
					{#if saving && savingMode === 'another'}
						<RefreshCw class="w-4 h-4 animate-spin" />
						<span>সংরক্ষণ করা হচ্ছে...</span>
					{:else}
						<PlusCircle class="w-4 h-4" />
						<span>সেভ করে আরেকটি তৈরি করুন</span>
					{/if}
				</Button>
			</div>
		</div>
	</form>
</div>
