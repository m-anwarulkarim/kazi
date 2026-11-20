<script lang="ts">
	import { Check, Copy, Webhook } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { formatWhen } from '../_lib/helpers';
	import type { WebhookInfo } from '../_lib/types';

	let {
		info,
		loading,
		error
	}: { info: WebhookInfo | null; loading: boolean; error: string } = $props();

	let copied = $state(false);

	async function copy() {
		if (!info?.callback_url) return;
		try {
			await navigator.clipboard.writeText(info.callback_url);
			copied = true;
			setTimeout(() => (copied = false), 1800);
		} catch {
			copied = false;
		}
	}
</script>

<div class="rounded-xl border border-slate-200 dark:border-slate-700 p-4 space-y-3">
	<div class="flex items-center gap-2 text-sm font-semibold text-slate-900 dark:text-white">
		<Webhook class="w-4 h-4 text-[#7C3AED]" />
		<span>{t('pm_webhook')}</span>
	</div>

	{#if loading}
		<p class="text-xs text-slate-500">…</p>
	{:else if error || !info}
		<p class="text-xs text-slate-500">{error || t('pm_webhook_unavailable')}</p>
	{:else}
		<div>
			<div class="text-[11px] font-medium text-slate-500 mb-1">{t('pm_callback_url')}</div>
			<div class="flex items-center gap-2">
				<code class="flex-1 min-w-0 truncate px-3 py-2 rounded-lg bg-slate-50 dark:bg-slate-800 text-xs">{info.callback_url ?? '—'}</code>
				<button type="button" onclick={copy} disabled={!info.callback_url}
					class="inline-flex items-center gap-1 px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 text-xs font-medium hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer disabled:opacity-50">
					{#if copied}<Check class="w-3.5 h-3.5 text-emerald-600" />{:else}<Copy class="w-3.5 h-3.5" />{/if}
					<span>{copied ? t('pm_copied') : t('pm_copy')}</span>
				</button>
			</div>
		</div>
		<div class="grid grid-cols-1 sm:grid-cols-2 gap-3 text-xs">
			<div>
				<div class="text-[11px] font-medium text-slate-500">{t('pm_webhook_secret')}</div>
				<div class="font-semibold {info.secret_configured ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}">
					{info.secret_configured ? t('pm_configured') : t('pm_not_configured')}
				</div>
			</div>
			<div>
				<div class="text-[11px] font-medium text-slate-500">{t('pm_last_callback')}</div>
				<div class="font-semibold text-slate-800 dark:text-slate-100">
					{formatWhen(info.last_callback_at)}
					{#if info.last_callback_status}<span class="text-slate-500 font-normal">· {info.last_callback_status}</span>{/if}
				</div>
			</div>
		</div>
	{/if}
</div>
