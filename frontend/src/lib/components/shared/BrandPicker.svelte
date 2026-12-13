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
	}

	let {
		endpoint = '/admin/catalog/brands',
		verticalSlug = '',
		brandId = $bindable<string | null>(null),
		brandName = $bindable(''),
		disabled = false,
		placeholder = 'Select or create brand...',
		class: className = '',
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
	let showAllBrands = $state(false);
	let containerEl = $state<HTMLDivElement | null>(null);
	let lastLoadedKey = $state('');

	async function loadBrands(q = '', vSlug = verticalSlug, forceAll = showAllBrands) {
		loading = true;
		try {
			const params = new URLSearchParams();
			if (q.trim()) params.set('q', q.trim());
			// When searching explicitly or showAllBrands is enabled, fetch across all verticals
			if (vSlug?.trim() && !q.trim() && !forceAll) params.set('vertical', vSlug.trim());
			const qs = params.toString() ? `?${params.toString()}` : '';
			const res = await api.get<BrandOption[] | { brands: BrandOption[] }>(`${endpoint}${qs}`);
			const raw = res?.data;
			let list = Array.isArray(raw) ? raw : Array.isArray(raw?.brands) ? raw.brands : [];
			if (list.length <= 2 && vSlug?.trim() && !q.trim() && !forceAll) {
				const fbRes = await api.get<BrandOption[] | { brands: BrandOption[] }>(endpoint);
				const fbRaw = fbRes?.data;
				const fbList = Array.isArray(fbRaw) ? fbRaw : Array.isArray(fbRaw?.brands) ? fbRaw.brands : [];
				if (fbList.length > list.length) list = fbList;
			}
			brands = list;
		} catch {
			// non-blocking
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const key = `${endpoint}|${(verticalSlug || '').trim().toLowerCase()}|${showAllBrands}`;
		if (key !== lastLoadedKey) {
			lastLoadedKey = key;
			void loadBrands('', verticalSlug, showAllBrands);
		}
	});

	onMount(() => {
		function handleOutside(e: MouseEvent) {
			if (containerEl && !containerEl.contains(e.target as Node)) {
				open = false;
			}
		}
		document.addEventListener('mousedown', handleOutside);
		return () => document.removeEventListener('mousedown', handleOutside);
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
		search = '';
		open = false;
	}

	function clearBrand(e: MouseEvent) {
		e.stopPropagation();
		brandId = null;
		brandName = '';
		search = '';
	}

	async function createAndSelectBrand() {
		const name = search.trim();
		if (name.length < 2 || creating) return;
		creating = true;
		try {
			const res = await api.post<BrandOption | { brand: BrandOption }>(endpoint, {
				name,
				vertical_slug: verticalSlug?.trim() || undefined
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
		type="button"
		{disabled}
		onclick={() => {
			if (!disabled) open = !open;
		}}
		class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-left flex items-center justify-between gap-2 text-xs font-medium text-slate-800 hover:border-slate-300 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30 disabled:opacity-60 disabled:cursor-not-allowed transition-colors"
	>
		<span class="flex items-center gap-2 min-w-0 truncate">
			<Tag class="w-3.5 h-3.5 text-slate-400 shrink-0" />
			{#if brandName?.trim()}
				<span class="truncate font-semibold text-slate-900">{brandName}</span>
			{:else}
				<span class="truncate text-slate-400">{placeholder}</span>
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
					class="p-0.5 rounded-md text-slate-400 hover:text-slate-700 hover:bg-slate-100"
				>
					<X class="w-3.5 h-3.5" />
				</span>
			{/if}
			<ChevronDown class="w-3.5 h-3.5 text-slate-400 transition-transform {open ? 'rotate-180' : ''}" />
		</span>
	</button>

	{#if open}
		<div class="absolute z-50 mt-1.5 w-full rounded-xl border border-slate-200 bg-white shadow-xl overflow-hidden">
			<div class="p-2 border-b border-slate-100 bg-slate-50/70">
				<div class="relative">
					<Search class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
					<input
						type="text"
						bind:value={search}
						placeholder="Search or type new brand..."
						class="w-full h-8 pl-8 pr-2.5 rounded-lg border border-slate-200 bg-white text-xs text-slate-900 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
						onkeydown={(e) => {
							if (e.key === 'Enter' && search.trim().length >= 2 && !exactMatch) {
								e.preventDefault();
								createAndSelectBrand();
							}
						}}
					/>
				</div>
				{#if verticalSlug?.trim()}
					<div class="mt-1.5 flex items-center justify-between text-[10px]">
						<span class="text-slate-400">
							{showAllBrands ? 'Showing all verticals' : `Scoped to ${verticalSlug}`}
						</span>
						<button
							type="button"
							onclick={() => (showAllBrands = !showAllBrands)}
							class="font-bold text-[#5B4DFF] hover:underline cursor-pointer"
						>
							{showAllBrands ? 'Filter by vertical' : 'Show all brands'}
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
								? 'bg-[#5B4DFF]/10 text-[#5B4DFF] font-semibold'
								: 'text-slate-700 hover:bg-slate-50'}"
						>
							<span class="truncate">{b.name}</span>
							{#if isSelected}
								<Check class="w-3.5 h-3.5 shrink-0" />
							{/if}
						</button>
					{/each}
				{/if}

				{#if search.trim().length >= 2 && !exactMatch}
					<div class="mt-1 pt-1 border-t border-slate-100">
						<button
							type="button"
							disabled={creating}
							onclick={createAndSelectBrand}
							class="w-full px-2.5 py-2 rounded-lg text-left text-xs font-semibold text-emerald-700 bg-emerald-50 hover:bg-emerald-100 flex items-center gap-1.5 transition-colors disabled:opacity-60"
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
