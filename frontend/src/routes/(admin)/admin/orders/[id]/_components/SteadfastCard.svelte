<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { CheckCircle2, Copy, ExternalLink, Lock, Truck } from "lucide-svelte";
  import { Input } from "$lib/components/ui/input/index.js";
  import { formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    bookSteadfast: (...args: any[]) => any;
    bookingCourier: boolean;
    copyToClipboard: (...args: any[]) => any;
    courierCOD: number;
    courierProvider: string;
    courierZone: string;
    isLocked: any;
    order: OrderDetail;
  }

  let {
    bookSteadfast,
    bookingCourier,
    copyToClipboard,
    courierCOD = $bindable(),
    courierProvider = $bindable(),
    courierZone = $bindable(),
    isLocked,
    order,
  }: Props = $props();
</script>

				<!-- 4. Steadfast 3PL Logistics Booking Card -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white text-slate-900">
					<CardHeader class="p-6 border-b border-slate-100">
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<Truck class="w-4 h-4 text-[#5B4DFF]" />
							<span>{t('ord_detail_courier_title')}</span>
						</CardTitle>
						<p class="text-xs text-slate-500 mt-0.5">
							{t('ord_detail_courier_sub')}
						</p>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						{#if order.consignment}
							<!-- Consignment Booked Status -->
							<div class="p-4 rounded-xl bg-slate-50 border border-slate-200/60 space-y-3">
								<div class="flex items-center justify-between">
									<span class="text-xs font-semibold text-emerald-700 flex items-center gap-1.5">
										<CheckCircle2 class="w-4 h-4 text-emerald-600" />
										<span>{t('ord_detail_courier_active')}</span>
									</span>
									<Badge class="bg-[#5B4DFF] text-white text-[10px]">
										{order.consignment.courier_status}
									</Badge>
								</div>
								<div class="space-y-1.5 text-xs">
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_tracking_code')}:</span>
										<button
											type="button"
											onclick={() =>
												copyToClipboard(
													order?.consignment?.tracking_code || '',
													t('ord_detail_tracking_code')
												)}
											class="font-mono font-bold text-slate-900 hover:text-[#5B4DFF] flex items-center gap-1"
										>
											<span>{order.consignment.tracking_code}</span>
											<Copy class="w-3 h-3 text-slate-400" />
										</button>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_consignment_id')}:</span>
										<span class="font-mono text-slate-700">
											{order.consignment.consignment_id}
										</span>
									</div>
									<div class="flex items-center justify-between">
										<span class="text-slate-500">{t('ord_detail_cod_amount')}:</span>
										<span class="font-bold text-emerald-700">
											{formatPrice(Math.round((order.consignment.cod_amount || 0) / 100))}
										</span>
									</div>
								</div>
								<div class="pt-2 border-t border-slate-200/60 flex items-center justify-between">
									<a
										href="/admin/courier-hub"
										class="text-[11px] text-[#5B4DFF] hover:underline font-semibold flex items-center gap-1"
									>
										<span>{t('ord_detail_view_courier_hub')}</span>
										<ExternalLink class="w-3 h-3" />
									</a>
									<span class="text-[10px] text-slate-400 uppercase font-semibold">
										{order.consignment.courier_name || 'Steadfast'} 3PL
									</span>
								</div>
							</div>
						{:else if isLocked}
							<div
								class="p-3.5 rounded-xl bg-slate-50 border border-slate-200 text-slate-600 text-xs flex items-start gap-2.5"
							>
								<Lock class="w-4 h-4 text-slate-400 shrink-0 mt-0.5" />
								<span>{t('ord_detail_locked_notice')}</span>
							</div>
						{:else}
							<!-- Booking Form -->
							<div class="grid grid-cols-2 gap-2.5">
								<div>
									<label
										for="courier-provider-select"
										class="text-xs text-slate-700 block mb-1 font-medium"
									>
										{i18n.isBangla ? 'কুরিয়ার পার্টনার' : 'Courier Partner'}
									</label>
									<select
										id="courier-provider-select"
										bind:value={courierProvider}
										class="w-full h-10 px-2.5 bg-slate-50 border border-slate-200 text-slate-900 rounded-xl text-xs font-medium"
									>
										<option value="steadfast">Steadfast 3PL</option>
										<option value="pathao">Pathao Courier</option>
										<option value="redx">RedX Logistics</option>
									</select>
								</div>
								<div>
									<label
										for="courier-zone-select"
										class="text-xs text-slate-700 block mb-1 font-medium"
									>
										{i18n.isBangla ? 'ডেলিভারি জোন' : 'Delivery Zone'}
									</label>
									<select
										id="courier-zone-select"
										bind:value={courierZone}
										class="w-full h-10 px-2.5 bg-slate-50 border border-slate-200 text-slate-900 rounded-xl text-xs font-medium"
									>
										<option value="inside_dhaka">{i18n.isBangla ? 'ঢাকার ভেতরে' : 'Inside Dhaka'}</option>
										<option value="outside_dhaka">{i18n.isBangla ? 'ঢাকার বাইরে' : 'Outside Dhaka'}</option>
									</select>
								</div>
							</div>
							<div>
								<label
									for="courier-cod-input"
									class="text-xs text-slate-700 block mb-1 font-medium"
								>
									{t('ord_detail_cod_input_label')}
								</label>
								<Input
									id="courier-cod-input"
									type="number"
									bind:value={courierCOD}
									class="bg-slate-50 border-slate-200 text-slate-900 rounded-xl text-xs h-10"
								/>
							</div>

							<Button
								class="w-full bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs h-10 font-medium shadow-md shadow-[#5B4DFF]/25"
								onclick={bookSteadfast}
								disabled={bookingCourier}
							>
								<Truck class="w-3.5 h-3.5 mr-1.5 {bookingCourier ? 'animate-bounce' : ''}" />
								<span>{t('ord_detail_book_steadfast_btn')}</span>
							</Button>
						{/if}
					</CardContent>
				</Card>
