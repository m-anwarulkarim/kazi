<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Check } from 'lucide-svelte';

	let { step, onGo }: { step: number; onGo?: (n: number) => void } = $props();

	const steps = [
		{ n: 1, key: 'co_step_cart' },
		{ n: 2, key: 'co_step_delivery' },
		{ n: 3, key: 'co_step_payment' }
	];
</script>

<ol class="flex items-center w-full" aria-label="Checkout progress">
	{#each steps as s, i}
		{@const done = s.n < step}
		{@const active = s.n === step}
		<li class="flex items-center {i < steps.length - 1 ? 'flex-1' : ''}">
			<button
				type="button"
				disabled={!done}
				onclick={() => done && onGo?.(s.n)}
				class="flex items-center gap-2 {done ? 'cursor-pointer' : 'cursor-default'}"
				aria-current={active ? 'step' : undefined}
			>
				<span
					class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-black border-2 transition-colors {done
						? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]'
						: active
							? 'border-[#00EB79] text-[#00EB79] bg-white dark:bg-slate-900'
							: 'border-slate-200 dark:border-slate-700 text-slate-400 dark:text-slate-500 bg-white dark:bg-slate-900'}"
				>
					{#if done}<Check class="w-4 h-4" />{:else}{formatNumber(s.n)}{/if}
				</span>
				<span
					class="text-xs font-bold hidden sm:inline {active
						? 'text-slate-900 dark:text-white'
						: 'text-slate-500 dark:text-slate-400'}">{t(s.key)}</span
				>
			</button>
			{#if i < steps.length - 1}
				<span
					class="flex-1 h-0.5 mx-3 rounded {done ? 'bg-[#00EB79]' : 'bg-slate-200 dark:bg-slate-700'}"
				></span>
			{/if}
		</li>
	{/each}
</ol>
