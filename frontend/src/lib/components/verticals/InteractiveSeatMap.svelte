<script lang="ts">
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { formatCurrency } from '$lib/utils/formatters';
	import { Sparkles } from 'lucide-svelte';

	let {
		rows = 5,
		cols = 6,
		vipRows = [] as string[],
		basePriceBdt = 0,
		vipPriceBdt = 0,
		occupiedSeats = [] as string[],
		selectedSeats = $bindable<string[]>([]),
		vertical = 'events',
		maxSelect = 6
	}: {
		rows?: number;
		cols?: number;
		vipRows?: string[];
		basePriceBdt?: number;
		vipPriceBdt?: number;
		occupiedSeats?: string[];
		selectedSeats?: string[];
		vertical?: string;
		maxSelect?: number;
	} = $props();

	let isBn = $derived(i18n.isBangla);
	const ROW_LETTERS = 'ABCDEFGHIJKLMN'.split('');

	let safeRows = $derived(Math.min(12, Math.max(1, Math.round(rows || 5))));
	let safeCols = $derived(Math.min(10, Math.max(2, Math.round(cols || 6))));
	let occupiedSet = $derived(new Set(occupiedSeats.map((s) => s.toUpperCase())));
	let vipSet = $derived(new Set(vipRows.map((r) => r.toUpperCase())));

	function toggleSeat(label: string) {
		if (occupiedSet.has(label)) return;
		if (selectedSeats.includes(label)) {
			selectedSeats = selectedSeats.filter((s) => s !== label);
		} else if (selectedSeats.length < maxSelect) {
			selectedSeats = [...selectedSeats, label];
		}
	}

	function seatPrice(rowLetter: string): number {
		if (vipSet.has(rowLetter) && vipPriceBdt > 0) return vipPriceBdt;
		return basePriceBdt;
	}

	let totalEstimated = $derived(
		selectedSeats.reduce((acc, label) => acc + seatPrice(label.slice(0, 1)), 0)
	);
</script>

<div class="rounded-2xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-slate-900/60 p-4 space-y-4">
	<!-- Stage / Front Orientation -->
	<div class="text-center space-y-1.5">
		<div class="mx-auto max-w-xs h-2 rounded-full bg-gradient-to-r from-emerald-500/30 via-[#00EB79] to-emerald-500/30 shadow-xs"></div>
		<p class="text-[11px] font-bold uppercase tracking-widest text-slate-500 dark:text-slate-400">
			{#if vertical === 'transport'}
				{t('ui_front_driver_cabin')}
			{:else}
				{t('ui_stage_screen_this_way')}
			{/if}
		</p>
	</div>

	<!-- Responsive Horizontal-safe Seat Grid -->
	<div class="overflow-x-auto pb-1">
		<div class="inline-flex flex-col gap-2 min-w-full items-center">
			{#each ROW_LETTERS.slice(0, safeRows) as rowLetter}
				{@const isVip = vipSet.has(rowLetter)}
				<div class="flex items-center gap-1.5 sm:gap-2">
					<span class="w-5 text-[11px] font-black text-slate-500 dark:text-slate-400 text-center">
						{rowLetter}
					</span>
					{#each Array.from({ length: safeCols }, (_, idx) => idx + 1) as colNum}
						{@const label = `${rowLetter}${colNum}`}
						{@const isTaken = occupiedSet.has(label)}
						{@const isPicked = selectedSeats.includes(label)}
						<!-- Aisle spacer in the middle -->
						{#if safeCols >= 4 && colNum === Math.floor(safeCols / 2) + 1}
							<span class="w-2 sm:w-4 shrink-0"></span>
						{/if}
						<button
							type="button"
							disabled={isTaken}
							onclick={() => toggleSeat(label)}
							title={isTaken
								? `${label} (${t('booked')})`
								: `${label} • ${formatCurrency(seatPrice(rowLetter), country.current)}`}
							class={`h-8 w-8 sm:h-9 sm:w-9 rounded-lg text-[11px] font-bold transition-all border flex items-center justify-center shrink-0
								${
									isTaken
										? 'bg-slate-200 dark:bg-slate-800 border-slate-300 dark:border-slate-700 text-slate-400 line-through cursor-not-allowed opacity-70'
										: isPicked
											? 'bg-[#00EB79] border-[#00EB79] text-[#04110D] shadow-sm scale-105 cursor-pointer font-black'
											: isVip
												? 'bg-amber-50 dark:bg-amber-500/10 border-amber-300 dark:border-amber-500/40 text-amber-800 dark:text-amber-300 hover:border-amber-500 cursor-pointer'
												: 'bg-white dark:bg-slate-800 border-slate-300 dark:border-slate-600 text-slate-700 dark:text-slate-200 hover:border-[#00EB79] cursor-pointer'
								}`}
						>
							{colNum}
						</button>
					{/each}
				</div>
			{/each}
		</div>
	</div>

	<!-- Legend & Selection Summary -->
	<div class="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-slate-200/80 dark:border-white/10 text-[11px]">
		<div class="flex flex-wrap items-center gap-3 text-slate-600 dark:text-slate-300">
			<span class="inline-flex items-center gap-1">
				<span class="w-3 h-3 rounded bg-white dark:bg-slate-800 border border-slate-300 dark:border-slate-600 inline-block"></span>
				{t('ui_available_2')} ({formatCurrency(basePriceBdt, country.current)})
			</span>
			{#if vipSet.size > 0}
				<span class="inline-flex items-center gap-1 text-amber-700 dark:text-amber-300 font-semibold">
					<span class="w-3 h-3 rounded bg-amber-100 border border-amber-400 inline-block"></span>
					VIP ({formatCurrency(vipPriceBdt > 0 ? vipPriceBdt : basePriceBdt, country.current)})
				</span>
			{/if}
			<span class="inline-flex items-center gap-1 font-semibold">
				<span class="w-3 h-3 rounded bg-[#00EB79] inline-block"></span>
				{t('ui_selected')}
			</span>
			<span class="inline-flex items-center gap-1 text-slate-400">
				<span class="w-3 h-3 rounded bg-slate-200 dark:bg-slate-800 border border-slate-300 inline-block"></span>
				{t('booked')}
			</span>
		</div>

		{#if selectedSeats.length > 0}
			<div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-[#00EB79]/15 border border-[#00EB79]/40 text-emerald-800 dark:text-[#00EB79] font-bold">
				<Sparkles class="w-3 h-3" />
				<span>{selectedSeats.join(', ')}</span>
				<span>• {formatCurrency(totalEstimated, country.current)}</span>
			</div>
		{/if}
	</div>
</div>
