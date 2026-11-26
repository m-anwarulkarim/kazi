<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldAlert, ShieldCheck, Plus, X, Loader2, Check } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	const COMMON_ALLERGENS = [
		{ id: 'peanuts', en: 'Peanuts', bn: 'চিনাবাদাম' },
		{ id: 'tree_nuts', en: 'Tree Nuts', bn: 'কাঠবাদাম/কাজু' },
		{ id: 'dairy', en: 'Dairy / Milk', bn: 'দুধ ও দুগ্ধজাত' },
		{ id: 'shellfish', en: 'Shellfish / Prawn', bn: 'চিংড়ি / শেলফিশ' },
		{ id: 'gluten', en: 'Gluten / Wheat', bn: 'গ্লুটেন / গম' },
		{ id: 'egg', en: 'Eggs', bn: 'ডিম' },
		{ id: 'soy', en: 'Soy', bn: 'সয়া' },
		{ id: 'fish', en: 'Fish', bn: 'মাছ' },
		{ id: 'sesame', en: 'Sesame', bn: 'তিল' },
		{ id: 'celery', en: 'Celery', bn: 'সেলারি' },
		{ id: 'mustard', en: 'Mustard', bn: 'সরিষা' },
		{ id: 'lupin', en: 'Lupin', bn: 'লুপিন' },
		{ id: 'molluscs', en: 'Molluscs', bn: 'ঝিনুক / শামুকজাত' },
		{ id: 'crustaceans', en: 'Crustaceans', bn: 'চিংড়ি / কাঁকড়া' },
		{ id: 'sulphites', en: 'Sulphites', bn: 'সালফাইট' }
	];

	const DIETARY_OPTS = [
		{ id: 'halal', en: 'Halal Only', bn: 'হালাল' },
		{ id: 'vegetarian', en: 'Vegetarian', bn: 'নিরামিষ' },
		{ id: 'vegan', en: 'Vegan', bn: 'ভিগান' },
		{ id: 'low_sugar', en: 'Low Sugar', bn: 'কম চিনি' },
		{ id: 'keto', en: 'Keto Friendly', bn: 'কিটো' }
	];

	let loading = $state(true);
	let saving = $state(false);
	let allergenTags = $state<string[]>([]);
	let dietaryRestrictions = $state<string[]>([]);
	let hardBlockAllergens = $state(true);
	let customTag = $state('');

	async function loadProfile() {
		loading = true;
		try {
			const res = await api.get<{
				allergen_tags: string[];
				dietary_restrictions: string[];
				hard_block_allergens: boolean;
			}>('/ai/allergens/profile');
			if (res.success && res.data) {
				allergenTags = res.data.allergen_tags || [];
				dietaryRestrictions = res.data.dietary_restrictions || [];
				hardBlockAllergens = res.data.hard_block_allergens ?? true;
			}
		} catch {
			// quiet load
		} finally {
			loading = false;
		}
	}

	function toggleAllergen(tag: string) {
		if (allergenTags.includes(tag)) {
			allergenTags = allergenTags.filter((t) => t !== tag);
		} else {
			allergenTags = [...allergenTags, tag];
		}
	}

	function toggleDietary(tag: string) {
		if (dietaryRestrictions.includes(tag)) {
			dietaryRestrictions = dietaryRestrictions.filter((t) => t !== tag);
		} else {
			dietaryRestrictions = [...dietaryRestrictions, tag];
		}
	}

	function addCustomTag() {
		const clean = customTag.trim().toLowerCase().replace(/\s+/g, '_').replace(/[^a-z0-9_-]/g, '');
		if (!clean) return;
		if (!allergenTags.includes(clean)) {
			allergenTags = [...allergenTags, clean];
		}
		customTag = '';
	}

	async function saveProfile() {
		saving = true;
		try {
			const res = await api.put<{
				allergen_tags: string[];
				dietary_restrictions: string[];
				hard_block_allergens: boolean;
			}>('/ai/allergens/profile', {
				allergen_tags: allergenTags,
				dietary_restrictions: dietaryRestrictions,
				hard_block_allergens: hardBlockAllergens
			});
			if (res.success) {
				toast.success(t('p4_allergen_ai_guard_saved'));
			} else {
				toast.error(res.error || 'Failed to save allergen guard');
			}
		} catch {
			toast.error(t('p4_failed_to_save_allergen_settings'));
		} finally {
			saving = false;
		}
	}

	onMount(loadProfile);
</script>

