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
  import { Badge } from "$lib/components/ui/badge/index.js";
  import {
    MapPin,
    Banknote,
    CreditCard,
    Smartphone,
    Wallet,
    Pencil,
    Globe,
    Landmark,
    ShieldCheck,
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
        category: "local" as const,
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
        category: "local" as const,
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
        category: "local" as const,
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
        category: "local" as const,
        online: true,
        rule: ["nagad"],
        live: ["nagad"],
        title: "Nagad",
        desc: t("co_nagad_desc"),
        icon: Smartphone,
      },
      {
        id: "ROCKET",
        flag: "rocket_enabled",
        category: "local" as const,
        online: true,
        rule: ["rocket"],
        live: ["rocket"],
        title: "Rocket",
        desc: "DBBL Rocket Mobile Payment",
        icon: Smartphone,
      },
      {
        id: "CARD",
        flag: "sslcommerz_enabled",
        category: "local" as const,
        online: true,
        rule: ["sslcommerz", "card"],
        live: ["sslcommerz", "card"],
        title: "Visa / Mastercard (Local)",
        desc: t("co_card_desc"),
        icon: CreditCard,
      },
      {
        id: "STRIPE",
        flag: "stripe_enabled",
        category: "international" as const,
        online: true,
        rule: ["stripe"],
        live: ["stripe"],
        title: "Credit / Debit Card (Stripe)",
        desc: "Visa, Mastercard, Amex (Global)",
        icon: Globe,
      },
      {
        id: "PAYPAL",
        flag: "paypal_enabled",
        category: "international" as const,
        online: true,
        rule: ["paypal"],
        live: ["paypal"],
        title: "PayPal",
        desc: t("paypal_desc"),
        icon: Globe,
      },
      {
        id: "APPLE_PAY",
        flag: "apple_pay_enabled",
        category: "international" as const,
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
        category: "international" as const,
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
    const intlList = country.current.config.international_payment_methods?.map((m) => m.toLowerCase()) ?? [];
    const localList = country.current.config.local_payment_methods?.map((m) => m.toLowerCase()) ?? [];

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
        .map((m) => {
          const key = m.id === "CASH_ON_DELIVERY" ? "cod" : m.id.toLowerCase();
          let effectiveCategory: "local" | "international" = m.category;
          if (intlList.includes(key)) {
            effectiveCategory = "international";
          } else if (localList.includes(key)) {
            effectiveCategory = "local";
          }
          return {
            ...m,
            category: effectiveCategory,
          };
        })
        .sort(
          (a, b) =>
            (a.rule?.sort ?? 1000 + a.index) - (b.rule?.sort ?? 1000 + b.index),
        )
    );
  });

  const localMethods = $derived(methods.filter((m) => m.category === "local"));
  const internationalMethods = $derived(methods.filter((m) => m.category === "international"));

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
  <!-- Delivery Address Card -->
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
      <a
        href="/cart/delivery"
        class="shrink-0 flex items-center gap-1 text-xs font-bold text-[#5B4DFF] hover:underline cursor-pointer"
      >
        <Pencil class="w-3 h-3" />{t("co_edit")}
      </a>
    </CardContent>
  </Card>

  <!-- Local Payment Options Section -->
  {#if localMethods.length > 0}
    <Card
      class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden"
    >
      <CardHeader class="p-5 sm:p-6 border-b border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-800/20">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-2.5">
            <span class="w-8 h-8 rounded-xl bg-emerald-500/10 text-[#00B85F] flex items-center justify-center shrink-0">
              <Landmark class="w-4 h-4" />
            </span>
            <div>
              <CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                <span>{t("local_payment_methods")}</span>
              </CardTitle>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {t("local_payment_methods_desc")}
              </p>
            </div>
          </div>
          <Badge variant="outline" class="text-[10px] font-bold uppercase tracking-wider text-emerald-700 bg-emerald-50 dark:text-emerald-400 dark:bg-emerald-950/40 border-emerald-200/70">
            {country.current.code} Local
          </Badge>
        </div>
      </CardHeader>
      <CardContent class="p-5 sm:p-6 grid grid-cols-1 sm:grid-cols-2 gap-3">
        {#each localMethods as pm (pm.id)}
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
                ? 'bg-emerald-50 dark:bg-emerald-950/30 border-[#00EB79] shadow-xs ring-1 ring-[#00EB79]/50'
                : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
            >
              <span
                class="w-9 h-9 rounded-xl {co.paymentMethod === pm.id ? 'bg-[#00EB79] text-white shadow-xs' : 'bg-emerald-100/70 dark:bg-emerald-900/30 text-[#00B85F]'} flex items-center justify-center shrink-0 transition-colors"
              >
                <pm.icon class="w-4 h-4" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block font-bold text-xs text-slate-900 dark:text-white truncate">
                  {pm.title}
                </span>
                <span class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5 truncate">
                  {pm.desc}
                </span>
              </span>
              {#if co.paymentMethod === pm.id}
                <span class="w-2 h-2 rounded-full bg-[#00EB79] shrink-0"></span>
              {/if}
            </button>
            {#if disabled}
              <p class="text-[11px] text-amber-600 dark:text-amber-400 font-semibold px-1">
                {t("co_wallet_insufficient")}
                <a href="/wallet" class="underline font-bold">{t("co_wallet_link")}</a>
              </p>
            {/if}
          </div>
        {/each}
      </CardContent>
    </Card>
  {/if}

  <!-- International Payment Gateways Section -->
  {#if internationalMethods.length > 0}
    <Card
      class="rounded-3xl border-slate-200/80 shadow-xs bg-white dark:bg-slate-900 overflow-hidden"
    >
      <CardHeader class="p-5 sm:p-6 border-b border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-800/20">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-2.5">
            <span class="w-8 h-8 rounded-xl bg-indigo-500/10 text-indigo-600 dark:text-indigo-400 flex items-center justify-center shrink-0">
              <Globe class="w-4 h-4" />
            </span>
            <div>
              <CardTitle class="text-sm font-bold text-slate-900 dark:text-white flex items-center gap-2">
                <span>{t("international_payment_gateways")}</span>
              </CardTitle>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                {t("international_payment_gateways_desc")}
              </p>
            </div>
          </div>
          <Badge variant="outline" class="text-[10px] font-bold uppercase tracking-wider text-indigo-700 bg-indigo-50 dark:text-indigo-400 dark:bg-indigo-950/40 border-indigo-200/70">
            Global Gateway
          </Badge>
        </div>
      </CardHeader>
      <CardContent class="p-5 sm:p-6 grid grid-cols-1 sm:grid-cols-2 gap-3">
        {#each internationalMethods as pm (pm.id)}
          <div class="space-y-1.5">
            <button
              type="button"
              aria-pressed={co.paymentMethod === pm.id}
              onclick={() => (co.paymentMethod = pm.id)}
              class="w-full p-3.5 rounded-2xl border text-left transition-all flex items-center gap-3 cursor-pointer {co.paymentMethod === pm.id
                ? 'bg-indigo-50 dark:bg-indigo-950/30 border-indigo-500 shadow-xs ring-1 ring-indigo-500/50'
                : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-800'}"
            >
              <span
                class="w-9 h-9 rounded-xl {co.paymentMethod === pm.id ? 'bg-indigo-600 text-white shadow-xs' : 'bg-indigo-100/70 dark:bg-indigo-900/30 text-indigo-600 dark:text-indigo-400'} flex items-center justify-center shrink-0 transition-colors"
              >
                <pm.icon class="w-4 h-4" />
              </span>
              <span class="min-w-0 flex-1">
                <span class="block font-bold text-xs text-slate-900 dark:text-white truncate">
                  {pm.title}
                </span>
                <span class="block text-[10px] text-slate-500 dark:text-slate-400 mt-0.5 truncate">
                  {pm.desc}
                </span>
              </span>
              {#if co.paymentMethod === pm.id}
                <span class="w-2 h-2 rounded-full bg-indigo-600 shrink-0"></span>
              {/if}
            </button>
          </div>
        {/each}
      </CardContent>
    </Card>
  {/if}
</div>
