<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import { RefreshCw, Trash2 } from "lucide-svelte";

  let { deleteTarget, deletingRider, closeDeleteModal, confirmDeleteRider }: { deleteTarget: any; deletingRider: any; closeDeleteModal: any; confirmDeleteRider: any } = $props();
</script>

{#if deleteTarget}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4"
    role="alertdialog"
    aria-modal="true"
    aria-labelledby="delete-rider-modal-title"
  >
    <button
      type="button"
      aria-label="Close modal"
      onclick={closeDeleteModal}
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
    ></button>

    <div
      class="relative z-10 w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl p-6 space-y-4"
    >
      <div class="flex items-start gap-3.5">
        <div
          class="w-11 h-11 rounded-2xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
        >
          <Trash2 class="w-5 h-5" />
        </div>
        <div class="space-y-1">
          <h3
            id="delete-rider-modal-title"
            class="text-base font-black text-slate-900 dark:text-white"
          >
            Delete rider?
          </h3>
          <p class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed">
            Are you sure you want to delete
            <strong class="text-slate-900 dark:text-white"
              >"{deleteTarget.user?.full_name || `Rider #${deleteTarget.id.slice(0, 6)}`}"</strong
            >? This is a soft-delete — the rider will no longer be able to log in or work in the app, and all active deliveries/rides will be released for other riders.
          </p>
        </div>
      </div>

      <div class="flex items-center justify-end gap-2.5 pt-2">
        <Button
          type="button"
          variant="outline"
          onclick={closeDeleteModal}
          disabled={deletingRider}
          class="rounded-xl h-9 px-4 text-xs font-bold border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-200 cursor-pointer"
        >
          Cancel
        </Button>
        <Button
          type="button"
          onclick={confirmDeleteRider}
          disabled={deletingRider}
          class="rounded-xl h-9 px-4 text-xs font-bold bg-rose-600 hover:bg-rose-700 text-white flex items-center gap-1.5 cursor-pointer"
        >
          {#if deletingRider}
            <RefreshCw class="w-3.5 h-3.5 animate-spin" />
            <span>Processing...</span>
          {:else}
            <Trash2 class="w-3.5 h-3.5" />
            <span>Yes, Delete</span>
          {/if}
        </Button>
      </div>
    </div>
  </div>
{/if}
