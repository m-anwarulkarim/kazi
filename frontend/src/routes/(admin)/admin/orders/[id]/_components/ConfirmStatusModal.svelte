<script lang="ts">
  import {
    AlertTriangle,
    ArrowRight,
    Bike,
    CheckCircle2,
    Clock,
    PackageCheck,
    RefreshCw,
    Utensils,
    X
  } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { getStatusBadgeClass, getStatusLabel } from "../_lib/order-format";
  import type { OrderDetail } from "../_lib/types";

  interface Props {
    show: boolean;
    targetStatus: string;
    order: OrderDetail | null;
    updatingStatus: boolean;
    onConfirm: (targetStatus: string, note?: string) => Promise<void> | void;
    onCancel: () => void;
  }

  let {
    show = $bindable(false),
    targetStatus = "",
    order = null,
    updatingStatus = false,
    onConfirm,
    onCancel
  }: Props = $props();

  let statusNote = $state("");

  $effect(() => {
    if (show) {
      statusNote = "";
    }
  });

  function getStatusDescription(status: string): { bn: string; en: string } {
    const s = (status || "").toUpperCase();
    switch (s) {
      case "CONFIRMED":
      case "ACCEPTED_BY_RESTAURANT":
        return {
          bn: "অর্ডারটি কনফার্ম করা হবে এবং রেস্তোরাঁ ও গ্রাহক প্রস্তুতি ও ট্র্যাকিং আপডেট পাবেন।",
          en: "The order will be marked as Confirmed. The restaurant and customer will receive tracking updates."
        };
      case "PREPARING":
        return {
          bn: "রান্নাঘর বা মার্চেন্ট খাবার প্রস্তুত (Preparing) শুরু করেছে হিসেবে চিহ্নিত হবে।",
          en: "The kitchen or merchant will be marked as actively preparing the order items."
        };
      case "READY":
      case "READY_FOR_PICKUP":
        return {
          bn: "খাবার বা আইটেম প্রস্তুত (Ready for Pickup) হিসেবে চিহ্নিত হবে এবং রাইডারের কাছে পিকআপ নোটিফিকেশন যাবে।",
          en: "The order is marked as Ready for Pickup. The rider will be notified to collect it."
        };
      case "PICKED_UP":
      case "ON_THE_WAY":
        return {
          bn: "রাইডার খাবার বা আইটেম সংগ্রহ করেছেন (Picked Up) এবং গ্রাহকের ঠিকানার পথে রওনা হয়েছেন।",
          en: "The rider has picked up the order and is on the way to the delivery address."
        };
      case "DELIVERED":
        return {
          bn: "অর্ডারটি সফলভাবে গ্রাহকের কাছে ডেলিভারি সম্পন্ন (Delivered) হিসেবে চিহ্নিত হবে।",
          en: "The order will be marked as successfully Delivered to the customer."
        };
      default:
        return {
          bn: "অর্ডারের স্ট্যাটাস পরিবর্তন করা হবে।",
          en: "The order status will be updated."
        };
    }
  }

  function getStatusTheme(status: string): {
    btnClass: string;
    icon: typeof CheckCircle2;
    bannerClass: string;
  } {
    const s = (status || "").toUpperCase();
    switch (s) {
      case "CONFIRMED":
      case "ACCEPTED_BY_RESTAURANT":
        return {
          btnClass: "bg-blue-600 hover:bg-blue-700 text-white",
          icon: CheckCircle2,
          bannerClass: "bg-blue-50/80 border-blue-200 text-blue-900"
        };
      case "PREPARING":
        return {
          btnClass: "bg-purple-600 hover:bg-purple-700 text-white",
          icon: Utensils,
          bannerClass: "bg-purple-50/80 border-purple-200 text-purple-900"
        };
      case "READY":
      case "READY_FOR_PICKUP":
        return {
          btnClass: "bg-amber-600 hover:bg-amber-700 text-white",
          icon: PackageCheck,
          bannerClass: "bg-amber-50/80 border-amber-200 text-amber-900"
        };
      case "PICKED_UP":
      case "ON_THE_WAY":
        return {
          btnClass: "bg-indigo-600 hover:bg-indigo-700 text-white",
          icon: Bike,
          bannerClass: "bg-indigo-50/80 border-indigo-200 text-indigo-900"
        };
      case "DELIVERED":
        return {
          btnClass: "bg-emerald-600 hover:bg-emerald-700 text-white",
          icon: CheckCircle2,
          bannerClass: "bg-emerald-50/80 border-emerald-200 text-emerald-900"
        };
      default:
        return {
          btnClass: "bg-[#5B4DFF] hover:bg-[#4839ee] text-white",
          icon: Clock,
          bannerClass: "bg-slate-50 border-slate-200 text-slate-800"
        };
    }
  }

  let theme = $derived(getStatusTheme(targetStatus));
  let desc = $derived(getStatusDescription(targetStatus));
