<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Card, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { ShoppingBag } from "lucide-svelte";
  import * as Table from "$lib/components/ui/table/index.js";
  import { formatNumber, formatPrice, t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
  }

  let {
    order,
  }: Props = $props();
</script>

				<!-- 2. Ordered Items Table Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<div>
							<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
								<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
								<span>{t('ord_detail_ordered_items')}</span>
							</CardTitle>
							<p class="text-xs text-slate-400 mt-0.5">
								{t('ord_detail_restaurant_merchant')}:
								{order.restaurant_name || order.merchant_name || 'KAZI'}
							</p>
						</div>
						<Badge variant="outline" class="border-slate-200 text-slate-600 text-xs font-semibold">
							{t('ord_detail_items_count', { count: order.items?.length || 0 })}
						</Badge>
					</CardHeader>
					<div class="overflow-x-auto">
						<Table.Root>
							<Table.Header class="bg-slate-50/70 border-b border-slate-100">
								<Table.Row>
									<Table.Head class="font-bold text-slate-700 text-xs">
										{t('ord_detail_col_item')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-center">
										{t('ord_detail_col_qty')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">
										{t('ord_detail_col_unit_price')}
									</Table.Head>
									<Table.Head class="font-bold text-slate-700 text-xs text-right">
										{t('ord_detail_col_total')}
									</Table.Head>
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each order.items || [] as item}
									<Table.Row class="hover:bg-slate-50/50">
										<Table.Cell class="text-xs">
											<div class="flex items-center gap-3">
												{#if item.image_url}
													<img
														src={item.image_url}
														alt={item.item_name}
														class="w-12 h-12 rounded-xl object-cover border border-slate-200/80 shadow-2xs bg-slate-50 shrink-0"
													/>
												{:else}
													<div class="w-12 h-12 rounded-xl bg-slate-100 border border-slate-200/60 flex items-center justify-center text-slate-400 shrink-0">
														<ShoppingBag class="w-5 h-5 text-slate-400" />
													</div>
												{/if}
												<div class="min-w-0">
													<div class="font-bold text-slate-900 text-sm">{item.item_name}</div>
													{#if item.addons_text}
														<div class="text-[11px] text-[#5B4DFF] mt-0.5">
															+ {item.addons_text}
														</div>
													{/if}
												</div>
											</div>
										</Table.Cell>
										<Table.Cell class="text-xs text-center font-bold text-slate-800">
											{formatNumber(item.quantity)}×
										</Table.Cell>
										<Table.Cell class="text-xs text-right text-slate-600">
											{formatPrice(item.unit_price, order.currency)}
										</Table.Cell>
										<Table.Cell class="text-xs text-right font-extrabold text-slate-900">
											{formatPrice(item.subtotal, order.currency)}
										</Table.Cell>
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				</Card>
