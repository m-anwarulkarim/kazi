<script lang="ts">
  import { Gift, Sparkles } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    loyaltyPoints?: number;
  }

  let {
    activeTab,
    loyaltyPoints = 0,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 7: REWARDS / LOYALTY POINTS                  -->
					<!-- ================================================ -->
					{#if activeTab === 'rewards'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-6 sm:p-8 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div class="flex items-center justify-between flex-wrap gap-3 pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
										<Gift class="w-5 h-5 text-amber-500" />
										<span>Points & Rewards</span>
									</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Earn points on every order and redeem them for food discounts.</p>
								</div>

								<div class="text-right">
									<div class="text-2xl font-black text-amber-500">{loyaltyPoints} Points</div>
									<span class="text-[10px] text-slate-400 font-bold">Equivalent value {i18n.formatPrice(Math.round(loyaltyPoints / 10), 'BDT')}</span>
								</div>
							</div>

							<div class="p-4 rounded-2xl bg-amber-50/60 dark:bg-amber-950/20 border border-amber-300/30 text-xs text-slate-700 dark:text-slate-300 space-y-2">
								<div class="font-bold text-amber-800 dark:text-amber-400 flex items-center gap-1.5">
									<Sparkles class="w-4 h-4" />
									<span>How to earn points:</span>
								</div>
								<p class="text-slate-600 dark:text-slate-400 leading-relaxed">
									Earn 10 points for every {i18n.formatPrice(100, 'BDT')} spent. Once you collect 500 points, convert them into a {i18n.formatPrice(50, 'BDT')} flat discount voucher for your next order.
								</p>
							</div>
						</div>
					{/if}
