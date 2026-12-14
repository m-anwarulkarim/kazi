<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Check, ChevronDown, Loader2, Plus, Search, Tag, X } from 'lucide-svelte';

	export interface BrandOption {
		id: string;
		name: string;
		slug?: string;
		logo_url?: string | null;
		vertical_slug?: string;
		vertical_slugs?: string[];
		status?: string;
	}

	let {
		endpoint = '/admin/catalog/brands',
		verticalSlug = '',
		brandId = $bindable<string | null>(null),
		brandName = $bindable(''),
		disabled = false,
		placeholder = 'Select or create brand...',
		class: className = ''
	}: {
		endpoint?: '/admin/catalog/brands' | '/restaurants/my/brands';
		verticalSlug?: string;
		brandId?: string | null;
		brandName?: string;
		disabled?: boolean;
		placeholder?: string;
		class?: string;
	} = $props();

	let brands = $state<BrandOption[]>([]);
	let loading = $state(false);
	let creating = $state(false);
	let open = $state(false);
	let search = $state('');
	let showAllVerticals = $state(false);
	let containerEl = $state<HTMLDivElement | null>(null);
	let triggerEl = $state<HTMLButtonElement | null>(null);
	let popoverEl = $state<HTMLDivElement | null>(null);
	let popoverStyle = $state('');
	let lastLoadedKey = $state('');
	let searchDebounce: ReturnType<typeof setTimeout> | null = null;
	let requestSeq = 0;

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

	async function loadBrands(q = '', vSlug = verticalSlug, forceAll = showAllVerticals) {
		const seq = ++requestSeq;
		loading = true;
		try {
			const trimmedQ = q.trim();
			const trimmedV = (vSlug || '').trim();
			const params = new URLSearchParams();
			if (trimmedQ) params.set('q', trimmedQ);
			// Search across all verticals when typing or when "All Brands" is toggled on
			if (trimmedV && !trimmedQ && !forceAll) params.set('vertical', trimmedV);
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<BrandOption[] | { brands: BrandOption[] }>(`${endpoint}${qs}`);
			if (seq !== requestSeq) return;
			const raw = res?.data;
			let list = Array.isArray(raw) ? raw : Array.isArray(raw?.brands) ? raw.brands : [];
			// Auto-expand to all active brands when no vertical-specific brands exist (excluding global '' / ['all'] brands)
			const verticalSpecificCount = list.filter((b) => {
				if (Array.isArray(b.vertical_slugs) && b.vertical_slugs.length > 0) {
					return !b.vertical_slugs.includes('all');
				}
				return (b.vertical_slug || '').trim() !== '';
			}).length;
			if (trimmedV && !trimmedQ && !forceAll && verticalSpecificCount === 0) {
				const fbRes = await api.get<BrandOption[] | { brands: BrandOption[] }>(endpoint);
				if (seq !== requestSeq) return;
				const fbRaw = fbRes?.data;
				const fbList = Array.isArray(fbRaw) ? fbRaw : Array.isArray(fbRaw?.brands) ? fbRaw.brands : [];
				if (fbList.length > list.length) {
					list = fbList;
					showAllVerticals = true;
				}
			}
			brands = list;
		} catch {
			// non-blocking
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function handleSearchInput() {
		if (searchDebounce) clearTimeout(searchDebounce);
		searchDebounce = setTimeout(() => {
			void loadBrands(search, verticalSlug, showAllVerticals);
		}, 220);
	}

	function toggleAllVerticals() {
		showAllVerticals = !showAllVerticals;
		void loadBrands(search, verticalSlug, showAllVerticals);
	}

	$effect(() => {
		const key = `${endpoint}|${(verticalSlug || '').trim().toLowerCase()}`;
		if (key !== lastLoadedKey) {
			lastLoadedKey = key;
			showAllVerticals = false;
			void loadBrands('', verticalSlug, false);
		}
	});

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
			if (searchDebounce) clearTimeout(searchDebounce);
		};
	});

	let filtered = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return brands;
		return brands.filter((b) => b.name.toLowerCase().includes(q));
	});

	let exactMatch = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return true;
		return brands.some((b) => b.name.trim().toLowerCase() === q);
	});

	function selectBrand(b: BrandOption) {
		brandId = b.id;
		brandName = b.name;
		if (search.trim()) {
			search = '';
			void loadBrands('', verticalSlug, showAllVerticals);
		}
		open = false;
	}

	function clearBrand(e: MouseEvent) {
		e.stopPropagation();
		brandId = null;
		brandName = '';
		if (search.trim()) {
			search = '';
			void loadBrands('', verticalSlug, showAllVerticals);
		}
	}

	async function createAndSelectBrand() {
		const name = search.trim();
		if (name.length < 2 || creating) return;
		creating = true;
		try {
			const trimmedV = verticalSlug?.trim() || '';
			const res = await api.post<BrandOption | { brand: BrandOption }>(endpoint, {
				name,
				vertical_slug: trimmedV || undefined,
				vertical_slugs: trimmedV ? [trimmedV] : ['all'],
				status: 'active',
				is_active: true
			});
			const raw = res?.data as any;
			const created: BrandOption | null = raw?.brand?.id ? raw.brand : raw?.id ? raw : null;
			if (created?.id) {
				if (!brands.some((b) => b.id === created.id)) {
					brands = [...brands, created].sort((a, b) => a.name.localeCompare(b.name));
				}
				selectBrand(created);
				toast.success(`Brand "${created.name}" selected`);
			}
		} catch (err: any) {
			toast.error(err?.message || 'Could not create brand');
		} finally {
			creating = false;
		}
	}
