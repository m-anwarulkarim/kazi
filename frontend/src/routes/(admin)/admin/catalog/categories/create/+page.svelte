<script lang="ts">
	import { onMount } from 'svelte';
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
		SlidersHorizontal,
		CheckCircle2,
		Sparkles
	} from 'lucide-svelte';

	interface StoreItem {
		id: string;
		business_name: string;
	}

	let saving = $state(false);
	let loading = $state(true);
	let stores = $state<StoreItem[]>([]);

	// Form values
	let name = $state('');
	let nameBn = $state('');
	let merchantId = $state<string>('');
	let sortOrder = $state<number>(0);
	let isActive = $state(true);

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
		} catch (err) {
			toast.error('স্টোর তথ্য লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function handleSubmit(e: Event) {
		e.preventDefault();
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
			const payload = {
				merchant_id: merchantId,
				name: name.trim(),
				name_bn: nameBn.trim() || undefined,
				sort_order: Number(sortOrder) || 0,
				is_active: Boolean(isActive)
			};

			const res = await api.post('/admin/catalog/categories', payload);
			if (res.success) {
				toast.success('নতুন ক্যাটাগরি সফলভাবে তৈরি করা হয়েছে!');
				goto('/admin/catalog/categories');
			} else {
				toast.error(res.error || 'ক্যাটাগরি তৈরি ব্যর্থ হয়েছে');
			}
		} catch (err) {
			toast.error('সার্ভারে যোগাযোগে সমস্যা হয়েছে');
		} finally {
			saving = false;
		}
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
	<div class="flex items-center justify-between pb-4 border-b border-slate-200">
		<div class="flex items-center gap-3">
			<a href="/admin/catalog/categories">
				<Button variant="outline" size="icon" class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10 cursor-pointer shadow-2xs">
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<h1 class="text-xl lg:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
					<Layers class="w-6 h-6 text-[#5B4DFF]" />
					<span>নতুন ক্যাটাগরি তৈরি করুন (Create Category)</span>
				</h1>
				<p class="text-xs text-slate-500 mt-0.5">
					রেস্তোরাঁ ও সুপারশপের পণ্য সাজানোর জন্য ডেডিকেটেড ক্যাটাগরি
				</p>
			</div>
		</div>

		<Badge variant="outline" class="border-[#5B4DFF]/30 text-[#5B4DFF] bg-[#5B4DFF]/5 text-xs font-semibold px-3 py-1">
			Category Creator
		</Badge>
	</div>

	<!-- Form Layout -->
	<form onsubmit={handleSubmit} class="grid grid-cols-1 md:grid-cols-3 gap-6">
		<!-- Left Column: Primary Details (2 Cols) -->
		<div class="md:col-span-2 space-y-6">
			<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
				<CardHeader class="p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<Layers class="w-4 h-4 text-[#5B4DFF]" />
						<span>ক্যাটাগরির সাধারণ তথ্য</span>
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
							placeholder="e.g. Traditional Biryani, Fast Food, Dairy & Eggs"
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
							placeholder="e.g. ট্র্যাডিশনাল বিরিয়ানি, ফাস্ট ফুড, ডেইরি ও ডিম"
							class="h-11 rounded-xl bg-slate-50 border-slate-200 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
						/>
					</div>

					<div>
						<label for="store-select" class="text-xs font-bold text-slate-700 block mb-1.5">
							সংশ্লিষ্ট রেস্তোরাঁ / স্টোর *
						</label>
						<select
							id="store-select"
							bind:value={merchantId}
							class="w-full h-11 px-3 rounded-xl bg-slate-50 border border-slate-200 text-xs font-semibold text-slate-800 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
							required
						>
							{#each stores as store}
								<option value={store.id}>{store.business_name}</option>
							{/each}
						</select>
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- Right Column: Settings & Submit (1 Col) -->
		<div class="space-y-6">
			<Card class="rounded-2xl border-slate-200 shadow-xs bg-white">
				<CardHeader class="p-6 border-b border-slate-100">
					<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
						<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
						<span>প্রদর্শন ও স্ট্যাটাস</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-6 space-y-4">
					<div>
						<label for="sort-order" class="text-xs font-bold text-slate-700 block mb-1.5">
							সাজানোর অগ্রাধিকার (Sort Order)
						</label>
						<Input
							id="sort-order"
							type="number"
							bind:value={sortOrder}
							placeholder="0"
							class="h-10 rounded-xl bg-slate-50 border-slate-200 text-xs font-mono font-bold"
						/>
						<span class="text-[10px] text-slate-400 mt-1 block">বড় সংখ্যা আগে প্রদর্শিত হবে</span>
					</div>

					<div class="pt-3 border-t border-slate-100 flex items-center justify-between">
						<div>
							<div class="text-xs font-bold text-slate-800">ক্যাটাগরি সক্রিয় রাখুন</div>
							<div class="text-[10px] text-slate-400">অ্যাপে মেনুতে প্রদর্শন করবে</div>
						</div>
						<Switch bind:checked={isActive} />
					</div>
				</CardContent>
			</Card>

			<!-- Submit Button -->
			<Button
				type="submit"
				class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-12 text-sm font-semibold shadow-md shadow-[#5B4DFF]/25 flex items-center justify-center gap-2 cursor-pointer transition-all active:scale-95"
				disabled={saving}
			>
				<Save class="w-4 h-4" />
				<span>{saving ? 'সংরক্ষণ করা হচ্ছে...' : 'ক্যাটাগরি সংরক্ষণ করুন'}</span>
			</Button>
		</div>
	</form>
</div>
