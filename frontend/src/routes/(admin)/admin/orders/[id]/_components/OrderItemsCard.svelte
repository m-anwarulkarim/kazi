<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Card, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { ShoppingBag, Minus, Plus, Trash2 } from "lucide-svelte";
  import * as Table from "$lib/components/ui/table/index.js";
  import { formatNumber, formatPrice, t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
    canEditItems?: boolean;
    updatingItemId?: string | null;
    onUpdateQty?: (itemId: string, newQty: number) => void;
    onRemoveItem?: (itemId: string, itemName: string) => void;
  }

  let {
    order,
    canEditItems = false,
    updatingItemId = null,
    onUpdateQty,
    onRemoveItem,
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
								{#if order.merchant_id}
									<a
										href="/admin/stores/{order.merchant_id}"
										class="font-semibold text-[#5B4DFF] hover:underline"
									>
										{order.restaurant_name || order.merchant_name || 'KAZI'}
									</a>
								{:else}
									{order.restaurant_name || order.merchant_name || 'KAZI'}
								{/if}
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
									{#if canEditItems}
										<Table.Head class="w-10"></Table.Head>
									{/if}
								</Table.Row>
							</Table.Header>
							<Table.Body>
								{#each order.items || [] as item}
									{@const busy = updatingItemId === item.id}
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
											{#if canEditItems && onUpdateQty}
												<div class="inline-flex items-center gap-1 bg-slate-50 border border-slate-200 rounded-lg px-1 py-0.5">
													<button
														type="button"
														disabled={busy || item.quantity <= 1}
														onclick={() => onUpdateQty?.(String(item.id), item.quantity - 1)}
														class="w-5 h-5 rounded flex items-center justify-center text-slate-600 hover:bg-slate-200 disabled:opacity-40 cursor-pointer"
														title="Decrease quantity"
													>
														<Minus class="w-3 h-3" />
													</button>
													<span class="min-w-[20px] text-center font-bold text-slate-900">{formatNumber(item.quantity)}</span>
													<button
														type="button"
														disabled={busy}
														onclick={() => onUpdateQty?.(String(item.id), item.quantity + 1)}
														class="w-5 h-5 rounded flex items-center justify-center text-slate-600 hover:bg-slate-200 disabled:opacity-40 cursor-pointer"
														title="Increase quantity"
													>
														<Plus class="w-3 h-3" />
													</button>
												</div>
											{:else}
												{formatNumber(item.quantity)}×
											{/if}
										</Table.Cell>
										<Table.Cell class="text-xs text-right text-slate-600">
											{formatPrice(item.unit_price, order.currency)}
										</Table.Cell>
										<Table.Cell class="text-xs text-right font-extrabold text-slate-900">
											{formatPrice(item.subtotal, order.currency)}
										</Table.Cell>
										{#if canEditItems}
											<Table.Cell class="text-right">
												<button
													type="button"
													disabled={busy || (order.items?.length ?? 0) <= 1}
													onclick={() => onRemoveItem?.(String(item.id), item.item_name)}
													class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 disabled:opacity-30 cursor-pointer transition-colors"
													title={(order.items?.length ?? 0) <= 1 ? 'Cannot remove the last item' : 'Remove item'}
												>
													<Trash2 class="w-3.5 h-3.5" />
												</button>
											</Table.Cell>
										{/if}
									</Table.Row>
								{/each}
							</Table.Body>
						</Table.Root>
					</div>
				</Card>
