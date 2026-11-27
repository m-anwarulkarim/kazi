<script lang="ts">
	import { goto } from '$app/navigation';
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Check } from 'lucide-svelte';

	let { step, onGo }: { step: number; onGo?: (n: number) => void } = $props();

	const steps = [
		{ n: 1, key: 'co_step_cart', path: '/cart' },
		{ n: 2, key: 'co_step_delivery', path: '/cart/delivery' },
		{ n: 3, key: 'co_step_payment', path: '/cart/payment' }
	];

	function handleClick(s: typeof steps[0], done: boolean, active: boolean) {
		if (active) return;
		if (onGo) {
			onGo(s.n);
		} else {
			goto(s.path);
		}
	}
</script>

<ol class="flex items-center w-full" aria-label="Checkout progress">
	{#each steps as s, i}
		{@const done = s.n < step}
		{@const active = s.n === step}
		<li class="flex items-center {i < steps.length - 1 ? 'flex-1' : ''}">
			<button
				type="button"
				onclick={() => handleClick(s, done, active)}
				class="flex items-center gap-2 {done ? 'cursor-pointer hover:opacity-85' : active ? 'cursor-default' : 'cursor-pointer hover:opacity-85'}"
				aria-current={active ? 'step' : undefined}
			>
				<span
					class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-black border-2 transition-all {done
						? 'bg-[#00EB79] border-[#00EB79] text-[#04110D]'
						: active
							? 'border-[#00EB79] text-[#00EB79] bg-white dark:bg-slate-900 shadow-sm shadow-[#00EB79]/20'
							: 'border-slate-200 dark:border-slate-700 text-slate-400 dark:text-slate-500 bg-white dark:bg-slate-900'}"
				>
					{#if done}<Check class="w-4 h-4" />{:else}{formatNumber(s.n)}{/if}
				</span>
				<span
					class="text-xs font-bold hidden sm:inline transition-colors {active
						? 'text-slate-900 dark:text-white'
						: done
							? 'text-[#00EB79]'
							: 'text-slate-500 dark:text-slate-400'}">{t(s.key)}</span
				>
			</button>
			{#if i < steps.length - 1}
				<span
					class="flex-1 h-0.5 mx-3 rounded transition-colors {done ? 'bg-[#00EB79]' : 'bg-slate-200 dark:bg-slate-700'}"
				></span>
			{/if}
		</li>
	{/each}
</ol>
