<script lang="ts">
	import { Badge } from '$lib/components/ui/badge/index.js';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu/index.js';
	import {
		Plus,
		Minus,
		Check,
		X,
		Loader2,
		EllipsisVertical as MoreVertical,
		History,
		Ban,
		PackagePlus,
		Infinity as InfinityIcon,
		Boxes
	} from 'lucide-svelte';
	import { formatNumber } from '$lib/i18n/index.svelte.js';
	import { tr } from '../../_lib/format';
	import {
		REASONS,
		isLow,
		isOos,
		itemCategory,
		itemName,
		reasonLabel,
		type InventoryItem,
		type StockPayload,
		type StockReason
	} from '../shared';

	let {
		item,
		threshold,
		selected,
		busy,
		onselect,
		onsave,
		onlogs
	}: {
		item: InventoryItem;
		threshold: number;
		selected: boolean;
		busy: boolean;
		onselect: (checked: boolean) => void;
		onsave: (item: InventoryItem, payload: StockPayload, successText: string) => Promise<boolean>;
		onlogs: (item: InventoryItem) => void;
	} = $props();

	let draft = $state(0);
	let dirty = $state(false);
	let enableTrack = $state(false);
	let reasonSel = $state<StockReason | ''>('');

	// keep the editor in sync with live data until the user starts typing
	$effect(() => {
		if (!dirty) draft = item.stock_quantity;
	});

	const editing = $derived(item.track_stock || enableTrack);
	const oos = $derived(isOos(item));
	const low = $derived(isLow(item, threshold));
	const autoReason = $derived<StockReason>(draft > item.stock_quantity ? 'restock' : 'manual');
	const reason = $derived<StockReason>(reasonSel || autoReason);
	const pct = $derived(Math.max(0, Math.min(100, (item.stock_quantity / Math.max(threshold * 3, 1)) * 100)));
	const changed = $derived(enableTrack || draft !== item.stock_quantity);

	function setDraft(v: number) {
		dirty = true;
		draft = Math.max(0, Math.min(1_000_000, Math.round(Number.isFinite(v) ? v : 0)));
	}

	function startTracking() {
		enableTrack = true;
		dirty = true;
		draft = item.stock_quantity > 0 ? item.stock_quantity : 10;
	}

	function cancel() {
		dirty = false;
		enableTrack = false;
		reasonSel = '';
		draft = item.stock_quantity;
	}

	async function save() {
		if (!changed || busy) return;
		const payload: StockPayload = enableTrack
			? { product_id: item.id, set_qty: draft, track_stock: true, reason }
			: { product_id: item.id, change_qty: draft - item.stock_quantity, reason };
		const ok = await onsave(
			item,
			payload,
			enableTrack ? tr('Stock tracking started', 'স্টক ট্র্যাকিং চালু হয়েছে') : tr('Stock updated', 'স্টক আপডেট হয়েছে')
		);
		if (ok) cancel();
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Enter') {
			e.preventDefault();
			void save();
		} else if (e.key === 'Escape') {
			cancel();
		}
	}

	const td = 'px-3 py-3 align-middle';
</script>