<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-6 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
	<div class="flex items-start justify-between gap-3 flex-wrap">
		<div class="flex items-start gap-3">
			<div class="w-10 h-10 rounded-2xl bg-rose-50 dark:bg-rose-950/50 border border-rose-200 dark:border-rose-800/50 flex items-center justify-center shrink-0">
				<ShieldAlert class="w-5 h-5 text-rose-600 dark:text-rose-400" />
			</div>
			<div>
				<h3 class="text-base font-black text-slate-900 dark:text-white flex items-center gap-2">
					<span>{t('p4_allergen_ai_guard_dietary_profile')}</span>
				</h3>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('p4_select_ingredients_to_avoid_checkout_ai')}
				</p>
			</div>
		</div>

		<label class="inline-flex items-center gap-2.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/70 cursor-pointer">
			<input type="checkbox" bind:checked={hardBlockAllergens} class="accent-rose-600 w-4 h-4 rounded" />
			<span class="text-xs font-bold text-slate-800 dark:text-slate-200">
				{t('p4_hard_block_at_checkout')}
			</span>
		</label>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-6 text-slate-400 text-xs gap-2">
			<Loader2 class="w-4 h-4 animate-spin" />
			<span>{t('p4_loading_allergen_settings')}</span>
		</div>
	{:else}
		<div class="space-y-3">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
				{t('p4_allergen_tags')}
			</p>
			<div class="flex flex-wrap gap-2">
				{#each COMMON_ALLERGENS as alg}
					{@const active = allergenTags.includes(alg.id)}
					<button
						type="button"
						onclick={() => toggleAllergen(alg.id)}
						class={`px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer inline-flex items-center gap-1.5 ${
							active
								? 'bg-rose-600 text-white border-rose-600 shadow-xs'
								: 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:border-rose-400'
						}`}
					>
						{#if active}<Check class="w-3 h-3" />{/if}
						<span>{isBn ? alg.bn : alg.en}</span>
					</button>
				{/each}
				{#each allergenTags.filter((t) => !COMMON_ALLERGENS.some((c) => c.id === t)) as custom}
					<span class="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl text-xs font-bold bg-rose-600 text-white">
						{custom}
						<button type="button" onclick={() => toggleAllergen(custom)} class="hover:opacity-80 cursor-pointer" aria-label="Remove">
							<X class="w-3 h-3" />
						</button>
					</span>
				{/each}
			</div>

			<div class="flex gap-2 max-w-sm pt-1">
				<input
					type="text"
					bind:value={customTag}
					onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), addCustomTag())}
					placeholder={t('p4_add_custom_allergen_e_g_mustard')}
					class="flex-1 px-3 py-2 text-xs rounded-xl bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-900 dark:text-white focus:outline-none focus:border-[#00EB79]"
				/>
				<Button type="button" variant="outline" size="sm" onclick={addCustomTag} class="rounded-xl h-9 px-3 text-xs font-bold">
					<Plus class="w-3.5 h-3.5" />
				</Button>
			</div>
		</div>

		<div class="space-y-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
			<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400">
				{t('p4_dietary_preferences')}
			</p>
			<div class="flex flex-wrap gap-2">
				{#each DIETARY_OPTS as d}
					{@const active = dietaryRestrictions.includes(d.id)}
					<button
						type="button"
						onclick={() => toggleDietary(d.id)}
						class={`px-3 py-1.5 rounded-xl text-xs font-bold border transition-all cursor-pointer inline-flex items-center gap-1.5 ${
							active
								? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
								: 'bg-slate-50 dark:bg-slate-800/70 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700'
						}`}
					>
						{#if active}<ShieldCheck class="w-3 h-3" />{/if}
						<span>{isBn ? d.bn : d.en}</span>
					</button>
				{/each}
			</div>
		</div>

		<div class="flex items-center justify-between pt-2">
			<p class="text-[11px] text-slate-500 dark:text-slate-400">
				{allergenTags.length > 0
					? t('p4_p0_allergen_guard_s_active', { p0: allergenTags.length })
					: t('p4_no_allergen_filters_active')}
			</p>
			<Button
				type="button"
				onclick={saveProfile}
				disabled={saving}
				class="bg-[#00EB79] hover:bg-[#00d16b] text-[#04110D] font-bold text-xs rounded-xl h-9 px-4 cursor-pointer"
			>
				{#if saving}
					<Loader2 class="w-3.5 h-3.5 animate-spin mr-1.5" />
				{:else}
					<ShieldCheck class="w-3.5 h-3.5 mr-1.5" />
				{/if}
				<span>{t('p4_save_allergen_guard')}</span>
			</Button>
		</div>
	{/if}
</div>
