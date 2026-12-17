<script lang="ts">
	import { onDestroy } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Check, CheckCircle2, Loader2, Sparkles, Wand2 } from 'lucide-svelte';

	interface MasterCandidate {
		id: string;
		name: string;
		name_bn?: string;
		short_name?: string;
		description?: string;
		unit?: string;
		image_url?: string;
		default_price?: number;
		similarity: number;
	}

	interface LocalMatchRes {
		exact_match?: MasterCandidate;
		top_suggestion?: MasterCandidate;
		is_likely_typo: boolean;
		candidates: MasterCandidate[];
		suggested_short_name: string;
		cached: boolean;
		cache_source?: string;
		ai_mode: string;
	}

	interface AIVerifyRes {
		canonical_name: string;
		canonical_name_bn?: string;
		suggested_short_name: string;
		is_typo: boolean;
		confidence: number;
		master_product_id?: string | null;
		source: string;
		cached: boolean;
		tokens_used: number;
	}

	export interface SpellingApplyPayload {
		name: string;
		nameBn?: string;
		shortName?: string;
		masterProductId?: string | null;
		canonicalMasterName: string;
		description?: string;
		unit?: string;
		imageUrl?: string;
	}

	interface Props {
		name: string;
		vertical?: string;
		categoryName?: string;
		isStoreForm?: boolean;
		onApplyCanonical: (payload: SpellingApplyPayload) => void;
		onKeepStoreNameLinkMaster?: (payload: {
			masterProductId?: string | null;
			canonicalMasterName: string;
			shortName?: string;
		}) => void;
	}

	let {
		name,
		vertical = '',
		categoryName = '',
		isStoreForm = true,
		onApplyCanonical,
		onKeepStoreNameLinkMaster
	}: Props = $props();

	let checkingAI = $state(false);
	let localMatch = $state<LocalMatchRes | null>(null);
	let aiResult = $state<AIVerifyRes | null>(null);
	let dismissedFor = $state('');
	let linkedMasterName = $state('');
	let debounceTimer: ReturnType<typeof setTimeout> | null = null;
	let lastQueried = '';

	const trimmedName = $derived((name || '').trim());

	async function runLocalMatch(q: string) {
		if (q.length < 3) {
			localMatch = null;
			return;
		}
		if (q === lastQueried) return;
		lastQueried = q;
		try {
			const params = new URLSearchParams({ q });
			if (vertical) params.set('vertical', vertical);
			const res = await api.get<LocalMatchRes>(`/catalog/spelling/local-match?${params.toString()}`);
			if (res.success && res.data && trimmedName === q) {
				localMatch = res.data;
			}
		} catch {
			// non-blocking
		}
	}

	$effect(() => {
		const q = trimmedName;
		aiResult = null;
		if (q !== dismissedFor) dismissedFor = '';
		if (debounceTimer) clearTimeout(debounceTimer);
		if (q.length < 3) {
			localMatch = null;
			lastQueried = '';
			return;
		}
		debounceTimer = setTimeout(() => {
			void runLocalMatch(q);
		}, 350);
	});

	onDestroy(() => {
		if (debounceTimer) clearTimeout(debounceTimer);
	});

	async function handleAIVerify() {
		if (trimmedName.length < 2) {
			toast.info('Type a product name first');
			return;
		}
		checkingAI = true;
		try {
			const res = await api.post<AIVerifyRes>('/catalog/spelling/ai-verify', {
				name: trimmedName,
				vertical,
				category_name: categoryName
			});
			if (res.success && res.data) {
				aiResult = res.data;
				dismissedFor = '';
				if (!res.data.is_typo) {
					linkedMasterName = res.data.canonical_name;
					toast.success(
						res.data.cached
							? `Spelling verified: "${res.data.canonical_name}" (Cached · 0 tokens)`
							: `Spelling verified: "${res.data.canonical_name}"`
					);
				}
			} else {
				toast.error(res.error || 'Could not check spelling');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Spelling check failed');
		} finally {
			checkingAI = false;
		}
	}

	const suggestion = $derived.by(() => {
		if (dismissedFor === trimmedName) return null;
		if (aiResult && aiResult.is_typo && aiResult.canonical_name.toLowerCase() !== trimmedName.toLowerCase()) {
			return {
				canonicalName: aiResult.canonical_name,
				nameBn: aiResult.canonical_name_bn,
				shortName: aiResult.suggested_short_name,
				masterId: aiResult.master_product_id ?? null,
				cached: aiResult.cached,
				source: aiResult.source
			};
		}
		if (localMatch?.is_likely_typo && localMatch.top_suggestion) {
			const top = localMatch.top_suggestion;
			return {
				canonicalName: top.name,
				nameBn: top.name_bn,
				shortName: top.short_name || localMatch.suggested_short_name,
				masterId: top.id || null,
				cached: true,
				source: localMatch.cache_source || 'master_trgm',
				description: top.description,
				unit: top.unit,
				imageUrl: top.image_url
			};
		}
		return null;
	});

	const exactMaster = $derived(localMatch?.exact_match ?? null);

	function applyCanonical() {
		if (!suggestion) return;
		linkedMasterName = suggestion.canonicalName;
		onApplyCanonical({
			name: suggestion.canonicalName,
			nameBn: suggestion.nameBn,
			shortName: suggestion.shortName,
			masterProductId: suggestion.masterId,
			canonicalMasterName: suggestion.canonicalName,
			description: suggestion.description,
			unit: suggestion.unit,
			imageUrl: suggestion.imageUrl
		});
		aiResult = null;
		localMatch = null;
	}

	function keepCustomStoreName() {
		if (!suggestion) return;
		linkedMasterName = suggestion.canonicalName;
		dismissedFor = trimmedName;
		onKeepStoreNameLinkMaster?.({
			masterProductId: suggestion.masterId,
			canonicalMasterName: suggestion.canonicalName,
			shortName: suggestion.shortName
		});
		toast.success(`Kept "${trimmedName}" for store · linked Master "${suggestion.canonicalName}"`);
	}
</script>

<div class="mt-1.5 space-y-2">
	<!-- Action Row: On-Demand Check Spelling Button + Master Linked Status -->
	<div class="flex flex-wrap items-center gap-2">
		<button
			type="button"
			disabled={checkingAI || trimmedName.length < 2}
			onclick={handleAIVerify}
			class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg border border-indigo-200 dark:border-indigo-500/40 bg-indigo-50/80 hover:bg-indigo-100/80 dark:bg-indigo-950/60 dark:hover:bg-indigo-900/60 text-indigo-700 dark:text-indigo-300 text-[11px] font-bold transition-colors disabled:opacity-45 cursor-pointer"
		>
			{#if checkingAI}
				<Loader2 class="w-3 h-3 animate-spin" />
				<span>Checking...</span>
			{:else}
				<Sparkles class="w-3 h-3" />
				<span>Check Spelling</span>
			{/if}
		</button>

		{#if exactMaster}
			<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-700/60 text-emerald-700 dark:text-emerald-300 text-[11px] font-semibold">
				<CheckCircle2 class="w-3 h-3" /> Master SKU Matched · 0 tokens
			</span>
			{#if exactMaster.description || exactMaster.image_url}
				<button
					type="button"
					onclick={() =>
						onApplyCanonical({
							name: exactMaster.name,
							nameBn: exactMaster.name_bn,
							shortName: exactMaster.short_name,
							masterProductId: exactMaster.id,
							canonicalMasterName: exactMaster.name,
							description: exactMaster.description,
							unit: exactMaster.unit,
							imageUrl: exactMaster.image_url
						})}
					class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:border-emerald-400 text-[11px] font-semibold text-slate-700 dark:text-slate-200 cursor-pointer"
				>
					<Wand2 class="w-3 h-3 text-emerald-600" /> Prefill Master Info
				</button>
			{/if}
		{:else if linkedMasterName}
			<span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/60 border border-emerald-200 dark:border-emerald-700/60 text-emerald-700 dark:text-emerald-300 text-[11px] font-semibold">
				<CheckCircle2 class="w-3 h-3" /> Master Linked: {linkedMasterName}
			</span>
		{/if}
	</div>

	<!-- Inline Typo / Canonical Suggestion Banner (Zero Popup Modals) -->
	{#if suggestion}
		<div class="rounded-xl border border-amber-300/90 dark:border-amber-500/40 bg-amber-50/85 dark:bg-amber-950/40 p-2.5 flex flex-wrap items-center justify-between gap-2">
			<div class="text-xs text-amber-950 dark:text-amber-100">
				<span class="font-semibold">Did you mean</span>
				<strong class="mx-1 text-emerald-700 dark:text-emerald-300">"{suggestion.canonicalName}"</strong>
				{#if suggestion.shortName}
					<span class="text-[10px] font-bold px-1.5 py-0.5 rounded bg-white/80 dark:bg-slate-900 border border-amber-200 dark:border-amber-700 text-slate-700 dark:text-slate-200">
						Code: {suggestion.shortName}
					</span>
				{/if}
				{#if suggestion.cached}
					<span class="ml-1.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-400">Cached · 0 tokens</span>
				{/if}
			</div>

			<div class="flex flex-wrap items-center gap-1.5">
				<button
					type="button"
					onclick={applyCanonical}
					class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold shadow-2xs cursor-pointer"
				>
					<Check class="w-3 h-3" /> Use "{suggestion.canonicalName}"
				</button>
				{#if isStoreForm && onKeepStoreNameLinkMaster}
					<button
						type="button"
						onclick={keepCustomStoreName}
						class="px-2.5 py-1 rounded-lg border border-amber-300 dark:border-amber-600 bg-white dark:bg-slate-900 hover:bg-amber-100/70 dark:hover:bg-amber-900/40 text-amber-900 dark:text-amber-200 text-[11px] font-semibold cursor-pointer"
					>
						Keep "{trimmedName}" & Link Master
					</button>
				{/if}
			</div>
		</div>
	{/if}
</div>
