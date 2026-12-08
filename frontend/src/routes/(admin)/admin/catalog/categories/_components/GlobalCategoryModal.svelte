<script lang="ts">
  import { t } from "$lib/i18n/index.svelte.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { Switch } from "$lib/components/ui/switch/index.js";
  import { RefreshCw, Globe, X, Save, Tag, ChevronRight } from "lucide-svelte";
  import type { GlobalCategoryItem } from "../_lib/types.js";

  let { globalModalOpen, globalModalMode, globalSaving, gName = $bindable(), gNameBn = $bindable(), gSlug = $bindable(), gIconUrl = $bindable(), gSortOrder = $bindable(), gIsActive = $bindable(), gPreviewError = $bindable(), gParentId = $bindable(), parentOptions, editingGlobalId, closeGlobalModal, handleGlobalNameInput, handleGlobalSlugInput, handleSaveGlobalCategory }: {
    globalModalOpen: boolean;
    globalModalMode: 'create' | 'edit';
    globalSaving: boolean;
    gName: string;
    gNameBn: string;
    gSlug: string;
    gIconUrl: string;
    gSortOrder: number;
    gIsActive: boolean;
    gPreviewError: boolean;
    gParentId: string;
    parentOptions: GlobalCategoryItem[];
    editingGlobalId: string | null;
    closeGlobalModal: () => void;
    handleGlobalNameInput: (e: Event) => void;
    handleGlobalSlugInput: (e: Event) => void;
    handleSaveGlobalCategory: (e: Event) => void | Promise<void>;
  } = $props();

  function flattenForSelect(items: GlobalCategoryItem[], depth = 0, excludeId?: string | null): Array<{ id: string; label: string; depth: number }> {
    const result: Array<{ id: string; label: string; depth: number }> = [];
    for (const item of items) {
      if (excludeId && item.id === excludeId) continue;
      const prefix = depth > 0 ? "  ".repeat(depth) + "└ " : "";
      result.push({ id: item.id, label: `${prefix}${item.name_bn || item.name}`, depth });
      if (item.children?.length) {
        result.push(...flattenForSelect(item.children, depth + 1, excludeId));
      }
    }
    return result;
  }

  let selectableParents = $derived(flattenForSelect(parentOptions, 0, editingGlobalId));
</script>

