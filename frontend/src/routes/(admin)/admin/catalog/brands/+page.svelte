<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { toast } from 'svelte-sonner';
	import {
		Tag,
		Plus,
		Pencil,
		Trash2,
		Loader2,
		Globe,
		Package,
		CheckCircle2,
		Circle
	} from 'lucide-svelte';
	import SearchToolbar from '$lib/components/shared/SearchToolbar.svelte';

	interface BrandRow {
		id: string;
		name: string;
		slug: string;
		logo_url?: string | null;
		vertical_slug: string;
		is_active: boolean;
		product_count: number;
		created_at: string;
	}

	const VERTICAL_PILLS = [
		{ id: 'all', label: 'All Verticals' },
		{ id: 'global', label: 'Global' },
		{ id: 'food', label: 'Food & Dining' },
		{ id: 'grocery_mart', label: 'Grocery & Mart' },
		{ id: 'pharmacy', label: 'Pharmacy' },
		{ id: 'retail', label: 'Retail' },
		{ id: 'fashion', label: 'Fashion' },
		{ id: 'electronics', label: 'Electronics' }
	];

	let loading = $state(true);
	let brands = $state<BrandRow[]>([]);
	let searchQuery = $state('');
	let verticalFilter = $state('all');
	let togglingId = $state<string | null>(null);
	let deletingId = $state<string | null>(null);
	let confirmDeleteTarget = $state<BrandRow | null>(null);

	function formatVertical(slug?: string): string {
		const s = (slug || '').trim().toLowerCase();
		if (!s) return 'Global';
		const match = VERTICAL_PILLS.find((p) => p.id === s);
		if (match) return match.label;
		return s.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase());
	}

	const filteredBrands = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		return brands.filter((b) => {
			const v = (b.vertical_slug || '').trim().toLowerCase();
			if (verticalFilter === 'global' && v !== '') return false;
			if (verticalFilter !== 'all' && verticalFilter !== 'global' && v !== verticalFilter) {
				return false;
			}
			if (q && !b.name.toLowerCase().includes(q) && !b.slug.toLowerCase().includes(q)) {
				return false;
			}
			return true;
		});
	});

	const activeCount = $derived(brands.filter((b) => b.is_active).length);
	const totalLinkedProducts = $derived(brands.reduce((acc, b) => acc + (b.product_count || 0), 0));

	async function loadBrands() {
		loading = true;
		try {
			const res = await api.get<BrandRow[]>('/admin/catalog/brands?include_inactive=1');
			if (res.success && Array.isArray(res.data)) {
				brands = res.data;
			}
		} catch {
			toast.error('Failed to load brands');
		} finally {
			loading = false;
		}
	}

	async function toggleActive(brand: BrandRow) {
		togglingId = brand.id;
		const next = !brand.is_active;
		try {
			const res = await api.put<BrandRow>(`/admin/catalog/brands/${brand.id}`, {
				is_active: next
			});
			if (res.success) {
				brands = brands.map((b) => (b.id === brand.id ? { ...b, is_active: next } : b));
				toast.success(next ? `${brand.name} activated` : `${brand.name} disabled`);
			} else {
				toast.error(res.message || 'Could not update brand');
			}
		} catch {
			toast.error('Could not update brand');
		} finally {
			togglingId = null;
		}
	}

	async function executeDelete() {
		const target = confirmDeleteTarget;
		if (!target) return;
		deletingId = target.id;
		try {
			const res = await api.delete(`/admin/catalog/brands/${target.id}`);
			if (res.success) {
				brands = brands.filter((b) => b.id !== target.id);
				toast.success(`Deleted "${target.name}"`);
				confirmDeleteTarget = null;
			} else {
				toast.error(res.message || 'Failed to delete brand');
			}
		} catch {
			toast.error('Failed to delete brand');
		} finally {
			deletingId = null;
		}
	}

	onMount(() => {
		void loadBrands();
	});
</script>

