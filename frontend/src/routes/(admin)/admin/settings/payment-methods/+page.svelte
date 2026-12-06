<script lang="ts">
	import { onMount } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { toast } from 'svelte-sonner';
	import { ArrowLeft, Check, History, Loader2, RefreshCw, X } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { PaymentSettings } from './_lib/state.svelte';
	import { providerLabel } from './_lib/helpers';
	import { btnOutline } from './_lib/styles';
	import type { Mode } from './_lib/types';
	import ConfirmDialog from './_components/ConfirmDialog.svelte';
	import HealthStrip from './_components/HealthStrip.svelte';
	import HistoryDrawer from './_components/HistoryDrawer.svelte';
	import MethodCards from './_components/MethodCards.svelte';
	import MethodForm from './_components/MethodForm.svelte';

	const ps = new PaymentSettings();

	type Dialog =
		| null
		| { kind: 'discard'; run: () => void }
		| { kind: 'leave'; url: URL }
		| { kind: 'disable' }
		| { kind: 'live' }
		| { kind: 'sandbox' }
		| { kind: 'delete'; id: string };

	let dialog = $state<Dialog>(null);
	let historyOpen = $state(false);
	let leaving = false;

	const name = $derived(providerLabel(ps.draft.provider));
	const checklistHints: Record<string, string> = {
		credentials: 'pm_check_credentials_hint',
		test: 'pm_check_test_hint',
		webhook: 'pm_check_webhook_hint'
	};

	beforeNavigate((nav) => {
		if (leaving || nav.willUnload || !ps.dirty || !nav.to) return;
		nav.cancel();
		dialog = { kind: 'leave', url: nav.to.url };
	});

	// Run an action that replaces the form, asking first when there are unsaved edits.
	function guarded(run: () => void) {
		if (ps.dirty) dialog = { kind: 'discard', run };
		else run();
	}

	function confirmDialog() {
		const d = dialog;
		dialog = null;
		if (!d) return;
		if (d.kind === 'discard') d.run();
		else if (d.kind === 'leave') {
			leaving = true;
			void goto(d.url);
		} else if (d.kind === 'disable') ps.draft.enabled = false;
		else if (d.kind === 'live') ps.setMode('live');
		else if (d.kind === 'sandbox') ps.setMode('sandbox');
		else if (d.kind === 'delete') void removeMethod(d.id);
	}

	function requestMode(to: Mode) {
		dialog = { kind: to === 'live' ? 'live' : 'sandbox' };
	}

	function requestDelete(id: string) {
		const item = ps.methods.find((m) => m.id === id);
		if (!item) return;
		if (item.is_default) {
			toast.error(t('pm_delete_default'));
			return;
		}
		dialog = { kind: 'delete', id };
	}

	async function save() {
		const label = name;
		try {
			await ps.save();
			toast.success(t('pm_saved', { name: label }));
		} catch (e) {
			toast.error(e instanceof Error ? e.message : t('pm_save_failed'));
		}
	}

	async function removeMethod(id: string) {
		const label = providerLabel(ps.methods.find((m) => m.id === id)?.provider ?? '');
		try {
			await ps.remove(id);
			toast.success(t('pm_deleted', { name: label }));
		} catch (e) {
			toast.error(e instanceof Error ? e.message : t('pm_save_failed'));
		}
	}

	function openHistory() {
		historyOpen = true;
		void ps.loadHistory();
	}

	const allChecked = $derived(ps.checklist.every((c) => c.ok));

	onMount(() => {
		void ps.load();
	});
</script>

<svelte:head>
	<title>{t('paymentMethods.title')} | KAZI Admin</title>
</svelte:head>

<svelte:window
	onbeforeunload={(e) => {
		if (ps.dirty) {
			e.preventDefault();
			e.returnValue = '';
		}
	}}
/>

