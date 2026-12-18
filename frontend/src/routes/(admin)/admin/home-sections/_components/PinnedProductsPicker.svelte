<script lang="ts">
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Search, Pin, ArrowUp, ArrowDown, X, Loader2, Plus } from 'lucide-svelte';

	interface PickedProduct {
		id: string;
		name: string;
		merchant_name?: string;
		image_url?: string;
	}

	let {
		pinnedIds = $bindable<string[]>([])
	}: {
		pinnedIds: string[];
	} = $props();

	let search = $state('');
	let searching = $state(false);
	let hits = $state<PickedProduct[]>([]);
	let resolvedMap = $state<Record<string, PickedProduct>>({});

	async function runSearch() {
		searching = true;
		try {
			const q = search.trim();
			const qs = q ? `?search=${encodeURIComponent(q)}&limit=16` : '?limit=16';
			const res = await api.get<any>(`/admin/catalog/products${qs}`);
			const raw = Array.isArray(res.data) ? res.data : res.data?.products || res.data?.items || [];
			const qLow = q.toLowerCase();
			hits = raw
				.map((p: any) => ({
					id: String(p.id),
					name: String(p.name || 'Product'),
					merchant_name: String(p.merchant_name || ''),
					image_url: (Array.isArray(p.image_urls) ? p.image_urls[0] : '') || p.image_url || ''
				}))
				.filter((p: PickedProduct) => !qLow || `${p.name} ${p.merchant_name}`.toLowerCase().includes(qLow))
				.slice(0, 8);
			const nextMap = { ...resolvedMap };
			for (const h of hits) nextMap[h.id] = h;
			resolvedMap = nextMap;
		} catch {
			// non-blocking
		} finally {
			searching = false;
		}
	}

	function pinProduct(p: PickedProduct) {
		if (pinnedIds.includes(p.id)) return;
		resolvedMap = { ...resolvedMap, [p.id]: p };
		pinnedIds = [...pinnedIds, p.id];
	}

	function unpin(id: string) {
		pinnedIds = pinnedIds.filter((x) => x !== id);
	}

	function move(idx: number, dir: -1 | 1) {
		const target = idx + dir;
		if (target < 0 || target >= pinnedIds.length) return;
		const copy = [...pinnedIds];
		[copy[idx], copy[target]] = [copy[target], copy[idx]];
		pinnedIds = copy;
	}
</script>

<div class="space-y-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/40 p-3.5">
	<div class="flex items-center justify-between gap-2">
		<div class="flex items-center gap-1.5">
			<Pin class="h-3.5 w-3.5 text-[#5845eb]" />
			<span class="text-xs font-black text-slate-900 dark:text-white">
				Pinned Products (Priority Order)
			</span>
		</div>
		<Badge variant="outline" class="text-[10px] font-bold">{pinnedIds.length} pinned</Badge>
	</div>

	<div class="flex items-center gap-2">
		<Input
			type="text"
			bind:value={search}
			onkeydown={(e) => {
				if (e.key === 'Enter') {
					e.preventDefault();
					void runSearch();
				}
			}}
			placeholder="Search store products to pin first..."
			class="h-8 text-xs bg-white dark:bg-slate-900"
		/>
		<Button type="button" size="sm" variant="outline" disabled={searching} onclick={runSearch} class="h-8 rounded-lg text-xs font-bold gap-1 cursor-pointer shrink-0">
			{#if searching}
				<Loader2 class="h-3.5 w-3.5 animate-spin" />
			{:else}
				<Search class="h-3.5 w-3.5" />
			{/if}
			<span>Find</span>
		</Button>
	</div>

	{#if hits.length > 0}
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 max-h-44 overflow-y-auto">
			{#each hits as h (h.id)}
				{@const already = pinnedIds.includes(h.id)}
				<div class="flex items-center justify-between gap-2 rounded-lg border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-2.5 py-1.5">
					<div class="flex items-center gap-2 min-w-0">
						{#if h.image_url}
							<img src={mediaUrl(h.image_url)} alt={h.name} class="h-7 w-7 rounded-md object-cover shrink-0" />
						{/if}
						<div class="min-w-0">
							<p class="text-[11px] font-bold text-slate-900 dark:text-white truncate">{h.name}</p>
							{#if h.merchant_name}
								<p class="text-[10px] text-slate-400 truncate">{h.merchant_name}</p>
							{/if}
						</div>
					</div>
					<Button
						type="button"
						size="xs"
						variant={already ? 'outline' : 'default'}
						disabled={already}
						onclick={() => pinProduct(h)}
						class="h-6 rounded-md text-[10px] font-bold px-2 shrink-0 cursor-pointer"
					>
						{#if already}Pinned{:else}<Plus class="h-3 w-3" /> Pin{/if}
					</Button>
				</div>
			{/each}
		</div>
	{/if}

	{#if pinnedIds.length > 0}
		<div class="space-y-1.5 pt-1 border-t border-slate-200/80 dark:border-slate-800">
			{#each pinnedIds as pid, idx (pid)}
				{@const info = resolvedMap[pid]}
				<div class="flex items-center justify-between gap-2 rounded-lg border border-indigo-200/80 dark:border-indigo-800 bg-white dark:bg-slate-900 px-2.5 py-1.5 text-xs">
					<div class="flex items-center gap-2 min-w-0">
						<Badge class="bg-[#5845eb] text-white text-[10px] font-black">#{idx + 1}</Badge>
						<span class="font-bold text-slate-900 dark:text-white truncate">
							{info?.name || pid}
						</span>
					</div>
					<div class="flex items-center gap-0.5 shrink-0">
						<Button type="button" size="icon-xs" variant="ghost" disabled={idx === 0} onclick={() => move(idx, -1)} aria-label="Move up" class="cursor-pointer">
							<ArrowUp class="h-3 w-3" />
						</Button>
						<Button type="button" size="icon-xs" variant="ghost" disabled={idx === pinnedIds.length - 1} onclick={() => move(idx, 1)} aria-label="Move down" class="cursor-pointer">
							<ArrowDown class="h-3 w-3" />
						</Button>
						<Button type="button" size="icon-xs" variant="ghost" onclick={() => unpin(pid)} aria-label="Unpin" class="text-rose-500 cursor-pointer">
							<X class="h-3 w-3" />
						</Button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
