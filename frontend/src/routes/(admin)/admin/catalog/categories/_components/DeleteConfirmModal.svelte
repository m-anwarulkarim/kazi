<script lang="ts">
  import { formatNumber } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { RefreshCw, AlertTriangle, Trash2 } from "lucide-svelte";

  import type { CategoryItem, GlobalCategoryItem } from "../_lib/types.js";

  let {
    deletingId,
    deleteTarget,
    closeDeleteModal,
    confirmDelete,
  }: {
    deletingId: string | null;
    deleteTarget:
      | { kind: "store"; item: CategoryItem }
      | { kind: "global"; item: GlobalCategoryItem }
      | null;
    closeDeleteModal: () => void;
    confirmDelete: () => void;
  } = $props();
</script>

{#if deleteTarget}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={closeDeleteModal}
    ></button>

    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="delete-modal-title"
      class="relative z-10 w-full max-w-md rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden"
    >
      <div class="p-6 space-y-4">
        <div class="flex items-start gap-3.5">
          <div
            class="w-11 h-11 rounded-2xl bg-rose-50 dark:bg-rose-500/15 text-rose-600 dark:text-rose-400 flex items-center justify-center shrink-0"
          >
            <AlertTriangle class="w-5 h-5" />
          </div>
          <div class="min-w-0 flex-1">
            <h2
              id="delete-modal-title"
              class="text-base font-black text-slate-900 dark:text-slate-100"
            >
              {deleteTarget.kind === "store"
                ? "Delete store category?"
                : "Delete global category?"}
            </h2>
            <p
              class="text-xs text-slate-500 dark:text-slate-400 mt-1 leading-relaxed"
            >
              Are you sure you want to delete
              <span class="font-bold text-slate-900 dark:text-slate-100">
                "{deleteTarget.item.name || deleteTarget.item.name_bn}"
              </span>? This action cannot be undone.
            </p>
          </div>
        </div>

        {#if deleteTarget.kind === "store" && deleteTarget.item.products && deleteTarget.item.products.length > 0}
          <div
            class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-3 text-xs text-amber-800 dark:text-amber-300 font-medium"
          >
            This category has <strong
              >{formatNumber(deleteTarget.item.products.length)} products</strong
            > linked to it. Deleting the category will safely move the products to Uncategorized without deleting any products.
          </div>
        {:else if deleteTarget.kind === "global" && deleteTarget.item.store_count > 0}
          <div
            class="rounded-xl bg-amber-50 dark:bg-amber-500/15 border border-amber-200 dark:border-amber-500/30 p-3 text-xs text-amber-800 dark:text-amber-300 font-medium"
          >
            Currently <strong
              >{formatNumber(deleteTarget.item.store_count)} stores</strong
            > are linked to this global category. Deleting it will remove it from the homepage filter.
          </div>
        {/if}

        <div class="flex items-center justify-end gap-2.5 pt-2">
          <Button
            type="button"
            variant="outline"
            onclick={closeDeleteModal}
            disabled={Boolean(deletingId)}
            class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-4 text-xs font-bold cursor-pointer"
          >
            Cancel
          </Button>
          <Button
            type="button"
            onclick={confirmDelete}
            disabled={Boolean(deletingId)}
            class="rounded-xl bg-rose-600 hover:bg-rose-700 text-white h-10 px-4 text-xs font-bold flex items-center gap-1.5 cursor-pointer"
          >
            {#if deletingId}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>Deleting...</span>
            {:else}
              <Trash2 class="w-3.5 h-3.5" />
              <span>Yes, Delete</span>
            {/if}
          </Button>
        </div>
      </div>
    </div>
  </div>
{/if}
