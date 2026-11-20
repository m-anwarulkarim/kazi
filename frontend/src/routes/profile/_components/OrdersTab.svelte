<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { ExternalLink, Package, RotateCcw } from "lucide-svelte";
  import { formatDate, toBengaliNum } from "../_lib/profile-data";
  import type { FoodpandaTab, CustomerOrder } from "../_lib/types";

  interface Props {
    activeTab: FoodpandaTab;
    handleReorder: (...args: any[]) => any;
    orders: CustomerOrder[];
  }

  let {
    activeTab,
    handleReorder,
    orders,
  }: Props = $props();
</script>

					<!-- ================================================ -->
					<!-- TAB 1: ORDERS & 1-CLICK REORDER                  -->
					<!-- ================================================ -->
					{#if activeTab === 'orders'}
						<div class="bg-white dark:bg-slate-900 rounded-3xl p-5 sm:p-7 border border-slate-200/80 dark:border-slate-800 shadow-sm space-y-5">
							<div class="flex items-center justify-between pb-4 border-b border-slate-100 dark:border-slate-800">
								<div>
									<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white">
										আমার অর্ডার ও রিরঅর্ডার
									</h2>
									<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
										আপনার পূর্ববর্তী সকল ফুড ও মার্ট অর্ডার। পছন্দ হলে ১-ক্লিকেই পুনরায় অর্ডার করুন।
									</p>
								</div>
								<Badge variant="outline" class="border-[#00EB79]/30 bg-[#00EB79]/5 text-[#00EB79] text-xs font-bold px-3 py-1">
									{toBengaliNum(orders.length)} টি অর্ডার
								</Badge>
							</div>

							{#if orders.length === 0}
								<div class="py-16 text-center space-y-3">
									<Package class="w-12 h-12 text-slate-300 mx-auto" />
									<h3 class="text-sm font-bold text-slate-700 dark:text-slate-300">কোনো অর্ডার সম্পন্ন করা হয়নি</h3>
									<p class="text-xs text-slate-400">আপনার পছন্দের খাবার বেছে নিয়ে অর্ডার শুরু করুন।</p>
									<a href="/">
										<Button class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-9 px-4 mt-2">
											খাবার ব্রাউজ করুন
										</Button>
									</a>
								</div>
							{:else}
								<div class="space-y-4">
									{#each orders as ord}
										<div class="p-4 sm:p-5 rounded-2xl bg-slate-50/70 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/80 hover:border-[#00EB79]/40 transition-all space-y-3.5">
											
											<!-- Top Order Details Header -->
											<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 pb-2.5 border-b border-slate-200/60 dark:border-slate-700">
												<div class="flex items-center gap-2.5 flex-wrap">
													<div class="w-9 h-9 rounded-xl bg-pink-100 dark:bg-pink-950/40 text-[#00EB79] flex items-center justify-center shrink-0">
														<Package class="w-4 h-4" />
													</div>
													<div>
														<div class="flex items-center gap-2">
															<span class="font-black text-sm text-slate-900 dark:text-white font-mono">{ord.order_number}</span>
															<span class="px-2 py-0.2 rounded-full text-[10px] font-bold {ord.status === 'DELIVERED' ? 'bg-emerald-100 text-emerald-800' : 'bg-blue-100 text-blue-800'}">
																{ord.status === 'DELIVERED' ? 'ডেলিভারি সম্পন্ন' : ord.status}
															</span>
														</div>
														<div class="text-[11px] text-slate-400 dark:text-slate-500 font-mono mt-0.5">
															{formatDate(ord.created_at)} • {ord.delivery_address || 'ধানমন্ডি, ঢাকা'}
														</div>
													</div>
												</div>

												<div class="text-right">
													<span class="text-base font-black text-slate-900 dark:text-white">৳{toBengaliNum(ord.grand_total)}</span>
													<span class="text-[11px] font-semibold text-slate-500 block">({ord.payment_method})</span>
												</div>
											</div>

											<!-- Items Breakdown -->
											<div class="space-y-1.5 text-xs text-slate-700 dark:text-slate-300">
												{#if ord.items && ord.items.length > 0}
													{#each ord.items as itm}
														<div class="flex items-center justify-between text-slate-600 dark:text-slate-400">
															<span class="font-medium text-slate-800 dark:text-slate-200">{itm.item_name} × {toBengaliNum(itm.quantity)}</span>
															<span class="font-mono text-slate-900 dark:text-white font-bold">৳{toBengaliNum(itm.unit_price * itm.quantity)}</span>
														</div>
													{/each}
												{:else}
													<div class="text-slate-400">খাবার ও সুপার-অ্যাপ আইটেম</div>
												{/if}
											</div>

											<!-- Foodpanda 1-Click Reorder & Track Actions -->
											<div class="pt-3 border-t border-slate-200/60 dark:border-slate-700 flex flex-wrap items-center justify-between gap-3">
												<div class="flex items-center gap-3 text-[11px] text-slate-500 font-mono">
													{#if ord.delivery_otp}
														<span>ডেলিভারি OTP: <strong class="text-[#00EB79]">{ord.delivery_otp}</strong></span>
													{/if}
												</div>

												<div class="flex items-center gap-2">
													<!-- 1-Click Reorder Button -->
													<Button
														size="sm"
														onclick={() => handleReorder(ord)}
														class="bg-[#00EB79] hover:bg-[#00c766] text-[#04110D] rounded-xl text-xs font-bold h-8.5 px-3.5 shadow-xs gap-1.5 cursor-pointer"
													>
														<RotateCcw class="w-3.5 h-3.5" />
														<span>পুনরায় অর্ডার (Reorder)</span>
													</Button>

													<!-- Live Track Button -->
													<a href={`/orders/track/${ord.id}`}>
														<Button
															variant="outline"
															size="sm"
															class="rounded-xl border-slate-200 dark:border-slate-700 text-xs h-8.5 px-3 font-semibold text-slate-700 dark:text-slate-300 hover:text-[#00EB79] gap-1 cursor-pointer"
														>
															<span>লাইভ ট্র্যাকিং</span>
															<ExternalLink class="w-3 h-3" />
														</Button>
													</a>
												</div>
											</div>
										</div>
									{/each}
								</div>
							{/if}
						</div>
					{/if}
