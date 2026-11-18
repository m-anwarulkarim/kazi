<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { toast } from "svelte-sonner";
  import {
    Trophy,
    Target,
    Flame,
    Clock,
    CheckCircle2,
    Gift,
    TrendingUp,
    Zap,
    MapPin,
    RefreshCw,
    Loader2,
    Sparkles,
    Calendar,
    Wallet,
  } from "lucide-svelte";

  interface Incentive {
    id: string;
    name: string;
    description?: string;
    incentive_type: string;
    target_value: number;
    bonus_amount: number;
    period: string;
    current_value: number;
    is_completed: boolean;
    bonus_paid: boolean;
    peak_start_hour?: number;
    peak_end_hour?: number;
    ends_at?: string;
  }

  interface ClaimBonusResponse {
    rule_id: string;
    bonus_amount: number;
    new_balance: number;
    message: string;
  }

  type PeriodFilter = "all" | "daily" | "weekly" | "monthly";

  let incentives = $state<Incentive[]>([]);
  let loading = $state(true);
  let refreshing = $state(false);
  let claimingId = $state<string | null>(null);
  let selectedPeriod = $state<PeriodFilter>("all");

  const PERIOD_TABS = $derived<{ value: PeriodFilter; label: string }[]>([
    { value: "all", label: i18n.isBangla ? "সব" : "All" },
    { value: "daily", label: i18n.isBangla ? "দৈনিক" : "Daily" },
    { value: "weekly", label: i18n.isBangla ? "সাপ্তাহিক" : "Weekly" },
    { value: "monthly", label: i18n.isBangla ? "মাসিক" : "Monthly" },
  ]);

  const typeIcons: Record<string, typeof Trophy> = {
    delivery_count: Target,
    earnings_target: TrendingUp,
    streak: Flame,
    peak_hour: Clock,
    rating: Trophy,
    rating_bonus: Trophy,
    referral: Gift,
    zone_bonus: MapPin,
  };

  function getTypeLabel(type: string): string {
    if (i18n.isBangla) {
      const map: Record<string, string> = {
        delivery_count: "ডেলিভারি টার্গেট",
        earnings_target: "আর্নিং টার্গেট",
        streak: "স্ট্রিক বোনাস",
        peak_hour: "পিক আওয়ার",
        rating: "রেটিং বোনাস",
        rating_bonus: "রেটিং বোনাস",
        referral: "রেফারেল বোনাস",
        zone_bonus: "জোন বোনাস",
      };
      return map[type] || type;
    }
    const map: Record<string, string> = {
      delivery_count: "Delivery Target",
      earnings_target: "Earnings Target",
      streak: "Streak Bonus",
      peak_hour: "Peak Hour",
      rating: "Rating Bonus",
      rating_bonus: "Rating Bonus",
      referral: "Referral Bonus",
      zone_bonus: "Zone Bonus",
    };
    return map[type] || type;
  }

  function getPeriodLabel(period: string): string {
    if (i18n.isBangla) {
      if (period === "daily") return "দৈনিক";
      if (period === "weekly") return "সাপ্তাহিক";
      if (period === "monthly") return "মাসিক";
      return period;
    }
    if (period === "daily") return "Daily";
    if (period === "weekly") return "Weekly";
    if (period === "monthly") return "Monthly";
    return period;
  }

  function formatMoney(paisa: number): string {
    return (
      "৳" + Math.round(paisa / 100).toLocaleString(i18n.isBangla ? "bn-BD" : "en-US")
    );
  }

  function formatHour(hour: number): string {
    const normalized = ((hour % 24) + 24) % 24;
    const suffix = normalized >= 12 ? "PM" : "AM";
    const h12 = normalized % 12 === 0 ? 12 : normalized % 12;
    const timeStr = `${h12}:00`;
    return `${i18n.isBangla ? formatNumber(timeStr) : timeStr} ${suffix}`;
  }

  function formatEndDate(iso?: string): string {
    if (!iso) return "";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return "";
    return d.toLocaleDateString(i18n.isBangla ? "bn-BD" : "en-US", {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  }

  let activeTargetCount = $derived(incentives.length);
  let completedCount = $derived(incentives.filter((i) => i.is_completed).length);
  let claimableBonus = $derived(
    incentives
      .filter((i) => i.is_completed && !i.bonus_paid)
      .reduce((sum, i) => sum + i.bonus_amount, 0),
  );
  let paidBonus = $derived(
    incentives
      .filter((i) => i.bonus_paid)
      .reduce((sum, i) => sum + i.bonus_amount, 0),
  );

  let filteredIncentives = $derived(
    selectedPeriod === "all"
      ? incentives
      : incentives.filter((i) => i.period === selectedPeriod),
  );

  async function loadIncentives(silent = false) {
    if (!silent) refreshing = true;
    try {
      const res = await api.get<Incentive[]>("/logistics/drivers/incentives");
      if (res.success && Array.isArray(res.data)) {
        incentives = res.data;
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "ইনসেন্টিভ লোড করতে ব্যর্থ"
          : "Failed to load incentives",
      );
    } finally {
      loading = false;
      refreshing = false;
    }
  }

  async function claimBonus(inc: Incentive) {
    claimingId = inc.id;
    try {
      const res = await api.post<ClaimBonusResponse>(
        `/logistics/drivers/incentives/${inc.id}/claim`,
        {},
      );
      if (res.success) {
        const msg =
          res.data?.message ||
          (i18n.isBangla
            ? `${formatMoney(inc.bonus_amount)} বোনাস আপনার ব্যালেন্সে যোগ হয়েছে!`
            : `${formatMoney(inc.bonus_amount)} bonus credited to your balance!`);
        toast.success(msg);
        await loadIncentives(true);
      } else {
        toast.error(
          res.error ||
            (i18n.isBangla
              ? "বোনাস সংগ্রহ করতে সমস্যা হয়েছে"
              : "Failed to claim bonus"),
        );
      }
    } catch {
      toast.error(
        i18n.isBangla
          ? "বোনাস সংগ্রহ করতে সার্ভার ত্রুটি হয়েছে"
          : "Server error while claiming bonus",
      );
    } finally {
      claimingId = null;
    }
  }

  onMount(() => {
    loadIncentives(true);
  });
</script>

<svelte:head>
  <title
    >{i18n.isBangla ? "ইনসেন্টিভ ও বোনাস" : "Incentives & Bonuses"} | KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6 max-w-5xl">
  <!-- Header -->
  <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-slate-200/80">
    <div>
      <h1 class="text-2xl font-black text-slate-900 tracking-tight flex items-center gap-2.5">
        <div class="w-10 h-10 rounded-xl bg-[#5B4DFF]/10 text-[#5B4DFF] flex items-center justify-center">
          <Trophy class="w-5 h-5" />
        </div>
        <span>{i18n.isBangla ? "ইনসেন্টিভ ও বোনাস" : "Incentives & Bonuses"}</span>
      </h1>
      <p class="text-xs text-slate-500 mt-1">
        {i18n.isBangla
          ? "টার্গেট পূরণ করে তাৎক্ষণিক বোনাস সংগ্রহ করুন"
          : "Complete delivery targets to earn and claim instant bonus payouts"}
      </p>
    </div>

    <Button
      variant="outline"
      size="sm"
      onclick={() => loadIncentives(false)}
      disabled={refreshing || loading}
      class="h-10 rounded-xl border-slate-200 text-xs font-bold gap-2 text-slate-700 bg-white hover:bg-slate-50 cursor-pointer self-start sm:self-auto"
    >
      <RefreshCw class="w-4 h-4 text-slate-500 {refreshing ? 'animate-spin' : ''}" />
      <span>{i18n.isBangla ? "রিফ্রেশ" : "Refresh"}</span>
    </Button>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <div
        class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
      ></div>
    </div>
  {:else}
    <!-- 4 Compact KPI Summary Cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
      <div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
            {i18n.isBangla ? "সক্রিয় টার্গেট" : "Active Targets"}
          </span>
          <Target class="w-4 h-4 text-[#5B4DFF]" />
        </div>
        <div class="text-2xl font-black text-slate-900 font-mono">
          {formatNumber(activeTargetCount)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
            {i18n.isBangla ? "সম্পন্ন কুয়েস্ট" : "Completed Quests"}
          </span>
          <CheckCircle2 class="w-4 h-4 text-emerald-500" />
        </div>
        <div class="text-2xl font-black text-emerald-600 font-mono">
          {formatNumber(completedCount)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs {claimableBonus > 0 ? 'ring-2 ring-amber-200 bg-amber-50/30' : ''}">
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
            {i18n.isBangla ? "সংগ্রহযোগ্য বোনাস" : "Claimable Bonus"}
          </span>
          <Sparkles class="w-4 h-4 text-amber-500" />
        </div>
        <div class="text-2xl font-black text-amber-600 font-mono">
          {formatMoney(claimableBonus)}
        </div>
      </div>

      <div class="bg-white rounded-2xl border border-slate-200/80 p-4 shadow-xs">
        <div class="flex items-center justify-between mb-1.5">
          <span class="text-[11px] font-bold text-slate-400 uppercase tracking-wider">
            {i18n.isBangla ? "প্রাপ্ত বোনাস" : "Paid Bonus"}
          </span>
          <Wallet class="w-4 h-4 text-[#5B4DFF]" />
        </div>
        <div class="text-2xl font-black text-[#5B4DFF] font-mono">
          {formatMoney(paidBonus)}
        </div>
      </div>
    </div>

    <!-- Period Filter Tabs -->
    <div class="flex items-center justify-between gap-3 flex-wrap">
      <div class="flex items-center gap-1.5 flex-wrap">
        {#each PERIOD_TABS as tab}
          {@const count =
            tab.value === "all"
              ? incentives.length
              : incentives.filter((i) => i.period === tab.value).length}
          <button
            type="button"
            onclick={() => (selectedPeriod = tab.value)}
            class="px-3.5 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 {selectedPeriod === tab.value
              ? 'bg-[#5B4DFF] text-white shadow-xs'
              : 'bg-white border border-slate-200 text-slate-600 hover:bg-slate-50'}"
          >
            <span>{tab.label}</span>
            <span
              class="px-1.5 py-0.5 rounded-md text-[10px] font-mono {selectedPeriod === tab.value
                ? 'bg-white/20 text-white'
                : 'bg-slate-100 text-slate-500'}"
            >
              {formatNumber(count)}
            </span>
          </button>
        {/each}
      </div>
    </div>

    {#if incentives.length === 0}
      <div
        class="bg-white rounded-2xl border border-slate-200/80 p-10 text-center"
      >
        <Trophy class="w-12 h-12 text-slate-300 mx-auto mb-3" />
        <p class="text-sm font-bold text-slate-600">
          {i18n.isBangla
            ? "এখন কোনো সক্রিয় ইনসেন্টিভ নেই"
            : "No active incentives right now"}
        </p>
        <p class="text-xs text-slate-400 mt-1">
          {i18n.isBangla
            ? "শীঘ্রই নতুন টার্গেট যুক্ত হবে"
            : "New bonus targets will be available soon"}
        </p>
      </div>
    {:else if filteredIncentives.length === 0}
      <div
        class="bg-white rounded-2xl border border-slate-200/80 p-10 text-center"
      >
        <Target class="w-10 h-10 text-slate-300 mx-auto mb-2.5" />
        <p class="text-sm font-bold text-slate-600">
          {i18n.isBangla
            ? "এই সময়সীমায় কোনো ইনসেন্টিভ নেই"
            : "No incentives in this period"}
        </p>
      </div>
    {:else}
      <div class="space-y-3.5">
        {#each filteredIncentives as inc (inc.id)}
          {@const Icon = typeIcons[inc.incentive_type] || Zap}
          {@const progress =
            inc.target_value > 0
              ? Math.min(
                  100,
                  Math.round((inc.current_value / inc.target_value) * 100),
                )
              : 0}
          {@const hasPeakWindow =
            inc.peak_start_hour != null && inc.peak_end_hour != null}
          {@const endDateLabel = formatEndDate(inc.ends_at)}
          <div
            class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3.5 shadow-xs {inc.is_completed && !inc.bonus_paid
              ? 'ring-2 ring-amber-300'
              : inc.is_completed
                ? 'ring-2 ring-emerald-200'
                : ''}"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex items-start gap-3">
                <div
                  class="w-10 h-10 rounded-xl shrink-0 {inc.is_completed
                    ? 'bg-emerald-100'
                    : 'bg-[#5B4DFF]/10'} flex items-center justify-center"
                >
                  <Icon
                    class="w-5 h-5 {inc.is_completed
                      ? 'text-emerald-600'
                      : 'text-[#5B4DFF]'}"
                  />
                </div>
                <div>
                  <h3 class="text-sm font-bold text-slate-900">{inc.name}</h3>
                  {#if inc.description}
                    <p class="text-xs text-slate-500 mt-0.5">{inc.description}</p>
                  {/if}
                  {#if hasPeakWindow || endDateLabel}
                    <div class="flex flex-wrap items-center gap-2 mt-2">
                      {#if hasPeakWindow}
                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-amber-50 text-amber-700 border border-amber-200/80 text-[11px] font-semibold">
                          <Clock class="w-3 h-3" />
                          <span>
                            {formatHour(inc.peak_start_hour!)} – {formatHour(inc.peak_end_hour!)}
                          </span>
                        </span>
                      {/if}
                      {#if endDateLabel}
                        <span class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-slate-100 text-slate-600 text-[11px] font-medium">
                          <Calendar class="w-3 h-3" />
                          <span>
                            {i18n.isBangla ? `শেষ তারিখ: ${endDateLabel}` : `Ends: ${endDateLabel}`}
                          </span>
                        </span>
                      {/if}
                    </div>
                  {/if}
                </div>
              </div>
              <div class="text-right shrink-0 flex flex-col items-end gap-1">
                <Badge
                  class="{inc.is_completed
                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200'
                    : 'bg-amber-50 text-amber-700 border-amber-200'} text-[10px] font-bold"
                >
                  {inc.is_completed
                    ? i18n.isBangla
                      ? "সম্পন্ন ✓"
                      : "Completed ✓"
                    : getPeriodLabel(inc.period)}
                </Badge>
                {#if inc.is_completed}
                  <span class="text-[10px] font-semibold text-slate-400">
                    {getPeriodLabel(inc.period)}
                  </span>
                {/if}
              </div>
            </div>

            <div class="flex items-center justify-between text-xs">
              <span class="text-slate-500 font-medium">
                {getTypeLabel(inc.incentive_type)}
              </span>
              <span
                class="font-bold font-mono {inc.is_completed
                  ? 'text-emerald-600'
                  : 'text-[#5B4DFF]'}"
              >
                {formatNumber(inc.current_value)}/{formatNumber(inc.target_value)}
              </span>
            </div>

            <div class="w-full h-2.5 bg-slate-100 rounded-full overflow-hidden">
              <div
                class="h-full rounded-full transition-all duration-500 {inc.is_completed
                  ? 'bg-emerald-500'
                  : 'bg-[#5B4DFF]'}"
                style="width: {progress}%"
              ></div>
            </div>

            <div class="flex items-center justify-between gap-3 flex-wrap">
              <span class="text-xs text-slate-500 font-medium">
                {i18n.isBangla
                  ? `${formatNumber(progress)}% সম্পন্ন`
                  : `${progress}% completed`}
              </span>
              <span
                class="text-sm font-black font-mono {inc.is_completed
                  ? 'text-emerald-600'
                  : 'text-slate-900'}"
              >
                {i18n.isBangla ? "বোনাস:" : "Bonus:"}
                {formatMoney(inc.bonus_amount)}
              </span>
            </div>

            {#if inc.is_completed && !inc.bonus_paid}
              <div class="pt-1">
                <Button
                  onclick={() => claimBonus(inc)}
                  disabled={claimingId === inc.id}
                  class="w-full sm:w-auto h-10 px-5 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-black cursor-pointer gap-2 shadow-xs"
                >
                  {#if claimingId === inc.id}
                    <Loader2 class="w-4 h-4 animate-spin" />
                    <span>{i18n.isBangla ? "সংগ্রহ হচ্ছে..." : "Claiming..."}</span>
                  {:else}
                    <Gift class="w-4 h-4" />
                    <span>
                      {i18n.isBangla
                        ? `বোনাস সংগ্রহ করুন (${formatMoney(inc.bonus_amount)})`
                        : `Claim Bonus (${formatMoney(inc.bonus_amount)})`}
                    </span>
                  {/if}
                </Button>
              </div>
            {:else if inc.is_completed && inc.bonus_paid}
              <div
                class="flex items-center gap-2 text-xs text-emerald-600 font-semibold pt-0.5"
              >
                <CheckCircle2 class="w-4 h-4" />
                {i18n.isBangla ? "বোনাস প্রদান করা হয়েছে" : "Bonus credited"}
              </div>
            {/if}
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</div>
