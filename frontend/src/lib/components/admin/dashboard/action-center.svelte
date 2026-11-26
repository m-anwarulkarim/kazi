<script lang="ts">
  import { Store, Undo2, LifeBuoy, ClipboardCheck, Siren, ChevronRight, CircleCheck } from "lucide-svelte";
  import { t, formatNumber } from "$lib/i18n/index.svelte.js";
  import GlassPanel from "$lib/components/admin/viz/glass-panel.svelte";
  import type { ActionCounts, ActionKey } from "./dashboard-types";

  interface Props {
    counts: ActionCounts;
    loading?: boolean;
  }
  let { counts, loading = false }: Props = $props();

  const rows: { key: ActionKey; icon: any; tone: string; href: string; label: string }[] = [
    { key: "merchants", icon: Store, tone: "violet", href: "/admin/merchant-applications", label: "dash_act_merchants" },
    { key: "refunds", icon: Undo2, tone: "amber", href: "/admin/refund-claims", label: "dash_act_refunds" },
    { key: "tickets", icon: LifeBuoy, tone: "blue", href: "/admin/support-tickets", label: "dash_act_tickets" },
    { key: "approvals", icon: ClipboardCheck, tone: "fuchsia", href: "/admin/approvals", label: "dash_act_approvals" },
    { key: "alerts", icon: Siren, tone: "rose", href: "/admin/anomaly-alerts", label: "dash_act_alerts" },
  ];
  const known = $derived(Object.values(counts).filter((v): v is number => v !== null));
  const allClear = $derived(!loading && known.length === rows.length && known.every((n) => n === 0));
</script>

<GlassPanel title={t("dash_action_center")} subtitle={t("dash_action_center_sub")} bodyClass="p-3 sm:p-4">
  {#if allClear}
    <div class="flex items-center gap-3 rounded-xl p-4 text-sm font-semibold text-emerald-700 bg-emerald-50">
      <CircleCheck class="w-5 h-5" />{t("dash_all_clear")}
    </div>
  {:else}
    <ul class="space-y-1.5">
      {#each rows as r (r.key)}
        {@const n = counts[r.key]}
        <li>
          <a href={r.href} class="group flex items-center gap-3 rounded-xl p-2.5 transition-colors hover:bg-slate-50">
            <span class="kz-tile-icon kz-tone-{r.tone} w-9 h-9 rounded-xl grid place-items-center text-white shrink-0"><r.icon class="w-4 h-4" /></span>
            <span class="flex-1 min-w-0 text-sm font-semibold text-slate-800 truncate">{t(r.label)}</span>
            {#if loading && n === null}
              <span class="h-5 w-8 rounded-md bg-slate-200/70 animate-pulse"></span>
            {:else if n === null}
              <span class="text-xs text-slate-400" title={t("dash_unavailable")}>—</span>
            {:else}
              <span class="min-w-7 text-center rounded-full px-2 py-0.5 text-xs font-bold tabular-nums {n > 0 ? 'bg-rose-100 text-rose-700' : 'bg-slate-100 text-slate-500'}">{formatNumber(n)}</span>
            {/if}
            <ChevronRight class="w-4 h-4 text-slate-400 transition-transform group-hover:translate-x-0.5" />
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</GlassPanel>
