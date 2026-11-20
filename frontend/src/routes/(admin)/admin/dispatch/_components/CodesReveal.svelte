<script lang="ts">
	import { onDestroy } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { KeyRound, Eye, EyeOff, Copy, Loader2 } from 'lucide-svelte';
	import { dispatchApi } from '../_lib/http';
	import { extractErrorMessage } from '../_lib/helpers';
	import type { EntityType, RevealedCodes } from '../_lib/types';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let { entityType, entityId, hasCodes = true, compact = false }: { entityType: EntityType; entityId: string; hasCodes?: boolean; compact?: boolean } = $props();

	const HIDE_AFTER_S = 30;
	let codes = $state<RevealedCodes | null>(null);
	let loading = $state(false);
	let remaining = $state(0);
	let timer: ReturnType<typeof setInterval> | null = null;

	const LABELS: { key: keyof RevealedCodes; en: string; bn: string }[] = [
		{ key: 'handover_pin', en: 'Handover PIN', bn: 'হ্যান্ডওভার পিন' },
		{ key: 'delivery_otp', en: 'Delivery OTP', bn: 'ডেলিভারি OTP' },
		{ key: 'start_pin', en: 'Start PIN', bn: 'স্টার্ট পিন' },
		{ key: 'pickup_pin', en: 'Pickup PIN', bn: 'পিকআপ পিন' }
	];

	function hide() {
		codes = null;
		if (timer) clearInterval(timer);
		timer = null;
	}

	async function reveal() {
		if (loading) return;
		loading = true;
		try {
			const res = await dispatchApi.post<RevealedCodes>('/admin/dispatch/reveal-codes', { entity_type: entityType, entity_id: entityId });
			codes = res.data ?? {};
			remaining = HIDE_AFTER_S;
			if (timer) clearInterval(timer);
			timer = setInterval(() => {
				remaining -= 1;
				if (remaining <= 0) hide();
			}, 1000);
		} catch (err) {
			toast.error(extractErrorMessage(err, isBn ? 'কোড দেখানো যায়নি' : 'Could not load codes'));
		} finally {
			loading = false;
		}
	}

	async function copy(value: string, label: string) {
		try {
			await navigator.clipboard.writeText(value);
			toast.success(isBn ? `${label} কপি হয়েছে` : `${label} copied`);
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Copy failed');
		}
	}

	onDestroy(hide);
</script>

{#if hasCodes}
	<div class="inline-flex items-center gap-1.5 flex-wrap">
		{#if codes}
			{#each LABELS as l (l.key)}
				{#if codes[l.key]}
					<span class="inline-flex items-center gap-1 pl-2 pr-1 py-0.5 rounded-lg bg-amber-50 dark:bg-amber-950/60 text-amber-900 dark:text-amber-200 text-[10px] font-bold">
						{isBn ? l.bn : l.en}: <span class="font-mono tracking-wider">{codes[l.key]}</span>
						<button
							type="button"
							onclick={() => copy(String(codes?.[l.key] ?? ''), isBn ? l.bn : l.en)}
							class="p-0.5 rounded hover:bg-amber-200/60 dark:hover:bg-amber-900 cursor-pointer"
							aria-label={isBn ? `${l.bn} কপি করুন` : `Copy ${l.en}`}
							title={isBn ? 'কপি' : 'Copy'}
						>
							<Copy class="w-3 h-3" />
						</button>
					</span>
				{/if}
			{/each}
			{#if !LABELS.some((l) => codes?.[l.key])}
				<span class="text-[10px] text-slate-500">{isBn ? 'কোনো কোড নেই' : 'No codes'}</span>
			{/if}
			<button
				type="button"
				onclick={hide}
				class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg border border-slate-200 dark:border-slate-700 text-[10px] font-bold text-slate-600 dark:text-slate-300 cursor-pointer"
				aria-label={isBn ? 'কোড লুকান' : 'Hide codes'}
			>
				<EyeOff class="w-3 h-3" />
				{isBn ? 'লুকান' : 'Hide'} ({remaining}s)
			</button>
		{:else}
			<button
				type="button"
				onclick={reveal}
				disabled={loading}
				class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg border border-amber-300 dark:border-amber-800 bg-amber-50 dark:bg-amber-950/50 text-amber-800 dark:text-amber-300 text-[10px] font-bold cursor-pointer disabled:opacity-60"
				title={isBn ? 'PIN/OTP দেখুন (অডিট লগ হবে)' : 'Show PIN/OTP (audit logged)'}
			>
				{#if loading}<Loader2 class="w-3 h-3 animate-spin" />{:else if compact}<KeyRound class="w-3 h-3" />{:else}<Eye class="w-3 h-3" />{/if}
				{isBn ? 'কোড দেখুন' : 'Show codes'}
			</button>
		{/if}
	</div>
{/if}
