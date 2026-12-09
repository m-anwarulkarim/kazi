<script lang="ts">
	import { i18n, t} from '$lib/i18n/index.svelte.js';
	import { Check, BookmarkCheck, Zap } from 'lucide-svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getPayoutMethodsForCountry } from '../constants';
	import { getMethodBadge, getMethodLabel } from '../helpers';

	let { selectedMethod, savedForSelected, applySavedAccount, selectMethod } = $props();

	// Only the payout methods valid for the rider's own country (bKash/Nagad/Rocket don't exist
	// outside BD) so a GB/US rider is never shown -- or able to select -- a BD-only MFS method.
	const availableMethods = $derived(getPayoutMethodsForCountry(country.current));
</script>

<div class="space-y-2.5">
	<p
		id="payment-method-label"
		class="text-xs font-bold text-slate-700 dark:text-slate-300 uppercase tracking-wide"
	>
		{t('payment_method')}
	</p>

	{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
		<button
			type="button"
			onclick={() => applySavedAccount(selectedMethod, true)}
			class="w-full flex items-center gap-3 rounded-xl border border-[#5B4DFF]/30 dark:border-violet-500/30 bg-[#5B4DFF]/5 dark:bg-violet-500/10 px-4 py-3 hover:bg-[#5B4DFF]/10 dark:hover:bg-violet-500/15 transition-colors cursor-pointer text-left"
		>
			<BookmarkCheck class="w-5 h-5 text-[#5B4DFF] dark:text-violet-300 shrink-0" />
			<div class="flex-1 min-w-0">
				<p class="text-[10px] font-black uppercase tracking-wide text-[#5B4DFF] dark:text-violet-300">
					{t('saved_account_found_tap_to_use')}
				</p>
				{#if savedForSelected.number}
					<p class="text-xs font-mono font-black text-slate-700 dark:text-slate-200 mt-0.5 truncate">
						{savedForSelected.number}
					</p>
				{/if}
			</div>
			<span class="shrink-0 px-3 py-1.5 rounded-xl bg-[#5B4DFF] text-white text-[11px] font-black">
				{t('use')}
			</span>
		</button>
	{/if}

	<div
		role="radiogroup"
		aria-labelledby="payment-method-label"
		class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5"
	>
		{#each availableMethods as m (m.value)}
			{@const Icon = m.icon}
			{@const isSelected = selectedMethod === m.value}
			<button
				type="button"
				role="radio"
				aria-checked={isSelected}
				onclick={() => selectMethod(m.value)}
				class="relative p-3 rounded-2xl border-2 text-left transition-all cursor-pointer flex flex-col justify-between gap-2 {isSelected
					? m.activeRing
					: 'border-slate-200/90 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-950/60 hover:border-slate-300 dark:hover:border-slate-700'}"
			>
				<div class="flex items-center justify-between gap-2">
					<div
						class="w-9 h-9 rounded-xl {m.iconBg} flex items-center justify-center text-white shadow-xs shrink-0"
					>
						<Icon class="w-4 h-4" />
					</div>
					{#if isSelected}
						<span class="w-5 h-5 rounded-full bg-emerald-500 text-white flex items-center justify-center">
							<Check class="w-3 h-3" />
						</span>
					{/if}
				</div>
				<div>
					<p class="text-xs font-extrabold text-slate-900 dark:text-white leading-tight">
						{getMethodLabel(m)}
					</p>
					<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5 leading-snug inline-flex items-center gap-1">
						<span>{getMethodBadge(m)}</span>
						{#if m.value === 'wallet'}
							<Zap class="w-3 h-3 text-[#5B4DFF] dark:text-violet-300 shrink-0" />
						{/if}
					</p>
				</div>
			</button>
		{/each}
	</div>
</div>
