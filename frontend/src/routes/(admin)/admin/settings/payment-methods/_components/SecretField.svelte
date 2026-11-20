<script lang="ts">
	import { Eye, EyeOff } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { inputCls, labelCls } from '../_lib/styles';

	let {
		id,
		label,
		isSet,
		last4 = '',
		value = $bindable(''),
		multiline = false,
		placeholder = '',
		required = false
	}: {
		id: string;
		label: string;
		isSet: boolean;
		last4?: string;
		value: string;
		multiline?: boolean;
		placeholder?: string;
		required?: boolean;
	} = $props();

	let editing = $state(false);
	let reveal = $state(false);
	const showInput = $derived(!isSet || editing);

	function stopEditing() {
		editing = false;
		reveal = false;
		value = '';
	}
</script>

<div>
	<label for={id} class={labelCls}>{label}{required ? ' *' : ''}</label>
	{#if !showInput}
		<div class="flex items-center justify-between gap-2 px-3.5 py-2.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800/60">
			<span class="text-sm font-mono text-slate-700 dark:text-slate-200 truncate">
				••••••••{last4 ? last4 : ''}
				<span class="ml-2 text-[11px] font-sans font-semibold text-emerald-600 dark:text-emerald-400">{t('pm_secret_set')}</span>
			</span>
			<button
				type="button"
				onclick={() => (editing = true)}
				class="text-xs font-semibold text-[#7C3AED] hover:underline cursor-pointer shrink-0"
			>
				{t('pm_secret_change')}
			</button>
		</div>
	{:else}
		<div class="relative">
			{#if multiline}
				<textarea
					{id}
					rows="3"
					bind:value
					{placeholder}
					autocomplete="off"
					class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs font-mono"
				></textarea>
			{:else}
				<input
					{id}
					type={reveal ? 'text' : 'password'}
					bind:value
					{placeholder}
					autocomplete="new-password"
					class="{inputCls} pr-10"
				/>
				<button
					type="button"
					onclick={() => (reveal = !reveal)}
					aria-label={reveal ? t('pm_hide') : t('pm_show')}
					class="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 cursor-pointer"
				>
					{#if reveal}<EyeOff class="w-4 h-4" />{:else}<Eye class="w-4 h-4" />{/if}
				</button>
			{/if}
		</div>
		<div class="flex items-center justify-between mt-1">
			<p class="text-[11px] text-slate-500">
				{isSet ? t('pm_secret_new') : t('pm_secret_not_set')} · {t('pm_secret_hint')}
			</p>
			{#if isSet}
				<button type="button" onclick={stopEditing} class="text-[11px] font-semibold text-slate-500 hover:underline cursor-pointer">
					{t('pm_secret_cancel')}
				</button>
			{/if}
		</div>
	{/if}
</div>
