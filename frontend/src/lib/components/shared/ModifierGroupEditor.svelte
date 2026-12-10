<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { country } from '$lib/stores/country.svelte';
	import { Plus, Trash2, Star, AlertCircle } from 'lucide-svelte';

	/**
	 * One option within a modifier group (e.g. "Large" under a "Size" group). `price_delta` is
	 * always edited/displayed in the active country's major currency unit (e.g. £1.50, ৳50) —
	 * conversion to/from minor units for the API happens only here, via `minorUnitsPerMajor`.
	 */
	export interface ModifierOption {
		id?: string;
		name: string;
		/** Major-unit price delta (e.g. 0.50 for £0.50). */
		price_delta: number;
		is_default: boolean;
		is_available: boolean;
	}

	export interface ModifierGroup {
		id?: string;
		name: string;
		is_mandatory: boolean;
		selection_type: 'single' | 'multiple';
		min_select: number;
		max_select: number;
		options: ModifierOption[];
	}

	let {
		groups = $bindable<ModifierGroup[]>([]),
		/** Minor units per major unit for this store's currency (e.g. 100 paisa/pence/cents per unit). */
		minorUnitsPerMajor = country.current.config?.minor_units_per_major ?? 100,
		/** When true, highlights missing group names / option names in red. */
		showValidation = false
	}: {
		groups?: ModifierGroup[];
		minorUnitsPerMajor?: number;
		showValidation?: boolean;
	} = $props();

	function addGroup() {
		groups = [
			...groups,
			{
				name: '',
				is_mandatory: false,
				selection_type: 'single',
				min_select: 0,
				max_select: 1,
				options: []
			}
		];
	}

	function removeGroup(gi: number) {
		groups = groups.filter((_, i) => i !== gi);
	}

	function addOption(gi: number) {
		groups = groups.map((g, i) => {
			if (i !== gi) return g;
			const nextOptions = [
				...g.options,
				{ name: '', price_delta: 0, is_default: g.options.length === 0, is_available: true }
			];
			// For optional multiple-choice groups, auto-scale max_select to option count
			const nextMax =
				g.selection_type === 'multiple' && !g.is_mandatory
					? Math.max(g.max_select || 1, nextOptions.length)
					: g.max_select;
			return { ...g, options: nextOptions, max_select: nextMax };
		});
	}

	function removeOption(gi: number, oi: number) {
		groups = groups.map((g, i) => {
			if (i !== gi) return g;
			const nextOptions = g.options.filter((_, j) => j !== oi);
			const nextMax =
				g.selection_type === 'multiple' && !g.is_mandatory
					? Math.max(1, nextOptions.length)
					: g.max_select;
			return { ...g, options: nextOptions, max_select: nextMax };
		});
	}

	function setDefaultOption(gi: number, oi: number) {
		groups = groups.map((g, i) =>
			i === gi
				? {
						...g,
						options: g.options.map((o, j) => ({
							...o,
							is_default: g.selection_type === 'single' ? j === oi : o.is_default
						}))
					}
				: g
		);
	}

	/** Converts every group's option price_delta to minor units for the API payload (e.g. before POST /products). */
	export function toMinorUnitsPayload(list: ModifierGroup[] = groups) {
		return list.map((g) => ({
			...g,
			max_select:
				g.selection_type === 'multiple'
					? Math.max(1, Number(g.max_select) || g.options.length || 1)
					: 1,
			min_select: g.is_mandatory ? Math.max(1, Number(g.min_select) || 1) : Math.max(0, Number(g.min_select) || 0),
			options: g.options.map((o) => {
				const numericDelta = Number(o.price_delta);
				const safeDelta = Number.isFinite(numericDelta) ? numericDelta : 0;
				return { ...o, price_delta: Math.round(safeDelta * minorUnitsPerMajor) };
			})
		}));
	}
</script>

