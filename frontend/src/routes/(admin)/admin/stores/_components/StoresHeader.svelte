<script lang="ts">
  import { t } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Store, RefreshCw, Plus, FileText } from "lucide-svelte";

  let { loading, loadAllData, openCreateModal }: { loading: any; loadAllData: any; openCreateModal: any } = $props();
</script>

<!-- Page Header -->
<div
  class="flex flex-col md:flex-row md:items-center md:justify-between gap-4 pb-4 border-b border-slate-200/80 dark:border-slate-800"
>
  <div class="flex items-start gap-3">
    <div
      class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 flex items-center justify-center text-white shadow-sm shadow-[#5B4DFF]/30 shrink-0"
    >
      <Store class="w-5 h-5" />
    </div>
    <div>
      <h1
        class="text-2xl lg:text-3xl font-black text-slate-900 dark:text-white tracking-tight"
      >
        {t("admin_stores_title")}
      </h1>
      <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-0.5">
        {t("admin_stores_subtitle")}
      </p>
    </div>
  </div>

  <div class="flex flex-wrap items-center gap-2.5">
    <a href="/admin/merchant-applications">
      <Button
        variant="outline"
        class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 cursor-pointer"
      >
        <FileText class="w-4 h-4 text-[#5B4DFF] dark:text-violet-400" />
        <span>আবেদনপত্র</span>
      </Button>
    </a>

    <Button
      variant="outline"
      class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 hover:bg-slate-50 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-3.5 text-xs font-bold flex items-center gap-2 cursor-pointer"
      onclick={loadAllData}
      disabled={loading}
    >
      <RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
      <span>রিফ্রেশ</span>
    </Button>

    <Button
      onclick={openCreateModal}
      class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/30 flex items-center gap-2 cursor-pointer active:scale-[0.98] transition-all"
    >
      <Plus class="w-4 h-4" />
      <span>+ নতুন স্টোর যোগ করুন</span>
    </Button>
  </div>
</div>
