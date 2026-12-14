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
	import { formatNumber, t} from '$lib/i18n/index.svelte.js';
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
			enableTrack ? t('stock_tracking_started') : t('stock_updated')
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

<tr class="border-b border-border {selected ? 'bg-violet-50/50' : oos ? 'bg-rose-50/30' : 'bg-background'}">
	<td class="{td} w-10">
		<input
			type="checkbox"
			class="w-4 h-4 accent-primary cursor-pointer"
			checked={selected}
			onchange={(e) => onselect(e.currentTarget.checked)}
			aria-label={t('select')}
		/>
	</td>

	<td class="{td} min-w-48">
		<p class="text-sm font-black text-foreground leading-tight">{itemName(item)}</p>
		{#if itemCategory(item)}
			<p class="text-[11px] font-bold text-muted-foreground mt-0.5">{itemCategory(item)}</p>
		{/if}
	</td>

	<td class="{td} whitespace-nowrap">
		{#if oos}
			<Badge class="border text-[10px] font-bold bg-rose-100 text-rose-700 border-rose-200">
				<Ban class="w-3 h-3 mr-1" />{t('out_of_stock')}
			</Badge>
		{:else if low}
			<Badge class="border text-[10px] font-bold bg-amber-100 text-amber-700 border-amber-200">
				{formatNumber(item.stock_quantity)} {t('minv_badge_low')}
			</Badge>
		{:else if !item.track_stock}
			<Badge class="border text-[10px] font-bold bg-muted text-muted-foreground border-border">
				<InfinityIcon class="w-3 h-3 mr-1" />{t('minv_badge_unlimited')}
			</Badge>
		{:else}
			<Badge class="border text-[10px] font-bold bg-emerald-100 text-emerald-700 border-emerald-200">
				{t('in_stock')}
			</Badge>
		{/if}
	</td>

	<td class="{td} w-40">
		{#if item.track_stock}
			<div class="flex items-center gap-2">
				<span class="text-sm font-black text-foreground tabular-nums w-10 text-right">
					{formatNumber(item.stock_quantity)}
				</span>
				<div class="flex-1 h-1.5 rounded-full bg-muted overflow-hidden" aria-hidden="true">
					<div
						class="h-full rounded-full {oos ? 'bg-rose-500' : low ? 'bg-amber-500' : 'bg-emerald-500'}"
						style="width: {oos ? 0 : Math.max(pct, 6)}%"
					></div>
				</div>
			</div>
		{:else}
			<span class="text-xs text-muted-foreground">—</span>
		{/if}
	</td>

	<td class="{td}">
		{#if editing}
			<div class="flex flex-wrap items-center gap-1.5">
				<div class="inline-flex items-center rounded-lg border border-border bg-background overflow-hidden">
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center text-muted-foreground hover:bg-muted cursor-pointer disabled:opacity-40"
						onclick={() => setDraft(draft - 1)}
						disabled={busy || draft <= 0}
						aria-label={t('decrease')}
					>
						<Minus class="w-3.5 h-3.5" />
					</button>
					<input
						type="number"
						min="0"
						inputmode="numeric"
						class="w-14 h-8 text-center text-sm font-black text-foreground border-x border-border outline-none focus:bg-violet-50 tabular-nums"
						value={draft}
						oninput={(e) => setDraft(Number(e.currentTarget.value))}
						onkeydown={onKey}
						disabled={busy}
						aria-label={t('minv_field_qty')}
					/>
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center text-muted-foreground hover:bg-muted cursor-pointer disabled:opacity-40"
						onclick={() => setDraft(draft + 1)}
						disabled={busy}
						aria-label={t('increase')}
					>
						<Plus class="w-3.5 h-3.5" />
					</button>
				</div>

				{#if changed}
					{#if !enableTrack}
						<select
							class="h-8 rounded-lg border border-border bg-background text-[11px] font-bold text-foreground px-1.5 cursor-pointer"
							value={reason}
							onchange={(e) => (reasonSel = e.currentTarget.value as StockReason)}
							disabled={busy}
							aria-label={t('minv_field_reason')}
						>
							{#each REASONS as r (r)}
								<option value={r}>{reasonLabel(r)}</option>
							{/each}
						</select>
					{/if}
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center rounded-lg bg-primary text-white hover:bg-[#4a3ee6] cursor-pointer disabled:opacity-60"
						onclick={save}
						disabled={busy}
						aria-label={t('minv_threshold_save')}
					>
						{#if busy}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Check class="w-4 h-4" />{/if}
					</button>
					<button
						type="button"
						class="w-8 h-8 inline-flex items-center justify-center rounded-lg border border-border text-muted-foreground hover:bg-muted cursor-pointer"
						onclick={cancel}
						disabled={busy}
						aria-label={t('pm_cancel')}
					>
						<X class="w-4 h-4" />
					</button>
				{:else if busy}
					<Loader2 class="w-4 h-4 animate-spin text-primary" />
				{/if}
			</div>
		{:else}
			<button
				type="button"
				class="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg border border-border bg-background text-xs font-bold text-foreground hover:bg-muted cursor-pointer disabled:opacity-60"
				onclick={startTracking}
				disabled={busy}
			>
				<Boxes class="w-3.5 h-3.5 text-primary" />
				{t('track_stock')}
			</button>
		{/if}
	</td>

	<td class="{td} text-right w-12">
		<DropdownMenu.Root>
			<DropdownMenu.Trigger
				class="inline-flex items-center justify-center w-8 h-8 rounded-lg text-muted-foreground hover:bg-muted cursor-pointer"
				aria-label={t('actions')}
			>
				<MoreVertical class="w-4 h-4" />
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-52">
				{#if item.track_stock}
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, change_qty: 10, reason: 'restock', notes: 'Quick +10 restock' }, t('10_added'))}
					>
						<PackagePlus class="w-3.5 h-3.5" /> {t('add_10')}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, change_qty: 50, reason: 'restock', notes: 'Quick +50 restock' }, t('50_added'))}
					>
						<PackagePlus class="w-3.5 h-3.5" /> {t('add_50')}
					</DropdownMenu.Item>
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, set_qty: 0, track_stock: true, reason: 'manual', notes: 'Marked out of stock' }, t('marked_out_of_stock'))}
					>
						<Ban class="w-3.5 h-3.5" /> {t('mark_out_of_stock')}
					</DropdownMenu.Item>
					<DropdownMenu.Separator />
				{/if}
				<DropdownMenu.Item onSelect={() => onlogs(item)}>
					<History class="w-3.5 h-3.5" /> {t('history')}
				</DropdownMenu.Item>
				{#if item.track_stock}
					<DropdownMenu.Item
						onSelect={() =>
							onsave(item, { product_id: item.id, track_stock: false, reason: 'manual', notes: 'Stopped tracking' }, t('tracking_stopped'))}
					>
						<InfinityIcon class="w-3.5 h-3.5" /> {t('stop_tracking_unlimited')}
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Content>
		</DropdownMenu.Root>
	</td>
</tr>
