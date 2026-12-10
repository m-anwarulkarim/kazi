<script lang="ts">
	import { Flame, AlertTriangle, Plus, X, Check } from 'lucide-svelte';

	export const SPICE_LEVELS = [
		{ value: 'none', label: 'None', flames: 0, tip: 'No spice / suitable for everyone' },
		{ value: 'mild', label: 'Mild', flames: 1, tip: 'Gentle warmth (e.g. Korma, Biryani)' },
		{ value: 'medium', label: 'Medium', flames: 2, tip: 'Balanced heat (e.g. Tikka Masala)' },
		{ value: 'hot', label: 'Hot', flames: 3, tip: 'Strong chili heat (e.g. Jalfrezi, Madras)' },
		{ value: 'extra_hot', label: 'Extra Hot', flames: 4, tip: 'Very spicy (e.g. Vindaloo, Phall)' }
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
		showSpiceAndAllergens = true
	}: {
		spiceLevel?: string;
		dietaryTags?: string[];
		allergens?: string[];
		showSpiceAndAllergens?: boolean;
	} = $props();

	let customAllergen = $state('');

	function toggleTag(val: string) {
		const norm = val.toUpperCase();
		if (dietaryTags.includes(norm)) {
			dietaryTags = dietaryTags.filter((t) => t !== norm);
		} else {
			dietaryTags = [...dietaryTags, norm];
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
		<span class="text-xs font-bold text-slate-700 block mb-1.5">
			Dietary Tags <span class="font-normal text-slate-400">(multi-select)</span>
		</span>
		<div class="flex flex-wrap gap-1.5">
			{#each DIETARY_TAG_OPTIONS as tag (tag.value)}
				{@const active = dietaryTags.includes(tag.value)}
				<button
					type="button"
					onclick={() => toggleTag(tag.value)}
					aria-pressed={active}
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl text-[11px] font-bold border transition-all cursor-pointer {active
						? 'bg-[#5B4DFF] text-white border-[#5B4DFF] shadow-2xs'
						: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-slate-300'}"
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
							? lvl.flames >= 3
								? 'bg-rose-600 text-white border-rose-600'
								: lvl.flames > 0
									? 'bg-amber-500 text-white border-amber-500'
									: 'bg-slate-800 text-white border-slate-800'
							: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-slate-300'}"
					>
						{#if lvl.flames > 0}
							<span class="inline-flex items-center -space-x-1">
								{#each Array(lvl.flames) as _}
									<Flame class="w-3 h-3 {active ? 'text-white' : 'text-rose-500'}" />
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
