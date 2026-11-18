<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Package, AlertTriangle, Plus, Minus, History, RefreshCw } from 'lucide-svelte';

	let loading = $state(true);
	let alerts = $state<any[]>([]);
	let allProducts = $state<Array<{ id: string; name: string; category: string; stock_quantity: number; track_stock: boolean; is_available: boolean }>>([]);
	let updating = $state(false);
	let selectedProduct = $state<any>(null);
	let stockForm = $state({ product_id: '', change_qty: 10, reason: 'restock', notes: '' });
	let logs = $state<any[]>([]);
	let showLogs = $state(false);

	async function loadAlerts() {
		loading = true;
		try {
			const [alertRes, myRes] = await Promise.all([
				api.get<any[]>('/restaurants/my/inventory/alerts'),
				api.get<{ id: string }>('/restaurants/my')
			]);
			if (alertRes.success) alerts = alertRes.data || [];
			if (myRes.success && myRes.data?.id) {
				const menuRes = await api.get<any[]>(`/restaurants/${myRes.data.id}/menu`);
				if (menuRes.success && Array.isArray(menuRes.data)) {
					const flat: typeof allProducts = [];
					for (const cat of menuRes.data) {
						for (const p of cat.products || cat.items || []) {
							flat.push({
								id: p.id,
								name: p.name || p.name_bn || 'আইটেম',
								category: cat.name || cat.name_bn || 'মেনু',
								stock_quantity: p.stock_quantity ?? 0,
								track_stock: Boolean(p.track_stock),
								is_available: p.is_available ?? true
							});
						}
					}
					allProducts = flat;
				}
			}
		} catch {
			toast.error('স্টক তথ্য লোড করতে সমস্যা');
		} finally {
			loading = false;
		}
	}

	async function updateStock() {
		if (!stockForm.product_id) {
			toast.error('প্রোডাক্ট সিলেক্ট করুন');
			return;
		}
		if (!stockForm.change_qty || stockForm.change_qty === 0) {
			toast.error('পরিমাণ ০ হতে পারবে না');
			return;
		}
		updating = true;
		try {
			const res = await api.post('/restaurants/my/inventory/stock', {
				...stockForm,
				change_qty: Number(stockForm.change_qty)
			});
			if (res.success) {
				toast.success('স্টক আপডেট হয়েছে!');
				stockForm = { product_id: '', change_qty: 10, reason: 'restock', notes: '' };
				selectedProduct = null;
				await loadAlerts();
			} else {
				toast.error(res.error || res.message || 'সমস্যা হয়েছে');
			}
		} catch {
			toast.error('সমস্যা হয়েছে');
		} finally {
			updating = false;
		}
	}

	async function loadLogs(productId: string) {
		try {
			const res = await api.get<any[]>(`/restaurants/my/inventory/logs/${productId}?limit=20`);
			if (res.success) {
				logs = res.data || [];
				showLogs = true;
			}
		} catch {
			toast.error('লগ লোড করতে সমস্যা');
		}
	}

	function selectAlert(alert: any) {
		selectedProduct = alert;
		stockForm.product_id = alert.product_id;
	}

	function selectCatalogProduct(p: typeof allProducts[number]) {
		selectedProduct = {
			product_id: p.id,
			product_name: p.name,
			current_stock: p.stock_quantity
		};
		stockForm.product_id = p.id;
	}

	onMount(loadAlerts);
</script>

