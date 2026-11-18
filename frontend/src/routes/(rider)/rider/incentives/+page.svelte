<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "$lib/api";
  import { i18n, formatNumber } from "$lib/i18n/index.svelte.js";
  import { Badge } from "$lib/components/ui/badge/index.js";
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
    ends_at?: string;
  }

  let incentives = $state<Incentive[]>([]);
  let loading = $state(true);

  const typeIcons: Record<string, typeof Trophy> = {
    delivery_count: Target,
    earnings_target: TrendingUp,
    streak: Flame,
    peak_hour: Clock,
    rating: Trophy,
    rating_bonus: Trophy,
    referral: Gift,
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
    };
    return map[type] || type;
  }

  function getPeriodLabel(period: string): string {
    if (i18n.isBangla) {
      if (period === "daily") return "আজ";
      if (period === "weekly") return "এই সপ্তাহ";
      if (period === "monthly") return "এই মাস";
      return period;
    }
    if (period === "daily") return "Today";
    if (period === "weekly") return "This Week";
    if (period === "monthly") return "This Month";
    return period;
  }

  function formatMoney(paisa: number): string {
    return (
      "৳" + (paisa / 100).toLocaleString(i18n.isBangla ? "bn-BD" : "en-US")
    );
  }

  async function loadIncentives() {
    try {
      const res = await api.get<Incentive[]>("/logistics/drivers/incentives");
      if (res.success && res.data) {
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
    }
  }

  onMount(loadIncentives);
</script>

<svelte:head>
  <title
    >{i18n.isBangla ? "ইনসেন্টিভ ও বোনাস" : "Incentives & Bonuses"} | KAZI Rider</title
  >
</svelte:head>

<div class="space-y-6">
  <div>
    <h1 class="text-xl font-bold text-slate-900">
      {i18n.isBangla ? "ইনসেন্টিভ ও বোনাস" : "Incentives & Bonuses"}
    </h1>
    <p class="text-sm text-slate-500 mt-1">
      {i18n.isBangla
        ? "টার্গেট পূরণ করে বোনাস আয় করুন"
        : "Complete delivery targets to earn instant bonus payouts"}
    </p>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-20">
      <div
        class="w-8 h-8 border-4 border-[#5B4DFF] border-t-transparent rounded-full animate-spin"
      ></div>
    </div>
  {:else if incentives.length === 0}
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
  {:else}
    <div class="space-y-3">
      {#each incentives as inc}
        {@const Icon = typeIcons[inc.incentive_type] || Zap}
        {@const progress =
          inc.target_value > 0
            ? Math.min(
                100,
                Math.round((inc.current_value / inc.target_value) * 100),
              )
            : 0}
        <div
          class="bg-white rounded-2xl border border-slate-200/80 p-5 space-y-3 {inc.is_completed
            ? 'ring-2 ring-emerald-200'
            : ''}"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-center gap-3">
              <div
                class="w-10 h-10 rounded-xl {inc.is_completed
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
              </div>
            </div>
            <div class="text-right">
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
            </div>
          </div>

          <div class="flex items-center justify-between text-xs">
            <span class="text-slate-500 font-medium"
              >{getTypeLabel(inc.incentive_type)}</span
            >
            <span
              class="font-bold {inc.is_completed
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

          <div class="flex items-center justify-between">
            <span class="text-xs text-slate-500">
              {i18n.isBangla
                ? `${formatNumber(progress)}% সম্পন্ন`
                : `${progress}% completed`}
            </span>
            <span
              class="text-sm font-bold {inc.is_completed
                ? 'text-emerald-600'
                : 'text-slate-900'}"
            >
              {i18n.isBangla ? "বোনাস:" : "Bonus:"}
              {formatMoney(inc.bonus_amount)}
            </span>
          </div>

          {#if inc.is_completed && inc.bonus_paid}
            <div
              class="flex items-center gap-2 text-xs text-emerald-600 font-semibold"
            >
              <CheckCircle2 class="w-4 h-4" />
              {i18n.isBangla ? "বোনাস প্রদান করা হয়েছে" : "Bonus credited"}
            </div>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
