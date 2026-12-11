<script lang="ts">
	import { Plus, Trash2, Layers, Barcode, Tag } from 'lucide-svelte';

	export interface SkuVariantRow {
		id?: string;
		name: string;
		size?: string;
		color?: string;
		pack?: string;
		sku: string;
		barcode: string;
		price: number;
		stock_quantity: number;
		is_available: boolean;
	}

	interface Props {
		variants?: SkuVariantRow[];
		currencySymbol?: string;
		defaultPrice?: number;
	}

	let {
		variants = $bindable<SkuVariantRow[]>([]),
		currencySymbol = '',
		defaultPrice = 0
	}: Props = $props();

	function addVariant() {
		variants = [
			...variants,
			{
				name: '',
				size: '',
				color: '',
				pack: '',
				sku: '',
				barcode: '',
				price: defaultPrice > 0 ? defaultPrice : 0,
				stock_quantity: 10,
				is_available: true
			}
		];
	}

	function removeVariant(idx: number) {
		variants = variants.filter((_, i) => i !== idx);
	}

	function syncAutoName(row: SkuVariantRow) {
		if (row.name.trim()) return;
		const parts = [row.size?.trim(), row.color?.trim(), row.pack?.trim()].filter(Boolean);
		if (parts.length > 0) {
			row.name = parts.join(' / ');
		}
	}
</script>

<div class="rounded-2xl border border-slate-200 bg-white p-4 shadow-2xs">
	<div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-slate-100">
		<div>
			<h3 class="flex items-center gap-2 text-sm font-bold text-slate-900">
				<Layers class="h-4 w-4 text-emerald-600" />
				Retail SKU Variants (Size / Color / Pack)
			</h3>
			<p class="mt-0.5 text-xs text-slate-500">
				Each variant tracks its own SKU, barcode, selling price, and stock quantity at checkout.
			</p>
		</div>
		<button
			type="button"
			onclick={addVariant}
			class="inline-flex items-center gap-1.5 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-semibold text-emerald-700 hover:bg-emerald-100"
		>
			<Plus class="h-3.5 w-3.5" />
			Add SKU Variant
		</button>
	</div>

	{#if variants.length === 0}
		<p class="py-5 text-center text-xs text-slate-400">
			No SKU variants added. Add rows if this item comes in different sizes, colors, or pack weights (e.g. 250ml, 500ml, 1L).
		</p>
	{:else}
		<div class="mt-3 space-y-3">
			{#each variants as row, i (i)}
				<div class="rounded-xl border border-slate-200 bg-slate-50/70 p-3">
					<div class="flex items-start justify-between gap-2">
						<div class="grid flex-1 grid-cols-1 gap-2.5 sm:grid-cols-4">
							<div class="sm:col-span-2">
								<label class="mb-1 block text-[11px] font-semibold text-slate-600">Variant Label *</label>
								<input
									type="text"
									bind:value={row.name}
									placeholder="e.g. 500ml Bottle / Large Red"
									class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs focus:border-emerald-500 focus:outline-none"
								/>
							</div>
							<div>
								<label class="mb-1 block text-[11px] font-semibold text-slate-600">
									Price ({currencySymbol}) *
								</label>
								<input
									type="number"
									step="0.01"
									min="0"
									bind:value={row.price}
									class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs focus:border-emerald-500 focus:outline-none"
								/>
							</div>
							<div>
								<label class="mb-1 block text-[11px] font-semibold text-slate-600">Stock Qty *</label>
								<input
									type="number"
									min="0"
									bind:value={row.stock_quantity}
									class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs focus:border-emerald-500 focus:outline-none"
								/>
							</div>
						</div>
						<button
							type="button"
							onclick={() => removeVariant(i)}
							class="mt-5 rounded-lg p-1.5 text-rose-500 hover:bg-rose-50"
							title="Remove variant"
						>
							<Trash2 class="h-4 w-4" />
						</button>
					</div>

					<div class="mt-2.5 grid grid-cols-2 gap-2.5 sm:grid-cols-5">
						<div>
							<label class="mb-1 block text-[11px] font-medium text-slate-500">Size</label>
							<input
								type="text"
								bind:value={row.size}
								onblur={() => syncAutoName(row)}
								placeholder="S / M / L"
								class="w-full rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs focus:border-emerald-500 focus:outline-none"
							/>
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-medium text-slate-500">Color</label>
							<input
								type="text"
								bind:value={row.color}
								onblur={() => syncAutoName(row)}
								placeholder="Black / Red"
								class="w-full rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs focus:border-emerald-500 focus:outline-none"
							/>
						</div>
						<div>
							<label class="mb-1 block text-[11px] font-medium text-slate-500">Pack Size</label>
							<input
								type="text"
								bind:value={row.pack}
								onblur={() => syncAutoName(row)}
								placeholder="500ml / 6-pack"
								class="w-full rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs focus:border-emerald-500 focus:outline-none"
							/>
						</div>
						<div>
							<label class="mb-1 flex items-center gap-1 text-[11px] font-medium text-slate-500">
								<Tag class="h-3 w-3" /> SKU
							</label>
							<input
								type="text"
								bind:value={row.sku}
								placeholder="SKU-001"
								class="w-full rounded-lg border border-slate-200 bg-white px-2 py-1 text-xs focus:border-emerald-500 focus:outline-none"
							/>
						</div>
						<div>
							<label class="mb-1 flex items-center gap-1 text-[11px] font-medium text-slate-500">
								<Barcode class="h-3 w-3" /> Barcode
							</label>
							<input
								type="text"
								bind:value={row.barcode}
								placeholder="EAN/UPC"
								class="w-full rounded-lg border border-slate-200 bg-white px-2 py-1 font-mono text-xs focus:border-emerald-500 focus:outline-none"
							/>
						</div>
					</div>

					<div class="mt-2 flex items-center justify-end">
						<label class="inline-flex cursor-pointer items-center gap-1.5 text-xs text-slate-600">
							<input
								type="checkbox"
								bind:checked={row.is_available}
								class="h-3.5 w-3.5 rounded border-slate-300 text-emerald-600"
							/>
							Available for sale
						</label>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
