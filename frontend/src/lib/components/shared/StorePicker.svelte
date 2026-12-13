<script lang="ts">
	import { onMount } from 'svelte';
	import { Check, ChevronDown, Layers, Search, Store } from 'lucide-svelte';

	export interface StorePickerOption {
		id: string;
		business_name: string;
		business_type?: string;
		service_slugs?: string[];
		currency?: string;
		country?: { currency?: string; currency_code?: string; code?: string };
	}

	let {
		stores = [],
		value = $bindable(''),
		emptyLabel = 'No Store — Move to Master Catalog (Assign Later)',
		placeholder = 'Select store...',
		disabled = false,
		invalid = false,
		id = '',
		onchange,
		class: className = ''
	}: {
		stores?: StorePickerOption[];
		value?: string;
		emptyLabel?: string;
		placeholder?: string;
		disabled?: boolean;
		invalid?: boolean;
		id?: string;
		onchange?: (storeId: string) => void;
		class?: string;
	} = $props();

	let open = $state(false);
	let search = $state('');
	let containerEl = $state<HTMLDivElement | null>(null);
	let triggerEl = $state<HTMLButtonElement | null>(null);
	let popoverEl = $state<HTMLDivElement | null>(null);
	let searchInputEl = $state<HTMLInputElement | null>(null);
	let popoverStyle = $state('');

	function portal(node: HTMLElement) {
		document.body.appendChild(node);
		return {
			destroy() {
				node.remove();
			}
		};
	}

	function updatePosition() {
		if (!triggerEl) return;
		const rect = triggerEl.getBoundingClientRect();
		const minW = Math.min(Math.max(rect.width, 260), window.innerWidth - 16);
		const left = Math.min(Math.max(8, rect.left), window.innerWidth - minW - 8);
		const spaceBelow = window.innerHeight - rect.bottom - 12;
		const spaceAbove = rect.top - 12;
		if (spaceBelow < 240 && spaceAbove > spaceBelow) {
			const bottom = window.innerHeight - rect.top + 6;
			popoverStyle = `left:${left}px;bottom:${bottom}px;width:${minW}px;`;
		} else {
			const top = rect.bottom + 6;
			popoverStyle = `left:${left}px;top:${top}px;width:${minW}px;`;
		}
	}

	let selectedStore = $derived(stores.find((s) => s.id === value) || null);

	let filteredStores = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return stores;
		return stores.filter((s) => {
			const name = (s.business_name || '').toLowerCase();
			const type = (s.business_type || '').toLowerCase();
			const cur = (s.currency || s.country?.currency_code || s.country?.currency || '').toLowerCase();
			return name.includes(q) || type.includes(q) || cur.includes(q);
		});
	});

	function storeInitials(name: string): string {
		const parts = (name || '').trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return 'S';
		if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
		return `${parts[0][0]}${parts[1][0]}`.toUpperCase();
	}

	function storeCurrency(s: StorePickerOption): string {
		return (s.currency || s.country?.currency_code || s.country?.currency || '').toUpperCase();
	}

	function selectStore(storeId: string) {
		value = storeId;
		search = '';
		open = false;
		onchange?.(storeId);
	}

	function toggleOpen() {
		if (disabled) return;
		open = !open;
		if (open) {
			updatePosition();
			requestAnimationFrame(() => {
				updatePosition();
				searchInputEl?.focus();
			});
		}
	}

	onMount(() => {
		function handleOutside(e: MouseEvent) {
			const target = e.target as Node;
			if (
				containerEl &&
				!containerEl.contains(target) &&
				(!popoverEl || !popoverEl.contains(target))
			) {
				open = false;
			}
		}
		function handleKeydown(e: KeyboardEvent) {
			if (e.key === 'Escape' && open) {
				open = false;
			}
		}
		function handleReposition() {
			if (open) updatePosition();
		}
		document.addEventListener('mousedown', handleOutside);
		document.addEventListener('keydown', handleKeydown);
		window.addEventListener('scroll', handleReposition, true);
		window.addEventListener('resize', handleReposition);
		return () => {
			document.removeEventListener('mousedown', handleOutside);
			document.removeEventListener('keydown', handleKeydown);
			window.removeEventListener('scroll', handleReposition, true);
			window.removeEventListener('resize', handleReposition);
		};
	});
</script>

