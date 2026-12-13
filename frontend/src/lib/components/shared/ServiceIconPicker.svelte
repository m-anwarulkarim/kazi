<script lang="ts">
	import { onMount } from 'svelte';
	import { SERVICE_ICON_KEYS, serviceIcon } from '$lib/data/service-icons';
	import { Check, ChevronDown, Search } from 'lucide-svelte';

	let {
		value = $bindable('Package'),
		id = '',
		disabled = false,
		placeholder = 'Select icon...',
		class: className = ''
	}: {
		value?: string;
		id?: string;
		disabled?: boolean;
		placeholder?: string;
		class?: string;
	} = $props();

	let open = $state(false);
	let search = $state('');
	let containerEl = $state<HTMLDivElement | null>(null);
	let triggerEl = $state<HTMLButtonElement | null>(null);
	let popoverEl = $state<HTMLDivElement | null>(null);
	let searchInputEl = $state<HTMLInputElement | null>(null);
	let popoverStyle = $state('');

	let SelectedIcon = $derived(serviceIcon(value || 'Package'));

	let filteredIcons = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return SERVICE_ICON_KEYS;
		return SERVICE_ICON_KEYS.filter((ico) => ico.toLowerCase().includes(q));
	});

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
		const minW = Math.min(Math.max(rect.width, 300), window.innerWidth - 16);
		const left = Math.min(Math.max(8, rect.left), window.innerWidth - minW - 8);
		const spaceBelow = window.innerHeight - rect.bottom - 12;
		const spaceAbove = rect.top - 12;
		if (spaceBelow < 260 && spaceAbove > spaceBelow) {
			const bottom = window.innerHeight - rect.top + 6;
			popoverStyle = `left:${left}px;bottom:${bottom}px;width:${minW}px;`;
		} else {
			const top = rect.bottom + 6;
			popoverStyle = `left:${left}px;top:${top}px;width:${minW}px;`;
		}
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

	function selectIcon(ico: string) {
		value = ico;
		search = '';
		open = false;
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
		class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-left flex items-center justify-between gap-2 text-xs font-medium text-slate-800 dark:text-slate-100 hover:border-slate-300 dark:hover:border-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 disabled:opacity-60 disabled:cursor-not-allowed transition-colors cursor-pointer"
	>
		<span class="flex items-center gap-2 min-w-0 truncate">
			<span class="w-6 h-6 rounded-lg bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center shrink-0">
				<SelectedIcon class="w-3.5 h-3.5" />
			</span>
			{#if value}
				<span class="truncate font-semibold text-slate-900 dark:text-slate-100">{value}</span>
			{:else}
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
						placeholder="Search icons (e.g. Car, Store, Gift)..."
						class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
					/>
				</div>
			</div>

			<div class="max-h-64 overflow-y-auto p-1.5">
				{#if filteredIcons.length === 0}
					<div class="py-4 text-center text-xs text-slate-400 dark:text-slate-500">
						No matching icons found.
					</div>
				{:else}
					<div class="grid grid-cols-2 gap-1">
						{#each filteredIcons as ico (ico)}
							{@const IcoComp = serviceIcon(ico)}
							{@const isSelected = value === ico}
							<button
								type="button"
								role="option"
								aria-selected={isSelected}
								onclick={() => selectIcon(ico)}
								class="w-full px-2 py-2 rounded-lg text-left text-xs flex items-center justify-between gap-1.5 transition-colors cursor-pointer {isSelected
									? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 font-semibold'
									: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
							>
								<span class="flex items-center gap-2 min-w-0">
									<span class="w-6 h-6 rounded-md flex items-center justify-center shrink-0 {isSelected
										? 'bg-[#5B4DFF] text-white'
										: 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300'}">
										<IcoComp class="w-3.5 h-3.5" />
									</span>
									<span class="truncate">{ico}</span>
								</span>
								{#if isSelected}
									<Check class="w-3.5 h-3.5 shrink-0" />
								{/if}
							</button>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
