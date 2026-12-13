<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { resolveLocalized } from '$lib/utils/localized-field';
	import { Check, ChevronDown, PenLine, Scale, Search, X } from 'lucide-svelte';

	export interface UnitPickerItem {
		id?: string;
		code: string;
		label: string;
		label_bn?: string;
		translations?: Record<string, Record<string, string>>;
	}

	export interface UnitPickerGroup {
		id: string;
		name: string;
		name_bn?: string;
		translations?: Record<string, Record<string, string>>;
		units?: UnitPickerItem[];
	}

	let {
		unitGroups = [],
		value = $bindable(''),
		unitId = $bindable<string | null>(null),
		allowCustom = false,
		placeholder = 'Select Unit',
		disabled = false,
		id = '',
		onchange,
		class: className = ''
	}: {
		unitGroups?: UnitPickerGroup[];
		value?: string;
		unitId?: string | null;
		allowCustom?: boolean;
		placeholder?: string;
		disabled?: boolean;
		id?: string;
		onchange?: (code: string, unitId: string | null) => void;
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

	function groupDisplayName(g: UnitPickerGroup): string {
		return resolveLocalized(g, 'name', i18n.currentLocale) || (i18n.isBangla && g.name_bn ? g.name_bn : g.name);
	}

	function unitDisplayLabel(u: UnitPickerItem): string {
		return resolveLocalized(u, 'label', i18n.currentLocale) || (i18n.isBangla && u.label_bn ? u.label_bn : u.label);
	}

	let selectedUnit = $derived.by(() => {
		if (!value || value === '__custom__') return null;
		for (const g of unitGroups) {
			const match = (g.units || []).find((u) => u.code === value);
			if (match) return match;
		}
		return null;
	});

	let filteredGroups = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) {
			return unitGroups.filter((g) => (g.units || []).length > 0);
		}
		const result: UnitPickerGroup[] = [];
		for (const g of unitGroups) {
			const gName = groupDisplayName(g).toLowerCase();
			const gNameEn = (g.name || '').toLowerCase();
			const gNameBn = (g.name_bn || '').toLowerCase();
			const groupMatches = gName.includes(q) || gNameEn.includes(q) || gNameBn.includes(q);
			const units = (g.units || []).filter((u) => {
				if (groupMatches) return true;
				const lbl = unitDisplayLabel(u).toLowerCase();
				return (
					lbl.includes(q) ||
					(u.label || '').toLowerCase().includes(q) ||
					(u.label_bn || '').toLowerCase().includes(q) ||
					(u.code || '').toLowerCase().includes(q)
				);
			});
			if (units.length > 0) {
				result.push({ ...g, units });
			}
		}
		return result;
	});

	function selectUnit(u: UnitPickerItem) {
		value = u.code;
		unitId = u.id || null;
		search = '';
		open = false;
		onchange?.(u.code, u.id || null);
	}

	function selectCustom() {
		value = '__custom__';
		unitId = null;
		search = '';
		open = false;
		onchange?.('__custom__', null);
	}

	function clearUnit(e?: MouseEvent) {
		e?.stopPropagation();
		value = '';
		unitId = null;
		search = '';
		onchange?.('', null);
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
		class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-left flex items-center justify-between gap-2 text-xs font-medium text-slate-800 dark:text-slate-100 hover:border-slate-300 dark:hover:border-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 disabled:opacity-60 disabled:cursor-not-allowed transition-colors cursor-pointer"
	>
		<span class="flex items-center gap-2 min-w-0 truncate">
			<Scale class="w-3.5 h-3.5 text-slate-400 shrink-0" />
			{#if value === '__custom__'}
				<span class="truncate font-semibold text-[#5B4DFF] dark:text-indigo-300">Custom unit...</span>
			{:else if selectedUnit}
				<span class="truncate font-semibold text-slate-900 dark:text-slate-100">{unitDisplayLabel(selectedUnit)}</span>
				<span class="shrink-0 rounded-md bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-slate-500 dark:text-slate-400">
					{selectedUnit.code}
				</span>
			{:else if value}
				<span class="truncate font-semibold text-slate-900 dark:text-slate-100">{value}</span>
			{:else}
				<span class="truncate text-slate-400 dark:text-slate-500">{placeholder}</span>
			{/if}
		</span>
		<span class="flex items-center gap-1 shrink-0">
			{#if value && !disabled}
				<span
					role="button"
					tabindex="0"
					aria-label="Clear unit"
					onclick={clearUnit}
					onkeydown={(e) => {
						if (e.key === 'Enter' || e.key === ' ') {
							e.preventDefault();
							clearUnit();
						}
					}}
					class="p-0.5 rounded-md text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
				>
					<X class="w-3.5 h-3.5" />
				</span>
			{/if}
			<ChevronDown class="w-3.5 h-3.5 text-slate-400 transition-transform {open ? 'rotate-180' : ''}" />
		</span>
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
						placeholder={i18n.isBangla ? 'ইউনিট খুঁজুন (যেমন kg, pcs, ml)...' : 'Search units (e.g. kg, pcs, ml)...'}
						class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
					/>
				</div>
			</div>

			<div class="max-h-72 overflow-y-auto p-1">
				{#if filteredGroups.length === 0}
					<div class="py-4 text-center text-xs text-slate-400 dark:text-slate-500">
						No matching units found.
					</div>
				{:else}
					{#each filteredGroups as g (g.id)}
						<div class="mb-1 last:mb-0">
							<div class="sticky top-0 z-10 px-2.5 py-1 text-[10px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500 bg-white/95 dark:bg-slate-900/95 backdrop-blur-xs">
								{groupDisplayName(g)}
							</div>
							{#each g.units || [] as u (u.id || u.code)}
								{@const isSelected = value === u.code}
								<button
									type="button"
									role="option"
									aria-selected={isSelected}
									onclick={() => selectUnit(u)}
									class="w-full px-2.5 py-2 rounded-lg text-left text-xs flex items-center justify-between gap-2 transition-colors cursor-pointer {isSelected
										? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 font-semibold'
										: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
								>
									<span class="truncate">{unitDisplayLabel(u)}</span>
									<span class="flex items-center gap-1.5 shrink-0">
										<span class="rounded-md px-1.5 py-0.5 font-mono text-[10px] font-semibold {isSelected
											? 'bg-[#5B4DFF]/15 text-[#5B4DFF] dark:text-indigo-300'
											: 'bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400'}">
											{u.code}
										</span>
										{#if isSelected}
											<Check class="w-3.5 h-3.5 shrink-0" />
										{/if}
									</span>
								</button>
							{/each}
						</div>
					{/each}
				{/if}

				{#if allowCustom}
					<div class="mt-1 pt-1 border-t border-slate-100 dark:border-slate-800">
						<button
							type="button"
							role="option"
							aria-selected={value === '__custom__'}
							onclick={selectCustom}
							class="w-full px-2.5 py-2 rounded-lg text-left text-xs font-semibold flex items-center justify-between gap-2 transition-colors cursor-pointer {value === '__custom__'
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300'
								: 'text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<span class="flex items-center gap-1.5 truncate">
								<PenLine class="w-3.5 h-3.5 shrink-0 text-[#5B4DFF]" />
								<span>Custom unit...</span>
							</span>
							{#if value === '__custom__'}
								<Check class="w-3.5 h-3.5 shrink-0" />
							{/if}
						</button>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
