<script lang="ts" module>
	export interface ModifierOption {
		id: string;
		name: string;
		name_bn?: string;
		price?: number;
		price_delta?: number;
		is_default?: boolean;
		is_available?: boolean;
	}

	export interface ModifierGroup {
		id: string;
		name: string;
		name_bn?: string;
		is_mandatory: boolean;
		selection_type: 'single' | 'multiple';
		min_select: number;
		max_select: number;
		options: ModifierOption[];
	}
</script>

<script lang="ts">
	/**
	 * Unified item-level modifier renderer: the ONE UI for every store/vertical's option
	 * groups, replacing the three legacy shapes (`addon_groups`, `variants`, `addons`) that used
	 * to each get their own bespoke markup. A group with `selection_type: 'single'` renders as
	 * radios (the option with `is_default` pre-selected); `'multiple'` renders as checkboxes with
	 * a live counter that disables further picks once `max_select` is reached. Mandatory groups
	 * are tracked so the caller (the Add to Cart button) can be disabled until every one of them
	 * has a valid selection.
	 */
	import { Check } from 'lucide-svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { country } from '$lib/stores/country.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';

	let {
		groups,
		isMinorUnits = false,
		selections = $bindable<Record<string, string[]>>({}),
		isValid = $bindable(true),
		extraPrice = $bindable(0)
	}: {
		groups: ModifierGroup[];
		/** Whether `option.price` arrives in the country's minor currency units (e.g. paisa/cents). */
		isMinorUnits?: boolean;
		selections?: Record<string, string[]>;
		isValid?: boolean;
		extraPrice?: number;
	} = $props();

	function optionLabel(o: ModifierOption): string {
		return i18n.isBangla ? o.name_bn || o.name : o.name;
	}
	function groupLabel(g: ModifierGroup): string {
		return i18n.isBangla ? g.name_bn || g.name : g.name;
	}
	function optionPrice(opt: ModifierOption): number {
		return opt.price_delta ?? opt.price ?? 0;
	}
	function optionMajorPrice(opt: ModifierOption): number {
		const raw = optionPrice(opt);
		return isMinorUnits ? raw / 100 : raw;
	}

	// Seed defaults once per group set: single groups auto-select their is_default option,
	// matching how a merchant configures the "normal"/most common choice.
	let seededFor = $state<string>('');
	$effect(() => {
		const key = groups.map((g) => g.id).join(',');
		if (key === seededFor) return;
		seededFor = key;
		const next: Record<string, string[]> = {};
		for (const g of groups) {
			if (g.selection_type === 'single') {
				const def = g.options.find((o) => o.is_default && o.is_available !== false) ?? g.options.find((o) => o.is_available !== false);
				next[g.id] = def ? [def.id] : [];
			} else {
				next[g.id] = (selections[g.id] ?? []).filter((id) => g.options.some((o) => o.id === id));
			}
		}
		selections = next;
	});

	function selectSingle(group: ModifierGroup, optionId: string) {
		selections = { ...selections, [group.id]: [optionId] };
	}

	function toggleMultiple(group: ModifierGroup, optionId: string) {
		const current = selections[group.id] ?? [];
		if (current.includes(optionId)) {
			selections = { ...selections, [group.id]: current.filter((id) => id !== optionId) };
			return;
		}
		const max = group.max_select || Infinity;
		if (current.length >= max) return; // disabled past max_select
		selections = { ...selections, [group.id]: [...current, optionId] };
	}

	$effect(() => {
		let total = 0;
		for (const g of groups) {
			const picked = selections[g.id] ?? [];
			for (const optId of picked) {
				const opt = g.options.find((o) => o.id === optId);
				if (opt) total += optionMajorPrice(opt);
			}
		}
		extraPrice = total;
	});

	$effect(() => {
		isValid = groups.every((g) => {
			if (!g.is_mandatory) return true;
			const picked = (selections[g.id] ?? []).length;
			const min = Math.max(1, g.min_select || 1);
			return picked >= min;
		});
	});
</script>

<div class="space-y-4 rounded-2xl border border-slate-200/80 dark:border-slate-700 bg-slate-50/70 dark:bg-slate-800/50 p-3.5">
	{#each groups as group (group.id)}
		{@const picked = selections[group.id] ?? []}
		{@const atMax = group.selection_type === 'multiple' && group.max_select > 0 && picked.length >= group.max_select}
		<div class="space-y-2">
			<div class="flex items-center justify-between gap-2 text-xs font-bold text-slate-800 dark:text-slate-200">
				<span>{groupLabel(group)}</span>
				<span class="flex items-center gap-1.5">
					{#if group.selection_type === 'multiple' && group.max_select > 0}
						<span class="text-[10px] font-semibold text-slate-400">{picked.length}/{group.max_select}</span>
					{/if}
					{#if group.is_mandatory}
						<span class="text-[10px] px-1.5 py-0.5 rounded bg-rose-100 text-rose-700">{t('ui_required')}</span>
					{:else}
						<span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-200 dark:bg-slate-700 text-slate-500 dark:text-slate-400">{t('ui_optional_badge')}</span>
					{/if}
				</span>
			</div>
			<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
				{#each group.options as opt (opt.id)}
					{@const active = picked.includes(opt.id)}
					{@const disabled = opt.is_available === false || (group.selection_type === 'multiple' && atMax && !active)}
					{@const majorPrice = optionMajorPrice(opt)}
					<button
						type="button"
						disabled={disabled}
						onclick={() => (group.selection_type === 'single' ? selectSingle(group, opt.id) : toggleMultiple(group, opt.id))}
						class="flex items-center gap-2.5 p-2 rounded-xl border text-left transition-all {active
							? 'bg-[#00EB79]/15 border-[#00EB79] ring-1 ring-[#00EB79] text-slate-900 dark:text-white'
							: 'bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-slate-400'} {disabled ? 'opacity-40 cursor-not-allowed' : 'cursor-pointer'}"
					>
						<span
							class="flex h-4 w-4 shrink-0 items-center justify-center border {active ? 'bg-[#00EB79] border-[#00EB79]' : 'border-slate-300 dark:border-slate-600'} {group.selection_type === 'single' ? 'rounded-full' : 'rounded-md'}"
						>
							{#if active}<Check class="h-3 w-3 text-[#04110D]" />{/if}
						</span>
						<div class="flex-1 min-w-0">
							<div class="text-xs font-bold truncate">{optionLabel(opt)}</div>
							<div class="text-[11px] font-mono {active ? 'text-emerald-600 dark:text-[#00EB79] font-bold' : 'text-slate-400'}">
								{majorPrice > 0 ? `+${formatCurrency(majorPrice, country.current)}` : t('ui_included')}
							</div>
						</div>
					</button>
				{/each}
			</div>
		</div>
	{/each}
</div>
