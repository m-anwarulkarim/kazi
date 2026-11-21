<script lang="ts">
  import { CheckCircle2, Copy, Check } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import {
    buildCustomerMessage,
    dialogTrap,
    type BookingSuccess,
  } from "../_lib/booking";
  import { formatBDTPlain } from "../_lib/helpers";

  let {
    open = $bindable(),
    result,
    onbookanother,
    onclose,
  }: {
    open?: boolean;
    result: BookingSuccess | null;
    onbookanother: () => void;
    onclose?: () => void;
  } = $props();

  let isBn = $derived(i18n.isBangla);
  let copiedKey = $state<string | null>(null);
  let copyFailed = $state(false);
  let timer: ReturnType<typeof setTimeout> | null = null;

  async function copy(key: string, text: string) {
    copyFailed = false;
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      try {
        const ta = document.createElement("textarea");
        ta.value = text;
        ta.style.position = "fixed";
        ta.style.opacity = "0";
        document.body.appendChild(ta);
        ta.select();
        const ok = document.execCommand("copy");
        ta.remove();
        if (!ok) throw new Error("copy failed");
      } catch {
        copyFailed = true;
        return;
      }
    }
    copiedKey = key;
    if (timer) clearTimeout(timer);
    timer = setTimeout(() => (copiedKey = null), 2000);
  }

  function close() {
    open = false;
    onclose?.();
  }

  function another() {
    open = false;
    onbookanother();
  }

  let message = $derived(result ? buildCustomerMessage(result, isBn) : "");
  const t = (en: string, bn: string) => (isBn ? bn : en);
</script>

