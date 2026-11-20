<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import { INSTRUCTION_TAGS } from '../_lib/constants';
	import { defaultInstruction } from '../_lib/helpers';
	import { inputCls, labelCls } from '../_lib/styles';
	import type { Draft } from '../_lib/types';

	let { draft = $bindable() }: { draft: Draft } = $props();

	function insertTag(tag: string) {
		draft.instruction = `${draft.instruction} ${tag}`.trim();
	}
</script>

<div class="space-y-5">
	<div>
		<label for="account-num-input" class={labelCls}>{t('paymentMethods.accountNumber')}</label>
		<input id="account-num-input" type="text" bind:value={draft.account_number} placeholder="01XXXXXXXXX" class={inputCls} />
	</div>

	<div>
		<div class="flex items-center justify-between mb-1">
			<label for="payment-instruction-box" class="block text-xs font-medium text-slate-600 dark:text-slate-400">
				{t('paymentMethods.paymentInstruction')}
			</label>
			<button
				type="button"
				onclick={() => (draft.instruction = defaultInstruction(draft.provider))}
				class="text-[11px] text-[#7C3AED] hover:underline cursor-pointer"
			>
				{t('pm_reset_template')}
			</button>
		</div>
		<div class="border border-slate-200 dark:border-slate-700 rounded-xl overflow-hidden focus-within:border-[#7C3AED] focus-within:ring-2 focus-within:ring-[#7C3AED]/20 transition-all">
			<div class="flex items-center gap-1 p-2 bg-slate-50 dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 flex-wrap">
				<span class="text-[10px] text-slate-400 mr-1">{t('pm_insert_tag')}:</span>
				{#each INSTRUCTION_TAGS as tag (tag)}
					<button
						type="button"
						onclick={() => insertTag(tag)}
						class="text-[10px] bg-white dark:bg-slate-700 border border-slate-200 dark:border-slate-600 px-1.5 py-0.5 rounded hover:bg-purple-50 text-purple-700 dark:text-purple-300 cursor-pointer"
					>
						{tag}
					</button>
				{/each}
			</div>
			<textarea
				id="payment-instruction-box"
				rows="8"
				bind:value={draft.instruction}
				placeholder={t('pm_instruction_ph')}
				class="w-full p-4 bg-white dark:bg-slate-900 text-slate-800 dark:text-slate-100 text-sm leading-relaxed focus:outline-hidden resize-y"
			></textarea>
		</div>
	</div>
</div>