<div bind:this={containerEl} class="relative min-w-0 {className}">
	<button
		bind:this={triggerEl}
		type="button"
		{id}
		{disabled}
		aria-haspopup="listbox"
		aria-expanded={open}
		onclick={toggleOpen}
		class="w-full h-10 px-3 rounded-xl border bg-white dark:bg-slate-900 text-left flex items-center justify-between gap-2 text-xs font-medium text-slate-800 dark:text-slate-100 hover:border-slate-300 dark:hover:border-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 disabled:opacity-60 disabled:cursor-not-allowed transition-colors cursor-pointer {invalid
			? 'border-red-500 ring-1 ring-red-500/30'
			: 'border-slate-200 dark:border-slate-700'}"
	>
		<span class="flex items-center gap-2 min-w-0 truncate">
			{#if selectedStore}
				<Store class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
				<span class="truncate font-semibold text-slate-900 dark:text-slate-100">{selectedStore.business_name}</span>
				{#if storeCurrency(selectedStore)}
					<span class="shrink-0 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-slate-500 dark:text-slate-400">
						{storeCurrency(selectedStore)}
					</span>
				{/if}
			{:else if value === ''}
				<Layers class="w-3.5 h-3.5 text-indigo-500 shrink-0" />
				<span class="truncate font-semibold text-indigo-700 dark:text-indigo-300">{emptyLabel}</span>
			{:else}
				<Store class="w-3.5 h-3.5 text-slate-400 shrink-0" />
				<span class="truncate text-slate-400 dark:text-slate-500">{placeholder}</span>
			{/if}
		</span>
		<ChevronDown class="w-3.5 h-3.5 text-slate-400 shrink-0 transition-transform {open ? 'rotate-180' : ''}" />
	</button>

	{#if open}
		<div
			use:portal
			bind:this={popoverEl}
			role="listbox"
			style={popoverStyle}
			class="fixed z-[80] rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div class="p-2 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/90">
				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
					<input
						bind:this={searchInputEl}
						type="text"
						bind:value={search}
						placeholder="Search stores by name or vertical..."
						class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
					/>
				</div>
			</div>

			<div class="max-h-72 overflow-y-auto p-1">
				<!-- Top Master Catalog option -->
				<button
					type="button"
					role="option"
					aria-selected={value === ''}
					onclick={() => selectStore('')}
					class="w-full px-2.5 py-2 rounded-lg text-left text-xs flex items-center justify-between gap-2 transition-colors cursor-pointer mb-1 border {value === ''
						? 'bg-indigo-50 dark:bg-indigo-950/60 border-indigo-200 dark:border-indigo-800 text-indigo-700 dark:text-indigo-300 font-semibold'
						: 'border-transparent text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
				>
					<span class="flex items-center gap-2 min-w-0">
						<span class="w-6 h-6 rounded-lg bg-indigo-100 dark:bg-indigo-900/60 text-indigo-600 dark:text-indigo-300 flex items-center justify-center shrink-0">
							<Layers class="w-3.5 h-3.5" />
						</span>
						<span class="truncate">{emptyLabel}</span>
					</span>
					{#if value === ''}
						<Check class="w-3.5 h-3.5 shrink-0" />
					{/if}
				</button>

				<div class="px-2.5 py-1 text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 border-t border-slate-100 dark:border-slate-800">
					Stores ({filteredStores.length})
				</div>

				{#if filteredStores.length === 0}
					<div class="py-4 text-center text-xs text-slate-400 dark:text-slate-500">
						No matching stores found.
					</div>
				{:else}
					{#each filteredStores as s (s.id)}
						{@const isSelected = value === s.id}
						{@const cur = storeCurrency(s)}
						<button
							type="button"
							role="option"
							aria-selected={isSelected}
							onclick={() => selectStore(s.id)}
							class="w-full px-2.5 py-2 rounded-lg text-left text-xs flex items-center justify-between gap-2 transition-colors cursor-pointer {isSelected
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 font-semibold'
								: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<span class="flex items-center gap-2 min-w-0">
								<span class="w-6 h-6 rounded-lg text-[10px] font-bold flex items-center justify-center shrink-0 {isSelected
									? 'bg-[#5B4DFF] text-white'
									: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'}">
									{storeInitials(s.business_name)}
								</span>
								<span class="truncate">{s.business_name}</span>
							</span>
							<span class="flex items-center gap-1.5 shrink-0">
								{#if s.business_type}
									<span class="rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 text-[10px] font-medium text-slate-500 dark:text-slate-400 capitalize">
										{s.business_type.replace(/_/g, ' ')}
									</span>
								{/if}
								{#if cur}
									<span class="rounded-md bg-emerald-50 dark:bg-emerald-950/60 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-emerald-700 dark:text-emerald-300">
										{cur}
									</span>
								{/if}
								{#if isSelected}
									<Check class="w-3.5 h-3.5 shrink-0" />
								{/if}
							</span>
						</button>
					{/each}
				{/if}
			</div>
		</div>
	{/if}
</div>
