<script lang="ts">
	import { mediaUrl } from '$lib/utils/media-url';
	import { formatPrice } from '$lib/i18n/index.svelte.js';
	import { CheckCircle2, Loader2, Package, Plus } from 'lucide-svelte';

	export interface MasterPickItem {
		id: string;
		category_name?: string;
		vertical: string;
		name: string;
		name_bn?: string | null;
		short_name?: string | null;
		brand?: string | null;
		sku?: string | null;
		description?: string | null;
		images?: string[];
		default_price: number;
		currency?: string;
		unit?: string | null;
		already_added: boolean;
	}

	interface Props {
		item: MasterPickItem;
		storeCurrency: string;
		adopting: boolean;
		onQuickAdd: (payload: {
			item: MasterPickItem;
			price: number;
			shortName: string;
			stockQuantity: number;
		}) => void;
	}

	let { item, storeCurrency, adopting, onQuickAdd }: Props = $props();

	let priceInput = $state(item.default_price ? (item.default_price / 100).toFixed(2) : '');
	let shortCode = $state(item.short_name || '');
	let stockInput = $state('20');

	function submit() {
		const parsedPrice = Number.parseFloat(priceInput);
		if (Number.isNaN(parsedPrice) || parsedPrice < 0) return;
		onQuickAdd({
			item,
			price: parsedPrice,
			shortName: shortCode.trim(),
			stockQuantity: Math.max(0, Number.parseInt(stockInput, 10) || 0)
		});
	}
</script>

<div class="rounded-2xl border border-slate-200/90 dark:border-slate-800 bg-white dark:bg-slate-900 p-3.5 flex flex-col gap-3 shadow-2xs hover:border-emerald-300 dark:hover:border-emerald-700 transition-colors">
	<div class="flex items-start gap-3">
		{#if item.images?.[0]}
			<img src={mediaUrl(item.images[0])} alt={item.name} class="w-14 h-14 rounded-xl object-cover border border-slate-200 dark:border-slate-700 shrink-0" />
		{:else}
			<div class="w-14 h-14 rounded-xl bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-400 shrink-0">
				<Package class="w-6 h-6" />
			</div>
		{/if}
		<div class="min-w-0 flex-1">
			<div class="flex items-start justify-between gap-2">
				<h3 class="text-sm font-bold text-slate-900 dark:text-white leading-tight line-clamp-2">{item.name}</h3>
				{#if item.already_added}
					<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950 text-emerald-700 dark:text-emerald-300 text-[10px] font-bold shrink-0">
						<CheckCircle2 class="w-3 h-3" /> In Menu
					</span>
				{/if}
			</div>
			<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 truncate">
				{item.category_name || item.vertical}
				{#if item.default_price}
					· Ref {formatPrice(item.default_price, item.currency || storeCurrency)}
				{/if}
			</p>
		</div>
	</div>

	{#if !item.already_added}
		<div class="grid grid-cols-3 gap-2 pt-1 border-t border-slate-100 dark:border-slate-800">
			<div>
				<label class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-0.5" for={`price-${item.id}`}>
					Price ({storeCurrency})
				</label>
				<input
					id={`price-${item.id}`}
					type="number"
					step="0.01"
					min="0"
					bind:value={priceInput}
					placeholder="0.00"
					class="w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2 py-1.5 text-xs font-semibold text-slate-900 dark:text-white"
				/>
			</div>
			<div>
				<label class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-0.5" for={`code-${item.id}`}>
					Short Code
				</label>
				<input
					id={`code-${item.id}`}
					type="text"
					maxlength="60"
					bind:value={shortCode}
					placeholder="CK"
					class="w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2 py-1.5 text-xs font-semibold uppercase text-slate-900 dark:text-white"
				/>
			</div>
			<div>
				<label class="block text-[10px] font-bold text-slate-500 dark:text-slate-400 mb-0.5" for={`qty-${item.id}`}>
					Qty
				</label>
				<input
					id={`qty-${item.id}`}
					type="number"
					min="0"
					bind:value={stockInput}
					class="w-full rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 px-2 py-1.5 text-xs font-semibold text-slate-900 dark:text-white"
				/>
			</div>
		</div>

		<button
			type="button"
			disabled={adopting || !priceInput}
			onclick={submit}
			class="w-full py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-xs font-bold inline-flex items-center justify-center gap-1.5 transition-colors cursor-pointer"
		>
			{#if adopting}
				<Loader2 class="w-3.5 h-3.5 animate-spin" />
				<span>Adding...</span>
			{:else}
				<Plus class="w-3.5 h-3.5" />
				<span>Add to My Menu</span>
			{/if}
		</button>
	{/if}
</div>