<tr class="border-b border-slate-100 {selected ? 'bg-violet-50/50' : oos ? 'bg-rose-50/30' : 'bg-white'}">
	<td class="{td} w-10">
		<input
			type="checkbox"
			class="w-4 h-4 accent-[#5B4DFF] cursor-pointer"
			checked={selected}
			onchange={(e) => onselect(e.currentTarget.checked)}
			aria-label={tr('Select', 'নির্বাচন')}
		/>
	</td>

	<td class="{td} min-w-48">
		<p class="text-sm font-black text-slate-900 leading-tight">{itemName(item)}</p>
		{#if itemCategory(item)}
			<p class="text-[11px] font-bold text-slate-400 mt-0.5">{itemCategory(item)}</p>
		{/if}
	</td>

	<td class="{td} whitespace-nowrap">
		{#if oos}
			<Badge class="border text-[10px] font-bold bg-rose-100 text-rose-700 border-rose-200">
				<Ban class="w-3 h-3 mr-1" />{tr('Out of stock', 'স্টক আউট')}
			</Badge>
		{:else if low}
			<Badge class="border text-[10px] font-bold bg-amber-100 text-amber-700 border-amber-200">
				{formatNumber(item.stock_quantity)} {tr('left', 'বাকি')}
			</Badge>
		{:else if !item.track_stock}
			<Badge class="border text-[10px] font-bold bg-slate-100 text-slate-600 border-slate-200">
				<InfinityIcon class="w-3 h-3 mr-1" />{tr('Unlimited', 'আনলিমিটেড')}
			</Badge>
		{:else}
			<Badge class="border text-[10px] font-bold bg-emerald-100 text-emerald-700 border-emerald-200">
				{tr('In stock', 'স্টকে আছে')}
			</Badge>
		{/if}
	</td>

	<td class="{td} w-40">
		{#if item.track_stock}
			<div class="flex items-center gap-2">
				<span class="text-sm font-black text-slate-900 tabular-nums w-10 text-right">
					{formatNumber(item.stock_quantity)}
				</span>
				<div class="flex-1 h-1.5 rounded-full bg-slate-100 overflow-hidden" aria-hidden="true">
					<div
						class="h-full rounded-full {oos ? 'bg-rose-500' : low ? 'bg-amber-500' : 'bg-emerald-500'}"
						style="width: {oos ? 0 : Math.max(pct, 6)}%"
					></div>
				</div>
			</div>
		{:else}
			<span class="text-xs text-slate-400">—</span>
		{/if}
	</td>

	<td class="{td}">
		{#if editing}
			<div class="flex flex-wrap items-center gap-1.5">
				<div class="inline-flex items-center rounded-lg border border-slate-200 bg-white overflow-hidden">
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center text-slate-600 hover:bg-slate-100 cursor-pointer disabled:opacity-40"
						onclick={() => setDraft(draft - 1)}
						disabled={busy || draft <= 0}
						aria-label={tr('Decrease', 'কমান')}
					>
						<Minus class="w-3.5 h-3.5" />
					</button>
					<input
						type="number"
						min="0"
						inputmode="numeric"
						class="w-14 h-8 text-center text-sm font-black text-slate-900 border-x border-slate-200 outline-none focus:bg-violet-50 tabular-nums"
						value={draft}
						oninput={(e) => setDraft(Number(e.currentTarget.value))}
						onkeydown={onKey}
						disabled={busy}
						aria-label={tr('Quantity', 'পরিমাণ')}
					/>
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center text-slate-600 hover:bg-slate-100 cursor-pointer disabled:opacity-40"
						onclick={() => setDraft(draft + 1)}
						disabled={busy}
						aria-label={tr('Increase', 'বাড়ান')}
					>
						<Plus class="w-3.5 h-3.5" />
					</button>
				</div>

				{#if changed}
					{#if !enableTrack}
						<select
							class="h-8 rounded-lg border border-slate-200 bg-white text-[11px] font-bold text-slate-700 px-1.5 cursor-pointer"
							value={reason}
							onchange={(e) => (reasonSel = e.currentTarget.value as StockReason)}
							disabled={busy}
							aria-label={tr('Reason', 'কারণ')}
						>
							{#each REASONS as r (r)}
								<option value={r}>{reasonLabel(r)}</option>
							{/each}
						</select>
					{/if}
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center rounded-lg bg-[#5B4DFF] text-white hover:bg-[#4a3ee6] cursor-pointer disabled:opacity-60"
						onclick={save}
						disabled={busy}
						aria-label={tr('Save', 'সেভ')}
					>
						{#if busy}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Check class="w-4 h-4" />{/if}
					</button>
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center rounded-lg border border-slate-200 text-slate-500 hover:bg-slate-100 cursor-pointer"
						onclick={cancel}
						disabled={busy}
						aria-label={tr('Cancel', 'বাতিল')}
					>
						<X class="w-4 h-4" />
					</button>
				{:else if busy}
					<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
				{/if}
			</div>
		{:else}
			<button
				type="button"
				class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-slate-200 bg-white text-xs font-bold text-slate-700 hover:bg-slate-50 cursor-pointer disabled:opacity-60"
				onclick={startTracking}
				disabled={busy}
			>
				<Boxes class="w-3.5 h-3.5 text-[#5B4DFF]" />
				{tr('Track stock', 'স্টক ট্র্যাক করুন')}
			</button>
		{/if}
	</td>

	<td class="{td} text-right w-12">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger
				class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-slate-600 hover:bg-slate-100 cursor-pointer"
				aria-label={tr('Actions', 'অ্যাকশন')}
			>
				<MoreVertical class="w-4 h-4" />
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-52">
				{#if item.track_stock}
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, change_qty: 10, reason: 'restock', notes: 'Quick +10 restock' }, tr('+10 added', '+১০ যুক্ত হয়েছে'))}
					>
						<PackagePlus class="w-3.5 h-3.5" /> {tr('Add +10', '+১০ রিস্টক')}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, change_qty: 50, reason: 'restock', notes: 'Quick +50 restock' }, tr('+50 added', '+৫০ যুক্ত হয়েছে'))}
					>
						<PackagePlus class="w-3.5 h-3.5" /> {tr('Add +50', '+৫০ রিস্টক')}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, set_qty: 0, track_stock: true, reason: 'manual', notes: 'Marked out of stock' }, tr('Marked out of stock', 'স্টক আউট করা হয়েছে'))}
					>
						<Ban class="w-3.5 h-3.5" /> {tr('Mark out of stock', 'স্টক আউট করুন')}
					</DropdownMenu.Item>
					<DropdownMenu.Separator />
				{/if}
				<DropdownMenu.Item onSelect={() => onlogs(item)}>
					<History class="w-3.5 h-3.5" /> {tr('History', 'ইতিহাস')}
				</DropdownMenu.Item>
				{#if item.track_stock}
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, track_stock: false, reason: 'manual', notes: 'Stopped tracking' }, tr('Tracking stopped', 'ট্র্যাকিং বন্ধ হয়েছে'))}
					>
						<InfinityIcon class="w-3.5 h-3.5" /> {tr('Stop tracking (unlimited)', 'ট্র্যাকিং বন্ধ (আনলিমিটেড)')}
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</td>
</tr>
