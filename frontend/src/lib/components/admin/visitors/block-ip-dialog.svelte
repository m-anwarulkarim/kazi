<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { t } from "$lib/i18n/index.svelte.js";

  interface Props {
    open: boolean;
    ip: string;
    unblock: boolean;
    busy: boolean;
    onConfirm: (reason: string) => void;
  }
  let { open = $bindable(), ip, unblock, busy, onConfirm }: Props = $props();
  let reason = $state("");
  $effect(() => { if (open) reason = ""; });
  const valid = $derived(unblock || reason.trim().length >= 3);
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="rounded-2xl p-6 sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>{unblock ? t("vis_unblock_title") : t("vis_block_title")}</Dialog.Title>
      <Dialog.Description>{unblock ? t("vis_unblock_desc", { ip }) : t("vis_block_desc", { ip })}</Dialog.Description>
    </Dialog.Header>
    {#if !unblock}
      <label class="mt-2 block text-xs font-semibold text-slate-700">
        {t("vis_reason")}
        <input type="text" bind:value={reason} maxlength={200} class="mt-1 h-10 w-full rounded-xl border border-slate-200 bg-slate-50 px-3 text-sm focus:bg-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30" placeholder={t("vis_reason_ph")} />
      </label>
    {/if}
    <Dialog.Footer class="mt-4 gap-2">
      <button type="button" class="cursor-pointer rounded-xl border border-slate-200 px-4 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50" onclick={() => (open = false)}>{t("vis_cancel")}</button>
      <button type="button" disabled={!valid || busy} onclick={() => onConfirm(reason.trim())}
        class="cursor-pointer rounded-xl px-4 py-2 text-sm font-semibold text-white disabled:opacity-50 {unblock ? 'bg-emerald-600 hover:bg-emerald-700' : 'bg-rose-600 hover:bg-rose-700'}">{unblock ? t("unblock") : t("block_ip")}</button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
