<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Menu,
		UtensilsCrossed,
		CheckCircle2,
		AlertCircle,
		RotateCw,
		Sparkles,
		Flame,
		Check,
		X,
		ImagePlus,
		RefreshCw,
		Plus,
		Pencil,
		Trash2,
		FolderPlus
	} from 'lucide-svelte';

	interface MenuItem {
		id: string;
		restaurant_id: string;
		category_id: string;
		name: string;
		description: string;
		image_url: string;
		base_price: number;
		discount_price: number;
		food_type: string;
		spicy_level: string;
		is_available: boolean;
	}

	interface CategoryWithItems {
		id: string;
		restaurant_id: string;
		name: string;
		items?: MenuItem[];
	}

	let categories = $state<CategoryWithItems[]>([]);
	let loading = $state(true);
	let merchantId = $state<string | null>(null);
	let updatingItemId = $state<string | null>(null);
	let uploadingItemId = $state<string | null>(null);
	let generatingItemId = $state<string | null>(null);

	// CRUD Modal State
	let showProductModal = $state(false);
	let editingProductId = $state<string | null>(null);
	let savingProduct = $state(false);
	let prodForm = $state({
		name: '',
		description: '',
		price: 250,
		category_id: '',
		image_url: '',
		prep_time_min: 20,
		stock_quantity: 50
	});

	let showCatModal = $state(false);
	let newCatName = $state('');
	let savingCat = $state(false);

	function openAddProduct(defaultCategoryId?: string) {
		editingProductId = null;
		prodForm = {
			name: '',
			description: '',
			price: 250,
			category_id: defaultCategoryId || categories[0]?.id || '',
			image_url: '',
			prep_time_min: 20,
			stock_quantity: 50
		};
		showProductModal = true;
	}

	function openEditProduct(item: MenuItem) {
		editingProductId = item.id;
		prodForm = {
			name: item.name,
			description: item.description || '',
			price: item.base_price,
			category_id: item.category_id || categories[0]?.id || '',
			image_url: item.image_url || '',
			prep_time_min: 20,
			stock_quantity: 50
		};
		showProductModal = true;
	}

	async function saveProduct() {
		if (!prodForm.name.trim() || prodForm.price <= 0) {
			toast.error('ডিশের নাম ও সঠিক মূল্য দিন');
			return;
		}
		savingProduct = true;
		try {
			const res = editingProductId
				? await api.put(`/restaurants/my/products/${editingProductId}`, prodForm)
				: await api.post('/restaurants/my/products', prodForm);
			if (res.success) {
				toast.success(editingProductId ? 'আইটেম আপডেট হয়েছে!' : 'নতুন আইটেম মেনুতে যোগ হয়েছে!');
				showProductModal = false;
				await loadMenu();
			} else {
				toast.error(res.error || 'আইটেম সংরক্ষণ করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			savingProduct = false;
		}
	}

	async function deleteProduct(item: MenuItem) {
		if (!confirm(`"${item.name}" মেনু থেকে মুছে ফেলতে চান?`)) return;
		try {
			const res = await api.delete(`/restaurants/my/products/${item.id}`);
			if (res.success) {
				toast.success(`"${item.name}" মুছে ফেলা হয়েছে`);
				await loadMenu();
			} else {
				toast.error(res.error || 'মুছে ফেলা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		}
	}

	async function saveCategory() {
		if (!newCatName.trim()) return;
		savingCat = true;
		try {
			const res = await api.post('/restaurants/my/categories', { name: newCatName.trim(), name_bn: newCatName.trim() });
			if (res.success) {
				toast.success('নতুন ক্যাটাগরি তৈরি হয়েছে!');
				newCatName = '';
				showCatModal = false;
				await loadMenu();
			} else {
				toast.error(res.error || 'ক্যাটাগরি তৈরি করা যায়নি');
			}
		} catch {
			toast.error('সার্ভার ত্রুটি');
		} finally {
			savingCat = false;
		}
	}

	async function generateAIDescription(item: MenuItem) {
		if (!merchantId) return;
		try {
			generatingItemId = item.id;
			const res = await api.post<{
				description: string;
				tagline?: string;
				suggested_tags?: string[];
			}>('/ai/merchant/menu-gen', {
				item_name: item.name,
				food_type: item.food_type,
				spicy_level: item.spicy_level,
				price: item.base_price,
				language: i18n.locale
			});

			if (res.success && res.data?.description) {
				const newDesc = res.data.description;
				const saveRes = await api.put(`/restaurants/my/products/${item.id}`, {
					description: newDesc
				});
				item.description = newDesc;
				if (saveRes.success) {
					toast.success(`"${item.name}"-এর জন্য AI বিবরণ তৈরি ও সেভ হয়েছে!`);
				} else {
					toast.info('AI বিবরণ তৈরি হয়েছে (লোকাল প্রিভিউ)');
				}
			} else {
				toast.error(res.error || 'AI বিবরণ তৈরি করা যায়নি');
			}
		} catch {
			toast.error('AI সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			generatingItemId = null;
		}
	}

	async function handleItemImageUpload(event: Event, item: MenuItem) {
		const input = event.target as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !merchantId) return;

		if (file.size > 5 * 1024 * 1024) {
			toast.error('ছবির সাইজ ৫MB এর বেশি হতে পারবে না');
			return;
		}

		try {
			uploadingItemId = item.id;
			const formData = new FormData();
			formData.append('file', file);

			const uploadRes = await api.upload<{ url: string }>('/upload?folder=menu', formData);
			if (!uploadRes.success || !uploadRes.data?.url) {
				toast.error('ছবি আপলোড ব্যর্থ');
				return;
			}

			const updateRes = await api.put(`/restaurants/my/products/${item.id}`, { image_url: uploadRes.data.url });
			if (updateRes.success) {
				item.image_url = uploadRes.data.url;
				toast.success(`"${item.name}" এর ছবি আপডেট হয়েছে!`);
			} else {
				toast.error('আইটেম আপডেট ব্যর্থ');
			}
		} catch {
			toast.error('সার্ভার এরর');
		} finally {
			uploadingItemId = null;
			input.value = '';
		}
	}

	async function fetchMerchantId() {
		try {
			const res = await api.get<{ id: string }>('/restaurants/my');
			if (res.success && res.data) {
				merchantId = res.data.id;
			}
		} catch (e) {
			console.warn('Failed to fetch merchant profile', e);
		}
	}

	async function loadMenu() {
		if (!merchantId) return;
		try {
			loading = true;
			const res = await api.get<any[]>(`/restaurants/${merchantId}/menu`);
			if (res.success && Array.isArray(res.data)) {
				categories = res.data.map((cat: any) => ({
					id: cat.id || cat.category_id,
					restaurant_id: cat.merchant_id || cat.restaurant_id || merchantId,
					name: cat.name || cat.name_bn || 'মেনু ক্যাটাগরি',
					items: (cat.products || cat.items || []).map((p: any) => ({
						id: p.id,
						restaurant_id: p.merchant_id || merchantId,
						category_id: p.category_id || cat.id,
						name: p.name || p.name_bn || '',
						description: p.description_bn || p.description || '',
						image_url: p.image_url || (Array.isArray(p.image_urls) && p.image_urls.length > 0 ? p.image_urls[0] : '') || '',
						base_price: p.price ? (p.price > 1000 ? Math.round(p.price / 100) : p.price) : (p.base_price || 0),
						discount_price: p.compare_at_price ? (p.compare_at_price > 1000 ? Math.round(p.compare_at_price / 100) : p.compare_at_price) : (p.discount_price || 0),
						food_type: p.dietary_tags?.includes('veg') ? 'VEG' : 'NON_VEG',
						spicy_level: p.spicy_level || '',
						is_available: p.is_available ?? true
					}))
				}));
			}
		} catch (e) {
			toast.error('মেনু আইটেম লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	async function toggleAvailability(item: MenuItem) {
		if (!merchantId) return;
		try {
			updatingItemId = item.id;
			const nextState = !item.is_available;
			const res = await api.put(`/restaurants/${merchantId}/products/${item.id}/availability`, {
				is_available: nextState
			});

			if (res.success) {
				item.is_available = nextState;
				if (nextState) {
					toast.success(`"${item.name}" এখন ইন-স্টক (গ্রাহকরা অর্ডার করতে পারবেন)`);
				} else {
					toast.warning(`"${item.name}" স্টক-আউট করা হয়েছে (গ্রাহকরা দেখতে পাবেন স্টক শেষ)`);
				}
			} else {
				toast.error(res.error || 'স্টক আপডেট ব্যর্থ হয়েছে');
			}
		} catch (e) {
			toast.error('সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে');
		} finally {
			updatingItemId = null;
		}
	}

	onMount(async () => {
		await fetchMerchantId();
		await loadMenu();
	});
</script>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex items-center justify-between pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<UtensilsCrossed class="w-6 h-6 text-[#5B4DFF]" />
				<span>মেনু ও লাইভ স্টক ম্যানেজমেন্ট</span>
			</h1>
			<p class="text-xs text-slate-500 mt-0.5">
				কিচেনে কোনো আইটেম শেষ হয়ে গেলে এক ক্লিকে ইনস্ট্যান্ট স্টক-আউট করুন
			</p>
		</div>

		<div class="flex items-center gap-2 flex-wrap">
			<Button size="sm" onclick={() => openAddProduct()} class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-9 gap-1.5 text-xs font-bold cursor-pointer">
				<Plus class="w-4 h-4" /> নতুন ডিশ যোগ করুন
			</Button>
			<Button variant="outline" size="sm" onclick={() => (showCatModal = true)} class="rounded-xl border-slate-200 h-9 gap-1.5 text-xs font-bold cursor-pointer">
				<FolderPlus class="w-3.5 h-3.5" /> ক্যাটাগরি
			</Button>
			<Button
				variant="outline"
				size="sm"
				class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5 cursor-pointer"
				onclick={loadMenu}
				disabled={loading}
			>
				<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
				<span class="text-xs">রিফ্রেশ</span>
			</Button>
		</div>
	</div>

	{#if showCatModal}
		<div class="p-4 rounded-2xl border border-violet-200 bg-violet-50/50 flex flex-wrap items-center gap-3">
			<input
				bind:value={newCatName}
				placeholder="নতুন ক্যাটাগরির নাম (যেমন: বিরিয়ানি, পানীয়)"
				class="flex-1 min-w-[200px] h-10 px-3 rounded-xl bg-white border border-slate-200 text-xs"
			/>
			<Button size="sm" onclick={saveCategory} disabled={savingCat} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
				{savingCat ? 'সংরক্ষণ হচ্ছে...' : 'তৈরি করুন'}
			</Button>
			<Button variant="ghost" size="sm" onclick={() => (showCatModal = false)} class="text-xs cursor-pointer">বাতিল</Button>
		</div>
	{/if}

	{#if showProductModal}
		<div class="p-6 rounded-3xl border border-violet-200 bg-white shadow-lg space-y-4">
			<div class="flex items-center justify-between">
				<h2 class="text-base font-black text-slate-900">{editingProductId ? 'ডিশ এডিট করুন' : 'নতুন ডিশ যোগ করুন'}</h2>
				<button type="button" onclick={() => (showProductModal = false)} class="text-slate-400 hover:text-slate-700 cursor-pointer"><X class="w-5 h-5" /></button>
			</div>
			<div class="grid grid-cols-1 md:grid-cols-2 gap-4">
				<div>
					<label for="pm-name" class="text-xs font-bold text-slate-700 block mb-1">ডিশের নাম *</label>
					<input id="pm-name" bind:value={prodForm.name} placeholder="যেমন: স্পেশাল কাচ্চি বিরিয়ানি" class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm" />
				</div>
				<div>
					<label for="pm-price" class="text-xs font-bold text-slate-700 block mb-1">মূল্য (টাকা BDT) *</label>
					<input id="pm-price" type="number" min="1" bind:value={prodForm.price} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm" />
				</div>
				<div>
					<label for="pm-cat" class="text-xs font-bold text-slate-700 block mb-1">ক্যাটাগরি</label>
					<select id="pm-cat" bind:value={prodForm.category_id} class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white">
						{#each categories as c}
							<option value={c.id}>{c.name}</option>
						{/each}
					</select>
				</div>
				<div>
					<label for="pm-img" class="text-xs font-bold text-slate-700 block mb-1">ছবির URL (ঐচ্ছিক)</label>
					<input id="pm-img" bind:value={prodForm.image_url} placeholder="https://..." class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm" />
				</div>
				<div class="md:col-span-2">
					<label for="pm-desc" class="text-xs font-bold text-slate-700 block mb-1">বিবরণ</label>
					<textarea id="pm-desc" bind:value={prodForm.description} rows="2" placeholder="খাবারের উপাদান ও স্বাদের বিবরণ" class="w-full p-3 rounded-xl border border-slate-200 text-sm"></textarea>
				</div>
			</div>
			<div class="flex justify-end gap-2">
				<Button variant="outline" size="sm" onclick={() => (showProductModal = false)} class="rounded-xl text-xs cursor-pointer">বাতিল</Button>
				<Button size="sm" onclick={saveProduct} disabled={savingProduct} class="rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer">
					{savingProduct ? 'সংরক্ষণ হচ্ছে...' : editingProductId ? 'আপডেট করুন' : 'মেনুতে যোগ করুন'}
				</Button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="py-24 text-center bg-white rounded-2xl border border-slate-200/80">
			<div class="w-10 h-10 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-3"></div>
			<p class="text-xs font-semibold text-slate-500">মেনু লোড হচ্ছে...</p>
		</div>
	{:else if categories.length === 0}
		<div class="p-16 rounded-2xl border border-slate-200/80 bg-white text-center space-y-3 shadow-xs">
			<UtensilsCrossed class="w-12 h-12 text-slate-300 mx-auto" />
			<p class="text-base font-bold text-slate-800">কোনো মেনু ক্যাটাগরি পাওয়া যায়নি</p>
		</div>
	{:else}
		<div class="space-y-8">
			{#each categories as cat}
				<div class="space-y-4">
					<div class="flex items-center justify-between gap-3">
						<div class="flex items-center gap-3">
							<h2 class="text-base font-black text-slate-800">{cat.name}</h2>
							<Badge class="bg-violet-50 text-[#5B4DFF] border border-violet-100 text-xs font-mono">
								{(cat.items || []).length} টি ডিশ
							</Badge>
						</div>
						<Button variant="outline" size="sm" onclick={() => openAddProduct(cat.id)} class="rounded-xl text-xs h-8 gap-1 cursor-pointer">
							<Plus class="w-3.5 h-3.5" /> এই ক্যাটাগরিতে ডিশ যোগ করুন
						</Button>
					</div>

					{#if !cat.items || cat.items.length === 0}
						<div class="p-8 rounded-2xl border border-dashed border-slate-200 bg-white/70 text-center text-xs text-slate-400">
							এই ক্যাটাগরিতে এখনো কোনো ডিশ যোগ করা হয়নি
						</div>
					{:else}
						<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
							{#each cat.items as item}
								<div class="p-5 rounded-2xl border bg-white transition-all flex flex-col justify-between shadow-xs hover:shadow-md {
									item.is_available
										? 'border-slate-200/80'
										: 'border-rose-200 bg-rose-50/20 opacity-80'
								}">
									<div class="space-y-3">
										<!-- Item Image -->
										<label class="relative block w-full h-32 rounded-xl overflow-hidden border border-dashed border-slate-200 hover:border-[#5B4DFF] transition-colors group cursor-pointer">
											<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" class="hidden" onchange={(e) => handleItemImageUpload(e, item)} />
											{#if item.image_url}
												<img src={item.image_url} alt={item.name} class="w-full h-full object-cover" />
											{:else}
												<div class="w-full h-full bg-slate-50 flex flex-col items-center justify-center gap-1">
													<ImagePlus class="w-6 h-6 text-slate-300" />
													<span class="text-[10px] text-slate-400">ছবি আপলোড</span>
												</div>
											{/if}
											<div class="absolute inset-0 bg-black/40 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity">
												{#if uploadingItemId === item.id}
													<RefreshCw class="w-5 h-5 text-white animate-spin" />
												{:else}
													<ImagePlus class="w-5 h-5 text-white" />
												{/if}
											</div>
										</label>

										<div class="flex items-start justify-between gap-3">
											<div class="min-w-0 flex-1">
												<h3 class="text-sm font-bold text-slate-900">{item.name}</h3>
												<p class="text-[11px] text-slate-500 line-clamp-3 mt-0.5 leading-relaxed">
													{item.description || 'কোনো বিবরণ নেই — AI দিয়ে এক ক্লিকে লোভনীয় বিবরণ তৈরি করুন'}
												</p>
												<button
													type="button"
													onclick={() => generateAIDescription(item)}
													disabled={generatingItemId === item.id}
													class="mt-2 inline-flex items-center gap-1.5 text-[11px] font-bold px-2.5 py-1 rounded-lg bg-violet-50 text-[#5B4DFF] hover:bg-violet-100 border border-violet-200/80 transition-colors disabled:opacity-50 cursor-pointer"
												>
													{#if generatingItemId === item.id}
														<RefreshCw class="w-3 h-3 animate-spin" />
														<span>AI লিখছে...</span>
													{:else}
														<Sparkles class="w-3 h-3" />
														<span>AI বিবরণ তৈরি</span>
													{/if}
												</button>
											</div>

											<div class="text-right shrink-0">
												<span class="text-sm font-black font-mono text-[#5B4DFF]">৳{item.base_price}</span>
											</div>
										</div>

										<div class="flex flex-wrap items-center gap-2 pt-1">
											{#if item.food_type === 'VEG'}
												<Badge class="bg-emerald-50 text-emerald-700 border-emerald-200 text-[10px]">VEG</Badge>
											{:else}
												<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-[10px]">HALAL</Badge>
											{/if}

											{#if item.spicy_level}
												<Badge class="bg-amber-50 text-amber-700 border-amber-200 text-[10px] flex items-center gap-1">
													<Flame class="w-2.5 h-2.5 text-amber-500" />
													<span>{item.spicy_level}</span>
												</Badge>
											{/if}
										</div>
									</div>

									<!-- Availability & CRUD Controls -->
									<div class="pt-4 mt-4 border-t border-slate-100 flex items-center justify-between gap-2">
										<div class="flex items-center gap-2">
											{#if item.is_available}
												<span class="w-2 h-2 rounded-full bg-emerald-500"></span>
												<span class="text-xs font-bold text-emerald-700">ইন-স্টক</span>
											{:else}
												<span class="w-2 h-2 rounded-full bg-rose-500"></span>
												<span class="text-xs font-bold text-rose-700">স্টক আউট</span>
											{/if}
										</div>

										<div class="flex items-center gap-2">
											<button type="button" onclick={() => openEditProduct(item)} title="এডিট" class="p-1.5 rounded-lg hover:bg-slate-100 text-slate-600 cursor-pointer">
												<Pencil class="w-3.5 h-3.5" />
											</button>
											<button type="button" onclick={() => deleteProduct(item)} title="মুছুন" class="p-1.5 rounded-lg hover:bg-rose-50 text-rose-600 cursor-pointer">
												<Trash2 class="w-3.5 h-3.5" />
											</button>
											<Switch
												checked={item.is_available}
												onCheckedChange={() => toggleAvailability(item)}
												disabled={updatingItemId === item.id}
											/>
										</div>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
