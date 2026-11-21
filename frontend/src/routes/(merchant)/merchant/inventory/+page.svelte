<script lang="ts">
	import { onMount } from 'svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Boxes,
		CheckCircle2,
		Ban,
		AlertTriangle,
		Search,
		RefreshCw,
		Loader2,
		PackagePlus,
		X,
		Package
	} from 'lucide-svelte';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import { tr } from '../_lib/format';
	import { Poller } from '../_lib/poller.svelte';
	import LiveIndicator from '../_components/LiveIndicator.svelte';
	import ConfirmDialog from '../_components/ConfirmDialog.svelte';
	import InventoryRow from './_components/InventoryRow.svelte';
	import StockLogsDialog from './_components/StockLogsDialog.svelte';
	import {
		errMsg,
		fetchInventory,
		fetchLogs,
		isLow,
		isOos,
		itemCategory,
		itemName,
		postStock,
		putThreshold,
		type InventoryItem,
		type InventoryOverview,
		type SortKey,
		type StockFilter,
		type StockLog,
		type StockPayload,
		type StockResult
	} from './shared';

	let items = $state<InventoryItem[]>([]);
	let threshold = $state(5);
	let thresholdInput = $state(5);
	let thresholdDirty = $state(false);
	let savingThreshold = $state(false);

	let filterTab = $state<StockFilter>('all');
	let searchQuery = $state('');
	let categoryFilter = $state('');
	let sortKey = $state<SortKey>('name');

	let selected = $state<Record<string, boolean>>({});
	let busy = $state<Record<string, boolean>>({});
	let bulkBusy = $state(false);
	let confirmOosOpen = $state(false);

	let logsOpen = $state(false);
	let logsLoading = $state(false);
	let logsProduct = $state('');
	let logs = $state<StockLog[]>([]);
	let logsSeq = 0;

	const poller = new Poller<InventoryOverview>({
		fetcher: () => fetchInventory(),
		onData: (d) => {
			items = d.items;
			threshold = d.low_stock_threshold;
			if (!thresholdDirty) thresholdInput = d.low_stock_threshold;
		},
		intervalMs: 30000,
		toMessage: (e) => errMsg(e, tr('Failed to load inventory', 'স্টক তথ্য লোড ব্যর্থ'))
	});

	onMount(() => {
		poller.start();
		return () => poller.stop();
	});

	// ---- derived numbers (always consistent with local edits) ----
	const summary = $derived({
		total: items.length,
		tracked: items.filter((i) => i.track_stock).length,
		low: items.filter((i) => isLow(i, threshold)).length,
		oos: items.filter((i) => isOos(i)).length,
		units: items.reduce((a, i) => a + (i.track_stock ? i.stock_quantity : 0), 0)
	});

	const tabCounts = $derived({
		all: items.length,
		low: summary.low,
		oos: summary.oos,
		untracked: items.filter((i) => !i.track_stock).length
	});

	const categories = $derived(
		[...new Set(items.map((i) => itemCategory(i)).filter(Boolean))].sort((a, b) => a.localeCompare(b))
	);

	const visible = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		const list = items.filter((it) => {
			if (filterTab === 'low' && !isLow(it, threshold)) return false;
			if (filterTab === 'oos' && !isOos(it)) return false;
			if (filterTab === 'untracked' && it.track_stock) return false;
			if (categoryFilter && itemCategory(it) !== categoryFilter) return false;
			if (!q) return true;
			return (
				(it.name || '').toLowerCase().includes(q) ||
				(it.name_bn || '').toLowerCase().includes(q) ||
				(it.category_name || '').toLowerCase().includes(q) ||
				(it.category_name_bn || '').toLowerCase().includes(q)
			);
		});
		const byName = (a: InventoryItem, b: InventoryItem) => itemName(a).localeCompare(itemName(b));
		const stockOf = (i: InventoryItem, empty: number) => (i.track_stock ? i.stock_quantity : empty);
		if (sortKey === 'name') list.sort(byName);
		else if (sortKey === 'stock_asc')
			list.sort((a, b) => stockOf(a, Infinity) - stockOf(b, Infinity) || byName(a, b));
		else if (sortKey === 'stock_desc')
			list.sort((a, b) => stockOf(b, -1) - stockOf(a, -1) || byName(a, b));
		else
			list.sort(
				(a, b) => new Date(b.updated_at ?? 0).getTime() - new Date(a.updated_at ?? 0).getTime()
			);
		return list;
	});

	const selectedIds = $derived(visible.filter((i) => selected[i.id]).map((i) => i.id));
	const allVisibleSelected = $derived(visible.length > 0 && selectedIds.length === visible.length);
	const selectedTracked = $derived(visible.filter((i) => selected[i.id] && i.track_stock).length);

	const chips = $derived<{ key: StockFilter; label: string; n: number; tone: string }[]>([
		{ key: 'all', label: tr('All', 'সব'), n: tabCounts.all, tone: '' },
		{ key: 'low', label: tr('Low stock', 'লো-স্টক'), n: tabCounts.low, tone: 'text-amber-700' },
		{ key: 'oos', label: tr('Out of stock', 'স্টক আউট'), n: tabCounts.oos, tone: 'text-rose-700' },
		{ key: 'untracked', label: tr('Untracked', 'আনট্র্যাকড'), n: tabCounts.untracked, tone: '' }
	]);

	// ---- mutations: update locally from the response, no page reload ----
	function applyResult(r: StockResult) {
		const now = new Date().toISOString();
		items = items.map((it) =>
			it.id === r.product_id
				? {
						...it,
						stock_quantity: r.stock_quantity,
						track_stock: r.track_stock,
						is_available: r.is_available,
						updated_at: now
					}
				: it
		);
	}

	async function saveStock(item: InventoryItem, payload: StockPayload, okText: string): Promise<boolean> {
		if (busy[item.id]) return false;
		busy[item.id] = true;
		try {
			const r = await postStock(payload);
			if (r) applyResult(r);
			else void poller.refresh(true);
			toast.success(`${itemName(item)}: ${okText}`);
			return true;
		} catch (err) {
			toast.error(errMsg(err, tr('Stock update failed', 'স্টক আপডেট ব্যর্থ')));
			return false;
		} finally {
			busy[item.id] = false;
		}
	}

	async function runBulk(build: (it: InventoryItem) => StockPayload, okText: string) {
		const targets = items.filter((i) => selected[i.id] && i.track_stock);
		if (targets.length === 0 || bulkBusy) return;
		bulkBusy = true;
		targets.forEach((t) => (busy[t.id] = true));
		try {
			const results = await Promise.allSettled(targets.map((t) => postStock(build(t))));
			let fail = 0;
			results.forEach((r, i) => {
				if (r.status === 'fulfilled') {
					if (r.value) applyResult(r.value);
					selected[targets[i].id] = false;
				} else fail++;
			});
			const ok = targets.length - fail;
			if (ok > 0) toast.success(`${okText} (${formatNumber(ok)})`);
			if (fail > 0)
				toast.error(tr(`${fail} item(s) failed`, `${formatNumber(fail)}টি আইটেম ব্যর্থ হয়েছে`));
			if (fail > 0) void poller.refresh(true);
		} finally {
			targets.forEach((t) => (busy[t.id] = false));
			bulkBusy = false;
		}
	}

	function bulkRestock(n: number) {
		void runBulk(
			(it) => ({ product_id: it.id, change_qty: n, reason: 'restock', notes: `Bulk +${n} restock` }),
			tr(`+${n} added`, `+${formatNumber(n)} যুক্ত হয়েছে`)
		);
	}

	function bulkOos() {
		confirmOosOpen = false;
		void runBulk(
			(it) => ({ product_id: it.id, set_qty: 0, track_stock: true, reason: 'manual', notes: 'Bulk marked out of stock' }),
			tr('Marked out of stock', 'স্টক আউট করা হয়েছে')
		);
	}

	function toggleAll(checked: boolean) {
		for (const it of visible) selected[it.id] = checked;
	}

	async function saveThreshold(e: SubmitEvent) {
		e.preventDefault();
		const val = Math.round(Number(thresholdInput));
		if (!Number.isFinite(val) || val < 1 || val > 1000) {
			toast.error(tr('Threshold must be between 1 and 1000', 'থ্রেশহোল্ড ১ থেকে ১০০০ এর মধ্যে হতে হবে'));
			return;
		}
		savingThreshold = true;
		try {
			await putThreshold(val);
			threshold = val;
			thresholdInput = val;
			thresholdDirty = false;
			toast.success(tr('Low-stock threshold updated', 'লো-স্টক থ্রেশহোল্ড সংরক্ষিত হয়েছে'));
		} catch (err) {
			toast.error(errMsg(err, tr('Failed to save threshold', 'থ্রেশহোল্ড সেভ ব্যর্থ')));
		} finally {
			savingThreshold = false;
		}
	}

	async function openLogs(item: InventoryItem) {
		const seq = ++logsSeq;
		logsProduct = itemName(item);
		logs = [];
		logsOpen = true;
		logsLoading = true;
		try {
			const l = await fetchLogs(item.id);
			if (seq === logsSeq) logs = l;
		} catch (err) {
			if (seq === logsSeq) toast.error(errMsg(err, tr('Failed to load stock history', 'লগ লোড করতে সমস্যা')));
		} finally {
			if (seq === logsSeq) logsLoading = false;
		}
	}

	const th = 'px-3 py-2.5 text-left text-[11px] font-black uppercase tracking-wide text-slate-500';
	const selectCls =
		'h-9 rounded-xl border border-slate-200 bg-white text-xs font-bold text-slate-700 px-2.5 cursor-pointer';
