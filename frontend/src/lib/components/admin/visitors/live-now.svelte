<script lang="ts">
  import { Smartphone, Monitor, Tablet, MapPin } from "lucide-svelte";
  import { t } from "$lib/i18n/index.svelte.js";
  import { relativeTime } from "../activity/activity-format";
  import type { VisitorStats } from "./visitors-types";

  interface Props {
    visitors: NonNullable<VisitorStats["live_now"]>;
  }
  let { visitors }: Props = $props();

  const icon = (d: string) => (d?.toLowerCase() === "mobile" ? Smartphone : d?.toLowerCase() === "tablet" ? Tablet : Monitor);
</script>

{#if visitors.length === 0}
  <p class="py-6 text-center text-xs text-slate-500">{t("vis_live_empty")}</p>
{:else}
  <ul class="divide-y divide-slate-200/60">
    {#each visitors as v, i (i + v.seen_at + v.path)}
      {@const Icon = icon(v.device)}
      <li class="flex items-center gap-3 py-2.5">
        <span class="kz-tile-icon kz-tone-cyan grid h-8 w-8 shrink-0 place-items-center rounded-xl text-white"><Icon class="h-4 w-4" /></span>
        <div class="min-w-0 flex-1">
          <p class="truncate text-xs font-semibold text-slate-800" title={v.path}>{v.name || v.path}</p>
          <p class="flex items-center gap-1 truncate text-[11px] text-slate-500">
            {#if v.location}<MapPin class="h-3 w-3 shrink-0" />{v.location}{/if}
          </p>
        </div>
        <span class="shrink-0 text-[11px] tabular-nums text-slate-500">{relativeTime(v.seen_at)}</span>
      </li>
    {/each}
  </ul>
{/if}
