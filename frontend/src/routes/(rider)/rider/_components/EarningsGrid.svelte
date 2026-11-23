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

<div class="flex items-center justify-between gap-3 px-5 py-3.5 rounded-2xl bg-white border border-slate-200/80 shadow-xs overflow-x-auto">
  <div class="flex items-center gap-5 shrink-0">
    <div>
      <div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'আজকের আয়' : "Today"}</div>
      <div class="text-sm font-black text-slate-900 font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.today_earnings / 100) : 0)}
      </div>
    </div>
    <div class="w-px h-8 bg-slate-100 shrink-0"></div>
    <div>
      <div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'টিপস' : "Tips"}</div>
      <div class="text-sm font-black text-[#5B4DFF] font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.today_tips / 100) : 0)}
      </div>
    </div>
    <div class="w-px h-8 bg-slate-100 shrink-0"></div>
    <div>
      <div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'এই সপ্তাহ' : "This Week"}</div>
      <div class="text-sm font-black text-amber-600 font-mono mt-0.5">
        {formatPrice(earnings ? Math.round(earnings.week_earnings / 100) : 0)}
      </div>
    </div>
    {#if driverProfile?.rating_avg}
      <div class="w-px h-8 bg-slate-100 shrink-0"></div>
      <div>
        <div class="text-[10px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'রেটিং' : "Rating"}</div>
        <div class="text-sm font-black text-amber-500 font-mono mt-0.5 inline-flex items-center gap-0.5">
          {formatNumber(driverProfile.rating_avg.toFixed(1))}
          <Star class="w-3 h-3 fill-amber-400 text-amber-400" />
        </div>
      </div>
    {/if}
  </div>
  <a
    href="/rider/earnings"
    class="flex items-center gap-1 text-[11px] font-bold text-[#5B4DFF] hover:text-[#4838F5] shrink-0 transition-colors"
  >
    {t('full_report')}
    <ArrowRight class="w-3 h-3" />
  </a>
</div>
