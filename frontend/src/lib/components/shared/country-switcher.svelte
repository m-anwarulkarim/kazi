<script lang="ts">
	import { country } from '$lib/stores/country.svelte';
	import { Globe } from 'lucide-svelte';

	interface Props {
		class?: string;
		variant?: 'menu' | 'inline';
	}
	let { class: className = '', variant = 'menu' }: Props = $props();

	const labels: Record<string, string> = {
		BD: 'BD (+880)',
		GB: 'UK (+44)',
		US: 'US (+1)'
	};
</script>

<label class="inline-flex items-center gap-1.5 {className}">
	<Globe class="w-4 h-4 text-slate-500" aria-hidden="true" />
	<select
		value={country.code}
		onchange={(e) => country.select((e.currentTarget as HTMLSelectElement).value)}
		class="rounded-xl bg-white/80 dark:bg-slate-900/70 border border-slate-200 dark:border-slate-700 text-xs font-bold px-2 py-1 cursor-pointer"
		aria-label="Country"
	>
		{#each country.countries as c (c.code)}
			<option value={c.code}>{labels[c.code] ?? `${c.name} (${c.code})`}</option>
		{/each}
	</select>
	{#if variant === 'inline'}
		<span class="text-[11px] text-slate-500 hidden sm:inline">{country.current.name}</span>
	{/if}
</label>
