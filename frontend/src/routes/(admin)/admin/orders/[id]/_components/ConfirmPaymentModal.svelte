<script lang="ts">
  import {
    AlertTriangle,
    ArrowRight,
    CheckCircle2,
    CreditCard,
    DollarSign,
    RefreshCw,
    X
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { formatPrice, i18n, t } from "$lib/i18n/index.svelte.js";
  import { getPaymentMethodLabel } from "../_lib/order-format";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    show: boolean;
    targetStatus: string; // 'paid' | 'pending'
    order: OrderDetail | null;
    updatingPayment: boolean;
    onConfirm: (targetStatus: string, note?: string) => Promise<void> | void;
    onCancel: () => void;
  }

  let {
    show = $bindable(false),
    targetStatus = "paid",
    order = null,
    updatingPayment = false,
    onConfirm,
    onCancel
  }: Props = $props();

  let paymentNote = $state("");
  let isMakingPaid = $derived(targetStatus.toLowerCase() === "paid");

  $effect(() => {
    if (show) {
      paymentNote = "";
    }
  });
</script>

{#if show && order}
  <div
    class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150"
    role="dialog"
    aria-modal="true"
    aria-labelledby="payment-modal-title"
  >
    <div
      class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-md w-full overflow-hidden animate-in zoom-in-95 duration-150"
    >
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <div
            class="w-8 h-8 rounded-xl flex items-center justify-center {isMakingPaid
              ? 'bg-emerald-100 text-emerald-700'
              : 'bg-amber-100 text-amber-700'}"
          >
            <CreditCard class="w-4 h-4" />
          </div>
          <div>
            <h2 id="payment-modal-title" class="text-sm font-bold text-slate-900">
              {isMakingPaid
                ? t('confirm_payment_received')
                : t('mark_payment_as_unpaid')}
            </h2>
            <p class="text-[11px] text-slate-400">
              #{order.order_number || ""}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={onCancel}
          disabled={updatingPayment}
          class="text-slate-400 hover:text-slate-600 p-1.5 rounded-lg hover:bg-slate-100 transition-colors"
          aria-label={t("cancel")}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body -->
      <div class="p-6 space-y-4">
        <!-- Amount & Method Card -->
        <div class="p-4 rounded-xl bg-slate-50 border border-slate-200/80 flex items-center justify-between">
          <div>
            <div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
              {t('grand_total')}
            </div>
            <div class="text-2xl font-black text-[#5B4DFF] mt-0.5">
              {formatPrice(order.grand_total)}
            </div>
            <div class="text-[11px] text-slate-500 mt-0.5">
              {t('method')}
              <span class="font-semibold text-slate-700">
                {getPaymentMethodLabel(order.payment_method)}
              </span>
            </div>
          </div>

          <div class="text-right">
            <span
              class="inline-block px-3 py-1 rounded-full text-xs font-bold border {isMakingPaid
                ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                : 'bg-amber-50 text-amber-700 border-amber-200'}"
            >
              {isMakingPaid
                ? t('paid_14')
                : t('unpaid')}
            </span>
          </div>
        </div>

        <!-- Information / Guidance Notice -->
        {#if isMakingPaid}
          <div class="p-3.5 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-900 text-xs flex items-start gap-2.5 leading-relaxed">
            <CheckCircle2 class="w-4 h-4 text-emerald-600 shrink-0 mt-0.5" />
            <div>
              {t('please_confirm_that_the_full_order_amount_has_been')}
            </div>
          </div>
        {:else}
          <div class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-900 text-xs flex items-start gap-2.5 leading-relaxed">
            <AlertTriangle class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" />
            <div>
              {t('warning_this_will_revert_the_payment_record_back_t')}
            </div>
          </div>
        {/if}

        <!-- Optional Staff/Payment Note -->
        <div>
          <label for="payment-note-input" class="text-xs font-semibold text-slate-700 block mb-1.5">
            {t('payment_note_optional')}
          </label>
          <Input
            id="payment-note-input"
            bind:value={paymentNote}
            placeholder={t('eg_cash_received_in_person')}
            class="text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-[#5B4DFF]"
          />
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            variant="outline"
            class="rounded-xl border-slate-200 text-xs h-9 px-4 font-semibold hover:bg-slate-50"
            onclick={onCancel}
            disabled={updatingPayment}
          >
            {t("cancel")}
          </Button>
          <Button
            class="rounded-xl text-xs h-9 px-4 font-bold shadow-xs flex items-center gap-1.5 {isMakingPaid
              ? 'bg-emerald-600 hover:bg-emerald-700 text-white'
              : 'bg-amber-600 hover:bg-amber-700 text-white'}"
            onclick={() => onConfirm(targetStatus, paymentNote)}
            disabled={updatingPayment}
          >
            {#if updatingPayment}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>{t('minv_btn_updating')}</span>
            {:else}
              <CreditCard class="w-3.5 h-3.5" />
              <span>
                {isMakingPaid
                  ? t('confirm_paid')
                  : t('ord_detail_mark_unpaid')}
              </span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
