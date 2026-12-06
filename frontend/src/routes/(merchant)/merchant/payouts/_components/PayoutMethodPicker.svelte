<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Check, Zap } from 'lucide-svelte';
	import { METHODS } from '../constants';
	import { getMethodLabel, getMethodSubtitle } from '../helpers';

	let { selectedMethod, selectMethod, mfsFeePercent } = $props();
</script>

<div class="space-y-2.5">
	<span
		id="payout-method-label"
		class="block text-xs font-bold text-slate-700 dark:text-slate-200"
	>
		{t('1_select_payout_method')}
	</span>
	<div
		role="radiogroup"
		aria-labelledby="payout-method-label"
		class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5"
	>
		{#each METHODS as m (m.value)}
			{@const Icon = m.icon}
			{@const isSelected = selectedMethod === m.value}
			<button
				type="button"
				role="radio"
				aria-checked={isSelected}
				onclick={() => selectMethod(m.value)}
				class="text-left rounded-2xl border p-3 transition-all cursor-pointer flex flex-col justify-between gap-2.5 {isSelected
					? m.activeRing
					: 'border-slate-200 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/60 hover:border-slate-300 dark:hover:border-slate-700'}"
			>
				<div class="flex items-center justify-between gap-2">
					<span
						class="w-8 h-8 rounded-xl {m.iconBg} text-white flex items-center justify-center shrink-0 shadow-xs"
					>
						<Icon class="w-4 h-4" />
					</span>
					{#if isSelected}
						<span
							class="w-5 h-5 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shrink-0"
						>
							<Check class="w-3 h-3" />
						</span>
					{/if}
				</div>
				<div>
					<p class="text-xs font-black text-slate-900 dark:text-white leading-tight">
						{getMethodLabel(m)}
					</p>
					<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5 inline-flex items-center gap-1">
						<span>{getMethodSubtitle(m, mfsFeePercent)}</span>
						{#if m.value === 'wallet'}
							<Zap class="w-3 h-3 text-[#5B4DFF] dark:text-violet-300 shrink-0" />
						{/if}
					</p>
				</div>
			</button>
		{/each}
	</div>
</div>
