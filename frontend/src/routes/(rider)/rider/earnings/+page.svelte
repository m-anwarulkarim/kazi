<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api';
  import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
  import { toast } from 'svelte-sonner';
  import { ArrowLeft, CheckCircle2, Clock, Star, TrendingUp, Wallet } from 'lucide-svelte';

  interface EarningsSummary {
    today_earnings: number;
    today_deliveries: number;
    today_tips: number;
    week_earnings: number;
    week_deliveries: number;
  }

  interface DriverProfile {
    rating_avg: number;
    total_deliveries: number;
  }

  let earnings = $state<EarningsSummary | null>(null);
  let profile = $state<DriverProfile | null>(null);
  let loading = $state(true);

  async function load() {
    try {
      const [eRes, pRes] = await Promise.all([
        api.get<EarningsSummary>('/logistics/drivers/earnings'),
        api.get<DriverProfile>('/logistics/drivers/profile')
      ]);
      if (eRes.success && eRes.data) earnings = eRes.data;
      if (pRes.success && pRes.data) profile = pRes.data;
    } catch {
      toast.error(t('failed_to_load_earnings'));
    } finally {
      loading = false;
    }
  }

  onMount(load);

  const bn = $derived(i18n.isBangla);
</script>

<svelte:head>
  <title>{t('earnings_report')} | KAZI Rider</title>
</svelte:head>

<div class="space-y-6 max-w-5xl">
  <div class="flex items-center gap-3">
    <a href="/rider" class="flex items-center gap-1.5 text-xs font-bold text-slate-500 hover:text-slate-800 transition-colors">
      <ArrowLeft class="w-3.5 h-3.5" />
      {t('back_to_dashboard')}
    </a>
  </div>

  <div>
    <h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
      <Wallet class="w-6 h-6 text-emerald-600" />
      {t('earnings_report')}
    </h1>
    <p class="text-xs text-slate-500 mt-1">{t('detailed_breakdown_of_your_daily_and_weekly_earnin')}</p>
  </div>

  {#if loading}
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
      {#each [1,2,3,4] as _}
        <div class="h-28 rounded-2xl bg-white border border-slate-200/80 animate-pulse"></div>
      {/each}
    </div>
  {:else}
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
      <div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'আজকের আয়' : "Today's Revenue"}</span>
          <div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
            <Wallet class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-slate-900 font-mono">{formatPrice(earnings ? Math.round(earnings.today_earnings / 100) : 0)}</div>
        <div class="text-[11px] font-medium text-emerald-600 mt-1 flex items-center gap-1">
          <CheckCircle2 class="w-3 h-3" />
          <span>{formatNumber(earnings?.today_deliveries ?? 0)} {t('deliveries')}</span>
        </div>
      </div>

      <div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{bn ? 'আজকের টিপস' : "Today's Tips"}</span>
          <div class="w-7 h-7 rounded-lg bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
            <TrendingUp class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-[#5B4DFF] font-mono">{formatPrice(earnings ? Math.round(earnings.today_tips / 100) : 0)}</div>
        <div class="text-[11px] text-slate-500 mt-1">{t('100_yours_to_keep')}</div>
      </div>

      <div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('this_week')}</span>
          <div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
            <Clock class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-amber-600 font-mono">{formatPrice(earnings ? Math.round(earnings.week_earnings / 100) : 0)}</div>
        <div class="text-[11px] text-slate-500 mt-1">{formatNumber(earnings?.week_deliveries ?? 0)} {t('trips_141')}</div>
      </div>

      <div class="p-5 rounded-2xl bg-white border border-slate-200/80 shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">{t('admin_col_rating')}</span>
          <div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-500 flex items-center justify-center">
            <Star class="w-3.5 h-3.5 fill-amber-400" />
          </div>
        </div>
        <div class="text-2xl font-black text-amber-500 font-mono flex items-center gap-1">
          {formatNumber(profile?.rating_avg?.toFixed(1) ?? '0.0')}
          <Star class="w-4 h-4 fill-amber-400 text-amber-400" />
        </div>
        <div class="text-[11px] text-slate-500 mt-1">
          {(profile?.rating_avg ?? 0) >= 4.8 ? (t('top_performer_17')) : `${t('ord_detail_col_total')}: ${formatNumber(profile?.total_deliveries ?? 0)}`}
        </div>
      </div>
    </div>
  {/if}
</div>
