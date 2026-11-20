<script lang="ts">
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { History } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { formatDateTime, getStatusBadgeClass, getStatusLabel, getTimelineDotClass } from "../_lib/order-format";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
  }

  let {
    order,
  }: Props = $props();
</script>

				<!-- 5. Order Status Timeline Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<History class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_timeline_title')}</span>
						</CardTitle>
					</CardHeader>
					<CardContent class="p-6">
						{#if order.status_history && order.status_history.length > 0}
							<ol class="relative border-l-2 border-slate-100 ml-2.5 space-y-5">
								{#each order.status_history as step (step.id)}
									<li class="pl-5 relative">
										<span
											class="absolute -left-[9px] top-1 w-4 h-4 rounded-full ring-4 {getTimelineDotClass(step.status)}"
										></span>
										<div class="flex flex-wrap items-center justify-between gap-2">
											<div class="flex flex-wrap items-center gap-2">
												<span
													class="inline-block px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {getStatusBadgeClass(step.status)}"
												>
													{getStatusLabel(step.status)}
												</span>
												{#if step.changed_by_role}
													<span
														class="text-[10px] font-semibold uppercase tracking-wide px-1.5 py-0.5 rounded bg-slate-100 text-slate-500"
													>
														{step.changed_by_role}
													</span>
												{/if}
											</div>
											<span class="text-[11px] text-slate-400">
												{formatDateTime(step.created_at)}
											</span>
										</div>
										{#if step.note}
											<p class="mt-1.5 text-xs text-slate-600 bg-slate-50 rounded-lg px-3 py-1.5 border border-slate-100">
												{step.note}
											</p>
										{/if}
									</li>
								{/each}
							</ol>
						{:else}
							<div class="text-center py-6 text-xs text-slate-400">
								{t('ord_detail_timeline_empty')}
							</div>
						{/if}
					</CardContent>
				</Card>