<div class="space-y-6 pb-16">
	<!-- Header -->
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="flex items-center gap-2 text-xl font-extrabold text-slate-900 dark:text-white">
				<Tag class="h-5 w-5 text-[#5B4DFF]" />
				Brands
			</h1>
			<p class="mt-0.5 text-xs text-slate-500">
				Manage global and vertical-specific product brands across Admin & Merchant catalogs.
			</p>
		</div>
		<a
			href="/admin/catalog/brands/new"
			class="inline-flex h-10 items-center gap-1.5 rounded-xl bg-[#5B4DFF] px-4 text-xs font-bold text-white shadow-sm hover:bg-[#4838F5] transition-colors"
		>
			<Plus class="h-4 w-4" />
			New Brand
		</a>
	</div>

	<!-- KPI Row -->
	<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Total Brands</p>
			<p class="mt-1 text-2xl font-black text-slate-900 dark:text-white">{brands.length}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Active Brands</p>
			<p class="mt-1 text-2xl font-black text-emerald-600">{activeCount}</p>
		</div>
		<div class="rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">Linked Products</p>
			<p class="mt-1 text-2xl font-black text-[#5B4DFF]">{totalLinkedProducts}</p>
		</div>
	</div>

	<!-- Search & Vertical Filter Bar -->
	<div class="space-y-3 rounded-2xl border border-slate-200/80 bg-white p-4 dark:border-slate-800 dark:bg-slate-900">
		<SearchToolbar
			bind:value={searchQuery}
			placeholder="Search brands by name or slug..."
		/>
		<div class="flex items-center gap-1.5 overflow-x-auto pb-1 scrollbar-none">
			{#each VERTICAL_PILLS as pill (pill.id)}
				<button
					type="button"
					onclick={() => (verticalFilter = pill.id)}
					class="rounded-full px-3 py-1 text-xs font-bold whitespace-nowrap transition-all cursor-pointer {verticalFilter === pill.id
						? 'bg-[#5B4DFF] text-white shadow-2xs'
						: 'bg-slate-100 text-slate-600 hover:bg-slate-200/80 dark:bg-slate-800 dark:text-slate-300'}"
				>
					{pill.label}
				</button>
			{/each}
		</div>
	</div>

	<!-- Brands Table -->
	<div class="overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-2xs dark:border-slate-800 dark:bg-slate-900">
		<div class="overflow-x-auto">
			<table class="w-full text-left text-xs">
				<thead class="border-b border-slate-200/80 bg-slate-50/80 text-[11px] font-bold uppercase tracking-wider text-slate-500 dark:border-slate-800 dark:bg-slate-800/60">
					<tr>
						<th class="py-3.5 pl-4 pr-3">Brand</th>
						<th class="px-3 py-3.5">Vertical</th>
						<th class="px-3 py-3.5 text-center">Products</th>
						<th class="px-3 py-3.5 text-center">Status</th>
						<th class="py-3.5 pl-3 pr-4 text-right">Actions</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-100 dark:divide-slate-800/80">
					{#if loading}
						<tr>
							<td colspan="5" class="py-16 text-center text-slate-400">
								<Loader2 class="mx-auto mb-2 h-6 w-6 animate-spin text-[#5B4DFF]" />
								Loading brands...
							</td>
						</tr>
					{:else if filteredBrands.length === 0}
						<tr>
							<td colspan="5" class="py-16 text-center text-slate-400">
								<Tag class="mx-auto mb-2 h-6 w-6 opacity-50" />
								<p class="font-semibold text-slate-600 dark:text-slate-300">No brands found</p>
								<p class="mt-0.5 text-[11px]">Try clearing your search or create a new brand.</p>
							</td>
						</tr>
					{:else}
						{#each filteredBrands as brand (brand.id)}
							<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40 transition-colors">
								<td class="py-3 pl-4 pr-3">
									<div class="flex items-center gap-3">
										<div class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 shrink-0">
											{#if brand.logo_url}
												<img
													src={mediaUrl(brand.logo_url)}
													alt={brand.name}
													class="h-full w-full object-contain p-1"
												/>
											{:else}
												<Tag class="h-4 w-4" />
											{/if}
										</div>
										<div class="min-w-0">
											<p class="font-bold text-slate-900 dark:text-white truncate">{brand.name}</p>
											<p class="font-mono text-[10px] text-slate-400 truncate">{brand.slug}</p>
										</div>
									</div>
								</td>
								<td class="px-3 py-3">
									<span class="inline-flex items-center gap-1 rounded-full border border-slate-200 bg-slate-50 px-2.5 py-0.5 text-[11px] font-semibold text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300">
										{#if !brand.vertical_slug}<Globe class="h-3 w-3 text-[#5B4DFF]" />{/if}
										{formatVertical(brand.vertical_slug)}
									</span>
								</td>
								<td class="px-3 py-3 text-center">
									<span class="inline-flex items-center gap-1 rounded-lg bg-slate-100 px-2 py-0.5 font-mono text-[11px] font-bold text-slate-700 dark:bg-slate-800 dark:text-slate-200">
										<Package class="h-3 w-3 text-slate-400" />
										{brand.product_count ?? 0}
									</span>
								</td>
								<td class="px-3 py-3 text-center">
									<button
										type="button"
										disabled={togglingId === brand.id}
										onclick={() => toggleActive(brand)}
										title={brand.is_active ? 'Click to put on hold (hide from storefront)' : 'Click to restore live on storefront'}
										class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[11px] font-bold transition-colors cursor-pointer {brand.is_active
											? 'border-emerald-200 bg-emerald-50 text-emerald-700 hover:bg-emerald-100 dark:border-emerald-500/30 dark:bg-emerald-500/15 dark:text-emerald-300'
											: 'border-amber-200 bg-amber-50 text-amber-800 hover:bg-amber-100 dark:border-amber-500/30 dark:bg-amber-500/15 dark:text-amber-300'}"
									>
										{#if togglingId === brand.id}
											<Loader2 class="h-3 w-3 animate-spin" />
										{:else if brand.is_active}
											<CheckCircle2 class="h-3 w-3" />
										{:else}
											<Circle class="h-3 w-3" />
										{/if}
										{brand.is_active ? 'Live' : 'Hidden (On Hold)'}
									</button>
								</td>
								<td class="py-3 pl-3 pr-4 text-right">
									<div class="inline-flex items-center gap-1.5">
										{#if confirmDeleteTarget?.id === brand.id}
											<button
												type="button"
												disabled={deletingId === brand.id}
												onclick={executeDelete}
												class="inline-flex h-8 items-center gap-1 rounded-xl bg-rose-600 px-2.5 text-xs font-bold text-white hover:bg-rose-700 cursor-pointer"
											>
												{#if deletingId === brand.id}<Loader2 class="h-3 w-3 animate-spin" />{/if}
												Confirm Delete
											</button>
											<button
												type="button"
												onclick={() => (confirmDeleteTarget = null)}
												class="inline-flex h-8 items-center rounded-xl border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-600 hover:bg-slate-50 cursor-pointer"
											>
												Cancel
											</button>
										{:else}
											<a
												href="/admin/catalog/brands/{brand.id}/edit"
												class="inline-flex h-8 items-center gap-1 rounded-xl border border-slate-200 bg-white px-2.5 text-xs font-semibold text-slate-700 hover:border-[#5B4DFF] hover:text-[#5B4DFF] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
											>
												<Pencil class="h-3.5 w-3.5" />
												Edit
											</a>
											<button
												type="button"
												disabled={deletingId === brand.id}
												onclick={() => (confirmDeleteTarget = brand)}
												class="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-slate-200 bg-white text-slate-500 hover:border-rose-300 hover:text-rose-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-400 cursor-pointer"
												aria-label="Delete brand"
											>
												<Trash2 class="h-3.5 w-3.5" />
											</button>
										{/if}
									</div>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
	</div>
</div>
