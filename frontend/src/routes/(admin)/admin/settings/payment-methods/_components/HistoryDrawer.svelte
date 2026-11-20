<script lang="ts">
	import { X } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { formatWhen, providerLabel } from '../_lib/helpers';
	import { SECRET_FIELDS, type HistoryEntry } from '../_lib/types';

	let {
		open,
		items,
		loading,
		error,
		onclose
	}: {
		open: boolean;
		items: HistoryEntry[];
		loading: boolean;
		error: string;
		onclose: () => void;
	} = $props();

	// Secret values must never be rendered, even if the server logged them.
	const isSecret = (field: string) => (SECRET_FIELDS as readonly string[]).includes(field) || /secret|password|key|token/i.test(field);
	const show = (field: string, v: unknown) => {
		if (isSecret(field)) return '••••';
		if (v === null || v === undefined || v === '') return '—';
		return typeof v === 'object' ? JSON.stringify(v) : String(v);
	};
</script>

<svelte:window onkeydown={(e) => open && e.key === 'Escape' && onclose()} />

{#if open}
	<div class="fixed inset-0 z-40 flex justify-end">
		<div class="absolute inset-0 bg-slate-950/50" role="presentation" onclick={onclose}></div>
		<div
			role="dialog"
			aria-modal="true"
			aria-label={t('pm_history')}
			class="relative w-full max-w-md h-full bg-white dark:bg-slate-900 border-l border-slate-200 dark:border-slate-800 shadow-xl overflow-y-auto"
		>
			<div class="sticky top-0 flex items-center justify-between px-5 py-4 bg-white dark:bg-slate-900 border-b border-slate-100 dark:border-slate-800">
				<h2 class="text-base font-bold text-slate-900 dark:text-white">{t('pm_history')}</h2>
				<button type="button" onclick={onclose} aria-label={t('pm_close')} class="p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer">
					<X class="w-4 h-4" />
				</button>
			</div>
			<div class="p-5 space-y-4">
				{#if loading}
					<p class="text-sm text-slate-500">…</p>
				{:else if error}
					<p class="text-sm text-slate-500">{error}</p>
				{:else if items.length === 0}
					<p class="text-sm text-slate-500">{t('pm_history_empty')}</p>
				{:else}
					{#each items as h (h.id)}
						<div class="rounded-xl border border-slate-200 dark:border-slate-800 p-3 space-y-2">
							<div class="flex items-center justify-between text-xs">
								<span class="font-semibold text-slate-800 dark:text-slate-100">
									{h.gateway ? providerLabel(h.gateway) : ''} {#if h.admin_name}<span class="font-normal text-slate-500">· {t('pm_hist_by', { name: h.admin_name })}</span>{/if}
								</span>
								<span class="text-slate-500">{formatWhen(h.at)}</span>
							</div>
							<ul class="space-y-1">
								{#each h.changes as c, i (i)}
									<li class="text-xs text-slate-600 dark:text-slate-300">
										<span class="font-medium">{c.field}</span>:
										<span class="text-slate-500">{show(c.field, c.old)}</span> → <span class="font-semibold">{show(c.field, c.new)}</span>
									</li>
								{/each}
							</ul>
						</div>
					{/each}
				{/if}
			</div>
		</div>
	</div>
{/if}
