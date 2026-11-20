<script lang="ts">
	import { CheckCircle2, Loader2, PlugZap, XCircle } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { pickLocale } from '../_lib/helpers';
	import { btnOutline } from '../_lib/styles';
	import type { TestResult } from '../_lib/types';

	let {
		result,
		testing,
		blockedBySave,
		disabled = false,
		ontest
	}: {
		result: TestResult | null;
		testing: boolean;
		blockedBySave: boolean;
		disabled?: boolean;
		ontest: () => void;
	} = $props();
</script>

<div class="flex flex-col sm:flex-row sm:items-center gap-3">
	<button type="button" class={btnOutline} disabled={testing || disabled || blockedBySave} onclick={ontest}>
		{#if testing}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<PlugZap class="w-3.5 h-3.5" />{/if}
		<span>{testing ? t('pm_testing') : t('pm_test')}</span>
	</button>
	{#if blockedBySave}
		<p class="text-[11px] text-amber-600 dark:text-amber-400">{t('pm_test_save_first')}</p>
	{:else if result}
		<p class="text-xs flex items-center gap-1.5 {result.ok ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}" role="status">
			{#if result.ok}<CheckCircle2 class="w-4 h-4" />{:else}<XCircle class="w-4 h-4" />{/if}
			<span>
				{result.ok ? t('pm_test_ok', { ms: Math.round(result.latency_ms ?? 0) }) : t('pm_test_fail')}
				{#if result.message}· {pickLocale(result.message)}{/if}
			</span>
		</p>
	{/if}
</div>
