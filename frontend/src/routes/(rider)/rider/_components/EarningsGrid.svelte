<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
  import { Star, ArrowRight } from "lucide-svelte";
  import { formatNumber, formatPrice, i18n } from "$lib/i18n/index.svelte.js";
  import type { DriverProfile, EarningsSummary } from "../_lib/types";

  interface Props {
    driverProfile: DriverProfile | null;
    earnings: EarningsSummary | null;
  }

  let { driverProfile, earnings = $bindable() }: Props = $props();
  const bn = $derived(i18n.isBangla);
</script>

<div class="flex items-center justify-between gap-3 px-5 py-3.5 rounded-2xl bg-background border border-border shadow-xs overflow-x-auto">
  <div class="flex items-center gap-5 shrink-0">
    <div>
      <div class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider">{t('today')}</div>
      <div class="text-sm font-black text-foreground font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.today_earnings / 100) : 0)}
      </div>
    </div>
    <div class="w-px h-8 bg-border shrink-0"></div>
    <div>
      <div class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider">{t('tips')}</div>
      <div class="text-sm font-black text-primary font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.today_tips / 100) : 0)}
      </div>
    </div>
    <div class="w-px h-8 bg-border shrink-0"></div>
    <div>
      <div class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider">{t('this_week')}</div>
      <div class="text-sm font-black text-amber-600 font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.week_earnings / 100) : 0)}
      </div>
    </div>
    {#if driverProfile?.rating_avg}
      <div class="w-px h-8 bg-border shrink-0"></div>
      <div>
        <div class="text-[10px] font-bold text-muted-foreground uppercase tracking-wider">{t('admin_col_rating')}</div>
        <div class="text-sm font-black text-amber-500 font-mono mt-0.5 inline-flex items-center gap-0.5">
          {formatNumber(driverProfile.rating_avg.toFixed(1))}
          <Star class="w-3 h-3 fill-amber-400 text-amber-400" />
        </div>
      </div>
    {/if}
  </div>
  <a
    href="/rider/earnings"
    class="flex items-center gap-1 text-[11px] font-bold text-primary hover:text-primary/80 shrink-0 transition-colors"
  >
    {t('full_report')}
    <ArrowRight class="w-3 h-3" />
  </a>
</div>