</script>

<div bind:this={containerEl} class="relative {className}">
	<button
		bind:this={triggerEl}
		type="button"
		{disabled}
		onclick={() => {
			if (!disabled) {
				open = !open;
				if (open) {
					updatePosition();
					requestAnimationFrame(updatePosition);
				}
			}
		}}
		class="w-full h-10 px-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-left flex items-center justify-between gap-2 text-xs font-medium text-slate-800 dark:text-slate-100 hover:border-slate-300 dark:hover:border-slate-600 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 disabled:opacity-60 disabled:cursor-not-allowed transition-colors"
	>
		<span class="flex items-center gap-2 min-w-0 truncate">
			<Tag class="w-3.5 h-3.5 text-slate-400 shrink-0" />
			{#if brandName?.trim()}
				<span class="truncate font-semibold text-slate-900 dark:text-slate-100">{brandName}</span>
			{:else}
				<span class="truncate text-slate-400 dark:text-slate-500">{placeholder}</span>
			{/if}
		</span>
		<span class="flex items-center gap-1 shrink-0">
			{#if brandName?.trim() && !disabled}
				<span
					role="button"
					tabindex="0"
					aria-label="Clear brand"
					onclick={clearBrand}
					onkeydown={(e) => {
						if (e.key === 'Enter' || e.key === ' ') {
							e.preventDefault();
							brandId = null;
							brandName = '';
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
			style={popoverStyle}
			class="fixed z-[80] rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
		>
			<div class="p-2 border-b border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/90 space-y-1.5">
				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
					<input
						type="text"
						bind:value={search}
						oninput={handleSearchInput}
						placeholder="Search all brands or type new..."
						class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-950 text-xs text-slate-900 dark:text-slate-100 placeholder:text-slate-400 dark:placeholder:text-slate-500 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
						onkeydown={(e) => {
							if (e.key === 'Enter' && search.trim().length >= 2 && !exactMatch) {
								e.preventDefault();
								createAndSelectBrand();
							}
						}}
					/>
				</div>
				{#if verticalSlug?.trim() && !search.trim()}
					<div class="flex items-center justify-between gap-2 px-0.5">
						<span class="text-[10px] font-medium text-slate-500 dark:text-slate-400">
							{showAllVerticals ? `Showing all brands (${brands.length})` : `Filtered by vertical (${brands.length})`}
						</span>
						<button
							type="button"
							onclick={toggleAllVerticals}
							class="px-2 py-0.5 rounded-full text-[10px] font-bold border transition-colors cursor-pointer {showAllVerticals
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
								: 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-[#5B4DFF]/50'}"
						>
							{showAllVerticals ? 'All Brands ✓' : 'All Brands'}
						</button>
					</div>
				{/if}
			</div>

			<div class="max-h-56 overflow-y-auto p-1">
				{#if loading && brands.length === 0}
					<div class="py-4 text-center text-xs text-slate-400 flex items-center justify-center gap-1.5">
						<Loader2 class="w-3.5 h-3.5 animate-spin" /> Loading brands...
					</div>
				{:else if filtered.length === 0 && !search.trim()}
					<div class="py-4 text-center text-xs text-slate-400">
						No brands yet — type a name to create one.
					</div>
				{:else}
					{#each filtered as b (b.id)}
						{@const isSelected = (brandId && brandId === b.id) || (!!brandName && brandName.toLowerCase() === b.name.toLowerCase())}
						<button
							type="button"
							onclick={() => selectBrand(b)}
							class="w-full px-2.5 py-2 rounded-lg text-left text-xs flex items-center justify-between gap-2 transition-colors {isSelected
								? 'bg-[#5B4DFF]/10 dark:bg-[#5B4DFF]/20 text-[#5B4DFF] dark:text-indigo-300 font-semibold'
								: 'text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800'}"
						>
							<span class="truncate">{b.name}</span>
							{#if isSelected}
								<Check class="w-3.5 h-3.5 shrink-0" />
							{/if}
						</button>
					{/each}
				{/if}

				{#if search.trim().length >= 2 && !exactMatch}
					<div class="mt-1 pt-1 border-t border-slate-100 dark:border-slate-800">
						<button
							type="button"
							disabled={creating}
							onclick={createAndSelectBrand}
							class="w-full px-2.5 py-2 rounded-lg text-left text-xs font-semibold text-emerald-700 dark:text-emerald-300 bg-emerald-50 dark:bg-emerald-950/50 hover:bg-emerald-100 dark:hover:bg-emerald-900/60 flex items-center gap-1.5 transition-colors disabled:opacity-60"
						>
							{#if creating}
								<Loader2 class="w-3.5 h-3.5 animate-spin shrink-0" />
							{:else}
								<Plus class="w-3.5 h-3.5 shrink-0" />
							{/if}
							<span class="truncate">Create Brand "{search.trim()}"</span>
						</button>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>