</script>

<svelte:head>
	<title>{tr('Inventory', 'ইনভেন্টরি ম্যানেজমেন্ট')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-5 max-w-6xl mx-auto">
	<!-- header -->
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<h1 class="text-xl sm:text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2">
				<Package class="w-6 h-6 text-[#5B4DFF]" />
				{tr('Inventory & Stock', 'ইনভেন্টরি ও স্টক ম্যানেজমেন্ট')}
			</h1>
			<p class="text-xs sm:text-sm text-slate-500 mt-1">
				{tr(
					'Edit stock right in the table. Orders deduct stock automatically.',
					'টেবিলেই সরাসরি স্টক বদলান। অর্ডার হলে স্টক নিজে থেকে কমে যায়।'
				)}
			</p>
		</div>
		<div class="flex items-center gap-2">
			<LiveIndicator
				failed={poller.failed}
				hidden={poller.hidden}
				paused={poller.paused}
				lastUpdated={poller.lastUpdated}
				errorMessage={poller.errorMessage}
				onretry={() => poller.refresh(true)}
			/>
			<Button variant="outline" size="sm" onclick={() => poller.refresh(true)} disabled={poller.refreshing}>
				<RefreshCw class="w-4 h-4 {poller.refreshing ? 'animate-spin' : ''}" />
				{tr('Refresh', 'রিফ্রেশ')}
			</Button>
		</div>
	</div>

	{#if poller.loading && !poller.hasLoadedOnce}
		<div class="py-20 flex items-center justify-center gap-2 text-sm text-slate-500">
			<Loader2 class="w-5 h-5 animate-spin text-[#5B4DFF]" />
			{tr('Loading...', 'লোড হচ্ছে...')}
		</div>
	{:else}
		<!-- KPI -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
			{#each [
				{ label: tr('Total products', 'মোট প্রোডাক্ট'), v: summary.total, icon: Boxes, cls: 'text-slate-700 bg-slate-100', filter: 'all' },
				{ label: tr('Tracked', 'ট্র্যাকড'), v: summary.tracked, icon: CheckCircle2, cls: 'text-emerald-700 bg-emerald-100', filter: null },
				{ label: tr('Low stock', 'লো-স্টক'), v: summary.low, icon: AlertTriangle, cls: 'text-amber-700 bg-amber-100', filter: 'low' },
				{ label: tr('Out of stock', 'স্টক আউট'), v: summary.oos, icon: Ban, cls: 'text-rose-700 bg-rose-100', filter: 'oos' }
			] as k (k.label)}
				<button
					type="button"
					class="text-left rounded-2xl border border-slate-200 bg-white p-4 flex items-center gap-3 {k.filter ? 'hover:border-[#5B4DFF]/40 cursor-pointer' : 'cursor-default'}"
					onclick={() => k.filter && (filterTab = k.filter as StockFilter)}
				>
					<span class="w-10 h-10 rounded-xl inline-flex items-center justify-center {k.cls}">
						<k.icon class="w-5 h-5" />
					</span>
					<span>
						<span class="block text-xl font-black text-slate-900 leading-none">{formatNumber(k.v)}</span>
						<span class="block text-[11px] font-bold text-slate-500 mt-1">{k.label}</span>
					</span>
				</button>
			{/each}
		</div>

		<!-- toolbar -->
		<div class="rounded-2xl border border-slate-200 bg-white p-3 space-y-3">
			<div class="flex flex-wrap items-center gap-2">
				<div class="relative flex-1 min-w-48">
					<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
					<input
						type="search"
						bind:value={searchQuery}
						placeholder={tr('Search product or category...', 'প্রোডাক্ট বা ক্যাটাগরি খুঁজুন...')}
						class="w-full h-9 pl-9 pr-3 rounded-xl border border-slate-200 text-sm outline-none focus:border-[#5B4DFF]"
					/>
				</div>
				<select bind:value={categoryFilter} class={selectCls} aria-label={tr('Category', 'ক্যাটাগরি')}>
					<option value="">{tr('All categories', 'সব ক্যাটাগরি')}</option>
					{#each categories as c (c)}<option value={c}>{c}</option>{/each}
				</select>
				<select bind:value={sortKey} class={selectCls} aria-label={tr('Sort', 'সর্ট')}>
					<option value="name">{tr('Name A–Z', 'নাম (A–Z)')}</option>
					<option value="stock_asc">{tr('Stock: low → high', 'স্টক: কম → বেশি')}</option>
					<option value="stock_desc">{tr('Stock: high → low', 'স্টক: বেশি → কম')}</option>
					<option value="recent">{tr('Recently updated', 'সদ্য আপডেট')}</option>
				</select>
				<form class="inline-flex items-center gap-1.5" onsubmit={saveThreshold}>
					<label for="inv-threshold" class="text-[11px] font-bold text-slate-500 whitespace-nowrap">
						{tr('Low-stock at ≤', 'লো-স্টক ≤')}
					</label>
					<input
						id="inv-threshold"
						type="number"
						min="1"
						max="1000"
						bind:value={thresholdInput}
						oninput={() => (thresholdDirty = true)}
						class="w-16 h-9 rounded-xl border border-slate-200 text-sm font-bold text-center outline-none focus:border-[#5B4DFF]"
					/>
					{#if thresholdDirty && Number(thresholdInput) !== threshold}
						<Button type="submit" size="sm" disabled={savingThreshold}>
							{#if savingThreshold}<Loader2 class="w-4 h-4 animate-spin" />{/if}
							{tr('Save', 'সেভ')}
						</Button>
					{/if}
				</form>
			</div>

			<div class="flex flex-wrap items-center gap-1.5" role="tablist" aria-label={tr('Stock filter', 'স্টক ফিল্টার')}>
				{#each chips as c (c.key)}
					<button
						type="button"
						role="tab"
						aria-selected={filterTab === c.key}
						onclick={() => (filterTab = c.key)}
						class="h-8 px-3 rounded-full text-xs font-bold border cursor-pointer inline-flex items-center gap-1.5 {filterTab === c.key
							? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
							: 'bg-white text-slate-600 border-slate-200 hover:bg-slate-50'}"
					>
						{c.label}
						<span class="text-[10px] px-1.5 rounded-full {filterTab === c.key ? 'bg-white/20 text-white' : 'bg-slate-100 ' + (c.n > 0 ? c.tone : '')}">
							{formatNumber(c.n)}
						</span>
					</button>
				{/each}
			</div>

			{#if selectedIds.length > 0}
				<div class="flex flex-wrap items-center gap-2 rounded-xl bg-violet-50 border border-violet-100 px-3 py-2">
					<span class="text-xs font-black text-[#5B4DFF]">
						{formatNumber(selectedIds.length)} {tr('selected', 'নির্বাচিত')}
					</span>
					{#if selectedTracked > 0}
						<Button size="sm" variant="outline" disabled={bulkBusy} onclick={() => bulkRestock(10)}>
							<PackagePlus class="w-4 h-4" /> +10
						</Button>
						<Button size="sm" variant="outline" disabled={bulkBusy} onclick={() => bulkRestock(50)}>
							<PackagePlus class="w-4 h-4" /> +50
						</Button>
						<Button size="sm" variant="outline" disabled={bulkBusy} onclick={() => (confirmOosOpen = true)}>
							<Ban class="w-4 h-4" /> {tr('Mark out of stock', 'স্টক আউট')}
						</Button>
					{:else}
						<span class="text-[11px] text-slate-500">
							{tr('Bulk actions apply to tracked items only', 'বাল্ক অ্যাকশন শুধু ট্র্যাকড আইটেমে কাজ করে')}
						</span>
					{/if}
					<button
						type="button"
						class="ml-auto inline-flex items-center gap-1 text-xs font-bold text-slate-500 hover:text-slate-800 cursor-pointer"
						onclick={() => toggleAll(false)}
					>
						<X class="w-3.5 h-3.5" />{tr('Clear', 'বাতিল')}
					</button>
				</div>
			{/if}
		</div>

		<!-- table -->
		<div class="rounded-2xl border border-slate-200 bg-white overflow-hidden">
			{#if visible.length === 0}
				<div class="p-12 text-center text-sm text-slate-400">
					{#if items.length === 0}
						{tr('No products yet. Add products from the menu first.', 'এখনো কোনো প্রোডাক্ট নেই। আগে মেনুতে প্রোডাক্ট যোগ করুন।')}
					{:else if filterTab === 'all' && !searchQuery && !categoryFilter}
						{tr('Nothing to show', 'দেখানোর কিছু নেই')}
					{:else}
						{tr('No products match these filters', 'এই ফিল্টারে কোনো প্রোডাক্ট নেই')}
					{/if}
				</div>
			{:else}
				<div class="overflow-x-auto">
					<table class="w-full min-w-176 text-left">
						<thead class="bg-slate-50 border-b border-slate-200">
							<tr>
								<th class="{th} w-10">
									<input
										type="checkbox"
										class="w-4 h-4 accent-[#5B4DFF] cursor-pointer"
										checked={allVisibleSelected}
										onchange={(e) => toggleAll(e.currentTarget.checked)}
										aria-label={tr('Select all', 'সব নির্বাচন')}
									/>
								</th>
								<th class={th}>{tr('Product', 'প্রোডাক্ট')}</th>
								<th class={th}>{tr('Status', 'অবস্থা')}</th>
								<th class={th}>{tr('In stock', 'স্টক')}</th>
								<th class={th}>{tr('Adjust', 'পরিবর্তন')}</th>
								<th class="{th} w-12"></th>
							</tr>
						</thead>
						<tbody>
							{#each visible as item (item.id)}
								<InventoryRow
									{item}
									{threshold}
									selected={!!selected[item.id]}
									busy={!!busy[item.id]}
									onselect={(c) => (selected[item.id] = c)}
									onsave={saveStock}
									onlogs={openLogs}
								/>
							{/each}
						</tbody>
					</table>
				</div>
				<p class="px-4 py-2 border-t border-slate-100 text-[11px] text-slate-400">
					{tr(
						`Showing ${visible.length} of ${items.length} • ${summary.units} units in stock`,
						`${formatNumber(items.length)}টির মধ্যে ${formatNumber(visible.length)}টি দেখাচ্ছে • মোট ${formatNumber(summary.units)} ইউনিট স্টকে`
					)}
				</p>
			{/if}
		</div>
	{/if}
</div>

<StockLogsDialog
	open={logsOpen}
	productName={logsProduct}
	{logs}
	loading={logsLoading}
	onclose={() => (logsOpen = false)}
/>

<ConfirmDialog
	open={confirmOosOpen}
	title={tr('Mark selected items out of stock?', 'নির্বাচিত আইটেম স্টক আউট করবেন?')}
	tone="warn"
	confirmLabel={tr('Mark out of stock', 'স্টক আউট করুন')}
	cancelLabel={tr('Cancel', 'বাতিল')}
	busy={bulkBusy}
	onconfirm={bulkOos}
	oncancel={() => (confirmOosOpen = false)}
>
	<p class="text-sm text-slate-600">
		{tr(
			`Stock of ${selectedTracked} tracked item(s) will be set to 0 and customers will not be able to order them.`,
			`${formatNumber(selectedTracked)}টি ট্র্যাকড আইটেমের স্টক ০ হবে এবং কাস্টমার অর্ডার করতে পারবে না।`
		)}
	</p>
</ConfirmDialog>
