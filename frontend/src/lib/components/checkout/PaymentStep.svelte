<script lang="ts">
  import { untrack } from "svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { country } from "$lib/stores/country.svelte";
  import {
    Card,
    CardHeader,
    CardTitle,
    CardContent,
  } from "$lib/components/ui/card/index.js";
  import {
    MapPin,
    Banknote,
    CreditCard,
    Smartphone,
    Wallet,
    Pencil,
  } from "lucide-svelte";
  import {
    money,
    type CheckoutState,
    type Quote,
  } from "./checkout-state.svelte";
  import type { PaymentConfig } from "./payment-config";

  let {
    co,
    quote,
    walletBalance,
    flags,
    config = { live: {}, rules: {} },
  }: {
    co: CheckoutState;
    quote: Quote | null;
    walletBalance: number | null;
    flags: Record<string, boolean>;
    config?: PaymentConfig;
  } = $props();

  const walletShort = $derived(
    walletBalance !== null &&
      quote != null &&
      Math.round(walletBalance * 100) < quote.total,
  );

  const methods = $derived.by(() => {
    const all = [
      {
        id: "CASH_ON_DELIVERY",
        flag: "cod_enabled",
        online: false,
        rule: ["cod"],
        live: [] as string[],
        title: t("cash_on_delivery"),
        desc: t("cod_desc"),
        icon: Banknote,
      },
      {
        id: "WALLET",
        flag: "wallet_enabled",
        online: false,
        rule: ["wallet"],
        live: [] as string[],
        title: t("co_wallet_title"),
        desc:
          walletBalance !== null
            ? t("co_wallet_balance", {
                amount: money(Math.round(walletBalance * 100), quote?.currency ?? country.current.currency),
              })
            : t("co_wallet_desc"),
        icon: Wallet,
      },
      {
        id: "BKASH",
        flag: "bkash_enabled",
        online: true,
        rule: ["bkash"],
        live: ["bkash"],
        title: "bKash",
        desc: t("co_bkash_desc"),
        icon: Smartphone,
      },
      {
        id: "NAGAD",
        flag: "nagad_enabled",
        online: true,
        rule: ["nagad"],
        live: ["nagad"],
        title: "Nagad",
        desc: t("co_nagad_desc"),
        icon: Smartphone,
      },
      {
        id: "CARD",
        flag: "sslcommerz_enabled",
        online: true,
        rule: ["sslcommerz", "card"],
        live: ["sslcommerz", "card"],
        title: "Visa / Mastercard",
        desc: t("co_card_desc"),
        icon: CreditCard,
      },
      {
        id: "STRIPE",
        flag: "stripe_enabled",
        online: true,
        rule: ["stripe"],
        live: ["stripe"],
        title: "Credit / Debit Card (Stripe)",
        desc: "Visa, Mastercard, Amex (International)",
        icon: CreditCard,
      },
      {
        id: "APPLE_PAY",
        flag: "apple_pay_enabled",
        online: true,
        rule: ["apple_pay"],
        live: ["apple_pay"],
        title: "Apple Pay",
        desc: "Fast checkout with Apple Pay",
        icon: Smartphone,
      },
      {
        id: "GOOGLE_PAY",
        flag: "google_pay_enabled",
        online: true,
        rule: ["google_pay"],
        live: ["google_pay"],
        title: "Google Pay",
        desc: "Fast checkout with Google Pay",
        icon: Smartphone,
      },
    ].map((m, index) => {
      const rule = m.rule.map((k) => config.rules[k]).find(Boolean);
      return {
        ...m,
        rule,
        index,
        desc: rule?.fee_pct
          ? `${m.desc} · ${t("co_fee_pct", { pct: rule.fee_pct })}`
          : m.desc,
      };
    });
    const total = quote?.total;
    const countryMethods = country.current.config.payment_methods?.map((m) => m.toLowerCase());
    const allowed = quote?.payment_options_allowed?.map((m) => m.toLowerCase()) ?? countryMethods;
    return (
      all
        .filter((m) => flags[m.flag] !== false)
        // Online gateways show only once the admin has taken them live.
        .filter((m) => !m.online || m.live.some((k) => config.live[k] === true))
        .filter((m) => {
          if (total === undefined || !m.rule) return true;
          if (m.rule.max && total > m.rule.max) return false;
          if (m.rule.min && total < m.rule.min) return false;
          return true;
        })
        .filter((m) => {
          if (!allowed || allowed.length === 0) return true;
          const key = m.id === "CASH_ON_DELIVERY" ? "cod" : m.id.toLowerCase();
          return allowed.includes(key);
        })
        .sort(
          (a, b) =>
            (a.rule?.sort ?? 1000 + a.index) - (b.rule?.sort ?? 1000 + b.index),
        )
    );
  });

  // Never leave a disabled or unavailable method selected.
  $effect(() => {
    const usable = methods.filter((m) => !(m.id === "WALLET" && walletShort));
    untrack(() => {
      if (usable.length > 0 && !usable.some((m) => m.id === co.paymentMethod)) {
        co.paymentMethod = usable[0].id;
      }
    });
  });
