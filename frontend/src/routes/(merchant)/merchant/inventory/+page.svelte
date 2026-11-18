<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Package,
		AlertTriangle,
		Plus,
		Minus,
		History,
		RefreshCw,
		Search,
		Boxes,
		CheckCircle2,
		Ban,
		SlidersHorizontal,
		Loader2,
		Pencil,
		Clock
	} from 'lucide-svelte';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';

	type StockFilter = 'all' | 'low' | 'oos' | 'untracked';
	type UpdateMode = 'delta' | 'exact';
	type StockReason = 'restock' | 'manual' | 'return' | 'expiry';

	interface InventoryItem {
		id: string;
		name: string;
		name_bn?: string;
		category_name?: string;
		category_name_bn?: string;
		price: number;
		stock_quantity: number;
		track_stock: boolean;
		is_available: boolean;
		updated_at?: string;
	}

	interface StockAlert {
		product_id: string;
		product_name: string;
		current_stock: number;
		threshold: number;
		is_out_of_stock: boolean;
	}

	interface InventorySummary {
		total_products: number;
		tracked_count: number;
		low_stock_count: number;
		out_of_stock_count: number;
		total_units: number;
	}

	interface InventoryOverviewResponse {
		items: InventoryItem[];
		alerts: StockAlert[];
		low_stock_threshold: number;
		summary: InventorySummary;
	}

	interface StockLog {
		id: string;
		product_id: string;
		change_qty: number;
		reason: string;
		reference_id?: string | null;
		notes?: string | null;
		created_at: string;
	}

	let loading = $state(true);
	let items = $state<InventoryItem[]>([]);
	let alerts = $state<StockAlert[]>([]);
	let threshold = $state(5);
	let thresholdInput = $state(5);
	let savingThreshold = $state(false);
	let summary = $state<InventorySummary>({
		total_products: 0,
		tracked_count: 0,
		low_stock_count: 0,
		out_of_stock_count: 0,
		total_units: 0
	});

	// Quick Stock Update state
	let selectedProductId = $state('');
	let updateMode = $state<UpdateMode>('delta');
	let changeQty = $state(10);
	let exactQty = $state(20);
	let reason = $state<StockReason>('restock');
	let notes = $state('');
	let updating = $state(false);
	let busyProductId = $state<string | null>(null);

	// Product list filters
	let filterTab = $state<StockFilter>('all');
	let searchQuery = $state('');

	// Stock Logs Modal state
	let logsOpen = $state(false);
	let logsLoading = $state(false);
	let logsProductName = $state('');
	let logs = $state<StockLog[]>([]);

	let selectedProduct = $derived.by(
		() => items.find((item) => item.id === selectedProductId) ?? null
	);

	function itemName(item: InventoryItem): string {
		return i18n.isBangla ? item.name_bn || item.name : item.name || item.name_bn || '';
	}

	function itemCategory(item: InventoryItem): string {
		return i18n.isBangla
			? item.category_name_bn || item.category_name || ''
			: item.category_name || item.category_name_bn || '';
	}

	function isItemOos(item: InventoryItem): boolean {
		return !item.is_available || (item.track_stock && item.stock_quantity <= 0);
	}

	function isItemLow(item: InventoryItem): boolean {
		return item.track_stock && item.stock_quantity > 0 && item.stock_quantity <= threshold;
	}

	let tabCounts = $derived.by(() => ({
		all: items.length,
		low: items.filter((it) => isItemLow(it)).length,
		oos: items.filter((it) => isItemOos(it)).length,
		untracked: items.filter((it) => !it.track_stock).length
	}));

	let filteredItems = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return items.filter((it) => {
			if (filterTab === 'low' && !isItemLow(it)) return false;
			if (filterTab === 'oos' && !isItemOos(it)) return false;
			if (filterTab === 'untracked' && it.track_stock) return false;
			if (!q) return true;
			return (
				(it.name || '').toLowerCase().includes(q) ||
				(it.name_bn || '').toLowerCase().includes(q) ||
				(it.category_name || '').toLowerCase().includes(q) ||
				(it.category_name_bn || '').toLowerCase().includes(q)
			);
		});
	});

	function reasonLabel(r: string): string {
		switch (r) {
			case 'restock':
				return t('minv_reason_restock');
			case 'manual':
				return t('minv_reason_manual');
			case 'return':
				return t('minv_reason_return');
			case 'expiry':
				return t('minv_reason_expiry');
			case 'order':
				return t('minv_reason_order');
			default:
				return r;
		}
	}

	function reasonBadgeClass(r: string): string {
		switch (r) {
			case 'restock':
				return 'bg-emerald-100 text-emerald-700 border-emerald-200';
			case 'order':
				return 'bg-violet-100 text-[#5B4DFF] border-violet-200';
			case 'return':
				return 'bg-sky-100 text-sky-700 border-sky-200';
			case 'expiry':
				return 'bg-rose-100 text-rose-700 border-rose-200';
			default:
				return 'bg-slate-100 text-slate-700 border-slate-200';
		}
	}

	function extractErrMsg(err: unknown, fallback: string): string {
		if (err instanceof Error && err.message) return err.message;
		return fallback;
	}

	async function loadInventory() {
		loading = true;
		try {
			const res = await api.get<InventoryOverviewResponse>('/restaurants/my/inventory/items');
			if (res.success && res.data) {
				items = Array.isArray(res.data.items) ? res.data.items : [];
				alerts = Array.isArray(res.data.alerts) ? res.data.alerts : [];
				threshold = res.data.low_stock_threshold ?? 5;
				thresholdInput = threshold;
				summary = res.data.summary ?? {
					total_products: items.length,
					tracked_count: items.filter((i) => i.track_stock).length,
					low_stock_count: items.filter((i) => isItemLow(i)).length,
					out_of_stock_count: items.filter((i) => isItemOos(i)).length,
					total_units: items.reduce((acc, i) => acc + (i.stock_quantity || 0), 0)
				};
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'স্টক তথ্য লোড ব্যর্থ' : 'Failed to load inventory')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'স্টক তথ্য লোড করতে সমস্যা' : 'Failed to load inventory data'
				)
			);
		} finally {
			loading = false;
		}
	}

	async function saveThreshold(e: SubmitEvent) {
		e.preventDefault();
		const val = Math.round(Number(thresholdInput));
		if (!Number.isFinite(val) || val < 1 || val > 1000) {
			toast.error(
				i18n.isBangla
					? 'থ্রেশহোল্ড ১ থেকে ১০০০ এর মধ্যে হতে হবে'
					: 'Threshold must be between 1 and 1000'
			);
			return;
		}
		savingThreshold = true;
		try {
			const res = await api.put('/restaurants/my/inventory/threshold', {
				low_stock_threshold: val
			});
			if (res.success) {
				threshold = val;
				toast.success(
					i18n.isBangla
						? 'লো-স্টক থ্রেশহোল্ড সংরক্ষিত হয়েছে!'
						: 'Low-stock threshold updated!'
				);
				await loadInventory();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'থ্রেশহোল্ড সেভ ব্যর্থ' : 'Failed to save threshold')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'থ্রেশহোল্ড সেভ ব্যর্থ' : 'Failed to save threshold'
				)
			);
		} finally {
			savingThreshold = false;
		}
	}

	function selectProductForUpdate(productId: string) {
		selectedProductId = productId;
		const found = items.find((i) => i.id === productId);
		if (found) {
			exactQty = Math.max(0, found.stock_quantity || 0);
		}
		if (typeof document !== 'undefined') {
			document
				.getElementById('quick-stock-card')
				?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
		}
	}

	async function submitStockUpdate(e: SubmitEvent) {
		e.preventDefault();
		if (!selectedProductId) {
			toast.error(
				i18n.isBangla ? 'প্রোডাক্ট নির্বাচন করুন' : 'Please select a product first'
			);
			return;
		}

		const payload: Record<string, unknown> = {
			product_id: selectedProductId,
			reason,
			notes: notes.trim() || undefined
		};

		if (updateMode === 'delta') {
			const delta = Math.round(Number(changeQty));
			if (!Number.isFinite(delta) || delta === 0) {
				toast.error(
					i18n.isBangla ? 'পরিমাণ ০ হতে পারবে না' : 'Adjustment quantity cannot be 0'
				);
				return;
			}
			payload.change_qty = delta;
		} else {
			const exact = Math.round(Number(exactQty));
			if (!Number.isFinite(exact) || exact < 0) {
				toast.error(
					i18n.isBangla
						? 'সঠিক স্টক সংখ্যা ০ বা তার বেশি হতে হবে'
						: 'Exact quantity must be 0 or greater'
				);
				return;
			}
			payload.set_qty = exact;
		}

		updating = true;
		try {
			const res = await api.post('/restaurants/my/inventory/stock', payload);
			if (res.success) {
				toast.success(i18n.isBangla ? 'স্টক আপডেট হয়েছে!' : 'Stock updated!');
				notes = '';
				await loadInventory();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'স্টক আপডেট ব্যর্থ হয়েছে' : 'Failed to update stock')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'স্টক আপডেট ব্যর্থ হয়েছে' : 'Failed to update stock'
				)
			);
		} finally {
			updating = false;
		}
	}

	async function quickRestock(productId: string) {
		busyProductId = productId;
		try {
			const res = await api.post('/restaurants/my/inventory/stock', {
				product_id: productId,
				change_qty: 10,
				reason: 'restock',
				notes: 'Quick +10 restock'
			});
			if (res.success) {
				toast.success(
					i18n.isBangla ? '+১০ স্টক যুক্ত হয়েছে!' : '+10 stock added!'
				);
				await loadInventory();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'রিস্টক ব্যর্থ হয়েছে' : 'Quick restock failed')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'রিস্টক ব্যর্থ হয়েছে' : 'Quick restock failed'
				)
			);
		} finally {
			busyProductId = null;
		}
	}

	async function quickMarkOos(productId: string) {
		busyProductId = productId;
		try {
			const res = await api.post('/restaurants/my/inventory/stock', {
				product_id: productId,
				set_qty: 0,
				track_stock: true,
				reason: 'manual',
				notes: 'Marked out of stock'
			});
			if (res.success) {
				toast.success(
					i18n.isBangla ? 'স্টক আউট হিসেবে মার্ক করা হয়েছে' : 'Marked as out of stock'
				);
				await loadInventory();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to mark out of stock')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'আপডেট ব্যর্থ হয়েছে' : 'Failed to mark out of stock'
				)
			);
		} finally {
			busyProductId = null;
		}
	}

	async function toggleTrackStock(item: InventoryItem, nextChecked: boolean) {
		busyProductId = item.id;
		try {
			const res = await api.post('/restaurants/my/inventory/stock', {
				product_id: item.id,
				track_stock: nextChecked,
				reason: 'manual'
			});
			if (res.success) {
				toast.success(
					nextChecked
						? i18n.isBangla
							? 'স্টক ট্র্যাকিং চালু হয়েছে'
							: 'Stock tracking enabled'
						: i18n.isBangla
							? 'স্টক ট্র্যাকিং বন্ধ করা হয়েছে'
							: 'Stock tracking disabled'
				);
				await loadInventory();
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'ট্র্যাকিং পরিবর্তন ব্যর্থ' : 'Failed to toggle tracking')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'ট্র্যাকিং পরিবর্তন ব্যর্থ' : 'Failed to toggle tracking'
				)
			);
		} finally {
			busyProductId = null;
		}
	}

	async function openLogs(productId: string, productName: string) {
		logsProductName = productName;
		logs = [];
		logsOpen = true;
		logsLoading = true;
		try {
			const res = await api.get<StockLog[]>(
				`/restaurants/my/inventory/logs/${productId}?limit=25`
			);
			if (res.success) {
				logs = Array.isArray(res.data) ? res.data : [];
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'লগ লোড করতে সমস্যা' : 'Failed to load stock history')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'লগ লোড করতে সমস্যা' : 'Failed to load stock history'
				)
			);
		} finally {
			logsLoading = false;
		}
	}

	function formatTimestamp(iso: string): string {
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return iso;
		return d.toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US', {
			day: 'numeric',
			month: 'short',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	onMount(loadInventory);
</script>

<svelte:head>
	<title>{t('minv_page_title')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<!-- Header with Inline Low-Stock Threshold Editor & Refresh -->
	<div class="flex items-start lg:items-center justify-between flex-wrap gap-4">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 flex items-center justify-center">
					<Package class="w-5 h-5 text-[#5B4DFF]" />
				</span>
				<span>{t('minv_heading')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">{t('minv_subtitle')}</p>
		</div>

		<div class="flex items-center flex-wrap gap-2.5">
			<form
				onsubmit={saveThreshold}
				class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-white border border-slate-200 shadow-xs"
			>
				<SlidersHorizontal class="w-3.5 h-3.5 text-[#5B4DFF]" />
				<label for="low-stock-threshold" class="text-[11px] font-bold text-slate-600 whitespace-nowrap">
					{t('minv_threshold_label')}:
				</label>
				<input
					id="low-stock-threshold"
					type="number"
					min="1"
					max="1000"
					bind:value={thresholdInput}
					class="w-14 h-7 px-2 rounded-lg border border-slate-200 text-xs font-bold text-center outline-none focus:border-[#5B4DFF]"
				/>
				<Button
					type="submit"
					size="sm"
					disabled={savingThreshold}
					class="h-7 px-2.5 rounded-lg bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white text-[11px] font-bold cursor-pointer"
				>
					{#if savingThreshold}
						<Loader2 class="w-3 h-3 animate-spin" />
					{:else}
						{t('minv_threshold_save')}
					{/if}
				</Button>
			</form>

			<Button
				variant="outline"
				size="sm"
				class="gap-1.5 rounded-xl text-xs font-bold cursor-pointer"
				disabled={loading}
				onclick={loadInventory}
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				{t('refresh')}
			</Button>
		</div>
	</div>

	<!-- 4 KPI Cards -->
	<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('minv_stat_total')}</p>
					<p class="text-2xl font-black text-slate-900 mt-1">
						{formatNumber(summary.total_products)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 flex items-center justify-center">
					<Boxes class="w-5 h-5 text-[#5B4DFF]" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('minv_stat_tracked')}</p>
					<p class="text-2xl font-black text-emerald-600 mt-1">
						{formatNumber(summary.tracked_count)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-emerald-50 flex items-center justify-center">
					<CheckCircle2 class="w-5 h-5 text-emerald-600" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('minv_stat_low')}</p>
					<p class="text-2xl font-black text-amber-600 mt-1">
						{formatNumber(summary.low_stock_count)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-amber-50 flex items-center justify-center">
					<AlertTriangle class="w-5 h-5 text-amber-500" />
				</div>
			</CardContent>
		</Card>

		<Card class="rounded-2xl border-slate-200/80 shadow-xs">
			<CardContent class="p-4 flex items-center justify-between">
				<div>
					<p class="text-xs font-semibold text-slate-500">{t('minv_stat_oos')}</p>
					<p class="text-2xl font-black text-rose-600 mt-1">
						{formatNumber(summary.out_of_stock_count)}
					</p>
				</div>
				<div class="w-10 h-10 rounded-xl bg-rose-50 flex items-center justify-center">
					<Ban class="w-5 h-5 text-rose-600" />
				</div>
			</CardContent>
		</Card>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-20 gap-2 text-xs text-slate-500">
			<Loader2 class="w-6 h-6 animate-spin text-[#5B4DFF]" />
			<span>{t('loading')}</span>
		</div>
	{:else}
		<!-- Quick Stock Update Card -->
		<div id="quick-stock-card" class="bg-white rounded-3xl border border-slate-200/90 p-5 space-y-4 shadow-xs">
			<div class="flex items-center justify-between flex-wrap gap-2">
				<h2 class="text-sm font-black text-slate-900 flex items-center gap-2">
					<Package class="w-4 h-4 text-[#5B4DFF]" />
					{t('minv_update_title')}
				</h2>

				<!-- Mode Toggle: Adjust (+/-) vs Set Exact Qty -->
				<div class="inline-flex rounded-xl bg-slate-100 p-1 gap-1">
					<button
						type="button"
						onclick={() => (updateMode = 'delta')}
						class="px-3 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer {updateMode ===
						'delta'
							? 'bg-white text-[#5B4DFF] shadow-xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						{t('minv_mode_delta')}
					</button>
					<button
						type="button"
						onclick={() => {
							updateMode = 'exact';
							if (selectedProduct) exactQty = Math.max(0, selectedProduct.stock_quantity || 0);
						}}
						class="px-3 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer {updateMode ===
						'exact'
							? 'bg-white text-[#5B4DFF] shadow-xs'
							: 'text-slate-600 hover:text-slate-900'}"
					>
						{t('minv_mode_exact')}
					</button>
				</div>
			</div>

			<form onsubmit={submitStockUpdate} class="space-y-4">
				{#if selectedProduct}
					<div class="bg-violet-50/70 border border-violet-200 rounded-2xl p-3.5 flex items-center justify-between gap-3">
						<div>
							<p class="text-sm font-black text-slate-900">{itemName(selectedProduct)}</p>
							<p class="text-xs text-slate-600 mt-0.5">
								{t('minv_current_stock')}:
								<strong class="{isItemOos(selectedProduct) ? 'text-rose-600' : 'text-[#5B4DFF]'}">
									{#if !selectedProduct.track_stock}
										{t('minv_badge_unlimited')}
									{:else if isItemOos(selectedProduct)}
										{t('minv_badge_oos')} ({formatNumber(selectedProduct.stock_quantity)})
									{:else}
										{formatNumber(selectedProduct.stock_quantity)} {t('minv_badge_pcs')}
									{/if}
								</strong>
							</p>
						</div>
						<button
							type="button"
							onclick={() => (selectedProductId = '')}
							class="text-xs font-bold text-[#5B4DFF] hover:underline cursor-pointer"
						>
							{t('minv_change_product')}
						</button>
					</div>
				{:else}
					<div>
						<label for="inv-prod-select" class="text-xs font-bold text-slate-700 block mb-1">
							{t('minv_select_product')}
						</label>
						<select
							id="inv-prod-select"
							bind:value={selectedProductId}
							onchange={() => {
								const found = items.find((i) => i.id === selectedProductId);
								if (found) exactQty = Math.max(0, found.stock_quantity || 0);
							}}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white outline-none focus:border-[#5B4DFF]"
						>
							<option value="">
								-- {t('minv_select_product')} ({formatNumber(items.length)}) --
							</option>
							{#each items as p (p.id)}
								<option value={p.id}>
									{itemName(p)}{itemCategory(p) ? ` (${itemCategory(p)})` : ''} — {isItemOos(p)
										? `[${t('minv_badge_oos')}]`
										: p.track_stock
											? `${formatNumber(p.stock_quantity)} ${t('minv_badge_pcs')}`
											: t('minv_badge_unlimited')}
								</option>
							{/each}
						</select>
					</div>
				{/if}

				<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3.5">
					<div>
						<label for="inv-qty-input" class="block text-xs font-bold text-slate-700 mb-1">
							{t('minv_field_qty')} ({updateMode === 'delta' ? t('minv_mode_delta') : t('minv_mode_exact')})
						</label>
						{#if updateMode === 'delta'}
							<div class="flex items-center gap-1.5">
								<button
									type="button"
									aria-label="Decrease quantity"
									onclick={() => (changeQty = Number(changeQty) - 1)}
									class="w-9 h-10 rounded-xl bg-rose-50 text-rose-600 border border-rose-200 flex items-center justify-center hover:bg-rose-100 cursor-pointer shrink-0"
								>
									<Minus class="w-4 h-4" />
								</button>
								<input
									id="inv-qty-input"
									type="number"
									bind:value={changeQty}
									class="w-full h-10 text-center px-2 rounded-xl border border-slate-200 text-sm font-bold outline-none focus:border-[#5B4DFF]"
								/>
								<button
									type="button"
									aria-label="Increase quantity"
									onclick={() => (changeQty = Number(changeQty) + 1)}
									class="w-9 h-10 rounded-xl bg-emerald-50 text-emerald-600 border border-emerald-200 flex items-center justify-center hover:bg-emerald-100 cursor-pointer shrink-0"
								>
									<Plus class="w-4 h-4" />
								</button>
							</div>
						{:else}
							<input
								id="inv-qty-input"
								type="number"
								min="0"
								bind:value={exactQty}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm font-bold outline-none focus:border-[#5B4DFF]"
							/>
						{/if}
					</div>

					<div>
						<label for="inv-reason-select" class="block text-xs font-bold text-slate-700 mb-1">
							{t('minv_field_reason')}
						</label>
						<select
							id="inv-reason-select"
							bind:value={reason}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm bg-white outline-none focus:border-[#5B4DFF]"
						>
							<option value="restock">{t('minv_reason_restock')}</option>
							<option value="manual">{t('minv_reason_manual')}</option>
							<option value="return">{t('minv_reason_return')}</option>
							<option value="expiry">{t('minv_reason_expiry')}</option>
						</select>
					</div>

					<div class="sm:col-span-2">
						<label for="inv-notes-input" class="block text-xs font-bold text-slate-700 mb-1">
							{t('minv_field_notes')}
						</label>
						<input
							id="inv-notes-input"
							type="text"
							bind:value={notes}
							placeholder={t('minv_field_notes_ph')}
							class="w-full h-10 px-3 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div class="flex justify-end">
					<Button
						type="submit"
						class="bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white font-bold h-10 px-5 rounded-xl text-xs cursor-pointer gap-1.5"
						disabled={updating || !selectedProductId}
					>
						{#if updating}
							<Loader2 class="w-3.5 h-3.5 animate-spin" />
							{t('minv_btn_updating')}
						{:else}
							{t('minv_btn_update')}
						{/if}
					</Button>
				</div>
			</form>
		</div>

		<!-- Low-Stock & Out-of-Stock Alerts Card -->
		<div class="bg-white rounded-3xl border border-slate-200/90 overflow-hidden shadow-xs">
			<div class="p-4 border-b border-slate-100 flex items-center justify-between gap-2">
				<div class="flex items-center gap-2">
					<AlertTriangle class="w-4 h-4 text-amber-500" />
					<h2 class="text-sm font-black text-slate-900">
						{t('minv_alerts_title')} ({formatNumber(alerts.length)})
					</h2>
				</div>
			</div>

			<div class="divide-y divide-slate-100">
				{#each alerts as alert (alert.product_id)}
					<div class="p-4 flex flex-wrap items-center justify-between gap-3 hover:bg-slate-50/70 transition-colors">
						<div class="flex items-center gap-3 min-w-0">
							<div
								class="w-10 h-10 rounded-xl shrink-0 {alert.is_out_of_stock
									? 'bg-rose-100'
									: 'bg-amber-100'} flex items-center justify-center"
							>
								<Package
									class="w-5 h-5 {alert.is_out_of_stock ? 'text-rose-600' : 'text-amber-600'}"
								/>
							</div>
							<div class="min-w-0">
								<p class="text-sm font-bold text-slate-900 truncate">{alert.product_name}</p>
								<p class="text-[11px] text-slate-500">
									{t('minv_threshold_label')}: {formatNumber(alert.threshold)}
								</p>
							</div>
						</div>

						<div class="flex items-center flex-wrap gap-2">
							<Badge
								class="{alert.is_out_of_stock
									? 'bg-rose-100 text-rose-700 border-rose-200'
									: 'bg-amber-100 text-amber-700 border-amber-200'} border text-xs font-bold"
							>
								{alert.is_out_of_stock
									? t('minv_badge_oos')
									: `${formatNumber(alert.current_stock)} ${t('minv_badge_low')}`}
							</Badge>

							<Button
								size="sm"
								variant="outline"
								disabled={busyProductId === alert.product_id}
								onclick={() => quickRestock(alert.product_id)}
								class="h-8 rounded-xl text-[11px] font-bold text-emerald-700 border-emerald-200 hover:bg-emerald-50 cursor-pointer"
							>
								{#if busyProductId === alert.product_id}
									<Loader2 class="w-3 h-3 animate-spin" />
								{:else}
									{t('minv_quick_restock')}
								{/if}
							</Button>

							<Button
								size="sm"
								variant="outline"
								onclick={() => selectProductForUpdate(alert.product_id)}
								class="h-8 rounded-xl text-[11px] font-bold cursor-pointer gap-1"
							>
								<Pencil class="w-3 h-3" />
								{t('edit')}
							</Button>

							<Button
								size="sm"
								variant="outline"
								onclick={() => openLogs(alert.product_id, alert.product_name)}
								aria-label={t('minv_logs_title')}
								class="h-8 w-8 p-0 rounded-xl text-[#5B4DFF] border-violet-200 hover:bg-violet-50 cursor-pointer"
							>
								<History class="w-3.5 h-3.5" />
							</Button>
						</div>
					</div>
				{:else}
					<div class="p-8 text-center text-sm text-slate-500">
						<CheckCircle2 class="w-8 h-8 mx-auto mb-2 text-emerald-500" />
						{t('minv_all_good')}
					</div>
				{/each}
			</div>
		</div>

		<!-- All Products Stock Overview Card -->
		<div class="bg-white rounded-3xl border border-slate-200/90 overflow-hidden shadow-xs">
			<div class="p-4 border-b border-slate-100 space-y-3">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<h2 class="text-sm font-black text-slate-900">
						{t('minv_all_products_title')} ({formatNumber(filteredItems.length)})
					</h2>

					<div class="relative w-full sm:w-72">
						<label for="inv-search" class="sr-only">{t('search')}</label>
						<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						<input
							id="inv-search"
							type="search"
							bind:value={searchQuery}
							placeholder={t('minv_search_ph')}
							class="w-full h-9 pl-9 pr-3 rounded-xl border border-slate-200 bg-slate-50/70 focus:bg-white text-xs outline-none focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<!-- Filter Tabs -->
				<div class="flex items-center flex-wrap gap-2">
					{#each [
						{ id: 'all', label: t('minv_filter_all'), count: tabCounts.all },
						{ id: 'low', label: t('minv_filter_low'), count: tabCounts.low },
						{ id: 'oos', label: t('minv_filter_oos'), count: tabCounts.oos },
						{ id: 'untracked', label: t('minv_filter_untracked'), count: tabCounts.untracked }
					] as tab (tab.id)}
						<button
							type="button"
							onclick={() => (filterTab = tab.id as StockFilter)}
							class="px-3 py-1 rounded-full text-xs font-bold border transition-all cursor-pointer flex items-center gap-1.5 {filterTab ===
							tab.id
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
								: 'bg-white text-slate-600 border-slate-200 hover:border-slate-300'}"
						>
							<span>{tab.label}</span>
							<span
								class="px-1.5 py-0.5 rounded-full text-[10px] {filterTab === tab.id
									? 'bg-white/20 text-white'
									: 'bg-slate-100 text-slate-500'}"
							>
								{formatNumber(tab.count)}
							</span>
						</button>
					{/each}
				</div>
			</div>

			<div class="divide-y divide-slate-100">
				{#each filteredItems as prod (prod.id)}
					{@const oos = isItemOos(prod)}
					{@const low = isItemLow(prod)}
					<div class="p-4 flex flex-wrap items-center justify-between gap-3 hover:bg-slate-50/70 transition-colors">
						<div class="min-w-0 flex-1">
							<div class="flex items-center flex-wrap gap-2">
								<p class="text-sm font-bold text-slate-900">{itemName(prod)}</p>
								{#if prod.price > 0}
									<span class="text-[11px] font-semibold text-slate-400">
										{formatPrice(Math.round(prod.price / 100))}
									</span>
								{/if}
							</div>
							{#if itemCategory(prod)}
								<p class="text-[11px] text-slate-500 mt-0.5">{itemCategory(prod)}</p>
							{/if}
						</div>

						<div class="flex items-center flex-wrap gap-2.5">
							<!-- Stock Badge -->
							{#if !prod.track_stock}
								<Badge class="bg-slate-100 text-slate-700 border border-slate-200 text-xs font-bold">
									{t('minv_badge_unlimited')}
								</Badge>
							{:else if oos}
								<Badge class="bg-rose-100 text-rose-700 border border-rose-200 text-xs font-bold">
									{t('minv_badge_oos')}
								</Badge>
							{:else if low}
								<Badge class="bg-amber-100 text-amber-700 border border-amber-200 text-xs font-bold">
									{formatNumber(prod.stock_quantity)} {t('minv_badge_pcs')}
								</Badge>
							{:else}
								<Badge class="bg-emerald-100 text-emerald-700 border border-emerald-200 text-xs font-bold">
									{formatNumber(prod.stock_quantity)} {t('minv_badge_pcs')}
								</Badge>
							{/if}

							<!-- Track Stock Toggle Switch -->
							<button
								type="button"
								role="switch"
								aria-checked={prod.track_stock}
								disabled={busyProductId === prod.id}
								onclick={() => toggleTrackStock(prod, !prod.track_stock)}
								class="flex items-center gap-2 px-2.5 py-1 rounded-xl border transition-colors cursor-pointer disabled:opacity-50 {prod.track_stock
									? 'bg-violet-50/80 border-violet-200 text-[#5B4DFF]'
									: 'bg-slate-50 border-slate-200/80 text-slate-500'}"
							>
								<span class="text-[11px] font-semibold">
									{t('minv_track_toggle')}
								</span>
								<span
									class="relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors {prod.track_stock
										? 'bg-[#5B4DFF]'
										: 'bg-slate-300'}"
								>
									<span
										class="inline-block h-3 w-3 rounded-full bg-white shadow-xs transition-transform {prod.track_stock
											? 'translate-x-3.5'
											: 'translate-x-0.5'}"
									></span>
								</span>
							</button>

							<!-- Quick +10 Restock -->
							<Button
								size="sm"
								variant="outline"
								disabled={busyProductId === prod.id}
								onclick={() => quickRestock(prod.id)}
								class="h-8 rounded-xl text-[11px] font-bold text-emerald-700 border-emerald-200 hover:bg-emerald-50 cursor-pointer"
							>
								{t('minv_quick_restock')}
							</Button>

							<!-- Quick Set 0 -->
							{#if !oos}
								<Button
									size="sm"
									variant="outline"
									disabled={busyProductId === prod.id}
									onclick={() => quickMarkOos(prod.id)}
									class="h-8 rounded-xl text-[11px] font-bold text-rose-600 border-rose-200 hover:bg-rose-50 cursor-pointer"
								>
									{t('minv_mark_oos')}
								</Button>
							{/if}

							<!-- Select / Edit -->
							<Button
								size="sm"
								variant="outline"
								onclick={() => selectProductForUpdate(prod.id)}
								class="h-8 rounded-xl text-[11px] font-bold cursor-pointer gap-1"
							>
								<Pencil class="w-3 h-3" />
								{t('edit')}
							</Button>

							<!-- History -->
							<Button
								size="sm"
								variant="outline"
								onclick={() => openLogs(prod.id, itemName(prod))}
								aria-label={t('minv_logs_title')}
								class="h-8 w-8 p-0 rounded-xl text-[#5B4DFF] border-violet-200 hover:bg-violet-50 cursor-pointer"
							>
								<History class="w-3.5 h-3.5" />
							</Button>
						</div>
					</div>
				{:else}
					<div class="p-10 text-center text-xs text-slate-400">
						{i18n.isBangla ? 'এই ফিল্টারে কোনো প্রোডাক্ট পাওয়া যায়নি' : 'No products match the current filter'}
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>

<!-- Stock Change History Modal -->
<Dialog.Root
	open={logsOpen}
	onOpenChange={(open) => {
		logsOpen = open;
	}}
>
	<Dialog.Content class="sm:max-w-lg rounded-2xl p-0 overflow-hidden">
		<Dialog.Header class="p-5 pb-3 border-b border-slate-100">
			<Dialog.Title class="text-sm font-black text-slate-900 flex items-center gap-2">
				<History class="w-4 h-4 text-[#5B4DFF]" />
				<span>{t('minv_logs_title')}</span>
			</Dialog.Title>
			{#if logsProductName}
				<Dialog.Description class="text-xs font-bold text-[#5B4DFF] pt-0.5">
					{logsProductName}
				</Dialog.Description>
			{/if}
		</Dialog.Header>

		<div class="max-h-[55vh] overflow-y-auto divide-y divide-slate-100">
			{#if logsLoading}
				<div class="p-8 flex items-center justify-center gap-2 text-xs text-slate-500">
					<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					<span>{t('loading')}</span>
				</div>
			{:else if logs.length === 0}
				<div class="p-8 text-center text-xs text-slate-400">
					{t('minv_no_logs')}
				</div>
			{:else}
				{#each logs as log (log.id)}
					<div class="p-4 flex items-start justify-between gap-3">
						<div class="space-y-1 min-w-0">
							<div class="flex items-center flex-wrap gap-1.5">
								<Badge class="border text-[10px] font-bold {reasonBadgeClass(log.reason)}">
									{reasonLabel(log.reason)}
								</Badge>
								{#if log.reference_id}
									<span class="text-[10px] font-mono text-slate-500 bg-slate-100 px-1.5 py-0.5 rounded">
										#{log.reference_id.slice(0, 8)}
									</span>
								{/if}
							</div>
							{#if log.notes}
								<p class="text-xs text-slate-600">{log.notes}</p>
							{/if}
							<p class="text-[10px] text-slate-400 inline-flex items-center gap-1">
								<Clock class="w-3 h-3" />
								{formatTimestamp(log.created_at)}
							</p>
						</div>

						<span
							class="text-sm font-black shrink-0 {log.change_qty > 0
								? 'text-emerald-600'
								: log.change_qty < 0
									? 'text-rose-600'
									: 'text-slate-500'}"
						>
							{log.change_qty > 0 ? '+' : ''}{formatNumber(log.change_qty)}
						</span>
					</div>
				{/each}
			{/if}
		</div>
	</Dialog.Content>
</Dialog.Root>
