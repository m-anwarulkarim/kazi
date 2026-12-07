<script lang="ts">
	import { dispatchAccess, dispatchBase } from '../_lib/access.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Check, Play, XCircle, Loader2, PanelRight } from 'lucide-svelte';
	import { entityRef, isTerminal, nextActions } from '../_lib/helpers';
	import type { DispatchActions } from '../_lib/actions.svelte';
	import type { DispatchItem, EntityType } from '../_lib/types';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let { kind, item, actions, compact = false }: { kind: EntityType; item: DispatchItem; actions: DispatchActions; compact?: boolean } = $props();

	let busyKind = $derived(actions.busy[item.id]);
	let busy = $derived(Boolean(busyKind));
	let steps = $derived(dispatchAccess.write ? nextActions(kind, item) : []);
	let ref = $derived(entityRef(kind, item));

	const TONE = {
		emerald: 'border-emerald-300 bg-emerald-50 hover:bg-emerald-100 text-emerald-800 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300',
		indigo: 'border-indigo-300 bg-indigo-50 hover:bg-indigo-100 text-indigo-800 dark:border-indigo-800 dark:bg-indigo-950/60 dark:text-indigo-300',
		sky: 'border-sky-300 bg-sky-50 hover:bg-sky-100 text-sky-800 dark:border-sky-800 dark:bg-sky-950/60 dark:text-sky-300'
	};
	const btn = $derived(compact ? 'h-7 px-2 rounded-lg text-[10px]' : 'h-9 px-3 rounded-xl text-xs');
	const icon = $derived(compact ? 'w-3 h-3' : 'w-3.5 h-3.5');
</script>

<div class="flex items-center gap-1.5 flex-wrap">
	{#if actions.focusedId !== item.id}
		<Button
			size="sm"
			variant="outline"
			href="{dispatchBase()}/{kind}/{item.id}"
			class="{btn} font-bold cursor-pointer"
			aria-label={isBn ? `${ref} — বিস্তারিত` : `${ref} — details`}
		>
			<PanelRight class={icon} />
			<span class="ml-1">{isBn ? 'বিস্তারিত' : 'Details'}</span>
		</Button>
	{/if}
	{#if !isTerminal(kind, item)}
		{#each steps as step (step.status)}
			<Button
				size="sm"
				variant="outline"
				onclick={() => actions.setStatus(kind, item, step.status)}
				disabled={busy}
				class="{btn} font-bold cursor-pointer {TONE[step.tone]}"
				aria-label="{ref} — {step.label}"
			>
				{#if busyKind === `status:${step.status}`}<Loader2 class="{icon} animate-spin" />{:else if step.tone === 'indigo'}<Play class={icon} />{:else}<Check class={icon} />{/if}
				<span class="ml-1">{step.label}</span>
			</Button>
		{/each}
		{#if dispatchAccess.admin}
		<Button
			size="sm"
			variant="outline"
			onclick={() => actions.requestCancel(kind, item)}
			disabled={busy}
			class="{btn} border-rose-200 text-rose-600 hover:bg-rose-50 dark:border-rose-900 dark:text-rose-400 dark:hover:bg-rose-950/60 font-bold cursor-pointer"
			aria-label={isBn ? `${ref} — বাতিল করুন` : `${ref} — cancel`}
			title={t('cancel')}
		>
			<XCircle class={icon} />
			<span class="ml-1">{t('cancel')}</span>
		</Button>
		{/if}
	{/if}
</div>
