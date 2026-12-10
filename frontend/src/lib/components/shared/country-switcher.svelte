<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import { ChevronDown, Globe, Check } from 'lucide-svelte';
	import CountryFlag from '$lib/components/CountryFlag.svelte';

	interface Props {
		class?: string;
		variant?: 'menu' | 'inline';
		tone?: 'auto' | 'dark';
	}
	let { class: className = '', variant = 'menu', tone = 'auto' }: Props = $props();

	const shortLabels: Record<string, string> = {
		BD: 'BD',
		GB: 'UK',
		US: 'US'
	};

	let isOpen = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	function closeSoon() {
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (isOpen = false), 150);
	}
	function cancelClose() {
		clearTimeout(closeTimer);
	}
	function pick(code: string) {
		isOpen = false;
		if (code === country.code) return;
		country.select(code);
	}

	const btnToneClass = $derived(
		tone === 'dark'
			? 'bg-white/10 border border-white/15 hover:bg-white/15'
			: 'text-slate-700 hover:text-[#5B4DFF] hover:bg-slate-100 dark:text-white dark:hover:text-[#00EB79] dark:hover:bg-white/10'
	);
	const menuToneClass = $derived(
		tone === 'dark'
			? 'border-white/15 bg-[#14111c]'
			: 'border-slate-200 bg-white dark:border-white/15 dark:bg-[#0b1f1a]'
	);
</script>

{#snippet flagBadge(code: string)}
	<CountryFlag {code} size="sm" />
{/snippet}

<div
	class="relative {className}"
	role="presentation"
	onfocusin={cancelClose}
	onfocusout={closeSoon}
>
	<button
		type="button"
		onclick={() => {
			cancelClose();
			isOpen = !isOpen;
		}}
		aria-haspopup="listbox"
		aria-expanded={isOpen}
		aria-label="Select country"
		style={tone === 'dark' ? 'color: rgba(255, 255, 255, 0.94);' : undefined}
		class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs sm:text-[13px] font-bold transition-colors cursor-pointer {btnToneClass}"
	>
		{#if country.loaded}
			{@render flagBadge(country.code)}
			<span>{shortLabels[country.code] ?? country.code}</span>
		{:else}
			<Globe class="w-3.5 h-3.5 opacity-70" />
			<span class="inline-block w-14 h-3.5 rounded bg-slate-200 dark:bg-white/10 animate-pulse"></span>
		{/if}
		<ChevronDown class="w-3 h-3 opacity-70" />
	</button>

	{#if isOpen}
		<ul
			role="listbox"
			aria-label="Country"
			style={tone === 'dark' ? 'background-color: #14111c; color: #ffffff;' : undefined}
			class="absolute end-0 top-full mt-1 z-50 min-w-40 py-1 rounded-xl border shadow-xl {menuToneClass}"
		>
			{#each country.countries as c (c.code)}
				<li role="option" aria-selected={country.code === c.code}>
					<button
						type="button"
						onclick={() => pick(c.code)}
						style={tone === 'dark' ? `color: ${country.code === c.code ? '#fcd34d' : 'rgba(255,255,255,0.92)'};` : undefined}
						class="w-full flex items-center justify-between gap-3 px-3 py-2 text-[13px] font-semibold text-start cursor-pointer transition-colors {country.code === c.code
							? tone === 'dark'
								? 'bg-white/10'
								: 'text-[#5B4DFF] bg-slate-100 dark:text-[#00EB79] dark:bg-white/10'
							: tone === 'dark'
								? 'hover:bg-white/10'
								: 'text-slate-700 hover:bg-slate-100 dark:text-white/90 dark:hover:bg-white/10'}"
					>
						<span class="inline-flex items-center gap-2">
							{@render flagBadge(c.code)}
							<span>{c.name}</span>
						</span>
						{#if country.code === c.code}<Check class="w-3.5 h-3.5 shrink-0" aria-hidden="true" />{/if}
					</button>
				</li>
			{/each}
		</ul>
	{/if}
</div>

{#if variant === 'inline' && country.loaded}
	<span class="text-[11px] text-slate-500 hidden sm:inline">{country.current.name}</span>
{/if}
