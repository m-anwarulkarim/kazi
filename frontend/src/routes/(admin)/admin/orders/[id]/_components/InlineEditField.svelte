<script lang="ts">
  import { Pencil } from "lucide-svelte";
  import { i18n } from "$lib/i18n/index.svelte.js";

  interface Props {
    field: string;
    label: string;
    value: string;
    displayValue?: string;
    type?: "text" | "number";
    disabled?: boolean;
    valueClass?: string;
    onEditRequest: (field: string, label: string, oldValue: string, newValue: string) => void;
  }

  let {
    field,
    label,
    value,
    displayValue,
    type = "text",
    disabled = false,
    valueClass = "",
    onEditRequest,
  }: Props = $props();

  let editing = $state(false);
  let draft = $state("");
  let inputEl = $state<HTMLInputElement | null>(null);

  function startEdit() {
    if (disabled) return;
    draft = value;
    editing = true;
  }

  $effect(() => {
    if (editing && inputEl) {
      inputEl.focus();
      inputEl.select();
    }
  });

  function commit() {
    if (!editing) return;
    editing = false;
    const next = draft.trim();
    const prev = value.trim();
    if (next === "" || next === prev) return;
    onEditRequest(field, label, value, next);
  }

  function cancel() {
    editing = false;
    draft = value;
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === "Enter") {
      e.preventDefault();
      commit();
    } else if (e.key === "Escape") {
      e.preventDefault();
      cancel();
    }
  }
</script>

{#if editing}
  <input
    bind:this={inputEl}
    bind:value={draft}
    {type}
    step={type === "number" ? "0.01" : undefined}
    min={type === "number" ? "0" : undefined}
    inputmode={type === "number" ? "decimal" : undefined}
    onblur={commit}
    onkeydown={onKeydown}
    class="w-full px-2 py-1 rounded-lg border-2 border-[#5B4DFF] bg-white text-slate-900 outline-none ring-2 ring-[#5B4DFF]/20 {valueClass}"
  />
{:else}
  <button
    type="button"
    ondblclick={startEdit}
    disabled={disabled}
    title={disabled ? undefined : (i18n.isBangla ? 'এডিট করতে ডাবল-ক্লিক করুন' : 'Double-click to edit')}
    class="group inline-flex items-center gap-1.5 text-left rounded-lg px-1 -mx-1 {disabled
      ? 'cursor-default'
      : 'cursor-text hover:bg-[#5B4DFF]/5'} {valueClass}"
  >
    <span>{displayValue ?? value ?? '—'}</span>
    {#if !disabled}
      <Pencil class="w-3 h-3 text-slate-300 group-hover:text-[#5B4DFF] shrink-0 opacity-0 group-hover:opacity-100 transition-opacity" />
    {/if}
  </button>
{/if}
