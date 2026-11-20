<script lang="ts">
	import { Check, Plus, Trash2, ChevronDown } from 'lucide-svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { gatewayForProvider, isApiType, providerLabel } from '../_lib/helpers';
	import type { HealthEntry, PaymentMethodItem } from '../_lib/types';
	import ModeBadge from './ModeBadge.svelte';

	let {
		methods,
		selectedId,
		health,
		busy = false,
		onselect,
		onadd,
		ondelete
	}: {
		methods: PaymentMethodItem[];
		selectedId: string;
		health: Record<string, HealthEntry>;
		busy?: boolean;
		onselect: (id: string) => void;
		onadd: () => void;
		ondelete: (id: string) => void;
	} = $props();

	const rateOf = (m: PaymentMethodItem) => {
		const gw = gatewayForProvider(m.provider);
		const h = gw ? health[gw] : undefined;
		return typeof h?.success_rate_24h === 'number' ? h.success_rate_24h : null;
	};
</script>

<div class="flex items-stretch gap-4 overflow-x-auto pb-4 pt-1">
	{#each methods as item (item.id)}
		{@const isSelected = selectedId === item.id}
		{@const rate = rateOf(item)}
		<div
			role="button"
			tabindex="0"
			aria-pressed={isSelected}
			onclick={() => onselect(item.id)}
			onkeydown={(e) => e.key === 'Enter' && onselect(item.id)}
			class="flex-shrink-0 min-w-[240px] max-w-[290px] p-4 rounded-xl border transition-all cursor-pointer bg-white dark:bg-slate-900 shadow-2xs flex items-center justify-between gap-3 text-left {isSelected
				? 'border-2 border-[#7C3AED] ring-2 ring-[#7C3AED]/20 shadow-sm'
				: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'}"
		>
			<div class="flex items-center gap-3 min-w-0">
				<div
					class="w-7 h-7 rounded-full flex items-center justify-center flex-shrink-0 {item.enabled
						? 'bg-[#00EB79] text-black'
						: 'bg-slate-200 dark:bg-slate-700 text-slate-500'}"
					title={item.enabled ? t('pm_enabled_label') : t('pm_disabled_label')}
				>
					{#if item.enabled}<Check class="w-4 h-4 stroke-[3]" />{:else}<span class="w-2 h-2 rounded-full bg-slate-400"></span>{/if}
				</div>
				<div class="min-w-0">
					<div class="flex items-center gap-1.5">
						<h3 class="text-sm font-bold text-slate-800 dark:text-slate-100 truncate">{providerLabel(item.provider)}</h3>
						{#if isApiType(item.payment_type)}<ModeBadge mode={item.mode} />{/if}
					</div>
					<div class="flex items-center gap-2 mt-0.5 text-xs">
						{#if item.is_default}
							<span class="text-[#7C3AED] dark:text-purple-400 font-medium">{t('paymentMethods.defaultPaymentMethod')}</span>
						{:else}
							<span class="text-[#7C3AED] dark:text-purple-400 font-medium flex items-center gap-0.5">
								{t('common.showSettingForm')}<ChevronDown class="w-3 h-3" />
							</span>
						{/if}
						{#if rate !== null}
							<span class="text-slate-500">· {rate.toFixed(rate % 1 ? 1 : 0)}%</span>
						{/if}
					</div>
				</div>
			</div>
			{#if !item.is_default && !item.virtual && item.provider !== 'KAZI Wallet'}
				<button
					type="button"
					disabled={busy}
					onclick={(e) => {
						e.stopPropagation();
						ondelete(item.id);
					}}
					title={t('pm_delete')}
					aria-label={t('pm_delete')}
					class="p-1.5 rounded-lg text-rose-500 hover:text-rose-700 hover:bg-rose-50 dark:hover:bg-rose-950/40 transition-colors cursor-pointer disabled:opacity-50"
				>
					<Trash2 class="w-4 h-4" />
				</button>
			{/if}
		</div>
	{/each}

	<button
		type="button"
		onclick={onadd}
		class="flex-shrink-0 min-w-[240px] p-4 rounded-xl border-2 border-dashed transition-all cursor-pointer flex items-center justify-center gap-2 text-center select-none {selectedId ===
		'new'
			? 'border-[#7C3AED] bg-purple-50/40 dark:bg-purple-950/20 text-[#7C3AED]'
			: 'border-slate-300 dark:border-slate-700 hover:border-[#7C3AED] bg-slate-50/50 dark:bg-slate-900/50 text-slate-600 dark:text-slate-400 hover:text-[#7C3AED]'}"
	>
		<Plus class="w-5 h-5 stroke-[2.5]" />
		<span class="text-sm font-medium">{t('paymentMethods.addNewPaymentMethod')}</span>
	</button>
</div>
