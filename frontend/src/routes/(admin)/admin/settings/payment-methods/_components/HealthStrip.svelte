<script lang="ts">
	import { Activity } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { gatewayForProvider, providerLabel } from '../_lib/helpers';
	import type { HealthEntry, PaymentMethodItem } from '../_lib/types';

	let {
		methods,
		health,
		state
	}: {
		methods: PaymentMethodItem[];
		health: Record<string, HealthEntry>;
		state: 'idle' | 'ok' | 'unavailable';
	} = $props();

	const rows = $derived(
		methods
			.map((m) => ({ m, h: health[gatewayForProvider(m.provider) ?? ''] }))
			.filter((r) => r.h)
	);

	const tone = (rate?: number) =>
		rate === undefined ? 'text-slate-500' : rate >= 95 ? 'text-emerald-600' : rate >= 85 ? 'text-amber-600' : 'text-rose-600';
</script>

<div class="rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 px-4 py-3">
	<div class="flex items-center gap-2 text-xs font-semibold text-slate-600 dark:text-slate-300 mb-2">
		<Activity class="w-3.5 h-3.5 text-[#7C3AED]" />
		<span>{t('pm_health')}</span>
	</div>
	{#if state === 'unavailable'}
		<p class="text-xs text-slate-500">{t('pm_health_unavailable')}</p>
	{:else if rows.length === 0}
		<p class="text-xs text-slate-500">{state === 'idle' ? '…' : t('pm_no_traffic')}</p>
	{:else}
		<div class="flex flex-wrap gap-x-6 gap-y-2">
			{#each rows as { m, h } (m.id)}
				{@const total = (h.success ?? 0) + (h.failed ?? 0)}
				<div class="text-xs">
					<span class="font-semibold text-slate-800 dark:text-slate-100">{providerLabel(m.provider)}</span>
					{#if total === 0}
						<span class="text-slate-500 ml-1">{t('pm_no_traffic')}</span>
					{:else}
						<span class="ml-1 font-bold {tone(h.success_rate_24h)}">{(h.success_rate_24h ?? 0).toFixed(1)}%</span>
						<span class="text-slate-500 ml-1">
							{t('pm_health_line', { ok: h.success ?? 0, fail: h.failed ?? 0, ms: Math.round(h.avg_ms ?? 0) })}
						</span>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>
