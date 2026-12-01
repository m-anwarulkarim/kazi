<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import ChevronDown from 'lucide-svelte/icons/chevron-down';

	interface Props {
		class?: string;
		variant?: 'menu' | 'inline';
	}
	let { class: className = '', variant = 'menu' }: Props = $props();

	const flags: Record<string, string> = { BD: '🇧🇩', GB: '🇬🇧', US: '🇺🇸' };
	const labels: Record<string, string> = {
		BD: 'BD (+880)',
		GB: 'UK (+44)',
		US: 'US (+1)'
	};

	let isOpen = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	function open() {
		clearTimeout(closeTimer);
		isOpen = true;
	}
	function closeSoon() {
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (isOpen = false), 150);
	}
	function pick(code: string) {
		isOpen = false;
		if (code === country.code) return;
		country.select(code);
	}
</script>

<div
	class="relative {className}"
	role="presentation"
	onmouseenter={open}
	onmouseleave={closeSoon}
	onfocusin={open}
	onfocusout={closeSoon}
>
	<button
		type="button"
		onclick={() => (isOpen = !isOpen)}
		aria-haspopup="listbox"
		aria-expanded={isOpen}
		aria-label="Select country"
		class="inline-flex items-center gap-1.5 px-2 sm:px-2.5 py-1.5 sm:py-2 rounded-xl text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white dark:hover:text-[#00EB79] dark:hover:bg-white/10 text-xs sm:text-[13px] font-bold transition-colors cursor-pointer"
	>
		{#if country.loaded}
			<span class="text-sm leading-none">{flags[country.code] ?? '🌍'}</span>
			<span>{labels[country.code] ?? country.code}</span>
		{:else}
			<span class="text-sm leading-none">🌐</span>
			<span class="inline-block w-14 h-3.5 rounded bg-slate-200 dark:bg-white/10 animate-pulse"></span>
		{/if}
		<ChevronDown class="w-3 h-3 opacity-60" />
	</button>

	{#if isOpen}
		<ul
			role="listbox"
			aria-label="Country"
			class="absolute end-0 top-full mt-1 z-50 min-w-40 py-1 rounded-xl border border-slate-200 bg-white shadow-lg dark:border-white/15 dark:bg-[#0b1f1a]"
		>
			{#each country.countries as c (c.code)}
				<li role="option" aria-selected={country.code === c.code}>
					<button
						type="button"
						onclick={() => pick(c.code)}
						class="w-full flex items-center justify-between gap-3 px-3 py-2 text-[13px] font-semibold text-start cursor-pointer transition-colors {country.code === c.code
							? 'text-[#5B4DFF] bg-slate-100 dark:text-[#00EB79] dark:bg-white/10'
							: 'text-slate-700 hover:bg-slate-100 dark:text-white/90 dark:hover:bg-white/10'}"
					>
						<span>{flags[c.code] ?? '🌍'} {labels[c.code] ?? c.name}</span>
						{#if country.code === c.code}<span aria-hidden="true">✓</span>{/if}
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</div>

{#if variant === 'inline' && country.loaded}
	<span class="text-[11px] text-slate-500 hidden sm:inline">{country.current.name}</span>
{/if}