<div class="space-y-4">
	{#each groups as group, gi (group.id ?? gi)}
		{@const groupNameInvalid = showValidation && !group.name.trim()}
		<div
			class="rounded-2xl border p-4 space-y-3 shadow-xs transition-colors {groupNameInvalid
				? 'border-rose-400 bg-rose-50/30 ring-1 ring-rose-500/20'
				: 'border-slate-200/80 bg-white'}"
		>
			<div class="flex items-start gap-3">
				<div class="flex-1 space-y-2">
					<div>
						<Input
							bind:value={group.name}
							placeholder="Group name (e.g. Size, Toppings)"
							class="font-bold {groupNameInvalid ? 'border-rose-500 ring-1 ring-rose-500/30 bg-white' : ''}"
						/>
						{#if groupNameInvalid}
							<p class="mt-1 inline-flex items-center gap-1 text-[11px] font-semibold text-rose-600">
								<AlertCircle class="w-3 h-3" />
								Group name is required
							</p>
						{/if}
					</div>
					<div class="flex flex-wrap items-center gap-4 text-xs">
						<label class="flex items-center gap-2">
							<Switch
								bind:checked={group.is_mandatory}
								size="sm"
								onCheckedChange={(checked) => {
									if (checked && group.min_select < 1) group.min_select = 1;
									if (!checked) {
										group.min_select = 0;
										if (group.selection_type === 'multiple') {
											group.max_select = Math.max(1, group.options.length);
										}
									}
								}}
							/>
							<span class="font-medium text-slate-600">Mandatory</span>
						</label>
						<label class="flex items-center gap-2">
							<span class="font-medium text-slate-600">Selection</span>
							<select
								bind:value={group.selection_type}
								class="rounded-lg border border-slate-200 px-2 py-1 text-xs"
								onchange={() => {
									if (group.selection_type === 'single') {
										group.max_select = 1;
									} else {
										group.max_select = Math.max(1, group.options.length);
									}
								}}
							>
								<option value="single">Single</option>
								<option value="multiple">Multiple</option>
							</select>
						</label>
						{#if group.selection_type === 'multiple'}
							<label class="flex items-center gap-2">
								<span class="font-medium text-slate-600">Min</span>
								<Input type="number" min="0" bind:value={group.min_select} class="w-16 h-8 text-xs" />
							</label>
							<label class="flex items-center gap-2">
								<span class="font-medium text-slate-600">Max</span>
								<Input type="number" min="1" bind:value={group.max_select} class="w-16 h-8 text-xs" />
							</label>
						{/if}
					</div>
				</div>
				<Button type="button" variant="ghost" size="icon" onclick={() => removeGroup(gi)} aria-label="Remove group">
					<Trash2 class="w-4 h-4 text-rose-500" />
				</Button>
			</div>

			<div class="space-y-2">
				{#each group.options as option, oi (option.id ?? oi)}
					{@const optNameInvalid = showValidation && !option.name.trim()}
					<div class="space-y-1">
						<div class="flex items-center gap-2">
							<button
								type="button"
								class="shrink-0 p-1 rounded-full {option.is_default ? 'text-amber-500' : 'text-slate-300 hover:text-slate-400'}"
								title="Default option"
								onclick={() => setDefaultOption(gi, oi)}
							>
								<Star class="w-4 h-4" fill={option.is_default ? 'currentColor' : 'none'} />
							</button>
							<Input
								bind:value={option.name}
								placeholder="Option name"
								class="flex-1 {optNameInvalid ? 'border-rose-500 ring-1 ring-rose-500/30 bg-rose-50/40' : ''}"
							/>
							<div class="flex items-center gap-1 w-28">
								<span class="text-xs text-slate-500">{country.currencySymbol}</span>
								<Input
									type="number"
									step="0.01"
									inputmode="decimal"
									bind:value={option.price_delta}
									placeholder="0.50"
									class="w-full"
								/>
							</div>
							<label class="flex items-center gap-1 text-[11px] text-slate-500">
								<Switch bind:checked={option.is_available} size="sm" />
								Available
							</label>
							<Button type="button" variant="ghost" size="icon" onclick={() => removeOption(gi, oi)} aria-label="Remove option">
								<Trash2 class="w-3.5 h-3.5 text-slate-400" />
							</Button>
						</div>
						{#if optNameInvalid}
							<p class="pl-8 text-[11px] font-semibold text-rose-600">Option name is required</p>
						{/if}
					</div>
				{/each}
				<Button type="button" variant="outline" size="sm" onclick={() => addOption(gi)} class="text-xs">
					<Plus class="w-3.5 h-3.5 mr-1" /> Add Option
				</Button>
			</div>
		</div>
	{/each}

	<Button type="button" variant="outline" onclick={addGroup} class="w-full border-dashed">
		<Plus class="w-4 h-4 mr-1.5" /> Add Modifier Group
	</Button>
</div>
