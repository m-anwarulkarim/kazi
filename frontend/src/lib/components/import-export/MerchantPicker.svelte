<script lang="ts">
	import { onDestroy } from 'svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { searchMerchants, type MerchantOption } from '$lib/import-export/api';
	import { Search, Store, X, Loader2 } from 'lucide-svelte';

	interface Props {
		value: string;
		label: string;
		required?: boolean;
		onchange?: (id: string) => void;
	}

	let { value = $bindable(''), label, required = false, onchange }: Props = $props();

	const bn = $derived(i18n.isBangla);
	const inputId = `mp-${Math.random().toString(36).slice(2, 8)}`;

	let q = $state('');
	let options = $state<MerchantOption[]>([]);
	let selected = $state<MerchantOption | null>(null);
	let open = $state(false);
	let loading = $state(false);
	let timer: ReturnType<typeof setTimeout> | null = null;
	let seq = 0;

	async function run(term: string) {
		const id = ++seq;
		loading = true;
		try {
			const res = await searchMerchants(term.trim());
			if (id === seq) options = res;
		} catch {
			if (id === seq) options = [];
		} finally {
			if (id === seq) loading = false;
		}
	}

	function onInput() {
		open = true;
		if (timer) clearTimeout(timer);
		timer = setTimeout(() => void run(q), 250);
	}

	function openList() {
		open = true;
		if (options.length === 0) void run(q);
	}

	function pick(o: MerchantOption) {
		selected = o;
		value = o.id;
		open = false;
		q = '';
		onchange?.(o.id);
	}

	function clear() {
		selected = null;
		value = '';
		onchange?.('');
	}

	onDestroy(() => {
		if (timer) clearTimeout(timer);
	});
</script>

<div class="relative">
	<label for={inputId} class="mb-1.5 block text-xs font-bold text-slate-700 dark:text-slate-200">
		{label}{#if required}<span class="text-rose-500"> *</span>{/if}
	</label>
	{#if selected && value}
		<div class="flex items-center justify-between gap-2 rounded-xl border border-[#5B4DFF]/30 bg-[#5B4DFF]/5 px-3 py-2 text-sm">
			<span class="inline-flex min-w-0 items-center gap-2 font-semibold text-slate-800 dark:text-slate-100">
				<Store class="h-4 w-4 shrink-0 text-[#5B4DFF]" aria-hidden="true" />
				<span class="truncate">{selected.name}</span>
			</span>
			<button
				type="button"
				onclick={clear}
				class="flex h-6 w-6 shrink-0 cursor-pointer items-center justify-center rounded-lg text-slate-500 hover:bg-white focus:outline-none focus-visible:ring-2 focus-visible:ring-[#5B4DFF]"
				aria-label={bn ? 'স্টোর বদলান' : 'Change store'}
			>
				<X class="h-3.5 w-3.5" aria-hidden="true" />
			</button>
		</div>
	{:else}
		<div class="relative">
			<Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" aria-hidden="true" />
			<input
				id={inputId}
				type="search"
				bind:value={q}
				oninput={onInput}
				onfocus={openList}
				placeholder={bn ? 'স্টোরের নাম খুঁজুন…' : 'Search a store by name…'}
				autocomplete="off"
				class="h-10 w-full rounded-xl border border-slate-200 bg-white pl-9 pr-9 text-sm focus:border-[#5B4DFF] focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/20 dark:border-slate-700 dark:bg-slate-900"
			/>
			{#if loading}<Loader2 class="absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 animate-spin text-slate-400" aria-hidden="true" />{/if}
		</div>
		{#if open}
			<button type="button" class="fixed inset-0 z-30 cursor-default" tabindex="-1" aria-label={bn ? 'বন্ধ করুন' : 'Close'} onclick={() => (open = false)}></button>
			<ul class="absolute z-40 mt-1.5 max-h-60 w-full overflow-auto rounded-2xl border border-slate-200 bg-white p-1.5 shadow-xl dark:border-slate-700 dark:bg-slate-900">
				{#each options as o (o.id)}
					<li>
						<button type="button" onclick={() => pick(o)} class="flex w-full cursor-pointer items-center gap-2 rounded-xl px-2.5 py-2 text-left text-sm font-medium hover:bg-slate-50 focus:bg-slate-50 focus:outline-none dark:hover:bg-slate-800">
							<Store class="h-4 w-4 shrink-0 text-slate-400" aria-hidden="true" />
							<span class="truncate">{o.name}</span>
						</button>
					</li>
				{:else}
					<li class="px-3 py-3 text-xs text-slate-500">{loading ? (bn ? 'খোঁজা হচ্ছে…' : 'Searching…') : bn ? 'কোনো স্টোর পাওয়া যায়নি' : 'No store found'}</li>
				{/each}
			</ul>
		{/if}
	{/if}
</div>
