<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { CheckCircle2, Wallet } from "lucide-svelte";
  import { walletStore } from "$lib/stores/wallet.svelte";
  import { toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    showTopupModal: boolean;
  }

  let {
    activeTab,
    showTopupModal = $bindable(),
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 4: WALLET & PAYMENT METHODS                  -->
					<!-- ================================================ -->
					{#if activeTab === 'wallet'}
						<div class="space-y-5">
							<!-- Foodpanda Pay Balance Card -->
							<div class="bg-gradient-to-br from-[#00EB79] via-rose-600 to-pink-700 rounded-3xl p-6 sm:p-7 text-white shadow-lg shadow-[#00EB79]/20 flex flex-col sm:flex-row sm:items-center justify-between gap-5">
								<div class="space-y-1">
									<div class="flex items-center gap-2">
										<Wallet class="w-5 h-5 text-pink-200" />
										<span class="text-xs uppercase font-extrabold tracking-wider text-pink-100">কাদিপে ওয়ালেট ব্যালেন্স</span>
									</div>
									<div class="text-3xl sm:text-4xl font-black tracking-tight pt-1">
										{walletStore.balanceFormatted}
									</div>
									<p class="text-xs text-pink-100">
										ইনস্ট্যান্ট ক্যাশব্যাক, রিফান্ড ও দ্রুত ১-ট্যাপ চেকআউট
									</p>
								</div>

								<div class="flex items-center gap-2.5">
									<Button
										onclick={() => (showTopupModal = true)}
										class="bg-white text-[#00EB79] hover:bg-pink-50 font-black text-xs h-10 px-5 rounded-xl shadow-md cursor-pointer"
									>
										+ ব্যালেন্স যোগ করুন
									</Button>
								</div>
							</div>

							<!-- Transactions History -->
							<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-4">
								<div class="flex items-center justify-between pb-3 border-b border-slate-100 dark:border-slate-800">
									<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">লেনদেন বিবরণী</h3>
									<span class="text-xs text-slate-400 font-semibold">{toBengaliNum(walletStore.transactions.length)} টি রেকর্ড</span>
								</div>

								{#if walletStore.transactions.length === 0}
									<div class="text-center py-8 text-xs text-slate-400">কোনো লেনদেন রেকর্ড পাওয়া যায়নি।</div>
								{:else}
									<div class="space-y-3">
										{#each walletStore.transactions as tx}
											<div class="p-3.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200/70 dark:border-slate-700 flex items-center justify-between">
												<div class="flex items-center gap-3">
													<div class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
														<CheckCircle2 class="w-4 h-4" />
													</div>
													<div>
														<div class="text-xs font-bold text-slate-900 dark:text-white">{tx.description || tx.type}</div>
														<div class="text-[10px] text-slate-400 font-mono">{new Date(tx.created_at).toLocaleDateString('bn-BD')} • {tx.id.slice(0, 8)}</div>
													</div>
												</div>
												<span class="text-xs font-black {tx.amount > 0 ? 'text-emerald-600' : 'text-rose-600'}">
													{tx.amount > 0 ? '+' : ''}৳{(Math.abs(tx.amount) / 100).toFixed(2)}
												</span>
											</div>
										{/each}
									</div>
								{/if}
							</div>
						</div>
					{/if}
