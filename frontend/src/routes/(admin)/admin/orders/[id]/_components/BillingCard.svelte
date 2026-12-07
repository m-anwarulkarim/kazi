<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { CreditCard, FileText, Tag } from "lucide-svelte";
  import { formatPrice, t } from "$lib/i18n/index.svelte.js";
  import { getPaymentMethodLabel } from "../_lib/order-format";
  import type { OrderDetail } from "../_lib/types";
  import InlineEditField from "./InlineEditField.svelte";

  interface Props {
    isPaid: any;
    isRefunded: any;
    isLocked?: boolean;
    order: OrderDetail;
    togglePaymentStatus: (...args: any[]) => any;
    updatingPayment: boolean;
    onFieldEdit: (field: string, label: string, oldValue: string, newValue: string) => void;
  }

  let {
    isPaid,
    isRefunded,
    isLocked = false,
    order,
    togglePaymentStatus,
    updatingPayment,
    onFieldEdit,
  }: Props = $props();
</script>

				<!-- 3. Billing & Pricing Breakdown Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between gap-2"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<FileText class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_billing_title')}</span>
						</CardTitle>

						{#if isRefunded}
							<span
								class="inline-flex items-center gap-1.5 px-3 py-1 rounded-xl text-xs font-bold bg-rose-50 text-rose-700 border border-rose-200"
							>
								<CreditCard class="w-3.5 h-3.5" />
								<span>{t('status_refunded')}</span>
							</span>
						{:else}
							<Button
								variant="outline"
								size="sm"
								class="rounded-xl text-xs h-8 px-3 font-semibold flex items-center gap-1.5 {isPaid
									? 'border-amber-200 text-amber-700 hover:bg-amber-50'
									: 'border-emerald-200 text-emerald-700 hover:bg-emerald-50'}"
								onclick={togglePaymentStatus}
								disabled={updatingPayment}
							>
								<CreditCard class="w-3.5 h-3.5" />
								<span>{isPaid ? t('ord_detail_mark_unpaid') : t('ord_detail_mark_paid')}</span>
							</Button>
						{/if}
					</CardHeader>
					<CardContent class="p-6 space-y-3">
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_items_total')}:</span>
							<span class="font-semibold text-slate-800">{formatPrice(order.items_total, order.currency)}</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_delivery_fee')}:</span>
							<span class="font-semibold text-slate-800">
								{#if isLocked}
									{formatPrice(order.delivery_fee ?? 0, order.currency)}
								{:else}
									<InlineEditField
										field="delivery_fee"
										label={t('ord_detail_delivery_fee')}
										value={(order.delivery_fee ?? 0).toFixed(2)}
										displayValue={formatPrice(order.delivery_fee ?? 0, order.currency)}
										type="number"
										onEditRequest={onFieldEdit}
									/>
								{/if}
							</span>
						</div>
						<div class="flex items-center justify-between text-xs text-slate-600">
							<span>{t('ord_detail_platform_fee')}:</span>
							<span class="font-semibold text-slate-800">
								{formatPrice(order.platform_fee ?? order.service_fee ?? 0, order.currency)}
							</span>
						</div>
						{#if (order.tax_amount ?? 0) > 0}
							<div class="flex items-center justify-between text-xs text-slate-600">
								<span>{t('ord_detail_tax')}:</span>
								<span class="font-semibold text-slate-800">
									{formatPrice(order.tax_amount ?? 0, order.currency)}
								</span>
							</div>
						{/if}
						<div class="flex items-center justify-between text-xs text-emerald-600">
							<span class="flex items-center gap-1.5">
								<span>{t('ord_detail_coupon_discount')}:</span>
								{#if order.promo_code}
									<span
										class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-emerald-50 border border-emerald-200 text-[10px] font-bold text-emerald-700 font-mono"
									>
										<Tag class="w-2.5 h-2.5" />
										{order.promo_code}
									</span>
								{/if}
							</span>
							<span class="font-bold">
								{#if isLocked}
									- {formatPrice(order.discount_amount ?? 0, order.currency)}
								{:else}
									<InlineEditField
										field="discount_amount"
										label={t('ord_detail_coupon_discount')}
										value={(order.discount_amount ?? 0).toFixed(2)}
										displayValue={`- ${formatPrice(order.discount_amount ?? 0, order.currency)}`}
										type="number"
										onEditRequest={onFieldEdit}
									/>
								{/if}
							</span>
						</div>
						{#if (order.rider_tip ?? 0) > 0}
							<div class="flex items-center justify-between text-xs text-slate-600">
								<span>{t('ord_detail_rider_tip')}:</span>
								<span class="font-semibold text-slate-800">
									{formatPrice(order.rider_tip ?? 0, order.currency)}
								</span>
							</div>
						{/if}

						<div class="pt-3 border-t border-slate-200 flex items-center justify-between">
							<div>
								<div class="text-base font-extrabold text-slate-900">
									{t('ord_detail_grand_total')}
								</div>
								<div class="text-[11px] text-slate-500 mt-0.5 flex items-center gap-1.5">
									<span>{t('ord_detail_payment_mode')}:</span>
									{#if !isPaid && !isRefunded && !isLocked}
										<select
											class="text-[11px] font-semibold text-slate-700 bg-slate-50 border border-slate-200 rounded-md px-1.5 py-0.5 cursor-pointer"
											value={(order.payment_method || 'cod').toLowerCase()}
											onchange={(e) => {
												const next = (e.currentTarget as HTMLSelectElement).value;
												const prev = (order.payment_method || 'cod').toLowerCase();
												if (next !== prev) {
													onFieldEdit('payment_method', t('ord_detail_payment_mode'), prev, next);
												}
											}}
										>
											<option value="cod">COD</option>
											<option value="cash">Cash</option>
											<option value="bkash">bKash</option>
											<option value="nagad">Nagad</option>
											<option value="card">Card</option>
											<option value="wallet">Wallet</option>
										</select>
									{:else}
										<span class="font-semibold text-slate-700">
											{getPaymentMethodLabel(order.payment_method)}
										</span>
									{/if}
								</div>
							</div>
							<div class="text-right">
								<div class="text-2xl font-black text-[#5B4DFF]">
									<InlineEditField
										field="total_amount"
										label={t('ord_detail_grand_total')}
										value={(order.grand_total ?? 0).toFixed(2)}
										displayValue={formatPrice(order.grand_total, order.currency)}
										type="number"
										onEditRequest={onFieldEdit}
									/>
								</div>
								<span
									class="inline-block mt-0.5 text-xs font-bold {isPaid
										? 'text-emerald-600'
										: isRefunded
											? 'text-rose-600'
											: 'text-amber-600'}"
								>
									{isPaid
										? t('paid')
										: isRefunded
											? t('status_refunded')
											: t('admin_unpaid')}
								</span>
							</div>
						</div>
					</CardContent>
				</Card>
