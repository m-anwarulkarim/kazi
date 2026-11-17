<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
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
		RefreshCw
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

			const updateRes = await api.put(`/restaurants/${merchantId}/products/${item.id}`, { image_url: uploadRes.data.url });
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
			const res = await api.get<CategoryWithItems[]>(`/restaurants/${merchantId}/menu`);
			if (res.success && Array.isArray(res.data)) {
				categories = res.data;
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

		<Button
			variant="outline"
			size="sm"
			class="rounded-xl border-slate-200 text-slate-700 hover:bg-slate-50 h-9 gap-1.5"
			onclick={loadMenu}
			disabled={loading}
		>
			<RotateCw class="w-3.5 h-3.5 {loading ? 'animate-spin text-[#5B4DFF]' : ''}" />
			<span class="text-xs">রিফ্রেশ</span>
		</Button>
	</div>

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
				{#if cat.items && cat.items.length > 0}
					<div class="space-y-4">
						<div class="flex items-center gap-3">
							<h2 class="text-base font-black text-slate-800">{cat.name}</h2>
							<Badge class="bg-violet-50 text-[#5B4DFF] border border-violet-100 text-xs font-mono">
								{cat.items.length} টি ডিশ
							</Badge>
						</div>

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
											<div>
												<h3 class="text-sm font-bold text-slate-900">{item.name}</h3>
												<p class="text-[11px] text-slate-500 line-clamp-2 mt-0.5 leading-relaxed">
													{item.description}
												</p>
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

									<!-- Availability Toggle Control -->
									<div class="pt-4 mt-4 border-t border-slate-100 flex items-center justify-between">
										<div class="flex items-center gap-2">
											{#if item.is_available}
												<span class="w-2 h-2 rounded-full bg-emerald-500"></span>
												<span class="text-xs font-bold text-emerald-700">ইন-স্টক (Active)</span>
											{:else}
												<span class="w-2 h-2 rounded-full bg-rose-500"></span>
												<span class="text-xs font-bold text-rose-700">স্টক আউট (Sold Out)</span>
											{/if}
										</div>

										<Switch
											checked={item.is_available}
											onCheckedChange={() => toggleAvailability(item)}
											disabled={updatingItemId === item.id}
										/>
									</div>
								</div>
							{/each}
						</div>
					</div>
				{/if}
			{/each}
		</div>
	{/if}
</div>
