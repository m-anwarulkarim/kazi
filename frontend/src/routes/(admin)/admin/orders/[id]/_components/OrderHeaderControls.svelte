<script lang="ts">
  import { ArrowLeft, Clock, Printer, Receipt, XCircle, FileText } from "lucide-svelte";
  import ArchiveAction from "$lib/components/admin/ArchiveAction.svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { generateKOT } from "$lib/components/print/kot-template";
  import { printContent } from "$lib/utils/print";
  import { t, i18n } from "$lib/i18n/index.svelte.js";
  import { formatDateTime, getOrderTypeLabel, getStatusBadgeClass, getStatusLabel } from "../_lib/order-format";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    cancelReason: string;
    handlePrintReceipt: (...args: any[]) => any;
    isLocked: any;
    ordStatus: any;
    order: OrderDetail | null;
    showCancelModal: boolean;
    updateOrderStatus: (...args: any[]) => any;
    updatingStatus: boolean;
    onRequestStatusChange?: (status: string) => void;
    onArchiveChanged?: () => void;
  }

  let {
    cancelReason = $bindable(),
    handlePrintReceipt,
    isLocked,
    ordStatus,
    order,
    showCancelModal = $bindable(),
    updateOrderStatus,
    updatingStatus,
    onRequestStatusChange,
    onArchiveChanged,
  }: Props = $props();

  function triggerStatusChange(status: string) {
    if (onRequestStatusChange) {
      onRequestStatusChange(status);
    } else {
      updateOrderStatus(status);
    }
  }
</script>

	<!-- Top Navigation & Action Controls -->
	<div
		class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4 pb-4 border-b border-slate-200/80"
	>
		<div class="flex items-center gap-3">
			<a href="/admin/orders">
				<Button
					variant="outline"
					size="icon"
					class="rounded-xl border-slate-200 text-slate-700 hover:text-slate-900 h-10 w-10"
				>
					<ArrowLeft class="w-4 h-4" />
				</Button>
			</a>
			<div>
				<div class="flex flex-wrap items-center gap-2">
					<h1 class="text-xl lg:text-2xl font-bold text-slate-900 tracking-tight">
						{order?.order_number || t('ord_detail_loading')}
					</h1>
					{#if order}
						<span class="text-xs font-mono font-bold text-slate-500 bg-slate-100 px-2 py-0.5 rounded-lg border border-slate-200">
							{(order as any).invoice_number || `INV-KZ-${order.order_number}`}
						</span>
						<span
							class="inline-block px-3 py-0.5 rounded-full text-xs font-semibold border {getStatusBadgeClass(order.status)}"
						>
							{getStatusLabel(order.status)}
						</span>
						{#if order.order_type}
							<Badge
								variant="outline"
								class="border-slate-200 text-slate-600 text-[11px] font-medium"
							>
								{getOrderTypeLabel(order.order_type)}
							</Badge>
						{/if}
					{/if}
				</div>
				<p class="text-xs text-slate-400 mt-0.5 flex items-center gap-1.5">
					<Clock class="w-3.5 h-3.5" />
					<span>{order ? formatDateTime(order.created_at) : ''}</span>
				</p>
			</div>
		</div>

		<!-- Status Quick Action Buttons -->
		{#if order}
			<div class="flex flex-wrap items-center gap-2">
				{#if ordStatus === 'PENDING' || ordStatus === 'PLACED'}
					<Button
						class="bg-blue-600 hover:bg-blue-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => triggerStatusChange('CONFIRMED')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_accept')}
					</Button>
				{:else if ordStatus === 'CONFIRMED' || ordStatus === 'ACCEPTED_BY_RESTAURANT'}
					<Button
						class="bg-purple-600 hover:bg-purple-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => triggerStatusChange('PREPARING')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_preparing')}
					</Button>
					{#if order.driver_id || order.driver?.id}
						<Button
							class="bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
							onclick={() => triggerStatusChange('PICKED_UP')}
							disabled={updatingStatus}
						>
							{t('ord_detail_btn_pickup')}
						</Button>
					{/if}
				{:else if ordStatus === 'PREPARING'}
					<Button
						class="bg-amber-600 hover:bg-amber-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => triggerStatusChange('READY_FOR_PICKUP')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_ready')}
					</Button>
				{:else if ordStatus === 'READY' || ordStatus === 'READY_FOR_PICKUP' || ordStatus === 'RIDER_ASSIGNED' || ordStatus === 'ASSIGNED'}
					<Button
						class="bg-indigo-600 hover:bg-indigo-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => triggerStatusChange('PICKED_UP')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_pickup')}
					</Button>
				{:else if ordStatus === 'PICKED_UP' || ordStatus === 'ON_THE_WAY'}
					<Button
						class="bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-xs h-9 px-3.5 shadow-sm"
						onclick={() => triggerStatusChange('DELIVERED')}
						disabled={updatingStatus}
					>
						{t('ord_detail_btn_delivered')}
					</Button>
				{/if}

				{#if !isLocked}
					<Button
						variant="outline"
						class="border-rose-200 text-rose-600 hover:bg-rose-50 rounded-xl text-xs h-9 px-3.5"
						onclick={() => {
							cancelReason = '';
							showCancelModal = true;
						}}
						disabled={updatingStatus}
					>
						<XCircle class="w-3.5 h-3.5 mr-1.5" />
						<span>{t('ord_detail_btn_cancel')}</span>
					</Button>
				{/if}

				{#if order && (order as any).archived}
					<span class="inline-flex h-9 items-center rounded-xl border border-slate-200 bg-slate-50 px-3 text-xs font-bold text-slate-500">
						{t('archived')}
					</span>
				{:else if order}
					<ArchiveAction
						entityType="order"
						id={String(order.id)}
						label={"#" + order.order_number}
						allowed={["delivered", "cancelled", "refunded", "completed", "pending"].includes(String(order.status).toLowerCase())}
						onDone={() => onArchiveChanged?.()}
					/>
				{/if}
				<Button
					variant="outline"
					class="border-amber-200 text-amber-700 hover:bg-amber-50 rounded-xl text-xs h-9 px-3"
					onclick={() =>
						order && printContent(generateKOT(order), `KOT #${order.order_number}`)}
				>
					<Printer class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('ord_detail_btn_kot')}</span>
				</Button>
				<Button
					variant="outline"
					class="border-emerald-200 text-emerald-700 hover:bg-emerald-50 rounded-xl text-xs h-9 px-3"
					onclick={handlePrintReceipt}
				>
					<Receipt class="w-3.5 h-3.5 mr-1.5" />
					<span>{t('ord_detail_btn_receipt')}</span>
				</Button>
				<a href={`/orders/${order.id}/invoice`} target="_blank" rel="noopener noreferrer">
					<Button
						variant="outline"
						class="border-blue-200 text-blue-700 hover:bg-blue-50 rounded-xl text-xs h-9 px-3"
					>
						<FileText class="w-3.5 h-3.5 mr-1.5" />
						<span>{i18n.isBangla ? 'ভ্যাট চালান / ইনভয়েস' : 'VAT Invoice'}</span>
					</Button>
				</a>
			</div>
		{/if}
	</div>
