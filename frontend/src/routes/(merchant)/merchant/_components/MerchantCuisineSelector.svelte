<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { UtensilsCrossed, Search, Check, X, Save, Sparkles } from 'lucide-svelte';

	interface CuisineOption {
		id: string;
		name: string;
		name_bn?: string;
		slug: string;
		icon_url?: string;
		color_hex?: string;
		is_featured?: boolean;
	}

	const isBn = $derived(i18n.isBangla);
	let allCuisines = $state<CuisineOption[]>([]);
	let selectedIds = $state<string[]>([]);
	let searchQuery = $state('');
	let loading = $state(true);
	let saving = $state(false);

	const filtered = $derived.by(() => {
		const q = searchQuery.trim().toLowerCase();
		if (!q) return allCuisines;
		return allCuisines.filter(
			(c) =>
				c.name.toLowerCase().includes(q) ||
				(c.name_bn || '').toLowerCase().includes(q) ||
				c.slug.toLowerCase().includes(q)
		);
	});

	const selectedCuisines = $derived(allCuisines.filter((c) => selectedIds.includes(c.id)));

	onMount(async () => {
		try {
			const [allRes, myRes] = await Promise.all([
				api.get<CuisineOption[]>('/restaurants/cuisines'),
				api.get<{ cuisine_ids: string[] }>('/restaurants/my/cuisines')
			]);
			allCuisines = Array.isArray(allRes.data) ? allRes.data : [];
			selectedIds = Array.isArray(myRes.data?.cuisine_ids) ? myRes.data.cuisine_ids : [];
		} catch {
			/* ignore */
		} finally {
			loading = false;
		}
	});

	function toggleCuisine(id: string) {
		if (selectedIds.includes(id)) {
			selectedIds = selectedIds.filter((x) => x !== id);
		} else {
			if (selectedIds.length >= 10) {
				toast.error(isBn ? 'সর্বোচ্চ ১০টি কুইজিন সিলেক্ট করা যাবে' : 'Maximum 10 cuisines allowed');
				return;
			}
			selectedIds = [...selectedIds, id];
		}
	}

	async function saveCuisines() {
		if (selectedIds.length === 0) {
			toast.error(isBn ? 'কমপক্ষে ১টি কুইজিন সিলেক্ট করুন' : 'Please select at least 1 cuisine');
			return;
		}
		saving = true;
		try {
			await api.put('/restaurants/my/cuisines', { cuisine_ids: selectedIds });
			toast.success(isBn ? 'কুইজিন সংরক্ষিত হয়েছে!' : 'Restaurant cuisines saved!');
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'সংরক্ষণ ব্যর্থ হয়েছে' : 'Failed to save cuisines'));
		} finally {
			saving = false;
		}
	}
</script>

<section class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-5 space-y-4 shadow-xs">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
		<div class="flex items-center gap-2.5">
			<div class="w-9 h-9 rounded-xl bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center">
				<UtensilsCrossed class="w-4 h-4" />
			</div>
			<div>
				<h2 class="text-sm font-black text-slate-900 dark:text-white">
					{isBn ? 'আপনার রেস্টুরেন্টের কুইজিন (একাধিক সিলেক্ট)' : 'Restaurant Cuisines (Multi-Select)'}
				</h2>
				<p class="text-[11px] text-slate-500 dark:text-slate-400">
					{isBn
						? 'কাস্টমাররা এই কুইজিনগুলো দিয়ে আপনার রেস্টুরেন্ট ও ডিশ খুঁজে পাবে'
						: 'Customers discover your restaurant and dishes using these cuisines'}
				</p>
			</div>
		</div>
		<span class="text-xs font-bold px-2.5 py-1 rounded-full bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300">
			{selectedIds.length}/10 {isBn ? 'সিলেক্টেড' : 'Selected'}
		</span>
	</div>

	{#if loading}
		<div class="py-8 text-center text-xs text-slate-400">{isBn ? 'কুইজিন লোড হচ্ছে...' : 'Loading cuisines...'}</div>
	{:else}
		<div class="relative">
			<Search class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
			<input
				type="text"
				bind:value={searchQuery}
				placeholder={isBn ? 'কুইজিন খুঁজুন (যেমন: Bangladeshi, Chinese)...' : 'Search cuisines...'}
				class="w-full h-10 pl-9 pr-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-emerald-500/30"
			/>
		</div>

		<div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-2.5 max-h-72 overflow-y-auto pr-1">
			{#each filtered as c (c.id)}
				{@const active = selectedIds.includes(c.id)}
				<button
					type="button"
					onclick={() => toggleCuisine(c.id)}
					class="relative flex flex-col items-center justify-center gap-1.5 p-3 rounded-2xl border text-center transition-all cursor-pointer {active
						? 'border-emerald-500 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 shadow-xs'
						: 'border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/60 text-slate-700 dark:text-slate-300 hover:border-slate-300 dark:hover:border-slate-700'}"
				>
					{#if active}
						<span class="absolute top-2 right-2 w-4 h-4 rounded-full bg-emerald-500 text-white flex items-center justify-center">
							<Check class="w-2.5 h-2.5" />
						</span>
					{/if}
					<div
						class="w-10 h-10 rounded-xl flex items-center justify-center overflow-hidden"
						style="background-color: {c.color_hex ? c.color_hex + '20' : '#10b98120'}"
					>
						{#if c.icon_url}
							<img src={c.icon_url} alt={c.name} class="w-full h-full object-cover" />
						{:else}
							<Sparkles class="w-4 h-4" style="color: {c.color_hex || '#10b981'}" />
						{/if}
					</div>
					<span class="text-xs font-bold leading-tight line-clamp-1">
						{isBn && c.name_bn ? c.name_bn : c.name}
					</span>
				</button>
			{/each}
		</div>

		{#if selectedCuisines.length > 0}
			<div class="flex flex-wrap gap-1.5 pt-2 border-t border-slate-100 dark:border-slate-800">
				{#each selectedCuisines as sc (sc.id)}
					<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 text-xs font-bold">
						<span>{isBn && sc.name_bn ? sc.name_bn : sc.name}</span>
						<button type="button" onclick={() => toggleCuisine(sc.id)} class="hover:text-rose-500 cursor-pointer">
							<X class="w-3 h-3" />
						</button>
					</span>
				{/each}
			</div>
		{/if}

		<div class="flex justify-end pt-1">
			<Button type="button" size="sm" onclick={saveCuisines} disabled={saving} class="bg-emerald-600 hover:bg-emerald-700 text-white font-bold">
				<Save class="w-3.5 h-3.5 mr-1.5" />
				{saving ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : (isBn ? 'কুইজিন সংরক্ষণ করুন' : 'Save Cuisines')}
			</Button>
		</div>
	{/if}
</section>
