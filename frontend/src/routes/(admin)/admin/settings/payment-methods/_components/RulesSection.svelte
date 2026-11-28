<script lang="ts">
	import { ArrowDown, ArrowUp } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { inputCls, labelCls } from '../_lib/styles';
	import type { Draft, GatewayId } from '../_lib/types';

	let { draft = $bindable(), gateway }: { draft: Draft; gateway: GatewayId | null } = $props();

	const isCod = $derived(gateway === 'cod');
	const bump = (delta: number) => (draft.sort_order = Math.max(0, (Number(draft.sort_order) || 0) + delta));
</script>

<div class="space-y-4 pt-2 border-t border-slate-100 dark:border-slate-800">
	<h3 class="text-sm font-semibold text-slate-900 dark:text-white pt-2">{t('pm_rules')}</h3>
	<div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
		{#if !isCod}
			<div>
				<label for="rule-min" class={labelCls}>{t('pm_min_amount')}</label>
				<input id="rule-min" type="number" min="0" step="0.01" inputmode="decimal" bind:value={draft.min_amount} class={inputCls} />
				<p class="text-[11px] text-slate-500 mt-1">{t('pm_zero_none')}</p>
			</div>
		{/if}
		<div>
			<label for="rule-max" class={labelCls}>{isCod ? t('pm_max_cod') : t('pm_max_amount')}</label>
			<input id="rule-max" type="number" min="0" step="0.01" inputmode="decimal" bind:value={draft.max_amount} class={inputCls} />
			<p class="text-[11px] text-slate-500 mt-1">{t('pm_zero_none')}</p>
		</div>
		<div>
			<label for="rule-fee" class={labelCls}>{t('pm_fee_pct')}</label>
			<input id="rule-fee" type="number" min="0" max="20" step="0.1" bind:value={draft.fee_pct} class={inputCls} />
		</div>
		<div>
			<label for="rule-sort" class={labelCls}>{t('pm_sort_order')}</label>
			<div class="flex items-center gap-2">
				<input id="rule-sort" type="number" min="0" step="1" bind:value={draft.sort_order} class={inputCls} />
				<button type="button" onclick={() => bump(-1)} title={t('pm_move_up')} aria-label={t('pm_move_up')}
					class="p-2.5 rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
					<ArrowUp class="w-4 h-4" />
				</button>
				<button type="button" onclick={() => bump(1)} title={t('pm_move_down')} aria-label={t('pm_move_down')}
					class="p-2.5 rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer">
					<ArrowDown class="w-4 h-4" />
				</button>
			</div>
		</div>
	</div>
</div>
