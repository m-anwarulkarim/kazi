<script lang="ts">
  import { AlertTriangle } from "lucide-svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { formatNumber, t } from "$lib/i18n/index.svelte.js";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    order: OrderDetail;
  }

  let {
    order,
  }: Props = $props();
</script>

				<!-- 1. SmartPOS Fraud Risk Assessment -->
				<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white">
					<CardHeader
						class="p-6 border-b border-slate-100 flex flex-row items-center justify-between"
					>
						<CardTitle class="text-sm font-bold text-slate-900 flex items-center gap-2">
							<AlertTriangle class="w-4 h-4 text-amber-500" />
							<span>{t('ord_detail_fraud_title')}</span>
						</CardTitle>
						<Badge
							class="text-[11px] font-bold px-2 py-0.5 border"
							style="background-color: {order.customer?.risk_color || '#10B981'}15; color: {order.customer?.risk_color || '#10B981'}; border-color: {order.customer?.risk_color || '#10B981'}40;"
						>
							{order.customer?.risk_level || 'LOW'} RISK
						</Badge>
					</CardHeader>
					<CardContent class="p-6 space-y-4">
						<div class="grid grid-cols-2 gap-3 text-center">
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">
									{t('ord_detail_total_orders')}
								</div>
								<div class="text-lg font-bold text-slate-900 mt-1">
									{formatNumber(order.customer?.total_orders ?? 0)}
								</div>
							</div>
							<div class="p-3 rounded-xl bg-slate-50 border border-slate-100">
								<div class="text-[10px] font-semibold text-slate-400 uppercase">
									{t('ord_detail_returns_cancels')}
								</div>
								<div class="text-lg font-bold text-rose-600 mt-1">
									{formatNumber(order.customer?.return_count ?? 0)}
								</div>
							</div>
						</div>

						<div class="space-y-1.5 text-xs text-slate-600">
							<div class="flex items-center justify-between">
								<span>{t('ord_detail_return_rate')}:</span>
								<span
									class="font-bold {(order.customer?.return_rate ?? 0) > 20
										? 'text-rose-600'
										: 'text-emerald-600'}"
								>
									{formatNumber((order.customer?.return_rate ?? 0).toFixed(1))}%
								</span>
							</div>
							{#if order.customer?.visitor_ip}
								<div class="flex items-center justify-between">
									<span>{t('ord_detail_visitor_ip')}:</span>
									<span class="font-mono text-[11px] text-slate-700">
										{order.customer.visitor_ip}
									</span>
								</div>
							{/if}
						</div>
					</CardContent>
				</Card>
