<script lang="ts">
  import { z } from "zod";
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { AlertTriangle, Ban, Loader2, ReceiptText, Users, Wallet } from "lucide-svelte";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import * as Field from "$lib/components/ui/field/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Textarea } from "$lib/components/ui/textarea/index.js";
  import { parseForm } from "$lib/validation/zod-form";

  /**
   * The only way the admin cancels a group order: it first shows what cancelling will do, then asks for a
   * reason. Opens while `groupOrderId` is set.
   */
  let {
    groupOrderId,
    onclose,
    ondone,
  }: {
    groupOrderId: string | null;
    onclose: () => void;
    ondone: () => void;
  } = $props();

  interface Preview {
    allowed: boolean;
    block_reason?: string;
    group_status: string;
    member_count: number;
    linked_order?: { order_number: string; status: string; payment_status: string; total_amount: number; currency: string };
    cancels_linked_order: boolean;
    refund_needed: boolean;
  }

  const isBn = $derived(i18n.isBangla);

  let preview = $state<Preview | null>(null);
  let loadError = $state("");
  let reason = $state("");
  let reasonError = $state("");
  let saving = $state(false);

  $effect(() => {
    const id = groupOrderId;
    if (!id) return;
    preview = null;
    loadError = "";
    reason = "";
    reasonError = "";
    void loadPreview(id);
  });

  async function loadPreview(id: string) {
    try {
      const res = await api.get<Preview>(`/admin/group-orders/${id}/cancel-preview`);
      if (id !== groupOrderId) return; // another row was opened meanwhile
      if (res.success && res.data) preview = res.data;
      else loadError = res.error || res.message || (isBn ? "তথ্য আনা যায়নি" : "Could not load details");
    } catch {
      loadError = isBn ? "তথ্য আনা যায়নি" : "Could not load details";
    }
  }

  async function confirm() {
    const parsed = parseForm(
      z.object({
        reason: z
          .string()
          .trim()
          .min(3, isBn ? "কমপক্ষে ৩ অক্ষরে কারণ লিখুন" : "Write a reason of at least 3 characters")
          .max(500, isBn ? "কারণ ৫০০ অক্ষরের বেশি হবে না" : "The reason must be 500 characters or fewer"),
      }),
      { reason },
    );
    reasonError = parsed.errors.reason ?? "";
    if (!parsed.ok) {
      document.getElementById("cancel-reason")?.focus();
      return;
    }
    saving = true;
    try {
      const res = await api.post(`/admin/group-orders/${groupOrderId}/cancel`, { reason: parsed.data.reason });
      if (!res.success) {
        toast.error(res.error || res.message || (isBn ? "বাতিল করা যায়নি" : "Could not cancel"));
        return;
      }
      toast.success(isBn ? "গ্রুপ অর্ডার বাতিল করা হয়েছে" : "Group order cancelled");
      onclose();
      ondone();
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : isBn ? "বাতিল করা যায়নি" : "Could not cancel");
    } finally {
      saving = false;
    }
  }

  const blockText = $derived(
    preview?.block_reason === "order_in_progress"
      ? isBn
        ? "রেস্টুরেন্ট বা রাইডার এই অর্ডারে কাজ শুরু করে দিয়েছে, তাই এখান থেকে বাতিল করা যাবে না। অর্ডার পেজ থেকে ব্যবস্থা নিন।"
        : "The restaurant or rider is already working on this order, so it cannot be cancelled here. Handle it from the order page."
      : isBn
        ? "এই গ্রুপ অর্ডার ইতিমধ্যে শেষ বা বাতিল।"
        : "This group order is already completed or cancelled.",
  );
</script>

<Dialog.Root open={groupOrderId !== null} onOpenChange={(o) => { if (!o && !saving) onclose(); }}>
  <Dialog.Content class="max-w-md">
    <Dialog.Header>
      <Dialog.Title class="flex items-center gap-2">
        <Ban class="size-5 text-destructive" aria-hidden="true" />
        {isBn ? "গ্রুপ অর্ডার বাতিল করবেন?" : "Cancel this group order?"}
      </Dialog.Title>
      <Dialog.Description>{isBn ? "এটি ফেরানো যায় না।" : "This cannot be undone."}</Dialog.Description>
    </Dialog.Header>

    {#if loadError}
      <p class="rounded-lg bg-destructive/10 p-3 text-sm text-destructive" role="alert">{loadError}</p>
    {:else if !preview}
      <div class="flex justify-center py-8"><Loader2 class="size-6 animate-spin text-muted-foreground" /></div>
    {:else}
      <ul class="space-y-2 text-sm">
        <li class="flex items-center gap-2">
          <Users class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          {isBn ? `${preview.member_count} জন সদস্য নোটিফিকেশন পাবে` : `${preview.member_count} members will be notified`}
        </li>
        {#if preview.linked_order}
          <li class="flex items-start gap-2">
            <ReceiptText class="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            <span>
              {isBn ? "যুক্ত অর্ডার" : "Linked order"}
              <span class="font-mono font-bold">{preview.linked_order.order_number}</span>
              ({preview.linked_order.status}) · {i18n.formatMinorPrice(preview.linked_order.total_amount, preview.linked_order.currency)}
              {#if preview.cancels_linked_order}
                <span class="block font-semibold text-destructive">{isBn ? "এই অর্ডারটাও বাতিল হবে" : "This order will be cancelled too"}</span>
              {/if}
            </span>
          </li>
        {/if}
        {#if preview.refund_needed}
          <li class="flex items-start gap-2 rounded-lg bg-amber-500/10 p-3 text-amber-700 dark:text-amber-400">
            <Wallet class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            {isBn
              ? "টাকা দেওয়া আছে। টাকা নিজে থেকে ফেরত যাবে না; রিফান্ড অনুমোদনের তালিকায় একটা দাবি জমা হবে।"
              : "This order is paid. No money moves now; a refund claim is added to the approval queue."}
          </li>
        {/if}
      </ul>

      {#if preview.allowed}
        <Field.Field data-invalid={reasonError ? "true" : undefined}>
          <Field.Label for="cancel-reason">{isBn ? "বাতিলের কারণ" : "Reason for cancelling"} <span class="text-destructive">*</span></Field.Label>
          <Textarea id="cancel-reason" bind:value={reason} rows={3} maxlength={500} aria-invalid={reasonError ? "true" : undefined} placeholder={isBn ? "সদস্যরা এই কারণ দেখতে পাবে" : "Members will see this reason"} />
          {#if reasonError}<Field.Error id="cancel-reason-err" errors={[{ message: reasonError }]} />{/if}
        </Field.Field>
      {:else}
        <p class="flex items-start gap-2 rounded-lg bg-destructive/10 p-3 text-sm text-destructive" role="alert">
          <AlertTriangle class="mt-0.5 size-4 shrink-0" aria-hidden="true" />{blockText}
        </p>
      {/if}
    {/if}

    <Dialog.Footer>
      <Button variant="outline" onclick={onclose} disabled={saving}>{isBn ? "ফিরে যান" : "Keep it"}</Button>
      {#if preview?.allowed}
        <Button variant="destructive" onclick={confirm} disabled={saving}>
          {#if saving}<Loader2 class="animate-spin" />{:else}<Ban />{/if}
          <span>{isBn ? "বাতিল করুন" : "Cancel order"}</span>
        </Button>
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
