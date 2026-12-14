<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '$lib/api';
  import { i18n, formatNumber, formatPrice, t} from '$lib/i18n/index.svelte.js';
  import { country } from '$lib/stores/country.svelte';
  import { toast } from 'svelte-sonner';
  import { ArrowLeft, CheckCircle2, Clock, Star, TrendingUp, Wallet, Zap, Loader2 } from 'lucide-svelte';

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
  let ewa = $state<any>(null);
  const riderCurrencyCode = $derived(
    (ewa?.currency_code || country.current?.currency_code || country.current?.currency || 'BDT').toUpperCase()
  );
  const riderCurrencySymbol = $derived(country.current?.currency_symbol || riderCurrencyCode);
  const minAdvance = $derived(Number(ewa?.min_advance || ewa?.min_advance_bdt || (riderCurrencyCode === 'BDT' ? 50 : 5)));
  let ewaAmount = $state(0);
  let requestingEwa = $state(false);

  async function load() {
    try {
      const [eRes, pRes, ewaRes] = await Promise.all([
        api.get<EarningsSummary>('/logistics/drivers/earnings'),
        api.get<DriverProfile>('/logistics/drivers/profile'),
        api.get<any>('/verticals/drivers/ewa').catch(() => null)
      ]);
      if (eRes.success && eRes.data) earnings = eRes.data;
      if (pRes.success && pRes.data) profile = pRes.data;
      if (ewaRes?.success && ewaRes.data) {
        ewa = ewaRes.data;
        const elig = Number(ewaRes.data.eligible_bdt || 0);
        const minReq = Number(ewaRes.data.min_advance || ewaRes.data.min_advance_bdt || (riderCurrencyCode === 'BDT' ? 50 : 5));
        if (ewaAmount <= 0 || ewaAmount > elig) {
          ewaAmount = elig >= minReq ? Math.min(elig, riderCurrencyCode === 'BDT' ? 200 : 20) : minReq;
        }
      }
    } catch {
      toast.error(t('failed_to_load_earnings'));
    } finally {
      loading = false;
    }
  }

  async function requestEwaAdvance(e: SubmitEvent) {
    e.preventDefault();
    if (!ewaAmount || ewaAmount < minAdvance) return;
    requestingEwa = true;
    try {
      const res = await api.post('/verticals/drivers/ewa/advance', { amount_bdt: Number(ewaAmount), amount: Number(ewaAmount) });
      if (res.success) {
        toast.success(res.message || t('ewa_credited_to_wallet'));
        await load();
      } else {
        toast.error(res.error || t('ewa_failed'));
      }
    } catch (err: any) {
      toast.error(err?.message || t('ewa_request_failed'));
    } finally {
      requestingEwa = false;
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
    <a href="/rider" class="flex items-center gap-1.5 text-xs font-bold text-muted-foreground hover:text-foreground transition-colors">
      <ArrowLeft class="w-3.5 h-3.5" />
      {t('back_to_dashboard')}
    </a>
  </div>

  <div>
    <h1 class="text-2xl font-black text-foreground flex items-center gap-2">
      <Wallet class="w-6 h-6 text-emerald-600" />
      {t('earnings_report')}
    </h1>
    <p class="text-xs text-muted-foreground mt-1">{t('detailed_breakdown_of_your_daily_and_weekly_earnin')}</p>
  </div>

  {#if loading}
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
      {#each [1,2,3,4] as _}
        <div class="h-28 rounded-2xl bg-background border border-border animate-pulse"></div>
      {/each}
    </div>
  {:else}
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
      <div class="p-5 rounded-2xl bg-background border border-border shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('todays_revenue')}</span>
          <div class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
            <Wallet class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-foreground font-mono">{formatPrice(earnings ? earnings.today_earnings / 100 : 0, country.current.currency)}</div>
        <div class="text-[11px] font-medium text-emerald-600 mt-1 flex items-center gap-1">
          <CheckCircle2 class="w-3 h-3" />
          <span>{formatNumber(earnings?.today_deliveries ?? 0)} {t('deliveries')}</span>
        </div>
      </div>

      <div class="p-5 rounded-2xl bg-background border border-border shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('todays_tips')}</span>
          <div class="w-7 h-7 rounded-lg bg-violet-50 text-primary flex items-center justify-center">
            <TrendingUp class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-primary font-mono">{formatPrice(earnings ? earnings.today_tips / 100 : 0, country.current.currency)}</div>
        <div class="text-[11px] text-muted-foreground mt-1">{t('100_yours_to_keep')}</div>
      </div>

      <div class="p-5 rounded-2xl bg-background border border-border shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('this_week')}</span>
          <div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
            <Clock class="w-3.5 h-3.5" />
          </div>
        </div>
        <div class="text-2xl font-black text-amber-600 font-mono">{formatPrice(earnings ? earnings.week_earnings / 100 : 0, country.current.currency)}</div>
        <div class="text-[11px] text-muted-foreground mt-1">{formatNumber(earnings?.week_deliveries ?? 0)} {t('trips_141')}</div>
      </div>

      <div class="p-5 rounded-2xl bg-background border border-border shadow-xs">
        <div class="flex items-center justify-between mb-2">
          <span class="text-[11px] font-bold text-muted-foreground uppercase tracking-wider">{t('admin_col_rating')}</span>
          <div class="w-7 h-7 rounded-lg bg-amber-50 text-amber-500 flex items-center justify-center">
            <Star class="w-3.5 h-3.5 fill-amber-400" />
          </div>
        </div>
        <div class="text-2xl font-black text-amber-500 font-mono flex items-center gap-1">
          {formatNumber(profile?.rating_avg?.toFixed(1) ?? '0.0')}
          <Star class="w-4 h-4 fill-amber-400 text-amber-400" />
        </div>
        <div class="text-[11px] text-muted-foreground mt-1">
          {(profile?.rating_avg ?? 0) >= 4.8 ? (t('top_performer_17')) : `${t('ord_detail_col_total')}: ${formatNumber(profile?.total_deliveries ?? 0)}`}
        </div>
      </div>
    </div>

    {#if ewa?.has_rider_profile}
      <div class="rounded-3xl bg-background border border-border shadow-xs p-5 sm:p-6 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 class="text-base font-black text-foreground flex items-center gap-2">
              <Zap class="w-4 h-4 text-emerald-600" />
              {t('ewa_title')}
            </h2>
            <p class="text-xs text-muted-foreground mt-0.5">
              {t('ewa_subtitle')}
            </p>
          </div>
          <div class="rounded-2xl bg-emerald-50 border border-emerald-200 px-4 py-2 text-right">
            <p class="text-[10px] font-bold uppercase text-emerald-700">{t('ewa_eligible_now')}</p>
            <p class="text-xl font-black font-mono text-emerald-700">{formatPrice(Number(ewa.eligible_bdt || 0), country.current.currency)}</p>
          </div>
        </div>

        <form onsubmit={requestEwaAdvance} class="flex flex-col sm:flex-row gap-3 items-end text-xs">
          <div class="w-full sm:w-56">
            <label for="ewa-amt" class="font-bold text-foreground block mb-1">{`${t('ewa_advance_amount')} (${riderCurrencyCode} ${riderCurrencySymbol})`}</label>
            <input
              id="ewa-amt"
              type="number"
              min={minAdvance}
              max={Math.max(Number(ewa.eligible_bdt || 0), minAdvance)}
              step={riderCurrencyCode === 'BDT' ? '10' : '1'}
              bind:value={ewaAmount}
              class="w-full h-10 px-3 rounded-xl border border-border bg-muted text-sm font-bold"
            />
          </div>
          <button
            type="submit"
            disabled={requestingEwa || Number(ewa.eligible_bdt || 0) < minAdvance}
            class="h-10 px-5 rounded-xl bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white font-black text-xs inline-flex items-center gap-1.5 cursor-pointer"
          >
            {#if requestingEwa}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Zap class="w-3.5 h-3.5" />{/if}
            {t('ewa_instant_to_wallet')}
          </button>
        </form>

        {#if ewa.advances?.length > 0}
          <div class="pt-3 border-t border-border space-y-2">
            <p class="text-[11px] font-bold text-muted-foreground">{t('ewa_recent_history')}</p>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              {#each ewa.advances.slice(0, 4) as adv}
                <div class="p-3 rounded-xl bg-muted border border-border flex items-center justify-between text-xs">
                  <div>
                    <p class="font-bold text-foreground">{formatPrice(adv.amount_bdt, country.current.currency)} <span class="text-[10px] text-muted-foreground">(net {formatPrice(adv.net_bdt, country.current.currency)})</span></p>
                    <p class="text-[10px] text-muted-foreground">{new Date(adv.disbursed_at).toLocaleDateString(bn ? 'bn-BD' : 'en-US')}</p>
                  </div>
                  <span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 font-bold text-[10px]">{adv.status}</span>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      </div>
    {/if}
  {/if}
</div>
