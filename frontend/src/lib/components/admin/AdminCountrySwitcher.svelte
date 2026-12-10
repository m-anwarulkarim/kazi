<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { Globe2, ChevronDown, Check, LayoutGrid } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import CountryFlag from '$lib/components/CountryFlag.svelte';

	let {
		variant = 'pill',
		class: customClass = ''
	}: {
		variant?: 'pill' | 'compact';
		class?: string;
	} = $props();

	let open = $state(false);
	let wrapperEl = $state<HTMLDivElement | null>(null);

	function selectCountry(code: string) {
		open = false;
		if (country.isGlobalView || country.code !== code) {
			country.select(code);
			toast.success(t('admin_country_switched', { p0: code }) || `Switched to ${code}`, { duration: 1500 });
		}
	}

	function selectAll() {
		open = false;
		if (!country.isGlobalView) {
			country.setGlobalView(true);
			toast.success(t('admin_country_all_view') || 'Viewing all countries', { duration: 1500 });
		}
	}

	function handleOutsideClick(e: MouseEvent) {
		if (open && wrapperEl && !wrapperEl.contains(e.target as Node)) open = false;
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') open = false;
	}
</script>

<svelte:window onclick={handleOutsideClick} onkeydown={handleKeydown} />

{#snippet dropdown()}
	{#if open}
		<div
			role="listbox"
			aria-label={t('admin_switch_country') || 'Switch country'}
			class="absolute z-50 mt-1.5 top-full right-0 min-w-48 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 shadow-lg overflow-hidden animate-in fade-in zoom-in-95 duration-100"
		>
			<div class="max-h-72 overflow-y-auto py-1">
				{#if auth.isSuperUser}
					<button
						type="button"
						role="option"
						aria-selected={country.isGlobalView}
						onclick={selectAll}
						class="w-full flex items-center justify-between gap-3 px-3 py-2 text-xs font-semibold text-left cursor-pointer transition-colors border-b border-slate-100 dark:border-slate-700/70 {country.isGlobalView
							? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300'
							: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700/60'}"
					>
						<span class="flex items-center gap-2">
							<LayoutGrid class="w-3.5 h-3.5" />
							{t('admin_all_countries') || 'All Countries'}
						</span>
						{#if country.isGlobalView}
							<Check class="w-3.5 h-3.5 shrink-0" />
						{/if}
					</button>
				{/if}
				{#each country.countries as c (c.code)}
					<button
						type="button"
						role="option"
						aria-selected={!country.isGlobalView && country.code === c.code}
						onclick={() => selectCountry(c.code)}
						class="w-full flex items-center justify-between gap-3 px-3 py-2 text-xs font-semibold text-left cursor-pointer transition-colors {!country.isGlobalView &&
						country.code === c.code
							? 'bg-[#5B4DFF]/10 text-[#5B4DFF] dark:text-indigo-300'
							: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700/60'}"
					>
						<span class="flex items-center gap-2">
							<CountryFlag code={c.code} size="sm" />
							<span>{c.name}</span>
							<span class="font-mono text-[10px] tracking-wide opacity-60">{c.currency_symbol}</span>
						</span>
						{#if !country.isGlobalView && country.code === c.code}
							<Check class="w-3.5 h-3.5 shrink-0" />
						{/if}
					</button>
				{/each}
			</div>
		</div>
	{/if}
{/snippet}

<div bind:this={wrapperEl} class="relative inline-block {customClass}">
	{#if variant === 'compact'}
		<button
			type="button"
			onclick={() => (open = !open)}
			class="inline-flex items-center justify-center h-8.5 px-2.5 rounded-xl border border-slate-200 dark:border-slate-700/80 bg-white/90 dark:bg-slate-800/90 text-slate-700 dark:text-slate-200 transition-all text-xs font-extrabold gap-1 cursor-pointer shadow-2xs hover:border-[#5B4DFF]/50"
			title={t('admin_switch_country') || 'Switch country'}
			aria-haspopup="listbox"
			aria-expanded={open}
		>
			{#if country.isGlobalView}
				<LayoutGrid class="w-3.5 h-3.5 text-[#5B4DFF]" />
				<span class="tracking-tight">ALL</span>
			{:else}
				<CountryFlag code={country.code} size="sm" />
				<span class="tracking-tight">{country.code || '—'}</span>
			{/if}
			<ChevronDown class="w-3 h-3 opacity-60 transition-transform {open ? 'rotate-180' : ''}" />
		</button>
	{:else}
		<button
			type="button"
			onclick={() => (open = !open)}
			class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl bg-slate-100 dark:bg-slate-800/90 border border-slate-200/90 dark:border-slate-700/70 shadow-2xs text-xs font-bold text-slate-700 dark:text-slate-200 cursor-pointer transition-colors hover:border-[#5B4DFF]/50"
			aria-haspopup="listbox"
			aria-expanded={open}
		>
			{#if country.isGlobalView}
				<LayoutGrid class="w-3.5 h-3.5 text-[#5B4DFF]" />
				<span>{t('admin_all_countries') || 'All Countries'}</span>
			{:else}
				<CountryFlag code={country.code} size="sm" />
				<span>{country.code || '—'}</span>
				<span class="opacity-60">{country.currencySymbol}</span>
			{/if}
			<ChevronDown class="w-3 h-3 opacity-60 transition-transform {open ? 'rotate-180' : ''}" />
		</button>
	{/if}
	{@render dropdown()}
</div>
