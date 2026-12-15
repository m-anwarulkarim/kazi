<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Search, X } from 'lucide-svelte';
	import PortalMediaSearchControls from './PortalMediaSearchControls.svelte';

	let {
		value = $bindable(''),
		placeholder = 'Search...',
		compact = false,
		resultCount = undefined,
		totalCount = undefined,
		onclear = undefined,
		oninput = undefined,
		filters = undefined,
		actions = undefined,
		enableVoice = false,
		enableImage = false,
		portal = 'merchant',
		class: customClass = ''
	}: {
		value?: string;
		placeholder?: string;
		compact?: boolean;
		resultCount?: number;
		totalCount?: number;
		onclear?: () => void;
		oninput?: () => void;
		filters?: Snippet;
		actions?: Snippet;
		enableVoice?: boolean;
		enableImage?: boolean;
		portal?: 'merchant' | 'rider' | 'admin';
		class?: string;
	} = $props();

	const hasMediaControls = $derived(enableVoice || enableImage);

	const hasQuery = $derived((value ?? '').trim().length > 0);
	const showCountBadge = $derived(
		resultCount !== undefined &&
			totalCount !== undefined &&
			(hasQuery || resultCount !== totalCount)
	);

	function clearSearch() {
		value = '';
		onclear?.();
		oninput?.();
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && hasQuery) {
			e.preventDefault();
			clearSearch();
		}
	}
</script>

<div
	class={compact
		? `flex flex-col md:flex-row items-stretch md:items-center gap-3 w-full min-w-0 ${customClass}`
		: `rounded-2xl border border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900 p-3.5 sm:p-4 flex flex-col md:flex-row items-stretch md:items-center gap-3 w-full min-w-0 ${customClass}`}
>
	<!-- Search Field -->
	<div class="relative flex-1 min-w-0">
		<Search
			class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
		/>
		<Input
			bind:value
			{placeholder}
			aria-label={placeholder}
			onkeydown={handleKeydown}
			oninput={() => oninput?.()}
			class="pl-10 {hasMediaControls ? (hasQuery ? 'pr-24' : 'pr-16') : 'pr-9'} h-10 bg-slate-50 dark:bg-slate-800/80 border-slate-200 dark:border-slate-700 rounded-xl text-xs font-medium text-slate-800 dark:text-slate-100 placeholder:text-slate-400 focus-visible:ring-2 focus-visible:ring-[#5B4DFF]/30 focus-visible:border-[#5B4DFF]"
		/>
		<div class="absolute right-1.5 top-1/2 -translate-y-1/2 inline-flex items-center gap-0.5">
			{#if hasQuery}
				<button
					type="button"
					onclick={clearSearch}
					aria-label="Clear search"
					title="Clear search"
					class="p-1 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-700/70 transition-colors cursor-pointer"
				>
					<X class="w-3.5 h-3.5" />
				</button>
			{/if}
			{#if hasMediaControls}
				<PortalMediaSearchControls
					{portal}
					query={value}
					{enableVoice}
					{enableImage}
					compact={true}
					onQuery={(next) => {
						value = next;
						oninput?.();
					}}
				/>
			{/if}
		</div>
	</div>

	{#if showCountBadge}
		<span
			class="inline-flex items-center justify-center h-8 md:h-10 px-3 rounded-xl bg-slate-100 dark:bg-slate-800 text-[11px] font-bold text-slate-600 dark:text-slate-300 whitespace-nowrap shrink-0"
		>
			Showing {resultCount} of {totalCount}
		</span>
	{/if}

	{#if filters}
		<div class="flex flex-col sm:flex-row flex-wrap items-stretch sm:items-center gap-2.5 shrink-0">
			{@render filters()}
		</div>
	{/if}

	{#if actions}
		<div class="flex items-center gap-2 shrink-0">
			{@render actions()}
		</div>
	{/if}
</div>
