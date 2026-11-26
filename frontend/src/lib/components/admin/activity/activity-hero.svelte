<script lang="ts">
  import { Globe, User } from "lucide-svelte";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { t } from "$lib/i18n/index.svelte.js";
  import RingGauge from "../viz/ring-gauge.svelte";
  import type { Scope } from "./activity-types";

  interface Props {
    name: string;
    role: string;
    contact: string;
    scope: Scope;
    onScope: (s: Scope) => void;
    /** delivered / created, 0-100, null when there are no orders */
    rate: number | null;
    rateLabel: string;
  }
  let { name, role, contact, scope, onScope, rate, rateLabel }: Props = $props();

  const initials = $derived.by(() => {
    const parts = name.split(/\s+/).filter(Boolean);
    return (parts.length >= 2 ? parts[0][0] + parts[1][0] : name.slice(0, 2)).toUpperCase();
  });
  const tabs = $derived([
    { key: "my" as const, label: t("admin_nav_my_activity"), icon: User },
    { key: "storewide" as const, label: t("storewide_activity"), icon: Globe },
  ]);
</script>

<section class="kz-panel relative overflow-hidden rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs sm:p-6">
  <div class="flex flex-col gap-6 md:flex-row md:items-center md:justify-between">
    <div class="flex items-center gap-4 min-w-0">
      <div class="kz-tile-icon kz-tone-violet grid h-16 w-16 shrink-0 place-items-center rounded-full text-xl font-black text-white">{initials}</div>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="truncate text-xl font-extrabold tracking-tight text-slate-900 sm:text-2xl">{name}</h1>
          <Badge class="border-violet-200 bg-violet-50 px-2 py-0 text-[10px] font-bold text-[#5B4DFF]">{role}</Badge>
        </div>
        {#if contact}<p class="mt-1 truncate text-xs text-slate-500">{contact}</p>{/if}
        <div class="mt-3 inline-flex rounded-xl border border-slate-200/70 bg-slate-100/70 p-1" role="tablist" aria-label={t("activity_performance")}>
          {#each tabs as tab (tab.key)}
            <button type="button" role="tab" aria-selected={scope === tab.key} onclick={() => onScope(tab.key)}
              class="flex cursor-pointer items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-bold transition-all {scope === tab.key ? 'bg-white text-[#5B4DFF] shadow-xs' : 'text-slate-600 hover:text-slate-900'}">
              <tab.icon class="h-3.5 w-3.5" />{tab.label}
            </button>
          {/each}
        </div>
      </div>
    </div>
    <div class="flex justify-center md:justify-end">
      <RingGauge value={rate} label={rateLabel} size={150} thickness={10} />
    </div>
  </div>
</section>
