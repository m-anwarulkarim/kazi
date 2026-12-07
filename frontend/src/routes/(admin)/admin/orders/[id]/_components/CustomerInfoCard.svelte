<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { Mail, MapPin, Phone, Star, User } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";
  import InlineEditField from "./InlineEditField.svelte";

  interface Props {
    copyToClipboard: (...args: any[]) => any;
    order: OrderDetail;
    onFieldEdit: (field: string, label: string, oldValue: string, newValue: string) => void;
  }

  let {
    copyToClipboard,
    order,
    onFieldEdit,
  }: Props = $props();
</script>

				<!-- 1. Customer & Delivery Information Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<User class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_customer_delivery')}</span>
						</CardTitle>
						{#if order.customer?.is_vip}
							<Badge
								class="bg-amber-500 text-white border-0 text-[10px] font-bold px-2.5 py-0.5 inline-flex items-center gap-1"
							>
								<Star class="w-3 h-3 fill-white" />
								<span>{t('admin_vip_customer')}</span>
							</Badge>
						{/if}
					</CardHeader>
					<CardContent class="p-6 grid grid-cols-1 md:grid-cols-2 gap-6">
						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								{t('ord_detail_customer_contact')}
							</div>
							<div class="mt-2 text-base font-bold text-slate-900">
								<InlineEditField
									field="customer_name"
									label={t('ord_detail_customer_contact')}
									value={order.customer_name || ''}
									onEditRequest={onFieldEdit}
								/>
							</div>
							<div class="mt-1 text-xs text-slate-600 flex items-center gap-1.5">
								<Phone class="w-3.5 h-3.5 text-slate-400" />
								<InlineEditField
									field="customer_phone"
									label={t('ord_detail_customer_contact')}
									value={order.customer_phone || ''}
									onEditRequest={onFieldEdit}
								/>
								<button
									type="button"
									onclick={() =>
										copyToClipboard(
											order?.customer_phone || '',
											t('ord_detail_customer_contact')
										)}
									class="text-[#5B4DFF] hover:underline text-[11px] ml-1 font-medium"
								>
									{t('ord_detail_copy')}
								</button>
							</div>
							{#if order.customer_email}
								<div class="mt-1 text-xs text-slate-500 flex items-center gap-1.5">
									<Mail class="w-3.5 h-3.5 text-slate-400" />
									<span>{order.customer_email}</span>
								</div>
							{/if}
						</div>

						<div>
							<div class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider">
								{t('ord_detail_delivery_address')}
							</div>
							<div class="mt-2 text-xs font-semibold text-slate-800 flex items-start gap-1.5">
								<MapPin class="w-4 h-4 text-rose-500 shrink-0 mt-0.5" />
								<InlineEditField
									field="delivery_address"
									label={t('ord_detail_delivery_address')}
									value={order.delivery_address || ''}
									onEditRequest={onFieldEdit}
								/>
							</div>
							<div
								class="mt-2.5 p-2.5 rounded-xl bg-amber-50 border border-amber-200/60 text-amber-800 text-xs flex items-start gap-1.5"
							>
								<span class="font-bold shrink-0">{t('ord_detail_delivery_notes')}:</span>
								<InlineEditField
									field="delivery_note"
									label={t('ord_detail_delivery_notes')}
									value={order.delivery_notes || ''}
									displayValue={order.delivery_notes || '— (double-click to add note)'}
									onEditRequest={onFieldEdit}
								/>
							</div>
						</div>
					</CardContent>
				</Card>
