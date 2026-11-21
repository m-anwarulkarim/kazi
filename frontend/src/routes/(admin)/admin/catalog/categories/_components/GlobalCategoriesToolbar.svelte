<script lang="ts">
  import { t } from "$lib/i18n/index.svelte.js";
  import { Card, CardContent } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Plus, Search, RefreshCw, X } from "lucide-svelte";

  let { loading, globalSearchQuery = $bindable(), globalStatusFilter = $bindable(), loadAllData, openCreateGlobalModal }: {
    loading: boolean;
    globalSearchQuery: string;
    globalStatusFilter: string;
    loadAllData: () => void;
    openCreateGlobalModal: () => void;
  } = $props();
</script>

<!-- Global Categories Toolbar -->
<Card
  class="rounded-2xl border-slate-200/90 dark:border-slate-800 shadow-2xs bg-white dark:bg-slate-900"
>
  <CardContent
    class="p-3.5 sm:p-4 flex flex-col md:flex-row items-stretch md:items-center gap-3"
  >
    <div class="relative flex-1">
      <Search
        class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
      />
      <Input
        bind:value={globalSearchQuery}
        placeholder="গ্লোবাল ক্যাটাগরি নাম, বাংলা নাম বা স্লাগ দিয়ে খুঁজুন..."
        class="pl-10 pr-9 h-10 bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 rounded-xl text-xs font-medium focus-visible:ring-[#5B4DFF]"
      />
      {#if globalSearchQuery}
        <button
          type="button"
          onclick={() => (globalSearchQuery = "")}
          aria-label="সার্চ মুছুন"
          class="absolute right-2.5 top-1/2 -translate-y-1/2 w-6 h-6 rounded-lg flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-200/70 dark:hover:bg-slate-700 transition-colors cursor-pointer"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      {/if}
    </div>

    <div class="w-full md:w-44">
      <select
        bind:value={globalStatusFilter}
        class="w-full h-10 px-3 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-200 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
      >
        <option value="ALL">{t("admin_filter_all_status")}</option>
        <option value="ACTIVE">{t("admin_filter_only_active")}</option>
        <option value="INACTIVE">{t("admin_filter_only_inactive")}</option>
      </select>
    </div>

    <div class="flex items-center gap-2">
      <Button
        variant="outline"
        size="icon"
        class="h-10 w-10 shrink-0 rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/70 hover:bg-slate-50 dark:hover:bg-slate-800 cursor-pointer"
        onclick={loadAllData}
        disabled={loading}
        title={t("refresh")}
      >
        <RefreshCw
          class="w-4 h-4 text-slate-600 dark:text-slate-300 {loading
            ? 'animate-spin text-[#5B4DFF]'
            : ''}"
        />
      </Button>

      <Button
        type="button"
        onclick={openCreateGlobalModal}
        class="bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl h-10 px-4 text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 flex items-center gap-1.5 cursor-pointer"
      >
        <Plus class="w-4 h-4" />
        <span>নতুন গ্লোবাল ক্যাটাগরি</span>
      </Button>
    </div>
  </CardContent>
</Card>
