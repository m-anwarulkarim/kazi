<script lang="ts">
  import { ArrowRight, Pencil, RefreshCw, X } from "lucide-svelte";
  import { Button } from "$lib/components/ui/button/index.js";
  import { i18n, t } from "$lib/i18n/index.svelte.js";

  interface Props {
    show: boolean;
    label: string;
    oldValue: string;
    newValue: string;
    saving: boolean;
    onConfirm: () => Promise<void> | void;
    onCancel: () => void;
  }

  let {
    show = $bindable(false),
    label,
    oldValue,
    newValue,
    saving = false,
    onConfirm,
    onCancel,
  }: Props = $props();
</script>

{#if show}
  <div
    class="fixed inset-0 z-50 bg-slate-900/50 backdrop-blur-xs flex items-center justify-center p-4 animate-in fade-in duration-150"
    role="dialog"
    aria-modal="true"
    aria-labelledby="field-edit-modal-title"
  >
    <div
      class="bg-white rounded-2xl border border-slate-200 shadow-2xl max-w-sm w-full overflow-hidden animate-in zoom-in-95 duration-150"
    >
      <div class="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-xl flex items-center justify-center bg-[#5B4DFF]/10 text-[#5B4DFF]">
            <Pencil class="w-4 h-4" />
          </div>
          <h2 id="field-edit-modal-title" class="text-sm font-bold text-slate-900">
            {i18n.isBangla ? `${label} পরিবর্তন নিশ্চিত করুন` : `Confirm ${label} change`}
          </h2>
        </div>
        <button
          type="button"
          onclick={onCancel}
          disabled={saving}
          class="text-slate-400 hover:text-slate-600 p-1.5 rounded-lg hover:bg-slate-100 transition-colors"
          aria-label={t("cancel")}
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <div class="p-6 space-y-4">
        <div class="p-4 rounded-xl bg-slate-50 border border-slate-200/80 space-y-2.5">
          <div class="flex items-center justify-between gap-3">
            <span class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider shrink-0">
              {i18n.isBangla ? 'আগের মান' : 'Current'}
            </span>
            <span class="text-xs font-semibold text-slate-500 line-through truncate">{oldValue || '—'}</span>
          </div>
          <div class="flex items-center justify-center text-slate-300">
            <ArrowRight class="w-4 h-4" />
          </div>
          <div class="flex items-center justify-between gap-3">
            <span class="text-[11px] font-semibold text-slate-400 uppercase tracking-wider shrink-0">
              {i18n.isBangla ? 'নতুন মান' : 'New'}
            </span>
            <span class="text-sm font-bold text-[#5B4DFF] truncate">{newValue}</span>
          </div>
        </div>

        <p class="text-[11px] text-slate-500 leading-relaxed">
          {i18n.isBangla
            ? 'এই পরিবর্তনটি অ্যাডমিন অ্যাক্টিভিটি লগে রেকর্ড থাকবে।'
            : 'This change will be recorded in the admin activity log.'}
        </p>

        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            variant="outline"
            class="rounded-xl border-slate-200 text-xs h-9 px-4 font-semibold hover:bg-slate-50"
            onclick={onCancel}
            disabled={saving}
          >
            {t("cancel")}
          </Button>
          <Button
            class="rounded-xl text-xs h-9 px-4 font-bold shadow-xs bg-[#5B4DFF] hover:bg-[#4838F5] text-white flex items-center gap-1.5"
            onclick={onConfirm}
            disabled={saving}
          >
            {#if saving}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>{i18n.isBangla ? 'সেভ হচ্ছে...' : 'Saving...'}</span>
            {:else}
              <span>{i18n.isBangla ? 'নিশ্চিত করুন' : 'Confirm'}</span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
