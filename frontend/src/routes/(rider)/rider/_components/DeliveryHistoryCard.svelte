<script lang="ts">
  import { CheckCircle2, ChevronDown, History } from "lucide-svelte";
  import { formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import type { DeliveryHistory } from "../_lib/types";

  interface Props {
    deliveryHistory: DeliveryHistory[];
    historyLoaded: boolean;
    loadDeliveryHistory: (...args: any[]) => any;
    loading: boolean;
    loadingHistory: boolean;
    showHistory: boolean;
  }

  let {
    deliveryHistory,
    historyLoaded,
    loadDeliveryHistory,
    loading,
    loadingHistory,
    showHistory = $bindable(),
  }: Props = $props();
</script>

	<!-- ═══════════════════════════════════════════════════════════════ -->
	<!-- 5. DELIVERY HISTORY                                             -->
	<!-- ═══════════════════════════════════════════════════════════════ -->
	<div class="rounded-2xl border border-slate-200/80 bg-white shadow-xs overflow-hidden">
		<button
			type="button"
			onclick={async () => {
				showHistory = !showHistory;
				if (showHistory && !historyLoaded) await loadDeliveryHistory();
			}}
			class="w-full p-5 flex items-center justify-between hover:bg-slate-50/60 transition-colors cursor-pointer"
		>
			<div class="flex items-center gap-3">
				<div class="w-9 h-9 rounded-xl bg-slate-100 text-slate-600 flex items-center justify-center">
					<History class="w-4 h-4" />
				</div>
				<div class="text-left">
					<div class="text-sm font-black text-slate-900">{t('delivery_history')}</div>
					<div class="text-[11px] text-slate-500">{t('view_completed_deliveries')}</div>
				</div>
			</div>
			<ChevronDown class="w-4 h-4 text-slate-400 transition-transform {showHistory ? 'rotate-180' : ''}" />
		</button>

		{#if showHistory}
			<div class="border-t border-slate-100">
				{#if loadingHistory}
					<div class="py-10 text-center">
						<div class="w-6 h-6 border-2 border-[#5B4DFF] border-t-transparent rounded-full animate-spin mx-auto mb-2"></div>
						<p class="text-xs text-slate-500">{t('loading')}</p>
					</div>
				{:else if deliveryHistory.length === 0}
					<div class="py-10 text-center space-y-2">
						<History class="w-8 h-8 text-slate-300 mx-auto" />
						<p class="text-xs font-semibold text-slate-500">{t('no_deliveries_yet')}</p>
					</div>
				{:else}
					<div class="divide-y divide-slate-100">
						{#each deliveryHistory as hist}
							{@const histTotal = hist.grand_total ?? hist.total_amount ?? 0}
							<div class="p-4 flex items-center justify-between gap-3 hover:bg-slate-50/60 transition-colors">
								<div class="flex items-center gap-3 min-w-0">
									<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
										<CheckCircle2 class="w-4 h-4" />
									</div>
									<div class="min-w-0">
										<div class="flex items-center gap-2 flex-wrap">
											<span class="text-xs font-mono font-bold text-slate-900">#{hist.order_number}</span>
											{#if hist.merchant?.business_name}
												<span class="text-[11px] font-semibold text-[#5B4DFF]">{hist.merchant.business_name}</span>
											{/if}
											<span class="text-[10px] text-slate-400 font-mono">
												{new Date(hist.delivered_at ?? hist.created_at).toLocaleDateString(i18n.locale === 'bn' ? 'bn-BD' : 'en-US')}
											</span>
										</div>
										<p class="text-[11px] text-slate-500 truncate mt-0.5">{hist.delivery_address}</p>
									</div>
								</div>
								<div class="text-right shrink-0">
									<div class="text-xs font-mono font-bold text-slate-800">{formatPrice(Math.round(histTotal / 100))}</div>
									{#if hist.tip_amount && hist.tip_amount > 0}
										<div class="text-[10px] text-[#5B4DFF] font-bold">{t('trip_tip', { amount: formatPrice(Math.round(hist.tip_amount / 100)) })}</div>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				{/if}
			</div>
		{/if}
	</div>