</script>

<div class="space-y-6">
  <Card
    class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900"
  >
    <CardContent class="p-5 flex items-start justify-between gap-3">
      <div class="flex items-start gap-2.5 min-w-0">
        <MapPin class="w-4 h-4 mt-0.5 text-[#00EB79] shrink-0" />
        <div class="min-w-0">
          <div class="text-[11px] font-bold text-slate-500 dark:text-slate-400">
            {t("co_deliver_to")}
          </div>
          <div
            class="text-xs font-semibold text-slate-900 dark:text-white break-words"
          >
            {co.address}
          </div>
        </div>
      </div>
      <button
        type="button"
        onclick={() => (co.step = 2)}
        class="shrink-0 flex items-center gap-1 text-xs font-bold text-[#5B4DFF] hover:underline cursor-pointer"
      >
        <Pencil class="w-3 h-3" />{t("co_edit")}
      </button>
    </CardContent>
  </Card>

  <Card
    class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900"
  >
    <CardHeader class="p-6 border-b border-slate-100 dark:border-slate-800">
      <CardTitle
        class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2"
      >
        <Banknote class="w-4 h-4 text-[#00EB79]" />
        <span>{t("payment_method_title")}</span>
      </CardTitle>
    </CardHeader>
    <CardContent class="p-6 grid grid-cols-1 sm:grid-cols-2 gap-3">
      {#each methods as pm (pm.id)}
        {@const disabled = pm.id === "WALLET" && walletShort}
        <div class="space-y-1.5">
          <button
            type="button"
            {disabled}
            aria-pressed={co.paymentMethod === pm.id}
            onclick={() => (co.paymentMethod = pm.id)}
            class="w-full p-3.5 rounded-2xl border text-left transition-all flex items-center gap-3 {disabled
              ? 'opacity-50 cursor-not-allowed'
              : 'cursor-pointer'} {co.paymentMethod === pm.id
              ? 'bg-emerald-50 dark:bg-emerald-950/30 border-[#00EB79] shadow-xs'
              : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
          >
            <span
              class="w-9 h-9 rounded-xl bg-emerald-100/70 dark:bg-emerald-900/30 text-[#00B85F] flex items-center justify-center shrink-0"
            >
              <pm.icon class="w-4 h-4" />
            </span>
            <span class="min-w-0">
              <span
                class="block font-bold text-xs text-slate-900 dark:text-white truncate"
                >{pm.title}</span
              >
              <span
                class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5 truncate"
                >{pm.desc}</span
              >
            </span>
          </button>
          {#if disabled}
            <p
              class="text-[11px] text-amber-600 dark:text-amber-400 font-semibold px-1"
            >
              {t("co_wallet_insufficient")}
              <a href="/wallet" class="underline font-bold"
                >{t("co_wallet_link")}</a
              >
            </p>
          {/if}
        </div>
      {/each}
    </CardContent>
  </Card>
</div>
