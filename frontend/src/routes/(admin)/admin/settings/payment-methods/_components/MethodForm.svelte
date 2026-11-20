<script lang="ts">
	import { Check, Loader2 } from 'lucide-svelte';
	import { t, i18n } from '$lib/i18n/index.svelte.js';
	import { PAYMENT_TYPE_OPTIONS, PROVIDER_OPTIONS } from '../_lib/constants';
	import { providerLabel } from '../_lib/helpers';
	import { btnOutline, btnPrimary } from '../_lib/styles';
	import type { PaymentSettings } from '../_lib/state.svelte';
	import type { Mode } from '../_lib/types';
	import CredentialsSection from './CredentialsSection.svelte';
	import Dropdown from './Dropdown.svelte';
	import ManualPaymentSection from './ManualPaymentSection.svelte';
	import ModeSection from './ModeSection.svelte';
	import RulesSection from './RulesSection.svelte';
	import TestConnection from './TestConnection.svelte';
	import WebhookPanel from './WebhookPanel.svelte';

	let {
		ps,
		onsave,
		onrequestmode,
		onrequestdisable
	}: {
		ps: PaymentSettings;
		onsave: () => void;
		onrequestmode: (to: Mode) => void;
		onrequestdisable: () => void;
	} = $props();

	const providerOptions = $derived(
		PROVIDER_OPTIONS.map((p) => ({ id: p.name, label: i18n.isBangla ? p.bnName : p.name, icon: p.icon }))
	);
	const typeOptions = $derived(PAYMENT_TYPE_OPTIONS.map((o) => ({ id: o.id, label: t(o.key) })));
	const title = $derived(
		ps.isNew ? t('pm_new_title') : t('pm_edit_title', { name: providerLabel(ps.draft.provider) })
	);

	function toggleEnabled() {
		if (ps.draft.enabled) onrequestdisable();
		else ps.draft.enabled = true;
	}
</script>

<div class="bg-white dark:bg-slate-900 rounded-2xl border border-slate-200 dark:border-slate-800 p-6 md:p-8 shadow-xs max-w-4xl space-y-6">
	<div class="flex items-center justify-between gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
		<div>
			<h2 class="text-base font-semibold text-slate-900 dark:text-white flex items-center gap-2">
				<span class="w-2.5 h-2.5 rounded-full {ps.isNew ? 'bg-[#7C3AED]' : 'bg-[#00EB79]'}"></span>
				<span>{title}</span>
			</h2>
			<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{t('pm_form_subtitle')}</p>
		</div>
		<div class="flex items-center gap-3">
			<span class="text-xs font-medium text-slate-600 dark:text-slate-300">{t('pm_active')}:</span>
			<button
				type="button"
				role="switch"
				aria-checked={ps.draft.enabled}
				aria-label={t('pm_active')}
				onclick={toggleEnabled}
				class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors {ps.draft.enabled ? 'bg-[#00EB79]' : 'bg-slate-200 dark:bg-slate-700'}"
			>
				<span class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-xs transition {ps.draft.enabled ? 'translate-x-5' : 'translate-x-0'}"></span>
			</button>
		</div>
	</div>

	{#if ps.isNew}
		<Dropdown id="select-provider-btn" label={`${t('common.selectProvider')} *`} value={ps.draft.provider} options={providerOptions} onchange={(id) => ps.setProvider(id)} />
	{:else}
		<div>
			<span class="block text-xs font-medium text-slate-600 dark:text-slate-400 mb-1">{t('common.selectProvider')}</span>
			<div class="px-4 py-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/50 text-sm font-medium text-slate-800 dark:text-slate-100">
				{providerLabel(ps.draft.provider)}
				<span class="ml-2 text-[11px] font-normal text-slate-500">{t('pm_provider_locked')}</span>
			</div>
		</div>
	{/if}

	<Dropdown id="select-type-btn" label={t('paymentMethods.selectPaymentType')} value={ps.draft.payment_type} options={typeOptions} onchange={(id) => (ps.draft.payment_type = id)} />

	{#if ps.isApi}
		<ModeSection mode={ps.draft.mode} savedMode={ps.base.mode} checklist={ps.checklist} onrequest={onrequestmode} />
		<CredentialsSection bind:draft={ps.draft} item={ps.isNew ? null : ps.selected} gateway={ps.gateway} />
		{#if !ps.isNew && ps.gateway}
			<TestConnection
				result={ps.test}
				testing={ps.testing}
				blockedBySave={ps.credentialsChanged}
				disabled={ps.selected?.virtual === true}
				ontest={() => ps.runTest()}
			/>
			<WebhookPanel info={ps.webhook} loading={ps.webhookLoading} error={ps.webhookError} />
		{/if}
	{:else}
		<ManualPaymentSection bind:draft={ps.draft} />
	{/if}

	<RulesSection bind:draft={ps.draft} gateway={ps.gateway} />

	<div class="pt-2 flex items-center justify-between gap-4 border-t border-slate-100 dark:border-slate-800">
		<div>
			<p class="text-sm font-medium text-slate-800 dark:text-slate-200">{t('paymentMethods.defaultOptionLabel')}</p>
			<p class="text-xs text-slate-500 dark:text-slate-400">{t('pm_default_hint')}</p>
		</div>
		<button
			type="button"
			role="switch"
			aria-checked={ps.draft.is_default}
			aria-label={t('paymentMethods.defaultOptionLabel')}
			onclick={() => (ps.draft.is_default = !ps.draft.is_default)}
			class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors {ps.draft.is_default ? 'bg-[#7C3AED]' : 'bg-slate-200 dark:bg-slate-700'}"
		>
			<span class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-xs transition {ps.draft.is_default ? 'translate-x-5' : 'translate-x-0'}"></span>
		</button>
	</div>

	<div class="pt-4 flex items-center gap-3 flex-wrap">
		<button id="save-changes-btn" type="button" class={btnPrimary} disabled={ps.saving || !ps.canSave} onclick={onsave}>
			{#if ps.saving}
				<Loader2 class="w-4 h-4 animate-spin" /><span>{t('pm_saving')}</span>
			{:else}
				<Check class="w-4 h-4 stroke-[3]" /><span>{t('common.saveChanges')}</span>
			{/if}
		</button>
		{#if ps.dirty && !ps.isNew}
			<button type="button" class={btnOutline} disabled={ps.saving} onclick={() => ps.resetDraft()}>{t('pm_discard')}</button>
			<span class="text-xs font-semibold text-[#7C3AED]">{t('pm_unsaved')}</span>
		{:else if !ps.dirty && !ps.isNew}
			<span class="text-xs text-slate-500">{t('pm_no_changes')}</span>
		{/if}
	</div>
</div>
