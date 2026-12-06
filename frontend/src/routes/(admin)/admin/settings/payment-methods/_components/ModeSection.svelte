<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { Check, Circle } from 'lucide-svelte';
	import type { ChecklistItem, Mode } from '../_lib/types';
	import ModeBadge from './ModeBadge.svelte';

	let {
		mode,
		savedMode,
		checklist,
		onrequest
	}: {
		mode: Mode;
		savedMode: Mode;
		checklist: ChecklistItem[];
		onrequest: (to: Mode) => void;
	} = $props();

	const live = $derived(mode === 'live');
</script>

<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4 rounded-xl border {live
	? 'border-rose-300 bg-rose-50/60 dark:bg-rose-950/20 dark:border-rose-900'
	: 'border-amber-200 bg-amber-50/60 dark:bg-amber-950/20 dark:border-amber-900'}">
	<div class="flex items-center gap-3">
		<ModeBadge {mode} large />
		<div>
			<div class="text-sm font-semibold text-slate-900 dark:text-white">{t('pm_mode')}</div>
			<p class="text-xs text-slate-600 dark:text-slate-400">{live ? t('pm_mode_hint_live') : t('pm_mode_hint_sandbox')}</p>
			{#if mode !== savedMode}
				<p class="text-[11px] font-semibold text-[#7C3AED] mt-0.5">{t('pm_unsaved')}</p>
			{/if}
		</div>
	</div>
	<div class="flex items-center gap-3">
		<ul class="hidden md:flex items-center gap-2 text-[11px]">
			{#each checklist as c (c.key)}
				<li class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border {c.ok
					? 'border-emerald-300 text-emerald-700 dark:text-emerald-300'
					: 'border-slate-300 text-slate-500'}">
					{#if c.ok}<Check class="w-3 h-3 shrink-0" />{:else}<Circle class="w-2.5 h-2.5 shrink-0" />{/if}
					<span>{t(`pm_check_${c.key}`)}</span>
				</li>
			{/each}
		</ul>
		<button
			type="button"
			role="switch"
			aria-checked={live}
			aria-label={t('pm_mode')}
			onclick={() => onrequest(live ? 'sandbox' : 'live')}
			class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors {live ? 'bg-rose-600' : 'bg-amber-500'}"
		>
			<span class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-xs transition {live ? 'translate-x-5' : 'translate-x-0'}"></span>
		</button>
	</div>
</div>