{#if globalModalOpen}
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <button
      type="button"
      aria-label="Close modal"
      class="fixed inset-0 bg-slate-950/60 backdrop-blur-xs cursor-default"
      onclick={closeGlobalModal}
    ></button>

    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="global-modal-title"
      class="relative z-10 w-full max-w-lg rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-2xl overflow-hidden max-h-[92vh] flex flex-col"
    >
      <!-- Modal Header -->
      <div
        class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between"
      >
        <div class="flex items-center gap-2.5">
          <div
            class="w-9 h-9 rounded-xl bg-[#5B4DFF]/10 dark:bg-indigo-500/20 text-[#5B4DFF] dark:text-indigo-300 flex items-center justify-center"
          >
            <Globe class="w-4 h-4" />
          </div>
          <div>
            <h2
              id="global-modal-title"
              class="text-sm font-black text-slate-900 dark:text-slate-100"
            >
              {globalModalMode === "create"
                ? "New Global Homepage Category"
                : "Edit Global Category"}
            </h2>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              Shown on homepage and store discovery filters
            </p>
          </div>
        </div>

        <button
          type="button"
          onclick={closeGlobalModal}
          aria-label="Close"
          class="w-8 h-8 rounded-xl flex items-center justify-center text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors cursor-pointer"
        >
          <X class="w-4 h-4" />
        </button>
      </div>

      <!-- Modal Body Form -->
      <form
        onsubmit={handleSaveGlobalCategory}
        class="p-6 space-y-4 overflow-y-auto"
      >
        <div>
          <label
            for="g-name"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
          >
            Name *
          </label>
          <Input
            id="g-name"
            bind:value={gName}
            oninput={handleGlobalNameInput}
            placeholder="e.g. Bengali, Biryani, Pharmacy"
            class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold focus-visible:ring-[#5B4DFF]"
            required
          />
        </div>

        {#if selectableParents.length > 0}
          <div>
            <label
              for="g-parent"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              <ChevronRight class="w-3.5 h-3.5 inline -mt-0.5 mr-0.5" />
              Parent Category
            </label>
            <select
              id="g-parent"
              bind:value={gParentId}
              class="w-full h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-semibold px-3 focus:ring-2 focus:ring-[#5B4DFF] focus:outline-none"
            >
              <option value="">— Root Level (No Parent) —</option>
              {#each selectableParents as opt (opt.id)}
                <option value={opt.id}>{opt.label}</option>
              {/each}
            </select>
            <span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
              Select a parent to nest as a sub-category
            </span>
          </div>
        {/if}

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="sm:col-span-2">
            <label
              for="g-slug"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              URL Slug
            </label>
            <Input
              id="g-slug"
              bind:value={gSlug}
              oninput={handleGlobalSlugInput}
              placeholder="e.g. bengali-food"
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-semibold focus-visible:ring-[#5B4DFF]"
            />
            <span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
              Auto-generated from name; edit if needed
            </span>
          </div>

          <div>
            <label
              for="g-sort"
              class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
            >
              Sort Order
            </label>
            <Input
              id="g-sort"
              type="number"
              min="0"
              bind:value={gSortOrder}
              class="h-10 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-mono font-bold focus-visible:ring-[#5B4DFF]"
            />
            <span class="text-[10px] text-slate-400 dark:text-slate-500 mt-1 block">
              Lower numbers appear first
            </span>
          </div>
        </div>

        <div>
          <label
            for="g-icon"
            class="text-xs font-bold text-slate-700 dark:text-slate-300 block mb-1.5"
          >
            Icon URL
          </label>
          <div class="flex items-center gap-3">
            <Input
              id="g-icon"
              bind:value={gIconUrl}
              oninput={() => (gPreviewError = false)}
              placeholder="https://example.com/icons/biryani.png"
              class="h-10 flex-1 rounded-xl bg-slate-50 dark:bg-slate-800/70 border-slate-200 dark:border-slate-700 text-slate-900 dark:text-slate-100 text-xs font-medium focus-visible:ring-[#5B4DFF]"
            />
            <div
              class="w-10 h-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 flex items-center justify-center shrink-0 overflow-hidden text-slate-400"
            >
              {#if gIconUrl.trim() && !gPreviewError}
                <img
                  src={gIconUrl.trim()}
                  alt="Icon preview"
                  class="w-full h-full object-cover"
                  onerror={() => (gPreviewError = true)}
                />
              {:else}
                <Tag class="w-4 h-4" />
              {/if}
            </div>
          </div>
        </div>

        <div
          class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between"
        >
          <div>
            <p class="text-xs font-bold text-slate-800 dark:text-slate-200">
              Keep Active on Homepage
            </p>
            <p class="text-[11px] text-slate-400 dark:text-slate-500">
              {gIsActive
                ? "Visible on customer homepage"
                : "Temporarily hidden from homepage"}
            </p>
          </div>
          <Switch bind:checked={gIsActive} />
        </div>

        <div
          class="flex items-center justify-end gap-2.5 pt-3 border-t border-slate-100 dark:border-slate-800"
        >
          <Button
            type="button"
            variant="outline"
            onclick={closeGlobalModal}
            disabled={globalSaving}
            class="rounded-xl border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 h-10 px-4 text-xs font-bold cursor-pointer"
          >
            Cancel
          </Button>
          <Button
            type="submit"
            disabled={globalSaving}
            class="rounded-xl bg-[#5B4DFF] hover:bg-[#4838F5] text-white h-10 px-5 text-xs font-bold shadow-sm shadow-[#5B4DFF]/25 flex items-center gap-1.5 cursor-pointer"
          >
            {#if globalSaving}
              <RefreshCw class="w-3.5 h-3.5 animate-spin" />
              <span>Saving...</span>
            {:else}
              <Save class="w-3.5 h-3.5" />
              <span>
                {globalModalMode === "create"
                  ? "Create Category"
                  : "Save Changes"}
              </span>
            {/if}
          </Button>
        </div>
      </form>
    </div>
  </div>
{/if}
