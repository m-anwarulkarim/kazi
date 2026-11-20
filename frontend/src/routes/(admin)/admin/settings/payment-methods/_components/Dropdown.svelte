<script lang="ts">
	import { Check, ChevronDown } from 'lucide-svelte';
	import { labelCls } from '../_lib/styles';

	interface Option {
		id: string;
		label: string;
		icon?: any;
	}

	let {
		id,
		label,
		value,
		options,
		disabled = false,
		onchange
	}: {
		id: string;
		label: string;
		value: string;
		options: Option[];
		disabled?: boolean;
		onchange: (id: string) => void;
	} = $props();

	let open = $state(false);
	const current = $derived(options.find((o) => o.id === value));
</script>

<svelte:window onclick={() => (open = false)} />

<div class="relative" onclick={(e) => e.stopPropagation()} role="presentation">
	<label for={id} class={labelCls}>{label}</label>
	<button
		{id}
		type="button"
		{disabled}
		onclick={() => (open = !open)}
		aria-haspopup="listbox"
		aria-expanded={open}
		class="w-full px-4 py-3 rounded-xl border text-left flex items-center justify-between bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-100 transition-all font-medium text-sm disabled:opacity-60 disabled:cursor-not-allowed cursor-pointer {open
			? 'border-[#7C3AED] ring-2 ring-[#7C3AED]/20'
			: 'border-slate-200 dark:border-slate-700 hover:border-slate-300 dark:hover:border-slate-600'}"
	>
		<span>{current?.label ?? value}</span>
		<ChevronDown class="w-4 h-4 text-slate-400 transition-transform {open ? 'rotate-180 text-[#7C3AED]' : ''}" />
	</button>

	{#if open && !disabled}
		<div
			role="listbox"
			class="absolute z-30 left-0 right-0 mt-1 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl shadow-xl overflow-hidden py-1 divide-y divide-slate-100 dark:divide-slate-800"
		>
			{#each options as opt (opt.id)}
				{@const selected = opt.id === value}
				<button
					type="button"
					role="option"
					aria-selected={selected}
					onclick={() => {
						open = false;
						onchange(opt.id);
					}}
					class="w-full px-4 py-2.5 text-left text-sm flex items-center justify-between transition-colors cursor-pointer {selected
						? 'bg-slate-100 dark:bg-slate-800 font-semibold text-slate-900 dark:text-white'
						: 'hover:bg-slate-50 dark:hover:bg-slate-800/60 text-slate-700 dark:text-slate-300'}"
				>
					<span class="flex items-center gap-2.5">
						{#if opt.icon}<opt.icon class="w-4 h-4 text-slate-500" />{/if}
						<span>{opt.label}</span>
					</span>
					{#if selected}<Check class="w-4 h-4 text-[#7C3AED] stroke-[2.5]" />{/if}
				</button>
			{/each}
		</div>
	{/if}
</div>
