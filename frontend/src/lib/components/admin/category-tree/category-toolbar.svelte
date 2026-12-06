<script lang="ts">
	import type { Snippet } from 'svelte';
	import { ChevronsDownUp, ChevronsUpDown, RefreshCw, Search } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import type { StatusFilter } from './types';

	/** search + status filter + expand/collapse all + refresh: the bar above every category tree */
	let {
		search = $bindable(''),
		status = $bindable<StatusFilter>('all'),
		loading = false,
		isBn = false,
		placeholder = '',
		onrefresh,
		onexpandall,
		oncollapseall,
		filters
	}: {
		search?: string;
		status?: StatusFilter;
		loading?: boolean;
		isBn?: boolean;
		placeholder?: string;
		onrefresh: () => void;
		onexpandall: () => void;
		oncollapseall: () => void;
		/** extra filters (store picker, vertical tabs...) shown after the search box */
		filters?: Snippet;
	} = $props();

	const options = $derived<{ key: StatusFilter; label: string }[]>([
		{ key: 'all', label: isBn ? 'সব' : 'All' },
		{ key: 'active', label: isBn ? 'সক্রিয়' : 'Active' },
		{ key: 'inactive', label: isBn ? 'নিষ্ক্রিয়' : 'Inactive' }
	]);
</script>

<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
	<div class="flex flex-1 flex-col gap-3 sm:flex-row sm:items-center">
		<div class="relative w-full max-w-md">
			<Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
			<Input bind:value={search} placeholder={placeholder || (isBn ? 'নাম বা স্লাগ দিয়ে খুঁজুন...' : 'Search by name or slug...')} class="rounded-xl pl-9" aria-label={isBn ? 'খুঁজুন' : 'Search'} />
		</div>
		{@render filters?.()}
	</div>

	<div class="flex flex-wrap items-center gap-2">
		<div class="flex items-center gap-1 rounded-xl bg-muted p-1" role="group" aria-label={isBn ? 'স্ট্যাটাস ফিল্টার' : 'Status filter'}>
			{#each options as o (o.key)}
				<button
					type="button"
					onclick={() => (status = o.key)}
					aria-pressed={status === o.key}
					class="cursor-pointer rounded-lg px-3 py-1.5 text-xs font-bold transition-colors {status === o.key ? 'bg-background text-foreground shadow-xs' : 'text-muted-foreground hover:text-foreground'}"
				>
					{o.label}
				</button>
			{/each}
		</div>
		<Button type="button" variant="outline" size="sm" onclick={onexpandall}><ChevronsUpDown /><span class="hidden sm:inline">{isBn ? 'সব খুলুন' : 'Expand all'}</span></Button>
		<Button type="button" variant="outline" size="sm" onclick={oncollapseall}><ChevronsDownUp /><span class="hidden sm:inline">{isBn ? 'সব বন্ধ' : 'Collapse all'}</span></Button>
		<Button type="button" variant="outline" size="sm" onclick={onrefresh} disabled={loading} aria-label={isBn ? 'রিফ্রেশ' : 'Refresh'}>
			<RefreshCw class={loading ? 'animate-spin' : ''} />
		</Button>
	</div>
</div>
