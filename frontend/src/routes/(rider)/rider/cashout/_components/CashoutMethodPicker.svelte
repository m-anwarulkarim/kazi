<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Check, BookmarkCheck } from 'lucide-svelte';
	import { METHODS } from '../constants';
	import { getMethodBadge, getMethodLabel } from '../helpers';

	let { selectedMethod, savedForSelected, applySavedAccount, selectMethod } = $props();
</script>

<div class="space-y-2.5">
	<div class="flex items-center justify-between gap-2 flex-wrap">
		<p
			id="payment-method-label"
			class="text-xs font-bold text-slate-700 dark:text-slate-300 uppercase tracking-wide"
		>
			{i18n.isBangla ? 'পেমেন্ট মাধ্যম নির্বাচন করুন' : 'Select Payment Method'}
		</p>
		{#if selectedMethod !== 'wallet' && savedForSelected.hasAny}
			<button
				type="button"
				onclick={() => applySavedAccount(selectedMethod, true)}
				class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#5B4DFF]/10 dark:bg-violet-500/20 text-[#5B4DFF] dark:text-violet-300 text-[11px] font-bold hover:bg-[#5B4DFF]/15 dark:hover:bg-violet-500/30 transition-colors cursor-pointer"
			>
				<BookmarkCheck class="w-3.5 h-3.5" />
				<span>
					{i18n.isBangla
						? 'সেভড অ্যাকাউন্ট থেকে পূরণ করুন'
						: 'Fill from saved account'}
				</span>
			</button>
		{/if}
	</div>

	<div
		role="radiogroup"
		aria-labelledby="payment-method-label"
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
					<p class="text-[10px] font-semibold text-slate-500 dark:text-slate-400 mt-0.5 leading-snug">
						{getMethodBadge(m)}
					</p>
				</div>
			</button>
		{/each}
	</div>
</div>
