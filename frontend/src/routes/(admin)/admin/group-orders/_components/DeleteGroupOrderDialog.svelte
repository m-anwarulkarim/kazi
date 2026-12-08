<script lang="ts">
  import { z } from "zod";
  import { api } from "$lib/api";
  import { i18n, t } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { Loader2, ShieldAlert, Trash2, Users } from "lucide-svelte";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import * as Field from "$lib/components/ui/field/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import { parseForm } from "$lib/validation/zod-form";

  /**
   * Soft-deletes a settled (cancelled/completed) group order: it moves to Trash and can be
   * restored later. Unlike cancel, there is nothing to preview — the row data the list already
   * has is enough — so this opens instantly with no loading spinner.
   */
  let {
    groupOrderId,
    shareCode,
    memberCount,
    onclose,
    ondone,
  }: {
    groupOrderId: string | null;
    shareCode: string;
    memberCount: number;
    onclose: () => void;
    ondone: () => void;
  } = $props();

  const isBn = $derived(i18n.isBangla);
  const tr = (bn: string, en: string) => (isBn ? bn : en);

  let reason = $state("");
  let reasonError = $state("");
  let saving = $state(false);

  $effect(() => {
    void groupOrderId; // reset the form whenever a different row opens
    reason = "";
    reasonError = "";
  });

  async function confirm() {
    const parsed = parseForm(
      z.object({
        reason: z
          .string()
          .trim()
          .min(3, t("ui_write_a_reason_of_at_least_3_characters"))
          .max(500, t("ui_the_reason_must_be_500_characters_or_fewer")),
      }),
      { reason },
    );
    reasonError = parsed.errors.reason ?? "";
    if (!parsed.ok) {
      document.getElementById("delete-reason")?.focus();
      return;
    }
    saving = true;
    try {
      const res = await api.delete(`/admin/group-orders/${groupOrderId}`, { reason: parsed.data.reason });
      if (!res.success) {
        toast.error(res.error || res.message || tr("ডিলিট করা যায়নি", "Could not delete"));
        return;
      }
      toast.success(tr("গ্রুপ অর্ডার ট্র্যাশে পাঠানো হয়েছে", "Group order moved to trash"));
      onclose();
      ondone();
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : tr("ডিলিট করা যায়নি", "Could not delete"));
    } finally {
      saving = false;
    }
  }
</script>

<Dialog.Root open={groupOrderId !== null} onOpenChange={(o) => { if (!o && !saving) onclose(); }}>
  <Dialog.Content class="max-w-md">
    <Dialog.Header>
      <Dialog.Title class="flex items-center gap-2">
        <Trash2 class="size-5 text-destructive" aria-hidden="true" />
        {tr("গ্রুপ অর্ডার ডিলিট করুন", "Delete this group order")}
      </Dialog.Title>
      <Dialog.Description>
        {tr("এটি ট্র্যাশে যাবে — পরে ৩০ দিনের মধ্যে ফিরিয়ে আনা যাবে।", "It moves to Trash — you can restore it within 30 days.")}
      </Dialog.Description>
    </Dialog.Header>

    <ul class="space-y-2 text-sm">
      <li class="flex items-center gap-2">
        <span class="rounded bg-muted px-1.5 py-0.5 font-mono text-xs font-semibold">{shareCode}</span>
      </li>
      <li class="flex items-center gap-2 text-muted-foreground">
        <Users class="size-4 shrink-0" aria-hidden="true" />
        {tr(`${memberCount} জন সদস্য ছিল`, `${memberCount} member${memberCount === 1 ? "" : "s"} were in this group`)}
      </li>
      <li class="flex items-start gap-2 rounded-lg bg-amber-500/10 p-3 text-amber-700 dark:text-amber-400">
        <ShieldAlert class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
        {tr(
          "এই অ্যাকশন লগ হবে এবং অন্য সুপার-অ্যাডমিনরা ট্র্যাশে এটি দেখতে পাবেন।",
          "This action is logged and other super-admins will see it in Trash.",
        )}
      </li>
    </ul>

    <Field.Field data-invalid={reasonError ? "true" : undefined}>
      <Field.Label for="delete-reason">{tr("ডিলিট করার কারণ", "Reason for deleting")} <span class="text-destructive">*</span></Field.Label>
      <Textarea
        id="delete-reason"
        bind:value={reason}
        rows={3}
        maxlength={500}
        aria-invalid={reasonError ? "true" : undefined}
        placeholder={tr("যেমনঃ ডুপ্লিকেট এন্ট্রি, টেস্ট ডেটা...", "e.g. duplicate entry, test data...")}
      />
      {#if reasonError}<Field.Error id="delete-reason-err" errors={[{ message: reasonError }]} />{/if}
    </Field.Field>

    <Dialog.Footer>
      <Button variant="outline" onclick={onclose} disabled={saving}>{tr("বাতিল", "Cancel")}</Button>
      <Button variant="destructive" onclick={confirm} disabled={saving}>
        {#if saving}<Loader2 class="animate-spin" />{:else}<Trash2 />{/if}
        <span>{tr("ট্র্যাশে পাঠান", "Move to trash")}</span>
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