{#if open && result}
  <div
    class="fixed inset-0 z-[60] flex items-end sm:items-center justify-center sm:p-4"
  >
    <div
      class="absolute inset-0 bg-black/50 backdrop-blur-xs"
      aria-hidden="true"
    ></div>
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="book-success-title"
      tabindex="-1"
      use:dialogTrap={{ onEscape: close }}
      class="relative z-10 w-full sm:max-w-md h-full sm:h-auto max-h-full sm:max-h-[92vh] overflow-y-auto bg-white dark:bg-slate-900 sm:rounded-3xl border border-slate-200 dark:border-slate-800 shadow-2xl p-5 space-y-4 text-xs"
    >
      <div class="flex items-start gap-3" aria-live="polite">
        <CheckCircle2 class="w-8 h-8 text-emerald-500 shrink-0" />
        <div class="min-w-0">
          <h2
            id="book-success-title"
            class="text-base font-black text-slate-900 dark:text-white"
          >
            {result.kind === "ride"
              ? t("Ride booked", "রাইড বুক হয়েছে")
              : t("Parcel booked", "পার্সেল বুক হয়েছে")}
          </h2>
          <p class="text-slate-500 dark:text-slate-400">
            {t(
              "Share the codes below with the customer.",
              "নিচের কোডগুলো কাস্টমারকে জানান।",
            )}
          </p>
        </div>
      </div>

      <dl
        class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1.5 rounded-2xl bg-slate-50 dark:bg-slate-800/60 p-3"
      >
        {#if result.ref}
          <dt class="font-bold text-slate-500 dark:text-slate-400">
            {result.kind === "parcel"
              ? t("Tracking code", "ট্র্যাকিং কোড")
              : t("Booking ref", "বুকিং রেফ")}
          </dt>
          <dd
            class="font-mono font-black text-slate-900 dark:text-white break-all"
          >
            {result.ref}
            <button
              type="button"
              class="ml-1 inline-flex align-middle text-slate-400 hover:text-[#5B4DFF] cursor-pointer"
              aria-label={t("Copy reference", "রেফারেন্স কপি করুন")}
              onclick={() => copy("ref", result.ref)}
            >
              {#if copiedKey === "ref"}<Check
                  class="w-3.5 h-3.5 text-emerald-500"
                />{:else}<Copy class="w-3.5 h-3.5" />{/if}
            </button>
          </dd>
        {/if}
        <dt class="font-bold text-slate-500 dark:text-slate-400">
          {t("Customer", "কাস্টমার")}
        </dt>
        <dd class="font-bold text-slate-900 dark:text-white">
          {result.customerName || "—"}
          {#if result.customerPhone}<span
              class="font-mono font-normal text-slate-500 dark:text-slate-400"
            >
              · {result.customerPhone}</span
            >{/if}
          {#if result.registered === false}
            <span
              class="ml-1 px-1.5 py-0.5 rounded-md bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300 text-[10px] font-bold"
              >{t("New guest", "নতুন গেস্ট")}</span
            >
          {/if}
        </dd>
        {#if result.fareBdt !== null}
          <dt class="font-bold text-slate-500 dark:text-slate-400">
            {result.kind === "ride"
              ? t("Fare", "ভাড়া")
              : t("Delivery fee", "ডেলিভারি ফি")}
          </dt>
          <dd
            class="font-black font-mono text-emerald-700 dark:text-emerald-300"
          >
            {formatBDTPlain(result.fareBdt)}
          </dd>
        {/if}
        <dt class="font-bold text-slate-500 dark:text-slate-400">
          {t("Rider", "রাইডার")}
        </dt>
        <dd class="font-bold text-slate-900 dark:text-white">
          {result.driverName ||
            t("Not assigned yet (auto queue)", "এখনো অ্যাসাইন হয়নি (অটো কিউ)")}
        </dd>
      </dl>

      {#if result.codes.length > 0}
        <ul class="space-y-2" aria-label={t("Codes", "কোড")}>
          {#each result.codes as c (c.key)}
            <li
              class="flex items-center justify-between gap-3 rounded-2xl border border-indigo-200 dark:border-indigo-900 bg-indigo-50/60 dark:bg-indigo-950/40 px-3 py-2"
            >
              <div>
                <p
                  class="text-[10px] font-bold uppercase text-indigo-700 dark:text-indigo-300"
                >
                  {isBn ? c.labelBn : c.labelEn}
                </p>
                <p
                  class="text-2xl font-black font-mono tracking-[0.2em] text-slate-900 dark:text-white"
                >
                  {c.value}
                </p>
              </div>
              <button
                type="button"
                onclick={() => copy(c.key, c.value)}
                class="inline-flex items-center gap-1 h-9 px-3 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer"
                aria-label={t(`Copy ${c.labelEn}`, `${c.labelBn} কপি করুন`)}
              >
                {#if copiedKey === c.key}<Check
                    class="w-4 h-4 text-emerald-500"
                  />
                  {t("Copied", "কপি হয়েছে")}{:else}<Copy class="w-4 h-4" />
                  {t("Copy", "কপি")}{/if}
              </button>
            </li>
          {/each}
        </ul>
      {/if}

      <div class="space-y-1.5">
        <p class="font-bold text-slate-600 dark:text-slate-400">
          {t("Message for customer", "কাস্টমারের জন্য বার্তা")}
        </p>
        <pre
          class="whitespace-pre-wrap rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 p-3 font-sans text-slate-800 dark:text-slate-200 select-all">{message}</pre>
        <button
          type="button"
          onclick={() => copy("all", message)}
          class="w-full h-10 rounded-xl border border-[#5B4DFF] text-[#5B4DFF] font-black hover:bg-[#5B4DFF]/10 cursor-pointer inline-flex items-center justify-center gap-1.5"
        >
          {#if copiedKey === "all"}<Check class="w-4 h-4" />
            {t("Copied", "কপি হয়েছে")}{:else}<Copy class="w-4 h-4" />
            {t(
              "Copy all message for customer",
              "কাস্টমারের জন্য পুরো বার্তা কপি করুন",
            )}{/if}
        </button>
      </div>

      <p class="min-h-4 text-[11px]" role="status" aria-live="polite">
        {#if copyFailed}
          <span class="text-rose-600 dark:text-rose-400"
            >{t(
              "Copy is blocked in this browser; select the text and copy manually.",
              "এই ব্রাউজারে কপি বন্ধ; লেখাটি সিলেক্ট করে নিজে কপি করুন।",
            )}</span
          >
        {:else if copiedKey}
          <span class="text-emerald-600 dark:text-emerald-400"
            >{t("Copied to clipboard", "ক্লিপবোর্ডে কপি হয়েছে")}</span
          >
        {/if}
      </p>

      <div class="flex gap-2">
        <button
          type="button"
          onclick={another}
          class="flex-1 h-10 rounded-xl border border-slate-200 dark:border-slate-700 font-bold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
        >
          {t("Book another", "আরেকটি বুক করুন")}
        </button>
        <button
          type="button"
          data-autofocus
          onclick={close}
          class="flex-1 h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white font-black cursor-pointer"
        >
          {t("Close", "বন্ধ করুন")}
        </button>
      </div>
    </div>
  </div>
{/if}
