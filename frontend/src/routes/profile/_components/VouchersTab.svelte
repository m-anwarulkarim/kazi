<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Copy, RefreshCw, Tag } from "lucide-svelte";
  import { availableVouchers } from "../_lib/profile-data";
  import type { FoodpandaTab } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    applyingPromo: boolean;
    copyToClipboard: (...args: any[]) => any;
    handleApplyPromo: (...args: any[]) => any;
    promoCodeInput: string;
  }

  let {
    activeTab,
    applyingPromo,
    copyToClipboard,
    handleApplyPromo,
    promoCodeInput = $bindable(),
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 6: VOUCHERS & PROMOS                         -->
					<!-- ================================================ -->
					{#if activeTab === 'vouchers'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-6">
							<div>
								<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">ভাউচার ও প্রোমো কোড</h2>
								<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">আপনার সকল সক্রিয় ডিসকাউন্ট কুপন ও কোড প্রয়োগ করুন।</p>
							</div>

							<!-- Apply Promo Code Input -->
							<div class="flex items-center gap-2">
								<div class="relative flex-1">
									<Tag class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
									<input
										type="text"
										bind:value={promoCodeInput}
										placeholder="ভাউচার কোড লিখুন (যেমন: WELCOME50)"
										class="w-full pl-10 pr-4 py-2.5 uppercase font-bold text-xs bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-xl focus:outline-none focus:ring-2 focus:ring-[#00EB79]/20 focus:border-[#00EB79]"
									/>
								</div>
								<Button
									disabled={applyingPromo}
									onclick={handleApplyPromo}
									class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-10 px-5 shadow-xs cursor-pointer"
								>
									{#if applyingPromo}
										<RefreshCw class="w-3.5 h-3.5 animate-spin" />
									{:else}
										<span>প্রয়োগ করুন</span>
									{/if}
								</Button>
							</div>

							<!-- Active Vouchers Grid -->
							<div class="space-y-3 pt-2">
								<h3 class="text-xs font-bold text-slate-500 uppercase tracking-wider">সক্রিয় ভাউচারসমূহ</h3>

								{#each availableVouchers as v}
									<div class="p-4 rounded-2xl border-2 border-dashed border-[#00EB79]/30 bg-pink-50/30 dark:bg-pink-950/20 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
										<div class="flex items-center gap-3">
											<div class="w-10 h-10 rounded-xl bg-[#00EB79] text-[#04110D] flex items-center justify-center font-black text-xs shrink-0">
												%
											</div>
											<div>
												<div class="flex items-center gap-2">
													<span class="font-black text-xs text-[#00EB79] font-mono tracking-wider bg-white dark:bg-slate-900 px-2 py-0.5 rounded border border-[#00EB79]/30">{v.code}</span>
													<span class="text-xs font-bold text-slate-900 dark:text-white">{v.title}</span>
												</div>
												<div class="text-[11px] text-slate-500 mt-0.5">
													{v.desc} • <span class="text-amber-600 font-semibold">{v.expiry}</span>
												</div>
											</div>
										</div>

										<button
											type="button"
											onclick={() => copyToClipboard(v.code, `ভাউচার কোড "${v.code}" কপি করা হয়েছে!`)}
											class="self-end sm:self-auto px-3.5 py-1.5 rounded-xl bg-white dark:bg-slate-800 hover:bg-pink-50 text-[#00EB79] font-bold text-xs border border-[#00EB79]/30 flex items-center gap-1.5 cursor-pointer shadow-2xs"
										>
											<Copy class="w-3.5 h-3.5" />
											<span>কপি কোড</span>
										</button>
									</div>
								{/each}
							</div>
						</div>
					{/if}