<div class="space-y-6">
	<div class="flex items-center justify-between">
		<div>
			<h1 class="text-xl font-black text-slate-900">ইনভেন্টরি ম্যানেজমেন্ট</h1>
			<p class="text-sm text-slate-500 mt-1">স্টক ট্র্যাকিং, লো-স্টক অ্যালার্ট ও স্টক আপডেট</p>
		</div>
		<Button variant="outline" size="sm" class="gap-1.5" onclick={loadAlerts}>
			<RefreshCw class="w-3.5 h-3.5" />
			রিফ্রেশ
		</Button>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20">
			<div class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"></div>
		</div>
	{:else}
		<!-- Stock Update Form -->
		<div class="bg-white rounded-2xl border border-slate-200 p-5 space-y-4">
			<h3 class="text-sm font-bold text-slate-800">স্টক আপডেট করুন</h3>
			{#if selectedProduct}
				<div class="bg-blue-50 border border-blue-200 rounded-xl p-3 flex items-center justify-between">
					<div>
						<p class="text-sm font-bold text-blue-900">{selectedProduct.product_name}</p>
						<p class="text-xs text-blue-600">বর্তমান স্টক: {selectedProduct.current_stock}</p>
					</div>
					<button class="text-xs text-blue-600 underline" onclick={() => { selectedProduct = null; stockForm.product_id = ''; }}>পরিবর্তন</button>
				</div>
			{:else}
				<label for="inv-prod-select" class="text-xs font-bold text-slate-600 block">প্রোডাক্ট সিলেক্ট করুন:</label>
				<select
					id="inv-prod-select"
					bind:value={stockForm.product_id}
					onchange={() => {
						const found = allProducts.find((p) => p.id === stockForm.product_id);
						if (found) selectCatalogProduct(found);
					}}
					class="w-full px-3 py-2.5 rounded-xl border border-slate-200 text-sm bg-white outline-none focus:border-[#5B4DFF]"
				>
					<option value="">-- মেনু থেকে একটি আইটেম বেছে নিন ({allProducts.length} টি) --</option>
					{#each allProducts as p}
						<option value={p.id}>{p.name} ({p.category}) — বর্তমান স্টক: {p.stock_quantity}</option>
					{/each}
				</select>
			{/if}

			<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">পরিবর্তন</label>
					<div class="flex items-center gap-2">
						<button class="w-8 h-8 rounded-lg bg-red-100 text-red-600 flex items-center justify-center hover:bg-red-200"
							onclick={() => stockForm.change_qty--}>
							<Minus class="w-4 h-4" />
						</button>
						<input type="number" bind:value={stockForm.change_qty}
							class="w-16 text-center px-2 py-1.5 rounded-lg border border-slate-200 text-sm font-bold" />
						<button class="w-8 h-8 rounded-lg bg-emerald-100 text-emerald-600 flex items-center justify-center hover:bg-emerald-200"
							onclick={() => stockForm.change_qty++}>
							<Plus class="w-4 h-4" />
						</button>
					</div>
				</div>
				<div>
					<label class="block text-xs font-bold text-slate-600 mb-1">কারণ</label>
					<select bind:value={stockForm.reason}
						class="w-full px-2 py-2 rounded-lg border border-slate-200 text-sm bg-white">
						<option value="manual">ম্যানুয়াল</option>
						<option value="restock">রিস্টক</option>
						<option value="return">রিটার্ন</option>
						<option value="expiry">মেয়াদ উত্তীর্ণ</option>
					</select>
				</div>
				<div class="sm:col-span-2">
					<label class="block text-xs font-bold text-slate-600 mb-1">নোট</label>
					<input type="text" bind:value={stockForm.notes} placeholder="ঐচ্ছিক নোট"
						class="w-full px-3 py-2 rounded-lg border border-slate-200 text-sm outline-none" />
				</div>
			</div>
			<Button class="bg-[#5B4DFF] hover:bg-[#4F3FE6] text-white font-bold h-9 px-5 rounded-xl text-xs" disabled={updating} onclick={updateStock}>
				{updating ? 'আপডেট হচ্ছে...' : 'স্টক আপডেট'}
			</Button>
		</div>

		<!-- Low Stock Alerts -->
		<div class="bg-white rounded-2xl border border-slate-200">
			<div class="p-4 border-b border-slate-100 flex items-center gap-2">
				<AlertTriangle class="w-4 h-4 text-amber-500" />
				<h3 class="text-sm font-bold text-slate-800">লো-স্টক অ্যালার্ট ({alerts.length})</h3>
			</div>
			<div class="divide-y divide-slate-100">
				{#each alerts as alert}
					<div class="p-4 flex items-center justify-between hover:bg-slate-50 cursor-pointer" onclick={() => selectAlert(alert)}>
						<div class="flex items-center gap-3">
							<div class="w-10 h-10 rounded-xl {alert.is_out_of_stock ? 'bg-red-100' : 'bg-amber-100'} flex items-center justify-center">
								<Package class="w-5 h-5 {alert.is_out_of_stock ? 'text-red-600' : 'text-amber-600'}" />
							</div>
							<div>
								<p class="text-sm font-bold text-slate-900">{alert.product_name}</p>
								<p class="text-[11px] text-slate-500">থ্রেশহোল্ড: {alert.threshold}</p>
							</div>
						</div>
						<div class="flex items-center gap-2">
							<Badge class="{alert.is_out_of_stock ? 'bg-red-100 text-red-700' : 'bg-amber-100 text-amber-700'} text-xs font-bold">
								{alert.is_out_of_stock ? 'স্টক আউট' : `${alert.current_stock} বাকি`}
							</Badge>
							<button class="text-xs text-[#5B4DFF] font-bold hover:underline" onclick={(e: MouseEvent) => { e.stopPropagation(); loadLogs(alert.product_id); }}>
								<History class="w-3.5 h-3.5" />
							</button>
						</div>
					</div>
				{:else}
					<div class="p-8 text-center text-sm text-slate-400">
						<Package class="w-8 h-8 mx-auto mb-2 text-slate-300" />
						সব প্রোডাক্টে পর্যাপ্ত স্টক আছে!
					</div>
				{/each}
			</div>
		</div>

		<!-- All Products Stock Overview -->
		{#if allProducts.length > 0}
			<div class="bg-white rounded-2xl border border-slate-200">
				<div class="p-4 border-b border-slate-100 flex items-center justify-between">
					<h3 class="text-sm font-bold text-slate-800">সকল প্রোডাক্টের স্টক ({allProducts.length})</h3>
					<span class="text-[11px] text-slate-400">ক্লিক করে দ্রুত স্টক আপডেট করুন</span>
				</div>
				<div class="divide-y divide-slate-100">
					{#each allProducts as prod}
						<div class="p-3.5 flex items-center justify-between hover:bg-slate-50 cursor-pointer" onclick={() => selectCatalogProduct(prod)}>
							<div>
								<p class="text-sm font-bold text-slate-900">{prod.name}</p>
								<p class="text-[11px] text-slate-500">{prod.category}</p>
							</div>
							<div class="flex items-center gap-2">
								<Badge class="{prod.is_available ? 'bg-emerald-100 text-emerald-700' : 'bg-red-100 text-red-700'} text-xs font-bold">
									{prod.track_stock ? `${prod.stock_quantity} পিস` : (prod.is_available ? 'উপলব্ধ' : 'স্টক আউট')}
								</Badge>
								<button type="button" class="text-xs text-[#5B4DFF] font-bold hover:underline p-1" onclick={(e: MouseEvent) => { e.stopPropagation(); loadLogs(prod.id); }}>
									<History class="w-3.5 h-3.5" />
								</button>
							</div>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Stock Logs Modal -->
		{#if showLogs}
			<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-xs" onclick={() => showLogs = false}>
				<div class="bg-white rounded-2xl w-full max-w-md mx-4 max-h-[70vh] overflow-hidden" onclick={(e: MouseEvent) => e.stopPropagation()}>
					<div class="p-4 border-b border-slate-100 flex items-center justify-between">
						<h3 class="text-sm font-bold text-slate-800">স্টক পরিবর্তনের ইতিহাস</h3>
						<button class="text-slate-400 hover:text-slate-600" onclick={() => showLogs = false}>✕</button>
					</div>
					<div class="overflow-y-auto max-h-[50vh] divide-y divide-slate-100">
						{#each logs as log}
							<div class="p-3 flex items-center justify-between">
								<div>
									<p class="text-xs font-bold text-slate-700 capitalize">{log.reason}</p>
									<p class="text-[10px] text-slate-400">{new Date(log.created_at).toLocaleString('bn-BD')}</p>
									{#if log.notes}<p class="text-[10px] text-slate-500">{log.notes}</p>{/if}
								</div>
								<span class="text-sm font-black {log.change_qty > 0 ? 'text-emerald-600' : 'text-red-600'}">
									{log.change_qty > 0 ? '+' : ''}{log.change_qty}
								</span>
							</div>
						{:else}
							<div class="p-6 text-center text-xs text-slate-400">কোনো লগ নেই</div>
						{/each}
					</div>
				</div>
			</div>
		{/if}
	{/if}
</div>
