<script lang="ts">
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { formatNumber, i18n, t } from "$lib/i18n/index.svelte.js";
</script>

<!-- ========================================== -->
<!-- 9. RAPPI 3-STEP ORDERING PROCESS GUIDE     -->
<!-- ========================================== -->
<section class="text-center space-y-6 sm:space-y-8">
  <div class="max-w-xl mx-auto space-y-2">
    <Badge
      variant="outline"
      class="border-violet-500/30 text-violet-600 dark:text-violet-400 bg-violet-500/10 text-xs font-bold"
    >
      {i18n.isBangla ? "সহজ ৩টি ধাপ" : "Easy 3 Steps"}
    </Badge>
    <h2
      class="text-2xl font-black text-slate-900 dark:text-white tracking-tight"
    >
      {t("how_it_works")}
    </h2>
    <p class="text-xs text-slate-500 dark:text-slate-400">
      {i18n.isBangla
        ? "অর্ডার থেকে শুরু করে গরম খাবার পাওয়া পর্যন্ত নিখুঁত ও সুরক্ষিত প্রক্রিয়া"
        : "Seamless & secure process from ordering to hot delivery"}
    </p>
  </div>

  <div class="grid grid-cols-1 md:grid-cols-3 gap-4 sm:gap-6 relative">
    <!-- Step 1 -->
    <div
      class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
    >
      <div
        class="w-10 h-10 rounded-xl bg-gradient-to-br from-violet-600 to-violet-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(139,92,246,0.3)]"
      >
        {formatNumber(1)}
      </div>
      <h3 class="font-black text-sm text-slate-900 dark:text-white">
        {t("step_1_title")}
      </h3>
      <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
        {t("step_1_desc")}
      </p>
    </div>

    <!-- Step 2 -->
    <div
      class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
    >
      <div
        class="w-10 h-10 rounded-xl bg-gradient-to-br from-cyan-600 to-cyan-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(34,211,238,0.3)]"
      >
        {formatNumber(2)}
      </div>
      <h3 class="font-black text-sm text-slate-900 dark:text-white">
        {t("step_2_title")}
      </h3>
      <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
        {t("step_2_desc")}
      </p>
    </div>

    <!-- Step 3 -->
    <div
      class="p-5 sm:p-6 rounded-2xl bg-white dark:bg-white/[0.04] dark:backdrop-blur-xl border border-slate-200 dark:border-white/[0.08] text-left space-y-3 hover:border-violet-400/30 shadow-xs hover:shadow-md dark:shadow-none dark:hover:shadow-[0_0_25px_rgba(139,92,246,0.1)] transition-all"
    >
      <div
        class="w-10 h-10 rounded-xl bg-gradient-to-br from-emerald-600 to-emerald-400 text-white font-black text-base flex items-center justify-center shadow-[0_0_15px_rgba(16,185,129,0.3)]"
      >
        {formatNumber(3)}
      </div>
      <h3 class="font-black text-sm text-slate-900 dark:text-white">
        {t("step_3_title")}
      </h3>
      <p class="text-xs text-slate-600 dark:text-slate-400 leading-relaxed">
        {t("step_3_desc")}
      </p>
    </div>
  </div>
</section>