</script>

{#if show}
  <div
    class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150"
    role="dialog"
    aria-modal="true"
    aria-labelledby="status-modal-title"
  >
    <div
      class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-md w-full overflow-hidden animate-in zoom-in-95 duration-150"
    >
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-xl bg-slate-100 flex items-center justify-center text-slate-700">
            <theme.icon class="w-4 h-4" />
          </div>
          <div>
            <h2 id="status-modal-title" class="text-sm font-bold text-slate-900">
              {i18n.isBangla ? "অর্ডার স্ট্যাটাস নিশ্চিতকরণ" : "Confirm Order Status"}
            </h2>
            <p class="text-[11px] text-slate-400">
              #{order?.order_number || ""}
            </p>
          </div>
        </div>
        <button
          type="button"
          onclick={onCancel}
          disabled={updatingStatus}
          class="text-slate-400 hover:text-slate-600 p-1.5 rounded-lg hover:bg-slate-100 transition-colors"
          aria-label={t("cancel")}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body -->
      <div class="p-6 space-y-4">
        <!-- Transition badges preview -->
        <div class="p-3.5 rounded-xl bg-slate-50 border border-slate-100 flex items-center justify-between gap-3">
          <div class="flex-1 text-center">
            <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-wider mb-1">
              {i18n.isBangla ? "বর্তমান স্ট্যাটাস" : "Current"}
            </div>
            <span class="inline-block px-2.5 py-1 rounded-full text-xs font-bold border {getStatusBadgeClass(order?.status || '')}">
              {getStatusLabel(order?.status || "")}
            </span>
          </div>

          <div class="text-slate-300">
            <ArrowRight class="w-4 h-4" />
          </div>

          <div class="flex-1 text-center">
            <div class="text-[10px] font-semibold text-slate-400 uppercase tracking-wider mb-1">
              {i18n.isBangla ? "নতুন স্ট্যাটাস" : "Target"}
            </div>
            <span class="inline-block px-2.5 py-1 rounded-full text-xs font-bold border {getStatusBadgeClass(targetStatus)}">
              {getStatusLabel(targetStatus)}
            </span>
          </div>
        </div>

        <!-- Explanatory Banner -->
        <div class="p-3.5 rounded-xl border text-xs leading-relaxed {theme.bannerClass}">
          {i18n.isBangla ? desc.bn : desc.en}
        </div>

        <!-- Optional Staff/Admin Note -->
        <div>
          <label for="status-note-input" class="text-xs font-semibold text-slate-700 block mb-1.5">
            {i18n.isBangla ? "অ্যাডমিন নোট (ঐচ্ছিক)" : "Admin Note (Optional)"}
          </label>
          <Input
            id="status-note-input"
            bind:value={statusNote}
            placeholder={i18n.isBangla ? "যেমন: কাস্টমার বা রেস্তোরাঁ কনফার্ম করেছে..." : "e.g. Confirmed with kitchen..."}
            class="text-xs rounded-xl border-slate-200 bg-slate-50 focus-visible:ring-[#5B4DFF]"
          />
        </div>

        <!-- Action Buttons -->
        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            variant="outline"
            class="rounded-xl border-slate-200 text-xs h-9 px-4 font-semibold hover:bg-slate-50"
            onclick={onCancel}
            disabled={updatingStatus}
          >
            {t("cancel")}
          </Button>
          <Button
            class="rounded-xl text-xs h-9 px-4 font-bold shadow-xs flex items-center gap-1.5 {theme.btnClass}"
            onclick={() => onConfirm(targetStatus, statusNote)}
            disabled={updatingStatus}
          >
            {#if updatingStatus}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>{i18n.isBangla ? "আপডেট হচ্ছে..." : "Updating..."}</span>
            {:else}
              <span>{i18n.isBangla ? "হ্যাঁ, পরিবর্তন করুন" : "Confirm Change"}</span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
