<script lang="ts">
	import { AlertTriangle, Plus, X, Check } from 'lucide-svelte';
	import { api } from '$lib/api';

	interface CatalogFilterRow {
		id: string;
		slug: string;
		label: string;
		filter_type: string;
		tag_value: string;
		is_active?: boolean;
	}

	interface DietaryOption {
		value: string;
		label: string;
	}

	export const SPICE_LEVELS = [
		{ value: 'none', label: 'None', chilies: 0, color: '#64748b', tip: 'No spice / suitable for everyone' },
		{ value: 'mild', label: 'Mild', chilies: 1, color: '#16a34a', tip: 'Gentle warmth (e.g. Korma, Biryani)' },
		{ value: 'medium', label: 'Medium', chilies: 2, color: '#f59e0b', tip: 'Balanced heat (e.g. Tikka Masala)' },
		{ value: 'hot', label: 'Hot', chilies: 3, color: '#dc2626', tip: 'Strong chili heat (e.g. Jalfrezi, Madras)' },
		{ value: 'extra_hot', label: 'Extra Hot', chilies: 4, color: '#b91c1c', tip: 'Very spicy (e.g. Vindaloo, Phall)' }
	] as const;

	export const DIETARY_TAG_OPTIONS = [
		{ value: 'HALAL', label: 'Halal' },
		{ value: 'VEG', label: 'Veg' },
		{ value: 'NON_VEG', label: 'Non-Veg' },
		{ value: 'VEGAN', label: 'Vegan' },
		{ value: 'GLUTEN_FREE', label: 'Gluten-Free' },
		{ value: 'ORGANIC', label: 'Organic' },
		{ value: 'SUGAR_FREE', label: 'Sugar-Free' }
	] as const;

	export const COMMON_ALLERGENS = [
		'Dairy',
		'Nuts',
		'Gluten',
		'Eggs',
		'Soy',
		'Shellfish',
		'Sesame'
	] as const;

	let {
		spiceLevel = $bindable<string>('none'),
		dietaryTags = $bindable<string[]>([]),
		allergens = $bindable<string[]>([]),
		showSpiceAndAllergens = true,
		verticalSlug = '',
		manageHref = ''
	}: {
		spiceLevel?: string;
		dietaryTags?: string[];
		allergens?: string[];
		showSpiceAndAllergens?: boolean;
		verticalSlug?: string;
		manageHref?: string;
	} = $props();

	let customAllergen = $state('');
	let dynamicDietaryOptions = $state<DietaryOption[]>([]);
	let lastFilterKey = $state('');

	$effect(() => {
		const v = (verticalSlug || '').trim().toLowerCase();
		const key = `dietary:${v}`;
		if (key === lastFilterKey) return;
		lastFilterKey = key;
		const qs = v ? `?vertical=${encodeURIComponent(v)}` : '';
		api
			.get<CatalogFilterRow[]>(`/catalog/filters${qs}`)
			.then((res) => {
				if (!res.success || !Array.isArray(res.data)) return;
				const dietary = res.data
					.filter((f) => (f.filter_type || '').toLowerCase() === 'dietary' && f.is_active !== false)
					.map((f) => ({
						value: (f.tag_value || f.slug || f.label).trim().toUpperCase(),
						label: f.label || f.tag_value || f.slug
					}))
					.filter((f) => f.value !== '');
				dynamicDietaryOptions = dietary;
			})
			.catch(() => {});
	});

	const dietaryOptions = $derived.by((): DietaryOption[] => {
		const base: DietaryOption[] =
			dynamicDietaryOptions.length > 0
				? [...dynamicDietaryOptions]
				: DIETARY_TAG_OPTIONS.map((o) => ({ value: o.value, label: o.label }));
		// Preserve any existing legacy/custom tags on the product so they remain toggleable
		const seen = new Set(base.map((o) => o.value.toUpperCase()));
		for (const raw of dietaryTags || []) {
			const norm = (raw || '').trim().toUpperCase();
			if (norm && !seen.has(norm)) {
				seen.add(norm);
				base.push({
					value: norm,
					label: norm.replaceAll('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase())
				});
			}
		}
		return base;
	});

	function isTagSelected(val: string): boolean {
		const norm = val.trim().toUpperCase();
		return (dietaryTags || []).some((t) => (t || '').trim().toUpperCase() === norm);
	}

	function toggleTag(val: string) {
		const norm = val.trim().toUpperCase();
		if (isTagSelected(norm)) {
			dietaryTags = (dietaryTags || []).filter((t) => (t || '').trim().toUpperCase() !== norm);
		} else {
			dietaryTags = [...(dietaryTags || []), norm];
		}
	}

	function toggleAllergen(name: string) {
		const lower = name.trim().toLowerCase();
		if (!lower) return;
		const exists = allergens.some((a) => a.toLowerCase() === lower);
		if (exists) {
			allergens = allergens.filter((a) => a.toLowerCase() !== lower);
		} else {
			allergens = [...allergens, name.trim()];
		}
	}

	function addCustomAllergen() {
		const val = customAllergen.trim();
		if (!val) return;
		if (!allergens.some((a) => a.toLowerCase() === val.toLowerCase())) {
			allergens = [...allergens, val];
		}
		customAllergen = '';
	}
</script>

<div class="space-y-4">
	<!-- Multi-Select Dietary Tags -->
	<div>
		<div class="flex items-center justify-between gap-2 mb-1.5">
			<span class="text-xs font-bold text-slate-700 dark:text-slate-300">
				Dietary Tags <span class="font-normal text-slate-400">(multi-select)</span>
			</span>
			{#if manageHref}
				<a
					href={manageHref}
					class="text-[11px] font-semibold text-[#5B4DFF] hover:underline shrink-0"
				>
					Manage Dietary Tags →
				</a>
			{/if}
		</div>
		<div class="flex flex-wrap gap-1.5">
			{#each dietaryOptions as tag (tag.value)}
				{@const active = isTagSelected(tag.value)}
				<button
					type="button"
					onclick={() => toggleTag(tag.value)}
					aria-pressed={active}
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold border transition-all cursor-pointer {active
						? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-2xs'
						: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-slate-300 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700'}"
				>
					{#if active}<Check class="w-3 h-3" />{/if}
					{tag.label}
				</button>
			{/each}
		</div>
	</div>

	{#if showSpiceAndAllergens}
		<!-- Spice Level Selector -->
		<div>
			<span class="text-xs font-bold text-slate-700 block mb-1.5">
				Spice Level
			</span>
			<div class="flex flex-wrap gap-1.5">
				{#each SPICE_LEVELS as lvl (lvl.value)}
					{@const active = (spiceLevel || 'none') === lvl.value}
					<button
						type="button"
						onclick={() => (spiceLevel = lvl.value)}
						title={lvl.tip}
						aria-pressed={active}
						class="inline-flex items-center gap-1 px-2.5 py-1.5 rounded-xl text-[11px] font-bold border transition-all cursor-pointer {active
							? lvl.chilies >= 3
								? 'bg-rose-600 text-white border-rose-600'
								: lvl.chilies > 0
									? 'bg-amber-500 text-white border-amber-500'
									: 'bg-slate-800 text-white border-slate-800'
							: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-slate-300'}"
					>
						{#if lvl.chilies > 0}
							<span class="inline-flex items-center -space-x-1" aria-hidden="true">
								{#each Array(lvl.chilies) as _}
									<svg viewBox="0 0 24 24" class="w-3.5 h-3.5 shrink-0" fill="none">
										<path
											d="M17.5 4.2c-.9-.9-2.2-1.1-3.3-.6.5.6.8 1.4.8 2.2 0 .3-.1.6-.2.9 1.1-.2 2.2.1 3 .9.5-.9.4-2.5-.3-3.4Z"
											fill={active ? '#d1fae5' : '#15803d'}
										/>
										<path
											d="M16.2 7.1c-1.8-.9-4-.3-5.2 1.3-1.4 1.9-2.6 4.7-4.5 6.8-.9 1-2.1 1.6-3.2 2 .3 1.4 1.7 2.5 3.6 2.6 3.2.2 6.8-1.5 9.2-4.8 1.7-2.3 2.4-5.2 1.4-6.9-.3-.5-.7-.8-1.3-1Z"
											fill={active ? '#ffffff' : lvl.color}
										/>
									</svg>
								{/each}
							</span>
						{/if}
						<span>{lvl.label}</span>
					</button>
				{/each}
			</div>
		</div>

		<!-- Allergen Warning -->
		<div>
			<span class="text-xs font-bold text-slate-700 inline-flex items-center gap-1 mb-1.5">
				<AlertTriangle class="w-3.5 h-3.5 text-amber-500" />
				Allergen Warning
			</span>
			<div class="flex flex-wrap gap-1.5 mb-2">
				{#each COMMON_ALLERGENS as alg (alg)}
					{@const active = allergens.some((a) => a.toLowerCase() === alg.toLowerCase())}
					<button
						type="button"
						onclick={() => toggleAllergen(alg)}
						aria-pressed={active}
						class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold border transition-all cursor-pointer {active
							? 'bg-amber-500 text-white border-amber-500'
							: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-amber-300'}"
					>
						{#if active}<Check class="w-3 h-3" />{/if}
						{alg}
					</button>
				{/each}
				{#each allergens.filter((a) => !COMMON_ALLERGENS.some((c) => c.toLowerCase() === a.toLowerCase())) as custom (custom)}
					<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold bg-amber-500 text-white">
						{custom}
						<button type="button" onclick={() => toggleAllergen(custom)} class="cursor-pointer" aria-label="Remove {custom}">
							<X class="w-3 h-3" />
						</button>
					</span>
				{/each}
			</div>
			<div class="flex items-center gap-1.5">
				<input
					type="text"
					bind:value={customAllergen}
					onkeydown={(e) => {
						if (e.key === 'Enter') {
							e.preventDefault();
							addCustomAllergen();
						}
					}}
					placeholder="Add custom allergen (e.g. Mustard, Lupin)"
					class="flex-1 h-8 px-2.5 rounded-lg border border-slate-200 bg-slate-50 text-[11px] focus:outline-none focus:border-amber-400"
				/>
				<button
					type="button"
					onclick={addCustomAllergen}
					class="h-8 px-2.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-[11px] font-bold text-slate-700 inline-flex items-center gap-1 cursor-pointer"
				>
					<Plus class="w-3 h-3" /> Add
				</button>
			</div>
		</div>
	{/if}
</div>
