<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { TrendingUp, UtensilsCrossed, AlertCircle, RotateCw } from "lucide-svelte";
  import { goto } from "$app/navigation";
  import { i18n } from "$lib/i18n/index.svelte.js";
  import type { TrendingDish } from "./types";

  interface Props {
    handleClose: (...args: any[]) => any;
    dishes: TrendingDish[];
    loading: boolean;
    error: string;
    days: number;
    onRetry: () => void;
  }

  let { handleClose, dishes, loading, error, days, onRetry }: Props = $props();

  function fmtCount(n: number): string {
    const s = n >= 1000 ? `${(n / 1000).toFixed(1).replace(/\.0$/, "")}k` : String(n);
    return i18n.isBangla ? `${s} বার অর্ডার` : `${s} ordered`;
  }
</script>

<div class="p-4 space-y-2.5">
  <div class="text-xs font-bold text-slate-900 dark:text-white tracking-tight flex items-center gap-1.5 pb-1">
    <TrendingUp class="w-4 h-4 text-rose-500" />
    <span>{i18n.isBangla ? `গত ${days} দিনে সবচেয়ে বেশি অর্ডার` : `Most ordered in the last ${days} days`}</span>
  </div>

  {#if loading}
    {#each Array(4) as _}
      <div class="py-3 px-2 flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
        <div class="flex-1 space-y-1.5">
          <div class="h-3 w-1/2 rounded bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
          <div class="h-2.5 w-1/3 rounded bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
        </div>
      </div>
    {/each}
  {:else if error}
    <div class="rounded-xl border border-rose-200 dark:border-rose-900 bg-rose-50 dark:bg-rose-950/40 p-3 text-xs text-rose-700 dark:text-rose-300 flex items-start gap-2">
      <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
      <div class="flex-1">{error}</div>
      <button type="button" onclick={onRetry} class="font-bold flex items-center gap-1 cursor-pointer">
        <RotateCw class="w-3.5 h-3.5" />{t('pm_retry')}
      </button>
    </div>
  {:else if dishes.length === 0}
    <p class="text-xs text-slate-500 dark:text-slate-400 px-2 py-3">
      {t('no_orders_in_your_area_yet_so_there_is_nothing_tre')}
    </p>
  {:else}
    <div class="divide-y divide-slate-100 dark:divide-slate-800">
      {#each dishes as item (item.product_id)}
        <button
          type="button"
          onclick={() => {
            handleClose();
            goto(`/restaurants/${item.merchant_slug || item.merchant_id}`);
          }}
          class="w-full py-3 flex items-center justify-between gap-3 text-left hover:bg-slate-50/80 dark:hover:bg-slate-800/50 px-2 rounded-xl transition-colors group cursor-pointer"
        >
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-9 h-9 rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800 flex items-center justify-center shrink-0">
              {#if item.image_url}
                <img src={item.image_url} alt={item.name} class="w-full h-full object-cover" />
              {:else}
                <UtensilsCrossed class="w-4 h-4 text-slate-400" />
              {/if}
            </div>
            <div class="min-w-0">
              <div class="text-xs sm:text-sm font-bold text-slate-800 dark:text-white group-hover:text-[#00EB79] transition-colors truncate">
                {i18n.isBangla && item.name_bn ? item.name_bn : item.name}
              </div>
              <div class="text-[10px] text-slate-400 truncate">{item.merchant_name}</div>
            </div>
          </div>
          <span class="text-[11px] font-semibold text-slate-400 group-hover:text-[#00EB79] transition-colors shrink-0">
            {fmtCount(item.order_count)}
          </span>
        </button>
      {/each}
    </div>
  {/if}
</div>
