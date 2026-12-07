<script lang="ts">
  import { api } from "$lib/api";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import { toast } from "svelte-sonner";
  import { BellRing, History, Loader2, LockOpen, ReceiptText, ShieldCheck, UserPlus, Users, Wallet } from "lucide-svelte";
  import { Card, CardContent, CardHeader, CardTitle } from "$lib/components/ui/card/index.js";
  import { Button } from "$lib/components/ui/button/index.js";

  /** the history of one group order, plus the two things an admin can do to unstick it */
  let {
    groupOrderId,
    status,
    split,
    onchanged,
  }: {
    groupOrderId: string;
    status: string;
    split: string;
    onchanged: () => void;
  } = $props();

  interface TimelineEvent {
    at: string;
    kind: "created" | "joined" | "order" | "admin" | "payment";
    title: string;
    detail?: string;
  }

  const isBn = $derived(i18n.isBangla);
  const tr = (bn: string, en: string) => (isBn ? bn : en);

  let events = $state<TimelineEvent[]>([]);
  let loading = $state(true);
  let busy = $state<"" | "unlock" | "remind">("");

  const canUnlock = $derived(status === "locked");
  const canRemind = $derived(status === "submitted" && split !== "single");

  async function load(id: string) {
    loading = true;
    try {
      const res = await api.get<TimelineEvent[]>(`/admin/group-orders/${id}/timeline`);
      events = res.success && Array.isArray(res.data) ? res.data : [];
    } catch {
      events = [];
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void status; // a status change means new history
    void load(groupOrderId);
  });

  async function run(action: "unlock" | "remind") {
    busy = action;
    try {
      const res = await api.post<{ sent?: number }>(`/admin/group-orders/${groupOrderId}/${action}`, {});
      if (!res.success) {
        toast.error(res.error || res.message || tr("কাজটি করা যায়নি", "That did not work"));
        return;
      }
      toast.success(
        action === "unlock"
          ? tr("গ্রুপ অর্ডার আনলক হয়েছে", "Group order unlocked")
          : tr(`${res.data?.sent ?? 0} জনকে রিমাইন্ডার গেছে`, `Reminder sent to ${res.data?.sent ?? 0} members`),
      );
      if (action === "unlock") onchanged();
      else await load(groupOrderId);
    } catch (e) {
      toast.error(e instanceof Error && e.message ? e.message : tr("কাজটি করা যায়নি", "That did not work"));
    } finally {
      busy = "";
    }
  }

  const ICONS = { created: Users, joined: UserPlus, order: ReceiptText, admin: ShieldCheck, payment: Wallet };

  function titleOf(e: TimelineEvent): string {
    if (e.kind === "created") return tr("গ্রুপ অর্ডার শুরু হয়েছে", "Group order started");
    if (e.kind === "joined") return tr("সদস্য যোগ দিয়েছে", "Member joined");
    if (e.kind === "order") return `${tr("অর্ডার", "Order")}: ${e.title}`;
    if (e.kind === "payment") {
      if (e.title === "refund_due") return tr("রিফান্ড আটকে আছে: হাতে ফেরত দিন", "Refund stuck: return this share by hand");
      if (e.title === "returned") return tr("ভাগের টাকা ফেরত গেছে", "Share returned");
      return tr("ভাগের টাকা দিয়েছেন", "Share paid");
    }
    return e.title;
  }
</script>

<Card>
  <CardHeader class="flex flex-row flex-wrap items-center justify-between gap-2">
    <CardTitle class="flex items-center gap-2 text-base">
      <History class="size-4 text-primary" aria-hidden="true" />{tr("কার্যক্রমের ইতিহাস", "Activity")}
    </CardTitle>
    <div class="flex flex-wrap gap-2">
      {#if canUnlock}
        <Button variant="outline" size="sm" onclick={() => run("unlock")} disabled={busy !== ""}>
          {#if busy === "unlock"}<Loader2 class="animate-spin" />{:else}<LockOpen />{/if}{tr("আনলক করুন", "Unlock")}
        </Button>
      {/if}
      {#if canRemind}
        <Button variant="outline" size="sm" onclick={() => run("remind")} disabled={busy !== ""}>
          {#if busy === "remind"}<Loader2 class="animate-spin" />{:else}<BellRing />{/if}{tr("পেমেন্ট রিমাইন্ডার", "Payment reminder")}
        </Button>
      {/if}
    </div>
  </CardHeader>
  <CardContent>
    {#if loading}
      <div class="flex justify-center py-6"><Loader2 class="size-5 animate-spin text-muted-foreground" /></div>
    {:else if events.length === 0}
      <p class="py-4 text-center text-sm text-muted-foreground">{tr("কোনো ইতিহাস নেই", "No history")}</p>
    {:else}
      <ol>
        {#each events as event, i (i)}
          {@const Icon = ICONS[event.kind] ?? History}
          <li class="relative flex gap-3 pb-4 last:pb-0">
            {#if i < events.length - 1}<span class="absolute left-[13px] top-7 h-full w-px bg-border" aria-hidden="true"></span>{/if}
            <span class="relative flex size-7 shrink-0 items-center justify-center rounded-full border border-border bg-muted text-muted-foreground">
              <Icon class="size-3.5" />
            </span>
            <div class="min-w-0">
              <p class="text-sm font-semibold {event.title === 'refund_due' ? 'text-destructive' : ''}">{titleOf(event)}</p>
              {#if event.detail}<p class="break-words text-xs text-muted-foreground">{event.detail}</p>{/if}
              <p class="text-[11px] text-muted-foreground">{new Date(event.at).toLocaleString()}</p>
            </div>
          </li>
        {/each}
      </ol>
    {/if}
  </CardContent>
</Card>
