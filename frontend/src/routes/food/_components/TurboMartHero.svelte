<script lang="ts">
  import { Store, Zap, ShoppingCart } from "lucide-svelte";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { userLocation } from "$lib/stores/location.svelte";

  interface Props {
    isMartMode: any;
  }

  let {
    isMartMode,
  }: Props = $props();
</script>

<!-- ========================================== -->
<!-- TURBO MART HERO BANNER (mart mode only)   -->
<!-- ========================================== -->
{#if isMartMode}
  <section
    class="rounded-3xl overflow-hidden relative p-6 sm:p-8 bg-white dark:bg-white/[0.04] backdrop-blur-2xl border border-slate-200/90 dark:border-white/[0.08] shadow-sm dark:shadow-none transition-all"
  >
    <div
      class="relative z-10 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
    >
      <div class="space-y-2.5">
        <div
          class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-emerald-500/10 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-400 text-xs font-bold backdrop-blur-md border border-emerald-500/25"
        >
          <Zap class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400" />
          <span>{t("turbo_mart_mode_active")}</span>
        </div>
        <div class="flex items-center gap-2.5 flex-wrap">
          <h2
            class="text-2xl sm:text-3xl font-black text-slate-900 dark:text-white leading-tight"
          >
            <Zap class="h-4 w-4" strokeWidth={2.4} aria-hidden="true" /> {t("turbo_mart")}
          </h2>
          <span
            class="text-[11px] font-black px-2.5 py-0.5 rounded-full bg-[#00EB79]/10 text-[#00EB79] border border-[#00EB79]/20"
          >
            {t("ten_mins")}
          </span>
        </div>
        <p
          class="text-slate-600 dark:text-slate-300 text-xs sm:text-sm font-medium max-w-md leading-relaxed"
        >
          {t("turbo_mart_sub")} —
          <span class="text-[#00EB79] font-bold"
            >{userLocation.areaName ||
              (i18n.locale === "bn"
                ? "আপনার এলাকায়"
                : "in your area")}</span
          >
        </p>
      </div>
      <div class="flex flex-col items-start sm:items-end gap-3 shrink-0">
        <div class="select-none"><ShoppingCart class="h-12 w-12" strokeWidth={1.6} aria-hidden="true" /></div>
        <a
          href="/food"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-slate-100 hover:bg-slate-200/80 dark:bg-white/[0.08] dark:hover:bg-white/[0.14] text-slate-800 dark:text-white font-bold text-xs transition-all border border-slate-200 dark:border-white/[0.1]"
        >
          <Store class="w-3.5 h-3.5 text-[#00EB79]" />
          {t("back_to_food")}
        </a>
      </div>
    </div>
  </section>
{/if}