<div class="space-y-6 pb-20 max-w-7xl mx-auto px-4 sm:px-6">
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pt-2">
		<div class="flex items-center gap-3">
			<a href="/admin/settings" class={btnOutline.replace('text-xs', 'text-sm')}>
				<ArrowLeft class="w-4 h-4" />
				<span>{t('common.backToSettings')}</span>
			</a>
			<h1 class="text-xl sm:text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
				{t('paymentMethods.title')}
			</h1>
		</div>
		<div class="flex items-center gap-2">
			<button type="button" class={btnOutline} onclick={openHistory}>
				<History class="w-3.5 h-3.5" /><span>{t('pm_history')}</span>
			</button>
			<button
				type="button"
				class={btnOutline}
				disabled={ps.loading || ps.saving}
				onclick={() => guarded(() => void ps.load(ps.selectedId))}
			>
				<RefreshCw class="w-3.5 h-3.5 {ps.loading ? 'animate-spin' : ''}" />
				<span>{t('common.refresh')}</span>
			</button>
		</div>
	</div>

	{#if ps.dirty}
		<div role="status" class="px-4 py-2.5 rounded-xl bg-purple-50 dark:bg-purple-950/30 border border-purple-200 dark:border-purple-900 text-xs font-semibold text-[#7C3AED] dark:text-purple-300">
			{t('pm_unsaved')} — {name}
		</div>
	{/if}

	{#if ps.loading && ps.methods.length === 0}
		<div class="flex flex-col items-center justify-center p-16 space-y-4">
			<Loader2 class="w-8 h-8 text-[#7C3AED] animate-spin" />
			<p class="text-sm text-slate-500">{t('pm_loading')}</p>
		</div>
	{:else if ps.loadError && ps.methods.length === 0}
		<div class="p-10 text-center rounded-2xl border border-rose-200 dark:border-rose-900 bg-rose-50/50 dark:bg-rose-950/20 space-y-3">
			<p class="text-sm font-semibold text-rose-700 dark:text-rose-300">{ps.loadError}</p>
			<button type="button" class={btnOutline} onclick={() => ps.load()}>{t('pm_retry')}</button>
		</div>
	{:else}
		<HealthStrip methods={ps.methods} health={ps.health} state={ps.healthState} />

		<MethodCards
			methods={ps.methods}
			selectedId={ps.selectedId}
			health={ps.health}
			busy={ps.saving}
			onselect={(id) => id !== ps.selectedId && guarded(() => ps.select(id))}
			onadd={() => guarded(() => ps.startNew())}
			ondelete={requestDelete}
		/>

		<MethodForm
			{ps}
			onsave={save}
			onrequestmode={requestMode}
			onrequestdisable={() => (dialog = { kind: 'disable' })}
		/>
	{/if}
</div>

<HistoryDrawer
	open={historyOpen}
	items={ps.history}
	loading={ps.historyLoading}
	error={ps.historyError}
	onclose={() => (historyOpen = false)}
/>

<ConfirmDialog
	open={dialog?.kind === 'discard' || dialog?.kind === 'leave'}
	title={t('pm_unsaved_leave_title')}
	message={t('pm_unsaved_leave_msg')}
	confirmLabel={dialog?.kind === 'leave' ? t('pm_leave') : t('pm_discard')}
	cancelLabel={t('pm_stay')}
	danger
	onconfirm={confirmDialog}
	oncancel={() => (dialog = null)}
/>

<ConfirmDialog
	open={dialog?.kind === 'disable'}
	title={t('pm_disable_title', { name })}
	message={t('pm_disable_msg')}
	confirmLabel={t('pm_disable_confirm')}
	danger
	onconfirm={confirmDialog}
	oncancel={() => (dialog = null)}
/>

<ConfirmDialog
	open={dialog?.kind === 'sandbox'}
	title={t('pm_back_sandbox_title', { name })}
	message={t('pm_back_sandbox_msg')}
	onconfirm={confirmDialog}
	oncancel={() => (dialog = null)}
/>

<ConfirmDialog
	open={dialog?.kind === 'delete'}
	title={t('pm_delete_title', {
		name: providerLabel(ps.methods.find((m) => m.id === (dialog?.kind === 'delete' ? dialog.id : ''))?.provider ?? '')
	})}
	message={t('pm_delete_msg')}
	confirmLabel={t('pm_delete')}
	danger
	busy={ps.saving}
	onconfirm={confirmDialog}
	oncancel={() => (dialog = null)}
/>

<ConfirmDialog
	open={dialog?.kind === 'live'}
	title={t('pm_golive_title', { name })}
	message={t('pm_golive_msg')}
	confirmLabel={t('pm_golive_confirm')}
	requireText="LIVE"
	confirmDisabled={!allChecked}
	danger
	onconfirm={confirmDialog}
	oncancel={() => (dialog = null)}
>
	<ul class="space-y-2 text-sm">
		{#each ps.checklist as c (c.key)}
			<li class="flex items-start gap-2">
				<span class="mt-0.5 shrink-0 {c.ok ? 'text-emerald-600' : 'text-rose-600'}">
					{#if c.ok}<Check class="w-4 h-4" />{:else}<X class="w-4 h-4" />{/if}
				</span>
				<span>
					<span class="font-medium text-slate-800 dark:text-slate-100">{t(`pm_check_${c.key}`)}</span>
					{#if !c.ok}<span class="block text-xs text-slate-500">{t(checklistHints[c.key])}</span>{/if}
				</span>
			</li>
		{/each}
	</ul>
</ConfirmDialog>
