<script lang="ts">
	import { t, formatNumber } from '$lib/i18n/index.svelte.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { RefreshCw, Calculator, ChevronDown, ChevronUp } from 'lucide-svelte';
	import { categoryDisplayName, formatPaisa, ruleTypeBadgeClass, ruleTypeLabel } from '../helpers';

	let { targets, simulatorOpen = $bindable(), simAmountBDT = $bindable(), simMerchantId = $bindable(), simZoneId = $bindable(), simCategoryId = $bindable(), simulating, simResult, runSimulation } = $props();
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
	<button
		type="button"
		onclick={() => (simulatorOpen = !simulatorOpen)}
		class="w-full px-5 py-4 flex items-center justify-between text-left hover:bg-slate-50/70 transition-colors cursor-pointer"
	>
		<div class="flex items-center gap-3">
			<div
				class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center shrink-0"
			>
				<Calculator class="w-4 h-4" />
			</div>
			<div>
				<h2 class="text-sm font-extrabold text-slate-900">{t('comm_sim_title')}</h2>
				<p class="text-xs text-slate-500">{t('comm_sim_sub')}</p>
			</div>
		</div>
		{#if simulatorOpen}
			<ChevronUp class="w-4 h-4 text-slate-400" />
		{:else}
			<ChevronDown class="w-4 h-4 text-slate-400" />
		{/if}
	</button>

	{#if simulatorOpen}
		<div class="px-5 pb-5 pt-2 border-t border-slate-100 space-y-4">
			<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3 items-end">
				<div>
					<label for="sim-amount" class="block text-[11px] font-bold text-slate-600 mb-1">
						{t('comm_sim_amount')}
					</label>
					<input
						id="sim-amount"
						type="number"
						min={1}
						step={10}
						bind:value={simAmountBDT}
						class="w-full h-9 px-3 rounded-xl border border-slate-200 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					/>
				</div>

				<div>
					<label for="sim-merchant" class="block text-[11px] font-bold text-slate-600 mb-1">
						{t('comm_type_merchant')}
					</label>
					<select
						id="sim-merchant"
						bind:value={simMerchantId}
						class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					>
						<option value="">— {t('comm_type_all')} —</option>
						{#each targets.merchants as m (m.id)}
							<option value={m.id}>{m.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="sim-zone" class="block text-[11px] font-bold text-slate-600 mb-1">
						{t('comm_type_zone')}
					</label>
					<select
						id="sim-zone"
						bind:value={simZoneId}
						class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					>
						<option value="">— {t('comm_type_all')} —</option>
						{#each targets.zones as z (z.id)}
							<option value={z.id}>{z.name}</option>
						{/each}
					</select>
				</div>

				<div>
					<label for="sim-category" class="block text-[11px] font-bold text-slate-600 mb-1">
						{t('comm_type_category')}
					</label>
					<select
						id="sim-category"
						bind:value={simCategoryId}
						class="w-full h-9 px-2.5 rounded-xl border border-slate-200 bg-white text-xs text-slate-700 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 focus:border-[#5B4DFF]"
					>
						<option value="">— {t('comm_type_all')} —</option>
						{#each targets.categories as c (c.id)}
							<option value={c.id}>{categoryDisplayName(c)}</option>
						{/each}
					</select>
				</div>

				<div>
					<Button
						class="w-full h-9 rounded-xl text-xs font-bold bg-[#5B4DFF] hover:bg-[#493CE6] text-white cursor-pointer"
						onclick={runSimulation}
						disabled={simulating}
					>
						{#if simulating}
							<RefreshCw class="w-3.5 h-3.5 mr-1.5 animate-spin" />
						{:else}
							<Calculator class="w-3.5 h-3.5 mr-1.5" />
						{/if}
						{t('comm_sim_btn')}
					</Button>
				</div>
			</div>

			{#if simResult}
				<div
					class="p-4 rounded-xl bg-gradient-to-r from-[#5B4DFF]/5 via-violet-50/50 to-emerald-50/40 border border-[#5B4DFF]/20 grid grid-cols-2 lg:grid-cols-5 gap-3"
				>
					<div class="col-span-2 lg:col-span-1">
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('comm_sim_matched')}
						</div>
						{#if simResult.matched_rule && !simResult.fallback_used}
							<div class="text-xs font-extrabold text-[#5B4DFF] mt-1 truncate">
								{simResult.matched_rule.name}
							</div>
							<Badge
								class="{ruleTypeBadgeClass(simResult.matched_rule.rule_type)} border text-[10px] mt-1"
							>
								{ruleTypeLabel(simResult.matched_rule.rule_type)}
							</Badge>
						{:else}
							<Badge class="bg-amber-50 text-amber-700 border border-amber-200 text-[10px] mt-1">
								{t('comm_sim_fallback')}
							</Badge>
						{/if}
					</div>

					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('comm_col_pct')}
						</div>
						<div class="text-lg font-black font-mono text-[#5B4DFF] mt-0.5">
							{formatNumber(simResult.commission_pct)}%
						</div>
					</div>

					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('comm_sim_commission')}
						</div>
						<div class="text-lg font-black font-mono text-slate-900 mt-0.5">
							{formatPaisa(simResult.commission_amount_paisa)}
						</div>
					</div>

					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('comm_col_fee')}
						</div>
						<div class="text-lg font-black font-mono text-slate-700 mt-0.5">
							{formatPaisa(simResult.service_fee_paisa)}
						</div>
					</div>

					<div>
						<div class="text-[10px] font-bold text-slate-400 uppercase">
							{t('comm_sim_net_merchant')}
						</div>
						<div class="text-lg font-black font-mono text-emerald-600 mt-0.5">
							{formatPaisa(simResult.net_to_merchant_paisa)}
						</div>
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
